//go:build !arm64 && !amd64

package p146

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p145"
	"math"
	"unsafe"
)

func Fn277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, p, F, q, G, H, g, I, r, J, K, L, h, s, N int32
	var t, u, v, w, x, O, P, Q, R, b, y, f, i, j, z, A int32
	var B, d, S, T, U, V, k, W, l, X, Y, Z, aa, C int32
	var e, ab, n, o, ac, D int64
	_, _ = Q, U
	E = m.G0
	c = E - 16
	m.G0 = c
	p = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != p {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 4 {
		goto e
	}
	J = Fn9553(m, g, c+12, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		t = 9
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = L
g:
	if 0 <= h {
		goto h
	}
	s = 1
	Fn9538(m, s, 9212670, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = s
f:
	u = t
	v = g
	w = 1
i:
	x = 0
	Fn9530(m, u, w, x, x, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = Fn9574(m, l1, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 16
	f = b - y
	i = H - y
	e = base.I64_extend_i32_u(h)
	if e == 0 {
		d = 12
		goto c
	}
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	n = *(*int64)(unsafe.Add(a, uint32(i)))
	o = base.I64_div_u_s(n, e)
	ac = base.I64_div_u_s(ab+(n-o*e)*1000000000, e)
	if 9223372035 < uint64(o) {
		d = 10
		goto c
	}
	j = base.I32_wrap_i64(ac)
	if 999999999 < uint32(j) {
		d = 11
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	if j != 0 {
		goto j
	}
	A = 0
k:
	if uint64(e) <= uint64(n) {
		goto l
	}
	B = A
m:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(B)
	d = 0
c:
	if d != 0 {
		goto n
	}
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	if 2147483648 <= uint64(D) {
		goto o
	}
	k = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(D)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W & l
	X = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y & l
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z & l
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b-k))))
	if aa != 0 {
		goto p
	}
	C = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto b
d:
	q = 1
	Fn9529(m, q, q)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		u = p
		v = 0
		w = 0
		goto i
	}
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	h = r
	goto g
j:
	A = z
	goto k
l:
	B = z
	goto m
n:
	Fn263(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
o:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = Fn9987(m, T, 9231871, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	C = 3
	goto q
}
func Fn292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, u, d, v, i, j, e, k, w, x, y, l, z, A, B, C int32
	var D, n, f, E, F, G, o, p, H, q, I, J, K, L, r, g int32
	var N, O, h, s, P, Q, R, t, S, T, U, V, W, X, c int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((u-48)&255) <= 10 {
		goto c
	}
	j = b
d:
	e = 0
	switch b ^ -1 + j {
	case 0, 1:
		goto e
	case 2, 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
		c = e
	case 7:
		goto i
	}
b:
	return c
c:
	d = b + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = d + 1
	if uint32((v-48)&255) < 11 {
		d = i
		goto j
	}
	j = i - 1
	goto d
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Q != 58 {
		c = e
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if R != 58 {
		c = e
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	S = Fn28007(m, b, t, 10)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn28007(m, b+3, 0, 10)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn28007(m, b+6, 0, 10)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = U*60 + S*3600 + W
	goto b
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	g = Fn28007(m, b, r, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = base.I32_div_s(g, int32(10000))
	h = 100
	s = base.I32_div_s(g, h)
	P = base.I32_rem_s(s, h)
	return O*3600 + (g - s*h) + P*60
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if H != 58 {
		c = e
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	I = Fn28007(m, b, q, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn28007(m, b+3, 0, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K*60 + I*3600
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if y == 58 {
		goto k
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	f = Fn28007(m, b, n, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 58 {
		goto l
	}
	o = 100
	p = base.I32_div_s(f, o)
	return p*3600 + (f-p*o)*60
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	w = Fn28007(m, b, k, 10)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w * 3600
	}
a:
	return 0
k:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	z = Fn28007(m, b, l, 10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn28007(m, b+2, 0, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return B*60 + z*3600
l:
	F = Fn28007(m, b+3, 0, 10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F*60 + f*3600
}
func Fn603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aq, ar, v, as, w, E, at, b, D, au, av, aw, ax, ay, az int32
	var aA, aB, F, aC, aD, aE, aF, d, aG, aH, aI, x, G, aJ, p, aK int32
	var aL, H, aM, aN, I, J, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, K, aZ, a0, L, a1, e, a2, N, a3, a4, O, P, u, f, a5 int32
	var a6, a7, y, Q, a8, q, a9, ba, R, bb, bc, S, T, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, U, bo, bp, V, bq, g, br, z int32
	var h, bs, bt, bu, A, W, bv, r, bw, bx, X, by, bz, Y, Z, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, aa, bL, bM, ab, bN, i int32
	var bO, bP, bQ, bR, j, bS, bT, bU, B, ac, bV, s, bW, bX, ad, bY int32
	var bZ, ae, af, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ag, cb int32
	var cc, ah, cd, k, ce, l, cf, cg, ch, C, ai, ci, t, cj, ck, aj int32
	var cl, cm, ak, al, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, am int32
	var cy, cz, an, cA, n, cB, cC, cD, cE, cF, ao, cG, cH, ap, cI, o int32
	var cJ int32
	c = 0
	aq = m.G0
	m.G0 = aq - 32
	ar = m.G0
	if ar < c {
		goto o
	}
	v = l3 + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = l0
	E = as
p:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[2]))))
	b = w + at
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch D - 4 {
	case 0, 1, 165, 166:
	default:
	case 114, 141, 142, 143, 144, 145, 146:
		goto q
	case 115:
		goto r
	case 124, 125, 126, 128:
	case 135, 140:
		goto s
	case 150, 152, 154, 156, 158:
		goto t
	case 163:
		goto u
	}
n:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch aF - 1 {
	case 0, 1, 26:
		goto g
	default:
		o = c
	case 84, 85, 93:
		goto v
	case 126, 130:
		goto w
	case 132:
		goto x
	case 134, 135, 139, 140:
		goto y
	case 136, 137, 141, 142:
		goto z
	case 138, 143:
		goto A
	}
a:
	cJ = m.G0
	m.G0 = cJ + 32
	return o
o:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o = 1
	goto a
g:
	ao = 120
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	ap = cG + (w + cH<<8)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cI == ao {
		w = ap
		E = ao
		goto p
	}
	goto B
v:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cC != 13 {
		o = c
		goto a
	}
	if 0 < l3 {
		o = c
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if cD&l1 != 0 {
		o = c
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if cE|l4 != 0 {
		o = c
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if cF&128 != 0 {
		o = c
		goto a
	}
	goto g
x:
	l = 0
	cf = m.G0
	m.G0 = cf - 32
	cg = m.G0
	if cg < l {
		goto C
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C = b
	ai = ch
D:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[2]))))
	t = Fn613(m, C+ci, 0)
	a = m.M
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch cj - 1 {
	case 0, 1, 26:
		goto h
	default:
		n = l
	case 84, 85, 93:
		goto E
	case 126, 130:
		goto F
	case 132:
		goto G
	case 134, 135, 139, 140:
		goto H
	case 136, 137, 141, 142:
		goto I
	case 138, 143:
		goto J
	}
b:
	cB = m.G0
	m.G0 = cB + 32
	if n != 0 {
		goto g
	}
	o = c
	goto a
A:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bP+(b+bQ<<8)))))
	if bR != 120 {
		o = c
		goto a
	}
	j = 0
	bS = m.G0
	m.G0 = bS - 32
	bT = m.G0
	if bT < j {
		goto K
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = b
	ac = bU
L:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[2]))))
	s = Fn613(m, B+bV, 0)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch bW - 1 {
	case 0, 1, 26:
		goto i
	default:
		k = j
	case 84, 85, 93:
		goto M
	case 126, 130:
		goto N
	case 132:
		goto O
	case 134, 135, 139, 140:
		goto P
	case 136, 137, 141, 142:
		goto Q
	case 138, 143:
		goto R
	}
c:
	ce = m.G0
	m.G0 = ce + 32
	if k != 0 {
		goto g
	}
	o = c
	goto a
w:
	z = 1
	h = 0
	bs = m.G0
	m.G0 = bs - 32
	bt = m.G0
	if bt < h {
		goto S
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	A = b
	W = bu
T:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[2]))))
	r = Fn613(m, A+bv, 0)
	a = m.M
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch bw - 1 {
	case 0, 1, 26:
		goto j
	default:
		i = h
	case 84, 85, 93:
		goto U
	case 126, 130:
		goto V
	case 132:
		goto W
	case 134, 135, 139, 140:
		goto X
	case 136, 137, 141, 142:
		goto Y
	case 138, 143:
		goto Z
	}
d:
	bO = m.G0
	m.G0 = bO + 32
	if i != 0 {
		goto g
	}
	o = c
	goto a
z:
	N = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	O = a3 | a4<<8
	if 32 <= uint32(O) {
		goto aa
	}
	P = N << (uint(O) % 32)
ab:
	u = P | l1
	f = 0
	a5 = m.G0
	m.G0 = a5 - 32
	a6 = m.G0
	if a6 < f {
		goto ac
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = b
	Q = a7
ad:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[2]))))
	q = Fn613(m, y+a8, 0)
	a = m.M
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch a9 - 1 {
	case 0, 1, 26:
		goto k
	default:
		g = f
	case 84, 85, 93:
		goto ae
	case 126, 130:
		goto af
	case 132:
		goto ag
	case 134, 135, 139, 140:
		goto ah
	case 136, 137, 141, 142:
		goto ai
	case 138, 143:
		goto aj
	}
e:
	br = m.G0
	m.G0 = br + 32
	if g != 0 {
		goto g
	}
	o = c
	goto a
y:
	d = 0
	aG = m.G0
	m.G0 = aG - 32
	aH = m.G0
	if aH < d {
		goto ak
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = b
	G = aI
al:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[2]))))
	p = Fn613(m, x+aJ, 0)
	a = m.M
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch aK - 1 {
	case 0, 1, 26:
		goto l
	default:
		e = d
	case 84, 85, 93:
		goto am
	case 126, 130:
		goto an
	case 132:
		goto ao
	case 134, 135, 139, 140:
		goto ap
	case 136, 137, 141, 142:
		goto aq
	case 138, 143:
		goto ar
	}
f:
	a2 = m.G0
	m.G0 = a2 + 32
	if e != 0 {
		goto g
	}
	o = c
	goto a
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[2]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b = aD + (b + aE)
	goto m
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if az != 149 {
		goto n
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	F = aA + (b + aB<<8)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aC != 121 {
		goto n
	}
	b = F + 3
	goto m
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b = ax + (b + ay<<8) + 4
	goto m
r:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b = av + (b + aw<<8)
	goto m
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[2]))))
	b = b + au
	goto m
ak:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	e = 1
	goto f
l:
	K = 120
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	L = aZ + (x + a0<<8)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a1 == K {
		x = L
		G = K
		goto al
	}
	goto as
am:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aV != 13 {
		e = d
		goto f
	}
	if 0 < l3 {
		e = d
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if aW&l1 != 0 {
		e = d
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if aX|l4 != 0 {
		e = d
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if aY&128 != 0 {
		e = d
		goto f
	}
	goto l
ao:
	aU = Fn603(m, p, l1, l2, l3+1, l4)
	a = m.M
	if aU != 0 {
		goto l
	}
	e = d
	goto f
ar:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+(p+aR<<8)))))
	if aS != 120 {
		e = d
		goto f
	}
	aT = Fn603(m, p, l1, l2, l3, l4)
	a = m.M
	if aT != 0 {
		goto l
	}
	e = d
	goto f
an:
	aP = Fn603(m, p, l1, l2, l3, 1)
	a = m.M
	if aP != 0 {
		goto l
	}
	e = d
	goto f
aq:
	H = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	I = aM | aN<<8
	if 32 <= uint32(I) {
		goto at
	}
	J = H << (uint(I) % 32)
au:
	aO = Fn603(m, p, J|l1, l2, l3, l4)
	a = m.M
	if aO != 0 {
		goto l
	}
	e = d
	goto f
ap:
	aL = Fn603(m, p, l1, l2, l3, l4)
	a = m.M
	if aL != 0 {
		goto l
	}
	e = d
	goto f
at:
	J = H
	goto au
aa:
	P = N
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	g = 1
	goto e
k:
	U = 120
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	V = bo + (y + bp<<8)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bq == U {
		y = V
		Q = U
		goto ad
	}
	goto av
ae:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bk != 13 {
		g = f
		goto e
	}
	if 0 < l3 {
		g = f
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bl&u != 0 {
		g = f
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bm|l4 != 0 {
		g = f
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bn&128 != 0 {
		g = f
		goto e
	}
	goto k
ag:
	bj = Fn603(m, q, u, l2, l3+1, l4)
	a = m.M
	if bj != 0 {
		goto k
	}
	g = f
	goto e
aj:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bf+(q+bg<<8)))))
	if bh != 120 {
		g = f
		goto e
	}
	bi = Fn603(m, q, u, l2, l3, l4)
	a = m.M
	if bi != 0 {
		goto k
	}
	g = f
	goto e
af:
	be = Fn603(m, q, u, l2, l3, 1)
	a = m.M
	if be != 0 {
		goto k
	}
	g = f
	goto e
ai:
	R = 1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	S = bb | bc<<8
	if 32 <= uint32(S) {
		goto aw
	}
	T = R << (uint(S) % 32)
ax:
	bd = Fn603(m, q, T|u, l2, l3, l4)
	a = m.M
	if bd != 0 {
		goto k
	}
	g = f
	goto e
ah:
	ba = Fn603(m, q, u, l2, l3, l4)
	a = m.M
	if ba != 0 {
		goto k
	}
	g = f
	goto e
aw:
	T = R
	goto ax
S:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	i = 1
	goto d
j:
	aa = 120
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	ab = bL + (A + bM<<8)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bN == aa {
		A = ab
		W = aa
		goto T
	}
	goto ay
U:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bH != 13 {
		i = h
		goto d
	}
	if 0 < l3 {
		i = h
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bI&l1 != 0 {
		i = h
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bJ|z != 0 {
		i = h
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bK&128 != 0 {
		i = h
		goto d
	}
	goto j
W:
	bG = Fn603(m, r, l1, l2, l3+1, z)
	a = m.M
	if bG != 0 {
		goto j
	}
	i = h
	goto d
Z:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bC+(r+bD<<8)))))
	if bE != 120 {
		i = h
		goto d
	}
	bF = Fn603(m, r, l1, l2, l3, z)
	a = m.M
	if bF != 0 {
		goto j
	}
	i = h
	goto d
V:
	bB = Fn603(m, r, l1, l2, l3, 1)
	a = m.M
	if bB != 0 {
		goto j
	}
	i = h
	goto d
Y:
	X = 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	Y = by | bz<<8
	if 32 <= uint32(Y) {
		goto az
	}
	Z = X << (uint(Y) % 32)
aA:
	bA = Fn603(m, r, Z|l1, l2, l3, z)
	a = m.M
	if bA != 0 {
		goto j
	}
	i = h
	goto d
X:
	bx = Fn603(m, r, l1, l2, l3, z)
	a = m.M
	if bx != 0 {
		goto j
	}
	i = h
	goto d
az:
	Z = X
	goto aA
K:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	k = 1
	goto c
i:
	ag = 120
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	ah = cb + (B + cc<<8)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cd == ag {
		B = ah
		ac = ag
		goto L
	}
	goto aB
M:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if b7 != 13 {
		k = j
		goto c
	}
	if 0 < l3 {
		k = j
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if b8&l1 != 0 {
		k = j
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if b9|l4 != 0 {
		k = j
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if ca&128 != 0 {
		k = j
		goto c
	}
	goto i
O:
	b6 = Fn603(m, s, l1, l2, l3+1, l4)
	a = m.M
	if b6 != 0 {
		goto i
	}
	k = j
	goto c
R:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+(s+b3<<8)))))
	if b4 != 120 {
		k = j
		goto c
	}
	b5 = Fn603(m, s, l1, l2, l3, l4)
	a = m.M
	if b5 != 0 {
		goto i
	}
	k = j
	goto c
N:
	b1 = Fn603(m, s, l1, l2, l3, 1)
	a = m.M
	if b1 != 0 {
		goto i
	}
	k = j
	goto c
Q:
	ad = 1
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	ae = bY | bZ<<8
	if 32 <= uint32(ae) {
		goto aC
	}
	af = ad << (uint(ae) % 32)
aD:
	b0 = Fn603(m, s, af|l1, l2, l3, l4)
	a = m.M
	if b0 != 0 {
		goto i
	}
	k = j
	goto c
P:
	bX = Fn603(m, s, l1, l2, l3, l4)
	a = m.M
	if bX != 0 {
		goto i
	}
	k = j
	goto c
aC:
	af = ad
	goto aD
C:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	n = 1
	goto b
h:
	am = 120
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	an = cy + (C + cz<<8)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cA == am {
		C = an
		ai = am
		goto D
	}
	goto aE
E:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if cu != 13 {
		n = l
		goto b
	}
	if 0 < v {
		n = l
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if cv&l1 != 0 {
		n = l
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if cw|l4 != 0 {
		n = l
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if cx&128 != 0 {
		n = l
		goto b
	}
	goto h
G:
	ct = Fn603(m, t, l1, l2, l3+2, l4)
	a = m.M
	if ct != 0 {
		goto h
	}
	n = l
	goto b
J:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cp+(t+cq<<8)))))
	if cr != 120 {
		n = l
		goto b
	}
	cs = Fn603(m, t, l1, l2, v, l4)
	a = m.M
	if cs != 0 {
		goto h
	}
	n = l
	goto b
F:
	co = Fn603(m, t, l1, l2, v, 1)
	a = m.M
	if co != 0 {
		goto h
	}
	n = l
	goto b
I:
	aj = 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	ak = cl | cm<<8
	if 32 <= uint32(ak) {
		goto aF
	}
	al = aj << (uint(ak) % 32)
aG:
	cn = Fn603(m, t, al|l1, l2, v, l4)
	a = m.M
	if cn != 0 {
		goto h
	}
	n = l
	goto b
H:
	ck = Fn603(m, t, l1, l2, v, l4)
	a = m.M
	if ck != 0 {
		goto h
	}
	n = l
	goto b
aF:
	al = aj
	goto aG
}
func Fn1036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, y, T, i, U, j, e, V, q, k, W, z, X, r, s, A int32
	var B, C, l, D, n, E, Y, o, b, Z, g, aa, ab, t, ac, F int32
	var G, c, ad, H, I, J, d, ae, af, h, u, ag, ah, ai, aj, ak int32
	var al, am, an, v, ao, ap, aq, K, L, N, f, ar, as, O, P, w int32
	var p, at, au, av, Q, R, aw, x, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 1 {
		goto n
	}
	j = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto o
	}
	x = e
p:
	if x == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn9530(m, 3, 1, ay+16, 0, j)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return
n:
	y = 1
	Fn9529(m, y, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
o:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		o = q
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if k == e {
		o = q
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if W&1 != 0 {
		goto r
	}
	C = k
s:
	l = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(l == e)
	if l == e {
		n = D
		goto c
	}
	if l != 0 {
		C = l
		goto s
	}
	n = D
c:
	E = n
t:
	if E == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	o = Y
d:
	b = *(*int32)(unsafe.Add(a, uint32(o-504)))
	Z = m.G0
	g = Z - 16
	m.G0 = g
	aa = Fn21399(m, g+8, b, 14, g+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if aa == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ac&32 == 0 {
		goto f
	}
	c = t + 56
g:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad == 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H != 0 {
		J = H
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if I != 0 {
		J = I
		goto h
	}
	h = b
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if u == 0 {
		goto j
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ag&32 == 0 {
		goto j
	}
	Fn21497(m, u, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	aj = ai | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(aj)
w:
	ak = Fn21477(m, h, c, 0, 14627)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	an = am & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(an)
	v = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if v == 0 {
		goto k
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ao&32 == 0 {
		goto k
	}
	Fn21499(m, v, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	O = 0
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
e:
	P = g + 8
	w = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if w == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(P)))
	if p == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if at != -1059136595 {
		goto b
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(p)+24)))
	if uint32(au) < uint32(w) {
		goto b
	}
	av = w - 1
	*(*uint16)(unsafe.Add(a, uint32(p)+24)) = uint16(av)
b:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(o-52))) = Q
	if Q != 0 {
		goto y
	}
	R = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	return
u:
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	x = aw
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if z == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = X
	s = z - 1
B:
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	B = base.B2i32(A == e)
	if A == e {
		n = B
		goto c
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto B
	}
	n = B
	goto c
A:
	E = 0
	goto t
C:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K != 0 {
		N = K
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if L != 0 {
		N = L
		goto m
	}
l:
	O = 0
	goto x
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F != 0 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == 0 {
		goto C
	}
	c = G + 368
	goto g
D:
	c = F + 368
	goto g
v:
	h = b
	goto i
h:
	d = *(*int32)(unsafe.Add(a, uint32(J)+144))
	if b != d {
		goto E
	}
F:
	h = d
	goto i
E:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+432)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+440)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(d)+968)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(d)+920)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(d)+944)) = aE
	ae = *(*int32)(unsafe.Add(a, uint32(d)+1029))
	af = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	*(*int32)(unsafe.Add(a, uint32(d)+1029)) = ae&-1073741825 | af&1073741824
	goto F
m:
	f = *(*int32)(unsafe.Add(a, uint32(N)+144))
	if b != f {
		goto G
	}
H:
	goto l
G:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(f)+432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(f)+440)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(f)+968)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(f)+920)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(f)+944)) = aJ
	ar = *(*int32)(unsafe.Add(a, uint32(f)+1029))
	as = *(*int32)(unsafe.Add(a, uint32(b)+1029))
	*(*int32)(unsafe.Add(a, uint32(f)+1029)) = ar&-1073741825 | as&1073741824
	goto H
y:
	R = 2
	goto z
q:
	Fn9530(m, 9, 1, 0, 18, j)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return
}
func Fn3200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, f, n, b, x, y, z, A, g, c, o, p, q, k, B, r int32
	var C, d, h, i, s, t, u, v, l, w, D, e int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	b = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if j != 0 {
		goto e
	}
	if 0 <= b {
		e = b
		goto a
	}
	if uint32((b+1)&255) <= 161 {
		goto f
	}
g:
	if uint32(l2) <= uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	g = b
	c = A
i:
	o = c + 95
	p = g & 255
	if p != 142 {
		goto c
	}
	if 62 < uint32(o&255) {
		goto c
	}
	return c&255 + 65216
a:
	return e
b:
	s = h&255 - 161
	if 93 < uint32(s) {
		goto d
	}
	if uint32((d+1)&255) < 162 {
		goto d
	}
	t = s*94 + d&255
	u = t - 161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	if i != 0 {
		goto j
	}
	v = 25054576
k:
	l = *(*int32)(unsafe.Add(a, uint32(v+u<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 2097151 {
		e = l
		goto a
	}
l:
	return 2097151
e:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if y != 1 {
		g = j
		c = b
		goto i
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(z)
	d = b
	h = j
	i = 1
	goto b
f:
	if uint32((b+112)&255) < 254 {
		e = 2097151
		goto a
	}
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	return 3145727
c:
	q = 0
	if p != 143 {
		goto m
	}
	if 93 < uint32(o&255) {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(k) {
		goto o
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + r
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	d = C
	h = c
	i = r
	goto b
m:
	d = c
	h = g
	i = q
	goto b
n:
	d = c
	h = g
	i = q
	goto b
o:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c)
	return 3145727
d:
	w = 2097151
	if base.I32_extend8_s(d) < 0 {
		e = w
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D - 1
	e = w
	goto a
j:
	if 7371 < uint32(t) {
		goto l
	}
	v = 25025728
	goto k
}
func Fn3566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, t, g, h, u, J, K, i, v, w, x, y, j, c, k, L int32
	var N, l, O, P, n, z, Q, R, o, S, T, p, A, q, B, C int32
	var U, V, W, D, X, Y, Z, aa, ab, E, r, b, d, ac, ad, ae int32
	var F, af, ag, ah, ai, e, G, s, H, I, aj int32
	f = l1 - l0
	if uint32(l1) <= uint32(l0) {
		q = f
		goto b
	}
	t = (l1 - l0) & 3
	if t == 0 {
		goto f
	}
	g = l0
	h = f
	u = t
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4+J))))
	if l5&K != 0 {
		goto h
	}
	i = h
i:
	v = 1
	w = g + v
	x = u - v
	if x != 0 {
		g = w
		h = i
		u = x
		goto g
	}
	y = w
	j = i
j:
	if 4294967292 < uint32(l0-l1) {
		q = j
		goto b
	}
	c = y
	k = j
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l4+L))))
	if l5&N != 0 {
		goto l
	}
	l = k
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l4+O))))
	if l5&P != 0 {
		goto n
	}
	n = l
o:
	z = 2
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+z))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l4+Q))))
	if l5&R != 0 {
		goto p
	}
	o = n
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4+S))))
	if l5&T != 0 {
		goto r
	}
	p = o
s:
	A = c + 4
	if A != l1 {
		c = A
		k = p
		goto k
	}
	q = p
b:
	B = q + 1
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = W + B
	X = *(*int32)(unsafe.Add(a, uint32(C-4)))
	if uint32(D) <= uint32(X) {
		goto a
	}
	Y = Fn2998(m, l2, l3, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto a
	}
	return 2
f:
	y = l0
	j = f
	goto j
h:
	i = h + 2
	goto i
l:
	l = k + 2
	goto m
n:
	n = l + 2
	goto o
p:
	o = n + z
	goto q
r:
	p = o + 2
	goto s
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = aa + ab
	if uint32(l0) < uint32(l1) {
		goto u
	}
	s = E
v:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = I + s - (aj + I)
	return H
t:
	U = Fn2995(m, l2, l3, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 0 {
		goto a
	}
	return 2
c:
	return 0
u:
	r = l0
	b = E
w:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if l6 == 0 {
		goto d
	}
	if d != 32 {
		goto d
	}
	ac = 43
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
	e = b + 1
e:
	G = r + 1
	if G != l1 {
		r = G
		b = e
		goto w
	}
	s = e
	goto v
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l4+d))))
	if l5&ad == 0 {
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
		e = b + 1
		goto e
	}
	ae = 37
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ae)
	F = d << 2
	af = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ai)
	e = b + 3
	goto e
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, q, z, r, b, s, i, j, g, t, A, B, C, k int32
	var D, u, E, F, v, G, d, e, f, n, c, l, h, o, H, I int32
	var p int32
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	x = int32(uint32(w) >> 8)
	y = w & 255
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = q + z
	if z == 0 {
		goto e
	}
	b = l2
	s = q
	i = x
	j = y
f:
	g = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = g & 255
	A = t - 9
	if int32(1)<<(uint(A)%32)&8388627 != 0 {
		goto g
	}
	B = 0
h:
	if B != 0 {
		d = b
		e = i
		f = j
		goto b
	}
	if t == 61 {
		d = b
		e = i
		f = j
		goto b
	}
	C = g - 65
	if uint32(C&255) <= 25 {
		k = C
		goto a
	}
	if uint32((g-97)&255) <= 25 {
		goto i
	}
	if uint32((g-48)&255) <= 9 {
		goto j
	}
	switch t - 43 {
	case 0:
		k = 62
		goto a
	default:
	case 4:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = b + 4
	e = i
	f = j
b:
	n = s + 1
	if uint32(r) <= uint32(n) {
		c = d
		l = n
		h = e
		o = f
		goto d
	}
	if 8 < l2+l3<<2-d {
		b = d
		s = n
		i = e
		j = f
		goto f
	}
	c = d
	l = n
	h = e
	o = f
d:
	if l == r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = o&255 | h<<8
	p = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = r - l
	return (p - l2) >> 2
e:
	c = l2
	l = q
	h = x
	o = y
	goto d
g:
	B = base.B2i32(uint32(A) <= 23)
	goto h
a:
	D = 6
	u = i << (uint(D) % 32)
	E = k | u
	F = j + D
	if F != 24 {
		d = b
		e = E
		f = F
		goto b
	}
	v = 255
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E & v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(u)>>8) & v
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(u)>>16) & v
	G = 0
	d = b + 12
	e = G
	f = G
	goto b
i:
	k = g - 71
	goto a
j:
	k = g + 4
	goto a
k:
	k = 63
	goto a
l:
	switch o - 12 {
	case 0:
	default:
		p = c
		goto c
	case 6:
		goto m
	}
	I = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>(uint(I)%32)) & 255
	p = c + I
	goto c
m:
	H = 255
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(h)>>2) & H
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>10) & H
	p = c + 8
	goto c
}
func Fn3768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, z, n, A, g, B, t, u, o, b, r, s, d, C, p int32
	var D, h, E, v, w, q, i, e, j, F, x, G, H, I, J, f int32
	var k, K, y, L, N, O, P int32
	_, _ = B, E
	l = l0 + l1
	if l1 == 0 {
		b = l0
		goto a
	}
	c = l0
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((z+1)&255) <= 129 {
		goto e
	}
	n = l - c
	if n == 1 {
		b = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((A-48)&255) < 10 {
		goto f
	}
	g = 2
g:
	B = base.B2i32(uint32(n) < uint32(g))
	if uint32(n) < uint32(g) {
		goto h
	}
	t = g
i:
	u = c + t
	if uint32(n) < uint32(g) {
		b = u
		goto a
	}
	o = u
j:
	if uint32(o) < uint32(l) {
		c = o
		goto d
	}
	b = o
a:
	if uint32(l3) < uint32(l2+l) {
		goto k
	}
	r = l2
l:
	s = b + r
	if uint32(s) < uint32(l3) {
		goto m
	}
	f = l3 - b
	if 2 <= uint32(f) {
		goto n
	}
	if b == l3 {
		goto o
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[5])))
	return P
e:
	o = c + 1
	goto j
f:
	g = 4
	goto g
h:
	t = 0
	goto i
k:
	r = l3 - l
	goto l
m:
	if r == 0 {
		i = b
		goto b
	}
	d = b
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((C+1)&255) <= 129 {
		goto q
	}
	p = s - d
	if p == 1 {
		i = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((D-48)&255) < 10 {
		goto r
	}
	h = 2
s:
	E = base.B2i32(uint32(p) < uint32(h))
	if uint32(p) < uint32(h) {
		goto t
	}
	v = h
u:
	w = d + v
	if uint32(p) < uint32(h) {
		i = w
		goto b
	}
	q = w
v:
	if uint32(q) < uint32(s) {
		d = q
		goto p
	}
	i = q
b:
	e = i - b
	if 2 <= uint32(e) {
		goto w
	}
	if b == i {
		goto x
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	J = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[5])))
	return J
q:
	q = d + 1
	goto v
r:
	h = 4
	goto s
t:
	v = 0
	goto u
w:
	j = Fn9493(m, e, 1, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	x = j + 16
	if e != 0 {
		goto y
	}
z:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(G)
	return j
c:
	return 0
y:
	base.MemoryCopy(m, x, b, e)
	goto z
x:
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	return H
n:
	k = Fn9493(m, f, 1, 24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	y = k + 16
	if f != 0 {
		goto A
	}
B:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(L)
	return k
A:
	base.MemoryCopy(m, y, b, f)
	goto B
o:
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	return N
}
func Fn4027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, t, u, v, h, w, x, y, e, f, z, A, B, C, D int32
	var E, F, c, i, G, H, I, j, J, K, k, L, l, N, n, O int32
	var P, Q, R, S, o, T, U, V, W, X, p, Y, Z, aa, ab, ac int32
	var q, ad, ae, af, ag, ah, ai, r, aj, ak, al, am, an, g, ao, ap int32
	var s, aq int32
	d = m.G0
	b = d + -64
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + -4
	if u == 8 {
		goto e
	}
	h = 0
f:
	w = Fn9566(m, t, h, 9069318, d+-16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(C) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(j)+856))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	k = m.T0[K].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if k == 0 {
		goto j
	}
	if l&4 != 0 {
		goto k
	}
c:
	g = Fn9498(m, 1, 12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	s = Fn4122(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(s-8))) = g
b:
	m.G0 = b - -64
	return
e:
	h = l0 + 16
	goto f
a:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn11878(m, 0, 8916315, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn11878(m, 0, 8895217, d+-48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn11878(m, 0, 8895217, d+-32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	if l&1 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+856))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+856))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn4099(m, V, aa, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+856))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+136))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn4100(m, 8399347, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, C, b, D, E, F, n, G, H, I, g, h, J, K, L, N int32
	var O, P, Q, o, R, p, S, i, T, U, V, W, q, X, Y, Z int32
	var aa, r, ab, s, ac, ad, c, e, t, ae, af, ag, u, ah, v, ai int32
	var w, x, f, aj, ak, y, j, d, k, al, z, am, an, A, ao, B int32
	var ap, aq int32
	l = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 52
	if E == 8 {
		goto g
	}
	n = l
h:
	G = Fn9566(m, D, n, 8702598, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(N) <= 1 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o < 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+60))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if uint32(U) <= uint32(o) {
		goto l
	}
	Fn4137(m, b+56, i, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if Z != 7 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ae&4 != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+(ai|e)<<2)))
	if w == -1 {
		j = t
		goto c
	}
	x = w
o:
	f = x + v
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aj != e {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ak != 0 {
		goto d
	}
	d = f
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if z&65280 != 0 {
		goto p
	}
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if an == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ao - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
g:
	n = l0 + 16
	goto h
a:
	return
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn11878(m, 0, 8916315, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if R == 8 {
		goto r
	}
	p = 2
s:
	Fn9538(m, p, 9212670, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
r:
	p = 1
	goto s
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if W == 8 {
		goto t
	}
	q = 2
u:
	Fn9538(m, q, 8482156, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
t:
	q = 1
	goto u
m:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if aa == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ab - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	d = j
	goto e
n:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) < uint32(af) {
		goto v
	}
w:
	d = 0
	goto e
v:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = ag + e<<4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if ah != 0 {
		j = u
		goto c
	}
	goto w
x:
	j = t
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != -1 {
		x = y
		goto o
	}
	goto x
p:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
	goto q
}
func Fn4195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, G, n, o, p, b, q, H, r, c, s, I, J, K, L, t int32
	var d, u, N, O, P, Q, R, v, e, S, w, x, y, T, z, U int32
	var h, f, A, i, j, k, B, C, V, l, D, E, F, W, X int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(g) <= uint32(G) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	o = g - n
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	p = l3 + o
	if g != n {
		goto g
	}
	b = 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(q) <= uint32(H) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q - r
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto i
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(S) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	x = e - w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if e != w {
		goto m
	}
	y = 0
n:
	Fn4183(m, y, l1, l2, l3, 3171)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	A = h - f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	i = l3 + A
	if f != h {
		goto q
	}
	j = 0
r:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k != 0 {
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	E = l - D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	if l != D {
		goto u
	}
	F = 0
v:
	Fn4185(m, F, l1, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	Fn4196(m, p+24, l1, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	return
g:
	b = p
	goto h
i:
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	I = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if uint32(c) < uint32(I) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+132))
	if uint32(J) <= uint32(c) {
		goto e
	}
	K = Fn4181(m, c, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = K
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	goto j
e:
	t = c - r
	goto w
a:
	return
k:
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if uint32(d) < uint32(N) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if uint32(O) <= uint32(d) {
		goto f
	}
	P = Fn4181(m, d, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = P
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto l
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	v = d - R
	goto x
m:
	y = l3 + x
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z - U
	goto p
q:
	j = i
	goto r
s:
	B = k - f
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if k != f {
		goto y
	}
	C = 0
z:
	Fn4185(m, C, l1, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto t
y:
	C = l3 + B
	goto z
u:
	F = l3 + E
	goto v
}
func Fn4352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, A, c, B, b, i, j, C, e, D, E, k, l, F, n, f int32
	var G, H, o, I, J, p, q, r, s, t, u, v, K, L, N, O int32
	var P, Q, R, S, T, w, d, U, x, V, W, X, Y, y, Z, aa int32
	var g, ab, ac, ad, ae, z int32
	h = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(B-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	k = 1
	l = Fn9547(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto d
	}
	p = e
	q = k
	r = 4
h:
	s = r
	t = 9
	u = p
	v = q
i:
	Fn9530(m, t, v, 0, s, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto j
	}
	R = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		goto k
	}
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if y == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, b, n, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ae&64 != 0 {
		goto o
	}
	z = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
f:
	j = 1
	Fn9529(m, j, 2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		s = 0
		t = j
		u = h
		v = h
		goto i
	}
a:
	return
d:
	if i == 1 {
		goto c
	}
	f = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto q
	}
	o = 2
	I = Fn9553(m, f, c+12, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	p = f
	q = o
	r = 0
	goto h
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E
	goto d
q:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	goto c
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 16
	Fn11878(m, 0, 8895041, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x == w {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W&-1008 != 0 {
		goto e
	}
	Fn11215(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto l
r:
	Fn11600(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
m:
	Fn4331(m, b, 0, 9205610, 8752822)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	ac = Fn28015(m, b+32, 9211274)
	a = m.M
	if ac != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	Fn4332(m, b, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto t
o:
	z = 6
	goto p
}
func Fn4628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, q, G, d, H, e, b, I, J, f, K, r, L, k, l int32
	var s, t, u, g, v, h, w, N, n, O, o, P, Q, x, R, S int32
	var T, U, i, p, y, V, W, X, Y, z, j, Z, aa, ab, ac, A int32
	var B, C, D, ad, ae, E, af int32
	F = m.G0
	c = F - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q&-2 != 2 {
		goto h
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto i
	}
	n = b
j:
	if n != 0 {
		goto k
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	Fn9529(m, 2, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
e:
	if q == 2 {
		goto f
	}
	p = l0 + 80
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y != 4 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	j = z
m:
	if j < 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j <= aa {
		A = j
		goto g
	}
	Fn9538(m, 3, 9238067, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, T+16, 0, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
c:
	o = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto o
	}
	x = Fn9547(m, o, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto e
	}
	Fn9530(m, 9, 2, 0, 4, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
i:
	if b == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if f == b {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto p
	}
	u = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == b)
	if g == b {
		h = v
		goto d
	}
	if g != 0 {
		u = g
		goto q
	}
	h = v
d:
	w = h
r:
	if w != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	n = N
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if r == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = L
	l = r - 1
t:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = base.B2i32(s == b)
	if s == b {
		h = t
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto t
	}
	h = t
	goto d
s:
	w = 0
	goto r
o:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	i = Q
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if C == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B-4)))
	E = Fn27206(m, C, ae, i+16, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if E == -1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	A = ac
	goto g
l:
	if y == 1 {
		goto w
	}
	V = Fn9553(m, p, c+12, 3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = Y
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto f
x:
	Fn9530(m, 9, 3, 0, 1, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
n:
	Fn9538(m, 3, 9212670, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
u:
	D = 0
	Fn11878(m, D, 8916811, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, C, b, f, D, d, E, q, r, F, s, e, t, G, H, u int32
	var g, I, J, v, K, L, h, N, O, w, P, Q, i, R, S, j int32
	var T, U, k, l, n, o, p, x, y, z, A, V, W, X, Y, Z int32
	var aa, B, ab, ac, ad int32
	_ = ac
	c = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto g
	}
	d = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E != 6 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != 0 {
		e = s
		goto d
	}
	u = 0
i:
	g = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto j
	}
	v = 2
	K = Fn9553(m, g, b+12, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		k = g
		l = v
		goto e
	}
k:
	if f == 2 {
		goto b
	}
	h = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 4 {
		goto l
	}
	w = 3
	P = Fn9553(m, h, b+8, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		k = h
		l = w
		goto e
	}
m:
	if f != 4 {
		goto b
	}
	i = l0 + 96
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if R == 4 {
		goto n
	}
	j = 4
	T = Fn9553(m, i, b+j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	k = i
	l = j
e:
	n = k
	o = l
	p = 0
f:
	x = n
	y = o
	z = p
	A = 9
o:
	Fn9530(m, A, y, 0, z, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	W = Fn8909(m, u+16, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y&24576 != 0 {
		goto q
	}
r:
	ac = 25711524
	*(*int32)(unsafe.Add(a, _consts[14])) = 52
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[15])) = ad
	goto c
g:
	Fn9529(m, 2, 4)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		x = c
		y = c
		z = c
		A = 1
		goto o
	}
a:
	return
d:
	t = 16
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = Fn28022(m, e+t)
	a = m.M
	if G == H {
		u = e
		goto i
	}
	n = d
	o = 1
	p = t
	goto f
h:
	q = 1
	r = Fn9547(m, d, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto d
	}
	n = d
	o = q
	p = 16
	goto f
j:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	goto m
n:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto s
	}
	B = 0
	Fn8929(m, B, 2, 8941958, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
s:
	Fn9538(m, 3, 8551885, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, v, b, e, w, x, y, z, A, B, i, j, C, f, D, E int32
	var k, F, G, g, H, l, n, I, J, o, p, q, r, s, t, K int32
	var L, c, d, N, O, P, Q, R, S, T, U, V, W, u int32
	var X int64
	h = 0
	v = m.G0
	b = v - 32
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto f
	}
	k = 1
	F = Fn9553(m, f, b+12, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		o = f
		p = k
		goto g
	}
h:
	g = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto i
	}
	n = 2
	I = Fn9553(m, g, b+8, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	o = g
	p = n
g:
	q = o
	r = p
	s = 9
k:
	t = 0
	Fn9530(m, s, r, t, t, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if x == 0 {
		goto l
	}
m:
	m.T0[w].(func(*base.Module, int32, int32))(m, b+16, 25547780)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32(B) >> 1)
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	Fn4948(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = 1
		*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(z)
		goto m
	}
a:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < d {
		goto n
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if O == 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, _consts[18]))
	if R == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[V].(func(*base.Module, int32, int32))(m, b+16, 25547780)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	u = d + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_add(base.F64_sub(base.F64_convert_i32_s(c), base.F64_convert_i32_s(d)), float64(1)), base.F64_mul(base.F64_convert_i64_u(int64(uint64(X)>>1)), float64(4.656612873077393e-10))))
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = L
	goto c
e:
	j = 2
	Fn9529(m, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	r = h
	s = i
	goto k
f:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	c = l
	goto c
n:
	Fn9538(m, 2, 9236747, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	Fn4948(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[17])) = uint8(Q)
	goto p
q:
	S = *(*int32)(unsafe.Add(a, _consts[19]))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, 25547780, d, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = T
	goto r
}
func Fn5331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, W, b, X, Y, Z, w, l, x, aa, y, i, z, f, g, ab int32
	var ac, h, A, B, ad, j, C, D, E, n, o, F, ae, G, af, H int32
	var p, I, q, ag, ah, ai, aj, ak, J, K, L, r, s, N, al, O int32
	var am, P, t, Q, u, an, ao, d, e, R, k, v, S, T, U, ap int32
	var aq, ar, as, at, au, av, aw, V int32
	c = 0
	W = m.G0
	b = W - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	Y = Fn9565(m, X, 8994925, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != -1 {
		goto f
	}
	V = -1
g:
	m.G0 = b + 48
	return V
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == 0 {
		k = c
		v = c
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x == 0 {
		k = c
		v = c
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = 0
	i = c
	z = x
	f = aa
	g = c
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ab&4 != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = ac
	A = f + 24
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 0 {
		d = i
		e = g
		goto b
	}
	if h == 0 {
		d = i
		e = g
		goto b
	}
	if B == 10 {
		goto k
	}
	j = f
l:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C == 5 {
		goto m
	}
	J = C
n:
	if J != 10 {
		d = i
		e = g
		goto b
	}
	K = h + 16
	L = 8544701
	if K == L {
		goto o
	}
	r = K
	s = L
	N = 10
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[20]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[20]))))
	if O == P {
		goto q
	}
	u = O - P
d:
	if u != 0 {
		d = i
		e = g
		goto b
	}
	an = Fn11668(m, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = i
	e = an
b:
	R = z - 1
	if R != 0 {
		y = h
		i = d
		z = R
		f = A
		g = e
		goto h
	}
	k = d
	v = e
c:
	S = 1
	T = v & S
	if k != 0 {
		goto r
	}
	U = S
s:
	Fn5445(m, b+24, T+U, 9062793, 11)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5485(m, b+24, aq, ar, l1, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k != 0 {
		goto t
	}
u:
	if T != 0 {
		goto v
	}
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	V = 0
	goto g
i:
	h = y
	A = f + 16
	goto j
k:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	j = ad + 8
	goto l
m:
	D = h + 16
	E = 8456596
	if D == E {
		goto x
	}
	n = D
	o = E
	F = 5
y:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[20]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[20]))))
	if G == H {
		goto z
	}
	q = G - H
e:
	if q == 0 {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	J = ak
	goto n
x:
	q = 0
	goto e
B:
	q = 0
	goto e
z:
	p = 1
	I = F - p
	if I != 0 {
		n = n + p
		o = o + p
		F = I
		goto y
	}
	goto B
A:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ag == 4 {
		goto C
	}
	ai = Fn11642(m, j, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	e = g
	goto b
C:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	d = ah
	e = g
	goto b
o:
	u = 0
	goto d
D:
	u = 0
	goto d
q:
	t = 1
	Q = N - t
	if Q != 0 {
		r = r + t
		s = s + t
		N = Q
		goto p
	}
	goto D
r:
	U = 2
	goto s
t:
	Fn5481(m, b+24, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto u
v:
	Fn5446(m, b+24, 9050932, 10)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038241
	goto w
}
func Fn5411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, u, i, K, L, o, N, v, O, w, c, j, x, e, k, P int32
	var Q, R, f, y, z, A, S, T, B, U, V, C, D, p, W, q int32
	var d, l, E, r, s, F, t, X, g, Y, Z, aa, ab, b, ac, ad int32
	var G, ae, H, af, I, J, ag, n, ah int32
	h = 0
	u = m.G0
	i = u + -64
	m.G0 = i
	Fn5446(m, l0, 9044490, 7)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = Fn9490(m, L<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if v == 0 {
		n = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = h
	c = O
	j = h
	x = v
	e = 65535
	k = h
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P&4 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = Q
	y = R
	z = k
	A = c + 24
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 0 {
		d = j
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+j<<2))) = c
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	B = u + -48
	U = Fn9116(m, B, 40, 8890537, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = B
	D = U
j:
	p = j + 1
	Fn5485(m, l0, C, D, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l3 == 0 {
		d = p
		l = e
		goto c
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if e == 65535 {
		d = p
		l = q
		goto c
	}
	if e != q {
		goto k
	}
	d = p
	l = q
c:
	E = x - 1
	if E != 0 {
		w = f
		c = A
		j = d
		x = E
		e = l
		k = z
		goto f
	}
	r = 0
	if d <= r {
		n = r
		goto b
	}
	s = o
	F = d
l:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if X == 6 {
		goto m
	}
	aa = Fn11655(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	b = aa
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5446(m, l0, b+16, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G&64 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	H = ae - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto d
	}
	if G&128 != 0 {
		goto n
	}
	Fn9443(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	I = F - 1
	if I != 0 {
		s = s + 4
		F = I
		goto l
	}
	n = r
b:
	Fn9443(m, o)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		m.G0 = i - -64
		return n
	}
a:
	return 0
k:
	J = 0
	Fn8929(m, J, 2, 9288360, J)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = -1
	goto b
g:
	f = w
	y = k
	z = k + 1
	A = c + 16
	goto h
i:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = f + 16
	D = T
	goto j
m:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 != 0 {
		b = g
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	b = g
	goto e
n:
	Fn28045(m, b)
	a = m.M
	goto d
}
func Fn5510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, r, s, t, d, u, v, w, c, x, y, z, A, B, C int32
	var f, D, E, F, G, g, H, h, I, J, K, i, L, j, e, N int32
	var O, P, Q, R, S, T, U, k, V, W, X, Y, l, Z, n, aa int32
	var ab, o int32
	var p int64
	_, _ = S, W
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	if l2 < 0 {
		goto g
	}
	s = Fn11261(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	d = Fn5463(m, l0, b+20)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	v = Fn5461(m, l0, b+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto h
	}
i:
	Fn9443(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Y == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = Z - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	o = -1
j:
	m.G0 = b + 48
	return o
c:
	o = 0
	goto j
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+158)))
	if r != 1 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
a:
	return 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9598(m, l1, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn11264(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if l3 == -559038242 {
		goto l
	}
	if c == 0 {
		goto e
	}
	j = c
m:
	e = Fn5463(m, l0, b+28)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l0, e, P, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = Fn11309(m, R, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	k = j - 1
	if k != 0 {
		j = k
		goto m
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = Fn11308(m, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= c {
		goto k
	}
	goto i
l:
	if c != 0 {
		goto o
	}
p:
	Fn5511(m, b, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
o:
	f = c
q:
	D = Fn5461(m, l0, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 <= D {
		goto r
	}
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if G == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = H - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
t:
	Fn5462(m, l0, b, 2, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = f - 1
	if i != 0 {
		f = i
		goto q
	}
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if F == 2 {
		goto t
	}
	goto s
n:
	Fn9593(m, b, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, t, b, j, c, u, v, w, i, g, x, h, y, z, A, B int32
	var C, D, E, k, l, F, G, H, I, J, K, L, N, O, P, Q int32
	var n, R, o, S, T, p, q, U, r, V, W, X, Y, Z, aa, d int32
	var s, e int32
	_ = Z
	f = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if l2 <= f {
		e = f
		goto c
	}
	j = l2
	c = f
e:
	u = Fn5456(m, l0, b+8, b+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch w - 36 {
	case 0:
		goto f
	default:
	case 6:
		goto g
	case 22:
		goto h
	}
d:
	p = -1
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		e = p
		goto c
	}
	Fn9443(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = p
c:
	m.G0 = b + 32
	return e
i:
	e = 0
	goto c
b:
	s = j - 1
	if s != 0 {
		j = s
		c = d
		goto e
	}
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn11308(m, Y, b+16)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		d = c
		goto b
	}
a:
	return 0
g:
	K = Fn11261(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = Fn5531(m, l0, b+16, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto j
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if Q == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	o = R - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	I = Fn11852(m, b+12, 0, 8890537, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = Fn5457(m, l0, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto m
	}
	if h != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	d = i
	goto b
m:
	if h == 0 {
		goto o
	}
	Fn9578(m, l1, h, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c
	goto b
o:
	e = -1
	goto c
n:
	Fn9583(m, l1, h, c, g, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c
	goto b
l:
	Fn9577(m, l1, l, c, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c
	goto b
k:
	Fn9584(m, l1, r, c, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c
	goto b
}
func Fn5588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, c, g, N, i, O, P, r, s, Q, R, t, aE, u, aF, aG int32
	var aH, b, d, aI, aJ, S, v, w, j, aK, T, h, U, e, aL, V int32
	var W, k, X, x, y, aM, aN, Y, l, Z, aO, z, aa, ab, ac, ad int32
	var A, aP, ae, aQ, af, n, ag, B, C, aR, aS, ah, o, ai, aT, D int32
	var aj, ak, al, am, E, aU, an, aV, ao, ap, F, aq, G, H, aW, ar int32
	var p, as, at, I, aX, aY, J, au, av, K, aZ, aw, a0, f, ax, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, ay, a9, ba, bb, bc, bd, L, be, az int32
	var bf, bg, bh, aA, aB, bi, aC, bj, q int32
	aD = m.G0
	c = aD - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = -1
	i = l1 + 16
	O = Fn28022(m, i)
	a = m.M
	if uint32(O-257) < 4294967040 {
		t = N
		goto f
	}
	P = O
	r = i
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((s&223-65)&255) < 26 {
		goto d
	}
	if uint32((s-48)&255) < 10 {
		goto d
	}
	if s&254 == 44 {
		goto d
	}
	t = -1
f:
	if t == -1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+108))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	b = u + aH
	d = Fn9490(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+108))
	v = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if v != 0 {
		goto j
	}
k:
	if u != 0 {
		goto l
	}
m:
	w = 0
	if b <= w {
		h = w
		goto g
	}
	j = w
n:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	if aK == 123 {
		h = j
		goto g
	}
	T = j + 1
	if b != T {
		j = T
		goto n
	}
o:
	if b <= 0 {
		goto p
	}
	W = 0
	if b != 1 {
		goto q
	}
	ad = d
	A = W
r:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = 8
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32((aP^int32(uint32(A&65280)>>(uint(ae)%32)))<<1)+uint32(_consts[21]))))
	f = aQ ^ A<<(uint(ae)%32)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	ax = 0
	a1 = Fn5476(m, ax, ax, c+28, 9038984, 8580701, c+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = Fn5932(m, g, base.I32_extend16_s(f&16383), a5, a1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if 0 <= a6 {
		goto s
	}
t:
	ay = 0
	Fn8929(m, ay, 8, 8839801, ay)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn9443(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	q = -1
e:
	m.G0 = c + 32
	return q
u:
	t = 0
	goto f
d:
	Q = 1
	R = P - Q
	if R != 0 {
		P = R
		r = r + Q
		goto h
	}
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn8929(m, 0, 8, 8569898, c)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		q = N
		goto e
	}
a:
	return 0
j:
	base.MemoryCopy(m, d, S+16, v)
	goto k
l:
	base.MemoryCopy(m, d+v, i, u)
	goto m
v:
	if e <= 0 {
		goto w
	}
	ao = d + h
	ap = 0
	if e != 1 {
		goto x
	}
	av = ao
	K = ap
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	aw = 8
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32((aZ^int32(uint32(K&65280)>>(uint(aw)%32)))<<1)+uint32(_consts[21]))))
	f = a0 ^ K<<(uint(aw)%32)
	goto b
c:
	if b <= 0 {
		goto z
	}
	af = 0
	if b != 1 {
		goto A
	}
	am = d
	E = af
B:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = 8
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((aU^int32(uint32(E&65280)>>(uint(an)%32)))<<1)+uint32(_consts[21]))))
	f = aV ^ E<<(uint(an)%32)
	goto b
C:
	if h^-1+b == e {
		goto c
	}
	if e != 0 {
		goto v
	}
	goto c
g:
	if b == h {
		goto o
	}
	U = h + 1
	if b <= U {
		goto c
	}
	e = 0
D:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d+U)))))
	if aL == 125 {
		goto C
	}
	V = e + 1
	if h^-1+b != V {
		e = V
		goto D
	}
	goto c
p:
	f = 0
	goto b
q:
	k = d
	X = b & 2147483646
	x = W
E:
	y = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k+y))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Y = 65280
	l = 8
	Z = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32(x&Y)>>(uint(l)%32)))<<(uint(y)%32))+uint32(_consts[21]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32((aM^int32(uint32((Z^x<<(uint(l)%32))&Y)>>(uint(l)%32)))<<(uint(y)%32))+uint32(_consts[21]))))
	z = aO ^ Z<<(uint(l)%32)
	aa = 2
	ab = k + aa
	ac = X - aa
	if ac != 0 {
		k = ab
		X = ac
		x = z
		goto E
	}
	if b&1 == 0 {
		f = z
		goto b
	}
	ad = ab
	A = z
	goto r
z:
	f = 0
	goto b
A:
	n = d
	ag = b & 2147483646
	B = af
F:
	C = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ah = 65280
	o = 8
	ai = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32(B&ah)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[21]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32((aR^int32(uint32((ai^B<<(uint(o)%32))&ah)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[21]))))
	D = aT ^ ai<<(uint(o)%32)
	aj = 2
	ak = n + aj
	al = ag - aj
	if al != 0 {
		n = ak
		ag = al
		B = D
		goto F
	}
	if b&1 == 0 {
		f = D
		goto b
	}
	am = ak
	E = D
	goto B
w:
	f = 0
	goto b
x:
	F = ao
	aq = e & 2147483646
	G = ap
G:
	H = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F+H))))
	ar = 65280
	p = 8
	as = int32(*(*uint16)(unsafe.Add(a, uint32((aW^int32(uint32(G&ar)>>(uint(p)%32)))<<(uint(H)%32))+uint32(_consts[21]))))
	at = 2
	I = F + at
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((as^G<<(uint(p)%32))&ar)>>(uint(p)%32))^aX)<<(uint(H)%32))+uint32(_consts[21]))))
	J = aY ^ as<<(uint(p)%32)
	au = aq - at
	if au != 0 {
		F = I
		aq = au
		G = J
		goto G
	}
	if e&1 == 0 {
		f = J
		goto b
	}
	av = I
	K = J
	goto y
H:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn9443(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	L = Fn5911(m, g, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if L == 0 {
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if bg == 0 {
		goto J
	}
	aB = 0
	Fn8929(m, aB, 8, 8799431, aB)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aC = -1
K:
	Fn5910(m, L, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	q = aC
	goto e
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if a8 == 0 {
		goto H
	}
	goto t
I:
	az = 0
	Fn8929(m, az, 8, 8799431, az)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	q = -1
	goto e
J:
	bh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bh != 1 {
		goto L
	}
	aA = 0
M:
	aC = aA
	goto K
L:
	aA = -1
	goto M
}
func Fn5634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, l, o, c, G, f, g, H, p, I, d, J, q, h int32
	var e, i, r, K, L, N, s, O, t, P, u, v, k, Q, R, w int32
	var n, j, x, S, T, U, y, V, z, W, X, Y, A, Z, B, aa int32
	var ab, ac, C, ad, D, ae, af, ag int32
	var ah, ai, aj, ak, al int64
	_ = S
	E = m.G0
	b = E - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(F)+24))
	o = l + 1
	c = Fn9498(m, o, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = Fn28022(m, l0)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	p = g + 16
	if f != 0 {
		goto h
	}
i:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	d = Fn9467(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 103079215104
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	ah = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aj
	if q < l {
		goto j
	}
k:
	S = Fn10036(m, l2, b+16, b, o, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if U == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	z = V - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if Y == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Z - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ac == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ad - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	Fn9443(m, c)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		m.G0 = b + 32
		return
	}
a:
	return
h:
	base.MemoryCopy(m, p, l0, f)
	goto i
j:
	h = c + 16
	e = 0
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if K&4 != 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t+(P|e)<<2)))
	if u == -1 {
		n = r
		goto b
	}
	v = u
n:
	k = v + t
	Q = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if Q != e {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if R != 0 {
		goto f
	}
	j = k
g:
	if j == 0 {
		goto o
	}
	ak = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(h))) = al
p:
	x = e + 1
	if l != x {
		h = h + 16
		e = x
		goto l
	}
	goto k
b:
	j = n
	goto g
m:
	L = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(e) < uint32(L) {
		goto q
	}
r:
	j = 0
	goto g
q:
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = N + e<<4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if O != 0 {
		n = s
		goto b
	}
	goto r
s:
	n = r
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if w != -1 {
		v = w
		goto n
	}
	goto s
o:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	goto p
}
func Fn5648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9029883, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5934(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9084114, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5934(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9029883, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5935(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4221
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5402(m, l0, l1, h, 9038984, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5671(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9109507, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5955(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4230
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5377(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5947(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4232
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5382(m, l0, h, 9062817, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5944(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4234
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9075450, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9075457, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9120149, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9042198, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5316(m, l0, h, 9062748, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5954(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5344(m, l0, h, 9062758, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5402(m, l0, l1, h, 9101119, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9079741, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9079735, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9120135, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5316(m, l0, h, 9108478, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5936(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4236
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5344(m, l0, h, 9108533, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5983(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4237
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9024071, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5316(m, l0, h, 9087178, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5316(m, l0, h, 9087200, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9075497, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9038233, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5942(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4239
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5328(m, l0, h, 9115919, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5957(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5328(m, l0, h, 9115933, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5957(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5328(m, l0, h, 9108485, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5957(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5335(m, l0, h, 9074007, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5949(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4246
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5335(m, l0, h, 9060056, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5949(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4246
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5328(m, l0, h, 9108499, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5957(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5384(m, l0, h, 9067809, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5382(m, l0, h, 9062805, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5944(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4234
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn6271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, c, l, D, E, n, F, G, H, I, o, J int32
	var p, q, K, L, e, r, N, d, s, O, f, P, g, Q, t, R int32
	var S, T, i, U, j, u, V, W, X, k, v, Y, h, Z, aa, w int32
	var ab, ac, ad, x, y int32
	_, _ = S, ac
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if c == 0 {
		goto g
	}
	G = Fn11261(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if I&1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if o == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	p = *(*int32)(unsafe.Add(a, uint32(J+o)))
	if p != 0 {
		goto h
	}
i:
	K = Fn9568(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = N
	s = r * 24
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if O == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if P&64 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if Q != 0 {
		goto k
	}
	t = 25551576
l:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = Fn9574(m, b, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(i-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(i-16))) = f
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(i-12))) = U
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = g
	u = 6
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 == 0 {
		goto m
	}
	k = j
	v = u
n:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = v
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	h = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = h
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = w
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = Fn11309(m, ab, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	x = 24
	y = s - x
	if y != 0 {
		d = d + x
		s = y
		goto j
	}
b:
	m.G0 = b + 16
	return
f:
	Fn9528(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	if l != 0 {
		goto q
	}
r:
	n = 0
	Fn11878(m, n, 8491231, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	if D == E {
		goto b
	}
	goto r
c:
	e = c + 132
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q != 0 {
		e = q
		goto d
	}
	goto i
k:
	t = 25551580
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	k = X
	v = 262
	goto n
o:
	w = u
	goto p
}
func Fn6314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, j, t, u, v, h, g, w, d, c, x, k, y, z, l int32
	var A, B, C, D, f, E, e, F, n, G, H, I, J, i, K, L int32
	var N, O, o, P, p, Q, R, S, T, U, q, V, W, X, Y, r int32
	_ = K
	s = m.G0
	b = s - 32
	m.G0 = b
	j = Fn8017(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if u == 1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	if l1 != 0 {
		goto i
	}
j:
	Fn6315(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8018(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
k:
	m.G0 = b + 32
	return r
a:
	return 0
g:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(v)
	goto h
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8018(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = -1
	goto k
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	q = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	Fn6315(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	h = l0 + l1
	g = l0
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	d = w & 127
	if uint32(h) <= uint32(g+d) {
		goto b
	}
	c = Fn9490(m, d&120+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if d != 0 {
		goto n
	}
o:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z + d + 1
	l = Fn8022(m, b+28)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn8023(m, l, b+24, h, b+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	D = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if D != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[31]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if E != 7 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(F) < 2 {
		goto p
	}
	n = Fn11286(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		i = n
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I - 1
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = J
e:
	K = Fn11293(m, i, c, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	o = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(p) < uint32(h) {
		g = p
		goto m
	}
	goto j
n:
	base.MemoryCopy(m, k, g+1, d)
	goto o
p:
	i = e
	goto e
}
func Fn6328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, t, u, v, w, h, x, b, c, y, k, z, l, A, i int32
	var B, d, e, C, n, D, o, E, F, G, H, I, J, K, j, L int32
	var f, g, N, p, O, q, P int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	t = Fn11261(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	v = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn9577(m, l1, 8820447, 8, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[33]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if x&64 != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = Fn9490(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto d
	}
e:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(z)
	l = c
f:
	Fn9581(m, l1, 8739308, 4, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[34]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if B&64 != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = Fn9490(m, d&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto h
	}
i:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(D)
	o = e
j:
	Fn9581(m, l1, 8675994, 6, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	Fn9579(m, l1, 8806149, 6, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	Fn9579(m, l1, 8921869, 11, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	Fn9579(m, l1, 8401494, 8, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if L&64 != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	g = Fn9490(m, f&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	p = g + 16
	if f != 0 {
		goto l
	}
m:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(O)
	q = g
n:
	Fn9581(m, l1, 8787777, 8, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
b:
	Fn9528(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
c:
	l = h
	goto f
d:
	base.MemoryCopy(m, k, h+16, b)
	goto e
g:
	o = i
	goto j
h:
	base.MemoryCopy(m, n, i+16, d)
	goto i
k:
	q = j
	goto n
l:
	base.MemoryCopy(m, p, j+16, f)
	goto m
}
func Fn6417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, g, I, t, h, u, J, v, j, K, k, L, N, c, d, O int32
	var w, P, x, y, b, z, l, A, n, o, B, Q, C, i, R, S int32
	var T, p, q, U, V, W, r, X, Y, e, f, Z, D, aa, ab, ac int32
	var ad, E, F, s, ae, G int32
	H = m.G0
	g = H - 16
	m.G0 = g
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I != 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t != 0 {
		goto f
	}
g:
	if l2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y == 0 {
		goto e
	}
	b = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = 9213899
	if l == A {
		goto i
	}
	if l == 0 {
		goto j
	}
	n = l
	o = A
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != Q {
		goto l
	}
	C = 1
	if B != 0 {
		n = n + C
		o = o + C
		goto k
	}
	i = 1
d:
	if i == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S != 0 {
		goto m
	}
	p = 9357320
n:
	q = Fn403(m, b, g+15)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = Fn28022(m, p)
	a = m.M
	r = Fn11302(m, V, p, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if Y == 1 {
		goto o
	}
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if ab != 1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[ac].(func(*base.Module, int32))(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E != 0 {
		b = E
		goto h
	}
e:
	if l1 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto b
	}
	s = F
q:
	Fn6417(m, s, 1, l2, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if G != 0 {
		s = G
		goto q
	}
b:
	m.G0 = g + 16
	return
f:
	h = t
r:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v != 0 {
		goto s
	}
	j = 9357320
t:
	K = Fn28022(m, j)
	a = m.M
	k = Fn11302(m, J, j, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N == 1 {
		goto u
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		h = x
		goto r
	}
	goto g
s:
	j = v
	goto t
a:
	return
u:
	c = Fn28022(m, u)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	w = d + 16
	if c != 0 {
		goto w
	}
x:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c+w))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	goto v
w:
	base.MemoryCopy(m, w, u, c)
	goto x
i:
	i = 1
	goto d
j:
	i = 0
	goto d
l:
	i = 0
	goto d
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = T
	goto n
o:
	e = Fn28022(m, q)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	D = f + 16
	if e != 0 {
		goto y
	}
z:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	goto p
y:
	base.MemoryCopy(m, D, q, e)
	goto z
}
func Fn6602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, N, d, O, p, P, b, Q, x, y, R, c, S, z, q, B int32
	var A, C, D, r, T, E, F, U, V, W, X, Y, j, e, Z, s int32
	var aa, ab, ac, G, ad, k, f, ae, t, af, ag, ah, H, ai, l, g int32
	var aj, u, ak, al, am, I, an, n, h, ao, v, ap, aq, ar, J, as int32
	var o, i, at, w, au, av, aw, K, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR int64
	_, _, _ = U, V, W
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 0 {
		goto b
	}
	d = Fn9481(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 5360119185408
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	P = m.G0
	b = P - 3840
	m.G0 = b
	Fn27541(m, b, 32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = 0
	y = base.I32_wrap_i64(int64(32))
	R = m.G0
	c = R - 240
	m.G0 = c
	Fn2148(m, c)
	a = m.M
	S = 7936
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = x
	if y != 0 {
		goto c
	}
d:
	U = Fn27537(m, c, b+3744, 96)
	a = m.M
	m.G0 = c + 240
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	V = Fn27444(m, b+2496, b+96, b+3680)
	a = m.M
	W = Fn27510(m, b - -64, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = m.G0
	j = Y - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + 3744
	e = 0
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+e))) = uint8(s)
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(aa+e+1))) = uint8(s)
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ab+e+2))) = uint8(s)
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ac+e+3))) = uint8(s)
	G = e + 4
	if 96 != G {
		e = G
		goto e
	}
	ad = m.G0
	k = ad - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b + 3680
	f = 0
f:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+f))) = uint8(t)
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(af+f+1))) = uint8(t)
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ag+f+2))) = uint8(t)
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ah+f+3))) = uint8(t)
	H = f + 4
	if 64 != H {
		f = H
		goto f
	}
	base.MemoryCopy(m, d+48, b+2496, int32(1184))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d+1256))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d+1248))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d+1240))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d+1232))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aR
	ai = m.G0
	l = ai - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + 96
	g = 0
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+g))) = uint8(u)
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+g+1))) = uint8(u)
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+g+2))) = uint8(u)
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(am+g+3))) = uint8(u)
	I = g + 4
	if 2400 != I {
		g = I
		goto g
	}
	an = m.G0
	n = an - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + 32
	h = 0
h:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+h))) = uint8(v)
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+h+1))) = uint8(v)
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(aq+h+2))) = uint8(v)
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(ar+h+3))) = uint8(v)
	J = h + 4
	if 32 != J {
		h = J
		goto h
	}
	as = m.G0
	o = as - 16
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	i = 0
i:
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(at+i))) = uint8(w)
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(au+i+1))) = uint8(w)
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(av+i+2))) = uint8(w)
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(aw+i+3))) = uint8(w)
	K = i + 4
	if 32 != K {
		i = K
		goto i
	}
	m.G0 = b + 3840
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1264)) = uint8(ax)
	return
b:
	Fn9528(m)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		return
	}
a:
	return
c:
	z = x
	q = x
j:
	if z == 136 {
		goto k
	}
	A = z
l:
	C = 136 - A
	D = y - q
	if uint32(C) < uint32(D) {
		goto m
	}
	r = D
n:
	Fn27436(m, c, b+q, A, r)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+224))
	E = T + r
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = E
	F = r + q
	if uint32(F) < uint32(y) {
		z = E
		q = F
		goto j
	}
	goto d
k:
	Fn27435(m, c)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = B
	A = B
	goto l
m:
	r = C
	goto n
}
func Fn6650(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, c, E, af, p, ag, ah, F, ai, i, aj, ak, al, am, an, ao int32
	var ap, b, e, G, aq, ar, q, r, as, H, s, I, l, n, at, J int32
	var au, av, K, t, L, u, j, aw, k, ax, ay, az, aA, aB, N, O int32
	var aC, aD, P, aE, Q, R, d, g, aF, S, aG, v, w, aH, T, aI int32
	var x, y, aJ, U, f, V, aK, aL, z, A, aM, W, B, C, aN, X int32
	var h, Y, Z, D, aa, ab, ac, aO, aP, aQ, aR, aS, aT, aU, aV, o int32
	var aW, aX, ad, aY, aZ, a0, a1 int32
	_, _, _, _ = aq, aP, aT, a0
	ae = m.G0
	c = ae - 32
	m.G0 = c
	if l0 == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	if E == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = 0
	Fn10039(m, E, l1, af, p, 1, l2, p, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
g:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1-28))))
	if ah != 0 {
		goto l
	}
	i = l1 - 56
	aj = Fn6641(m, c+20, i, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto m
	}
	ao = Fn6640(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e != 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = Fn11319(m, b, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		goto b
	}
a:
	return
l:
	F = 0
	Fn11878(m, F, 8905544, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
m:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	Fn11879(m, am, l2, 5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G == 0 {
		goto o
	}
	q = G
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(r+(as|q)<<2)))
	if H == -1 {
		goto q
	}
	s = H + r
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I == e {
		u = s
		goto h
	}
	l = s
	n = I
r:
	at = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if at != q {
		goto e
	}
	if n == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != au {
		goto e
	}
	av = Fn28009(m, n+16, e+16, J)
	a = m.M
	if av == 0 {
		u = l
		goto h
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if K == -1 {
		goto s
	}
	t = K + r
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if L != e {
		l = t
		n = L
		goto r
	}
	u = t
h:
	j = u
i:
	if j == 0 {
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aw == 12 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = Fn11316(m, b, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aV != 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aW&64 != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = aX - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto b
	}
	Fn9443(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
o:
	aq = Fn11774(m, e)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = ar
	goto p
q:
	j = 0
	goto i
s:
	j = 0
	goto i
t:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ax == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB | 32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	N = l1 - 36
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto u
	}
	P = O
v:
	aE = *(*int32)(unsafe.Add(a, _consts[40]))
	Q = 4
	R = aE + P*12 + Q
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = aF & Q
	if S != 0 {
		goto w
	}
	if uint32(d) <= uint32(g) {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = g
	y = aI + g*24 + 8
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aJ != 0 {
		f = x
		goto j
	}
	U = x + 1
	if d != U {
		x = U
		y = y + 24
		goto x
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l1-32)))
	if Y&33554432 != 0 {
		goto y
	}
	ab = l1
	ac = Y
z:
	if ac&16777216 == 0 {
		goto A
	}
k:
	aP = Fn6652(m, i, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
B:
	Fn11805(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto f
u:
	Fn6651(m, b, i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	P = aD
	goto v
j:
	if uint32(d) <= uint32(f) {
		goto c
	}
	V = d - 1
	if S != 0 {
		goto C
	}
	if f == V {
		h = d
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = aL + f*24 + 32
	C = f + 1
D:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aN == 0 {
		goto E
	}
	h = C
d:
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	goto c
w:
	if uint32(d) <= uint32(g) {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = g
	w = aG + g<<4 + 8
F:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aH != 0 {
		f = v
		goto j
	}
	T = v + 1
	if d != T {
		v = T
		w = w + 16
		goto F
	}
	goto c
G:
	z = aK + f<<4 + 24
	A = f + 1
H:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aM == 0 {
		goto I
	}
	h = A
	goto d
C:
	if f == V {
		h = d
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto G
I:
	W = A + 1
	if W != d {
		z = z + 16
		A = W
		goto H
	}
	h = d
	goto d
E:
	X = C + 1
	if X != d {
		B = B + 24
		C = X
		goto D
	}
	h = d
	goto d
y:
	Z = i
J:
	D = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(D-32)))
	if aa&33554432 != 0 {
		Z = D - 56
		goto J
	}
	ab = D
	ac = aa
	goto z
A:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab-48))))
	if aO != 8 {
		goto B
	}
	goto k
	goto k
}
func Fn6779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, w, x, y, z, A, B, C, D, E, e, F, G, k, H int32
	var I, J, h, K, L, N, l, O, i, P, Q, R, S, T, U, j int32
	var n, o, V, p, q, W, X, Y, r, b, Z, aa, f, ab, ac, ad int32
	var ae, af, s, ag, t, ah, ai, g, aj, ak, al, am, u, an, ao, d int32
	_ = P
	v = m.G0
	c = v - 32
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if w&8 != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, _consts[41]))
	if D != E {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	u = 0
	an = Fn6777(m, l1, 1, base.B2i32(am != u), u)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	d = an
c:
	m.G0 = c + 32
	return d
g:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l1)+108)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(l1)+109)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	A = Fn6788(m, l1, x, y, z, 0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		d = A
		goto c
	}
b:
	return 0
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if e != 0 {
		goto i
	}
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if I != 0 {
		goto k
	}
l:
	h = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	L = Fn9242(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		d = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+16))
	i = 0
	P = Fn11440(m, l, O, l1+104, 8819713, 14, c+16, i, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch R {
	case 0:
		d = h
		goto c
	default:
	case 6:
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	j = c + 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if n == 10 {
		goto n
	}
	p = j
	q = n
o:
	switch q&255 - 2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8, 9, 13, 15:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 14:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	default:
		r = 8710982
	}
E:
	b = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	Fn11880(m, 8921567, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	Fn11805(m, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	d = h
	goto c
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	k = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto d
	}
	Fn9443(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	goto j
k:
	Fn11805(m, l1+56)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto l
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if f == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = ad + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ae&64 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	s = af - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto e
	}
	Fn9443(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
e:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = t
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if ah == t {
		goto f
	}
G:
	Fn11805(m, l1+56)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aj&64 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = g
	Fn11805(m, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = 0
	goto c
C:
	r = 8705109
	goto E
q:
	b = 8780740
	goto a
p:
	b = 8800673
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b = 8493992
	goto a
B:
	b = 8896023
	goto a
A:
	b = 8891287
	goto a
u:
	b = 8414685
	goto a
z:
	b = 8839066
	goto a
y:
	b = 8839331
	goto a
w:
	b = 8869551
	goto a
t:
	b = 8758555
	goto a
s:
	b = 8494133
	goto a
r:
	b = 8459864
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b = Y + 16
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = V
	goto o
F:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if ab == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = ac + 1
	goto G
H:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak + 1
	goto I
}
func Fn6861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, D, E, F, o, G, j, H, e, g, I, p, k, q, r int32
	var s, t, u, b, c, v, w, J, K, h, x, i, y, L, z, N int32
	var l, O, n, A, P, B, C, Q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn11544(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto d
	}
	o = d - 16
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != 0 {
		goto b
	}
	j = d - 8
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= H {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if 0 < e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	*(*int32)(unsafe.Add(a, uint32(d-12))) = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if w != 0 {
		goto f
	}
g:
	Fn11323(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	return
a:
	return
d:
	Fn9528(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	g = Fn9504(m, e, 16, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-12))) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = e & 7
	if p != 0 {
		goto h
	}
	u = g
i:
	if uint32((e-1)&268435455) < 7 {
		goto c
	}
	b = u
j:
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b+120))) = c
	*(*int32)(unsafe.Add(a, uint32(b+104))) = c
	*(*int32)(unsafe.Add(a, uint32(b+88))) = c
	*(*int32)(unsafe.Add(a, uint32(b+72))) = c
	*(*int32)(unsafe.Add(a, uint32(b+56))) = c
	*(*int32)(unsafe.Add(a, uint32(b+40))) = c
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	v = b + 128
	if v != g+e<<4 {
		b = v
		goto j
	}
	goto c
h:
	k = g
	q = p
k:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = r
	s = k + 16
	t = q - r
	if t != 0 {
		k = s
		q = t
		goto k
	}
	u = s
	goto i
f:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = K
	x = w
	i = 0
l:
	y = h + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if L != 0 {
		goto m
	}
	B = i
n:
	C = x - 1
	if C != 0 {
		h = h + (J<<1&8 ^ 24)
		x = C
		i = B
		goto l
	}
	goto g
m:
	z = 4
	N = *(*int32)(unsafe.Add(a, uint32(h+z)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(d-12)))
	n = O + i<<(uint(z)%32)
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if A&65280 != 0 {
		goto o
	}
p:
	B = i + 1
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	goto p
}
func Fn6927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, P, b, p, Q, q, R, r, S, s, t, u, v, T, d, j int32
	var U, w, x, V, W, X, c, Y, Z, aa, y, ab, ac, e, ad, ae int32
	var af, z, ag, A, ah, B, C, h, ai, aj, D, k, f, ak, al, am int32
	var E, an, ao, ap, aq, ar, as, at, F, au, av, l, G, aw, ax, ay int32
	var H, az, I, aA, J, K, i, aB, aC, L, n, g, aD, aE, aF, N int32
	var aG, aH, aI, aJ, aK, aL, aM, O, aN, aO, aP, aQ, aR, aS, aT int32
	_, _, _, _, _, _, _ = W, ab, an, au, aG, aN, aS
	o = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	p = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != p {
		goto i
	}
	r = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 7 {
		goto j
	}
	s = 9
	t = r
	u = 6
	v = 1
k:
	Fn9530(m, s, v, 0, u, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = d - 16
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if w&1 != 0 {
		goto l
	}
	if w&2 == 0 {
		goto m
	}
	x = 9224885
n:
	V = *(*int32)(unsafe.Add(a, _consts[42]))
	W = Fn9987(m, V, x, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
i:
	q = 1
	Fn9529(m, q, q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		s = p
		t = o
		u = o
		v = 0
		goto k
	}
a:
	return
m:
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y != 2 {
		goto o
	}
	e = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad&4 != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+(ah|e)<<2)))
	if B == -1 {
		k = e
		goto c
	}
	C = B
q:
	h = C + A
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ai != e {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aj != 0 {
		goto e
	}
	f = h
f:
	if f != 0 {
		goto r
	}
s:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	E = 0
	an = Fn10008(m, E, E, 8492287, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	x = 9224305
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	y = 0
	ab = Fn10008(m, y, y, 8492287, b - -64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
t:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9573(m, d, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[27]))
	if ar != 0 {
		goto u
	}
	l = 1
	G = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aw&4 != 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+(aA|l)<<2)))
	if J == -1 {
		n = G
		goto d
	}
	K = J
w:
	i = K + I
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aB != l {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aC != 0 {
		goto g
	}
	g = i
h:
	if g != 0 {
		goto x
	}
y:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	N = 0
	aG = Fn10008(m, N, N, 8492287, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
c:
	f = k
	goto f
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) < uint32(ae) {
		goto z
	}
A:
	f = 0
	goto f
z:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = af + 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ag != 0 {
		k = z
		goto c
	}
	goto A
B:
	k = e
	goto c
e:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D != -1 {
		C = D
		goto q
	}
	goto B
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 7 {
		goto t
	}
	goto s
u:
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	F = 0
	au = Fn10008(m, F, F, 8492287, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
C:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = Fn6925(m, aI, j, l0+16, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+20)))
	if aQ&1 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[42]))
	aS = Fn9987(m, aR, 9224305, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
d:
	g = n
	goto h
v:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(l) < uint32(ax) {
		goto E
	}
F:
	g = 0
	goto h
E:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = ay + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if az != 0 {
		n = H
		goto d
	}
	goto F
G:
	n = G
	goto d
g:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L != -1 {
		K = L
		goto w
	}
	goto G
x:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aD == 7 {
		goto C
	}
	goto y
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	O = 0
	aN = Fn10008(m, O, O, 8492287, b+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, N, s, e, t, u, b, v, g, w, x, h, i, f, y int32
	var z, A, c, B, q, O, C, D, P, E, Q, R, F, S, G, T int32
	var U, H, V, W, j, I, J, r, K, k, l, p, L, X, n, Y int32
	o = 0
	d = Fn9490(m, l1&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if l1 == s {
		n = o
		goto a
	}
	t = l0
	u = l1
	b = o
	v = o
	g = o
h:
	w = t
	x = u
	h = v
i:
	i = w
	f = 1 - x
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if y == 61 {
		goto k
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[43]))))
	if l2 == 0 {
		goto l
	}
	if c == -1 {
		goto e
	}
	if c == -2 {
		goto b
	}
	B = 0
	if h == B {
		q = B
		goto f
	}
b:
	Fn9443(m, d)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return 0
	}
g:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(Y)
	return d
c:
	if p&3 == 1 {
		goto m
	}
	L = 0
n:
	if L != 0 {
		goto b
	}
	if l2 == 0 {
		n = k
		goto a
	}
	if l == 0 {
		n = k
		goto a
	}
	if 2 < uint32(l) {
		goto b
	}
	if (l+p)&3 == 0 {
		n = k
		goto a
	}
	goto b
o:
	k = b
	l = h
	p = g
	goto c
k:
	z = 1
	A = h + z
	if f != 0 {
		w = i + z
		x = 0 - f
		h = A
		goto i
	}
	k = b
	l = A
	p = g
	goto c
e:
	r = 1
	K = f + r
	if K != r {
		i = i + r
		f = K
		goto j
	}
	goto o
f:
	switch g&3 - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	O = c << 2
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(O)
	j = b
d:
	I = 1
	J = g + I
	if f != 0 {
		t = i + I
		u = 0 - f
		b = j
		v = q
		g = J
		goto h
	}
	k = j
	l = q
	p = J
	goto c
s:
	q = h
	goto f
l:
	if 0 <= c {
		goto s
	}
	goto e
r:
	H = b + e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	W = V | c
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(W)
	j = b + 1
	goto d
q:
	F = b + 1
	S = c << 6
	*(*uint8)(unsafe.Add(a, uint32(e+F))) = uint8(S)
	G = b + e
	T = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	U = T | int32(uint32(c)>>2)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(U)
	j = F
	goto d
p:
	C = b + 1
	D = 4
	P = c << (uint(D) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(P)
	E = b + e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	R = Q | int32(uint32(c)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(R)
	j = C
	goto d
m:
	L = l2
	goto n
}
func Fn7316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, K, b, j, L, g, N, k, O, P, l, u, v, Q, R, w int32
	var x, S, T, U, y, V, W, z, X, e, n, Y, Z, o, aa, ab int32
	var A, B, c, d, ac, C, ad, p, q, D, E, F, h, G, i, H int32
	var ae, af, ag, f, I, ah, ai, r, s, J, aj, ak, al int32
	var am, an int64
	t = 0
	K = m.G0
	b = K - 96
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	if j == t {
		goto g
	}
	k = l0 + 48
	O = Fn9633(m, k, b+32, b+12, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto h
	}
	Fn9628(m, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = j - 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if w != 0 {
		goto i
	}
	x = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if S&8 != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y != 0 {
		goto l
	}
m:
	z = 0
	Fn11878(m, z, 8777204, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
g:
	Fn9529(m, 1, -1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l != 0 {
		goto n
	}
	u = 9
o:
	if l != 0 {
		goto p
	}
	v = 12
q:
	Fn9530(m, u, 1, l, v, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	u = 2
	goto o
p:
	v = 0
	goto q
i:
	x = l0 - -64
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9530(m, 10, j, T, 0, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	if l0 == 0 {
		goto d
	}
	e = l0
s:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if Y == 8 {
		goto t
	}
	if n != 0 {
		B = n
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto v
	}
w:
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if A != 0 {
		e = A
		goto s
	}
d:
	B = 0
u:
	c = B
x:
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto e
	}
	if c != d {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
e:
	ae = Fn10037(m, b+32, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	switch ag {
	case 0:
		goto b
	default:
	case 10:
		goto A
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	an = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = an
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(y)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if W != 0 {
		goto r
	}
	goto m
t:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c = Z
	goto x
v:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa != 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ab != 0 {
		goto d
	}
	goto w
y:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ac&1 != 0 {
		goto B
	}
	F = c
C:
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(h == d)
	if h == d {
		i = G
		goto f
	}
	if h != 0 {
		F = h
		goto C
	}
	i = G
f:
	H = i
D:
	if H == 0 {
		goto e
	}
	goto z
B:
	C = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if C == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+288))
	p = ad
	q = C - 1
F:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(D == d)
	if D == d {
		i = E
		goto f
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto F
	}
	i = E
	goto f
E:
	H = 0
	goto D
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I - 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	J = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	if J&65280 == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
	goto c
G:
	am = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	Fn9486(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, K, g, L, q, r, N, s, h, t, O, P, u, o, Q int32
	var R, v, w, S, x, y, z, A, B, C, T, f, D, E, F, G int32
	var b, c, d, e, U, V, W, X, Y, i, Z, H, I, aa, j, p int32
	var J, k, ab, ac, ad, ae, af int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 6 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		h = s
		goto e
	}
	u = 0
j:
	o = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 6 {
		goto k
	}
	v = 2
	w = Fn9547(m, o, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w != 0 {
		x = w
		goto f
	}
	b = o
	c = 9
	d = 4
	e = v
b:
	Fn9530(m, c, e, 0, d, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
c:
	J = 16
	k = Fn9269(m, u+J, x+J, p|8, 0, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9214(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(k)+64)))
	af = ae | 16
	*(*uint16)(unsafe.Add(a, uint32(k)+64)) = uint16(af)
	return
d:
	Fn9213(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	if H != 0 {
		j = H
		p = i
		goto c
	}
	I = Fn9271(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = I
	j = I
	p = i
	goto c
m:
	Fn9213(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[45]))
	X = Fn11511(m, E, 8435396, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = X
	p = f
	goto c
h:
	Fn9529(m, 2, 4)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = l
		c = 1
		d = l
		e = l
		goto b
	}
a:
	return
e:
	t = 16
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = Fn28022(m, h+t)
	a = m.M
	if O == P {
		u = h
		goto j
	}
	b = g
	c = 9
	d = t
	e = 1
	goto b
i:
	q = 1
	r = Fn9547(m, g, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		h = r
		goto e
	}
	b = g
	c = 9
	d = 16
	e = q
	goto b
f:
	if n == 2 {
		goto n
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y == 3 {
		f = 1
		goto g
	}
	z = 2
	if y != z {
		goto o
	}
	f = 0
g:
	D = 4
	if n != D {
		i = f
		goto d
	}
	E = l0 + 96
	F = 9
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if G == F {
		goto m
	}
	if G == 1 {
		i = f
		goto d
	}
	b = E
	c = F
	d = 15
	e = D
	goto b
k:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	x = R
	goto f
n:
	i = 0
	goto d
o:
	A = 3
	B = l0 + 80
	C = Fn9550(m, B, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if C != 2 {
		f = base.B2i32(C != 0)
		goto g
	}
	b = B
	c = 9
	d = z
	e = A
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, q, F, G, H, b, I, r, c, J, d, s, K, t, u, L int32
	var N, v, w, l, x, n, y, z, A, B, O, C, D, o, E, e int32
	var f, p, P, Q, R, S, T, U, V, W, X, g, h, i, j, Y int32
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 2 {
		goto e
	}
	b = q
f:
	if uint32(b-5) <= 4294967292 {
		goto g
	}
	r = l0 + 48
	c = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != c {
		goto h
	}
	d = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s != 6 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	v = N
j:
	w = v
	l = 0
k:
	if b == 2 {
		goto l
	}
	n = l0 + 80
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 6 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == 0 {
		o = y
		goto c
	}
	D = C
n:
	o = D + 16
c:
	if b == 4 {
		goto o
	}
	E = 0
p:
	e = o
	f = E
q:
	p = Fn7799(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p == 0 {
		goto r
	}
	if l != 0 {
		goto s
	}
	if e == 0 {
		goto t
	}
	if f == 0 {
		goto u
	}
	Fn9273(m, p, w+16, e, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
d:
	return
b:
	Fn9530(m, j, i, 0, g, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
e:
	Fn11872(m, 8192, 8946512, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[27]))
	if G != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = H
	goto f
a:
	return
g:
	Fn9529(m, 2, 4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = 0
	h = k
	i = k
	j = 1
	goto b
h:
	g = 14
	h = r
	i = 1
	j = c
	goto b
i:
	if s == 7 {
		goto v
	}
	t = 2
	u = Fn9547(m, d, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u != 0 {
		v = u
		goto j
	}
	g = 26
	h = d
	i = t
	j = c
	goto b
v:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	w = k
	l = K
	goto k
l:
	x = 0
	e = x
	f = x
	goto q
m:
	if z == 1 {
		o = y
		goto c
	}
	A = 3
	B = Fn9547(m, n, A)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if B != 0 {
		D = B
		goto n
	}
	g = 5
	h = n
	i = A
	j = c
	goto b
o:
	E = l0 + 96
	goto p
r:
	Fn9537(m, 1, 8433668, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
s:
	if e != 0 {
		goto w
	}
	if f != 0 {
		goto x
	}
	T = Fn7801(m, p, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
w:
	Fn9538(m, 3, 8414062, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
x:
	Fn9538(m, 4, 8414126, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
t:
	Fn9538(m, 3, 8757628, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
u:
	Fn9538(m, 4, 8757694, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
}
func Fn7975(m *base.Module, l0 int32) {
	a := m.M
	var g, b, w, x, l, y, h, n, i, c, z, A, o, B, p, d int32
	var C, D, q, E, r, j, e, F, G, s, H, t, k, f, I, J int32
	var u, K, v int32
	if l0 != 0 {
		goto g
	}
	g = 944
h:
	b = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	if b != 0 {
		goto i
	}
j:
	if l0 != 0 {
		goto k
	}
	h = 912
l:
	if l0 != 0 {
		goto m
	}
	n = 25554876
n:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if l0 != 0 {
		goto o
	}
	i = 936
p:
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	if c != 0 {
		goto q
	}
r:
	if l0 != 0 {
		goto s
	}
	p = 25554868
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	if d != 0 {
		goto u
	}
v:
	if l0 != 0 {
		goto w
	}
	r = 25554844
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if l0 != 0 {
		goto y
	}
	j = 920
z:
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	if e != 0 {
		goto A
	}
B:
	if l0 != 0 {
		goto C
	}
	t = 25554852
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if l0 != 0 {
		goto E
	}
	k = 984
F:
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	if f != 0 {
		goto G
	}
H:
	if l0 != 0 {
		goto I
	}
	v = 25554916
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	return
g:
	g = 808
	goto h
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46]))) = 0
	goto j
a:
	return
k:
	h = 776
	goto l
m:
	n = 25554740
	goto n
o:
	i = 800
	goto p
q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))) = 0
	goto r
s:
	p = 25554732
	goto t
u:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto d
	}
	Fn9443(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46]))) = 0
	goto v
w:
	r = 25554708
	goto x
y:
	j = 784
	goto z
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&64 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	s = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto e
	}
	Fn9443(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))) = 0
	goto B
C:
	t = 25554716
	goto D
E:
	k = 848
	goto F
G:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if I&64 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	u = J - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto f
	}
	Fn9443(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46]))) = 0
	goto H
I:
	v = 25554780
	goto J
}
func Fn8007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, o, F, p, q, G, H, e, I, J, K, L, r, s int32
	var t, u, f, g, N, O, v, w, P, h, i, j, k, Q, l, c int32
	var R, S, T, U, V, n, x, W, d, X, Y, Z, aa, ab, ac, ad int32
	var y, ae, af, z, ag, A, ah, ai, aj, ak, B, al, am, an, C, ao int32
	var ap, aq int32
	_ = ac
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 2 {
		goto e
	}
	q = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 9 {
		goto f
	}
g:
	r = 1
	s = *(*int32)(unsafe.Add(a, _consts[27]))
	if s != 0 {
		goto h
	}
	t = 9
i:
	if s != 0 {
		goto j
	}
	u = 14
k:
	h = r
	i = t
	j = q
	k = u
b:
	Fn9530(m, i, h, 0, k, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+64)))
	if R&1 != 0 {
		goto m
	}
	U = Fn9490(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = U
n:
	if c != 0 {
		goto o
	}
p:
	x = 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g)+64)))
	d = Fn9149(m, g, n, c, x, W&x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	Z = Fn11508(m, d, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	ab = *(*int32)(unsafe.Add(a, _consts[48]))
	ac = Fn9574(m, l1, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Fn9651(m, ae, y, 8484010, 6, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ag - 1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn9658(m, ah, A, 8999763, 4, ai, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(B)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn9655(m, al, B, 8686770, 7, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn9655(m, ao, C, 8738217, 10, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto l
e:
	o = 2
	Fn9529(m, o, o)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		p = 0
		h = p
		i = 1
		j = 0
		k = p
		goto b
	}
a:
	return
d:
	f = l0 - -64
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 6 {
		goto q
	}
	v = 2
	w = Fn9547(m, f, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto c
	}
	h = v
	i = 9
	j = f
	k = 4
	goto b
f:
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H == I {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[50]))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == K {
		goto d
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	t = r
	goto i
j:
	u = 0
	goto k
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	l = O
	goto c
m:
	S = Fn9441(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = S
	goto n
o:
	base.MemoryCopy(m, n, l+16, c)
	goto p
}
func Fn8059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, r, j, ar, as, s, w, at, t, au, av, aw, ax, ay, az, aA int32
	var aB, aC, be, c, aD, aE, aF, bf, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var d, x, y, z, A, B, C, D, E, aO, F, e, f, b, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, n, bg int32
	var bh, X, aP, Y, aQ, o, Z, u, aa, p, ab, aR, ac, k, ad, v int32
	var ae, aS, af, l, ag, q, ah, bi, bj, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ai, h int32
	var i, g, aj, ak, al, am, an, ao, ap int32
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = aq + r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(j) < uint32(aq) {
		as = ar + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
		s = as
	} else {
		s = ar
	}
	w = l0 + 44
	at = 56
	if uint32(r) < uint32(at) {
		t = at
	} else {
		t = 120
	}
	au = t - r
	if au != 0 {
		base.MemoryCopy(m, w+r, int32(23090320), au)
	} else {
	}
	av = w + t
	aw = 5
	ax = 65280
	ay = 11
	az = 16711680
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = int32(uint32(j)>>21)&255 | (int32(uint32(j)>>(uint(aw)%32))&ax | (j<<(uint(ay)%32)&az | j<<27))
	aA = s << 3
	aB = 24
	*(*int32)(unsafe.Add(a, uint32(av))) = int32(uint32(s)>>(uint(aw)%32))&ax | (s<<(uint(ay)%32)&az | (aA|int32(uint32(j)>>29))<<(uint(aB)%32)) | int32(uint32(aA)>>(uint(aB)%32))
	aC = t + 8
	be = m.G0
	c = be - 256
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = aD + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aE
	aF = int32(uint32(aC) >> 2)
	if uint32(aE) < uint32(aD) {
		bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bf + 1
	} else {
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF != 0 {
		d = w
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		C = aL
		D = aM
		E = aN
		aO = aF
		for {
			F = *(*int32)(unsafe.Add(a, uint32(d)))
			e = 16
			f = -16711936
			b = 8
			*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((F^base.I32_rotr(F, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(F, b)
			G = *(*int32)(unsafe.Add(a, uint32(d)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((G^base.I32_rotr(G, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(G, b)
			H = *(*int32)(unsafe.Add(a, uint32(d)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((H^base.I32_rotr(H, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(H, b)
			I = *(*int32)(unsafe.Add(a, uint32(d)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((I^base.I32_rotr(I, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(I, b)
			J = *(*int32)(unsafe.Add(a, uint32(d)+16))
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32((J^base.I32_rotr(J, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(J, b)
			K = *(*int32)(unsafe.Add(a, uint32(d)+20))
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = int32(uint32((K^base.I32_rotr(K, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(K, b)
			L = *(*int32)(unsafe.Add(a, uint32(d)+24))
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = int32(uint32((L^base.I32_rotr(L, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(L, b)
			N = *(*int32)(unsafe.Add(a, uint32(d)+28))
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = int32(uint32((N^base.I32_rotr(N, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(N, b)
			O = *(*int32)(unsafe.Add(a, uint32(d)+32))
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = int32(uint32((O^base.I32_rotr(O, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(O, b)
			P = *(*int32)(unsafe.Add(a, uint32(d)+36))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = int32(uint32((P^base.I32_rotr(P, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(P, b)
			Q = *(*int32)(unsafe.Add(a, uint32(d)+40))
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = int32(uint32((Q^base.I32_rotr(Q, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(Q, b)
			R = *(*int32)(unsafe.Add(a, uint32(d)+44))
			*(*int32)(unsafe.Add(a, uint32(c)+44)) = int32(uint32((R^base.I32_rotr(R, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(R, b)
			S = *(*int32)(unsafe.Add(a, uint32(d)+48))
			*(*int32)(unsafe.Add(a, uint32(c)+48)) = int32(uint32((S^base.I32_rotr(S, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(S, b)
			T = *(*int32)(unsafe.Add(a, uint32(d)+52))
			*(*int32)(unsafe.Add(a, uint32(c)+52)) = int32(uint32((T^base.I32_rotr(T, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(T, b)
			U = *(*int32)(unsafe.Add(a, uint32(d)+56))
			*(*int32)(unsafe.Add(a, uint32(c)+56)) = int32(uint32((U^base.I32_rotr(U, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(U, b)
			V = *(*int32)(unsafe.Add(a, uint32(d)+60))
			*(*int32)(unsafe.Add(a, uint32(c)+60)) = int32(uint32((V^base.I32_rotr(V, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(V, b)
			W = 0
			for {
				n = c + W
				bg = *(*int32)(unsafe.Add(a, uint32(n)))
				bh = *(*int32)(unsafe.Add(a, uint32(n+36)))
				X = *(*int32)(unsafe.Add(a, uint32(n+56)))
				aP = 4
				Y = *(*int32)(unsafe.Add(a, uint32(n+aP)))
				*(*int32)(unsafe.Add(a, uint32(n - -64))) = bg + (bh + (base.I32_rotl(X, int32(15)) ^ base.I32_rotl(X, int32(13)) ^ int32(uint32(X)>>10))) + (base.I32_rotl(Y, int32(25)) ^ base.I32_rotl(Y, int32(14)) ^ int32(uint32(Y)>>3))
				aQ = W + aP
				if aQ != 192 {
					W = aQ
					continue
				}
				break
				break
			}
			Z = D
			aa = z
			ab = C
			ac = B
			ad = A
			ae = 0
			af = x
			ag = E
			ah = y
			o = Z
			u = aa
			p = ab
			aR = ac
			k = ad
			v = ae
			aS = af
			l = ag
			q = ah
			for {
				bi = *(*int32)(unsafe.Add(a, uint32(c+v)))
				bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
				aT = bi + (bj + (aS + (q ^ (q^u)&k) + (base.I32_rotl(k, int32(26)) ^ base.I32_rotl(k, int32(21)) ^ base.I32_rotl(k, int32(7)))))
				aU = aT + (base.I32_rotl(l, int32(30)) ^ base.I32_rotl(l, int32(19)) ^ base.I32_rotl(l, int32(10)) + (l&(o^p) ^ o&p))
				aV = aT + aR
				aW = v + 4
				if aW != 256 {
					Z = l
					aa = k
					ab = o
					ac = p
					ad = aV
					ae = aW
					af = q
					ag = aU
					ah = u
					o = Z
					u = aa
					p = ab
					aR = ac
					k = ad
					v = ae
					aS = af
					l = ag
					q = ah
					continue
				}
				break
				break
			}
			aX = x + q
			aY = y + u
			aZ = k + z
			a0 = aV + A
			a1 = p + B
			a2 = o + C
			a3 = l + D
			a4 = E + aU
			a5 = aO - 16
			if a5 != 0 {
				d = d - -64
				x = aX
				y = aY
				z = aZ
				A = a0
				B = a1
				C = a2
				D = a3
				E = a4
				aO = a5
				continue
			}
			break
			break
		}
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = a2
		bc = a3
		bd = a4
	} else {
		a6 = aG
		a7 = aH
		a8 = aI
		a9 = aJ
		ba = aK
		bb = aL
		bc = aM
		bd = aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd
	m.G0 = c + 256
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 16
	i = -16711936
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((ai^base.I32_rotr(ai, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(ai, g)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32((aj^base.I32_rotr(aj, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(aj, g)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = int32(uint32((ak^base.I32_rotr(ak, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(ak, g)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(uint32((al^base.I32_rotr(al, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(al, g)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = int32(uint32((am^base.I32_rotr(am, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(am, g)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32((an^base.I32_rotr(an, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(an, g)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = int32(uint32((ao^base.I32_rotr(ao, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(ao, g)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = int32(uint32((ap^base.I32_rotr(ap, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(ap, g)
	return l1
}
func Fn8378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, d, G, H, I, J, c, n, e, g, K, L, i, q, r, j int32
	var N, s, t, u, O, v, P, k, Q, l, o, w, x, p, y, z int32
	var A, R, B, S, T, b, h, f, U, V, C, W, D, E, X, Y int32
	F = m.G0
	d = F - 16
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	H = Fn9565(m, G, 8720096, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == -1 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if c == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	if c == e {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if g == 0 {
		b = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if K != 0 {
		b = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L != 1 {
		b = e
		goto a
	}
	i = e
	q = g + 48
d:
	r = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	N = base.B2i32(n <= i)
	if n <= i {
		goto e
	}
	if j != 0 {
		i = r
		q = j
		goto d
	}
e:
	if j != 0 {
		goto f
	}
	l = 0
	o = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if o == l {
		b = l
		goto a
	}
	if N == 0 {
		goto g
	}
	z = o
h:
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		b = l
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+32))
	B = Fn12489(m, R, A, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if B != 0 {
		b = B
		goto a
	}
	Fn12799(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
i:
	b = 0
a:
	if b == 0 {
		goto c
	}
	h = Fn28022(m, b)
	a = m.M
	f = Fn9504(m, h, 1, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if f == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	C = f + 16
	if h != 0 {
		goto k
	}
l:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h+C))) = uint8(W)
	D = f
	E = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	X = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[X].(func(*base.Module, int32))(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	return
b:
	return
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == s {
		b = s
		goto a
	}
	u = Fn12689(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if u != 0 {
		b = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		goto n
	}
	k = 0
	Fn12269(m, k, k, k, 1, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	goto i
n:
	Fn12391(m, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto o
g:
	w = o
	x = n - r + 1
p:
	p = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if p == 0 {
		b = l
		goto a
	}
	y = x - 1
	if y != 0 {
		w = p
		x = y
		goto p
	}
	z = p
	goto h
j:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	D = V
	E = 6
	goto m
k:
	base.MemoryCopy(m, C, b, h)
	goto l
}
func Fn8401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, s, t, u, e, i, v, w, g, h, b, x, y, z int32
	var A, B, j, C, D, k, l, n, o, p, f, d, E int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	s = Fn9565(m, r, 8992982, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if e == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = -1
	if e == 0 {
		f = h
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b == 0 {
		f = h
		goto c
	}
	switch w - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		f = h
	}
c:
	d = f
a:
	if d == -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 16
	return
d:
	return
e:
	i = 0
	Fn11878(m, i, 8998693, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g != 0 {
		goto k
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = o & -3
	f = p
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g != 0 {
		goto l
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = k & -17
	d = n
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j & -9
	D = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = D & -5
	d = 0
	goto a
f:
	if g == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = A & -5
		B = *(*int32)(unsafe.Add(a, uint32(b)+276))
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = B & -3
		d = 0
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if x != 0 {
		d = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		f = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 2
	z = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = z | 4
	d = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j | 8
	C = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = C | 4
	d = 0
	goto a
l:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = k | 16
	d = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = o | 2
	d = 0
	goto a
j:
	Fn9538(m, 1, 8390685, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn8765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, d, f, b, n, E, o, p, F, G, H, I, J, K, L, q int32
	var N, O, P, r, Q, R, S, T, s, U, e, V, W, X, t, u int32
	var g, h, v, Y, i, w, k, Z, aa, l, ab, j, ac, ad, x, ae int32
	var af, y, ag, z, ah, ai, aj, A, B, C, ak, al, am, c int32
	var an int64
	_ = K
	D = m.G0
	d = D - 16
	m.G0 = d
	f = 1
	if l0 == 0 {
		c = f
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		c = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		c = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, _consts[52]))
	G = *(*int32)(unsafe.Add(a, uint32(p)+556))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, p, 2014, 9210829, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = f
b:
	m.G0 = d + 16
	return c
f:
	if o == 3 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = *(*int32)(unsafe.Add(a, uint32(q)+556))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.T0[O].(func(*base.Module, int32))(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+556))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.T0[R].(func(*base.Module, int32))(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if T != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = 0
	ak = *(*int32)(unsafe.Add(a, uint32(B)+36))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, C, C, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = al
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2 < uint32(o) {
		goto f
	}
	goto e
a:
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+648))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(s)+36))
	e = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, d+12, 0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if W != 1 {
		c = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if t == 0 {
		c = e
		goto b
	}
	u = 0
	g = u
	h = u
	v = t
j:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = Y + h
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = w + g
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if Z == 1 {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if af == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	A = v - 1
	if A != 0 {
		g = g + 24
		h = h + 16
		v = A
		goto j
	}
	c = e
	goto b
l:
	Fn9647(m, l, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g+w+8))))
	if aa == 10 {
		goto m
	}
	j = k
n:
	Fn11806(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = ad + h
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int64)(unsafe.Add(a, uint32(x+4)))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	goto c
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ab != 0 {
		goto l
	}
	j = l + 8
	goto n
}
func Fn8772(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, d, f, k, l, w, x, y, c, z, n, e, A, g, B int32
	var b, C, D, h, E, F, o, i, G, p, H, I, J, q, K, L int32
	var r, N, s, O, P, Q, R, S, T, U, t, V, W, X, Y, j int32
	var Z int32
	var aa, ab int64
	_ = T
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto f
	}
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+856))
	y = *(*int32)(unsafe.Add(a, uint32(x)+188))
	c = m.T0[y].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+128))
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	W = *(*int32)(unsafe.Add(a, uint32(t)+556))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.T0[X].(func(*base.Module, int32, int32, int32, int32))(m, t, 2008, 9210829, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	j = 0
c:
	Z = m.G0
	m.G0 = Z + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	g = A<<2 - -64
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	D = *(*int32)(unsafe.Add(a, _consts[55]))
	h = m.T0[D].(func(*base.Module) int32)(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6998
	i = n << 2
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if i != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	if b == 0 {
		goto e
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(J)+20))
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	r = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if r == 0 {
		goto e
	}
	j = c
	goto c
h:
	base.MemoryFill(m, b, int32(0), g)
	goto i
j:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6997
	goto d
k:
	base.MemoryFill(m, p, int32(0), i)
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+128))
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	P = *(*int32)(unsafe.Add(a, uint32(s)+556))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32))(m, s, 2008, 9210829, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+108))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	goto c
}
func Fn9225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, s, V, t, u, c, v, w, x, e, f, y, z int32
	var A, g, B, W, X, Y, C, D, E, h, F, i, G, j, H, d int32
	var Z, aa, I, J, k, l, K, L, n, ab, ac, ad, ae, af, ag, N int32
	var o, O, p, P, q, Q, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var r, R, ar, as, at int32
	_, _ = ae, ag
	S = m.G0
	b = S - 288
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	if T != 0 {
		goto c
	}
	U = Fn28015(m, l0, 9002701)
	a = m.M
	if U == 0 {
		r = 8883619
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	if s == 0 {
		goto d
	}
	V = Fn28022(m, l0)
	a = m.M
	t = Fn11258(m, s, l0, V)
	a = m.M
	if t == 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = b + 32
	if w != 0 {
		goto e
	}
	x = c + 24
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	if e != 0 {
		goto g
	}
	f = 0
h:
	if f != 0 {
		goto i
	}
	H = 1
j:
	d = Fn9490(m, H)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aa)
	I = b + 32
	if I != 0 {
		goto k
	}
	J = c + 24
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	if k != 0 {
		goto m
	}
	l = 0
n:
	if l != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	Q = 0
	ah = Fn11854(m, Q, 8571673, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9218(m, l0, l1, Q, 2, 1, 21, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.G0 = b + 288
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	R = 0
	ar = Fn11854(m, R, 8571673, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn9218(m, l0, l1, R, 2, 1, 21, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
d:
	al = *(*int32)(unsafe.Add(a, _consts[58]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+20))
	an = Fn28015(m, l0, am)
	a = m.M
	if an != 0 {
		r = 8925689
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = Fn8977(m, ao, b+32, 256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
	goto b
e:
	x = w
	goto f
g:
	f = e + 8
	goto h
i:
	if u != 0 {
		goto q
	}
	y = 1
r:
	z = 0
	A = z
	g = z
	B = f
s:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if uint32(g) < uint32(v-1) {
		goto t
	}
	C = 0
u:
	D = Y + (C + A)
	E = b + 32
	if E != 0 {
		goto v
	}
	h = c + 24
w:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F == 0 {
		goto x
	}
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto y
	}
	G = 0
z:
	j = G
A:
	if j != 0 {
		A = D
		g = g + 1
		B = j
		goto s
	}
	H = D + 1
	goto j
q:
	y = 7
	goto r
t:
	C = y
	goto u
v:
	h = E
	goto w
x:
	j = 0
	goto A
y:
	G = i + 8
	goto z
a:
	return
k:
	J = I
	goto l
m:
	l = k + 8
	goto n
o:
	if u != 0 {
		goto B
	}
	K = 9356698
C:
	L = l
	n = 0
D:
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = Fn28022(m, d)
	a = m.M
	ae = Fn28016(m, ad+d, ac+16)
	a = m.M
	if uint32(n) < uint32(v-1) {
		goto E
	}
F:
	N = b + 32
	if N != 0 {
		goto G
	}
	o = c + 24
H:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O == 0 {
		goto I
	}
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto J
	}
	P = 0
K:
	q = P
L:
	if q != 0 {
		L = q
		n = n + 1
		goto D
	}
	goto p
B:
	K = 9337841
	goto C
E:
	af = Fn28022(m, d)
	a = m.M
	ag = Fn28016(m, af+d, K)
	a = m.M
	goto F
G:
	o = N
	goto H
I:
	q = 0
	goto L
J:
	P = p + 8
	goto K
}
func Fn9611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, H, I, J, K, h, L, N, O, P, r, i, s, j, d, t int32
	var u, Q, k, v, w, x, l, y, n, z, A, R, o, S, T, B int32
	var U, V, W, C, X, Y, Z, aa, e, ab, b, f, ac, D, E, ad int32
	var c, ae, F, G, af, ag, ah, g, ai, aj int32
	var p int64
	if l2 == 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	i = r
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	p = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	j = base.I32_wrap_i64(int64(uint64(p) >> 32))
	if j&8388608 == s {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j & -8388609
	d = base.I32_wrap_i64(p)
	t = 124
	u = Fn28014(m, d, t)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Q == t {
		goto e
	}
	k = 0
f:
	if k != 0 {
		goto g
	}
h:
	S = Fn28022(m, d)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	B = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, d, S, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11888(m, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = W | 16777216
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	g = C
c:
	if g&2097152 != 0 {
		goto i
	}
j:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn28022(m, q)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[59]))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, q, H, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		i = 0
		goto b
	}
	L = Fn28022(m, h)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[59]))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, h, L, l3)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		i = O
		goto b
	}
a:
	return
k:
	if l3 != 0 {
		goto l
	}
	Z = Fn9490(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Z
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab&-29622273 | 4456448
	b = d
	f = e + 8
n:
	ac = *(*int32)(unsafe.Add(a, _consts[59]))
	D = 124
	E = Fn28014(m, b, D)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ad == D {
		goto o
	}
	c = 0
p:
	if c != 0 {
		goto q
	}
	ae = Fn28022(m, b)
	a = m.M
	F = ae
r:
	G = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, b, F, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn11888(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16777216
	*(*int32)(unsafe.Add(a, uint32(f-4))) = G
	if c != 0 {
		b = c + 1
		f = f + 8
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = ah
	goto c
e:
	k = u
	goto f
g:
	v = 1
	w = k
	x = 12
s:
	l = x + 8
	y = 1
	n = v + y
	z = 124
	A = Fn28014(m, w+y, z)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if R == z {
		goto t
	}
	o = 0
u:
	if o != 0 {
		v = n
		w = o
		x = l
		goto s
	}
	if n != 1 {
		goto k
	}
	goto h
t:
	o = A
	goto u
l:
	X = Fn9441(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	goto m
o:
	c = E
	goto p
q:
	F = c - b
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g | 16777344
	ai = *(*int32)(unsafe.Add(a, _consts[60]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	goto j
}
func Fn9768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, o, G, H, p, q, I, J, d, r, K, L, c, s int32
	var i, j, t, k, u, v, l, N, e, O, w, P, Q, n, x, R int32
	var S, f, T, g, y, h, U, z, A, B, V, W, X, Y, Z, aa int32
	var ab, ac, C, D int32
	_ = ab
	E = m.G0
	b = E - 16
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if F&2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if o == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[26]))
	H = *(*int32)(unsafe.Add(a, uint32(G+o)))
	p = H
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if q == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	d = I
	r = q * 24
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+20)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&2 != 0 {
		goto k
	}
	e = s
l:
	if e&4 != 0 {
		goto m
	}
	if e&512 != 0 {
		goto a
	}
n:
	w = e & 16
	if l2 == 0 {
		goto f
	}
	if w == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	n = P + Q<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if x != 12 {
		g = n
		y = x
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	f = R
p:
	if f == 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	g = f
	y = T
o:
	if y&255 == 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if z&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A&15 != 8 {
		goto r
	}
	B = 0
s:
	if B == 0 {
		goto t
	}
	Fn11809(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if X == 11 {
		goto u
	}
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = Fn11292(m, aa, L, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
a:
	C = 24
	D = r - C
	if D != 0 {
		d = d + C
		r = D
		goto j
	}
e:
	m.G0 = b + 16
	return
d:
	p = l1 + 32
	goto i
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i != 0 {
		goto v
	}
w:
	if l0 == 0 {
		goto x
	}
	k = l0
y:
	u = base.B2i32(i == k)
	if u == 0 {
		goto z
	}
A:
	l = u
h:
	if l == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = N
	goto l
v:
	j = i
B:
	if l0 == j {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t != 0 {
		j = t
		goto B
	}
	goto w
C:
	l = 1
	goto h
x:
	l = 0
	goto h
z:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v != 0 {
		k = v
		goto y
	}
	goto A
m:
	if e&512 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if O == l0 {
		goto n
	}
	goto a
f:
	if l2 != 0 {
		goto a
	}
	if w != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	f = J + (S-32)&-16
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
r:
	B = A & 128
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	goto b
c:
	return
u:
	Y = Fn10035(m, b, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto e
	}
	goto g
	goto g
}
func Fn10065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, u, i, b, j, v, w, x, y, c, k, z, l, A, B, d int32
	var n, C, o, D, E, F, G, H, I, J, K, L, N, p, q, r int32
	var O, P, Q, R, S, s, e, T, t, f int32
	var U, h, V float64
	g = 0
	u = m.G0
	i = 16
	b = u - i
	m.G0 = b
	j = l0 & 32
	if l0&i != 0 {
		goto i
	}
j:
	if j == 0 {
		goto f
	}
k:
	h = Fn9555(m, l1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = h
	if base.F64_ne(h, h) != 0 {
		goto f
	}
	Fn11805(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = V
b:
	f = 1
c:
	m.G0 = b + 16
	return f
f:
	if l0&64 != 0 {
		goto l
	}
m:
	p = 12
	if l0&p != p {
		f = g
		goto c
	}
	q = 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if 6 < uint32(r) {
		e = q
		goto g
	}
	if r == 1 {
		goto n
	}
o:
	Q = Fn11668(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[27]))
	if S != 0 {
		goto p
	}
	s = Q
q:
	e = s
g:
	if e == 2 {
		f = g
		goto c
	}
	Fn11805(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e != 0 {
		goto r
	}
	t = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto b
i:
	if j == 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 6 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn11703(m, w, b+12, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	switch x - 4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto k
	}
h:
	E = Fn9552(m, l1, b+12, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, _consts[27]))
	if I != 0 {
		f = g
		goto c
	}
	goto j
u:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	if n&128 != 0 {
		goto w
	}
	Fn9443(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = U
	goto b
t:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto e
	}
	if k&128 != 0 {
		goto x
	}
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
a:
	return 0
x:
	Fn28045(m, c)
	a = m.M
	goto e
w:
	Fn28045(m, d)
	a = m.M
	goto d
v:
	Fn11805(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
l:
	L = Fn9548(m, l1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	goto m
n:
	O = Fn9549(m, 8705109, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		e = q
		goto g
	}
	goto o
p:
	s = 2
	goto q
r:
	t = 3
	goto s
}
func Fn10336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, B, k, C, e, D, E, f, F, G, g, H, l, I, n int32
	var J, K, L, N, b, o, O, P, c, Q, R, S, p, T, U, q int32
	var r, s, V, h, t, W, d, X, u, Y, Z, i, aa, v, ab, w int32
	var ac, ad, ae, j, af, x, ag, y, ah, ai, aj, ak int32
	var al int64
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 6 {
		goto j
	}
	f = Fn11650(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		b = f
		o = f
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11804(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if af == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ag - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = m.G0
	m.G0 = ak + 32
	return aj + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(k)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	c = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, o, l0+B, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	p = S - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto g
	}
	if c == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&65280 == 0 {
		d = c
		goto h
	}
	if q&255 == 10 {
		goto k
	}
	h = c
l:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 1
	d = h
h:
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(u))) = al
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if aa == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ab - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	o = E
	goto d
a:
	return 0
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if V == 0 {
		d = s
		goto h
	}
	h = s
	goto l
}
func Fn10347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, H, d, i, j, I, k, l, n, o, p, J, K, f int32
	var q, L, r, s, N, O, t, P, Q, g, R, S, T, b, u, U int32
	var V, v, W, X, Y, w, Z, aa, c, x, y, z, ab, h, A, ac int32
	var e, ad, B, C, D, ae, af int32
	var ag int64
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + H
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i != 8 {
		goto g
	}
	k = d
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p == 0 {
		goto i
	}
	f = o
	q = p
j:
	if q&255 != 6 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	b = 0
	u = L
l:
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	v = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, u, G, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto b
	}
	if v == 0 {
		goto b
	}
	c = v
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		e = c
		goto d
	}
	if x&255 == 10 {
		goto n
	}
	h = c
o:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
	e = h
d:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+B))) = ag
	C = B
	D = ad
p:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = D
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = m.G0
	m.G0 = af + 32
	return ae + 56
f:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = Fn11650(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g != 0 {
		b = g
		u = g
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = T
	D = 0
	goto p
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N != 0 {
		goto q
	}
	Fn10105(m, r, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 25638056
r:
	Fn10322(m, d, t, l1, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	c = 25638056
	goto m
g:
	if i != 10 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if I != 8 {
		goto e
	}
	k = j + 8
	goto h
i:
	Fn10105(m, n, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
		f = 25638056
		q = K
		goto j
	}
a:
	return 0
q:
	t = s
	goto r
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ab == 0 {
		e = z
		goto d
	}
	h = z
	goto o
}
func Fn10525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, g, u, c, e, i, v, w, x, y, j, z, k, A, B, C int32
	var D, E, f, F, G, l, H, I, J, K, L, n, N, o, O, P int32
	var p, Q, R, S, T, U, d, V, W, X, Y, Z, q int32
	var b, r, h, s float64
	_, _ = T, X
	t = m.G0
	g = t - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + u
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 6 {
		p = e
		goto d
	}
	switch i - 1 {
	case 0:
		goto g
	case 1:
		d = 0
		goto b
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	case 8:
		goto k
	}
	Fn10548(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	o = N - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Z + 28
l:
	m.G0 = g + 16
	return q
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	X = Fn11310(m, W, d, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = Fn11293(m, R, S, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	Fn11872(m, 2, 9243495, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d = J
	goto b
j:
	b = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto m
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto n
	}
	f = base.I32_trunc_sat_f64_s(b)
e:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		d = f
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		d = f
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(f)) != 0 {
		d = f
		goto b
	}
	Fn11652(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = f
	goto b
g:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[27]))
	if x == 0 {
		p = 25643204
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if y == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = C
	goto l
h:
	d = 1
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	d = v
	goto b
a:
	return 0
m:
	Fn11653(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	goto e
n:
	Fn11653(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), r)), b)
	if base.F64_lt(h, float64(0)) != 0 {
		goto o
	}
	s = h
p:
	f = base.I32_trunc_sat_f64_u(s)
	goto e
o:
	s = base.F64_add(base.F64_ceil(h), r)
	goto p
}
func Fn10590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, g, n, S, o, T, b, e, w, U, V, W, X, Y, Z, aa int32
	var ab, x, ac, d, p, y, ad, z, q, A, h, i, ae, B, af, ag int32
	var C, r, D, s, j, ah, f, ai, aj, ak, E, al, F, am, G, H int32
	var k, an, ao, I, t, ap, c, J, K, L, aq, u, N, ar, l, as int32
	var O, at, au, v, av, P, aw, Q, ax, ay, az int32
	var aA int64
	R = m.G0
	g = R - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if T == 7 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 1 {
		goto m
	}
	x = 0
n:
	Fn10591(m, o, n+x, l1, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if av == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aw - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11804(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	return az + 28
b:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&65280 == 0 {
		l = c
		goto e
	}
	if J&255 == 10 {
		goto p
	}
	u = c
q:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar + 1
	l = u
e:
	aA = *(*int64)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + as
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(O))) = aA
	goto o
f:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ai&4 != 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+(am|f)<<2)))
	if G != -1 {
		goto s
	}
t:
	t = 0
u:
	if t != 0 {
		c = t
		goto b
	}
g:
	Fn10088(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = 25638056
	goto b
h:
	c = 25638056
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(p+(y|ad)<<2)))
	if z == -1 {
		goto v
	}
	q = z + p
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A == d {
		s = q
		goto j
	}
	h = q
	i = A
w:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ae != y {
		goto c
	}
	if i == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != af {
		goto c
	}
	ag = Fn28009(m, i+16, d+16, B)
	a = m.M
	if ag == 0 {
		s = h
		goto j
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C == -1 {
		goto x
	}
	r = C + p
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D != d {
		h = r
		i = D
		goto w
	}
	s = r
j:
	j = s
k:
	if j != 0 {
		c = j
		goto b
	}
	Fn10090(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
l:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	e = n
y:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 4 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	f = U
	goto f
A:
	X = Fn10097(m, b, e, g+8, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch X - 4 {
	case 0:
		goto B
	default:
		goto h
	case 2:
		goto C
	}
D:
	goto A
E:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	e = W + 8
	goto y
F:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	d = V
	goto i
z:
	switch w - 6 {
	case 0:
		goto F
	default:
		goto D
	case 4:
		goto E
	}
B:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = aa
	goto f
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = Z
	goto i
a:
	return 0
m:
	x = 16
	goto n
v:
	j = 0
	goto k
x:
	j = 0
	goto k
r:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aj) <= uint32(f) {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = ak + f<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if al == 0 {
		goto g
	}
	c = E
	goto b
s:
	H = G
G:
	k = H + F
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if an != f {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ao == 0 {
		t = k
		goto u
	}
H:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if I != -1 {
		H = I
		goto G
	}
	goto t
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = K + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if aq == 0 {
		l = L
		goto e
	}
	u = L
	goto q
}
func Fn10848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, H, q, I, J, r, c, s, t, K, k, u, v, f, L int32
	var N, w, O, P, g, h, x, l, Q, R, y, S, T, z, U, i int32
	var A, V, B, j, C, W, D, E, n, F, o, X, d, e, Y, p int32
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if q == 0 {
		goto b
	}
	I = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+8, b+12, b+4, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&4194304 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto f
	}
	g = 33554432
	h = r
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x == 2 {
		goto g
	}
	i = c
	A = x
h:
	V = *(*int32)(unsafe.Add(a, uint32(i)+44))
	B = l1 + V + 3
	if A&255 == 1 {
		n = i
		F = B
		goto i
	}
	j = i
	C = B
j:
	W = *(*int32)(unsafe.Add(a, uint32(j)+60))
	D = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(D) < uint32(l1) {
		goto k
	}
	E = l1
l:
	n = j
	F = W + C - E
i:
	o = F << 4
	X = *(*int32)(unsafe.Add(a, _consts[62]))
	d = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(X-d) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = d + o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	p = d
d:
	m.G0 = b + 16
	return p
f:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	g = 35652360
	h = f
	goto c
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	w = 0
	Fn11878(m, w, 8839266, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		p = w
		goto d
	}
a:
	return 0
e:
	t = c - 48
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto n
	}
	u = 37748736
o:
	if k != 0 {
		goto p
	}
	v = r
q:
	g = s&8388608 | u
	h = v
	goto c
n:
	u = 37749512
	goto o
p:
	v = k
	goto q
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto r
	}
	y = l
s:
	if y != 0 {
		goto t
	}
	Fn10117(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	i = z
	A = U
	goto h
r:
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	y = R
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = c
	C = l1 + S + 3
	goto j
k:
	E = D
	goto l
m:
	e = Fn10060(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g | 262144
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	p = e
	goto d
}
func Fn10950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, r, s, t, u, v, i, c, f, w, x, j, y, z, d, A int32
	var B, k, C, D, e, l, g, h, E, n, F, G, H, o, I, J int32
	var p, K, L, q int32
	var N, O int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if r&2 != 0 {
		goto c
	}
	Fn11805(m, b+56)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if x&16 != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	e = c
	l = f
f:
	if l&255 == 10 {
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if H == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	s = Fn10932(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
a:
	return 0
d:
	switch f {
	case 0:
		goto j
	default:
	case 10:
		goto k
	}
l:
	d = Fn9465(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	k = d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto l
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z
	goto m
e:
	Fn10105(m, i, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	e = 25638056
	l = D
	goto f
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if n&65280 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	goto i
}
func Fn11722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, G, b, k, c, o, d, s, t, l, u, H, v, p, w, x int32
	var y, z, q, e, r, n, A, I, g, J, B, K, L, C, D, f int32
	var i, N, O, E, P, Q, F, h int32
	j = 0
	G = m.G0
	b = G - 1024
	m.G0 = b
	k = l2 - 1
	if uint32(l3-l0) <= uint32(k) {
		h = j
		goto a
	}
	c = l2 + 1
	o = -1024
c:
	d = o + b
	*(*int32)(unsafe.Add(a, uint32(d+1052))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1048))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1044))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1036))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1032))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1028))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1024))) = c
	s = o + 32
	if s != 0 {
		o = s
		goto c
	}
	if k < 0 {
		goto b
	}
	t = l2 & 3
	if t != 0 {
		goto d
	}
	x = l2
	y = k
e:
	if uint32(k) < 3 {
		goto b
	}
	q = x
	r = y - 3
	z = q
	e = r
f:
	n = l1 + e
	A = 3
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n+A))))
	g = 2
	*(*int32)(unsafe.Add(a, uint32(b+I<<(uint(g)%32)))) = z
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n+g))))
	*(*int32)(unsafe.Add(a, uint32(b+J<<(uint(g)%32)))) = e + A
	B = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n+B))))
	*(*int32)(unsafe.Add(a, uint32(b+K<<(uint(g)%32)))) = e + g
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(b+L<<(uint(g)%32)))) = e + B
	C = e - 4
	if C != -4 {
		q = e
		r = C
		z = q
		e = r
		goto f
	}
b:
	D = l3 - l2
	if uint32(D) < uint32(l0) {
		h = j
		goto a
	}
	f = D
g:
	i = 0
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+f))))
	if N != O {
		goto i
	}
	E = i + 1
	if l2 != E {
		i = E
		goto h
	}
	h = f
a:
	m.G0 = b + 1024
	return h
d:
	l = l2
	u = t
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l+(l1-1)))))
	*(*int32)(unsafe.Add(a, uint32(b+H<<2))) = l
	v = 1
	p = l - v
	w = u - v
	if w != 0 {
		l = p
		u = w
		goto j
	}
	x = p
	y = p - 1
	goto e
k:
	h = j
	goto a
i:
	if l2 == i {
		goto l
	}
	if l0 == f {
		h = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	Q = *(*int32)(unsafe.Add(a, uint32(b+P<<2)))
	F = f - Q
	if uint32(l0) <= uint32(F) {
		f = F
		goto g
	}
	goto k
l:
	h = f
	goto a
}
func Fn11995(m *base.Module, l0 int32) {
	a := m.M
	var L, b, N, O, c, P, Q, R, S, v, w, d, T, U, V, W int32
	var X, x, y, h, i, z, o, Y, p, A, q, r, Z, B, aa, C int32
	var e, D, f, j, s, g, E, t, ab, ac, F, k, G, H, I, J int32
	var l, n, ad, ae, af, ag, ah, ai, aj, ak, u, K, al, am, an, ao int32
	var ap, aq int32
	L = m.G0
	b = L - 16
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[65]))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if P == 1 {
		goto f
	}
	if c != 0 {
		goto g
	}
	u = 9357320
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	K = Fn28022(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	al = *(*int32)(unsafe.Add(a, _consts[67]))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9100960, b+8, K, b+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9064(m, 9100960, ao, ap, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
f:
	Q = Fn11959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto i
	}
	h = 9068700
	i = 0
	Fn27800(m)
	a = m.M
	z = Fn28014(m, h, 61)
	a = m.M
	if h == z {
		goto j
	}
	o = z - h
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[68]))))
	if Y != 0 {
		e = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[69]))
	if p == 0 {
		e = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A == 0 {
		e = i
		goto b
	}
	q = A
	r = p + 4
k:
	Z = Fn28025(m, h, q, o)
	a = m.M
	if Z == 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C != 0 {
		q = C
		r = r + 4
		goto k
	}
	e = i
b:
	D = e
n:
	f = D
o:
	if f != 0 {
		goto p
	}
	if c != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9357320
	J = 0
r:
	l = J
	n = 1
d:
	ad = *(*int32)(unsafe.Add(a, _consts[67]))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9100960, b+8, l, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto s
	}
t:
	if n != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
i:
	S = *(*int32)(unsafe.Add(a, _consts[70]))
	v = 9
	w = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[71])))
	if w != 0 {
		goto u
	}
v:
	y = 0
w:
	f = y
	goto o
u:
	d = w
x:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 1733 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != v {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = Fn28009(m, V, 9068700, v)
	a = m.M
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(d)+16))
		y = X
		goto w
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x != 0 {
		d = x
		goto x
	}
	goto v
j:
	D = 0
	goto n
y:
	e = B + 1
	goto b
l:
	B = q + o
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aa == 61 {
		goto y
	}
	goto m
p:
	j = Fn28022(m, f)
	a = m.M
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		l = j
		n = 1
		goto d
	}
	s = Fn28022(m, c)
	a = m.M
	g = s + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	E = g + 1
	t = base.B2i32(uint32(E) < 32769)
	if t == 0 {
		goto z
	}
	F = b - (g+16)&-16
	m.G0 = F
	k = F
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	G = s + 1
	if G != 0 {
		goto B
	}
C:
	H = j + 1
	if H == 0 {
		l = g
		n = t
		goto d
	}
	base.MemoryCopy(m, k+s, f, H)
	l = g
	n = t
	goto d
z:
	ab = Fn9490(m, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = ab
	goto A
B:
	base.MemoryCopy(m, k, c, G)
	goto C
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	I = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = I
	goto r
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9064(m, 9100960, ag, ah, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
g:
	u = c
	goto h
}
func Fn12018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, e, c, O, o, P, v, g, Q, l, w, x, p, y, h, R int32
	var z, S, A, T, U, V, W, B, C, D, X, q, f, Y, Z, E int32
	var aa, F, ab, i, ac, ad, ae, b, G, af, ag, r, ah, ai, s, t int32
	var H, n, aj, ak, al, I, am, J, an, ao, K, ap, aq, k, L, u int32
	var ar, d int32
	var as, j int64
	_, _, _, _ = U, ao, aq, ar
	N = m.G0
	e = N - 176
	m.G0 = e
	c = Fn12042(m, 8484166, 67108864, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	if c < 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	if c < o {
		goto h
	}
	if o != 0 {
		goto i
	}
	v = 64
j:
	g = v
k:
	if g <= c {
		g = g << 1
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, _consts[73]))
	l = Fn28047(m, Q, g*12)
	a = m.M
	if l == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	x = (g - w) * 12
	if x != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[72])) = g
	*(*int32)(unsafe.Add(a, _consts[73])) = l
	p = l
o:
	y = 12
	h = p + c*y
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(R)
	z = p + l0*y
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	A = m.Gophper.Sock_accept(m, l0, c, S)
	a = m.M
	if A != 0 {
		goto p
	}
	as = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = as
	V = int32(uint32(l3)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(V)
	if l1 == 0 {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	if c < 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[74]))
	if W <= c {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, _consts[75]))
	if B == 0 {
		goto s
	}
	C = B + c*20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 <= D {
		q = D
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if X != 1 {
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8
	q = -1
c:
	f = q
b:
	if f < 0 {
		d = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[72]))
	if f < Y {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[14])) = 57
	d = c
a:
	m.G0 = e + 176
	return d
f:
	return 0
g:
	d = -1
	goto a
l:
	ar = Fn27779(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = 48
	d = -1
	goto a
h:
	P = *(*int32)(unsafe.Add(a, _consts[73]))
	p = P
	goto o
i:
	v = o
	goto j
m:
	base.MemoryFill(m, l+w*12, int32(0), x)
	goto n
p:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
	U = Fn27779(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[14])) = A
	d = -1
	goto a
q:
	f = c
	goto b
r:
	f = c
	goto b
s:
	f = c
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	F = m.Gophper.Sock_name(m, f, int32(1), e+16, int32(159), e+12)
	a = m.M
	if F != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = e + 16
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+i))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ae = m.G0
	b = ae - 96
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	if ad == 3 {
		goto x
	}
	r = Fn28028(m, i, 58)
	a = m.M
	if r == 0 {
		goto y
	}
	ai = Fn27994(m, r+1)
	a = m.M
	s = r - i
	t = ai
z:
	H = 47
	if uint32(H) <= uint32(s) {
		goto A
	}
	n = s
B:
	if n != 0 {
		goto C
	}
D:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(n+b))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ak == 91 {
		goto E
	}
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(K)
	ap = Fn1800(m, t&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(ap)
	aq = Fn27834(m, K, b, b+48|4)
	a = m.M
	k = 16
d:
	if l1 == 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(k) < uint32(L) {
		goto F
	}
	u = L
G:
	if u != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
e:
	m.G0 = b + 96
	d = c
	goto a
t:
	Z = *(*int32)(unsafe.Add(a, _consts[73]))
	E = Z + f*12
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aa != 0 {
		goto v
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, _consts[14])) = F
	d = c
	goto a
x:
	G = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(G)
	af = Fn28026(m, b+48|2, i, 107)
	a = m.M
	ag = Fn28022(m, af)
	a = m.M
	k = ag + G
	goto d
y:
	ah = Fn28022(m, i)
	a = m.M
	s = ah
	t = 0
	goto z
A:
	n = H
	goto B
C:
	base.MemoryCopy(m, b, i, n)
	goto D
E:
	al = Fn28022(m, b)
	a = m.M
	I = 1
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(al+b-I))) = uint8(am)
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(J)
	an = Fn1800(m, t&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(an)
	ao = Fn27834(m, J, b|I, b+48|8)
	a = m.M
	k = 32
	goto d
F:
	u = k
	goto G
H:
	base.MemoryCopy(m, l1, b+48, u)
	goto I
}
func Fn12780(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn12653(m, l0, 9, 9295228)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = Fn12685(m, l0, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn12653(m, l0, 1, 9300121)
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
	E = Fn12653(m, l0, 7, 9295664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Fn12686(m, l0, G)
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
	af = Fn12653(m, l0, 2, 9338003)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
f:
	o = Fn12653(m, l0, 11, 9299824)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto g
	}
a:
	return
h:
	y = Fn12653(m, l0, 7, 9296578)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Fn12686(m, l0, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn12653(m, l0, 1, 9300121)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	J = Fn12653(m, l0, 7, 9296586)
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
	N = Fn12685(m, l0, i)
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
	R = Fn12653(m, l0, 1, 9287909)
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
	Fn12686(m, l0, j)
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
	ad = Fn12653(m, l0, 1, 9287909)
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
	Z = Fn12653(m, l0, 6, 9157128)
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
	V = Fn12653(m, l0, 6, 9156974)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = f + 1
	goto d
x:
	T = Fn12653(m, l0, b, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto y
v:
	X = Fn12653(m, l0, b, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto w
u:
	ab = Fn12653(m, l0, b, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12868(m *base.Module, l0 int32) {
	a := m.M
	var g, E, F, h, G, H, i, j, c, k, l, I, b, n, J, K int32
	var o, L, N, O, P, Q, d, p, R, q, S, T, r, U, s, e int32
	var t, V, W, X, u, Y, Z, v, aa, ab, w, ac, ad, x, ae, af int32
	var y, ag, ah, z, ai, A, f, B, aj, ak, al, am, C, an, ao, D int32
	var ap, aq, ar, as, at int32
	g = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < g {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	at = m.G0
	m.G0 = at + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z != 0 {
		goto q
	}
r:
	ar = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
e:
	G = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto f
	}
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < j {
		goto s
	}
	q = i
t:
	S = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[S].(func(*base.Module, int32))(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
s:
	c = 0
	k = j
	l = g
u:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(I+c)))
	if b != 0 {
		goto v
	}
	d = k
w:
	p = l + 1
	if p < d {
		c = c + 4
		k = d
		l = p
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = R
	goto t
v:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n != 0 {
		goto x
	}
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o != 0 {
		goto z
	}
A:
	O = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[O].(func(*base.Module, int32))(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Q
	goto w
x:
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[J].(func(*base.Module, int32))(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto y
z:
	L = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[L].(func(*base.Module, int32))(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto A
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < U {
		goto B
	}
	v = r
C:
	aa = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[aa].(func(*base.Module, int32))(m, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
B:
	s = 0
	e = s
	t = s
D:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V+e)))
	Fn12859(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = t + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u < Y {
		e = e + 4
		t = u
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = Z
	goto C
k:
	ac = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[ac].(func(*base.Module, int32))(m, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto l
m:
	ae = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[ae].(func(*base.Module, int32))(m, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[ag].(func(*base.Module, int32))(m, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 0 < ai {
		goto E
	}
	D = z
F:
	ap = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[ap].(func(*base.Module, int32))(m, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto r
E:
	A = 0
	f = A
	B = A
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+f)))
	al = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = B + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C < an {
		f = f + 4
		B = C
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = ao
	goto F
}
func Fn13109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, v, b, J, i, w, j, k, x, K, y, f, z, A, L int32
	var N, O, l, P, g, Q, R, S, c, h, B, n, o, C, D, p int32
	var q, r, E, d, F, s, G, T, H, U, I, V, W, X, Y, Z int32
	var aa, e int32
	t = 0
	u = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if v == t {
		e = u
		goto b
	}
	b = v
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if J == 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z != 0 {
		b = z
		goto e
	}
	e = u
b:
	return e
h:
	A = Fn12523(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	l = A
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = Fn12225(m, P, l, -1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[R].(func(*base.Module, int32))(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, X, Y, Z, 16, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 1
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = 8514583
	if i == w {
		goto l
	}
	if i == 0 {
		goto m
	}
	j = i
	k = w
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != K {
		goto o
	}
	y = 1
	if x != 0 {
		j = j + y
		k = k + y
		goto n
	}
	f = 1
c:
	if f != 0 {
		goto h
	}
	goto g
l:
	f = 1
	goto c
m:
	f = 0
	goto c
o:
	f = 0
	goto c
a:
	return 0
i:
	N = Fn12689(m, 9357320)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = N
	goto j
k:
	c = g
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h {
	case 0:
		goto q
	default:
	case 9, 10, 13, 32:
		goto r
	}
	if uint32((h-48)&255) <= 9 {
		goto s
	}
	E = c
	d = 0
	F = h
t:
	s = E + 1
	G = F
u:
	switch G {
	case 0:
		goto v
	default:
	case 9, 10, 13, 32:
		goto w
	}
d:
	H = 0
	Fn13017(m, l0, 3037, b, H, l3, g, H)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
x:
	e = 1
	goto b
r:
	c = c + 1
	goto p
q:
	I = 0
	Fn13017(m, l0, 3037, b, I, l3, g, I)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto x
s:
	B = c
	n = h
	o = t
y:
	if o <= 214748364 {
		goto z
	}
	p = 2147483647
A:
	q = B + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32((r-48)&255) < 10 {
		B = q
		n = r
		o = p
		goto y
	}
	E = q
	d = p
	F = r
	goto t
z:
	C = o * 10
	if -2147483601-n < C {
		goto B
	}
	D = n + C - 48
C:
	p = D
	goto A
B:
	D = 2147483647
	goto C
v:
	if d < 0 {
		goto d
	}
	if l2 == -1 {
		e = d
		goto b
	}
	if d <= l2 {
		e = d
		goto b
	}
	goto d
w:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	s = s + 1
	G = T
	goto u
}
func Fn13184(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, g, o, b, p, e, q, r, k, s, c, t, u, v, w, l int32
	var x, d, y, z, A, B, C, D, n, E, F, G, H, I, J, K int32
	var L, f, N, O, P, Q, h int32
	var i int64
	_, _, _, _ = q, t, y, N
	j = m.G0
	g = j + -64
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, _consts[76]))
	b = m.T0[o].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	k = Fn12585(m, 8941, 8942)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k == 0 {
		goto d
	}
	l = Fn12585(m, 8943, 8944)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = Fn12689(m, 9300121)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 34
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto f
	}
	P = Fn12483(m, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	h = b
b:
	m.G0 = g - -64
	return h
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 9349578
	e = 0
	q = Fn12280(m, e, e, e, e, e, 25, 2, 3, e, e, e, e, e, 8580673, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9349578
	c = 0
	t = Fn12280(m, c, c, c, c, c, 25, 2, 3, c, c, c, c, c, 8580673, j+-48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = c
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 9349578
	d = 0
	y = Fn12280(m, d, d, d, d, d, 25, 2, 3, d, d, d, d, d, 8580673, j+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12589(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = d
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12589(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12589(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 9349578
	f = 0
	N = Fn12280(m, f, f, f, f, f, 25, 2, 3, f, f, f, f, f, 8580673, j+-16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	goto b
}
func Fn13230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, y, g, z, k, d, b, A, B, h, l, n, C, D, o, E int32
	var i, j, p, F, q, r, G, s, t, u, v, w, H, c, x, I int32
	var J, K, e, L, N, O int32
	f = 0
	y = m.G0
	g = y - 16
	m.G0 = g
	if l0 == f {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 0 {
		goto a
	}
	k = 27
	if uint32(k) <= uint32(l1) {
		goto d
	}
	d = l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if A == 2 {
		goto a
	}
	Fn12271(m, b+136)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
	h = d + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 12
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto g
	}
	o = f
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E - o
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	p = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if p == 0 {
		q = j
		r = h
		goto c
	}
	s = p
	t = j
	u = 0
	v = h
	w = i + 128
i:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	c = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = Fn12272(m, s, u, H, c, t, 12, v, 2, c, c, x, c, c, I-x, c, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if 0 <= J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+132))
	N = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Fn12269(m, L, 0, N, 12, e+136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
a:
	m.G0 = g + 16
	return
d:
	d = k
	goto e
c:
	G = *(*int32)(unsafe.Add(a, _consts[77]))
	s = 0
	t = q
	u = G
	v = r
	w = 25697592
	goto i
f:
	q = f
	r = d + 1200
	goto c
b:
	return
j:
	Fn13228(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
g:
	n = Fn12689(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	if n == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = D
	goto h
}
func Fn13527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, w, b, r, x, y, s, z, k, d, A, B, C, D, E, F int32
	var G, H, I, e, J, K, L, N, O, P, Q, R, S, T, t, l int32
	var u, U, V, n, W, X, o, Y, v, Z, aa, ab, ac, ad, p, ae int32
	var af, ag, i, j, f, g, h, ah, ai, aj int32
	var q, ak int64
	c = 0
	w = m.G0
	b = w - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	if l0 == c {
		i = c
		j = c
		goto c
	}
	if l1 == 0 {
		i = c
		j = c
		goto c
	}
	if l2 == 0 {
		f = c
		g = c
		h = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	if l3 == 1 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	p = Fn15907(m, r, ad+l2, 8982989, 2200)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2312)) = p
	if l2 != 0 {
		goto h
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	*(*int32)(unsafe.Add(a, uint32(l0)+2316)) = ag + l2
	i = 0
	j = 1
c:
	f = i
	g = j
	h = 0
b:
	Fn14500(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15955(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15083(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = b + 112
	return g
d:
	i = 0
	j = c
	goto c
e:
	i = d
	j = c
	goto c
g:
	if r == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = Fn13449(m, l0)
	a = m.M
	s = y & 255
	if uint32(s) <= 14 {
		goto j
	}
	k = 0
k:
	if k == 0 {
		goto d
	}
	d = Fn15082(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	B = Fn15089(m, d, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		i = d
		j = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	F = Fn15090(m, d, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto e
	}
	H = Fn15092(m, d, b+32, b+108)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		goto e
	}
	e = Fn14499(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	K = Fn15943(m, b, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	N = Fn15949(m, b, 254, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	P = Fn15949(m, b, ak, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = Fn15951(m, b, b+32, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	t = b + 28
	l = 0
	if t == l {
		n = l
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u == 0 {
		n = l
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(t))) = U - V
	n = 1
f:
	if n == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = Fn15907(m, W, X+l2, 8982989, 2191)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if o == 0 {
		f = d
		g = c
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2312)) = o
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v != 0 {
		goto l
	}
m:
	if l2 != 0 {
		goto n
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+2316)) = ac + l2
	f = d
	g = 1
	h = e
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(x+s<<2)+840))
	k = z
	goto k
a:
	return 0
l:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, o, Z, v)
	goto m
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2312))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, aa+ab, l1, l2)
	goto o
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2316))
	base.MemoryCopy(m, p+af, l1, l2)
	goto i
}
func Fn13528(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, o, p, q, r, s, t, u, v, w, x, b, y, z, A int32
	var h, B, C, D, i, E, F, c, G, H, I, J, K, L, N, O int32
	var f, P, Q, R, j, S, T, U, V, W, X, g, Y, Z, aa, ab int32
	var d, k, ac int32
	var l int64
	e = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < e {
		goto c
	}
	if l0 == 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		d = e
		goto b
	}
	q = Fn13666(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	Fn13655(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1900)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	Fn15908(m, w, 8988676, 583)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1904)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1964)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if y != 0 {
		goto f
	}
	Fn13994(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn14500(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2612)) = -1
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2032)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2260)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+2268)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+2276)) = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2636))
	Fn15083(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+984)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+2636)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	Fn17095(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+972)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	Fn17015(m, K, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	Fn15908(m, N, 8988676, 627)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != P {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+32))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = c
		goto b
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if g != 0 {
		goto i
	}
j:
	aa = Fn13766(m, l0+2708)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = base.B2i32(aa != 0)
b:
	k = d
k:
	ac = m.G0
	m.G0 = ac + 32
	return k
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13655(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = 0
	goto e
f:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8988676, 594, 8481120)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 20, 786691, h, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	goto k
g:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	S = *(*int32)(unsafe.Add(a, uint32(j)+28))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto h
	}
	d = c
	goto b
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	Z = Y & 247
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(Z)
	goto j
}
func Fn14312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, z, b, A, B, o, C, p, D, E, F, q, G, h, r, f int32
	var H, I, s, J, K, i, L, N, O, t, P, Q, R, d, S, e int32
	var u, j, v, k, T, U, l, w, V, W, x, X, n, y, Y, Z int32
	var c int32
	var aa int64
	g = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == g {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto e
	}
f:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8988591, 522, 8499563)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 32, 121, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = b + 16
	return c
g:
	n = 0
	if n < e {
		goto h
	}
	y = e
i:
	Y = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 132, l1, n, n, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
c:
	c = -1
	goto b
d:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988591, 518, 8499563)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 32, 786690, o, o)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto c
	}
a:
	return 0
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto k
	}
	if h == 0 {
		goto l
	}
m:
	f = 0
	H = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 4, l1, f, f, f, 1, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
n:
	if i <= 0 {
		c = i
		goto b
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	d = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d <= 0 {
		goto q
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aa + base.I64_extend_i32_u(d)
	e = 1
	u = d
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto s
	}
	if j == 0 {
		goto g
	}
t:
	k = 0
	T = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 132, l1, k, k, k, e, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = T
u:
	if l <= 0 {
		c = l
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= w {
		c = w
		goto b
	}
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8988591, 551, 8499563)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 32, 102, x, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
e:
	D = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if D != 0 {
		goto j
	}
	goto f
l:
	s = 0
	J = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 4, l1, s, s, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
	goto n
k:
	if h != 0 {
		goto m
	}
	goto o
p:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8988591, 533, 8499563)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 32, 120, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
q:
	e = d
	u = g
	goto r
s:
	if j != 0 {
		goto t
	}
	l = e
	goto u
h:
	y = u
	goto i
}
func Fn14432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, F, j, G, c, b, k, H, l, I, n, J, o, K, p, L int32
	var q, r, e, d, s, N, t, u, O, v, g, P, w, x, y, Q int32
	var z, h, A, B, i, R, C, D, E, S int32
	f = 0
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = m.G0
	c = G - 16
	if l0 != 0 {
		goto b
	}
	b = f
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	k = b & (j ^ F)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j ^ k
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = H ^ k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	n = b & (l ^ I)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l ^ n
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = J ^ n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	p = b & (o ^ K) & 4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = o ^ p
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = L ^ p
	if l3 <= 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 != 1 {
		goto d
	}
	A = f
e:
	B = A << 2
	i = q + B
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	C = B + r
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	E = b & (D ^ R)
	*(*int32)(unsafe.Add(a, uint32(C))) = D ^ E
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S ^ E
a:
	return
b:
	b = -1
	goto c
d:
	e = r
	d = q
	s = f
f:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	u = b & (t ^ N)
	*(*int32)(unsafe.Add(a, uint32(e))) = t ^ u
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O ^ u
	v = 4
	g = d + v
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	w = e + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	y = b & (x ^ P)
	*(*int32)(unsafe.Add(a, uint32(w))) = x ^ y
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q ^ y
	z = 8
	h = s + 2
	if l3&2147483646 != h {
		e = e + z
		d = d + z
		s = h
		goto f
	}
	if l3&1 == 0 {
		goto a
	}
	A = h
	goto e
}
func Fn14961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, z, A, h, B, i, C, l, D, E, n, F, G, H, o int32
	var I, J, j, K, L, N, p, d, k, O, P, Q, R, S, e, f int32
	var T, U, V, W, X, Y, q, r, s, t, u, v, w, x, Z, g int32
	var aa, ab, ac, ad, ae, c int32
	_, _ = ab, ad
	y = m.G0
	b = y - 48
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
	if i == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	l = C
g:
	if l != 0 {
		goto h
	}
c:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8988405, 60, 8635400)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 60, 102, 9138732, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = n
b:
	m.G0 = b + 48
	return c
e:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8988405, 55, 8635400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 60, 786690, h, h)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		c = h
		goto b
	}
a:
	return 0
h:
	G = Fn15019(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	I = Fn14304(m, l1, 133, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		goto i
	}
	j = Fn14296(m, 23372720)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	L = Fn14319(m, j, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = L
	d = j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	k = l0 + 28
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	P = O | 1
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(P)
	Q = Fn14962(m, 0, b+28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if S&2 != 0 {
		g = Q
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = Fn15019(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != G {
		goto l
	}
m:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8988405, 104, 8635400)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	q = 9357320
o:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	if f != 0 {
		goto p
	}
	r = 9357320
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	s = 0
	t = base.B2i32(e == s) | base.B2i32(f == s)
	if t != 0 {
		goto r
	}
	u = 9299655
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if e != 0 {
		goto t
	}
	v = 9357320
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	if e != 0 {
		goto v
	}
	w = 9357320
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if t != 0 {
		goto x
	}
	x = 9300121
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn15028(m, 60, 524556, 8558620, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = 0
d:
	Fn16017(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		c = g
		goto b
	}
	ab = Fn14320(m, d)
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
	c = g
	goto b
f:
	l = -1
	goto g
i:
	p = l1
	d = 0
	goto k
j:
	c = 0
	goto b
l:
	V = Fn15018(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		g = 0
		goto d
	}
	goto m
n:
	q = f
	goto o
p:
	r = 9298282
	goto q
r:
	u = 9357320
	goto s
t:
	v = e
	goto u
v:
	w = 9298340
	goto w
x:
	x = 9357320
	goto y
}
func Fn15119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, u, aH, bH, aI, aJ, bI, aK, z, bJ, aL, k, l, aa, aM int32
	var e, O, f, P, A, ab, n, aN, aO, ac, B, bK, g, o, v, aP int32
	var bL, ad, C, aQ, bM, D, ae, af, Q, aR, R, aS, bN, ag, aT, bO int32
	var ah, aU, aV, bP, ai, aW, bQ, aj, ak, aX, bR, aY, bS, bT, aZ, al int32
	var p, E, a0, a1, a2, bU, am, a3, bV, an, a4, a5, bW, S, a6, bX int32
	var T, a7, a8, a9, ba, bb, ao, bc, ap, bY, bZ, b0, F, w, bd, aq int32
	var ar, as, be, bf, G, h, x, j, U, bg, bh, b1, i, q, H, bi int32
	var b2, at, I, bj, b3, y, J, au, av, V, bk, W, bl, b4, aw, bm int32
	var b5, ax, bn, bo, b6, ay, bp, b7, az, aA, bq, b8, br, b9, ca, bs int32
	var aB, r, K, bt, bu, bv, cb, aC, bw, cc, aD, bx, by, cd, X, bz int32
	var ce, Y, bA, bB, bC, bD, bE, aE, bF, aF, cf, cg, ch, L, N, Z int32
	var aG, bG, b, c, d int32
	s = 0
	t = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= s {
		z = s
		goto d
	}
	aH = u + t
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aH-1))))
	if bH != 61 {
		z = 0
		goto d
	}
	aI = 1
	if u == aI {
		z = aI
		goto d
	}
	aJ = 2
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aH-aJ))))
	if bI == 61 {
		goto r
	}
	aK = 1
s:
	z = aK
d:
	if l4 == 0 {
		goto t
	}
	if l4 <= 0 {
		goto u
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bJ&2 != 0 {
		goto v
	}
	aL = 23377504
w:
	k = -1
	l = l1
	aa = l3
	aM = l4
	e = u
	O = z
	f = s
x:
	P = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if P < 0 {
		b = e
		c = f
		d = k
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(P+aL))))
	if A == 255 {
		b = e
		c = f
		d = k
		goto a
	}
	if P == 61 {
		goto y
	}
	if O <= 0 {
		goto z
	}
	if A&236 != 224 {
		b = e
		c = f
		d = k
		goto a
	}
	ab = O
A:
	if 2 < ab {
		b = e
		c = f
		d = k
		goto a
	}
	n = ab
B:
	aN = 242
	aO = base.B2i32(A != aN)
	if A == aN {
		G = l
		h = e
		x = n
		j = f
		U = aO
		goto f
	}
	if A&236 != 224 {
		goto C
	}
	ac = e
D:
	if ac == 64 {
		goto E
	}
	aq = l
	ar = ac
	as = f
F:
	be = 1
	bf = aM - be
	if bf != 0 {
		l = aq
		aa = aa + be
		aM = bf
		e = ar
		O = n
		f = as
		goto x
	}
	G = aq
	h = ar
	x = n
	j = as
	U = aO
f:
	if h <= 0 {
		Z = h
		aG = j
		goto g
	}
	if h&3 == 0 {
		goto G
	}
	if U == 0 {
		b = h
		c = j
		d = -1
		goto a
	}
	Z = h
	aG = j
g:
	bG = 0
	b = Z
	c = aG
	d = U & (base.B2i32(x == bG) | base.B2i32(Z != bG))
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return d
r:
	aK = aJ
	goto s
t:
	b = u
	c = s
	d = s
	goto a
u:
	G = l1
	h = u
	x = z
	j = s
	U = 1
	goto f
v:
	aL = 23377376
	goto w
y:
	ab = O + 1
	goto A
z:
	n = 0
	goto B
C:
	if 63 < e {
		b = e
		c = f
		d = k
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(P)
	ac = e + 1
	goto D
E:
	B = 0
	if l0 != 0 {
		goto H
	}
I:
	g = 23377504
J:
	o = 64
	v = t
K:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aP < 0 {
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aP+g))))
	if bL != 224 {
		goto h
	}
	ad = 1
	if ad < o {
		o = o - ad
		v = v + ad
		goto K
	}
	w = 0
i:
	if w < 0 {
		b = B
		c = f
		d = k
		goto a
	}
	bd = 0
	if base.B2i32(w == bd)&base.B2i32(bd < n) != 0 {
		b = B
		c = f
		d = k
		goto a
	}
	aq = l + w
	ar = B
	as = w + f
	goto F
H:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bK&2 != 0 {
		g = 23377376
		goto J
	}
	goto I
b:
	w = F
	goto i
j:
	ae = -1
	if D&3 != 0 {
		F = ae
		goto b
	}
	if D == 0 {
		goto L
	}
	if 5 <= D {
		goto M
	}
	p = l
	E = v
	a0 = 3
N:
	a1 = 255
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if 0 <= a2 {
		goto O
	}
	am = a1
P:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(E)+1)))
	if 0 <= a3 {
		goto Q
	}
	an = a1
R:
	a4 = 255
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if 0 <= a5 {
		goto S
	}
	S = a4
T:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	if 0 <= a6 {
		goto U
	}
	T = a4
V:
	if base.I32_extend8_s(am|an|S|T) < 0 {
		F = ae
		goto b
	}
	a7 = 255
	a8 = an&a7<<12 | am&a7<<18
	a9 = S << 6 & 16320
	if n == -1 {
		goto W
	}
	ao = n
X:
	bc = a8 | a9
	ap = int32(uint32(a8) >> 16)
	switch ao - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ap)
	bZ = T | a9
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bZ)
	b0 = int32(uint32(bc) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(b0)
k:
	F = a0 - ao
	goto b
h:
	if uint32(o) < 4 {
		goto aa
	}
	C = 0
ab:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(l0+68-1+C))))
	if aQ < 0 {
		goto l
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+g))))
	if bM&236 != 224 {
		goto l
	}
	if 4 < o+C {
		C = C - 1
		goto ab
	}
	F = -1
	goto b
aa:
	D = o
	goto j
ac:
	D = o + C
	goto j
l:
	goto ac
L:
	w = 0
	goto i
M:
	af = B
	Q = B
ad:
	aR = 255
	R = v + af
	aS = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if 0 <= aS {
		goto ae
	}
	ag = aR
af:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(R+1))))
	if 0 <= aT {
		goto ag
	}
	ah = aR
ah:
	aU = 255
	aV = int32(*(*int8)(unsafe.Add(a, uint32(R+2))))
	if 0 <= aV {
		goto ai
	}
	ai = aU
aj:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(R+3))))
	if 0 <= aW {
		goto ak
	}
	aj = aU
al:
	if base.I32_extend8_s(ag|ah|ai|aj) < 0 {
		F = ae
		goto b
	}
	ak = l + Q
	aX = ai << 6
	bR = aj | aX
	*(*uint8)(unsafe.Add(a, uint32(ak+2))) = uint8(bR)
	aY = ah << 12
	bS = int32(uint32(aY|aX&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ak+1))) = uint8(bS)
	bT = int32(uint32(aY&983040|ag<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bT)
	aZ = Q + 3
	al = af + 4
	if al < D-4 {
		af = al
		Q = aZ
		goto ad
	}
	p = l + aZ
	E = v + al
	a0 = Q + 6
	goto N
ae:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aS+g))))
	ag = bN
	goto af
ag:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aT+g))))
	ah = bO
	goto ah
ai:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g+aV))))
	ai = bP
	goto aj
ak:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aW+g))))
	aj = bQ
	goto al
O:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a2+g))))
	am = bU
	goto P
Q:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a3+g))))
	an = bV
	goto R
S:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g+a5))))
	S = bW
	goto T
U:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a6+g))))
	T = bX
	goto V
W:
	ba = 255
	bb = 61
	ao = base.B2i32(T&ba == bb) + base.B2i32(S&ba == bb)
	goto X
Y:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ap)
	bY = int32(uint32(bc) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bY)
	goto k
Z:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ap)
	goto k
G:
	bg = -1
	bh = 0
	if l0 != 0 {
		goto am
	}
an:
	i = 23377504
ao:
	if h <= 0 {
		goto ap
	}
	q = h
	H = t
aq:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if bi < 0 {
		goto m
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+i))))
	if b2 != 224 {
		goto m
	}
	at = 1
	if at < q {
		q = q - at
		H = H + at
		goto aq
	}
	N = 0
n:
	if N < 0 {
		goto ar
	}
	if x <= 0 {
		goto o
	}
	if N != 0 {
		goto o
	}
	b = 0
	c = j
	d = bg
	goto a
am:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if b1&2 != 0 {
		i = 23377376
		goto ao
	}
	goto an
c:
	N = L
	goto n
e:
	au = -1
	if y&3 != 0 {
		L = au
		goto c
	}
	if y == 0 {
		goto as
	}
	if 5 <= y {
		goto at
	}
	r = G
	K = J
	bt = 3
au:
	bu = 255
	bv = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if 0 <= bv {
		goto av
	}
	aC = bu
aw:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(K)+1)))
	if 0 <= bw {
		goto ax
	}
	aD = bu
ay:
	bx = 255
	by = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if 0 <= by {
		goto az
	}
	X = bx
aA:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	if 0 <= bz {
		goto aB
	}
	Y = bx
aC:
	if base.I32_extend8_s(aC|aD|X|Y) < 0 {
		L = au
		goto c
	}
	bA = 255
	bB = aD&bA<<12 | aC&bA<<18
	bC = X << 6 & 16320
	if x == -1 {
		goto aD
	}
	aE = x
aE:
	bF = bB | bC
	aF = int32(uint32(bB) >> 16)
	switch aE - 1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aF)
	cg = Y | bC
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(cg)
	ch = int32(uint32(bF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(ch)
p:
	L = bt - aE
	goto c
ap:
	y = h
	J = t
	goto e
m:
	if uint32(q) < 4 {
		goto aH
	}
	I = 0
aI:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(t+h-1+I))))
	if bj < 0 {
		goto q
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+i))))
	if b3&236 != 224 {
		goto q
	}
	if 4 < q+I {
		I = I - 1
		goto aI
	}
	L = -1
	goto c
aH:
	y = q
	J = H
	goto e
aJ:
	y = q + I
	J = H
	goto e
q:
	goto aJ
as:
	N = 0
	goto n
at:
	av = bh
	V = bh
aK:
	bk = 255
	W = J + av
	bl = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 0 <= bl {
		goto aL
	}
	aw = bk
aM:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(W+1))))
	if 0 <= bm {
		goto aN
	}
	ax = bk
aO:
	bn = 255
	bo = int32(*(*int8)(unsafe.Add(a, uint32(W+2))))
	if 0 <= bo {
		goto aP
	}
	ay = bn
aQ:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(W+3))))
	if 0 <= bp {
		goto aR
	}
	az = bn
aS:
	if base.I32_extend8_s(aw|ax|ay|az) < 0 {
		L = au
		goto c
	}
	aA = G + V
	bq = ay << 6
	b8 = az | bq
	*(*uint8)(unsafe.Add(a, uint32(aA+2))) = uint8(b8)
	br = ax << 12
	b9 = int32(uint32(br|bq&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aA+1))) = uint8(b9)
	ca = int32(uint32(br&983040|aw<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ca)
	bs = V + 3
	aB = av + 4
	if aB < y-4 {
		av = aB
		V = bs
		goto aK
	}
	r = G + bs
	K = J + aB
	bt = V + 6
	goto au
aL:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+i))))
	aw = b4
	goto aM
aN:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+i))))
	ax = b5
	goto aO
aP:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bo))))
	ay = b6
	goto aQ
aR:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+i))))
	az = b7
	goto aS
av:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(bv+i))))
	aC = cb
	goto aw
ax:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(bw+i))))
	aD = cc
	goto ay
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i+by))))
	X = cd
	goto aA
aB:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bz+i))))
	Y = ce
	goto aC
aD:
	bD = 255
	bE = 61
	aE = base.B2i32(Y&bD == bE) + base.B2i32(X&bD == bE)
	goto aE
aF:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aF)
	cf = int32(uint32(bF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(cf)
	goto p
aG:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aF)
	goto p
ar:
	b = 0
	c = j
	d = bg
	goto a
o:
	Z = 0
	aG = N + j
	goto g
}
func Fn15151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, n, z, h, A, o, B, C, p, i, D, E, F, q, j int32
	var G, b, H, I, J, r, K, L, N, O, P, Q, s, R, e, S int32
	var T, U, t, V, W, X, u, Y, k, c, l, f, Z, aa, ab, d int32
	var ac, ad, ae, af, v, ag, ah, ai, aj, ak, al, am, an, w, ao, g int32
	var ap int32
	_ = ae
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto h
	}
	n = Fn15829(m, l0, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = Fn16291(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	if n == 0 {
		goto e
	}
	if l2 != 0 {
		goto i
	}
	i = Fn15829(m, l0, 14)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i != 0 {
		goto j
	}
f:
	q = 0
	j = Fn16325(m, l0, l1, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j != 0 {
		goto k
	}
l:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8984522, 485, 8549118)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 6, 786691, r, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
c:
	ap = m.G0
	m.G0 = ap + 32
	return g
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	g = 0
	goto c
e:
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8984522, 507, 8549118)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 6, 786691, w, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto g
i:
	o = Fn15829(m, l0, 14)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	p = 0
n:
	if p == 0 {
		goto f
	}
	goto g
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	p = C & 1
	goto n
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	F = E | 1
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(F)
	goto f
o:
	L = Fn16325(m, l0, l1, b, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto p
	}
	e = Fn15829(m, l0, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.B2i32(X == 1) == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	k = Y
s:
	if 0 < k {
		goto t
	}
b:
	Fn15908(m, b, 8984522, 496)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn16323(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	aj = Fn16308(m, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15001(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = aj
	goto c
k:
	b = Fn15905(m, j, 8984522, 483)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	goto l
p:
	Fn15908(m, b, 8984522, 491)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8984522, 492, 8549118)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 6, 786691, s, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = 0
	goto c
q:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 15, 786691, t, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	k = -1
	goto s
t:
	c = 0
u:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = 0
	if l == f {
		d = f
		goto d
	}
	if c < 0 {
		d = f
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z <= c {
		d = f
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+c<<2)))
	d = ab
d:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = c + 1
	if k != v {
		c = v
		goto u
	}
	goto b
	goto b
}
func Fn15686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, b, B, d, l, h, C, n, D, E, F, G, H, I, o int32
	var J, K, L, p, N, q, f, i, g, O, e, j, P, r, Q, R int32
	var S, T, U, V, s, W, X, Y, t, Z, u, aa, v, w, x, ab int32
	var c int32
	var y, ac, ad, z, ae, af int64
	k = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	if l0 == k {
		c = k
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if B != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if w == 0 {
		goto b
	}
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 10, 0, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 < x {
		c = x
		goto c
	}
b:
	c = 0
c:
	m.G0 = b + 80
	return c
e:
	d = b + 32
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8407724
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(h))) = y
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ad
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto g
	}
	K = Fn15593(m, l0, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		goto b
	}
h:
	p = b + 32
	if p == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = base.B2i32(N != -1)
j:
	if q == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f == -1 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	g = Fn15905(m, f, 8988551, 1409)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		c = i
		goto c
	}
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8407724
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(j))) = z
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	ae = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto l
	}
	X = Fn15593(m, l0, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		goto d
	}
m:
	t = b + 32
	if t == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = base.B2i32(Z != -1)
o:
	if u != 0 {
		goto p
	}
d:
	Fn15908(m, g, 8988551, 1416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = i
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = Fn15537(m, n, D, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 < E {
		goto h
	}
	goto b
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988551, 2389, 8531291)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 6, 163, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	q = 0
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	c = f
	goto c
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	R = Fn15537(m, r, Q, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 < R {
		goto m
	}
	goto d
l:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8988551, 2389, 8531291)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 6, 163, s, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
n:
	u = 0
	goto o
}
func Fn16050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, g, L, b, N, O, P, v, Q, R, S, T, U, h, V int32
	var n, o, W, X, Y, p, Z, aa, w, ab, t, i, x, u, q, ac int32
	var ad, ae, j, af, ag, ah, ai, y, z, c, A, k, aj, l, r, s int32
	var ak, B, C, D, al, E, F, am, an, d, ao, G, H, ap, aq, ar int32
	var as, at, au, I, av, J, aw, ax, ay, az, aA, aB, aC, e int32
	_ = ay
	f = 0
	K = m.G0
	g = K - 128
	m.G0 = g
	base.MemoryFill(m, g+12, f, int32(116))
	if l1 != 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = Fn15829(m, L, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if base.B2i32(S == 1) == 0 {
		e = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = Fn16522(m, U, g+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != -1 {
		goto m
	}
	Z = Fn16524(m, n, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto n
	}
o:
	e = f
b:
	m.G0 = g + 128
	return e
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto k
a:
	return 0
l:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 15, 786691, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = f
	goto b
f:
	if l1 != 0 {
		goto p
	}
q:
	if 0 <= h {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15001(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = 1
	goto b
m:
	o = 0
	if n == o {
		p = o
		goto c
	}
	if h < 0 {
		p = o
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W <= h {
		p = o
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X+h<<2)))
	p = Y
c:
	d = p
	goto f
g:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	an = am & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(an)
	d = l0
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	t = ab
t:
	if t <= 0 {
		goto g
	}
	i = 0
	x = 1
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = 0
	if u == q {
		j = q
		goto d
	}
	if i < 0 {
		j = q
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac <= i {
		j = q
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+i<<2)))
	j = ae
d:
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l0, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = ah & x
	z = i + 1
	if t != z {
		i = z
		x = y
		goto u
	}
	if y != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 0
	if c == A {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = aj
	r = k<<2 - 4
	s = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == ak {
		goto w
	}
	E = 4
	F = s + 1
	if k != F {
		l = l + E
		r = r - E
		s = F
		goto v
	}
e:
	goto o
s:
	t = -1
	goto t
w:
	if s != k-1 {
		goto x
	}
	C = k
	D = s
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(al != 0) | base.B2i32(C < 3)
	goto e
x:
	if r != 0 {
		goto z
	}
A:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B
	D = B - 1
	goto y
z:
	base.MemoryCopy(m, l, l+4, r)
	goto A
p:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = 1
	H = ao + G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	if ap&G == 0 {
		goto h
	}
	aq = Fn16031(m, d, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto h
	}
	Fn16042(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
B:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8986368, 700, 8806483)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 15, 524303, I, I)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = f
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto q
h:
	if H != 0 {
		goto C
	}
	goto B
r:
	J = 1
	aw = Fn16040(m, l0, J, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto D
	}
i:
	Fn16042(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = J
	goto b
D:
	ay = Fn16041(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn17501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, E, s, v, w, c, h, i, j, k, l, n, o, F, G, H int32
	var I, t, J, K, L, p, q, r, e, f, g, x, y, z, N, O int32
	var P, Q, A, R, B, S, T, U, V, C, W, D, X, Y, Z, aa int32
	var ab, ac, u, ad, b int32
	d = 0
	E = m.G0
	s = E - 16
	m.G0 = s
	if l0 == d {
		b = d
		goto b
	}
	v = 1
	if l1 == 0 {
		b = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		b = v
		goto b
	}
	c = l1
	h = 0
	i = w
	j = d
	k = d
	l = d
	n = d
	o = d
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch F - 105 {
	case 0:
		goto i
	default:
		p = h
		q = j
		r = k
		e = l
		f = n
		g = o
	case 2:
		goto j
	case 11:
		goto k
	}
c:
	x = c + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		c = x
		h = p
		i = y
		j = q
		k = r
		l = e
		n = f
		o = g
		goto h
	}
	if e == 0 {
		goto f
	}
	z = 0
	N = Fn15981(m, e, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8982742, 126, 8530578)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 104, A, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = z
b:
	m.G0 = s + 16
	return b
d:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8967092, t, 8613611)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 0
	goto b
l:
	if j == 0 {
		p = h
		q = c
		r = k
		e = l
		f = n
		g = c
		goto c
	}
	t = 68
	goto d
e:
	p = h
	q = j
	r = k
	e = l
	f = n
	g = o
	goto c
k:
	I = Fn28015(m, 8973646, i+1)
	a = m.M
	if I == 0 {
		goto l
	}
	goto e
j:
	H = Fn28015(m, 8686215, i+1)
	a = m.M
	if H != 0 {
		goto e
	}
	if k == 0 {
		p = h
		q = j
		r = c
		e = l
		f = c
		g = o
		goto c
	}
	t = 57
	goto d
i:
	G = Fn28015(m, 8686229, i+1)
	a = m.M
	if G != 0 {
		goto e
	}
	if h == 0 {
		p = c
		q = j
		r = k
		e = c
		f = n
		g = o
		goto c
	}
	t = 46
	goto d
a:
	return 0
f:
	if f == 0 {
		goto g
	}
	B = 0
	S = Fn15981(m, f, B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8982742, 131, 8530578)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 104, C, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = B
	goto b
g:
	D = 1
	if g == 0 {
		b = D
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = Fn16003(m, g, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		b = D
		goto b
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8982742, 137, 8530578)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 57, 104, u, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = u
	goto b
}
func Fn17920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, z, h, u, i, v, j, w, x, f, k, A, l, c, d int32
	var b, n, o, p, q, r, s, t, y int32
	if 32 <= uint32(l3) {
		goto a
	}
	y = 0
b:
	return y
a:
	e = l0 + 40
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	z = 128
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(z)
	h = g + 1
	if uint32(h) < 57 {
		goto c
	}
	u = 63 - g
	if u != 0 {
		goto d
	}
e:
	Fn17918(m, l0, e, 1)
	a = m.M
	i = 0
f:
	v = 56 - i
	if v != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = 16
	x = -16711936
	f = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = int32(uint32((j^base.I32_rotr(j, w))&x)>>(uint(f)%32)) ^ base.I32_rotr(j, f)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = int32(uint32((k^base.I32_rotr(k, w))&x)>>(uint(f)%32)) ^ base.I32_rotr(k, f)
	Fn17918(m, l0, e, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	Fn15911(m, e, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 16
	d = -16711936
	b = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((l^base.I32_rotr(l, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(l, b)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32((n^base.I32_rotr(n, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(n, b)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = int32(uint32((o^base.I32_rotr(o, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(o, b)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(uint32((p^base.I32_rotr(p, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(p, b)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = int32(uint32((q^base.I32_rotr(q, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(q, b)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32((r^base.I32_rotr(r, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(r, b)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = int32(uint32((s^base.I32_rotr(s, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(s, b)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = int32(uint32((t^base.I32_rotr(t, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(t, b)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 32
	y = 1
	goto b
c:
	i = h
	goto f
d:
	base.MemoryFill(m, e+h, int32(0), u)
	goto e
g:
	base.MemoryFill(m, i+e, int32(0), v)
	goto h
i:
	return 0
}
func Fn18142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, c, y, o, z, A, B, C, D, E, p, F, q, g int32
	var G, r, H, I, J, K, L, N, s, O, P, Q, f, h, d, R int32
	var i, S, t, T, e, U, j, V, W, X, k, l, Y, Z, aa, ab int32
	var ac, ad, u int32
	var n, ae, af, ag, ah, v, ai, aj int64
	_, _, _, _ = I, K, P, Y
	w = m.G0
	b = w - 128
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17133(m, x, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if c != 0 {
		goto f
	}
	u = 0
g:
	m.G0 = b + 128
	return u
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l2
	if l2&1 != 0 {
		goto h
	}
	o = l2
i:
	if o != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		goto b
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	B = Fn16019(m, b+32, l5, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto j
	}
k:
	k = c
	l = 0
c:
	Y = Fn14297(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.T0[ac].(func(*base.Module, int32))(m, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = l
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	s = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if s != 0 {
		goto m
	}
d:
	P = Fn14297(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	f = b + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = 8815075
	h = 0
	d = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	i = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if i == h {
		t = h
		goto n
	}
	S = Fn28022(m, i)
	a = m.M
	t = S
n:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8809701
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8872158
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	j = b + 8
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aj
	W = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b+32, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = h
	l = W
	goto c
b:
	K = Fn14297(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	l = 1
	goto c
h:
	o = 0
	goto i
e:
	if g != 0 {
		goto l
	}
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = F
p:
	g = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, 11814, b+32, q, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	r = Fn15019(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r&-8388608 != 75497472 {
		goto e
	}
	switch r&8388607 - 101 {
	case 0, 3:
		goto q
	default:
		goto e
	}
o:
	q = 0
	goto p
q:
	I = Fn15033(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
m:
	m.T0[s].(func(*base.Module, int32, int32))(m, g, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn18478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, as, c, O, at, au, i, av, P, aw, ax, j, ay, g, k, Q int32
	var az, aA, l, aB, n, R, aC, aD, o, aE, p, d, aF, aG, q, aH int32
	var r, s, t, aI, S, aJ, u, h, T, U, V, v, W, X, w, x int32
	var Y, Z, y, z, aa, A, B, ab, C, D, ac, ad, ae, af, ag, ah int32
	var ai, aj, aK, E, ak, al, F, am, G, H, an, I, J, ao, K, L int32
	var ap, aq, N, f, aL, aM, aN, aO, aP, aQ, aR, aS, ar, aT, aU, b int32
	e = 0
	as = m.G0
	c = as - 32
	m.G0 = c
	if l1 != 0 {
		goto h
	}
	O = e
i:
	if O == 0 {
		goto j
	}
	if l2&1 == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if P != 0 {
		g = P
		k = 8411308
		goto c
	}
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8976417, 67, 8435675)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 221, j, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = j
b:
	m.G0 = c + 32
	return b
h:
	O = l0
	goto i
j:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8976417, 53, 8435675)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 786690, i, i)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		b = i
		goto b
	}
a:
	return 0
c:
	if l2&3 == 0 {
		n = e
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if Q != 0 {
		n = Q
		goto d
	}
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8976417, 74, 8435675)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 220, l, l)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = l
	goto b
l:
	g = e
	k = l2 << 29 >> 31 & 8517666
	goto c
k:
	if l2&2 == 0 {
		goto l
	}
	g = e
	k = 8411323
	goto c
d:
	if l2&4 == 0 {
		p = e
		goto e
	}
	R = l1 + 8
	if R != 0 {
		p = R
		goto e
	}
	Fn15026(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15027(m, 8976417, 81, 8435675)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 57, 226, o, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b = o
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto m
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = s - 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aI&4 != 0 {
		goto n
	}
	if s == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(aK+t<<2)))
	ak = 0
	al = 16
	F = int32(uint32(E) >> (uint(al) % 32))
	if F != 0 {
		goto p
	}
	am = ak
q:
	if F != 0 {
		goto r
	}
	G = E
s:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto t
	}
	an = 0
u:
	if H != 0 {
		goto v
	}
	I = G
w:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto x
	}
	ao = 0
y:
	if J != 0 {
		goto z
	}
	K = I
A:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto B
	}
	ap = 0
C:
	if L != 0 {
		goto D
	}
	aq = K
E:
	N = t<<5 | base.B2i32(E != ak) | am | an | ao | ap + base.B2i32(1 < uint32(aq))
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	f = 0
	aL = Fn14335(m, l0, 9345199, c+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL <= 0 {
		b = f
		goto b
	}
	if g != 0 {
		goto F
	}
G:
	if n != 0 {
		goto H
	}
I:
	if p != 0 {
		goto J
	}
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if 0 < ar {
		goto L
	}
g:
	b = 1
	goto b
m:
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15027(m, 8976417, 88, 8435675)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 57, 158, q, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b = q
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < S {
		goto M
	}
	ai = r
N:
	if s != 0 {
		goto O
	}
	aj = 0
P:
	N = aj
	goto f
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aJ
	h = t
	T = r
	U = S
	V = r
Q:
	if h != 0 {
		goto R
	}
	v = -1
S:
	W = 0
	X = 16
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	x = int32(uint32(w) >> (uint(X) % 32))
	if x != 0 {
		goto T
	}
	Y = W
U:
	Z = 0
	if x != 0 {
		goto V
	}
	y = w
W:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto X
	}
	aa = Z
Y:
	if z != 0 {
		goto Z
	}
	A = y
aa:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto ab
	}
	ab = 0
ac:
	if B != 0 {
		goto ad
	}
	C = A
ae:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto af
	}
	ac = 0
ag:
	if D != 0 {
		goto ah
	}
	ad = C
ai:
	if h != 0 {
		goto aj
	}
	ae = Y | base.B2i32(w != Z) | aa | ab | ac + base.B2i32(1 < uint32(ad))
ak:
	af = (v^-1)&32 + T + ae
	ag = 1
	ah = U - ag
	if ah != 0 {
		u = u + 4
		h = h - ag
		T = af
		U = ah
		V = v
		goto Q
	}
	ai = af
	goto N
R:
	v = V
	goto S
T:
	Y = X
	goto U
V:
	y = x
	goto W
X:
	aa = 8
	goto Y
Z:
	A = z
	goto aa
ab:
	ab = 4
	goto ac
ad:
	C = B
	goto ae
af:
	ac = 2
	goto ag
ah:
	ad = D
	goto ai
aj:
	ae = W
	goto ak
O:
	aj = ai
	goto P
o:
	N = 0
	goto f
p:
	am = al
	goto q
r:
	G = F
	goto s
t:
	an = 8
	goto u
v:
	I = H
	goto w
x:
	ao = 4
	goto y
z:
	K = J
	goto A
B:
	ap = 2
	goto C
D:
	aq = L
	goto E
F:
	aN = Fn15199(m, l0, 9158276, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		b = f
		goto b
	}
	goto G
H:
	aP = Fn15199(m, l0, 9158289, n)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		b = f
		goto b
	}
	goto I
J:
	aR = Fn15201(m, l0, p)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		b = f
		goto b
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	aT = Fn14335(m, l0, 9307553, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT <= 0 {
		b = f
		goto b
	}
	goto g
	goto g
}
func Fn19252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, e, Q, g, d, f, R, S, T, U, V, q, W, X, Y, Z int32
	var aa, r, ab, ac, c, s, t, u, n, h, v, w, x, ad, y, ae int32
	var z, A, af, ag, B, C, o, i, D, E, j, F, G, ah, ai, H int32
	var I, J, k, K, L, l, aj, p, N, O, b int32
	P = l1
	e = 0
	Q = m.G0
	g = Q - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(P)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = Fn15089(m, f, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		b = e
		goto a
	}
	U = Fn15090(m, f, g+15, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		b = e
		goto a
	}
	q = d + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	X = Fn15090(m, f, q, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		b = e
		goto a
	}
	if l2 != 0 {
		goto c
	}
d:
	r = d + 238
	ab = Fn15091(m, f, r, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		b = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if c == 1 {
		goto f
	}
	t = d + c
	u = s + d
	n = 0
	h = n
	v = n
g:
	w = h + u
	x = w + 15
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	y = h + t
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y+237))))
	z = v + ad + ae
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(z)
	A = w + 14
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y+236))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = 8
	C = af + (ag + int32(uint32(z)>>(uint(B)%32)))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(C)
	o = int32(uint32(C) >> (uint(B) % 32))
	i = h - 2
	if n-c&-2 != i {
		h = i
		v = o
		goto g
	}
	D = i + u + 15
	if c&1 == 0 {
		I = o
		J = D
		goto h
	}
	E = o
	j = D
	F = i + t + 238
i:
	G = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F-G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	H = ah + (E + ai)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(H)
	I = int32(uint32(H) >> 8)
	J = j - G
h:
	k = 1
	if I == 0 {
		b = k
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if K == c {
		b = k
		goto a
	}
	L = c - K
	l = J
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	p = aj + 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(p)
	if p&255 == p {
		b = k
		goto a
	}
	N = 1
	O = L + N
	if O != 0 {
		L = O
		l = l - N
		goto j
	}
	b = k
a:
	m.G0 = g + 16
	return b
b:
	return 0
c:
	Z = Fn15090(m, f, l2, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		b = e
		goto a
	}
	goto d
e:
	b = 1
	goto a
f:
	E = 0
	j = s + q - 1
	F = r + c
	goto i
}
func Fn19370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, B, d, C, k, D, l, n, e, o, p, E, h, F, G, H int32
	var b, i, I, J, q, K, L, N, r, O, s, P, Q, t, u, j int32
	var R, S, T, U, v, V, W, f, X, Y, Z, w, aa, ab, ac, ad int32
	var x, ae, y, z, af, A, g int32
	c = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn14808(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
	A = k
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	g = 1
b:
	m.G0 = d + 16
	return g
a:
	return 0
d:
	if uint32(l3) < uint32(k) {
		g = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if l5 != l {
		goto f
	}
	n = 0
g:
	if n != 0 {
		g = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if o != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if w != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8981098, 46, 8419852)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 16, 152, x, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = 0
j:
	z = y
k:
	if z <= 0 {
		g = c
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = af
	goto e
f:
	n = l
	goto g
h:
	p = d + 12
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if E != 0 {
		goto l
	}
	h = 0
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if l1 == i {
		goto n
	}
	if h == 0 {
		goto o
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	P = Fn14900(m, e, s, b+8, b+4, l4, l5, o, h, F, G)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		f = c
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = Fn14905(m, l4, l5, t, u, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if j != 0 {
		goto p
	}
	v = 0
q:
	Fn14404(m, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14404(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = v
c:
	m.G0 = b + 16
	z = f
	goto k
l:
	h = l0 + 280
	goto m
n:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8982367, 106, 8677337)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 16, 786690, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = c
	goto c
o:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8982367, 110, 8677337)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 16, 151, r, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = c
	goto c
p:
	S = Fn14806(m, j, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	Fn14804(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 1
	goto q
i:
	aa = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, 0, l4, l5, l1, d+12, X, Y, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = aa
	goto j
}
func Fn19808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, C, s, x, y, c, h, i, j, k, l, n, o, D, E, F int32
	var G, t, H, I, J, p, q, r, e, f, g, z, A, K, L, N int32
	var O, P, u, Q, R, S, T, U, V, v, W, B, X, Y, Z, aa int32
	var ab, w, ac, b int32
	d = 0
	C = m.G0
	s = C - 16
	m.G0 = s
	if l0 == d {
		b = d
		goto b
	}
	x = 1
	if l1 == 0 {
		b = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		b = x
		goto b
	}
	c = l1
	h = 0
	i = y
	j = d
	k = d
	l = d
	n = d
	o = d
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch D - 105 {
	case 0:
		goto i
	default:
		p = h
		q = j
		r = k
		e = l
		f = n
		g = o
	case 2:
		goto j
	case 11:
		goto k
	}
c:
	z = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		c = z
		h = p
		i = A
		j = q
		k = r
		l = e
		n = f
		o = g
		goto h
	}
	if f == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	L = Fn15981(m, f, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8989522, 118, 8530690)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 57, 104, u, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = u
b:
	m.G0 = s + 16
	return b
d:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8968760, t, 8614433)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = 0
	goto b
l:
	if j == 0 {
		p = h
		q = c
		r = k
		e = l
		f = n
		g = c
		goto c
	}
	t = 68
	goto d
e:
	p = h
	q = j
	r = k
	e = l
	f = n
	g = o
	goto c
k:
	G = Fn28015(m, 8938069, i+1)
	a = m.M
	if G == 0 {
		goto l
	}
	goto e
j:
	F = Fn28015(m, 8686215, i+1)
	a = m.M
	if F != 0 {
		goto e
	}
	if k == 0 {
		p = h
		q = j
		r = c
		e = l
		f = c
		g = o
		goto c
	}
	t = 57
	goto d
i:
	E = Fn28015(m, 8686229, i+1)
	a = m.M
	if E != 0 {
		goto e
	}
	if h == 0 {
		p = c
		q = j
		r = k
		e = c
		f = n
		g = o
		goto c
	}
	t = 46
	goto d
a:
	return 0
f:
	if e == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	S = Fn15981(m, e, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8989522, 123, 8530690)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 104, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = v
	goto b
g:
	B = 1
	if g == 0 {
		b = B
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Y = Fn15981(m, g, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		b = B
		goto b
	}
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8989522, 128, 8530690)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 104, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = w
	goto b
}
func Fn20042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, F, b, s, c, t, e, G, H, f, I, J, g, u, h int32
	var K, L, N, O, i, j, k, v, w, l, P, n, Q, R, x, S int32
	var o, p, y, z, T, A, U, B, d, V, W, C, X, D, Y, Z int32
	var aa int32
	var E, ab int64
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[80]))
	if r != 0 {
		goto e
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b <= 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 1 {
		goto g
	}
	u = q
h:
	h = *(*int32)(unsafe.Add(a, uint32(s+u<<4)+4))
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
b:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if N&1 != 0 {
		goto i
	}
	i = 0
j:
	if 0 < b {
		goto k
	}
	z = 1
l:
	Fn20158(m, l0, 68)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	if A != 0 {
		goto m
	}
n:
	if i != 0 {
		goto o
	}
p:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = E
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab & -8590458881
	D = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if D == 0 {
		goto c
	}
	if z != 0 {
		goto q
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	m.T0[D].(func(*base.Module, int32))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	return
e:
	m.T0[r].(func(*base.Module))(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto f
	}
a:
	return
g:
	c = s + 20
	t = q
r:
	e = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if e != 0 {
		goto s
	}
t:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto u
	}
v:
	g = t + 2
	if b&2147483646 != g {
		c = c + 32
		t = g
		goto r
	}
	if b&1 == 0 {
		goto b
	}
	u = g
	goto h
s:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = H
	goto t
u:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = J
	goto v
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+181)))
	i = base.B2i32(O == 0)
	goto j
k:
	j = 0
	k = 4
	v = b
	w = j
	l = j
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(P+k)))
	if n != 0 {
		goto x
	}
	o = v
	p = l
y:
	y = w + 1
	if y < o {
		k = k + 16
		v = o
		w = y
		l = p
		goto w
	}
	z = base.B2i32(p == 0)
	goto l
x:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	Fn20039(m, n, l1, base.B2i32(i == j))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 2 {
		goto z
	}
	x = l
A:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = S
	p = x
	goto y
z:
	x = 1
	goto A
m:
	m.T0[A].(func(*base.Module))(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		goto B
	}
C:
	Fn20011(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto p
B:
	d = B
D:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+152)))
	W = V&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(W)
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C != 0 {
		d = C
		goto D
	}
	goto C
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if Y != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn20457(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var b, h, i, j, k, l int64
	var n, o, g, p, q, c, r, s, t, u, d, v, e, f, w, x int32
	b = l2
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto c
	}
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint64(h) < uint64(b+base.I64_extend_i32_u(g)+9) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = q + g
	if uint64(b) <= 11 {
		goto e
	}
	if uint64(b) <= 255 {
		goto f
	}
	if uint64(b) <= 65535 {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b)
	j = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	k = int64(uint64(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(k)
	l = int64(uint64(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(l)
	u = l1 | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u)
	d = 5
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = d + v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if l3 == 0 {
		goto b
	}
	f = base.I32_wrap_i64(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + f
	if f == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, w+e, l3, f)
b:
	x = m.G0
	m.G0 = x + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn20463(m, l0, l1, b, l3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
	return
e:
	r = base.I32_wrap_i64(b)<<4 | l1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	d = 1
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b)
	s = l1 | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	d = 2
	goto a
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b)
	i = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(i)
	t = l1 | 208
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	d = 3
	goto a
}
func Fn20463(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var k, h, i, e, d, c, b, l, n, o, p, q, r, s, t, f int32
	var u, g, v int32
	var j int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = k + base.I32_wrap_i64(l2)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto d
	}
	e = 100
e:
	if uint32(e) < uint32(h+9) {
		goto f
	}
	d = e
g:
	j = base.I64_extend_i32_u(d)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(o) <= uint32(b) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(p) <= uint32(b) {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(q) {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	if uint32(d) <= uint32(r) {
		g = b
		goto b
	}
a:
	s = Fn19944(m, c, b, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	f = s
j:
	if f != 0 {
		g = f
		goto b
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(u)
	return
d:
	e = i << 1
	goto e
f:
	d = h + 109
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	Fn20457(m, l0, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	return
h:
	l = Fn19943(m, c, j)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = l
		goto j
	}
c:
	return
i:
	if 129 <= uint32(d) {
		goto a
	}
	g = b
	goto b
}
func Fn20479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, i, f, j, g, k, h, l, c, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_, _, _, _ = y, A, Q, S
	b = l1
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		goto o
	}
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c != 0 {
		goto q
	}
r:
	if l0 == 0 {
		goto d
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(E) <= uint32(b) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(F) <= uint32(b) {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(H) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	if d != 0 {
		b = d
		goto h
	}
	return
i:
	Fn20133(m, l0, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto j
	}
a:
	return
k:
	Fn19924(m, l0, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto l
m:
	Fn20133(m, l0, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto n
o:
	Fn19924(m, l0, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto p
d:
	L = *(*int32)(unsafe.Add(a, _consts[82]))
	if L != 0 {
		goto t
	}
u:
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[U].(func(*base.Module, int32))(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
q:
	if l0 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(n) <= uint32(c) {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(o) <= uint32(c) {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(q) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto b
f:
	u = *(*int32)(unsafe.Add(a, _consts[82]))
	if u != 0 {
		goto w
	}
x:
	C = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto r
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if s == 0 {
		goto f
	}
	Fn19923(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
v:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto b
w:
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = B - 1
	goto x
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if J == 0 {
		goto d
	}
	Fn19923(m, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
t:
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25704416
	R = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = R - O
	S = 25704452
	T = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = T - 1
	goto u
}
func Fn20662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, C, k, l, c, D, n, E, v, o, q, f, d, b, e, F int32
	var r, G, H, w, x, s, I, J, K, L, g, N, O, P, Q, t int32
	var y, R, S, T, z, A, u, p, U, V, W, X, Y, h, i, B int32
	_ = J
	j = 0
	C = m.G0
	k = C - 16
	m.G0 = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if D&128 == j {
		o = j
		goto d
	}
	if l == 0 {
		goto e
	}
	n = l
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(n)+55)))
	if E&3 == 2 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v != 0 {
		n = v
		goto g
	}
	o = j
d:
	if l == 0 {
		goto e
	}
	q = l4
	f = l3
	d = j
	b = l
	e = -1
i:
	if l4 != 0 {
		goto j
	}
	if b == o {
		h = d
		i = e
		goto a
	}
k:
	if f == l5 {
		h = d
		i = e
		goto a
	}
	r = Fn20686(m, l0, b, l2, 0, 1, k+12, d, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if H&8 != 0 {
		goto l
	}
	w = 52
m:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b+w))))
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if I <= s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g = L + s*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if O != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	t = P + Q*20
	y = t - 19
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if R != 0 {
		goto p
	}
	T = 250
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(t-4))) = b
f:
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if z == 0 {
		goto c
	}
	A = z ^ -1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = *(*int32)(unsafe.Add(a, uint32(p)+64))
	V = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if U+V < 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+108))
	*(*int32)(unsafe.Add(a, uint32(X+A<<2))) = Y
c:
	h = b
	i = r
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B != 0 {
		q = q + 4
		f = f + 1
		d = h
		b = B
		e = i
		goto i
	}
e:
	m.G0 = k + 16
	return
h:
	o = n
	goto d
j:
	if b == o {
		h = d
		i = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F != 0 {
		goto k
	}
	h = d
	i = e
	goto a
b:
	return
l:
	w = 50
	goto m
n:
	J = Fn20127(m, c, 142, f, r, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto o
p:
	Fn20118(m, c, t-20, b, -6)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto f
q:
	Fn20684(m, p, u, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, x, h, y, i, l, z, q, A, n, o, r, B, C, s, t int32
	var j, p, d, D, k, u, E, F, G, b, H, v, I, J, K, L int32
	var N, f, O, P, Q, c int32
	var g, w int64
	e = 0
	x = m.G0
	h = x - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y == e {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if i == 0 {
		c = e
		goto a
	}
	l = l1
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch z - 136 {
	case 0, 3:
		goto d
	default:
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i)+20)))
	if A != 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n <= 0 {
		c = e
		goto a
	}
	o = n<<4 + i - 8
	r = n + 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&2 == 0 {
		goto f
	}
	t = 2
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	d = Fn20084(m, p, 68)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if d == 0 {
		c = t
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	k = 0
	u = Fn20499(m, j, k, k, k, h+8, d, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if F != 0 {
		goto g
	}
	base.MemoryCopy(m, d, l1, int32(68))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = u
	b = Fn19943(m, p, 53)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if b != 0 {
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = Fn20509(m, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+44)) = w
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = f
	O = 139
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f
	P = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q&-65793 | 65536
	c = f
a:
	m.G0 = h + 16
	return c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if q != 0 {
		l = q
		goto c
	}
	c = e
	goto a
f:
	s = r - 1
	if 2 <= s {
		o = o - 16
		r = s
		goto e
	}
	c = e
	goto a
b:
	return 0
g:
	Fn20386(m, p, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = t
	goto a
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(v)
	I = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(I)
	J = 180
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	goto i
}
func Fn21154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, q, g, b, G, aw, H, w, ax, r, h, I, x, J, K, L int32
	var N, ay, az, i, aA, aB, O, aC, j, P, aD, s, Q, R, aE, S int32
	var c, T, U, d, y, V, W, X, z, Y, k, Z, t, aa, A, ab int32
	var ac, B, u, ad, ae, af, ag, ah, ai, aF, aj, e, C, aG, aH, ak int32
	var aI, aJ, aK, D, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, al, aV int32
	var aW, f, E, l, am, aX, n, an, aY, ao, o, ap, F, aq, ar, as int32
	var at, aZ, a0, p, a1, a2, au, a3, a4, a5 int32
	var a6, a7, v, a8, a9, ba, bb int64
	_, _ = aP, aR
	av = m.G0
	q = av - 16
	m.G0 = q
	g = l1 + l2<<5
	b = g + 8
	G = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aw = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if G <= aw {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(H)))
	ax = m.G0
	r = ax - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	x = I & 255
	if 0 <= I {
		goto h
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	K = J & 255
	if 0 <= J {
		goto i
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if 0 <= L {
		goto j
	}
	N = 1
	ay = Fn21152(m, h+N, r+8)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az & 2147483647
	i = ay + N
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	aA = Fn21152(m, i+h, g+32)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = aA + aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	m.G0 = r + 16
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = aC
k:
	P = j + w
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aD != 0 {
		goto l
	}
	s = 0
m:
	Q = 1
	R = s + Q
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s+(j+w)+Q))))
	if aE == 0 {
		s = R
		goto m
	}
	S = R + j
	c = S + w
	T = S
	U = s + 2
n:
	d = q + 8
	y = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= y {
		goto o
	}
	V = 255
	W = y & V
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	z = X & V
	if 0 <= X {
		goto p
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	k = (Y&127 | W<<14) & 2080895
	if 0 <= Y {
		goto q
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	t = (z<<14 | Z&127) & 2080895
	if 0 <= Z {
		goto r
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	A = aa | k<<14
	ab = base.I32_extend8_s(aa)
	if 0 <= ab {
		goto s
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	B = ac&255 | t<<14
	u = t | k<<7
	if 0 <= ac {
		goto t
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	ae = ad&255 | A<<14
	if 0 <= ad {
		goto u
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ah = ag&255 | B<<14
	ai = ae & 2080895
	if 0 <= ag {
		goto v
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aj = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ah<<8&532709120|(aF|ai<<(uint(aj)%32))) | base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|u<<4)<<32
	e = 9
a:
	C = e + T
	if C < G {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == 0 {
		goto b
	}
x:
	ak = l2 + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aI <= ak {
		goto b
	}
	Fn21154(m, l0, l1, ak)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aK != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 0 {
		goto y
	}
z:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	a8 = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	al = Fn21160(m, l0, a8+(base.I64_extend_i32_s(l2)<<31+a9<<37)+68719476736)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al == 0 {
		goto b
	}
A:
	aW = m.G0
	f = aW - 16
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	F = ap & 255
	if 0 <= ap {
		goto C
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	ar = aq & 255
	if 0 <= aq {
		goto D
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	if 0 <= as {
		goto E
	}
	at = 1
	aZ = Fn21152(m, o+at, f+8)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0 & 2147483647
	p = aZ + at
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	a1 = Fn21152(m, p+o, g+32)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = a1 + a2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = f + 16
	if a5 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
b:
	m.G0 = q + 16
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	i = 2
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x<<7&16256 | K
	i = 3
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K<<7&16256 | x<<14&2080768 | L
	i = 4
	goto d
l:
	c = P
	T = j
	U = 1
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(y) & 255
	e = 1
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(W<<7&16256 | z)
	e = 2
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(k | z<<7&16256)
	e = 3
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(t | k<<7)
	e = 4
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(A|t<<7) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
	e = 5
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(B|A<<7&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>18))<<32
	e = 6
	goto a
u:
	af = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ae&-266354561|B<<(uint(af)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(u)>>11))<<32
	e = af
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ah&-266354561|ai<<7) | base.I64_extend_i32_u(int32(uint32(u)>>4))<<32
	e = 8
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG + U
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6 + a7
	j = C
	goto k
c:
	return
y:
	aL = *(*int32)(unsafe.Add(a, _consts[82]))
	if aL != 0 {
		goto F
	}
G:
	aT = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[aT].(func(*base.Module, int32))(m, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	goto z
F:
	aM = *(*int32)(unsafe.Add(a, _consts[84]))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = 25704416
	aQ = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aQ - aN
	aR = 25704452
	aS = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = aS - 1
	goto G
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3 + n + 1
	a4 = Fn21152(m, an, f+8)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bb = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ba + bb
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4 + l + n
	goto f
B:
	am = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if l < am {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto f
I:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	n = 0
K:
	an = n + (aX + l)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if aY != 0 {
		goto H
	}
	ao = n + 1
	if l-am+ao != 0 {
		n = ao
		goto K
	}
	goto J
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	p = 2
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F<<7&16256 | ar
	p = 3
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar<<7&16256 | F<<14&2080768 | as
	p = 4
	goto e
}
func Fn21157(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, i, S, e, j, o, p, T, U, V, k, W, l, q, n int32
	var r, s, c, X, f, g, t, u, h, v, w, x, y, z, A, B int32
	var C, b, D, E, F, G, H int32
	var I, J, K, Y, Z, L, d, aa, ab, ac, ad, ae, N, O, af, ag int64
	var ah, ai, aj, ak, al, P int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	i = l0 + R*104
	S = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if S == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if e == 0 {
		goto a
	}
	j = i + 80
	I = *(*int64)(unsafe.Add(a, uint32(j)+88))
	J = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	K = base.I64_rem_u_s(I, J)
	o = e + base.I32_wrap_i64(K)<<2 + 8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	l = p
	L = J
	d = I
c:
	aa = base.I64_div_u_s(d, L)
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if r == 4 {
		goto d
	}
	s = 3
e:
	if q <= 16 {
		goto f
	}
	c = int32(uint32(q-8) >> (uint(s) % 32))
g:
	ab = base.I64_rem_u_s(aa, base.I64_extend_i32_u(c))
	if d == 0 {
		goto h
	}
	f = base.I32_wrap_i64(ab)
	g = n + 8
	if r == 4 {
		goto i
	}
	C = g + f<<3
	N = *(*int64)(unsafe.Add(a, uint32(C)))
	if N == 0 {
		goto a
	}
	b = C
	D = f
	E = c + 1
	O = N
j:
	af = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	al = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if d == af+(ag<<48|O<<56|ah<<40|ai<<32|aj<<24|ak<<16|al<<8) {
		goto k
	}
	F = E - 1
	if F == 0 {
		goto a
	}
	G = base.I32_rem_u_s(D+1, c)
	H = g + G<<3
	P = *(*int64)(unsafe.Add(a, uint32(H)))
	if P != 0 {
		b = H
		D = G
		E = F
		O = P
		goto j
	}
a:
	return 0
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = Fn21160(m, T, base.I64_extend32_s(K)+base.I64_extend_i32_u(V+65536)<<37)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	if k == 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(j)+88))
	Z = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	l = k
	L = Z
	d = Y
	goto c
l:
	return 0
d:
	s = 2
	goto e
f:
	c = 1
	goto g
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	return X
i:
	t = g + f<<2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto a
	}
	h = t
	v = f
	w = u
	x = c + 1
m:
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if ac|(base.I64_extend_i32_u(w<<24)|ad<<16|ae<<8) == d {
		goto n
	}
	y = x - 1
	if y == 0 {
		goto a
	}
	z = base.I32_rem_u_s(v+1, c)
	A = g + z<<2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		h = A
		v = z
		w = B
		x = y
		goto m
	}
	goto a
n:
	return 1
k:
	return 1
}
func Fn21178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, D, u, E, F, G, d, b, v, f, g, j, k, l, H, e int32
	var n, I, w, J, c, o, K, L, N, x, p, O, P, Q, R, q int32
	var y, z, S, T, U, A, V int32
	var h, r, W, X, Y, B, C, s, t, Z int64
	_ = I
	i = 0
	D = m.G0
	u = D - 16
	m.G0 = u
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if i < E {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if A != 0 {
		goto h
	}
b:
	m.G0 = u + 16
	return
f:
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r < h {
		s = r
		t = h
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if F <= 0 {
		s = r
		t = h
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G == 0 {
		goto i
	}
	B = h
j:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	s = C
	t = B
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[T].(func(*base.Module, int32, int64, int32, int32))(m, l0, t-s, l2, l1+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto g
i:
	d = l1 + 28
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = b * 12
	f = 1
	g = b
	j = 4
	k = i
	l = i
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if H != 0 {
		goto l
	}
m:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	B = Y
	goto j
l:
	e = b * l
	n = e + b
	I = base.B2i32(b <= 0)
	if b <= 0 {
		p = e
		goto d
	}
	if f < g {
		goto n
	}
	w = f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = J + k
	o = e
p:
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if K == 0 {
		goto q
	}
	x = o + 1
	if x < n {
		c = c + 12
		o = x
		goto p
	}
	p = w
d:
	if p != n {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32))(m, l0, d, b, O+e*12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b <= 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = R + j
	y = e
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	z = y + 1
	if z < n {
		q = q + 12
		y = z
		goto r
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if S == 0 {
		f = b + f
		g = b + g
		j = j + v
		k = k + v
		l = l + 1
		goto k
	}
	goto m
n:
	w = g
	goto o
q:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	p = o
	goto d
a:
	return
h:
	Fn21205(m, l0, A, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, p, ah, g, k, ai, C, q, aj, D, r, E, s, b, c, t int32
	var F, G, H, u, I, h, J, l, K, v, L, N, w, n, O, P int32
	var Q, R, S, T, ak, U, d, e, V, x, al, W, am, an, ao, y int32
	var ap, aq, X, Y, ar, o, as, Z, aa, at, z, f, ab, ac, A, au int32
	var ad, av, aw, ax, B, ay, az, ae, af, aA int32
	var i, j int64
	ag = m.G0
	p = ag - 16
	m.G0 = p
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ah != 0 {
		z = l2
		f = l3
		goto c
	}
	g = l2
	k = l3
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(ai)+120))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	D = q + aj
	if D+k < C {
		z = g
		f = k
		goto c
	}
	r = 0
	E = C - D
	if E <= r {
		o = r
		goto d
	}
	s = r
i:
	b = g + s
	c = p + 8
	t = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= t {
		goto j
	}
	F = 255
	G = t & F
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	u = H & F
	if 0 <= H {
		goto k
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	h = (I&127 | G<<14) & 2080895
	if 0 <= I {
		goto l
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	l = (u<<14 | J&127) & 2080895
	if 0 <= J {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	v = K | h<<14
	L = base.I32_extend8_s(K)
	if 0 <= L {
		goto n
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	w = N&255 | l<<14
	n = l | h<<7
	if 0 <= N {
		goto o
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	P = O&255 | v<<14
	if 0 <= O {
		goto p
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	S = R&255 | w<<14
	T = P & 2080895
	if 0 <= R {
		goto q
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	U = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(S<<8&532709120|(ak|T<<(uint(U)%32))) | base.I64_extend_i32_u(int32(uint32(L)>>3)&U|n<<4)<<32
	d = 9
a:
	e = d + s
	if e < E {
		s = e
		goto i
	}
	V = e + q
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(V) <= uint32(x) {
		goto r
	}
	if x != 0 {
		goto s
	}
	W = 64
t:
	i = base.I64_extend_i32_s(W)
u:
	if uint64(i) < uint64(base.I64_extend_i32_u(V)) {
		i = i << 1
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = Fn19928(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		goto e
	}
	y = Fn19932(m, am, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(i)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = y
	Y = aq
v:
	if e != 0 {
		goto w
	}
x:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ar + e
	o = e
d:
	Fn21195(m, l0, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	Z = k - o
	aa = g + o
	at = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if at == 0 {
		g = aa
		k = Z
		goto h
	}
	z = aa
	f = Z
c:
	if f <= 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = ab + f
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ac) <= uint32(A) {
		goto y
	}
	if A != 0 {
		goto z
	}
	ad = 64
A:
	j = base.I64_extend_i32_s(ad)
B:
	if uint64(j) < uint64(base.I64_extend_i32_u(ac)) {
		j = j << 1
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = Fn19928(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto g
	}
	B = Fn19932(m, av, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if B == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(j)
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = B
	af = az
C:
	if f != 0 {
		goto D
	}
E:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aA + f
f:
	m.G0 = p + 16
	return
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(t) & 255
	d = 1
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(G<<7&16256 | u)
	d = 2
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(h | u<<7&16256)
	d = 3
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l | h<<7)
	d = 4
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(v|l<<7) | base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
	d = 5
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(w|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	d = 6
	goto a
p:
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(P&-266354561|w<<(uint(Q)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
	d = Q
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(S&-266354561|T<<7) | base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
	d = 8
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	o = e
	goto d
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = al
	Y = q
	goto v
s:
	W = x
	goto t
b:
	return
w:
	base.MemoryCopy(m, X+Y, g, e)
	goto x
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto f
y:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = au
	af = ab
	goto C
z:
	ad = A
	goto A
D:
	base.MemoryCopy(m, ae+af, z, f)
	goto E
}
func Fn21461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, e, h, u, i, v, w, x, y, z, A, j, k, B int32
	var C, D, g, E, F, l, G, H, I, J, n, K, L, N, f, o int32
	var p, q, O, P, Q, R, d, S, r, T, U, V, W, X, c, Y int32
	var Z int32
	var aa int64
	_, _ = B, O
	s = m.G0
	b = s - 32
	m.G0 = b
	Fn21711(m, l0, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if e&2097152 == 0 {
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
i:
	if l0 == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if F&8 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if l != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[87]))
	if I <= 0 {
		goto b
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	if J&4194304 != 0 {
		goto l
	}
	n = 9294640
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn21522(m, l0, 8886800, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	Fn21362(m, l0, l1, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn21362(m, l0, l1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if o == 0 {
		goto d
	}
	p = o - 1
	*(*int32)(unsafe.Add(a, uint32(f)+444)) = p
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto n
	}
o:
	Fn22000(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto p
	}
q:
	m.G0 = b + 32
	return
a:
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		g = e
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if i == 0 {
		g = e
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if v&2 != 0 {
		goto r
	}
	j = i
	k = e
s:
	B = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(uint32(k&524288)>>19))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	g = D
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = g | 2097152
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+920)) = 2000
	Fn21769(m, l0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	j = z
	k = A
	goto s
h:
	Fn21460(m, l0, l1, b+31)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if G <= 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[87]))
	if 0 < H {
		goto k
	}
	goto b
l:
	n = 9357320
	goto m
n:
	O = Fn21733(m, q, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn22007(m, l1, 8523134)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if S&8 == 0 {
		c = d
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if r != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, _consts[87]))
	if V <= 0 {
		c = d
		goto c
	}
u:
	Fn21522(m, l0, 8933828, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = X
c:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+488)))
	Z = Y | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(Z)
	goto q
t:
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if T <= 0 {
		c = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	if 0 < U {
		goto u
	}
	c = d
	goto c
}
func Fn21588(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, b, t, h, e, u, v, w, x, i, d, y, j, z, A int32
	var B, C, c, D, E, k, F, G, H, I, J, K, l, n, L, o int32
	var N, p, O, q, P, Q, R, S, T, U, V int32
	var W, r, f int64
	g = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	W = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	r = Fn21904(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if h == 0 {
		c = g
		goto a
	}
	e = h
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto h
	}
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if y&8 == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if j != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[88]))
	if B <= 0 {
		c = d
		goto a
	}
j:
	Fn21523(m, l0, 8444238, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = d
a:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if c != 0 {
		goto k
	}
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+440)))
	if J&4 != 0 {
		goto e
	}
	if D&256 != 0 {
		goto e
	}
	if r < 0 {
		goto m
	}
	f = r - W
n:
	if uint64(f) < 2000 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	l = K & 134217728
	if 0 <= f {
		goto o
	}
	if l == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if p != 0 {
		goto p
	}
q:
	q = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Fn21517(m, l0, 8540969, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	if l1 == 0 {
		goto d
	}
	switch int32(2) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	V = U | 2048
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(V)
e:
	m.G0 = b + 32
	return
b:
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != 0 {
		e = i
		goto g
	}
	c = g
	goto a
i:
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if z <= 0 {
		c = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	if 0 < A {
		goto j
	}
	c = d
	goto a
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto u
	}
v:
	Fn21517(m, l0, 8444199, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
f:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	I = H&65407 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(I)
	goto l
u:
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if F <= 0 {
		goto f
	}
	goto v
m:
	f = -1
	goto n
o:
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if n != 0 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	o = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn21517(m, l0, 8541027, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto c
w:
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if L <= 0 {
		goto c
	}
	goto x
p:
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if O <= 0 {
		goto c
	}
	goto q
t:
	S = Fn21384(m, l1)
	a = m.M
	if S != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = T | 4
	goto d
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = R | 4
	goto d
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = Q & -5
	goto d
}
func Fn21706(m *base.Module, l0 int32) {
	a := m.M
	var aE, b, v, d, w, R, x, e, y, S, T, z, A, U, V, W int32
	var h, i, B, j, aF, aG, aH, k, aI, l, aJ, X, aK, aL, aM, aN int32
	var aO, Y, Z, aP, aQ, aa, aR, C, ab, D, f, E, ac, ad, F, G int32
	var ae, af, ag, n, o, c, p, ah, aS, H, I, J, ai, aj, ak, al int32
	var K, q, aT, aU, aV, r, aW, s, aX, am, aY, aZ, a0, a1, a2, an int32
	var ao, a3, a4, ap, a5, L, aq, N, g, O, ar, as, P, Q, at, au int32
	var av, t, u, aw, a6, a7 int32
	var a8, ax, ay, a9, ba, az, aA, aB, bb, bc, aC, aD int64
	aE = m.G0
	b = aE - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	if v != 0 {
		goto i
	}
j:
	c = l0 + 60
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(p) < uint32(ah) {
		goto k
	}
l:
	aj = -1
	ak = -1
	al = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	if al == 0 {
		goto g
	}
	K = l0 + 16
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(q) < uint32(aT) {
		goto o
	}
	r = 0
p:
	if r != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if s == 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1032)))
	if aX&8 == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+2024))
	if am != 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[87]))
	if a0 <= 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn21522(m, s, 8430585, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
a:
	Fn21994(m, K, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = int32(uint32(an) >> 6)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ao) < uint32(a3) {
		goto u
	}
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = 0
	aq = -1
	N = a5 + 1
	g = int32(uint32(N) >> 6)
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(O) <= uint32(g) {
		t = aq
		u = L
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int64)(unsafe.Add(a, uint32(ar+g<<3)))
	aC = int64(uint64(bc) >> (uint(base.I64_extend_i32_u(N)) % 64))
	if aC == 0 {
		goto w
	}
	av = N + base.I32_wrap_i64(base.I64_ctz(aC))
x:
	t = av
	u = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = t
	if u != 0 {
		goto n
	}
g:
	m.G0 = b + 32
	return
h:
	Fn21709(m, l0, aw)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = a7
	goto g
i:
	d = l0 + 60
	w = 0
	R = -1
	x = v + 1
	e = int32(uint32(x) >> 6)
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(y) <= uint32(e) {
		h = R
		i = w
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int64)(unsafe.Add(a, uint32(S+e<<3)))
	ax = int64(uint64(a8) >> (uint(base.I64_extend_i32_u(x)) % 64))
	if ax == 0 {
		goto y
	}
	W = x + base.I32_wrap_i64(base.I64_ctz(ax))
z:
	h = W
	i = 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	if i != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 0
	goto j
C:
	z = e<<3 + S + 8
	A = T << 6
	U = T + y
D:
	ay = *(*int64)(unsafe.Add(a, uint32(z)))
	if ay == 0 {
		goto E
	}
	W = base.I32_wrap_i64(base.I64_ctz(ay)) - A
	goto z
y:
	if e == y-1 {
		h = R
		i = w
		goto e
	}
	T = e ^ -1
	goto C
E:
	V = U - 1
	if V != 0 {
		z = z + 8
		A = A + -64
		U = V
		goto D
	}
	h = -1
	i = w
	goto e
A:
	B = l0 + 16
F:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(j) < uint32(aF) {
		goto G
	}
	k = 0
H:
	if k != 0 {
		goto I
	}
J:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l == 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1032)))
	if aJ&8 == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+2024))
	if X != 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, _consts[87]))
	if aM <= 0 {
		goto c
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn21522(m, l, 8430585, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
c:
	Fn21994(m, B, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = int32(uint32(Y) >> 6)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Z) < uint32(aP) {
		goto M
	}
N:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = 0
	ab = -1
	D = aR + 1
	f = int32(uint32(D) >> 6)
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(E) <= uint32(f) {
		n = ab
		o = C
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int64)(unsafe.Add(a, uint32(ac+f<<3)))
	az = int64(uint64(ba) >> (uint(base.I64_extend_i32_u(D)) % 64))
	if az == 0 {
		goto O
	}
	ag = D + base.I32_wrap_i64(base.I64_ctz(az))
P:
	n = ag
	o = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	if o != 0 {
		goto F
	}
	goto B
G:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+j<<2)))
	k = aH
	goto H
I:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI == -1059136595 {
		aw = k
		goto h
	}
	goto J
K:
	aK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if aK <= 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[87]))
	if 0 < aL {
		goto L
	}
	goto c
b:
	return
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = aQ + Z<<3
	a9 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = a9 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(Y))
	goto N
Q:
	F = f<<3 + ac + 8
	G = ad << 6
	ae = ad + E
R:
	aA = *(*int64)(unsafe.Add(a, uint32(F)))
	if aA == 0 {
		goto S
	}
	ag = base.I32_wrap_i64(base.I64_ctz(aA)) - G
	goto P
O:
	if f == E-1 {
		n = ab
		o = C
		goto f
	}
	ad = f ^ -1
	goto Q
S:
	af = ae - 1
	if af != 0 {
		F = F + 8
		G = G + -64
		ae = af
		goto R
	}
	n = -1
	o = C
	goto f
k:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	H = p
	I = aS + p<<3
	J = 0 - p<<6
T:
	aB = *(*int64)(unsafe.Add(a, uint32(I)))
	if aB != 0 {
		goto U
	}
	ai = H + 1
	if ah != ai {
		H = ai
		I = I + 8
		J = J + -64
		goto T
	}
	goto l
U:
	aj = H
	ak = base.I32_wrap_i64(base.I64_ctz(aB)) - J
	al = 1
	goto m
o:
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+q<<2)))
	r = aV
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if aW == -1059136595 {
		aw = r
		goto h
	}
	goto r
s:
	aY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aY <= 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[87]))
	if 0 < aZ {
		goto t
	}
	goto a
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = a4 + ao<<3
	bb = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = bb & base.I64_rotl(int64(-2), base.I64_extend_i32_u(an))
	goto v
V:
	P = g<<3 + ar + 8
	Q = as << 6
	at = as + O
W:
	aD = *(*int64)(unsafe.Add(a, uint32(P)))
	if aD == 0 {
		goto X
	}
	av = base.I32_wrap_i64(base.I64_ctz(aD)) - Q
	goto x
w:
	if g == O-1 {
		t = aq
		u = L
		goto d
	}
	as = g ^ -1
	goto V
X:
	au = at - 1
	if au != 0 {
		P = P + 8
		Q = Q + -64
		at = au
		goto W
	}
	t = -1
	u = L
	goto d
}
func Fn22031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32) int32 {
	a := m.M
	var n, d, b, o, f, c, p, j, q, r, s, t, u, k, v, w int32
	var x, y, h, z, A, B, l, C, e int32
	var g, i int64
	n = m.G0
	d = n - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l6)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+1033))
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	f = 43
	if l4|l5 < 0 {
		e = f
		goto a
	}
	g = l5 - l4
	if g < 0 {
		e = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	i = base.I64_extend_i32_u(l1)
	if g < i {
		e = f
		goto a
	}
	if o&2097152 != 0 {
		goto d
	}
	if l3&16 == 0 {
		goto d
	}
	if g != i {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if p&8 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if j != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	if s <= 0 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l5
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l4
	Fn21528(m, b, 9007401, d+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
b:
	if 125 < uint32(l1) {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 64
	if l1 == 0 {
		goto f
	}
	base.MemoryCopy(m, c+200, l0, l1)
f:
	*(*int32)(unsafe.Add(a, uint32(l7))) = l1
	e = 0
a:
	m.G0 = d + 32
	return e
d:
	if base.B2i32(l1 == 0)&base.B2i32(g != i) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = l5 - (l4 + base.I64_extend_i32_u(l1))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if u&8 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if k != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, _consts[90]))
	if x <= 0 {
		goto c
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Fn21524(m, b, 8541433, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if h == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	l = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, h, z|256, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if l != 0 {
		e = l
		goto a
	}
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q <= 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[89]))
	if 0 < r {
		goto h
	}
	goto b
e:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if v <= 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[90]))
	if 0 < w {
		goto j
	}
	goto c
k:
	e = 23
	goto a
}
func Fn22223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var q, e, f, r, g, s, t, h, i, u, j, v, w, k, l, x int32
	var n, b, y, c, z, d, A, o, B, p, C, D, E, F, G, H int32
	var I, J, K int32
	if l1 != 0 {
		goto g
	}
	f = 9062988
h:
	Fn22234(m, l0, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 1
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if uint32(s) < uint32(l1) {
		goto j
	}
	h = g
k:
	if l2 != 0 {
		goto l
	}
	i = 9062959
m:
	Fn22234(m, l0, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 1
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if uint32(v) < uint32(l2) {
		goto o
	}
	k = j
p:
	if l3&31 != 0 {
		goto q
	}
	l = 0
r:
	if l == 0 {
		goto s
	}
	n = k
t:
	b = l4 & -5
	if base.B2i32(b != 1)&base.B2i32(uint32(l4) <= 6) == 0 {
		goto u
	}
	c = n
v:
	if base.B2i32(l4 == 3)&base.B2i32(9 <= l3) == 0 {
		goto w
	}
x:
	Fn22234(m, l0, 9063016)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 1
d:
	if 2 <= l5 {
		goto y
	}
	o = d
z:
	if l6 != 0 {
		goto A
	}
	p = o
B:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if C&16 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	if D == 0 {
		goto e
	}
	Fn22234(m, l0, 8700838)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	if l7 == 0 {
		goto f
	}
	if l7 != 64 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	if F&4 == 0 {
		goto b
	}
	if b != 2 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if G&4096 == 0 {
		goto f
	}
b:
	Fn22234(m, l0, 9063146)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if I&16 == 0 {
		goto c
	}
	Fn22234(m, l0, 9063176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	Fn22232(m, l0, 8999750)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 < 0 {
		goto C
	}
	e = 0
D:
	if uint32((l1+7)&-8) < 536870905 {
		g = e
		goto i
	}
	f = 8803206
	goto h
C:
	Fn22234(m, l0, 9063091)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = 1
		goto D
	}
a:
	return
j:
	Fn22234(m, l0, 9062891)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 1
	goto k
l:
	if 0 <= l2 {
		j = h
		goto n
	}
	i = 9062930
	goto m
o:
	Fn22234(m, l0, 9062851)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 1
	goto p
q:
	l = base.B2i32(base.I32_popcnt(l3) == 1)
	goto r
s:
	Fn22234(m, l0, 9063065)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 1
	goto t
u:
	Fn22234(m, l0, 9063119)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 1
	goto v
w:
	if 7 < l3 {
		d = c
		goto d
	}
	if base.B2i32(l4 == 4)|base.B2i32(b == 2) == 0 {
		d = c
		goto d
	}
	goto x
y:
	Fn22234(m, l0, 9063241)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 1
	goto z
A:
	Fn22234(m, l0, 9063206)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 1
	goto B
E:
	return
f:
	if p == 0 {
		goto E
	}
	goto c
	goto c
}
func Fn22623(m *base.Module, l0 int32) {
	a := m.M
	var h, w, x, b, y, z, A, B, i, C, D, E, d, j, k, l int32
	var n, F, G, o, H, I, c, f, p, J, g, e, K, L, N, O int32
	var P, q, Q, r, s, t, u, v, R, S, T int32
	h = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < h {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if z != 63 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if B == 0 {
		goto d
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 122
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[C].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < E {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 0 < I {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	T = m.G0
	m.G0 = T + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
e:
	d = 332
	j = h
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	n = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Fn22619(m, l0, 1, n, b+48+n<<2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn22619(m, l0, 0, l, b - -64 + l<<2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+b-304))) = 0
	o = j + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if o < H {
		d = d + 4
		j = o
		goto i
	}
	goto f
g:
	c = b
	f = l0 + 360
	p = 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 2
	e = *(*int32)(unsafe.Add(a, uint32(l0+332+J<<(uint(g)%32))))
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b+48+K<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(c+80))) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	O = *(*int32)(unsafe.Add(a, uint32(b - -64 + N<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(c+120))) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if P != 0 {
		goto k
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c+200))) = r
	s = r
	t = 160
l:
	*(*int32)(unsafe.Add(a, uint32(t+c))) = s
	u = 4
	v = p + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if v < R {
		c = c + u
		f = f + u
		p = v
		goto j
	}
	goto h
k:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(c+160))) = q
	Q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	s = base.B2i32(q < Q)
	t = 200
	goto l
}
func Fn22667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, S, p, T, q, U, r, s, c, e, t, u, v, w, x, y int32
	var b, f, j, k, z, V, g, A, W, X, B, Y, Z, aa, C, l int32
	var ab, d, D, ac, E, ad, n, ae, af, ag, F, G, H, I, J, ah int32
	var h, K, L, N, O, ai, P, Q, aj, ak, R, al, am, o, an, ao int32
	var ap, aq int32
	i = l2 << 2
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+S)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(T+i)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(U+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(e)+52))
	u = *(*int32)(unsafe.Add(a, uint32(e)+48))
	v = *(*int32)(unsafe.Add(a, uint32(e)+44))
	w = *(*int32)(unsafe.Add(a, uint32(e)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		f = r
		j = q
		k = p
		z = y
		for {
			V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			g = 2
			A = V << (uint(g) % 32)
			W = *(*int32)(unsafe.Add(a, uint32(v+A)))
			X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = X << (uint(g) % 32)
			Y = *(*int32)(unsafe.Add(a, uint32(u+B)))
			Z = *(*int32)(unsafe.Add(a, uint32(A+t)))
			aa = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + aa
			l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
			d = 1
			D = c + (Y+Z)>>16
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ac)
			E = c + W
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(ad)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ae)
			af = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ag)
			F = f + g
			G = b + 6
			H = k + d
			I = j + d
			J = z - d
			if J != 0 {
				b = G
				f = F
				j = I
				k = H
				z = J
				continue
			}
			break
			break
		}
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		h = G
		K = F
		L = I
		N = H
		O = ah
	} else {
		h = s
		K = r
		L = q
		N = p
		O = x
	}
	if O&1 != 0 {
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		P = 2
		Q = ai << (uint(P) % 32)
		aj = *(*int32)(unsafe.Add(a, uint32(v+Q)))
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		R = ak << (uint(P) % 32)
		al = *(*int32)(unsafe.Add(a, uint32(u+R)))
		am = *(*int32)(unsafe.Add(a, uint32(Q+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
		an = *(*int32)(unsafe.Add(a, uint32(R+w)))
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+an)))))
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(am+al)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+aj)))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aq)
	} else {
	}
	return
}
func Fn22669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, W, p, X, q, Y, r, s, b, c, t, u, v, w, x, y int32
	var d, e, j, k, z, Z, f, A, aa, ab, B, ac, C, l, ad, ae int32
	var D, af, ag, E, ah, g, n, ai, h, F, aj, G, H, ak, al, am int32
	var I, J, K, L, N, O, P, Q, R, o, an, S, T, ao, ap, U int32
	var aq, ar, V, as, at, au, av, aw int32
	i = l2 << 2
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+W)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(X+i)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(Y+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	u = *(*int32)(unsafe.Add(a, uint32(c)+48))
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		d = r
		e = s
		j = p
		k = q
		z = y
		for {
			Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			f = 2
			A = Z << (uint(f) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(u+A)))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = ab << (uint(f) % 32)
			ac = *(*int32)(unsafe.Add(a, uint32(t+B)))
			C = b + (aa+ac)>>16
			l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			ae = *(*int32)(unsafe.Add(a, uint32(B+v)))
			D = b + ae
			af = int32(*(*uint8)(unsafe.Add(a, uint32(D+l))))
			ag = *(*int32)(unsafe.Add(a, uint32(A+w)))
			E = b + ag
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(E+l))))
			g = 1
			n = int32(*(*uint8)(unsafe.Add(a, uint32(d+g))))
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			h = 3
			F = 2016
			aj = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			G = 8
			H = 63488
			ak = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			al = ai<<(uint(h)%32)&F | aj<<(uint(G)%32)&H | int32(uint32(ak)>>(uint(h)%32))
			*(*uint16)(unsafe.Add(a, uint32(e+f))) = uint16(al)
			am = ad<<(uint(h)%32)&F | ah<<(uint(G)%32)&H | int32(uint32(af)>>(uint(h)%32))
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(am)
			I = d + f
			J = e + 4
			K = j + g
			L = k + g
			N = z - g
			if N != 0 {
				d = I
				e = J
				j = K
				k = L
				z = N
				continue
			}
			break
			break
		}
		O = I
		P = J
		Q = K
		R = L
	} else {
		O = r
		P = s
		Q = p
		R = q
	}
	if x&1 != 0 {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		an = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = an << (uint(S) % 32)
		ao = *(*int32)(unsafe.Add(a, uint32(u+T)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
		U = ap << (uint(S) % 32)
		aq = *(*int32)(unsafe.Add(a, uint32(t+U)))
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(b+(ao+aq)>>16)))))
		V = 3
		as = *(*int32)(unsafe.Add(a, uint32(T+w)))
		at = int32(*(*uint8)(unsafe.Add(a, uint32(b+as+o))))
		au = *(*int32)(unsafe.Add(a, uint32(U+v)))
		av = int32(*(*uint8)(unsafe.Add(a, uint32(b+au+o))))
		aw = ar<<(uint(V)%32)&2016 | at<<8&63488 | int32(uint32(av)>>(uint(V)%32))
		*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(aw)
	} else {
	}
	return
}
func Fn22676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, S, p, T, q, U, r, s, c, e, t, u, v, w, x, y int32
	var b, f, j, k, z, V, g, A, W, X, B, Y, Z, aa, C, l int32
	var ab, d, D, ac, E, ad, n, ae, af, ag, F, G, H, I, J, ah int32
	var h, K, L, N, O, ai, P, Q, aj, ak, R, al, am, o, an, ao int32
	var ap, aq int32
	i = l2 << 2
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+S)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(T+i)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(U+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(e)+52))
	u = *(*int32)(unsafe.Add(a, uint32(e)+48))
	v = *(*int32)(unsafe.Add(a, uint32(e)+44))
	w = *(*int32)(unsafe.Add(a, uint32(e)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		b = s
		f = r
		j = q
		k = p
		z = y
		for {
			V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			g = 2
			A = V << (uint(g) % 32)
			W = *(*int32)(unsafe.Add(a, uint32(v+A)))
			X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = X << (uint(g) % 32)
			Y = *(*int32)(unsafe.Add(a, uint32(u+B)))
			Z = *(*int32)(unsafe.Add(a, uint32(A+t)))
			aa = *(*int32)(unsafe.Add(a, uint32(B+w)))
			C = c + aa
			l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(ab)
			d = 1
			D = c + (Y+Z)>>16
			ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(ac)
			E = c + W
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ad)
			n = int32(*(*uint8)(unsafe.Add(a, uint32(f+d))))
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(ae)
			af = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(af)
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(ag)
			F = f + g
			G = b + 6
			H = k + d
			I = j + d
			J = z - d
			if J != 0 {
				b = G
				f = F
				j = I
				k = H
				z = J
				continue
			}
			break
			break
		}
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		h = G
		K = F
		L = I
		N = H
		O = ah
	} else {
		h = s
		K = r
		L = q
		N = p
		O = x
	}
	if O&1 != 0 {
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		P = 2
		Q = ai << (uint(P) % 32)
		aj = *(*int32)(unsafe.Add(a, uint32(v+Q)))
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
		R = ak << (uint(P) % 32)
		al = *(*int32)(unsafe.Add(a, uint32(u+R)))
		am = *(*int32)(unsafe.Add(a, uint32(Q+t)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
		an = *(*int32)(unsafe.Add(a, uint32(R+w)))
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+an)))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+(am+al)>>16)))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+aj)))))
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aq)
	} else {
	}
	return
}
func Fn22684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, T, q, U, r, V, s, t, c, f, u, v, w, x, y, z int32
	var b, g, k, l, A, W, X, d, B, Y, e, C, Z, n, aa, ab int32
	var D, ac, E, ad, F, ae, G, af, ag, o, ah, ai, aj, H, I, J int32
	var K, L, h, N, O, P, ak, al, i, p, am, Q, R, an, ao, ap int32
	var S, aq, ar, as, at int32
	j = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(U+j)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(V+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(f)+52))
	v = *(*int32)(unsafe.Add(a, uint32(f)+48))
	w = *(*int32)(unsafe.Add(a, uint32(f)+44))
	x = *(*int32)(unsafe.Add(a, uint32(f)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		g = s
		k = q
		l = r
		A = z
		for {
			W = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			X = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			B = X << (uint(d) % 32)
			Y = *(*int32)(unsafe.Add(a, uint32(x+B)))
			e = 1
			C = c + Y<<(uint(e)%32)
			Z = int32(*(*int16)(unsafe.Add(a, uint32(g))))
			n = Z << (uint(e) % 32)
			aa = int32(*(*uint16)(unsafe.Add(a, uint32(C+n))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aa)
			ab = *(*int32)(unsafe.Add(a, uint32(B+v)))
			D = W << (uint(d) % 32)
			ac = *(*int32)(unsafe.Add(a, uint32(u+D)))
			E = c + (ab+ac)>>16<<(uint(e)%32)
			ad = int32(*(*uint16)(unsafe.Add(a, uint32(E+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(ad)
			F = 4
			ae = *(*int32)(unsafe.Add(a, uint32(D+w)))
			G = c + ae<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+F))) = uint16(af)
			ag = int32(*(*int16)(unsafe.Add(a, uint32(g+d))))
			o = ag << (uint(e) % 32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(C+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(ah)
			ai = int32(*(*uint16)(unsafe.Add(a, uint32(o+E))))
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(ai)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(aj)
			H = g + F
			I = b + 12
			J = k + d
			K = l + d
			L = A - e
			if L != 0 {
				b = I
				g = H
				k = J
				l = K
				A = L
				continue
			}
			break
			break
		}
		h = I
		N = H
		O = J
		P = K
	} else {
		h = t
		N = s
		O = q
		P = r
	}
	if y&1 != 0 {
		ak = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		al = int32(*(*int16)(unsafe.Add(a, uint32(N))))
		i = 1
		p = al << (uint(i) % 32)
		am = int32(*(*int16)(unsafe.Add(a, uint32(O))))
		Q = 2
		R = am << (uint(Q) % 32)
		an = *(*int32)(unsafe.Add(a, uint32(x+R)))
		ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+an<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ao)
		ap = *(*int32)(unsafe.Add(a, uint32(R+v)))
		S = ak << (uint(Q) % 32)
		aq = *(*int32)(unsafe.Add(a, uint32(u+S)))
		ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ap+aq)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ar)
		as = *(*int32)(unsafe.Add(a, uint32(S+w)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+as<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(at)
	} else {
	}
	return
}
func Fn22693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, T, q, U, r, V, s, t, c, f, u, v, w, x, y, z int32
	var b, g, k, l, A, W, B, X, d, C, Y, e, D, Z, n, aa int32
	var ab, E, ac, F, ad, ae, G, af, ag, o, ah, ai, aj, H, I, J int32
	var K, L, h, N, O, P, ak, al, i, p, am, Q, R, an, ao, ap int32
	var S, aq, ar, as, at int32
	j = l2 << 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(U+j)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(V+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(f)+52))
	v = *(*int32)(unsafe.Add(a, uint32(f)+48))
	w = *(*int32)(unsafe.Add(a, uint32(f)+44))
	x = *(*int32)(unsafe.Add(a, uint32(f)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		g = s
		k = q
		l = r
		A = z
		for {
			W = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			B = 4
			X = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			C = X << (uint(d) % 32)
			Y = *(*int32)(unsafe.Add(a, uint32(x+C)))
			e = 1
			D = c + Y<<(uint(e)%32)
			Z = int32(*(*int16)(unsafe.Add(a, uint32(g))))
			n = Z << (uint(e) % 32)
			aa = int32(*(*uint16)(unsafe.Add(a, uint32(D+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+B))) = uint16(aa)
			ab = *(*int32)(unsafe.Add(a, uint32(C+v)))
			E = W << (uint(d) % 32)
			ac = *(*int32)(unsafe.Add(a, uint32(u+E)))
			F = c + (ab+ac)>>16<<(uint(e)%32)
			ad = int32(*(*uint16)(unsafe.Add(a, uint32(F+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(ad)
			ae = *(*int32)(unsafe.Add(a, uint32(E+w)))
			G = c + ae<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
			ag = int32(*(*int16)(unsafe.Add(a, uint32(g+d))))
			o = ag << (uint(e) % 32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(D+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(ah)
			ai = int32(*(*uint16)(unsafe.Add(a, uint32(o+F))))
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(ai)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(aj)
			H = g + B
			I = b + 12
			J = k + d
			K = l + d
			L = A - e
			if L != 0 {
				b = I
				g = H
				k = J
				l = K
				A = L
				continue
			}
			break
			break
		}
		h = I
		N = H
		O = J
		P = K
	} else {
		h = t
		N = s
		O = q
		P = r
	}
	if y&1 != 0 {
		ak = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		al = int32(*(*int16)(unsafe.Add(a, uint32(N))))
		i = 1
		p = al << (uint(i) % 32)
		am = int32(*(*int16)(unsafe.Add(a, uint32(O))))
		Q = 2
		R = am << (uint(Q) % 32)
		an = *(*int32)(unsafe.Add(a, uint32(x+R)))
		ao = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+an<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(ao)
		ap = *(*int32)(unsafe.Add(a, uint32(R+v)))
		S = ak << (uint(Q) % 32)
		aq = *(*int32)(unsafe.Add(a, uint32(u+S)))
		ar = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ap+aq)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ar)
		as = *(*int32)(unsafe.Add(a, uint32(S+w)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+as<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(at)
	} else {
	}
	return
}
func Fn23101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aJ, b, aK, aL, aM, h, aa, aN, ab, i, ac, G, aO, aP, v, aQ int32
	var ad, H, aR, aS, j, w, ae, I, af, aT, ag, aU, aV, ah, ai, aj int32
	var ak, J, aW, aX, aY, aZ, a0, a1, k, al, a2, am, l, an, K, a3 int32
	var a4, x, a5, ao, L, a6, a7, n, y, ap, N, aq, a8, ar, a9, ba int32
	var as, at, au, d, av, O, bb, bc, bd, o, z, be, P, bf, bg, bh int32
	var bi, bj, c, e, bk, A, bl, bm, bn, bo, bp, g, B, aw, bq, br int32
	var bs, bt, bu, p, Q, bv, ax, q, ay, R, bw, bx, C, by, S, bz int32
	var bA, r, D, az, T, aA, bB, aB, bC, bD, aC, U, s, f, V, bE int32
	var aD, t, aE, W, bF, bG, E, bH, X, bI, bJ, u, F, aF, Y, aG int32
	var bK, aH, bL, bM, aI, Z int32
	_, _ = br, bt
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	m.T0[aL].(func(*base.Module, int32, int32, int32))(m, b+92, l2, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = b + 92
	aa = 0
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aN <= aa {
		ai = aa
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab != 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = 0
	H = *(*int32)(unsafe.Add(a, uint32(aQ+ad)))
	if ad <= H {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = v
	w = aS + H&2147483647
b:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = w
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ae != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+0)))
	ah = aV
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ah
	ai = 1
o:
	if ai != 0 {
		goto t
	}
u:
	m.G0 = b + 128
	return
a:
	return
p:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(ab+0))))
	if !(G < ac) {
		aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		w = aP + G - ac
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	w = aO + G
	goto b
q:
	aR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = v
	w = aR + H
	goto b
r:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ae+0))))
	af = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if af <= I {
		goto v
	}
	ag = I
w:
	ah = ag | 1610612736
	goto s
v:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ag = aT + (I - af)
	goto w
t:
	aj = 0
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	J = Fn28015(m, ak, 23893797)
	a = m.M
	if J == 0 {
		goto y
	}
	aX = Fn28015(m, ak, 23893812)
	a = m.M
	if aX != 0 {
		goto g
	}
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(aY)
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	m.T0[a0].(func(*base.Module, int32, int32, int32))(m, b+68, l2, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	k = b + 68
	al = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if a2 <= al {
		at = al
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if am != 0 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = 0
	L = *(*int32)(unsafe.Add(a, uint32(a5+ao)))
	if ao <= L {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = x
	y = a7 + L&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = y
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ap != 0 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+0)))
	as = ba
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = as
	at = 1
A:
	if at == 0 {
		goto g
	}
	if J != 0 {
		goto F
	}
	au = 2040
G:
	d = 1
H:
	av = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bb = Fn28015(m, O, 23893826)
	a = m.M
	if bb == av {
		o = av
		goto h
	}
	bc = Fn28015(m, O, 23893840)
	a = m.M
	if bc == 0 {
		o = 1
		goto h
	}
	bd = Fn28015(m, O, 23893857)
	a = m.M
	if bd != 0 {
		goto i
	}
	o = 2
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < be {
		P = z + 1860
		goto j
	}
	if J == 0 {
		P = z + o<<6 + 2040
		goto j
	}
	P = z + o<<6 + 2232
j:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if 31 < uint32(bf) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	c = b + 4
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bk = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	A = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if A == 0 {
		goto I
	}
	if e < -1 {
		goto d
	}
	if 0&base.B2i32(e == -1) != 0 {
		goto d
	}
	if e == -1 {
		goto J
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(A+e<<1))))
	if bm != 0 {
		goto d
	}
	g = e
	B = 8
k:
	if g <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aw = B | -32
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 1
l:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = Fn26720(m, z+au+o<<6, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn26714(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
i:
	p = b + 68
	Q = 0
	if d < Q {
		U = Q
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bv <= d {
		U = Q
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if ax != 0 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = *(*int32)(unsafe.Add(a, uint32(by+d<<2)))
	if 0 <= S {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r = C
	D = bA + S&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = D
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if az != 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+d<<2)))
	aC = bD
P:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aC
	U = 1
m:
	if U != 0 {
		d = d + 1
		goto H
	}
g:
	s = b + 92
	f = aj + 1
	V = 0
	if f < V {
		Z = V
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bE <= f {
		Z = V
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if aD != 0 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bH+f<<2)))
	if 0 <= X {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = E
	F = bJ + X&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = F
	aF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aF != 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+f<<2)))
	aI = bM
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aI
	Z = 1
n:
	if Z != 0 {
		aj = f
		goto x
	}
	goto u
y:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aW)
	goto z
B:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(am+0))))
	if !(K < an) {
		a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
		n = l
		y = a4 + K - an
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	y = a3 + K
	goto c
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = x
	y = a6 + L
	goto c
D:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ap+0))))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if aq <= N {
		goto U
	}
	ar = N
V:
	as = ar | 1610612736
	goto E
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ar = a8 + (N - aq)
	goto V
F:
	au = 2232
	goto G
I:
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bl)
	goto l
J:
	if e != -1 {
		g = e
		B = 8
		goto k
	}
	bo = Fn26959(m, A)
	a = m.M
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = bo
	B = bp
	goto k
d:
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto l
K:
	aw = B&31 | g<<5
	goto L
M:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+20))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(ax+d<<1))))
	if !(R < ay) {
		bx = *(*int32)(unsafe.Add(a, uint32(q)+12))
		r = q
		D = bx + R - ay
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	D = bw + R
	goto e
N:
	bz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	r = C
	D = bz + S
	goto e
O:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(az+d<<1))))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aA <= T {
		goto W
	}
	aB = T
X:
	aC = aB | 1610612736
	goto P
W:
	bB = *(*int32)(unsafe.Add(a, uint32(r)+28))
	aB = bB + (T - aA)
	goto X
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aD+f<<1))))
	if !(W < aE) {
		bG = *(*int32)(unsafe.Add(a, uint32(t)+12))
		u = t
		F = bG + W - aE
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	F = bF + W
	goto f
R:
	bI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	u = E
	F = bI + X
	goto f
S:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(aF+f<<1))))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if aG <= Y {
		goto Y
	}
	aH = Y
Z:
	aI = aH | 1610612736
	goto T
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aH = bK + (Y - aG)
	goto Z
}
func Fn23531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, aK, aL, aM, s, W, t, aN, p, X, aO, u, v, b, aP, aQ int32
	var aR, w, Y, x, aS, y, i, aT, z, A, Z, aa, ab, ac, ad, B int32
	var C, e, ae, af, aU, D, E, ag, ah, f, q, F, c, j, ai, aj int32
	var ak, G, g, al, am, d, an, aV, aW, aX, ao, aY, H, I, aZ, J int32
	var K, a0, k, ap, L, aq, a1, N, r, ar, as, O, at, au, av, h int32
	var a2, aw, P, a3, l, a4, Q, R, ax, ay, S, az, T, aA, aB, aC int32
	var aD, aE, n, aF, a5, a6, a7, aG, a8, U, a9, aH, aI, ba, aJ, bb int32
	var o, bc, bd, be, bf int32
	_ = aU
	V = 0
	aK = m.G0
	m.G0 = aK - 32
	aL = m.G0
	if aL < V {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aM {
		o = l2
		goto h
	}
	s = 0
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	t = base.I32_extend16_s(W)
	if W&17 != 0 {
		p = s
		goto i
	}
	if t&2 != 0 {
		p = l1 + 6
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = aN
i:
	X = -2
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t < 0 {
		goto p
	}
	u = t >> 5
q:
	if u <= 0 {
		x = s
		goto j
	}
	v = p
r:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(b) <= 255 {
		goto s
	}
	if uint32(b) < 8206 {
		goto k
	}
	if uint32(b) <= 12336 {
		goto t
	}
	if 264 < uint32((b+706)&65535) {
		goto k
	}
	w = base.B2i32(uint32((b+443)&65535) < 65275)
l:
	if w != 0 {
		x = s
		goto j
	}
k:
	Y = v + 2
	if uint32(Y) < uint32(p+u<<1) {
		v = Y
		goto r
	}
	x = 1
j:
	if x == 0 {
		f = X
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < 0 {
		goto u
	}
	i = y >> 5
v:
	if i <= 0 {
		f = X
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto w
	}
	z = aT
x:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if A == 48 {
		goto y
	}
	if 8 < uint32((A-49)&65535) {
		f = -1
		goto a
	}
	ab = A - 48
	if i == 1 {
		f = ab
		goto a
	}
	ac = ab
	ad = 0
z:
	B = i - 1
	C = z + 2
	e = ac
	ae = ad
A:
	if B == 0 {
		goto B
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 9 < uint32((af-48)&65535) {
		goto C
	}
	aU = base.B2i32(214748363 < e)
	if 214748363 < e {
		goto D
	}
	D = e*10 + af - 48
E:
	if 214748363 < e {
		goto F
	}
	E = ae
G:
	ag = B - 1
	if ag != 0 {
		B = ag
		C = C + 2
		e = D
		ae = E
		goto A
	}
	if E&255 != 0 {
		goto H
	}
	ah = D
I:
	f = ah
a:
	q = f
m:
	if -1 <= q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	o = l2
h:
	if o != 0 {
		goto K
	}
e:
	bf = m.G0
	m.G0 = bf + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	u = aO
	goto q
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))))
	w = aP & 1
	goto l
t:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[92]))))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ<<2)+uint32(_consts[93])))
	w = int32(uint32(aR)>>(uint(b)%32)) & 1
	goto l
u:
	i = aS
	goto v
w:
	z = l1 + 6
	goto x
y:
	Z = 1
	aa = 0
	if i != Z {
		ac = aa
		ad = Z
		goto z
	}
	f = aa
	goto a
B:
	q = -1
	goto m
C:
	q = -1
	goto m
D:
	D = e
	goto E
F:
	E = 1
	goto G
H:
	ah = -2
	goto I
J:
	F = l0 + 120
	c = V
	j = l2
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if c != 0 {
		goto L
	}
	G = 0
M:
	g = ai + G<<4
	al = G
N:
	am = 1
	d = al + am
	an = g + 16
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	switch aV - am {
	case 0:
		goto f
	default:
		g = an
		al = d
		goto N
	case 4:
		goto O
	}
P:
	o = j
	goto h
L:
	aj = *(*int32)(unsafe.Add(a, uint32(ai+c<<4)+12))
	if c < aj {
		goto Q
	}
	ak = c
R:
	G = ak
	goto M
Q:
	ak = aj
	goto R
f:
	goto P
O:
	if d-1 < -1 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aW {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if aX == 8 {
		goto S
	}
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(g+42))))
	if q != a5 {
		c = d
		goto b
	}
n:
	if j != 0 {
		U = j
		goto g
	}
	if l2 == 0 {
		U = j
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	aG = m.T0[a7].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if aG != 0 {
		U = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto e
S:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ao&1 != 0 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+36)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+40))))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = base.I32_extend16_s(ao)
	if J&2 != 0 {
		goto U
	}
	K = aZ
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J < 0 {
		goto W
	}
	k = J >> 5
X:
	ap = 0
	if ap < k {
		goto Y
	}
	L = ap
Z:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if aq&1 != 0 {
		n = 255
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	N = base.I32_extend16_s(aq)
	if N < 0 {
		goto aa
	}
	r = N >> 5
ab:
	if H < r {
		goto ac
	}
	ar = r
ad:
	as = 0
	if as <= H {
		goto ae
	}
	O = as
af:
	at = r - O
	if I < at {
		goto ag
	}
	au = at
ah:
	av = 0
	if av <= I {
		goto ai
	}
	h = av
aj:
	if K == 0 {
		goto ak
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aw = k & (k >> 31) << 1
	P = K + aw
	if L < 0 {
		goto al
	}
	l = L
am:
	a4 = base.B2i32(h < l)
	Q = base.B2i32(l < h) - a4
	if h < l {
		goto an
	}
	R = l
ao:
	if R <= 0 {
		n = Q
		goto d
	}
	if N&2 != 0 {
		goto ap
	}
	ax = a2
aq:
	ay = O<<1 + ax
	if ay == P {
		n = Q
		goto d
	}
	S = ay
	az = R + 1
	T = P
ar:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aA == aB {
		goto as
	}
	n = int32(uint32(aA-aB)>>15) | 1
d:
	aF = base.I32_extend8_s(n)
at:
	if aF != 0 {
		c = d
		goto b
	}
	goto n
T:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if (aY^-1)&1 != 0 {
		c = d
		goto b
	}
	goto n
U:
	K = l1 + 6
	goto V
W:
	k = a0
	goto X
Y:
	L = k
	goto Z
aa:
	r = a1
	goto ab
ac:
	ar = H
	goto ad
ae:
	O = ar
	goto af
ag:
	au = I
	goto ah
ai:
	h = au
	goto aj
ak:
	aF = base.I32_extend8_s(base.B2i32(h != 0))
	goto at
al:
	a3 = Fn26959(m, P+aw)
	a = m.M
	l = a3
	goto am
an:
	R = h
	goto ao
ap:
	ax = l0 + 126
	goto aq
as:
	aC = 2
	aD = 1
	aE = az - aD
	if aD < aE {
		S = S + aC
		az = aE
		T = T + aC
		goto ar
	}
	n = Q
	goto d
g:
	Fn23525(m, l0, d, U, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if aH == 0 {
		goto au
	}
	aJ = aH
av:
	Fn26450(m, aJ, d, 1, l3)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		c = d
		j = 0
		goto b
	}
c:
	return
au:
	aI = Fn26433(m, 15621, 15622, 0, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = aI
	aJ = aI
	goto av
K:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.T0[bd].(func(*base.Module, int32))(m, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn24815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a7, c, b, a8, ab, a9, ac, ad, ba, ae, bb, af, ag, bc, ah int32
	var bd, ai, aj, ak, be, bf, F, d, bg, i, al, am, bh, j, an, bi int32
	var G, k, ao, ap, H, aq, ar, as, l, n, bj, at, au, I, J, o int32
	var av, bk, K, p, aw, L, N, ax, bl, e, bm, q, ay, bn, O, r int32
	var az, aA, P, aB, aC, aD, s, bo, aE, aF, aG, t, aH, bp, Q, u int32
	var R, aI, bq, f, br, v, aJ, bs, S, w, aK, aL, T, aM, aN, aO int32
	var x, bt, aP, aQ, aR, y, aS, bu, U, z, V, aT, bv, g, bw, A int32
	var aU, bx, W, B, aV, aW, X, aX, aY, aZ, C, by, a0, a1, a2, D int32
	var a3, bz, Y, E, Z, a4, bA, a5, a6, h int32
	aa = 0
	a7 = m.G0
	c = a7 - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	if l3 == aa {
		goto m
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
	ba = Fn24822(m, l0, l1, b, c+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae <= ad {
		goto n
	}
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bb)
	af = ba
	ag = ae
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b + ag
	h = af
a:
	m.G0 = c + 16
	return h
g:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+616)))
	if ak&1 != 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	F = base.I32_extend16_s(ak)
	if F < 0 {
		goto q
	}
	d = F >> 5
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if F&2 != 0 {
		goto s
	}
	i = bg
t:
	al = 0
	if al < d {
		goto u
	}
	am = al
v:
	bh = m.G0
	j = bh - 16
	m.G0 = j
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if an&1 != 0 {
		p = 255
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = base.I32_extend16_s(an)
	if G < 0 {
		goto w
	}
	k = G >> 5
x:
	if b < k {
		goto y
	}
	ao = k
z:
	ap = 0
	if ap <= b {
		goto A
	}
	H = ap
B:
	aq = k - H
	if d < aq {
		goto C
	}
	ar = aq
D:
	as = 0
	if as <= d {
		goto E
	}
	l = as
F:
	if i != 0 {
		goto G
	}
	n = 0
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G&2 != 0 {
		goto I
	}
	at = bj
J:
	au = H<<1 + at
	if i != 0 {
		goto K
	}
	I = 0
L:
	J = i + I<<1
	if au != J {
		goto M
	}
	if n < 0 {
		goto N
	}
	K = n
O:
	if l == K {
		goto h
	}
	p = int32(uint32(l-K)>>24) | 1
b:
	m.G0 = j + 16
	aw = base.I32_extend8_s(p)
P:
	if aw != 0 {
		goto Q
	}
	a4 = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+616)))
	if a5 < a4 {
		goto R
	}
	a6 = a5 >> 5
S:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6 + b
	h = a4
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b + aj
	h = ai
	goto a
n:
	bc = Fn24823(m, l0, l1, b, c+12)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah <= 0 {
		goto g
	}
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bd)
	ai = bc
	aj = ah
	goto i
m:
	a8 = Fn24822(m, l0, l1, b, c+12)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ab {
		af = a8
		ag = ab
		goto o
	}
	a9 = Fn24823(m, l0, l1, b, c+12)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < ac {
		ai = a9
		aj = ac
		goto i
	}
	goto g
p:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aw = (be ^ -1) & 1
	goto P
q:
	d = bf
	goto r
s:
	i = l0 + 618
	goto t
u:
	am = d
	goto v
w:
	k = bi
	goto x
y:
	ao = b
	goto z
A:
	H = ao
	goto B
C:
	ar = d
	goto D
E:
	l = ar
	goto F
G:
	n = am
	goto H
h:
	p = 0
	goto b
I:
	at = l1 + 6
	goto J
K:
	I = d & (d >> 31)
	goto L
M:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	av = Fn26940(m, au, l, J, n, 65536, o, o, j+12)
	a = m.M
	if av == o {
		goto h
	}
	p = int32(uint32(av)>>24) | 1
	goto b
N:
	bk = Fn26959(m, J+I<<1)
	a = m.M
	K = bk
	goto O
Q:
	L = 0
	N = L
T:
	ax = N + 2
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(N)+uint32(_consts[94]))))
	if bl != 0 {
		N = ax
		goto T
	}
	e = (ax - 2) >> 1
	bm = m.G0
	q = bm - 16
	m.G0 = q
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ay&1 != 0 {
		u = 255
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = base.I32_extend16_s(ay)
	if O < 0 {
		goto U
	}
	r = O >> 5
V:
	if b < r {
		goto W
	}
	az = r
X:
	aA = 0
	if aA <= b {
		goto Y
	}
	P = aA
Z:
	aB = r - P
	if e < aB {
		goto aa
	}
	aC = aB
ab:
	aD = 0
	if aD <= e {
		goto ac
	}
	s = aD
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if O&2 != 0 {
		goto ae
	}
	aE = bo
af:
	aF = P<<1 + aE
	aG = 23941120
	if aF != aG {
		goto ag
	}
	if e < 0 {
		goto ah
	}
	Q = e
ai:
	if s == Q {
		goto j
	}
	u = int32(uint32(s-Q)>>24) | 1
c:
	m.G0 = q + 16
	if base.I32_extend8_s(u) == 0 {
		Z = e
		goto d
	}
	R = 0
aj:
	aI = R + 2
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(R)+uint32(_consts[95]))))
	if bq != 0 {
		R = aI
		goto aj
	}
	f = (aI - 2) >> 1
	br = m.G0
	v = br - 16
	m.G0 = v
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aJ&1 != 0 {
		z = 255
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = base.I32_extend16_s(aJ)
	if S < 0 {
		goto ak
	}
	w = S >> 5
al:
	if b < w {
		goto am
	}
	aK = w
an:
	aL = 0
	if aL <= b {
		goto ao
	}
	T = aL
ap:
	aM = w - T
	if f < aM {
		goto aq
	}
	aN = aM
ar:
	aO = 0
	if aO <= f {
		goto as
	}
	x = aO
at:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if S&2 != 0 {
		goto au
	}
	aP = bt
av:
	aQ = T<<1 + aP
	aR = 23941128
	if aQ != aR {
		goto aw
	}
	if f < 0 {
		goto ax
	}
	U = f
ay:
	if x == U {
		goto k
	}
	z = int32(uint32(x-U)>>24) | 1
e:
	m.G0 = v + 16
	if base.I32_extend8_s(z) == 0 {
		Z = f
		goto d
	}
	V = 0
az:
	aT = V + 2
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(V)+uint32(_consts[96]))))
	if bv != 0 {
		V = aT
		goto az
	}
	g = (aT - 2) >> 1
	bw = m.G0
	A = bw - 16
	m.G0 = A
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aU&1 != 0 {
		E = 255
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = base.I32_extend16_s(aU)
	if W < 0 {
		goto aA
	}
	B = W >> 5
aB:
	if b < B {
		goto aC
	}
	aV = B
aD:
	aW = 0
	if aW <= b {
		goto aE
	}
	X = aW
aF:
	aX = B - X
	if g < aX {
		goto aG
	}
	aY = aX
aH:
	aZ = 0
	if aZ <= g {
		goto aI
	}
	C = aZ
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W&2 != 0 {
		goto aK
	}
	a0 = by
aL:
	a1 = X<<1 + a0
	a2 = 23941136
	if a1 != a2 {
		goto aM
	}
	if g < 0 {
		goto aN
	}
	Y = g
aO:
	if C == Y {
		goto l
	}
	E = int32(uint32(C-Y)>>24) | 1
f:
	m.G0 = A + 16
	if base.I32_extend8_s(E) == 0 {
		Z = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	h = L
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Z + b
	h = L
	goto a
U:
	r = bn
	goto V
W:
	az = b
	goto X
Y:
	P = az
	goto Z
aa:
	aC = e
	goto ab
ac:
	s = aC
	goto ad
j:
	u = 0
	goto c
ae:
	aE = l1 + 6
	goto af
ag:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	aH = Fn26940(m, aF, s, aG, e, 65536, t, t, q+12)
	a = m.M
	if aH == t {
		goto j
	}
	u = int32(uint32(aH)>>24) | 1
	goto c
ah:
	bp = Fn26959(m, 23941120)
	a = m.M
	Q = bp
	goto ai
ak:
	w = bs
	goto al
am:
	aK = b
	goto an
ao:
	T = aK
	goto ap
aq:
	aN = f
	goto ar
as:
	x = aN
	goto at
k:
	z = 0
	goto e
au:
	aP = l1 + 6
	goto av
aw:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = y
	aS = Fn26940(m, aQ, x, aR, f, 65536, y, y, v+12)
	a = m.M
	if aS == y {
		goto k
	}
	z = int32(uint32(aS)>>24) | 1
	goto e
ax:
	bu = Fn26959(m, 23941128)
	a = m.M
	U = bu
	goto ay
aA:
	B = bx
	goto aB
aC:
	aV = b
	goto aD
aE:
	X = aV
	goto aF
aG:
	aY = g
	goto aH
aI:
	C = aY
	goto aJ
l:
	E = 0
	goto f
aK:
	a0 = l1 + 6
	goto aL
aM:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = D
	a3 = Fn26940(m, a1, C, a2, g, 65536, D, D, A+12)
	a = m.M
	if a3 == D {
		goto l
	}
	E = int32(uint32(a3)>>24) | 1
	goto f
aN:
	bz = Fn26959(m, 23941136)
	a = m.M
	Y = bz
	goto aO
R:
	a6 = bA
	goto S
}
func Fn25128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, v, w, x, d, l, e, y, z, A, n, g, B, f, h, i int32
	var b, o, C, j, p, D, E, F, q, r, s, c, t, G, H, u int32
	var I, J int32
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+472)))
	if 0 < k {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = d
	if d == e {
		g = d
		goto b
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(A)
	n = 1
e:
	if d != x {
		goto f
	}
	if n != 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = e
	g = e
b:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = l
	f = g
	h = l
g:
	if f == h {
		goto h
	}
	i = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	b = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if uint32(b) < 192 {
		c = b
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[97]))))
	if o == 0 {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[98])))
	if int32(uint32(C)>>(uint(b)%32))&1 == 0 {
		c = b
		goto a
	}
	if b&65281 != 3841 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = f
	E = Fn25129(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto k
	}
	if E == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = q + 2
	r = q
m:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	c = s
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)+8))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 4
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+int32(uint32(c)>>(uint(u)%32))&4094))))
	J = *(*int32)(unsafe.Add(a, uint32(G+I<<(uint(u)%32)+c&31<<2)))
	return J
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	f = w
	h = v
	goto g
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	n = base.B2i32(y == z)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = d + 2
	r = d
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
i:
	if i == h {
		c = b
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(j) < 768 {
		c = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>5))+uint32(_consts[99]))))
	if p == 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[100])))
	if int32(uint32(D)>>(uint(j)%32))&1 == 0 {
		c = b
		goto a
	}
	goto j
k:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	return 192
}
func Fn25747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, T, U, V, W, X, i, Y, s, Z, t, u, n, v, w, aa int32
	var o, x, y, ab, z, ac, A, ad, j, g, ae, p, af, f, ag, ah int32
	var B, d, ai, aj, b, ak, al, am, an, k, ao, C, ap, D, E, q int32
	var F, G, aq, r, H, I, ar, J, as, K, at, l, au, e, L, N int32
	var av, aw, ax, ay, O, P, Q, R, S, az, h int32
	if l1&-1024 != 55296 {
		goto e
	}
	p = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(p) < uint32(af) {
		e = p
		goto b
	}
	f = p
f:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(ag) <= uint32(f) {
		h = 0
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(ah) <= uint32(f) {
		e = f
		goto b
	}
	B = f & 6
	if 3 <= uint32(B) {
		goto g
	}
	return int32(uint32(B) >> 1)
a:
	return h
b:
	L = 0
	N = e & 65535
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(N) <= uint32(av) {
		h = L
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if N == aw|1 {
		h = L
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(e&65535) < uint32(O) {
		goto h
	}
	P = ay + (e - O)
i:
	Q = ax + P&65534
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	S = int32(uint32(R) >> 8)
	if R&128 == 0 {
		h = S
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q-1))))
	h = az<<8 | S
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l1) <= 65535 {
		goto j
	}
	if uint32(l1) <= 1114111 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ad - 1
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(T+j<<1))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(g) < uint32(ae) {
		e = g
		goto b
	}
	if uint32(g) < 64512 {
		f = g
		goto f
	}
	return int32(uint32(g)>>1) & 255 * 257
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+int32(uint32(l1)>>5)&134217726))))
	j = V + l1&63
	goto c
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W <= l1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if Y != 0 {
		goto m
	}
	s = 2040
n:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1>>14<<1+s))))
	t = int32(*(*int16)(unsafe.Add(a, uint32(i+int32(uint32(l1)>>8)&62+Z<<1))))
	u = t & 65535
	n = int32(uint32(l1) >> 4)
	v = n & 31
	if 0 <= t {
		goto o
	}
	o = 1
	x = 2
	y = i + u&32767<<(uint(o)%32) + n&24<<(uint(o)%32) + int32(uint32(v)>>(uint(x)%32))&6
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	z = n & 7 << (uint(o) % 32)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(y+z)+2)))
	A = ab<<(uint(z+x)%32)&196608 | ac
p:
	j = A + l1&15
	goto c
l:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = X - 2
	goto c
m:
	s = 128
	goto n
o:
	w = 1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(i+v<<(uint(w)%32)+u<<(uint(w)%32)))))
	A = aa
	goto p
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	b = l1 + int32(uint32(f)>>3) - aj
	if uint32(b) <= 65535 {
		goto q
	}
	if uint32(b) <= 1114111 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = at - 1
d:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(ai+l<<1))))
	e = au
	goto b
q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>5)&134217726))))
	l = al + b&63
	goto d
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if am <= b {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if ao != 0 {
		goto t
	}
	C = 2040
u:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(k+b>>14<<1+C))))
	D = int32(*(*int16)(unsafe.Add(a, uint32(k+int32(uint32(b)>>8)&62+ap<<1))))
	E = D & 65535
	q = int32(uint32(b) >> 4)
	F = q & 31
	if 0 <= D {
		goto v
	}
	r = 1
	H = 2
	I = k + E&32767<<(uint(r)%32) + q&24<<(uint(r)%32) + int32(uint32(F)>>(uint(H)%32))&6
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	J = q & 7 << (uint(r) % 32)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(I+J)+2)))
	K = ar<<(uint(J+H)%32)&196608 | as
w:
	l = K + b&15
	goto d
s:
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = an - 2
	goto d
t:
	C = 128
	goto u
v:
	G = 1
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k+F<<(uint(G)%32)+E<<(uint(G)%32)))))
	K = aq
	goto w
h:
	P = e
	goto i
}
func Fn25748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, al, p, am, L, N, an, b, q, ao, ap, aq, O, P, ar, as int32
	var C, at, au, Q, g, av, aw, ax, ay, az, aA, aB, w, r, aC, D int32
	var aD, h, aE, aF, R, i, aG, aH, j, aI, aJ, aK, aL, aM, aN, x int32
	var aO, d, S, T, aP, aQ, aR, aS, U, V, W, X, Y, aT, s, E int32
	var y, F, G, H, c, aU, aV, Z, k, aW, aX, aY, aZ, a0, a1, a2 int32
	var z, t, a3, I, a4, l, a5, a6, aa, n, a7, a8, o, a9, ba, bb int32
	var bc, bd, be, A, bf, e, ab, ac, bg, bh, bi, bj, ad, ae, af, ag int32
	var ah, bk, u, J, v, bl, bm, bn, ai, bo, K, aj, ak, bp, f, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	B = 0
	al = m.G0
	p = al - 16
	m.G0 = p
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = 1
	N = Fn26387(m, am, B, L, L, B, p+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 <= N {
		goto p
	}
q:
	f = 44032
r:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[br].(func(*base.Module, int32, int32))(m, bq, f)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bu].(func(*base.Module, int32, int32))(m, bt, f+1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if 55175 < uint32(f) {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bx].(func(*base.Module, int32, int32))(m, bw, f+28)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bA].(func(*base.Module, int32, int32))(m, bz, f+29)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		f = f + 56
		goto r
	}
a:
	return
p:
	b = B
	q = N
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ap].(func(*base.Module, int32, int32))(m, ao, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b == q {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	P = O & 65535
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(P) < uint32(ar) {
		goto b
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(as) <= uint32(P) {
		goto b
	}
	if uint32(O&6) < 3 {
		goto b
	}
	C = 0
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b < at {
		y = C
		goto g
	}
	if uint32(b) <= 65535 {
		goto t
	}
u:
	if b&-1024 != 55296 {
		goto v
	}
	D = 1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(D) < uint32(aD) {
		d = D
		goto e
	}
	h = D
w:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(aE) <= uint32(h) {
		s = 0
		goto c
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(aF) <= uint32(h) {
		d = h
		goto e
	}
	R = h & 6
	if 3 <= uint32(R) {
		goto x
	}
	E = int32(uint32(R) >> 1)
n:
	y = E
g:
	if q <= b {
		goto b
	}
	F = b
	G = y
y:
	H = 0
	c = F + 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c < aU {
		v = H
		goto h
	}
	if F <= 65534 {
		goto z
	}
A:
	if c&-1024 != 55296 {
		goto B
	}
	I = 1
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(I) < uint32(a4) {
		e = I
		goto f
	}
	l = I
C:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(a5) <= uint32(l) {
		u = 0
		goto d
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(a6) <= uint32(l) {
		e = l
		goto f
	}
	aa = l & 6
	if 3 <= uint32(aa) {
		goto D
	}
	J = int32(uint32(aa) >> 1)
o:
	v = J
h:
	if G&65535 != v {
		goto E
	}
	ai = G
F:
	if c != q {
		F = c
		G = ai
		goto y
	}
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = 1
	aj = q + K
	ak = Fn26387(m, bo, aj, K, K, 0, p+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 <= ak {
		b = aj
		q = ak
		goto s
	}
	goto q
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(b)>>8)))))
	if Q == 0 {
		y = C
		goto g
	}
	if int32(1)<<(uint(int32(uint32(b)>>5)&7)%32)&Q == 0 {
		y = C
		goto g
	}
	goto u
c:
	E = s
	goto n
e:
	S = 0
	T = d & 65535
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(T) <= uint32(aP) {
		s = S
		goto c
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if T == aQ|1 {
		s = S
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(d&65535) < uint32(U) {
		goto G
	}
	V = aS + (d - U)
H:
	W = aR + V&65534
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	Y = int32(uint32(X) >> 8)
	if X&128 == 0 {
		s = Y
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W-1))))
	s = aT<<8 | Y
	goto c
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(b) <= 65535 {
		goto I
	}
	if uint32(b) <= 1114111 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = aB - 1
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(av+w<<1))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(r) < uint32(aC) {
		d = r
		goto e
	}
	if uint32(r) < 64512 {
		h = r
		goto w
	}
	E = int32(uint32(r)>>1) & 255 * 257
	goto n
I:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw+int32(uint32(b)>>5)&134217726))))
	w = ax + b&63
	goto i
J:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if !(ay <= b) {
		aA = Fn26383(m, g, b)
		a = m.M
		w = aA
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = az - 2
	goto i
x:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	j = b + int32(uint32(h)>>3) - aH
	if uint32(j) <= 65535 {
		goto K
	}
	if uint32(j) <= 1114111 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	x = aN - 1
j:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aG+x<<1))))
	d = aO
	goto e
K:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(j)>>5)&134217726))))
	x = aJ + j&63
	goto j
L:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if !(aK <= j) {
		aM = Fn26383(m, i, j)
		a = m.M
		x = aM
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	x = aL - 2
	goto j
G:
	V = d
	goto H
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(c)>>8)))))
	if Z == 0 {
		v = H
		goto h
	}
	if int32(1)<<(uint(int32(uint32(c)>>5)&7)%32)&Z == 0 {
		v = H
		goto h
	}
	goto A
d:
	J = u
	goto o
f:
	ab = 0
	ac = e & 65535
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(ac) <= uint32(bg) {
		u = ab
		goto d
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if ac == bh|1 {
		u = ab
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(e&65535) < uint32(ad) {
		goto M
	}
	ae = bj + (e - ad)
N:
	af = bi + ae&65534
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	ah = int32(uint32(ag) >> 8)
	if ag&128 == 0 {
		u = ah
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(af-1))))
	u = bk<<8 | ah
	goto d
B:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(c) <= 65535 {
		goto O
	}
	if uint32(c) <= 1114111 {
		goto P
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = a2 - 1
k:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aW+z<<1))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(t) < uint32(a3) {
		e = t
		goto f
	}
	if uint32(t) < 64512 {
		l = t
		goto C
	}
	J = int32(uint32(t)>>1) & 255 * 257
	goto o
O:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+int32(uint32(c)>>5)&134217726))))
	z = aY + c&63
	goto k
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if !(aZ <= c) {
		a1 = Fn26383(m, k, c)
		a = m.M
		z = a1
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = a0 - 2
	goto k
D:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	o = c + int32(uint32(l)>>3) - a8
	if uint32(o) <= 65535 {
		goto Q
	}
	if uint32(o) <= 1114111 {
		goto R
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = be - 1
l:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(a7+A<<1))))
	e = bf
	goto f
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9+int32(uint32(o)>>5)&134217726))))
	A = ba + o&63
	goto l
R:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if !(bb <= o) {
		bd = Fn26383(m, n, o)
		a = m.M
		A = bd
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = bc - 2
	goto l
M:
	ae = e
	goto N
E:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bm].(func(*base.Module, int32, int32))(m, bl, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = v
	goto F
m:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bD].(func(*base.Module, int32, int32))(m, bC, 55204)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.G0 = p + 16
	return
	goto m
}
func Fn26447(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, g, F, G, H, v, j, w, k, h, l, n, d, o, i int32
	var I, x, J, K, L, p, e, f, y, N, q, z, r, c, A, O int32
	var P, s, B, C, Q, D, t, R, u, S, T, U int32
	E = m.G0
	b = E - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	G = m.T0[F].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = G & 2147483647
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = base.I32_rem_s(j^67108864, w)
	h = k
	l = w
	n = 0
	d = -1
g:
	o = v + h*12
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == i {
		goto h
	}
	if 0 <= i {
		e = l
		f = d
		goto b
	}
	if d < 0 {
		goto i
	}
	p = d
j:
	if i == -2147483647 {
		r = p
		goto c
	}
	e = l
	f = p
b:
	if n == 0 {
		goto k
	}
	q = n
l:
	z = base.I32_rem_s(h+q, e)
	if z != k {
		h = z
		l = e
		n = q
		d = f
		goto g
	}
	if 0 <= f {
		r = f
		goto c
	}
	if i != -2147483647 {
		goto m
	}
	r = k
c:
	c = v + r*12
n:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O < A {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = P - 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C == 0 {
		goto e
	}
	m.T0[B].(func(*base.Module, int32))(m, C)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D == 0 {
		goto o
	}
	t = 0
	if s == t {
		u = t
		goto f
	}
	m.T0[D].(func(*base.Module, int32))(m, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = t
f:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2147483648
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if T <= S {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn26442(m, l1, b+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
a:
	return
m:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, b+12, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		c = o
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = L
	f = d
	goto b
i:
	p = h
	goto j
k:
	y = 1
	N = base.I32_rem_s(j, e-y)
	q = N + y
	goto l
o:
	u = s
	goto f
}
func Fn27131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, d, p, q, i, r, s, t, c, e, f, u, v, g int32
	var j, h, k, w, D, x, l, E, n, y, z, F, G, A, H, I int32
	var o int32
	B = m.G0
	b = B - 48
	m.G0 = b
	C = Fn28022(m, l0)
	a = m.M
	d = Fn28044(m, C+1)
	a = m.M
	if d != 0 {
		goto h
	}
	A = 0
	Fn27233(m, l1, 8397351, A)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	o = A
c:
	m.G0 = b + 48
	return o
a:
	Fn28045(m, d)
	a = m.M
	o = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Fn27233(m, l1, 9283109, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 32 {
		goto i
	}
	s = l0
	t = p
j:
	c = s
	e = t
	f = d
k:
	u = e & 255
	switch u - 32 {
	case 0:
		goto l
	case 1, 2, 3, 4:
		goto m
	case 5:
		goto n
	default:
	}
	if u == 0 {
		z = e
		goto e
	}
m:
	x = e
	l = c + 1
o:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	c = l
	e = E
	f = f + 1
	goto k
i:
	q = l0
p:
	i = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r == 32 {
		q = i
		goto p
	}
	s = i
	t = r
	goto j
e:
	if z&255 != 0 {
		goto q
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
	o = d
	goto c
l:
	n = c + 1
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == 32 {
		n = n + 1
		goto r
	}
	z = y
	goto e
n:
	v = -48
	g = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((g-48)&255) < 10 {
		j = v
		goto f
	}
	if uint32((g-65)&255) < 6 {
		j = -55
		goto f
	}
	if 5 < uint32((g-97)&255) {
		goto d
	}
	j = -87
f:
	h = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((h-48)&255) < 10 {
		k = v
		goto g
	}
	if uint32((h-65)&255) < 6 {
		goto s
	}
	if 6 <= uint32((h-97)&255) {
		goto d
	}
	k = -87
g:
	w = h + k | (g+j)<<4
	if w == 0 {
		goto t
	}
	x = w
	l = c + 3
	goto o
s:
	k = -55
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn27233(m, l1, 9283168, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto a
	}
b:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	Fn27233(m, l1, 8944476, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn27832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, e, G, f, g, H, c, h, i, I, j, k, x, J, l int32
	var y, K, n, o, z, L, p, N, O, A, q, B, P, r, C, D int32
	var E, s, t, u, v, w, b int32
	F = m.G0
	d = F - 16
	m.G0 = d
	e = Fn28006(m, l0, d+12, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l0 == f {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 46 {
		goto c
	}
	if g == 0 {
		goto c
	}
	b = 0
a:
	m.G0 = d + 16
	return b
b:
	return 0
d:
	b = 0
	goto a
c:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 9 < uint32(H-48) {
		goto e
	}
	if g != 0 {
		goto f
	}
	r = e & 16777215
	C = int32(uint32(e) >> 24)
g:
	D = int32(uint32(r) >> 16)
	E = C
	s = r & 65535
h:
	t = int32(uint32(s) >> 8)
	u = s & 255
	v = D
	w = E
i:
	if 255 < uint32(w) {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(w)
	if 255 < uint32(v) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(v)
	if 255 < uint32(t) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(t)
	if 255 < uint32(u) {
		b = 0
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(u)
	b = 1
	goto a
e:
	b = 0
	goto a
f:
	c = 0
	h = f + 1
	i = Fn28006(m, h, d+12, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == h {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k != 0 {
		goto m
	}
	x = 0
n:
	if x != 0 {
		b = c
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 9 < uint32(J-48) {
		b = c
		goto a
	}
	if k == 0 {
		goto o
	}
	l = j + 1
	y = Fn28006(m, l, d+12, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == l {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		goto p
	}
	z = 0
q:
	if z != 0 {
		b = c
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 9 < uint32(L-48) {
		b = c
		goto a
	}
	if o == 0 {
		D = i
		E = e
		s = y
		goto h
	}
	p = n + 1
	N = Fn28006(m, p, d+12, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == p {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if q != 0 {
		goto r
	}
	B = 0
s:
	if B != 0 {
		b = c
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 9 < uint32(P-48) {
		b = c
		goto a
	}
	if q == 0 {
		t = y
		u = N
		v = i
		w = e
		goto i
	}
	b = c
	goto a
m:
	x = base.B2i32(k != 46)
	goto n
o:
	r = i
	C = e
	goto g
p:
	z = base.B2i32(o != 46)
	goto q
r:
	B = base.B2i32(q != 46)
	goto s
j:
	b = 0
	goto a
k:
	b = 0
	goto a
l:
	b = 0
	goto a
}
func Fn27911(m *base.Module, l0 float64) float64 {
	var a, k, l, d int64
	var n, e, f, o int32
	var p, q, b, g, h, r, s, t, i, j, c, u, v float64
	a = base.I64_reinterpret_f64(l0)
	if a <= 4503599627370495 {
		goto c
	}
	if 9218868437227405311 < uint64(a) {
		v = l0
		goto b
	}
	n = -1023
	k = int64(uint64(a) >> 32)
	if k != 1072693248 {
		goto d
	}
	if base.I32_wrap_i64(a) != 0 {
		d = a
		e = n
		f = 1072693248
		goto a
	}
	return float64(0)
b:
	return v
a:
	o = f + 614242
	p = base.F64_convert_i32_s(int32(uint32(o)>>20) + e)
	q = base.F64_mul(p, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(d&4294967295|base.I64_extend_i32_u(o&1048575+1072079006)<<32), float64(-1))
	g = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, g)) & -4294967296)
	r = float64(0.4342944818781689)
	s = base.F64_mul(h, r)
	t = base.F64_add(q, s)
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	u = base.F64_add(base.F64_mul(i, base.F64_add(g, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(b, h), g))
	v = base.F64_add(t, base.F64_add(base.F64_add(s, base.F64_sub(q, t)), base.F64_add(base.F64_mul(u, r), base.F64_add(base.F64_mul(p, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(u, h), float64(2.5082946711645275e-11))))))
	goto b
e:
	l = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	d = l
	e = -1077
	f = base.I32_wrap_i64(int64(uint64(l) >> 32))
	goto a
c:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	if 0 <= a {
		goto e
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
f:
	return math.Float64frombits(uint64(0xfff0000000000000))
d:
	d = a
	e = n
	f = base.I32_wrap_i64(k)
	goto a
}
