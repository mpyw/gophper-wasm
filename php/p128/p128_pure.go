//go:build !arm64 && !amd64

package p128

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p127"
	"unsafe"
)

func Fn141(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn9550(m, E, 2)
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
	Fn9530(m, J, j, 0, j, I)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	return
f:
	O = Fn122(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	b = Fn324(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	a2 = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	Fn347(m, b, a2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	P = Fn11264(m, 9)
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
	Fn11270(m, P)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9591(m, l1, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9591(m, l1, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9591(m, l1, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9591(m, l1, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9591(m, l1, aR-1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9591(m, l1, aT-1900)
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
	o = 9367408
g:
	bd = int64(*(*int32)(unsafe.Add(a, uint32(o+base.I32_wrap_i64(bb)<<2))))
	y = 63
	aa = w>>(uint(y)%64)&100 + w
	aV = base.I32_div_u_s(base.I32_wrap_i64(x>>(uint(y)%64)&400+x)&65535, int32(100))
	ab = 7
	ac = base.I64_rem_s(bd+(bc+aa+int64(uint64(aa)>>2)-base.I64_extend_i32_u(aV<<1))+6, ab)
	Fn9591(m, l1, base.I32_wrap_i64(ac>>(uint(y)%64)&ab+ac))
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
	p = 9367152
i:
	bi = int64(*(*int32)(unsafe.Add(a, uint32(p+base.I32_wrap_i64(be)<<2))))
	Fn9591(m, l1, base.I32_wrap_i64(bf+bi-1))
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9591(m, l1, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
v:
	Fn325(m, b)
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
	Fn9529(m, 0, 2)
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
	ag = Fn9553(m, h, c+12, 1)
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
	al = Fn27780(m, 0, 1000, e+8)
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
	Fn9577(m, l1, 8971875, 6, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9577(m, l1, 8674545, 6, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l1, 8580805, 7, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l1, 8415228, 7, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9577(m, l1, 8644957, 6, az-1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9577(m, l1, 8621733, 7, aB-1900)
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
	l = 9367408
j:
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(a3)<<2))))
	t = 63
	X = r>>(uint(t)%64)&100 + r
	aD = base.I32_div_u_s(base.I32_wrap_i64(s>>(uint(t)%64)&400+s)&65535, int32(100))
	Y = 7
	Z = base.I64_rem_s(a5+(a4+X+int64(uint64(X)>>2)-base.I64_extend_i32_u(aD<<1))+6, Y)
	Fn9577(m, l1, 8415110, 7, base.I32_wrap_i64(Z>>(uint(t)%64)&Y+Z))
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
	n = 9367152
k:
	ba = int64(*(*int32)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(a6)<<2))))
	Fn9577(m, l1, 8415102, 7, base.I32_wrap_i64(a7+ba-1))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9577(m, l1, 8446030, 8, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
z:
	Q = 9367344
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
	R = 9367088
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
	S = 9367344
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
	T = 9367088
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
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, l, g, n, A, B, af, q, r, C, ag, e, D, s, ah, E int32
	var ai, t, o, F, u, v, aj, G, ak, al, h, i, H, I, J, am int32
	var j, an, ao, f, ap, aq, K, L, N, ar, w, O, P, Q, as, R int32
	var S, at, au, av, T, b, aw, U, V, ax, k, p, ay, W, az, x int32
	var y, X, d, z, Y, aA, Z, aB, aa, aC, ab, ac, aD, aE, aF, ad int32
	var c int32
	ae = m.G0
	l = ae - 16
	m.G0 = l
	g = 1
	if l0 == 0 {
		c = g
		goto c
	}
	n = Fn11258(m, l0, 8400007, 10)
	a = m.M
	if n == 0 {
		c = g
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if A == 12 {
		goto i
	}
	q = n
	r = A
j:
	switch r & 255 {
	case 0:
		c = g
		goto c
	default:
		e = q
		D = r
	case 10:
		goto k
	}
l:
	switch D&255 - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P == 10 {
		goto o
	}
	R = e
	S = P
p:
	switch S&255 - 2 {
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
		T = 8710982
	}
F:
	b = T
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	Fn9537(m, 2, 8678311, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	c = 0
c:
	m.G0 = l + 16
	return c
i:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	q = B
	r = af
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	e = C + 8
	D = ag
	goto l
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = Fn9490(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	if k != 0 {
		goto G
	}
H:
	Fn9443(m, v)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if p != 0 {
		c = 1
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9443(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	c = ad
	goto c
f:
	V = 0
	Fn9538(m, 2, U, V)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	k = L
	p = V
	goto d
n:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if F == 0 {
		c = g
		goto c
	}
	u = 0
	v = Fn9493(m, F, 4, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == 0 {
		k = u
		p = 1
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	h = al
	i = u
	H = G
I:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if I != 6 {
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if an&64 != 0 {
		f = j
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
	f = j
g:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap + aq + K
	*(*int32)(unsafe.Add(a, uint32(v+i<<2))) = f
	L = i + K
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N == 0 {
		goto K
	}
	ar = Fn28022(m, f+16)
	a = m.M
	if ar == N {
		w = L
		goto h
	}
	U = 8540928
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	E = Fn9490(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	c = g
	goto c
b:
	return 0
L:
	base.MemoryCopy(m, E, s+16, t)
	goto M
N:
	k = w
	p = 1
	goto d
h:
	O = H - 1
	if O != 0 {
		h = h + (ak<<1&8 ^ 24)
		i = w
		H = O
		goto I
	}
	goto N
J:
	if I == 0 {
		w = i
		goto h
	}
	J = Fn11650(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if J != 0 {
		f = J
		goto g
	}
	k = i
	p = 0
	goto d
K:
	U = 8536095
	goto f
D:
	T = 8705109
	goto F
r:
	b = 8780740
	goto a
q:
	b = 8800673
	goto a
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b = 8493992
	goto a
C:
	b = 8896023
	goto a
B:
	b = 8891287
	goto a
v:
	b = 8414685
	goto a
A:
	b = 8839066
	goto a
z:
	b = 8839331
	goto a
x:
	b = 8869551
	goto a
u:
	b = 8758555
	goto a
t:
	b = 8494133
	goto a
s:
	b = 8459864
	goto a
w:
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b = av + 16
	goto a
o:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = as
	goto p
G:
	x = W
	y = v
	X = k
O:
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != 0 {
		goto P
	}
Q:
	Y = x + z
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aA)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z&64 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = aB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto e
	}
	if Z&128 != 0 {
		goto R
	}
	Fn9443(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ab = 1
	ac = X - ab
	if ac != 0 {
		x = Y + ab
		y = y + 4
		X = ac
		goto O
	}
	goto H
P:
	base.MemoryCopy(m, x, d+16, z)
	goto Q
R:
	Fn28045(m, d)
	a = m.M
	goto e
}
func Fn1035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, e, aa, z, ab, f, ac, g, d, ad, ae, h, af, A, ag, l int32
	var n, B, C, D, i, E, j, F, ah, o, ai, p, aj, G, ak, al int32
	var H, am, an, ao, ap, q, aq, b, ar, c, as, at, au, av, I, J int32
	var aw, ax, r, s, ay, K, L, N, O, t, u, az, P, Q, v, R int32
	var S, T, aA, w, aB, x, aC, U, V, aD, aE, aF, aG, aH, aI, W int32
	var aJ, aK, aL, X, Y, y, k, aM, aN, aO, aP int32
	Z = m.G0
	e = Z - 16
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 2 {
		goto n
	}
	g = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 8 {
		goto o
	}
	o = d
p:
	if o != 0 {
		goto q
	}
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return
n:
	z = 2
	Fn9529(m, z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto c
	}
a:
	return
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(aq-504)))
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	as = Fn21399(m, c+8, b, 5, c+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if as == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if au != 0 {
		goto r
	}
	X = 43
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
b:
	Y = c + 8
	y = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if y == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	if k == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if aM != -1059136595 {
		goto d
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(k)+24)))
	if uint32(aN) < uint32(y) {
		goto d
	}
	aO = y - 1
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(aO)
d:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	goto c
t:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = ap
	goto i
q:
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, an+16, 0, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
f:
	p = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 4 {
		goto u
	}
	ak = Fn9553(m, p, e+12, 2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto t
	}
	H = 0
	Fn9530(m, 9, 2, H, H, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
o:
	if d == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if h == d {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if af&1 != 0 {
		goto v
	}
	D = h
w:
	i = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(i == d)
	if i == d {
		j = E
		goto g
	}
	if i != 0 {
		D = i
		goto w
	}
	j = E
g:
	F = j
x:
	if F != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	o = ah
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if A == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = ag
	n = A - 1
z:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = base.B2i32(B == d)
	if B == d {
		j = C
		goto g
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto z
	}
	j = C
	goto g
y:
	F = 0
	goto x
u:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	q = G
	goto i
r:
	av = Fn21839(m, b+1216)
	a = m.M
	I = q & 4
	J = Fn21839(m, b+1112)
	a = m.M
	if int32(uint32(I)>>2) == J {
		goto A
	}
B:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = Fn21968(m, b, base.B2i32(I != 0))
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if r != 0 {
		goto C
	}
	K = 0
D:
	if K != 0 {
		goto j
	}
	if s == 81 {
		goto j
	}
	if s != 0 {
		L = s
		goto E
	}
j:
	L = r
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	N = 1
F:
	O = q & 1
	if O != av {
		goto G
	}
	v = N
H:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+199)))
	S = R & 1
	if R&2 == 0 {
		goto I
	}
	T = 1112
	if S == 0 {
		w = T
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b+1216)+72)))
	if aA&1 != 0 {
		w = T
		goto h
	}
	x = 0
k:
	if x != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V == -1 {
		goto l
	}
	Fn21974(m, U+48, V)
	a = m.M
l:
	if v == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = Fn21700(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 42
e:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH|(v^1) != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2077)))
	if aI&8 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W == 0 {
		goto b
	}
	aJ = Fn21733(m, W, b, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL != 0 {
		goto b
	}
	X = 42
	goto s
A:
	aw = Fn21905(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == J {
		N = 0
		goto F
	}
	goto B
C:
	K = base.B2i32(r != 81)
	goto D
G:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = Fn21969(m, b, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if t != 0 {
		goto J
	}
	P = 0
K:
	if P != 0 {
		goto m
	}
	if u == 81 {
		goto m
	}
	if u != 0 {
		Q = u
		goto L
	}
m:
	Q = t
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	v = 1
	goto H
J:
	P = base.B2i32(t != 81)
	goto K
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+b)+72)))
	x = aB & 1
	goto k
I:
	if S != 0 {
		w = 1216
		goto h
	}
	x = 0
	goto k
}
func Fn1170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	P = 8851718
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
	S = 8851726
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
	Fn401(m, b)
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
	Fn401(m, d)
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
	Fn11878(m, aj, 9225340, aj)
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
	Fn11878(m, am, 9225340, am)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = p
	F = N
	G = O
g:
	aM = 25697564
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	H = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	aO = 25697552
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = H
	aQ = 25697568
	aR = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = H
	aS = 25697572
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	aU = 25697560
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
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
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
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
	I = Fn13215(m, c, f)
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
	Fn13214(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = J
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = aN
	*(*int32)(unsafe.Add(a, _consts[2])) = aP
	*(*int32)(unsafe.Add(a, _consts[3])) = aR
	*(*int32)(unsafe.Add(a, _consts[4])) = aT
	*(*int32)(unsafe.Add(a, _consts[5])) = an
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
	V = 8851758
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
	Fn401(m, l)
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
	Fn401(m, z)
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
	Fn401(m, n)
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
	Fn401(m, A)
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	goto K
}
func Fn1225(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn9547(m, u, J)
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
	N = Fn9547(m, w, L)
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
	Fn9530(m, T, S, 0, R, Q)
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
	x = Fn12324(m, b, -1, W)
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
	B = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aJ = Fn12692(m, aI, B)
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
	i = Fn1567(m, c, b, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if i != 0 {
		goto B
	}
	f = Fn12534(m, c, 0, n, l)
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
	ak = 8894451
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
	Fn9443(m, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
k:
	I = 2
	Fn9529(m, I, I)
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
	Fn9543(m, 1)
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
	Fn1206(m, 5, 1)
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
	Fn11878(m, 0, 9036108, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
i:
	q = Fn1223(m, g, c, b, k)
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
	Fn1083(m, g, q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn1543(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
j:
	an = 8527647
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
	ba = Fn12555(m, c, b, l)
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
	Fn1511(m, s, l1, g)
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
	af = Fn11711(m, b, k)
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
	Fn1083(m, g, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn1560(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aQ = Fn12486(m, aP, l)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn12514(m, i, aQ)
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
	a8 = Fn12471(m, c, l, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = a8
	goto P
Q:
	Fn9538(m, 1, 8786694, 0)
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
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	S = Fn11261(m)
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
	ag = Fn28009(m, j+16, b+16, E)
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
	ar = Fn11642(m, c, 0)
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
	Fn8929(m, 0, 2, 8960233, d)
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
	ax = Fn11642(m, c, I)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = I
	u = ax
i:
	Fn1811(m, d+16, -1, t, u, 2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	if aA != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	aC = Fn11293(m, aB, b, d+16)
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
	Fn1812(m, l3, l2, 16777216, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
H:
	Fn11805(m, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	goto b
E:
	L = Fn11286(m, g)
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
	Fn9537(m, 2, 8496650, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
o:
	Fn9538(m, 2, 8496527, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	ab = Fn11774(m, b)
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
	Fn9578(m, l3, b+16, ah)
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
	al = Fn11286(m, l)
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
func Fn2212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, U, V, k, W, X, l, Y, Z, n, aa, ab, o, ac, ad int32
	var p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, t, am, an, u int32
	var ao, ap, v, aq, ar, w, as, at, x, au, av, y, aw, ax, z, ay int32
	var az, A, d, e, f, B, g, b, aA, aB, C, D, h, aC, aD, E int32
	var F, aE, aF, G, H, I, J, aG, c, K, L, N, aH, O, aI, P int32
	var aJ, Q, R, aK, aL, aM, S, T int32
	i = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	V = j ^ U
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(V)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(k)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	X = k ^ W
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(X)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(l)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	Z = l ^ Y
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(Z)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(n)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	ab = n ^ aa
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(ab)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(o)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	ad = o ^ ac
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ad)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(p)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	af = p ^ ae
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(af)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(q)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	ah = q ^ ag
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(ah)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(r)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	aj = r ^ ai
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(aj)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(s)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	al = s ^ ak
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(al)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(t)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	an = t ^ am
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(an)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(u)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	ap = u ^ ao
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(ap)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(v)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	ar = v ^ aq
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(ar)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(w)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	at = w ^ as
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(at)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(x)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	av = x ^ au
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(av)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(y)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	ax = y ^ aw
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(ax)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(z)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	az = z ^ ay
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(az)
	d = i
	f = i
	A = d
	e = f
	for {
		B = A & 255
		g = 0
		for {
			b = l0 + g
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[10]))))
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			C = aA ^ aB
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
			D = b + 1
			h = 255
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(C&h)+uint32(_consts[10]))))
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
			E = aC ^ aD
			*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
			F = b + 2
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(E&h)+uint32(_consts[10]))))
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
			G = aE ^ aF
			*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
			H = G & h
			I = g + 3
			if I != 48 {
				B = H
				g = I
				continue
			}
			break
			break
		}
		J = e + 1
		if J != 18 {
			d = H + e
			f = J
			A = d
			e = f
			continue
		}
		break
		break
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
	c = 0
	K = aG
	for {
		L = l0 + c
		N = L + 48
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		O = l1 + c
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		P = 255
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI^K&P)+uint32(_consts[10]))))
		Q = aH ^ aJ
		*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(Q)
		R = L + 49
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32((aL^Q)&P)+uint32(_consts[10]))))
		S = aK ^ aM
		*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
		T = c + 2
		if T != 16 {
			c = T
			K = S
			continue
		}
		break
		break
	}
	return
}
func Fn2817(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2376(m, c)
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
	as = Fn26872(m, d, j, P)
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
	*(*int32)(unsafe.Add(a, _consts[11])) = au
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < s {
		goto v
	}
	if f|base.B2i32(s&-2 != -128) != 0 {
		W = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = s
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
	T = 9244849
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	aB = Fn11852(m, b+28, 0, 8565686, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2384(m, R, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, aF)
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
	Fn9530(m, x, w, 0, v, u)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
k:
	Fn9529(m, 2, 3)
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
	B = Fn9547(m, k, 1)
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
	F = Fn9547(m, o, E)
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
	N = Fn9550(m, L, K)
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
	Fn11878(m, O, 8906878, O)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	ah = Fn11852(m, b+28, 0, 8518154, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2381(m, 1, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
q:
	an = Fn2387(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = an
	goto r
s:
	Fn9538(m, 2, 8751287, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
t:
	aq = Fn26851(m, d, j, P)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = aq
	goto u
v:
	Fn2384(m, R, 8835109)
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
func Fn2849(m *base.Module, l0 int32, l1 int32) {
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
	Fn2376(m, g)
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
	Y = Fn9553(m, l, d+12, v)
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
	Fn9530(m, E, D, 0, C, B)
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
	Fn2376(m, f)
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
	Fn26977(m, p, p, p, q, G, -1, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r <= 0 {
		goto g
	}
	if r == 15 {
		goto g
	}
	Fn2382(m, f, r, 9174541)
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
	Fn9529(m, u, u)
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
	x = Fn9547(m, n, w)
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
	Fn11878(m, F, 8605265, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	Fn9538(m, 1, 9079745, 0)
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
	Fn2382(m, f, H, 9174541)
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
	i = Fn25099(m, al, am, q, an, s, s, c)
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
	Fn2382(m, f, t, 8643501)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
h:
	b = Fn9490(m, i&-8+24)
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
	N = Fn25099(m, ar, as, q, at, J, L, c)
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
	Fn9443(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	k = ax
d:
	Fn2382(m, f, k, 8643501)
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
	Fn28045(m, b)
	a = m.M
	k = j
	goto d
r:
	R = 6
	goto s
}
func Fn3421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[12])))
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
	e = Fn3535(m, k, y+b)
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
	n = 8453792
	o = 5
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[13]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))))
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
	h = Fn3535(m, r, H+b)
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
	i = Fn3535(m, u, P)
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
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[12])))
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
	e = Fn3535(m, k, y+b)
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
	n = 8453792
	o = 5
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[13]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))))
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
	h = Fn3535(m, r, H+b)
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
	i = Fn3535(m, u, P)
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
func Fn3763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		e = b<<1 + 22312144
		goto a
	}
	if uint32(b-12032) <= 1245 {
		e = b<<1 + 22307760
		goto a
	}
	if uint32(b-19712) <= 21148 {
		e = b<<1 + 22294896
		goto a
	}
	if uint32(b-43776) <= 11427 {
		e = b<<1 + 22289072
		goto a
	}
	if uint32(b-63488) <= 523 {
		e = b<<1 + 22272512
		goto a
	}
	if 230 < uint32(b-65280) {
		goto e
	}
	e = b<<1 + 22269984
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
	Fn3937(m, b, 2761, l2)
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
	t = Fn9507(m, G, H, L, 17)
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
	q = Fn9507(m, w, x, B, 17)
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
	e = b<<1 + 22326304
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
	u = Fn9507(m, P, Q, U, 17)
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
func Fn3765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		e = b<<1 + 22312144
		goto a
	}
	if uint32(b-12032) <= 1245 {
		e = b<<1 + 22307760
		goto a
	}
	if uint32(b-19712) <= 21148 {
		e = b<<1 + 22294896
		goto a
	}
	if uint32(b-43776) <= 11427 {
		e = b<<1 + 22289072
		goto a
	}
	if uint32(b-63488) <= 523 {
		e = b<<1 + 22272512
		goto a
	}
	if 230 < uint32(b-65280) {
		goto i
	}
	e = b<<1 + 22269984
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
	Fn3937(m, b, 2762, l2)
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
	t = Fn9507(m, G, H, L, 17)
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
	q = Fn9507(m, w, x, B, 17)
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
	e = b<<1 + 22326304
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
	u = Fn9507(m, P, Q, U, 17)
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
func Fn3994(m *base.Module, l0 int32, l1 int32) {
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
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 628
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 636
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 632
	if v == 8 {
		goto e
	}
	k = j
f:
	x = Fn9566(m, u, k, 8556841, b+48)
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
	e = Fn9498(m, 1, 8)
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
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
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
	Fn4099(m, at, ay, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	Fn9443(m, e)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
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
	Fn11878(m, 0, 8895217, b+32)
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
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if aI&4 == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+636))
	aK = Fn9499(m, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK
d:
	i = Fn9498(m, 1, 12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	s = Fn4122(m, aN)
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
	Fn11524(m, af+524)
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
func Fn4373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn9443(m, J)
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
	Fn11882(m, 9212438, 0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto c
	}
a:
	return
k:
	Fn11882(m, 8418608, 0)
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
	d = 25643204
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
	i = Fn9175(m, ah)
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
	Fn9443(m, al)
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
	Fn11644(m, l1)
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
	Fn11647(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
s:
	Fn11646(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
p:
	Fn11641(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
u:
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	V = *(*int32)(unsafe.Add(a, _consts[18]))
	W = Fn11512(m, l1, 8702188, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = Fn9257(m, W, -1)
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
	Fn11804(m, ab)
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
	g = 25643472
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
	Fn11804(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = g
	goto d
v:
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
w:
	s = 6
	goto x
}
func Fn4800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, S, s, T, U, c, d, V, t, W, X, u, Y int32
	var Z, aa, ab, ac, v, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, w, as, e, x, at, au, k, l, av, y, n, z int32
	var h, i, aw, A, ax, ay, B, o, C, p, j, az, q, r, aA, aB int32
	var D, E, aC, F, aD, aE, G, aF, H, aG, I, aH, aI, f, J, aJ int32
	var K, aK, g, L, aL, N, aM, aN, aO, aP, aQ, O, aR, aS, aT, aU int32
	var aV int32
	_, _, _, _, _, _, _ = W, aa, ah, ap, at, aP, aS
	P = m.G0
	b = P - 80
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 72
	R = Fn9565(m, Q, 8720096, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(s)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	c = s - U
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto i
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	if u&32 != 0 {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if ac != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v)+228)))
	if ad&128 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	ag = *(*int32)(unsafe.Add(a, _consts[21]))
	ah = Fn10008(m, ag, 0, 8905769, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
i:
	V = *(*int32)(unsafe.Add(a, _consts[22]))
	t = 0
	W = Fn10008(m, V, t, 8491104, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	aa = Fn10008(m, Z, 0, 8879654, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
f:
	if u&256 != 0 {
		goto k
	}
	r = d
l:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aA & -512
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = aB & 511
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aC | D
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(G)+228)))
	H = 2
	aG = aF | H
	*(*uint16)(unsafe.Add(a, uint32(G)+228)) = uint16(aG)
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(I)+106)))
	aI = aH | H
	*(*uint16)(unsafe.Add(a, uint32(I)+106)) = uint16(aI)
	f = *(*int32)(unsafe.Add(a, _consts[23]))
	if f == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J&64 != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto c
	}
	if J&128 != 0 {
		goto m
	}
	Fn9443(m, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[24]))
	if g == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L&64 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aL - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto d
	}
	if L&128 != 0 {
		goto n
	}
	Fn9443(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, _consts[24])) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	aP = Fn4823(m, aO, b+76)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	aR = *(*int32)(unsafe.Add(a, _consts[21]))
	aS = Fn10008(m, aR, 0, 8580673, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9443(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
k:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ak = Fn4885(m, b+76)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = ar + 36
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(as)+48))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x == 0 {
		goto p
	}
	k = x
q:
	l = *(*int32)(unsafe.Add(a, uint32(w)+16))
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l+(av|k)<<2)))
	if y == -1 {
		goto r
	}
	n = y + l
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if z == e {
		p = n
		goto g
	}
	h = n
	i = z
s:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aw != k {
		goto e
	}
	if i == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != ax {
		goto e
	}
	ay = Fn28009(m, i+16, e+16, A)
	a = m.M
	if ay == 0 {
		p = h
		goto g
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == -1 {
		goto t
	}
	o = B + l
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if C != e {
		h = o
		i = C
		goto s
	}
	p = o
g:
	j = p
h:
	if j != 0 {
		goto u
	}
	q = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = q
	goto l
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[21]))
	ap = Fn10008(m, ao, 0, 8787984, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
p:
	at = Fn11774(m, e)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = au
	goto q
r:
	j = 0
	goto h
t:
	j = 0
	goto h
u:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	q = az
	goto v
m:
	Fn28045(m, f)
	a = m.M
	goto c
n:
	Fn28045(m, g)
	a = m.M
	goto d
}
func Fn5333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	O = Fn9553(m, i, b+12, s)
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
	Fn9530(m, l, k, 0, n, j)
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
	Fn8929(m, w, 2, 8778072, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = -1
	goto b
i:
	p = 1
	Fn9529(m, p, 2)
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
	Fn8929(m, u, 2, 8409210, u)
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
	U = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+16, t+y+1, l2, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn5481(m, b+16, W)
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
	c = Fn5557(m, l1, f)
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
	ag = Fn5920(m, c+16, af)
	a = m.M
	if ag == B {
		goto e
	}
	C = 0
	Fn8929(m, C, 2, 8454772, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, ai)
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
	Fn9443(m, c)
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
	Fn5484(m, b+16, c)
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
	Fn9443(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
u:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = Fn5920(m, c+16, ad)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(ae)
	goto e
v:
	Fn28045(m, c)
	a = m.M
	d = g
	goto b
w:
	Fn28045(m, c)
	a = m.M
	goto c
s:
	Fn5446(m, b+16, 9028236, 5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5481(m, b+16, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, y, b, z, A, B, j, k, C, D, l, E, F, n, o, G int32
	var p, H, q, I, r, J, s, d, K, t, L, h, N, u, O, c int32
	var P, Q, R, S, T, U, V, W, v, X, w, Y, Z, f, e, aa int32
	var i, ab, x, ac, ad int32
	var ae, af int64
	_ = U
	g = 0
	y = m.G0
	b = y - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b+j))) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 112
	if A == 8 {
		goto d
	}
	k = g
e:
	C = Fn9566(m, z, k, 8720077, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if E == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 128
	return
d:
	k = l0 + j
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Fn5631(m, n, o+16, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if J&64 != 0 {
		goto k
	}
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	d = Fn9465(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ae = *(*int64)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	c = Fn9464(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	U = Fn10036(m, p, b+96, l1, T, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if W == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aa != 10 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if x&65280 != 0 {
		goto p
	}
q:
	Fn11805(m, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(F-8)))
	if n != 0 {
		goto i
	}
	goto h
j:
	q = 0
	Fn8929(m, q, 1, 9217130, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = 6
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N&64 != 0 {
		goto r
	}
	u = 262
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto n
r:
	u = 6
	goto s
o:
	af = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	goto q
}
func Fn5920(m *base.Module, l0 int32, l1 int32) int32 {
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
	al = int32(*(*uint16)(unsafe.Add(a, uint32((ak^int32(uint32(p&65280)>>(uint(L)%32)))<<1)+uint32(_consts[26]))))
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
	av = int32(*(*uint16)(unsafe.Add(a, uint32((au^int32(uint32(z&65280)>>(uint(ae)%32)))<<1)+uint32(_consts[26]))))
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
	aq = int32(*(*uint16)(unsafe.Add(a, uint32((ap^int32(uint32(t&65280)>>(uint(V)%32)))<<1)+uint32(_consts[26]))))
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
	G = int32(*(*uint16)(unsafe.Add(a, uint32((ai^int32(uint32(l&F)>>(uint(g)%32)))<<(uint(n)%32))+uint32(_consts[26]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32((ah^int32(uint32((G^l<<(uint(g)%32))&F)>>(uint(g)%32)))<<(uint(n)%32))+uint32(_consts[26]))))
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
	Q = int32(*(*uint16)(unsafe.Add(a, uint32((an^int32(uint32(q&P)>>(uint(i)%32)))<<(uint(r)%32))+uint32(_consts[26]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32((am^int32(uint32((Q^q<<(uint(i)%32))&P)>>(uint(i)%32)))<<(uint(r)%32))+uint32(_consts[26]))))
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
	aa = int32(*(*uint16)(unsafe.Add(a, uint32((ar^int32(uint32(v&Z)>>(uint(j)%32)))<<(uint(w)%32))+uint32(_consts[26]))))
	ab = 2
	x = u + ab
	as = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aa^v<<(uint(j)%32))&Z)>>(uint(j)%32))^as)<<(uint(w)%32))+uint32(_consts[26]))))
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
func Fn6215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, am, an, L, i, N, ao, ap, O, aq, ar, P, as, Q, j, v int32
	var d, at, w, k, au, R, av, x, y, S, T, U, l, V, n, W int32
	var aw, ax, g, h, o, c, X, ay, p, az, aA, aB, aC, aD, q, aE int32
	var b, Y, aF, Z, aa, aG, aH, z, A, aI, ab, B, ac, r, s, aJ int32
	var ad, aK, aL, ae, C, af, D, t, aM, e, aN, aO, aP, f, ag, ah int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, E, a0, ai, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, aj, a9, ak, ba, bb, F, al, bc, G, H, I int32
	var J, K, bd, be int32
	_, _, _ = aG, aR, aV
	u = 0
	am = m.G0
	m.G0 = am - 32
	an = m.G0
	if an < u {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if i == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto o
	}
	j = l0 + 48
	v = L - 12
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	F = d
q:
	al = 1
	if F == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = 0
	H = al
	I = bc + 16
	J = j
	K = 3
h:
	Fn9530(m, K, H, I, G, J)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
c:
	be = m.G0
	m.G0 = be + 32
	return
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if N != 0 {
		goto s
	}
t:
	O = 0
	Fn11878(m, O, 8491231, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
s:
	ao = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ap = *(*int32)(unsafe.Add(a, _consts[27]))
	if ao == ap {
		goto c
	}
	goto t
a:
	return
o:
	P = 2
	Fn9529(m, P, P)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = 0
	G = Q
	H = u
	I = Q
	J = u
	K = 1
	goto h
p:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if k == d {
		g = d
		h = w
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if au&1 != 0 {
		goto v
	}
	U = k
w:
	l = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(l == d)
	if l == d {
		n = V
		goto d
	}
	if l != 0 {
		U = l
		goto w
	}
	n = V
d:
	W = n
x:
	if W == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	g = aw
	h = ax
i:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = l0 - -64
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ay&-1073741824 == 1073741824 {
		goto z
	}
	b = h
A:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == Y {
		e = o
		goto e
	}
	if o != 0 {
		goto B
	}
C:
	Z = Y + 88
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == 0 {
		goto D
	}
	z = aa
E:
	A = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(A+(aI|z)<<2)))
	if ab == -1 {
		goto F
	}
	B = ab + A
	ac = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ac == c {
		D = B
		goto j
	}
	r = B
	s = ac
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aJ != z {
		goto f
	}
	if s == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != aK {
		goto f
	}
	aL = Fn28009(m, s+16, c+16, ad)
	a = m.M
	if aL == 0 {
		D = r
		goto j
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ae == -1 {
		goto H
	}
	C = ae + A
	af = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if af != c {
		r = C
		s = af
		goto G
	}
	D = C
j:
	t = D
k:
	if t == 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	e = aM
e:
	aN = Fn6214(m, e, c, g, b, 8657305)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == -1 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	f = b + aP
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag & -5
	ah = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ah != 0 {
		goto J
	}
K:
	aR = 25638380
	aS = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = g
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, c, X, i+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aS
L:
	ai = ag & 4
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a1 == 0 {
		goto l
	}
	if ai == 0 {
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a2 != 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= a3 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4 | 4
g:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if a5&4 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= a6 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = Fn11333(m, 25638692, a7)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+44))
	ak = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = ak
	if base.B2i32(ak == 0) == 0 {
		goto b
	}
	Fn11502(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
b:
	goto c
y:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	F = bb
	goto q
u:
	g = 0
	h = w
	goto i
v:
	R = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if R == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+288))
	x = av
	y = R - 1
N:
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	T = base.B2i32(S == d)
	if S == d {
		n = T
		goto d
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto N
	}
	n = T
	goto d
M:
	W = 0
	goto x
z:
	p = h
O:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	if az&64 != 0 {
		goto P
	}
	q = p
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aE&-1073741824 == 1073741824 {
		p = q
		goto O
	}
	b = q
	goto A
P:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = Fn11333(m, 25638692, aA)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = aD
	goto Q
B:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aF&4 != 0 {
		e = o
		goto e
	}
	goto C
D:
	aG = Fn11774(m, c)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aH
	goto E
F:
	t = 0
	goto k
H:
	t = 0
	goto k
I:
	e = 0
	goto e
R:
	aX = Fn11578(m, e, 1, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = 0
	Fn10039(m, aX, b, aZ, E, 1, X, E, E)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto L
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aQ != 0 {
		goto R
	}
	goto K
l:
	if ai == 0 {
		goto b
	}
	goto g
r:
	G = 18
	H = al
	I = 0
	J = j
	K = 9
	goto h
}
func Fn6556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, g, S, T, h, l, w, U, x, n int32
	var V, W, X, y, i, c, Y, d, Z, z, o, p, A, aa, ab, q int32
	var B, C, D, E, f, ac, e, r, F, ad, G, j, H, s, t, k int32
	var ae, af, u, I, ag, ah, ai, J, v, aj, ak, al, am, an, ao, ap int32
	var K int32
	_, _ = W, am
	L = m.G0
	b = L - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	O = Fn9565(m, N, 8703352, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g <= 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = g - 1
	if g&l == 0 {
		goto f
	}
	U = base.I32_rem_u_s(h, g)
	x = h ^ -1
	n = l - U
g:
	if uint32(x) <= uint32(n) {
		goto h
	}
	y = n + h
	i = y + 1
	c = Fn9490(m, i&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto i
	}
j:
	D = 16
	E = c + D
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = m.G0
	e = ac - D
	m.G0 = e
	if f == 0 {
		goto k
	}
	r = f - 1
	if f&r == 0 {
		goto l
	}
	ad = base.I32_rem_u_s(d, f)
	G = d ^ -1
	j = r - ad
m:
	if uint32(G) <= uint32(j) {
		goto n
	}
	H = j + d
	if uint32(i) <= uint32(H) {
		goto o
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(s)
	t = s
	k = H + E
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	u = 1
	I = int32(uint32(j^t-u) >> 24)
	ag = ae&af | I&128
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	ai = ah | I
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ai)
	J = t + u
	if f != J {
		t = J
		k = k - u
		goto p
	}
	v = s
c:
	m.G0 = e + 16
	if v != 0 {
		goto q
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(E+i))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		goto r
	}
	K = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn6481(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn9541(m, S, 2, 9213396, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
f:
	w = h ^ -1
	x = w
	n = l & w
	goto g
h:
	V = *(*int32)(unsafe.Add(a, _consts[29]))
	W = Fn9987(m, V, 8844677, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = 0
	o = z
	p = z
	A = d
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o+Z))))
	*(*uint8)(unsafe.Add(a, uint32(p+(c+16)))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = A - ab
	B = int32(uint32(0-(int32(uint32(q)>>16)|q&65535)) >> 31)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	C = p + 1
	if uint32(C) <= uint32(y) {
		o = B + o
		p = C
		A = q
		goto t
	}
	goto j
n:
	Fn27549(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	v = -1
	goto c
l:
	F = d ^ -1
	G = F
	j = r & F
	goto m
o:
	v = -1
	goto c
q:
	Fn9443(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[29]))
	am = Fn9987(m, al, 8591181, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
r:
	K = 6
	goto s
}
func Fn6853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn9490(m, (aH-int32(uint32(aI^-1)>>30)&1)<<4+72)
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
	Fn11602(m, w, l0)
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
	aM = *(*int32)(unsafe.Add(a, _consts[30]))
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
	B = Fn9463(m)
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
	as = *(*int32)(unsafe.Add(a, _consts[31]))
	at = *(*int32)(unsafe.Add(a, _consts[32]))
	au = *(*int32)(unsafe.Add(a, _consts[33]))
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
	a6 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	bc = Fn28009(m, t+16, g+16, aD)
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
	f = Fn9463(m)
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
	e = Fn9464(m)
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
	a7 = Fn11774(m, g)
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
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ap = Fn11685(m, l1, b)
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
	Fn9535(m, 2, 6, l2)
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
	aa = Fn11685(m, l1, f)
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
	ak = Fn11716(m, g, h)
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
	at = Fn11685(m, l1, i)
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
	ay = Fn11716(m, j, k)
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
func Fn7671(m *base.Module, l0 int32, l1 int32) {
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
	ar = Fn28022(m, D)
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
	Fn9530(m, h, j, 0, k, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = b + 12304
	return
k:
	at = Fn8910(m, D, b+8208)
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
	r = Fn28022(m, c)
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
	aD = Fn8918(m, q, b+4112, c, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto u
	}
	aG = Fn9264(m, b+8208, 0, 64)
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
	Fn8929(m, T, 2, 9080525, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	v = 2
	Fn9529(m, v, v)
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
	am = Fn28022(m, f+z)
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
	x = Fn9547(m, e, w)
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
	C = Fn9547(m, g, B)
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
	Fn8929(m, H, 2, 8395835, H)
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
	Fn8929(m, S, 2, 8395835, S)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	aL = Fn8912(m, b+4112)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto y
	}
	aN = Fn8912(m, b+8208)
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
	U = Fn27799(m, b+8208, u+12, 25711556, 25711560, 1)
	a = m.M
	V = -1
	if U == V {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, _consts[35]))
	X = 0
	aQ = Fn28022(m, q)
	a = m.M
	aR = Fn28022(m, W)
	a = m.M
	aS = m.Wasi_snapshot_preview1.Path_symlink(m, q, aQ, U, W, aR)
	a = m.M
	Y = aS & 65535
	if Y == X {
		Z = X
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = Y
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
	aI = Fn9264(m, b+4112, 0, 64)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = 44
	aa = V
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = *(*int32)(unsafe.Add(a, _consts[37]))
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
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[38]))))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aV = Fn27883(m, aT+24459168, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	ad = 25711880
	*(*int32)(unsafe.Add(a, _consts[37])) = ad
	ae = ad
	goto F
G:
	af = ab
	goto H
}
func Fn7722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, uint32(23081104-l1<<2)))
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
	c = Fn11854(m, 0, 8433263, b+32)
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
	e = Fn9490(m, d&-8+24)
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
	Fn9443(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8752744
	Fn11874(m, Q, 9229705, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8752744
	Fn11874(m, 1, 9229705, b+16)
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
func Fn7880(m *base.Module, l0 int32, l1 int32) {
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
	X = Fn9547(m, B, W)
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
	Z = Fn9547(m, C, Y)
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
	a4 = Fn9553(m, D, n+12, ab)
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
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	m.G0 = n + 16
	return
i:
	Fn9530(m, aT, aR, 0, aS, aQ)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
o:
	Fn9529(m, 2, 3)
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
	Fn9538(m, 3, 9237430, 0)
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
func Fn7886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, j, K, o, L, N, O, r, P, s, t, Q, R, k, d int32
	var S, T, U, V, W, u, v, w, X, Y, Z, aa, e, p, f, q int32
	var x, y, z, ab, g, h, A, B, C, D, E, c, ac, ad, F, i int32
	var ae, G, af, ag, ah, ai, l, aj, H, n, I, ak int32
	J = m.G0
	b = J - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 6 {
		k = l1
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if o&65280 != 0 {
		goto j
	}
	r = o
k:
	if r&255 == 6 {
		goto l
	}
	s = b + 16
	t = Fn9559(m, s, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t != 0 {
		k = s
		d = t
		goto b
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	I = b + 16
m:
	Fn11805(m, I)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
n:
	m.G0 = b + 32
	return
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S == 4 {
		goto o
	}
	U = Fn9554(m, l2, b+12, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	Fn9535(m, 2, 0, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	if k != b+16 {
		goto n
	}
	I = k
	goto m
j:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = O
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = b + 16
	d = P
	goto b
a:
	return
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if u != 4 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	e = w
	p = 0
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(z) {
		g = f
		h = z
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	n = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto e
o:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	goto d
r:
	X = Fn9554(m, l3, b+8, 3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = aa
	p = 0
	goto f
p:
	if u != 1 {
		goto r
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	e = v
	p = 1
	goto f
s:
	Fn9535(m, 3, 1, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
g:
	if p == 0 {
		goto t
	}
	c = h - g
h:
	if c == h {
		goto u
	}
	F = g + d + 16
	if 2 <= uint32(c) {
		goto v
	}
	if c == 0 {
		goto w
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[39])))
	l = ai
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aj&64 != 0 {
		goto x
	}
	H = 262
y:
	n = H
	goto c
q:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = 0
	if uint32(x-f) <= uint32(q) {
		goto z
	}
	y = x
A:
	g = y
	h = q
	goto g
z:
	y = q + f
	goto A
t:
	if e < 0 {
		goto B
	}
	D = h - g
	if uint32(e) < uint32(D) {
		goto C
	}
	E = D
D:
	c = E
	goto h
B:
	A = h - g
	B = 0
	if uint32(B-e) <= uint32(A) {
		goto E
	}
	C = B
F:
	c = C
	goto h
E:
	C = A + e
	goto F
C:
	E = e
	goto D
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		n = 6
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
	n = 262
	goto c
v:
	i = Fn9493(m, c, 1, 24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	G = i + 16
	if c != 0 {
		goto G
	}
H:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(G+c))) = uint8(af)
	l = i
	goto i
G:
	base.MemoryCopy(m, G, F, c)
	goto H
w:
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	l = ag
	goto i
x:
	H = 6
	goto y
}
func Fn7932(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn11261(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	q = Fn11261(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	s = Fn11261(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	u = int32(*(*int8)(unsafe.Add(a, _consts[40])))
	v = int32(*(*int8)(unsafe.Add(a, _consts[41])))
	w = int32(*(*int8)(unsafe.Add(a, _consts[42])))
	x = int32(*(*int8)(unsafe.Add(a, _consts[43])))
	y = int32(*(*int8)(unsafe.Add(a, _consts[44])))
	z = int32(*(*int8)(unsafe.Add(a, _consts[45])))
	A = int32(*(*int8)(unsafe.Add(a, _consts[46])))
	B = int32(*(*int8)(unsafe.Add(a, _consts[47])))
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	E = *(*int32)(unsafe.Add(a, _consts[51]))
	F = *(*int32)(unsafe.Add(a, _consts[52]))
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	H = *(*int32)(unsafe.Add(a, _consts[54]))
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	J = *(*int32)(unsafe.Add(a, _consts[56]))
	f = *(*int32)(unsafe.Add(a, _consts[57]))
	g = Fn28022(m, f)
	a = m.M
	if g != 0 {
		goto d
	}
e:
	i = Fn28022(m, e)
	a = m.M
	if i != 0 {
		goto f
	}
b:
	Fn9582(m, l1, 8457500, 13, J)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9582(m, l1, 8630059, 13, I)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9582(m, l1, 8705730, 15, H)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9582(m, l1, 8705678, 15, G)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn9582(m, l1, 8457496, 17, F)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9582(m, l1, 8630055, 17, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn9582(m, l1, 8677288, 13, D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9582(m, l1, 8677302, 13, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn9577(m, l1, 8507452, 15, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn9577(m, l1, 8507456, 11, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn9577(m, l1, 8552002, 13, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9577(m, l1, 8875286, 14, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn9577(m, l1, 8552016, 13, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9577(m, l1, 8875301, 14, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn9577(m, l1, 8642117, 11, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9577(m, l1, 8642129, 11, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = Fn11300(m, af, 8759496, 8, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = Fn11300(m, ai, 8759492, 12, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
g:
	m.G0 = b + 32
	return
c:
	Fn9528(m)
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
	Fn9585(m, b+16, c, K)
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
	Fn9585(m, b, d, N)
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
func Fn7940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, W, b, X, w, Y, p, Z, aa, x, y, ab, q, r, ac, ad int32
	var z, A, ae, B, C, D, E, F, G, af, s, g, ag, H, k, e int32
	var f, ah, l, I, ai, J, K, L, t, N, aj, u, O, P, Q, c int32
	var ak, d, al, am, an, ao, ap, aq, ar, R, n, S, as, at, T, U int32
	var h, v, i, j, au, V, av int32
	o = 0
	W = m.G0
	b = W - 256
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 2 {
		goto e
	}
	p = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto f
	}
	x = 1
	y = Fn9547(m, p, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y == 0 {
		B = p
		C = x
		goto g
	}
	q = y
h:
	r = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto i
	}
	z = 2
	A = Fn9547(m, r, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if A != 0 {
		s = A
		goto d
	}
	B = r
	C = z
g:
	D = B
	E = 4
	F = C
	G = 9
j:
	Fn9530(m, G, F, 0, E, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	m.G0 = b + 256
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if g == 0 {
		goto k
	}
	H = 16
	k = s + H
	e = q + H
	f = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g == 1 {
		goto l
	}
	base.MemoryFill(m, b, int32(0), int32(256))
	L = g & 7
	if L != 0 {
		goto m
	}
	Q = k
n:
	if 8 <= uint32(g) {
		goto o
	}
p:
	if f == 0 {
		goto q
	}
	n = e
	S = f
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+as))))
	if at != 0 {
		h = n
		goto b
	}
	T = 1
	U = S - T
	if U != 0 {
		n = n + T
		S = U
		goto r
	}
s:
	h = e + f
b:
	v = h - e
	if uint32(v) < uint32(f) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	w = 2
	Fn9529(m, w, w)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		D = o
		E = o
		F = o
		G = 1
		goto j
	}
a:
	return
f:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aa
	goto h
i:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ad
	goto d
k:
	Fn9538(m, 2, 8755936, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
l:
	if f == 0 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = e
	I = f
v:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai == ah {
		h = l
		goto b
	}
	J = 1
	K = I - J
	if K != 0 {
		l = l + J
		I = K
		goto v
	}
	goto s
u:
	h = e
	goto b
m:
	t = k
	N = L
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b+aj))) = uint8(u)
	O = t + u
	P = N - u
	if P != 0 {
		t = O
		N = P
		goto w
	}
	Q = O
	goto n
o:
	c = Q
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b+ak))) = uint8(d)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	*(*uint8)(unsafe.Add(a, uint32(b+al))) = uint8(d)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	*(*uint8)(unsafe.Add(a, uint32(b+am))) = uint8(d)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint8)(unsafe.Add(a, uint32(b+an))) = uint8(d)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	*(*uint8)(unsafe.Add(a, uint32(b+ao))) = uint8(d)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint8)(unsafe.Add(a, uint32(b+ap))) = uint8(d)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	*(*uint8)(unsafe.Add(a, uint32(b+aq))) = uint8(d)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint8)(unsafe.Add(a, uint32(b+ar))) = uint8(d)
	R = c + 8
	if R != g+k {
		c = R
		goto x
	}
	goto p
q:
	h = e
	goto b
t:
	i = f - v
	j = Fn9490(m, i&-8+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	V = j + 16
	if i != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(i+V))) = uint8(av)
	goto c
y:
	base.MemoryCopy(m, V, v+e, i)
	goto z
}
func Fn7941(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn9547(m, s, L)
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
	P = Fn9547(m, u, O)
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
	aJ = Fn9553(m, v, c+12, Q)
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
	Fn9530(m, q, p, 0, o, n)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
k:
	Fn9529(m, 3, 5)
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
	Y = Fn9550(m, X, W)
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
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[58]))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[58]))))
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
	Fn9538(m, 4, 9212670, 0)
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
	aM = Fn9553(m, w, c+8, T)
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
	Fn9538(m, 3, 9237430, 0)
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
	ak = Fn28009(m, l, k, aj)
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
func Fn8016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, Y, E, Z, p, aa, ab, F, G, ac, H, I, J, K, ad int32
	var q, L, h, N, d, ae, r, s, i, j, t, u, af, v, k, w int32
	var O, b, g, P, ag, x, Q, y, ah, l, ai, R, aj, ak, al, am int32
	var an, ao, S, T, z, n, A, B, c, f, e, ap, aq, U, ar, as int32
	var V, at, au, av, aw, ax, ay, az, o, W, aA, aB, X int32
	C = 0
	D = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != D {
		goto f
	}
	p = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 6 {
		goto g
	}
	F = 1
	G = Fn9547(m, p, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if G != 0 {
		q = G
		goto d
	}
	H = p
	I = 9
	J = F
	K = 4
h:
	Fn9530(m, I, J, 0, K, H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
d:
	L = q + 16
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h != 0 {
		goto i
	}
j:
	o = 0
k:
	if o == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aB&64 != 0 {
		goto m
	}
	X = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	return
f:
	E = 1
	Fn9529(m, E, E)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		H = C
		I = D
		J = C
		K = 0
		goto h
	}
a:
	return
g:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ab
	goto d
i:
	N = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i32_u(h), float64(0.75))))
	d = Fn9490(m, N&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = L + h
	s = d + 16
	i = L
	j = s
	t = 0
o:
	u = i + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = af & 63
	if v == 32 {
		goto p
	}
	k = v ^ 32
	if uint32(h) < uint32(k) {
		goto b
	}
	if v == 13 {
		goto q
	}
	w = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_convert_i32_u(k), float64(1.33))))
r:
	O = u + w
	if uint32(r) < uint32(O) {
		goto b
	}
	if 0 < w {
		goto s
	}
	z = u
	n = j
t:
	A = t + k
	if uint32(k) < 45 {
		goto u
	}
	B = z + 1
	if uint32(B) < uint32(r) {
		i = B
		j = n
		t = A
		goto o
	}
	c = B
	f = n
	e = A
e:
	if uint32(e) <= uint32(f-s) {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = 2
	ar = int32(uint32(ap)>>4)&3 | aq<<(uint(U)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ar)
	if uint32(e) < uint32(U) {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	V = 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	au = int32(uint32(as)>>(uint(V)%32))&15 | at<<4 ^ 8
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(au)
	if e == V {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ax = av&63 | aw<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ax)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(ay)
	o = d
	goto k
b:
	Fn9443(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto j
p:
	c = u
	f = j
	e = t
	goto e
q:
	w = 60
	goto r
s:
	b = i + 2
	g = j
v:
	P = b + 3
	if uint32(r) < uint32(P) {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = 4
	Q = 3
	y = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b-y))))
	l = 2
	ai = int32(uint32(ag)>>(uint(x)%32))&Q | ah<<(uint(l)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ai)
	R = b + y
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	al = int32(uint32(aj)>>(uint(l)%32))&15 | ak<<(uint(x)%32) ^ 8
	*(*uint8)(unsafe.Add(a, uint32(g+y))) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ao = am&63 | an<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(ao)
	S = b + x
	T = g + Q
	if uint32(P) < uint32(O) {
		b = S
		g = T
		goto v
	}
	z = S - 1
	n = T
	goto t
u:
	c = z
	f = n
	e = A
	goto e
l:
	W = 0
	Fn8929(m, W, 2, 8757424, W)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	X = 6
	goto n
}
func Fn8394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, R, e, l, w, S, x, g, T, o, y, z, A, U, B, p int32
	var V, C, W, d, n, q, X, Y, D, Z, aa, r, E, F, G, ab int32
	var H, s, ac, I, ad, J, K, h, i, j, k, ae, c, f, af, ag int32
	var ah, L, ai, N, aj, ak, al, am, t, an, ao, ap, aq, ar, as, at int32
	var O, au, av, u, aw, P, ax, Q, ay, az, v, aA, aB, aC, aD, aE int32
	_, _, _, _, _ = al, an, ap, ar, at
	b = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-5) <= 4294967291 {
		goto g
	}
	x = l0 + 48
	g = 9
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != g {
		goto h
	}
	if l == 1 {
		c = b
		f = b
		goto b
	}
	o = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y != 6 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B == 0 {
		d = b
		goto e
	}
	p = B
j:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = p + 16
	W = Fn28022(m, C)
	a = m.M
	if V == W {
		d = C
		goto e
	}
	K = 2
k:
	h = 17
	i = o
	j = K
	k = g
d:
	Fn9530(m, k, j, 0, h, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return
b:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	L = Fn11509(m, af, 8702188, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	if c != 0 {
		goto l
	}
m:
	al = 25697564
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = t
	an = 25697552
	ao = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	ap = 25697568
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	ar = 25697572
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	at = 25697560
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	au = *(*int32)(unsafe.Add(a, uint32(L)+88))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = Fn12840(m, 6574, 6575, au, f, c, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = am
	*(*int32)(unsafe.Add(a, _consts[2])) = ao
	*(*int32)(unsafe.Add(a, _consts[3])) = aq
	*(*int32)(unsafe.Add(a, _consts[4])) = as
	*(*int32)(unsafe.Add(a, _consts[5])) = O
	if O == 0 {
		goto n
	}
o:
	if u == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	aA = Fn9575(m, l1, az, v, v, v)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto q
	}
	Fn12818(m, u)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
g:
	w = 1
	Fn9529(m, w, 4)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		h = b
		i = b
		j = b
		k = w
		goto d
	}
a:
	return
h:
	h = 14
	i = x
	j = 1
	k = g
	goto d
e:
	n = 0
	if uint32(l) < 3 {
		c = d
		f = n
		goto b
	}
	q = l0 + 80
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X == 4 {
		goto r
	}
	D = 3
	Z = Fn9553(m, q, e+12, D)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
	h = 0
	i = q
	j = D
	k = g
	goto d
i:
	if y == 1 {
		d = b
		goto e
	}
	z = 2
	A = Fn9547(m, o, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if A != 0 {
		p = A
		goto j
	}
	K = z
	goto k
f:
	if l != 4 {
		c = d
		f = n
		goto b
	}
	r = l0 + 96
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if E != 6 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == 0 {
		c = d
		f = n
		goto b
	}
	s = H
t:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	I = s + 16
	ad = Fn28022(m, I)
	a = m.M
	if ac == ad {
		c = d
		f = I
		goto b
	}
	J = 4
u:
	h = 17
	i = r
	j = J
	k = g
	goto d
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	goto f
s:
	if E == 1 {
		c = d
		f = n
		goto b
	}
	F = 4
	G = Fn9547(m, r, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if G != 0 {
		s = G
		goto t
	}
	J = F
	goto u
v:
	Fn9538(m, 2, 8763125, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
l:
	N = Fn12247(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if N == 0 {
		goto v
	}
	Fn12251(m, N)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	goto o
p:
	P = 0
	Fn11878(m, P, 8616133, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aC-16))) = u
	goto c
}
func Fn8460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, F, G, p, H, I, J, q, l, r, K, d, L int32
	var s, t, N, O, n, f, P, Q, u, c, e, R, S, T, j, U int32
	var V, g, W, v, w, x, y, X, Y, o, z, Z, k, aa, A, h int32
	var i, ab, B, ac, ad int32
	C = m.G0
	b = C - 32
	m.G0 = b
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if F == 8 {
		goto i
	}
	p = 0
j:
	H = Fn9566(m, E, p, 8990917, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == -1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	l = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if l == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if l2 == 0 {
		goto c
	}
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
a:
	m.G0 = b + 32
	return
i:
	p = l0 + 16
	goto j
b:
	return
k:
	r = 0
	Fn11878(m, r, 8490611, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
c:
	if l == 0 {
		n = -1
		goto d
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t == s {
		n = s
		goto d
	}
	N = Fn12664(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	n = N
d:
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if P == 1 {
		goto l
	}
	if f == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == 0 {
		goto e
	}
	i = Fn9504(m, h, 1, 24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	B = i + 16
	if h != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(h+B))) = uint8(ac)
	goto a
l:
	if f != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	k = Z
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aa&64 != 0 {
		goto p
	}
	A = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto a
o:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f+Q)+16)) = uint8(u)
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto r
	}
	z = u
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	k = z
	goto f
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(R) <= uint32(e) {
		goto t
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T != 1 {
		goto g
	}
	j = Fn9495(m, c, 1, e, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = V & -513
	o = j
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	z = o
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	k = c
	goto f
g:
	g = Fn9490(m, e&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(v) {
		goto u
	}
	w = v
v:
	x = w + 1
	if x != 0 {
		goto w
	}
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		o = g
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y - 1
	o = g
	goto h
u:
	w = e
	goto v
w:
	y = 16
	base.MemoryCopy(m, g+y, c+y, x)
	goto x
p:
	A = 6
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	goto a
m:
	base.MemoryCopy(m, B, f+16, h)
	goto n
}
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, _consts[60]))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, au, av)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	e = 23111200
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
	h = 23111200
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
	Fn8929(m, 0, 2, 8953276, b)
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
	al = Fn11852(m, b+32, 0, 8557606, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+556))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.T0[ap].(func(*base.Module, int32, int32, int32, int32))(m, s, 2054, 9210829, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, ar)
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
	d = 23111200
v:
	aH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aI = Fn28011(m, aH, j)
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
	aO = Fn8570(m, l0, T, S, R, Q, P, c+8, aE, i, l4, E, E)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = aO
	goto t
}
func Fn9296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, C, D, E, F, p, c, G, H, I, J, q, d, K, L, N int32
	var O, r, e, P, Q, R, S, s, f, T, U, V, W, t, g, X int32
	var Y, Z, aa, u, h, ab, ac, ad, ae, v, i, af, ag, ah, ai, w int32
	var j, aj, ak, al, am, x, k, an, ao, ap, aq, y, l, ar, as, at int32
	var au, z, n, av, aw, ax, ay, A, o, az, aA, aB, aC, B int32
	base.MemoryFill(m, l1, int32(0), int32(144))
	b = Fn11258(m, l0, 8427124, 3)
	a = m.M
	if b != 0 {
		goto b
	}
c:
	c = Fn11258(m, l0, 8634176, 3)
	a = m.M
	if c != 0 {
		goto d
	}
e:
	d = Fn11258(m, l0, 8855566, 4)
	a = m.M
	if d != 0 {
		goto f
	}
g:
	e = Fn11258(m, l0, 8722234, 5)
	a = m.M
	if e != 0 {
		goto h
	}
i:
	f = Fn11258(m, l0, 8890990, 3)
	a = m.M
	if f != 0 {
		goto j
	}
k:
	g = Fn11258(m, l0, 8893322, 3)
	a = m.M
	if g != 0 {
		goto l
	}
m:
	h = Fn11258(m, l0, 8427123, 4)
	a = m.M
	if h != 0 {
		goto n
	}
o:
	i = Fn11258(m, l0, 8774738, 4)
	a = m.M
	if i != 0 {
		goto p
	}
q:
	j = Fn11258(m, l0, 8820470, 5)
	a = m.M
	if j != 0 {
		goto r
	}
s:
	k = Fn11258(m, l0, 8820207, 5)
	a = m.M
	if k != 0 {
		goto t
	}
u:
	l = Fn11258(m, l0, 8820460, 5)
	a = m.M
	if l != 0 {
		goto v
	}
w:
	n = Fn11258(m, l0, 8773068, 7)
	a = m.M
	if n != 0 {
		goto x
	}
y:
	o = Fn11258(m, l0, 8534022, 6)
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
	E = Fn11642(m, b, 0)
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
	I = Fn11642(m, c, 0)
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
	N = Fn11642(m, d, 0)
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
	R = Fn11642(m, e, 0)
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
	V = Fn11642(m, f, 0)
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
	Z = Fn11642(m, g, 0)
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
	ad = Fn11642(m, h, 0)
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
	ah = Fn11642(m, i, 0)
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
	al = Fn11642(m, j, 0)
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
	ap = Fn11642(m, k, 0)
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
	at = Fn11642(m, l, 0)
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
	ax = Fn11642(m, n, 0)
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
	aB = Fn11642(m, o, 0)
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
func Fn9310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn28022(m, l3)
	a = m.M
	e = Fn9490(m, d&-8+24)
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
	Fn9302(m, j, l4, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if E == 0 {
		goto k
	}
	f = Fn28022(m, l1)
	a = m.M
	g = Fn9490(m, f&-8+24)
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
	c = Fn9465(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(J)
	Y = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+23)) = Z
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = Fn10041(m, K, c, b+96, 3, b+48)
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
	Fn9443(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	Fn11805(m, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn11805(m, b+32)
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
	Fn11805(m, b+96)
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
	Fn9220(m, l0, l4, 8, 2, 1, 35, 8996208, b)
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
	t = Fn11261(m)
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
	Fn9585(m, l, 0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9585(m, l, 1, x)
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
	Fn11805(m, b+80)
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
	Fn9220(m, l0, l4, 8, 2, 1, 39, 9290904, b+q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 0
	goto e
}
func Fn9518(m *base.Module) {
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
	*(*int32)(unsafe.Add(a, _consts[63])) = i
	E = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = E
	*(*int32)(unsafe.Add(a, _consts[65])) = h
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(Z)+160)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	n = l & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(n)
	Fn9442(m, 25639532)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 3
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(n)
	Fn11862(m)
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
	K = *(*int32)(unsafe.Add(a, _consts[67]))
	if K != 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[67])) = 2
	L = *(*int32)(unsafe.Add(a, _consts[66]))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(L)+160)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	u = k & t
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, _consts[68]))
	e = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f = Fn9490(m, e&-8+24)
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
	g = *(*int32)(unsafe.Add(a, _consts[68]))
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
	Fn9443(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[68])) = f
	z = base.B2i32(c == 0)
	if c != 0 {
		goto p
	}
q:
	S = 25638312
	T = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = b + 16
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
	Fn28045(m, g)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn10012(m)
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
	V = *(*int32)(unsafe.Add(a, _consts[69]))
	W = *(*int32)(unsafe.Add(a, _consts[70]))
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn11867(m, D, V, W, X)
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
	Fn12165(m, o, G)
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
func Fn9696(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	as = Fn11745(m, l0, j, 0)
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
	aF = Fn11745(m, l0, u, 0)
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
	aI = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = aI
	aP = *(*int64)(unsafe.Add(a, _consts[74]))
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
	ah = Fn11745(m, l0, d, 0)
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
	ak = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(B)+19)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[72]))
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
	an = Fn11745(m, l0, g, 0)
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
	aq = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(H)+24)) = uint16(aq)
	aK = *(*int64)(unsafe.Add(a, _consts[76]))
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
	ax = Fn11745(m, l0, o, 0)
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
	aL = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(T)+21)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[78]))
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
	aB = Fn11745(m, l0, r, 0)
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
	aN = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(Z)+23)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[80]))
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
func Fn10174(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn9495(m, b, 1, u, 24)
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
	Fn11874(m, 1, 8663818, 0)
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
	aj = Fn11677(m, l0+ai, j, E)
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
	Fn11804(m, ao)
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
	Fn9443(m, b)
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
	f = Fn9490(m, z&-8+24)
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
	Fn9443(m, b)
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
	Fn10101(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = 25638056
	goto l
}
func Fn10622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, J, k, u, v, K, g, w, L, N, O, b, h, x, y int32
	var P, z, i, Q, R, A, S, d, l, T, U, n, V, W, X, e int32
	var Y, Z, j, aa, ab, ac, ad, ae, o, B, p, af, ag, ah, ai, C int32
	var aj, ak, al, q, am, D, an, E, ao, ap, aq, F, ar, r, as, G int32
	var at, f, au, s, t, av, H, aw, ax, ay int32
	var az int64
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + J
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if u == 12 {
		goto i
	}
	g = k
	w = u
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + O
	h = l0 + N
	x = w & 255
	if x != 8 {
		goto k
	}
	z = g
l:
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Q == 6 {
		goto m
	}
	A = Fn11655(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = A
	l = A
n:
	T = *(*int32)(unsafe.Add(a, uint32(i)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	n = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l, 1, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ae != 15 {
		o = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
b:
	if d == 0 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&64 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if ar == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	G = as - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	if G != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if au != 12 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if H&65280 == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
g:
	Fn11804(m, r)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return ay + 28
i:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	g = v
	w = K
	goto j
h:
	Fn10322(m, g, h, l1, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	B = L & 3
	if B == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if af&33554431 == 0 {
		goto b
	}
	Fn10104(m, b, o, p, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
k:
	if x != 10 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if P != 8 {
		goto h
	}
	z = y + 8
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	l = R
	goto n
a:
	return 0
o:
	W = *(*int32)(unsafe.Add(a, uint32(i)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	e = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l, 1, c, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if b == e {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	if ad == 0 {
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
p:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa != 1 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(e))) = az
	Fn9486(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, g, j, k, E, F, G, l, H, n, o, I, p, f, q, r int32
	var J, K, b, s, L, N, O, t, u, h, P, Q, R, S, T, U int32
	var V, W, X, Y, c, d, Z, aa, v, ab, w, ac, ad, x, y, ae int32
	var af, ag, z, A, ah, B, ai, aj, e int32
	var i, ak, C float64
	_, _ = ac, af
	D = m.G0
	g = D - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = j & -2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if E != 1 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch F {
	case 0:
		goto i
	case 1:
		goto g
	default:
	}
f:
	o = Fn10103(m, g+12, k, 3, l1, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o == 0 {
		d = p
		goto d
	}
	f = o
	q = p
j:
	if q&1 == 0 {
		goto k
	}
	b = f
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if base.B2i32(s != 10) == 0 {
		goto m
	}
	switch s - 3 {
	case 0:
		goto e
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
	}
t:
	c = 0
a:
	d = c ^ 1
d:
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	if Z != 0 {
		goto u
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 18 {
		goto v
	}
	if d&1 != 0 {
		goto w
	}
	ac = 25493620
	ad = *(*int32)(unsafe.Add(a, _consts[81]))
	x = ad - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto x
	}
y:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if ae == 1 {
		B = y
		goto h
	}
	e = y
b:
	m.G0 = g + 16
	return e
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(H+k+4)))
	if n != 0 {
		f = n
		q = j
		goto j
	}
	goto f
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = 1
	if uint32(l) < uint32(G&15-l) {
		goto f
	}
	goto g
c:
	return 0
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(r) < 2 {
		d = 0
		goto d
	}
	if r != 10 {
		d = 1
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	d = base.B2i32(K != 1)
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	b = L + 8
	goto l
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c = base.B2i32(Y != 0)
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if U == 3283 {
		goto z
	}
	V = Fn11669(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	c = V
	goto a
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	c = base.B2i32(R != 0)
	goto a
e:
	c = 1
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto e
	}
	h = 0
	if u == h {
		c = h
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if P == 48 {
		c = h
		goto a
	}
	goto e
o:
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(i, i) != 0 {
		goto A
	}
	C = i
B:
	if base.F64_ne(C, float64(0)) != 0 {
		goto e
	}
	goto t
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(N != 0)
	goto a
A:
	Fn11645(m, 18)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)))
	C = ak
	goto B
z:
	c = 1
	goto a
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aa
	goto b
h:
	ai = Fn10127(m, l0, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	e = ai
	goto b
C:
	if d&1 == 0 {
		goto D
	}
	af = 25493620
	ag = *(*int32)(unsafe.Add(a, _consts[81]))
	z = ag - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto E
	}
F:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if ah != 1 {
		e = A
		goto b
	}
	B = A
	goto h
v:
	if v == 34 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d&1 != 0 {
		goto G
	}
	w = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = w
	e = l1 + 28
	goto b
G:
	w = 3
	goto H
w:
	e = l1 + 56
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
D:
	e = l1 + 56
	goto b
E:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto F
}
func Fn11218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, i, c, f, j, d, k, l, g, n, o, h int32
	_, _ = k, n
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	b = e + l1<<2
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i&-4 != l0 {
		c = b
		for {
			f = c + 2097152
			j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
			if l0 != j&-4 {
				c = f
				continue
			}
			break
			break
		}
		d = f
	} else {
		d = b
	}
	k = 25641976
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	g = 2
	*(*int32)(unsafe.Add(a, _consts[85])) = (d - e) >> (uint(g) % 32)
	n = 25641992
	o = *(*int32)(unsafe.Add(a, _consts[86]))
	h = 1
	*(*int32)(unsafe.Add(a, _consts[86])) = o - h
	*(*int32)(unsafe.Add(a, uint32(d))) = l<<(uint(g)%32) | h
	return
}
func Fn11491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ac = 25637640
	ad = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ad + o
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	ae = *(*int32)(unsafe.Add(a, _consts[88]))
	af = Fn10008(m, ae, 0, 9243989, l)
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
	Fn9443(m, ao)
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
	ah = 25637640
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ai + o
	aj = *(*int32)(unsafe.Add(a, _consts[88]))
	ak = Fn9987(m, aj, 8895975, 0)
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
func Fn11964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = Fn28044(m, 3592)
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
	c = Fn28044(m, u+15)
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
	g = Fn28044(m, A+15)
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
	h = Fn28044(m, D+15)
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
func Fn12042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, N, v, O, l, w, x, P, Q, f, n, y, d, R, h int32
	var g, o, i, z, A, p, b, B, k, C, D, E, F, j, S, T int32
	var U, q, r, G, s, H, V, W, I, t, X, Y, J, u, Z, aa int32
	var K, e int64
	_ = Z
	L = m.G0
	c = L - 4128
	m.G0 = c
	if l1&4096 != 0 {
		goto f
	}
	v = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	O = m.G0
	l = O - 16
	m.G0 = l
	w = Fn27799(m, l0, l+12, 25711556, 25711560, 1)
	a = m.M
	x = -1
	if w == x {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[35]))
	Q = Fn27792(m, w, P, l1)
	a = m.M
	f = Q
i:
	m.G0 = l + 16
	if f < 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[89]))
	if n <= f {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	if E == 0 {
		goto a
	}
	F = E
k:
	j = F + f*20
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn28045(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if T == 47 {
		goto l
	}
	G = c + 32
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	if G == 0 {
		goto m
	}
	V = Fn28022(m, s)
	a = m.M
	if 4096 < uint32(V+1) {
		goto n
	}
	W = Fn28016(m, G, s)
	a = m.M
	I = W
o:
	t = I
c:
	if t == 0 {
		goto b
	}
	X = Fn28022(m, c+32)
	a = m.M
	Y = Fn28022(m, l0)
	a = m.M
	J = X + Y + 2
	u = Fn28044(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 32
	Z = Fn27984(m, u, J, 8562068, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto p
	}
b:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l1
a:
	m.G0 = c + 4128
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2 + 4
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = N
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[36])) = 44
	f = x
	goto i
j:
	if n != 0 {
		goto q
	}
	y = 64
r:
	d = y
s:
	if d <= f {
		d = d << 1
		goto s
	}
	R = *(*int32)(unsafe.Add(a, _consts[90]))
	h = Fn28047(m, R, d*20)
	a = m.M
	if h == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[89]))
	if d <= g {
		goto d
	}
	o = (d - g) & 3
	if o != 0 {
		goto t
	}
	p = g
u:
	if 4294967292 < uint32(g-d) {
		goto d
	}
	b = h + p*20
	B = d - p
v:
	k = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	C = 4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b+C))) = e
	*(*int64)(unsafe.Add(a, uint32(b+12))) = e
	*(*int64)(unsafe.Add(a, uint32(b+24))) = e
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
	*(*int64)(unsafe.Add(a, uint32(b+32))) = e
	*(*int64)(unsafe.Add(a, uint32(b+44))) = e
	*(*int32)(unsafe.Add(a, uint32(b+40))) = k
	*(*int64)(unsafe.Add(a, uint32(b+52))) = e
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = e
	*(*int32)(unsafe.Add(a, uint32(b+60))) = k
	*(*int64)(unsafe.Add(a, uint32(b+72))) = e
	D = B - C
	if D != 0 {
		b = b + 80
		B = D
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, _consts[89])) = d
	*(*int32)(unsafe.Add(a, _consts[90])) = h
	F = h
	goto k
q:
	y = n
	goto r
t:
	i = h + g*20
	z = o
w:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	K = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = K
	*(*int64)(unsafe.Add(a, uint32(i+12))) = K
	A = z - 1
	if A != 0 {
		i = i + 20
		z = A
		goto w
	}
	p = g + o
	goto u
l:
	U = Fn28022(m, l0)
	a = m.M
	q = U + 1
	r = Fn28044(m, q)
	a = m.M
	if r == 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	base.MemoryCopy(m, r, l0, q)
e:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	goto b
m:
	H = Fn28018(m, s)
	a = m.M
	if H != 0 {
		I = H
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 48
	t = 0
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[36])) = 68
	t = 0
	goto c
p:
	return 0
}
func Fn12273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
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
	Z = Fn12704(m, g+12, l13, l14)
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
	w = Fn12689(m, l6)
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
	ar = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[ar].(func(*base.Module, int32))(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[at].(func(*base.Module, int32))(m, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[av].(func(*base.Module, int32))(m, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[ax].(func(*base.Module, int32))(m, p)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[92]))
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
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[L].(func(*base.Module, int32))(m, q)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto o
	}
a:
	return 0
p:
	O = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[O].(func(*base.Module, int32))(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
r:
	Q = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[Q].(func(*base.Module, int32))(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto s
t:
	S = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[S].(func(*base.Module, int32))(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto u
v:
	U = *(*int32)(unsafe.Add(a, _consts[92]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[92]))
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
	W = *(*int32)(unsafe.Add(a, _consts[93]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, 8935726)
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
	x = Fn12689(m, l8)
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
	y = Fn12689(m, l9)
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
	z = Fn12689(m, l10)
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
	ah = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[ah].(func(*base.Module, int32))(m, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
D:
	aj = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aj].(func(*base.Module, int32))(m, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto E
F:
	al = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[al].(func(*base.Module, int32))(m, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto G
H:
	an = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[an].(func(*base.Module, int32))(m, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12603(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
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
	S = Fn12689(m, j)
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
	Q = Fn12225(m, e, j, -1)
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
	W = Fn12689(m, l)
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
	U = Fn12225(m, e, l, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = U
	goto C
n:
	o = Fn12603(m, l0, A)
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
	ad = Fn12689(m, q)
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
	ab = Fn12225(m, e, q, -1)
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
	ah = Fn12689(m, s)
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
	af = Fn12225(m, e, s, -1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = af
	goto G
v:
	u = Fn12603(m, l0, C)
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
	ar = *(*int32)(unsafe.Add(a, _consts[92]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[92]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[ak].(func(*base.Module, int32))(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto K
L:
	am = *(*int32)(unsafe.Add(a, _consts[92]))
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
func Fn12766(m *base.Module, l0 int32, l1 int32) {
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
	aH = Fn12653(m, l0, 1, 9300121)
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
	aJ = Fn12685(m, l0, O)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn12653(m, l0, 1, 9159778)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = Fn12685(m, l0, aN)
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
		c = 8631141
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
	aY = Fn12653(m, l0, 2, 9285711)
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
	S = 8771711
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
	Y = 8656338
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
	ae = 8963760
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
	ak = 8827883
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
	aq = 9005980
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
	bB = Fn12653(m, l0, 1, 9287909)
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
	aX = Fn12695(m, d+1, c)
	a = m.M
	g = base.B2i32(aX == 0)
	goto c
f:
	c = s
	d = b
	goto b
o:
	s = 8908739
	goto f
n:
	s = 8401890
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
		c = 8771772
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
	s = 8830215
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
		c = 8929616
		d = b + 1
		goto b
	}
j:
	P = b + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aS | 32 - 104 {
	case 0:
		c = 8930898
		d = P
		goto b
	default:
		g = f
		goto c
	case 7:
	}
	c = 8493729
	d = P
	goto b
O:
	Q = b + 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch aU | 32 - 99 {
	case 0:
		c = 8807883
		d = Q
		goto b
	default:
		g = f
		goto c
	case 3:
	}
	c = 8619674
	d = Q
	goto b
N:
	c = 8630958
	d = l
	goto b
M:
	c = 8868947
	d = l
	goto b
L:
	c = 8773162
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
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[94]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[94]))))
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
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[94]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[94]))))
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[94]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[94]))))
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[94]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[94]))))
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
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[94]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[94]))))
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
	bu = Fn12653(m, l0, 1, 9273732)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bx = Fn12685(m, l0, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn12653(m, l0, 1, 9158226)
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
	Fn12652(m, l0, j, -1, 5)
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
	aC = 9157038
as:
	aD = aB
	aE = aC
at:
	br = Fn12653(m, l0, aD, aE)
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
	bj = Fn12653(m, l0, n, j)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ax = o
	goto ai
am:
	bl = Fn12653(m, l0, aA, p)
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
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(bp)
	aD = 3
	aE = i + 13
	goto at
ap:
	aB = 6
	goto aq
ar:
	aC = 9156974
	goto as
}
func Fn13266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, c, B, C, q, D, E, u, j, f, v, F, G, w, H int32
	var l, I, J, K, L, N, O, x, g, P, y, Q, R, b, S, n int32
	var T, U, V, h, W, X, Y, d, Z, o, aa, ab, ac, z, ad, r int32
	var p, ae, af, ag, e int32
	var i, k int64
	var A float64
	s = 0
	if l1 == s {
		e = s
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(t)+200))
	if c == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch B - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
d:
	z = Fn13249(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == r {
		e = r
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+132))
	af = *(*int32)(unsafe.Add(a, uint32(p)+128))
	Fn12269(m, ae, 0, af, 12, p+136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = r
b:
	return e
g:
	A = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	d = m.T0[Y].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		e = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+132))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+128))
	Fn12269(m, aa, 0, ab, 12, o+136)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	b = m.T0[R].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		e = 0
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+132))
	U = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Fn12269(m, T, 0, U, 12, n+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = Fn13261(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn13243(m, 0, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)+200))
	if j == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	v = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	F = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G - v
	return f
a:
	return 0
m:
	Fn13228(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
c:
	w = Fn13245(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w != 0 {
		e = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+132))
	J = *(*int32)(unsafe.Add(a, uint32(l)+128))
	Fn12269(m, I, 0, J, 12, l+136)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
n:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.B2i32(x != y)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q - 1
	return g
l:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(x != 0)
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	return b
i:
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	W = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X - 1
	return h
j:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	return d
}
func Fn13299(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503873
	Fn13230(m, l0, 12, 9315432, c)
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
	Fn13289(m, l0, 1)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8814681
	Fn13230(m, l0, 11, 9315432, c+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h = Fn12523(m, G)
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
	Fn13234(m, l0, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
c:
	u = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	b = m.T0[O].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, _consts[92]))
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
	Fn12269(m, S, 0, T, 12, j+136)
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
	Fn12269(m, I, 0, J, 12, i+136)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8592135
	Fn13230(m, l0, 23, 9315432, c+16)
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
func Fn13677(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8988017, L, 8789292)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 0
	Fn13998(m, l0, 80, 786691, N, N)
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
	Z = Fn15168(m, b, 9178049)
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
	ap = Fn13767(m, l0, ao, l, 3, o, o, e+w, f, e+x, c, y, d, b, g, Q, R, P, o)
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
	Fn13388(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn14788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14384(m, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = Fn14386(m, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = Fn14386(m, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = Fn14386(m, l4)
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
	am = Fn14751(m, e, al, e)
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
	aB = Fn14751(m, c, c, aA)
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
	aN = Fn14751(m, c, aM, c)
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
	aT = Fn14751(m, e, c, e)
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
	bg = Fn14751(m, c, be, bf)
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
	bo = Fn14751(m, bm, bn, c)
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
	br = Fn14415(m, bq, 1)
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
	G = Fn14871(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		q = G
		goto d
	}
a:
	return 0
i:
	K = Fn14858(m, l1, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto m
	}
n:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8982648, 813, 8438568)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 16, 524304, r, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = 0
	goto d
m:
	N = Fn14878(m, l0, l1, l4)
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
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8982648, 824, 8438568)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 16, 524291, s, s)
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
func Fn14856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, l, H, I, J, n, K, L, N, O, o, P, Q, R, S int32
	var T, U, p, q, d, V, r, f, s, g, W, X, t, u, Y, Z int32
	var aa, c, v, h, ab, ac, w, x, ad, ae, y, z, A, B, af, ag int32
	var ah, ai, C, aj, ak, al, am, an, ao, ap, aq, ar, D, as, at, au int32
	var i, av, e, aw, ax, E, j, ay, az, aA, aB, k, b, aC int32
	var aD int64
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if H == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != l {
		goto h
	}
	if l0 == l1 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if S == 6 {
		goto j
	}
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = q
	switch q {
	case 0:
		r = p
		goto c
	default:
	case 6:
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if s != 0 {
		goto n
	}
	Fn14472(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v != 0 {
		goto p
	}
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai&2 == 0 {
		goto t
	}
u:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aD
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ar
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if as != 0 {
		goto v
	}
	Fn15908(m, D, 8988868, 263)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	j = E
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = aA
e:
	b = k
b:
	aC = m.G0
	m.G0 = aC + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8988868, 165, 8400685)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 16, 786689, n, n)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = 0
		goto b
	}
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8988868, 169, 8400685)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 16, 101, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = 0
	goto b
i:
	b = 1
	goto b
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn14887(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = r
	goto m
l:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if d != 0 {
		goto w
	}
x:
	r = d
	goto c
w:
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V + 1
	goto x
n:
	if f == 0 {
		goto y
	}
	t = f
	u = s
z:
	Y = Fn14474(m, t, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto o
	}
	b = 0
	goto b
y:
	g = Fn14471(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g
	if g != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		t = g
		u = X
		goto z
	}
	b = 0
	goto b
p:
	if c == 0 {
		goto A
	}
	w = c
	x = v
B:
	ad = Fn14858(m, w, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto s
	}
	b = 0
	goto b
A:
	h = Fn14857(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	if h != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		w = h
		x = ac
		goto B
	}
	b = 0
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if z == 0 {
		goto C
	}
	B = z
D:
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
E:
	Fn15910(m, c, 24, 8988868, 793)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
C:
	A = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if A == 0 {
		goto E
	}
	B = A
	goto D
t:
	C = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = Fn14411(m, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		k = C
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = Fn14411(m, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		k = C
		goto e
	}
	goto u
v:
	Fn15908(m, D, 8988868, 256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = Fn15905(m, au, 8988868, 257)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	if i == 0 {
		goto F
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		j = e
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, i, aw, e)
	j = e
	goto d
F:
	b = 0
	goto b
}
func Fn14981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, s, g, b, t, h, u, i, j, v, w, x, y, z, A int32
	var B, k, C, l, n, D, E, F, G, H, I, J, c, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, f, af, ag, o, p, ah, ai, aj, ak, al, am, an, ao, ap, q int32
	var aq, ar, as, at, e int32
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == d {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	g = s
f:
	b = Fn15906(m, 60, 8983969, 42)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = Fn15834(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn16314(m, g, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto h
	}
	c = r
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	switch K {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	default:
	case 10:
		goto q
	case 11:
		goto r
	case 20:
		goto s
	}
b:
	c = c + 8
	goto i
e:
	g = 0
	goto f
c:
	return e
a:
	return 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i - j
	if j < i {
		e = d
		goto c
	}
	Fn15908(m, 0, 8983969, 70)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16323(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15908(m, b, 8983969, 74)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l - n
	if n < l {
		e = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, D, 8983969, 70)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16323(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15908(m, b, 8983969, 74)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(ae == f)^base.B2i32(af == f) == f {
		goto t
	}
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o - p
	if o <= p {
		goto v
	}
w:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8983969, 280, 8696396)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 60, 786696, q, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return 0
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	goto b
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	goto b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	goto b
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	goto b
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	goto b
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	goto b
x:
	if l2 == 0 {
		goto d
	}
	ar = Fn16045(m, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto d
	}
	Fn14980(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return 0
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag != 0 {
		goto x
	}
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, ah, 8983969, 70)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16323(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15908(m, b, 8983969, 74)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	e = b
	goto c
}
func Fn15402(m *base.Module, l0 int32, l1 int32) {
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
func Fn15766(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn14404(m, D)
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
	Fn14404(m, I)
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
	Fn14404(m, O)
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
	Fn14404(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = aw
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15908(m, af, 8978697, 192)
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
	v = Fn15922(m, u, t, 8978697, 195)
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
	Fn14406(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14406(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14406(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14406(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15908(m, aq, 8978697, 41)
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
	Fn14406(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn14406(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14406(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14406(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15908(m, ab, 8978697, 41)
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
	o = Fn14410(m, d)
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
	p = Fn14410(m, e)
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
	q = Fn14410(m, f)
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
	r = Fn14410(m, g)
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
func Fn16552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn15854(m, h)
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
	u = Fn15857(m, f, 0, g)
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
	b = Fn15906(m, 104, 8984049, 50)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	Fn15908(m, b, 8984049, 55)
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
	p = Fn15854(m, 0)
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
	y = Fn16045(m, l1)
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
	Fn15908(m, b, 8984049, 39)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
C:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8984049, 241, 8696424)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 44, 116, l, l)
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
	Fn16042(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn16818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, d, q, r, s, f, t, u, e, h, i, v, w, x, y int32
	var z, A, j, B, C, D, E, k, F, G, H, I, l, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, n, ao, ap, g, aq int32
	var ar, as, at, au, av, aw, ax, ay, o, az, aA, aB, aC, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x, z, D, H, L, O, Q, S, U, X, Z, ac, ae, ah, aj, am
	_, _, _, _ = ar, au, ax, aB
	p = m.G0
	b = p - 96
	m.G0 = b
	d = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch q {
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
	default:
		c = d
	}
b:
	m.G0 = b + 96
	return c
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aB = Fn14335(m, l0, 8557898, b - -64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = d
	goto b
k:
	au = Fn14335(m, l0, 9159595, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = Fn14110(m, l0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = d
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	g = Fn16874(m, ao, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	ar = Fn14335(m, l0, 8561028, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15908(m, g, 8981350, 290)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = d
	goto b
g:
	aj = Fn14335(m, l0, 9159318, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = Fn14124(m, l0, al, 0, 8520479)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = d
	goto b
i:
	ae = Fn14335(m, l0, 9159577, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = Fn16593(m, l0, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = d
	goto b
e:
	Z = Fn14335(m, l0, 9159508, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = Fn16593(m, l0, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = d
	goto b
d:
	U = Fn14335(m, l0, 9158915, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = Fn16593(m, l0, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = d
	goto b
h:
	S = Fn14335(m, l0, 9141335, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = d
	goto b
f:
	Q = Fn14335(m, l0, 9141362, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = d
	goto b
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	f = Fn16144(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 1210 {
		goto n
	}
	if h == 12 {
		goto o
	}
p:
	z = Fn14335(m, l0, 9141311, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = d
		goto b
	}
a:
	return 0
o:
	switch f - 1208 {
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
	if f == 649 {
		goto l
	}
s:
	O = Fn14335(m, l0, 9141311, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = d
	goto b
n:
	if h != 22 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	x = Fn14335(m, l0, 8557875, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = d
	goto b
t:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	L = Fn14335(m, l0, 8557851, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = d
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	H = Fn14335(m, l0, 8557827, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = d
	goto b
q:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	D = Fn14335(m, l0, 8557796, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = d
	goto b
m:
	c = 0
	goto b
}
func Fn17000(m *base.Module, l0 int32) int32 {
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
	aj = Fn16796(m, b, b)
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
	Q = Fn16901(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if Q == 0 {
		goto A
	}
	aL = Fn17025(m, e, Q)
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
	aT = Fn16980(m, l0, e, d)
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
func Fn18101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, x, b, h, y, i, z, A, B, c, C, D, E, j, F, G int32
	var H, I, J, k, K, l, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, n, af, ag, o, f, ah, p int32
	var ai, aj, ak, q, r, al, am, an, ao, ap, aq, s, ar, d, as, at int32
	var t, u, au, av, aw, ax, ay, v, az, aA, aB, aC, aD, aE, aF, aG int32
	var w, aH, aI, aJ, aK, aL, aM, aN, g int32
	e = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == e {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	c = Fn17966(m, i, l2+4, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+144))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = E<<1 + 18
	if j != l1 {
		goto h
	}
	k = Fn15906(m, 8, 8974580, 718)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k == 0 {
		goto d
	}
	l = 0
	L = Fn14178(m, b+92, b+88, l1, 23657212, l, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+12)))
	if V&7 == 0 {
		goto j
	}
k:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8974580, 733, 9011535)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn15028(m, 57, 141, 8763607, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn14113(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	Fn14151(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15908(m, aE, 8974580, 756)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	Fn17967(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = e
c:
	m.G0 = b + 96
	return g
f:
	i = 0
	goto g
a:
	return 0
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w != 0 {
		goto m
	}
e:
	g = c
	goto c
h:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8974580, 711, 9011535)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	Fn15028(m, 57, 141, 8890497, b - -64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8974580, 725, 9011535)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	Fn15028(m, 57, 141, 8763607, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	n = Fn16134(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = f - ah
	if p != 0 {
		goto o
	}
	if f == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ak = Fn28009(m, ai, aj, f)
	a = m.M
	q = ak
q:
	r = q
r:
	if r != 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	s = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+144))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if d == at<<1 {
		goto t
	}
	u = 0
u:
	if u != 0 {
		goto l
	}
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8974580, 746, 9011535)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	Fn15028(m, 57, 141, 8997923, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == X+l1 {
		goto n
	}
	goto k
o:
	q = p
	goto q
p:
	r = 0
	goto r
s:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8974580, 739, 9011535)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn15028(m, 57, 141, 8409658, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
t:
	t = d + c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = t
	if d != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	u = 1
	goto u
v:
	base.MemoryCopy(m, t, ar, d)
	goto w
m:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn14113(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Fn14151(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15908(m, aM, 8974580, 756)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn18109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	F = Fn15030(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = Fn16208(m, b+1132, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	ab = Fn15031(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = l0
	i = l1
	n = 1
b:
	ad = Fn15030(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = h
	o = Fn14168(m, b+1132, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn15031(m)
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
	al = Fn16143(m, b+32, 50, ak, 0)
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
	an = Fn28022(m, p)
	a = m.M
	z = an
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8809701
	e = b + 12
	A = 9062501
	ao = Fn28022(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8809554
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	aA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aB
	f = b + 12
	B = 8638262
	aq = Fn28022(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8803039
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 8999763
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 8815075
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
	Fn14170(m, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	Fn15908(m, ay, 8983586, 193)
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
	I = Fn15033(m)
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
	l = Fn16235(m, T, b+96, U, V, W, b+1128, b+92, 0, l6, l7)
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
	Fn16210(m, c)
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
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8983586, 140, 8866000)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 159, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn16210(m, c)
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
func Fn18720(m *base.Module, l0 int32, l1 int32) int32 {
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
	Z = Fn18716(m, l0, b+80, p)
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
	T = Fn28015(m, 8483719, d+1)
	a = m.M
	if T != 0 {
		e = c
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U == 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn15027(m, 8968287, 232, 8612545)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn15028(m, 57, 252, 8909657, b - -64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	f = 0
	goto c
j:
	O = Fn28015(m, 8549721, d+1)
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
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn15027(m, 8968287, 208, 8612545)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn15028(m, 57, 252, 8909657, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = 0
	goto c
h:
	C = Fn28015(m, 8640225, d+1)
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
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn15027(m, 8968287, 158, 8612545)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = 0
		goto c
	}
b:
	return 0
o:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn15027(m, 8968287, 174, 8612545)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn15028(m, 57, 126, 8546604, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	f = 0
	goto c
n:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn15027(m, 8968287, 221, 8612545)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn15028(m, 57, 252, 8909657, b+48)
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
func Fn18770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8981544, 661, 8790437)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 125, A, A)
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
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8981544, 153, 8406643)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 57, 220, u, u)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15439(m, p)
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
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8981544, 153, 8406643)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 220, t, t)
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
	Fn15439(m, c)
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
	c = Fn15438(m, S, U, 0, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		s = j
		goto d
	}
	y = Fn15440(m, c)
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
	ac = Fn18766(m, c, y, h, g)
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
	ae = Fn15442(m, c)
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
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8981544, 559, 8631504)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15028(m, 57, 142, 8712320, 0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		d = j
		goto b
	}
a:
	return 0
s:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8981544, 563, 8631504)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15028(m, 57, 142, 8712341, 0)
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
	Z = Fn16356(m, Y, k, z, 0)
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
	Fn15911(m, r, B)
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
	ax = Fn18771(m, l0, l3, p, i, aw, i, q, i+9)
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
	Fn15439(m, p)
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
func Fn19168(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = Fn15974(m, i, l0+28)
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
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8965246, x, 8612701)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	Fn15028(m, 57, 252, 8909657, j)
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
	S = Fn28015(m, 8775263, b+1)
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
	O = Fn28015(m, 8694884, b+1)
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
	ao = Fn17672(m, l0+704, l0+24, an, J)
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
	Z = Fn15979(m, h, j+12)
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
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8975547, 457, 8529957)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 57, 217, H, H)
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
	ah = Fn19169(m, l0, af, ag)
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
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8975547, 484, 8529957)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 57, 111, K, K)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = A
	goto b
}
func Fn19766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hT, f, b7, b, b8, b9, d, j, P, k, Q, ca, R, e, S, hU int32
	var cb, hV, c, cc, cd, l, n, T, U, ce, V, o, cf, g, W, p int32
	var cg, ch, ci, cj, X, ck, cl, Y, hW, cm, hX, cn, co, Z, cp, cq int32
	var aa, cr, cs, ct, ab, cu, cv, ac, cw, cx, ad, cy, cz, q, cA, cB int32
	var cC, ae, cD, cE, af, hY, cF, hZ, cG, cH, ag, cI, cJ, ah, cK, cL int32
	var cM, ai, cN, cO, aj, cP, cQ, ak, cR, cS, r, cT, cU, cV, al, cW int32
	var cX, am, h0, cY, h1, cZ, c0, an, c1, c2, ao, c3, c4, c5, ap, c6 int32
	var c7, aq, c8, c9, ar, da, db, s, dc, dd, de, as, df, dg, at, h2 int32
	var dh, h3, di, dj, au, dk, dl, av, dm, dn, do, aw, dp, dq, ax, dr int32
	var ds, ay, dt, du, t, dv, dw, dx, az, dy, dz, aA, h4, dA, h5, dB int32
	var dC, aB, dD, dE, aC, dF, dG, dH, aD, dI, dJ, aE, dK, dL, aF, dM int32
	var dN, u, dO, dP, dQ, aG, dR, dS, aH, h6, dT, h7, dU, dV, aI, dW int32
	var dX, aJ, dY, dZ, d0, aK, d1, d2, aL, d3, d4, aM, d5, d6, v, d7 int32
	var d8, d9, aN, ea, eb, aO, h8, ec, h9, ed, ee, aP, ef, eg, aQ, eh int32
	var ei, ej, aR, ek, el, aS, em, en, aT, eo, ep, w, eq, er, es, aU int32
	var et, eu, aV, ia, ev, ib, ew, ex, aW, ey, ez, aX, eA, eB, eC, aY int32
	var eD, eE, aZ, eF, eG, a0, eH, eI, x, eJ, eK, eL, a1, eM, eN, eO int32
	var ic, id, eP, eQ, a2, eR, eS, eT, eU, eV, a3, eW, eX, y, a4, eY int32
	var ie, ig, eZ, z, e0, e1, A, a5, a6, e2, a7, B, e3, h, a8, C int32
	var e4, e5, e6, e7, a9, e8, e9, ba, ih, fa, ii, fb, fc, bb, fd, fe int32
	var bc, ff, fg, fh, bd, fi, fj, be, fk, fl, bf, fm, fn, D, fo, fp int32
	var fq, bg, fr, fs, bh, ij, ft, ik, fu, fv, bi, fw, fx, bj, fy, fz int32
	var fA, bk, fB, fC, bl, fD, fE, bm, fF, fG, E, fH, fI, fJ, bn, fK int32
	var fL, bo, il, fM, im, fN, fO, bp, fP, fQ, bq, fR, fS, fT, br, fU int32
	var fV, bs, fW, fX, bt, fY, fZ, F, f0, f1, f2, bu, f3, f4, bv, in int32
	var f5, io, f6, f7, bw, f8, f9, bx, ga, gb, gc, by, gd, ge, bz, gf int32
	var gg, bA, gh, gi, G, gj, gk, gl, bB, gm, gn, bC, ip, gp, iq, gq int32
	var gr, bD, gs, gt, bE, gu, gv, gw, bF, gx, gy, bG, gz, gA, bH, gB int32
	var gC, H, gD, gE, gF, bI, gG, gH, bJ, ir, gI, is, gJ, gK, bK, gL int32
	var gM, bL, gN, gO, gP, bM, gQ, gR, bN, gS, gT, bO, gU, gV, I, gW int32
	var gX, gY, bP, gZ, g0, bQ, it, g1, iu, g2, g3, bR, g4, g5, bS, g6 int32
	var g7, g8, bT, g9, ha, bU, hb, hc, bV, hd, he, J, hf, hg, hh, bW int32
	var hi, hj, bX, iv, hk, iw, hl, hm, bY, hn, ho, bZ, hp, hq, hr, b0 int32
	var hs, ht, b1, hu, hv, b2, hw, hx, K, hy, hz, hA, b3, hB, hC, hD int32
	var ix, iy, hE, hF, b4, hG, hH, hI, hJ, hK, b5, hL, hM, L, b6, hN int32
	var iz, hO, iA, N, hP, hQ, i, O, hR, iB, hS int32
	hT = m.G0
	f = hT - 16
	m.G0 = f
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b7
	if l3 != 0 {
		b = l0 + 128
		b8 = 1073741824
		if uint32(b8) <= uint32(l3) {
			b9 = b8
		} else {
			b9 = l3
		}
		d = l0 + 32
		P = l1
		Q = l2
		R = l3
		S = b9
		j = P
		k = Q
		ca = R
		e = S
		for {
			hU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			cb = 1
			hV = m.G0
			c = hV - 16
			m.G0 = c
			cc = f + 12
			cd = *(*int32)(unsafe.Add(a, uint32(cc)))
			if cd < 0 {
				i = -1
			} else {
				l = cd & 7
				if int32(uint32(hU)>>(uint(cb)%32))&cb != 0 {
					if e == 0 {
						i = l
					} else {
						n = l
						T = k
						U = j
						ce = e
						for {
							if n == 0 {
								V = *(*int32)(unsafe.Add(a, uint32(d)))
								o = 16
								cf = -16711936
								g = 8
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((V^base.I32_rotr(V, o))&cf)>>(uint(g)%32)) ^ base.I32_rotr(V, g)
								W = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((W^base.I32_rotr(W, o))&cf)>>(uint(g)%32)) ^ base.I32_rotr(W, g)
								p = c + g
								cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
								ch = *(*int32)(unsafe.Add(a, uint32(b)))
								ci = *(*int32)(unsafe.Add(a, uint32(p)))
								cj = int32(uint32(ci) >> (uint(o) % 32))
								X = ch * cj
								if X != 0 {
									ck = 16
									cl = X&65535 - int32(uint32(X)>>(uint(ck)%32))
									Y = cl - int32(uint32(cl)>>(uint(ck)%32))
								} else {
									Y = 1 - (cj + ch)
								}
								hW = *(*int32)(unsafe.Add(a, uint32(b)+8))
								cm = hW + int32(uint32(cg)>>(uint(o)%32))
								hX = *(*int32)(unsafe.Add(a, uint32(b)+4))
								cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
								co = cg & 65535
								Z = cn * co
								if Z != 0 {
									cp = 16
									cq = Z&65535 - int32(uint32(Z)>>(uint(cp)%32))
									aa = cq - int32(uint32(cq)>>(uint(cp)%32))
								} else {
									aa = 1 - (cn + co)
								}
								cr = hX + ci
								cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
								ct = (Y ^ cm) & 65535
								ab = cs * ct
								if ab != 0 {
									cu = 16
									cv = ab&65535 - int32(uint32(ab)>>(uint(cu)%32))
									ac = cv - int32(uint32(cv)>>(uint(cu)%32))
								} else {
									ac = 1 - (cs + ct)
								}
								cw = (aa ^ cr + ac) & 65535
								cx = *(*int32)(unsafe.Add(a, uint32(b)+20))
								ad = cw * cx
								if ad != 0 {
									cy = 16
									cz = ad&65535 - int32(uint32(ad)>>(uint(cy)%32))
									q = cz - int32(uint32(cz)>>(uint(cy)%32))
								} else {
									q = 1 - (cw + cx)
								}
								cA = q + ac
								cB = (q ^ Y) & 65535
								cC = *(*int32)(unsafe.Add(a, uint32(b)+24))
								ae = cB * cC
								if ae != 0 {
									cD = 16
									cE = ae&65535 - int32(uint32(ae)>>(uint(cD)%32))
									af = cE - int32(uint32(cE)>>(uint(cD)%32))
								} else {
									af = 1 - (cB + cC)
								}
								hY = *(*int32)(unsafe.Add(a, uint32(b)+32))
								cF = hY + (cA ^ cr)
								hZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
								cG = *(*int32)(unsafe.Add(a, uint32(b)+36))
								cH = (cA ^ aa) & 65535
								ag = cG * cH
								if ag != 0 {
									cI = 16
									cJ = ag&65535 - int32(uint32(ag)>>(uint(cI)%32))
									ah = cJ - int32(uint32(cJ)>>(uint(cI)%32))
								} else {
									ah = 1 - (cG + cH)
								}
								cK = q ^ cm + hZ
								cL = *(*int32)(unsafe.Add(a, uint32(b)+40))
								cM = (af ^ cF) & 65535
								ai = cL * cM
								if ai != 0 {
									cN = 16
									cO = ai&65535 - int32(uint32(ai)>>(uint(cN)%32))
									aj = cO - int32(uint32(cO)>>(uint(cN)%32))
								} else {
									aj = 1 - (cL + cM)
								}
								cP = (ah ^ cK + aj) & 65535
								cQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
								ak = cP * cQ
								if ak != 0 {
									cR = 16
									cS = ak&65535 - int32(uint32(ak)>>(uint(cR)%32))
									r = cS - int32(uint32(cS)>>(uint(cR)%32))
								} else {
									r = 1 - (cP + cQ)
								}
								cT = r + aj
								cU = (r ^ af) & 65535
								cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
								al = cU * cV
								if al != 0 {
									cW = 16
									cX = al&65535 - int32(uint32(al)>>(uint(cW)%32))
									am = cX - int32(uint32(cX)>>(uint(cW)%32))
								} else {
									am = 1 - (cU + cV)
								}
								h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
								cY = h0 + (cT ^ cK)
								h1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
								cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
								c0 = (cT ^ ah) & 65535
								an = cZ * c0
								if an != 0 {
									c1 = 16
									c2 = an&65535 - int32(uint32(an)>>(uint(c1)%32))
									ao = c2 - int32(uint32(c2)>>(uint(c1)%32))
								} else {
									ao = 1 - (cZ + c0)
								}
								c3 = r ^ cF + h1
								c4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
								c5 = (am ^ cY) & 65535
								ap = c4 * c5
								if ap != 0 {
									c6 = 16
									c7 = ap&65535 - int32(uint32(ap)>>(uint(c6)%32))
									aq = c7 - int32(uint32(c7)>>(uint(c6)%32))
								} else {
									aq = 1 - (c4 + c5)
								}
								c8 = (ao ^ c3 + aq) & 65535
								c9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
								ar = c8 * c9
								if ar != 0 {
									da = 16
									db = ar&65535 - int32(uint32(ar)>>(uint(da)%32))
									s = db - int32(uint32(db)>>(uint(da)%32))
								} else {
									s = 1 - (c8 + c9)
								}
								dc = s + aq
								dd = (s ^ am) & 65535
								de = *(*int32)(unsafe.Add(a, uint32(b)+72))
								as = dd * de
								if as != 0 {
									df = 16
									dg = as&65535 - int32(uint32(as)>>(uint(df)%32))
									at = dg - int32(uint32(dg)>>(uint(df)%32))
								} else {
									at = 1 - (dd + de)
								}
								h2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
								dh = h2 + (dc ^ c3)
								h3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
								di = *(*int32)(unsafe.Add(a, uint32(b)+84))
								dj = (dc ^ ao) & 65535
								au = di * dj
								if au != 0 {
									dk = 16
									dl = au&65535 - int32(uint32(au)>>(uint(dk)%32))
									av = dl - int32(uint32(dl)>>(uint(dk)%32))
								} else {
									av = 1 - (di + dj)
								}
								dm = s ^ cY + h3
								dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
								do = (at ^ dh) & 65535
								aw = dn * do
								if aw != 0 {
									dp = 16
									dq = aw&65535 - int32(uint32(aw)>>(uint(dp)%32))
									ax = dq - int32(uint32(dq)>>(uint(dp)%32))
								} else {
									ax = 1 - (dn + do)
								}
								dr = (av ^ dm + ax) & 65535
								ds = *(*int32)(unsafe.Add(a, uint32(b)+92))
								ay = dr * ds
								if ay != 0 {
									dt = 16
									du = ay&65535 - int32(uint32(ay)>>(uint(dt)%32))
									t = du - int32(uint32(du)>>(uint(dt)%32))
								} else {
									t = 1 - (dr + ds)
								}
								dv = t + ax
								dw = (t ^ at) & 65535
								dx = *(*int32)(unsafe.Add(a, uint32(b)+96))
								az = dw * dx
								if az != 0 {
									dy = 16
									dz = az&65535 - int32(uint32(az)>>(uint(dy)%32))
									aA = dz - int32(uint32(dz)>>(uint(dy)%32))
								} else {
									aA = 1 - (dw + dx)
								}
								h4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
								dA = h4 + (dv ^ dm)
								h5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
								dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
								dC = (dv ^ av) & 65535
								aB = dB * dC
								if aB != 0 {
									dD = 16
									dE = aB&65535 - int32(uint32(aB)>>(uint(dD)%32))
									aC = dE - int32(uint32(dE)>>(uint(dD)%32))
								} else {
									aC = 1 - (dB + dC)
								}
								dF = t ^ dh + h5
								dG = *(*int32)(unsafe.Add(a, uint32(b)+112))
								dH = (aA ^ dA) & 65535
								aD = dG * dH
								if aD != 0 {
									dI = 16
									dJ = aD&65535 - int32(uint32(aD)>>(uint(dI)%32))
									aE = dJ - int32(uint32(dJ)>>(uint(dI)%32))
								} else {
									aE = 1 - (dG + dH)
								}
								dK = (aC ^ dF + aE) & 65535
								dL = *(*int32)(unsafe.Add(a, uint32(b)+116))
								aF = dK * dL
								if aF != 0 {
									dM = 16
									dN = aF&65535 - int32(uint32(aF)>>(uint(dM)%32))
									u = dN - int32(uint32(dN)>>(uint(dM)%32))
								} else {
									u = 1 - (dK + dL)
								}
								dO = u + aE
								dP = (u ^ aA) & 65535
								dQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
								aG = dP * dQ
								if aG != 0 {
									dR = 16
									dS = aG&65535 - int32(uint32(aG)>>(uint(dR)%32))
									aH = dS - int32(uint32(dS)>>(uint(dR)%32))
								} else {
									aH = 1 - (dP + dQ)
								}
								h6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
								dT = h6 + (dO ^ dF)
								h7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
								dU = *(*int32)(unsafe.Add(a, uint32(b)+132))
								dV = (dO ^ aC) & 65535
								aI = dU * dV
								if aI != 0 {
									dW = 16
									dX = aI&65535 - int32(uint32(aI)>>(uint(dW)%32))
									aJ = dX - int32(uint32(dX)>>(uint(dW)%32))
								} else {
									aJ = 1 - (dU + dV)
								}
								dY = u ^ dA + h7
								dZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
								d0 = (aH ^ dT) & 65535
								aK = dZ * d0
								if aK != 0 {
									d1 = 16
									d2 = aK&65535 - int32(uint32(aK)>>(uint(d1)%32))
									aL = d2 - int32(uint32(d2)>>(uint(d1)%32))
								} else {
									aL = 1 - (dZ + d0)
								}
								d3 = (aJ ^ dY + aL) & 65535
								d4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
								aM = d3 * d4
								if aM != 0 {
									d5 = 16
									d6 = aM&65535 - int32(uint32(aM)>>(uint(d5)%32))
									v = d6 - int32(uint32(d6)>>(uint(d5)%32))
								} else {
									v = 1 - (d3 + d4)
								}
								d7 = v + aL
								d8 = (v ^ aH) & 65535
								d9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
								aN = d8 * d9
								if aN != 0 {
									ea = 16
									eb = aN&65535 - int32(uint32(aN)>>(uint(ea)%32))
									aO = eb - int32(uint32(eb)>>(uint(ea)%32))
								} else {
									aO = 1 - (d8 + d9)
								}
								h8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
								ec = h8 + (d7 ^ dY)
								h9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
								ed = *(*int32)(unsafe.Add(a, uint32(b)+156))
								ee = (d7 ^ aJ) & 65535
								aP = ed * ee
								if aP != 0 {
									ef = 16
									eg = aP&65535 - int32(uint32(aP)>>(uint(ef)%32))
									aQ = eg - int32(uint32(eg)>>(uint(ef)%32))
								} else {
									aQ = 1 - (ed + ee)
								}
								eh = v ^ dT + h9
								ei = *(*int32)(unsafe.Add(a, uint32(b)+160))
								ej = (aO ^ ec) & 65535
								aR = ei * ej
								if aR != 0 {
									ek = 16
									el = aR&65535 - int32(uint32(aR)>>(uint(ek)%32))
									aS = el - int32(uint32(el)>>(uint(ek)%32))
								} else {
									aS = 1 - (ei + ej)
								}
								em = (aQ ^ eh + aS) & 65535
								en = *(*int32)(unsafe.Add(a, uint32(b)+164))
								aT = em * en
								if aT != 0 {
									eo = 16
									ep = aT&65535 - int32(uint32(aT)>>(uint(eo)%32))
									w = ep - int32(uint32(ep)>>(uint(eo)%32))
								} else {
									w = 1 - (em + en)
								}
								eq = w + aS
								er = (w ^ aO) & 65535
								es = *(*int32)(unsafe.Add(a, uint32(b)+168))
								aU = er * es
								if aU != 0 {
									et = 16
									eu = aU&65535 - int32(uint32(aU)>>(uint(et)%32))
									aV = eu - int32(uint32(eu)>>(uint(et)%32))
								} else {
									aV = 1 - (er + es)
								}
								ia = *(*int32)(unsafe.Add(a, uint32(b)+176))
								ev = ia + (eq ^ eh)
								ib = *(*int32)(unsafe.Add(a, uint32(b)+172))
								ew = *(*int32)(unsafe.Add(a, uint32(b)+180))
								ex = (eq ^ aQ) & 65535
								aW = ew * ex
								if aW != 0 {
									ey = 16
									ez = aW&65535 - int32(uint32(aW)>>(uint(ey)%32))
									aX = ez - int32(uint32(ez)>>(uint(ey)%32))
								} else {
									aX = 1 - (ew + ex)
								}
								eA = w ^ ec + ib
								eB = *(*int32)(unsafe.Add(a, uint32(b)+184))
								eC = (aV ^ ev) & 65535
								aY = eB * eC
								if aY != 0 {
									eD = 16
									eE = aY&65535 - int32(uint32(aY)>>(uint(eD)%32))
									aZ = eE - int32(uint32(eE)>>(uint(eD)%32))
								} else {
									aZ = 1 - (eB + eC)
								}
								eF = (aX ^ eA + aZ) & 65535
								eG = *(*int32)(unsafe.Add(a, uint32(b)+188))
								a0 = eF * eG
								if a0 != 0 {
									eH = 16
									eI = a0&65535 - int32(uint32(a0)>>(uint(eH)%32))
									x = eI - int32(uint32(eI)>>(uint(eH)%32))
								} else {
									x = 1 - (eF + eG)
								}
								eJ = x + aZ
								eK = (x ^ aV) & 65535
								eL = *(*int32)(unsafe.Add(a, uint32(b)+192))
								a1 = eK * eL
								if a1 != 0 {
									eM = 16
									eN = a1&65535 - int32(uint32(a1)>>(uint(eM)%32))
									eO = eN - int32(uint32(eN)>>(uint(eM)%32))
								} else {
									eO = 1 - (eK + eL)
								}
								ic = *(*int32)(unsafe.Add(a, uint32(b)+200))
								id = *(*int32)(unsafe.Add(a, uint32(b)+196))
								eP = *(*int32)(unsafe.Add(a, uint32(b)+204))
								eQ = (eJ ^ aX) & 65535
								a2 = eP * eQ
								if a2 != 0 {
									eR = 16
									eS = a2&65535 - int32(uint32(a2)>>(uint(eR)%32))
									eT = eS - int32(uint32(eS)>>(uint(eR)%32))
								} else {
									eT = 1 - (eQ + eP)
								}
								eU = 65535
								eV = 16
								*(*int32)(unsafe.Add(a, uint32(p)+4)) = eT&eU | (ic+(x^ev))<<(uint(eV)%32)
								*(*int32)(unsafe.Add(a, uint32(p))) = (id+(eJ^eA))&eU | eO<<(uint(eV)%32)
								a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
								eW = 16
								eX = -16711936
								y = 8
								*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32((a3^base.I32_rotr(a3, eW))&eX)>>(uint(y)%32)) ^ base.I32_rotr(a3, y)
								a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32((a4^base.I32_rotr(a4, eW))&eX)>>(uint(y)%32)) ^ base.I32_rotr(a4, y)
							} else {
							}
							eY = n + d
							ie = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
							ig = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
							eZ = ie ^ ig
							*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(eZ)
							*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(eZ)
							z = 1
							e0 = (n + z) & 7
							e1 = ce - z
							if e1 != 0 {
								n = e0
								T = T + z
								U = U + z
								ce = e1
								continue
							}
							break
							break
						}
						i = e0
					}
				} else {
					if e == 0 {
						i = l
					} else {
						A = l
						a5 = k
						a6 = j
						e2 = e
						for {
							if A == 0 {
								a7 = *(*int32)(unsafe.Add(a, uint32(d)))
								B = 16
								e3 = -16711936
								h = 8
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((a7^base.I32_rotr(a7, B))&e3)>>(uint(h)%32)) ^ base.I32_rotr(a7, h)
								a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((a8^base.I32_rotr(a8, B))&e3)>>(uint(h)%32)) ^ base.I32_rotr(a8, h)
								C = c + h
								e4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
								e5 = *(*int32)(unsafe.Add(a, uint32(b)))
								e6 = *(*int32)(unsafe.Add(a, uint32(C)))
								e7 = int32(uint32(e6) >> (uint(B) % 32))
								a9 = e5 * e7
								if a9 != 0 {
									e8 = 16
									e9 = a9&65535 - int32(uint32(a9)>>(uint(e8)%32))
									ba = e9 - int32(uint32(e9)>>(uint(e8)%32))
								} else {
									ba = 1 - (e7 + e5)
								}
								ih = *(*int32)(unsafe.Add(a, uint32(b)+8))
								fa = ih + int32(uint32(e4)>>(uint(B)%32))
								ii = *(*int32)(unsafe.Add(a, uint32(b)+4))
								fb = *(*int32)(unsafe.Add(a, uint32(b)+12))
								fc = e4 & 65535
								bb = fb * fc
								if bb != 0 {
									fd = 16
									fe = bb&65535 - int32(uint32(bb)>>(uint(fd)%32))
									bc = fe - int32(uint32(fe)>>(uint(fd)%32))
								} else {
									bc = 1 - (fb + fc)
								}
								ff = ii + e6
								fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
								fh = (ba ^ fa) & 65535
								bd = fg * fh
								if bd != 0 {
									fi = 16
									fj = bd&65535 - int32(uint32(bd)>>(uint(fi)%32))
									be = fj - int32(uint32(fj)>>(uint(fi)%32))
								} else {
									be = 1 - (fg + fh)
								}
								fk = (bc ^ ff + be) & 65535
								fl = *(*int32)(unsafe.Add(a, uint32(b)+20))
								bf = fk * fl
								if bf != 0 {
									fm = 16
									fn = bf&65535 - int32(uint32(bf)>>(uint(fm)%32))
									D = fn - int32(uint32(fn)>>(uint(fm)%32))
								} else {
									D = 1 - (fk + fl)
								}
								fo = D + be
								fp = (D ^ ba) & 65535
								fq = *(*int32)(unsafe.Add(a, uint32(b)+24))
								bg = fp * fq
								if bg != 0 {
									fr = 16
									fs = bg&65535 - int32(uint32(bg)>>(uint(fr)%32))
									bh = fs - int32(uint32(fs)>>(uint(fr)%32))
								} else {
									bh = 1 - (fp + fq)
								}
								ij = *(*int32)(unsafe.Add(a, uint32(b)+32))
								ft = ij + (fo ^ ff)
								ik = *(*int32)(unsafe.Add(a, uint32(b)+28))
								fu = *(*int32)(unsafe.Add(a, uint32(b)+36))
								fv = (fo ^ bc) & 65535
								bi = fu * fv
								if bi != 0 {
									fw = 16
									fx = bi&65535 - int32(uint32(bi)>>(uint(fw)%32))
									bj = fx - int32(uint32(fx)>>(uint(fw)%32))
								} else {
									bj = 1 - (fu + fv)
								}
								fy = D ^ fa + ik
								fz = *(*int32)(unsafe.Add(a, uint32(b)+40))
								fA = (bh ^ ft) & 65535
								bk = fz * fA
								if bk != 0 {
									fB = 16
									fC = bk&65535 - int32(uint32(bk)>>(uint(fB)%32))
									bl = fC - int32(uint32(fC)>>(uint(fB)%32))
								} else {
									bl = 1 - (fz + fA)
								}
								fD = (bj ^ fy + bl) & 65535
								fE = *(*int32)(unsafe.Add(a, uint32(b)+44))
								bm = fD * fE
								if bm != 0 {
									fF = 16
									fG = bm&65535 - int32(uint32(bm)>>(uint(fF)%32))
									E = fG - int32(uint32(fG)>>(uint(fF)%32))
								} else {
									E = 1 - (fD + fE)
								}
								fH = E + bl
								fI = (E ^ bh) & 65535
								fJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
								bn = fI * fJ
								if bn != 0 {
									fK = 16
									fL = bn&65535 - int32(uint32(bn)>>(uint(fK)%32))
									bo = fL - int32(uint32(fL)>>(uint(fK)%32))
								} else {
									bo = 1 - (fI + fJ)
								}
								il = *(*int32)(unsafe.Add(a, uint32(b)+56))
								fM = il + (fH ^ fy)
								im = *(*int32)(unsafe.Add(a, uint32(b)+52))
								fN = *(*int32)(unsafe.Add(a, uint32(b)+60))
								fO = (fH ^ bj) & 65535
								bp = fN * fO
								if bp != 0 {
									fP = 16
									fQ = bp&65535 - int32(uint32(bp)>>(uint(fP)%32))
									bq = fQ - int32(uint32(fQ)>>(uint(fP)%32))
								} else {
									bq = 1 - (fN + fO)
								}
								fR = E ^ ft + im
								fS = *(*int32)(unsafe.Add(a, uint32(b)+64))
								fT = (bo ^ fM) & 65535
								br = fS * fT
								if br != 0 {
									fU = 16
									fV = br&65535 - int32(uint32(br)>>(uint(fU)%32))
									bs = fV - int32(uint32(fV)>>(uint(fU)%32))
								} else {
									bs = 1 - (fS + fT)
								}
								fW = (bq ^ fR + bs) & 65535
								fX = *(*int32)(unsafe.Add(a, uint32(b)+68))
								bt = fW * fX
								if bt != 0 {
									fY = 16
									fZ = bt&65535 - int32(uint32(bt)>>(uint(fY)%32))
									F = fZ - int32(uint32(fZ)>>(uint(fY)%32))
								} else {
									F = 1 - (fW + fX)
								}
								f0 = F + bs
								f1 = (F ^ bo) & 65535
								f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
								bu = f1 * f2
								if bu != 0 {
									f3 = 16
									f4 = bu&65535 - int32(uint32(bu)>>(uint(f3)%32))
									bv = f4 - int32(uint32(f4)>>(uint(f3)%32))
								} else {
									bv = 1 - (f1 + f2)
								}
								in = *(*int32)(unsafe.Add(a, uint32(b)+80))
								f5 = in + (f0 ^ fR)
								io = *(*int32)(unsafe.Add(a, uint32(b)+76))
								f6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
								f7 = (f0 ^ bq) & 65535
								bw = f6 * f7
								if bw != 0 {
									f8 = 16
									f9 = bw&65535 - int32(uint32(bw)>>(uint(f8)%32))
									bx = f9 - int32(uint32(f9)>>(uint(f8)%32))
								} else {
									bx = 1 - (f6 + f7)
								}
								ga = F ^ fM + io
								gb = *(*int32)(unsafe.Add(a, uint32(b)+88))
								gc = (bv ^ f5) & 65535
								by = gb * gc
								if by != 0 {
									gd = 16
									ge = by&65535 - int32(uint32(by)>>(uint(gd)%32))
									bz = ge - int32(uint32(ge)>>(uint(gd)%32))
								} else {
									bz = 1 - (gb + gc)
								}
								gf = (bx ^ ga + bz) & 65535
								gg = *(*int32)(unsafe.Add(a, uint32(b)+92))
								bA = gf * gg
								if bA != 0 {
									gh = 16
									gi = bA&65535 - int32(uint32(bA)>>(uint(gh)%32))
									G = gi - int32(uint32(gi)>>(uint(gh)%32))
								} else {
									G = 1 - (gf + gg)
								}
								gj = G + bz
								gk = (G ^ bv) & 65535
								gl = *(*int32)(unsafe.Add(a, uint32(b)+96))
								bB = gk * gl
								if bB != 0 {
									gm = 16
									gn = bB&65535 - int32(uint32(bB)>>(uint(gm)%32))
									bC = gn - int32(uint32(gn)>>(uint(gm)%32))
								} else {
									bC = 1 - (gk + gl)
								}
								ip = *(*int32)(unsafe.Add(a, uint32(b)+104))
								gp = ip + (gj ^ ga)
								iq = *(*int32)(unsafe.Add(a, uint32(b)+100))
								gq = *(*int32)(unsafe.Add(a, uint32(b)+108))
								gr = (gj ^ bx) & 65535
								bD = gq * gr
								if bD != 0 {
									gs = 16
									gt = bD&65535 - int32(uint32(bD)>>(uint(gs)%32))
									bE = gt - int32(uint32(gt)>>(uint(gs)%32))
								} else {
									bE = 1 - (gq + gr)
								}
								gu = G ^ f5 + iq
								gv = *(*int32)(unsafe.Add(a, uint32(b)+112))
								gw = (bC ^ gp) & 65535
								bF = gv * gw
								if bF != 0 {
									gx = 16
									gy = bF&65535 - int32(uint32(bF)>>(uint(gx)%32))
									bG = gy - int32(uint32(gy)>>(uint(gx)%32))
								} else {
									bG = 1 - (gv + gw)
								}
								gz = (bE ^ gu + bG) & 65535
								gA = *(*int32)(unsafe.Add(a, uint32(b)+116))
								bH = gz * gA
								if bH != 0 {
									gB = 16
									gC = bH&65535 - int32(uint32(bH)>>(uint(gB)%32))
									H = gC - int32(uint32(gC)>>(uint(gB)%32))
								} else {
									H = 1 - (gz + gA)
								}
								gD = H + bG
								gE = (H ^ bC) & 65535
								gF = *(*int32)(unsafe.Add(a, uint32(b)+120))
								bI = gE * gF
								if bI != 0 {
									gG = 16
									gH = bI&65535 - int32(uint32(bI)>>(uint(gG)%32))
									bJ = gH - int32(uint32(gH)>>(uint(gG)%32))
								} else {
									bJ = 1 - (gE + gF)
								}
								ir = *(*int32)(unsafe.Add(a, uint32(b)+128))
								gI = ir + (gD ^ gu)
								is = *(*int32)(unsafe.Add(a, uint32(b)+124))
								gJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
								gK = (gD ^ bE) & 65535
								bK = gJ * gK
								if bK != 0 {
									gL = 16
									gM = bK&65535 - int32(uint32(bK)>>(uint(gL)%32))
									bL = gM - int32(uint32(gM)>>(uint(gL)%32))
								} else {
									bL = 1 - (gJ + gK)
								}
								gN = H ^ gp + is
								gO = *(*int32)(unsafe.Add(a, uint32(b)+136))
								gP = (bJ ^ gI) & 65535
								bM = gO * gP
								if bM != 0 {
									gQ = 16
									gR = bM&65535 - int32(uint32(bM)>>(uint(gQ)%32))
									bN = gR - int32(uint32(gR)>>(uint(gQ)%32))
								} else {
									bN = 1 - (gO + gP)
								}
								gS = (bL ^ gN + bN) & 65535
								gT = *(*int32)(unsafe.Add(a, uint32(b)+140))
								bO = gS * gT
								if bO != 0 {
									gU = 16
									gV = bO&65535 - int32(uint32(bO)>>(uint(gU)%32))
									I = gV - int32(uint32(gV)>>(uint(gU)%32))
								} else {
									I = 1 - (gS + gT)
								}
								gW = I + bN
								gX = (I ^ bJ) & 65535
								gY = *(*int32)(unsafe.Add(a, uint32(b)+144))
								bP = gX * gY
								if bP != 0 {
									gZ = 16
									g0 = bP&65535 - int32(uint32(bP)>>(uint(gZ)%32))
									bQ = g0 - int32(uint32(g0)>>(uint(gZ)%32))
								} else {
									bQ = 1 - (gX + gY)
								}
								it = *(*int32)(unsafe.Add(a, uint32(b)+152))
								g1 = it + (gW ^ gN)
								iu = *(*int32)(unsafe.Add(a, uint32(b)+148))
								g2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
								g3 = (gW ^ bL) & 65535
								bR = g2 * g3
								if bR != 0 {
									g4 = 16
									g5 = bR&65535 - int32(uint32(bR)>>(uint(g4)%32))
									bS = g5 - int32(uint32(g5)>>(uint(g4)%32))
								} else {
									bS = 1 - (g2 + g3)
								}
								g6 = I ^ gI + iu
								g7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
								g8 = (bQ ^ g1) & 65535
								bT = g7 * g8
								if bT != 0 {
									g9 = 16
									ha = bT&65535 - int32(uint32(bT)>>(uint(g9)%32))
									bU = ha - int32(uint32(ha)>>(uint(g9)%32))
								} else {
									bU = 1 - (g7 + g8)
								}
								hb = (bS ^ g6 + bU) & 65535
								hc = *(*int32)(unsafe.Add(a, uint32(b)+164))
								bV = hb * hc
								if bV != 0 {
									hd = 16
									he = bV&65535 - int32(uint32(bV)>>(uint(hd)%32))
									J = he - int32(uint32(he)>>(uint(hd)%32))
								} else {
									J = 1 - (hb + hc)
								}
								hf = J + bU
								hg = (J ^ bQ) & 65535
								hh = *(*int32)(unsafe.Add(a, uint32(b)+168))
								bW = hg * hh
								if bW != 0 {
									hi = 16
									hj = bW&65535 - int32(uint32(bW)>>(uint(hi)%32))
									bX = hj - int32(uint32(hj)>>(uint(hi)%32))
								} else {
									bX = 1 - (hg + hh)
								}
								iv = *(*int32)(unsafe.Add(a, uint32(b)+176))
								hk = iv + (hf ^ g6)
								iw = *(*int32)(unsafe.Add(a, uint32(b)+172))
								hl = *(*int32)(unsafe.Add(a, uint32(b)+180))
								hm = (hf ^ bS) & 65535
								bY = hl * hm
								if bY != 0 {
									hn = 16
									ho = bY&65535 - int32(uint32(bY)>>(uint(hn)%32))
									bZ = ho - int32(uint32(ho)>>(uint(hn)%32))
								} else {
									bZ = 1 - (hl + hm)
								}
								hp = J ^ g1 + iw
								hq = *(*int32)(unsafe.Add(a, uint32(b)+184))
								hr = (bX ^ hk) & 65535
								b0 = hq * hr
								if b0 != 0 {
									hs = 16
									ht = b0&65535 - int32(uint32(b0)>>(uint(hs)%32))
									b1 = ht - int32(uint32(ht)>>(uint(hs)%32))
								} else {
									b1 = 1 - (hq + hr)
								}
								hu = (bZ ^ hp + b1) & 65535
								hv = *(*int32)(unsafe.Add(a, uint32(b)+188))
								b2 = hu * hv
								if b2 != 0 {
									hw = 16
									hx = b2&65535 - int32(uint32(b2)>>(uint(hw)%32))
									K = hx - int32(uint32(hx)>>(uint(hw)%32))
								} else {
									K = 1 - (hu + hv)
								}
								hy = K + b1
								hz = (K ^ bX) & 65535
								hA = *(*int32)(unsafe.Add(a, uint32(b)+192))
								b3 = hz * hA
								if b3 != 0 {
									hB = 16
									hC = b3&65535 - int32(uint32(b3)>>(uint(hB)%32))
									hD = hC - int32(uint32(hC)>>(uint(hB)%32))
								} else {
									hD = 1 - (hz + hA)
								}
								ix = *(*int32)(unsafe.Add(a, uint32(b)+200))
								iy = *(*int32)(unsafe.Add(a, uint32(b)+196))
								hE = *(*int32)(unsafe.Add(a, uint32(b)+204))
								hF = (hy ^ bZ) & 65535
								b4 = hE * hF
								if b4 != 0 {
									hG = 16
									hH = b4&65535 - int32(uint32(b4)>>(uint(hG)%32))
									hI = hH - int32(uint32(hH)>>(uint(hG)%32))
								} else {
									hI = 1 - (hF + hE)
								}
								hJ = 65535
								hK = 16
								*(*int32)(unsafe.Add(a, uint32(C)+4)) = hI&hJ | (ix+(K^hk))<<(uint(hK)%32)
								*(*int32)(unsafe.Add(a, uint32(C))) = (iy+(hy^hp))&hJ | hD<<(uint(hK)%32)
								b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
								hL = 16
								hM = -16711936
								L = 8
								*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32((b5^base.I32_rotr(b5, hL))&hM)>>(uint(L)%32)) ^ base.I32_rotr(b5, L)
								b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32((b6^base.I32_rotr(b6, hL))&hM)>>(uint(L)%32)) ^ base.I32_rotr(b6, L)
							} else {
							}
							hN = A + d
							iz = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
							hO = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
							*(*uint8)(unsafe.Add(a, uint32(hN))) = uint8(hO)
							iA = hO ^ iz
							*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(iA)
							N = 1
							hP = (A + N) & 7
							hQ = e2 - N
							if hQ != 0 {
								A = hP
								a5 = a5 + N
								a6 = a6 + N
								e2 = hQ
								continue
							}
							break
							break
						}
						i = hP
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(cc))) = i
			m.G0 = c + 16
			O = ca - e
			if uint32(O) < uint32(e) {
				hR = O
			} else {
				hR = e
			}
			if O != 0 {
				P = j + e
				Q = k + e
				R = O
				S = hR
				j = P
				k = Q
				ca = R
				e = S
				continue
			}
			break
			break
		}
		iB = *(*int32)(unsafe.Add(a, uint32(f)+12))
		hS = iB
	} else {
		hS = b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = hS
	m.G0 = f + 16
	return 1
}
func Fn19881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, Q, y, E, c, d, e, o, p, f, g, h, q, r, R, S int32
	var T, F, G, U, B, V, W, z, X, Y, Z, s, i, j, t, u int32
	var v, k, l, H, I, w, x, C, D, J, aa, K, ab, ac, ad, ae int32
	var af, L, ag, N, ah, ai, aj, ak, A, al, am, an, O, ao, P, ap int32
	var aq, ar, as, n int32
	b = 0
	Q = m.G0
	y = Q - 16
	m.G0 = y
	if l0 == b {
		goto f
	}
	if l1 == 0 {
		w = b
		x = b
		C = b
		D = b
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		w = b
		x = b
		C = b
		D = b
		goto h
	}
	c = l1
	d = E
	e = b
	o = b
	p = b
	f = b
	g = b
	h = b
	q = b
	r = b
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch R - 100 {
	case 0:
		goto k
	default:
		s = e
		i = o
		j = p
		t = f
		u = g
		v = h
		k = q
		l = r
	case 12:
		goto l
	case 15:
		goto m
	}
c:
	H = c + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		c = H
		d = I
		e = s
		o = i
		p = j
		f = t
		g = u
		h = v
		q = k
		r = l
		goto j
	}
	w = i
	x = j
	C = k
	D = l
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = aa
o:
	ab = Fn17141(m, l0+20, C, D, K)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		n = b
		goto b
	}
	if w == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15910(m, ad, ae, 8985639, 122)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	L = l0 + 4
	ag = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ag == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ai == 0 {
		goto g
	}
	aj = Fn15993(m, w, L, 0, l0+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		n = b
		goto b
	}
g:
	A = 1
	if x == 0 {
		n = A
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, al, am, 8985639, 122)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	O = l0 + 12
	ao = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ao == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aq == 0 {
		n = A
		goto b
	}
	ar = Fn15993(m, x, O, 0, l0+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		n = A
		goto b
	}
f:
	n = 0
b:
	m.G0 = y + 16
	return n
d:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8968031, z, 8611998)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	Fn15028(m, 57, 252, 8909657, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
r:
	if h == 0 {
		s = e
		i = o
		j = c
		t = f
		u = g
		v = c
		k = q
		l = r
		goto c
	}
	z = 86
	goto d
e:
	s = e
	i = o
	j = p
	t = f
	u = g
	v = h
	k = q
	l = r
	goto c
m:
	W = Fn28015(m, 8473307, d+1)
	a = m.M
	if W == 0 {
		goto r
	}
	goto e
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch T - 97 {
	case 0:
		goto s
	default:
		s = e
		i = o
		j = p
		t = f
		u = g
		v = h
		k = q
		l = r
		goto c
	case 17:
		goto t
	}
k:
	S = Fn28015(m, 8445725, d+1)
	a = m.M
	if S != 0 {
		goto e
	}
	if e == 0 {
		s = c
		i = o
		j = p
		t = f
		u = g
		v = h
		k = c
		l = r
		goto c
	}
	z = 48
	goto d
t:
	V = Fn28015(m, 8549722, d+2)
	a = m.M
	if V != 0 {
		goto e
	}
	if g == 0 {
		s = e
		i = o
		j = p
		t = f
		u = c
		v = h
		k = q
		l = c
		goto c
	}
	z = 74
	goto d
s:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if F != 115 {
		goto u
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if G != 115 {
		goto v
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = U
i:
	if B != 0 {
		goto e
	}
	if f == 0 {
		s = e
		i = c
		j = p
		t = c
		u = g
		v = h
		k = q
		l = r
		goto c
	}
	z = 63
	goto d
u:
	B = 115 - F
	goto i
v:
	B = 115 - G
	goto i
a:
	return 0
n:
	K = 0
	goto o
p:
	N = Fn15905(m, 1, 8985639, 127)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto g
	}
	n = b
	goto b
q:
	P = Fn15905(m, 1, 8985639, 127)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P == 0 {
		goto f
	}
	n = A
	goto b
}
func Fn20027(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn20271(m, l0)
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
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int64) int32)(m, u, 23767548, 1, l)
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
func Fn20337(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, c, g, i, s, G, H, t, j, I, d, u, J, K, L, N int32
	var v, O, k, P, l, Q, R, w, x, S, T, y, U, V, e, W int32
	var h, X, Y, Z, aa, n, z, ab, o, A, ac, ad, ae, af, ag, ah int32
	var ai, aj, B, ak, p, al, q, C, am, f, an, ao, ap, r, aq, D int32
	var E, ar, as, at, b int32
	F = m.G0
	c = F - 16
	m.G0 = c
	g = l0 + 70
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if i == 0 {
		goto c
	}
	if 3 <= uint32(i) {
		goto g
	}
	t = i
h:
	switch t&255 - 1 {
	case 0:
		b = 101
		goto a
	case 1:
		goto i
	default:
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = *(*int32)(unsafe.Add(a, _consts[96]))
	if u == 0 {
		goto d
	}
	J = m.T0[u].(func(*base.Module, int32) int32)(m, 412)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		goto d
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79673
	*(*int32)(unsafe.Add(a, uint32(c))) = 8646157
	v = 11
	Fn19918(m, v, 9006668, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = v
a:
	m.G0 = c + 16
	return b
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+64))
	B = aj + k<<1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	p = 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	q = *(*int32)(unsafe.Add(a, uint32(ah+ai&(ak<<(uint(p)%32)|al))))
	C = Fn20355(m, l0, int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(q, p))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if C != 0 {
		b = C
		goto a
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if an == 0 {
		goto m
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	at = as - 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(at)
	b = 0
	goto a
g:
	s = Fn20140(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if s != 0 {
		b = s
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = H
	goto h
b:
	return 0
i:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I < j {
		b = j
		goto a
	}
	goto c
n:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P != 0 {
		goto o
	}
	goto k
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if N != 0 {
		goto n
	}
	goto j
o:
	if k == 0 {
		goto e
	}
	z = k
p:
	ab = z - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(ab)
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if ac == o {
		b = o
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ad != 0 {
		b = o
		goto a
	}
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	ag = af & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ag)
	goto f
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if l == 0 {
		goto q
	}
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(R)
	w = 1
	x = l - w
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(x)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	T = S & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(T)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_extend8_s(l)<<(uint(w)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(y)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	V = *(*int32)(unsafe.Add(a, uint32(l0+120+base.I32_extend8_s(x)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = V
	e = *(*int32)(unsafe.Add(a, uint32(U)+72))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if W&32 != 0 {
		goto r
	}
	Fn19977(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	n = aa
s:
	if n&65535 == 0 {
		goto e
	}
	z = n
	goto p
q:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	b = 101
	goto a
r:
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	X = *(*int32)(unsafe.Add(a, uint32(h)+144))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = Y - 1
	n = y
	goto s
m:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	r = *(*int32)(unsafe.Add(a, uint32(ao+ap)+8))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(aq)
	D = 8
	E = Fn20355(m, l0, int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(r, D))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if E == 0 {
		goto l
	}
	b = E
	goto a
}
func Fn20394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, e, U, c, V, W, y, z, o, g, A, X, B, Y int32
	var C, D, p, E, F, Z, q, h, r, G, H, I, J, K, L, N int32
	var s, t, u, aa, d, ab, i, O, P, ac, Q, ad, v, f, j, R int32
	var ae, w, S, af, k, ag, l, ah, ai, aj, n int32
	x = l2
	T = m.G0
	b = T - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	c = e + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	y = V<<8 | W
	z = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	o = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if uint32(y) <= uint32(o) {
		goto e
	}
	g = 0
f:
	A = e + g
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(X)+224))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	C = o - g
	if C != 0 {
		goto g
	}
h:
	D = l0 + 40
	p = D
	E = -1
i:
	F = E + 1
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z <= l1 {
		p = p + 4
		E = F
		goto i
	}
	q = o + e
	h = l1
	r = F
	G = q
	H = Y
j:
	I = 2
	J = r << (uint(I) % 32)
	K = *(*int32)(unsafe.Add(a, uint32(J+(l0+16))))
	L = h
	N = G
	s = H
	t = h << (uint(I) % 32)
	u = h << 1
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aa+t)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(ab+u))))
	O = d + i
	if uint32(d) < uint32(A) {
		goto c
	}
	if uint32(q) <= uint32(d) {
		goto c
	}
	if uint32(O) <= uint32(q) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 80904
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	P = 11
	Fn19918(m, P, 9006668, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	n = P
a:
	m.G0 = b + 48
	return n
e:
	g = y
	goto f
g:
	base.MemoryCopy(m, g+B, A, C)
	goto h
m:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+12)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(l3)+24)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(l)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(j)
	aj = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ai)
	n = l
	goto a
n:
	h = k
	r = r + 1
	G = f
	H = w
	goto j
b:
	f = N - i
	j = f - e
	R = 8
	ae = j<<(uint(R)%32) | int32(uint32(j&65280)>>(uint(R)%32))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ae)
	w = s + 2
	if uint32(f) < uint32(w) {
		goto o
	}
	if i != 0 {
		goto p
	}
q:
	k = L + 1
	if l1+x <= k {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D+J)))
	if k < ag {
		L = k
		N = f
		s = w
		t = t + 4
		u = u + 2
		goto k
	}
	goto n
l:
	v = B + (d - e)
	goto b
c:
	if uint32(K) <= uint32(d) {
		v = d
		goto b
	}
	if uint32(O) <= uint32(K) {
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 80909
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8646157
	Q = 11
	Fn19918(m, Q, 9006668, b+32)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		n = Q
		goto a
	}
d:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80915
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	S = 11
	Fn19918(m, S, 9006668, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	n = S
	goto a
p:
	base.MemoryCopy(m, f, v, i)
	goto q
}
func Fn20406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&7<<1)+uint32(_consts[97]))))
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
	bz = Fn20144(m, 9227662, e, 23764528, 91)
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
	bA = Fn20144(m, 9227687, e, 23764528, 91)
	a = m.M
	if bA == 0 {
		goto y
	}
	bS = Fn20144(m, 9227583, e, 23764528, 91)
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
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(af)&7<<1)+uint32(_consts[97]))))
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
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[98]))))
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
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[98]))))
	if bE&8 == ax {
		f = ax
		g = av
		goto b
	}
	ay = 1
	az = (int32(uint32(base.I32_extend8_s(t<<(uint(ay)%32)))>>7)&9 + t) & 15
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[98]))))
	if bF&8 == 0 {
		f = az
		g = ay
		goto b
	}
	aA = 4
	aB = (int32(uint32(base.I32_extend8_s(F<<1))>>7)&9+F)&15 | az<<(uint(aA)%32)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+aA))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[98]))))
	if bG&8 == 0 {
		goto P
	}
	aC = (int32(uint32(base.I32_extend8_s(G<<1))>>7)&9+G)&15 | aB<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[98]))))
	if bH&8 == 0 {
		f = aC
		g = 3
		goto b
	}
	aD = 4
	aE = (int32(uint32(base.I32_extend8_s(H<<1))>>7)&9+H)&15 | aC<<(uint(aD)%32)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[98]))))
	if bI&8 == 0 {
		f = aE
		g = aD
		goto b
	}
	aF = 7
	aG = (int32(uint32(base.I32_extend8_s(I<<1))>>(uint(aF)%32))&9+I)&15 | aE<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+aF))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[98]))))
	if bJ&8 == 0 {
		goto Q
	}
	aH = (int32(uint32(base.I32_extend8_s(J<<1))>>7)&9+J)&15 | aG<<4
	bb = 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+bb))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[98]))))
	if bK&bb == 0 {
		f = aH
		g = 6
		goto b
	}
	aI = 7
	aJ = 9
	aK = (int32(uint32(base.I32_extend8_s(K<<1))>>(uint(aI)%32))&aJ+K)&15 | aH<<4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+aJ))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[98]))))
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
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[98]))))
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
func Fn20592(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = Fn20718(m, 0, T, l1, -1)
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
	e = Fn20565(m, s, l1, F, F)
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
	ac = Fn20509(m, ab, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = ac
	goto h
p:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = Fn20575(m, af, c, e)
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
	Fn19924(m, aj, l1)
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
func Fn20663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	O = Fn20127(m, b, 51, l, t, 0)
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
	T = Fn20116(m, b, 140, y, n, z, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	goto p
r:
	aa = Fn20127(m, b, 130, l2, G, l4)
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
func Fn20712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	q = Fn20710(m, l0, l, l5)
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
	B = Fn20710(m, l0, Z, l4)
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
	S = Fn20710(m, l0, w, l4)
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
	W = Fn20127(m, b, 51, q, A, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	r = W
	goto m
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = Fn20710(m, l0, al, l5)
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
	ai = Fn20127(m, b, 51, i, G, G)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	c = ai
	goto a
}
func Fn21074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, s, t, L, u, v, N, b, w, O, x, y, z, P, Q, R int32
	var A, S, T, U, V, j, W, k, X, Y, B, Z, aa, ab, c, ac int32
	var C, D, p, l, ad, E, n, F, o, G, ae, af, ag, ah, ai, g int32
	var q, aj, ak, H, I, al, am, an, h, ao, r, J, ap, K, aq, ar int32
	var as, at, au, av, d, e, f int32
	i = l2 + 1
	s = 23768744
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
	U = Fn21057(m, l0, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto e
	}
	j = Fn20050(m, b)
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
	Fn19992(m, u, v)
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
	Q = Fn19983(m, x, y)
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
	ar = Fn19994(m, l1, aq+i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = Fn20088(m, l1, at+i)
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
	aa = Fn20054(m, b, 1)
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
	ag = Fn19937(m, b, 1)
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
	am = Fn20054(m, b, 1)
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
func Fn21155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, c, k, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, s, am int32
	var t, an, b, ao, u, ap, v, aq, ar, w, g, x, as, at, au, y int32
	var av, z, aw, A, B, C, D, ax, ay, E, az, aA, F, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, l, aM, d, e, n, G, H, I int32
	var o, J, h, K, i, L, p, N, O, q, j, P, Q, R, S, T int32
	var U, aN, V, f, W, aO, aP int32
	var aQ, X, Y, aR, Z, r, aS int64
	_, _, _, _ = af, ah, aF, aH
	aa = m.G0
	c = aa - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if al != 0 {
		goto d
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if s <= am {
		goto e
	}
	t = s - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	X = base.I64_extend_i32_s(t) + aQ<<37
	b = Fn21160(m, l0, X)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if b != 0 {
		goto k
	}
l:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aL == 0 {
		goto j
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if W == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = aO + 1
	Fn21161(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
d:
	m.G0 = c + 32
	return
h:
	ab = *(*int32)(unsafe.Add(a, _consts[99]))
	if ab != 0 {
		goto m
	}
n:
	aj = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[aj].(func(*base.Module, int32))(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto i
m:
	ac = *(*int32)(unsafe.Add(a, _consts[101]))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		af = 25704416
		ag = *(*int32)(unsafe.Add(a, _consts[102]))
		*(*int32)(unsafe.Add(a, _consts[102])) = ag - ad
		ah = 25704452
		ai = *(*int32)(unsafe.Add(a, _consts[103]))
		*(*int32)(unsafe.Add(a, _consts[103])) = ai - 1
		goto n
	}
b:
	return
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	d = aM + base.I32_wrap_i64(r)
	e = l1 + 88
	n = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= n {
		goto o
	}
	G = 255
	H = n & G
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	o = I & G
	if 0 <= I {
		goto p
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	h = (J&127 | H<<14) & 2080895
	if 0 <= J {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	i = (o<<14 | K&127) & 2080895
	if 0 <= K {
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	p = L | h<<14
	N = base.I32_extend8_s(L)
	if 0 <= N {
		goto s
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	q = O&255 | i<<14
	j = i | h<<7
	if 0 <= O {
		goto t
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	Q = P&255 | p<<14
	if 0 <= P {
		goto u
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	T = S&255 | q<<14
	U = Q & 2080895
	if 0 <= S {
		goto v
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	V = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(T<<8&532709120|(aN|U<<(uint(V)%32))) | base.I64_extend_i32_u(int32(uint32(N)>>3)&V|j<<4)<<32
	f = 9
a:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = aS + base.I64_extend_i32_u(f)
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	Z = base.I64_extend_i32_u(C) & 65535
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = Z
	l = b
	r = Z
	goto c
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u <= 3 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	w = aq<<8 | ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = w
y:
	if base.B2i32(g <= u)&base.B2i32(4 <= g) == 0 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if y == av {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	B = 8
	C = A<<(uint(B)%32) | int32(uint32(A)>>(uint(B)%32))
	D = C & 65535
	if D == 0 {
		goto f
	}
	if uint32(D) < uint32(g) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn21098(m, E, 9282409, c+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, _consts[99]))
	if aB == 0 {
		goto g
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[101]))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = 25704416
	aG = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = aG - aD
	aH = 25704452
	aI = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = aI - 1
g:
	aJ = *(*int32)(unsafe.Add(a, _consts[100]))
	m.T0[aJ].(func(*base.Module, int32))(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto l
x:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = ap
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Fn21098(m, x, 9282223, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[99]))
	if au != 0 {
		goto C
	}
	goto g
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if g <= z {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	Y = base.I64_extend_i32_s(z)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = Y
	l = b
	r = Y
	goto c
B:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	l = F
	r = aR
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(n) & 255
	f = 1
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(H<<7&16256 | o)
	f = 2
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(h | o<<7&16256)
	f = 3
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(i | h<<7)
	f = 4
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(p|i<<7) | base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
	f = 5
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(q|p<<7&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	f = 6
	goto a
u:
	R = 7
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Q&-266354561|q<<(uint(R)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
	f = R
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(T&-266354561|U<<7) | base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
	f = 8
	goto a
}
func Fn21222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	X = Fn21223(m, V, t, W)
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
	aJ = Fn19973(m, R, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		t = aJ
		goto e
	}
a:
	return 0
t:
	z = Fn21073(m, l0, 0)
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
	B = Fn21074(m, b, ak, e, c+12, c+8)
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
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, at, E, 8, o, C, au, av, 14209)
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
	D = Fn21089(m, b)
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
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ap, E, 8, o, C, 14209)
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
func Fn21865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, _consts[104]))
	if Z <= 0 {
		g = d
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	Fn21522(m, l0, 8431774, h)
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
	ac = *(*int32)(unsafe.Add(a, _consts[105]))
	k = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if k == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[104]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[106]))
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
	al = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[al].(func(*base.Module, int32))(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto u
v:
	an = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[an].(func(*base.Module, int32))(m, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn21916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, b, c, P, Q, f, l, R, S, t, u, T, U, n, o, V int32
	var W, v, X, Y, Z, p, g, aa, h, j, w, x, y, z, A, ab int32
	var B, ac, C, ad, ae, i, q, k, D, af, ag, E, ah, ai, F, r int32
	var aj, ak, G, al, am, an, H, I, s, ao, ap, J, K, e, aq, L int32
	var ar, as, at, au, av, aw, N, d int32
	O = m.G0
	b = O - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if P&2 != 0 {
		goto g
	}
	f = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	t = base.B2i32(uint32(S) <= uint32(R))
i:
	if t == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if u&1 != 0 {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == n {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, o, l2, l3, b+28, b+23)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if v != 0 {
		d = v
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	p = Y | Z&-2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == 0 {
		s = p
		goto d
	}
	aa = Fn28008(m, l2, 10, g)
	a = m.M
	if aa == 0 {
		goto l
	}
	h = 0
	j = 0
	w = g
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	if base.B2i32(x&4 == y)&base.B2i32(z == 10) == y {
		goto n
	}
	B = Fn21344(m, f, l2+j, h-j, b+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if B != 0 {
		d = B
		goto a
	}
	C = Fn21344(m, f, 9352412, 2, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if C != 0 {
		d = C
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = h + 1
	q = ae
o:
	k = h + 1
	if uint32(k) < uint32(q) {
		h = k
		j = i
		w = q
		goto m
	}
	if uint32(k) <= uint32(i) {
		goto c
	}
	D = Fn21344(m, f, l2+i, k-i, b+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if D != 0 {
		d = D
		goto a
	}
c:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(ag)
	E = Fn21346(m, f, l2, l3, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if E != 0 {
		e = E
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ai&1 == 0 {
		goto p
	}
	F = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == F {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	G = base.B2i32(uint32(ak) <= uint32(aj))
r:
	if G == 0 {
		e = F
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	am = al | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(am)
	K = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(K)
p:
	e = 0
e:
	if l0 == 0 {
		d = e
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aq&8 == 0 {
		d = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if L != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, _consts[107]))
	if at <= 0 {
		d = e
		goto a
	}
u:
	au = *(*int32)(unsafe.Add(a, uint32(l4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn21523(m, l0, 8951739, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	d = e
a:
	m.G0 = b + 32
	return d
f:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	d = N
	goto a
g:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(Q)
	goto f
d:
	if s&1 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	J = 1
	K = int32(uint32(ap)>>(uint(J)%32)) & J
	goto s
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2+g-1))))
	if an == 13 {
		goto x
	}
	H = 0
y:
	I = p&-5 | H
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(I)
	s = I
	goto d
h:
	t = 1
	goto i
j:
	T = u | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(T)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(U)
	goto f
k:
	d = 26
	goto a
b:
	return 0
n:
	if z == 13 {
		goto z
	}
	A = 0
A:
	ab = x&251 | A
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ab)
	i = j
	q = w
	goto o
z:
	A = 4
	goto A
q:
	G = 1
	goto r
x:
	H = 4
	goto y
v:
	ao = s | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ao)
	goto w
t:
	ar = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ar <= 0 {
		d = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[107]))
	if 0 < as {
		goto u
	}
	d = e
	goto a
}
func Fn22018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn28030(m, l1, 9216729)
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
	aj = Fn22169(m, l0, b, 1)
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
	P = Fn22169(m, l0, l1, l)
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
	T = Fn22169(m, l0, 9227550, 1)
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
	R = Fn22169(m, l0, 9209894, 3)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(V)
	W = int32(*(*uint16)(unsafe.Add(a, _consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(W)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>4))+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Y)
	Z = Fn22169(m, l0, c+12, 3)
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, _consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o&255)+uint32(_consts[111]))))
	D = 15
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[111]))))
	E = 4
	F = ad&D | ae<<(uint(E)%32)&240
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F&D)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(E)%32)))+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ag)
	ah = Fn22169(m, l0, c+8, 3)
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
func Fn22109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn21514(m, l0, 8600008, 0)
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
	O = Fn13531(m, i)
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
	j = Fn16901(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn16946(m, c, b+172, b+168, b+164, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto p
	}
	Fn21514(m, l0, 8894825, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 91
c:
	Fn17095(m, c)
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
	J = Fn28015(m, o, 9080093)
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
	D = Fn16136(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if D != 0 {
		goto r
	}
	E = 9237190
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	au = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	Fn21514(m, l0, 8764409, b)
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
	B = 23440444
v:
	ak = Fn17028(m, c, B, b+32, b+168)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto w
	}
	C = Fn22169(m, l2, 23810400, 21)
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
	ap = Fn22169(m, l2, b+32, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = ap
	goto c
f:
	ah = Fn16136(m, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = Fn15572(m, ah)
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
	T = Fn16136(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn15679(m, j, T)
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
	l = Fn15682(m, j, t, u)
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
	y = 9006644
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	Fn21517(m, l0, 8839409, b+16)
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
	Fn21517(m, l0, 8764473, 0)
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
	y = 9006631
	goto A
B:
	af = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if af <= 0 {
		d = f
		goto c
	}
	goto C
w:
	Fn21514(m, l0, 8764368, 0)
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
func Fn22316(m *base.Module, l0 int32, l1 int32) {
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
func Fn22663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22739(m *base.Module, l0 int32) {
	a := m.M
	var f, b, l, n, o, p, q, r, s, t, u, v, w, x, d, y int32
	var z, A, B, C, D, E, F, G, g, H, I, J, K, L, h, N int32
	var O, P, Q, R, S, T, U, i, c, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, j int32
	var ar, e, as, at, au, av, k, aw, ax, ay, az, aA, aB, aC, aD int32
	f = 0
	for {
		b = l0 + f
		l = b + 16
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		o = b + 12
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = n + p
		r = b + 28
		s = *(*int32)(unsafe.Add(a, uint32(r)))
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		u = s + t
		v = q + u
		w = b + 20
		x = *(*int32)(unsafe.Add(a, uint32(w)))
		d = 8
		y = b + d
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		A = x + z
		B = b + 24
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		D = b + 4
		E = *(*int32)(unsafe.Add(a, uint32(D)))
		F = C + E
		G = A + F
		*(*int32)(unsafe.Add(a, uint32(l))) = v - G
		*(*int32)(unsafe.Add(a, uint32(b))) = v + G
		g = u - q
		H = 181
		I = (g + (F - A)) * H >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(B))) = g - I
		*(*int32)(unsafe.Add(a, uint32(y))) = g + I
		J = z - x
		K = p - n + J
		L = E - C
		h = t - s
		N = L + h
		O = (K - N) * 98 >> (uint(d) % 32)
		P = O + K*139>>(uint(d)%32)
		Q = (J + L) * H >> (uint(d) % 32)
		R = h - Q
		*(*int32)(unsafe.Add(a, uint32(w))) = P + R
		*(*int32)(unsafe.Add(a, uint32(o))) = R - P
		S = h + Q
		T = O + N*334>>(uint(d)%32)
		*(*int32)(unsafe.Add(a, uint32(r))) = S - T
		*(*int32)(unsafe.Add(a, uint32(D))) = S + T
		U = f + 32
		if U != 256 {
			f = U
			continue
		}
		break
		break
	}
	i = 0
	for {
		c = l0 + i
		V = c + 128
		W = *(*int32)(unsafe.Add(a, uint32(V)))
		X = c + 96
		Y = *(*int32)(unsafe.Add(a, uint32(X)))
		Z = W + Y
		aa = c + 224
		ab = *(*int32)(unsafe.Add(a, uint32(aa)))
		ac = *(*int32)(unsafe.Add(a, uint32(c)))
		ad = ab + ac
		ae = Z + ad
		af = c + 160
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		ah = c - -64
		ai = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = ag + ai
		ak = c + 192
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = 32
		an = c + am
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		ap = al + ao
		aq = aj + ap
		*(*int32)(unsafe.Add(a, uint32(V))) = ae - aq
		*(*int32)(unsafe.Add(a, uint32(c))) = ae + aq
		j = ad - Z
		ar = 181
		e = 8
		as = (j + (ap - aj)) * ar >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(ak))) = j - as
		*(*int32)(unsafe.Add(a, uint32(ah))) = j + as
		at = ai - ag
		au = Y - W + at
		av = ao - al
		k = ac - ab
		aw = av + k
		ax = (au - aw) * 98 >> (uint(e) % 32)
		ay = ax + au*139>>(uint(e)%32)
		az = (at + av) * ar >> (uint(e) % 32)
		aA = k - az
		*(*int32)(unsafe.Add(a, uint32(af))) = ay + aA
		*(*int32)(unsafe.Add(a, uint32(X))) = aA - ay
		aB = k + az
		aC = ax + aw*334>>(uint(e)%32)
		*(*int32)(unsafe.Add(a, uint32(aa))) = aB - aC
		*(*int32)(unsafe.Add(a, uint32(an))) = aB + aC
		aD = i + 4
		if aD != am {
			i = aD
			continue
		}
		break
		break
	}
	return
}
func Fn23426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, I, b, J, K, L, N, O, P, Q, R, S, T, U, c, V int32
	var l, f, g, W, X, Y, Z, aa, n, ab, ac, h, o, ad, ae, p int32
	var af, q, r, s, ag, t, j, ah, ai, u, aj, d, e, ak, al, am int32
	var v, an, ao, ap, w, aq, x, y, z, A, B, C, D, E, k, F int32
	var ar, as int32
	var at, au, av, aw, ax, G, H int64
	i = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < J {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+236))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if P == 0 {
		goto e
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < U {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, _consts[113]))
	c = l1 - N
	if base.I64_extend_i32_s(c) < au {
		goto g
	}
	l = 1
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_div(base.F64_add(base.F64_convert_i32_s(c), float64(-460322.55)), float64(354.3672)), float64(1300)), float64(-1))))
h:
	if l <= 0 {
		d = f
		e = i
		goto d
	}
	g = f + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+228))
	av = m.T0[X].(func(*base.Module, int32, int32, int32) int64)(m, l0, g, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+240))
	n = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		goto b
	}
	h = c - base.I32_wrap_i64(av) + 1
	if h == n {
		goto i
	}
	if n <= h {
		l = h
		f = g
		goto h
	}
	o = f + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+164))
	p = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, 0, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h <= p {
		d = o
		e = i
		goto d
	}
	q = h
	r = i
	s = p
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ag {
		goto b
	}
	t = q - s
	j = r + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+164))
	u = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, j, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if u < t {
		q = t
		r = j
		s = u
		goto j
	}
	d = o
	e = j
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+232))
	aw = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, d, e, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = base.I32_wrap_i64(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+232))
	ax = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, d, 0, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = base.I32_wrap_i64(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aq {
		goto b
	}
	G = base.I64_extend_i32_s(int32(-1)) * base.I64_extend_i32_s(v)
	*(*uint32)(unsafe.Add(a, uint32(b+12))) = uint32(G)
	if uint64(G-2147483648) < 18446744069414584320 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = x + c
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	if base.B2i32(c < 0)^base.B2i32(y < x) != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = z + 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = A
	if 0^base.B2i32(A < z) != 0 {
		goto c
	}
	H = base.I64_extend_i32_s(int32(-1)) * base.I64_extend_i32_s(w)
	*(*uint32)(unsafe.Add(a, uint32(b+8))) = uint32(H)
	if uint64(H-2147483648) < 18446744069414584320 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = B + c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = C
	if base.B2i32(c < 0)^base.B2i32(C < B) != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = E
	if 0^base.B2i32(E < D) == 0 {
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
b:
	m.G0 = b + 16
	return
a:
	return
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+228))
	at = m.T0[R].(func(*base.Module, int32, int32, int32) int64)(m, l0, 1300, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(T)
	*(*int64)(unsafe.Add(a, _consts[113])) = at
	goto f
g:
	Fn23415(m, l0, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	d = f + 1
	e = 11
	goto d
k:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	F = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(F)
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = as
	goto b
}
func Fn24035(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23918680
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 24309316
	ah = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn26754(m, b+200, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if w&1 != 0 {
		goto b
	}
	e = 23918716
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
	Fn26697(m, b+264, b+200, b+56)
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
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23918720
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 24309316
	aj = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	Fn26754(m, b+136, b+40)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	Fn26694(m, b+328, b+264, b+136)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23918730
	ak = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	Fn26697(m, b+392, b+328, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23918720
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 24309316
	al = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	Fn26754(m, b+72, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	Fn26694(m, b+456, b+392, b+72)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 23918734
	am = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn26697(m, l0, b+456, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26714(m, b+456)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26714(m, b+72)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26714(m, b+392)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26714(m, b+328)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26714(m, b+136)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26714(m, b+264)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26714(m, b+200)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		m.G0 = b + 528
		return
	}
a:
	return
b:
	e = 23918694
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	i = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if i == 0 {
		goto k
	}
	f = Fn26959(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	j = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if j == 0 {
		goto o
	}
	g = Fn26959(m, j)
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
func Fn24172(m *base.Module, l0 int32, l1 float64) int32 {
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
func Fn25458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	ay = Fn26968(m, F+n<<1, I)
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
	Fn26436(m, p, 15835, 15836, 0, l3)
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
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 15819
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aK {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = 15819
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
	t = Fn26707(m, b+4, l0)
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
	aQ = Fn25694(m, d)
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
	Fn26453(m, aS)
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
	aU = Fn26711(m, t, f, S, u, u, u)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn25458(m, aU, l1, b+72, l3, l4+1)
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
	e = Fn25472(m, 64)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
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
	a4 = Fn26753(m, e, w, ae, ag)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = Fn25472(m, 64)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if x != 0 {
		goto S
	}
T:
	Fn26445(m, a6, x, e, l3)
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
	bd = Fn26714(m, t)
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
	Fn26438(m, as)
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
	J = Fn25472(m, 64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if J == 0 {
		goto ab
	}
	aA = Fn26707(m, J, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = Fn25472(m, 64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if o != 0 {
		goto ac
	}
ad:
	Fn26445(m, aC, o, aA, l3)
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
	aE = Fn26707(m, o, l0)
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
	bg = Fn26714(m, t)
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
	a8 = Fn26707(m, x, e)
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
func Fn25753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, N, x, y, O, i, at, au, av, P, Q, R, S, z, T, U int32
	var V, j, A, B, C, D, E, k, W, f, X, d, l, Y, Z, aw int32
	var ax, g, aa, F, r, ab, e, ay, az, s, aA, ac, aB, ad, ae, G int32
	var af, ag, aC, H, ah, ai, aD, aj, aE, ak, aF, al, am, an, p, h int32
	var q, n, b, o, c, aG, aH, ao, ap, aq, I, aI, aJ, ar, t, as int32
	var u, aK, aL, v, J, K, w int32
	_ = at
	L = 0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if l2 != 0 {
		goto i
	}
	x = L
j:
	y = x + 2
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1+x))))
	if O == 0 {
		goto k
	}
	if uint32(O) < uint32(N) {
		x = y
		goto j
	}
k:
	i = l1 + y - 2
	if l3 == 0 {
		goto d
	}
	if y == 2 {
		goto d
	}
	at = Fn25743(m, l3, l1, i, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
d:
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < av {
		goto l
	}
	P = 0
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if Q == P {
		U = i
		goto m
	}
	R = i
	S = Q
n:
	if S == 0 {
		goto o
	}
	z = R + 2
	T = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if T != P {
		R = z
		S = T
		goto n
	}
	U = z
m:
	V = U
p:
	j = V
	A = i
q:
	B = A
	C = 0
	D = A
	E = L
e:
	k = B
	W = C
r:
	if j == k {
		w = k
		goto c
	}
	f = k
	X = W
s:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(d) < uint32(N) {
		F = X
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw+int32(uint32(d)>>5)&2046))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(Y+d&63<<(uint(Z)%32)+ax<<(uint(Z)%32)))))
	if g&65023 == 64512 {
		F = g
		goto f
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(aa) <= uint32(g) {
		goto t
	}
	F = g
f:
	h = f + 2
	q = d
	n = F
a:
	if h != j {
		f = h
		X = n
		goto s
	}
	b = h
	o = q
	c = n
g:
	if b != k {
		goto u
	}
	if uint32(o) < 65536 {
		goto v
	}
	ao = 4
w:
	ap = b + ao
	if l3 != 0 {
		I = ap
		goto h
	}
	t = ap
	as = E
	u = D
x:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(aK) <= uint32(c) {
		goto y
	}
z:
	if 64511 < uint32(c) {
		goto A
	}
	v = 0
B:
	J = v & 255
	if uint32(J) < 2 {
		goto C
	}
	K = u
D:
	if J == 0 {
		B = t
		C = c
		D = K
		E = v
		goto e
	}
	if uint32(as&255) <= uint32(J) {
		B = t
		C = c
		D = K
		E = v
		goto e
	}
	w = u
c:
	return w
i:
	j = l2
	A = l1
	goto q
b:
	return 0
l:
	return i
o:
	V = 0
	goto p
E:
	if uint32(o) < 65536 {
		goto F
	}
	ar = 4
G:
	t = b + ar
	as = 0
	u = b
	goto x
t:
	if d&64512 != 55296 {
		b = f
		o = d
		c = g
		goto g
	}
	r = f + 2
	if r == j {
		h = r
		q = d
		n = g
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if ab&64512 != 56320 {
		h = r
		q = d
		n = g
		goto a
	}
	e = d<<10 + ab - 56613888
	ay = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ay <= e {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+22)))
	if aA != 0 {
		goto I
	}
	ac = 2040
J:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(s+e>>14<<1+ac))))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(s+int32(uint32(e)>>8)&62+aB<<1))))
	ae = ad & 65535
	G = int32(uint32(e) >> 4)
	af = G & 31
	if 0 <= ad {
		goto K
	}
	H = 1
	ah = 2
	ai = s + ae&32767<<(uint(H)%32) + G&24<<(uint(H)%32) + int32(uint32(af)>>(uint(ah)%32))&6
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aj = G & 7 << (uint(H) % 32)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aj)+2)))
	ak = aD<<(uint(aj+ah)%32)&196608 | aE
L:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	al = ak + e&15
	am = aF
M:
	an = f + 4
	p = int32(*(*uint16)(unsafe.Add(a, uint32(Y+al<<1))))
	if p&65023 == 64512 {
		h = an
		q = e
		n = p
		goto a
	}
	if uint32(am) <= uint32(p) {
		b = f
		o = e
		c = p
		goto g
	}
	h = an
	q = e
	n = p
	goto a
H:
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	al = az - 2
	am = aa
	goto M
I:
	ac = 128
	goto J
K:
	ag = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s+af<<(uint(ag)%32)+ae<<(uint(ag)%32)))))
	ak = aC
	goto L
h:
	aI = Fn25755(m, l0, o, c, l3, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		k = I
		W = c
		goto r
	}
	w = I
	goto c
N:
	if uint32(o) < 65536 {
		goto O
	}
	aq = 4
P:
	I = b + aq
	goto h
u:
	if l3 != 0 {
		goto Q
	}
	if j != b {
		goto E
	}
	return b
Q:
	aG = Fn25743(m, l3, k, b, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if j == b {
		goto R
	}
	if aG != 0 {
		goto N
	}
	return b
R:
	return b
v:
	ao = 2
	goto w
O:
	aq = 2
	goto P
F:
	ar = 2
	goto G
y:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(c) < uint32(aL) {
		w = u
		goto c
	}
	goto z
A:
	v = int32(uint32(c) >> 1)
	goto B
C:
	K = t
	goto D
}
func Fn26128(m *base.Module, l0 int32, l1 int32) {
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
	Fn27041(m, 24108424, 0, 17835, l0)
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
func Fn26189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, o, p, b, t, T, u, v, c, U, w, j, x, y, V, q int32
	var r, d, z, W, A, B, e, X, C, k, D, E, F, G, Y, h int32
	var H, f, Z, aa, I, l, J, K, L, N, O, i, P, g, ab, ac int32
	var Q, n, R, S, ad int32
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return ad
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	if 0 <= l1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = L
	P = 1 - l1
i:
	if i <= O {
		goto a
	}
	g = i - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	if g <= O {
		n = g
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(N+g<<1))))
	if ab&-1024 != 56320 {
		n = g
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(N+i<<1-4))))
	if ac&64512 != 55296 {
		n = g
		goto b
	}
	Q = i - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	n = Q
b:
	R = 1
	S = P - R
	if R < S {
		i = n
		P = S
		goto i
	}
	goto a
g:
	if 0 < l1 {
		goto j
	}
	if 0 <= l1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = Y
	H = 1 - l1
k:
	if h <= G {
		goto a
	}
	f = h - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	if f <= G {
		l = f
		goto c
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(F+f<<1))))
	if Z&-1024 != 56320 {
		l = f
		goto c
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(F+h<<1-4))))
	if aa&64512 != 55296 {
		l = f
		goto c
	}
	I = h - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	l = I
c:
	J = 1
	K = H - J
	if J < K {
		h = l
		H = K
		goto k
	}
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	if l1 <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = s
	t = l1 + 1
l:
	if b < p {
		goto m
	}
	if 0 <= p {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(o+b<<1))))
	if u == 0 {
		goto a
	}
	v = u
n:
	c = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if v&64512 != 55296 {
		j = c
		goto d
	}
	if c == p {
		j = c
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(o+c<<1))))
	if U&64512 != 56320 {
		j = c
		goto d
	}
	w = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	j = w
d:
	x = 1
	y = t - x
	if x < y {
		b = j
		t = y
		goto l
	}
	goto a
m:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(o+b<<1))))
	v = T
	goto n
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = V
	z = l1 + 1
o:
	if d < r {
		goto p
	}
	if 0 <= r {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(q+d<<1))))
	if A == 0 {
		goto a
	}
	B = A
q:
	e = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if B&64512 != 55296 {
		k = e
		goto e
	}
	if e == r {
		k = e
		goto e
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1))))
	if X&64512 != 56320 {
		k = e
		goto e
	}
	C = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	k = C
e:
	D = 1
	E = z - D
	if D < E {
		d = k
		z = E
		goto o
	}
	goto a
p:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(q+d<<1))))
	B = W
	goto q
}
func Fn26295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, k, n, o, g, D, X, E, F, Y, G, H, s, l, b, e int32
	var c, I, J, K, t, u, v, L, N, w, x, y, O, P, z, A int32
	var B, p, q, r, Q, R, S, d, f, h, Z, T, U, V, aa, ab int32
	var i, j, ac, W int32
	C = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = k + 37
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int8)(unsafe.Add(a, uint32(k)+36)))
	if E <= C {
		goto e
	}
	if uint32(o) <= uint32(D) {
		goto e
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(F)
	Y = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = F
	G = Y - 1
	H = 1
i:
	s = H
	l = G
	b = X
	e = E
	c = D
f:
	if s == 0 {
		goto j
	}
	if 3 < uint32(e) {
		d = l
		f = b
		h = e
		goto a
	}
	if uint32(g) <= uint32(b) {
		p = l
		q = b
		r = e
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(J)
	K = 1
	t = b + K
	u = J | l<<8
	v = e + K
	if v == 4 {
		goto k
	}
	if uint32(g) <= uint32(t) {
		goto l
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(L)
	N = 2
	w = b + N
	x = L | u<<8
	y = e + N
	if y == 4 {
		goto m
	}
	if uint32(g) <= uint32(w) {
		goto n
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(y+n))) = uint8(O)
	P = 3
	z = b + P
	A = O | x<<8
	B = e + P
	if B == 4 {
		goto o
	}
	if uint32(z) < uint32(g) {
		goto p
	}
	p = A
	q = z
	r = B
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(r)
	i = q
	j = c
b:
	if uint32(g) <= uint32(i) {
		goto d
	}
	if uint32(j) < uint32(o) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ac {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	return
e:
	G = C
	H = 0
	goto i
g:
	s = 0
	l = d
	b = f
	e = h
	c = W
	goto f
j:
	if uint32(g) <= uint32(b) {
		i = b
		j = c
		goto b
	}
	I = 0
	if uint32(o) <= uint32(c) {
		i = b
		j = c
		goto b
	}
	s = 1
	l = I
	e = I
	goto f
a:
	if 1114111 < uint32(d) {
		goto h
	}
	if d&2095104 == 55296 {
		goto h
	}
	if uint32(d) <= 65535 {
		goto q
	}
	Z = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	T = d&1023 | -9216
	U = c + 2
	if uint32(U) < uint32(o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(V)+116)) = uint16(T)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+65)) = uint8(aa)
	i = f
	j = U
	goto b
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(B+n))) = uint8(R)
	S = 4
	d = R | A<<8
	f = b + S
	h = S
	goto a
k:
	d = u
	f = t
	h = 4
	goto a
l:
	p = u
	q = t
	r = v
	goto c
m:
	d = x
	f = w
	h = 4
	goto a
n:
	p = x
	q = w
	r = y
	goto c
o:
	d = A
	f = z
	h = 4
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ab)+36)) = uint8(h)
	i = f
	j = c
	goto b
q:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	W = c + 2
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(T)
	W = c + 4
	goto g
}
func Fn26297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, t, b, k, aQ, u, v, ag, C, h, D, E, F, G, aR, H int32
	var I, w, J, K, L, N, O, aS, P, Q, R, x, S, T, U, V int32
	var W, l, y, e, ah, ai, X, aj, Y, aT, Z, ak, al, am, an, ao int32
	var ap, c, aq, d, aU, ar, aV, as, aW, at, aX, au, aY, av, aZ, aw int32
	var a0, ax, a1, z, ay, az, aa, a2, aA, aB, aC, g, ab, f, n, i int32
	var A, o, aD, aE, j, aF, aG, aH, a3, ac, aI, a4, a5, p, ad, aJ int32
	var a6, q, ae, aK, a7, r, af, aL, a8, aM, aN, a9, ba, bb, aO, aP int32
	var s, bc int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(t) {
		goto j
	}
k:
	return
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aQ == 1 {
		goto l
	}
	aa = k
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if aA == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = 0
	aB = 0
	aC = 1
o:
	g = a2
	ab = aC
	f = B
	n = aA
	i = aB
d:
	if ab == 0 {
		goto p
	}
	if uint32(t) <= uint32(f) {
		goto q
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aD&64512 != 56320 {
		aM = f
		aN = n
		goto e
	}
	aE = f
	j = n<<10 + aD - 56613888
	aF = f + 2
r:
	aG = int32(uint32(j) >> 8)
	aH = int32(uint32(j)>>16) & 31
	if uint32(g) < uint32(b) {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ac)+63)))
	a4 = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+63)) = uint8(a4)
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+aI+76))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	p = g
t:
	if uint32(b) <= uint32(p) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aH)
	q = p + 1
v:
	if uint32(b) <= uint32(q) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aG)
	r = q + 1
x:
	if uint32(b) <= uint32(r) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(j)
	aO = r + 1
z:
	g = aO
	ab = 0
	f = aE
	n = j
	i = aF
	goto d
l:
	u = 24292740
	v = 4
	ag = l0 + 16
	C = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto f
	}
	if uint32(h) < uint32(b) {
		goto A
	}
	T = u
	U = h
	V = v
	W = D
g:
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	l = T
	y = U
	e = V
b:
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	if 0 < e {
		goto B
	}
C:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+52)) = 0
	aa = az
	goto m
A:
	K = u
	L = v
	N = h
	O = D
D:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(O))) = -1
	P = 1
	Q = L - P
	R = O + 4
	x = N + P
	S = K + P
	if uint32(L) < 2 {
		T = S
		U = x
		V = Q
		W = R
		goto g
	}
	if uint32(x) < uint32(b) {
		K = S
		L = Q
		N = x
		O = R
		goto D
	}
	T = S
	U = x
	V = Q
	W = R
	goto g
f:
	if uint32(b) <= uint32(h) {
		goto E
	}
	E = u
	F = v
	G = h
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aR)
	H = 1
	I = F - H
	w = G + H
	J = E + H
	if uint32(F) < 2 {
		l = J
		y = w
		e = I
		goto b
	}
	if uint32(w) < uint32(b) {
		E = J
		F = I
		G = w
		goto F
	}
	l = J
	y = w
	e = I
	goto b
E:
	l = u
	y = h
	e = v
	goto b
B:
	if k == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+63)) = uint8(e)
	ah = k + 76
	ai = e & 7
	if ai == 0 {
		goto G
	}
	X = l
	aj = ai
	Y = ah
H:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aT)
	Z = 1
	ak = Y + Z
	al = X + Z
	am = aj - Z
	if am != 0 {
		X = al
		aj = am
		Y = ak
		goto H
	}
	an = al
	ao = ak
	ap = e & -8
I:
	if uint32(e) < 8 {
		goto h
	}
	c = an
	aq = ap + 8
	d = ao
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aU)
	ar = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	*(*uint8)(unsafe.Add(a, uint32(d+ar))) = uint8(aV)
	as = 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+as))))
	*(*uint8)(unsafe.Add(a, uint32(d+as))) = uint8(aW)
	at = 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+at))))
	*(*uint8)(unsafe.Add(a, uint32(d+at))) = uint8(aX)
	au = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+au))))
	*(*uint8)(unsafe.Add(a, uint32(d+au))) = uint8(aY)
	av = 5
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+av))))
	*(*uint8)(unsafe.Add(a, uint32(d+av))) = uint8(aZ)
	aw = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aw))))
	*(*uint8)(unsafe.Add(a, uint32(d+aw))) = uint8(a0)
	ax = 7
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	*(*uint8)(unsafe.Add(a, uint32(d+ax))) = uint8(a1)
	z = 8
	ay = aq - z
	if z < ay {
		c = c + z
		aq = ay
		d = d + z
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	an = l
	ao = ah
	ap = e
	goto I
n:
	aB = B
	aC = 0
	goto o
a:
	if uint32(t) <= uint32(s) {
		goto c
	}
	if uint32(g) < uint32(b) {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bc {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	s = aP
	goto a
i:
	goto K
q:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = n
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bb != 0 {
		aP = f
		goto i
	}
	s = f
	goto a
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+56)) = aN
	aP = aM
	goto i
p:
	if uint32(t) <= uint32(i) {
		goto L
	}
	if uint32(b) <= uint32(g) {
		goto M
	}
	A = i + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if o&63488 != 55296 {
		aE = A
		j = o
		aF = A
		goto r
	}
	if o&56320 != 55296 {
		aM = A
		aN = o
		goto e
	}
	ab = 1
	f = A
	n = o
	goto d
L:
	s = i
	goto a
M:
	s = i
	goto a
s:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a3)
	p = g + 1
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ad)+63)))
	a6 = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+63)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(ad+aJ+76))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	q = p
	goto v
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ae)+63)))
	a7 = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+63)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(ae+aK+76))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = q
	goto x
y:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(af)+63)))
	a8 = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+63)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(af+aL+76))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aO = r
	goto z
}
func Fn26302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, t, b, k, aQ, u, v, ag, C, h, D, E, F, G, aR, H int32
	var I, w, J, K, L, N, O, aS, P, Q, R, x, S, T, U, V int32
	var W, l, y, e, ah, ai, X, aj, Y, aT, Z, ak, al, am, an, ao int32
	var ap, c, aq, d, aU, ar, aV, as, aW, at, aX, au, aY, av, aZ, aw int32
	var a0, ax, a1, z, ay, az, aa, a2, aA, aB, aC, ab, g, f, n, i int32
	var A, o, aD, aE, j, aF, aG, aH, ac, aI, a3, p, ad, aJ, a4, q int32
	var ae, aK, a5, r, af, aL, a6, a7, a8, aM, aN, a9, ba, bb, aO, aP int32
	var s, bc int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(t) {
		goto j
	}
k:
	return
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aQ == 1 {
		goto l
	}
	aa = k
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if aA == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = 0
	aB = 0
	aC = 1
o:
	ab = aC
	g = a2
	f = B
	n = aA
	i = aB
d:
	if ab == 0 {
		goto p
	}
	if uint32(t) <= uint32(f) {
		goto q
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aD&64512 != 56320 {
		aM = f
		aN = n
		goto e
	}
	aE = f
	j = n<<10 + aD - 56613888
	aF = f + 2
r:
	aG = int32(uint32(j) >> 8)
	aH = int32(uint32(j)>>16) & 31
	if uint32(g) < uint32(b) {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ac)+63)))
	a3 = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+63)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(ac+aI+76))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	p = g
t:
	if uint32(b) <= uint32(p) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aG)
	q = p + 1
v:
	if uint32(b) <= uint32(q) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aH)
	r = q + 1
x:
	if uint32(b) <= uint32(r) {
		goto y
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a8)
	aO = r + 1
z:
	ab = 0
	g = aO
	f = aE
	n = j
	i = aF
	goto d
l:
	u = 24292748
	v = 4
	ag = l0 + 16
	C = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto f
	}
	if uint32(h) < uint32(b) {
		goto A
	}
	T = u
	U = h
	V = v
	W = D
g:
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	l = T
	y = U
	e = V
b:
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	if 0 < e {
		goto B
	}
C:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+52)) = 0
	aa = az
	goto m
A:
	K = u
	L = v
	N = h
	O = D
D:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(O))) = -1
	P = 1
	Q = L - P
	R = O + 4
	x = N + P
	S = K + P
	if uint32(L) < 2 {
		T = S
		U = x
		V = Q
		W = R
		goto g
	}
	if uint32(x) < uint32(b) {
		K = S
		L = Q
		N = x
		O = R
		goto D
	}
	T = S
	U = x
	V = Q
	W = R
	goto g
f:
	if uint32(b) <= uint32(h) {
		goto E
	}
	E = u
	F = v
	G = h
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aR)
	H = 1
	I = F - H
	w = G + H
	J = E + H
	if uint32(F) < 2 {
		l = J
		y = w
		e = I
		goto b
	}
	if uint32(w) < uint32(b) {
		E = J
		F = I
		G = w
		goto F
	}
	l = J
	y = w
	e = I
	goto b
E:
	l = u
	y = h
	e = v
	goto b
B:
	if k == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+63)) = uint8(e)
	ah = k + 76
	ai = e & 7
	if ai == 0 {
		goto G
	}
	X = l
	aj = ai
	Y = ah
H:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aT)
	Z = 1
	ak = Y + Z
	al = X + Z
	am = aj - Z
	if am != 0 {
		X = al
		aj = am
		Y = ak
		goto H
	}
	an = al
	ao = ak
	ap = e & -8
I:
	if uint32(e) < 8 {
		goto h
	}
	c = an
	aq = ap + 8
	d = ao
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aU)
	ar = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	*(*uint8)(unsafe.Add(a, uint32(d+ar))) = uint8(aV)
	as = 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+as))))
	*(*uint8)(unsafe.Add(a, uint32(d+as))) = uint8(aW)
	at = 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+at))))
	*(*uint8)(unsafe.Add(a, uint32(d+at))) = uint8(aX)
	au = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+au))))
	*(*uint8)(unsafe.Add(a, uint32(d+au))) = uint8(aY)
	av = 5
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+av))))
	*(*uint8)(unsafe.Add(a, uint32(d+av))) = uint8(aZ)
	aw = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aw))))
	*(*uint8)(unsafe.Add(a, uint32(d+aw))) = uint8(a0)
	ax = 7
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	*(*uint8)(unsafe.Add(a, uint32(d+ax))) = uint8(a1)
	z = 8
	ay = aq - z
	if z < ay {
		c = c + z
		aq = ay
		d = d + z
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	an = l
	ao = ah
	ap = e
	goto I
n:
	aB = B
	aC = 0
	goto o
a:
	if uint32(t) <= uint32(s) {
		goto c
	}
	if uint32(g) < uint32(b) {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bc {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	s = aP
	goto a
i:
	goto K
q:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = n
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bb != 0 {
		aP = f
		goto i
	}
	s = f
	goto a
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+56)) = aN
	aP = aM
	goto i
p:
	if uint32(t) <= uint32(i) {
		goto L
	}
	if uint32(b) <= uint32(g) {
		goto M
	}
	A = i + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if o&63488 != 55296 {
		aE = A
		j = o
		aF = A
		goto r
	}
	if o&56320 != 55296 {
		aM = A
		aN = o
		goto e
	}
	ab = 1
	f = A
	n = o
	goto d
L:
	s = i
	goto a
M:
	s = i
	goto a
s:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	p = g + 1
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ad)+63)))
	a4 = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+63)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(ad+aJ+76))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	q = p
	goto v
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ae)+63)))
	a5 = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+63)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(ae+aK+76))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = q
	goto x
y:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(af)+63)))
	a6 = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+63)) = uint8(a6)
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(af+aL+76))) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aO = r
	goto z
}
func Fn26446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn26447(m, l0, l1, b)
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
	Fn26442(m, l1, l5)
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
func Fn26912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = Fn28022(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	aX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	p = 0
	Fn26501(m, b, b+104, b+48, p, p, p, l3)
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
	R = 9004046
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	av = Fn28022(m, R)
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
	Fn25474(m, aV)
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
	aq = Fn25585(m)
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
	W = 8634831
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	aA = Fn28022(m, W)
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
	ab = 8734339
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	aF = Fn28022(m, ab)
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
	ag = 8471131
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	aJ = Fn28022(m, ag)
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
	O = Fn25781(m, 4106, aO)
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
	Fn25474(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn27200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var P, j, l, k, d, n, z, o, A, B, C, D, g, E, F, p int32
	var q, G, r, s, h, Q, t, R, u, H, v, I, b, c, S, T int32
	var U, e, V, J, w, W, X, Y, Z, aa, x, ab, f, K, L, N int32
	var ac, y, ad, O, ae, i int32
	P = m.G0
	j = P - 16
	m.G0 = j
	l = 1
	if l4 != 0 {
		goto g
	}
	k = 2
h:
	if l5 == 0 {
		goto i
	}
	G = k + 2
	r = G + l2
	if uint32(r) < uint32(G) {
		goto a
	}
	s = l2 + r
	if uint32(s) < uint32(r) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	h = Fn28044(m, s)
	a = m.M
	if h == 0 {
		goto e
	}
	if l4 == 0 {
		goto j
	}
	t = h
k:
	R = 30812
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(R)
	u = t + 2
	H = h
l:
	if l2 != 0 {
		goto m
	}
	N = u
n:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ac)
	i = H
b:
	m.G0 = j + 16
	return i
g:
	k = l
	goto h
e:
	if l0 == 0 {
		goto o
	}
	O = 0
	Fn27228(m, l0, 8397351, O)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	i = O
	goto b
a:
	y = 0
	if l0 == y {
		i = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	Fn27228(m, l0, 9229593, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	i = y
	goto b
i:
	if l2 != 0 {
		goto p
	}
	p = l
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	q = Fn28044(m, p)
	a = m.M
	if q != 0 {
		u = q
		H = q
		goto l
	}
	goto e
p:
	d = l
	n = l1
	z = l2
r:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((o-127)&255) <= 160 {
		goto s
	}
	if o != 92 {
		goto t
	}
	D = d + k<<1
	if uint32(D) < uint32(d) {
		goto a
	}
	g = D
d:
	E = 1
	F = z - E
	if F != 0 {
		d = g
		n = n + E
		z = F
		goto r
	}
	p = g
	goto q
s:
	A = d + (k + 3)
	if base.B2i32(uint32(A) < uint32(d)) == 0 {
		g = A
		goto d
	}
	goto a
t:
	if o == 39 {
		goto u
	}
	C = d + 1
	if C == 0 {
		goto a
	}
	g = C
	goto d
u:
	B = d + 2
	if base.B2i32(uint32(B) < uint32(d)) == 0 {
		g = B
		goto d
	}
	goto a
j:
	Q = 92
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
	t = h + 1
	goto k
m:
	v = l1
	I = l2
	b = u
v:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if l5 != 0 {
		goto w
	}
	if uint32((c-127)&255) <= 160 {
		goto x
	}
	if c != 92 {
		goto y
	}
	if l4 == 0 {
		goto z
	}
	x = b
A:
	ab = 23644
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ab)
	f = x + 2
c:
	K = 1
	L = I - K
	if L != 0 {
		v = v + K
		I = L
		b = f
		goto v
	}
	N = f
	goto n
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	f = b + 2
	goto c
x:
	if l4 == 0 {
		goto B
	}
	e = b
C:
	V = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	J = 7
	w = 48
	W = c&J | w
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(W)
	X = int32(uint32(c)>>6) | w
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(X)
	Y = int32(uint32(c)>>3)&J | w
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(Y)
	f = e + 4
	goto c
B:
	U = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	e = b + 1
	goto C
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	f = b + 1
	goto c
y:
	if c != 39 {
		goto D
	}
	Z = 10023
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Z)
	f = b + 2
	goto c
z:
	aa = 23644
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aa)
	x = b + 2
	goto A
f:
	return 0
o:
	i = 0
	goto b
}
func Fn27458(m *base.Module, l0 int32, l1 int32, l2 int64) {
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
func Fn27765(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[36])) = 48
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	E = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	F = Fn27783(m, V, s, k, al, l0+28)
	a = m.M
	if F == E {
		P = E
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = F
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
	S = Fn28008(m, z, A, c)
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
	p = Fn28047(m, n, g)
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
	r = Fn28047(m, T, j)
	a = m.M
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[36])) = 48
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
	I = Fn27799(m, h, t+12, 25711556, 25711560, 1)
	a = m.M
	J = -1
	if I == J {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, _consts[35]))
	ad = Fn27793(m, I, ac, e, H)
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
	ae = Fn27793(m, G, h, e, H)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = 44
	K = J
	goto x
z:
	af = *(*int32)(unsafe.Add(a, _consts[36]))
	if af == 44 {
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag + f
		goto d
	}
	d = 0
	goto a
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[115]))))
	O = ai
	goto B
}
