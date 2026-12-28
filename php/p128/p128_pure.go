//go:build !arm64 && !amd64

package p128

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p127"
	"unsafe"
)

func Fn136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, ad, c, g, ae, h, A, B, af, ag, ah, i, C, D, E, F int32
	var ai, G, H, I, j, J, aj, d, K, L, k, ak, e, al, am, N int32
	var O, an, b, ao, ap, P, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, Q, l, aD, aE, R, n, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, S, o, aV, aW, T, p, aX int32
	var aY, aZ, a0 int32
	var U, V, W, a1, a2, q, a3, a4, r, s, a5, t, X, Y, Z, u int64
	var a6, a7, a8, a9, ba, v, bb, bc, w, x, bd, y, aa, ab, ac, z int64
	var be, bf, bg, bh, bi int64
	_ = al
	f = 0
	ad = m.G0
	c = ad - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto l
	}
	if g == 0 {
		K = f
		goto c
	}
	h = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 4 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	i = 0
d:
	if g != 2 {
		d = 0
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 3 {
		d = 1
		goto b
	}
	D = 2
	if C == D {
		goto n
	}
	E = l0 - -64
	F = Fn9545(m, E, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if F != 2 {
		goto o
	}
	G = E
	H = D
p:
	I = G
	j = H
	J = 9
q:
	Fn9525(m, J, j, 0, j, I)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	return
f:
	O = Fn117(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	b = Fn319(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	a2 = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	Fn342(m, b, a2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	P = Fn11256(m, 9)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	if N != 0 {
		goto r
	}
	Fn11262(m, P)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9586(m, l1, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9586(m, l1, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9586(m, l1, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9586(m, l1, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9586(m, l1, aR-1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9586(m, l1, aT-1900)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	w = base.I64_rem_s(v, int64(100))
	x = base.I64_rem_s(v, int64(400))
	if v&3 == 0 {
		goto s
	}
t:
	o = 9365792
g:
	bd = int64(*(*int32)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(bb)<<2))))
	y = 63
	aa = w>>(uint(y)%64)&100 + w
	aV = base.I32_div_u_s(base.I32_wrap_i64(x>>(uint(y)%64)&400+x)&65535, int32(100))
	ab = 7
	ac = base.I64_rem_s(bd+(bc+aa+int64(uint64(aa)>>2)-base.I64_extend_i32_u(aV<<1))+6, ab)
	Fn9586(m, l1, base.I32_wrap_i64(ac>>(uint(y)%64)&ab+ac))
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)))
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if z&3 == 0 {
		goto u
	}
h:
	p = 9365536
i:
	bi = int64(*(*int32)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(be)<<2))))
	Fn9586(m, l1, base.I32_wrap_i64(bf+bi-1))
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9586(m, l1, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
v:
	Fn320(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
c:
	L = 16
	k = c + L
	ak = m.G0
	e = ak - L
	m.G0 = e
	if k != 0 {
		goto w
	}
x:
	m.G0 = e + 16
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(a1)
	N = K
	goto f
b:
	if i == 0 {
		N = d
		goto f
	}
	K = d
	goto c
o:
	d = base.B2i32(F != 0)
	goto b
n:
	d = 0
	goto b
l:
	Fn9524(m, 0, 2)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		I = f
		j = f
		J = 1
		goto q
	}
a:
	return
y:
	ag = Fn9548(m, h, c+12, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		G = h
		H = B
		goto p
	}
	i = 0
	goto d
m:
	B = 1
	if A != B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = 1
	goto d
w:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	al = Fn27713(m, 0, 1000, e+8)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	V = 1000000000
	W = base.I64_div_u_s(U, V)
	*(*int64)(unsafe.Add(a, uint32(k))) = W
	am = base.I32_div_u_s(base.I32_wrap_i64(U-W*V), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(am)
	goto x
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9572(m, l1, 8970349, 6, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9572(m, l1, 8673764, 6, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9572(m, l1, 8580345, 7, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9572(m, l1, 8415167, 7, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9572(m, l1, 8644252, 6, az-1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9572(m, l1, 8621146, 7, aB-1900)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	r = base.I64_rem_s(q, int64(100))
	s = base.I64_rem_s(q, int64(400))
	if q&3 == 0 {
		goto z
	}
A:
	l = 9365792
j:
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(a3)<<2))))
	t = 63
	X = r>>(uint(t)%64)&100 + r
	aD = base.I32_div_u_s(base.I32_wrap_i64(s>>(uint(t)%64)&400+s)&65535, int32(100))
	Y = 7
	Z = base.I64_rem_s(a5+(a4+X+int64(uint64(X)>>2)-base.I64_extend_i32_u(aD<<1))+6, Y)
	Fn9572(m, l1, 8415049, 7, base.I32_wrap_i64(Z>>(uint(t)%64)&Y+Z))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if u&3 == 0 {
		goto B
	}
C:
	n = 9365536
k:
	ba = int64(*(*int32)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(a6)<<2))))
	Fn9572(m, l1, 8415041, 7, base.I32_wrap_i64(a7+ba-1))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9572(m, l1, 8445872, 8, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
z:
	Q = 9365728
	if r != 0 {
		l = Q
		goto j
	}
	if s == 0 {
		l = Q
		goto j
	}
	goto A
B:
	R = 9365472
	a8 = base.I64_rem_s(u, int64(100))
	if a8 != 0 {
		n = R
		goto k
	}
	a9 = base.I64_rem_s(u, int64(400))
	if a9 == 0 {
		n = R
		goto k
	}
	goto C
s:
	S = 9365728
	if w != 0 {
		o = S
		goto g
	}
	if x == 0 {
		o = S
		goto g
	}
	goto t
u:
	T = 9365472
	bg = base.I64_rem_s(z, int64(100))
	if bg != 0 {
		p = T
		goto i
	}
	bh = base.I64_rem_s(z, int64(400))
	if bh == 0 {
		p = T
		goto i
	}
	goto h
	goto h
}
func Fn599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, I, d, J, r, K, s, b, j, g, L, N, k, t, O, P int32
	var Q, R, S, T, U, V, W, u, X, Y, Z, l, v, w, x, aa int32
	var ab, y, e, h, ac, ad, z, ae, f, c, n, i, af, ag, o, A int32
	var ah, ai, aj, ak, al, am, an, ao, ap, B, aq, ar, as, p, at, C int32
	var D, au, E, F, av, aw, G, ax, H int32
	q = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = -2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	r = (J + 119) & 255
	if uint32(r) <= 6 {
		goto n
	}
	s = q
o:
	b = s + l0 + 3
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch j - 4 {
	case 0, 1, 165, 166:
		goto f
	default:
	case 114, 141, 142, 143, 144, 145, 146:
		goto f
	case 115:
		goto p
	case 124, 125, 126, 128:
		goto q
	case 135, 140:
		goto r
	case 150, 152, 154, 156, 158:
		goto s
	case 163:
		goto t
	}
g:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch l - 29 {
	case 0, 6, 7, 14:
		x = b
		goto h
	case 1, 19, 20, 27:
		v = b
		goto i
	default:
	case 12:
		goto u
	case 25:
		goto v
	case 98, 102, 104, 105, 106, 107, 108, 109, 113, 114:
		goto w
	}
a:
	H = 0
x:
	m.G0 = d + 16
	return H
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	z = ac + (l0 + ad<<8)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ae == 120 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	H = e
	goto x
w:
	ab = Fn599(m, b, d+12, l2+(base.B2i32(l == 127)|base.B2i32(l == 131)))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 4294967293 < uint32(y) {
		goto a
	}
	e = ab
	h = y
	goto d
h:
	if l2 == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	e = aa
	h = q
	goto d
u:
	x = b + 2
	goto h
i:
	if l2 == 0 {
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	if w < 0 {
		goto a
	}
	e = w
	h = 1
	goto d
v:
	v = b + 2
	goto i
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[0]))))
	s = K
	goto o
s:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b = Y + (b + Z)
	goto b
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U != 149 {
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	u = V + (b + W<<8)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X != 121 {
		goto g
	}
	b = u + 3
	goto b
t:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b = S + (b + T<<8) + 4
	goto b
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b = Q + (b + R<<8)
	goto b
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))))
	b = b + P
	goto b
q:
	g = b
A:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	k = L + (g + N<<8)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == 120 {
		g = k
		goto A
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[1]))))
	b = k + O
	goto b
y:
	f = z
B:
	c = f + 3
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch n - 4 {
	case 0, 1, 165, 166:
		goto j
	default:
	case 114, 141, 142, 143, 144, 145, 146:
		goto j
	case 115:
		goto C
	case 124, 125, 126, 128:
		goto D
	case 135, 140:
		goto E
	case 150, 152, 154, 156, 158:
		goto F
	case 163:
		goto G
	}
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch p - 29 {
	case 0, 6, 7, 14:
		D = c
		goto l
	case 1, 19, 20, 27:
		E = c
		goto m
	default:
		goto a
	case 12:
		goto H
	case 25:
		goto I
	case 98, 102, 104, 105, 106, 107, 108, 109, 113, 114:
		goto J
	}
K:
	goto z
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	G = av + (f + aw<<8)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ax == 120 {
		f = G
		goto B
	}
	goto K
m:
	if l2 == 0 {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(E)+1)))
	if F < 0 {
		goto a
	}
	if e != F&255 {
		goto a
	}
	goto e
I:
	E = c + 2
	goto m
l:
	if l2 == 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if e != au {
		goto a
	}
	goto e
H:
	D = c + 2
	goto l
J:
	at = Fn599(m, c, d+12, l2+(base.B2i32(p == 127)|base.B2i32(p == 131)))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 4294967293 < uint32(C) {
		goto a
	}
	if at != e {
		goto a
	}
	if C == h {
		goto e
	}
	goto a
F:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c = ar + (c + as)
	goto c
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if an != 149 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	B = ao + (c + ap<<8)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aq != 121 {
		goto k
	}
	c = B + 3
	goto c
G:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c = al + (c + am<<8) + 4
	goto c
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c = aj + (c + ak<<8)
	goto c
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	c = c + ai
	goto c
D:
	i = c
L:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	o = af + (i + ag<<8)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A == 120 {
		i = o
		goto L
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[1]))))
	c = o + ah
	goto c
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, p, N, O, b, au, av, q, P, r, s, Q, aw, R, i, ax int32
	var t, S, u, v, T, ay, U, j, az, w, V, x, y, W, aA, X int32
	var k, aB, Y, l, aC, Z, z, aD, aa, ab, ac, d, aE, aF, ad, n int32
	var aG, ae, A, aH, af, ag, aI, ah, B, ai, C, aj, aJ, aK, ak, D int32
	var al, E, am, aL, h, F, G, aM, aN, H, aO, aP, aQ, aR, aS, aT int32
	var aU, an, e, ao, o, aV, ap, f, aW, aq, aX, c, aY, ar, aZ, I int32
	var a0, a1, as, J, a2, g, K, a3, at int32
	_, _, _, _, _ = aM, aO, aQ, aS, aU
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L == 0 {
		h = l0
		F = l1
		G = l2
		goto g
	}
	p = l0
	N = l1
	O = l2
	b = L
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if au != 1 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if av == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = 8850552
	if q == P {
		goto o
	}
	if q == 0 {
		goto p
	}
	r = q
	s = P
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q != aw {
		goto r
	}
	R = 1
	if Q != 0 {
		r = r + R
		s = s + R
		goto q
	}
	i = 1
d:
	if i == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	S = 8850560
	if t == S {
		goto s
	}
	if t == 0 {
		goto t
	}
	u = t
	v = S
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if T != ay {
		goto v
	}
	U = 1
	if T != 0 {
		u = u + U
		v = v + U
		goto u
	}
	j = 1
e:
	if j == 0 {
		goto w
	}
x:
	Fn396(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Y != 0 {
		goto y
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac == 0 {
		goto b
	}
	d = ac
j:
	Fn396(m, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aF != 1 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ad != 0 {
		goto A
	}
B:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah != 0 {
		d = ah
		goto j
	}
k:
	B = d
C:
	ai = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if ai != 0 {
		d = ai
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C == b {
		goto b
	}
	if C != 0 {
		B = C
		goto C
	}
	aj = 0
	Fn11869(m, aj, 9223788, aj)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aK != 1 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak != 0 {
		b = ak
		goto h
	}
i:
	D = b
D:
	al = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if al != 0 {
		b = al
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if E == p {
		h = p
		F = N
		G = O
		goto g
	}
	if E != 0 {
		D = E
		goto D
	}
	am = 0
	Fn11869(m, am, 9223788, am)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = p
	F = N
	G = O
g:
	aM = 25695164
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	H = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = H
	aO = 25695152
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = H
	aQ = 25695168
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = H
	aS = 25695172
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	aU = 25695160
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	e = -1
	if h == 0 {
		g = e
		goto c
	}
	if h == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ao == 0 {
		goto l
	}
	o = ao
E:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aV == 1 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if ap != 0 {
		o = ap
		goto E
	}
l:
	f = 0
G:
	if f == 0 {
		g = e
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aW == 18 {
		g = e
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aq == 0 {
		g = e
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	c = m.T0[aX].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto c
	}
	ar = 0
	base.MemoryFill(m, c+16, ar, int32(76))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G | 32768
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aZ == 18 {
		J = e
		goto m
	}
	I = Fn13148(m, c, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if I < 0 {
		J = I
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 < a1 {
		goto H
	}
	as = I
I:
	J = as
m:
	Fn13147(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = J
c:
	*(*int32)(unsafe.Add(a, _consts[2])) = aN
	*(*int32)(unsafe.Add(a, _consts[3])) = aP
	*(*int32)(unsafe.Add(a, _consts[4])) = aR
	*(*int32)(unsafe.Add(a, _consts[5])) = aT
	*(*int32)(unsafe.Add(a, _consts[6])) = an
	if an == 0 {
		goto J
	}
K:
	K = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if K == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	at = a3 + 1
	if at == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = at
n:
	return g
o:
	i = 1
	goto d
p:
	i = 0
	goto d
r:
	i = 0
	goto d
s:
	j = 1
	goto e
t:
	j = 0
	goto e
v:
	j = 0
	goto e
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(az)+8))
	V = 8850592
	if w == V {
		goto L
	}
	if w == 0 {
		goto M
	}
	x = w
	y = V
N:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if W != aA {
		goto O
	}
	X = 1
	if W != 0 {
		x = x + X
		y = y + X
		goto N
	}
	k = 1
f:
	if k == 0 {
		goto b
	}
	goto x
L:
	k = 1
	goto f
M:
	k = 0
	goto f
O:
	k = 0
	goto f
a:
	return 0
y:
	l = Y
P:
	Fn396(m, l)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z != 0 {
		goto Q
	}
R:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ab != 0 {
		l = ab
		goto P
	}
	goto z
Q:
	z = Z
S:
	Fn396(m, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if aa != 0 {
		z = aa
		goto S
	}
	goto R
A:
	n = ad
T:
	Fn396(m, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ae != 0 {
		goto U
	}
V:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ag != 0 {
		n = ag
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI != 1 {
		goto k
	}
	goto B
U:
	A = ae
W:
	Fn396(m, A)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if af != 0 {
		A = af
		goto W
	}
	goto V
F:
	f = o
	goto G
H:
	as = -1
	goto I
J:
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	goto K
}
func Fn1220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, aq, j, ar, I, as, u, at, au, J, K, av, v, w, k, aw int32
	var ax, L, N, ay, O, P, Q, R, S, T, az, U, aA, b, V, W int32
	var x, aB, y, X, aC, z, g, Y, aD, aE, aF, l, c, Z, aa, aG int32
	var e, ab, aH, h, A, B, ac, aI, aJ, ad, aK, d, ae, af, aL, ag int32
	var n, i, aM, aN, aO, aP, aQ, aR, aS, aT, f, aU, o, ah, ai, aV int32
	var C, aj, aW, aX, aY, aZ, D, ak, E, F, al, a0, am, p, a1, q int32
	var a2, a3, a4, a5, a6, an, G, H, ao, a7, ap, r, a8, a9, ba, bb int32
	var s, bc, bd, be int32
	_ = aS
	t = 0
	aq = m.G0
	j = aq - 16
	m.G0 = j
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto k
	}
	u = l0 + 48
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 6 {
		goto l
	}
	J = 1
	K = Fn9542(m, u, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if K == 0 {
		O = u
		P = J
		goto m
	}
	v = K
n:
	w = l0 - -64
	k = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw == 6 {
		goto o
	}
	L = 2
	N = Fn9542(m, w, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if N != 0 {
		U = N
		goto g
	}
	O = w
	P = L
m:
	Q = O
	R = 4
	S = P
	T = 9
p:
	Fn9525(m, T, S, 0, R, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	return
g:
	if k == 0 {
		goto q
	}
	b = v + 16
	if b == 0 {
		goto r
	}
	V = 1
	W = 0
	x = Fn12257(m, b, -1, W)
	a = m.M
	if x == W {
		y = V
		goto h
	}
	if b == x {
		y = V
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	y = base.B2i32(aB&255 != 0)
h:
	X = y
s:
	if X != 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = z - 16
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y == 0 {
		goto u
	}
	l = U + 16
	c = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = z - 12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+24)))
	if aG != 2 {
		goto i
	}
	e = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ab == e {
		d = e
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aH != 13 {
		d = e
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h == 0 {
		d = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	if A == B {
		goto v
	}
	if A&1 != 0 {
		goto w
	}
	ac = A
x:
	if ac != 0 {
		d = e
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = Fn12625(m, aI, B)
	a = m.M
	if aJ == 0 {
		d = e
		goto c
	}
	ad = 1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aK != 0 {
		d = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	d = ad
c:
	ae = d
y:
	if ae != 0 {
		goto z
	}
	n = b
A:
	i = Fn1562(m, c, b, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if i != 0 {
		goto B
	}
	f = Fn12467(m, c, 0, n, l)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	if o != 0 {
		goto C
	}
D:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if aW == 2 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY != 13 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aZ != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = 8893217
	if D == ak {
		goto E
	}
	if D == 0 {
		goto F
	}
	E = D
	F = ak
G:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if al != a0 {
		goto H
	}
	am = 1
	if al != 0 {
		E = E + am
		F = F + am
		goto G
	}
	p = 1
e:
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 2
d:
	if n == b {
		goto b
	}
	Fn9438(m, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
k:
	I = 2
	Fn9524(m, I, I)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		Q = t
		R = t
		S = t
		T = 1
		goto p
	}
a:
	return
l:
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	v = au
	goto n
o:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	U = ax
	goto g
q:
	Fn9538(m, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
r:
	X = -1
	goto s
t:
	Fn1201(m, 5, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
u:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	Fn11869(m, 0, 9034556, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
i:
	q = Fn1218(m, g, c, b, k)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if q == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	switch a3 - 3 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14:
		goto I
	case 13:
		goto j
	case 15:
		goto J
	default:
	}
	Fn1078(m, g, q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn1538(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
j:
	an = 8527451
	if b == an {
		goto K
	}
	if b == 0 {
		goto L
	}
	G = b
	H = an
M:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ao != a7 {
		goto N
	}
	ap = 1
	if ao != 0 {
		G = G + ap
		H = H + ap
		goto M
	}
	r = 1
f:
	if r != 0 {
		goto O
	}
	ba = Fn12488(m, c, b, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	s = ba
P:
	if s == 0 {
		goto Q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bd == 18 {
		goto R
	}
	Fn1506(m, s, l1, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
v:
	ae = 1
	goto y
w:
	ac = 0
	goto x
z:
	af = Fn11702(m, b, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if af != 0 {
		goto S
	}
	ag = b
T:
	n = ag
	goto A
S:
	ag = af
	goto T
B:
	Fn1078(m, g, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn1555(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aQ = Fn12419(m, aP, l)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn12447(m, i, aQ)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
C:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ai = 2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if aV == ai {
		goto U
	}
	C = 3
V:
	if uint32(C) < uint32(ah) {
		goto W
	}
	aj = C
X:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aj
	goto D
U:
	C = ai
	goto V
W:
	aj = ah
	goto X
E:
	p = 1
	goto e
F:
	p = 0
	goto e
H:
	p = 0
	goto e
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	r = 1
	goto f
L:
	r = 0
	goto f
N:
	r = 0
	goto f
O:
	a8 = Fn12404(m, c, l, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = a8
	goto P
Q:
	Fn9533(m, 1, 8785773, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn1810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, K, d, g, h, L, N, O, P, Q, R, S, T, w, U, x int32
	var c, y, V, W, b, z, X, Y, Z, aa, A, B, ab, ac, n, o int32
	var ad, C, p, D, i, j, ae, E, af, ag, F, q, G, r, e, ah int32
	var ai, aj, ak, k, l, s, al, am, an, ao, H, ap, aq, ar, as, f int32
	var at, au, av, aw, I, ax, ay, t, u, az, aA, aB, aC, aD, J int32
	_, _ = ab, aC
	v = 0
	K = m.G0
	d = K - 32
	m.G0 = d
	if l1 == v {
		goto j
	}
	S = Fn11253(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = v
	c = U
	y = w
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V&4 != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = W
	z = c + 24
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X == 0 {
		goto c
	}
	if b == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto p
	}
	n = B
q:
	o = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(ad|n)<<2)))
	if C == -1 {
		goto r
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == b {
		r = p
		goto f
	}
	i = p
	j = D
s:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ae != n {
		goto d
	}
	if j == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != af {
		goto d
	}
	ag = Fn27942(m, j+16, b+16, E)
	a = m.M
	if ag == 0 {
		r = i
		goto f
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		goto t
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != b {
		i = q
		j = G
		goto s
	}
	r = q
f:
	e = r
g:
	if e == 0 {
		goto u
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj == 10 {
		goto v
	}
	k = e
w:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if s&255 == 7 {
		goto x
	}
	if s&65280 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ao
	H = s
A:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch ap - 4 {
	case 0:
		goto B
	default:
	case 3:
		goto h
	}
	ar = Fn11633(m, c, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = ar
C:
	if uint32(f-512) < 12 {
		goto e
	}
	if f == 1024 {
		goto e
	}
	if uint32(f-256) < 22 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn8924(m, 0, 2, 8958707, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch au - 4 {
	case 0:
		goto D
	default:
	case 3:
		goto h
	}
	I = 0
	ax = Fn11633(m, c, I)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = I
	u = ax
i:
	Fn1806(m, d+16, -1, t, u, 2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	if aA != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	aC = Fn11285(m, aB, b, d+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	J = y - 1
	if J != 0 {
		x = b
		c = z
		y = J
		goto k
	}
b:
	m.G0 = d + 32
	return
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&255 == 7 {
		goto E
	}
	if h&65280 != 0 {
		goto F
	}
G:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if h&255 != 7 {
		goto H
	}
I:
	Fn1807(m, l3, l2, 16777216, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
H:
	Fn11796(m, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto b
E:
	L = Fn11278(m, g)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l3))) = L
		goto I
	}
a:
	return
F:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	goto G
l:
	b = x
	z = c + 16
	goto m
n:
	Fn9532(m, 2, 8496492, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
o:
	Fn9533(m, 2, 8496369, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	ab = Fn11765(m, b)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = ac
	goto q
r:
	e = 0
	goto g
t:
	e = 0
	goto g
u:
	if l4 == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9573(m, l3, b+16, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
v:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	k = ak + 8
	goto w
x:
	al = Fn11278(m, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	H = 775
	goto A
y:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
	goto z
D:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 0
	u = aw
	goto i
h:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	t = av
	u = 0
	goto i
B:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aq
	goto C
}
func Fn2693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, c, j, x, y, k, z, A, B, g, C, D, E, l int32
	var F, n, G, H, I, h, d, J, K, L, N, O, P, o, p, Q int32
	var q, r, s, R, S, T, U, e, V, f, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, i, t, am, an, u, ao int32
	var ap, aq, ar, as int32
	v = m.G0
	b = v - 48
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	if x == 8 {
		goto f
	}
	k = c
g:
	z = Fn9561(m, y, k, 8701594, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = B - 4
	if 45 <= uint32(g) {
		goto c
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(17592454483985))>>(uint(base.I64_extend_i32_u(g))%64)))&1 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2363(m, b+32, b+28, C, D, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < l {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	h = H * I
	d = Fn9499(m, h+1, 2, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = Fn2694(m, N, b+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < o {
		goto i
	}
	p = Fn25626(m, O, L, K, d, h, b+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q <= 0 {
		e = p
		goto d
	}
	r = p
	s = q
j:
	if s == 15 {
		e = r
		goto d
	}
	Fn2372(m, 0, 8756155)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
a:
	return
f:
	k = l0 + j
	goto g
c:
	Fn9533(m, 2, 8693718, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[12])) = l
	Fn2372(m, 0, 9173030)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if n != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	Fn9438(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto l
d:
	if e <= h {
		i = d
		t = e
		goto e
	}
	Fn9438(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = Fn9499(m, e+1, 2, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = Fn2694(m, ab, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae <= 0 {
		goto n
	}
o:
	Fn2372(m, 0, 8756155)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	r = -1
	s = o
	goto j
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	u = Fn2365(m, i, t, b+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
n:
	af = Fn25626(m, ac, Z, aa, f, e, b+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ah <= 0 {
		i = f
		t = af
		goto e
	}
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2376(m, aq, 9163756)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, X, b, h, Y, y, Z, k, z, A, B, aa, C, l, ab, n int32
	var i, o, D, E, F, ac, G, p, ad, q, d, H, I, J, K, L int32
	var N, ae, f, r, af, O, ag, ah, ai, aj, ak, al, am, an, ao, j int32
	var ap, P, aq, ar, as, at, Q, R, e, au, s, av, t, S, aw, ax int32
	var ay, az, aA, g, T, aB, aC, aD, aE, aF, aG, U, V, u, v, w int32
	var x, aH, W int32
	_, _ = ah, aB
	c = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn2371(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y&-2 != 2 {
		goto k
	}
	k = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C != 0 {
		l = C
		goto f
	}
	n = c
	i = 0
g:
	o = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D != 6 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != 0 {
		p = G
		goto h
	}
	q = c
	d = 0
i:
	H = 1
	if y == 2 {
		f = H
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 3 {
		f = H
		goto d
	}
	J = 2
	if I != J {
		goto n
	}
	f = 0
d:
	r = h - 8
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if af != 0 {
		goto o
	}
	if n != 0 {
		goto p
	}
	if i == 0 {
		goto q
	}
	j = i
r:
	if q != 0 {
		goto s
	}
	P = h - 12
	if f != 0 {
		goto t
	}
	as = Fn26805(m, d, j, P)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Q = as
u:
	R = h - 16
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	e = h - 12
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[12])) = au
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < s {
		goto v
	}
	if f|base.B2i32(s&-2 != -128) != 0 {
		W = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = s
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	S = 0
	if e == S {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw <= 0 {
		goto y
	}
z:
	g = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if d != 0 {
		goto A
	}
	T = 9243297
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	aB = Fn11843(m, b+28, 0, 8565415, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2379(m, R, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	W = -1
w:
	m.G0 = b + 32
	return W
a:
	return 0
e:
	Fn9525(m, x, w, 0, v, u)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
k:
	Fn9524(m, 2, 3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = c
	v = 0
	w = c
	x = 1
	goto e
j:
	u = U
	v = 5
	w = V
	x = 9
	goto e
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = base.B2i32(156 < uint32(ab))
	i = l + 16
	goto g
l:
	A = 1
	if z == A {
		n = c
		i = 0
		goto g
	}
	B = Fn9542(m, k, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B != 0 {
		l = B
		goto f
	}
	U = k
	V = A
	goto j
h:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = base.B2i32(4095 < uint32(ad))
	d = p + 16
	goto i
m:
	if D == 1 {
		q = c
		d = 0
		goto i
	}
	E = 2
	F = Fn9542(m, o, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if F == 0 {
		U = o
		V = E
		goto j
	}
	p = F
	goto h
C:
	f = base.B2i32(N != 0)
	goto d
n:
	K = 3
	L = l0 + 80
	N = Fn9545(m, L, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if N != 2 {
		goto C
	}
	u = L
	v = J
	w = K
	x = 9
	goto e
o:
	O = 0
	Fn11869(m, O, 8905644, O)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	ah = Fn11843(m, b+28, 0, 8517996, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2376(m, 1, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
q:
	an = Fn2382(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = an
	goto r
s:
	Fn9533(m, 2, 8750366, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
t:
	aq = Fn26784(m, d, j, P)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = aq
	goto u
v:
	Fn2379(m, R, 8833979)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
x:
	g = 0
	goto c
y:
	if t == 0 {
		goto D
	}
	switch S {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto z
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = 0
	goto c
F:
	az = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	g = aA
	goto c
E:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = ay
	goto c
A:
	T = d
	goto B
}
func Fn2844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, S, d, T, U, u, V, l, W, X, v, Y, Z, n, aa, ab int32
	var w, x, ac, y, z, A, B, C, D, E, ad, e, h, f, ae, o int32
	var af, F, ag, ah, ai, G, H, aj, p, q, c, r, ak, s, al, am int32
	var an, i, ao, t, ap, b, aq, I, ar, as, at, J, K, L, N, au int32
	var j, O, av, P, aw, ax, k, ay, Q, az, R int32
	g = 0
	S = m.G0
	d = S - 16
	m.G0 = d
	Fn2371(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 2 {
		goto i
	}
	l = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 4 {
		goto j
	}
	v = 1
	Y = Fn9548(m, l, d+12, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	y = l
	z = v
	A = 0
k:
	B = y
	C = A
	D = z
	E = 9
l:
	Fn9525(m, E, D, 0, C, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
a:
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = h - 16
	Fn2371(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = h - 8
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if af == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 2 <= uint32(ah) {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G < 0 {
		goto o
	}
	p = 0
	q = e + 16
	c = h - 12
	Fn26910(m, p, p, p, q, G, -1, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r <= 0 {
		goto g
	}
	if r == 15 {
		goto g
	}
	Fn2377(m, f, r, 9172989)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	u = 2
	Fn9524(m, u, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	B = g
	C = g
	D = g
	E = 1
	goto l
e:
	n = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto p
	}
	w = 2
	x = Fn9542(m, n, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if x != 0 {
		e = x
		goto f
	}
	y = n
	z = w
	A = 4
	goto k
j:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	goto e
p:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	e = ab
	goto f
m:
	F = 0
	Fn11869(m, F, 8604678, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	Fn9533(m, 1, 9078193, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*uint8)(unsafe.Add(a, uint32(N+J))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if az&64 != 0 {
		goto r
	}
	R = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto b
o:
	H = 15
	*(*int32)(unsafe.Add(a, uint32(h-12))) = H
	Fn2377(m, f, H, 9172989)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
g:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = Fn25032(m, al, am, q, an, s, s, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t <= 0 {
		goto h
	}
	if t == 15 {
		goto h
	}
	Fn2377(m, f, t, 8642796)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
h:
	b = Fn9485(m, i&-8+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = b + 16
	K = i + 1
	if K < i {
		goto t
	}
	L = K
u:
	N = Fn25032(m, ar, as, q, at, J, L, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j <= 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O&64 != 0 {
		k = j
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	P = av - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		k = j
		goto d
	}
	if O&128 != 0 {
		goto v
	}
	Fn9438(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	k = ax
d:
	Fn2377(m, f, k, 8642796)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
t:
	L = 2147483647
	goto u
v:
	Fn27978(m, b)
	a = m.M
	k = j
	goto d
r:
	R = 6
	goto s
}
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, g, A, B, h, C, D, E, i, F, G, H, j, I int32
	var J, K, c, d, e, f, k, r, L, l, s, N, O, P, Q, n int32
	var R, t, u, v, w, S, x, T, y, z, U, V, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(p) < uint32(l2) {
		goto e
	}
f:
	return 0
e:
	q = p
g:
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(b) <= 128 {
		goto h
	}
	if uint32(b-65377) <= 62 {
		goto i
	}
	if b == 8722 {
		goto j
	}
	if b != 8254 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == I {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = 126
	*(*uint8)(unsafe.Add(a, uint32(J+j))) = uint8(K)
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = V + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if uint32(o) < uint32(l2) {
		q = o
		goto g
	}
	goto f
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != A {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
		B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(b)
		goto b
	}
	return 15
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != C {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
		D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		E = b - -64
		*(*uint8)(unsafe.Add(a, uint32(D+h))) = uint8(E)
		goto b
	}
	return 15
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Q) < uint32(n+2) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = k & 65535
	if uint32(t) < 5828 {
		goto o
	}
	u = 193
p:
	v = 188
	w = base.I32_div_u_s(t, v)
	S = u + w
	*(*uint8)(unsafe.Add(a, uint32(R+n))) = uint8(S)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = k - w*v
	if uint32(y&65535) < 63 {
		goto q
	}
	z = 65
r:
	U = z + y
	*(*uint8)(unsafe.Add(a, uint32(x+T))) = uint8(U)
	goto b
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(L) < uint32(l+s) {
		goto t
	}
	if l != 0 {
		goto u
	}
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P
	goto b
c:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e+d<<1)))))
	if uint32(k) < 8836 {
		goto m
	}
	goto a
d:
	if uint32(c) < 63785 {
		goto a
	}
	if c == 65510 {
		goto a
	}
	d = c
	e = 25473984
	f = -127570
	goto c
j:
	c = 65293
	goto d
w:
	if 65510 < uint32(b) {
		goto a
	}
	if uint32(b) <= 13261 {
		goto x
	}
	if uint32(b) < 19968 {
		goto a
	}
	if 40865 <= uint32(b) {
		c = b
		goto d
	}
	d = b
	e = 25432176
	f = -39936
	goto c
k:
	if b != 165 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != F {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
		G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		H = 92
		*(*uint8)(unsafe.Add(a, uint32(G+i))) = uint8(H)
		goto b
	}
	return 15
l:
	return 15
x:
	if uint32(b-167) < 939 {
		goto y
	}
	if uint32(b) <= 8207 {
		goto a
	}
	d = b
	e = 25422064
	f = -16416
	goto c
y:
	d = b
	e = 25420176
	f = -334
	goto c
s:
	return 1
t:
	return 15
u:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, N+s, r, l)
	goto v
n:
	return 15
o:
	u = 129
	goto p
q:
	z = 64
	goto r
}
func Fn3416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, w, x, d, j, k, y, e, S, z, T, f, A, B, C, D int32
	var l, n, o, U, E, V, F, p, W, G, g, q, r, H, h, X int32
	var I, Y, s, J, K, L, N, O, t, c, u, P, i, Z, Q, aa int32
	var R, v int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto c
	}
	L = l1
	N = l1
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = L - l1
	if uint32(O) < uint32(t+c) {
		goto e
	}
	R = l1
	v = t
f:
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + v
	return N
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
c:
	b = 4096
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b-4096))))
	switch w - 9 {
	case 0, 1, 3, 4, 23, 38, 53:
		goto m
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[13])))
	if W == 255 {
		goto n
	}
	K = b + 1
	if l1+K-4096 != l2 {
		b = K
		goto l
	}
	L = l2
	N = l2
	goto d
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = b - 4096
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(d+j) <= uint32(x) {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = x - k
	e = Fn3530(m, k, y+b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	if e == 0 {
		goto k
	}
	z = e + (j - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e + y + b
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = z
	A = T
p:
	if d != 0 {
		goto q
	}
r:
	B = l1 + d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + f - 4096
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f-C-D+b != 4102 {
		goto b
	}
	l = C + D
	n = 8453634
	o = 5
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[14]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))))
	if E != F {
		goto t
	}
	p = 1
	if o != 0 {
		l = l + p
		n = n + p
		o = o - p
		goto s
	}
t:
	if base.B2i32(E == F) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	return B
o:
	f = j
	A = l1
	goto p
a:
	return 0
q:
	base.MemoryCopy(m, f, A, d)
	goto r
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	return B
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = b - 4096
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(g+q) <= uint32(G) {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = G - r
	h = Fn3530(m, r, H+b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto j
	}
	I = h + (q - r)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + H + b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	s = I
	J = Y
v:
	if g != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + s - 4096
	return l1 + g
u:
	s = q
	J = l1
	goto v
w:
	base.MemoryCopy(m, s, J, g)
	goto x
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = c + O - u + 4096
	i = Fn3530(m, u, P)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i + P
	Q = i + (t - u)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = aa
	v = Q
	goto f
g:
	base.MemoryCopy(m, v, R, c)
	goto h
}
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, w, x, d, j, k, y, e, S, z, T, f, A, B, C, D int32
	var l, n, o, U, E, V, F, p, W, G, g, q, r, H, h, X int32
	var I, Y, s, J, K, L, N, O, t, c, u, P, i, Z, Q, aa int32
	var R, v int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto c
	}
	L = l1
	N = l1
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = L - l1
	if uint32(O) < uint32(t+c) {
		goto e
	}
	R = l1
	v = t
f:
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + v
	return N
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
c:
	b = 4096
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b-4096))))
	switch w - 9 {
	case 0, 1, 3, 4, 23, 38, 53:
		goto m
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[13])))
	if W == 255 {
		goto n
	}
	K = b + 1
	if l1+K-4096 != l2 {
		b = K
		goto l
	}
	L = l2
	N = l2
	goto d
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = b - 4096
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(d+j) <= uint32(x) {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = x - k
	e = Fn3530(m, k, y+b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	if e == 0 {
		goto k
	}
	z = e + (j - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e + y + b
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	f = z
	A = T
p:
	if d != 0 {
		goto q
	}
r:
	B = l1 + d
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + f - 4096
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f-C-D+b != 4102 {
		goto b
	}
	l = C + D
	n = 8453634
	o = 5
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[14]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[14]))))
	if E != F {
		goto t
	}
	p = 1
	if o != 0 {
		l = l + p
		n = n + p
		o = o - p
		goto s
	}
t:
	if base.B2i32(E == F) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	return B
o:
	f = j
	A = l1
	goto p
a:
	return 0
q:
	base.MemoryCopy(m, f, A, d)
	goto r
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	return B
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = b - 4096
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(g+q) <= uint32(G) {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = G - r
	h = Fn3530(m, r, H+b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto j
	}
	I = h + (q - r)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + H + b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	s = I
	J = Y
v:
	if g != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + s - 4096
	return l1 + g
u:
	s = q
	J = l1
	goto v
w:
	base.MemoryCopy(m, s, J, g)
	goto x
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = c + O - u + 4096
	i = Fn3530(m, u, P)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i + P
	Q = i + (t - u)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = aa
	v = Q
	goto f
g:
	base.MemoryCopy(m, v, R, c)
	goto h
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, w, x, y, z, A, B, q, ab, ac, C, D, E, F, r int32
	var d, c, f, b, e, n, ad, s, o, p, G, H, I, J, K, L int32
	var t, ae, af, N, O, P, Q, R, S, T, U, u, ag, ah, V, W int32
	var X, v, Y, ai, i, j, Z, aa, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(g-h) < uint32(l1) {
		goto f
	}
	if l1 == 0 {
		k = g
		l = h
		goto b
	}
	E = g
	F = h
g:
	r = l0
	d = E
	c = F
	f = l1 + 1
h:
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b) <= 1105 {
		goto i
	}
	if uint32(b+-8192) <= 1645 {
		e = b<<1 + 22310480
		goto a
	}
	if uint32(b-12032) <= 1245 {
		e = b<<1 + 22306096
		goto a
	}
	if uint32(b-19712) <= 21148 {
		e = b<<1 + 22293232
		goto a
	}
	if uint32(b-43776) <= 11427 {
		e = b<<1 + 22287408
		goto a
	}
	if uint32(b-63488) <= 523 {
		e = b<<1 + 22270848
		goto a
	}
	if 230 < uint32(b-65280) {
		goto e
	}
	e = b<<1 + 22268320
a:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(n) < 41216 {
		goto e
	}
	if 160 < uint32(n&255) {
		goto j
	}
e:
	if uint32(b) <= 127 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2761, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	s = f - 2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(s) <= uint32(o-p) {
		i = o
		j = p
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
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if t == 0 {
		k = o
		l = p
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	i = O + L
	j = O + (p - af) - N
d:
	Z = 1
	aa = f - Z
	if aa != Z {
		r = r + 4
		d = i
		c = j
		f = aa
		goto h
	}
	k = i
	l = j
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = 1
	y = g - w - 16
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
		k = g
		l = h
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	C = 16
	D = q + C
	E = B + D
	F = D + (h - ac) - C
	goto g
n:
	A = z
	goto o
c:
	return
j:
	if uint32(d-c) < uint32(f) {
		goto p
	}
	X = d
	v = c
q:
	Y = 8
	ai = n<<(uint(Y)%32) | int32(uint32(n)>>(uint(Y)%32))
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ai)
	i = X
	j = v + 2
	goto d
i:
	e = b<<1 + 22324640
	goto a
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	i = d
	j = c + 1
	goto d
l:
	K = J
	goto m
p:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Q = 1
	R = d - P - 16
	S = int32(uint32(R) >> (uint(Q) % 32))
	if uint32(f) < uint32(S) {
		goto r
	}
	T = f
s:
	U = T + R
	u = Fn9502(m, P, Q, U, 17)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if u == 0 {
		k = d
		l = c
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	V = 16
	W = u + V
	X = W + U
	v = W + (c - ah) - V
	goto q
r:
	T = S
	goto s
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, w, x, y, z, A, B, q, ab, ac, C, D, E, F, r int32
	var c, d, f, b, e, k, ad, ae, s, o, p, G, H, I, J, K int32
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
	f = l1 + 1
g:
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b) <= 1105 {
		goto h
	}
	if uint32(b+-8192) <= 1645 {
		e = b<<1 + 22310480
		goto a
	}
	if uint32(b-12032) <= 1245 {
		e = b<<1 + 22306096
		goto a
	}
	if uint32(b-19712) <= 21148 {
		e = b<<1 + 22293232
		goto a
	}
	if uint32(b-43776) <= 11427 {
		e = b<<1 + 22287408
		goto a
	}
	if uint32(b-63488) <= 523 {
		e = b<<1 + 22270848
		goto a
	}
	if 230 < uint32(b-65280) {
		goto i
	}
	e = b<<1 + 22268320
a:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if k != 0 {
		goto j
	}
i:
	if b == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3932(m, b, 2762, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	s = f - 2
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
	aa = f - Z
	if aa != Z {
		r = r + 4
		c = g
		d = h
		f = aa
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
	if uint32(k) <= 127 {
		goto p
	}
	if uint32(d-c) < uint32(f) {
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
	e = b<<1 + 22324640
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
	if uint32(f) < uint32(S) {
		goto s
	}
	T = f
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
func Fn3989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, t, b, u, v, w, k, x, y, z, f, g, A, B, C, D int32
	var E, F, G, c, H, I, J, K, e, L, N, l, O, P, d, Q int32
	var R, S, T, U, V, W, X, Y, h, n, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, o, am, an, ao, ap, aq, p, ar, as int32
	var at, au, av, q, aw, ax, ay, az, aA, r, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, i, aM, aN, s, aO int32
	_ = ab
	j = 0
	t = m.G0
	b = t - 640
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = j
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 628
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 636
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 632
	if v == 8 {
		goto e
	}
	k = j
f:
	x = Fn9561(m, u, k, 8556645, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+628))
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(D) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H == 0 {
		goto i
	}
	e = Fn9493(m, 1, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+40))
	d = m.T0[P].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if d != 0 {
		goto j
	}
k:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ak&1 == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(o)+856))
	an = *(*int32)(unsafe.Add(a, uint32(am)+68))
	ao = m.T0[an].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+856))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+856))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+68))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+856))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn4094(m, at, ay, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	Fn9438(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 640
	return
e:
	k = l0 + 16
	goto f
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn11869(m, 0, 8914978, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if aH == 0 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if aI&4 == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+636))
	aK = Fn9494(m, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK
d:
	i = Fn9493(m, 1, 12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	aN = *(*int32)(unsafe.Add(a, _consts[17]))
	s = Fn4117(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(s-8))) = i
	goto b
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+636))
	S = *(*int32)(unsafe.Add(a, uint32(b)+632))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, d, R, S)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	h = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	base.MemoryCopy(m, b+68, h, int32(560))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = n
	*(*int64)(unsafe.Add(a, uint32(h)+524)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	Fn11516(m, af+524)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	base.MemoryCopy(m, aj, b+68, int32(560))
	goto k
}
func Fn4220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, U, i, y, b, V, W, z, X, p, q, c, Y, Z, A, aa int32
	var ab, j, ac, d, ad, r, k, ae, af, B, ag, ah, s, ai, aj, ak int32
	var al, am, g, an, C, ao, D, ap, E, aq, ar, F, G, as, H, at int32
	var I, au, t, u, e, av, aw, J, ax, ay, l, az, f, aA, v, n int32
	var aB, aC, K, aD, aE, w, aF, aG, aH, aI, aJ, h, aK, L, aL, N int32
	var aM, O, aN, aO, P, Q, aP, R, S, aQ, x, T int32
	_, _ = U, aQ
	if l1 == 0 {
		goto i
	}
	o = l0 << 2
	U = 25544004
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = i + (o+7)&-8
	if o != 0 {
		goto j
	}
k:
	if l0 != 0 {
		goto l
	}
m:
	return i
i:
	return 0
j:
	base.MemoryCopy(m, i, l1, o)
	goto k
l:
	y = l0
	b = i
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	z = Fn11325(m, 25543944, base.I32_rotl(W, int32(29)))
	a = m.M
	if z == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	p = X
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if p != 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn4226(m, c, ac+17)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ae&64 != 0 {
		s = r
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		s = r
		goto b
	}
	Fn9438(m, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ah
b:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == 0 {
		goto r
	}
	g = d
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = an & 512
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if ao == 0 {
		goto t
	}
u:
	E = 86
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	F = ar
	G = C | E
v:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = G
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	H = as
w:
	at = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = Fn11325(m, 25543944, base.I32_rotl(at, int32(29)))
	a = m.M
	if I == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	t = au
y:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if t != 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Fn4226(m, e, az+17)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aB&64 != 0 {
		w = v
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		w = v
		goto c
	}
	Fn9438(m, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	w = aE
c:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = f
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aF == 0 {
		goto A
	}
	h = f
B:
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = aK & 512
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if aL == 0 {
		goto C
	}
d:
	O = 86
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	P = aO
	Q = L | O
D:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	R = aP
E:
	S = 16
	aQ = 25544004
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = x + S
	base.MemoryCopy(m, x, R, S)
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	T = y - 1
	if T != 0 {
		y = T
		b = b + 4
		goto n
	}
	goto m
o:
	p = 0
	goto p
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		j = q
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		j = q
		goto e
	}
	Fn9438(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	j = ab
e:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	H = j
	goto w
a:
	return 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = Fn11766(m, d+16, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	g = am
	goto s
f:
	F = g
	G = C | 342
	goto v
t:
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	if D == 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+264)))
	if ap != 1 {
		goto f
	}
	goto u
x:
	t = 0
	goto y
z:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&64 != 0 {
		l = u
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		l = u
		goto g
	}
	Fn9438(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	l = ay
g:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	R = l
	goto E
A:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = Fn11766(m, f+16, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	h = aJ
	goto B
h:
	P = h
	Q = L | 342
	goto D
C:
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	if N == 0 {
		goto h
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N)+264)))
	if aM != 1 {
		goto h
	}
	goto d
	goto d
}
func Fn4368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, c, x, y, z, A, B, C, D, j, e, E, F, G, H, I int32
	var k, J, K, l, b, n, L, f, N, O, P, g, Q, o, R, p int32
	var S, T, U, V, W, X, h, Y, Z, q, aa, r, ab, ac, ad, ae int32
	var s, af, ag, ah, i, ai, aj, t, ak, u, al, am, an, ao, ap, aq int32
	var ar, v, as, d, at int32
	_ = C
	w = m.G0
	c = w - 16
	m.G0 = c
	if l2 < 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y <= l2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l1, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j != 6 {
		b = j
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+19)))
	if G != 1 {
		b = 6
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if H == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	k = I - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	b = l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if L&32 != 0 {
		goto m
	}
	f = l3
n:
	if f == 0 {
		goto b
	}
	if b == 1 {
		v = n
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	switch N {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	case 5:
		goto s
	}
c:
	m.G0 = c + 16
	return
j:
	Fn11873(m, 9210886, 0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto c
	}
a:
	return
k:
	Fn11873(m, 8418547, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
l:
	b = 6
	goto e
d:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	goto c
g:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+19)))
	if as != 2 {
		goto c
	}
	d = 25641172
	goto d
b:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq != 1 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = ar
	goto g
m:
	f = c + 12
	goto n
r:
	if b != 6 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9170(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aj == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ak - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	an = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(i)+64)))
	ap = ao | 16
	*(*uint16)(unsafe.Add(a, uint32(i)+64)) = uint16(ap)
	goto b
o:
	Fn11635(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	switch b - 2 {
	case 0:
		goto t
	default:
	case 4:
		goto b
	case 7:
		goto u
	}
	Fn11638(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	Fn11637(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
p:
	Fn11632(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
u:
	U = *(*int32)(unsafe.Add(a, _consts[21]))
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	W = Fn11504(m, l1, 8701267, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = Fn9252(m, W, -1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Z == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	r = aa - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	if h == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ae&64 != 0 {
		goto w
	}
	s = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	goto b
t:
	g = 25641440
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Q == 0 {
		d = g
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	p = R - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		d = g
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = g
	goto d
v:
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
w:
	s = 6
	goto x
}
func Fn4765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, g, B, C, c, e, D, h, E, F, G, H int32
	var I, i, J, K, d, L, N, j, O, P, Q, R, k, S, T, U int32
	var l, V, W, X, Y, n, Z, aa, ab, ac, o, p, ad, ae, q, af int32
	var ag, r, ah, ai, aj, s, ak, al, am, an, t, u, ao, f, ap, aq int32
	var ar, as, at, v, au, av, aw, ax, ay, w, az, aA, aB, aC, aD int32
	_, _, _, _, _, _, _, _, _, _, _, _ = E, J, O, S, V, Z, ad, af, am, aq, ax, aA
	x = m.G0
	b = x - 80
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b - -64
	z = Fn9560(m, y, 8719175, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	c = g - C
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if G != 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if H&128 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	i = 0
	J = Fn10001(m, I, i, 8667354, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
f:
	D = *(*int32)(unsafe.Add(a, _consts[24]))
	h = 0
	E = Fn10001(m, D, h, 8490495, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d != 8192 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if Q != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[24]))
	k = 0
	S = Fn10001(m, R, k, 8727522, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if X&64 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	Fn11318(m, e+36, 3603, b+68)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r)+229)))
	if ah&1 == 0 {
		t = r
		goto e
	}
	ai = Fn4880(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != -1 {
		t = s
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[27]))
	am = Fn10001(m, al, 0, 8787063, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	l = 0
	V = Fn10001(m, U, l, 9189839, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	if d != 4096 {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[24]))
	j = 0
	O = Fn10001(m, N, j, 8727378, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	n = 0
	Z = Fn10001(m, Y, n, 8779210, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	o = *(*int32)(unsafe.Add(a, _consts[24]))
	if d == 4096 {
		goto k
	}
	q = 0
	af = Fn10001(m, o, q, 8913419, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
k:
	p = 0
	ad = Fn10001(m, o, p, 8913603, p)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	u = t + 36
	Fn11318(m, u, 3604, b+68)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f != 0 {
		goto l
	}
	Fn11318(m, u, 3605, b+76)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(v)+228)))
	av = au | 2
	*(*uint16)(unsafe.Add(a, uint32(v)+228)) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = Fn4818(m, aw, b+68)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	az = *(*int32)(unsafe.Add(a, _consts[24]))
	aA = Fn10001(m, az, 0, 8580213, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9438(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	ap = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = Fn10001(m, ap, 0, 8580213, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aM, g, L, N, O, h, i, P, aN, Q, aO, R, j, S, k int32
	var T, aP, l, n, U, V, o, p, W, aQ, X, aR, Y, q, Z, r int32
	var aa, aS, s, t, ab, ac, u, v, ad, aT, ae, aU, af, w, ag, x int32
	var ah, aV, ai, aj, ak, al, y, z, am, aW, an, aX, ao, A, ap, B int32
	var aY, aZ, aq, e, a0, f, a1, a2, a3, a4, d, a5, a6, ar, a7, as int32
	var a8, at, a9, ba, bb, bc, bd, be, bf, au, bg, bh, bi, C, av, aw int32
	var ax, D, E, ay, bj, az, bk, aA, F, aB, G, aC, bl, aD, aE, aF int32
	var aG, H, I, aH, bm, aI, bn, aJ, J, aK, K, bo, bp, aL, bq, br int32
	var bs, bt, b int32
	c = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aM != 6 {
		b = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L == 4 {
		goto m
	}
	l = L
	n = g
n:
	if l == 5 {
		goto o
	}
	s = l
	t = n
p:
	if s == 4 {
		goto q
	}
	ai = t
	aj = s
r:
	if aj != 6 {
		b = c
		goto b
	}
	ak = ai + 16
	al = 8501109
	if ak == al {
		goto s
	}
	y = ak
	z = al
	am = 6
t:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[29]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[29]))))
	if an == ao {
		goto u
	}
	B = an - ao
e:
	if l1 < 2 {
		b = c
		goto b
	}
	if B != 0 {
		b = c
		goto b
	}
	Fn5440(m, l0, l1, 9021943, 6)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn5441(m, l0, 9037432, 6)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aq = l1 - 1
	e = l2 + 16
v:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if a0 == 6 {
		goto w
	}
	a3 = Fn11646(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d = a3
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5441(m, l0, d+16, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar&64 != 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	as = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto d
	}
	if ar&128 != 0 {
		goto x
	}
	Fn9438(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
d:
	at = aq - 1
	if at != 0 {
		aq = at
		e = e + 16
		goto v
	}
c:
	b = l0
b:
	return b
y:
	if 2 <= l1 {
		goto z
	}
	Fn5440(m, l0, l1, 9021943, 6)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn5441(m, l0, 9090736, 5)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
A:
	if l1 < 2 {
		b = c
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if bb != 6 {
		b = c
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bd == 0 {
		b = c
		goto b
	}
	Fn5440(m, l0, l1, 9021943, 6)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn5441(m, l0, 9124977, 4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn5441(m, l0, au+16, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
B:
	Fn5440(m, l0, l1, 9021943, 6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn5441(m, l0, 9081245, 4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
m:
	N = g + 16
	O = 8710605
	if N == O {
		goto C
	}
	h = N
	i = O
	P = 4
D:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[29]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[29]))))
	if Q == R {
		goto E
	}
	k = Q - R
g:
	if k == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	l = aP
	n = T
	goto n
C:
	k = 0
	goto g
F:
	k = 0
	goto g
E:
	j = 1
	S = P - j
	if S != 0 {
		h = h + j
		i = i + j
		P = S
		goto D
	}
	goto F
o:
	U = n + 16
	V = 8739169
	if U == V {
		goto G
	}
	o = U
	p = V
	W = 5
H:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[29]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[29]))))
	if X == Y {
		goto I
	}
	r = X - Y
h:
	if r == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = aS
	t = aa
	goto p
G:
	r = 0
	goto h
J:
	r = 0
	goto h
I:
	q = 1
	Z = W - q
	if Z != 0 {
		o = o + q
		p = p + q
		W = Z
		goto H
	}
	goto J
q:
	ab = t + 16
	ac = 8937109
	if ab == ac {
		goto K
	}
	u = ab
	v = ac
	ad = 4
L:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[29]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[29]))))
	if ae == af {
		goto M
	}
	x = ae - af
i:
	if x == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = ah
	aj = aV
	goto r
K:
	x = 0
	goto i
N:
	x = 0
	goto i
M:
	w = 1
	ag = ad - w
	if ag != 0 {
		u = u + w
		v = v + w
		ad = ag
		goto L
	}
	goto N
s:
	B = 0
	goto e
O:
	B = 0
	goto e
u:
	A = 1
	ap = am - A
	if ap != 0 {
		y = y + A
		z = z + A
		am = ap
		goto t
	}
	goto O
a:
	return 0
w:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a1&64 != 0 {
		d = f
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
	d = f
	goto f
x:
	Fn27978(m, d)
	a = m.M
	goto d
z:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if bi != 6 {
		b = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	av = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if av == 4 {
		goto P
	}
	aD = C
	aE = av
Q:
	if aE != 5 {
		b = c
		goto b
	}
	aF = aD + 16
	aG = 8963240
	if aF == aG {
		goto R
	}
	H = aF
	I = aG
	aH = 5
S:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[29]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[29]))))
	if aI == aJ {
		goto T
	}
	K = aI - aJ
j:
	if K != 0 {
		b = c
		goto b
	}
U:
	Fn5440(m, l0, l1, 9021943, 6)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn5441(m, l0, 9090736, 5)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn5441(m, l0, aL+16, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto c
P:
	aw = C + 16
	ax = 8963241
	if aw == ax {
		goto V
	}
	D = aw
	E = ax
	ay = 4
W:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[29]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[29]))))
	if az == aA {
		goto X
	}
	G = az - aA
k:
	if G == 0 {
		goto U
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = aC
	aE = bl
	goto Q
V:
	G = 0
	goto k
Y:
	G = 0
	goto k
X:
	F = 1
	aB = ay - F
	if aB != 0 {
		D = D + F
		E = E + F
		ay = aB
		goto W
	}
	goto Y
R:
	K = 0
	goto j
l:
	K = 0
	goto j
T:
	J = 1
	aK = aH - J
	if aK != 0 {
		H = H + J
		I = I + J
		aH = aK
		goto S
	}
	goto l
	goto l
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, I, b, o, p, J, q, r, K, e, i, L, N, s, O, P int32
	var j, k, l, n, Q, t, u, R, v, S, w, T, x, y, U, V int32
	var W, X, Y, z, Z, aa, A, f, ab, c, ac, B, ad, ae, af, ag int32
	var C, ah, ai, aj, g, D, ak, E, al, am, F, an, G, ao, H, ap int32
	var aq, ar, as, at, au, d int32
	h = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto i
	}
	q = l0 + 48
	r = 9
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 7 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	if o == 1 {
		goto d
	}
	i = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 4 {
		goto k
	}
	s = 2
	O = Fn9548(m, i, b+12, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	j = i
	k = s
	l = r
	n = 0
f:
	Fn9525(m, l, k, 0, n, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 32
	return d
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if t == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 2 {
		goto g
	}
	if 0 <= v {
		goto g
	}
	w = 0
	Fn8924(m, w, 2, 8777151, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = -1
	goto b
i:
	p = 1
	Fn9524(m, p, 2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		j = h
		k = h
		l = p
		n = 0
		goto f
	}
a:
	return 0
j:
	j = q
	k = 1
	l = r
	n = 6
	goto f
k:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto d
l:
	u = 0
	Fn8924(m, u, 2, 8409200, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = -1
	goto b
g:
	x = 0
	if x < v {
		goto m
	}
	y = x
n:
	U = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+16, t+y+1, l2, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn5476(m, b+16, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l5 != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z != 0 {
		goto q
	}
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ap {
		goto s
	}
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = au
	d = 0
	goto b
m:
	y = 2
	goto n
o:
	Y = 65535
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(Y)
	goto p
q:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = z
	f = aa
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ab == 0 {
		goto c
	}
	c = Fn5552(m, l1, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l5 == 0 {
		goto e
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(l5))))
	if B == -1 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = Fn5915(m, c+16, af)
	a = m.M
	if ag == B {
		goto e
	}
	C = 0
	Fn8924(m, C, 2, 8454614, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = -1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D&64 != 0 {
		d = g
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	E = ak - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = g
		goto b
	}
	if D&128 != 0 {
		goto v
	}
	Fn9438(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = g
	goto b
c:
	H = A - 1
	if H != 0 {
		A = H
		f = f + (Z<<1&8 ^ 24)
		goto t
	}
	goto r
e:
	Fn5479(m, b+16, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto c
	}
	if F&128 != 0 {
		goto w
	}
	Fn9438(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
u:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = Fn5915(m, c+16, ad)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(ae)
	goto e
v:
	Fn27978(m, c)
	a = m.M
	d = g
	goto b
w:
	Fn27978(m, c)
	a = m.M
	goto c
s:
	Fn5441(m, b+16, 9026684, 5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, bb, b, bc, bd, be, ap, N, aq, O, ar, bf, as, at, i, h int32
	var j, k, bg, bh, f, au, P, bi, w, bj, av, aw, ax, Q, l, R int32
	var n, S, bk, bl, T, ay, az, aA, y, z, bm, bn, bo, aB, aC, U int32
	var o, V, p, W, bp, bq, X, aD, aE, aF, A, B, br, bs, bt, aG int32
	var aH, aI, Y, q, Z, r, aa, bu, bv, ab, aJ, aK, aL, C, D, bw int32
	var bx, by, aM, aN, ac, s, ad, t, ae, bz, bA, af, aO, aP, aQ, E int32
	var F, bB, bC, bD, aR, bE, bF, aS, bG, bH, aT, aU, ag, u, ah, v int32
	var ai, bI, bJ, aj, aV, aW, aX, G, H, bK, bL, bM, aY, bN, aZ, a0 int32
	var ak, al, a1, bO, a2, bP, a3, am, a4, an, a5, bQ, bR, c, d, e int32
	var a6, a7, bS, a8, a9, ba, I, J, x, K, L, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, ao int32
	g = 0
	bb = m.G0
	b = bb - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	bd = Fn9560(m, bc, 8993373, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd == -1 {
		ao = -1
		goto k
	}
	ap = 1
	N = -1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq == 0 {
		I = ap
		J = g
		x = g
		K = N
		L = g
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ar == 0 {
		I = ap
		J = g
		x = g
		K = N
		L = g
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(O)+16))
	as = g
	at = ar
	i = g
	h = N
	j = g
	k = bf
n:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bg&4 != 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	f = bh
	au = k + 24
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P == 0 {
		c = i
		d = h
		e = j
		goto a
	}
	if f != 0 {
		goto q
	}
	if P != 6 {
		c = i
		d = h
		e = j
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	bN = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if bN != 7 {
		c = i
		d = h
		e = j
		goto a
	}
	aZ = aY + 16
	a0 = 9019378
	if aZ == a0 {
		goto r
	}
	ak = aZ
	al = a0
	a1 = 7
s:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[29]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[29]))))
	if a2 == a3 {
		goto t
	}
	an = a2 - a3
l:
	if an != 0 {
		c = i
		d = h
		e = j
		goto a
	}
	a5 = k
u:
	bQ = Fn11659(m, a5)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	c = 0
	d = h
	e = bQ
a:
	a6 = at - 1
	if a6 != 0 {
		as = f
		at = a6
		i = c
		h = d
		j = e
		k = au
		goto n
	}
	if c == 0 {
		goto m
	}
	if 0 < d {
		goto m
	}
	a7 = 0
	Fn8924(m, a7, 2, 9206185, a7)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	ao = -1
k:
	m.G0 = b + 48
	return ao
b:
	return 0
c:
	Fn5440(m, b+32, I, 9013271, 5)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5480(m, b+32, bU, bV, l1, l4)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if J != 0 {
		goto v
	}
	if L&1 == 0 {
		goto e
	}
	Fn5441(m, b+32, 9019378, 7)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b2
	ao = 0
	goto k
o:
	f = as
	au = k + 16
	goto p
q:
	if P == 10 {
		goto w
	}
	w = k
x:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch bj - 2 {
	case 0:
		goto y
	default:
		c = i
		d = h
		e = j
		goto a
	case 2:
		goto z
	case 5:
		goto A
	}
w:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	w = bi + 8
	goto x
A:
	aT = 9019378
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if aU != 0 {
		goto B
	}
	aX = aT
C:
	G = aX
	H = 0
f:
	bK = Fn27806(m, H)
	a = m.M
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bM = Fn27806(m, bL)
	a = m.M
	if bK-bM == 0 {
		a5 = w
		goto u
	}
	c = i
	d = h
	e = j
	goto a
d:
	aR = f + 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if bE == 4 {
		goto D
	}
	aS = 0
	bG = Fn11633(m, w, aS)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	c = aR
	d = bG
	e = aS
	goto a
z:
	aG = f + 16
	aH = 9029272
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aI != 0 {
		goto E
	}
	aL = aH
F:
	C = aL
	D = 0
g:
	bw = Fn27806(m, D)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	by = Fn27806(m, bx)
	a = m.M
	if bw-by == 0 {
		goto d
	}
	aM = 9029267
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aN != 0 {
		goto G
	}
	aQ = aM
H:
	E = aQ
	F = 0
h:
	bB = Fn27806(m, F)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bD = Fn27806(m, bC)
	a = m.M
	if bB-bD != 0 {
		c = i
		d = h
		e = j
		goto a
	}
	goto d
y:
	av = f + 16
	aw = 9013672
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if ax != 0 {
		goto I
	}
	aA = aw
J:
	y = aA
	z = 0
i:
	bm = Fn27806(m, z)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bo = Fn27806(m, bn)
	a = m.M
	if bm-bo == 0 {
		goto d
	}
	aB = 9012700
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aC != 0 {
		goto K
	}
	aF = aB
L:
	A = aF
	B = 0
j:
	br = Fn27806(m, B)
	a = m.M
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bt = Fn27806(m, bs)
	a = m.M
	if br-bt == 0 {
		goto d
	}
	c = i
	d = h
	e = j
	goto a
I:
	Q = f + 17
	l = aw
	R = 1
	n = ax
M:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if S == 0 {
		y = l
		z = n
		goto i
	}
	if R == 0 {
		y = l
		z = n
		goto i
	}
	if n != S {
		goto N
	}
O:
	T = 1
	ay = l + T
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if az != 0 {
		Q = Q + T
		l = ay
		R = R - T
		n = az
		goto M
	}
	aA = ay
	goto J
N:
	bk = Fn27806(m, n)
	a = m.M
	bl = Fn27806(m, S)
	a = m.M
	if bk != bl {
		y = l
		z = n
		goto i
	}
	goto O
K:
	U = f + 17
	o = aB
	V = 1
	p = aC
P:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W == 0 {
		A = o
		B = p
		goto j
	}
	if V == 0 {
		A = o
		B = p
		goto j
	}
	if p != W {
		goto Q
	}
R:
	X = 1
	aD = o + X
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aE != 0 {
		U = U + X
		o = aD
		V = V - X
		p = aE
		goto P
	}
	aF = aD
	goto L
Q:
	bp = Fn27806(m, p)
	a = m.M
	bq = Fn27806(m, W)
	a = m.M
	if bp != bq {
		A = o
		B = p
		goto j
	}
	goto R
E:
	Y = f + 17
	q = aH
	Z = 3
	r = aI
S:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aa == 0 {
		C = q
		D = r
		goto g
	}
	if Z == 0 {
		C = q
		D = r
		goto g
	}
	if r != aa {
		goto T
	}
U:
	ab = 1
	aJ = q + ab
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aK != 0 {
		Y = Y + ab
		q = aJ
		Z = Z - ab
		r = aK
		goto S
	}
	aL = aJ
	goto F
T:
	bu = Fn27806(m, r)
	a = m.M
	bv = Fn27806(m, aa)
	a = m.M
	if bu != bv {
		C = q
		D = r
		goto g
	}
	goto U
G:
	ac = f + 17
	s = aM
	ad = 3
	t = aN
V:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae == 0 {
		E = s
		F = t
		goto h
	}
	if ad == 0 {
		E = s
		F = t
		goto h
	}
	if t != ae {
		goto W
	}
X:
	af = 1
	aO = s + af
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aP != 0 {
		ac = ac + af
		s = aO
		ad = ad - af
		t = aP
		goto V
	}
	aQ = aO
	goto H
W:
	bz = Fn27806(m, t)
	a = m.M
	bA = Fn27806(m, ae)
	a = m.M
	if bz != bA {
		E = s
		F = t
		goto h
	}
	goto X
D:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	c = aR
	d = bF
	e = 0
	goto a
B:
	ag = f + 17
	u = aT
	ah = 6
	v = aU
Y:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ai == 0 {
		G = u
		H = v
		goto f
	}
	if ah == 0 {
		G = u
		H = v
		goto f
	}
	if v != ai {
		goto Z
	}
aa:
	aj = 1
	aV = u + aj
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aW != 0 {
		ag = ag + aj
		u = aV
		ah = ah - aj
		v = aW
		goto Y
	}
	aX = aV
	goto C
Z:
	bI = Fn27806(m, v)
	a = m.M
	bJ = Fn27806(m, ai)
	a = m.M
	if bI != bJ {
		G = u
		H = v
		goto f
	}
	goto aa
r:
	an = 0
	goto l
ab:
	an = 0
	goto l
t:
	am = 1
	a4 = a1 - am
	if a4 != 0 {
		ak = ak + am
		al = al + am
		a1 = a4
		goto s
	}
	goto ab
m:
	if c != 0 {
		I = 3
		J = 1
		x = c
		K = d
		L = e
		goto c
	}
	a8 = 1
	if e&a8 != 0 {
		goto ac
	}
	a9 = a8
ad:
	ba = 0
	I = a9
	J = ba
	x = ba
	K = d
	L = e
	goto c
ac:
	a9 = 2
	goto ad
v:
	bX = Fn27955(m, x)
	a = m.M
	Fn5441(m, b+32, x, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	Fn5476(m, b+32, K)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn5915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, af, A, d, B, b, ag, C, D, f, E, l, n, ah, ai int32
	var F, g, G, aj, o, H, I, J, K, p, ak, L, al, N, h, O int32
	var q, r, am, an, P, i, Q, ao, s, R, S, T, U, t, ap, V int32
	var aq, W, X, u, Y, v, w, ar, Z, j, aa, ab, x, as, at, y int32
	var ac, ad, z, au, ae, av, c int32
	k = 0
	if l1 <= k {
		d = k
		goto c
	}
	e = k
d:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if af == 123 {
		d = e
		goto c
	}
	A = e + 1
	if l1 != A {
		e = A
		goto d
	}
e:
	if l1 <= 0 {
		goto f
	}
	D = 0
	if l1 != 1 {
		goto g
	}
	K = l0
	p = D
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = 8
	al = int32(*(*uint16)(unsafe.Add(a, uint32((ak^int32(uint32(p&65280)>>(uint(L)%32)))<<1)+uint32(_consts[30]))))
	c = al ^ p<<(uint(L)%32)
a:
	return c & 16383
i:
	if b <= 0 {
		goto j
	}
	W = l0 + d
	X = 0
	if b != 1 {
		goto k
	}
	ad = W
	z = X
l:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	ae = 8
	av = int32(*(*uint16)(unsafe.Add(a, uint32((au^int32(uint32(z&65280)>>(uint(ae)%32)))<<1)+uint32(_consts[30]))))
	c = av ^ z<<(uint(ae)%32)
	goto a
b:
	if l1 <= 0 {
		goto m
	}
	N = 0
	if l1 != 1 {
		goto n
	}
	U = l0
	t = N
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = 8
	aq = int32(*(*uint16)(unsafe.Add(a, uint32((ap^int32(uint32(t&65280)>>(uint(V)%32)))<<1)+uint32(_consts[30]))))
	c = aq ^ t<<(uint(V)%32)
	goto a
p:
	if d^-1+l1 == b {
		goto b
	}
	if b != 0 {
		goto i
	}
	goto b
c:
	if l1 == d {
		goto e
	}
	B = d + 1
	if l1 <= B {
		goto b
	}
	b = 0
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+(l0+B)))))
	if ag == 125 {
		goto p
	}
	C = b + 1
	if d^-1+l1 != C {
		b = C
		goto q
	}
	goto b
f:
	c = 0
	goto a
g:
	f = l0
	E = l1 & 2147483646
	l = D
r:
	n = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	F = 65280
	g = 8
	G = int32(*(*uint16)(unsafe.Add(a, uint32((ai^int32(uint32(l&F)>>(uint(g)%32)))<<(uint(n)%32))+uint32(_consts[30]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32((ah^int32(uint32((G^l<<(uint(g)%32))&F)>>(uint(g)%32)))<<(uint(n)%32))+uint32(_consts[30]))))
	o = aj ^ G<<(uint(g)%32)
	H = 2
	I = f + H
	J = E - H
	if J != 0 {
		f = I
		E = J
		l = o
		goto r
	}
	if l1&1 == 0 {
		c = o
		goto a
	}
	K = I
	p = o
	goto h
m:
	c = 0
	goto a
n:
	h = l0
	O = l1 & 2147483646
	q = N
s:
	r = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h+r))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	P = 65280
	i = 8
	Q = int32(*(*uint16)(unsafe.Add(a, uint32((an^int32(uint32(q&P)>>(uint(i)%32)))<<(uint(r)%32))+uint32(_consts[30]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32((am^int32(uint32((Q^q<<(uint(i)%32))&P)>>(uint(i)%32)))<<(uint(r)%32))+uint32(_consts[30]))))
	s = ao ^ Q<<(uint(i)%32)
	R = 2
	S = h + R
	T = O - R
	if T != 0 {
		h = S
		O = T
		q = s
		goto s
	}
	if l1&1 == 0 {
		c = s
		goto a
	}
	U = S
	t = s
	goto o
j:
	c = 0
	goto a
k:
	u = W
	Y = b & 2147483646
	v = X
t:
	w = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u+w))))
	Z = 65280
	j = 8
	aa = int32(*(*uint16)(unsafe.Add(a, uint32((ar^int32(uint32(v&Z)>>(uint(j)%32)))<<(uint(w)%32))+uint32(_consts[30]))))
	ab = 2
	x = u + ab
	as = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aa^v<<(uint(j)%32))&Z)>>(uint(j)%32))^as)<<(uint(w)%32))+uint32(_consts[30]))))
	y = at ^ aa<<(uint(j)%32)
	ac = Y - ab
	if ac != 0 {
		u = x
		Y = ac
		v = y
		goto t
	}
	if b&1 == 0 {
		c = y
		goto a
	}
	ad = x
	z = y
	goto l
}
func Fn6848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, aI, b, aJ, w, aK, K, l, x, aL, L, aM, aN, N, n, O int32
	var aO, h, i, P, aP, y, Q, R, aQ, S, aR, T, U, V, o, W int32
	var p, X, Y, Z, aa, ab, ac, c, d, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, f, aS, am, aT, an, k, ao, e, aU, z, ap, aV, A, aW int32
	var aX, aY, q, aZ, a0, aq, r, a1, B, a2, ar, a3, as, at, au, av int32
	var a4, C, aw, j, ax, a5, ay, D, az, a6, g, aA, a7, a8, E, F int32
	var a9, aB, G, aC, s, t, ba, aD, bb, bc, aE, H, aF, I, u, bd int32
	var v, be, aG int32
	var J, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	_ = a7
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9485(m, (aH-int32(uint32(aI^-1)>>30)&1)<<4+72)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	w = b + 24
	Fn11593(m, w, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = K
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == K {
		goto b
	}
	x = b + 56
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aL&2 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if L == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, _consts[31]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+L)))
	N = aN
k:
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	O = n + l<<4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aO != 1 {
		goto l
	}
	V = l & 3
	if V != 0 {
		goto m
	}
	ab = x
	ac = n
n:
	if uint32((l-1)&268435455) < 3 {
		goto b
	}
	c = ab
	d = ac
o:
	bh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bi
	ad = 24
	bj = *(*int64)(unsafe.Add(a, uint32(d+ad)))
	*(*int64)(unsafe.Add(a, uint32(c+ad))) = bj
	ae = 16
	bk = *(*int64)(unsafe.Add(a, uint32(d+ae)))
	*(*int64)(unsafe.Add(a, uint32(c+ae))) = bk
	af = 40
	bl = *(*int64)(unsafe.Add(a, uint32(d+af)))
	*(*int64)(unsafe.Add(a, uint32(c+af))) = bl
	ag = 32
	bm = *(*int64)(unsafe.Add(a, uint32(d+ag)))
	*(*int64)(unsafe.Add(a, uint32(c+ag))) = bm
	ah = 48
	bn = *(*int64)(unsafe.Add(a, uint32(d+ah)))
	*(*int64)(unsafe.Add(a, uint32(c+ah))) = bn
	ai = 56
	bo = *(*int64)(unsafe.Add(a, uint32(d+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = bo
	aj = -64
	ak = d - aj
	if ak != O {
		c = c - aj
		d = ak
		goto o
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l1 != 0 {
		goto p
	}
	B = Fn9458(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = B
f:
	as = *(*int32)(unsafe.Add(a, _consts[32]))
	at = *(*int32)(unsafe.Add(a, _consts[33]))
	au = *(*int32)(unsafe.Add(a, _consts[34]))
	if au == l0 {
		goto q
	}
	if l0 != at {
		goto r
	}
	av = 4
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av | a4
r:
	if l0 == as {
		goto g
	}
	C = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == C {
		D = C
		goto h
	}
	j = aw
t:
	if j == au {
		goto u
	}
	if j != at {
		goto v
	}
	ax = 4
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax | a5
v:
	if j == as {
		D = j
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ay != 0 {
		j = ay
		goto t
	}
	D = 0
h:
	az = l0 + 44
	a6 = *(*int32)(unsafe.Add(a, _consts[35]))
	g = *(*int32)(unsafe.Add(a, uint32(a6)+304))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aA == 0 {
		goto x
	}
	E = aA
y:
	F = *(*int32)(unsafe.Add(a, uint32(az)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(F+(a9|E)<<2)))
	if aB == -1 {
		goto z
	}
	G = aB + F
	aC = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aC == g {
		I = G
		goto i
	}
	s = G
	t = aC
A:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if ba != E {
		goto c
	}
	if t == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aD != bb {
		goto c
	}
	bc = Fn27942(m, t+16, g+16, aD)
	a = m.M
	if bc == 0 {
		I = s
		goto i
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aE == -1 {
		goto B
	}
	H = aE + F
	aF = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aF != g {
		s = H
		t = aF
		goto A
	}
	I = H
i:
	u = I
j:
	if u != 0 {
		goto C
	}
	v = C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if be != D {
		goto E
	}
	aG = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
g:
	return w
a:
	return 0
e:
	N = l0 + 32
	goto k
l:
	h = x
	i = n
G:
	P = 4
	aP = *(*int32)(unsafe.Add(a, uint32(i+P)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	*(*int32)(unsafe.Add(a, uint32(h+Q))) = R
	*(*int32)(unsafe.Add(a, uint32(h+P))) = aP
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if R&65280 != 0 {
		goto H
	}
I:
	S = 12
	aR = *(*int32)(unsafe.Add(a, uint32(i+S)))
	*(*int32)(unsafe.Add(a, uint32(h+S))) = aR
	T = 16
	U = i + T
	if U != O {
		h = h + T
		i = U
		goto G
	}
	goto b
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
	goto I
m:
	o = x
	W = V
	p = n
J:
	bf = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bg
	X = 16
	Y = o + X
	Z = p + X
	aa = W - 1
	if aa != 0 {
		o = Y
		W = aa
		p = Z
		goto J
	}
	ab = Y
	ac = Z
	goto n
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto d
p:
	al = l1 - 24
	if l2 != 0 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if r == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = a1 + 1
	goto d
L:
	f = Fn9458(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	am = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(aT)))
	if an == am {
		goto K
	}
	k = an
M:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = Fn9459(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	if ap&65280 != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	if z != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aX + 1
	if ao != 0 {
		k = ao
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if q != 0 {
		goto R
	}
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	if l0 != 0 {
		goto f
	}
	goto g
N:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = e
	goto Q
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aZ + 1
	goto S
q:
	av = 6
	goto s
u:
	ax = 6
	goto w
x:
	a7 = Fn11765(m, g)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = a8
	goto y
z:
	u = 0
	goto j
B:
	u = 0
	goto j
C:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	v = bd
	goto D
E:
	aG = v
	goto F
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, W, c, d, X, Y, y, f, Z, z, aa, ab, ac, ad, A, B int32
	var ae, C, b, af, e, D, ag, g, h, ah, ai, l, aj, E, n, o int32
	var p, F, G, H, q, I, r, ak, al, am, an, ao, ap, aq, J, K int32
	var ar, L, i, as, N, at, au, j, k, av, aw, s, ax, O, t, u int32
	var v, P, Q, R, w, S, x, ay, az, T, U int32
	var aA, aB, aC, aD float64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if V != 7 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch X - 4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	if d == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = d
	b = ae
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D != 4 {
		goto o
	}
	if e == 4 {
		goto p
	}
	if e == 5 {
		goto q
	}
g:
	ap = Fn11676(m, l1, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	if ap == 0 {
		goto b
	}
a:
	if af&4 != 0 {
		goto r
	}
	J = 24
s:
	K = C - 1
	if K != 0 {
		C = K
		b = b + J
		goto n
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return
k:
	Fn9530(m, 2, 6, l2)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		return
	}
d:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return
m:
	if d == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = d
	i = ar
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if N != 6 {
		goto u
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == k {
		goto f
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if av <= 57 {
		goto v
	}
w:
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if s != ax {
		goto e
	}
	O = 16
	t = 0
	if s == t {
		x = t
		goto i
	}
	u = j + O
	v = k + O
	P = s
x:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if Q == R {
		goto y
	}
	x = Q - R
i:
	if x != 0 {
		goto e
	}
	goto f
l:
	if d == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = d
	f = Y
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z != 4 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac != ad {
		goto h
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return
h:
	if Z&4 != 0 {
		goto C
	}
	A = 24
D:
	B = y - 1
	if B != 0 {
		y = B
		f = f + A
		goto z
	}
	goto c
A:
	if z == 0 {
		goto h
	}
	aa = Fn11676(m, l1, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if aa == 0 {
		goto B
	}
	goto h
C:
	A = 16
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	return
b:
	goto E
F:
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aD = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(aC, aD) != 0 {
		goto a
	}
	goto b
p:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if an != ao {
		goto a
	}
	goto b
q:
	aB = *(*float64)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(aB, base.F64_convert_i32_s(am)) != 0 {
		goto b
	}
	goto a
G:
	if e != 6 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == h {
		goto b
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if ah <= 57 {
		goto H
	}
I:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l != aj {
		goto a
	}
	E = 16
	n = 0
	if l == n {
		r = n
		goto j
	}
	o = g + E
	p = h + E
	F = l
J:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G == H {
		goto K
	}
	r = G - H
j:
	if r != 0 {
		goto a
	}
	goto b
L:
	if e == 5 {
		goto F
	}
	if e != 4 {
		goto g
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(aA, base.F64_convert_i32_s(ag)) != 0 {
		goto a
	}
	goto b
o:
	switch D - 5 {
	case 0:
		goto L
	case 1:
		goto G
	default:
		goto g
	}
M:
	ak = Fn11707(m, g, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if ak == 0 {
		goto a
	}
	goto b
H:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if ai < 58 {
		goto M
	}
	goto I
K:
	q = 1
	I = F - q
	if I != 0 {
		o = o + q
		p = p + q
		F = I
		goto J
	}
	r = n
	goto j
r:
	J = 16
	goto s
e:
	if as&4 != 0 {
		goto N
	}
	T = 24
O:
	U = L - 1
	if U != 0 {
		L = U
		i = i + T
		goto t
	}
	goto c
u:
	if N == 0 {
		goto e
	}
	at = Fn11676(m, l1, i)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if at == 0 {
		goto f
	}
	goto e
P:
	ay = Fn11707(m, j, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	if ay != 0 {
		goto f
	}
	goto e
v:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if aw < 58 {
		goto P
	}
	goto w
y:
	w = 1
	S = P - w
	if S != 0 {
		u = u + w
		v = v + w
		P = S
		goto x
	}
	x = t
	goto i
N:
	T = 16
	goto O
}
func Fn7193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, C, W, D, X, E, Y, Z, b, F, G, H, aa, g, ab, I int32
	var ac, ad, ae, af, ag, d, ah, e, ai, aj, ak, J, k, f, al, K int32
	var L, am, n, an, ao, N, ap, O, c, aq, P, Q, ar, l, as, R int32
	var at, au, o, av, h, p, i, aw, ax, q, r, ay, S, az, s, t int32
	var aA, T, u, aB, j, U, aC, aD, v, w, aE, V, aF, x, y, z int32
	var A, aG int32
	var aH, aI, aJ int64
	B = 0
	C = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != C {
		goto h
	}
	E = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 10 {
		goto i
	}
	b = E
j:
	F = 1
	G = 6
	H = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aa != 7 {
		x = G
		y = b
		z = H
		A = F
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(ab) {
		goto k
	}
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	d = ag
m:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ah == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ai&4 != 0 {
		goto n
	}
	if e == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = 24
	O = e
	c = ak + e*J - J
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if aq == 0 {
		goto p
	}
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	Q = c + 8
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l1))) = aI
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if as != 0 {
		o = l
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if R != at-1 {
		o = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = R
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	o = au
e:
	Fn11307(m, o, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	p = h + 32
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aw&4 != 0 {
		goto r
	}
	if i != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
f:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aB != 10 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if U == 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U - 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	V = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if V&65280 == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
a:
	return
c:
	Fn9525(m, z, A, 0, x, y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	return
h:
	D = 1
	Fn9524(m, D, D)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		x = 0
		y = B
		z = C
		A = B
		goto c
	}
b:
	return
i:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	b = Z + 8
	goto j
k:
	I = Fn11278(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ad&64 != 0 {
		d = I
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae - 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if af != 7 {
		x = G
		y = b
		z = H
		A = F
		goto c
	}
	goto l
u:
	k = e
	f = aj + e<<4 - 16
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if al == 0 {
		goto w
	}
	aH = *(*int64)(unsafe.Add(a, uint32(f)))
	L = f + 8
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l1))) = aH
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if k == an {
		goto x
	}
	N = n
y:
	Fn11306(m, N, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto q
n:
	if e == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	goto u
w:
	K = k - 1
	if K != 0 {
		k = K
		f = f - 16
		goto v
	}
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = k - 1
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	N = ao
	goto y
p:
	P = O - 1
	if P != 0 {
		O = P
		c = c - 24
		goto o
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	goto f
g:
	u = i
	goto d
s:
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = 0
	t = az + 8
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aA != 0 {
		u = s
		goto d
	}
	T = s + 1
	if i != T {
		s = T
		t = t + 24
		goto z
	}
	goto g
A:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = 0
	r = ax + 8
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ay != 0 {
		u = q
		goto d
	}
	S = q + 1
	if i != S {
		q = S
		r = r + 16
		goto B
	}
	goto g
r:
	if i != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto f
t:
	aJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = aJ
	Fn9481(m, j)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	return
}
func Fn7666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, ag, b, ah, v, ai, e, aj, w, x, ak, y, f, z, al, am int32
	var A, g, an, B, C, ao, ap, p, aq, D, ar, E, F, G, h, i int32
	var j, k, as, at, au, H, av, I, c, q, r, J, l, s, K, L int32
	var aw, t, N, ax, O, ay, n, az, P, aA, Q, R, aB, aC, d, aD int32
	var aE, S, aF, aG, aH, aI, aJ, T, aK, aL, aM, aN, aO, aP, u, U int32
	var V, W, X, aQ, aR, aS, Y, Z, aa, ab, ac, ad, ae, af, aT, aU int32
	var aV, aW int32
	o = 0
	ag = m.G0
	b = ag - 12304
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 2 {
		goto f
	}
	e = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj != 6 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		f = y
		goto e
	}
	A = 0
h:
	g = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an != 6 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	p = ap
j:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = p + 16
	ar = Fn27955(m, D)
	a = m.M
	if aq == ar {
		goto k
	}
	E = g
	F = 2
	G = 9
l:
	h = G
	i = E
	j = F
	k = 16
d:
	Fn9525(m, h, j, 0, k, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = b + 12304
	return
k:
	at = Fn8905(m, D, b+8208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto m
	}
	I = 16
	c = b + I
	base.MemoryCopy(m, c, b+8208, int32(4096))
	q = A + I
	r = Fn27955(m, c)
	a = m.M
	J = 0
	if r == J {
		goto n
	}
	l = c + r
	s = J
o:
	K = s + (l - 1)
	if uint32(K) < uint32(c) {
		goto p
	}
	L = s - 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aw == 47 {
		s = L
		goto o
	}
	t = L
q:
	N = t + (l - 1)
	if uint32(N) < uint32(c) {
		goto r
	}
	O = t - 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ay != 47 {
		t = O
		goto q
	}
	n = O
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n+l))))
	if az != 47 {
		goto t
	}
	P = n - 1
	if uint32(c) <= uint32(l+P) {
		n = P
		goto s
	}
	aA = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aA)
	d = 1
c:
	aD = Fn8913(m, q, b+4112, c, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto u
	}
	aG = Fn9259(m, b+8208, 0, 64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto v
	}
w:
	T = 0
	Fn8924(m, T, 2, 9078973, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	v = 2
	Fn9524(m, v, v)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		h = 1
		i = o
		j = o
		k = o
		goto d
	}
a:
	return
e:
	z = 16
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = Fn27955(m, f+z)
	a = m.M
	if al == am {
		A = f
		goto h
	}
	h = 9
	i = e
	j = 1
	k = z
	goto d
g:
	w = 1
	x = Fn9542(m, e, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if x != 0 {
		f = x
		goto e
	}
	E = e
	F = w
	G = 9
	goto l
i:
	B = 2
	C = Fn9542(m, g, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if C != 0 {
		p = C
		goto j
	}
	h = 9
	i = g
	j = B
	k = 16
	goto d
m:
	H = 0
	Fn8924(m, H, 2, 8395825, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	d = 0
	goto c
p:
	aC = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aC)
	d = 1
	goto c
r:
	ax = 46
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ax)
	d = 1
	goto c
t:
	Q = r + n
	R = 1
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+c+R))) = uint8(aB)
	d = Q + R
	goto c
u:
	S = 0
	Fn8924(m, S, 2, 8395825, S)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	aL = Fn8907(m, b+4112)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto y
	}
	aN = Fn8907(m, b+8208)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto z
	}
	aP = m.G0
	u = aP - 16
	m.G0 = u
	U = Fn27732(m, b+8208, u+12, 25709156, 25709160, 1)
	a = m.M
	V = -1
	if U == V {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, _consts[36]))
	X = 0
	aQ = Fn27955(m, q)
	a = m.M
	aR = Fn27955(m, W)
	a = m.M
	aS = m.Wasi_snapshot_preview1.Path_symlink(m, q, aQ, U, W, aR)
	a = m.M
	Y = aS & 65535
	if Y == X {
		Z = X
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = Y
	Z = -1
B:
	aa = Z
C:
	m.G0 = u + 16
	if aa == -1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
v:
	aI = Fn9259(m, b+4112, 0, 64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto x
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[37])) = 44
	aa = V
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, _consts[37]))
	ac = *(*int32)(unsafe.Add(a, _consts[38]))
	if ac == 0 {
		goto E
	}
	ae = ac
F:
	if uint32(ab) <= 76 {
		goto G
	}
	af = 0
H:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[39]))))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aV = Fn27816(m, aT+24457136, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	ad = 25709480
	*(*int32)(unsafe.Add(a, _consts[38])) = ad
	ae = ad
	goto F
G:
	af = ab
	goto H
}
func Fn7717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var T, b, w, x, p, y, z, k, A, B, C, q, l, c, U, n int32
	var D, E, F, V, r, d, e, W, G, H, I, J, K, s, g, L int32
	var t, u, h, X, o, N, i, Y, v, f, j, O, Z, aa, ab, P int32
	var ac, ad, Q, ae int32
	var R, S int64
	_ = V
	T = m.G0
	b = T - 48
	m.G0 = b
	w = 31
	x = l0 >> (uint(w) % 32)
	p = l0 ^ x - x
	y = int32(uint32(l0) >> (uint(w) % 32))
	if 0 <= l1 {
		goto g
	}
	z = 0
	if uint32(l1) < 4294967287 {
		q = z
		l = z
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(23079440-l1<<2)))
	A = base.I32_div_u_s(p, k)
	B = (A + base.B2i32(uint32(int32(uint32(k)>>1)) <= uint32(p-k*A))) * k
	if B != 0 {
		goto h
	}
	C = 0
i:
	q = B
	l = C
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	c = Fn11845(m, 0, 8433155, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l4 != 0 {
		goto j
	}
	E = n
k:
	F = E + l
	V = base.B2i32(l1 <= 0)
	if l1 <= 0 {
		d = F
		goto e
	}
	r = l1 + F
	if l2 == 0 {
		d = r
		goto e
	}
	S = base.I64_extend_i32_u(r) + base.I64_extend_i32_u(l3)
	if 4294967296 <= uint64(S) {
		goto l
	}
	d = base.I32_wrap_i64(S)
e:
	e = Fn9485(m, d&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	H = d + e
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(G)
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 <= 0 {
		goto m
	}
	J = d - l1 + e
	if l1 != 0 {
		goto n
	}
o:
	K = J + 15
	if l2 == 0 {
		g = K
		goto c
	}
	s = K - l3
	if l3 == 0 {
		g = s
		goto c
	}
	base.MemoryCopy(m, s+1, l2, l3)
	g = s
c:
	if 0 < I {
		goto p
	}
	O = g
q:
	if l != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	P = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	m.G0 = b + 48
	return e
g:
	q = p
	l = y
	goto d
h:
	C = y
	goto i
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = 8751823
	Fn11865(m, Q, 9228153, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8751823
	Fn11865(m, 1, 9228153, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	D = base.I32_div_u_s(n-1, int32(3))
	R = base.I64_extend_i32_u(n) + base.I64_extend_i32_u(D)*base.I64_extend_i32_u(l5)
	if 4294967296 <= uint64(R) {
		goto t
	}
	E = base.I32_wrap_i64(R)
	goto k
m:
	g = H + 15
	goto c
n:
	base.MemoryFill(m, J+16, int32(48), l1)
	goto o
p:
	L = 0
	t = g
	u = L
	h = I
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+15+h))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(X)
	o = t - 1
	if l4 == 0 {
		f = o
		j = u
		goto b
	}
	N = 1
	i = u + N
	Y = base.I32_rem_s(i, int32(3))
	if h == N {
		f = o
		j = i
		goto b
	}
	if Y != 0 {
		f = o
		j = i
		goto b
	}
	v = o + (L - l5)
	if l5 == 0 {
		f = v
		j = i
		goto b
	}
	base.MemoryCopy(m, v+1, l4, l5)
	f = v
	j = i
b:
	if 16 < uint32(h+15) {
		t = f
		u = j
		h = h - 1
		goto u
	}
	O = f
	goto q
r:
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(Z)
	goto s
}
func Fn7749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, aa, c, x, ab, y, ac, n, ad, ae, z, A, af, B, C, D int32
	var E, ag, d, ah, ai, aj, ak, al, e, F, G, am, o, f, b, an int32
	var H, I, ao, J, ap, aq, p, q, ar, K, r, L, j, k, as, N int32
	var at, au, O, s, P, t, g, av, l, Q, aw, ax, R, ay, S, az int32
	var aA, aB, aC, T, aD, U, V, aE, u, h, i, aF, W, aG, v, aH int32
	var X, aI, Y, aJ, aK, aL, Z, aM, aN, aO int32
	_, _, _ = ao, ap, aM
	w = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	x = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != x {
		goto m
	}
	n = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 6 {
		goto n
	}
	z = 1
	A = Fn9542(m, n, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto f
	}
	B = n
	C = 9
	D = z
	E = 4
o:
	Fn9525(m, C, D, 0, E, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
f:
	ah = Fn11253(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	aj = Fn11253(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if d == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(al) < 3 {
		goto b
	}
	e = d + 17
	F = 36
	G = Fn27947(m, e, F)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if am == F {
		goto p
	}
	o = 0
q:
	if o == 0 {
		goto b
	}
	f = o - e
	b = Fn9485(m, f&-8+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	H = b + 16
	if f != 0 {
		goto r
	}
s:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f+H))) = uint8(I)
	ao = 25562016
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == I {
		goto t
	}
	p = J
u:
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	ar = *(*int32)(unsafe.Add(a, _consts[41]))
	K = *(*int32)(unsafe.Add(a, uint32(q+(ar|p)<<2)))
	if K == -1 {
		goto v
	}
	r = K + q
	L = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if L == b {
		t = r
		goto h
	}
	j = r
	k = L
w:
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if as != p {
		goto c
	}
	if k == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N != at {
		goto c
	}
	au = Fn27942(m, k+16, b+16, N)
	a = m.M
	if au == 0 {
		t = j
		goto h
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == -1 {
		goto x
	}
	s = O + q
	P = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if P != b {
		j = s
		k = P
		goto w
	}
	t = s
h:
	g = t
i:
	if g == 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av != 13 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if Q == 0 {
		goto j
	}
	aw = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto j
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R&64 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	S = ay - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto b
	}
	if R&128 != 0 {
		goto y
	}
	Fn9438(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	Fn9573(m, l1, 8635029, 4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9577(m, l1, 8827356, 8, 8640610)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9579(m, l1, 8524245, 7, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto g
m:
	y = 1
	Fn9524(m, y, y)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		B = w
		C = x
		D = w
		E = 0
		goto o
	}
a:
	return
n:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	d = ae
	goto f
j:
	T = 0
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(aD) < 3 {
		v = T
		goto k
	}
	U = 36
	V = Fn27947(m, e, U)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aE == U {
		goto z
	}
	u = 0
A:
	if u == 0 {
		v = T
		goto k
	}
	h = u - e
	i = Fn9485(m, h&-8+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	W = i + 16
	if h != 0 {
		goto B
	}
C:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(h+W))) = uint8(aG)
	v = i
k:
	Fn9576(m, l1, 8635029, 4, v)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X&64 != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = aI - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto e
	}
	if X&128 != 0 {
		goto D
	}
	Fn9438(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9577(m, l1, 8827356, 8, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Z != 0 {
		goto E
	}
l:
	Fn9579(m, l1, 8524245, 7, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
p:
	o = G
	goto q
r:
	base.MemoryCopy(m, H, e, f)
	goto s
t:
	ap = Fn11765(m, b)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = aq
	goto u
v:
	g = 0
	goto i
x:
	g = 0
	goto i
y:
	Fn27978(m, b)
	a = m.M
	goto b
z:
	u = V
	goto A
B:
	base.MemoryCopy(m, W, e, h)
	goto C
D:
	Fn27978(m, b)
	a = m.M
	goto e
E:
	aM = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn7875(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, aU, n, V, aV, B, aW, aX, W, X, aY, i, C, aZ, a0, Y int32
	var Z, a1, o, a2, D, a3, aa, ab, a4, a5, a6, j, ac, a7, ad, ae int32
	var a8, E, af, u, ag, ah, ai, a9, e, c, b, r, ba, aj, F, v int32
	var bb, ak, G, H, al, am, an, ao, bc, ap, bd, aq, ar, I, w, be int32
	var as, f, bf, J, K, L, at, au, av, N, aw, O, x, bg, d, y int32
	var g, P, h, ax, ay, z, az, bh, aA, Q, aB, aC, aD, aE, R, k int32
	var S, A, aF, bi, p, bj, aG, bk, bl, aH, aI, l, s, bm, bn, aJ int32
	var bo, bp, aK, q, T, U, aL, aM, aN, aO, aP, aQ, aR, aS, aT, bq int32
	t = 0
	aU = m.G0
	n = aU - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V&-2 != 2 {
		goto o
	}
	B = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aW == 6 {
		goto p
	}
	W = 1
	X = Fn9542(m, B, W)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if X == 0 {
		aL = B
		aM = W
		goto g
	}
	i = X
q:
	C = l0 - -64
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aZ == 6 {
		goto r
	}
	Y = 2
	Z = Fn9542(m, C, Y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if Z == 0 {
		aL = C
		aM = Y
		goto g
	}
	o = Z
s:
	if V == 2 {
		goto t
	}
	D = l0 + 80
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a3 == 4 {
		goto u
	}
	ab = 3
	a4 = Fn9548(m, D, n+12, ab)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		aN = D
		aO = ab
		aP = 0
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	j = a6
v:
	if 0 <= j {
		goto w
	}
	if j != -2147483648 {
		goto x
	}
y:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	m.G0 = n + 16
	return
i:
	Fn9525(m, aT, aR, 0, aS, aQ)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
o:
	Fn9524(m, 2, 3)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		aQ = t
		aR = t
		aS = t
		aT = 1
		goto i
	}
a:
	return
h:
	aQ = aN
	aR = aO
	aS = aP
	aT = 9
	goto i
g:
	aN = aL
	aO = aM
	aP = 4
	goto h
p:
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	i = aX
	goto q
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	o = a0
	goto s
d:
	r = o + 16
	switch b {
	case 0:
		U = e
		goto e
	case 1:
		goto z
	default:
	}
	H = e - c
	al = 0
	if al < H {
		goto A
	}
	am = al
B:
	if uint32(am) < uint32(b) {
		goto f
	}
	if base.B2i32(1023 < H)&base.B2i32(3 <= uint32(b)) == 0 {
		goto C
	}
	x = 0
	bg = m.G0
	d = bg - 1024
	m.G0 = d
	y = b - 1
	if uint32(e-c) <= uint32(y) {
		q = x
		goto b
	}
	g = b + 1
	P = -1024
D:
	h = P + d
	*(*int32)(unsafe.Add(a, uint32(h+1052))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1048))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1044))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1040))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1036))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1032))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1028))) = g
	*(*int32)(unsafe.Add(a, uint32(h+1024))) = g
	ax = P + 32
	if ax != 0 {
		P = ax
		goto D
	}
	if y < 0 {
		goto j
	}
	ay = b & 3
	if ay != 0 {
		goto E
	}
	aC = b
	aD = y
F:
	if uint32(y) < 3 {
		goto j
	}
	R = aC
	S = aD - 3
	aE = R
	k = S
G:
	A = r + k
	aF = 3
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(A+aF))))
	p = 2
	*(*int32)(unsafe.Add(a, uint32(d+bi<<(uint(p)%32)))) = aE
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A+p))))
	*(*int32)(unsafe.Add(a, uint32(d+bj<<(uint(p)%32)))) = k + aF
	aG = 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A+aG))))
	*(*int32)(unsafe.Add(a, uint32(d+bk<<(uint(p)%32)))) = k + p
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(d+bl<<(uint(p)%32)))) = k + aG
	aH = k - 4
	if aH != -4 {
		R = k
		S = aH
		aE = R
		k = S
		goto G
	}
j:
	aI = e - b
	if uint32(aI) < uint32(c) {
		q = x
		goto b
	}
	l = aI
H:
	s = 0
I:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(s+l))))
	if bm != bn {
		goto J
	}
	aJ = s + 1
	if b != aJ {
		s = aJ
		goto I
	}
	q = l
b:
	m.G0 = d + 1024
	T = q
K:
	if T != 0 {
		U = T
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	ai = i + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = ai + ag
	c = ai + ah
	b = a9
	goto d
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = a2
	ah = 0
	goto k
u:
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	j = aa
	goto v
w:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(j) <= uint32(ac) {
		ag = ac
		ah = j
		goto k
	}
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto c
L:
	E = i + 16
	af = E + ad
	u = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(ae) < uint32(u) {
		e = af
		c = E
		b = u
		goto d
	}
	e = af + j + u
	c = E
	b = u
	goto d
x:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = 0 - j
	if uint32(ae) <= uint32(ad) {
		goto L
	}
	goto y
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = U - i - 16
	goto c
z:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	aj = e - c
	F = 0
	if aj == F {
		G = F
		goto l
	}
	v = aj
M:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v+(c-1)))))
	if ba&255 != bb {
		goto N
	}
	G = c + v - 1
l:
	T = G
	goto K
N:
	ak = v - 1
	if ak != 0 {
		v = ak
		goto M
	}
	G = F
	goto l
A:
	am = H
	goto B
C:
	an = 1
	ao = b - 2
	bc = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	ap = b - an
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r+ap))))
	aq = e - b
O:
	ar = aq + (an - c)
	I = 0
	if ar == I {
		f = I
		goto m
	}
	w = ar
P:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w+(c-1)))))
	if bc&255 != be {
		goto Q
	}
	f = c + w - 1
m:
	if f == 0 {
		goto f
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f+ap))))
	if bf == bd {
		goto R
	}
S:
	if uint32(c) <= uint32(f) {
		aq = f - 1
		goto O
	}
	goto f
Q:
	as = w - 1
	if as != 0 {
		w = as
		goto P
	}
	f = I
	goto m
R:
	J = 0
	if ao == J {
		O = J
		goto n
	}
	K = o + 17
	L = f + 1
	at = ao
T:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if au == av {
		goto U
	}
	O = au - av
n:
	if O == 0 {
		U = f
		goto e
	}
	goto S
U:
	N = 1
	aw = at - N
	if aw != 0 {
		K = K + N
		L = L + N
		at = aw
		goto T
	}
	O = J
	goto n
E:
	z = b
	az = ay
V:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z+(r-1)))))
	*(*int32)(unsafe.Add(a, uint32(d+bh<<2))) = z
	aA = 1
	Q = z - aA
	aB = az - aA
	if aB != 0 {
		z = Q
		az = aB
		goto V
	}
	aC = Q
	aD = Q - 1
	goto F
W:
	q = x
	goto b
J:
	if b == s {
		goto X
	}
	if c == l {
		q = x
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	bp = *(*int32)(unsafe.Add(a, uint32(d+bo<<2)))
	aK = l - bp
	if uint32(c) <= uint32(aK) {
		l = aK
		goto H
	}
	goto W
X:
	q = l
	goto b
}
func Fn7890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, g, N, y, z, n, o, p, A, B, C, q, D, r, h, O int32
	var E, P, d, Q, F, G, i, R, H, S, b, T, s, t, c, e int32
	var U, u, v, I, J, w, x, V, j, W, X, k, Y, Z, f, aa int32
	var K, ab, ac, L int32
	if 1 < uint32(l1) {
		goto e
	}
	if l1 != 0 {
		goto f
	}
g:
	h = Fn9485(m, l1&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	E = h + 16
	if l1 != 0 {
		goto h
	}
i:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+E))) = uint8(P)
	return h
b:
	return L
j:
	if g == 0 {
		goto k
	}
	b = Fn9488(m, g, 11, l1&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g*11 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	s = l0 + l1
	t = b + 16
	c = l0
	e = t
l:
	U = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	u = Fn27941(m, c, U, s-c)
	a = m.M
	if u != 0 {
		goto m
	}
	if uint32(c) < uint32(s) {
		goto n
	}
	x = e
o:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(V)
	j = x - t
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X != 1 {
		goto c
	}
	k = Fn9490(m, b, 1, j, 24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Z & -513
	return k
e:
	l = l0
	g = 0
p:
	N = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	y = Fn27941(m, l, N, l0+l1-l)
	a = m.M
	if y == 0 {
		goto j
	}
	z = 1
	l = y + z
	g = g + z
	goto p
q:
	d = Fn9485(m, 32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	F = 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	G = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	base.MemoryCopy(m, d+16, int32(9272096), F)
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(G)
	L = d
	goto b
f:
	n = 0
	if l1 == n {
		r = n
		goto d
	}
	o = l0
	p = 23082651
	A = l1
r:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B == C {
		goto s
	}
	r = B - C
d:
	if r == 0 {
		goto q
	}
	goto g
s:
	q = 1
	D = A - q
	if D != 0 {
		o = o + q
		p = p + q
		A = D
		goto r
	}
	r = n
	goto d
a:
	return 0
h:
	base.MemoryCopy(m, E, l0, l1)
	goto i
k:
	i = Fn9485(m, l1&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	H = i + 16
	if l1 != 0 {
		goto t
	}
u:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+H))) = uint8(S)
	return i
t:
	base.MemoryCopy(m, H, l0, l1)
	goto u
m:
	v = u - c
	if v != 0 {
		goto v
	}
w:
	I = e + v
	J = 12
	base.MemoryCopy(m, I, int32(9272096), J)
	c = u + 1
	e = I + J
	goto l
v:
	base.MemoryCopy(m, e, c, v)
	goto w
n:
	w = s - c
	if w != 0 {
		goto x
	}
y:
	x = e + w
	goto o
x:
	base.MemoryCopy(m, e, c, w)
	goto y
c:
	f = Fn9485(m, j&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	K = j + 1
	if K != 0 {
		goto z
	}
A:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab&64 != 0 {
		L = f
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac - 1
	return f
z:
	base.MemoryCopy(m, f+16, t, K)
	goto A
}
func Fn7927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, e, E, F, G, H, I, J, f, g, c, K, L int32
	var h, i, d, N, O, j, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	_, _ = ag, aj
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	q = Fn11253(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	s = Fn11253(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	u = int32(*(*int8)(unsafe.Add(a, _consts[43])))
	v = int32(*(*int8)(unsafe.Add(a, _consts[44])))
	w = int32(*(*int8)(unsafe.Add(a, _consts[45])))
	x = int32(*(*int8)(unsafe.Add(a, _consts[46])))
	y = int32(*(*int8)(unsafe.Add(a, _consts[47])))
	z = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	A = int32(*(*int8)(unsafe.Add(a, _consts[49])))
	B = int32(*(*int8)(unsafe.Add(a, _consts[50])))
	C = *(*int32)(unsafe.Add(a, _consts[51]))
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	E = *(*int32)(unsafe.Add(a, _consts[54]))
	F = *(*int32)(unsafe.Add(a, _consts[55]))
	G = *(*int32)(unsafe.Add(a, _consts[56]))
	H = *(*int32)(unsafe.Add(a, _consts[57]))
	I = *(*int32)(unsafe.Add(a, _consts[58]))
	J = *(*int32)(unsafe.Add(a, _consts[59]))
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	g = Fn27955(m, f)
	a = m.M
	if g != 0 {
		goto d
	}
e:
	i = Fn27955(m, e)
	a = m.M
	if i != 0 {
		goto f
	}
b:
	Fn9577(m, l1, 8457342, 13, J)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9577(m, l1, 8629472, 13, I)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9577(m, l1, 8704809, 15, H)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9577(m, l1, 8704757, 15, G)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9577(m, l1, 8457338, 17, F)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9577(m, l1, 8629468, 17, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn9577(m, l1, 8676507, 13, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9577(m, l1, 8676521, 13, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn9572(m, l1, 8507294, 15, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn9572(m, l1, 8507298, 11, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn9572(m, l1, 8551806, 13, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9572(m, l1, 8874120, 14, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn9572(m, l1, 8551820, 13, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9572(m, l1, 8874135, 14, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn9572(m, l1, 8641412, 11, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9572(m, l1, 8641424, 11, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = Fn11292(m, af, 8758575, 8, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = Fn11292(m, ai, 8758571, 12, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	m.G0 = b + 32
	return
c:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto g
	}
a:
	return
d:
	c = 0
h:
	K = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	Fn9580(m, b+16, c, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = c + 1
	if g != h {
		c = h
		goto h
	}
	goto e
f:
	d = 0
i:
	N = int32(*(*int8)(unsafe.Add(a, uint32(d+e))))
	Fn9580(m, b, d, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = d + 1
	if i != j {
		d = j
		goto i
	}
	goto b
	goto b
}
func Fn7936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, az, c, r, aA, s, aB, aC, L, N, aD, t, u, aE, aF, O int32
	var P, aG, h, v, aH, aI, Q, aJ, aK, w, R, S, aL, T, aM, aN int32
	var x, U, V, W, X, Y, aO, Z, aa, ab, i, y, aP, z, ac, j int32
	var A, ad, ae, B, g, aQ, af, ag, ah, b, ai, k, d, l, e, C int32
	var aj, ak, D, al, am, an, ao, ap, E, F, G, H, aq, aR, ar, aS int32
	var as, I, at, J, au, av, aw, K, ax, ay, n, o, p, q, aT int32
	f = 0
	az = m.G0
	c = az - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-6) <= 4294967292 {
		goto k
	}
	s = l0 + 48
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB == 6 {
		goto l
	}
	L = 1
	N = Fn9542(m, s, L)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if N == 0 {
		ax = s
		ay = L
		goto e
	}
	t = N
m:
	u = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE == 6 {
		goto n
	}
	O = 2
	P = Fn9542(m, u, O)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if P == 0 {
		ax = u
		ay = O
		goto e
	}
	h = P
o:
	v = l0 + 80
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aH == 4 {
		goto p
	}
	Q = 3
	aJ = Fn9548(m, v, c+12, Q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto f
	}
	n = v
	o = f
	p = Q
	q = 9
d:
	Fn9525(m, q, p, 0, o, n)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
k:
	Fn9524(m, 3, 5)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		n = f
		o = f
		p = f
		q = 1
		goto d
	}
a:
	return
e:
	n = ax
	o = 4
	p = ay
	q = 9
	goto d
l:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aC
	goto m
n:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	h = aF
	goto o
f:
	if r == 3 {
		goto q
	}
	w = l0 + 96
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if R != 4 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	x = 0
g:
	if r != 5 {
		i = 0
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if U == 3 {
		i = 1
		goto c
	}
	V = 2
	if U == V {
		goto s
	}
	W = 5
	X = l0 + 112
	Y = Fn9545(m, X, W)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Y != 2 {
		goto t
	}
	Z = X
	aa = V
	ab = W
u:
	n = Z
	o = aa
	p = ab
	q = 9
	goto d
p:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	goto f
h:
	j = *(*int32)(unsafe.Add(a, uint32(t)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A < 0 {
		goto v
	}
	g = A
w:
	if uint32(j) < uint32(g) {
		goto x
	}
	if z == 0 {
		goto y
	}
	b = z
z:
	ai = 16
	k = h + ai
	d = j - g
	l = g + t + ai
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ac == 0 {
		goto A
	}
	if l == k {
		goto B
	}
	if uint32(d) < uint32(e) {
		goto C
	}
	E = e
D:
	if uint32(b) < uint32(E) {
		goto E
	}
	F = E
F:
	if F == 0 {
		goto i
	}
	G = l
	H = k
	aq = F
G:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[29]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[29]))))
	if ar == as {
		goto H
	}
	K = ar - as
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
q:
	z = 0
	ac = f
	goto h
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x|base.B2i32(0 < y) != 0 {
		z = y
		ac = i
		goto h
	}
	if y == 0 {
		goto I
	}
	Fn9533(m, 4, 9211118, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
t:
	i = base.B2i32(Y != 0)
	goto c
s:
	i = 0
	goto c
J:
	T = 4
	aM = Fn9548(m, w, c+8, T)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		Z = w
		aa = S
		ab = T
		goto u
	}
	x = 0
	goto g
r:
	S = 1
	if R != S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	x = 1
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
v:
	ad = A + j
	ae = 0
	if ae < ad {
		goto K
	}
	B = ae
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	g = B
	goto w
K:
	B = ad
	goto L
x:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
y:
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = j - g
	if uint32(ag) < uint32(af) {
		goto M
	}
	ah = ag
N:
	b = ah
	goto z
M:
	ah = af
	goto N
A:
	if l == k {
		goto O
	}
	if uint32(d) < uint32(e) {
		goto P
	}
	C = e
Q:
	if uint32(b) < uint32(C) {
		goto R
	}
	aj = C
S:
	ak = Fn27942(m, l, k, aj)
	a = m.M
	if ak != 0 {
		goto T
	}
	if uint32(b) < uint32(e) {
		goto U
	}
	D = e
V:
	if uint32(d) < uint32(D) {
		goto W
	}
	al = 1
X:
	if uint32(b) < uint32(d) {
		goto Y
	}
	am = d
Z:
	if am != D {
		goto aa
	}
	an = 0
ab:
	ao = an
ac:
	ap = ao
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	goto b
O:
	ap = 0
	goto ad
P:
	C = d
	goto Q
R:
	aj = b
	goto S
T:
	ao = ak
	goto ac
U:
	D = b
	goto V
W:
	al = -1
	goto X
Y:
	am = b
	goto Z
aa:
	an = al
	goto ab
B:
	K = 0
	goto j
i:
	if uint32(b) < uint32(e) {
		goto ae
	}
	J = e
af:
	if uint32(d) < uint32(J) {
		goto ag
	}
	au = 1
ah:
	if uint32(b) < uint32(d) {
		goto ai
	}
	av = d
aj:
	if av != J {
		goto ak
	}
	aw = 0
al:
	K = aw
	goto j
C:
	E = d
	goto D
E:
	F = b
	goto F
H:
	I = 1
	at = aq - I
	if at != 0 {
		G = G + I
		H = H + I
		aq = at
		goto G
	}
	goto i
ae:
	J = b
	goto af
ag:
	au = -1
	goto ah
ai:
	av = b
	goto aj
ak:
	aw = au
	goto al
}
func Fn8597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, b, P, Q, R, S, T, p, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, q, r, ag, ah, ai, aj, ak, al, am, s, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, e, t, u, v, f int32
	var aA, aB, aC, aD, g, h, w, x, y, z, A, B, aE, i, aF, c int32
	var aG, j, d, aH, aI, C, aJ, k, aK, l, aL, aM, D, aN, E, aO int32
	var aP, F, G, aQ, aR, aS, aT, aU, n, aV, H, I, J, aW, K, L int32
	var N, aX, o int32
	var aY, aZ, a0 int64
	_, _ = W, al
	O = m.G0
	b = O - 624
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+80))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.T0[Z].(func(*base.Module, int32))(m, b+36)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, b+36)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if q != 0 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if aj == 1 {
		goto g
	}
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aY
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	aw = *(*int32)(unsafe.Add(a, _consts[61]))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, au, av)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	e = 23109536
	t = 1
h:
	if az == t {
		f = e
		goto i
	}
	u = e + 28
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		e = u
		t = v
		goto h
	}
	f = 0
i:
	if f != 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if 50499 < uint32(aC) {
		goto k
	}
	g = 33
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(g)
	h = 23109536
	w = 1
m:
	if g == w {
		z = h
		goto n
	}
	x = h + 28
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		h = x
		w = y
		goto m
	}
	z = 0
n:
	A = z
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = B
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	aE = *(*int32)(unsafe.Add(a, uint32(b)+620))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	aF = m.G0
	c = aF - 16
	m.G0 = c
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	j = *(*int32)(unsafe.Add(a, uint32(aG)+44))
	if j == 0 {
		l = i
		goto c
	}
	if j != 0 {
		goto p
	}
q:
	k = 0
r:
	if k == 0 {
		l = i
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	l = aK
c:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	D = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l4, B, l)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if D == 0 {
		goto s
	}
	F = D
t:
	m.G0 = c + 16
	if F == 1 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.T0[aR].(func(*base.Module, int32))(m, G)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+94)))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aU
	n = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if H == n {
		o = n
		goto d
	}
	L = n
	N = H
u:
	m.T0[N].(func(*base.Module, int32))(m, b+36)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	o = L
d:
	m.G0 = b + 624
	return o
a:
	return 0
b:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = I
	J = 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if K == I {
		o = J
		goto d
	}
	L = J
	N = K
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 42
	Fn8924(m, 0, 2, 8951750, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+556))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, r, q, b+610, b+97)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
g:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	al = Fn11843(m, b+32, 0, 8557410, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+556))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.T0[ap].(func(*base.Module, int32, int32, int32, int32))(m, s, 2054, 9209277, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
j:
	A = f
	goto o
k:
	g = 45
	goto l
p:
	d = 23109536
v:
	aH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aI = Fn27944(m, aH, j)
	a = m.M
	if aI == 0 {
		goto w
	}
	C = d + 28
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ != 0 {
		d = C
		goto v
	}
	goto q
w:
	k = d
	goto r
s:
	a0 = *(*int64)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a0
	E = 0
	aO = Fn8565(m, l0, T, S, R, Q, P, c+8, aE, i, l4, E, E)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = aO
	goto t
}
func Fn8906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a4, b, a5, a6, ae, L, af, a7, a8, ag, N, u, O, ah, ai, aj int32
	var v, ak, al, am, w, an, ao, ap, aq, x, ar, d, c, e, o, a9 int32
	var y, z, P, Q, as, R, at, au, S, p, q, r, h, i, j, A int32
	var B, av, aw, T, ax, ay, az, C, D, ba, bb, U, bc, aA, bd, be int32
	var aB, aC, bf, bg, E, bh, bi, V, aD, aE, bj, bk, bl, bm, W, aF int32
	var aG, bn, bo, bp, F, aH, aI, bq, br, bs, aJ, X, aK, bt, bu, bv int32
	var aL, bw, f, G, bx, aM, by, bz, aN, bA, k, aO, aP, Y, l, Z int32
	var s, aQ, aa, aR, aS, H, I, aT, aU, bB, aV, bC, bD, aW, aX, ab int32
	var n, ac, t, aY, ad, aZ, a0, J, K, a1, a2, bE, a3, g int32
	_ = bb
	a4 = m.G0
	b = a4 - 16432
	m.G0 = b
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a5 != 46 {
		goto k
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a6 != 0 {
		goto k
	}
	ae = b + 4112
	L = *(*int32)(unsafe.Add(a, _consts[62]))
	if ae == 0 {
		goto n
	}
	a7 = Fn27955(m, L)
	a = m.M
	if 4096 < uint32(a7+1) {
		goto o
	}
	a8 = Fn27949(m, ae, L)
	a = m.M
	ag = a8
p:
	N = ag
l:
	if N != 0 {
		goto q
	}
k:
	u = b + 4112
	O = 4095
	if (u^l0)&3 != 0 {
		goto r
	}
	if l0&3 == 0 {
		goto s
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = uint8(ah)
	if ah == 0 {
		goto t
	}
	ai = b + 4113
	aj = 4094
	v = l0 + 1
	if v&3 == 0 {
		d = ai
		c = v
		e = aj
		o = 1
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = uint8(ak)
	if ak == 0 {
		h = ai
		i = v
		j = aj
		goto b
	}
	al = b + 4114
	am = 4093
	w = l0 + 2
	if w&3 == 0 {
		d = al
		c = w
		e = am
		o = 1
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = uint8(an)
	if an == 0 {
		h = al
		i = w
		j = am
		goto b
	}
	ao = 3
	ap = b + 4115
	aq = 4092
	x = l0 + ao
	if x&ao == 0 {
		d = ap
		c = x
		e = aq
		o = 1
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = uint8(ar)
	if ar == 0 {
		h = ap
		i = x
		j = aq
		goto b
	}
	d = b + 4116
	c = l0 + 4
	e = 4091
	o = 1
e:
	if o == 0 {
		C = d
		D = c
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a9 == 0 {
		p = d
		q = c
		r = e
		goto g
	}
	if uint32(e) < 4 {
		p = d
		q = c
		r = e
		goto g
	}
	y = d
	z = c
	P = e
u:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	as = -2139062144
	if (16843008-Q|Q)&as != as {
		h = y
		i = z
		j = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q
	R = 4
	at = y + R
	au = z + R
	S = P - R
	if 3 < uint32(S) {
		y = at
		z = au
		P = S
		goto u
	}
	p = at
	q = au
	r = S
g:
	if r == 0 {
		C = p
		D = q
		goto f
	}
	h = p
	i = q
	j = r
b:
	A = h
	B = i
	av = j
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aw)
	if aw == 0 {
		C = A
		D = B
		goto f
	}
	T = 1
	ax = A + T
	ay = B + T
	az = av - T
	if az != 0 {
		A = ax
		B = ay
		av = az
		goto v
	}
	C = ax
	D = ay
f:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ba)
	bb = Fn27955(m, D)
	a = m.M
q:
	U = -1
	bc = Fn27955(m, l1)
	a = m.M
	if 4095 < uint32(bc) {
		g = U
		goto a
	}
	aA = 0
	bd = Fn8903(m, l1, b+12320, aA, aA, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	if bd == 0 {
		g = U
		goto a
	}
	aB = Fn27955(m, b+12320)
	a = m.M
	aC = aB + 1
	if aC != 0 {
		goto w
	}
x:
	bf = Fn11807(m, b, b+12320)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	if bf == 0 {
		goto y
	}
	aH = aB
z:
	aI = 0
	bq = Fn8903(m, b+4112, b+8208, aI, aI, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if bq == 0 {
		g = U
		goto a
	}
	bs = Fn27955(m, l0)
	a = m.M
	aJ = b + 8208
	X = Fn27955(m, aJ)
	a = m.M
	aK = X + aJ
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bs-1))))
	if bt == 47 {
		goto A
	}
B:
	bv = 47
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bv)
	aL = X + 1
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+(b+8208)))) = uint8(bw)
	f = aL
C:
	G = Fn27955(m, b+12320)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+aH-1))))
	if bx != 47 {
		k = G
		goto m
	}
	aM = b + 12320 + G
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aM-1))))
	if by == 47 {
		k = G
		goto m
	}
	bz = 47
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bz)
	aN = G + 1
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+(b+12320)))) = uint8(bA)
	k = aN
m:
	aO = b + 12320
	if f == 0 {
		goto D
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))))
	if aP == 0 {
		goto E
	}
	Y = b + 8209
	l = aO
	Z = f - 1
	s = aP
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s != aQ {
		H = l
		I = s
		goto h
	}
	if aQ == 0 {
		H = l
		I = s
		goto h
	}
	if Z == 0 {
		H = l
		I = s
		goto h
	}
	aa = 1
	aR = l + aa
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aS != 0 {
		Y = Y + aa
		l = aR
		Z = Z - aa
		s = aS
		goto F
	}
	H = aR
	I = 0
h:
	aT = H
	aU = I
G:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aV = aU - bB
H:
	if aV == 0 {
		goto I
	}
	if f != k+1 {
		goto d
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f+b)+uint32(_consts[68]))))
	if bD != 47 {
		goto d
	}
	aW = b + 12320
	if k == 0 {
		goto J
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))))
	if aX == 0 {
		goto K
	}
	ab = b + 8209
	n = aW
	ac = k - 1
	t = aX
L:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if t != aY {
		J = n
		K = t
		goto i
	}
	if aY == 0 {
		J = n
		K = t
		goto i
	}
	if ac == 0 {
		J = n
		K = t
		goto i
	}
	ad = 1
	aZ = n + ad
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if a0 != 0 {
		ab = ab + ad
		n = aZ
		ac = ac - ad
		t = a0
		goto L
	}
	J = aZ
	K = 0
i:
	a1 = J
	a2 = K
M:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a3 = a2 - bE
N:
	if a3 != 0 {
		goto d
	}
	g = 0
a:
	m.G0 = b + 16432
	return g
n:
	af = Fn27951(m, L)
	a = m.M
	if af != 0 {
		ag = af
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 48
	N = 0
	goto l
o:
	*(*int32)(unsafe.Add(a, _consts[37])) = 68
	N = 0
	goto l
r:
	p = u
	q = l0
	r = O
	goto g
s:
	d = u
	c = l0
	e = O
	o = 1
	goto e
t:
	h = u
	i = l0
	j = O
	goto b
c:
	return 0
w:
	base.MemoryCopy(m, b, b+12320, aC)
	goto x
d:
	g = -1
	goto a
y:
	E = Fn27741(m, b, b+8208, 4095)
	a = m.M
	if E != -1 {
		goto O
	}
P:
	bi = Fn27955(m, b)
	a = m.M
	V = Fn27943(m, b, 47, bi+1)
	a = m.M
	if V == 0 {
		goto d
	}
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aD)
	aE = V - b
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bj == aD {
		F = aE
		goto j
	}
	bk = Fn11807(m, b, b+12320)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	if bk != 0 {
		F = aE
		goto j
	}
Q:
	bm = Fn27955(m, b)
	a = m.M
	W = Fn27943(m, b, 47, bm+1)
	a = m.M
	if W == 0 {
		goto d
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aF)
	aG = W - b
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bn == aF {
		F = aG
		goto j
	}
	bo = Fn11807(m, b, b+12320)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if bo == 0 {
		goto Q
	}
	F = aG
j:
	aH = F + 1
	goto z
O:
	if E != 0 {
		goto R
	}
S:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(E+b))) = uint8(bh)
	goto P
R:
	base.MemoryCopy(m, b, b+8208, E)
	goto S
A:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aK-1))))
	if bu == 47 {
		f = X
		goto C
	}
	goto B
D:
	aV = 0
	goto H
E:
	aT = aO
	aU = 0
	goto G
I:
	if uint32(f) < uint32(k) {
		goto T
	}
U:
	g = 0
	goto a
T:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f+b)+uint32(_consts[69]))))
	if bC != 47 {
		g = -1
		goto a
	}
	goto U
J:
	a3 = 0
	goto N
K:
	a1 = aW
	a2 = 0
	goto M
}
func Fn9291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, C, D, E, F, p, c, G, H, I, J, q, d, K, L, N int32
	var O, r, e, P, Q, R, S, s, f, T, U, V, W, t, g, X int32
	var Y, Z, aa, u, h, ab, ac, ad, ae, v, i, af, ag, ah, ai, w int32
	var j, aj, ak, al, am, x, k, an, ao, ap, aq, y, l, ar, as, at int32
	var au, z, n, av, aw, ax, ay, A, o, az, aA, aB, aC, B int32
	base.MemoryFill(m, l1, int32(0), int32(144))
	b = Fn11250(m, l0, 8427016, 3)
	a = m.M
	if b != 0 {
		goto b
	}
c:
	c = Fn11250(m, l0, 8633540, 3)
	a = m.M
	if c != 0 {
		goto d
	}
e:
	d = Fn11250(m, l0, 8854400, 4)
	a = m.M
	if d != 0 {
		goto f
	}
g:
	e = Fn11250(m, l0, 8721313, 5)
	a = m.M
	if e != 0 {
		goto h
	}
i:
	f = Fn11250(m, l0, 8889756, 3)
	a = m.M
	if f != 0 {
		goto j
	}
k:
	g = Fn11250(m, l0, 8892088, 3)
	a = m.M
	if g != 0 {
		goto l
	}
m:
	h = Fn11250(m, l0, 8427015, 4)
	a = m.M
	if h != 0 {
		goto n
	}
o:
	i = Fn11250(m, l0, 8773817, 4)
	a = m.M
	if i != 0 {
		goto p
	}
q:
	j = Fn11250(m, l0, 8819549, 5)
	a = m.M
	if j != 0 {
		goto r
	}
s:
	k = Fn11250(m, l0, 8819286, 5)
	a = m.M
	if k != 0 {
		goto t
	}
u:
	l = Fn11250(m, l0, 8819539, 5)
	a = m.M
	if l != 0 {
		goto v
	}
w:
	n = Fn11250(m, l0, 8772147, 7)
	a = m.M
	if n != 0 {
		goto x
	}
y:
	o = Fn11250(m, l0, 8533826, 6)
	a = m.M
	if o != 0 {
		goto z
	}
A:
	return
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C == 4 {
		goto B
	}
	E = Fn11633(m, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = E
C:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(p)
	goto c
B:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	p = D
	goto C
a:
	return
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G == 4 {
		goto D
	}
	I = Fn11633(m, c, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = I
E:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_s(q)
	goto e
D:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	q = H
	goto E
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K == 4 {
		goto F
	}
	N = Fn11633(m, d, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = N
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = r
	goto g
F:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	r = L
	goto G
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P == 4 {
		goto H
	}
	R = Fn11633(m, e, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = R
I:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = base.I64_extend_i32_s(s)
	goto i
H:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	s = Q
	goto I
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if T == 4 {
		goto J
	}
	V = Fn11633(m, f, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = V
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = t
	goto k
J:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	t = U
	goto K
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if X == 4 {
		goto L
	}
	Z = Fn11633(m, g, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = Z
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u
	goto m
L:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	u = Y
	goto M
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ab == 4 {
		goto N
	}
	ad = Fn11633(m, h, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = ad
O:
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = base.I64_extend_i32_s(v)
	goto o
N:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	v = ac
	goto O
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if af == 4 {
		goto P
	}
	ah = Fn11633(m, i, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = ah
Q:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = base.I64_extend_i32_s(w)
	goto q
P:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	w = ag
	goto Q
r:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aj == 4 {
		goto R
	}
	al = Fn11633(m, j, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = al
S:
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = base.I64_extend_i32_s(x)
	goto s
R:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	x = ak
	goto S
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if an == 4 {
		goto T
	}
	ap = Fn11633(m, k, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	y = ap
U:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = base.I64_extend_i32_s(y)
	goto u
T:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	y = ao
	goto U
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ar == 4 {
		goto V
	}
	at = Fn11633(m, l, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = at
W:
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = base.I64_extend_i32_s(z)
	goto w
V:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	z = as
	goto W
x:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if av == 4 {
		goto X
	}
	ax = Fn11633(m, n, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = ax
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = A
	goto y
X:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	A = aw
	goto Y
z:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if az == 4 {
		goto Z
	}
	aB = Fn11633(m, o, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	B = aB
aa:
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = base.I64_extend_i32_s(B)
	goto A
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aA
	goto aa
}
func Fn9305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, j, k, t, u, l, v, w, x, y, d, e, z, n, A int32
	var B, C, D, E, F, f, g, G, o, H, c, I, J, K, L, N int32
	var O, P, p, Q, R, S, T, U, V, q, W, r, h, X, i int32
	var Y, Z int64
	s = m.G0
	b = s - 112
	m.G0 = b
	if 6 < uint32(l2) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(1) << (uint(l2) % 32)
	if k&104 != 0 {
		goto g
	}
	if k&20 == 0 {
		goto h
	}
	d = Fn27955(m, l3)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto i
	}
j:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
b:
	Fn9297(m, j, l4, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if E == 0 {
		goto k
	}
	f = Fn27955(m, l1)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	o = g + 16
	if f != 0 {
		goto l
	}
m:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	c = Fn9460(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(J)
	Y = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(c)+23)) = Z
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = Fn10034(m, K, c, b+96, 3, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	p = P - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	Fn11796(m, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if L == -1 {
		goto n
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if r&254 != 2 {
		h = 0
		goto e
	}
	h = base.B2i32(r == 3)
e:
	Fn11796(m, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = h
f:
	m.G0 = b + 112
	return i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn9215(m, l0, l4, 8, 2, 1, 35, 8994656, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	goto f
h:
	if l2 != 1 {
		goto c
	}
	t = Fn11253(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	if l3 == 0 {
		goto b
	}
	l = b + 80
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Fn9580(m, l, 0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9580(m, l, 1, x)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	return 0
i:
	base.MemoryCopy(m, n, l3, d)
	goto j
k:
	Fn11796(m, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	goto f
l:
	base.MemoryCopy(m, o, l1, f)
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	q = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V + q
	Fn9215(m, l0, l4, 8, 2, 1, 39, 9289286, b+q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 0
	goto e
}
func Fn9513(m *base.Module) {
	a := m.M
	var j, J, b, q, k, r, d, s, K, c, L, t, u, v, e, f int32
	var N, w, O, g, x, P, y, Q, z, R, S, T, A, B, h, l int32
	var i, C, D, U, V, W, X, Y, E, Z, n, aa, ab, ac, F, G int32
	var o, H, I, ad, p, ae, af, ag, ah int32
	var ai int64
	_ = S
	j = 0
	J = m.G0
	b = J - 192
	m.G0 = b
	q = j
	k = j
	r = j
	d = j
	s = -1
e:
	if s != 1 {
		goto f
	}
	h = q
	l = k
	i = d
	C = r
g:
	if C == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[72])) = i
	E = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = E
	*(*int32)(unsafe.Add(a, _consts[74])) = h
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(Z)+160)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	n = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(n)
	Fn9437(m, 25637500)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 3
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(n)
	Fn11853(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = b + 192
	return
c:
	goto j
a:
	ac = int32(m.ExcTag)
	ai = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ac == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	return
f:
	K = *(*int32)(unsafe.Add(a, _consts[76]))
	if K != 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[76])) = 2
	L = *(*int32)(unsafe.Add(a, _consts[75]))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(L)+160)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	u = k & t
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	e = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f = Fn9485(m, e&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	w = f + 16
	if e != 0 {
		goto m
	}
n:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(O)
	g = *(*int32)(unsafe.Add(a, _consts[77]))
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	if x&128 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(u)
	Fn9438(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[77])) = f
	z = base.B2i32(c == 0)
	if c != 0 {
		goto p
	}
q:
	S = 25636280
	T = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = b + 16
	A = b + 16
	B = b + 12
	if B == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	h = c
	l = z
	i = T
	C = 0
	goto g
m:
	base.MemoryCopy(m, w, v+16, e)
	goto n
o:
	Fn27978(m, g)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn10005(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	D = 1
	U = l & D
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[78]))
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn11858(m, D, V, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
k:
	F = int32(ai)
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	H = b + 12
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if I == 0 {
		goto d
	}
	if H == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if ad == H {
		goto s
	}
	p = 0
t:
	if p != 0 {
		goto u
	}
	Fn12098(m, o, G)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p = I
	goto t
u:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+188))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+187)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+180))
	q = ae
	k = af
	r = G
	d = ag
	s = p
	goto e
}
func Fn9665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, u, e, f, L, v, w, x, l, n, y, N, z, O, A, o int32
	var B, p, C, P, D, Q, j, E, q, F, G, r, g, R, h, S int32
	var k, H, s, I, J, t, i, T, c, U, V, b, d, W int32
	K = *(*int32)(unsafe.Add(a, _consts[35]))
	u = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e != L {
		goto d
	}
	v = 16
	w = f + v
	x = u + v
	if w == x {
		goto g
	}
	if e == 0 {
		goto e
	}
	l = w
	n = x
	y = e
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[29]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[29]))))
	if z == A {
		goto i
	}
	p = z - A
f:
	if p != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	D = P - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	if C&128 != 0 {
		goto j
	}
	Fn9438(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[80]))
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 16 <= uint32(E-q) {
		goto k
	}
	F = 32
	G = E - j
	if uint32(G) <= uint32(F) {
		goto l
	}
	r = G
m:
	g = Fn9485(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[80])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + r
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 32
	h = g + 16
n:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(h))) = 275
	if l0 == 0 {
		b = h
		d = 25635608
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch S + -64 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	b = h
	d = l0 + 4
a:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	return b
d:
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 16 <= uint32(H-s) {
		goto q
	}
	I = 32
	J = H - k
	if uint32(J) <= uint32(I) {
		goto r
	}
	t = J
s:
	i = Fn9485(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[80])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + t
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 32
	c = i + 16
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 517
	if l0 != 0 {
		goto u
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch V + -64 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	b = c
	d = l1 + 4
	goto a
g:
	p = 0
	goto f
e:
	p = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto f
i:
	o = 1
	B = y - o
	if B != 0 {
		l = l + o
		n = n + o
		y = B
		goto h
	}
	goto e
j:
	Fn27978(m, f)
	a = m.M
	goto b
c:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 16
	h = q
	goto n
l:
	r = F
	goto m
p:
	b = h
	d = l0 + 20
	goto a
o:
	b = h
	d = l0 + 20
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 16
	c = s
	goto t
r:
	t = I
	goto s
u:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch U + -64 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	b = c
	d = l0 + 4
	goto a
y:
	b = c
	d = l0 + 20
	goto a
x:
	b = c
	d = l0 + 20
	goto a
w:
	b = c
	d = l1 + 20
	goto a
v:
	b = c
	d = l1 + 20
	goto a
}
func Fn9690(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, w, c, ag, d, ah, ai, x, aj, y, z, A, B, ak, al, e int32
	var C, f, am, g, an, ao, D, ap, E, F, G, H, aq, h, I, i int32
	var ar, j, as, at, J, au, K, L, N, k, av, l, O, n, aw, o int32
	var ax, ay, P, az, Q, R, S, T, p, U, q, aA, r, aB, aC, V int32
	var aD, W, X, Y, Z, s, aa, t, aE, u, aF, aG, ab, aH, ac, ad int32
	var ae, af, aI, v, aJ int32
	var aK, aL, aM, aN, aO, aP int64
	_, _, _, _, _, _ = ah, an, as, ax, aB, aF
	if l1&1 != 0 {
		goto e
	}
	if l1&2 != 0 {
		goto f
	}
	if l1&4 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = I + 8
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(ar) {
		K = i
		L = h
		N = I
		goto i
	}
	j = i
j:
	as = Fn11736(m, l0, j, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = j
	L = J
	N = au
i:
	*(*int64)(unsafe.Add(a, uint32(L+N)+16)) = 2334399943808742000
	k = K
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = k
g:
	if uint32(l2-1) < 2 {
		goto c
	}
	if l1&4096 != 0 {
		goto k
	}
	if l1&2048 != 0 {
		goto l
	}
	if l1&1024 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = aa + 12
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(aE) {
		ac = t
		ad = s
		ae = aa
		goto n
	}
	u = t
o:
	aF = Fn11736(m, l0, u, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = u
	ad = ab
	ae = aH
n:
	af = ad + ae
	aI = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = aI
	aP = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = aP
	v = ac
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = v
c:
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = w + 7
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(ag) {
		y = c
		z = b
		A = w
		goto q
	}
	d = c
r:
	ah = Fn11736(m, l0, d, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = d
	z = x
	A = aj
q:
	B = z + A
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(B)+19)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = al
	k = y
	goto b
p:
	d = 7
	goto r
a:
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = C + 10
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(am) {
		E = f
		F = e
		G = C
		goto t
	}
	g = f
u:
	an = Fn11736(m, l0, g, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = g
	F = D
	G = ap
t:
	H = F + G
	aq = int32(*(*uint16)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(H)+24)) = uint16(aq)
	aK = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = aK
	k = E
	goto b
s:
	g = 10
	goto u
h:
	j = 8
	goto j
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = O + 13
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(aw) {
		Q = n
		R = l
		S = O
		goto w
	}
	o = n
x:
	ax = Fn11736(m, l0, o, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = o
	R = P
	S = az
w:
	T = R + S
	aL = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(T)+21)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = aM
	v = Q
	goto d
v:
	o = 13
	goto x
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = U + 15
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(aA) {
		W = q
		X = p
		Y = U
		goto z
	}
	r = q
A:
	aB = Fn11736(m, l0, r, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = r
	X = V
	Y = aD
z:
	Z = X + Y
	aN = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(Z)+23)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = aO
	v = W
	goto d
y:
	r = 15
	goto A
m:
	u = 12
	goto o
}
func Fn9924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, d, P, Q, g, R, h, i, S, v, j, k, l, w, x, y int32
	var n, z, o, e, p, q, T, U, A, V, B, c, W, C, D, E int32
	var X, F, G, Y, Z, r, aa, ab, ac, f, s, t, ad, ae, H, af int32
	var I, b, ag, J, K, L, ah, N, ai, aj, ak, al, u int32
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if O != 256 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if P != 64 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Q != 6 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, _consts[35]))
	h = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if g != h {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	p = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = p + 1
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(p) < uint32(q) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = q << 2
	U = *(*int32)(unsafe.Add(a, uint32(e)+68))
	A = Fn9486(m, U, q*112)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = A
	B = A
i:
	c = B + p*28
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 184
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967295
	W = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	if l0 != 0 {
		goto j
	}
k:
	switch l2 {
	case 0, 3:
		goto l
	default:
	}
m:
	G = *(*int32)(unsafe.Add(a, _consts[91]))
	Y = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Y | 131072
	return c
d:
	return u
a:
	ai = Fn9906(m, l0, l1, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != -1 {
		u = 0
		goto d
	}
	ak = Fn9908(m, l0, l1, l2, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	u = ak
	goto d
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Z != 6 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aa != 7 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(r+19)))
	if ab^1112493127|(ac^1397506370) != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[91]))
	s = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = s + 1
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(s) < uint32(t) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = t << 2
	ae = *(*int32)(unsafe.Add(a, uint32(f)+68))
	H = Fn9486(m, ae, t*112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = H
	I = H
o:
	b = I + s*28
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 200
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	ag = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	if l0 != 0 {
		goto p
	}
q:
	switch l2 {
	case 0, 3:
		goto r
	default:
		u = b
		goto d
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != S {
		goto c
	}
	v = 16
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = g + v
	l = h + v
	w = i
s:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == y {
		goto t
	}
	o = x - y
e:
	if o != 0 {
		goto c
	}
	goto g
t:
	n = 1
	z = w - n
	if z != 0 {
		k = k + n
		l = l + n
		w = z
		goto s
	}
	o = j
	goto e
h:
	T = *(*int32)(unsafe.Add(a, uint32(e)+68))
	B = T
	goto i
b:
	return 0
j:
	C = *(*int32)(unsafe.Add(a, _consts[91]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+44))
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = D + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(E)
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	goto k
l:
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(F)
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+68))
	I = ad
	goto o
p:
	J = *(*int32)(unsafe.Add(a, _consts[91]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(L)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
	goto q
r:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(N)
	return b
}
func Fn10166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, h, I, j, J, K, c, b, g, L, n, N, O, o, P, Q int32
	var p, R, i, S, q, T, r, s, U, t, V, u, e, W, X, v int32
	var Y, w, x, Z, y, z, f, aa, A, k, ab, B, ac, C, ad, ae int32
	var D, af, ag, ah, E, ai, aj, ak, al, l, am, F, an, G, ao, ap int32
	var aq, d, ar int32
	_ = aj
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J != 6 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K != 6 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = s & U & 512
	if s&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V != 1 {
		goto d
	}
	if uint32(-25-i) < uint32(g) {
		goto h
	}
	u = g + i
	e = Fn9490(m, b, 1, u, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = X & -513
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = Y + 1
	if w != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v | t
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Z
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	d = l1
b:
	return d + 28
h:
	Fn11865(m, 1, 8663063, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ag == 0 {
		goto k
	}
	E = h
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = Fn11668(m, l0+ai, j, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if am == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aq
	goto b
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + L
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	o = 262
n:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P&64 != 0 {
		d = l1
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	p = Q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		d = l1
		goto b
	}
	Fn9438(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = l1
	goto b
m:
	o = 6
	goto n
a:
	return 0
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + S
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T&64 != 0 {
		goto o
	}
	r = 262
p:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	d = l1
	goto b
o:
	r = 6
	goto p
d:
	z = g + i
	f = Fn9485(m, z&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	A = f + 16
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto q
	}
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = ab + 1
	if B != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t | 22
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 262
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad&64 != 0 {
		d = l1
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	D = ae - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		d = l1
		goto b
	}
	Fn9438(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = l1
	goto b
i:
	x = 16
	base.MemoryCopy(m, e+g+x, c+x, w)
	goto j
q:
	base.MemoryCopy(m, A, b+16, k)
	goto r
s:
	base.MemoryCopy(m, A+k, c+16, B)
	goto t
k:
	Fn10093(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = 25636024
	goto l
}
func Fn10370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, D, c, E, i, g, u, v, F, G, b, j, H, I, k, J int32
	var K, L, d, l, N, O, h, P, Q, R, S, n, w, T, U, e int32
	var o, V, W, X, Y, Z, aa, f, ab, p, ac, ad, q, x, ae, af int32
	var ag, ah, y, ai, aj, ak, r, al, z, am, A, an, ao, ap, s, aq int32
	var B, ar, C, as, at, au int32
	_ = Z
	t = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + E
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if u&6 != 0 {
		goto j
	}
	switch u - 1 {
	case 0:
		goto k
	default:
		b = t
	case 7:
		goto l
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if H == 6 {
		goto m
	}
	k = Fn11641(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k != 0 {
		d = k
		l = k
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
	r = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if al == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aq == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ar - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return au + 56
j:
	b = l0 + g
	goto d
l:
	v = l0 + g
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if F != 0 {
		b = v
		goto d
	}
	Fn10097(m, g, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = 25636024
	goto d
k:
	b = g
	goto d
a:
	return 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(j)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+36))
	h = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, l, 2, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
	Fn10366(m, j, l, c, b, l1, l0)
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
	y = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	d = 0
	l = I
	goto f
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch Q - 10 {
	case 0:
		goto o
	default:
		e = h
	case 5:
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if V&33554431 == 0 {
		goto h
	}
	Fn10365(m, o, e, b, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = e
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + ad
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if x&65280 == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	goto c
o:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	w = n + 8
	T = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if T == 0 {
		e = w
		goto q
	}
	Fn10346(m, n, b, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = w
	goto i
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 1
	goto c
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[94])))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = e
	goto i
}
func Fn10616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, S, T, b, B, d, U, V, o, e, W, p, f, X, c, C int32
	var D, Y, q, Z, aa, ab, ac, ad, r, ae, s, af, E, ag, ah, ai int32
	var aj, F, ak, g, G, al, H, am, t, i, u, I, an, J, v, K int32
	var j, k, ao, L, ap, aq, N, w, O, x, l, P, ar, as, y, at int32
	var au, av, h, aw, ax, n, ay, az, aA, aB, aC, z, Q, A, aD, aE int32
	var aF, aG int32
	var aH int64
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + T
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = V + o&-4
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if U == W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
c:
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+36))
	y = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, P, 1, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if y == 0 {
		goto l
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if aC != 15 {
		z = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = m.G0
	m.G0 = aG + 32
	return aF + 28
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 16 <= p {
		goto m
	}
	if 0 < p {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(G) {
		goto n
	}
	t = g
o:
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	J = *(*int32)(unsafe.Add(a, uint32(u+(I|an)<<2)))
	if J == -1 {
		goto p
	}
	v = J + u
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == i {
		x = v
		goto f
	}
	j = v
	k = K
q:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ao != I {
		goto d
	}
	if k == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L != ap {
		goto d
	}
	aq = Fn27942(m, k+16, i+16, L)
	a = m.M
	if aq == 0 {
		x = j
		goto f
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto r
	}
	w = N + u
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O != i {
		j = w
		k = O
		goto q
	}
	x = w
f:
	l = x
g:
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	goto a
m:
	f = p + d
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if X == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C&7296 == 0 {
		goto h
	}
	if C&128 == 0 {
		goto s
	}
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ae == 8 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&128 != 0 {
		goto v
	}
	Fn10064(m, c, 8405026)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
h:
	F = o & 3
	if F == 0 {
		goto a
	}
	Fn10096(m, b, f, c, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
s:
	D = *(*int32)(unsafe.Add(a, _consts[95]))
	if D == 0 {
		goto x
	}
	q = D
y:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q == Z {
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aa&8 == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	ad = Fn11543(m, ac, q)
	a = m.M
	r = ad
i:
	if r != 0 {
		goto h
	}
	goto t
x:
	Y = Fn10026(m)
	a = m.M
	q = Y
	goto y
z:
	r = 1
	goto i
A:
	r = 0
	goto i
u:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if E&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	goto a
v:
	Fn10062(m, c)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto w
	}
b:
	return 0
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 == 0 {
		goto B
	}
C:
	H = Fn11278(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	t = H
	goto o
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = G - 1
	goto C
p:
	l = 0
	goto g
r:
	l = 0
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Q = o & 3
	if Q == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if A == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if aD&33554431 == 0 {
		goto a
	}
	Fn10096(m, b, z, A, Q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
l:
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+20))
	h = m.T0[av].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, P, 1, e, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if b == h {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	if aB == 0 {
		z = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ax != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if ay != 1 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(h))) = aH
	Fn9481(m, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, b, B, C, D, E, F, G, j, H, I, k, f, l, J int32
	var n, K, o, L, N, p, g, O, P, Q, c, q, R, r, s, S int32
	var T, U, t, V, W, X, Y, Z, d, aa, u, ab, v, ac, w, ad int32
	var x, y, ae, af, h, ag, z, i int32
	var ah int64
	_, _, _, _ = F, Q, S, W
	A = m.G0
	e = A - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(B)+56))
	m.T0[D].(func(*base.Module, int32, int32))(m, b, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25491588
	G = *(*int32)(unsafe.Add(a, _consts[96]))
	j = G - 1
	*(*int32)(unsafe.Add(a, _consts[96])) = j
	if j == 0 {
		goto g
	}
h:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if H == 1 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[74])) = l0
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g&134479872 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = b
b:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Z == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v == 26 {
		goto o
	}
	x = d
	y = v
p:
	if y&-1008 != 0 {
		goto c
	}
	Fn11207(m, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	if af != 0 {
		goto q
	}
	i = l1 + 28
d:
	m.G0 = e + 16
	return i
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[96])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
i:
	Fn10106(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
k:
	f = b + 48
	l = k
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if J == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	p = l - 1
	if p != 0 {
		f = f + 16
		l = p
		goto r
	}
	goto l
m:
	if g&134217728 != 0 {
		goto s
	}
t:
	if g&262144 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	goto b
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10114(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto t
u:
	Q = 25636336
	c = *(*int32)(unsafe.Add(a, _consts[99]))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[99])) = q
	ah = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, _consts[98])) = ah
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = R - c
	if r == 16384 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, _consts[100]))
	if 31 < uint32(t) {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[101]))
	if r != V {
		goto f
	}
	W = 25637460
	X = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, _consts[100])) = t + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = c
	goto b
v:
	s = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(s) <= 31 {
		goto w
	}
	Fn9438(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
w:
	S = 25637468
	T = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, _consts[103])) = s + 1
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	goto b
f:
	Fn9438(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
n:
	Fn11795(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ac&2 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = w
	y = ad
	goto p
q:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if ag == 149 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = h
	z = 25636712
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	i = z
	goto d
}
func Fn11234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, v, W, h, X, d, c, Y, Z, i, aa, w, ab, o, p, x int32
	var y, z, j, A, k, B, ac, q, ad, ae, af, ag, C, ah, b, ai int32
	var aj, ak, al, am, an, ao, D, E, e, F, G, H, r, ap, aq, ar int32
	var f, as, at, I, au, av, J, K, aw, ax, ay, az, L, N, g, O int32
	var P, Q, s, aA, aB, aC, l, aD, t, R, S, T, aE, u, U, aF int32
	var n, aG, aH int32
	var aI int64
	_ = av
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 1 {
		goto h
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[105]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 8 {
		goto i
	}
	q = c
j:
	if q == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9525(m, 3, 1, ae+16, 0, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
h:
	v = 1
	Fn9524(m, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 0
	Fn9525(m, 1, h, h, h, h)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return
	}
a:
	return
b:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if ag != 0 {
		goto l
	}
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ai != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aj == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak != 0 {
		goto c
	}
	Fn11227(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	an = am | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(an)
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ao != 0 {
		goto n
	}
	Fn10004(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
o:
	return
i:
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if i == c {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto p
	}
	z = i
q:
	j = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(j == c)
	if j == c {
		k = A
		goto d
	}
	if j != 0 {
		z = j
		goto q
	}
	k = A
d:
	B = k
r:
	if B != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[105]))
	q = ac
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if w == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+288))
	o = ab
	p = w - 1
t:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == c)
	if x == c {
		k = y
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto t
	}
	k = y
	goto d
s:
	B = 0
	goto r
k:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
l:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if D == 0 {
		f = b
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		goto u
	}
	r = E
v:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if ap != 0 {
		f = r
		goto e
	}
	aq = Fn11226(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = aq
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if as&1 != 0 {
		goto w
	}
	av = 25636344
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	K = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, _consts[74])) = K
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = J
	Fn10004(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	if ax != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[74])) = J
	Fn11227(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if L == 0 {
		l = b
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if N == 0 {
		goto z
	}
	s = N
A:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if aA != 0 {
		l = s
		goto f
	}
	aB = Fn11226(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = aB
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aD == 0 {
		goto o
	}
	t = l + 56
	R = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if R&65280 == 0 {
		n = t
		goto g
	}
	if R&255 == 10 {
		goto B
	}
	u = t
C:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aF + 1
	n = u
g:
	aI = *(*int64)(unsafe.Add(a, uint32(n)))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l1))) = aI
	return
u:
	e = D
D:
	F = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if F != 0 {
		e = F
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if G != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	r = e
	goto v
E:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G)+140)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = H
	goto F
w:
	Fn11796(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = 0
	Fn11869(m, I, 8586715, I)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
x:
	Fn11796(m, f+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 0
	goto y
z:
	g = L
G:
	O = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if O != 0 {
		g = O
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if P != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	s = g
	goto A
H:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P)+140)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = Q
	goto I
B:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	T = S + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	if aE == 0 {
		n = T
		goto g
	}
	u = T
	goto C
}
func Fn11464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, R, e, A, B, S, T, h, C, D, E, q, F, G, j, l int32
	var f, U, V, d, H, g, b, c, W, I, J, r, s, K, X, Y int32
	var Z, aa, t, L, n, ab, N, O, ac, i, o, p, u, P, ad, v int32
	var ae, af, ag, ah, Q, w, x, y, k int32
	z = 0
	R = m.G0
	e = R - 32
	m.G0 = e
	A = 8588409
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B == -2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*int16)(unsafe.Add(a, uint32(S))))
	h = int32(*(*int16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[106]))))
	if h == -953 {
		goto c
	}
	C = (0 - h) & (h >> 31)
	D = 185
	E = 11086 - h
	if D <= E {
		goto k
	}
	q = E
l:
	if q <= C {
		goto c
	}
	F = 0
	if F < h {
		goto m
	}
	G = F
n:
	j = C
	l = G << 1
	f = z
o:
	if j == 1 {
		d = f
		goto d
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(l)+uint32(_consts[107]))))
	if j != U {
		d = f
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[108]))))
	if V == 64929 {
		d = f
		goto d
	}
	if f == 4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e|4+f<<2))) = j
	d = f + 1
d:
	H = j + 1
	if H < q {
		j = H
		l = l + 2
		f = d
		goto o
	}
	switch d + 2 {
	case 0:
		k = d
		goto b
	default:
	case 2:
		goto c
	}
	g = d + 1
	switch d + 3 {
	case 0:
		k = g
		goto b
	default:
		b = g
		c = A
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	}
a:
	W = Fn27955(m, c)
	a = m.M
	I = 1
	J = W - b<<(uint(I)%32) + I
	if b <= 0 {
		goto u
	}
	r = J
	s = e
	K = b
v:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[109])))
	Z = Fn11466(m, 0, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	t = Z + r
	if r <= t {
		goto w
	}
	k = -2
b:
	m.G0 = e + 32
	return k
j:
	b = z
	c = A
	goto a
e:
	b = 1
	c = 8568410
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -2
	goto e
k:
	q = D
	goto l
m:
	G = h
	goto n
t:
	b = g
	c = 8564931
	goto a
s:
	b = g
	c = 8564991
	goto a
r:
	b = g
	c = 8565045
	goto a
q:
	b = g
	c = 8566992
	goto a
p:
	b = g
	c = 8568410
	goto a
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab < n {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 0
	o = ac
	p = c
y:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(u)
	if u != 37 {
		goto z
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ad != 115 {
		goto h
	}
	if b <= i {
		goto h
	}
	v = 2
	ae = *(*int32)(unsafe.Add(a, uint32(e+i<<(uint(v)%32))))
	af = *(*int32)(unsafe.Add(a, uint32(ae<<(uint(v)%32))+uint32(_consts[109])))
	ag = Fn11466(m, o, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	w = i + 1
	x = ag
	y = v
i:
	i = w
	o = o + x
	p = p + y
	goto y
u:
	n = J
	goto g
f:
	return 0
w:
	L = K - 1
	if L != 0 {
		r = t
		s = s + 4
		K = L
		goto v
	}
	n = t
	goto g
x:
	N = n << 1
	if N < n {
		goto A
	}
	O = N
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	k = -1
	goto b
A:
	O = 2147483647
	goto B
z:
	P = 1
	if u != 0 {
		w = i
		x = P
		y = P
		goto i
	}
	k = 0
	goto b
h:
	Q = 1
	w = i
	x = Q
	y = Q
	goto i
}
func Fn11483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, X, A, l, B, t, u, b, C, g, Y, D, E, Z, F, v int32
	var G, w, h, H, n, c, o, I, d, aa, J, K, ab, L, N, O int32
	var e, i, P, f, p, Q, R, q, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, S, an, T, ao, ap, U, V, j, r, x, y, k, aq int32
	var W, s int32
	_, _, _, _ = ac, af, ah, ak
	z = 0
	X = m.G0
	A = 16
	l = X - A
	m.G0 = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = B + A
	u = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b = t + u
	if l3 == z {
		goto j
	}
	h = t
	H = z
k:
	if uint32(b) < uint32(h) {
		k = h
		goto a
	}
	n = h
	c = h
	o = H
l:
	I = 0
	if uint32(b) <= uint32(c) {
		e = I
		i = I
		goto b
	}
	d = c
m:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aa - 10 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	}
	N = d + 1
	if N != b {
		d = N
		goto m
	}
	O = 0
	e = O
	i = O
b:
	if e != 0 {
		goto p
	}
	P = b
q:
	if l4 != 0 {
		goto r
	}
	f = e
s:
	if l1 == 0 {
		j = c
		goto c
	}
	if c == f {
		j = c
		goto c
	}
	p = 1
t:
	Q = p + c
	R = Q - 1
	if b != R {
		goto u
	}
v:
	ac = 25635608
	ad = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = ad + o
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	ae = *(*int32)(unsafe.Add(a, _consts[110]))
	af = Fn10001(m, ae, 0, 9242437, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
w:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if am == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	T = an - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
g:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	s = U
e:
	m.G0 = l + 16
	return s
j:
	if u == 0 {
		goto x
	}
	C = u
	g = t
y:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch Y - 10 {
	case 0:
		goto z
	default:
	case 3:
		goto A
	}
	v = 1
	G = C - v
	if G != 0 {
		C = G
		g = g + v
		goto y
	}
	s = v
	goto e
x:
	s = 1
	goto e
f:
	h = w + g
	H = 1
	goto k
z:
	w = 1
	goto f
A:
	D = 1
	E = g + D
	if uint32(b) <= uint32(E) {
		w = D
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if Z == 10 {
		goto B
	}
	F = 1
C:
	w = F
	goto f
B:
	F = 2
	goto C
a:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aq)
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = k - W - 16
	s = 1
	goto e
D:
	k = y
	goto a
n:
	e = d
	i = 1
	goto b
o:
	J = 1
	K = d + J
	if uint32(b) <= uint32(K) {
		e = d
		i = J
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ab == 10 {
		goto E
	}
	L = 1
F:
	e = d
	i = L
	goto b
E:
	L = 2
	goto F
p:
	P = e
	goto q
r:
	f = P
	goto s
c:
	if b == j {
		k = n
		goto a
	}
	if f != 0 {
		goto G
	}
	r = b
H:
	x = r - j
	if x != 0 {
		goto I
	}
J:
	y = x + n
	if uint32(b) < uint32(r) {
		k = y
		goto a
	}
	if f != 0 {
		n = y
		c = r
		o = o + 1
		goto l
	}
	goto D
K:
	j = V + c - 1
	goto c
h:
	V = p + 1
	if uint32(p) < uint32(l1) {
		goto L
	}
M:
	goto K
i:
	if l2 == 0 {
		goto N
	}
	if q != 9 {
		goto h
	}
O:
	ah = 25635608
	ai = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = ai + o
	aj = *(*int32)(unsafe.Add(a, _consts[110]))
	ak = Fn9980(m, aj, 8894741, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	goto w
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if q == 9 {
		goto i
	}
	if q == 32 {
		goto i
	}
	goto v
d:
	return 0
N:
	if q == 32 {
		goto O
	}
	goto h
L:
	if f != Q {
		p = V
		goto t
	}
	goto M
G:
	r = f + i
	goto H
I:
	base.MemoryCopy(m, n, j, x)
	goto J
}
func Fn11955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, n, b, aa, ab, ac, o, p, q, G, H, I, r, J, s, t int32
	var K, ad, L, N, u, c, v, d, ae, O, af, P, w, Q, j, R int32
	var x, y, e, f, S, ag, z, T, ah, U, V, A, g, B, k, ai int32
	var l, aj, W, C, ak, X, Y, D, h, E, i, al, Z, am int32
	F = l0 + l1&127<<2
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	if n != 0 {
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(Q) < 128 {
		goto e
	}
	j = Fn27977(m, 3592)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	R = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = j
	x = j
	y = R
f:
	e = x + y*28
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	f = e + 8
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	S = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y + S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	z = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(ah) <= uint32(T+l3+S) {
		goto g
	}
	k = T
h:
	if l3 != 0 {
		goto i
	}
j:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+k))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	W = 1
	C = aj + l3 + W
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(ak) <= uint32(C+l5+W) {
		goto k
	}
	i = C
l:
	if l5 != 0 {
		goto m
	}
n:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(i+l5))) = uint8(al)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	am = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = am + l5 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	return i
c:
	b = n
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa != l1 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != l3 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = 0
	if l3 == o {
		s = o
		goto b
	}
	p = ac
	q = l2
	G = l3
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if H == I {
		goto q
	}
	s = H - I
b:
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	t = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(ad) <= uint32(K+l5+1) {
		goto r
	}
	d = K
s:
	if l5 != 0 {
		goto t
	}
u:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l5))) = uint8(ae)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = af + l5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	return d
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if P != 0 {
		b = P
		goto o
	}
	goto d
q:
	r = 1
	J = G - r
	if J != 0 {
		p = p + r
		q = q + r
		G = J
		goto p
	}
	s = o
	goto b
r:
	L = 4096
	N = l5 + 1
	if uint32(N) <= uint32(L) {
		goto v
	}
	u = N
w:
	c = Fn27977(m, u+15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = c
	v = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v + u
	d = v
	goto s
v:
	u = L
	goto w
t:
	base.MemoryCopy(m, d, l4, l5)
	goto u
e:
	x = w
	y = Q
	goto f
g:
	U = 4096
	V = l3 + 1
	if uint32(V) <= uint32(U) {
		goto x
	}
	A = V
y:
	g = Fn27977(m, A+15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = g
	B = g + 12
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B + A
	k = B
	goto h
x:
	A = U
	goto y
i:
	base.MemoryCopy(m, k, l2, l3)
	goto j
k:
	X = 4096
	Y = l5 + 1
	if uint32(Y) <= uint32(X) {
		goto z
	}
	D = Y
A:
	h = Fn27977(m, D+15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = h
	E = h + 12
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D + E
	i = E
	goto l
z:
	D = X
	goto A
m:
	base.MemoryCopy(m, i, l4, l5)
	goto n
}
func Fn12206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var b, J, g, K, q, L, N, r, O, P, s, Q, R, t, S, T int32
	var u, U, V, v, W, X, Y, Z, aa, ab, c, w, ac, e, x, ad int32
	var i, j, h, y, ae, k, z, af, A, ag, B, ah, ai, C, aj, ak int32
	var D, al, am, E, an, ao, F, ap, aq, G, H, I, l, n, o, p int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, f int32
	var d int64
	b = 0
	J = m.G0
	g = J - 16
	m.G0 = g
	if l4 == b {
		goto i
	}
	if l13 == 0 {
		goto j
	}
	Z = Fn12637(m, g+12, l13, l14)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		l = b
		n = b
		o = b
		p = b
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = ab
k:
	if c == 0 {
		goto l
	}
	if l6 == 0 {
		e = b
		goto e
	}
	w = Fn12622(m, l6)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w != 0 {
		e = w
		goto e
	}
	i = c
	j = 0
f:
	G = i
	H = j
	I = 0
m:
	l = G
	n = H
	o = I
	p = 0
d:
	ar = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ar].(func(*base.Module, int32))(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[at].(func(*base.Module, int32))(m, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[av].(func(*base.Module, int32))(m, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ax].(func(*base.Module, int32))(m, p)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[az].(func(*base.Module, int32))(m, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = g + 16
	return f
i:
	if l0 == 0 {
		f = b
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		f = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s != 0 {
		goto r
	}
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto t
	}
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto v
	}
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = v
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	f = v
	goto b
n:
	L = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[L].(func(*base.Module, int32))(m, q)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto o
	}
a:
	return 0
p:
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[O].(func(*base.Module, int32))(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
r:
	Q = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[Q].(func(*base.Module, int32))(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto s
t:
	S = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[S].(func(*base.Module, int32))(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto u
v:
	U = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[U].(func(*base.Module, int32))(m, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto w
g:
	if l9 != 0 {
		goto x
	}
	k = b
y:
	if l10 != 0 {
		goto z
	}
	A = 0
A:
	if l0 == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 0 {
		goto D
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if D != 0 {
		goto F
	}
G:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto H
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ap].(func(*base.Module, int32))(m, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l12
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l11
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	f = 0
	goto b
j:
	W = *(*int32)(unsafe.Add(a, _consts[112]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, 8934241)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto k
l:
	i = 0
	j = b
	goto f
e:
	if l8 == 0 {
		h = b
		goto g
	}
	x = Fn12622(m, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x != 0 {
		h = x
		goto g
	}
	i = c
	j = e
	goto f
x:
	y = Fn12622(m, l9)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y == 0 {
		G = c
		H = e
		I = h
		goto m
	}
	k = y
	goto y
z:
	z = Fn12622(m, l10)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if z == 0 {
		l = c
		n = e
		o = h
		p = k
		goto d
	}
	A = z
	goto A
B:
	ah = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ah].(func(*base.Module, int32))(m, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
D:
	aj = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[aj].(func(*base.Module, int32))(m, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto E
F:
	al = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[al].(func(*base.Module, int32))(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto G
H:
	an = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[an].(func(*base.Module, int32))(m, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, K, L, N, e, O, b, P, j, Q, R, S, T, k, l, U int32
	var V, W, X, n, A, o, Y, B, f, p, Z, c, aa, q, ab, ac int32
	var ad, ae, r, s, af, ag, ah, ai, t, C, u, aj, D, h, d, E int32
	var F, G, H, ak, al, I, am, an, g, ao, ap, aq, v, J, ar, as int32
	var w, x, at int32
	var y, au, z, av int64
	i = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < i {
		goto g
	}
	if l1 == 0 {
		w = i
		goto c
	}
	if l0 != 0 {
		goto h
	}
	e = i
i:
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	b = m.T0[O].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		w = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if l != 0 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if A != 0 {
		goto n
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == 0 {
		goto p
	}
	f = B
	p = b
q:
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	c = m.T0[Z].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	av = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = av
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q != 0 {
		goto r
	}
s:
	s = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if s != 0 {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C != 0 {
		goto v
	}
w:
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D != 0 {
		f = D
		p = c
		goto q
	}
	x = b
d:
	at = m.G0
	m.G0 = at + 32
	return x
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = w
	goto d
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = N
	goto i
a:
	return 0
b:
	h = 0
	d = b
e:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		goto x
	}
	G = E
y:
	h = h + 1
	d = G
	goto e
j:
	if e != 0 {
		goto z
	}
	S = Fn12622(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = S
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k == 0 {
		goto b
	}
	goto k
z:
	Q = Fn12158(m, e, j, -1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = Q
	goto A
l:
	if e != 0 {
		goto B
	}
	W = Fn12622(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = W
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto b
	}
	goto m
B:
	U = Fn12158(m, e, l, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = U
	goto C
n:
	o = Fn12536(m, l0, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = b
	goto o
p:
	x = b
	goto d
r:
	if e != 0 {
		goto D
	}
	ad = Fn12622(m, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = ad
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if r == 0 {
		goto b
	}
	goto s
D:
	ab = Fn12158(m, e, q, -1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = ab
	goto E
t:
	if e != 0 {
		goto F
	}
	ah = Fn12622(m, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = ah
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	if t == 0 {
		goto b
	}
	goto u
F:
	af = Fn12158(m, e, s, -1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = af
	goto G
v:
	u = Fn12536(m, l0, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = c
	goto w
H:
	ar = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ar].(func(*base.Module, int32))(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 0
	goto c
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != 0 {
		goto J
	}
K:
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if I != 0 {
		goto L
	}
M:
	if h == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao == d {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
O:
	ap = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ap].(func(*base.Module, int32))(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if v != 0 {
		goto P
	}
	J = g
Q:
	h = h - base.B2i32(v == 0)
	d = J
	goto e
x:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F == 0 {
		goto I
	}
	G = F
	goto y
J:
	ak = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ak].(func(*base.Module, int32))(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto K
L:
	am = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[am].(func(*base.Module, int32))(m, I)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto M
f:
	goto H
N:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto O
P:
	J = v
	goto Q
}
func Fn12699(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, aG, i, aH, aI, N, O, aJ, aK, aL, aM, aN, aO, aP, aQ, b int32
	var f, aR, P, aS, aT, Q, aU, aV, l, aW, s, c, d, aX, g, aY int32
	var aZ, a0, R, a1, t, u, S, v, w, a2, a3, T, a4, U, V, W int32
	var X, x, Y, y, z, a5, a6, Z, a7, aa, ab, ac, ad, A, ae, B int32
	var C, a8, a9, af, ba, ag, ah, ai, aj, D, ak, E, F, bb, bc, al int32
	var bd, am, an, ao, ap, be, G, aq, H, I, bf, bg, ar, bh, as, at int32
	var au, av, h, aw, k, bi, j, n, o, J, bj, bk, ax, K, p, L int32
	var ay, az, aA, q, e, bl, bm, bn, bo, bp, bq, aB, aC, aD, aE, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, aF, bB, bC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aH, aJ, aL, aO, aY, bj, bl, bq, br, bu, bx, bz, bB
	r = 0
	aG = m.G0
	i = aG - 16
	m.G0 = i
	aH = Fn12586(m, l0, 1, 9298503)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if N == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		goto g
	}
	aJ = Fn12618(m, l0, O)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn12586(m, l0, 1, 9158226)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = Fn12618(m, l0, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aQ == 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 0
	if b == f {
		g = f
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aR | 32 - 99 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		g = f
	case 6:
		c = 8630554
		d = b
		goto b
	case 10:
		goto l
	case 11:
		goto m
	case 15:
		goto n
	case 16:
		goto o
	}
c:
	if g != 0 {
		goto h
	}
	aY = Fn12586(m, l0, 2, 9284093)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a0 != 0 {
		h = r
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if R == 0 {
		h = r
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if a1 != 0 {
		h = r
		goto d
	}
	t = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = 8770790
	if u != S {
		goto p
	}
q:
	W = 0
r:
	X = W
s:
	if X == 0 {
		h = t
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = 8655583
	if x != Y {
		goto t
	}
u:
	ac = 0
v:
	ad = ac
w:
	if ad == 0 {
		h = t
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = 8962234
	if A != ae {
		goto x
	}
y:
	ai = 0
z:
	aj = ai
A:
	if aj == 0 {
		h = t
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = 8826753
	if D != ak {
		goto B
	}
C:
	ao = 0
D:
	ap = ao
E:
	if ap != 0 {
		h = 0
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(be)+8))
	aq = 9004428
	if G != aq {
		goto F
	}
G:
	au = 0
H:
	av = au
I:
	h = base.B2i32(av == 0)
d:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aw != 0 {
		goto J
	}
K:
	bB = Fn12586(m, l0, 1, 9286291)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
h:
	m.G0 = i + 16
	return
a:
	return
b:
	aX = Fn12628(m, d+1, c)
	a = m.M
	g = base.B2i32(aX == 0)
	goto c
f:
	c = s
	d = b
	goto b
o:
	s = 8907443
	goto f
n:
	s = 8401880
	goto f
m:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aV&223 != 79 {
		g = f
		goto c
	}
	l = b + 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch aW | 32 - 104 {
	case 0:
		c = 8770851
		d = l
		goto b
	default:
		g = f
		goto c
	case 10:
		goto L
	case 11:
		goto M
	case 15:
		goto N
	}
l:
	s = 8829085
	goto f
k:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aT | 32 - 101 {
	case 0:
		goto O
	default:
		g = f
		goto c
	case 4:
		c = 8928131
		d = b + 1
		goto b
	}
j:
	P = b + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aS | 32 - 104 {
	case 0:
		c = 8929413
		d = P
		goto b
	default:
		g = f
		goto c
	case 7:
	}
	c = 8493571
	d = P
	goto b
O:
	Q = b + 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch aU | 32 - 99 {
	case 0:
		c = 8806962
		d = Q
		goto b
	default:
		g = f
		goto c
	case 3:
	}
	c = 8619087
	d = Q
	goto b
N:
	c = 8630371
	d = l
	goto b
M:
	c = 8867781
	d = l
	goto b
L:
	c = 8772241
	d = l
	goto b
p:
	if u == 0 {
		goto P
	}
	v = u
	w = S
Q:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[113]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[113]))))
	U = a3 - a4
	if U != 0 {
		W = U
		goto r
	}
	V = 1
	if T != 0 {
		v = v + V
		w = w + V
		goto Q
	}
	goto q
P:
	X = -1
	goto s
t:
	if x == 0 {
		goto R
	}
	y = x
	z = Y
S:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[113]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[113]))))
	aa = a6 - a7
	if aa != 0 {
		ac = aa
		goto v
	}
	ab = 1
	if Z != 0 {
		y = y + ab
		z = z + ab
		goto S
	}
	goto u
R:
	ad = -1
	goto w
x:
	if A == 0 {
		goto T
	}
	B = A
	C = ae
U:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[113]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[113]))))
	ag = a9 - ba
	if ag != 0 {
		ai = ag
		goto z
	}
	ah = 1
	if af != 0 {
		B = B + ah
		C = C + ah
		goto U
	}
	goto y
T:
	aj = -1
	goto A
B:
	if D == 0 {
		goto V
	}
	E = D
	F = ak
W:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[113]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[113]))))
	am = bc - bd
	if am != 0 {
		ao = am
		goto D
	}
	an = 1
	if al != 0 {
		E = E + an
		F = F + an
		goto W
	}
	goto C
V:
	ap = -1
	goto E
F:
	if G == 0 {
		goto X
	}
	H = G
	I = aq
Y:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[113]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[113]))))
	as = bg - bh
	if as != 0 {
		au = as
		goto H
	}
	at = 1
	if ar != 0 {
		H = H + at
		I = I + at
		goto Y
	}
	goto G
X:
	av = -1
	goto I
J:
	k = aw
Z:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch bi - 3 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
e:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aF != 0 {
		k = aF
		goto Z
	}
	goto K
ab:
	bu = Fn12586(m, l0, 1, 9272114)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = Fn12618(m, l0, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn12586(m, l0, 1, 9156674)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto e
aa:
	j = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if j == 0 {
		goto e
	}
	if h != 0 {
		goto ac
	}
	Fn12585(m, l0, j, -1, 5)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto e
ac:
	n = 0
ad:
	o = n + j
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if J != 32 {
		goto ae
	}
af:
	n = n + 1
	goto ad
ag:
	if uint32(j) < uint32(o) {
		goto ah
	}
	ax = j
ai:
	K = o
	p = ax
aj:
	L = K
	ay = p ^ -1 + K
ak:
	az = 1
	aA = ay + az
	q = L + az
	e = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 93 < uint32((e-33)&255) {
		goto al
	}
	if e&251 != 34 {
		L = q
		ay = aA
		goto ak
	}
al:
	if uint32(p) < uint32(q-1) {
		goto am
	}
an:
	if uint32((e-127)&255) <= 161 {
		goto ao
	}
	bq = base.B2i32(e == 34)
	if e == 34 {
		goto ap
	}
	aB = 5
aq:
	if e == 34 {
		goto ar
	}
	aC = 9155486
as:
	aD = aB
	aE = aC
at:
	br = Fn12586(m, l0, aD, aE)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	K = q
	p = q
	goto aj
i:
	goto ag
ae:
	if J == 11 {
		goto i
	}
	if uint32((J-14)&255) < 251 {
		goto i
	}
	goto af
ah:
	bj = Fn12586(m, l0, n, j)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ax = o
	goto ai
am:
	bl = Fn12586(m, l0, aA, p)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto an
ao:
	if e == 0 {
		goto e
	}
	bn = 37
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bp)
	aD = 3
	aE = i + 13
	goto at
ap:
	aB = 6
	goto aq
ar:
	aC = 9155422
	goto as
}
func Fn13232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, F, G, h, H, i, I, J, K, t, f, g, L, N, u int32
	var O, b, P, Q, R, j, S, T, U, k, V, W, X, n, Y, Z int32
	var o, aa, ab, v, p, l, w, x, y, q, r, d, z, ac, ad, A int32
	var s, B, C, D, ae, af, ag int32
	var e int64
	E = m.G0
	c = E - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	switch l1 {
	case 0:
		goto h
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503715
	Fn13163(m, l0, 12, 9313814, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W <= 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if Y == 4 {
		v = n
		goto g
	}
	Fn13222(m, l0, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa == 4 {
		v = o
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8813760
	Fn13163(m, l0, 11, 9313814, c+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = Fn12456(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(t)+200))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	L = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N - 1
	k = g
d:
	Fn13167(m, l0, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
c:
	u = 0
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	b = m.T0[O].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[Q].(func(*base.Module, int32))(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		k = u
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+132))
	T = *(*int32)(unsafe.Add(a, uint32(j)+128))
	Fn12202(m, S, 0, T, 12, j+136)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		k = u
		goto d
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+132))
	J = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12202(m, I, 0, J, 12, i+136)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	k = b
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8591548
	Fn13163(m, l0, 23, 9313814, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if p == 0 {
		goto b
	}
	l = p
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = w - 9
	if int32(1)<<(uint(x)%32)&8388627 != 0 {
		goto n
	}
	y = 0
o:
	if y != 0 {
		goto p
	}
	q = l
	r = w
	d = p
	z = 0
q:
	switch r & 255 {
	case 0:
		goto r
	default:
	case 9, 10, 13, 32:
		B = 1
		C = d
		goto s
	}
	if z != 0 {
		goto t
	}
	A = r
	s = d
u:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(A)
	B = 0
	C = s + 1
s:
	D = q + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	q = D
	r = ae
	d = C
	z = B
	goto q
n:
	y = base.B2i32(uint32(x) <= 23)
	goto o
p:
	l = l + 1
	goto m
r:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	goto b
t:
	ac = 32
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = ad
	s = d + 1
	goto u
}
func Fn13610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, e, P, Q, R, b, f, p, S, q, T, r, U, j, c int32
	var k, s, t, u, v, w, x, y, V, z, W, A, X, Y, B, Z int32
	var aa, ab, g, C, D, E, ac, ad, F, G, H, ae, af, I, J, K int32
	var l, n, ag, ah, ai, h, aj, ak, al, am, an, ao, o, ap, aq, L int32
	var ar, as, N, at, O int32
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = 4
	if b == i {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = S & 983047
g:
	if q == 6 {
		c = p
		goto b
	}
	if b == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = T & 983047
i:
	if r == 7 {
		c = p
		goto b
	}
	if b == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = U
k:
	if 0 <= j {
		c = j
		goto b
	}
	L = 155
l:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8986465, L, 8788371)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 0
	Fn13931(m, l0, 80, 786691, N, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
m:
	O = 0
n:
	return O
b:
	switch l1 - 18 {
	case 0, 15:
		goto o
	default:
	}
	t = f + d<<1
	u = t + f + c
	v = u + c
	w = t
	x = u
	y = e + d
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if uint32(V) < uint32(v) {
		goto q
	}
	z = 16
	if b == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = W & 983047
s:
	switch A - 6 {
	case 0:
		g = z
		goto c
	case 1:
		goto t
	default:
	}
	Z = Fn15101(m, b, 9176497)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		g = z
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	g = ab
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2228))
	if l1&1 != 0 {
		goto u
	}
	if D != 0 {
		goto v
	}
	H = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = C&-1025 | H
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	I = *(*int32)(unsafe.Add(a, uint32(af)+52))
	J = ae&-3 | int32(uint32(I)>>15)&2
	if I&131072 != 0 {
		goto x
	}
	K = J & -9
y:
	l = 1
	n = K
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1012)) = n
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+116))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+40)))
	if ai&8 != 0 {
		goto z
	}
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = 0
	ap = Fn13700(m, l0, ao, l, 3, o, o, e+w, f, e+x, c, y, d, b, g, Q, R, P, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		O = 1
		goto n
	}
	goto m
f:
	q = 0
	goto g
h:
	r = 0
	goto i
j:
	j = 0
	goto k
o:
	k = 1
	s = d + f
	v = (s + c) << (uint(k) % 32)
	w = d << (uint(k) % 32)
	x = s << (uint(k) % 32)
	y = e
	goto p
q:
	L = 177
	goto l
t:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+26)))
	if Y&3 != 0 {
		goto B
	}
	B = 16
C:
	g = B
	goto c
r:
	A = 0
	goto s
B:
	B = 8
	goto C
a:
	return 0
u:
	if D != 0 {
		goto D
	}
	E = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = C&-257 | E
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	F = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	G = ac&-2 | int32(uint32(F)>>16)&1
	if F&131072 != 0 {
		l = i
		n = G | 4
		goto d
	}
	l = i
	n = G & -5
	goto d
D:
	E = 256
	goto E
v:
	H = 1024
	goto w
x:
	K = J | 8
	goto y
z:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2776))
	if l1&1 != 0 {
		goto F
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	an = am + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(an)
e:
	goto A
F:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ak = aj + 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ak)
	Fn13321(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn14721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, r int32
	var R, S, h, T, e, U, c, V, W, X, s, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var d, t, bv, u, i, bw, f, v, g, j, k, w, x, bx, by, l int32
	var n, o, y, bz, bA, p, bB, bC, z, A, B, q, bD int32
	b = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < b {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto i
	}
	Fn14317(m, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = Fn14319(m, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = Fn14319(m, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = Fn14319(m, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, Z, aa, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = b
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, af, ag, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		d = b
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = Fn14684(m, e, al, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		d = b
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, ao, ap, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		d = b
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, au, av, c, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		d = b
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = Fn14684(m, c, c, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		d = b
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, e, c, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		d = b
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+132))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, aH, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		d = b
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aN = Fn14684(m, c, aM, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		d = b
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, h, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		d = b
		goto b
	}
	aT = Fn14684(m, e, c, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		d = b
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	aY = m.T0[aX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, aV, h, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		d = b
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+140))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, c, l4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		d = b
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+128))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, e, c, l4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		d = b
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+128))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, a8, a9, c, l4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		d = b
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = Fn14684(m, c, be, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		d = b
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, e, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		d = b
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bo = Fn14684(m, bm, bn, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		d = b
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	br = Fn14348(m, bq, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 0
	d = 1
b:
	if l4 != 0 {
		goto k
	}
c:
	B = d
l:
	q = B
d:
	bD = m.G0
	m.G0 = bD + 32
	return q
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = Fn14804(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		q = G
		goto d
	}
a:
	return 0
i:
	K = Fn14791(m, l1, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8981122, 813, 8438460)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 16, 524304, r, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = 0
	goto d
m:
	N = Fn14811(m, l0, l1, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		B = 1
		goto l
	}
	goto n
j:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8981122, 824, 8438460)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 16, 524291, s, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = b
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if t != 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	u = bv - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	f = *(*int32)(unsafe.Add(a, uint32(bw+u<<2)))
	if uint32(i) <= uint32(f) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	g = i - f
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = v - g
	j = 1
	k = (v - j) & 15
	if g&j == 0 {
		l = g
		n = k
		goto f
	}
	w = 1
	x = g - w
	if k != 0 {
		l = x
		n = k - w
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = by
	l = x
	n = 15
f:
	if i == f+j {
		goto e
	}
	o = n
	y = l
p:
	if o == 0 {
		goto q
	}
	p = o - 1
r:
	if p != 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bC
	z = 15
t:
	A = y - 2
	if A != 0 {
		o = z
		y = A
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = f
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = t - 1
	goto c
q:
	bz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bA
	p = 15
	goto r
s:
	z = p - 1
	goto t
}
func Fn15335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, ah, g, c, h, d, i, b, j int64
	var e, ai, k, l, n, o, f, p, aj, q, r, ak, s, t, u, v int64
	var w, x, y, z, al, am, A, B, C, D, an, E, F, ao, ap, G int64
	var H, aq, ar int64
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	J = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	W = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+22)))
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	c = 16777216
	h = g + c
	d = 25
	i = af<<15 | ag<<7 | ah<<23 + int64(uint64(h)>>(uint(d)%64))
	b = 33554432
	j = i + b
	e = 4227858432
	ai = i - j&e
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(ai)
	k = 13
	l = 5
	n = 21
	o = ad<<(uint(k)%64) | ae<<(uint(l)%64) | ac<<(uint(n)%64)
	f = 26
	p = o + c
	aj = o + int64(uint64(j)>>(uint(f)%64)) - p&1040187392
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(aj)
	q = aa<<12 | ab<<4 | Z<<20 + int64(uint64(p)>>(uint(d)%64))
	r = q + b
	ak = q - r&e
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(ak)
	s = 10
	t = 2
	u = 18
	v = 19
	w = U<<11 | V<<3 | T<<(uint(v)%64)
	x = w + c
	y = X<<(uint(s)%64) | Y<<(uint(t)%64) | W<<(uint(u)%64) + int64(uint64(x)>>(uint(d)%64))
	z = y + b
	al = g - h&4261412864 + int64(uint64(z)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(al)
	am = y - z&e
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(am)
	A = O<<14 | P<<6 | N<<22
	B = A + c
	C = R<<(uint(k)%64) | S<<(uint(l)%64) | Q<<(uint(n)%64) + int64(uint64(B)>>(uint(d)%64))
	D = C + b
	an = C - D&e
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(an)
	E = J<<(uint(u)%64)&33292288 | (K<<(uint(s)%64) | L<<(uint(t)%64))
	F = E + c
	ao = E + int64(uint64(r)>>(uint(f)%64)) - F&b
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(ao)
	ap = int64(uint64(D)>>(uint(f)%64)) + w - x&234881024
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(ap)
	G = I + int64(uint64(F)>>(uint(d)%64))*v
	H = G + b
	aq = A - B&2113929216 + int64(uint64(H)>>(uint(f)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(aq)
	ar = G - H&e
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(ar)
	return
}
func Fn15378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, h, k, p, B, C, D, q, E, r, F, G, s, H, f, t int32
	var i, I, J, l, K, b, u, n, d, L, N, O, o, P, c, Q int32
	var v, w, g, j, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var x, y, ad, ae, z, af, ag, e int32
	A = m.G0
	h = A - 16
	m.G0 = h
	if l4 == 2 {
		b = l3
		goto h
	}
	if l0 == 0 {
		f = l3
		goto e
	}
	k = h + 12
	if k == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C != -1 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn16077(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l3 == 0 {
		goto n
	}
	if q == l3 {
		f = l3
		goto e
	}
	r = 169
o:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8985596, r, 8626412)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 16, 102, s, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = h + 16
	return e
h:
	switch b - 1034 {
	case 0:
		goto p
	case 1:
		n = 1
		goto j
	default:
	}
	if b != 1087 {
		goto q
	}
p:
	if b != 1034 {
		goto r
	}
	u = 0
s:
	n = u
j:
	d = Fn15371(m, l5, n, 1, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto t
	}
	if l4 == 0 {
		goto u
	}
	c = Fn15373(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	if l4 == 2 {
		goto w
	}
	w = 32
	switch b - 1034 {
	case 0:
		g = w
		goto f
	case 1:
		goto x
	default:
	}
	if b == 1087 {
		g = w
		goto f
	}
	g = 57
f:
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l1, g)
c:
	ab = Fn15375(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		e = d
		goto b
	}
	x = 212
	y = 166
y:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8985596, x, 8626412)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 16, y, z, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
z:
	Fn15372(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 0
	goto b
e:
	if l1 == 0 {
		goto k
	}
	if f == 0 {
		goto k
	}
	t = 32
	switch f - 1034 {
	case 0:
		i = t
		goto g
	case 1:
		goto A
	default:
	}
	if f == 1087 {
		i = t
		goto g
	}
	i = 57
g:
	if l2 == i {
		b = f
		goto h
	}
k:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8985596, 175, 8626412)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 16, 102, l, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = l
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	goto i
m:
	r = 163
	goto o
a:
	return 0
n:
	f = q
	goto e
A:
	i = 56
	goto g
q:
	n = 3
	goto j
r:
	u = 2
	goto s
t:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8985596, 182, 8626412)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 16, 524304, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = o
	goto b
u:
	if l2 == 0 {
		e = d
		goto b
	}
	base.MemoryCopy(m, d+9, l1, l2)
	e = d
	goto b
v:
	x = 192
	y = 524304
	goto y
d:
	R = Fn16289(m, l5, c, j, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= 0 {
		goto z
	}
	if b == 1034 {
		goto B
	}
	if b != 1035 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Y = X & 252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	aa = Z | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(aa)
	goto c
C:
	j = 56
	goto d
w:
	v = 32
	switch b - 1034 {
	case 0:
		j = v
		goto d
	case 1:
		goto C
	default:
	}
	if b == 0 {
		goto c
	}
	if b == 1087 {
		j = v
		goto d
	}
	j = 57
	goto d
x:
	g = 56
	goto f
B:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = T & 248
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	W = V&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(W)
	goto c
}
func Fn15699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, A, B, o, C, i, D, E, e, F, G, p, H, j, I int32
	var J, k, f, K, L, q, N, l, O, P, g, Q, R, r, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, s, n, ad, ae, af, ag, t int32
	var u, v, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, w, as, at int32
	var au, av, x, y, z int32
	var b, aw, c, ax int64
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == h {
		i = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if B&1 != 0 {
		goto d
	}
	i = d
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14337(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		j = h
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F&2 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if G&1 != 0 {
		goto f
	}
	j = e
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14337(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == k {
		l = k
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if K&2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if L&1 != 0 {
		goto h
	}
	l = f
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14337(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		n = k
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q&2 == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if R&1 != 0 {
		goto j
	}
	n = g
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14337(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = aw
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, af, 8977171, 192)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u == 0 {
		goto l
	}
	v = Fn15855(m, u, t, 8977171, 195)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	if v != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14339(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14339(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14339(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14339(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, aq, 8977171, 41)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	w = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
m:
	x = 3
	y = 40
	z = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0+y))) = x
	return z
k:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ax
	as = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	x = av
	y = 52
	z = 1
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto k
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14339(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14339(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14339(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14339(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15841(m, ab, 8977171, 41)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	s = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	goto m
d:
	o = Fn14343(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	i = o
	goto c
a:
	return 0
f:
	p = Fn14343(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	j = p
	goto e
h:
	q = Fn14343(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	l = q
	goto g
j:
	r = Fn14343(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if r != 0 {
		n = r
		goto i
	}
	goto b
	goto b
}
func Fn16485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, h, i, o, g, p, q, f, r, s, t, u, v, d, w int32
	var b, x, y, z, A, B, C, c, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, j, k, ae, af, ag, ah, l, ai, aj, ak int32
	e = 0
	if l1 == e {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	h = n
i:
	i = Fn15787(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto j
	}
	f = i
k:
	if g == 0 {
		d = e
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 0 {
		d = e
		goto d
	}
	if f == 0 {
		d = e
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		d = e
		goto d
	}
	u = Fn15790(m, f, 0, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
d:
	if d == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn15839(m, 104, 8982497, 50)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	Fn15841(m, b, 8982497, 55)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	ak = aj | 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(ak)
	return 0
h:
	h = 0
	goto i
a:
	return 0
j:
	p = Fn15787(m, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = p
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	c = w
c:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	switch D {
	case 0:
		goto o
	case 1:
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
	case 8:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	default:
	}
b:
	c = c + 8
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	y = Fn15978(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto n
	}
	goto m
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto z
	}
A:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		goto e
	}
	return b
y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	goto b
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	c = c + 8
	goto c
w:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	c = c + 8
	goto c
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	c = c + 8
	goto c
u:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	c = c + 8
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	c = c + 8
	goto c
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	c = c + 8
	goto c
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	c = c + 8
	goto c
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	c = c + 8
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	c = c + 8
	goto c
e:
	if l1 != 0 {
		goto B
	}
g:
	Fn15841(m, b, 8982497, 39)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
C:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8982497, 241, 8695566)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 44, 116, l, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
z:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto e
	}
	goto A
B:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j - k
	if k < j {
		goto C
	}
	Fn15975(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn16933(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, X, Y, Z, aa, ab, ac, ad, G, ae, g, w, h, k, af, ag int32
	var ah, b, ai, aj, ak, al, am, i, x, l, an, ao, ap, n, H, y int32
	var o, aq, ar, as, z, I, at, au, av, p, J, K, L, c, A, e int32
	var B, d, C, D, aw, ax, ay, N, az, aA, O, aB, aC, aD, q, P int32
	var aE, aF, aG, Q, aH, R, aI, aJ, aK, aL, aM, E, r, aN, aO, aP int32
	var s, S, T, aQ, aR, aS, U, aT, aU, aV, aW, aX, V, j, F, t int32
	var aY, aZ, a0, u, f, W, a1 int32
	v = 0
	X = m.G0
	m.G0 = X - 32
	Y = m.G0
	if Y < v {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if Z != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if G == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	g = ae
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = g - 1
	k = 0
	if w == k {
		b = k
		goto e
	}
	if h < 0 {
		b = k
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if af <= h {
		b = k
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h<<2)))
	b = ah
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = h
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ai != 0 {
		p = v
		goto f
	}
	aj = Fn16729(m, b, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		p = b
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+22)))
	if am&8 != 0 {
		p = b
		goto f
	}
	if 2 <= g {
		goto q
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = H
	if b == H {
		goto r
	}
	I = b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 21
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = I
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		f = v
		goto b
	}
	p = b
f:
	if g <= 0 {
		f = 1
		goto b
	}
	J = p
	K = b
	L = h
t:
	A = J
	B = K
	C = L
	c = A
	e = B
	d = C
u:
	if c == 0 {
		goto c
	}
	D = base.B2i32(c != e)
	if D == 0 {
		goto v
	}
w:
	N = D + d
	if D == 0 {
		goto x
	}
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+132))
	O = aA & 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+133)))
	if aB&4 != 0 {
		goto z
	}
	if O == 0 {
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if aD&4 != 0 {
		goto d
	}
	q = 32
j:
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = q
	P = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, P, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		f = P
		goto b
	}
k:
	Q = Fn16834(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if Q == 0 {
		goto A
	}
	aL = Fn16958(m, e, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 0 < aL {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d
	if e == 0 {
		goto B
	}
	S = e
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = S
	T = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, T, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		f = T
		goto b
	}
c:
	U = 0
	aT = Fn16913(m, l0, e, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		f = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 1, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		f = U
		goto b
	}
	V = 1
	if d == 0 {
		f = V
		goto b
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	t = d - 1
	if F == j {
		u = j
		goto g
	}
	if t < 0 {
		u = j
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY <= t {
		u = j
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+t<<2)))
	u = a0
g:
	if j < d {
		A = e
		B = u
		C = t
		c = A
		e = B
		d = C
		goto u
	}
	f = V
b:
	W = f
D:
	a1 = m.G0
	m.G0 = a1 + 32
	return W
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, base.B2i32(aa == 0), l0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		W = base.B2i32(ac != 0)
		goto D
	}
a:
	return 0
o:
	g = -1
	goto p
q:
	i = g - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = 0
	if x == l {
		n = l
		goto h
	}
	if i < 0 {
		n = l
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an <= i {
		n = l
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+i<<2)))
	n = ap
h:
	J = b
	K = n
	L = i
	goto t
r:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = 0
	if y == o {
		z = o
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if aq <= o {
		z = o
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar+0)))
	z = as
l:
	I = z
	goto s
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+21)))
	if ax&64 == 0 {
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+133)))
	if ay&32 == 0 {
		goto c
	}
	goto w
x:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if az&16 == 0 {
		goto k
	}
	goto y
d:
	q = 0
	goto j
z:
	if O == 0 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if aC&128 != 0 {
		goto d
	}
	q = 39
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 6
	R = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, R, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto c
	}
	f = R
	goto b
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = 0
	if E == r {
		s = r
		goto i
	}
	if d < 0 {
		s = r
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN <= d {
		s = r
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+d<<2)))
	s = aP
i:
	S = s
	goto C
}
func Fn17257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, Q, b, R, i, S, r, T, U, s, t, V, W, u, v, X int32
	var Y, Z, aa, ab, ac, o, ad, w int32
	var ae, af, ag, ah, x, c, d, y, e, j, f, k, g, l, z, A int64
	var B, C, D, h, E, F, p, G, H, I, J, K, L, N, O, q int64
	var P, ai, aj int64
	n = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = Fn15488(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	w = n
e:
	m.G0 = b + 32
	return w
a:
	return 0
d:
	if 16 <= uint32(l3) {
		goto f
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	if l3 != 0 {
		goto g
	}
h:
	u = 16
	v = b + u
	X = 128
	*(*uint8)(unsafe.Add(a, uint32(v+l3))) = uint8(X)
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = 56
	y = c << (uint(d) % 64)
	e = 65280
	j = 40
	f = 16711680
	k = 24
	g = 4278190080
	l = 8
	z = c&f<<(uint(k)%64) | c&g<<(uint(l)%64)
	A = y | c&e<<(uint(j)%64) | z
	B = A | (int64(uint64(c)>>(uint(l)%64))&g | int64(uint64(c)>>(uint(k)%64))&f | (int64(uint64(c)>>(uint(j)%64))&e | int64(uint64(c)>>(uint(d)%64))))
	C = 1
	D = B << (uint(C) % 64)
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	E = h << (uint(d) % 64)
	F = 63
	p = D | int64(uint64(E)>>(uint(F)%64))
	G = 7
	H = 23
	I = 39
	J = p<<(uint(d)%64) | p&e<<(uint(j)%64) | (p&f<<(uint(k)%64) | p&g<<(uint(l)%64)) | (int64(uint64(B)>>(uint(G)%64))&g | int64(uint64(z)>>(uint(H)%64))&f | (int64(uint64(A)>>(uint(I)%64))&e | int64(uint64(D)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	K = h&f<<(uint(k)%64) | h&g<<(uint(l)%64)
	L = K | (E | h&e<<(uint(j)%64))
	N = L | (int64(uint64(h)>>(uint(l)%64))&g | int64(uint64(h)>>(uint(k)%64))&f | (int64(uint64(h)>>(uint(j)%64))&e | int64(uint64(h)>>(uint(d)%64))))
	O = N << (uint(C) % 64)
	q = O ^ y>>(uint(F)%64)&135
	P = q<<(uint(d)%64) | q&e<<(uint(j)%64) | (q&f<<(uint(k)%64) | q&g<<(uint(l)%64)) | (int64(uint64(N)>>(uint(G)%64))&g | int64(uint64(K)>>(uint(H)%64))&f | (int64(uint64(L)>>(uint(I)%64))&e | int64(uint64(O)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai ^ J
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj ^ P
	Y = Fn15491(m, i, v, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
	o = n
b:
	Fn15487(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = o
	goto e
c:
	aa = Fn15492(m, i, l1, b+12, 16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = base.B2i32(aa != 0) & base.B2i32(ac == 16)
	goto b
f:
	r = l3 - 16
	T = Fn15491(m, i, l2, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		o = n
		goto b
	}
	s = l2 + r
	ae = *(*int64)(unsafe.Add(a, uint32(s)))
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ af
	ag = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag ^ ah
	t = 16
	V = Fn15491(m, i, b+t, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		o = n
		goto b
	}
	goto c
g:
	base.MemoryCopy(m, b+16, l2, l3)
	goto h
}
func Fn18042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var r, E, b, F, G, c, H, I, J, K, L, N, O, k, P, Q int32
	var s, t, R, S, T, U, u, V, W, l, X, Y, v, Z, w, aa int32
	var ab, ac, h, i, n, ad, ae, o, af, ag, ah, x, ai, aj, ak, al int32
	var am, d, p, y, an, z, e, A, ao, ap, f, B, aq, ar, g, as int32
	var j, at, q, au, av, aw, C, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, D, aI, aJ int64
	_, _, _, _, _, _ = F, I, ab, ad, ag, al
	r = 0
	E = m.G0
	b = E - 1136
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = r
	F = Fn14963(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = Fn16141(m, b+1132, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	ab = Fn14964(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = l0
	i = l1
	n = 1
b:
	ad = Fn14963(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = h
	o = Fn14101(m, b+1132, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn14964(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if o == 0 {
		C = n
		goto d
	}
	x = b + 1124
	if x != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(b)+1124))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = Fn16076(m, b+32, 50, ak, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = b + 96
	p = b + 32
	y = 0
	if p == y {
		z = y
		goto g
	}
	an = Fn27955(m, p)
	a = m.M
	z = an
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8808780
	e = b + 12
	A = 9060949
	ao = Fn27955(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8808633
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	aA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aB
	f = b + 12
	B = 8637626
	aq = Fn27955(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8802118
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ar
	aC = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8998211
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	aE = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aF
	j = b + 12
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 8814154
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = at
	aG = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aH
	q = b + 12
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(q))) = D
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = au
	aI = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = aJ
	av = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, b+96, l3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	C = av
d:
	Fn14103(m, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	Fn15841(m, ay, 8982034, 193)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		m.G0 = b + 1136
		return C
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	I = Fn14966(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+96, 1024, b+32, 0, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	s = b + 1124
	t = b + 12
	if s != 0 {
		goto i
	}
j:
	if t != 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+1124))
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	l = Fn16168(m, T, b+96, U, V, W, b+1128, b+92, 0, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	if l != 0 {
		goto m
	}
	v = l0
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l != 0 {
		goto o
	}
	w = l1
p:
	Fn16143(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = v
	i = w
	n = base.B2i32(l != 0)
	goto b
h:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8982034, 140, 8864834)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 159, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn16143(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = l0
	i = l1
	n = k
	goto b
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(s))) = R
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	goto l
m:
	v = Y
	goto n
o:
	w = Z
	goto p
e:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	goto f
}
func Fn18653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, q, b, j, g, d, c, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, k, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, e, l, n, o, Y, p, Z, aa int32
	var f int32
	var h int64
	i = 0
	q = m.G0
	b = q - 128
	m.G0 = b
	if l0 == i {
		f = i
		goto c
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto d
	}
	g = l1
	d = j
	c = i
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch r - 100 {
	case 0:
		goto g
	default:
		e = c
	case 5:
		goto h
	case 7:
		goto i
	case 12:
		goto j
	case 15:
		goto k
	}
a:
	l = g + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = l
		d = n
		c = e
		goto f
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = Y
m:
	Z = Fn18649(m, l0, b+80, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	f = Z
c:
	m.G0 = b + 128
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	e = c
	goto a
k:
	T = Fn27948(m, 8483561, d+1)
	a = m.M
	if T != 0 {
		e = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn14960(m, 8966761, 232, 8611958)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn14961(m, 57, 252, 8908320, b - -64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	f = 0
	goto c
j:
	O = Fn27948(m, 8549525, d+1)
	a = m.M
	if O != 0 {
		e = c
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	e = c
	goto a
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if G != 101 {
		e = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if H != 121 {
		e = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if I != 0 {
		e = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn14960(m, 8966761, 208, 8611958)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn14961(m, 57, 252, 8908320, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = 0
	goto c
h:
	C = Fn27948(m, 8639589, d+1)
	a = m.M
	if C != 0 {
		e = c
		goto a
	}
	if 5 <= c {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+104+c<<2))) = g
	k = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	e = k
	goto a
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if s != 105 {
		e = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if t != 103 {
		e = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if u != 101 {
		e = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v != 115 {
		e = c
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if w != 116 {
		e = c
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if x != 0 {
		e = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
		e = c
		goto a
	}
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn14960(m, 8966761, 158, 8611958)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = 0
		goto c
	}
b:
	return 0
o:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn14960(m, 8966761, 174, 8611958)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn14961(m, 57, 126, 8546408, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	f = 0
	goto c
n:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn14960(m, 8966761, 221, 8611958)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn14961(m, 57, 252, 8908320, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = 0
	goto c
l:
	p = 0
	goto m
}
func Fn18703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, D, k, E, b, F, x, G, H, I, J, K, L, N, O, P int32
	var Q, R, l, f, S, T, U, V, c, W, y, X, z, Y, Z, aa int32
	var ab, g, h, ac, ad, ae, af, ag, ah, ai, aj, A, ak, n, o, al int32
	var e, r, B, am, an, s, ao, ap, t, aq, p, q, i, ar, as, at int32
	var u, au, av, v, aw, ax, ay, C, az, aA, w, aB, d int32
	j = 0
	D = m.G0
	k = D - 80
	m.G0 = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 1 {
		goto j
	}
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8980018, 661, 8789516)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 57, 125, A, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = k + 80
	return d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8980018, 153, 8406633)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 57, 220, u, u)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15372(m, p)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = u
	goto b
m:
	p = e
	q = e + 9
	goto e
d:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8980018, 153, 8406633)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 220, t, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	p = s
	q = t
	goto e
f:
	if r != f {
		goto n
	}
o:
	if e == 0 {
		goto p
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if an&1 != 0 {
		goto m
	}
	s = e
	goto d
c:
	Fn15372(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = 0
	r = n
	B = o
	goto f
g:
	n = f
	o = l
	goto c
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(H) < uint32(I) {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(N) < uint32(O) {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn15371(m, S, U, 0, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		s = j
		goto d
	}
	y = Fn15373(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	if f == 0 {
		goto h
	}
	if l == 0 {
		goto h
	}
	g = l
	h = f
t:
	ac = Fn18699(m, c, y, h, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		n = h
		o = g
		goto c
	}
	ae = Fn15375(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		n = h
		o = g
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ah = ag | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ah)
	e = c
	r = h
	B = g
	goto f
q:
	if l2|l4 == 0 {
		d = j
		goto b
	}
	if l2 != 0 {
		goto u
	}
v:
	x = 1
	if l4 == 0 {
		d = x
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	d = x
	goto b
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	goto v
r:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8980018, 559, 8630917)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14961(m, 57, 142, 8711399, 0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		d = j
		goto b
	}
a:
	return 0
s:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8980018, 563, 8630917)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14961(m, 57, 142, 8711420, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = j
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 66 < uint32(z) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = Fn16289(m, Y, k, z, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		n = f
		o = l
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = ab
	h = k
	goto t
n:
	Fn15844(m, r, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
p:
	s = 0
	goto d
w:
	v = 0
	if q == v {
		w = v
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = Fn18704(m, l0, l3, p, i, aw, i, q, i+9)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		w = v
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C != 0 {
		goto x
	}
y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aA
	w = 1
i:
	Fn15372(m, p)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = w
	goto b
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ar&1 != 0 {
		goto w
	}
	goto l
x:
	base.MemoryCopy(m, l1, q, C)
	goto y
}
func Fn19101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, L, j, B, d, b, k, p, q, l, n, o, r, s, N, O int32
	var P, Q, R, S, C, D, T, y, x, U, V, W, t, e, f, u int32
	var v, w, h, i, E, F, X, Y, z, Z, aa, G, ab, ac, H, ad int32
	var I, ae, af, ag, ah, ai, A, aj, J, ak, al, K, am, an, ao, ap int32
	var c int32
	g = 0
	L = m.G0
	j = L - 16
	m.G0 = j
	if l0 == g {
		goto i
	}
	if l1 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 0 {
		goto e
	}
	d = l1
	b = B
	k = g
	p = g
	q = g
	l = g
	n = g
	o = g
	r = g
	s = g
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch N - 99 {
	case 0:
		goto k
	default:
		t = k
		e = p
		f = q
		u = l
		v = n
		w = o
		h = r
		i = s
	case 8:
		goto l
	case 16:
		goto m
	case 21:
		goto n
	}
d:
	E = d + 20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		d = E
		b = F
		k = t
		p = e
		q = f
		l = u
		n = v
		o = w
		r = h
		s = i
		goto j
	}
	if i == 0 {
		goto g
	}
	X = Fn15907(m, i, l0+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto g
	}
	c = 0
b:
	m.G0 = j + 16
	return c
i:
	c = 0
	goto b
e:
	c = 1
	goto b
c:
	t = k
	e = p
	f = q
	u = l
	v = n
	w = o
	h = r
	i = s
	goto d
f:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8963720, x, 8612114)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	Fn14961(m, 57, 252, 8908320, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = 0
	goto b
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if C != 111 {
		goto o
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if D != 102 {
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	y = T
h:
	if y != 0 {
		goto c
	}
	if o == 0 {
		t = k
		e = p
		f = q
		u = l
		v = n
		w = d
		h = r
		i = d
		goto d
	}
	x = 260
	goto f
m:
	S = Fn27948(m, 8774342, b+1)
	a = m.M
	if S != 0 {
		goto c
	}
	if l == 0 {
		t = k
		e = p
		f = q
		u = d
		v = n
		w = o
		h = d
		i = s
		goto d
	}
	x = 249
	goto f
l:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if P != 101 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Q != 121 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if R != 0 {
		goto c
	}
	if n == 0 {
		t = k
		e = p
		f = d
		u = l
		v = d
		w = o
		h = r
		i = s
		goto d
	}
	x = 223
	goto f
k:
	O = Fn27948(m, 8694026, b+1)
	a = m.M
	if O != 0 {
		goto c
	}
	if k == 0 {
		t = d
		e = d
		f = q
		u = l
		v = n
		w = o
		h = r
		i = s
		goto d
	}
	x = 189
	goto f
o:
	y = 111 - C
	goto h
p:
	y = 102 - D
	goto h
a:
	return 0
g:
	if h != 0 {
		goto q
	}
r:
	if f != 0 {
		goto s
	}
t:
	if e == 0 {
		goto e
	}
	A = 0
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj != 5 {
		c = A
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 513 <= uint32(J) {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = Fn17605(m, l0+704, l0+24, an, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = A
		goto b
	}
	goto e
q:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	Z = Fn15912(m, h, j+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		c = z
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if !(2097152 <= uint32(G)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
		goto r
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8974021, 457, 8529761)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 57, 217, H, H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = z
	goto b
s:
	I = 0
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae != 5 {
		c = I
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = Fn19102(m, l0, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		c = I
		goto b
	}
	goto t
u:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8974021, 484, 8529761)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 57, 111, K, K)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = A
	goto b
}
func Fn19439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, U, q, s, V, W, t, X, u, Y, Z, v, aa, ab, ac, ad int32
	var ae, af, w, r, d, ag, ah, x, ai, l, aj, n, ak, g, e, al int32
	var h, f, am, i, an, ao, ap, aq, ar, as, y, z, j, A, B, C int32
	var o, D, E, F, at, au, av, aw, ax, G, H, k, I, J, K, p int32
	var L, N, O, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, P, aU, aV, Q, aW, R, S int32
	var aX, aY, aZ, a0, T, a1, c int32
	var a2, a3, a4, a5 int64
	b = 0
	U = m.G0
	q = U - 16
	m.G0 = q
	if l0 == b {
		c = b
		goto b
	}
	if l1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = u + 1
	if base.B2i32(0 < u) == 0 {
		c = b
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn16378(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	v = l1
g:
	aa = Fn17079(m, v, l4, q+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		c = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = -4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	ad = ac | 56
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	w = af & 61440
	if w != 4096 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 6
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = r + 48
	if d == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r+64)))
	ah = *(*int32)(unsafe.Add(a, _consts[115]))
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	a3 = *(*int64)(unsafe.Add(a, _consts[116]))
	a4 = *(*int64)(unsafe.Add(a, uint32(r+56)))
	a5 = *(*int64)(unsafe.Add(a, _consts[117]))
	x = base.B2i32(base.I64_extend_i32_u(ag^ah)|(a2^a3|(a4^a5)) == 0)
j:
	if x != 0 {
		goto e
	}
	if d == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ai
l:
	if d == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = aj
n:
	if d == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = ak
p:
	switch l - 672 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
	switch l - 1094 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if l == 64 {
		e = 23545632
		goto c
	}
	h = 0
w:
	switch n - 672 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	switch n - 1094 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if n == 64 {
		f = 23545632
		goto d
	}
	i = 0
D:
	if h == 0 {
		goto E
	}
	if i == 0 {
		goto F
	}
	y = l0 + 32
	z = 49
	j = 0
G:
	A = y + j
	B = h + j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if C == 0 {
		goto H
	}
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(C)
	o = j + 1
	if z != o {
		j = o
		goto G
	}
	D = y + o
	E = h + o
	F = z
I:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(at)
	au = Fn27955(m, E)
	a = m.M
	if 50 <= uint32(au+F) {
		goto J
	}
	G = l0 + 96
	H = 49
	k = 0
K:
	I = G + k
	J = i + k
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K == 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(K)
	p = k + 1
	if H != p {
		k = p
		goto K
	}
	L = G + p
	N = i + p
	O = H
M:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ay)
	az = Fn27955(m, N)
	a = m.M
	if 50 <= uint32(az+O) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = g
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = Fn19460(m, l0, i, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		c = b
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = Fn19461(m, l0, h, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = b
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aJ == 6 {
		goto O
	}
	R = 1
P:
	S = R
Q:
	if S == 0 {
		c = b
		goto b
	}
e:
	aX = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = base.B2i32(aX != 0)
b:
	m.G0 = q + 16
	return c
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		v = s
		goto g
	}
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8983269, 526, 8473669)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 114, t, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		c = b
		goto b
	}
a:
	return 0
R:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8983269, 605, 8473669)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 57, 178, T, T)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = b
	goto b
h:
	if w != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 1
	goto e
i:
	x = 1
	goto j
k:
	l = 64
	goto l
m:
	n = 64
	goto n
o:
	g = 20
	goto p
c:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = al
	goto w
v:
	e = 23545680
	goto c
u:
	e = 23545672
	goto c
s:
	e = 23545664
	goto c
r:
	e = 23545656
	goto c
q:
	e = 23545648
	goto c
t:
	e = 23545640
	goto c
d:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = am
	goto D
C:
	f = 23545680
	goto d
B:
	f = 23545672
	goto d
z:
	f = 23545664
	goto d
y:
	f = 23545656
	goto d
x:
	f = 23545648
	goto d
A:
	f = 23545640
	goto d
E:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8983269, 569, 8473669)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14961(m, 57, 122, 8696446, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = b
	goto b
F:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8983269, 574, 8473669)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14961(m, 57, 122, 8696483, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = b
	goto b
H:
	D = A
	E = B
	F = j
	goto I
J:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8983269, 582, 8473669)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14961(m, 57, 122, 8750817, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = b
	goto b
L:
	L = I
	N = J
	O = k
	goto M
N:
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8983269, 589, 8473669)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14961(m, 57, 122, 8750812, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = b
	goto b
O:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = Fn14336(m, aL)
	a = m.M
	aN = base.I32_div_s(aM+7, int32(8))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = Fn15111(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = Fn14336(m, aS)
	a = m.M
	P = 0
	if g < P {
		goto S
	}
	if !(aN-aP-base.B2i32(aT&7 == 1) < g) {
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = g
		S = 1
		goto Q
	}
S:
	Fn14959(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14960(m, 8983269, 224, 8516444)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 57, 112, Q, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = P
	goto P
}
func Fn19635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, u, aH, f, aI, aJ, s, ae, ar, af, as, aK, at, t, au, a8 int32
	var aL, a9, r, aM, ba, ag, ah, av, aw, aN, ax, aO, aP, v, ay, ai int32
	var b, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, w, g, d, br, h, bs, i, bt, j, k, bu, bv, bw, x, bx int32
	var by, bz, bA, y, bB, bC, bD, bE, z, bF, bG, bH, bI, A, bJ, bK int32
	var bL, bM, B, bN, bO, bP, bQ, C, bR, bS, bT, bU, D, bV, bW, bX int32
	var bY, E, bZ, b0, b1, b2, F, b3, b4, b5, b6, G, b7, b8, b9, ca int32
	var H, cb, cc, cd, ce, I, cf, cg, ch, ci, J, cj, ck, cl, cm, K int32
	var cn, co, cp, cq, L, cr, cs, ct, cu, cv, cw, az, aQ, aR, aj, aA int32
	var aS, cx, cy, aT, ak, aU, aV, al, aB, aC, aW, aD, aX, aY, N, aE int32
	var am, c, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, O, l, e, cP, n, cQ, o, cR, p, q, cS, cT, cU, P int32
	var cV, cW, cX, cY, Q, cZ, c0, c1, c2, R, c3, c4, c5, c6, S, c7 int32
	var c8, c9, da, T, db, dc, dd, de, U, df, dg, dh, di, V, dj, dk int32
	var dl, dm, W, dn, do, dp, dq, X, dr, ds, dt, du, Y, dv, dw, dx int32
	var dy, Z, dz, dA, dB, dC, aa, dD, dE, dF, dG, ab, dH, dI, dJ, dK int32
	var ac, dL, dM, dN, dO, ad, dP, dQ, dR, dS, dT, dU, aF, aZ, a0, an int32
	var aG, a1, dV, a2, dW, ao, a3, a4, ap, aq, a5, dX, a6 int32
	a7 = m.G0
	u = a7 - 16
	m.G0 = u
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aH
	if l3 != 0 {
		f = l0 + 128
		aI = 1073741824
		if uint32(aI) <= uint32(l3) {
			aJ = aI
		} else {
			aJ = l3
		}
		s = l0 + 32
		ar = l1
		as = l2
		at = l3
		au = aJ
		ae = ar
		af = as
		aK = at
		t = au
		for {
			a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			aL = 1
			a9 = m.G0
			r = a9 - 16
			m.G0 = r
			aM = u + 12
			ba = *(*int32)(unsafe.Add(a, uint32(aM)))
			ag = ba & 7
			if int32(uint32(a8)>>(uint(aL)%32))&aL != 0 {
				if t == 0 {
					ap = ag
				} else {
					ah = ag
					av = af
					aw = ae
					aN = t
					for {
						if ah == 0 {
							ax = *(*int32)(unsafe.Add(a, uint32(s)))
							aO = 16
							aP = -16711936
							v = 8
							*(*int32)(unsafe.Add(a, uint32(r)+8)) = int32(uint32((ax^base.I32_rotr(ax, aO))&aP)>>(uint(v)%32)) ^ base.I32_rotr(ax, v)
							ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
							*(*int32)(unsafe.Add(a, uint32(r)+12)) = int32(uint32((ay^base.I32_rotr(ay, aO))&aP)>>(uint(v)%32)) ^ base.I32_rotr(ay, v)
							ai = r + v
							b = l0 + 200
							bb = *(*int32)(unsafe.Add(a, uint32(f)+60))
							bc = *(*int32)(unsafe.Add(a, uint32(f)+56))
							bd = *(*int32)(unsafe.Add(a, uint32(f)+52))
							be = *(*int32)(unsafe.Add(a, uint32(f)+48))
							bf = *(*int32)(unsafe.Add(a, uint32(f)+44))
							bg = *(*int32)(unsafe.Add(a, uint32(f)+40))
							bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
							bi = *(*int32)(unsafe.Add(a, uint32(f)+32))
							bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
							bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
							bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
							bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
							bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
							bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
							bp = *(*int32)(unsafe.Add(a, uint32(f)))
							bq = *(*int32)(unsafe.Add(a, uint32(ai)))
							w = bp ^ bq
							g = 14
							d = 1020
							br = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(g)%32))&d)+1024))
							h = 22
							bs = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(h)%32))&d)))
							i = 6
							bt = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(i)%32))&d)+2048))
							j = 255
							k = 2
							bu = *(*int32)(unsafe.Add(a, uint32(b+w&j<<(uint(k)%32))+3072))
							bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
							bw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
							x = br + bs ^ bt + bu ^ (bv ^ bw)
							bx = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(g)%32))&d)+1024))
							by = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(h)%32))&d)))
							bz = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(i)%32))&d)+2048))
							bA = *(*int32)(unsafe.Add(a, uint32(b+x&j<<(uint(k)%32))+3072))
							y = bo ^ (bx + by ^ bz + bA) ^ w
							bB = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(g)%32))&d)+1024))
							bC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(h)%32))&d)))
							bD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(i)%32))&d)+2048))
							bE = *(*int32)(unsafe.Add(a, uint32(b+y&j<<(uint(k)%32))+3072))
							z = bn ^ (bB + bC ^ bD + bE) ^ x
							bF = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(g)%32))&d)+1024))
							bG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(h)%32))&d)))
							bH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(z)>>(uint(i)%32))&d)+2048))
							bI = *(*int32)(unsafe.Add(a, uint32(b+z&j<<(uint(k)%32))+3072))
							A = bm ^ (bF + bG ^ bH + bI) ^ y
							bJ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(g)%32))&d)+1024))
							bK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(h)%32))&d)))
							bL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(A)>>(uint(i)%32))&d)+2048))
							bM = *(*int32)(unsafe.Add(a, uint32(b+A&j<<(uint(k)%32))+3072))
							B = bl ^ (bJ + bK ^ bL + bM) ^ z
							bN = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(g)%32))&d)+1024))
							bO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(h)%32))&d)))
							bP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>(uint(i)%32))&d)+2048))
							bQ = *(*int32)(unsafe.Add(a, uint32(b+B&j<<(uint(k)%32))+3072))
							C = bk ^ (bN + bO ^ bP + bQ) ^ A
							bR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(g)%32))&d)+1024))
							bS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(h)%32))&d)))
							bT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>(uint(i)%32))&d)+2048))
							bU = *(*int32)(unsafe.Add(a, uint32(b+C&j<<(uint(k)%32))+3072))
							D = bj ^ (bR + bS ^ bT + bU) ^ B
							bV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(g)%32))&d)+1024))
							bW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(h)%32))&d)))
							bX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(D)>>(uint(i)%32))&d)+2048))
							bY = *(*int32)(unsafe.Add(a, uint32(b+D&j<<(uint(k)%32))+3072))
							E = bi ^ (bV + bW ^ bX + bY) ^ C
							bZ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(g)%32))&d)+1024))
							b0 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(h)%32))&d)))
							b1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>(uint(i)%32))&d)+2048))
							b2 = *(*int32)(unsafe.Add(a, uint32(b+E&j<<(uint(k)%32))+3072))
							F = bh ^ (bZ + b0 ^ b1 + b2) ^ D
							b3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(g)%32))&d)+1024))
							b4 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(h)%32))&d)))
							b5 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(F)>>(uint(i)%32))&d)+2048))
							b6 = *(*int32)(unsafe.Add(a, uint32(b+F&j<<(uint(k)%32))+3072))
							G = bg ^ (b3 + b4 ^ b5 + b6) ^ E
							b7 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(g)%32))&d)+1024))
							b8 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(h)%32))&d)))
							b9 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(G)>>(uint(i)%32))&d)+2048))
							ca = *(*int32)(unsafe.Add(a, uint32(b+G&j<<(uint(k)%32))+3072))
							H = bf ^ (b7 + b8 ^ b9 + ca) ^ F
							cb = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(H)>>(uint(g)%32))&d)+1024))
							cc = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(H)>>(uint(h)%32))&d)))
							cd = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(H)>>(uint(i)%32))&d)+2048))
							ce = *(*int32)(unsafe.Add(a, uint32(b+H&j<<(uint(k)%32))+3072))
							I = be ^ (cb + cc ^ cd + ce) ^ G
							cf = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(I)>>(uint(g)%32))&d)+1024))
							cg = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(I)>>(uint(h)%32))&d)))
							ch = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(I)>>(uint(i)%32))&d)+2048))
							ci = *(*int32)(unsafe.Add(a, uint32(b+I&j<<(uint(k)%32))+3072))
							J = bd ^ (cf + cg ^ ch + ci) ^ H
							cj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(J)>>(uint(g)%32))&d)+1024))
							ck = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(J)>>(uint(h)%32))&d)))
							cl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(J)>>(uint(i)%32))&d)+2048))
							cm = *(*int32)(unsafe.Add(a, uint32(b+J&j<<(uint(k)%32))+3072))
							K = bc ^ (cj + ck ^ cl + cm) ^ I
							cn = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(K)>>(uint(g)%32))&d)+1024))
							co = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(K)>>(uint(h)%32))&d)))
							cp = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(K)>>(uint(i)%32))&d)+2048))
							cq = *(*int32)(unsafe.Add(a, uint32(b+K&j<<(uint(k)%32))+3072))
							L = bb ^ (cn + co ^ cp + cq) ^ J
							cr = *(*int32)(unsafe.Add(a, uint32(b+L&j<<(uint(k)%32))+3072))
							cs = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(L)>>(uint(i)%32))&d)+2048))
							ct = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(L)>>(uint(g)%32))&d)+1024))
							cu = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(L)>>(uint(h)%32))&d)))
							cv = *(*int32)(unsafe.Add(a, uint32(f)+64))
							cw = *(*int32)(unsafe.Add(a, uint32(f)+68))
							*(*int32)(unsafe.Add(a, uint32(ai))) = cw ^ L
							*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cv ^ (cr + (cs ^ (cu + ct))) ^ K
							az = *(*int32)(unsafe.Add(a, uint32(r)+8))
							aQ = 16
							aR = -16711936
							aj = 8
							*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32((az^base.I32_rotr(az, aQ))&aR)>>(uint(aj)%32)) ^ base.I32_rotr(az, aj)
							aA = *(*int32)(unsafe.Add(a, uint32(r)+12))
							*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32((aA^base.I32_rotr(aA, aQ))&aR)>>(uint(aj)%32)) ^ base.I32_rotr(aA, aj)
						} else {
						}
						aS = s + ah
						cx = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
						cy = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
						aT = cx ^ cy
						*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(aT)
						*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
						ak = 1
						aU = (ah + ak) & 7
						aV = aN - ak
						if aV != 0 {
							ah = aU
							av = av + ak
							aw = aw + ak
							aN = aV
							continue
						}
						break
						break
					}
					ap = aU
				}
			} else {
				if t == 0 {
					ap = ag
				} else {
					al = ag
					aB = af
					aC = ae
					aW = t
					for {
						if al == 0 {
							aD = *(*int32)(unsafe.Add(a, uint32(s)))
							aX = 16
							aY = -16711936
							N = 8
							*(*int32)(unsafe.Add(a, uint32(r)+8)) = int32(uint32((aD^base.I32_rotr(aD, aX))&aY)>>(uint(N)%32)) ^ base.I32_rotr(aD, N)
							aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
							*(*int32)(unsafe.Add(a, uint32(r)+12)) = int32(uint32((aE^base.I32_rotr(aE, aX))&aY)>>(uint(N)%32)) ^ base.I32_rotr(aE, N)
							am = r + N
							c = l0 + 200
							cz = *(*int32)(unsafe.Add(a, uint32(f)+60))
							cA = *(*int32)(unsafe.Add(a, uint32(f)+56))
							cB = *(*int32)(unsafe.Add(a, uint32(f)+52))
							cC = *(*int32)(unsafe.Add(a, uint32(f)+48))
							cD = *(*int32)(unsafe.Add(a, uint32(f)+44))
							cE = *(*int32)(unsafe.Add(a, uint32(f)+40))
							cF = *(*int32)(unsafe.Add(a, uint32(f)+36))
							cG = *(*int32)(unsafe.Add(a, uint32(f)+32))
							cH = *(*int32)(unsafe.Add(a, uint32(f)+28))
							cI = *(*int32)(unsafe.Add(a, uint32(f)+24))
							cJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
							cK = *(*int32)(unsafe.Add(a, uint32(f)+16))
							cL = *(*int32)(unsafe.Add(a, uint32(f)+12))
							cM = *(*int32)(unsafe.Add(a, uint32(f)+8))
							cN = *(*int32)(unsafe.Add(a, uint32(f)))
							cO = *(*int32)(unsafe.Add(a, uint32(am)))
							O = cN ^ cO
							l = 14
							e = 1020
							cP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(l)%32))&e)+1024))
							n = 22
							cQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(n)%32))&e)))
							o = 6
							cR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(O)>>(uint(o)%32))&e)+2048))
							p = 255
							q = 2
							cS = *(*int32)(unsafe.Add(a, uint32(c+O&p<<(uint(q)%32))+3072))
							cT = *(*int32)(unsafe.Add(a, uint32(f)+4))
							cU = *(*int32)(unsafe.Add(a, uint32(am)+4))
							P = cP + cQ ^ cR + cS ^ (cT ^ cU)
							cV = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(l)%32))&e)+1024))
							cW = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(n)%32))&e)))
							cX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(P)>>(uint(o)%32))&e)+2048))
							cY = *(*int32)(unsafe.Add(a, uint32(c+P&p<<(uint(q)%32))+3072))
							Q = cM ^ (cV + cW ^ cX + cY) ^ O
							cZ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(l)%32))&e)+1024))
							c0 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(n)%32))&e)))
							c1 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Q)>>(uint(o)%32))&e)+2048))
							c2 = *(*int32)(unsafe.Add(a, uint32(c+Q&p<<(uint(q)%32))+3072))
							R = cL ^ (cZ + c0 ^ c1 + c2) ^ P
							c3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(l)%32))&e)+1024))
							c4 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(n)%32))&e)))
							c5 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(R)>>(uint(o)%32))&e)+2048))
							c6 = *(*int32)(unsafe.Add(a, uint32(c+R&p<<(uint(q)%32))+3072))
							S = cK ^ (c3 + c4 ^ c5 + c6) ^ Q
							c7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(l)%32))&e)+1024))
							c8 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(n)%32))&e)))
							c9 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(S)>>(uint(o)%32))&e)+2048))
							da = *(*int32)(unsafe.Add(a, uint32(c+S&p<<(uint(q)%32))+3072))
							T = cJ ^ (c7 + c8 ^ c9 + da) ^ R
							db = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(l)%32))&e)+1024))
							dc = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(n)%32))&e)))
							dd = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(o)%32))&e)+2048))
							de = *(*int32)(unsafe.Add(a, uint32(c+T&p<<(uint(q)%32))+3072))
							U = cI ^ (db + dc ^ dd + de) ^ S
							df = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(l)%32))&e)+1024))
							dg = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(n)%32))&e)))
							dh = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(U)>>(uint(o)%32))&e)+2048))
							di = *(*int32)(unsafe.Add(a, uint32(c+U&p<<(uint(q)%32))+3072))
							V = cH ^ (df + dg ^ dh + di) ^ T
							dj = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(l)%32))&e)+1024))
							dk = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(n)%32))&e)))
							dl = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(o)%32))&e)+2048))
							dm = *(*int32)(unsafe.Add(a, uint32(c+V&p<<(uint(q)%32))+3072))
							W = cG ^ (dj + dk ^ dl + dm) ^ U
							dn = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(l)%32))&e)+1024))
							do = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(n)%32))&e)))
							dp = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(W)>>(uint(o)%32))&e)+2048))
							dq = *(*int32)(unsafe.Add(a, uint32(c+W&p<<(uint(q)%32))+3072))
							X = cF ^ (dn + do ^ dp + dq) ^ V
							dr = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(l)%32))&e)+1024))
							ds = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(n)%32))&e)))
							dt = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(X)>>(uint(o)%32))&e)+2048))
							du = *(*int32)(unsafe.Add(a, uint32(c+X&p<<(uint(q)%32))+3072))
							Y = cE ^ (dr + ds ^ dt + du) ^ W
							dv = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Y)>>(uint(l)%32))&e)+1024))
							dw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Y)>>(uint(n)%32))&e)))
							dx = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Y)>>(uint(o)%32))&e)+2048))
							dy = *(*int32)(unsafe.Add(a, uint32(c+Y&p<<(uint(q)%32))+3072))
							Z = cD ^ (dv + dw ^ dx + dy) ^ X
							dz = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Z)>>(uint(l)%32))&e)+1024))
							dA = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Z)>>(uint(n)%32))&e)))
							dB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(Z)>>(uint(o)%32))&e)+2048))
							dC = *(*int32)(unsafe.Add(a, uint32(c+Z&p<<(uint(q)%32))+3072))
							aa = cC ^ (dz + dA ^ dB + dC) ^ Y
							dD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aa)>>(uint(l)%32))&e)+1024))
							dE = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aa)>>(uint(n)%32))&e)))
							dF = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aa)>>(uint(o)%32))&e)+2048))
							dG = *(*int32)(unsafe.Add(a, uint32(c+aa&p<<(uint(q)%32))+3072))
							ab = cB ^ (dD + dE ^ dF + dG) ^ Z
							dH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ab)>>(uint(l)%32))&e)+1024))
							dI = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ab)>>(uint(n)%32))&e)))
							dJ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ab)>>(uint(o)%32))&e)+2048))
							dK = *(*int32)(unsafe.Add(a, uint32(c+ab&p<<(uint(q)%32))+3072))
							ac = cA ^ (dH + dI ^ dJ + dK) ^ aa
							dL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ac)>>(uint(l)%32))&e)+1024))
							dM = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ac)>>(uint(n)%32))&e)))
							dN = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ac)>>(uint(o)%32))&e)+2048))
							dO = *(*int32)(unsafe.Add(a, uint32(c+ac&p<<(uint(q)%32))+3072))
							ad = cz ^ (dL + dM ^ dN + dO) ^ ab
							dP = *(*int32)(unsafe.Add(a, uint32(c+ad&p<<(uint(q)%32))+3072))
							dQ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ad)>>(uint(o)%32))&e)+2048))
							dR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ad)>>(uint(l)%32))&e)+1024))
							dS = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ad)>>(uint(n)%32))&e)))
							dT = *(*int32)(unsafe.Add(a, uint32(f)+64))
							dU = *(*int32)(unsafe.Add(a, uint32(f)+68))
							*(*int32)(unsafe.Add(a, uint32(am))) = dU ^ ad
							*(*int32)(unsafe.Add(a, uint32(am)+4)) = dT ^ (dP + (dQ ^ (dS + dR))) ^ ac
							aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
							aZ = 16
							a0 = -16711936
							an = 8
							*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32((aF^base.I32_rotr(aF, aZ))&a0)>>(uint(an)%32)) ^ base.I32_rotr(aF, an)
							aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
							*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32((aG^base.I32_rotr(aG, aZ))&a0)>>(uint(an)%32)) ^ base.I32_rotr(aG, an)
						} else {
						}
						a1 = s + al
						dV = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
						a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
						*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a2)
						dW = a2 ^ dV
						*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(dW)
						ao = 1
						a3 = (al + ao) & 7
						a4 = aW - ao
						if a4 != 0 {
							al = a3
							aB = aB + ao
							aC = aC + ao
							aW = a4
							continue
						}
						break
						break
					}
					ap = a3
				}
			}
			*(*int32)(unsafe.Add(a, uint32(aM))) = ap
			m.G0 = r + 16
			aq = aK - t
			if uint32(aq) < uint32(t) {
				a5 = aq
			} else {
				a5 = t
			}
			if aq != 0 {
				ar = ae + t
				as = af + t
				at = aq
				au = a5
				ae = ar
				af = as
				aK = at
				t = au
				continue
			}
			break
			break
		}
		dX = *(*int32)(unsafe.Add(a, uint32(u)+12))
		a6 = dX
	} else {
		a6 = aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a6
	m.G0 = u + 16
	return 1
}
func Fn19650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, u, aV, b, aW, aX, s, x, aB, y, aC, aY, aD, t, aE, bS int32
	var aZ, bT, e, a0, bU, z, A, aF, aG, a1, aH, a2, a3, v, aI, B int32
	var bV, bW, bX, bY, bZ, a4, b0, b1, C, f, g, b2, h, c, b3, i int32
	var b4, j, b5, a5, b6, b7, D, b8, b9, ca, cb, a6, cc, E, cd, ce int32
	var cf, cg, a7, ch, ci, F, cj, ck, cl, cm, a8, cn, co, G, cp, cq int32
	var cr, cs, a9, ct, H, cu, cv, cw, cx, ba, cy, cz, I, cA, cB, cC int32
	var cD, bb, cE, cF, J, cG, cH, cI, cJ, bc, cK, K, cL, cM, cN, cO int32
	var bd, cP, cQ, L, cR, cS, cT, cU, be, cV, cW, N, cX, cY, cZ, c0 int32
	var aJ, c1, O, c2, c3, c4, c5, aK, c6, c7, c8, c9, P, Q, R, da int32
	var S, k, db, T, dc, U, dd, bf, de, df, V, dg, dh, di, dj, bg int32
	var dk, W, dl, dm, dn, do, bh, dp, dq, X, dr, ds, dt, du, bi, bj int32
	var aL, bk, bl, Y, aM, bm, dv, dw, bn, Z, bo, bp, aa, aN, aO, bq int32
	var aP, br, bs, w, aQ, ab, dx, dy, dz, dA, dB, bt, dC, dD, ac, l int32
	var n, dE, o, d, dF, p, dG, q, dH, bu, dI, dJ, ad, dK, dL, dM int32
	var dN, bv, dO, ae, dP, dQ, dR, dS, bw, dT, dU, af, dV, dW, dX, dY int32
	var bx, dZ, d0, ag, d1, d2, d3, d4, by, d5, ah, d6, d7, d8, d9, bz int32
	var ea, eb, ai, ec, ed, ee, ef, bA, eg, eh, aj, ei, ej, ek, el, bB int32
	var em, ak, en, eo, ep, eq, bC, er, es, al, et, eu, ev, ew, bD, ex int32
	var ey, am, ez, eA, eB, eC, aR, eD, an, eE, eF, eG, eH, aS, eI, eJ int32
	var eK, eL, ao, ap, aq, eM, ar, r, eN, as, eO, at, eP, bE, eQ, eR int32
	var au, eS, eT, eU, eV, bF, eW, av, eX, eY, eZ, e0, bG, e1, e2, aw int32
	var e3, e4, e5, e6, bH, bI, aT, bJ, bK, ax, aU, bL, e7, bM, e8, ay int32
	var bN, bO, az, aA, bP, e9, bQ int32
	bR = m.G0
	u = bR - 16
	m.G0 = u
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aV
	if l3 != 0 {
		b = l0 + 128
		aW = 1073741824
		if uint32(aW) <= uint32(l3) {
			aX = aW
		} else {
			aX = l3
		}
		s = l0 + 32
		aB = l1
		aC = l2
		aD = l3
		aE = aX
		x = aB
		y = aC
		aY = aD
		t = aE
		for {
			bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			aZ = 1
			bT = m.G0
			e = bT - 16
			m.G0 = e
			a0 = u + 12
			bU = *(*int32)(unsafe.Add(a, uint32(a0)))
			z = bU & 7
			if int32(uint32(bS)>>(uint(aZ)%32))&aZ != 0 {
				if t == 0 {
					az = z
				} else {
					A = z
					aF = y
					aG = x
					a1 = t
					for {
						if A == 0 {
							aH = *(*int32)(unsafe.Add(a, uint32(s)))
							a2 = 16
							a3 = -16711936
							v = 8
							*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((aH^base.I32_rotr(aH, a2))&a3)>>(uint(v)%32)) ^ base.I32_rotr(aH, v)
							aI = *(*int32)(unsafe.Add(a, uint32(s)+4))
							*(*int32)(unsafe.Add(a, uint32(e)+12)) = int32(uint32((aI^base.I32_rotr(aI, a2))&a3)>>(uint(v)%32)) ^ base.I32_rotr(aI, v)
							B = e + v
							bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
							bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
							bX = *(*int32)(unsafe.Add(a, uint32(b)+40))
							bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
							bZ = *(*int32)(unsafe.Add(a, uint32(B)))
							a4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
							b0 = *(*int32)(unsafe.Add(a, uint32(b)))
							b1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
							C = base.I32_rotl(a4+b0, b1)
							f = 255
							g = 2
							b2 = *(*int32)(unsafe.Add(a, uint32(C&f<<(uint(g)%32))+uint32(_consts[118])))
							h = 6
							c = 1020
							b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&c)+uint32(_consts[119])))
							i = 22
							b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32))&c)+uint32(_consts[120])))
							j = 14
							b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(j)%32))&c)+uint32(_consts[121])))
							a5 = bZ ^ (b2 ^ b3 - b4 + b5)
							b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
							b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
							D = base.I32_rotl(a5^b6, b7)
							b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(j)%32))&c)+uint32(_consts[121])))
							b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(i)%32))&c)+uint32(_consts[120])))
							ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&c)+uint32(_consts[119])))
							cb = *(*int32)(unsafe.Add(a, uint32(D&f<<(uint(g)%32))+uint32(_consts[118])))
							a6 = b8 ^ (b9 + (ca - cb)) ^ a4
							cc = *(*int32)(unsafe.Add(a, uint32(b)+20))
							E = base.I32_rotl(bY-a6, cc)
							cd = *(*int32)(unsafe.Add(a, uint32(E&f<<(uint(g)%32))+uint32(_consts[118])))
							ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(h)%32))&c)+uint32(_consts[119])))
							cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(i)%32))&c)+uint32(_consts[120])))
							cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(j)%32))&c)+uint32(_consts[121])))
							a7 = cd + ce ^ cf - cg ^ a5
							ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
							ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
							F = base.I32_rotl(a7+ch, ci)
							cj = *(*int32)(unsafe.Add(a, uint32(F&f<<(uint(g)%32))+uint32(_consts[118])))
							ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(h)%32))&c)+uint32(_consts[119])))
							cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(i)%32))&c)+uint32(_consts[120])))
							cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(j)%32))&c)+uint32(_consts[121])))
							a8 = cj ^ ck - cl + cm ^ a6
							cn = *(*int32)(unsafe.Add(a, uint32(b)+32))
							co = *(*int32)(unsafe.Add(a, uint32(b)+36))
							G = base.I32_rotl(a8^cn, co)
							cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(j)%32))&c)+uint32(_consts[121])))
							cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&c)+uint32(_consts[120])))
							cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(h)%32))&c)+uint32(_consts[119])))
							cs = *(*int32)(unsafe.Add(a, uint32(G&f<<(uint(g)%32))+uint32(_consts[118])))
							a9 = cp ^ (cq + (cr - cs)) ^ a7
							ct = *(*int32)(unsafe.Add(a, uint32(b)+44))
							H = base.I32_rotl(bX-a9, ct)
							cu = *(*int32)(unsafe.Add(a, uint32(H&f<<(uint(g)%32))+uint32(_consts[118])))
							cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(h)%32))&c)+uint32(_consts[119])))
							cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(i)%32))&c)+uint32(_consts[120])))
							cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(j)%32))&c)+uint32(_consts[121])))
							ba = cu + cv ^ cw - cx ^ a8
							cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
							cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
							I = base.I32_rotl(ba+cy, cz)
							cA = *(*int32)(unsafe.Add(a, uint32(I&f<<(uint(g)%32))+uint32(_consts[118])))
							cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(h)%32))&c)+uint32(_consts[119])))
							cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(i)%32))&c)+uint32(_consts[120])))
							cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(j)%32))&c)+uint32(_consts[121])))
							bb = cA ^ cB - cC + cD ^ a9
							cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
							cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
							J = base.I32_rotl(bb^cE, cF)
							cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(j)%32))&c)+uint32(_consts[121])))
							cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(i)%32))&c)+uint32(_consts[120])))
							cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(h)%32))&c)+uint32(_consts[119])))
							cJ = *(*int32)(unsafe.Add(a, uint32(J&f<<(uint(g)%32))+uint32(_consts[118])))
							bc = cG ^ (cH + (cI - cJ)) ^ ba
							cK = *(*int32)(unsafe.Add(a, uint32(b)+68))
							K = base.I32_rotl(bW-bc, cK)
							cL = *(*int32)(unsafe.Add(a, uint32(K&f<<(uint(g)%32))+uint32(_consts[118])))
							cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(h)%32))&c)+uint32(_consts[119])))
							cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(i)%32))&c)+uint32(_consts[120])))
							cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(j)%32))&c)+uint32(_consts[121])))
							bd = cL + cM ^ cN - cO ^ bb
							cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
							cQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
							L = base.I32_rotl(bd+cP, cQ)
							cR = *(*int32)(unsafe.Add(a, uint32(L&f<<(uint(g)%32))+uint32(_consts[118])))
							cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(h)%32))&c)+uint32(_consts[119])))
							cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(i)%32))&c)+uint32(_consts[120])))
							cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(j)%32))&c)+uint32(_consts[121])))
							be = cR ^ cS - cT + cU ^ bc
							cV = *(*int32)(unsafe.Add(a, uint32(b)+80))
							cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
							N = base.I32_rotl(be^cV, cW)
							cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(j)%32))&c)+uint32(_consts[121])))
							cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(i)%32))&c)+uint32(_consts[120])))
							cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(h)%32))&c)+uint32(_consts[119])))
							c0 = *(*int32)(unsafe.Add(a, uint32(N&f<<(uint(g)%32))+uint32(_consts[118])))
							aJ = cX ^ (cY + (cZ - c0)) ^ bd
							c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
							O = base.I32_rotl(bV-aJ, c1)
							c2 = *(*int32)(unsafe.Add(a, uint32(O&f<<(uint(g)%32))+uint32(_consts[118])))
							c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(h)%32))&c)+uint32(_consts[119])))
							c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(i)%32))&c)+uint32(_consts[120])))
							c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(j)%32))&c)+uint32(_consts[121])))
							aK = c2 + c3 ^ c4 - c5 ^ be
							c6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
							if c6 != 0 {
								bi = aJ
								bj = aK
							} else {
								c7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
								c8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
								c9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
								P = base.I32_rotl(c8+aK, c9)
								Q = 255
								R = 2
								da = *(*int32)(unsafe.Add(a, uint32(P&Q<<(uint(R)%32))+uint32(_consts[118])))
								S = 6
								k = 1020
								db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&k)+uint32(_consts[119])))
								T = 22
								dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(T)%32))&k)+uint32(_consts[120])))
								U = 14
								dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&k)+uint32(_consts[121])))
								bf = da ^ db - dc + dd ^ aJ
								de = *(*int32)(unsafe.Add(a, uint32(b)+104))
								df = *(*int32)(unsafe.Add(a, uint32(b)+108))
								V = base.I32_rotl(bf^de, df)
								dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&k)+uint32(_consts[121])))
								dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(T)%32))&k)+uint32(_consts[120])))
								di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&k)+uint32(_consts[119])))
								dj = *(*int32)(unsafe.Add(a, uint32(V&Q<<(uint(R)%32))+uint32(_consts[118])))
								bg = dg ^ (dh + (di - dj)) ^ aK
								dk = *(*int32)(unsafe.Add(a, uint32(b)+116))
								W = base.I32_rotl(c7-bg, dk)
								dl = *(*int32)(unsafe.Add(a, uint32(W&Q<<(uint(R)%32))+uint32(_consts[118])))
								dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(S)%32))&k)+uint32(_consts[119])))
								dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&k)+uint32(_consts[120])))
								do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(U)%32))&k)+uint32(_consts[121])))
								bh = dl + dm ^ dn - do ^ bf
								dp = *(*int32)(unsafe.Add(a, uint32(b)+120))
								dq = *(*int32)(unsafe.Add(a, uint32(b)+124))
								X = base.I32_rotl(bh+dp, dq)
								dr = *(*int32)(unsafe.Add(a, uint32(X&Q<<(uint(R)%32))+uint32(_consts[118])))
								ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(S)%32))&k)+uint32(_consts[119])))
								dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(T)%32))&k)+uint32(_consts[120])))
								du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(U)%32))&k)+uint32(_consts[121])))
								bi = bh
								bj = dr ^ ds - dt + du ^ bg
							}
							*(*int32)(unsafe.Add(a, uint32(B))) = bj
							*(*int32)(unsafe.Add(a, uint32(B)+4)) = bi
							aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
							bk = 16
							bl = -16711936
							Y = 8
							*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32((aL^base.I32_rotr(aL, bk))&bl)>>(uint(Y)%32)) ^ base.I32_rotr(aL, Y)
							aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
							*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32((aM^base.I32_rotr(aM, bk))&bl)>>(uint(Y)%32)) ^ base.I32_rotr(aM, Y)
						} else {
						}
						bm = s + A
						dv = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
						dw = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
						bn = dv ^ dw
						*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bn)
						*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bn)
						Z = 1
						bo = (A + Z) & 7
						bp = a1 - Z
						if bp != 0 {
							A = bo
							aF = aF + Z
							aG = aG + Z
							a1 = bp
							continue
						}
						break
						break
					}
					az = bo
				}
			} else {
				if t == 0 {
					az = z
				} else {
					aa = z
					aN = y
					aO = x
					bq = t
					for {
						if aa == 0 {
							aP = *(*int32)(unsafe.Add(a, uint32(s)))
							br = 16
							bs = -16711936
							w = 8
							*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32((aP^base.I32_rotr(aP, br))&bs)>>(uint(w)%32)) ^ base.I32_rotr(aP, w)
							aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
							*(*int32)(unsafe.Add(a, uint32(e)+12)) = int32(uint32((aQ^base.I32_rotr(aQ, br))&bs)>>(uint(w)%32)) ^ base.I32_rotr(aQ, w)
							ab = e + w
							dx = *(*int32)(unsafe.Add(a, uint32(b)+88))
							dy = *(*int32)(unsafe.Add(a, uint32(b)+64))
							dz = *(*int32)(unsafe.Add(a, uint32(b)+40))
							dA = *(*int32)(unsafe.Add(a, uint32(b)+16))
							dB = *(*int32)(unsafe.Add(a, uint32(ab)))
							bt = *(*int32)(unsafe.Add(a, uint32(ab)+4))
							dC = *(*int32)(unsafe.Add(a, uint32(b)))
							dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
							ac = base.I32_rotl(bt+dC, dD)
							l = 255
							n = 2
							dE = *(*int32)(unsafe.Add(a, uint32(ac&l<<(uint(n)%32))+uint32(_consts[118])))
							o = 6
							d = 1020
							dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(o)%32))&d)+uint32(_consts[119])))
							p = 22
							dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(p)%32))&d)+uint32(_consts[120])))
							q = 14
							dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(q)%32))&d)+uint32(_consts[121])))
							bu = dB ^ (dE ^ dF - dG + dH)
							dI = *(*int32)(unsafe.Add(a, uint32(b)+8))
							dJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
							ad = base.I32_rotl(bu^dI, dJ)
							dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(q)%32))&d)+uint32(_consts[121])))
							dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(p)%32))&d)+uint32(_consts[120])))
							dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(o)%32))&d)+uint32(_consts[119])))
							dN = *(*int32)(unsafe.Add(a, uint32(ad&l<<(uint(n)%32))+uint32(_consts[118])))
							bv = dK ^ (dL + (dM - dN)) ^ bt
							dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
							ae = base.I32_rotl(dA-bv, dO)
							dP = *(*int32)(unsafe.Add(a, uint32(ae&l<<(uint(n)%32))+uint32(_consts[118])))
							dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(o)%32))&d)+uint32(_consts[119])))
							dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(p)%32))&d)+uint32(_consts[120])))
							dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(q)%32))&d)+uint32(_consts[121])))
							bw = dP + dQ ^ dR - dS ^ bu
							dT = *(*int32)(unsafe.Add(a, uint32(b)+24))
							dU = *(*int32)(unsafe.Add(a, uint32(b)+28))
							af = base.I32_rotl(bw+dT, dU)
							dV = *(*int32)(unsafe.Add(a, uint32(af&l<<(uint(n)%32))+uint32(_consts[118])))
							dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(o)%32))&d)+uint32(_consts[119])))
							dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(p)%32))&d)+uint32(_consts[120])))
							dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(q)%32))&d)+uint32(_consts[121])))
							bx = dV ^ dW - dX + dY ^ bv
							dZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
							d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
							ag = base.I32_rotl(bx^dZ, d0)
							d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(q)%32))&d)+uint32(_consts[121])))
							d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(p)%32))&d)+uint32(_consts[120])))
							d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(o)%32))&d)+uint32(_consts[119])))
							d4 = *(*int32)(unsafe.Add(a, uint32(ag&l<<(uint(n)%32))+uint32(_consts[118])))
							by = d1 ^ (d2 + (d3 - d4)) ^ bw
							d5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
							ah = base.I32_rotl(dz-by, d5)
							d6 = *(*int32)(unsafe.Add(a, uint32(ah&l<<(uint(n)%32))+uint32(_consts[118])))
							d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(o)%32))&d)+uint32(_consts[119])))
							d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(p)%32))&d)+uint32(_consts[120])))
							d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(q)%32))&d)+uint32(_consts[121])))
							bz = d6 + d7 ^ d8 - d9 ^ bx
							ea = *(*int32)(unsafe.Add(a, uint32(b)+48))
							eb = *(*int32)(unsafe.Add(a, uint32(b)+52))
							ai = base.I32_rotl(bz+ea, eb)
							ec = *(*int32)(unsafe.Add(a, uint32(ai&l<<(uint(n)%32))+uint32(_consts[118])))
							ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(o)%32))&d)+uint32(_consts[119])))
							ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(p)%32))&d)+uint32(_consts[120])))
							ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(q)%32))&d)+uint32(_consts[121])))
							bA = ec ^ ed - ee + ef ^ by
							eg = *(*int32)(unsafe.Add(a, uint32(b)+56))
							eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
							aj = base.I32_rotl(bA^eg, eh)
							ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(q)%32))&d)+uint32(_consts[121])))
							ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(p)%32))&d)+uint32(_consts[120])))
							ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(o)%32))&d)+uint32(_consts[119])))
							el = *(*int32)(unsafe.Add(a, uint32(aj&l<<(uint(n)%32))+uint32(_consts[118])))
							bB = ei ^ (ej + (ek - el)) ^ bz
							em = *(*int32)(unsafe.Add(a, uint32(b)+68))
							ak = base.I32_rotl(dy-bB, em)
							en = *(*int32)(unsafe.Add(a, uint32(ak&l<<(uint(n)%32))+uint32(_consts[118])))
							eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(o)%32))&d)+uint32(_consts[119])))
							ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(p)%32))&d)+uint32(_consts[120])))
							eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(q)%32))&d)+uint32(_consts[121])))
							bC = en + eo ^ ep - eq ^ bA
							er = *(*int32)(unsafe.Add(a, uint32(b)+72))
							es = *(*int32)(unsafe.Add(a, uint32(b)+76))
							al = base.I32_rotl(bC+er, es)
							et = *(*int32)(unsafe.Add(a, uint32(al&l<<(uint(n)%32))+uint32(_consts[118])))
							eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(o)%32))&d)+uint32(_consts[119])))
							ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(p)%32))&d)+uint32(_consts[120])))
							ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(q)%32))&d)+uint32(_consts[121])))
							bD = et ^ eu - ev + ew ^ bB
							ex = *(*int32)(unsafe.Add(a, uint32(b)+80))
							ey = *(*int32)(unsafe.Add(a, uint32(b)+84))
							am = base.I32_rotl(bD^ex, ey)
							ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(q)%32))&d)+uint32(_consts[121])))
							eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(p)%32))&d)+uint32(_consts[120])))
							eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(o)%32))&d)+uint32(_consts[119])))
							eC = *(*int32)(unsafe.Add(a, uint32(am&l<<(uint(n)%32))+uint32(_consts[118])))
							aR = ez ^ (eA + (eB - eC)) ^ bC
							eD = *(*int32)(unsafe.Add(a, uint32(b)+92))
							an = base.I32_rotl(dx-aR, eD)
							eE = *(*int32)(unsafe.Add(a, uint32(an&l<<(uint(n)%32))+uint32(_consts[118])))
							eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(o)%32))&d)+uint32(_consts[119])))
							eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(p)%32))&d)+uint32(_consts[120])))
							eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(q)%32))&d)+uint32(_consts[121])))
							aS = eE + eF ^ eG - eH ^ bD
							eI = *(*int32)(unsafe.Add(a, uint32(b)+128))
							if eI != 0 {
								bH = aR
								bI = aS
							} else {
								eJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
								eK = *(*int32)(unsafe.Add(a, uint32(b)+96))
								eL = *(*int32)(unsafe.Add(a, uint32(b)+100))
								ao = base.I32_rotl(eK+aS, eL)
								ap = 255
								aq = 2
								eM = *(*int32)(unsafe.Add(a, uint32(ao&ap<<(uint(aq)%32))+uint32(_consts[118])))
								ar = 6
								r = 1020
								eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ar)%32))&r)+uint32(_consts[119])))
								as = 22
								eO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(as)%32))&r)+uint32(_consts[120])))
								at = 14
								eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(at)%32))&r)+uint32(_consts[121])))
								bE = eM ^ eN - eO + eP ^ aR
								eQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
								eR = *(*int32)(unsafe.Add(a, uint32(b)+108))
								au = base.I32_rotl(bE^eQ, eR)
								eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(at)%32))&r)+uint32(_consts[121])))
								eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(as)%32))&r)+uint32(_consts[120])))
								eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ar)%32))&r)+uint32(_consts[119])))
								eV = *(*int32)(unsafe.Add(a, uint32(au&ap<<(uint(aq)%32))+uint32(_consts[118])))
								bF = eS ^ (eT + (eU - eV)) ^ aS
								eW = *(*int32)(unsafe.Add(a, uint32(b)+116))
								av = base.I32_rotl(eJ-bF, eW)
								eX = *(*int32)(unsafe.Add(a, uint32(av&ap<<(uint(aq)%32))+uint32(_consts[118])))
								eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(ar)%32))&r)+uint32(_consts[119])))
								eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(as)%32))&r)+uint32(_consts[120])))
								e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(at)%32))&r)+uint32(_consts[121])))
								bG = eX + eY ^ eZ - e0 ^ bE
								e1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
								e2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
								aw = base.I32_rotl(bG+e1, e2)
								e3 = *(*int32)(unsafe.Add(a, uint32(aw&ap<<(uint(aq)%32))+uint32(_consts[118])))
								e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ar)%32))&r)+uint32(_consts[119])))
								e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(as)%32))&r)+uint32(_consts[120])))
								e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(at)%32))&r)+uint32(_consts[121])))
								bH = bG
								bI = e3 ^ e4 - e5 + e6 ^ bF
							}
							*(*int32)(unsafe.Add(a, uint32(ab))) = bI
							*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bH
							aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
							bJ = 16
							bK = -16711936
							ax = 8
							*(*int32)(unsafe.Add(a, uint32(s))) = int32(uint32((aT^base.I32_rotr(aT, bJ))&bK)>>(uint(ax)%32)) ^ base.I32_rotr(aT, ax)
							aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
							*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32((aU^base.I32_rotr(aU, bJ))&bK)>>(uint(ax)%32)) ^ base.I32_rotr(aU, ax)
						} else {
						}
						bL = s + aa
						e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
						bM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
						*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(bM)
						e8 = bM ^ e7
						*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(e8)
						ay = 1
						bN = (aa + ay) & 7
						bO = bq - ay
						if bO != 0 {
							aa = bN
							aN = aN + ay
							aO = aO + ay
							bq = bO
							continue
						}
						break
						break
					}
					az = bN
				}
			}
			*(*int32)(unsafe.Add(a, uint32(a0))) = az
			m.G0 = e + 16
			aA = aY - t
			if uint32(aA) < uint32(t) {
				bP = aA
			} else {
				bP = t
			}
			if aA != 0 {
				aB = x + t
				aC = y + t
				aD = aA
				aE = bP
				x = aB
				y = aC
				aY = aD
				t = aE
				continue
			}
			break
			break
		}
		e9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
		bQ = e9
	} else {
		bQ = aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bQ
	m.G0 = u + 16
	return 1
}
func Fn19924(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, z, g, c, A, n, B, o, C, h, D, E, F, G, p, H int32
	var q, I, r, s, i, J, t, u, b, k, K, L, N, O, P, Q int32
	var R, S, T, U, V, j, v, W, e, X, d, Y, Z, aa, w, x int32
	var ab, y, ac, ad, ae, af, f int32
	var ag, ah, ai, aj, ak, al, am, an, ao int64
	_ = ad
	l = 0
	z = m.G0
	g = z - 240
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != 0 {
		goto d
	}
	n = l
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+150)))
	o = Fn19904(m, c, n, -1, B, l0, g+4, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	switch o {
	case 0:
		goto f
	default:
		f = o
	case 7:
		goto g
	}
a:
	m.G0 = g + 240
	return f
f:
	u = g + 8
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = 232
	base.MemoryCopy(m, u, b, k)
	base.MemoryCopy(m, b, l0, k)
	base.MemoryCopy(m, l0, u, k)
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+150)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+150)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = P
	ag = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+188)) = aj
	T = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = U + 1
	V = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if 0 < V {
		goto h
	}
i:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if ac != 0 {
		goto j
	}
c:
	Fn19854(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	f = y
	goto a
g:
	h = 7
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if D != 0 {
		f = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if E != 0 {
		f = h
		goto a
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+87)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if 0 < G {
		goto k
	}
l:
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(p)
	H = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = H + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if q == p {
		f = h
		goto a
	}
	Fn19917(m, q, 8397341, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 7
	s = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if s == 0 {
		f = h
		goto a
	}
	i = s
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	J = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = J + 1
	t = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if t != 0 {
		i = t
		goto m
	}
	f = h
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	n = A
	goto e
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 1
	goto l
h:
	j = 0
	v = l
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = W + j
	X = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = X + j
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if Y&144 == 0 {
		goto o
	}
p:
	Fn19982(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
q:
	ak = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(e+16))) = uint16(w)
	x = v + w
	ab = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if x < ab {
		j = j + 40
		v = x
		goto n
	}
	goto i
o:
	Z = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if Z == 0 {
		goto q
	}
	goto p
j:
	ad = Fn19915(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn19960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, n, P, o, Q, p, R, S, f, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, q, r, ad, g, ae, h, i, j, s, af, ag, t int32
	var ah, u, ai, aj, ak, al, d, am, v, w, an, ao, x, ap, y, aq int32
	var ar, z, as, A, B, C, D, E, F, at, au, G, av, H, aw, k int32
	var I, e, ax, ay, J, az, aA, b int32
	var aB, K, L, N, aC, l, aD, aE, aF int64
	O = m.G0
	c = O - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n != 0 {
		b = n
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if P != 0 {
		goto e
	}
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if base.B2i32(4 <= uint32(o))&base.B2i32(o != 5) != 0 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if Q == 0 {
		goto l
	}
m:
	U = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(U)
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if Z != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ac == 4 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+48))
	g = m.T0[ad].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if g&512 == 0 {
		h = g
		goto g
	}
	A = g
	B = 1
o:
	if A&1024 != 0 {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if C == 3 {
		goto p
	}
	D = 0
q:
	E = D | C
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	G = m.T0[au].(func(*base.Module, int32, int32) int32)(m, F, E)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G != 0 {
		b = G
		goto b
	}
h:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aF
	if base.B2i32(l1 == 0)|B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	H = Fn20204(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if H != 0 {
		b = H
		goto b
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I != 0 {
		goto r
	}
i:
	az = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aA
	b = 0
b:
	m.G0 = c + 32
	return b
s:
	b = 5
	goto b
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto k
	}
	goto s
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	f = m.T0[S].(func(*base.Module, int32, int32) int32)(m, p, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 5 {
		goto t
	}
	if f != 0 {
		b = f
		goto b
	}
	goto m
a:
	return 0
g:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -2926318169871755815
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(j)%32)) ^ base.I32_rotr(i, j)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if K == 0 {
		goto u
	}
	L = 1
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+156)))
	aC = base.I64_div_s(K-L, N)
	l = (aC + L) * N
v:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	t = m.T0[ag].(func(*base.Module, int32, int32, int32, int64) int32)(m, s, c+24, j, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if t == 0 {
		goto w
	}
	d = t
x:
	if d == 522 {
		goto j
	}
	if d != 0 {
		b = d
		goto b
	}
j:
	if h&1024 != 0 {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if am == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	x = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if x != 0 {
		b = x
		goto b
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	z = m.T0[ar].(func(*base.Module, int32, int32, int32, int64) int32)(m, y, c+8, 12, aE)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if z != 0 {
		b = z
		goto b
	}
	A = h
	B = 0
	goto o
f:
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aB
	goto c
n:
	h = 0
	goto g
u:
	l = 0
	goto v
w:
	aD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aD != -2926318169871755815 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int64) int32)(m, u, 23765516, 1, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto x
p:
	D = 16
	goto q
r:
	e = I
y:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	ay = ax & 65527
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ay)
	J = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if J != 0 {
		e = J
		goto y
	}
	goto i
	goto i
}
func Fn20339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, bu, j, ah, z, A, B, ai, aj, o, ak, al, am, an, C, ao int32
	var ap, aq, ar, D, bv, p, E, bw, q, as, at, r, bx, au, by, e int32
	var k, bz, bA, av, h, s, bB, bC, bD, d, aw, t, ax, bE, ay, az int32
	var F, bF, aA, aB, G, bG, aC, H, bH, aD, aE, I, bI, aF, aG, J int32
	var bJ, aH, K, bK, aI, aJ, aK, L, bL, aL, f, g, bM, bN, l, bO int32
	var N, u, aM, O, aN, c, P, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var bP, aX, aY, v, aZ, a0, a1, a2, a3, a4, Q, a5, a6, R, bQ, bR int32
	var bS, S, T, U, V, bT, a7, a8, W, a9, ba, bb int32
	var bc, i, X, bd, w, Y, be, Z, bf, aa, n, x, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, b, bq, ab, ac, br, ad, bs, y, ae, bt int64
	var af int64
	ag = 0
	bu = m.G0
	j = bu - 16
	m.G0 = j
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ah == ag {
		r = l0
		goto e
	}
	z = l0
	A = ah
	B = ag
k:
	if 9 < uint32((A-48)&255) {
		p = z
		E = 0
		goto f
	}
	ai = z
	aj = A
	bc = 0
l:
	i = bc*10 + base.I64_extend_i32_u(aj)&255 - 48
	o = ai + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32((ak-48)&255) < 10 {
		ai = o
		aj = ak
		bc = i
		goto l
	}
	if 8 <= uint64(i) {
		goto m
	}
	if uint64(i) < 2 {
		p = o
		E = 0
		goto f
	}
	aq = 40
	Z = i
n:
	bf = Z << 1
	ar = aq - 10
	if uint64(Z) < 4 {
		aq = ar
		Z = bf
		goto n
	}
	D = ar
	aa = bf
g:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&7<<1)+uint32(_consts[122]))))
	p = o
	E = D + bv - 10
f:
	*(*uint16)(unsafe.Add(a, uint32(l2+B<<1))) = uint16(E)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = p + base.B2i32(bw == 32)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as == 0 {
		r = q
		goto e
	}
	at = B + 1
	if uint32(at) < uint32(l1) {
		z = q
		A = as
		B = at
		goto k
	}
	r = q
e:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+55)))
	au = bx & -69
	*(*uint16)(unsafe.Add(a, uint32(l3)+55)) = uint16(au)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if by != 0 {
		goto o
	}
h:
	m.G0 = j + 16
	return
m:
	al = 40
	if 256 <= uint64(i) {
		goto p
	}
	C = al
	w = i
q:
	if uint64(w) < 16 {
		D = C
		aa = w
		goto g
	}
	ao = C
	Y = w
r:
	be = int64(uint64(Y) >> 1)
	ap = ao + 10
	if 31 < uint64(Y) {
		ao = ap
		Y = be
		goto r
	}
	D = ap
	aa = be
	goto g
p:
	am = al
	X = i
s:
	bd = int64(uint64(X) >> 4)
	an = am + 40
	if 4095 < uint64(X) {
		am = an
		X = bd
		goto s
	}
	C = an
	w = bd
	goto q
o:
	e = r
	k = au
t:
	bz = Fn20077(m, 9226110, e, 23762496, 91)
	a = m.M
	if bz != 0 {
		goto u
	}
	S = k | 4
v:
	*(*uint16)(unsafe.Add(a, uint32(l3)+55)) = uint16(S)
	T = S
i:
	U = e
	V = e - 1
w:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	a7 = 32
	if bT|a7 == a7 {
		goto x
	}
	ba = 1
	U = U + ba
	V = V + ba
	goto w
u:
	bA = Fn20077(m, 9226135, e, 23762496, 91)
	a = m.M
	if bA == 0 {
		goto y
	}
	bS = Fn20077(m, 9226031, e, 23762496, 91)
	a = m.M
	if bS != 0 {
		T = k
		goto i
	}
	S = k | 64
	goto v
y:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = av
	h = e + 3
	n = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s == 45 {
		goto z
	}
	switch s - 43 {
	case 0:
		goto A
	default:
		N = h
		u = s
		bg = n
	case 5:
		goto B
	}
C:
	if uint32((u-58)&255) < 246 {
		goto c
	}
	if u&255 == 48 {
		goto D
	}
	c = N
	P = u
E:
	if 10 <= uint32((P-48)&255) {
		b = n
		goto a
	}
	bh = base.I64_extend_i32_u(P) & 15
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((aO-48)&255) {
		b = bh
		goto a
	}
	bi = bh*10 + base.I64_extend_i32_u(aO)&15
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((aP-48)&255) {
		b = bi
		goto a
	}
	bj = bi*10 + base.I64_extend_i32_u(aP)&15
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 9 < uint32((aQ-48)&255) {
		b = bj
		goto a
	}
	bk = bj*10 + base.I64_extend_i32_u(aQ)&15
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 9 < uint32((aR-48)&255) {
		b = bk
		goto a
	}
	bl = bk*10 + base.I64_extend_i32_u(aR)&15
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 9 < uint32((aS-48)&255) {
		b = bl
		goto a
	}
	bm = bl*10 + base.I64_extend_i32_u(aS)&15
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 9 < uint32((aT-48)&255) {
		b = bm
		goto a
	}
	bn = bm*10 + base.I64_extend_i32_u(aT)&15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 9 < uint32((aU-48)&255) {
		b = bn
		goto a
	}
	bo = bn*10 + base.I64_extend_i32_u(aU)&15
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 9 < uint32((aV-48)&255) {
		b = bo
		goto a
	}
	bp = bo*10 + base.I64_extend_i32_u(aV)&15
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 9 < uint32((aW-48)&255) {
		b = bp
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if uint32((bP-48)&255) < 10 {
		goto c
	}
	b = bp*10 + base.I64_extend_i32_u(aW)&15
a:
	if 2147483647 < b+bg {
		goto c
	}
	if s == 45 {
		goto F
	}
	bq = b
G:
	aX = base.I32_wrap_i64(bq)
H:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aX
c:
	aY = 2
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v <= aY {
		goto I
	}
	aZ = v
J:
	ab = base.I64_extend_i32_u(aZ)
	if v <= 7 {
		goto K
	}
	a2 = 40
	if 256 <= uint32(v) {
		goto L
	}
	Q = a2
	y = ab
M:
	if uint64(y) < 16 {
		R = Q
		af = y
		goto j
	}
	a5 = Q
	ae = y
N:
	bt = int64(uint64(ae) >> 1)
	a6 = a5 + 10
	if 31 < uint64(ae) {
		a5 = a6
		ae = bt
		goto N
	}
	R = a6
	af = bt
j:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(af)&7<<1)+uint32(_consts[122]))))
	bR = R + bQ - 10
	*(*uint16)(unsafe.Add(a, uint32(l3)+48)) = uint16(bR)
	T = k
	goto i
d:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	N = l
	u = bO
	bg = x
	goto C
z:
	l = e + 4
	x = -1
	goto d
A:
	l = e + 4
	x = n
	goto d
B:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bB|32 != 120 {
		l = h
		x = n
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[123]))))
	if bD&8 == 0 {
		l = h
		x = n
		goto d
	}
	d = h
O:
	aw = d + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if t == 48 {
		d = aw
		goto O
	}
	ax = 0
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[123]))))
	if bE&8 == ax {
		f = ax
		g = av
		goto b
	}
	ay = 1
	az = (int32(uint32(base.I32_extend8_s(t<<(uint(ay)%32)))>>7)&9 + t) & 15
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[123]))))
	if bF&8 == 0 {
		f = az
		g = ay
		goto b
	}
	aA = 4
	aB = (int32(uint32(base.I32_extend8_s(F<<1))>>7)&9+F)&15 | az<<(uint(aA)%32)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+aA))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[123]))))
	if bG&8 == 0 {
		goto P
	}
	aC = (int32(uint32(base.I32_extend8_s(G<<1))>>7)&9+G)&15 | aB<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[123]))))
	if bH&8 == 0 {
		f = aC
		g = 3
		goto b
	}
	aD = 4
	aE = (int32(uint32(base.I32_extend8_s(H<<1))>>7)&9+H)&15 | aC<<(uint(aD)%32)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[123]))))
	if bI&8 == 0 {
		f = aE
		g = aD
		goto b
	}
	aF = 7
	aG = (int32(uint32(base.I32_extend8_s(I<<1))>>(uint(aF)%32))&9+I)&15 | aE<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+aF))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[123]))))
	if bJ&8 == 0 {
		goto Q
	}
	aH = (int32(uint32(base.I32_extend8_s(J<<1))>>7)&9+J)&15 | aG<<4
	bb = 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+bb))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[123]))))
	if bK&bb == 0 {
		f = aH
		g = 6
		goto b
	}
	aI = 7
	aJ = 9
	aK = (int32(uint32(base.I32_extend8_s(K<<1))>>(uint(aI)%32))&aJ+K)&15 | aH<<4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+aJ))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[123]))))
	if bL&8 == 0 {
		f = aK
		g = aI
		goto b
	}
	aL = aK << 4
	if aL < 0 {
		goto c
	}
	f = aL | (int32(uint32(base.I32_extend8_s(L<<1))>>7)&9+L)&15
	g = 8
b:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aw+g+1))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[123]))))
	if bN&8 == 0 {
		aX = f
		goto H
	}
	goto c
P:
	f = aB
	g = 2
	goto b
Q:
	f = aG
	g = 5
	goto b
D:
	aM = N
R:
	O = aM + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aN == 48 {
		aM = O
		goto R
	}
	c = O
	P = aN
	goto E
F:
	bq = 0 - b
	goto G
I:
	aZ = aY
	goto J
K:
	a0 = 40
	ac = ab
S:
	br = ac << 1
	a1 = a0 - 10
	if uint64(ac) < 4 {
		a0 = a1
		ac = br
		goto S
	}
	R = a1
	af = br
	goto j
L:
	a3 = a2
	ad = ab
T:
	bs = int64(uint64(ad) >> 4)
	a4 = a3 + 40
	if 4095 < uint64(ad) {
		a3 = a4
		ad = bs
		goto T
	}
	Q = a4
	y = bs
	goto M
x:
	a8 = V
U:
	W = a8 + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if a9 == 32 {
		a8 = W
		goto U
	}
	if a9 != 0 {
		e = W
		k = T
		goto t
	}
	goto h
	goto h
}
func Fn20525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, v, d, b, L, w, j, N, k, l, O, x, y, P, z, Q int32
	var n, A, B, o, R, p, S, q, r, C, T, U, V, D, E, W int32
	var X, s, F, e, Y, Z, aa, c, ab, ac, ad, t, ae, af, ag, ah int32
	var u, g, ai, G, H, I, J, aj, ak, al, am, an, K, ao, ap, aq int32
	var ar, as, h int32
	var f int64
	i = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L != 0 {
		goto i
	}
j:
	switch v - 168 {
	case 0, 1, 11:
		goto c
	default:
	case 4:
		goto k
	}
b:
	h = 0
d:
	return h
i:
	if v != 168 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j <= 0 {
		y = i
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = w + 24
	l = i
l:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if N == O {
		y = l
		goto e
	}
	x = l + 1
	if j != x {
		k = k + 48
		l = x
		goto l
	}
	goto b
e:
	if y == j {
		h = i
		goto d
	}
	goto j
c:
	B = 2
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if R != 0 {
		h = B
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		s = o
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if S <= 0 {
		s = o
		goto f
	}
	q = 8
	r = 0
	C = p
m:
	T = *(*int32)(unsafe.Add(a, uint32(q+C)))
	U = Fn20651(m, 0, T, l1, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto n
	}
	D = r + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if D < W {
		q = q + 16
		r = D
		C = E
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	s = X
f:
	F = 0
	e = Fn20498(m, s, l1, F, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Z != 169 {
		goto g
	}
	aa = 172
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aa)
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae <= t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	u = c + t<<4
	*(*int32)(unsafe.Add(a, uint32(u+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(u+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+8))) = e
	g = c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	G = g
	H = -1
	I = 1
q:
	if G != 0 {
		goto r
	}
s:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if as != 0 {
		h = B
		goto d
	}
	goto b
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if P&1 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	n = z
t:
	if n == Q {
		return 1
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if A != 0 {
		n = A
		goto t
	}
	goto c
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = ai
	H = r
	I = 0
	goto q
a:
	return 0
o:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = Fn20442(m, ab, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = ac
	goto h
p:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = Fn20508(m, af, c, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = ag
	goto h
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J | 134217728
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn19857(m, aj, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	al = 168
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(al)
	if I != 0 {
		goto u
	}
	K = H
v:
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J & 512
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ap
	goto s
u:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	K = an - 1
	goto v
}
func Fn20596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var j, b, s, g, c, h, k, l, L, i, t, N, O, P, Q, d int32
	var u, v, R, w, x, y, n, z, A, B, o, S, T, U, V, e int32
	var C, W, D, E, F, X, Y, G, p, Z, aa, ab, ac, f, ad, ae int32
	var af, ag, ah, H, ai, I, aj, J, q, r, K, ak int32
	_, _, _ = O, T, aa
	j = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == j {
		goto f
	}
	if l8 != 0 {
		goto g
	}
	g = 0
h:
	c = s
	h = l5
	k = j
i:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if L == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	t = i + 2
	N = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if N <= i {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = Q + i*20
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = 51
b:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	if v&3 == 2 {
		goto k
	}
	x = g
l:
	y = l3 + k
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	z = n + 1
	if v&8 != 0 {
		goto m
	}
	A = 52
n:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+A))))
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S <= o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	V = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = V + o*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e))) = 64908
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C <= 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(W+C*20-18))) = uint16(x)
a:
	D = k + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if E != 0 {
		c = E
		h = h + 4
		k = D
		goto i
	}
	F = D
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if X&128 != 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	G = *(*int32)(unsafe.Add(a, uint32(l5+F<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z <= p {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = ac + p*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 130
s:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	H = ag + ah*20
	*(*int32)(unsafe.Add(a, uint32(H-4))) = l1
	ai = 251
	*(*uint8)(unsafe.Add(a, uint32(H-19))) = uint8(ai)
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I <= 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l6 != 0 {
		goto t
	}
	J = 33
u:
	if Y != 0 {
		goto v
	}
	q = J
w:
	if l7 != 0 {
		goto x
	}
	r = q
y:
	if l8 != 0 {
		goto z
	}
	K = r
A:
	ak = K & 255
	*(*uint16)(unsafe.Add(a, uint32(aj+I*20-18))) = uint16(ak)
c:
	return
f:
	F = j
	goto q
g:
	g = 16
	goto h
j:
	O = Fn20060(m, b, 51, l, t, 0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
e:
	return
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if R&128 != 0 {
		goto B
	}
	w = g
C:
	x = w
	goto l
B:
	w = g | l6&2 | 1
	goto C
m:
	A = 50
	goto n
o:
	T = Fn20049(m, b, 140, y, n, z, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	goto p
r:
	aa = Fn20060(m, b, 130, l2, G, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	goto s
t:
	J = l6 | 1
	goto u
v:
	q = 0
	goto w
x:
	r = q | 8
	goto y
z:
	K = r | 16
	goto A
}
func Fn20645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, b, w, K, l, L, e, n, N, x, y, O, o, p, z, P int32
	var Q, R, S, T, q, U, g, V, A, W, X, Y, h, r, Z, B int32
	var aa, i, d, ab, ac, C, f, s, ad, D, E, ae, t, u, F, af int32
	var ag, j, ah, G, ai, aj, ak, k, c, al, am, an, H, I, J int32
	v = l1 + 12
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	if K&64 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if L&64 != 0 {
		goto b
	}
	e = l
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 2 <= uint32(n-173) {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e = R
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	return J
g:
	d = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+6)))
	if ac&64 == d {
		c = d
		goto a
	}
	C = v
j:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 2 <= uint32(s-173) {
		goto k
	}
	C = f + 12
	goto j
d:
	q = Fn20643(m, l0, l, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V <= g {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = Y + g*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = 51
	r = g
m:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	B = Fn20643(m, l0, Z, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if r != 0 {
		H = B
		I = q
		J = r
		goto f
	}
	i = B
	goto g
b:
	S = Fn20643(m, l0, w, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	i = S
	goto g
i:
	if n == 176 {
		goto n
	}
	x = n
o:
	y = x & 255
	switch y - 154 {
	case 0, 1, 2:
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto d
	case 14:
		goto p
	default:
	}
	if y != 118 {
		goto d
	}
	goto b
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if O&32 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if o == 0 {
		goto d
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if p < 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if z == 0 {
		goto b
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(o)+34)))
	if P <= p {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z+p*12)+4)))
	if Q&15 != 0 {
		goto b
	}
	goto d
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	x = N
	goto o
c:
	return 0
l:
	A = 0
	W = Fn20060(m, b, 51, q, A, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	r = W
	goto m
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = Fn20643(m, l0, al, l5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	H = i
	I = am
	J = c
	goto f
q:
	c = j
	goto a
k:
	if s == 176 {
		goto r
	}
	D = s
s:
	E = D & 255
	switch E - 154 {
	case 0, 1, 2:
		c = d
		goto a
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto e
	case 14:
		goto t
	default:
	}
	if E == 118 {
		c = d
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah <= j {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = ak + j*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k))) = 51
	goto q
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if ae&32 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if t == 0 {
		goto e
	}
	u = int32(*(*int16)(unsafe.Add(a, uint32(f)+32)))
	if u < 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if F == 0 {
		c = d
		goto a
	}
	af = int32(*(*int16)(unsafe.Add(a, uint32(t)+34)))
	if af <= u {
		c = d
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F+u*12)+4)))
	if ag&15 != 0 {
		c = d
		goto a
	}
	goto e
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	D = ad
	goto s
u:
	G = 0
	ai = Fn20060(m, b, 51, i, G, G)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	c = ai
	goto a
}
func Fn21007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, s, t, L, u, v, N, b, w, O, x, y, z, P, Q, R int32
	var A, S, T, U, V, j, W, k, X, Y, B, Z, aa, ab, c, ac int32
	var C, D, p, l, ad, E, n, F, o, G, ae, af, ag, ah, ai, g int32
	var q, aj, ak, H, I, al, am, an, h, ao, r, J, ap, K, aq, ar int32
	var as, at, au, av, d, e, f int32
	i = l2 + 1
	s = 23766712
	if l1 == 0 {
		b = s
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if t == 0 {
		goto g
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+144)))
	if uint32(L) <= uint32(i) {
		goto g
	}
	b = t + i*40
f:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if w&8192 != 0 {
		goto m
	}
n:
	if l1 != 0 {
		goto o
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if S == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if T != 2 {
		goto e
	}
	U = Fn20990(m, l0, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto e
	}
	j = Fn19983(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if k&2 == 0 {
		goto h
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if X != 1 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Y
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ac == 0 {
		n = 16
		goto i
	}
	C = 17
	D = 20
	p = 0
	if c == C {
		d = p
		e = D
		f = p
		goto b
	}
	l = C
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j+l))))
	if ad == 0 {
		n = l
		goto i
	}
	E = l + 1
	if c != E {
		l = E
		goto q
	}
	d = p
	e = D
	f = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	return e
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = 25
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = v
	Fn19925(m, u, v)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		b = s
		goto f
	}
a:
	return 0
m:
	O = w&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(O)
	goto n
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto r
	}
s:
	Q = Fn19916(m, x, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = Q
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = A
	goto p
r:
	z = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if P == z {
		A = z
		goto t
	}
	goto s
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	G = 514
	if o&G != G {
		goto j
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if ae != 1 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = o
	q = af
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if g&2 == 0 {
		goto l
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aj != 1 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = ak
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ao == 0 {
		goto u
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ap != 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = Fn19927(m, l1, aq+i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = Fn20021(m, l1, at+i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = ar
	e = J
	f = au
	goto b
h:
	if k&16 != 0 {
		goto w
	}
	if k&1 != 0 {
		c = 0
		goto c
	}
	aa = Fn19987(m, b, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto c
w:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k&1024 == 0 {
		c = B
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	c = Z + B
	goto c
i:
	F = 16
	*(*int32)(unsafe.Add(a, uint32(l4))) = c + (n ^ -1)
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + n + 1
	d = j + F
	e = 0
	f = n - F
	goto b
j:
	if o&1 != 0 {
		g = o
		q = 0
		goto k
	}
	ag = Fn19870(m, b, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	g = ai
	q = ag
	goto k
l:
	H = g & 65535
	if g&16 != 0 {
		goto x
	}
	if H&1 != 0 {
		h = 0
		goto d
	}
	am = Fn19987(m, b, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = am
	goto d
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H&1024 == 0 {
		h = I
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	h = al + I
	goto d
u:
	r = 0
	d = r
	e = r
	f = r
	goto b
v:
	K = 0
	d = K
	e = J
	f = K
	goto b
}
func Fn21091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, k, C, b, U, D, V, W, X, e, E, Y, Z, aa, F, ab int32
	var n, ac, r, ad, G, ae, af, H, s, ag, ah, ai, aj, ak, al, a5 int32
	var am, f, a6, l, t, u, c, an, I, ao, ap, aq, g, J, ar, as int32
	var at, K, au, o, av, v, aw, L, ax, ay, N, w, az, aA, aB, aC int32
	var aD, aE, a7, aF, h, a8, x, y, aG, d, aH, O, aI, aJ, aK, i int32
	var P, aL, aM, aN, Q, aO, p, aP, z, aQ, R, aR, aS, S, A, aT int32
	var aU, aV, aW, aX, aY, a9, aZ, j, ba, q, B, a0, a1, T int32
	var a2, a3 int64
	a4 = m.G0
	k = a4 - 16
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 <= C {
		goto h
	}
	b = l0 + C
	U = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	D = U & 255
	a2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 0 <= U {
		goto i
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	W = V & 255
	if 0 <= V {
		goto j
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= X {
		goto k
	}
	e = k + 8
	E = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= E {
		goto l
	}
	Y = 255
	Z = E & Y
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	F = aa & Y
	if 0 <= aa {
		goto m
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	n = (ab&127 | Z<<14) & 2080895
	if 0 <= ab {
		goto n
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	r = (F<<14 | ac&127) & 2080895
	if 0 <= ac {
		goto o
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	G = ad | n<<14
	ae = base.I32_extend8_s(ad)
	if 0 <= ae {
		goto p
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	H = af&255 | r<<14
	s = r | n<<7
	if 0 <= af {
		goto q
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	ah = ag&255 | G<<14
	if 0 <= ag {
		goto r
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	ak = aj&255 | H<<14
	al = ah & 2080895
	if 0 <= aj {
		goto s
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	am = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ak<<8&532709120|(a5|al<<(uint(am)%32))) | base.I64_extend_i32_u(int32(uint32(ae)>>3)&am|s<<4)<<32
	f = 9
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = a6 & 2147483647
	t = f
d:
	u = t + C
	if uint32(l) <= 1 {
		goto t
	}
	a1 = u
	a3 = (a2+base.I64_extend_i32_u(l+2147483646))&2147483647 | a2&9223372032559808512
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1
	*(*int64)(unsafe.Add(a, uint32(l3))) = a3
v:
	T = 0
g:
	m.G0 = k + 16
	return T
h:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -1
	T = 1
	goto g
i:
	l = D
	t = 1
	goto d
j:
	l = D<<7&16256 | W
	t = 2
	goto d
k:
	l = W<<7&16256 | D<<14&2080768 | X
	t = 3
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(E) & 255
	f = 1
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Z<<7&16256 | F)
	f = 2
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(n | F<<7&16256)
	f = 3
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(r | n<<7)
	f = 4
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(G|r<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	f = 5
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(H|G<<7&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
	f = 6
	goto a
r:
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ah&-266354561|H<<(uint(ai)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
	f = ai
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ak&-266354561|al<<7) | base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
	f = 8
	goto a
t:
	if l == 0 {
		goto w
	}
	c = l0 + u
	an = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	I = an & 255
	if 0 <= an {
		goto x
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	ap = ao & 255
	if 0 <= ao {
		goto y
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aq {
		goto z
	}
	g = k + 8
	J = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= J {
		goto A
	}
	ar = 255
	as = J & ar
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	K = at & ar
	if 0 <= at {
		goto B
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	o = (au&127 | as<<14) & 2080895
	if 0 <= au {
		goto C
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	v = (K<<14 | av&127) & 2080895
	if 0 <= av {
		goto D
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	L = aw | o<<14
	ax = base.I32_extend8_s(aw)
	if 0 <= ax {
		goto E
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	N = ay&255 | v<<14
	w = v | o<<7
	if 0 <= ay {
		goto F
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aA = az&255 | L<<14
	if 0 <= az {
		goto G
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aD = aC&255 | N<<14
	aE = aA & 2080895
	if 0 <= aC {
		goto H
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aF = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aD<<8&532709120|(a7|aE<<(uint(aF)%32))) | base.I64_extend_i32_u(int32(uint32(ax)>>3)&aF|w<<4)<<32
	h = 9
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = h
	y = a8 & 2147483647
e:
	aG = x + u
	d = l0 + aG
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	O = aH & 255
	if 0 <= aH {
		q = O
		B = 1
		goto f
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	aJ = aI & 255
	if 0 <= aI {
		goto I
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= aK {
		goto J
	}
	i = k + 8
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= P {
		goto K
	}
	aL = 255
	aM = P & aL
	aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	Q = aN & aL
	if 0 <= aN {
		goto L
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	p = (aO&127 | aM<<14) & 2080895
	if 0 <= aO {
		goto M
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	z = (Q<<14 | aP&127) & 2080895
	if 0 <= aP {
		goto N
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	R = aQ | p<<14
	aR = base.I32_extend8_s(aQ)
	if 0 <= aR {
		goto O
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	S = aS&255 | z<<14
	A = z | p<<7
	if 0 <= aS {
		goto P
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aU = aT&255 | R<<14
	if 0 <= aT {
		goto Q
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	aX = aW&255 | S<<14
	aY = aU & 2080895
	if 0 <= aW {
		goto R
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aZ = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX<<8&532709120|(a9|aY<<(uint(aZ)%32))) | base.I64_extend_i32_u(int32(uint32(aR)>>3)&aZ|A<<4)<<32
	j = 9
c:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	q = ba & 2147483647
	B = j
f:
	a0 = 1
	if uint32(q) <= uint32(a0) {
		goto S
	}
	a1 = B + aG
	a3 = base.I64_extend_i32_u((q+2147483646)&2147483647) | base.I64_extend_i32_u(y)<<32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto v
x:
	x = 1
	y = I
	goto e
y:
	x = 2
	y = I<<7&16256 | ap
	goto e
z:
	x = 3
	y = ap<<7&16256 | I<<14&2080768 | aq
	goto e
A:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J) & 255
	h = 1
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(as<<7&16256 | K)
	h = 2
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(o | K<<7&16256)
	h = 3
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(v | o<<7)
	h = 4
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(L|v<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	h = 5
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(N|L<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	h = 6
	goto b
G:
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aA&-266354561|N<<(uint(aB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	h = aB
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aD&-266354561|aE<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	h = 8
	goto b
I:
	q = O<<7&16256 | aJ
	B = 2
	goto f
J:
	q = aJ<<7&16256 | O<<14&2080768 | aK
	B = 3
	goto f
K:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(P) & 255
	j = 1
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aM<<7&16256 | Q)
	j = 2
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(p | Q<<7&16256)
	j = 3
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(z | p<<7)
	j = 4
	goto c
O:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(R|z<<7) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	j = 5
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(S|R<<7&266354560) | base.I64_extend_i32_u(int32(uint32(A)>>18))<<32
	j = 6
	goto c
Q:
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aU&-266354561|S<<(uint(aV)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(A)>>11))<<32
	j = aV
	goto c
R:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX&-266354561|aY<<7) | base.I64_extend_i32_u(int32(uint32(A)>>4))<<32
	j = 8
	goto c
S:
	*(*int64)(unsafe.Add(a, uint32(l3))) = -1
	T = a0
	goto g
}
func Fn21155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, N, c, u, b, O, P, v, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, w, ab, x, j, k, ac, ad, ae, l, y, z, af, e int32
	var g, ag, A, ah, ai, n, aj, ak, B, al, o, am, C, an, D, ao int32
	var E, F, ap, aq, ar, as, at, au, av, aw, ax, ay, az, f, p, d int32
	var aA, h, q, aB, aC, G, r, H, aD, I, J, aE, aF, aG, aH, K int32
	var L, s int32
	var aI, aJ, aK, t int64
	i = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(u)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if O&4 != 0 {
		goto f
	}
	h = i
g:
	if l1 < 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aF <= l1 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+l1<<2)))
	K = h
	L = aH
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	s = K
d:
	m.G0 = c + 16
	return s
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Z != 0 {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w <= 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = w
	j = 0
	k = i
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+ab))))
	if ac == 0 {
		goto p
	}
	l = x
q:
	y = j + 1
	if y < l {
		x = l
		j = y
		k = k + 4
		goto o
	}
	d = 0
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aA & -5
	h = d
	goto g
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 5 <= Q {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(U)+24))
	t = aK
e:
	V = *(*int32)(unsafe.Add(a, uint32(u)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = Fn21156(m, V, t, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto b
r:
	aI = *(*int64)(unsafe.Add(a, uint32(v)+8))
	t = aI
	goto e
s:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aJ = Fn19906(m, R, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		t = aJ
		goto e
	}
a:
	return 0
t:
	z = Fn21006(m, l0, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if z != 0 {
		d = z
		goto b
	}
	e = 0
	g = i
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag <= e {
		goto v
	}
	A = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+e))))
	if ai == A {
		goto w
	}
	p = A
x:
	if p == 0 {
		e = e + 1
		g = g + 4
		goto u
	}
	d = p
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aa != 3 {
		goto t
	}
	goto m
n:
	d = 0
	goto b
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ad+k))) = -1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = ae
	goto q
v:
	d = 0
	goto b
w:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aj+g))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = Fn21007(m, b, ak, e, c+12, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if B != 0 {
		f = B
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		goto z
	}
A:
	E = g + am
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F != 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	au = *(*int32)(unsafe.Add(a, uint32(b)+100))
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, at, E, 8, o, C, au, av, 14186)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = ay
c:
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	p = f
	goto x
y:
	f = 0
	goto c
z:
	D = Fn21022(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if D != 0 {
		f = D
		goto c
	}
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ap, E, 8, o, C, 14186)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = ar
	goto c
h:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aB <= q {
		s = h
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = 0
	r = aC
	H = q
C:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	I = H + aD
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	J = G + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if J < aE {
		G = J
		r = r + 4
		H = I
		goto C
	}
	s = h
	goto d
i:
	K = 25
	L = 0
	goto j
}
func Fn21269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, j, x, y, z, k, A, b, B, l, C, D, E, F, G, H int32
	var I, J, c, K, L, N, d, O, P, Q, e, R, S, T, f, U int32
	var V, W, X, g, Y, Z, aa, h, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, i, ak, al, am int32
	var n, o, p, q, r, s, t, u, v int64
	switch l2 {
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
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	default:
	}
	v = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if ak&144 != 0 {
		goto n
	}
	am = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(i))) = v
b:
	return 0
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<4)))
	Fn19995(m, l1, ai, -1, 1, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return 0
l:
	u = *(*int64)(unsafe.Add(a, uint32(l0)+1352))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ab&144 != 0 {
		goto o
	}
	ad = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(ad)
	*(*int64)(unsafe.Add(a, uint32(h))) = u
	return 0
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if X != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l0)+1344))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if Y&144 != 0 {
		goto p
	}
	aa = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(g))) = t
	return 0
j:
	s = int64(*(*int32)(unsafe.Add(a, uint32(l0)+1324)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if U&144 != 0 {
		goto q
	}
	W = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(W)
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	return 0
i:
	r = *(*int64)(unsafe.Add(a, uint32(l0)+1328))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if R&144 != 0 {
		goto r
	}
	T = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	return 0
h:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+1336))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if O&144 != 0 {
		goto s
	}
	Q = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	return 0
g:
	p = int64(*(*int32)(unsafe.Add(a, uint32(l0)+1320)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if K&144 != 0 {
		goto t
	}
	N = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	return 0
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1312))
	Fn19995(m, l1, I, -1, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	l = B & -28672
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if C != 0 {
		goto u
	}
	o = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+1300)))
	if l&65535 != 0 {
		goto v
	}
	G = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	return 0
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	k = -1
	Fn19995(m, l1, z, k, 1, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1304))
	j = -1
	Fn19995(m, l1, w, j, 1, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
u:
	n = int64(*(*int32)(unsafe.Add(a, uint32(l0)+1316)))
	if l&65535 == 0 {
		E = 4
		*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(E)
		*(*int64)(unsafe.Add(a, uint32(b))) = n
		return 0
	}
	Fn19920(m, b, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
v:
	Fn19920(m, b, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
t:
	Fn19920(m, c, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
s:
	Fn19920(m, d, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
r:
	Fn19920(m, e, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
q:
	Fn19920(m, f, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
p:
	Fn19920(m, g, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
o:
	Fn19920(m, h, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 0
n:
	Fn19920(m, i, v)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return 0
}
func Fn21798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, G, h, e, H, b, i, I, J, q, K, L, N, r, O int32
	var P, s, Q, R, o, t, S, u, T, v, U, w, V, x, y, j int32
	var d, z, A, f, W, B, X, Y, Z, aa, ab, g, ac, k, ad, ae int32
	var p, af, ag, ah, ai, C, aj, D, ak, E, al, am, F, an, ao, ap int32
	var aq, c int32
	l = l3
	n = 0
	G = m.G0
	h = G - 16
	m.G0 = h
	if l2 < n {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto g
	}
h:
	j = 0
	if l == j {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(e) < uint32(d) {
		goto d
	}
	z = 8
	A = d << 1
	if uint32(A) <= uint32(z) {
		goto i
	}
	f = A
j:
	if l0 == 0 {
		g = d
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if W&8 == 0 {
		g = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if B != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[124]))
	if Z <= 0 {
		g = d
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	Fn21455(m, l0, 8431666, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = ab
c:
	if uint32(f) <= uint32(g) {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, _consts[125]))
	k = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, _consts[125]))
	p = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if p == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = ai << 2
	if C != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if D != 0 {
		goto r
	}
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E != l1+16 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F != l1+24 {
		goto v
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	if uint32(e) < uint32(f) {
		goto d
	}
	c = j
a:
	m.G0 = h + 16
	return c
f:
	c = 43
	goto a
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = n
	i = n
w:
	I = *(*int32)(unsafe.Add(a, uint32(i+H)))
	if l2 == I {
		goto x
	}
	y = b + 1
	if e != y {
		b = y
		i = i + 4
		goto w
	}
	goto h
x:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = J + b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	L = K & (l4 ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = N + b
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	P = O | l
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(P)
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+b))))
	if R != 0 {
		c = s
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b+1) < uint32(o) {
		goto y
	}
	x = o
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x - 1
	c = s
	goto a
y:
	t = (o-b)<<2 - 4
	if t != 0 {
		goto A
	}
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = T + (b ^ -1)
	if v != 0 {
		goto C
	}
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = V
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = S + i
	base.MemoryCopy(m, u, u+4, t)
	goto B
C:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = U + b
	base.MemoryCopy(m, w, w+1, v)
	goto D
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ap+e<<2))) = l2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(aq+e))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 1
	c = j
	goto a
i:
	f = z
	goto j
k:
	X = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if X <= 0 {
		g = d
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[124]))
	if 0 < Y {
		goto l
	}
	g = d
	goto c
b:
	return 0
m:
	c = 27
	goto a
n:
	c = 27
	goto a
o:
	ag = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[ag].(func(*base.Module, int32))(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = 27
	goto a
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, k, aj, C)
	goto q
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, p, ak, D)
	goto s
t:
	al = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[al].(func(*base.Module, int32))(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto u
v:
	an = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[an].(func(*base.Module, int32))(m, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn21951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, c, u, r, k, l, v, w, P, Q, s, x, g, y, z, A int32
	var B, f, b, d, t, R, S, T, U, V, W, C, X, Y, Z, aa int32
	var n, o, ab, ac, ad, D, ae, E, F, af, ag, ah, ai, aj, ak, G int32
	var al, H, h, i, j, e, I, J, K, p, q, L, N int32
	O = m.G0
	c = O - 16
	m.G0 = c
	if l3 != 0 {
		goto h
	}
	u = Fn27963(m, l1, 9215177)
	a = m.M
	if u != 0 {
		goto i
	}
	r = l1
j:
	k = r
	l = r - l1
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch v - 47 {
	case 0, 16:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto l
	default:
	}
	if v == 0 {
		goto e
	}
l:
	w = 1
	k = k + w
	l = l + w
	goto k
f:
	y = 0
	z = base.B2i32(g == y)
	if s == y {
		p = g
		q = z
		goto d
	}
	if g != 0 {
		p = g
		q = z
		goto d
	}
	A = c + 13
	B = c + 9
	f = s
	b = x
	d = l4
m:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 32 {
		goto n
	}
	if uint32((t-127)&255) <= 160 {
		goto o
	}
	if uint32(f) < 3 {
		goto b
	}
	if t != 37 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((n-48)&255) < 10 {
		goto g
	}
	switch n - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
	}
b:
	aj = Fn22102(m, l0, b, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d == 3 {
		goto p
	}
	G = d
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if al == 63 {
		goto r
	}
	H = d
s:
	h = f
	i = b
	j = H
	e = aj
c:
	I = 0
	J = base.B2i32(e == I)
	K = h - 1
	if K == I {
		p = e
		q = J
		goto d
	}
	if e == 0 {
		f = K
		b = i + 1
		d = j
		goto m
	}
	p = e
	q = J
d:
	m.G0 = c + 16
	if p == 100 {
		goto t
	}
	L = 7
u:
	if q != 0 {
		goto v
	}
	N = L
w:
	return N
h:
	s = l2
	x = l1
	g = 0
	goto f
i:
	r = u + 2
	goto j
x:
	P = Fn22102(m, l0, l1, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = l2 - l
	x = k
	g = P
	goto f
e:
	goto x
a:
	return 0
n:
	if d != 4 {
		goto y
	}
	T = Fn22102(m, l0, 9225998, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = f
	i = b
	j = 4
	e = T
	goto c
y:
	R = Fn22102(m, l0, 9208342, 3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = f
	i = b
	j = d
	e = R
	goto c
o:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(V)
	W = int32(*(*uint16)(unsafe.Add(a, _consts[128])))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(W)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>4))+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Y)
	Z = Fn22102(m, l0, c+12, 3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = f
	i = b
	j = d
	e = Z
	goto c
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((o-48)&255) < 10 {
		goto z
	}
	switch o&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto b
	}
z:
	if base.B2i32(uint32(o&255) < 97)&base.B2i32(uint32(n) <= 96) != 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[128])))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o&255)+uint32(_consts[130]))))
	D = 15
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[130]))))
	E = 4
	F = ad&D | ae<<(uint(E)%32)&240
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F&D)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(E)%32)))+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ag)
	ah = Fn22102(m, l0, c+8, 3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = f - 2
	i = b + 2
	j = d
	e = ah
	goto c
p:
	G = 4
	goto q
r:
	H = G
	goto s
t:
	L = 31
	goto u
v:
	N = 0
	goto w
}
func Fn22042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, G, H, g, I, o, J, p, K, q, L, h, e, N, r int32
	var i, O, s, c, j, P, Q, R, k, S, T, U, V, W, t, u int32
	var l, X, Y, Z, v, w, aa, ab, x, ac, y, ad, f, ae, z, af int32
	var ag, ah, ai, A, aj, B, ak, al, am, C, an, ao, ap, aq, ar, as int32
	var D, at, E, au, av, d, aw, n int32
	F = m.G0
	b = F - 176
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G+l1<<2+192)))
	g = H
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	if o != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if p != 0 {
		g = p
		goto h
	}
k:
	Fn21447(m, l0, 8599421, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 43
e:
	m.G0 = b + 176
	return n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = 0
	if h == e {
		c = e
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N != 0 {
		c = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+1896))
	if r == 0 {
		c = e
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)+672))
	if i == 0 {
		c = e
		goto d
	}
	O = Fn13464(m, i)
	a = m.M
	if O != 0 {
		goto m
	}
	s = 0
n:
	c = s
d:
	if c == 0 {
		goto o
	}
	j = Fn16834(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn16879(m, c, b+172, b+168, b+164, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto p
	}
	Fn21447(m, l0, 8893591, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 91
c:
	Fn17028(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = d
	goto e
q:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if q != 0 {
		goto l
	}
	goto k
i:
	J = Fn27948(m, o, 9078541)
	a = m.M
	if J == 0 {
		goto q
	}
	goto j
a:
	return 0
m:
	s = i
	goto n
o:
	n = 0
	goto e
b:
	as = *(*int32)(unsafe.Add(a, uint32(b)+172))
	D = Fn16069(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if D != 0 {
		goto r
	}
	E = 9235638
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	au = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	Fn21447(m, l0, 8763488, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 91
	goto c
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+172))
	switch k {
	case 0:
		goto t
	case 1, 2, 3:
		goto f
	case 4:
		goto u
	default:
	}
	if k != 64 {
		goto f
	}
u:
	B = 23438412
v:
	ak = Fn16961(m, c, B, b+32, b+168)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto w
	}
	C = Fn22102(m, l2, 23808368, 21)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if C != 0 {
		d = C
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ap = Fn22102(m, l2, b+32, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = ap
	goto c
f:
	ah = Fn16069(m, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = Fn15505(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	B = A
	goto v
t:
	if j == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+168))
	T = Fn16069(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn15612(m, j, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto g
	}
	t = b + 32
	u = 128
	base.MemoryFill(m, t, int32(0), u)
	l = Fn15615(m, j, t, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	v = 0
	w = base.B2i32(Y^1162104405|(Z^70) != v)
	if base.B2i32(l == 2)&base.B2i32(w == v) != 0 {
		goto g
	}
	if l0 == 0 {
		goto b
	}
	if l <= 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aa == 0 {
		goto b
	}
	if w == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ab&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto x
	}
y:
	if l == 2 {
		goto z
	}
	y = 9005092
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	Fn21450(m, l0, 8838266, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	f = 0
	if l0 == f {
		d = f
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ae&8 == 0 {
		d = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if z != 0 {
		goto B
	}
C:
	Fn21450(m, l0, 8763552, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = f
	goto c
x:
	ac = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ac <= 0 {
		goto b
	}
	goto y
z:
	y = 9005079
	goto A
B:
	af = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if af <= 0 {
		d = f
		goto c
	}
	goto C
w:
	Fn21447(m, l0, 8763447, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = 91
	goto c
r:
	E = D
	goto s
}
func Fn22249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, y, d, b, c, ae, af, z, ag, A, B, C, V, W, ah, X int32
	var D, E, F, ai, j, G, Y, k, H, Z, I, J, aj, l, K, aa int32
	var ab, ak, n, L, N, o, p, q, r, al, e, am, f, an, s, O int32
	var g, P, t, Q, R, u, v, w, ao, h, ap, i, aq, x, S, ac int32
	var ar, T, as, ad int32
	_, _, _, _, _, _ = al, am, an, ao, ap, aq
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if U == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if int32(1)<<(uint(y)%32) <= U {
		goto a
	}
	if base.I32_popcnt(y) != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = d + b
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	z = (0 - ae*af) & 7
	switch base.I32_ctz(y) {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
a:
	return
d:
	if b == 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if int32(uint32(ar)>>(uint(z)%32)) != 0 {
		goto h
	}
i:
	if b < 2 {
		goto a
	}
	T = c - 1
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if as != 0 {
		goto k
	}
l:
	ad = T - 1
	if uint32(d) < uint32(ad) {
		T = ad
		goto j
	}
	goto a
e:
	if b == 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = int32(uint32(ak) >> (uint(z) % 32))
	L = int32(uint32(n) >> 6)
	N = 3
	o = int32(uint32(n)>>4) & N
	p = int32(uint32(n)>>2) & N
	q = n & N
	r = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	al = base.B2i32(r < q)
	if r < q {
		goto m
	}
	e = r
n:
	am = base.B2i32(uint32(e) < uint32(p))
	if uint32(e) < uint32(p) {
		goto o
	}
	f = e
p:
	an = base.B2i32(uint32(f) < uint32(o))
	if uint32(f) < uint32(o) {
		goto q
	}
	s = f
r:
	if uint32(s) < uint32(L) {
		goto s
	}
	O = s
t:
	if r < q {
		goto b
	}
	if uint32(e) < uint32(p) {
		goto b
	}
	if uint32(f) < uint32(o) {
		goto b
	}
	if uint32(L) <= uint32(s) {
		goto u
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = O
u:
	if b < 2 {
		goto a
	}
	g = O
	P = c - 1
v:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = int32(uint32(t) >> 6)
	R = 3
	u = int32(uint32(t)>>4) & R
	v = int32(uint32(t)>>2) & R
	w = t & R
	ao = base.B2i32(g < w)
	if g < w {
		goto w
	}
	h = g
x:
	ap = base.B2i32(uint32(h) < uint32(v))
	if uint32(h) < uint32(v) {
		goto y
	}
	i = h
z:
	aq = base.B2i32(uint32(i) < uint32(u))
	if uint32(i) < uint32(u) {
		goto A
	}
	x = i
B:
	if uint32(x) < uint32(Q) {
		goto C
	}
	S = x
D:
	if g < w {
		goto c
	}
	if uint32(h) < uint32(v) {
		goto c
	}
	if uint32(i) < uint32(u) {
		goto c
	}
	if uint32(Q) <= uint32(x) {
		goto E
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = S
E:
	ac = P - 1
	if uint32(d) < uint32(ac) {
		g = S
		P = ac
		goto v
	}
	goto a
f:
	if b == 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	X = int32(uint32(ah) >> (uint(z) % 32))
	D = int32(uint32(X) >> 4)
	E = X & 15
	F = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	ai = base.B2i32(F < E)
	if F < E {
		goto F
	}
	j = F
G:
	if uint32(j) < uint32(D) {
		goto H
	}
	G = j
I:
	Y = 0
	if base.B2i32(ai == Y)&base.B2i32(uint32(D) <= uint32(j)) == Y {
		goto J
	}
K:
	if b < 2 {
		goto a
	}
	k = G
	H = c - 1
L:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = int32(uint32(Z) >> 4)
	J = Z & 15
	aj = base.B2i32(k < J)
	if k < J {
		goto M
	}
	l = k
N:
	if uint32(l) < uint32(I) {
		goto O
	}
	K = l
P:
	aa = 0
	if base.B2i32(aj == aa)&base.B2i32(uint32(I) <= uint32(l)) == aa {
		goto Q
	}
R:
	ab = H - 1
	if uint32(d) < uint32(ab) {
		k = K
		H = ab
		goto L
	}
	goto a
g:
	if b == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	A = c
	B = ag
S:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B < C {
		goto T
	}
	V = B
U:
	W = A - 1
	if uint32(d) < uint32(W) {
		A = W
		B = V
		goto S
	}
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = C
	V = C
	goto U
F:
	j = E
	goto G
H:
	G = D
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = G
	goto K
M:
	l = J
	goto N
O:
	K = I
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = K
	goto R
m:
	e = q
	goto n
o:
	f = p
	goto p
q:
	s = o
	goto r
s:
	O = L
	goto t
w:
	h = w
	goto x
y:
	i = v
	goto z
A:
	x = u
	goto B
C:
	S = Q
	goto D
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 1
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+428)) = 1
	goto l
}
func Fn22404(m *base.Module, l0 int32) {
	a := m.M
	var h, n, Q, w, e, f, x, g, i, y, j, k, z, R, l, S int32
	var T, A, U, o, B, C, p, D, q, V, E, F, W, X, r, G int32
	var Y, Z, aa, ab, ac, b, H, I, c, d, J, K, s, t, u, v int32
	var L, N, ad, ae, O, P int32
	var af int64
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 5 <= r {
		goto d
	}
	b = r
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = b
	if b <= 0 {
		goto a
	}
	H = b & 3
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 4 <= uint32(b) {
		goto f
	}
	t = h
g:
	u = t<<2 + l0 + 248
	v = I + t*84
	L = H
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	N = L - 1
	if N != 0 {
		u = u + 4
		v = v + 84
		L = N
		goto h
	}
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if ae != 0 {
		goto i
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+316)) = 270582939648
	P = O
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = P
i:
	return
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	e = n + w*36
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = f
	if f <= 0 {
		goto b
	}
	x = f & 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 4 <= uint32(f) {
		goto k
	}
	B = h
l:
	C = B << 2
	p = C + w*36 + n + 4
	D = x
	q = l0 + C + 248
m:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g + V*84
	E = 4
	F = D - 1
	if F != 0 {
		p = p + E
		D = F
		q = q + E
		goto m
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = W
	af = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = af
	X = *(*int32)(unsafe.Add(a, uint32(e)+32))
	P = X
	goto j
k:
	i = 0
	y = h
n:
	j = l0 + i
	k = i + e
	z = 4
	R = *(*int32)(unsafe.Add(a, uint32(k+z)))
	l = 84
	*(*int32)(unsafe.Add(a, uint32(j+248))) = g + R*l
	S = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(j+252))) = g + S*l
	T = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(j+256))) = g + T*l
	A = 16
	U = *(*int32)(unsafe.Add(a, uint32(k+A)))
	*(*int32)(unsafe.Add(a, uint32(j+260))) = g + U*l
	o = y + z
	if f&2147483644 != o {
		i = i + A
		y = o
		goto n
	}
	if x == 0 {
		goto b
	}
	B = o
	goto l
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 26
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.T0[aa].(func(*base.Module, int32))(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		b = ac
		goto e
	}
	return
f:
	c = I + 252
	d = l0 + 260
	J = h
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	K = 4
	*(*int32)(unsafe.Add(a, uint32(d-K))) = c - 84
	*(*int32)(unsafe.Add(a, uint32(d-8))) = c - 168
	*(*int32)(unsafe.Add(a, uint32(d-12))) = c - 252
	s = J + K
	if b&2147483644 != s {
		c = c + 336
		d = d + 16
		J = s
		goto o
	}
	if H == 0 {
		goto a
	}
	t = s
	goto g
}
func Fn22596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, al, y, am, z, an, A, B, C, D, E, e, g, F, G, H int32
	var I, J, K, b, c, h, i, p, q, L, ao, f, N, ap, aq, O int32
	var ar, as, at, j, r, au, d, k, av, l, aw, P, s, ax, Q, ay int32
	var R, az, t, aA, aB, aC, u, aD, aE, aF, S, T, U, V, W, X int32
	var Y, Z, aG, n, o, aa, ab, ac, ad, ae, aH, af, ag, aI, aJ, ah int32
	var aK, aL, aM, ai, v, aN, aj, aO, ak, aP, w, aQ, aR, aS int32
	x = l2 << 2
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x+al)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(am+x)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = an + l2<<3
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	F = *(*int32)(unsafe.Add(a, uint32(g)+52))
	G = *(*int32)(unsafe.Add(a, uint32(g)+48))
	H = *(*int32)(unsafe.Add(a, uint32(g)+44))
	I = *(*int32)(unsafe.Add(a, uint32(g)+40))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = int32(uint32(J) >> 1)
	if K != 0 {
		b = D
		c = E
		h = C
		i = B
		p = y
		q = z
		L = K
		for {
			ao = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
			f = 2
			N = ao << (uint(f) % 32)
			ap = *(*int32)(unsafe.Add(a, uint32(H+N)))
			aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
			O = aq << (uint(f) % 32)
			ar = *(*int32)(unsafe.Add(a, uint32(G+O)))
			as = *(*int32)(unsafe.Add(a, uint32(N+F)))
			at = *(*int32)(unsafe.Add(a, uint32(O+I)))
			j = e + at
			r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			au = int32(*(*uint8)(unsafe.Add(a, uint32(j+r))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(au)
			d = 1
			k = e + (ar+as)>>16
			av = int32(*(*uint8)(unsafe.Add(a, uint32(r+k))))
			*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(av)
			l = ap + e
			aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+l))))
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(aw)
			P = 3
			s = int32(*(*uint8)(unsafe.Add(a, uint32(h+d))))
			ax = int32(*(*uint8)(unsafe.Add(a, uint32(j+s))))
			*(*uint8)(unsafe.Add(a, uint32(c+P))) = uint8(ax)
			Q = 4
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(s+k))))
			*(*uint8)(unsafe.Add(a, uint32(c+Q))) = uint8(ay)
			R = 5
			az = int32(*(*uint8)(unsafe.Add(a, uint32(s+l))))
			*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(az)
			t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(j+t))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aA)
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(t+k))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(aB)
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(t+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(aC)
			u = int32(*(*uint8)(unsafe.Add(a, uint32(i+d))))
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(j+u))))
			*(*uint8)(unsafe.Add(a, uint32(b+P))) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+k))))
			*(*uint8)(unsafe.Add(a, uint32(b+Q))) = uint8(aE)
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(u+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+R))) = uint8(aF)
			S = i + f
			T = 6
			U = c + T
			V = h + f
			W = b + T
			X = p + d
			Y = q + d
			Z = L - d
			if Z != 0 {
				b = W
				c = U
				h = V
				i = S
				p = X
				q = Y
				L = Z
				continue
			}
			break
			break
		}
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		n = W
		o = U
		aa = V
		ab = S
		ac = X
		ad = Y
		ae = aG
	} else {
		n = D
		o = E
		aa = C
		ab = B
		ac = y
		ad = z
		ae = J
	}
	if ae&1 != 0 {
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		af = 2
		ag = aH << (uint(af) % 32)
		aI = *(*int32)(unsafe.Add(a, uint32(H+ag)))
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		ah = aJ << (uint(af) % 32)
		aK = *(*int32)(unsafe.Add(a, uint32(G+ah)))
		aL = *(*int32)(unsafe.Add(a, uint32(ag+F)))
		aM = *(*int32)(unsafe.Add(a, uint32(ah+I)))
		ai = e + aM
		v = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(ai+v))))
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aN)
		aj = e + (aL+aK)>>16
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(v+aj))))
		*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(aO)
		ak = aI + e
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(v+ak))))
		*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(aP)
		w = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ai+w))))
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aQ)
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(w+aj))))
		*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(aR)
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(w+ak))))
		*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(aS)
	} else {
	}
	return
}
func Fn22671(m *base.Module, l0 int32) {
	a := m.M
	var d, b, j, k, l, n, o, p, q, r, e, c, s, t, u, v int32
	var w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, f, Q float32
	var R, g, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af float32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, h, aq, ar, i, as, at float32
	var au, av, aw, ax, ay, az, aA, aB float32
	d = 0
	for {
		b = l0 + d
		j = b + 16
		B = *(*float32)(unsafe.Add(a, uint32(b)))
		k = b + 28
		C = *(*float32)(unsafe.Add(a, uint32(k)))
		D = base.F32_add(B, C)
		l = b + 12
		E = *(*float32)(unsafe.Add(a, uint32(l)))
		F = *(*float32)(unsafe.Add(a, uint32(j)))
		G = base.F32_add(E, F)
		H = base.F32_add(D, G)
		n = b + 4
		I = *(*float32)(unsafe.Add(a, uint32(n)))
		o = b + 24
		J = *(*float32)(unsafe.Add(a, uint32(o)))
		K = base.F32_add(I, J)
		p = b + 8
		L = *(*float32)(unsafe.Add(a, uint32(p)))
		q = b + 20
		N = *(*float32)(unsafe.Add(a, uint32(q)))
		O = base.F32_add(L, N)
		P = base.F32_add(K, O)
		*(*float32)(unsafe.Add(a, uint32(j))) = base.F32_sub(H, P)
		*(*float32)(unsafe.Add(a, uint32(b))) = base.F32_add(P, H)
		f = base.F32_sub(D, G)
		Q = float32(0.70710677)
		R = base.F32_mul(base.F32_add(f, base.F32_sub(K, O)), Q)
		*(*float32)(unsafe.Add(a, uint32(o))) = base.F32_sub(f, R)
		*(*float32)(unsafe.Add(a, uint32(p))) = base.F32_add(f, R)
		g = base.F32_sub(B, C)
		S = base.F32_sub(I, J)
		T = base.F32_sub(L, N)
		U = base.F32_mul(base.F32_add(S, T), Q)
		V = base.F32_sub(g, U)
		W = base.F32_add(T, base.F32_sub(E, F))
		X = base.F32_add(g, S)
		Y = base.F32_mul(base.F32_sub(W, X), float32(0.38268343))
		Z = base.F32_add(base.F32_mul(W, float32(0.5411961)), Y)
		*(*float32)(unsafe.Add(a, uint32(q))) = base.F32_add(V, Z)
		*(*float32)(unsafe.Add(a, uint32(l))) = base.F32_sub(V, Z)
		aa = base.F32_add(g, U)
		ab = base.F32_add(base.F32_mul(X, float32(1.306563)), Y)
		*(*float32)(unsafe.Add(a, uint32(k))) = base.F32_sub(aa, ab)
		*(*float32)(unsafe.Add(a, uint32(n))) = base.F32_add(aa, ab)
		r = d + 32
		if r != 256 {
			d = r
			continue
		}
		break
		break
	}
	e = 0
	for {
		c = l0 + e
		s = c + 128
		ac = *(*float32)(unsafe.Add(a, uint32(c)))
		t = c + 224
		ad = *(*float32)(unsafe.Add(a, uint32(t)))
		ae = base.F32_add(ac, ad)
		u = c + 96
		af = *(*float32)(unsafe.Add(a, uint32(u)))
		ag = *(*float32)(unsafe.Add(a, uint32(s)))
		ah = base.F32_add(af, ag)
		ai = base.F32_add(ae, ah)
		v = 32
		w = c + v
		aj = *(*float32)(unsafe.Add(a, uint32(w)))
		x = c + 192
		ak = *(*float32)(unsafe.Add(a, uint32(x)))
		al = base.F32_add(aj, ak)
		y = c - -64
		am = *(*float32)(unsafe.Add(a, uint32(y)))
		z = c + 160
		an = *(*float32)(unsafe.Add(a, uint32(z)))
		ao = base.F32_add(am, an)
		ap = base.F32_add(al, ao)
		*(*float32)(unsafe.Add(a, uint32(s))) = base.F32_sub(ai, ap)
		*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_add(ap, ai)
		h = base.F32_sub(ae, ah)
		aq = float32(0.70710677)
		ar = base.F32_mul(base.F32_add(h, base.F32_sub(al, ao)), aq)
		*(*float32)(unsafe.Add(a, uint32(x))) = base.F32_sub(h, ar)
		*(*float32)(unsafe.Add(a, uint32(y))) = base.F32_add(h, ar)
		i = base.F32_sub(ac, ad)
		as = base.F32_sub(aj, ak)
		at = base.F32_sub(am, an)
		au = base.F32_mul(base.F32_add(as, at), aq)
		av = base.F32_sub(i, au)
		aw = base.F32_add(at, base.F32_sub(af, ag))
		ax = base.F32_add(i, as)
		ay = base.F32_mul(base.F32_sub(aw, ax), float32(0.38268343))
		az = base.F32_add(base.F32_mul(aw, float32(0.5411961)), ay)
		*(*float32)(unsafe.Add(a, uint32(z))) = base.F32_add(av, az)
		*(*float32)(unsafe.Add(a, uint32(u))) = base.F32_sub(av, az)
		aA = base.F32_add(i, au)
		aB = base.F32_add(base.F32_mul(ax, float32(1.306563)), ay)
		*(*float32)(unsafe.Add(a, uint32(t))) = base.F32_sub(aA, aB)
		*(*float32)(unsafe.Add(a, uint32(w))) = base.F32_add(aA, aB)
		A = e + 4
		if A != v {
			e = A
			continue
		}
		break
		break
	}
	return
}
func Fn23027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, f, g, h, i, j, k, d, e, l int32
	_, _ = h, j
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1864)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1800)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1672)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1608)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1416)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1352)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1288)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1224)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1160)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1096)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1032)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+968)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+904)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+840)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+776)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+648)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+584)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+392)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+328)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+264)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+200)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(c)
	b = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+1860)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1796)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1732)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1668)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1604)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1476)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1412)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1348)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1284)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1220)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1156)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1092)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23891328
	f = Fn25528(m, l0+1928, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn25525(m, l0+1964)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn25525(m, l0+2000)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2426)) = 0
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2364)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2360)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2300)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2296)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2236)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2172)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2168)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2108)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2104)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+2044)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = b
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+2434)) = uint8(e)
	Fn23024(m, l0, f, l2, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return l0
	}
a:
	return 0
}
func Fn23178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, p, c, H, q, g, I, d, r, h, s, J, K, t int32
	var u, v, b, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, w, i, x, j, ac, ad, y, z, k, ae, af, ag, ah int32
	var A, ai, aj, ak, al, am, l, an, ao, ap, aq, ar, e, as, at, B int32
	var n, f, C, au, o, av, aw, ax, ay int32
	var D, az int64
	var aA, aB float64
	_, _, _, _, _, _, _, _, _, _, _, _ = J, L, O, Q, S, U, W, Y, aa, ac, ag, ap
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto f
	}
	if l0 == l1 {
		goto d
	}
	Fn23177(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	switch p {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 5:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 6:
		goto l
	default:
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if am != 0 {
		goto m
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ar == 0 {
		goto d
	}
	e = Fn25405(m, 4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(at)))
	if B != 0 {
		goto o
	}
	n = 9355702
p:
	f = Fn27955(m, n)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if f == C {
		goto c
	}
	Fn24872(m, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = Fn25405(m, f+1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o == 0 {
		goto c
	}
	if f != 0 {
		goto q
	}
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+f))) = uint8(ax)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
d:
	ay = m.G0
	m.G0 = ay + 32
	return l0
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	goto b
g:
	aB = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aB
	goto b
i:
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	goto b
h:
	aA = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aA
	goto b
j:
	k = Fn25405(m, 64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto b
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = base.I64_extend_i32_u(c) * 96
	if base.I32_wrap_i64(int64(uint64(D)>>32)) != 0 {
		goto u
	}
	q = base.I32_wrap_i64(D) | 8
v:
	g = Fn25405(m, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	d = g + 8
	if c == 0 {
		goto e
	}
	r = c & 7
	if r != 0 {
		goto x
	}
	v = d
y:
	if 7 <= uint32((c-1)&134217727) {
		goto z
	}
A:
	if c <= 0 {
		goto e
	}
	i = d
	x = c
	j = H
B:
	ac = Fn23178(m, i, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 96
	z = x - 1
	if z != 0 {
		i = i + y
		x = z
		j = j + y
		goto B
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	goto b
u:
	q = -1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
x:
	h = d
	s = r
C:
	J = Fn23174(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	t = h + 96
	u = s - 1
	if u != 0 {
		h = t
		s = u
		goto C
	}
	v = t
	goto y
z:
	b = v
D:
	L = Fn23174(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn23174(m, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn23174(m, b+192)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn23174(m, b+288)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn23174(m, b+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn23174(m, b+480)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn23174(m, b+576)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn23174(m, b+672)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = b + 768
	if w != d+c*96 {
		b = w
		goto D
	}
	goto A
s:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = Fn26640(m, k, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto t
m:
	l = Fn25405(m, 64)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	goto n
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = Fn23532(m, l, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto F
o:
	n = B
	goto p
q:
	base.MemoryCopy(m, o, n, f)
	goto r
}
func Fn23567(m *base.Module, l0 int32) {
	a := m.M
	var f, i, s, g, t, u, K, v, L, j, k, w, l, N, x int64
	var O, c, P, Q, R, S, T, n, y, z, U, b, A, h, V, B int32
	var W, d, C, o, X, D, E, Y, p, F, q, e, Z, aa, G, ab int32
	var ac, ad, ae, H, I, r, af, ag, ah, J, ai int32
	var aj float64
	f = 0
	O = m.G0
	c = O - 48
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = *(*float64)(unsafe.Add(a, uint32(l0)+24))
	Fn23528(m, aj, c+16, 18, c+15, c+8, c+4)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 1 {
		goto d
	}
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i
	y = 16
	z = c + y
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b <= y {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b <= d {
		goto a
	}
	C = b << 1
	o = Fn25405(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != 0 {
		goto h
	}
i:
	E = b - d
	if E != 0 {
		goto j
	}
k:
	Fn25407(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
a:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(p)
	F = b + z
	q = F - p
	e = 0
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = 48
	ab = aa - G
	*(*uint8)(unsafe.Add(a, uint32(Z+e))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F+(e^-2)))))
	ae = ad - G
	*(*uint8)(unsafe.Add(a, uint32(ac+e+1))) = uint8(ae)
	H = 2
	I = q - H
	r = e + H
	if b&2147483646 != r {
		q = I
		e = r
		goto l
	}
	if b&p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ah = ag - 48
	*(*uint8)(unsafe.Add(a, uint32(af+r))) = uint8(ah)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	J = U - b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+57)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J + P
	m.G0 = c + 48
	return
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25407(m, R)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(T)
		goto e
	}
b:
	return
f:
	if b <= 0 {
		goto m
	}
	A = b + z
	if b != 1 {
		goto n
	}
	w = f
	l = f
o:
	N = int64(*(*int8)(unsafe.Add(a, uint32(A+(base.I32_wrap_i64(l)^-1)))))
	x = (N-48)<<(uint(l<<2)%64) | w
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = x
	goto c
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
n:
	s = base.I64_extend_i32_u(b)
	h = A - 2
	g = 4
	t = f
	u = f
q:
	K = int64(*(*int8)(unsafe.Add(a, uint32(h+1))))
	v = 48
	L = int64(*(*int8)(unsafe.Add(a, uint32(h))))
	j = (K-v)<<(uint(g-4)%64) | t | (L-v)<<(uint(g)%64)
	k = u + 2
	if s&2147483646 != k {
		h = h - 2
		g = g + 8
		t = j
		u = k
		goto q
	}
	if s&1 == 0 {
		x = j
		goto p
	}
	w = j
	l = k
	goto o
g:
	B = Fn25405(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	if b == 0 {
		goto a
	}
	base.MemoryFill(m, B, int32(0), b)
	goto a
h:
	base.MemoryCopy(m, o, D, d)
	goto i
j:
	base.MemoryFill(m, d+o, int32(0), E)
	goto k
}
func Fn23968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, v, b, w, x, y, e, z, h, l, n, A, o, B, p, C int32
	var c, D, i, E, f, q, r, F, G, H, I, J, s, K, d, L int32
	var j, N, g, t, u, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am int64
	_, _, _, _, _, _, _ = T, V, X, Z, ab, ad, af
	k = 0
	v = m.G0
	b = v - 528
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23916648
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 24307284
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn26687(m, b+200, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if w&1 != 0 {
		goto b
	}
	e = 23916684
c:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if z == 0 {
		goto d
	}
	h = e + 2
	l = k
e:
	n = l + 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if A != 0 {
		h = h + 2
		l = n
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = e
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn26630(m, b+264, b+200, b+56)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23916688
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 24307284
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn26687(m, b+136, b+40)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	Fn26627(m, b+328, b+264, b+136)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23916698
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn26630(m, b+392, b+328, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23916688
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 24307284
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn26687(m, b+72, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	Fn26627(m, b+456, b+392, b+72)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 23916702
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn26630(m, l0, b+456, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26647(m, b+456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26647(m, b+72)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26647(m, b+392)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26647(m, b+328)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26647(m, b+136)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26647(m, b+264)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26647(m, b+200)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		m.G0 = b + 528
		return
	}
a:
	return
b:
	e = 23916662
	goto c
d:
	o = k
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = C
	c = b + 136
	D = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if i == 0 {
		goto k
	}
	f = Fn26892(m, i)
	a = m.M
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if f <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	r = q | -32
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto h
k:
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	goto n
l:
	r = q&31 | f<<5
	goto m
i:
	K = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = K
	d = b + 72
	L = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	j = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if j == 0 {
		goto o
	}
	g = Fn26892(m, j)
	a = m.M
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if g <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	u = t | -32
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	goto j
o:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(N)
	goto r
p:
	u = t&31 | g<<5
	goto q
}
func Fn24105(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var C, am, D, q, an, E, ao, F, G, e, r, H, s, I, g, ap int32
	var t, J, c, h, K, aq, ar, L, N, u, as int32
	var O, d, i, P, j, v, Q, w, R, S, T, k, x, U, y, V int64
	var W, b, X, l, z, Y, Z, at, aa, n, ab, ac, ad, ae, af, A int64
	var au, B, ag, o, ah, ai, av int64
	var p, aj, f, ak, al float64
	_ = ao
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	O = *(*int64)(unsafe.Add(a, uint32(am)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 2 <= uint32(D) {
		goto f
	}
	n = O
g:
	ab = 0
	p = base.F64_add(base.F64_mul(l1, base.F64_convert_i64_s(n)), float64(0.5))
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(p)&9223372036854775807)) == 0 {
		goto h
	}
	ae = ab
i:
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(float64(1.8014398509481984e+16))&9223372036854775807)) == 0 {
		goto j
	}
	af = ab
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto l
	}
	H = 0
	s = e
	A = af
	I = H
	g = H
m:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int64)(unsafe.Add(a, uint32(ap)))
	B = base.I64_rem_s(au*ae, n)
	ag = n - B
	if ag < B {
		goto n
	}
	o = B
o:
	if A <= o {
		ah = A
		t = I
		goto b
	}
	if o != 0 {
		ah = o
		t = g
		goto b
	}
	c = g
c:
	h = c + 1
	if uint32(h) < uint32(r) {
		goto p
	}
	if e != 0 {
		u = c
		goto a
	}
	return 0
f:
	d = O
	q = 1
q:
	an = *(*int32)(unsafe.Add(a, uint32(C+q<<2)))
	i = *(*int64)(unsafe.Add(a, uint32(an)))
	if base.I32_wrap_i64(i|d)&1 != 0 {
		goto r
	}
	j = d
	v = i
	Q = 0
s:
	w = 1
	R = Q + w
	S = v >> (uint(w) % 64)
	T = j >> (uint(w) % 64)
	if (j|v)&2 == 0 {
		j = T
		v = S
		Q = R
		goto s
	}
	k = T
	x = S
	U = R
	E = base.B2i32(j&2 == 0)
t:
	if E != 0 {
		goto u
	}
	y = 0 - x
v:
	if y != 0 {
		goto w
	}
	Z = k
x:
	at = base.I64_div_s(d, Z<<(uint(U)%64))
	aa = at * i
	F = q + 1
	if F != D {
		d = aa
		q = F
		goto q
	}
	n = aa
	goto g
r:
	P = 0
	k = d
	x = i
	U = P
	E = base.B2i32(d&1 == P)
	goto t
u:
	y = k
	goto v
w:
	V = k
	W = x
	b = y
d:
	X = 1
	if b&X == 0 {
		b = b >> (uint(X) % 64)
		goto d
	}
	ao = base.B2i32(0 < b)
	if 0 < b {
		goto y
	}
	l = V
z:
	if 0 < b {
		goto A
	}
	z = 0 - b
B:
	Y = l - z
	if Y != 0 {
		V = l
		W = z
		b = Y
		goto d
	}
	Z = l
	goto x
y:
	l = b
	goto z
A:
	z = W
	goto B
h:
	aj = float64(-1.8014398509481984e+16)
	if base.F64_lt(p, aj) != 0 {
		f = aj
		goto e
	}
	if base.F64_gt(p, float64(1.8014398509481984e+16)) == 0 {
		f = p
		goto e
	}
	f = float64(1.8014398509481984e+16)
e:
	G = base.F64_lt(f, float64(0))
	if G != 0 {
		goto C
	}
	ak = f
D:
	ac = base.I64_trunc_sat_f64_s(base.F64_floor(ak))
	if G != 0 {
		goto E
	}
	ad = ac
F:
	ae = ad
	goto i
C:
	ak = base.F64_neg(f)
	goto D
E:
	ad = 0 - ac
	goto F
j:
	af = 18014398509481984
	goto k
l:
	c = 0
	goto c
G:
	c = t
	goto c
b:
	J = g + 1
	if r != J {
		s = s + 4
		A = ah
		I = t
		g = J
		goto m
	}
	goto G
n:
	o = ag
	goto o
a:
	as = *(*int32)(unsafe.Add(a, uint32(e+u<<2)))
	return as
p:
	K = 2
	aq = *(*int32)(unsafe.Add(a, uint32(e+h<<(uint(K)%32))))
	ai = *(*int64)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(e+c<<(uint(K)%32))))
	av = *(*int64)(unsafe.Add(a, uint32(ar)))
	if ai != av {
		u = c
		goto a
	}
	al = base.F64_mul(l1, base.F64_convert_i64_s(ai))
	if base.F64_ge(al, float64(2)) != 0 {
		goto H
	}
	L = c
I:
	if base.F64_lt(al, float64(0.5)) != 0 {
		goto J
	}
	N = L
K:
	u = N
	goto a
H:
	L = h
	goto I
J:
	N = h
	goto K
}
func Fn24133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var o, O, b, P, Q, R, d, S, c, t, T, A, B, h, u, i int32
	var U, V, W, j, X, Y, k, Z, aa, ab, ac, ad, p, ae, af, ag int32
	var ah, ai, l, f, aj, C, q, ak, D, al, r, am, an, v, ao, w int32
	var E, F, ap, G, aq, s, ar, as, at, au, x, H, e, g, av, aw int32
	var ax, I, J, ay, az, aA, aB, y, K, L, aC, z, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, N int32
	var n int64
	var aT, aU float64
	_, _, _, _, _, _ = am, ar, av, aK, aP, aR
	o = 0
	O = m.G0
	b = O - 256
	m.G0 = b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if P == o {
		goto g
	}
	d = Fn26640(m, b+192, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 23988876
	c = b + 112
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(t)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if A < 0 {
		goto h
	}
	B = A >> 5
i:
	if B <= 0 {
		y = o
		goto e
	}
	h = o
	u = o
j:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	i = Fn23174(m, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn24109(m, V, d, b+180, float64(10), l6, l7, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = Fn23184(m, i, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l5 == 0 {
		l = j
		f = h
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Y != 0 {
		C = j
		q = h
		goto k
	}
	if h != 0 {
		p = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = Fn23914(m, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aa {
		goto l
	}
	if k != 0 {
		p = k
		goto f
	}
	l = j
	f = 0
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aj == 0 {
		e = f
		g = u
		goto c
	}
	C = l
	q = f
k:
	Fn23572(m, c, base.I32_extend8_s(C), 0, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+184))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = D + al
	r = 0
	am = Fn26644(m, d, r, D, r, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = u + 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if w < 0 {
		goto m
	}
	E = w >> 5
n:
	if E <= 0 {
		e = q
		g = v
		goto c
	}
	F = w
o:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&2 != 0 {
		goto p
	}
	G = ap
q:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if aq != 32 {
		e = q
		g = v
		goto c
	}
	s = 0
	ar = Fn26644(m, d, s, 1, s, s, s)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if x < 0 {
		goto r
	}
	H = x >> 5
s:
	if 0 < H {
		F = x
		goto o
	}
	e = q
	g = v
c:
	av = Fn23181(m, i)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if I < 0 {
		goto t
	}
	J = I >> 5
u:
	if 0 < J {
		goto v
	}
w:
	if e == 0 {
		y = g
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.T0[aA].(func(*base.Module, int32))(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	y = g
e:
	K = 0
	L = K - y
	aC = m.G0
	z = aC - 16
	m.G0 = z
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD == K {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = Fn25721(m, aE, L, b+120)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = Fn25721(m, aG, L, b+144)
	a = m.M
	if (aF|aH)&255 != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = Fn25721(m, aI, aJ, z+12)
	a = m.M
d:
	m.G0 = z + 16
	aT = Fn23553(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	aU = m.T0[aN].(func(*base.Module, int32, float64, float64) float64)(m, l0, aT, l3)
	a = m.M
	Fn23187(m, l8, aU)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn23530(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn26647(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	N = 1
x:
	m.G0 = b + 256
	return N
g:
	Q = Fn24121(m, l0, l1, l2, l3, float64(0), l5, l6, l7, l8)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		N = Q
		goto x
	}
a:
	return 0
h:
	B = T
	goto i
f:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+80))
	m.T0[af].(func(*base.Module, int32, int32, int32, int32))(m, p, d, i, b+180)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn23184(m, i, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = ah
	f = p
	goto b
l:
	if k == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.T0[ac].(func(*base.Module, int32))(m, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = j
	f = 0
	goto b
y:
	l = j
	f = 0
	goto b
m:
	E = ao
	goto n
p:
	G = d + 6
	goto q
r:
	H = au
	goto s
t:
	J = ax
	goto u
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ay != 0 {
		h = e
		u = g
		goto j
	}
	goto w
	goto d
}
func Fn25062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, aw, ax, ay, j, V, W, f, g, c, az, aA, X, Y, n, d int32
	var o, aB, aC, aD, aE, aF, aG, aH, F, x, aI, P, aJ, p, aK, aL int32
	var Z, q, aM, aN, r, aO, aP, aQ, aR, aS, aT, G, aU, k, aa, ab int32
	var aV, aW, aX, aY, ac, ad, ae, af, ag, aZ, y, s, ah, H, I, a0 int32
	var h, b, ai, i, a1, a2, aj, z, ak, J, e, t, a3, a4, a5, a6 int32
	var a7, a8, a9, K, A, ba, Q, bb, u, bc, bd, al, v, be, bf, w int32
	var bg, bh, bi, bj, bk, bl, L, bm, l, am, an, bn, bo, bp, bq, ao int32
	var ap, aq, ar, as, br, B, R, bs, C, S, bt, at, bu, N, bv, D int32
	var bw, au, E, T, av, bx, U int32
	O = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O < aw {
		U = O
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	j = ay
	V = ax
	W = O
u:
	f = j + 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(g) < uint32(az) {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(g)>>8)))))
	if X == 0 {
		goto w
	}
	if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&X == 0 {
		goto x
	}
	if g&64512 != 55296 {
		n = f
		d = g
		goto f
	}
	if f == V {
		n = f
		d = g
		goto f
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if Y&64512 != 56320 {
		n = f
		d = g
		goto f
	}
	n = j + 4
	d = g<<10 + Y - 56613888
f:
	if d&-1024 != 55296 {
		goto y
	}
	P = 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(P) < uint32(aJ) {
		k = P
		goto c
	}
	p = P
z:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if uint32(aK) <= uint32(p) {
		y = 0
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(aL) <= uint32(p) {
		k = p
		goto c
	}
	Z = p & 6
	if 3 <= uint32(Z) {
		goto A
	}
	s = int32(uint32(Z) >> 1)
n:
	ah = int32(uint32(s) >> 8)
	if ah != 0 {
		goto B
	}
	H = n
	I = s
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if j == a0 {
		E = H
		T = I
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = j
p:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(bx)
	U = 1
m:
	return U
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = E
	goto p
o:
	if T&255 != 0 {
		goto D
	}
q:
	goto C
B:
	if uint32(ah) < uint32(W&255) {
		goto r
	}
	switch s - 33154 {
	case 0, 2:
		goto r
	default:
		E = n
		T = s
		goto o
	}
v:
	H = f
	I = 0
	goto g
w:
	H = f
	I = 0
	goto g
x:
	H = f
	I = 0
	goto g
a:
	s = y
	goto n
c:
	aa = 0
	ab = k & 65535
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if uint32(ab) <= uint32(aV) {
		y = aa
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if ab == aW|1 {
		y = aa
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(k&65535) < uint32(ac) {
		goto E
	}
	ad = aY + (k - ac)
F:
	ae = aX + ad&65534
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	ag = int32(uint32(af) >> 8)
	if af&128 == 0 {
		y = ag
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae-1))))
	y = aZ<<8 | ag
	goto a
y:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(d) <= 65535 {
		goto G
	}
	if uint32(d) <= 1114111 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	F = aH - 1
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aB+F<<1))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(x) < uint32(aI) {
		k = x
		goto c
	}
	if uint32(x) < 64512 {
		p = x
		goto z
	}
	s = int32(uint32(x)>>1) & 255 * 257
	goto n
G:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+int32(uint32(d)>>5)&134217726))))
	F = aD + d&63
	goto h
H:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if !(aE <= d) {
		aG = Fn26316(m, o, d)
		a = m.M
		F = aG
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	F = aF - 2
	goto h
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	r = d + int32(uint32(p)>>3) - aN
	if uint32(r) <= 65535 {
		goto I
	}
	if uint32(r) <= 1114111 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = aT - 1
i:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aM+G<<1))))
	k = aU
	goto c
I:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(r)>>5)&134217726))))
	G = aP + r&63
	goto i
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if !(aQ <= r) {
		aS = Fn26316(m, q, r)
		a = m.M
		G = aS
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	G = aR - 2
	goto i
E:
	ad = k
	goto F
r:
	h = n
K:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if h == ai {
		C = b
		goto d
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(i) < uint32(a1) {
		C = b
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(i)>>8)))))
	if aj == 0 {
		C = b
		goto d
	}
	if int32(1)<<(uint(int32(uint32(i)>>5)&7)%32)&aj == 0 {
		C = b
		goto d
	}
	z = h + 2
	if i&64512 != 55296 {
		J = z
		e = i
		goto j
	}
	if z == ai {
		J = z
		e = i
		goto j
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ak&64512 != 56320 {
		J = z
		e = i
		goto j
	}
	J = h + 4
	e = i<<10 + ak - 56613888
j:
	if e&-1024 != 55296 {
		goto L
	}
	Q = 1
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(Q) < uint32(bb) {
		l = Q
		goto e
	}
	u = Q
M:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(bc) <= uint32(u) {
		B = 0
		goto b
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(bd) <= uint32(u) {
		l = u
		goto e
	}
	al = u & 6
	if 3 <= uint32(al) {
		goto N
	}
	R = int32(uint32(al) >> 1)
s:
	if 255 < uint32(R) {
		h = J
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	C = bs
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	Fn25687(m, C, S, h, l0+408, (h-S)>>1, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto O
	}
	at = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at < bu {
		U = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = S
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+412)))
	if N&17 != 0 {
		D = 0
		goto t
	}
	if N&2 != 0 {
		D = l0 + 414
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	D = bv
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = D
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if N < 0 {
		goto P
	}
	au = N >> 5
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = D + au<<1
	goto p
b:
	R = B
	goto s
e:
	am = 0
	an = l & 65535
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(an) <= uint32(bn) {
		B = am
		goto b
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if an == bo|1 {
		B = am
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(l&65535) < uint32(ao) {
		goto R
	}
	ap = bq + (l - ao)
S:
	aq = bp + ap&65534
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	as = int32(uint32(ar) >> 8)
	if ar&128 == 0 {
		B = as
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq-1))))
	B = br<<8 | as
	goto b
L:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(e) <= 65535 {
		goto T
	}
	if uint32(e) <= 1114111 {
		goto U
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = a9 - 1
k:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(a3+K<<1))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(A) < uint32(ba) {
		l = A
		goto e
	}
	if uint32(A) < 64512 {
		u = A
		goto M
	}
	R = int32(uint32(A)>>1) & 255 * 257
	goto s
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+int32(uint32(e)>>5)&134217726))))
	K = a5 + e&63
	goto k
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if !(a6 <= e) {
		a8 = Fn26316(m, t, e)
		a = m.M
		K = a8
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = a7 - 2
	goto k
N:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	w = e + int32(uint32(u)>>3) - bf
	if uint32(w) <= 65535 {
		goto V
	}
	if uint32(w) <= 1114111 {
		goto W
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	L = bl - 1
l:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(be+L<<1))))
	l = bm
	goto e
V:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+int32(uint32(w)>>5)&134217726))))
	L = bh + w&63
	goto l
W:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(bi <= w) {
		bk = Fn26316(m, v, w)
		a = m.M
		L = bk
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	L = bj - 2
	goto l
R:
	ap = l
	goto S
O:
	return 0
P:
	au = bw
	goto Q
D:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if E != av {
		j = E
		V = av
		W = T
		goto u
	}
	goto q
	goto q
}
func Fn25391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, at, b, au, av, A, B, C, D, aw, E, F, ax, G, h, n int32
	var H, I, ay, J, az, aA, aB, aC, o, aD, aE, aF, aG, aH, K, p int32
	var aI, aJ, aK, aL, aM, L, N, f, aN, q, r, aO, s, O, c, P int32
	var Q, R, g, d, t, aP, aQ, aR, aS, aT, S, u, aU, aV, aW, aX int32
	var T, U, V, W, X, aY, Y, i, v, aZ, Z, j, aa, w, e, a0 int32
	var a1, a2, ab, ac, ad, ae, a3, af, ag, a4, a5, a6, x, a7, a8, a9 int32
	var ba, ah, ai, aj, ak, al, bb, am, k, y, bc, an, l, bd, be, ao int32
	var ap, bf, aq, ar, bg, bh, as, bi int32
	_, _, _, _, _ = aE, a4, a8, bd, bg
	z = 0
	at = m.G0
	b = at - 128
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z < au {
		goto b
	}
	if 9 <= l4 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if A < 0 {
		goto k
	}
	B = A >> 5
l:
	if 3 <= B {
		goto m
	}
	C = 0
	D = 2147483647
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if E&2 != 0 {
		goto n
	}
	F = aw
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = base.I32_extend16_s(E)
	if G < 0 {
		goto p
	}
	h = G >> 5
q:
	if C < h {
		goto r
	}
	n = h
s:
	H = h - n
	if D < H {
		goto t
	}
	I = H
u:
	ay = Fn26901(m, F+n<<1, I)
	a = m.M
	if ay <= 1 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if K < aH {
		goto b
	}
w:
	p = b + 76
	Fn26369(m, p, 15812, 15813, 0, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aJ {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 15796
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aK {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = 15796
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if L < 0 {
		goto x
	}
	N = L >> 5
y:
	if N <= 0 {
		goto d
	}
	f = z
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto A
	}
	r = q >> 5
B:
	if uint32(r) <= uint32(f) {
		g = 65535
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q&2 != 0 {
		goto C
	}
	s = aO
D:
	O = s + f<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if c&63488 != 55296 {
		g = c
		goto c
	}
	if c&1024 == 0 {
		goto E
	}
	if f <= 0 {
		g = c
		goto c
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(O-2))))
	if R&64512 != 55296 {
		g = c
		goto c
	}
	g = c + R<<10 - 56613888
c:
	d = g
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	t = Fn26640(m, b+4, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	aQ = Fn25627(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto f
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn26386(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if uint32(d) < 65536 {
		goto G
	}
	S = 2
H:
	u = 0
	aU = Fn26644(m, t, f, S, u, u, u)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn25391(m, aU, l1, b+72, l3, l4+1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aX {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = b + 68
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = V + 1
	X = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if X <= W {
		goto I
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	Y = 12
	i = aY + V*Y + Y
	v = W
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= aZ {
		goto K
	}
	Z = v + 1
	if Z < X {
		i = i + 12
		v = Z
		goto J
	}
	j = 0
h:
	if j == 0 {
		goto f
	}
	aa = j
L:
	w = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e = Fn25405(m, 64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if e == 0 {
		goto M
	}
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	if uint32(d) <= 65535 {
		goto N
	}
	if 1114111 < uint32(d) {
		goto O
	}
	a2 = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(a2)
	ab = d&1023 | -9216
	ac = 8
	ad = 66
P:
	*(*uint16)(unsafe.Add(a, uint32(e+ac))) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ad)
O:
	ae = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if af < ae {
		goto Q
	}
	ag = af >> 5
R:
	a4 = Fn26686(m, e, w, ae, ag)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = Fn25405(m, 64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if x != 0 {
		goto S
	}
T:
	Fn26378(m, a6, x, e, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = b + 68
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = aj + 1
	al = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	if al <= ak {
		goto U
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	am = 12
	k = bb + aj*am + am
	y = ak
V:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= bc {
		goto W
	}
	an = y + 1
	if an < al {
		k = k + 12
		y = an
		goto V
	}
	l = 0
i:
	if l != 0 {
		aa = l
		goto L
	}
f:
	bd = Fn26647(m, t)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if uint32(d) < 65536 {
		goto X
	}
	ao = 2
Y:
	ap = ao + f
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aq < 0 {
		goto Z
	}
	ar = aq >> 5
aa:
	if ap < ar {
		f = ap
		goto z
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto b
	}
	Fn26371(m, as)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	goto b
k:
	B = av
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto w
n:
	F = l0 + 6
	goto o
p:
	h = ax
	goto q
r:
	n = C
	goto s
t:
	I = D
	goto u
v:
	J = Fn25405(m, 64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if J == 0 {
		goto ab
	}
	aA = Fn26640(m, J, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = Fn25405(m, 64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if o != 0 {
		goto ac
	}
ad:
	Fn26378(m, aC, o, aA, l3)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		goto b
	}
a:
	return
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
ac:
	aE = Fn26640(m, o, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto ad
x:
	N = aM
	goto y
ae:
	bg = Fn26647(m, t)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
g:
	goto ae
A:
	r = aN
	goto B
C:
	s = l0 + 6
	goto D
E:
	P = f + 1
	if P == r {
		g = c
		goto c
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(s+P<<1))))
	if Q&64512 != 56320 {
		g = c
		goto c
	}
	d = c<<10 + Q - 56613888
	goto F
G:
	S = 1
	goto H
I:
	j = 0
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	j = i
	goto h
M:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto g
N:
	ab = d
	ac = 6
	ad = 34
	goto P
Q:
	ag = a3
	goto R
S:
	a8 = Fn26640(m, x, e)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto T
U:
	l = 0
	goto i
W:
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	l = k
	goto i
X:
	ao = 1
	goto Y
Z:
	ar = bf
	goto aa
}
func Fn26061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b <= 0 {
		goto b
	}
c:
	return
b:
	Fn26974(m, 24106392, 0, 17812, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[e].(func(*base.Module, int32, int32))(m, d, 9)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[h].(func(*base.Module, int32, int32))(m, g, 10)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[k].(func(*base.Module, int32, int32))(m, j, 14)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[o].(func(*base.Module, int32, int32))(m, n, 28)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[r].(func(*base.Module, int32, int32))(m, q, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[u].(func(*base.Module, int32, int32))(m, t, 133)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[x].(func(*base.Module, int32, int32))(m, w, 134)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[A].(func(*base.Module, int32, int32))(m, z, 127)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[D].(func(*base.Module, int32, int32))(m, C, 8202)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[G].(func(*base.Module, int32, int32))(m, F, 8208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[J].(func(*base.Module, int32, int32))(m, I, 8298)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[N].(func(*base.Module, int32, int32))(m, L, 8304)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[Q].(func(*base.Module, int32, int32))(m, P, 65279)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[T].(func(*base.Module, int32, int32))(m, S, 65280)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[W].(func(*base.Module, int32, int32))(m, V, 160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[Z].(func(*base.Module, int32, int32))(m, Y, 161)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ac].(func(*base.Module, int32, int32))(m, ab, 8199)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[af].(func(*base.Module, int32, int32))(m, ae, 8200)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ai].(func(*base.Module, int32, int32))(m, ah, 8239)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[al].(func(*base.Module, int32, int32))(m, ak, 8240)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ao].(func(*base.Module, int32, int32))(m, an, 97)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ar].(func(*base.Module, int32, int32))(m, aq, 123)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[au].(func(*base.Module, int32, int32))(m, at, 65)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ax].(func(*base.Module, int32, int32))(m, aw, 91)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aA].(func(*base.Module, int32, int32))(m, az, 65345)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aD].(func(*base.Module, int32, int32))(m, aC, 65371)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aG].(func(*base.Module, int32, int32))(m, aF, 65313)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aJ].(func(*base.Module, int32, int32))(m, aI, 65339)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aM].(func(*base.Module, int32, int32))(m, aL, 103)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aP].(func(*base.Module, int32, int32))(m, aO, 71)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aS].(func(*base.Module, int32, int32))(m, aR, 65351)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aV].(func(*base.Module, int32, int32))(m, aU, 65319)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aY].(func(*base.Module, int32, int32))(m, aX, 8288)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[a1].(func(*base.Module, int32, int32))(m, a0, 65520)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[a4].(func(*base.Module, int32, int32))(m, a3, 65532)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[a7].(func(*base.Module, int32, int32))(m, a6, 917504)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ba].(func(*base.Module, int32, int32))(m, a9, 921600)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[bd].(func(*base.Module, int32, int32))(m, bc, 847)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[bg].(func(*base.Module, int32, int32))(m, bf, 848)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		goto c
	}
a:
	return
}
func Fn26375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, g, o, p, A, O, P, q, Q, B, h, R, r, i, C int32
	var D, S, s, E, c, j, F, G, H, t, u, k, v, d, w, l int32
	var T, I, U, V, W, x, e, f, J, X, y, K, z, n, Y, Z int32
	var aa, ab, ac int32
	var ad, L, ae float32
	N = m.G0
	b = N - 16
	m.G0 = b
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O < A {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if P <= A {
		goto a
	}
	if g <= 0 {
		goto a
	}
	q = g - 1
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Q {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(q)
	B = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	h = Fn25405(m, B*12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 0 < r {
		goto i
	}
j:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	ad = *(*float32)(unsafe.Add(a, uint32(l0)+44))
	L = base.F32_convert_i32_s(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = base.I32_trunc_sat_f32_s(base.F32_mul(ad, L))
	ae = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(ae, L))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < S {
		goto b
	}
	if 0 < o {
		goto k
	}
l:
	Fn25407(m, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return
f:
	if 27 < g {
		goto a
	}
	q = g + 1
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto a
c:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
i:
	i = h
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 0
	C = i + 12
	if uint32(C) < uint32(h+r*12) {
		i = C
		goto m
	}
	goto j
n:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	s = o
o:
	E = s - 1
	c = p + E*12
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= j {
		goto p
	}
q:
	if 1 < s {
		s = E
		goto o
	}
	goto l
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = base.I32_rem_s(j^67108864, H)
	u = H
	k = t
	v = 0
	d = -1
r:
	w = G + k*12
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == l {
		goto s
	}
	if 0 <= l {
		e = u
		f = d
		goto d
	}
	if d < 0 {
		goto t
	}
	x = d
u:
	if l == -2147483647 {
		z = x
		goto e
	}
	e = u
	f = x
d:
	if v == 0 {
		goto v
	}
	y = v
w:
	K = base.I32_rem_s(k+y, e)
	if K != t {
		u = e
		k = K
		v = y
		d = f
		goto r
	}
	if 0 <= f {
		z = f
		goto e
	}
	if l != -2147483647 {
		goto n
	}
	z = t
e:
	n = G + z*12
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 1
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, b+4, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 0 {
		n = w
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = W
	f = d
	goto d
t:
	x = k
	goto u
v:
	J = 1
	X = base.I32_rem_s(j, e-J)
	y = X + J
	goto w
}
func Fn26379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, N, b, O, x, n, y, P, h, Q, R, S, T, d, U, V int32
	var W, z, i, A, o, j, p, q, e, r, k, X, B, Y, Z, aa int32
	var s, f, g, C, ab, t, D, u, c, ac, E, F, ad, G, H, ae int32
	var I, J, af, l, K, v, ag, L, ah int32
	w = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w < O {
		goto b
	}
	if l4&2 != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n != 0 {
		h = n
		goto c
	}
	if 3 < uint32(l4) {
		h = n
		goto c
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn26380(m, l0, l1, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto d
	}
	if v == d {
		goto d
	}
	m.T0[K].(func(*base.Module, int32))(m, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if L != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto e
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H == 0 {
		goto g
	}
	m.T0[G].(func(*base.Module, int32))(m, H)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if I == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J == 0 {
		goto h
	}
	m.T0[I].(func(*base.Module, int32))(m, J)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto e
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if R < Q {
		goto q
	}
r:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	V = m.T0[U].(func(*base.Module, int32) int32)(m, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = V & 2147483647
	A = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = base.I32_rem_s(i^67108864, A)
	j = o
	p = w
	q = A
	e = -1
s:
	r = z + j*12
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	if i == k {
		goto t
	}
	if 0 <= k {
		f = q
		g = e
		goto i
	}
	if e < 0 {
		goto u
	}
	s = e
v:
	if k == -2147483647 {
		u = s
		goto j
	}
	f = q
	g = s
i:
	if p == 0 {
		goto w
	}
	t = p
x:
	D = base.I32_rem_s(j+t, f)
	if D != o {
		j = D
		p = t
		q = f
		e = g
		goto s
	}
	if 0 <= g {
		u = g
		goto j
	}
	if k != -2147483647 {
		goto n
	}
	u = o
j:
	c = z + u*12
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= ac {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if F != ad {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = E
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x == 0 {
		goto m
	}
	h = x
	goto c
a:
	return
q:
	Fn26375(m, l1, l5)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < T {
		goto b
	}
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, b+8, b+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		c = r
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = aa
	g = e
	goto i
u:
	s = j
	goto v
w:
	C = 1
	ab = base.I32_rem_s(i, f-C)
	t = ab + C
	goto x
o:
	if l == 0 {
		goto k
	}
	if l == h {
		goto k
	}
	m.T0[L].(func(*base.Module, int32))(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto p
}
func Fn26845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, ao, b, ap, e, Q, aq, ar, o, as, p, at, au, f, R, av int32
	var g, aw, ax, ay, q, r, s, S, T, U, t, V, u, az, v, h int32
	var W, aA, i, aB, aC, aD, w, x, y, X, Y, Z, z, aa, A, aE int32
	var B, j, ab, aF, k, aG, aH, aI, C, D, E, ac, ad, ae, F, af int32
	var G, l, ag, aJ, ah, n, aK, aL, H, I, J, ai, aj, ak, K, al int32
	var L, aM, N, aN, am, aO, O, aP, aQ, an, c, aR, aS, aT, aU, aV int32
	var aW, P int32
	var aX int64
	d = 0
	ao = m.G0
	b = ao - 160
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < ap {
		P = d
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	Q = 40
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 113
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 57
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(e)
	if l0 == e {
		goto m
	}
	o = l0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	as = Fn27955(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	aX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	p = 0
	Fn26434(m, b, b+104, b+48, p, p, p, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < au {
		c = d
		goto a
	}
	f = b + 32
	R = 9002494
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	av = Fn27955(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g != aw {
		goto e
	}
	if g != 0 {
		goto o
	}
p:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < az {
		c = d
		goto a
	}
	v = 3
	if v <= l2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	c = v
a:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aR != 0 {
		goto r
	}
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if aU == 0 {
		P = c
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn25407(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	P = c
d:
	m.G0 = b + 160
	return P
m:
	aq = Fn25518(m)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		o = aq
		goto n
	}
b:
	return 0
e:
	h = b + 24
	W = 8634195
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	aA = Fn27955(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aA
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i != aB {
		goto g
	}
	if i != 0 {
		goto s
	}
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aE {
		c = d
		goto a
	}
	B = 2
	if B <= l2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	c = B
	goto a
o:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 0
	if g == q {
		u = q
		goto h
	}
	r = ax
	s = ay
	S = g
v:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if T == U {
		goto w
	}
	u = T - U
h:
	if u != 0 {
		goto e
	}
	goto p
w:
	t = 1
	V = S - t
	if V != 0 {
		r = r + t
		s = s + t
		S = V
		goto v
	}
	u = q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 17
	*(*int64)(unsafe.Add(a, uint32(l1))) = 85899345942
	c = v
	goto a
g:
	j = b + 16
	ab = 8733418
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	aF = Fn27955(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aF
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if k != aG {
		goto c
	}
	if k != 0 {
		goto x
	}
y:
	l = b + 8
	ag = 8470973
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	aJ = Fn27955(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aJ
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ah != n {
		am = ah
		goto i
	}
	if n != 0 {
		goto z
	}
A:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aM {
		c = d
		goto a
	}
	N = 2
	if N <= l2 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	c = N
	goto a
s:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	w = 0
	if i == w {
		A = w
		goto j
	}
	x = aC
	y = aD
	X = i
C:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Y == Z {
		goto D
	}
	A = Y - Z
j:
	if A != 0 {
		goto g
	}
	goto t
D:
	z = 1
	aa = X - z
	if aa != 0 {
		x = x + z
		y = y + z
		X = aa
		goto C
	}
	A = w
	goto j
u:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 73014444050
	c = B
	goto a
i:
	if am == 0 {
		c = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	O = Fn25714(m, 4106, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if O == -1 {
		c = d
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aQ {
		c = d
		goto a
	}
	if l2 <= 0 {
		goto E
	}
	if uint32(O-73) < 2 {
		goto F
	}
	an = O
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
H:
	c = 1
	goto a
c:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	am = aN
	goto i
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	C = 0
	if k == C {
		G = C
		goto k
	}
	D = aH
	E = aI
	ac = k
I:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ad == ae {
		goto J
	}
	G = ad - ae
k:
	if G != 0 {
		goto c
	}
	goto y
J:
	F = 1
	af = ac - F
	if af != 0 {
		D = D + F
		E = E + F
		ac = af
		goto I
	}
	G = C
	goto k
z:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	H = 0
	if n == H {
		L = H
		goto l
	}
	I = aK
	J = aL
	ai = n
K:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aj == ak {
		goto L
	}
	L = aj - ak
l:
	if L != 0 {
		goto c
	}
	goto A
L:
	K = 1
	al = ai - K
	if al != 0 {
		I = I + K
		J = J + K
		ai = al
		goto K
	}
	L = H
	goto l
B:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 21474836497
	c = N
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto H
F:
	an = 17
	goto G
r:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn25407(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn27391(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var N, Z, d, aa, ab, ac, O, ad, ae, af, bl, ag, ah, ai, P, z int64
	var aj, Q, A, j, ak, k, l, n, o, p, al, q, B, am, an, ao int64
	var ap, aq, r, ar, as, R, C, at, S, D, s, au, t, u, v, w int64
	var x, av, y, E, aw, ax, ay, az, aA, i, aB, aC, aD, T, aE, aF int64
	var aG, bm int64
	var F, e, bn, G, bo, bp, bq, br, bs, bt, bu, aH, U, V, bv, bw int32
	var aI, aJ, bx, aK, by, bz, bA, bB, bC, aL, aM, aN, aO, H, f, aP int32
	var aQ, aR, aS, aT, bD, b, bE, aU, bF, bG, bH, aV, aW, aX, aY, aZ int32
	var a0, I, bI, a1, bJ, bK, bL, bM, bN, a2, a3, a4, a5, J, g, a6 int32
	var a7, a8, a9, ba, bO, c, bP, bb, bQ, bR, bS, bc, bd, be, bf, bg int32
	var bh, W, K, h, bT, L, bU, bV, bW, bX, bY, bZ, b0, bi, X, Y int32
	var b1, b2, bj, bk int32
	N = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if N != 0 {
		goto b
	}
	I = l1
	r = l2
c:
	if 16 <= uint64(r) {
		goto d
	}
	W = I
	i = r
e:
	if i == 0 {
		goto a
	}
	aB = i & 3
	aC = 0
	if 4 <= uint64(i) {
		goto f
	}
	aE = aC
g:
	bi = base.I32_wrap_i64(aE)
	X = W + bi
	Y = l0 + bi - -64
	aF = aB
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(Y+b1))) = uint8(b2)
	bj = 1
	aG = aF - 1
	if aG != 0 {
		X = X + bj
		Y = Y + bj
		aF = aG
		goto h
	}
i:
	bk = l0 + 56
	bm = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(bk))) = bm + i
a:
	return
b:
	Z = 16 - N
	if uint64(Z) < uint64(l2) {
		goto j
	}
	d = l2
k:
	if d != 0 {
		goto l
	}
	ag = N
m:
	aJ = l0 + 56
	ah = ag + d
	*(*int64)(unsafe.Add(a, uint32(aJ))) = ah
	if uint64(ah) < 16 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+80))))
	if bx != 0 {
		goto n
	}
	aK = 16777216
o:
	by = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = base.I64_extend_i32_u(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = base.I64_extend_i32_u(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = base.I64_extend_i32_u(aO)
	H = 5
	aj = base.I64_extend_i32_u(aN * H)
	Q = base.I64_extend_i32_u(aM * H)
	A = base.I64_extend_i32_u(aL * H)
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	f = l0 - -64
	ak = 16
	aP = bC
	aQ = by
	aR = bz
	aS = bA
	aT = bB
p:
	bD = *(*int32)(unsafe.Add(a, uint32(f+3)))
	b = 67108863
	k = base.I64_extend_i32_u(int32(uint32(bD)>>2)&b + aT)
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	l = base.I64_extend_i32_u(bE&b + aP)
	aU = 6
	bF = *(*int32)(unsafe.Add(a, uint32(f+aU)))
	n = base.I64_extend_i32_u(int32(uint32(bF)>>4)&b + aS)
	bG = *(*int32)(unsafe.Add(a, uint32(f+9)))
	o = base.I64_extend_i32_u(int32(uint32(bG)>>(uint(aU)%32)) + aR)
	bH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	p = base.I64_extend_i32_u(aQ + aK + int32(uint32(bH)>>8))
	al = k*A + l*j + n*Q + o*aj + p*base.I64_extend_i32_u(aO*H)
	q = 26
	B = 4294967295
	am = k*j + l*z + n*A + o*Q + p*aj + int64(uint64(al)>>(uint(q)%64))&B
	an = k*z + l*P + n*j + o*A + p*Q + int64(uint64(am)>>(uint(q)%64))&B
	ao = k*P + l*ai + n*z + o*j + p*A + int64(uint64(an)>>(uint(q)%64))&B
	ap = k*ai + l*base.I64_extend_i32_u(aL) + n*P + o*z + p*j + int64(uint64(ao)>>(uint(q)%64))&B
	aV = base.I32_wrap_i64(int64(uint64(ap)>>(uint(q)%64)))*5 + base.I32_wrap_i64(al)&b
	aW = int32(uint32(aV)>>26) + base.I32_wrap_i64(am)&b
	aX = base.I32_wrap_i64(an) & b
	aY = base.I32_wrap_i64(ao) & b
	aZ = base.I32_wrap_i64(ap) & b
	a0 = aV & b
	aq = ak - 16
	if 15 < uint64(aq) {
		f = f + 16
		ak = aq
		aP = a0
		aQ = aZ
		aR = aY
		aS = aX
		aT = aW
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = aY
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = aX
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = aW
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = a0
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 0
	I = l1 + base.I32_wrap_i64(d)
	r = l2 - d
	goto c
j:
	d = Z
	goto k
l:
	aa = d & 3
	ab = 0
	if 4 <= uint64(d) {
		goto q
	}
	ad = ab
r:
	aH = base.I32_wrap_i64(ad)
	U = l1 + aH
	V = l0 + aH - -64
	ae = aa
s:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(V+bv))) = uint8(bw)
	aI = 1
	af = ae - 1
	if af != 0 {
		U = U + aI
		V = V + aI
		ae = af
		goto s
	}
t:
	bl = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	ag = bl
	goto m
q:
	F = l0 + 56
	e = 0
	ac = ab
u:
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	G = l1 + e
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(l0+(e+bn) - -64))) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	*(*uint8)(unsafe.Add(a, uint32(l0+(e+bp)+65))) = uint8(bq)
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	*(*uint8)(unsafe.Add(a, uint32(l0+(e+br)+66))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	*(*uint8)(unsafe.Add(a, uint32(l0+(e+bt)+67))) = uint8(bu)
	O = ac + 4
	if d&-4 != O {
		e = e + 4
		ac = O
		goto u
	}
	if aa == 0 {
		goto t
	}
	ad = O
	goto r
n:
	aK = 0
	goto o
d:
	ar = r & -16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+80))))
	if bI != 0 {
		goto v
	}
	a1 = 16777216
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	as = base.I64_extend_i32_u(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = base.I64_extend_i32_u(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = base.I64_extend_i32_u(a5)
	J = 5
	at = base.I64_extend_i32_u(a4 * J)
	S = base.I64_extend_i32_u(a3 * J)
	D = base.I64_extend_i32_u(a2 * J)
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	g = I
	au = ar
	a6 = bN
	a7 = bJ
	a8 = bK
	a9 = bL
	ba = bM
x:
	bO = *(*int32)(unsafe.Add(a, uint32(g+3)))
	c = 67108863
	t = base.I64_extend_i32_u(int32(uint32(bO)>>2)&c + ba)
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	u = base.I64_extend_i32_u(bP&c + a6)
	bb = 6
	bQ = *(*int32)(unsafe.Add(a, uint32(g+bb)))
	v = base.I64_extend_i32_u(int32(uint32(bQ)>>4)&c + a9)
	bR = *(*int32)(unsafe.Add(a, uint32(g+9)))
	w = base.I64_extend_i32_u(int32(uint32(bR)>>(uint(bb)%32)) + a8)
	bS = *(*int32)(unsafe.Add(a, uint32(g+12)))
	x = base.I64_extend_i32_u(a7 + a1 + int32(uint32(bS)>>8))
	av = t*D + u*s + v*S + w*at + x*base.I64_extend_i32_u(a5*J)
	y = 26
	E = 4294967295
	aw = t*s + u*C + v*D + w*S + x*at + int64(uint64(av)>>(uint(y)%64))&E
	ax = t*C + u*R + v*s + w*D + x*S + int64(uint64(aw)>>(uint(y)%64))&E
	ay = t*R + u*as + v*C + w*s + x*D + int64(uint64(ax)>>(uint(y)%64))&E
	az = t*as + u*base.I64_extend_i32_u(a2) + v*R + w*C + x*s + int64(uint64(ay)>>(uint(y)%64))&E
	bc = base.I32_wrap_i64(int64(uint64(az)>>(uint(y)%64)))*5 + base.I32_wrap_i64(av)&c
	bd = int32(uint32(bc)>>26) + base.I32_wrap_i64(aw)&c
	be = base.I32_wrap_i64(ax) & c
	bf = base.I32_wrap_i64(ay) & c
	bg = base.I32_wrap_i64(az) & c
	bh = bc & c
	aA = au - 16
	if 15 < uint64(aA) {
		g = g + 16
		au = aA
		a6 = bh
		a7 = bg
		a8 = bf
		a9 = be
		ba = bd
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = bg
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = bf
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = be
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = bd
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bh
	W = I + base.I32_wrap_i64(ar)
	i = r & 15
	goto e
v:
	a1 = 0
	goto w
f:
	K = l0 + 56
	h = 0
	aD = aC
y:
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	L = W + h
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(l0+(h+bT) - -64))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	*(*uint8)(unsafe.Add(a, uint32(l0+(h+bV)+65))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	*(*uint8)(unsafe.Add(a, uint32(l0+(h+bX)+66))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	*(*uint8)(unsafe.Add(a, uint32(l0+(h+bZ)+67))) = uint8(b0)
	T = aD + 4
	if i&12 != T {
		h = h + 4
		aD = T
		goto y
	}
	if aB == 0 {
		goto i
	}
	aE = T
	goto g
}
func Fn27681(m *base.Module, l0 int32) int64 {
	a := m.M
	var N, b, O, P, Q, R, t, S, u, d, T, U, f, v, V, e int32
	var W, h, X, Y, Z, aa, ab, g, ac, ad, ae, c, w, x, k, y int32
	var af, l, z, ag, n, A, ah, o, B, p, C, D, i, E, j, ai int32
	var aj, F, ak, al, am, an, ao, q, r, G, ap, s, aq, ar, as, H int32
	var at, I int32
	var J, au, av, aw, K, L int64
	_, _, _, _, _, _ = T, ac, ae, aj, am, aq
	N = m.G0
	b = N - 176
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn12064(m, O, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = Fn27955(m, t)
	a = m.M
	u = S + 13
	d = Fn27977(m, u)
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	T = Fn27917(m, d, u, 8450464, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if P != 0 {
		goto f
	}
	f = R
g:
	if f == -1 {
		goto h
	}
	v = f
i:
	V = Fn27955(m, d)
	a = m.M
	e = V + d
j:
	W = m.G0
	h = W - 16
	m.G0 = h
	X = Fn27689(m, h+12, 4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto k
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if aa == 0 {
		goto l
	}
m:
	ae = 25709960
	aw = *(*int64)(unsafe.Add(a, _consts[133]))
	K = aw*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[133])) = K
	c = base.I32_wrap_i64(int64(uint64(K) >> 33))
n:
	m.G0 = h + 16
	w = 36
	x = base.I32_div_u_s(c, w)
	k = base.I32_rem_u_s(x, w)
	if uint32(k) < 10 {
		goto o
	}
	y = k + 87
p:
	*(*uint8)(unsafe.Add(a, uint32(e-10))) = uint8(y)
	af = base.I32_div_u_s(c, int32(1296))
	l = base.I32_rem_u_s(af, int32(36))
	if uint32(l) < 10 {
		goto q
	}
	z = l + 87
r:
	*(*uint8)(unsafe.Add(a, uint32(e-9))) = uint8(z)
	ag = base.I32_div_u_s(c, int32(46656))
	n = base.I32_rem_u_s(ag, int32(36))
	if uint32(n) < 10 {
		goto s
	}
	A = n + 87
t:
	*(*uint8)(unsafe.Add(a, uint32(e-8))) = uint8(A)
	ah = base.I32_div_u_s(c, int32(1679616))
	o = base.I32_rem_u_s(ah, int32(36))
	if uint32(o) < 10 {
		goto u
	}
	B = o + 87
v:
	*(*uint8)(unsafe.Add(a, uint32(e-7))) = uint8(B)
	p = c - x*36
	if uint32(p) < 10 {
		goto w
	}
	C = p + 87
x:
	*(*uint8)(unsafe.Add(a, uint32(e-11))) = uint8(C)
	D = base.I32_div_u_s(c, int32(60466176))
	if uint32(c) < 2176782336 {
		goto y
	}
	i = D - 36
z:
	if uint32(i) < 10 {
		goto A
	}
	E = i + 87
B:
	*(*uint8)(unsafe.Add(a, uint32(e-6))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	j = Fn12033(m, d, 335564800, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 <= j {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, _consts[37]))
	if I == 20 {
		goto j
	}
	if l0 != 0 {
		goto D
	}
E:
	Fn27978(m, d)
	a = m.M
c:
	L = -1
F:
	m.G0 = b + 176
	return L
a:
	return 0
e:
	if l0 != 0 {
		goto G
	}
H:
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto H
f:
	f = -1
	goto g
h:
	v = 438
	goto i
k:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = Z
	goto n
l:
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	J = 1000000000
	ac = Fn27713(m, 0, J, g+8)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(g)+8))
	av = base.I64_div_u_s(au, J)
	m.G0 = g + 16
	*(*int64)(unsafe.Add(a, _consts[133])) = base.I64_extend_i32_u(base.I32_wrap_i64(av) - 1)
	ad = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(ad)
	goto m
o:
	y = k | 48
	goto p
q:
	z = l | 48
	goto r
s:
	A = n | 48
	goto t
u:
	B = o | 48
	goto v
w:
	C = p | 48
	goto x
y:
	i = D
	goto z
A:
	E = i | 48
	goto B
C:
	if f != -1 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d
	F = Fn27877(m, j, 8993328)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = F
	if F != 0 {
		L = 0
		goto F
	}
	al = *(*int32)(unsafe.Add(a, _consts[37]))
	if l0 != 0 {
		goto K
	}
L:
	am = Fn12021(m, j)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ao = m.G0
	q = ao - 16
	m.G0 = q
	r = Fn27732(m, an, q+12, 25709156, 25709160, 1)
	a = m.M
	if r == -1 {
		goto M
	}
	G = *(*int32)(unsafe.Add(a, _consts[36]))
	ap = Fn27728(m, r, G)
	a = m.M
	if ap == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[37]))
	switch s - 44 {
	case 0, 19:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b
	default:
	}
	if s == 31 {
		goto d
	}
	if s != 2 {
		goto b
	}
d:
	aq = Fn27729(m, r, G)
	a = m.M
	ar = 25709124
	as = *(*int32)(unsafe.Add(a, _consts[37]))
	if as != 54 {
		goto b
	}
	H = ar
N:
	*(*int32)(unsafe.Add(a, uint32(H))) = 44
b:
	m.G0 = q + 16
	at = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn27978(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	goto c
I:
	aj = Fn12068(m, j, f)
	a = m.M
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	goto L
M:
	H = 25709124
	goto N
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	goto E
}
func Fn27698(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, e, w, l, x, y, n, i, c, f, o, g, p, q, z, A int32
	var S, B, C, j, T, r, D, U, k, s, E, V, F, b, h, W int32
	var X, Y, Z, G, H, aa, ab, t, I, J, ac, ad, K, ae, L, af int32
	var ag, ah, N, ai, O, u, aj, d, P int32
	var Q, ak, al, am, v int64
	R = m.G0
	e = R - 144
	m.G0 = e
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = w - l
	if uint32(x) <= 23 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = n + l
	c = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = c + 24
	if c != 0 {
		goto h
	}
i:
	P = l + f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	goto d
a:
	m.G0 = e + 144
	return d
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	h = b + 9
	if c != 0 {
		goto k
	}
l:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(W)
	if Q != 0 {
		u = q
		v = Q
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if X != 46 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Y != 46 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if Z != 0 {
		goto b
	}
	u = q
	v = 0
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj + f
	d = b
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[37])) = 48
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	E = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	F = Fn27716(m, V, s, k, al, l0+28)
	a = m.M
	if F == E {
		P = E
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = F
	d = 0
	goto a
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = y
	s = U
	goto c
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(y) <= uint32(w) {
		goto n
	}
	d = 0
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = c + 10
	if uint32(B) < uint32(C) {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D != 0 {
		b = D
		goto e
	}
	d = 0
	goto a
h:
	if uint32(x) < uint32(f) {
		goto q
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	Q = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	z = i + 24
	A = 0
	S = Fn27941(m, z, A, c)
	a = m.M
	if S == A {
		goto o
	}
	goto i
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(f) <= uint32(o) {
		goto r
	}
	g = o
s:
	if uint32(g) < uint32(f) {
		g = g << 1
		goto s
	}
	p = Fn27980(m, n, g)
	a = m.M
	if p == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	k = g
	s = p
	goto c
r:
	k = o
	s = n
	goto c
p:
	j = B
t:
	if uint32(j) < uint32(C) {
		j = j << 1
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = Fn27980(m, T, j)
	a = m.M
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[37])) = 48
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	b = r
	goto e
k:
	base.MemoryCopy(m, h, z, c)
	goto l
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = 1
	if G != -2 {
		goto u
	}
v:
	ab = m.G0
	t = ab - 16
	m.G0 = t
	I = Fn27732(m, h, t+12, 25709156, 25709160, 1)
	a = m.M
	J = -1
	if I == J {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	ad = Fn27726(m, I, ac, e, H)
	a = m.M
	K = ad
x:
	m.G0 = t + 16
	L = K
y:
	if L != 0 {
		goto z
	}
	am = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	N = base.I32_rotl(ah&61440, int32(20)) - 1
	if uint32(N) <= 11 {
		goto A
	}
	O = 0
B:
	u = O
	v = am
	goto f
C:
	ae = Fn27726(m, G, h, e, H)
	a = m.M
	L = ae
	goto y
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aa != 47 {
		goto C
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[37])) = 44
	K = J
	goto x
z:
	af = *(*int32)(unsafe.Add(a, _consts[37]))
	if af == 44 {
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag + f
		goto d
	}
	d = 0
	goto a
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[134]))))
	O = ai
	goto B
}
