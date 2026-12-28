//go:build !arm64 && !amd64

package p123

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p122"
	"unsafe"
)

func Fn313(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, K, L, N, g, o, O, h, P, p, q, r, e int64
	var i, Q, R, aJ, s, f, j, S, T, t, k, l, U, V, W, X int32
	var Y, Z, u, aa, b, ab, v, ac, ad, w, ae, af, x, ag, y, n int32
	var ah, z, ai, aj, ak, al, am, an, ao, ap, A, B, aq, ar, c, C int32
	var as, at, D, au, av, E, aw, F, G, ax, H, ay, az, aA, aB, aC int32
	var aD, aE, aF, I, aG, aH, aI, J int32
	d = 0
	K = 4294967296
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch Q - 43 {
	case 0:
		L = K
		goto b
	default:
		s = Q
		f = i
		N = K
	case 2:
		goto d
	}
e:
	if s&255 == 48 {
		goto f
	}
	t = f
	k = s
g:
	g = -9999999
	if uint32((k-48)&255) <= 9 {
		goto h
	}
	b = t
	ab = k
	o = d
i:
	if b == f {
		e = g
		goto a
	}
	if o == -9999999 {
		e = g
		goto a
	}
	if ab&255 != 58 {
		goto j
	}
	v = 1
	ac = b + v
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ad == 48 {
		goto k
	}
	y = v
	n = ad
	ah = ac
l:
	if 9 < uint32((n-48)&255) {
		goto m
	}
	z = y
	ai = n
	aj = 0
n:
	ak = 1
	al = b + z + ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	am = 10
	an = 48
	ao = 255
	ap = aj*am + (ai-an)&ao
	A = z + ak
	B = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32((B-an)&ao) < uint32(am) {
		z = A
		ai = B
		aj = ap
		goto n
	}
	aq = A
	ar = B
	O = base.I64_extend_i32_s(ap)
	c = b + A
o:
	if aq == 1 {
		goto p
	}
	h = O
q:
	if h == -9999999 {
		e = g
		goto a
	}
	if ar&255 != 58 {
		goto r
	}
	C = 1
	as = c + C
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if at == 48 {
		goto s
	}
	F = C
	G = at
	ax = as
t:
	if 9 < uint32((G-48)&255) {
		goto u
	}
	H = F
	ay = G
	az = 0
v:
	aA = 1
	aB = c + H + aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	aC = 10
	aD = 48
	aE = 255
	aF = az*aC + (ay-aD)&aE
	I = H + aA
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32((aG-aD)&aE) < uint32(aC) {
		H = I
		ay = aG
		az = aF
		goto v
	}
	aH = I
	P = base.I64_extend_i32_s(aF)
	aI = c + I
w:
	if aH == 1 {
		goto x
	}
	p = P
y:
	if p == -9999999 {
		e = g
		goto a
	}
	J = aI
	q = p
	r = h
c:
	if J == f {
		goto z
	}
	e = N * (r*4294967236 + o*4294963696 - q) >> 32
a:
	return e
b:
	R = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	s = aJ
	f = R
	N = L
	goto e
d:
	L = -4294967296
	goto b
f:
	j = f + 1
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	T = j + 1
	if S == 48 {
		j = T
		goto A
	}
	t = T - 1
	k = S
	goto g
h:
	l = t + 1
	U = k
	V = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	W = 10
	X = 48
	Y = 255
	Z = V*W + (U-X)&Y
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aa = l + 1
	if uint32((u-X)&Y) < uint32(W) {
		l = aa
		U = u
		V = Z
		goto B
	}
	b = aa - 1
	ab = u
	o = base.I64_extend_i32_s(Z)
	goto i
j:
	J = b
	q = d
	r = d
	goto c
k:
	w = v
C:
	ae = 1
	af = b + w + ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	x = w + ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag == 48 {
		w = x
		goto C
	}
	y = x
	n = ag
	ah = b + x
	goto l
m:
	aq = y
	ar = n
	O = d
	c = ah
	goto o
p:
	h = -9999999
	goto q
r:
	J = c
	q = d
	r = h
	goto c
s:
	D = C
D:
	au = 1
	av = c + D + au
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	E = D + au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw == 48 {
		D = E
		goto D
	}
	F = E
	G = aw
	ax = c + E
	goto t
u:
	aH = F
	P = d
	aI = ax
	goto w
x:
	p = -9999999
	goto y
z:
	return -9999999
}
func Fn346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, t, j, u, k, f, v, w, x, l, y, b, d, n, o int32
	var p, z, A, g, q, e, h, r, B, C, s, D, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 16 {
		goto b
	}
	b = i
	d = c
c:
	if b <= 16 {
		goto d
	}
e:
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = Fn9486(m, t, 512)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	f = j + k<<4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(v)
	w = Fn9494(m, 8919539)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
		l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		y = *(*int32)(unsafe.Add(a, uint32(l)+8))
		b = y
		d = l
		goto c
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if b&(b-1) == 0 {
		goto f
	}
	g = b
	q = n
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g + 1
	e = q + g<<4
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h - B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = C
i:
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(s)
	D = Fn9494(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	goto e
f:
	if b != 0 {
		goto j
	}
	o = 16
k:
	p = Fn9486(m, n, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = A
	q = p
	goto g
j:
	o = b << 5
	goto k
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	s = r
	goto i
}
func Fn711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, x, b, e, y, z, A, B, l, C, D, E, c, F, G, H int32
	var I, J, K, f, L, N, O, n, P, o, p, g, Q, h, R, S int32
	var q, T, r, s, i, U, j, V, W, t, X, Y, Z, aa, u int32
	var d, v, ab, ac, w int64
	k = 0
	d = 0
	x = m.G0
	b = x - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 188
	z = Fn9560(m, y, 8701681, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e-72))))
	if B == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+188))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == 0 {
		goto b
	}
	c = Fn9493(m, 1, 76)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e - 36
	G = *(*int32)(unsafe.Add(a, uint32(e-68)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+188))
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	J = Fn20095(m, G, H+16, I, 1, c, 0, 365, 366)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	Fn9622(m, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9622(m, b+40)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	m.G0 = b + 192
	return
a:
	return
c:
	l = 0
	Fn11869(m, l, 8915167, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+188))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if L&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ab
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = O
	if base.I32_wrap_i64(v) == 25637016 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if g != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h != 0 {
		goto l
	}
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ac
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = w
	if base.I32_wrap_i64(w) == 25637016 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if i != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if j != 0 {
		goto r
	}
s:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	t = e + -64
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	u = 3
	goto e
f:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	goto g
h:
	n = Fn9469(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = c + 32
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, n, p, int32(156))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto k
l:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	goto m
n:
	q = Fn9469(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = c + 52
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, q, s, int32(156))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	goto o
p:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	goto q
r:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	goto s
}
func Fn959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, bY, b, ar, ab, y, z, as, at, au, av, A, aw, ax, bZ, ay int32
	var az, aA, aB, aC, aD, ac, B, b0, b1, aE, b2, aF, b3, b4, C, D int32
	var o, d, aG, aH, aI, aJ, p, e, aK, ad, aL, aM, aN, ae, E, F int32
	var aO, aP, aQ, aR, G, aS, aT, b5, aU, aV, aW, aX, aY, aZ, af, H int32
	var b6, b7, a0, b8, a1, b9, ca, I, J, q, f, a2, a3, a4, a5, r int32
	var g, a6, ag, a7, K, cb, cc, a8, a9, ba, cd, s, h, ah, bb, bc int32
	var bd, be, i, t, bf, ai, aj, bg, bh, bi, ak, L, N, bj, bk, bl int32
	var bm, O, bn, bo, ce, bp, bq, br, bs, bt, bu, al, P, cf, cg, bv int32
	var ch, bw, ci, cj, Q, R, u, j, bx, by, bz, bA, v, k, bB, am int32
	var bC, ck, S, an, bD, bE, ao, T, U, bF, bG, bH, bI, V, bJ, bK int32
	var cl, bL, bM, bN, bO, bP, bQ, ap, W, cm, cn, bR, co, bS, cp, cq int32
	var X, Y, w, l, bT, bU, bV, bW, x, n, bX, aq, cr, cs, ct, cu int32
	var cv, cw, cx, c, Z int32
	aa = 0
	bY = m.G0
	b = bY - 32
	m.G0 = b
	if uint32(l0-2147483646) < 2147483651 {
		Z = aa
		goto b
	}
	if uint32(l2-31) < 4294967266 {
		Z = aa
		goto b
	}
	switch l1 - 1 {
	case 0, 1:
		goto v
	case 2:
		goto w
	case 3, 4, 5:
		goto x
	default:
	}
	bD = 1
	bE = b + 28
	ao = b + 24
	T = b + 16
	U = b + 12
	bF = 0
	bG = l0 + bD - bD
	bH = 19
	bI = base.I32_div_u_s(bG, bH)
	*(*int32)(unsafe.Add(a, uint32(bE))) = bI
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG - bI*bH
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 46713 < V {
		goto y
	}
	bJ = V*45971 + 31524
	bK = int32(uint32(bJ) >> 16)
	cl = base.I32_div_u_s(bK^2147483640, int32(2744))
	if uint32(cl) < uint32(V) {
		ap = bF
		W = 0
		goto h
	}
	bL = bK + V*2744
	bM = 25920
	bN = base.I32_div_u_s(bL, bM)
	bO = 16
	bP = bJ&65535 | (bN*39616+bL)<<(uint(bO)%32)
	bQ = base.I32_div_u_s(bP, bM)
	ap = bQ | bN<<(uint(bO)%32)
	W = bQ*-25920 + bP
h:
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	cm = *(*int32)(unsafe.Add(a, uint32(ao)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm<<2)+uint32(_consts[0])))
	bR = cn*765433 + W
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	bS = 25920
	cp = base.I32_div_s(bR, bS)
	*(*int32)(unsafe.Add(a, uint32(T))) = co + cp
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	X = base.I32_rem_s(cq, bS)
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(ao)))
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	l = base.I32_rem_s(w, int32(7))
	if X <= 19439 {
		goto z
	}
	bU = 1
	bV = w + bU
	bW = l + bU
	if bW == 7 {
		bX = bV
		goto A
	}
	x = bW
	n = bV
c:
	if 5 < uint32(x) {
		aq = n
		goto i
	}
	if int32(1)<<(uint(x)%32)&41 == 0 {
		aq = n
		goto i
	}
	bX = n
A:
	aq = bX + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aq
	switch l1 - 7 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	default:
		Z = aa
	}
b:
	m.G0 = b + 32
	return Z
a:
	Z = c + 347997
	goto b
x:
	bh = 1
	bi = b + 28
	ak = b + 24
	L = b + 16
	N = b + 12
	bj = 0
	bk = l0 + bh - bh
	bl = 19
	bm = base.I32_div_u_s(bk, bl)
	*(*int32)(unsafe.Add(a, uint32(bi))) = bm
	*(*int32)(unsafe.Add(a, uint32(ak))) = bk - bm*bl
	O = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 46713 < O {
		goto I
	}
	bn = O*45971 + 31524
	bo = int32(uint32(bn) >> 16)
	ce = base.I32_div_u_s(bo^2147483640, int32(2744))
	if uint32(ce) < uint32(O) {
		al = bj
		P = 0
		goto j
	}
	bp = bo + O*2744
	bq = 25920
	br = base.I32_div_u_s(bp, bq)
	bs = 16
	bt = bn&65535 | (br*39616+bp)<<(uint(bs)%32)
	bu = base.I32_div_u_s(bt, bq)
	al = bu | br<<(uint(bs)%32)
	P = bu*-25920 + bt
j:
	*(*int32)(unsafe.Add(a, uint32(L))) = al
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	cf = *(*int32)(unsafe.Add(a, uint32(ak)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[0])))
	bv = cg*765433 + P
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	bw = 25920
	ci = base.I32_div_s(bv, bw)
	*(*int32)(unsafe.Add(a, uint32(L))) = ch + ci
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	Q = base.I32_rem_s(cj, bw)
	*(*int32)(unsafe.Add(a, uint32(N))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(ak)))
	u = *(*int32)(unsafe.Add(a, uint32(L)))
	j = base.I32_rem_s(u, int32(7))
	if Q <= 19439 {
		goto J
	}
	by = 1
	bz = u + by
	bA = j + by
	if bA == 7 {
		bB = bz
		goto K
	}
	v = bA
	k = bz
d:
	if 5 < uint32(v) {
		am = k
		goto k
	}
	if int32(1)<<(uint(v)%32)&41 == 0 {
		am = k
		goto k
	}
	bB = k
K:
	am = bB + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = am
	bC = 1
	ck = base.I32_rem_u_s(l0-bC, int32(19))
	if bC<<(uint(ck)%32)&187227 != 0 {
		goto L
	}
	S = -59
M:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch l1 - 4 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	c = S + l2 + an - 178
	goto a
w:
	aN = b + 28
	ae = b + 24
	E = b + 16
	F = b + 12
	aO = 0
	aP = l0 - 1
	aQ = 19
	aR = base.I32_div_u_s(aP, aQ)
	*(*int32)(unsafe.Add(a, uint32(aN))) = aR
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP - aR*aQ
	G = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 46713 < G {
		goto P
	}
	aS = G*45971 + 31524
	aT = int32(uint32(aS) >> 16)
	b5 = base.I32_div_u_s(aT^2147483640, int32(2744))
	if uint32(b5) < uint32(G) {
		af = aO
		H = 0
		goto l
	}
	aU = aT + G*2744
	aV = 25920
	aW = base.I32_div_u_s(aU, aV)
	aX = 16
	aY = aS&65535 | (aW*39616+aU)<<(uint(aX)%32)
	aZ = base.I32_div_u_s(aY, aV)
	af = aZ | aW<<(uint(aX)%32)
	H = aZ*-25920 + aY
l:
	*(*int32)(unsafe.Add(a, uint32(E))) = af
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6<<2)+uint32(_consts[0])))
	a0 = b7*765433 + H
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	a1 = 25920
	b9 = base.I32_div_s(a0, a1)
	*(*int32)(unsafe.Add(a, uint32(E))) = b8 + b9
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	I = base.I32_rem_s(ca, a1)
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	J = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	f = base.I32_rem_s(q, int32(7))
	if I <= 19439 {
		goto Q
	}
	a3 = 1
	a4 = q + a3
	a5 = f + a3
	if a5 == 7 {
		a6 = a4
		goto R
	}
	r = a5
	g = a4
e:
	if 5 < uint32(r) {
		ag = g
		goto m
	}
	if int32(1)<<(uint(r)%32)&41 == 0 {
		ag = g
		goto m
	}
	a6 = g
R:
	ag = a6 + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ag
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = base.I32_rem_s(a7+1, int32(19))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[1])))
	a8 = cb + cc*765433
	a9 = 25920
	ba = base.I32_div_s(a8, a9)
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = ba + cd
	h = base.I32_rem_s(s, int32(7))
	ah = a8 - ba*a9
	if ah <= 19439 {
		goto S
	}
	bc = 1
	bd = s + bc
	be = h + bc
	if be == 7 {
		bf = bd
		goto T
	}
	i = bd
	t = be
f:
	if 5 < uint32(t) {
		ai = i
		goto n
	}
	if int32(1)<<(uint(t)%32)&41 == 0 {
		ai = i
		goto n
	}
	bf = i
T:
	ai = bf + 1
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = ai - aj
	if base.B2i32(bg != 385)&base.B2i32(bg != 355) == 0 {
		goto U
	}
	c = l2 + aj + 58
	goto a
v:
	ar = b + 28
	ab = b + 24
	y = b + 16
	z = b + 12
	as = 0
	at = l0 - 1
	au = 19
	av = base.I32_div_u_s(at, au)
	*(*int32)(unsafe.Add(a, uint32(ar))) = av
	*(*int32)(unsafe.Add(a, uint32(ab))) = at - av*au
	A = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 46713 < A {
		goto V
	}
	aw = A*45971 + 31524
	ax = int32(uint32(aw) >> 16)
	bZ = base.I32_div_u_s(ax^2147483640, int32(2744))
	if uint32(bZ) < uint32(A) {
		ac = as
		B = 0
		goto o
	}
	ay = ax + A*2744
	az = 25920
	aA = base.I32_div_u_s(ay, az)
	aB = 16
	aC = aw&65535 | (aA*39616+ay)<<(uint(aB)%32)
	aD = base.I32_div_u_s(aC, az)
	ac = aD | aA<<(uint(aB)%32)
	B = aD*-25920 + aC
o:
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[0])))
	aE = b1*765433 + B
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = 25920
	b3 = base.I32_div_s(aE, aF)
	*(*int32)(unsafe.Add(a, uint32(y))) = b2 + b3
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	C = base.I32_rem_s(b4, aF)
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	d = base.I32_rem_s(o, int32(7))
	if C <= 19439 {
		goto W
	}
	aH = 1
	aI = o + aH
	aJ = d + aH
	if aJ == 7 {
		aK = aI
		goto X
	}
	p = aJ
	e = aI
g:
	if 5 < uint32(p) {
		ad = e
		goto p
	}
	if int32(1)<<(uint(p)%32)&41 == 0 {
		ad = e
		goto p
	}
	aK = e
X:
	ad = aK + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ad
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = 1
	if l1 == aM {
		c = aL + l2 - aM
		goto a
	}
	c = aL + l2 + 29
	goto a
V:
	ac = as
	B = 0
	goto o
W:
	if C < 9924 {
		goto q
	}
	if d != 2 {
		goto q
	}
	if (int32(base.Ui32(int32(187227))>>(uint(D)%32))|base.B2i32(18 < uint32(D)))&1 != 0 {
		goto Y
	}
q:
	if C < 16789 {
		p = d
		e = o
		goto g
	}
	if int32(base.Ui32(int32(149833))>>(uint(D)%32))&base.B2i32(uint32(D) < 18)&base.B2i32(d == 1) == 0 {
		p = d
		e = o
		goto g
	}
Y:
	aG = 1
	p = d + aG
	e = o + aG
	goto g
P:
	af = aO
	H = 0
	goto l
Q:
	if I < 9924 {
		goto r
	}
	if f != 2 {
		goto r
	}
	if (int32(base.Ui32(int32(187227))>>(uint(J)%32))|base.B2i32(18 < uint32(J)))&1 != 0 {
		goto Z
	}
r:
	if I < 16789 {
		r = f
		g = q
		goto e
	}
	if int32(base.Ui32(int32(149833))>>(uint(J)%32))&base.B2i32(uint32(J) < 18)&base.B2i32(f == 1) == 0 {
		r = f
		g = q
		goto e
	}
Z:
	a2 = 1
	r = f + a2
	g = q + a2
	goto e
S:
	if ah < 9924 {
		goto s
	}
	if h != 2 {
		goto s
	}
	if (int32(base.Ui32(int32(187227))>>(uint(K)%32))|base.B2i32(K < 0))&1 != 0 {
		goto aa
	}
s:
	if ah < 16789 {
		i = s
		t = h
		goto f
	}
	if int32(base.Ui32(int32(149833))>>(uint(K)%32))&base.B2i32(uint32(K) < 18)&base.B2i32(h == 1) == 0 {
		i = s
		t = h
		goto f
	}
aa:
	bb = 1
	i = s + bb
	t = h + bb
	goto f
U:
	c = l2 + aj + 59
	goto a
I:
	al = bj
	P = 0
	goto j
J:
	if Q < 9924 {
		goto t
	}
	if j != 2 {
		goto t
	}
	if (int32(base.Ui32(int32(187227))>>(uint(R)%32))|base.B2i32(18 < uint32(R)))&1 != 0 {
		goto ab
	}
t:
	if Q < 16789 {
		v = j
		k = u
		goto d
	}
	if int32(base.Ui32(int32(149833))>>(uint(R)%32))&base.B2i32(uint32(R) < 18)&base.B2i32(j == 1) == 0 {
		v = j
		k = u
		goto d
	}
ab:
	bx = 1
	v = j + bx
	k = u + bx
	goto d
L:
	S = -29
	goto M
O:
	c = S + l2 + an - 208
	goto a
N:
	c = S + l2 + an - 237
	goto a
y:
	ap = bF
	W = 0
	goto h
z:
	if X < 9924 {
		goto u
	}
	if l != 2 {
		goto u
	}
	if (int32(base.Ui32(int32(187227))>>(uint(Y)%32))|base.B2i32(18 < uint32(Y)))&1 != 0 {
		goto ac
	}
u:
	if X < 16789 {
		x = l
		n = w
		goto c
	}
	if int32(base.Ui32(int32(149833))>>(uint(Y)%32))&base.B2i32(uint32(Y) < 18)&base.B2i32(l == 1) == 0 {
		x = l
		n = w
		goto c
	}
ac:
	bT = 1
	x = l + bT
	n = w + bT
	goto c
H:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cx - 30
	goto a
G:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cw - 60
	goto a
F:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cv - 89
	goto a
E:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cu - 119
	goto a
D:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + ct - 148
	goto a
C:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cs - 178
	goto a
B:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = l2 + cr - 207
	goto a
}
func Fn1184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, O, d, P, Q, R, l, u, S, T, U, g, V, v, w, W int32
	var x, y, z, A, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah int32
	var ai, B, aj, o, h, C, b, ak, al, i, j, am, an, c, ao, ap int32
	var D, E, p, aq, F, ar, G, H, I, J, K, as, at, q, r, au int32
	var s, k, L, av, aw, ax, ay, N, az, aA, t, aB, aC int32
	var e int64
	_, _, _, _, _ = aa, ac, ae, ag, ai
	f = 0
	O = m.G0
	d = O - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 44
	Q = Fn9560(m, P, 8580241, d+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if u == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = V - 5
	if uint32(v) <= 13 {
		goto g
	}
h:
	W = *(*int32)(unsafe.Add(a, uint32(g)+32))
	x = base.B2i32(W == 0)
i:
	if x != 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if Z != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 48
	return
a:
	return
f:
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	Fn11869(m, 0, 9034556, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	w = 1
	if int32(base.Ui32(int32(16035))>>(uint(v)%32))&w != 0 {
		x = w
		goto i
	}
	goto h
j:
	y = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if y != 0 {
		goto m
	}
n:
	A = 9908232
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	Fn1201(m, 7, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z != 0 {
		A = z
		goto o
	}
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	aa = 25695164
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	n = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	ac = 25695152
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = n
	ae = 25695168
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = n
	ag = 25695172
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	ai = 25695160
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h = d + 36
	if h != 0 {
		goto q
	}
r:
	if o == 0 {
		t = 115
		goto d
	}
	C = 0
	b = Fn12357(m, C, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if b == 0 {
		t = 2
		goto d
	}
	Fn12285(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i
	if b == i {
		s = i
		goto c
	}
	if o == 0 {
		s = i
		goto c
	}
	j = Fn12611(m, o, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = -1
	D = 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if E != 0 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if aq == -554844497 {
		goto v
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+88))
	G = 0
	H = ar
x:
	I = G
	J = H
	K = 4
y:
	as = *(*int32)(unsafe.Add(a, uint32(b+K)))
	Fn12202(m, I, J, as, 1, b+384)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	k = 0
z:
	if k != 0 {
		goto A
	}
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = ay
C:
	Fn12343(m, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn12355(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = N
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = ab
	*(*int32)(unsafe.Add(a, _consts[3])) = ad
	*(*int32)(unsafe.Add(a, _consts[4])) = af
	*(*int32)(unsafe.Add(a, _consts[5])) = ah
	*(*int32)(unsafe.Add(a, _consts[6])) = B
	if B == 0 {
		goto D
	}
E:
	if t != 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Fn12446(m, g, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto r
c:
	k = s
	goto z
F:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4294967297
	q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if q == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	au = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r + au
e:
	s = c
	goto c
s:
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	c = m.T0[an].(func(*base.Module, int32) int32)(m, 68)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c != 0 {
		goto F
	}
	Fn12594(m, j)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto t
u:
	I = E
	J = f
	K = 500
	goto y
v:
	F = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if F != 0 {
		G = F
		H = f
		goto x
	}
	goto w
A:
	L = Fn12288(m, b, k, 0, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if h != 0 {
		goto G
	}
	Fn12415(m, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax != 0 {
		N = 0
		goto C
	}
	goto B
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	goto H
D:
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	goto E
}
func Fn1236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, af, ag, n, C, ah, ai, aj, d, o, D, ak, al, am int32
	var an, E, ao, F, ap, aq, ar, as, at, G, au, g, p, av, H, h int32
	var aw, ax, I, J, j, K, ay, L, c, q, r, s, t, N, az, O int32
	var i, P, aA, aB, Q, aC, aD, R, aE, u, v, aF, aG, aH, aI, S int32
	var k, aJ, T, U, f, aK, aL, V, l, aM, W, X, w, Y, x, Z int32
	var aN, y, aO, aa, e, aP, z, ab, aQ, A, aR, aS, aT, aU, aV, B int32
	var aW, ac int32
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	af = Fn9560(m, ae, 8580226, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if C == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	o = n - 12
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if E != 2 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao != 0 {
		goto f
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = Fn12483(m, d, ap, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = aq
c:
	if e == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP == 16 {
		goto b
	}
	z = 0
	if e == z {
		A = z
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		A = z
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	A = aQ
g:
	if A == 0 {
		goto r
	}
	Fn12449(m, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ac = aW + 1
	if ac == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ac
b:
	m.G0 = b + 48
	return
a:
	return
p:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	Fn11869(m, 0, 9034556, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d == 0 {
		goto d
	}
	if p != 0 {
		goto s
	}
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if H == 0 {
		goto d
	}
	h = H
u:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aw != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ax == 0 {
		goto j
	}
	c = h
k:
	if c == 0 {
		e = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == r {
		goto v
	}
	if q == 0 {
		goto w
	}
	if r == 0 {
		goto x
	}
	s = q
	t = r
y:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if N != az {
		goto z
	}
	O = 1
	if N != 0 {
		s = s + O
		t = t + O
		goto y
	}
	i = 1
e:
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 0 {
		goto A
	}
B:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 0 {
		goto C
	}
D:
	R = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if c == R {
		goto E
	}
	u = R
F:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == v {
		goto G
	}
	if v != 0 {
		u = v
		goto F
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn365(m, aG, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c == aI {
		goto H
	}
I:
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if S != 0 {
		goto J
	}
K:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U == 0 {
		goto m
	}
	f = U
n:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aK == 1 {
		goto L
	}
M:
	w = f
N:
	Y = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if Y != 0 {
		f = Y
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if x == d {
		goto m
	}
	if x != 0 {
		w = x
		goto N
	}
	Z = 0
	Fn11869(m, Z, 9223788, Z)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == 0 {
		e = g
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aa = aO + 1
	if aa == 0 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	e = g
	goto c
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = Fn12483(m, d, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = am
	goto i
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = Fn12483(m, d, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if E == 2 {
		e = G
		goto c
	}
	g = G
	goto i
d:
	c = 0
	goto k
O:
	J = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if J == 0 {
		goto d
	}
	j = J
P:
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if K == 0 {
		goto o
	}
	ay = Fn12625(m, p, K)
	a = m.M
	if ay == 0 {
		goto o
	}
	c = j
	goto k
s:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av != 0 {
		goto O
	}
	goto t
j:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I != 0 {
		h = I
		goto u
	}
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		j = L
		goto P
	}
	goto d
v:
	i = 1
	goto e
w:
	i = 0
	goto e
x:
	i = 0
	goto e
z:
	i = 0
	goto e
A:
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aA].(func(*base.Module, int32))(m, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto B
C:
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aC].(func(*base.Module, int32))(m, Q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto D
E:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aE
	goto l
G:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	goto I
J:
	k = S
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if c == aJ {
		goto R
	}
S:
	T = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if T != 0 {
		k = T
		goto Q
	}
	goto K
R:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = 0
	goto S
L:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c == aL {
		goto T
	}
U:
	V = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if V != 0 {
		goto V
	}
W:
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if X != 0 {
		f = X
		goto n
	}
	goto M
T:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	goto U
V:
	l = V
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if c == aM {
		goto Y
	}
Z:
	W = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if W != 0 {
		l = W
		goto X
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = 0
	goto Z
r:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1538(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn12449(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn12414(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, aq, b, ar, I, as, o, J, K, L, at, au, c, p, av, aw int32
	var N, O, ax, q, r, s, t, ay, P, u, Q, R, az, aA, aB, d int32
	var S, T, aC, aD, aE, aF, aG, aH, U, V, W, aI, aJ, e, v, f int32
	var w, X, aK, aL, Y, aM, g, h, aN, x, aO, aP, y, Z, z, A int32
	var aa, aQ, ab, i, B, ac, C, D, ad, aR, ae, j, aS, E, aT, af int32
	var aU, aV, F, ag, ah, ai, aj, aW, aX, aY, aZ, G, ak, k, al, l int32
	var a0, am, an, H, ao, a1, a2, a3, a4, a5, a6, ap, a7, a8, a9, ba int32
	var bb, bc, bd, be int32
	var bf, bg, bh, bi int64
	n = 0
	aq = m.G0
	b = aq - 16
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto n
	}
	o = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	c = au
g:
	p = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if av == 6 {
		goto p
	}
	N = 2
	O = Fn9542(m, p, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O != 0 {
		P = O
		goto h
	}
	q = p
	r = 4
	s = N
	t = 9
i:
	Fn9525(m, t, s, 0, r, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
j:
	m.G0 = b + 16
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = u - 16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = Fn1549(m, c, P, b+12, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if T != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aE == 2 {
		goto s
	}
	e = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if f == e {
		g = e
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if v == w {
		goto t
	}
	if w&1 != 0 {
		goto u
	}
	X = w
v:
	if X != 0 {
		g = e
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = Fn12625(m, aK, v)
	a = m.M
	if aL == 0 {
		g = e
		goto d
	}
	Y = 1
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aM != 0 {
		g = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	g = Y
d:
	h = g
w:
	if c == 0 {
		x = e
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN != 28 {
		x = e
		goto k
	}
	bf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int64)(unsafe.Add(a, uint32(c+24)))
	bh = *(*int64)(unsafe.Add(a, uint32(c+32)))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(c+40))))
	x = base.B2i32(bf^8588134942460114024|(bg^8245860241316411255)|(bh^8660203526392196967|(bi^1819112552)) == 0)
k:
	if h != x {
		goto x
	}
	if h == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = 8790727
	if y == Z {
		goto y
	}
	if y == 0 {
		goto z
	}
	z = y
	A = Z
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aa != aQ {
		goto B
	}
	ab = 1
	if aa != 0 {
		z = z + ab
		A = A + ab
		goto A
	}
	i = 1
e:
	if i == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = 8790727
	if B == ac {
		goto C
	}
	if B == 0 {
		goto D
	}
	C = B
	D = ac
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ad != aR {
		goto F
	}
	ae = 1
	if ad != 0 {
		C = C + ae
		D = D + ae
		goto E
	}
	j = 1
f:
	if j != 0 {
		goto c
	}
	Fn1200(m, 13, 8466332, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[ba].(func(*base.Module, int32))(m, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[bd].(func(*base.Module, int32))(m, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto j
n:
	I = 2
	Fn9524(m, I, I)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		q = 0
		r = n
		s = n
		t = 1
		goto i
	}
a:
	return
o:
	K = 1
	if J == K {
		c = n
		goto g
	}
	L = Fn9542(m, o, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if L != 0 {
		c = L
		goto g
	}
	q = o
	r = 5
	s = K
	t = 9
	goto i
p:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	P = aw
	goto h
q:
	az = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	Fn11869(m, 0, 9034556, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
r:
	Fn1201(m, T, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
c:
	E = *(*int32)(unsafe.Add(a, uint32(u-12)))
	if E == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	af = aT + 1
	if af == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = af
l:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F == 0 {
		goto G
	}
	ag = Fn27955(m, F)
	a = m.M
	ah = 0
	if ah < ag {
		goto H
	}
	ai = ah
I:
	aj = ai
J:
	aW = Fn1345(m, aV+8, F, aj, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aW
	aY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+80))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = -1
	if G == 0 {
		H = ak
		goto m
	}
	k = aZ
K:
	if k == 0 {
		H = ak
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al != 0 {
		goto L
	}
M:
	an = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if an != 0 {
		k = an
		goto K
	}
	H = 0
m:
	ao = H
N:
	if ao != 1 {
		goto O
	}
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = Fn12158(m, a5, a6, -1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ap != 0 {
		goto Q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
s:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto R
	}
	V = 0
S:
	W = Fn12483(m, aF, aG, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if W == 0 {
		goto c
	}
	if d == W {
		goto c
	}
	Fn1200(m, 13, 8500372, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
R:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aH != 0 {
		goto T
	}
	U = 0
U:
	V = U
	goto S
T:
	U = c + 16
	goto U
t:
	h = 1
	goto w
u:
	X = 0
	goto v
x:
	if h != 0 {
		goto V
	}
	Fn1200(m, 13, 8512955, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
V:
	Fn1200(m, 13, 8513077, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
y:
	i = 1
	goto e
z:
	i = 0
	goto e
B:
	i = 0
	goto e
C:
	j = 1
	goto f
D:
	j = 0
	goto f
F:
	j = 0
	goto f
G:
	aj = 0
	goto J
H:
	ai = ag
	goto I
L:
	l = al
W:
	if uint32(G) < uint32(l+20) {
		goto X
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(uint32(a0) < uint32(G)) {
		ao = 1
		goto N
	}
X:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if am != 0 {
		l = am
		goto W
	}
	goto M
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[a2].(func(*base.Module, int32))(m, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	goto b
}
func Fn1319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, au, bh, b, bi, av, y, bj, aw, d, O, z, i, P, ax, bk int32
	var bl, ay, bm, j, az, Q, aA, R, S, aB, bn, aC, A, aD, g, bo int32
	var T, B, k, U, aE, bp, bq, aF, br, l, aG, V, aH, W, X, aI int32
	var bs, aJ, C, aK, aL, bt, bu, bv, c, bw, bx, by, bz, Y, bA, bB int32
	var bC, aM, bD, D, f, bE, bF, Z, aa, bG, bH, bI, bJ, bK, bL, ab int32
	var E, n, ac, aN, bM, bN, aO, bO, o, aP, aQ, e, bP, ad, F, p int32
	var ae, aR, bQ, bR, aS, bS, q, aT, af, aU, ag, ah, aV, bT, aW, G int32
	var bU, aX, ai, aY, aZ, r, a0, H, bV, a1, s, aj, I, t, ak, a2 int32
	var bW, bX, a3, bY, u, a4, al, a5, am, an, a6, bZ, a7, J, a8, h int32
	var b0, ao, K, v, ap, a9, b1, b2, ba, b3, w, bb, aq, bc, ar, as int32
	var bd, b4, be, L, b5, b6, b7, b8, at, b9, ca, bf, cb, cc, N, cd int32
	var ce, cf, cg, ch, ci, bg int32
	var cj, ck, cl int64
	_, _, _ = bK, cb, ch
	x = 0
	if l0 == x {
		b = x
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au == 0 {
		b = x
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(au)))
	b = bh
r:
	if b == 0 {
		goto z
	}
	if b == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av == 0 {
		goto s
	}
	y = av
A:
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if bj == 1 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aw != 0 {
		y = aw
		goto A
	}
s:
	d = 0
C:
	if d == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	z = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if i == z {
		j = z
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if O == P {
		goto D
	}
	if P&1 != 0 {
		goto E
	}
	ax = P
F:
	if ax != 0 {
		j = z
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = Fn12625(m, bk, O)
	a = m.M
	if bl == 0 {
		j = z
		goto c
	}
	ay = 1
	bm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bm != 0 {
		j = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	j = ay
c:
	az = j
G:
	if az == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = 8744767
	if Q == aA {
		goto H
	}
	if Q == 0 {
		goto I
	}
	R = Q
	S = aA
J:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aB != bn {
		goto K
	}
	aC = 1
	if aB != 0 {
		R = R + aC
		S = S + aC
		goto J
	}
	A = 1
j:
	if A == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD != 0 {
		goto L
	}
M:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if bt == 0 {
		D = aL
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	c = Fn9462(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 111669149696
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(bx)
	cj = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cl
	by = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(by)
	bz = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = Fn1343(m, bv+8, bz, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bB&64 != 0 {
		D = Y
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = bC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		D = Y
		goto k
	}
	Fn9438(m, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	D = Y
k:
	f = Fn12429(m, b, D, 8828907, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if f == 0 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Z
P:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	aa = f
Q:
	Fn1555(m, aa)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = Fn12419(m, b, bH+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn12447(m, aa, bI)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	return 0
z:
	Fn1201(m, 11, 1)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		return -1
	}
a:
	return 0
u:
	return bg
i:
	bg = 0
	goto u
B:
	d = y
	goto C
t:
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	E = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n == E {
		o = E
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ab == ac {
		goto R
	}
	if ac&1 != 0 {
		goto S
	}
	aN = ac
T:
	if aN != 0 {
		o = E
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bN = Fn12625(m, bM, ab)
	a = m.M
	if bN == 0 {
		o = E
		goto d
	}
	aO = 1
	bO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bO != 0 {
		o = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ab
	o = aO
d:
	aP = o
U:
	if aP == 0 {
		bg = x
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aQ != 0 {
		goto V
	}
W:
	r = 0
X:
	if b == 0 {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a0 == 0 {
		goto v
	}
	H = a0
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bV == 1 {
		goto Z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a1 != 0 {
		H = a1
		goto Y
	}
v:
	s = 0
aa:
	if s == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	I = 0
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if t == I {
		u = I
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aj == ak {
		goto ab
	}
	if ak&1 != 0 {
		goto ac
	}
	a2 = ak
ad:
	if a2 != 0 {
		u = I
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bX = Fn12625(m, bW, aj)
	a = m.M
	if bX == 0 {
		u = I
		goto e
	}
	a3 = 1
	bY = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bY != 0 {
		u = a3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aj
	u = a3
e:
	a4 = u
ae:
	if a4 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a5 = 8708661
	if al == a5 {
		goto af
	}
	if al == 0 {
		goto ag
	}
	am = al
	an = a5
ah:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a6 != bZ {
		goto ai
	}
	a7 = 1
	if a6 != 0 {
		am = am + a7
		an = an + a7
		goto ah
	}
	J = 1
l:
	if J == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a8 == 0 {
		goto b
	}
	h = a8
aj:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b0 != 1 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, _consts[10]))
	K = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if v == K {
		w = K
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ao == ap {
		goto ak
	}
	if ap&1 != 0 {
		goto al
	}
	a9 = ap
am:
	if a9 != 0 {
		w = K
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b2 = Fn12625(m, b1, ao)
	a = m.M
	if b2 == 0 {
		w = K
		goto f
	}
	ba = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if b3 != 0 {
		w = ba
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ao
	w = ba
f:
	bb = w
an:
	if bb == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bc = 8948223
	if aq == bc {
		goto ao
	}
	if aq == 0 {
		goto ap
	}
	ar = aq
	as = bc
aq:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bd != b4 {
		goto ar
	}
	be = 1
	if bd != 0 {
		ar = ar + be
		as = as + be
		goto aq
	}
	L = 1
n:
	if L == 0 {
		goto m
	}
	if r != 0 {
		N = r
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b7 = Fn1342(m, b6+8)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	at = Fn12429(m, b, b7, 8828907, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if at != 0 {
		goto as
	}
	Fn1201(m, 11, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	return -1
D:
	az = 1
	goto G
E:
	ax = 0
	goto F
H:
	A = 1
	goto j
I:
	A = 0
	goto j
K:
	A = 0
	goto j
L:
	g = aD
at:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bo != 1 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	B = 0
	k = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if k == B {
		l = B
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T == U {
		goto au
	}
	if U&1 != 0 {
		goto av
	}
	aE = U
aw:
	if aE != 0 {
		l = B
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bq = Fn12625(m, bp, T)
	a = m.M
	if bq == 0 {
		l = B
		goto g
	}
	aF = 1
	br = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if br != 0 {
		l = aF
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = T
	l = aF
g:
	aG = l
ax:
	if aG == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = 8828907
	if V == aH {
		goto ay
	}
	if V == 0 {
		goto az
	}
	W = V
	X = aH
aA:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aI != bs {
		goto aB
	}
	aJ = 1
	if aI != 0 {
		W = W + aJ
		X = X + aJ
		goto aA
	}
	C = 1
p:
	if C != 0 {
		aa = g
		goto Q
	}
w:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aK != 0 {
		g = aK
		goto at
	}
	goto M
au:
	aG = 1
	goto ax
av:
	aE = 0
	goto aw
ay:
	C = 1
	goto p
az:
	C = 0
	goto p
aB:
	C = 0
	goto p
N:
	Fn1201(m, 11, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	return -1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	goto P
R:
	aP = 1
	goto U
S:
	aN = 0
	goto T
V:
	e = aQ
x:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bP != 1 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	F = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if p == F {
		q = F
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ad == ae {
		goto aC
	}
	if ae&1 != 0 {
		goto aD
	}
	aR = ae
aE:
	if aR != 0 {
		q = F
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = Fn12625(m, bQ, ad)
	a = m.M
	if bR == 0 {
		q = F
		goto h
	}
	aS = 1
	bS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bS != 0 {
		q = aS
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	q = aS
h:
	aT = q
aF:
	if aT != 0 {
		goto aG
	}
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bU != 1 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aX != 0 {
		e = aX
		goto x
	}
y:
	ai = e
aI:
	aY = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if aY != 0 {
		e = aY
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if aZ != 0 {
		ai = aZ
		goto aI
	}
	goto W
aC:
	aT = 1
	goto aF
aD:
	aR = 0
	goto aE
aG:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = 8828907
	if af == aU {
		goto aJ
	}
	if af == 0 {
		goto aK
	}
	ag = af
	ah = aU
aL:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aV != bT {
		goto aM
	}
	aW = 1
	if aV != 0 {
		ag = ag + aW
		ah = ah + aW
		goto aL
	}
	G = 1
q:
	if G != 0 {
		r = e
		goto X
	}
	goto aH
aJ:
	G = 1
	goto q
aK:
	G = 0
	goto q
aM:
	G = 0
	goto q
o:
	Fn1555(m, N)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = Fn12419(m, b, ce+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn12447(m, N, cf)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto i
as:
	cb = Fn12447(m, h, at)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	N = at
	goto o
b:
	if r != 0 {
		N = r
		goto o
	}
	goto i
Z:
	s = H
	goto aa
ab:
	a4 = 1
	goto ae
ac:
	a2 = 0
	goto ad
af:
	J = 1
	goto l
ag:
	J = 0
	goto l
ai:
	J = 0
	goto l
m:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bf != 0 {
		h = bf
		goto aj
	}
	goto b
ak:
	bb = 1
	goto an
al:
	a9 = 0
	goto am
ao:
	L = 1
	goto n
ap:
	L = 0
	goto n
ar:
	L = 0
	goto n
}
func Fn1665(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, v, l, w, E, am, an, F, ao, n, G, H, ap, aq, i, I int32
	var ar, o, x, y, J, as, at, K, au, f, L, N, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, r, c, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var O, P, aN, Q, aO, j, R, aP, p, z, A, S, aQ, aR, T, aS int32
	var g, U, V, W, aT, X, aU, aV, aW, aX, aY, aZ, s, d, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, Y, Z, a9, aa, ba, k, ab, bb, q int32
	var B, C, ac, bc, bd, ad, be, h, ae, af, bf, t, ag, bg, u, ah int32
	var ai, aj, ak, al, bh, D, bi, bj, bk, e int32
	b = 0
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == b {
		n = b
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if v == w {
		goto l
	}
	if w&1 != 0 {
		goto m
	}
	E = w
n:
	if E != 0 {
		n = b
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = Fn12625(m, am, v)
	a = m.M
	if an == 0 {
		n = b
		goto g
	}
	F = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ao != 0 {
		n = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	n = F
g:
	G = n
o:
	if G == 0 {
		e = b
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = Fn27948(m, H, 8436948)
	a = m.M
	if ap != 0 {
		goto p
	}
q:
	i = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if I == i {
		f = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ar != 13 {
		f = i
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		f = i
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	if x == y {
		goto r
	}
	if x&1 != 0 {
		goto s
	}
	J = x
t:
	if J != 0 {
		f = i
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = Fn12625(m, as, y)
	a = m.M
	if at == 0 {
		f = i
		goto d
	}
	K = 1
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if au != 0 {
		f = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	f = K
d:
	L = f
u:
	if L != 0 {
		goto v
	}
	P = Fn12482(m, l0, 8401870)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto h
	}
	if P == 0 {
		goto i
	}
	Q = P
w:
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	if aO == 0 {
		e = b
		goto a
	}
i:
	j = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if R == j {
		g = j
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aP != 13 {
		g = j
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		g = j
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	if z == A {
		goto x
	}
	if z&1 != 0 {
		goto y
	}
	S = z
z:
	if S != 0 {
		g = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aR = Fn12625(m, aQ, A)
	a = m.M
	if aR == 0 {
		g = j
		goto e
	}
	T = 1
	aS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aS != 0 {
		g = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = A
	g = T
e:
	U = g
A:
	if U != 0 {
		goto B
	}
	Z = Fn12482(m, l0, 8928102)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto h
	}
	if Z != 0 {
		aa = Z
		goto j
	}
	return 1
a:
	return e
l:
	G = 1
	goto o
m:
	E = 0
	goto n
C:
	k = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ab == k {
		h = k
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bb != 13 {
		h = k
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q == 0 {
		h = k
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+16))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	if B == C {
		goto D
	}
	if B&1 != 0 {
		goto E
	}
	ac = B
F:
	if ac != 0 {
		h = k
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = Fn12625(m, bc, C)
	a = m.M
	if bd == 0 {
		h = k
		goto f
	}
	ad = 1
	be = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if be != 0 {
		h = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	h = ad
f:
	ae = h
G:
	if ae != 0 {
		goto H
	}
	al = Fn12482(m, l0, 8836634)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto h
	}
	if al == 0 {
		e = b
		goto a
	}
	D = al
I:
	bi = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if bi != 0 {
		e = b
		goto a
	}
	bj = Fn1084(m, D, 8799752)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto h
	}
	e = bj ^ 1
	goto a
p:
	aq = Fn27948(m, H, 9003621)
	a = m.M
	if aq != 0 {
		goto C
	}
	goto q
r:
	L = 1
	goto u
s:
	J = 0
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N == 0 {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	r = N
J:
	c = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if aE != aD {
		goto b
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if aF != aC {
		goto b
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if aG != aB {
		goto b
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if aH != aA {
		goto b
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	if aI != az {
		goto b
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	if aJ != ay {
		goto b
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	if aK != ax {
		goto b
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	if aL != aw {
		goto b
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if aM == av {
		Q = r
		goto w
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if O != 0 {
		r = O
		goto J
	}
	goto i
h:
	return 0
j:
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	return base.B2i32(ba != 0)
x:
	U = 1
	goto A
y:
	S = 0
	goto z
B:
	V = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if W == 0 {
		e = V
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	s = W
K:
	d = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if a0 != X {
		goto c
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if a1 != aZ {
		goto c
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if a2 != aY {
		goto c
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if a3 != aX {
		goto c
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	if a4 != aW {
		goto c
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	if a5 != aV {
		goto c
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	if a6 != aU {
		goto c
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	if a7 != X {
		goto c
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	if a8 == aT {
		aa = s
		goto j
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if Y != 0 {
		s = Y
		goto K
	}
	e = V
	goto a
D:
	ae = 1
	goto G
E:
	ac = 0
	goto F
H:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if af == 0 {
		e = b
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	t = af
L:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if bf == bg {
		goto M
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ak != 0 {
		t = ak
		goto L
	}
	e = b
	goto a
M:
	u = 1
N:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(u+ag))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[30]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[17]))))
	if ai == 0 {
		goto O
	}
	if aj == ah {
		u = u + 1
		goto N
	}
O:
	if aj == ah {
		D = t
		goto I
	}
	goto k
	goto k
}
func Fn1696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, C, b, j, D, k, E, r, s, e, l, f, o, F, G, H int32
	var I, t, J, K, L, N, O, u, v, P, w, Q, R, x, p, S int32
	var q, T, U, V, W, X, Y, y, c, Z, d, aa, ab, z, ac, A int32
	var B, ad, ae, af, ag, g, ah, ai, aj, ak, al, h, am, an, ao, ap int32
	var aq, i, ar, as, at, au, av, aw int32
	_ = W
	n = 0
	C = m.G0
	b = C - 384
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-5) <= 4294967291 {
		goto j
	}
	if j == 1 {
		e = n
		l = n
		f = 0
		goto e
	}
	r = l0 - -64
	if uint32(j) < 3 {
		e = r
		l = n
		f = 0
		goto e
	}
	if j == 4 {
		goto k
	}
	s = 0
l:
	e = r
	l = s
	f = l0 + 80
e:
	o = l0 + 48
	base.MemoryFill(m, b, int32(0), int32(384))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch F - 6 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
	N = Fn11640(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		goto o
	}
	w = u + 16
	Q = Fn27955(m, w)
	a = m.M
	if Q != v {
		goto p
	}
	x = 0
	p = Fn9264(m, w, 8990680, 16, x, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if p == 0 {
		goto q
	}
	U = Fn1685(m, b, p, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9230(m, p, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if U != 0 {
		goto f
	}
g:
	Fn1687(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 384
	return
j:
	Fn9524(m, 1, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn9525(m, 1, k, k, k, k)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	return
k:
	s = l0 + 96
	goto l
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y != 0 {
		goto r
	}
s:
	Fn1687(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	t = Fn11501(m, G, 8701267, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	K = Fn1685(m, b, t, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto g
	}
	goto f
o:
	Fn9538(m, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
p:
	Fn9533(m, 1, 8540414, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
q:
	q = 0
	Fn1686(m, q, q, 2, 8831922, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
t:
	d = Fn9499(m, c, 1, 24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = d + 16
	if c != 0 {
		goto v
	}
w:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(ac)
	A = d
	B = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	if e|f == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ad != 0 {
		goto y
	}
z:
	af = Fn1690(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 0
h:
	if e == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ah != 0 {
		goto A
	}
	Fn11797(m, g+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
i:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if am != 0 {
		goto B
	}
	Fn11797(m, h+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
c:
	if l == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ar != 0 {
		goto C
	}
	Fn11797(m, i+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
d:
	Fn1687(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
r:
	c = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c != 0 {
		goto t
	}
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, _consts[16]))
	A = ab
	B = 6
	goto x
v:
	base.MemoryCopy(m, z, y, c)
	goto w
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ae != 0 {
		goto h
	}
	goto z
A:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn9634(m, g, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto i
B:
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn9634(m, h, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
C:
	as = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn9634(m, i, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var X, A, B, C, Y, h, i, Z, s, t, D, E, F, G, H, I int32
	var b, u, aa, ab, j, v, ac, ad, w, x, J, ae, K, k, c, y int32
	var af, L, l, n, o, p, q, r, ag, N, O, ah, ai, aj, P, ak int32
	var Q, R, al, d, e, f, g, z, S, am, T, U, an, ao int32
	var V, W int64
	X = Fn27955(m, l6)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if A != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[33])) = 71
h:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l7))) = W
	return -1
e:
	an = Fn1737(m, l0, l1, l2, b, u, l7)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	return an
c:
	if h <= 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(i-16)))
	u = *(*int32)(unsafe.Add(a, uint32(i-12)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(aa) <= uint32(u) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab == 0 {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = j
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if b != -2 {
		goto i
	}
	k = j
j:
	c = int32(1) << (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(l7)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = k
	y = Fn9499(m, k, c, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	L = k << (uint(v) % 32)
	if L != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l7))) = y
	if b < 0 {
		T = 0
		goto n
	}
	l = l7 + 12
	n = l7 + 8
	o = l7 + 4
	p = b
	q = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(l7)))
	ag = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	if uint32(ag) <= uint32(q) {
		d = l
		e = r
		f = o
		g = n
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if uint32(int32(base.Ui32(int32(-1))>>(uint(N)%32))) < uint32(p) {
		d = l
		e = r
		f = o
		g = n
		goto a
	}
	O = p << (uint(N) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(ah<<(uint(ai)%32)) < uint32(int32(int64(O)+int64(c))) {
		goto p
	}
	if c != 0 {
		goto q
	}
r:
	P = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = *(*int32)(unsafe.Add(a, uint32(ak+p<<2)))
	if Q < P {
		U = P
		goto s
	}
	R = q + 1
	if R != 10000 {
		p = Q
		q = R
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(l7)))
	d = l
	e = al
	f = o
	g = n
a:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	S = e
t:
	Fn9438(m, S)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	T = -1
n:
	U = T
s:
	return U
f:
	B = 1
	C = X + B
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	h = B
u:
	i = Y + h*136
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i-70))))
	if Z == 2 {
		goto v
	}
w:
	I = h + 1
	if uint32(I) <= uint32(A) {
		h = I
		goto u
	}
	goto g
v:
	if C == 0 {
		goto c
	}
	s = i - 136
	t = l6
	D = C
x:
	E = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if E == F {
		goto y
	}
	if F == E&255 {
		goto c
	}
	goto w
y:
	G = 1
	H = D - G
	if H != 0 {
		s = s + 2
		t = t + G
		D = H
		goto x
	}
	goto c
k:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l7))) = V
	S = 0
	goto t
d:
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	d = l7 + 12
	e = j
	f = l7 + 4
	g = l7 + 8
	goto a
i:
	if b < 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	w = j
	x = b
z:
	if 9999 < uint32(w) {
		goto d
	}
	if uint32(int32(uint32(ac<<(uint(ad)%32))>>2)) <= uint32(x) {
		goto d
	}
	J = w + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = *(*int32)(unsafe.Add(a, uint32(ae+x<<2)))
	if 0 <= K {
		w = J
		x = K
		goto z
	}
	k = J
	goto j
b:
	return 0
l:
	base.MemoryFill(m, y, int32(0), L)
	goto m
p:
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	d = l
	e = r
	f = o
	g = n
	goto a
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	base.MemoryCopy(m, int32(int64(r)+int64(q<<(uint(v)%32))), int32(int64(aj)+int64(O)), c)
	goto r
}
func Fn1972(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, o, R, h, S, e, c, T, U, i, V, z, W, p, q int32
	var A, B, C, j, D, k, E, X, r, Y, l, s, F, Z, G, H int32
	var aa, ab, ac, ad, ae, n, I, af, ag, t, J, ah, K, L, ai, aj int32
	var ak, u, al, v, w, am, x, an, d, y, N, O, f, ao, g, ap int32
	var P, aq, ar, as, at int32
	Q = m.G0
	b = Q - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto i
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[34]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 8 {
		goto j
	}
	r = c
k:
	if r != 0 {
		goto l
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
i:
	Fn9524(m, 1, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn9525(m, 1, h, h, h, h)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return
e:
	O = N ^ 1
	if y == 0 {
		goto f
	}
	if O == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f < 0 {
		goto m
	}
	if f != 0 {
		goto n
	}
o:
	if f != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
r:
	t = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J != 4 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	K = 0
	L = ah
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	u = K
u:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if u|n != 0 {
		d = v
		y = u
		N = n
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w < 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x < 0 {
		goto w
	}
	if w != 0 {
		goto x
	}
y:
	if x != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(af-8)))
	d = ag
	y = l
	N = I
	goto e
h:
	if o == 3 {
		goto r
	}
	I = n
	goto g
l:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, ad+16, 0, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	l = 1
	if o == l {
		I = l
		goto g
	}
	s = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 4 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	G = Z
	H = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	n = H
	goto h
j:
	if c == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if i == c {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if V&1 != 0 {
		goto D
	}
	C = i
E:
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == c)
	if j == c {
		k = D
		goto d
	}
	if j != 0 {
		C = j
		goto E
	}
	k = D
d:
	E = k
F:
	if E != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[34]))
	r = X
	goto k
D:
	z = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if z == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+288))
	p = W
	q = z - 1
H:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = base.B2i32(A == c)
	if A == c {
		k = B
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto H
	}
	k = B
	goto d
G:
	E = 0
	goto F
I:
	aa = Fn9548(m, s, b+92, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		n = 0
		goto h
	}
	Fn9525(m, 9, 2, 0, 1, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
B:
	if F != 1 {
		goto I
	}
	G = 0
	H = 1
	goto C
J:
	ai = Fn9548(m, t, b+88, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		u = 0
		goto u
	}
	Fn9525(m, 9, 3, 0, 1, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
s:
	if J != 1 {
		goto J
	}
	K = l
	L = 0
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	Fn9533(m, 2, 8432833, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	Fn9533(m, 3, 8432833, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35]))) = w
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[36]))) = x
	goto A
f:
	if y|O == 0 {
		goto K
	}
	P = 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = Fn11258(m, b+72, b+56)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn9533(m, 2, 8432833, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = f
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = f
	goto q
K:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g < 0 {
		goto L
	}
	if g != 0 {
		goto M
	}
N:
	if g != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	Fn9533(m, 3, 8432833, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = g
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = g
	goto P
}
func Fn2232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, p, j, d, q, e, r, s, t, f, u, g, v, w, k int32
	var x, h, y, l, C, i, n, o, z, A, D, E, F, b, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	B = m.G0
	c = B - 16
	m.G0 = c
	p = 56
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = int32(uint32(j)>>3) & 63
	if uint32(d) < uint32(p) {
		q = p
	} else {
		q = 120
	}
	e = q - d
	r = e << 3
	s = r + j
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = t + int32(uint32(e)>>29) + base.B2i32(uint32(s) < uint32(r))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	f = 64 - d
	if uint32(f) <= uint32(e) {
		u = l1 + 40
		if f != 0 {
			base.MemoryCopy(m, u+d, int32(20765968), f)
		} else {
		}
		Fn2231(m, l1, u)
		a = m.M
		if uint32(d^127) < uint32(e) {
			g = f
			for {
				Fn2231(m, l1, g+20765968)
				a = m.M
				v = g - -64
				if uint32(g+127) < uint32(e) {
					g = v
					continue
				}
				break
				break
			}
			w = v
		} else {
			w = f
		}
		k = w
		x = 0
	} else {
		k = 0
		x = d
	}
	h = l1 + 40
	y = e - k
	if y != 0 {
		base.MemoryCopy(m, x+h, k+20765968, y)
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l - -64
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = C + base.B2i32(4294967231 < uint32(l))
	i = int32(uint32(l)>>3) & 63
	if 56 <= uint32(i) {
		n = 64 - i
		if n != 0 {
			base.MemoryCopy(m, i+h, c+8, n)
		} else {
		}
		Fn2231(m, l1, h)
		a = m.M
		o = n
		z = 0
	} else {
		o = 0
		z = i
	}
	A = 8 - o
	if A != 0 {
		base.MemoryCopy(m, z+h, c+8+o, A)
	} else {
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 8
	G = int32(uint32(F) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(uint32(K) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(O)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(uint32(Q) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = int32(uint32(V) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = int32(uint32(aa) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ad)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = int32(uint32(af) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ai)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = int32(uint32(ak) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(an)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aq = int32(uint32(ap) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ar)
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = c + 16
	return
}
func Fn2502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, A, b, B, C, D, E, s, F, G, H, g, c, I, l, J int32
	var t, K, o, L, e, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, u, ab, f, ac, ad, ae, v, af, h, w, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, x, d, p, ar, y, i, as, at int32
	var au, av, q, aw, ax, j, n, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, z, aH, r float64
	_ = au
	k = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	Fn2371(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	E = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if D == 8 {
		goto f
	}
	s = 0
g:
	F = Fn9561(m, C, s, 8389917, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	c = g - 32
	Fn2371(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = g - 24
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if L == 7 {
		goto i
	}
	aH = Fn2441(m, o, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g-28)))
	if ap <= 0 {
		r = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	return
f:
	s = l0 + 16
	goto g
h:
	t = 0
	Fn11869(m, t, 8597651, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	x = 0
	d = g - 28
	p = Fn24943(m, aq, r, x, x, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y != 15 {
		j = 0
		n = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	i = Fn9485(m, p<<1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	au = Fn24943(m, at, r, i, p, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto j
	}
	if q <= 0 {
		j = i
		n = q
		goto c
	}
	Fn9438(m, i)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i
	n = ax
c:
	*(*int32)(unsafe.Add(a, _consts[38])) = n
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ay {
		goto k
	}
	aA = Fn2365(m, j, p, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9438(m, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[38])) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aE {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	goto b
i:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	O = Fn2503(m, e, 8621146, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn2503(m, e, 8644252, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn2503(m, e, 8580345, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn2503(m, e, 8673764, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn2503(m, e, 8970349, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn2503(m, e, 8415167, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	u = Fn24946(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = g - 28
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ac {
		h = k
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	v = m.T0[ae].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if v != 0 {
		h = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	h = 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah <= 0 {
		goto q
	}
r:
	aG = Fn24922(m, h, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn23931(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = aG
s:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[38])) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am <= 0 {
		r = z
		goto d
	}
	Fn2379(m, c, 8925385)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if N != 0 {
		goto o
	}
	goto n
p:
	Fn2377(m, c, w, 8621724)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = float64(0)
	goto s
q:
	Fn22828(m, h, O+1900, Q, Y, S, U, W)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto r
j:
	j = 0
	n = q
	goto c
k:
	Fn2379(m, c, 8925408)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn2379(m, c, 9163981)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, r, s, F, G, H, i, I, J, K, t, L, N, c, O int32
	var P, Q, u, j, k, v, g, R, w, S, l, x, y, T, U, V int32
	var W, z, X, Y, Z, n, aa, ab, ac, A, ad, ae, d, af, ag, ah int32
	var B, o, p, C, h, ai, q, aj, b, ak int32
	var al, e, am, f int64
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch r - 33 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28:
		goto c
	case 12:
		goto f
	case 29:
		goto g
	default:
	}
	if r == 0 {
		goto h
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(B) < uint32(o+2) {
		goto i
	}
	q = o
j:
	aj = 11565
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = q + 2
	b = l1
a:
	ak = m.G0
	m.G0 = ak + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if T != 1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, U, V, 13)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	am = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = am
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if X&16 == 0 {
		goto k
	}
	n = z
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+44)))
	if aa&1 != 0 {
		goto m
	}
	A = n
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto o
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	b = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(u) < uint32(j+1) {
		goto q
	}
	l = j
	x = 45
r:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(x)
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + y
	b = l1 + y
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2522
	b = l1 + 1
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if F&16 == 0 {
		goto s
	}
	i = s
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if I&1 != 0 {
		goto u
	}
	t = i
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto w
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q
	b = l1 + 1
	goto a
s:
	Fn3365(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		i = H
		goto t
	}
b:
	return 0
u:
	Fn3366(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = K
	goto v
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto a
	}
	b = l2
	goto a
q:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = u - k + 4097
	g = Fn3530(m, k, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + v
	w = g + (j - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = w
	x = S
	goto r
k:
	Fn3365(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = Z
	goto l
m:
	Fn3366(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = ac
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ag == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto a
	}
	b = l2
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = B - p + 4098
	h = Fn3530(m, p, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + C
	q = h + (o - p)
	goto j
}
func Fn3511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, c, g, N, h, r, s, O, P, Q, t, u, v, R, S, k int32
	var l, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, w, x, d, al, n, y, am, an, z, A, B, ao, ap int32
	var aq, ar, as, at, C, au, av, e, o, D, E, f, p, q, F, G int32
	var aw, i, j, H, ax, I, ay, az, J, aA, aB, aC, aD, aE, aF, K int32
	var aG, b int32
	L = m.G0
	c = L - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if N&1 != 0 {
		goto j
	}
	switch g - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto d
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	switch g - 88 {
	case 0:
		goto o
	case 1:
		goto p
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto d
	case 13:
		goto q
	default:
	}
	if g == 138 {
		goto r
	}
d:
	Fn3467(m, l0, l1, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
c:
	b = 1
a:
	m.G0 = c + 16
	return b
e:
	Fn3467(m, l0, l1, 11)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	b = d
	goto a
f:
	K = n - 168
	if 28 < uint32(K) {
		goto e
	}
	if int32(1)<<(uint(K)%32)&272629761 != 0 {
		b = d
		goto a
	}
	goto e
r:
	aE = Fn3513(m, l0, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	b = aE
	goto a
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aB == 0 {
		goto s
	}
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+144)) = 3
	b = 1
	goto a
j:
	if g == 89 {
		goto u
	}
	Fn3467(m, l0, l1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r != 0 {
		goto v
	}
w:
	Fn3467(m, l0, l1, 22)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto c
x:
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if t == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t - 1
y:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v != 0 {
		goto z
	}
	k = 0
A:
	l = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		b = l
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if U == 89 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2626
	b = l
	goto a
v:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(s+r<<2-4)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if O != P {
		goto x
	}
	goto w
b:
	return 0
z:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R+v<<2-4)))
	k = S
	goto A
B:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == 2 {
		b = l
		goto a
	}
	goto C
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+88))
	C = Fn3354(m, l1, c+8, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = C
	if C != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + 8
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == o {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	f = o
	p = o
	q = D
E:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p+E))))
	G = F - 9
	if 23 < uint32(G) {
		i = f
		j = q
		goto h
	}
	if int32(1)<<(uint(G)%32)&8388635 == 0 {
		i = f
		j = q
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(F)
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = f + 1
	j = aw
h:
	H = p + 1
	if uint32(H) < uint32(j) {
		f = i
		p = H
		q = j
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
F:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ax != 0 {
		goto G
	}
	J = 0
H:
	if J != av {
		goto d
	}
	goto c
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = *(*int32)(unsafe.Add(a, uint32(B+A<<2-4)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	if ao == ap {
		goto i
	}
	Fn3467(m, l0, l1, 22)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto c
o:
	aj = Fn3470(m, l0, l1, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+144)) = 3
	b = 1
	goto a
p:
	af = Fn3470(m, l0, l1, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+144)) = 3
	b = 1
	goto a
q:
	ad = Fn3505(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = ad
	goto a
n:
	Fn3467(m, l0, l1, 33)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
m:
	X = Fn3476(m, l0, l1, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Z == 0 {
		goto J
	}
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+144)) = 3
	b = 1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto K
I:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x - 1
L:
	d = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if al&2 == 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch n - 18 {
	case 0, 5, 14, 22, 37:
		b = d
		goto a
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto e
	default:
	}
	y = n - 100
	if 24 < uint32(y) {
		goto f
	}
	if int32(1)<<(uint(y)%32)&16810081 == 0 {
		goto f
	}
	b = d
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto F
G:
	I = Fn3475(m, l0, c+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = I
	if I != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = az
	goto H
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto t
}
func Fn3583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, a1, j, Z, C, D, aa, ab, ac, ad, ae, af, k, t, E, d int32
	var F, a2, ag, ah, ai, aj, ak, e, l, u, G, H, a3, al, am, an int32
	var ao, ap, f, n, v, I, J, a4, aq, ar, as, at, au, g, o, w int32
	var K, L, a5, av, aw, ax, ay, az, h, p, x, N, O, a6, aA, aB int32
	var aC, aD, aE, i, q, y, P, a7, a8, aF, aG, aH, aI, aJ, r, s int32
	var aK, aL, a9, z, aM, aN, Q, aO, aP, c, b, aQ, aR, ba, aS, bb int32
	var bc, aT, R, aU, aV, S, aW, T, U, bd, aX, be, aY, aZ, V, bf int32
	var W, A, X, a0, Y, bg, bh, bi int32
	_, _, _, _, _, _, _ = a2, a3, a4, a5, a6, a8, a9
	B = 0
	a1 = m.G0
	j = a1 - 128
	m.G0 = j
	Z = l0 + 2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if D == B {
		goto b
	}
	ad = C & 65535
	if ad != 0 {
		goto c
	}
	ae = l0
d:
	af = base.B2i32(ad == 0)
	k = af
	t = l0
	E = ae
	d = af
e:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if F != 0 {
		goto f
	}
	if D != 0 {
		goto g
	}
	ai = t
h:
	aj = 1
	if D != 0 {
		goto i
	}
	ak = d + aj
j:
	e = ak
	l = k
	u = ai
	G = E
k:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if H != 0 {
		goto l
	}
	if F != 0 {
		goto m
	}
	an = u
n:
	ao = 1
	if F != 0 {
		goto o
	}
	ap = e + ao
p:
	f = ap
	n = l
	v = an
	I = G
q:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if J != 0 {
		goto r
	}
	if H != 0 {
		goto s
	}
	as = v
t:
	at = 1
	if H != 0 {
		goto u
	}
	au = f + at
v:
	g = au
	o = n
	w = as
	K = I
w:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if L != 0 {
		goto x
	}
	if J != 0 {
		goto y
	}
	ax = w
z:
	ay = 1
	if J != 0 {
		goto A
	}
	az = g + ay
B:
	h = az
	p = o
	x = ax
	N = K
C:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if O != 0 {
		goto D
	}
	if L != 0 {
		goto E
	}
	aC = x
F:
	aD = 1
	if L != 0 {
		goto G
	}
	aE = h + aD
H:
	i = aE
	q = p
	y = aC
	P = N
I:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if a7 != 0 {
		goto J
	}
	if O != 0 {
		goto K
	}
	aH = y
L:
	aI = 1
	if O != 0 {
		goto M
	}
	aJ = i + aI
N:
	r = aJ
	s = q
	aK = aH
	aL = P
O:
	a9 = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto P
	}
	z = aL
Q:
	if C&65535 != 0 {
		goto R
	}
	aM = l0
S:
	if z == Z {
		goto T
	}
	aN = z
U:
	if uint32(s) < uint32(r) {
		goto V
	}
	Q = s
W:
	if 2 <= uint32(Q) {
		goto X
	}
	aO = 0
Y:
	aP = 0
	c = aP
	b = j
	aQ = aP
Z:
	if aQ&1 != 0 {
		goto aa
	}
ab:
	aS = l0 + c<<1
	if aS == aO {
		goto ac
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if R != 0 {
		goto ad
	}
	if j+128-b == 0 {
		goto ae
	}
	be = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(be)
	aY = 1
af:
	aZ = aY
ag:
	V = aZ + b
	if c == 7 {
		Y = V
		goto ah
	}
	bf = 58
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bf)
	W = c
	A = V + 1
	X = 0
a:
	a0 = W + 1
	if uint32(a0) < 8 {
		c = a0
		b = A
		aQ = X
		goto Z
	}
	Y = A
ah:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bg)
	bh = Fn8205(m, j, Y-j, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto ai
	}
	m.G0 = j + 128
	return bh
b:
	aa = C & 65535
	if aa != 0 {
		goto aj
	}
	ab = l0
ak:
	if aa != 0 {
		goto al
	}
	ac = 2
am:
	k = B
	t = ab
	E = B
	d = ac
	goto e
aj:
	ab = Z
	goto ak
al:
	ac = 1
	goto am
c:
	ae = 0
	goto d
f:
	a2 = base.B2i32(uint32(k) < uint32(d))
	if uint32(k) < uint32(d) {
		goto an
	}
	ag = E
ao:
	if uint32(k) < uint32(d) {
		goto ap
	}
	ah = k
aq:
	e = d
	l = ah
	u = t
	G = ag
	goto k
an:
	ag = t
	goto ao
ap:
	ah = d
	goto aq
g:
	ai = l0 + 4
	goto h
i:
	ak = aj
	goto j
l:
	a3 = base.B2i32(uint32(l) < uint32(e))
	if uint32(l) < uint32(e) {
		goto ar
	}
	al = G
as:
	if uint32(l) < uint32(e) {
		goto at
	}
	am = l
au:
	f = e
	n = am
	v = u
	I = al
	goto q
ar:
	al = u
	goto as
at:
	am = e
	goto au
m:
	an = l0 + 6
	goto n
o:
	ap = ao
	goto p
r:
	a4 = base.B2i32(uint32(n) < uint32(f))
	if uint32(n) < uint32(f) {
		goto av
	}
	aq = I
aw:
	if uint32(n) < uint32(f) {
		goto ax
	}
	ar = n
ay:
	g = f
	o = ar
	w = v
	K = aq
	goto w
av:
	aq = v
	goto aw
ax:
	ar = f
	goto ay
s:
	as = l0 + 8
	goto t
u:
	au = at
	goto v
x:
	a5 = base.B2i32(uint32(o) < uint32(g))
	if uint32(o) < uint32(g) {
		goto az
	}
	av = K
aA:
	if uint32(o) < uint32(g) {
		goto aB
	}
	aw = o
aC:
	h = g
	p = aw
	x = w
	N = av
	goto C
az:
	av = w
	goto aA
aB:
	aw = g
	goto aC
y:
	ax = l0 + 10
	goto z
A:
	az = ay
	goto B
D:
	a6 = base.B2i32(uint32(p) < uint32(h))
	if uint32(p) < uint32(h) {
		goto aD
	}
	aA = N
aE:
	if uint32(p) < uint32(h) {
		goto aF
	}
	aB = p
aG:
	i = h
	q = aB
	y = x
	P = aA
	goto I
aD:
	aA = x
	goto aE
aF:
	aB = h
	goto aG
E:
	aC = l0 + 12
	goto F
G:
	aE = aD
	goto H
J:
	a8 = base.B2i32(uint32(q) < uint32(i))
	if uint32(q) < uint32(i) {
		goto aH
	}
	aF = P
aI:
	if uint32(q) < uint32(i) {
		goto aJ
	}
	aG = q
aK:
	r = i
	s = aG
	aK = y
	aL = aF
	goto O
aH:
	aF = y
	goto aI
aJ:
	aG = i
	goto aK
K:
	aH = l0 + 14
	goto L
M:
	aJ = aI
	goto N
P:
	z = aK
	goto Q
R:
	aM = z
	goto S
T:
	aN = aM
	goto U
V:
	Q = r
	goto W
X:
	aO = aN
	goto Y
aa:
	aR = 1
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l0+c<<(uint(aR)%32)))))
	if ba == 0 {
		W = c
		A = b
		X = aR
		goto a
	}
	goto ab
ac:
	bb = 58
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bb)
	if c != 0 {
		goto aL
	}
	bc = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bc)
	aT = b + 2
aM:
	W = c + (Q - 1)
	A = aT
	X = 1
	goto a
aL:
	aT = b + 1
	goto aM
ad:
	aU = 0
	aV = R
aN:
	S = aU + 1
	aW = int32(uint32(aV) >> 4)
	if aW != 0 {
		aU = S
		aV = aW
		goto aN
	}
	T = R
	U = b + S - 1
aO:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(T&15)+uint32(_consts[39]))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bd)
	aX = int32(uint32(T) >> 4)
	if aX != 0 {
		T = aX
		U = U - 1
		goto aO
	}
	aY = S
	goto af
ae:
	aZ = 0
	goto ag
ai:
	return 0
}
func Fn3646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, X, b, j, u, Y, k, Z, aa, v, w, ab, c, l, x, y int32
	var z, ac, ad, d, A, n, B, C, D, ae, E, F, o, p, q, r int32
	var af, ag, g, e, ah, G, H, I, ai, h, aj, J, ak, al, am, K int32
	var an, s, L, ao, ap, aq, N, ar, O, as, at, au, P, av, Q, R int32
	var aw, t, ax, ay, az, S, T, U, aA, aB, aC, V, aD, aE, f, aF int32
	var W int32
	_, _ = ap, ay
	i = 0
	X = m.G0
	b = X - 608
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-4) <= 4294967292 {
		goto j
	}
	k = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto k
	}
	v = 1
	w = Fn9542(m, k, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto e
	}
	o = 9
	p = k
	q = v
	r = 4
f:
	Fn9525(m, o, q, 0, r, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = b + 608
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aF&64 != 0 {
		goto l
	}
	W = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto b
n:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		f = c
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
	f = c
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	R = 0
	Fn11252(m, b+80, 27, R, R)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = -108
o:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	ay = Fn11299(m, b+80, ax, b+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	S = t + 4
	if S != 0 {
		t = S
		goto o
	}
	T = 0
	U = Fn3647(m, c, b+80, T, T, l2, Q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn11312(m, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	aC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aC&64 != 0 {
		goto p
	}
	V = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto b
r:
	P = Fn3616(m, 0, 3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	Q = P
	goto g
d:
	e = Fn3616(m, g, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if d == 0 {
		Q = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if H == G {
		goto n
	}
	I = 0
s:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+32))
	h = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+604, b+72, b+80, 128, b+76)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = I & 1
	if J != 0 {
		goto h
	}
	if 4 < uint32(h) {
		goto h
	}
	ak = Fn3647(m, c, 0, b+80, h, l2, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = ak
	goto c
t:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	g = ag
	goto d
j:
	u = 1
	Fn9524(m, u, 3)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		o = u
		p = i
		q = i
		r = 0
		goto f
	}
a:
	return
e:
	if j == 1 {
		goto r
	}
	l = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 6 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	d = ad
i:
	A = 0
	if j != 3 {
		g = A
		goto d
	}
	n = l0 + 80
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B == 6 {
		goto t
	}
	if B == 1 {
		g = A
		goto d
	}
	C = 3
	D = Fn9542(m, n, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if D != 0 {
		g = D
		goto d
	}
	E = n
	F = C
v:
	o = 9
	p = E
	q = F
	r = 5
	goto f
k:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	c = aa
	goto e
u:
	if x == 1 {
		d = i
		goto i
	}
	y = 2
	z = Fn9542(m, l, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z != 0 {
		d = z
		goto i
	}
	E = l
	F = y
	goto v
w:
	O = 0
	as = Fn3647(m, c, b+24, O, O, l2, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn11312(m, b+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = as
	goto c
h:
	if J == 0 {
		goto x
	}
y:
	if h != 0 {
		goto z
	}
A:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar != 0 {
		I = 1
		goto s
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = 0
	Fn11252(m, b+24, am, K, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto y
z:
	s = b + 80
	L = h
B:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = Fn11296(m, b+24, ao, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = L - 1
	if N != 0 {
		s = s + 4
		L = N
		goto B
	}
	goto A
p:
	V = 6
	goto q
l:
	W = 6
	goto m
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, j, v, w, x, y, z, A, q, Q, R, B, C, r, s int32
	var t, D, e, d, k, b, S, T, U, V, E, W, c, X, l, n int32
	var F, G, H, I, J, K, u, Y, Z, L, N, O, aa, f, g, P int32
	var o, p int32
	h = l1 << 1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(i-j) < uint32(h) {
		goto h
	}
	r = j
	s = i
i:
	if l1 == 0 {
		o = r
		p = s
		goto c
	}
	t = l0
	D = l1
	e = h - 2
	d = r
	k = s
j:
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(b) <= 1105 {
		goto k
	}
	if uint32(b+-8192) <= 1602 {
		goto l
	}
	if uint32(b-12288) <= 981 {
		goto m
	}
	if uint32(b-19968) <= 20991 {
		goto n
	}
	if 254 < uint32(b-65280) {
		goto f
	}
	E = b & 255
	if E == 4 {
		goto o
	}
	if E == 94 {
		goto p
	}
	if uint32(b-65281) <= 92 {
		goto q
	}
	if 5 < uint32(b-65504) {
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[41]))))
	c = W
a:
	if uint32(c) < 41216 {
		goto f
	}
	if 160 < uint32(c&255) {
		goto r
	}
f:
	if 127 < uint32(b) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	f = d + 1
	g = k
d:
	P = D - 1
	if P != 0 {
		t = t + 4
		D = P
		e = e - 2
		d = f
		k = g
		goto j
	}
	o = f
	p = g
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	w = 1
	x = i - v - 16
	y = int32(uint32(x) >> (uint(w) % 32))
	if uint32(h) < uint32(y) {
		goto s
	}
	z = h
t:
	A = z + x
	q = Fn9502(m, v, w, A, 17)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	if q == 0 {
		o = j
		p = i
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	B = 16
	C = q + B
	r = C + (j - R) - B
	s = A + C
	goto i
s:
	z = y
	goto t
e:
	return
r:
	O = 8
	aa = c<<(uint(O)%32) | int32(uint32(c&65280)>>(uint(O)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aa)
	f = d + 2
	g = k
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3932(m, b, 2759, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) <= uint32(l-n) {
		f = n
		g = l
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = 1
	H = l - F - 16
	I = int32(uint32(H) >> (uint(G) % 32))
	if uint32(e) < uint32(I) {
		goto u
	}
	J = e
v:
	K = J + H
	u = Fn9502(m, F, G, K, 17)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	if u == 0 {
		o = n
		p = l
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	L = 16
	N = u + L
	f = N + (n - Z) - L
	g = N + K
	goto d
k:
	switch b - 324 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		goto g
	default:
	}
	switch b - 593 {
	case 0, 16:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto g
	default:
	}
	if b == 183 {
		goto b
	}
g:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[42]))))
	c = S
	goto a
l:
	switch b - 8212 {
	case 0:
		goto b
	case 1:
		c = 41386
		goto a
	default:
	}
	if 4294967285 < uint32(b-8570) {
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[43]))))
	c = T
	goto a
m:
	if b != 12539 {
		U = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[44]))))
		c = U
		goto a
	}
	c = 41380
	goto a
n:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[45]))))
	c = V
	goto a
o:
	c = 41447
	goto a
p:
	c = 41387
	goto a
q:
	c = b - 23392
	goto a
u:
	J = I
	goto v
}
func Fn3813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, C, D, E, F, G, H, s, aH, aI, I, J, aJ, K, L int32
	var N, O, P, Q, t, d, b, c, q, f, R, S, T, U, V, W int32
	var X, u, aK, aL, Y, Z, v, aa, aM, w, ab, ac, ad, ae, af, ag int32
	var x, aN, aO, ah, ai, r, aj, aP, aQ, e, g, y, z, ak, al, am int32
	var an, ao, ap, A, aR, aS, aq, ar, j, as, aT, B, at, au, av, aw int32
	var ax, ay, az, aA, k, l, n, aB, aC, aD, aE, aF, aG, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h-i) < uint32(l1) {
		goto d
	}
	K = l2 + 8
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l1 == 0 {
		aD = i
		aE = h
		aF = L
		aG = K
		goto e
	}
	N = i
	O = h
	P = L
	Q = K
f:
	t = l0
	d = l1 + 1
	b = N
	c = O
	q = P
g:
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	switch f {
	case 0:
		goto h
	default:
	case 10:
		goto i
	case 13:
		k = b
		l = c
		n = q
		goto c
	}
	if 72 <= uint32(q) {
		goto j
	}
	e = b
	g = c
	y = q
k:
	if base.B2i32(f != 61)&base.B2i32(uint32(f) <= 127) == 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	ay = e
	az = g
	aA = y + 1
m:
	k = ay + 1
	l = az
	n = aA
c:
	aB = 1
	aC = d - aB
	if aC != aB {
		t = t + 4
		d = aC
		b = k
		c = l
		q = n
		goto g
	}
	aD = k
	aE = l
	aF = n
	aG = Q
e:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	o = aD
	p = aE
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	D = 1
	E = h - C - 16
	F = int32(uint32(E) >> (uint(D) % 32))
	if uint32(l1) < uint32(F) {
		goto n
	}
	G = l1
o:
	H = G + E
	s = Fn9502(m, C, D, H, 17)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if s == 0 {
		o = i
		p = h
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = s
	I = 16
	J = s + I
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = J + (i - aI) - I
	O = J + H
	P = aJ
	Q = l2 + 8
	goto f
n:
	G = F
	goto o
b:
	return
i:
	if uint32(c-b) < uint32(d) {
		goto p
	}
	v = b
	aa = c
q:
	aM = 2573
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aM)
	k = v + 2
	l = aa
	n = 0
	goto c
h:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	ay = b
	az = c
	aA = R
	goto m
p:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	T = 1
	U = c - S - 16
	V = int32(uint32(U) >> (uint(T) % 32))
	if uint32(d) < uint32(V) {
		goto r
	}
	W = d
s:
	X = W + U
	u = Fn9502(m, S, T, X, 17)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if u == 0 {
		o = b
		p = c
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	Y = 16
	Z = u + Y
	v = Z + (b - aL) - Y
	aa = Z + X
	goto q
r:
	W = V
	goto s
j:
	w = d + 2
	if uint32(c-b) < uint32(w) {
		goto t
	}
	r = b
	aj = c
u:
	aP = 10
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(aP)
	aQ = 3389
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aQ)
	e = r + 3
	g = aj
	y = 0
	goto k
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ac = 1
	ad = c - ab - 16
	ae = int32(uint32(ad) >> (uint(ac) % 32))
	if uint32(w) < uint32(ae) {
		goto v
	}
	af = w
w:
	ag = af + ad
	x = Fn9502(m, ab, ac, ag, 17)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if x == 0 {
		o = b
		p = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	ah = 16
	ai = x + ah
	r = ai + (b - aO) - ah
	aj = ai + ag
	goto u
v:
	af = ae
	goto w
l:
	z = d + 1
	if uint32(g-e) < uint32(z) {
		goto x
	}
	j = e
	as = g
y:
	aT = 61
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aT)
	B = f & 15
	if uint32(B) < 10 {
		goto z
	}
	at = B + 55
A:
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(at)
	au = f & 255
	av = int32(uint32(au) >> 4)
	if uint32(au) < 160 {
		goto B
	}
	aw = av + 55
C:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aw)
	ax = 3
	k = j + ax
	l = as
	n = y + ax
	goto c
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	al = 1
	am = g - ak - 16
	an = int32(uint32(am) >> (uint(al) % 32))
	if uint32(z) < uint32(an) {
		goto D
	}
	ao = z
E:
	ap = ao + am
	A = Fn9502(m, ak, al, ap, 17)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if A == 0 {
		o = e
		p = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = A
	aq = 16
	ar = A + aq
	j = e - aS + ar - aq
	as = ar + ap
	goto y
D:
	ao = an
	goto E
z:
	at = B | 48
	goto A
B:
	aw = av | 48
	goto C
}
func Fn4375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, F, b, e, G, f, s, H, t, I, J, K, h, i, L, N int32
	var u, O, P, j, Q, R, v, S, T, U, w, d, g, V, W, X int32
	var Y, Z, x, aa, ab, y, ac, ad, z, A, B, ae, k, af, C, ag int32
	var l, ah, ai, aj, ak, al, am, an, ao, D, E, n, o, p, q, ap int32
	var c int64
	r = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-6) <= 4294967291 {
		goto i
	}
	f = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != 6 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
e:
	h = 0
	if e == 2 {
		d = h
		goto c
	}
	i = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto k
	}
	u = 3
	O = Fn9548(m, i, b+12, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		D = i
		E = u
		goto f
	}
l:
	if uint32(e) < 4 {
		d = h
		goto c
	}
	j = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q == 4 {
		goto m
	}
	v = 4
	S = Fn9548(m, j, b+56, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		D = j
		E = v
		goto f
	}
n:
	if e != 5 {
		d = h
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if U != 1 {
		goto o
	}
	w = 0
p:
	d = w
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g-24)))
	if V == 0 {
		goto q
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g-74))))
	if Z&16 != 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z <= 0 {
		goto t
	}
	A = z - 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	if d == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if B&65280 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if C&65280 != 0 {
		goto v
	}
w:
	ai = Fn4360(m, b+16, g-88, base.B2i32(l2 != 0))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	Fn9525(m, o, p, 0, q, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
i:
	Fn9524(m, 2, 5)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		n = r
		o = 1
		p = r
		q = 0
		goto d
	}
a:
	return
j:
	if s == 4 {
		goto y
	}
	t = 1
	I = Fn9555(m, f, b+52, b+48, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	n = f
	o = 9
	p = t
	q = 28
	goto d
y:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	goto e
f:
	n = D
	o = 9
	p = E
	q = 0
	goto d
k:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	goto n
o:
	w = l0 + 112
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
r:
	x = 0
	Fn11869(m, x, 8759153, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
t:
	Fn9533(m, 1, 9205604, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ac != 0 {
		A = -1
		goto u
	}
	Fn9538(m, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	goto w
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ak != 0 {
		goto z
	}
A:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if am != 0 {
		goto B
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	Fn11796(m, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto A
B:
	Fn11796(m, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, P, b, g, Q, h, R, S, s, t, T, e, u, U, V, v int32
	var w, x, y, i, W, X, z, Y, Z, j, aa, ab, A, ac, ad, B int32
	var C, D, E, F, k, l, n, o, ae, af, G, H, ag, ah, ai, aj int32
	var p, c, ak, al, am, an, I, ao, ap, aq, ar, as, J, at, K, L int32
	var q, au, r, av, aw, ax, ay, az, N int32
	var d, O, aA int64
	f = 0
	d = 0
	P = m.G0
	b = P - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if uint32(g-5) <= 4294967292 {
		goto f
	}
	h = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto g
	}
	s = 1
	t = Fn9542(m, h, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto c
	}
	D = h
	E = s
	F = 4
h:
	k = 9
	l = D
	n = F
	o = E
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9525(m, k, o, ae, n, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	Fn9622(m, b+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	m.G0 = b + 96
	return
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G-8)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if ag == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c = Fn9493(m, 1, 72)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = 0
	ao = Fn20095(m, al, e+16, am, an|1, c, 3413, I, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto k
	}
	Fn9438(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
f:
	Fn9524(m, 2, 4)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		k = 1
		l = 0
		n = f
		o = f
		goto d
	}
a:
	return
c:
	u = l0 - -64
	U = Fn9627(m, u, b+48, b+24, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto l
	}
	if g == 2 {
		goto b
	}
	i = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto m
	}
	z = 3
	Y = Fn9548(m, i, b+20, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		B = i
		C = z
		goto n
	}
o:
	if g != 4 {
		goto b
	}
	j = l0 + 96
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aa == 4 {
		goto p
	}
	A = 4
	ac = Fn9548(m, j, b+16, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	B = j
	C = A
n:
	D = B
	E = C
	F = 0
	goto h
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	e = S
	goto c
l:
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		goto q
	}
	x = 9
r:
	if w != 0 {
		goto s
	}
	y = 12
t:
	k = x
	l = u
	n = y
	o = v
	goto d
q:
	x = v
	goto r
s:
	y = 0
	goto t
m:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	goto o
p:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aq&64 == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = O
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aA
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	if base.I32_wrap_i64(O) == 25637016 {
		goto w
	}
x:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		goto y
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if r != 0 {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	N = 3
	goto i
u:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
	goto v
w:
	J = Fn9469(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = c + 12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	base.MemoryCopy(m, J, L, int32(156))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	goto x
y:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = au + 1
	goto z
A:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	goto B
}
func Fn4543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, Q, R, S, T, U, V, W, X, p, q, Y, f, Z, g int32
	var r, aa, h, i, s, ab, ac, ad, ae, t, u, v, e, af, w, ag int32
	var ah, ai, aj, ak, x, y, al, j, z, k, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, A, B, ax, d, C, ay, az, D, aA, E, aB int32
	var aC, aD, l, aE, F, aF, aG, G, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, H, aQ, aR, aS, I, J, aT, n, K, L, aU, aV, aW, aX, aY int32
	var aZ, N, O, a0, P, a1, a2, a3, a4, a5, c int32
	_ = T
	o = 1
	if l2 != 2 {
		c = o
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if Q&1 == 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R&2 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = Fn19907(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	W = V | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
e:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if X == 0 {
		c = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if p == -1 {
		goto h
	}
	e = p
i:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	switch af {
	case 0:
		goto j
	case 1, 5:
		goto k
	default:
	case 3:
		goto l
	case 4:
		c = 0
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I == 10 {
		goto m
	}
	n = l1
	K = I
n:
	switch K&255 - 1 {
	case 0:
		goto o
	default:
	case 5:
		N = e
		goto p
	}
	aX = Fn11640(m, n)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	N = aZ
p:
	O = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	a2 = Fn20030(m, a0, N+O, P+16, a1, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		c = O
		goto b
	}
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4512(m, a4, l0, 8975606, 192)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
c:
	c = 0
b:
	return c
a:
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = Y + 16
	if f == 0 {
		goto d
	}
	Z = Fn27955(m, f)
	a = m.M
	if q == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if g == 0 {
		goto d
	}
	r = Z & 1073741823
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = 2
r:
	i = g + h<<2
	s = i + 8
	ab = Fn27958(m, s, f, r)
	a = m.M
	if ab != 0 {
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	if ac != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	u = ad
s:
	v = u - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v
	e = v
	goto i
d:
	u = 0
	goto s
f:
	ae = *(*int32)(unsafe.Add(a, uint32(i+4)))
	t = ae + h
	if t < aa {
		h = t
		goto r
	}
	goto d
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A == 10 {
		goto t
	}
	d = l1
	C = A
u:
	switch C&255 - 1 {
	case 0:
		goto v
	default:
	case 5:
		goto g
	case 8:
		goto w
	}
	aM = Fn11640(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = 0
		goto b
	}
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aR = Fn20024(m, aO, aP+1, H+16, aQ, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return base.B2i32(aR == 0)
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x == 10 {
		goto x
	}
	j = l1
	z = x
y:
	k = 1
	if z == k {
		goto z
	}
	Fn11632(m, j)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = Fn20027(m, aq, ar+1, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		c = k
		goto b
	}
A:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4512(m, av, l0, 8975606, 130)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
j:
	w = 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = Fn20029(m, ag, e+w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		c = w
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4512(m, aj, l0, 8975606, 104)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	j = y + 8
	z = al
	goto y
z:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = Fn20029(m, am, e+1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto A
	}
	c = k
	goto b
v:
	G = 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = Fn20029(m, aH, e+G)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		c = G
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4512(m, aK, l0, 8975606, 154)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
w:
	ay = *(*int32)(unsafe.Add(a, _consts[31]))
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	D = Fn11504(m, d, 8701267, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if D != 0 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4326(m, aF, l0, 9176515, 8868247)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	d = B + 8
	C = ax
	goto u
B:
	E = Fn9252(m, D, -1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn11796(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[16]))
	if E != 0 {
		goto C
	}
	l = aD
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	aE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aE&64 != 0 {
		goto E
	}
	F = 262
F:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	goto g
C:
	l = E
	goto D
E:
	F = 6
	goto F
o:
	L = 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = Fn20029(m, aU, e+L)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto q
	}
	c = L
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	n = J + 8
	K = aT
	goto n
}
func Fn4582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, f, u, k, Y, Z, v, aa, ab, g, c, ac, ad, h, ae, w int32
	var af, l, n, x, y, z, i, A, j, B, ag, o, ah, ai, aj, p int32
	var ak, al, C, am, an, ao, D, ap, E, F, aq, G, H, I, ar, as int32
	var J, b, at, au, K, L, av, N, aw, O, ax, P, ay, q, az, aA int32
	var aB, Q, aC, aD, aE, aF, d, aG, R, S, aH, aI, T, r, aJ, aK int32
	var s, e, aL, aM, U, aN, V, aO, aP, aQ, aR, aS, t, aT, W, aU int32
	_ = aR
	X = m.G0
	f = X - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto m
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[46]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 8 {
		goto n
	}
	o = c
o:
	if o == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, ai+16, 0, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
q:
	W = 0
	Fn8924(m, W, 8, 8853225, W)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	if d != 0 {
		goto r
	}
	Fn27076(m, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	if 7 < uint32(r) {
		goto f
	}
	if int32(1)<<(uint(r)%32)&225 == 0 {
		goto f
	}
	if b == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+724))
	s = aK
h:
	e = Fn4567(m, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 16
	Fn8924(m, 0, 2, 8575593, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U&64 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aN - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto c
	}
	if U&128 != 0 {
		goto u
	}
	Fn9438(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	Fn27076(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	if b == 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	T = aI
x:
	r = T
	goto g
y:
	S = 0
	Fn11869(m, S, 8479551, S)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
i:
	at = Fn27124(m, b, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto q
	}
	K = J + 16
	L = Fn27096(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if L != 0 {
		goto z
	}
A:
	q = Fn27097(m, b, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aA&2 == 0 {
		d = q
		goto j
	}
	if b == 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Q = aB
C:
	if Q == 0 {
		d = q
		goto j
	}
	Fn27076(m, q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn27062(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn27097(m, b, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = aE
j:
	if d == 0 {
		goto v
	}
	if d == 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	R = aG
E:
	r = R
	goto g
k:
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	I = 0
	Fn8924(m, I, 8192, 8910371, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if H == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(H-16)))
	J = G
	b = as
	goto i
l:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(ap-16)))
	if E != 0 {
		J = D
		b = E
		goto i
	}
	F = 0
	Fn11869(m, F, 8915501, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
F:
	Fn9524(m, 1, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
m:
	if u != 1 {
		goto F
	}
	k = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto G
	}
	v = Fn9542(m, k, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if v != 0 {
		G = v
		goto k
	}
	Fn9525(m, 9, 1, 0, 4, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
G:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	G = Z
	goto k
a:
	return
d:
	p = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 6 {
		goto H
	}
	C = Fn9542(m, p, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto l
	}
	Fn9525(m, 9, 2, 0, 4, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
n:
	if c == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if h == c {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ae&1 != 0 {
		goto I
	}
	z = h
J:
	i = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(i == c)
	if i == c {
		j = A
		goto e
	}
	if i != 0 {
		z = i
		goto J
	}
	j = A
e:
	B = j
K:
	if B != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[46]))
	o = ag
	goto o
I:
	w = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if w == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = af
	n = w - 1
M:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = base.B2i32(x == c)
	if x == c {
		j = y
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto M
	}
	j = y
	goto e
L:
	B = 0
	goto K
p:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
H:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	D = al
	goto l
z:
	N = L
N:
	Fn27076(m, N)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	O = Fn27096(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O != 0 {
		N = O
		goto N
	}
	P = 0
	Fn8924(m, P, 8, 8438276, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto A
B:
	Q = 1
	goto C
D:
	R = 7
	goto E
w:
	T = 1
	goto x
s:
	s = 9327185
	goto h
t:
	s = 9301590
	goto h
u:
	Fn27978(m, e)
	a = m.M
	goto c
r:
	aQ = *(*int32)(unsafe.Add(a, _consts[49]))
	aR = Fn9569(m, l1, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(t-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(t-12))) = d
	*(*int32)(unsafe.Add(a, uint32(t-16))) = b
	goto b
}
func Fn4779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, K, c, L, N, u, O, P, e, f, Q, v, R, S, w, x int32
	var g, n, y, T, U, V, o, i, W, X, Y, Z, aa, ab, ac, ad int32
	var z, ae, A, B, p, af, q, ag, ah, ai, aj, ak, al, am, j, r int32
	var an, ao, ap, aq, ar, as, C, at, s, D, au, av, E, aw, ax, t int32
	var F, ay, az, d, h, k, b, aA, G, aB, aC, aD, aE, aF, aG, aH int32
	var H, aI, aJ, aK, aL, I, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var J int32
	_, _, _, _, _, _, _, _, _, _ = R, aa, ak, ao, aw, ay, aF, aI, aN, aS
	l = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = u - P
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f)+228)))
	if w&96 != 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if w&8 == 0 {
		goto j
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	s = 0
	D = Fn9264(m, at+16, 8990680, s, s, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if D != 0 {
		t = D
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[51]))
	E = 0
	aw = Fn10001(m, av, E, 8989462, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
g:
	Fn9523(m)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return
h:
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	v = 0
	R = Fn10001(m, Q, v, 8490495, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	b = Fn9485(m, d&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	G = b + 16
	aB = Fn9235(m, h, G, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != d {
		goto l
	}
	if k != 0 {
		goto m
	}
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+180))
	if aR != h {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(d+G))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aV&64 != 0 {
		goto q
	}
	J = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto b
i:
	x = Fn11250(m, f+36, 8629342, 14)
	a = m.M
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		ar = *(*int32)(unsafe.Add(a, _consts[16]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = ar
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+180))
	if y == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+228)))
	if T&8 != 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if U&240 != 0 {
		goto c
	}
	j = y
	r = l
f:
	an = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ao = Fn9248(m, j, an, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aq
	h = j
	k = r
	goto e
c:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	i = Fn9264(m, V+16, 8990680, o, o, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if i == 0 {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ac&240 == 0 {
		j = i
		r = l
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+106)))
	if ad&2 != 0 {
		goto t
	}
	z = 16
u:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(g+z))))
	A = ae & 61440
	if A == 8192 {
		goto v
	}
	B = 0
w:
	if A == 4096 {
		goto x
	}
	p = B
y:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(i)+64)))
	q = Fn9149(m, p, 0, af&1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if q == 0 {
		goto z
	}
	Fn9155(m, i+8, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = i
	r = q
	goto f
s:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[52]))
	aa = Fn10001(m, Z, 0, 9283506, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
t:
	z = 20
	goto u
v:
	B = 8509758
	goto w
x:
	p = 8790795
	goto y
z:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	ak = Fn10001(m, aj, 0, 9234169, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
d:
	F = 0
	ay = Fn9248(m, t, F, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = as
	h = t
	k = l
	goto e
j:
	C = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if C != 0 {
		t = C
		goto d
	}
	goto k
l:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+180))
	if aE != h {
		goto A
	}
B:
	aH = *(*int32)(unsafe.Add(a, _consts[51]))
	H = 0
	aI = Fn10001(m, aH, H, 8989462, H)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aK&64 != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	I = aL - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
A:
	aF = Fn9230(m, h, 3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto B
m:
	aN = Fn9156(m, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn9157(m, k)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto n
o:
	aS = Fn9230(m, h, 3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto p
q:
	J = 6
	goto r
}
func Fn4838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, v, b, c, h, w, x, e, y, z, A, B, j, C, D, E int32
	var F, G, H, I, J, K, L, k, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, l, ab, ac, ad, n, ae, o, p, af, q int32
	var r, ag, ah, ai, aj, ak, al, am, an, ao, s, ap, aq, ar, as, f int32
	var t, at, au, av, u, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, i, aJ, aK, d int32
	var aL int64
	_, _, _, _, _, _, _, _, _ = C, F, N, U, ab, ap, au, aB, aJ
	g = 0
	v = m.G0
	b = v - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l3 <= g {
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	if w&128 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn4872(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	F = Fn9248(m, e, E, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9235(m, e, b+96, 30)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 30 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+102)))
	if P&8 != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	if r != ag {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+110))
	if ah != ai {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+118))
	if aj != ak {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(b)+114))
	if al == am {
		goto j
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + s
	ap = Fn11843(m, l2, 0, 9226768, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 128
	return d
c:
	if l3 == 1 {
		d = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = Fn9248(m, h, at, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = -1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = Fn7359(m, b+96, h, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = Fn9248(m, h, aA, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if ay != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD^l1 != -1 {
		goto e
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	aF = aE | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+106)) = uint16(aF)
	d = 0
	goto b
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + j
	*(*int32)(unsafe.Add(a, uint32(b))) = A + j
	C = Fn11843(m, l2, 0, 9279881, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = -1
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L + k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K + k
	N = Fn11843(m, l2, 0, 9257878, b - -64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = -1
	goto b
h:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+60))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	U = Fn9248(m, e, Q+(R+(S+T))+30, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9235(m, e, b+80, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 16 {
		goto k
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if ad == 75 {
		goto l
	}
	n = 0
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ae == 80 {
		goto n
	}
	o = 0
o:
	p = b + 80 + o
	aL = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+110)) = aL
	af = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+118)) = af
	goto i
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa + l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + l
	ab = Fn11843(m, l2, 0, 9257773, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = -1
	goto b
l:
	n = 4
	goto m
n:
	o = n
	goto o
j:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	f = ar + (r + as) + 30
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto c
	}
	if f == t {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH + i
	aJ = Fn11843(m, l2, 0, 9258064, b+i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = u
	goto b
}
func Fn4896(m *base.Module, l0 int32, l1 int32) int32 {
	var e, f, a, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, b, F, G, H, I int32
	var J, K, L, M, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, c, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, d, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, i, k, n, p, r, t, v, x, z, B, D, F, H, J
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, N, P, R, T, V, X, Z, ab, ad, af, ah, aj, al, an, ap
	_, _, _, _, _, _, _, _, _, _, _ = ar, at, av, ax, az, aB, aD, aF, aH, aJ, aL
	e = Fn9949(m, 9085371, 10, 0, 1, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	a = 1
	g = Fn9949(m, 9085193, 10, a, a, l1)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn9949(m, 9085214, 10, 2, 1, l1)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9949(m, 9085241, 10, 4, 1, l1)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9949(m, 9097932, 13, 32768, 1, l1)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn9949(m, 9057453, 13, 8192, 1, l1)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9949(m, 9085796, 13, 24576, 1, l1)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9949(m, 9067502, 13, 4096, 1, l1)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9949(m, 9086140, 14, 49152, 1, l1)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9949(m, 9051513, 15, 9, 1, l1)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9949(m, 9106908, 17, 4, 1, l1)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9949(m, 9017212, 16, 0, 1, l1)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9949(m, 9132140, 17, 2, 1, l1)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = 1
	F = Fn9949(m, 9101134, 18, b, b, l1)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9949(m, 9044243, 18, 10, 1, l1)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9949(m, 9086168, 20, 8, 1, l1)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9949(m, 9103330, 21, 12, 1, l1)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	N = Fn9949(m, 9116551, 17, 13, 1, l1)
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9949(m, 9112086, 19, 7, 1, l1)
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9949(m, 9126176, 18, 6, 1, l1)
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9949(m, 9038565, 16, 5, 1, l1)
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9949(m, 9066695, 19, 14, 1, l1)
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9949(m, 9109402, 19, 15, 1, l1)
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9949(m, 9097230, 23, 11, 1, l1)
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn9949(m, 9086472, 18, 3, 1, l1)
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9949(m, 9007258, 21, -1, 1, l1)
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn9949(m, 9014398, 16, 0, 1, l1)
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = 1
	ah = Fn9949(m, 9014433, 18, c, c, l1)
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn9949(m, 9086110, 16, 2, 1, l1)
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9949(m, 9101192, 17, 30, 1, l1)
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9949(m, 9099221, 25, 83, 1, l1)
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9949(m, 9072632, 25, 84, 1, l1)
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9949(m, 9014341, 17, 0, 1, l1)
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = 1
	at = Fn9949(m, 9068826, 18, d, d, l1)
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn9949(m, 9018205, 18, 2, 1, l1)
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9949(m, 9014415, 17, 3, 1, l1)
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn9949(m, 9014380, 17, 4, 1, l1)
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9949(m, 9098790, 17, 5, 1, l1)
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9949(m, 9122017, 25, 6, 1, l1)
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn9949(m, 9126382, 17, 7, 1, l1)
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn9949(m, 9073108, 23, 18, 1, l1)
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn9949(m, 9014359, 20, 19, 1, l1)
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9949(m, 9014295, 17, 4, 1, l1)
	aM = m.ExcPending
	if aM == 0 {
		return 0
	}
a:
	return 0
}
func Fn5016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, ag, b, j, ah, ai, aj, C, D, ak, al, am, an, E, ao, q int32
	var r, k, ap, F, G, s, d, t, e, u, aq, ar, v, H, I, J int32
	var l, n, as, at, au, K, L, w, f, x, g, y, av, aw, z, N int32
	var O, P, o, p, ax, ay, az, A, aA, aB, aC, c, Q, aD, aE, aF int32
	var aG, aH, aI, R, S, aJ, aK, aL, T, aM, U, aN, V, aO, aP, aQ int32
	var aR, W, X, aS, aT, B, aU, aV, Y, Z, aW, aX, aY, aZ, aa, a0 int32
	var h int32
	var ab int64
	var ac, ad, a1, a2, ae, af float64
	_, _ = aD, aX
	i = 0
	ag = m.G0
	b = ag - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	j = -1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aj = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	C = 16
	*(*int32)(unsafe.Add(a, uint32(b+C))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 68
	if ai == 8 {
		goto h
	}
	D = i
i:
	ak = Fn9561(m, ah, D, 9289507, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		h = j
		goto b
	}
	if l1 == 0 {
		goto j
	}
k:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if base.F64_gt(ac, float64(2.147483647e+09)) != 0 {
		goto l
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_gt(ad, float64(2.147483647e+09)) != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E < 0 {
		goto n
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == q {
		A = q
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ap == 47 {
		goto c
	}
	if uint32(r) < 7 {
		A = q
		goto f
	}
	F = 9213894
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != 0 {
		goto o
	}
	J = F
p:
	l = J
	n = 0
d:
	as = Fn27806(m, n)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	au = Fn27806(m, at)
	a = m.M
	if as-au == 0 {
		goto c
	}
	K = 9214072
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L != 0 {
		goto q
	}
	P = K
r:
	o = P
	p = 0
e:
	ax = Fn27806(m, p)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	az = Fn27806(m, ay)
	a = m.M
	A = base.B2i32(ax-az == 0)
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA != -1 {
		goto c
	}
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 6379
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	c = aC - 8
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 0 {
		goto s
	}
	R = r
	S = E
	ae = ac
	af = ad
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = Fn5544(m, aJ, R, aK, ae, af, l1, aL, S)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		B = T
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	V = Fn11250(m, aN, 8701267, 6)
	a = m.M
	if V != 0 {
		goto u
	}
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	W = Fn11250(m, aR, 8733714, 4)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if W == 0 {
		B = X
		goto g
	}
	Fn5438(m, X, W)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aT
g:
	aU = Fn5448(m, B)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+148))
	if Z != 0 {
		goto x
	}
	aa = Y
y:
	Fn5550(m, aa)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	h = -1
b:
	m.G0 = b + 96
	return h
h:
	D = l0 + C
	goto i
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto k
l:
	Fn11873(m, 8437414, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = j
	goto b
m:
	Fn11873(m, 8437611, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = j
	goto b
n:
	Fn11873(m, 8715170, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = j
	goto b
o:
	s = k + 1
	d = F
	t = 6
	e = G
z:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u == 0 {
		l = d
		n = e
		goto d
	}
	if t == 0 {
		l = d
		n = e
		goto d
	}
	if e != u {
		goto A
	}
B:
	v = 1
	H = d + v
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if I != 0 {
		s = s + v
		d = H
		t = t - v
		e = I
		goto z
	}
	J = H
	goto p
A:
	aq = Fn27806(m, e)
	a = m.M
	ar = Fn27806(m, u)
	a = m.M
	if aq != ar {
		l = d
		n = e
		goto d
	}
	goto B
q:
	w = k + 1
	f = K
	x = 6
	g = L
C:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y == 0 {
		o = f
		p = g
		goto e
	}
	if x == 0 {
		o = f
		p = g
		goto e
	}
	if g != y {
		goto D
	}
E:
	z = 1
	N = f + z
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != 0 {
		w = w + z
		f = N
		x = x - z
		g = O
		goto C
	}
	P = N
	goto r
D:
	av = Fn27806(m, g)
	a = m.M
	aw = Fn27806(m, y)
	a = m.M
	if av != aw {
		o = f
		p = g
		goto e
	}
	goto E
s:
	aD = Fn5447(m, Q, 0, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn5550(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = aI
	S = aH
	ae = a2
	af = a1
	goto t
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn5543(m, aO, V)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto v
w:
	h = 0
	goto b
x:
	aW = *(*int32)(unsafe.Add(a, _consts[54]))
	aX = Fn9980(m, aW, Z+16, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aZ
	goto y
}
func Fn6325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, V, w, W, X, Y, Z, aa, ab, ac, ad, x, n int32
	var e, f, ae, y, af, ag, ah, g, ai, z, d, aj, A, B, C, o int32
	var p, D, ak, E, al, F, q, G, r, am, j, s, H, I, t, J int32
	var u, h, i, v, an, ao, K, L, N, k, l, ap, aq, ar, O, as int32
	var at, P, au, Q, av, aw, ax, ay, az, aA, aB, aC, c, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, R, aL, aM int32
	var aN, aO int64
	_, _, _, _ = X, ab, aB, aH
	S = m.G0
	b = S - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 60
	U = Fn9560(m, T, 9289584, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[55]))
	if W == 2 {
		goto k
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aa != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8828723
	ab = Fn9111(m, b - -64, 256, 8462089, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn6315(m, b - -64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 320
	return
a:
	return
d:
	x = *(*int32)(unsafe.Add(a, _consts[57]))
	if x == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	if n == 0 {
		goto e
	}
	e = Fn27955(m, n)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	y = f + 16
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(y+e))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = ag
o:
	if g == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[58]))
	z = *(*int32)(unsafe.Add(a, uint32(ai)+140))
	d = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == aj {
		goto p
	}
	j = g
q:
	s = -128
r:
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	if H != 0 {
		goto s
	}
t:
	O = s + 4
	if O != 0 {
		s = O
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn8924(m, 0, 2, 8881461, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if at == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = au - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8828723
	X = Fn9111(m, b - -64, 256, 8776032, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn6317(m, 2, b - -64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ah = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	g = w
	goto o
m:
	base.MemoryCopy(m, y, n, e)
	goto n
u:
	Fn9533(m, 1, 9281939, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
p:
	A = 16
	B = g + A
	C = z + A
	if B == C {
		goto v
	}
	if d == 0 {
		goto g
	}
	o = B
	p = C
	D = d
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[17]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[17]))))
	if E == F {
		goto x
	}
	r = E - F
h:
	if r == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = am
	goto q
v:
	r = 0
	goto h
g:
	r = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto h
x:
	q = 1
	G = D - q
	if G != 0 {
		o = o + q
		p = p + q
		D = G
		goto w
	}
	goto g
y:
	ax = *(*int32)(unsafe.Add(a, _consts[60]))
	if ax == 0 {
		goto z
	}
i:
	az = *(*int32)(unsafe.Add(a, _consts[57]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	c = Fn9461(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aE)
	aN = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aO
	aF = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aH = Fn11407(m, c, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aK - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	t = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if J == t {
		k = I
		l = t
		goto c
	}
	u = j + 17
	h = I
	i = J
B:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if v == 0 {
		goto C
	}
	if i == v {
		goto j
	}
	an = Fn27806(m, i)
	a = m.M
	ao = Fn27806(m, v)
	a = m.M
	if an == ao {
		goto j
	}
	k = h
	l = i
c:
	ap = Fn27806(m, l)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ar = Fn27806(m, aq)
	a = m.M
	if ap-ar == 0 {
		goto y
	}
	goto t
D:
	k = L
	l = t
	goto c
C:
	k = h
	l = i
	goto c
j:
	K = 1
	L = h + K
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N != 0 {
		u = u + K
		h = L
		i = N
		goto B
	}
	goto D
z:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if ay&1 == 0 {
		goto A
	}
	goto i
	goto i
}
func Fn6602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bO, c, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, f, b0, ax int32
	var ay, b1, b2, b, Z, aa, b3, d, b4, ab, y, az, ac, aA, aB, z int32
	var b5, aC, aD, b6, b7, b8, b9, ca, q, g, cb, A, cc, cd, ce, aE int32
	var cf, r, h, cg, B, ch, ci, cj, aF, aG, ck, aH, cl, cm, cn, ad int32
	var aI, co, aJ, ae, C, cp, aK, af, D, aL, aM, cq, ag, aN, aO, aP int32
	var E, cr, aQ, aR, ah, aS, cs, aT, ai, F, ct, aU, aj, G, aV, aW int32
	var cu, ak, aX, aY, aZ, H, cv, a0, a1, al, a2, cw, a3, am, I, cx int32
	var a4, an, J, a5, a6, cy, ao, a7, a8, a9, K, cz, ba, bb, ap, bc int32
	var cA, bd, aq, L, cB, be, ar, N, bf, bg, cC, as, bh, bi, bj, O int32
	var cD, bk, bl, at, bm, cE, bn, au, P, cF, bo, av, Q, bp, bq, cG int32
	var aw, br, bs, bt, R, cH, bu, bv, i, cI, e, cJ, bw, bx, by, bz int32
	var bA, cK, S, bB, cL, cM, bC, cN, cO, bD, bE, cP, cQ, cR, s, j int32
	var cS, T, cT, cU, cV, bF, cW, t, k, cX, U, cY, cZ, c0, bG, bH int32
	var bI, c1, u, l, c2, V, c3, c4, c5, bJ, bK, c6, v, n, c7, W int32
	var c8, c9, da, bL, db, w, o, dc, X, dd, de, df, bM, dg, x, p int32
	var dh, Y, di, dj, dk, bN, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	_, _, _, _ = b6, b7, b8, dn
	bO = m.G0
	c = bO - 32
	m.G0 = c
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	bQ = Fn9560(m, bP, 8514385, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == -1 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bU != 1120 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bX != 32 {
		goto e
	}
	f = Fn9463(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	ax = f + 16
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b2 = m.G0
	b = b2 - 4000
	m.G0 = b
	Z = 0
	aa = base.I32_wrap_i64(int64(32))
	b3 = m.G0
	d = b3 - 240
	m.G0 = d
	Fn2143(m, d)
	a = m.M
	b4 = 7936
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(b4)
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = Z
	if aa != 0 {
		goto f
	}
g:
	b6 = Fn27470(m, d, b+3744, 96)
	a = m.M
	m.G0 = d + 240
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	b7 = Fn27377(m, b+2496, b+96, b+3680)
	a = m.M
	b8 = Fn27443(m, b - -64, b+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = m.G0
	q = ca - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b + 3744
	g = 0
h:
	cb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(cb+g))) = uint8(A)
	cc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cc+g+1))) = uint8(A)
	cd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cd+g+2))) = uint8(A)
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(ce+g+3))) = uint8(A)
	aE = g + 4
	if 96 != aE {
		g = aE
		goto h
	}
	cf = m.G0
	r = cf - 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + 3680
	h = 0
i:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(cg+h))) = uint8(B)
	ch = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(ch+h+1))) = uint8(B)
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(ci+h+2))) = uint8(B)
	cj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cj+h+3))) = uint8(B)
	aF = h + 4
	if 64 != aF {
		h = aF
		goto i
	}
	aG = -1
	ck = Fn27385(m, b+3680, ay, b+96)
	a = m.M
	if ck == 0 {
		goto j
	}
	bK = aG
k:
	c6 = m.G0
	v = c6 - 16
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b + 96
	n = 0
l:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c7+n))) = uint8(W)
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(c8+n+1))) = uint8(W)
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(c9+n+2))) = uint8(W)
	da = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(da+n+3))) = uint8(W)
	bL = n + 4
	if 2400 != bL {
		n = bL
		goto l
	}
	db = m.G0
	w = db - 16
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b + 32
	o = 0
m:
	dc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(dc+o))) = uint8(X)
	dd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(dd+o+1))) = uint8(X)
	de = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(de+o+2))) = uint8(X)
	df = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(df+o+3))) = uint8(X)
	bM = o + 4
	if 32 != bM {
		o = bM
		goto m
	}
	m.G0 = b + 4000
	if bK != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(dp)
b:
	m.G0 = c + 32
	return
a:
	return
c:
	bS = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn6476(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
d:
	bV = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn9536(m, bV, 1, 8747879, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
e:
	bY = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn9536(m, bY, 2, 8747497, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
f:
	ab = Z
	y = Z
o:
	if ab == 136 {
		goto p
	}
	ac = ab
q:
	aA = 136 - ac
	aB = aa - y
	if uint32(aA) < uint32(aB) {
		goto r
	}
	z = aB
s:
	Fn27369(m, d, b1+y, ac, z)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	aC = b5 + z
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = aC
	aD = z + y
	if uint32(aD) < uint32(aa) {
		ab = aC
		y = aD
		goto o
	}
	goto g
p:
	Fn27368(m, d)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = az
	ac = az
	goto q
r:
	z = aA
	goto s
j:
	aH = ay + 1088
	cl = Fn27442(m, b, b+32, aH)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto t
	}
	Fn2143(m, b+3744)
	a = m.M
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(b+3980))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(b+3976))) = 32
	*(*int64)(unsafe.Add(a, uint32(b+3968))) = 584115552256
	ad = b + 3744
	aI = b + 3980
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if co != 0 {
		goto u
	}
v:
	ae = base.I32_wrap_i64(int64(32))
	if ae != 0 {
		goto w
	}
x:
	ah = b + 3744
	aS = b + 3980
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cs != 0 {
		goto y
	}
z:
	ai = base.I32_wrap_i64(int64(32))
	if ai != 0 {
		goto A
	}
B:
	al = b + 3744
	a2 = b + 3980
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cw != 0 {
		goto C
	}
D:
	am = base.I32_wrap_i64(int64(32))
	if am != 0 {
		goto E
	}
F:
	ap = b + 3744
	bc = b + 3980
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cA != 0 {
		goto G
	}
H:
	aq = base.I32_wrap_i64(int64(32))
	if aq != 0 {
		goto I
	}
J:
	at = b + 3744
	bm = b + 3980
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cE != 0 {
		goto K
	}
L:
	au = base.I32_wrap_i64(int64(6))
	if au != 0 {
		goto M
	}
N:
	i = b + 3744
	cI = m.G0
	e = cI - 16
	m.G0 = e
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+3980))))
	if cJ != 0 {
		goto O
	}
	bw = b + 3968
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = b + 3972
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bx == bz {
		goto P
	}
	S = bx
	bB = bz
Q:
	if bB-1 == S {
		goto R
	}
	cM = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cM)
	bC = 1
	Fn27369(m, i, e+15, S, bC)
	a = m.M
	cN = 128
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(b+3972)))
	bD = cO - bC
S:
	Fn27369(m, i, e+15, bD, 1)
	a = m.M
	Fn27368(m, i)
	a = m.M
T:
	bE = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b+3976)))
	Fn27370(m, i, ax, bE, cP)
	a = m.M
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b+3980))) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = bE
	m.G0 = e + 16
	cR = m.G0
	s = cR - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + 3744
	j = 0
U:
	cS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(cS+j))) = uint8(T)
	cT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cT+j+1))) = uint8(T)
	cU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cU+j+2))) = uint8(T)
	cV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cV+j+3))) = uint8(T)
	bF = j + 4
	if 256 != bF {
		j = bF
		goto U
	}
	cW = m.G0
	t = cW - 16
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 3680
	k = 0
V:
	cX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(cX+k))) = uint8(U)
	cY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cY+k+1))) = uint8(U)
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cZ+k+2))) = uint8(U)
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(c0+k+3))) = uint8(U)
	bG = k + 4
	if 32 != bG {
		k = bG
		goto V
	}
	bH = 0
	bI = b
W:
	c1 = m.G0
	u = c1 - 16
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bI
	l = 0
X:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c2+l))) = uint8(V)
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(c3+l+1))) = uint8(V)
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(c4+l+2))) = uint8(V)
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(c5+l+3))) = uint8(V)
	bJ = l + 4
	if 32 != bJ {
		l = bJ
		goto X
	}
	bK = bH
	goto k
t:
	bH = aG
	bI = b + 3680
	goto W
u:
	Fn27368(m, ad)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = aJ
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	goto v
w:
	C = b + 3968
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	aK = b + 3972
	af = cp
	D = 0
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == af {
		goto Z
	}
	ag = af
	aN = aL
aa:
	aO = aN - ag
	aP = ae - D
	if uint32(aO) < uint32(aP) {
		goto ab
	}
	E = aP
ac:
	Fn27369(m, ad, b+3680+D, ag, E)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = cr + E
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	aR = E + D
	if uint32(aR) < uint32(ae) {
		af = aQ
		D = aR
		goto Y
	}
	goto x
Z:
	Fn27368(m, ad)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	cq = *(*int32)(unsafe.Add(a, uint32(aK)))
	ag = aM
	aN = cq
	goto aa
ab:
	E = aO
	goto ac
y:
	Fn27368(m, ah)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = aT
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	goto z
A:
	F = b + 3968
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	aU = b + 3972
	aj = ct
	G = 0
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == aj {
		goto ae
	}
	ak = aj
	aX = aV
af:
	aY = aX - ak
	aZ = ai - G
	if uint32(aY) < uint32(aZ) {
		goto ag
	}
	H = aZ
ah:
	Fn27369(m, ah, b+G, ak, H)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	a0 = cv + H
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	a1 = H + G
	if uint32(a1) < uint32(ai) {
		aj = a0
		G = a1
		goto ad
	}
	goto B
ae:
	Fn27368(m, ah)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	ak = aW
	aX = cu
	goto af
ag:
	H = aY
	goto ah
C:
	Fn27368(m, al)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = a3
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	goto D
E:
	I = b + 3968
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	a4 = b + 3972
	an = cx
	J = 0
ai:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == an {
		goto aj
	}
	ao = an
	a7 = a5
ak:
	a8 = a7 - ao
	a9 = am - J
	if uint32(a8) < uint32(a9) {
		goto al
	}
	K = a9
am:
	Fn27369(m, al, aH+J, ao, K)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	ba = cz + K
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	bb = K + J
	if uint32(bb) < uint32(am) {
		an = ba
		J = bb
		goto ai
	}
	goto F
aj:
	Fn27368(m, al)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	cy = *(*int32)(unsafe.Add(a, uint32(a4)))
	ao = a6
	a7 = cy
	goto ak
al:
	K = a8
	goto am
G:
	Fn27368(m, ap)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = bd
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bd)
	goto H
I:
	L = b + 3968
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	be = b + 3972
	ar = cB
	N = 0
an:
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf == ar {
		goto ao
	}
	as = ar
	bh = bf
ap:
	bi = bh - as
	bj = aq - N
	if uint32(bi) < uint32(bj) {
		goto aq
	}
	O = bj
ar:
	Fn27369(m, ap, b - -64 + N, as, O)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	bk = cD + O
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	bl = O + N
	if uint32(bl) < uint32(aq) {
		ar = bk
		N = bl
		goto an
	}
	goto J
ao:
	Fn27368(m, ap)
	a = m.M
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	as = bg
	bh = cC
	goto ap
aq:
	O = bi
	goto ar
K:
	Fn27368(m, at)
	a = m.M
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b+3968))) = bn
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bn)
	goto L
M:
	P = b + 3968
	cF = *(*int32)(unsafe.Add(a, uint32(P)))
	bo = b + 3972
	av = cF
	Q = 0
as:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == av {
		goto at
	}
	aw = av
	br = bp
au:
	bs = br - aw
	bt = au - Q
	if uint32(bs) < uint32(bt) {
		goto av
	}
	R = bt
aw:
	Fn27369(m, at, 24422832+Q, aw, R)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	bu = cH + R
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	bv = R + Q
	if uint32(bv) < uint32(au) {
		av = bu
		Q = bv
		goto as
	}
	goto N
at:
	Fn27368(m, at)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	cG = *(*int32)(unsafe.Add(a, uint32(bo)))
	aw = bq
	br = cG
	goto au
av:
	R = bs
	goto aw
O:
	Fn27368(m, i)
	a = m.M
	goto T
P:
	Fn27368(m, i)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = bA
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	S = bA
	bB = cK
	goto Q
R:
	cL = 134
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(cL)
	bD = S
	goto S
n:
	dg = m.G0
	x = dg - 16
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ax
	p = 0
ax:
	dh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(dh+p))) = uint8(Y)
	di = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*uint8)(unsafe.Add(a, uint32(di+p+1))) = uint8(Y)
	dj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*uint8)(unsafe.Add(a, uint32(dj+p+2))) = uint8(Y)
	dk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*uint8)(unsafe.Add(a, uint32(dk+p+3))) = uint8(Y)
	bN = p + 4
	if 32 != bN {
		p = bN
		goto ax
	}
	Fn9438(m, f)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, _consts[66]))
	dn = Fn9980(m, dm, 8590594, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, aQ, b, aR, A, aS, K, l, B, aT, L, aU, aV, N, n, O int32
	var aW, h, i, P, aX, C, Q, R, aY, S, aZ, T, U, V, o, W int32
	var p, X, Y, Z, aa, ab, ac, c, d, ad, ae, af, ag, ah, ai, aj int32
	var ak, a0, a1, al, am, j, a2, an, a3, D, E, ao, ap, aq, q, ar int32
	var r, as, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, at, au, av, aw int32
	var e, ax, k, ay, be, s, bf, az, aA, bg, t, aB, bh, aC, aD, bi int32
	var u, bj, aE, aF, bk, v, bl, aG, aH, bm, f, aI, bn, bo, F, G int32
	var bp, aJ, H, aK, w, x, bq, aL, br, bs, aM, I, aN, J, y, bt int32
	var z, bu, aO int32
	var g, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	_ = bn
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9485(m, (aP-int32(uint32(aQ^-1)>>30)&1)<<4+104)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	A = b + 56
	Fn11593(m, A, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = K
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == K {
		goto c
	}
	B = b + 88
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aT&2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if L == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, _consts[67]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+L)))
	N = aV
k:
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	O = n + l<<4
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aW != 1 {
		goto l
	}
	V = l & 3
	if V != 0 {
		goto m
	}
	ab = B
	ac = n
n:
	if uint32((l-1)&268435455) < 3 {
		goto c
	}
	c = ab
	d = ac
o:
	bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = by
	ad = 24
	bz = *(*int64)(unsafe.Add(a, uint32(d+ad)))
	*(*int64)(unsafe.Add(a, uint32(c+ad))) = bz
	ae = 16
	bA = *(*int64)(unsafe.Add(a, uint32(d+ae)))
	*(*int64)(unsafe.Add(a, uint32(c+ae))) = bA
	af = 40
	bB = *(*int64)(unsafe.Add(a, uint32(d+af)))
	*(*int64)(unsafe.Add(a, uint32(c+af))) = bB
	ag = 32
	bC = *(*int64)(unsafe.Add(a, uint32(d+ag)))
	*(*int64)(unsafe.Add(a, uint32(c+ag))) = bC
	ah = 48
	bD = *(*int64)(unsafe.Add(a, uint32(d+ah)))
	*(*int64)(unsafe.Add(a, uint32(c+ah))) = bD
	ai = 56
	bE = *(*int64)(unsafe.Add(a, uint32(d+ai)))
	*(*int64)(unsafe.Add(a, uint32(c+ai))) = bE
	aj = -64
	ak = d - aj
	if ak != O {
		c = c - aj
		d = ak
		goto o
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	if l1 != 0 {
		goto p
	}
	bc = Fn11253(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
b:
	at = *(*int32)(unsafe.Add(a, _consts[68]))
	if l0 == at {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[69]))
	if l0 == au {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[70]))
	if l0 == av {
		goto d
	}
	aw = l0
q:
	e = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if e == 0 {
		goto e
	}
	if e == at {
		goto e
	}
	if e == au {
		goto e
	}
	if e != av {
		aw = e
		goto q
	}
e:
	ax = 0
	k = l0 + 44
	ay = Fn11250(m, k, 8485507, 9)
	a = m.M
	if ay != 0 {
		goto r
	}
	s = ax
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bf != e {
		goto t
	}
	az = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = Fn11250(m, k, 8479771, 9)
	a = m.M
	if aA != 0 {
		goto v
	}
	t = ax
w:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	aB = 0
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bh != e {
		goto x
	}
	aC = aB
y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = Fn11250(m, k, 8499607, 12)
	a = m.M
	if aD != 0 {
		goto z
	}
	u = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bj != e {
		goto B
	}
	aE = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = Fn11250(m, k, 8480008, 11)
	a = m.M
	if aF != 0 {
		goto D
	}
	v = aB
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bl != e {
		goto F
	}
	aG = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	aH = 0
	bm = *(*int32)(unsafe.Add(a, _consts[58]))
	f = *(*int32)(unsafe.Add(a, uint32(bm)+304))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aI == aH {
		goto H
	}
	F = aI
I:
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(G+(bp|F)<<2)))
	if aJ == -1 {
		goto J
	}
	H = aJ + G
	aK = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if aK == f {
		J = H
		goto i
	}
	w = H
	x = aK
K:
	bq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bq != F {
		goto f
	}
	if x == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aL != br {
		goto f
	}
	bs = Fn27942(m, x+16, f+16, aL)
	a = m.M
	if bs == 0 {
		J = w
		goto i
	}
f:
	aM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aM == -1 {
		goto L
	}
	I = aM + G
	aN = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aN != f {
		w = I
		x = aN
		goto K
	}
	J = I
i:
	y = J
j:
	if y != 0 {
		goto M
	}
	z = aH
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	bu = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bu != e {
		goto O
	}
	aO = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	return A
a:
	return 0
h:
	N = l0 + 32
	goto k
l:
	h = B
	i = n
Q:
	P = 4
	aX = *(*int32)(unsafe.Add(a, uint32(i+P)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = 8
	R = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	*(*int32)(unsafe.Add(a, uint32(h+Q))) = R
	*(*int32)(unsafe.Add(a, uint32(h+P))) = aX
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if R&65280 != 0 {
		goto R
	}
S:
	S = 12
	aZ = *(*int32)(unsafe.Add(a, uint32(i+S)))
	*(*int32)(unsafe.Add(a, uint32(h+S))) = aZ
	T = 16
	U = i + T
	if U != O {
		h = h + T
		i = U
		goto Q
	}
	goto c
R:
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
	goto S
m:
	o = B
	W = V
	p = n
T:
	bv = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bw
	X = 16
	Y = o + X
	Z = p + X
	aa = W - 1
	if aa != 0 {
		o = Y
		W = aa
		p = Z
		goto T
	}
	ab = Y
	ac = Z
	goto n
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	al = *(*int32)(unsafe.Add(a, uint32(l1-32)))
	am = al & 16842751
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = am | 33554432
		bb = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = bb + 1
		goto b
	}
	if al&16777216 != 0 {
		goto U
	}
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	if j != l0 {
		goto V
	}
W:
	a4 = Fn6635(m, l1-56)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a7 = Fn11278(m, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba | 33554432
	goto b
V:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if a2&1 != 0 {
		goto Y
	}
	aq = l0
Z:
	q = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(q == j)
	if q == j {
		r = ar
		goto g
	}
	if q != 0 {
		aq = q
		goto Z
	}
	r = ar
g:
	as = r
aa:
	if as == 0 {
		goto X
	}
	goto W
Y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if an == 0 {
		goto ab
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	D = a3
	E = an - 1
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = base.B2i32(ao == j)
	if ao == j {
		r = ap
		goto g
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto ac
	}
	r = ap
	goto g
ab:
	as = 0
	goto aa
r:
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	s = be
	goto s
t:
	az = s
	goto u
v:
	bg = *(*int32)(unsafe.Add(a, uint32(aA)))
	t = bg
	goto w
x:
	aC = t
	goto y
z:
	bi = *(*int32)(unsafe.Add(a, uint32(aD)))
	u = bi
	goto A
B:
	aE = u
	goto C
D:
	bk = *(*int32)(unsafe.Add(a, uint32(aF)))
	v = bk
	goto E
F:
	aG = v
	goto G
H:
	bn = Fn11765(m, f)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = bo
	goto I
J:
	y = 0
	goto j
L:
	y = 0
	goto j
M:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bt
	goto N
O:
	aO = z
	goto P
}
func Fn6725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, H, I, J, e, q, K, r, L, j, N, O, P, s, Q int32
	var R, S, t, u, T, k, U, v, V, l, W, b, n, w, X, Y int32
	var Z, aa, f, x, ab, y, ac, z, ad, A, d, ae, g, af, B, ag int32
	var ah, ai, o, aj, C, h, i, ak, D, al, am, an, ao, ap, aq, E int32
	var ar, F, p int32
	_, _ = O, Z
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn7459(m, H, 13, c+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if J == 3 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if s != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[72]))
	if t != 0 {
		k = t
		goto d
	}
	u = Fn9266(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = u
	k = u
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 16
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = Fn9264(m, U+v, V+v, l1|8, 0, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto j
	}
	w = 0
k:
	if w == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+84))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = ad | 128
	if uint32(n) < 2 {
		goto e
	}
	A = b + 16
	d = n - 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A+d))))
	if ae != 47 {
		goto e
	}
	g = Fn9485(m, d&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if d != 0 {
		goto m
	}
n:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(d+B))) = uint8(ag)
	o = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+96))
	h = Fn27955(m, C)
	a = m.M
	i = Fn9485(m, h&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	D = i + 16
	if h != 0 {
		goto o
	}
p:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(h+D))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 265
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 92
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(ao)
	ap = 8748
	*(*uint16)(unsafe.Add(a, uint32(l0)+108)) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	E = Fn11250(m, aq+44, 8818046, 14)
	a = m.M
	if E != 0 {
		goto q
	}
	F = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = F
	p = 0
g:
	m.G0 = c + 32
	return p
a:
	return 0
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	r = K - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto b
	}
	if q&128 != 0 {
		goto s
	}
	Fn9438(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	O = Fn10001(m, N, j, 8550304, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = -1
	goto g
s:
	Fn27978(m, e)
	a = m.M
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, _consts[74]))
	R = Fn11503(m, s, 8435288, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = R
	goto d
j:
	w = n
	goto k
l:
	X = *(*int32)(unsafe.Add(a, _consts[65]))
	if X == 0 {
		goto t
	}
u:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if x&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto v
	}
	Fn9438(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = z
	p = -1
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Y = *(*int32)(unsafe.Add(a, _consts[51]))
	Z = Fn10001(m, Y, 0, 9268372, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto u
v:
	Fn27978(m, f)
	a = m.M
	goto c
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ah&64 != 0 {
		o = b
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 1
	o = b
	goto f
m:
	base.MemoryCopy(m, B, A, d)
	goto n
o:
	base.MemoryCopy(m, D, C, h)
	goto p
q:
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ar
	goto r
}
func Fn8536(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, ac, f, x, y, ad, j, ae, z, A, af, B, ag, k, C, D int32
	var ah, E, F, l, n, G, H, ai, I, J, aj, o, p, q, r, ak int32
	var al, c, e, K, g, am, an, ao, ap, aq, L, d, ar, as, at, au int32
	var N, av, aw, h, O, P, Q, ax, R, i, ay, az, aA, S, T, aB int32
	var U, V, aC, aD, aE, W, b, aF, X, Y, aG, v, Z, aa, aH, aI int32
	var w, aJ, aK int32
	var aL, s, t, ab int64
	u = 0
	ac = m.G0
	f = ac - 160
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto k
	}
	j = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		k = B
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, 12))
	E = 0
	F = ag
m:
	l = 0
	if x == 1 {
		goto n
	}
	n = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 6 {
		goto o
	}
	H = 0
	switch G - 1 {
	case 0:
		c = l
		e = H
		goto d
	default:
	case 6:
		goto p
	}
	I = 2
	J = Fn9542(m, n, I)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if J != 0 {
		c = l
		e = J
		goto d
	}
	o = 9
	p = 27
	q = n
	r = I
f:
	Fn9525(m, o, r, 0, p, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
c:
	m.G0 = f + 160
	return
d:
	if F == 0 {
		goto q
	}
	K = 16
	g = E + K
	am = Fn9261(m, g, 2, f+K, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if 0 <= am {
		goto h
	}
	ao = Fn9260(m, g, 511, 1, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
o:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	c = l
	e = al
	goto d
k:
	y = 1
	Fn9524(m, y, 2)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		o = y
		p = u
		q = u
		r = u
		goto f
	}
b:
	return
g:
	C = 16
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = Fn27955(m, k+C)
	a = m.M
	if D == ah {
		E = k
		F = D
		goto m
	}
	o = 9
	p = C
	q = j
	r = 1
	goto f
l:
	z = 1
	A = Fn9542(m, j, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if A != 0 {
		k = A
		goto g
	}
	o = 9
	p = 16
	q = j
	r = z
	goto f
n:
	c = l
	e = 0
	goto d
p:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	c = ai
	e = H
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(aq-32)))
	if L != 0 {
		goto r
	}
s:
	Fn11873(m, 8490889, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto c
t:
	if e != 0 {
		goto u
	}
	if c != 0 {
		goto v
	}
	if d == 0 {
		goto w
	}
	aL = *(*int64)(unsafe.Add(a, uint32(d)+48))
	s = aL
x:
	if s != -1 {
		goto y
	}
	Y = 0
	Fn8924(m, Y, 2, 8779124, Y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
r:
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	if d != 0 {
		goto t
	}
	goto s
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
u:
	as = Fn8537(m, d, g, e+16, -1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
v:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if au == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = aw
	O = N
A:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	switch P {
	case 0:
		goto i
	default:
		R = P
		i = h
	case 10:
		goto B
	}
C:
	if R&255 == 6 {
		goto D
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S == 10 {
		goto E
	}
	U = i
	V = S
F:
	switch V&255 - 2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8, 9, 13, 15:
		goto O
	case 10:
		goto P
	case 11:
		goto Q
	case 12:
		goto R
	case 14:
		goto S
	case 16:
		goto T
	case 17:
		goto U
	default:
		W = 8710061
	}
V:
	b = W
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	Fn9532(m, 2, 8680589, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	X = O - 1
	if X != 0 {
		h = h + (av<<1&8 ^ 24)
		O = X
		goto A
	}
	goto e
B:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = ax
	i = Q + 8
	goto C
D:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = Fn8537(m, d, g, ay+16, -1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
T:
	W = 8704188
	goto V
H:
	b = 8779819
	goto a
G:
	b = 8799752
	goto a
O:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	b = 8493834
	goto a
S:
	b = 8894789
	goto a
R:
	b = 8890053
	goto a
L:
	b = 8414624
	goto a
Q:
	b = 8837936
	goto a
P:
	b = 8838188
	goto a
N:
	b = 8868385
	goto a
K:
	b = 8757634
	goto a
J:
	b = 8493975
	goto a
I:
	b = 8459706
	goto a
M:
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b = aE + 16
	goto a
E:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = T + 8
	V = aB
	goto F
W:
	t = 0
X:
	v = 8
	Z = d + v
	aa = Fn27541(m, d, t, v, Z)
	a = m.M
	if aa == 0 {
		goto Y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	aI = Fn27671(m, aH, 0, v, Z)
	a = m.M
	w = aI
Z:
	if w == 0 {
		goto j
	}
	aJ = Fn8537(m, d, g, w, t)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ == 0 {
		goto j
	}
	ab = t + 1
	if ab != s {
		t = ab
		goto X
	}
	goto e
w:
	s = -1
	goto x
y:
	if s <= 0 {
		goto e
	}
	goto W
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	goto aa
Y:
	w = 0
	goto Z
}
func Fn8677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, b, c, G, H, I, J, K, L, d, k, f, l, N, g, n int32
	var O, o, p, q, P, Q, R, S, r, h, T, e, U, V, i, W int32
	var X, Y, Z, aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, u int32
	var v, w, x, y, z, ak, al, am, an, ao, ap, aq, ar, A, B, as int32
	var at, au, av, aw, ax, ay, az, j int32
	var C, D, E, aA, aB, aC int64
	_, _, _, _, _, _, _, _ = Q, U, X, ab, ae, ah, au, ay
	F = m.G0
	b = F - 896
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto d
	}
e:
	if l3 == -1 {
		goto f
	}
	d = l3
g:
	k = 255
	if uint32(k) <= uint32(d) {
		goto h
	}
	f = d
i:
	l = f << 1
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l+(b+384)))) = uint8(N)
	if d != 0 {
		goto j
	}
k:
	q = c & 4
	if q != 0 {
		goto l
	}
m:
	r = c & 1
	if r == 0 {
		goto b
	}
	h = b + 128
	T = m.G0
	e = T - 16
	m.G0 = e
	if h != 0 {
		goto n
	}
o:
	m.G0 = e + 16
	aA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aA
	i = Fn27786(m, b+112, 25709692)
	a = m.M
	if i != 0 {
		goto p
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(aa)
b:
	s = c & 16
	if s != 0 {
		goto q
	}
r:
	t = c & 8
	if t != 0 {
		goto s
	}
t:
	if c&32 != 0 {
		goto u
	}
	u = 9355702
v:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	if l4 != 0 {
		goto w
	}
	v = 9355702
x:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 384
	if t != 0 {
		goto y
	}
	w = 9355702
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if s != 0 {
		goto A
	}
	x = 9355702
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if r != 0 {
		goto C
	}
	y = 9355702
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if q != 0 {
		goto E
	}
	z = 9355702
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	ak = Fn11843(m, b+380, 0, 9308106, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+380))
	ao = Fn9240(m, am, an, ak)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+380))
	Fn9438(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	A = 0
	B = base.B2i32(ao == A)
	if c&128 == A {
		j = B
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, l0, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	j = B
c:
	m.G0 = b + 896
	return j
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		j = 1
		goto c
	}
	goto e
a:
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0+20)+4))
	d = L
	goto g
h:
	f = k
	goto i
j:
	g = b + l + 382
	n = f + 1
G:
	O = 8316
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(O)
	o = 1
	p = n - o
	if uint32(o) < uint32(p) {
		g = g - 2
		n = p
		goto G
	}
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = Fn9111(m, b+370, 9, 9295339, b+96)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+379)) = uint8(S)
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	U = Fn27713(m, 0, 1000, e+8)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(h))) = E
	V = base.I32_div_u_s(base.I32_wrap_i64(C-E*D), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(V)
	goto o
p:
	aB = *(*int64)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	aC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint32)(unsafe.Add(a, uint32(b)+92)) = uint32(aC)
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aB, int64(32))
	X = Fn9111(m, b+336, 29, 9293206, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+365)) = uint8(Z)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	ab = Fn9111(m, b+128, 199, 9295770, b - -64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(ad)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	ae = Fn9111(m, b+122, 5, 9295339, b+48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+127)) = uint8(ag)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	ah = Fn9111(m, b+112, 6, 9295345, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+118)) = uint8(aj)
	u = b + 112
	goto v
w:
	v = l4
	goto x
y:
	w = b + 122
	goto z
A:
	x = b + 128
	goto B
C:
	y = b + 336
	goto D
E:
	z = b + 370
	goto F
}
func Fn9744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, f, aa, ab, b, ac, x, ad, ae, af, d, ag, ah, ai, y, aj int32
	var z, ak, e, A, al, am, g, an, c, ao, j, k, l, B, r, C int32
	var s, D, E, ap, h, t, F, aq, ar, G, as, at, H, I, J, K int32
	var L, N, au, O, av, P, n, u, Q, o, i, R, S, v, T, aw int32
	var w, p, U, ax, ay, V, W, X, Y, q, az, aA, aB int32
	var aC int64
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if ac&1 == 0 {
		goto c
	}
	x = 0
	Fn11869(m, x, 8816020, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	return
d:
	Fn9523(m)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto a
	}
b:
	return
c:
	ae = *(*int32)(unsafe.Add(a, _consts[75]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+27)))
	if af&2 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto a
e:
	d = Fn10019(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	Fn11869(m, 0, 8403319, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&64 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	if y&128 != 0 {
		goto g
	}
	Fn9438(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
g:
	Fn27978(m, d)
	a = m.M
	goto a
f:
	A = Fn11256(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(am)+20))
	Fn11262(m, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = ao + j<<4
	if uint32(e) <= uint32(g) {
		goto h
	}
	if g != 0 {
		goto i
	}
	K = k
	L = j
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(N)+60))
	O = 4
	av = *(*int32)(unsafe.Add(a, uint32(N)+44))
	P = K
	n = g
	u = L
	Q = b + au<<(uint(O)%32) + av<<(uint(O)%32) + 48
k:
	if uint32(n) < uint32(e) {
		goto l
	}
	q = u
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA + (q - az)
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = e
	goto a
h:
	P = k
	n = 0
	u = j
	Q = b + 48
	goto k
i:
	l = 0
	B = g
n:
	r = k + l
	C = l + b
	s = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if s != 0 {
		goto o
	}
	H = 1
p:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = H
	I = l + 16
	J = B - 1
	if J != 0 {
		l = I
		B = J
		goto n
	}
	K = k + I
	L = g + j
	goto j
o:
	D = C + 48
	if s&255 != 10 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h = E + 8
	t = ap
r:
	if t&65280 != 0 {
		goto s
	}
	G = t
t:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	*(*int32)(unsafe.Add(a, uint32(r+4))) = as
	H = G
	goto p
q:
	h = D
	t = s
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = ar
	goto t
l:
	o = P
	i = Q
	R = e - n
u:
	S = 8
	v = *(*int32)(unsafe.Add(a, uint32(i+S)))
	if v != 0 {
		goto v
	}
	W = 1
w:
	*(*int32)(unsafe.Add(a, uint32(o+S))) = W
	X = 16
	Y = R - 1
	if Y != 0 {
		o = o + X
		i = i + X
		R = Y
		goto u
	}
	q = u + e - n
	goto m
v:
	if v&255 == 10 {
		goto x
	}
	w = v
	p = i
y:
	if w&65280 != 0 {
		goto z
	}
	V = w
A:
	aC = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aC
	W = V
	goto w
x:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(T)+16))
	w = aw
	p = T + 8
	goto y
z:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+8))
	V = ay
	goto A
}
func Fn9922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, ad, ae, af, ag, ah, ai, c, t, u, v, k, w, aj int32
	var ak, al, g, l, x, am, y, an, ao, ap, i, z, A, aq, B, ar int32
	var C, d, as, D, at, au, E, n, av, o, aw, F, G, ax, ay, az int32
	var aA, H, I, aB, aC, J, aD, aE, aF, aG, aH, aI, aJ, K, aK, aL int32
	var L, f, N, O, P, p, Q, aM, aN, aO, h, q, R, aP, S, aQ int32
	var aR, aS, j, T, U, aT, V, aU, W, e, aV, aW, aX, aY, X, aZ int32
	var a0, Y, r, a1, s, a2, Z, aa, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc int32
	ab = m.G0
	b = ab - 48
	m.G0 = b
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if ac != 64 {
		goto g
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aG == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+260))
	p = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if N == p {
		goto i
	}
	h = N
	q = O
j:
	R = *(*int32)(unsafe.Add(a, uint32(q)+264))
	aP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aP == h {
		goto k
	}
	j = h
	T = q
l:
	U = *(*int32)(unsafe.Add(a, uint32(T)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aT != j {
		goto m
	}
	V = 16
	aU = Fn11669(m, f+V, j, U+V, j)
	a = m.M
	if aU != 0 {
		goto n
	}
	W = 3
o:
	e = W
e:
	if e == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, _consts[78]))
	if r == 0 {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if a1&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[79]))
	if s == 0 {
		goto q
	}
	if e != 2 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a4&2 != 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a5 == 0 {
		goto r
	}
c:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 | e
b:
	m.G0 = b + 48
	return
r:
	Fn11865(m, 64, 8462797, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11865(m, 64, 8825482, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn11865(m, 64, 8825482, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11865(m, 64, 8462797, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11865(m, 64, 8825482, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn9876(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(b) <= uint32(ad) {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn9904(m, b+24, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn9905(m, ae, b+24, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ah == 1 {
		goto x
	}
	aE = Fn9860(m, l0, 109, 0, b+24)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		*(*int32)(unsafe.Add(a, uint32(aE)+4)) = l2
		goto b
	}
a:
	return
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ai != 6 {
		goto v
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+260))
	k = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if t == k {
		goto y
	}
	g = t
	l = u
z:
	x = *(*int32)(unsafe.Add(a, uint32(l)+264))
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if am == g {
		goto A
	}
	i = g
	z = l
B:
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aq != i {
		goto C
	}
	B = 16
	ar = Fn11669(m, c+B, i, A+B, i)
	a = m.M
	if ar != 0 {
		goto D
	}
	C = 3
E:
	d = C
f:
	if d == 0 {
		goto F
	}
	n = *(*int32)(unsafe.Add(a, _consts[78]))
	if n == 0 {
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if av&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	if o == 0 {
		goto G
	}
	if d != 2 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ay&2 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if az == 0 {
		goto u
	}
d:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	H = l2 | d
	I = 8
H:
	*(*int32)(unsafe.Add(a, uint32(I+l0))) = H
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aB&64 != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
y:
	w = 16
	aj = Fn11669(m, c+w, k, v+w, k)
	a = m.M
	if aj != 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[58]))
		al = *(*int32)(unsafe.Add(a, uint32(c)+12))
		g = al
		l = ak
		goto z
	}
	d = 1
	goto f
A:
	y = 16
	an = Fn11669(m, c+y, g, x+y, g)
	a = m.M
	if an != 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[58]))
		ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
		i = ap
		z = ao
		goto B
	}
	d = 2
	goto f
C:
	d = 0
	goto f
D:
	C = 0
	goto E
F:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	D = Fn9878(m, c, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if au&64 != 0 {
		goto I
	}
	E = 262
J:
	H = E
	I = 16
	goto H
I:
	E = 6
	goto J
G:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aw == 0 {
		goto d
	}
	if d == 2 {
		goto K
	}
	F = 8968277
L:
	if d == 1 {
		goto M
	}
	G = F
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Fn11865(m, 64, 8776503, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	F = 8462977
	goto L
M:
	G = 8770095
	goto N
h:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aI != 6 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = Fn9878(m, aJ, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	aL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aL&64 != 0 {
		goto O
	}
	L = 262
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	goto b
O:
	L = 6
	goto P
i:
	Q = 16
	aM = Fn11669(m, f+Q, p, P+Q, p)
	a = m.M
	if aM != 0 {
		aN = *(*int32)(unsafe.Add(a, _consts[58]))
		aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
		h = aO
		q = aN
		goto j
	}
	e = 1
	goto e
k:
	S = 16
	aQ = Fn11669(m, f+S, h, R+S, h)
	a = m.M
	if aQ != 0 {
		aR = *(*int32)(unsafe.Add(a, _consts[58]))
		aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
		j = aS
		T = aR
		goto l
	}
	e = 2
	goto e
m:
	e = 0
	goto e
n:
	W = 0
	goto o
p:
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aW != 6 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	X = Fn9878(m, aX, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if a0&64 != 0 {
		goto Q
	}
	Y = 262
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y
	goto b
Q:
	Y = 6
	goto R
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if a2 == 0 {
		goto c
	}
	if e == 2 {
		goto S
	}
	Z = 8968277
T:
	if e == 1 {
		goto U
	}
	aa = Z
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	Fn11865(m, 64, 8776503, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Z = 8462977
	goto T
U:
	aa = 8770095
	goto V
}
func Fn9958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, ad, o, H, aE, b, aF, e, I, A, aG, ae, j, aH, af, p int32
	var k, aI, ag, ah, aJ, q, aK, aL, aM, aN, aO, ai, aP, aQ, J, B int32
	var aR, aj, r, s, K, L, aS, aT, ak, l, c, N, O, aU, aV, al int32
	var am, aW, an, aX, aY, ao, aZ, P, a0, a1, C, ap, aq, a2, Q, t int32
	var a3, a4, a5, a6, a7, a8, a9, ba, u, bb, bc, bd, be, bf, g, R int32
	var S, v, ar, bg, bh, T, U, bi, as, V, at, D, E, bj, au, bk int32
	var bl, av, W, aw, X, F, f, bm, ax, bn, ay, Y, w, bo, bp, bq int32
	var br, bs, bt, bu, bv, x, bw, bx, by, bz, bA, h, Z, az, aA, bB int32
	var aa, y, bC, bD, bE, bF, bG, bH, bI, bJ, z, bK, bL, bM, bN, bO int32
	var i, ab, G, aB, bP, ac, bQ, d, aC, bR, bS, bT, bU, n int32
	_ = bg
	aD = m.G0
	ad = 16
	o = aD - ad
	m.G0 = o
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aE = base.B2i32(H == 92)
	if H == 92 {
		goto y
	}
	b = l0 + ad
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = aF - aE
	I = 0
	if e == I {
		j = I
		goto j
	}
	A = e
A:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A+(b-1)))))
	if 58 != aG {
		goto B
	}
	j = b + A - 1
j:
	if uint32(j) <= uint32(b) {
		goto k
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if aH != 58 {
		goto k
	}
	af = b ^ -1 + j
	p = e - af - 2
	k = Fn9485(m, p&-8+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if p != 0 {
		goto C
	}
D:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ag))) = uint8(ah)
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	q = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, b, af, ah)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9957(m, q, k, l1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aN&64 != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = aO - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto l
	}
	Fn9438(m, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
l:
	Fn9438(m, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = aL
f:
	m.G0 = o + 16
	return n
k:
	J = 0
	if e == J {
		r = J
		goto m
	}
	B = e
E:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B+(b-1)))))
	if 92 != aR {
		goto F
	}
	r = b + B - 1
m:
	if r != 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	if H == 92 {
		goto H
	}
	v = l0
I:
	if v != 0 {
		goto J
	}
	az = Fn11250(m, S, b, e)
	a = m.M
	if az != 0 {
		ac = az
		goto h
	}
	aA = Fn9955(m, b, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if aA != 0 {
		d = aA
		goto e
	}
	if e&-2 != 4 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 4 {
		goto K
	}
	z = 0
	if aa|32 != 102 {
		i = z
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bK|32 != 97 {
		i = z
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bL|32 != 108 {
		i = z
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bM|32 != 115 {
		i = z
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bN|32 != 101 {
		i = z
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, _consts[82]))
	i = bO
b:
	ab = i
n:
	G = ab
o:
	if G != 0 {
		d = G
		goto e
	}
g:
	if l2&256 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	aB = 0
	Fn11869(m, aB, 9273880, o)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	n = aB
	goto f
y:
	b = l0 + 17
	goto z
B:
	ae = A - 1
	if ae != 0 {
		A = ae
		goto A
	}
	j = I
	goto j
a:
	return 0
C:
	base.MemoryCopy(m, ag, j+1, p)
	goto D
p:
	n = 0
	goto f
e:
	if l2&256 != 0 {
		n = d
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC&20 != 4 {
		n = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC | 16
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn10078(m, d, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bT & -17
	bU = *(*int32)(unsafe.Add(a, _consts[65]))
	if bU == 0 {
		n = d
		goto f
	}
	goto p
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	d = bQ
	goto e
F:
	aj = B - 1
	if aj != 0 {
		B = aj
		goto E
	}
	r = J
	goto m
G:
	s = r - b
	K = e - s
	L = e + 1
	if 32769 <= uint32(L) {
		goto L
	}
	ak = o - (e+16)&-16
	m.G0 = ak
	l = ak
M:
	c = r + 1
	if s != 0 {
		goto N
	}
O:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l+s))) = uint8(aW)
	an = s + l
	aX = 92
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(aX)
	if K != 0 {
		goto P
	}
Q:
	aY = *(*int32)(unsafe.Add(a, _consts[81]))
	ao = Fn11250(m, aY, l, e)
	a = m.M
	if ao != 0 {
		goto R
	}
	P = 0
S:
	if 32769 <= uint32(L) {
		goto T
	}
U:
	if P != 0 {
		d = P
		goto e
	}
	if l2&2048 == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[81]))
	C = K - 1
	ap = Fn11250(m, a1, c, C)
	a = m.M
	if ap != 0 {
		ac = ap
		goto h
	}
	aq = Fn9955(m, c, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aq != 0 {
		d = aq
		goto e
	}
	if C&-2 != 4 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if C == 4 {
		goto V
	}
	u = 0
	if Q|32 != 102 {
		g = u
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bb|32 != 97 {
		g = u
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bc|32 != 108 {
		g = u
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bd|32 != 115 {
		g = u
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if be|32 != 101 {
		g = u
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[82]))
	g = bf
c:
	R = g
q:
	G = R
	goto o
L:
	aS = Fn9485(m, L)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	l = aS
	goto M
N:
	N = b
	O = l
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aV)
	al = 1
	am = N + al
	if uint32(am) < uint32(b+s) {
		N = am
		O = O + al
		goto W
	}
	goto O
P:
	base.MemoryCopy(m, an+1, c, K)
	goto Q
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	P = aZ
	goto S
T:
	Fn9438(m, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto U
V:
	t = 0
	switch Q - 78 {
	case 0, 32:
		goto X
	default:
		g = t
		goto c
	case 6, 38:
	}
Y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a7|32 != 114 {
		g = t
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if a8|32 != 117 {
		g = t
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if a9|32 != 101 {
		g = t
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, _consts[83]))
	R = ba
	goto q
X:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a3|32 != 117 {
		goto r
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if a4|32 != 108 {
		goto r
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if a5|32 == 108 {
		a6 = *(*int32)(unsafe.Add(a, _consts[84]))
		R = a6
		goto q
	}
r:
	if Q != 84 {
		g = t
		goto c
	}
	goto Y
H:
	v = 0
	goto I
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar == 0 {
		goto Z
	}
	T = ar
aa:
	U = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(S)+12))
	as = *(*int32)(unsafe.Add(a, uint32(U+(bi|T)<<2)))
	if as == -1 {
		goto ab
	}
	V = as + U
	at = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if at == l0 {
		X = V
		goto s
	}
	D = V
	E = at
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bj != T {
		goto i
	}
	if E == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if au != bk {
		goto i
	}
	bl = Fn27942(m, E+16, l0+16, au)
	a = m.M
	if bl == 0 {
		X = D
		goto s
	}
i:
	av = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if av == -1 {
		goto ad
	}
	W = av + U
	aw = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aw != l0 {
		D = W
		E = aw
		goto ac
	}
	X = W
s:
	F = X
t:
	if F != 0 {
		ac = F
		goto h
	}
	f = v + 16
	bm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ax = Fn9955(m, f, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ax != 0 {
		d = ax
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ay&-2 != 4 {
		goto g
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ay == 4 {
		goto ae
	}
	x = 0
	if Y|32 != 102 {
		h = x
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bw|32 != 97 {
		h = x
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bx|32 != 108 {
		h = x
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if by|32 != 115 {
		h = x
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bz|32 != 101 {
		h = x
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, _consts[82]))
	h = bA
d:
	Z = h
u:
	G = Z
	goto o
Z:
	bg = Fn11765(m, l0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = bh
	goto aa
ab:
	F = 0
	goto t
ad:
	F = 0
	goto t
ae:
	w = 0
	switch Y - 78 {
	case 0, 32:
		goto af
	default:
		h = w
		goto d
	case 6, 38:
	}
ag:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bs|32 != 114 {
		h = w
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bt|32 != 117 {
		h = w
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if bu|32 != 101 {
		h = w
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, _consts[83]))
	Z = bv
	goto u
af:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bo|32 != 117 {
		goto v
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bp|32 != 108 {
		goto v
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if bq|32 == 108 {
		br = *(*int32)(unsafe.Add(a, _consts[84]))
		Z = br
		goto u
	}
v:
	if Y != 84 {
		h = w
		goto d
	}
	goto ag
K:
	y = 0
	switch aa - 78 {
	case 0, 32:
		goto ah
	default:
		i = y
		goto b
	case 6, 38:
	}
w:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bG|32 != 114 {
		i = y
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bH|32 != 117 {
		i = y
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bI|32 != 101 {
		i = y
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[83]))
	ab = bJ
	goto n
ah:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bC|32 != 117 {
		goto x
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bD|32 != 108 {
		goto x
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bE|32 == 108 {
		bF = *(*int32)(unsafe.Add(a, _consts[84]))
		ab = bF
		goto n
	}
x:
	if aa != 84 {
		i = y
		goto b
	}
	goto w
	goto w
}
func Fn10619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, W, p, X, Y, b, q, Z, j, D, E, aa, F, d, ab, e int32
	var ac, r, f, ad, c, G, H, ae, s, af, ag, ah, ai, aj, t, ak int32
	var u, al, I, am, an, ao, ap, J, aq, g, K, ar, L, as, v, i int32
	var w, N, at, O, x, P, k, l, au, Q, av, aw, R, y, S, z int32
	var n, T, ax, ay, A, az, aA, aB, h, aC, aD, o, aE, aF, aG, aH int32
	var aI, B, U, C, aJ, aK, aL, aM, aN int32
	var aO int64
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + Y
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Z
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D != 8 {
		goto l
	}
	F = j
m:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = X + p&-4
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == ac {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
c:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+36))
	A = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, T, 1, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if A == 0 {
		goto o
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aI != 15 {
		B = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = m.G0
	m.G0 = aN + 32
	return aM + 28
k:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10314(m, j, q, l1, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
l:
	if D != 10 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aa != 8 {
		goto f
	}
	F = E + 8
	goto m
n:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 16 <= r {
		goto p
	}
	if 0 < r {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(K) {
		goto q
	}
	v = g
r:
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w+(N|at)<<2)))
	if O == -1 {
		goto s
	}
	x = O + w
	P = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if P == i {
		z = x
		goto g
	}
	k = x
	l = P
t:
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if au != N {
		goto d
	}
	if l == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q != av {
		goto d
	}
	aw = Fn27942(m, l+16, i+16, Q)
	a = m.M
	if aw == 0 {
		z = k
		goto g
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if R == -1 {
		goto u
	}
	y = R + w
	S = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if S != i {
		k = y
		l = S
		goto t
	}
	z = y
g:
	n = z
h:
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto a
p:
	f = r + d
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ad == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G&7296 == 0 {
		goto i
	}
	if G&128 == 0 {
		goto v
	}
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak == 8 {
		goto x
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&128 != 0 {
		goto y
	}
	Fn10064(m, c, 8405026)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
i:
	J = p & 3
	if J == 0 {
		goto a
	}
	Fn10096(m, b, f, c, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
v:
	H = *(*int32)(unsafe.Add(a, _consts[85]))
	if H == 0 {
		goto A
	}
	s = H
B:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == af {
		goto C
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ag&8 == 0 {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	aj = Fn11543(m, ai, s)
	a = m.M
	t = aj
j:
	if t != 0 {
		goto i
	}
	goto w
A:
	ae = Fn10026(m)
	a = m.M
	s = ae
	goto B
C:
	t = 1
	goto j
D:
	t = 0
	goto j
x:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if I&65280 == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	goto a
y:
	Fn10062(m, c)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto z
	}
b:
	return 0
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ar&64 == 0 {
		goto E
	}
F:
	L = Fn11278(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	v = L
	goto r
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = K - 1
	goto F
s:
	n = 0
	goto h
u:
	n = 0
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	U = p & 3
	if U == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if aJ&33554431 == 0 {
		goto a
	}
	Fn10096(m, b, B, C, U)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto a
o:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	h = m.T0[aB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, T, 1, e, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if b == h {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, _consts[65]))
	if aH == 0 {
		B = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
G:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aD != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE != 1 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(h))) = aO
	Fn9481(m, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, aa, ab, ac, ad, y, z, ae, af, k, ag, ah, l, ai, A, aj int32
	var B, ak, al, am, an, ao, b, ap, n, aq, C, ar, as, o, at, D int32
	var au, E, av, aw, ax, F, G, ay, az, aA, aB, c, aC, aD, aE, aF int32
	var p, aG, H, aH, I, aI, aJ, aK, aL, q, aM, aN, J, aO, aP, r int32
	var aQ, K, aR, L, aS, aT, aU, aV, N, O, f, aW, P, aX, s, t int32
	var Q, R, S, g, T, h, U, aY, u, i, j, aZ, V, a0, a1, W int32
	var X, Y, v, a2, w, a3, a4, d, Z, a5, a6, a7, e, a8 int32
	x = 0
	aa = m.G0
	m.G0 = aa - 32
	ab = m.G0
	if ab < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	if y == 0 {
		goto l
	}
	b = y
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aq != 6 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if G != 0 {
		goto o
	}
	aA = Fn11576(m, b, F, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = aA
p:
	if c == 0 {
		goto q
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL != 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto r
	}
	J = q
s:
	if J != 0 {
		goto d
	}
	Fn10109(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aQ == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aR - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11795(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aU&16 != 0 {
		u = b
		i = x
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aV != 8 {
		goto g
	}
	N = 776
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if b == f {
		goto t
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aW&1 != 0 {
		goto u
	}
	S = f
v:
	g = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(g == b)
	if g == b {
		h = T
		goto c
	}
	if g != 0 {
		S = g
		goto v
	}
	h = T
c:
	U = h
w:
	if U == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = aY
	i = N
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = j + aZ + 3
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a0 != 1 {
		goto x
	}
	Y = V
y:
	v = Y << 4
	a2 = *(*int32)(unsafe.Add(a, _consts[86]))
	w = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(a2-w) < uint32(v) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = w + v
	d = w
	Z = i
A:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a5
	e = l1 + 28
b:
	a8 = m.G0
	m.G0 = a8 + 32
	return e
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	af = *(*int32)(unsafe.Add(a, uint32(z)+16))
	k = Fn10048(m, ae, af, 512)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if k == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(an+ao))) = k
	b = k
	goto m
a:
	return 0
B:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aj - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = am
	goto b
n:
	C = 0
	Fn11869(m, C, 8757181, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if at == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ax
	goto b
o:
	ay = m.T0[G].(func(*base.Module, int32, int32) int32)(m, b, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = ay
	goto p
q:
	aC = *(*int32)(unsafe.Add(a, _consts[65]))
	if aC == 0 {
		goto C
	}
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aG == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aH - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aK
	goto b
C:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn10083(m, b, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto D
r:
	aM = *(*int32)(unsafe.Add(a, _consts[67]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+q)))
	J = aN
	goto s
g:
	Fn10084(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = a7
	goto b
t:
	u = O
	i = N
	goto f
u:
	P = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if P == 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+288))
	s = aX
	t = P - 1
F:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = base.B2i32(Q == b)
	if Q == b {
		h = R
		goto c
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto F
	}
	h = R
	goto c
E:
	U = 0
	goto w
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(W) < uint32(j) {
		goto G
	}
	X = j
H:
	Y = a1 + V - X
	goto y
G:
	X = W
	goto H
z:
	a3 = Fn10053(m, v)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	d = a3
	Z = i | 262144
	goto A
}
func Fn10786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, k, V, W, w, X, e, d, Y, Z, aa, ab, ac, l, x, ad int32
	var ae, n, o, af, y, p, z, h, i, ag, A, ah, ai, B, q, C int32
	var r, f, aj, ak, D, al, am, s, an, E, ao, F, ap, aq, ar, as int32
	var at, j, au, G, av, aw, H, b, I, ax, ay, az, J, K, t, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, c, g, aK, aL, L, aM, N int32
	var aN, aO, O, P, aP, aQ, aR, Q, R, aS, S, aT, aU, u int32
	var v, aV, T float64
	_, _, _, _ = aa, ad, aN, aQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if V == 6 {
		goto l
	}
	w = Fn11646(m, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	e = w
	d = w
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Y&10 != 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if Z&16 == 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = ac
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto r
	}
	n = x
s:
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = *(*int32)(unsafe.Add(a, uint32(o+(af|n)<<2)))
	if y == -1 {
		goto t
	}
	p = y + o
	z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if z == d {
		r = p
		goto f
	}
	h = p
	i = z
u:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ag != n {
		goto d
	}
	if i == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != ah {
		goto d
	}
	ai = Fn27942(m, i+16, d+16, A)
	a = m.M
	if ai == 0 {
		r = h
		goto f
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == -1 {
		goto v
	}
	q = B + o
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if C != d {
		h = q
		i = C
		goto u
	}
	r = q
f:
	f = r
g:
	if e == 0 {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aj&64 != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	D = ak - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto e
	}
	Fn9438(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if an == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ao - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
h:
	if f == 0 {
		goto w
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if as == 12 {
		goto x
	}
	j = f
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if au&1 == 0 {
		goto z
	}
	b = j
A:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if base.B2i32(I != 10) == 0 {
		goto B
	}
	switch I - 3 {
	case 0:
		goto c
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	default:
	}
I:
	c = 0
a:
	g = c ^ 1
i:
	aK = *(*int32)(unsafe.Add(a, _consts[65]))
	if aK != 0 {
		goto J
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L != 18 {
		goto K
	}
	if g&1 != 0 {
		goto L
	}
	aN = 25491588
	aO = *(*int32)(unsafe.Add(a, _consts[88]))
	O = aO - 1
	*(*int32)(unsafe.Add(a, _consts[88])) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if O == 0 {
		goto M
	}
N:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if aP == 1 {
		S = P
		goto j
	}
	u = P
k:
	return u
l:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	e = 0
	d = W
	goto m
b:
	return 0
n:
	l = 25636192
	goto q
o:
	aa = Fn10050(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto p
r:
	ad = Fn11765(m, d)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = ae
	goto s
t:
	f = 0
	goto g
v:
	f = 0
	goto g
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = ar
	goto i
x:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	j = at
	goto y
z:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G == 10 {
		goto O
	}
	H = G
P:
	g = base.B2i32(1 < uint32(H&255))
	goto i
O:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	H = aw
	goto P
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ax + 8
	goto A
H:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	c = base.B2i32(aJ != 0)
	goto a
G:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if aF == 3283 {
		goto Q
	}
	aG = Fn11660(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = aG
	goto a
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	c = base.B2i32(aC != 0)
	goto a
c:
	c = 1
	goto a
E:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if 1 < uint32(K) {
		goto c
	}
	t = 0
	if K == t {
		c = t
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if aA == 48 {
		c = t
		goto a
	}
	goto c
D:
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(v, v) != 0 {
		goto R
	}
	T = v
S:
	if base.F64_ne(T, float64(0)) != 0 {
		goto c
	}
	goto I
C:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(ay != 0)
	goto a
R:
	Fn11636(m, 18)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)))
	T = aV
	goto S
Q:
	c = 1
	goto a
J:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aL
j:
	aT = Fn10119(m, l0, S)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	u = aT
	goto k
T:
	if g&1 == 0 {
		goto U
	}
	aQ = 25491588
	aR = *(*int32)(unsafe.Add(a, _consts[88]))
	Q = aR - 1
	*(*int32)(unsafe.Add(a, _consts[88])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if Q == 0 {
		goto V
	}
W:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if aS != 1 {
		u = R
		goto k
	}
	S = R
	goto j
K:
	if L == 34 {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&1 != 0 {
		goto X
	}
	N = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = N
	return l1 + 28
X:
	N = 3
	goto Y
L:
	return l1 + 56
M:
	*(*int32)(unsafe.Add(a, _consts[88])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto N
U:
	return l1 + 56
V:
	*(*int32)(unsafe.Add(a, _consts[88])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto W
}
func Fn11207(m *base.Module, l0 int32) {
	a := m.M
	var F, G, H, i, q, r, I, j, J, K, c, s, L, t, u, N int32
	var O, P, Q, R, S, T, U, d, V, v, w, x, W, e, y, z int32
	var f, g, X, A, k, h, Y, Z, l, aa, B, ab, ac, n, ad, C int32
	var ae, o, af, ag, p, ah, b, ai, aj, D, E, ak, al, am int32
	_, _ = N, ak
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if H == 0 {
		goto i
	}
d:
	am = m.G0
	m.G0 = am + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if P != 1 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if Q&1 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	S = *(*int32)(unsafe.Add(a, _consts[98]))
	T = m.T0[S].(func(*base.Module) int32)(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 100 <= T {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, _consts[95]))
	e = W
l:
	if 999999999 < uint32(e) {
		goto b
	}
	y = 999990000
	if uint32(y) <= uint32(e) {
		goto m
	}
	z = e
n:
	f = z + 10000
	g = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(f) <= uint32(g) {
		l = f
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[92]))
	A = 131072
	if uint32(g) < uint32(A) {
		goto o
	}
	k = g + A
p:
	if 1073741824 <= uint32(k) {
		goto q
	}
	h = k
r:
	Y = Fn9492(m, X, h<<2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = h
	*(*int32)(unsafe.Add(a, _consts[92])) = Y
	if uint32(h) < uint32(f) {
		goto b
	}
	l = f
f:
	*(*int32)(unsafe.Add(a, _consts[95])) = l
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = aa - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if B == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1023 < uint32(ac) {
		goto c
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[91]))
	if n != 0 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, _consts[94]))
	af = *(*int32)(unsafe.Add(a, _consts[99]))
	if o != af {
		goto u
	}
	Fn11208(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[94]))
	ah = *(*int32)(unsafe.Add(a, _consts[99]))
	if p == ah {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = p + 1
	b = p
g:
	ai = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(ai+b<<2))) = l0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 524288
	if uint32(D) <= uint32(b) {
		goto v
	}
	E = b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj&1023 | E<<10 - 1073741824
	ak = 25639960
	al = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = al + 1
c:
	goto d
i:
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	if i != 0 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	J = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(J) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = j + 1
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	c = j
	s = K
y:
	*(*int32)(unsafe.Add(a, uint32(s+c<<2))) = l0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 524288
	if uint32(t) <= uint32(c) {
		goto z
	}
	u = c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L&1023 | u<<10 - 1073741824
	N = 25639960
	O = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = O + 1
	goto d
x:
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	r = 2
	I = *(*int32)(unsafe.Add(a, uint32(q+i<<(uint(r)%32))))
	*(*int32)(unsafe.Add(a, _consts[91])) = int32(uint32(I) >> (uint(r) % 32))
	c = i
	s = q
	goto y
z:
	u = c&524287 | t
	goto A
a:
	return
k:
	d = *(*int32)(unsafe.Add(a, _consts[95]))
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(d) <= uint32(V) {
		e = d
		goto l
	}
	if uint32(d) < 10002 {
		goto b
	}
	v = 10001
	w = d - 10000
	if uint32(w) <= uint32(v) {
		goto B
	}
	x = w
C:
	l = x
	goto f
B:
	x = v
	goto C
m:
	z = y
	goto n
o:
	k = g << 1
	goto p
q:
	h = 1073741824
	goto r
s:
	Fn11795(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
t:
	ad = *(*int32)(unsafe.Add(a, _consts[92]))
	C = 2
	ae = *(*int32)(unsafe.Add(a, uint32(ad+n<<(uint(C)%32))))
	*(*int32)(unsafe.Add(a, _consts[91])) = int32(uint32(ae) >> (uint(C) % 32))
	b = n
	goto g
u:
	*(*int32)(unsafe.Add(a, _consts[94])) = o + 1
	b = o
	goto g
v:
	E = b&524287 | D
	goto w
}
func Fn11303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, f, D, E, F, G, H, I, d, J, K, L, N, O int32
	var P, Q, h, R, S, o, T, p, U, c, V, W, q, X, r, s int32
	var t, i, u, Y, Z, aa, ab, v, w, x, g, ac, y, ad, ae, af int32
	var z, A, ag, ah, j, B, C, ai, aj, k, ak int32
	var e, al, am int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != -2147483648 {
		goto h
	}
	b = 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&4 != 0 {
		goto j
	}
	if n&8 != 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Y) < uint32(Z) {
		goto b
	}
	aa = Fn11287(m, l0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		j = -1
		goto d
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = v * 24
	g = w + x
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = (ac | b) << 2
	ad = *(*int32)(unsafe.Add(a, uint32(w+y)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ae+y))) = x
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if af <= b {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag + 1
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(g))) = al
	j = g
d:
	return j
h:
	b = l
	goto i
c:
	B = 1
	C = b + B
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + B
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = aj + b<<4
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(k))) = am
	return k
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(f) {
		goto c
	}
	if uint32(f) <= uint32(int32(uint32(b)>>1)) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(D) <= uint32(int32(uint32(f)>>1)) {
		goto e
	}
	E = Fn11259(m, l0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != -1 {
		goto c
	}
	j = -1
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) <= uint32(G) {
		goto n
	}
o:
	H = Fn11266(m, l0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	return -1
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f << 1
	goto o
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(d) {
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T&128 != 0 {
		goto q
	}
	if d == 8 {
		goto r
	}
	q = Fn9497(m, d<<5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto f
	}
	return -1
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J&128 != 0 {
		goto s
	}
	if d == 8 {
		goto t
	}
	P = Fn9497(m, d<<4|8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
g:
	if h == 0 {
		goto u
	}
	R = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = h - S<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(o-8))) = -1
	goto c
s:
	K = Fn9436(m, d<<4|8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
	goto g
t:
	N = Fn9497(m, 136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
	goto g
u:
	return -1
f:
	s = 0
	t = s - d<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	i = d << 3
	u = r + i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if i == s {
		goto b
	}
	base.MemoryFill(m, u+t<<2, int32(255), i)
	goto b
q:
	p = Fn9436(m, d<<5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p != 0 {
		r = p
		goto f
	}
	return -1
r:
	c = Fn9497(m, 256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
		W = 16
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(W)
		e = -1
		*(*int64)(unsafe.Add(a, uint32(c))) = e
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
		*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - -64
		goto b
	}
	return -1
l:
	z = b + 1
	if z < b {
		goto v
	}
	A = z
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	goto m
v:
	A = 2147483647
	goto w
}
func Fn11910(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, b, d, r, aB, aC, s, e, aD, aE, N, aF, O, t, aG, aH int32
	var aI, P, aJ, Q, R, aK, aL, aM, aN, aO, aP, S, T, u, v, w int32
	var g, aQ, x, U, y, aR, z, aS, aT, V, aU, l, W, X, Y, A int32
	var aV, aW, aX, Z, aY, aa, ab, aZ, a0, ac, B, ad, C, ae, D, E int32
	var af, F, a1, G, a2, a3, ag, a4, ah, n, ai, a5, aj, f, a6, ak int32
	var al, a7, a8, H, h, am, o, p, an, ao, ap, i, q, aq, ar, as int32
	var a9, at, ba, I, J, au, bb, av, aw, bc, K, bd, ax, be, L, j int32
	var bf, k, bg, bh, ay, bi, c int32
	var az int64
	_, _, _, _, _ = aD, aH, aS, aW, a2
	aA = m.G0
	b = aA - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	r = 1
	if d == 0 {
		c = r
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if aB&1 != 0 {
		c = r
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	if aC != 0 {
		c = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[102]))
	if s != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aN = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn11911(m, b+16, aM, aN, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	Fn11912(m, b+16, 0, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = b + 12
	if S != 0 {
		goto i
	}
	T = l0 + 24
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	if u != 0 {
		goto k
	}
	v = 0
l:
	if v != 0 {
		goto m
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = af + 2
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(F) < uint32(a1) {
		ah = E
		n = F
		ai = af
		goto p
	}
	G = F
q:
	a2 = Fn11736(m, b+16, G, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ag
	n = G
	ai = a4
p:
	a5 = 2573
	*(*uint16)(unsafe.Add(a, uint32(ah+ai)+16)) = uint16(a5)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = n
	f = n
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = 0
	al = Fn12016(m, a6, aj+n+16-f, f, ak)
	a = m.M
	if al < ak {
		goto s
	}
	L = f - al
t:
	if 0 < L {
		f = L
		goto r
	}
	j = 1
u:
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+46)) = uint8(bf)
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == 0 {
		c = j
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bg&64 != 0 {
		c = j
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = bh - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		c = j
		goto b
	}
	Fn9438(m, k)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 32
	return c
g:
	e = Fn27955(m, s)
	a = m.M
	aD = Fn11736(m, b+16, e, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e != 0 {
		goto v
	}
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = e
	t = e + 2
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aG) <= uint32(t) {
		goto x
	}
	Q = O
	R = e
y:
	aK = 2573
	*(*uint16)(unsafe.Add(a, uint32(R+Q)+16)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = t
	goto h
a:
	return 0
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(N)+12))
	base.MemoryCopy(m, N+aF+16, s, e)
	goto w
x:
	aH = Fn11736(m, b+16, t, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = aJ
	goto y
i:
	T = S
	goto j
k:
	v = u + 8
	goto l
m:
	w = v
z:
	g = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if g != 0 {
		goto A
	}
B:
	ac = b + 12
	if ac != 0 {
		goto C
	}
	B = l0 + 24
D:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == 0 {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto F
	}
	ae = 0
G:
	D = ae
H:
	if D != 0 {
		w = D
		goto z
	}
	goto n
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x != 0 {
		goto I
	}
	z = g
J:
	aS = Fn11736(m, b+16, z, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = z
	W = V
	X = aU
K:
	if g != 0 {
		goto L
	}
M:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = l
	A = l + 2
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aV) <= uint32(A) {
		goto N
	}
	aa = l
	ab = Y
O:
	aZ = 2573
	*(*uint16)(unsafe.Add(a, uint32(aa+ab)+16)) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = A
	goto B
I:
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = U + g
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(y) < uint32(aR) {
		l = y
		W = x
		X = U
		goto K
	}
	z = y
	goto J
L:
	base.MemoryCopy(m, W+X+16, aQ, g)
	goto M
N:
	aW = Fn11736(m, b+16, A, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aY
	ab = Z
	goto O
C:
	B = ac
	goto D
E:
	D = 0
	goto H
F:
	ae = C + 8
	goto G
o:
	G = 2
	goto q
s:
	a7 = *(*int32)(unsafe.Add(a, _consts[33]))
	if a7 != 6 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	H = b + 24
	h = 1
	am = 10000
	o = H
	p = 1
P:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 <= an {
		goto Q
	}
	if uint32(p) < uint32(h) {
		goto d
	}
R:
	bc = Fn12024(m, H, h, am)
	a = m.M
	K = bc
e:
	if K <= 0 {
		goto c
	}
	bd = int32(*(*int16)(unsafe.Add(a, uint32(b)+30)))
	if 0 < bd {
		L = f
		goto t
	}
c:
	if f != 0 {
		goto S
	}
	ax = 1
T:
	Fn8945(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = ax
	goto u
d:
	o = o + 8
	p = p + 1
	goto P
f:
	if ao == ap {
		goto R
	}
	i = Fn27977(m, 8)
	a = m.M
	if i != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 48
	K = -1
	goto e
Q:
	ao = Fn12031(m, an)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(h) <= uint32(p) {
		goto f
	}
	if ao != ap {
		goto f
	}
	goto d
U:
	q = 0
	aq = h
V:
	ar = q + i
	az = *(*int64)(unsafe.Add(a, uint32(H+q)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = az
	as = base.I32_wrap_i64(az)
	if 0 <= as {
		goto W
	}
X:
	at = aq - 1
	if at != 0 {
		q = q + 8
		aq = at
		goto V
	}
	ba = Fn12024(m, i, h, am)
	a = m.M
	I = i + 6
	J = b + 30
	au = 1
Y:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(bb)
	av = 8
	aw = au - 1
	if aw != 0 {
		I = I + av
		J = J + av
		au = aw
		goto Y
	}
	Fn27978(m, i)
	a = m.M
	K = ba
	goto e
W:
	a9 = Fn12031(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	goto X
S:
	ax = 3
	goto T
}
func Fn12089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, P, b, d, h, Q, y, e, o, i, R, z, S, T, p, U int32
	var V, A, B, W, X, Y, Z, aa, ab, ac, ad, ae, af, C, j, q int32
	var l, ag, r, s, g, D, t, E, u, F, v, G, H, I, w, ah int32
	var J, x, K, L, n, ai, f, aj, ak, al, am, an, ao, ap, N, O int32
	var c int32
	var aq int64
	var ar float64
	_, _, _ = ae, ak, am
	k = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	if 64 < l3 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) <= uint32(d) {
		goto c
	}
	h = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch Q - 70 {
	case 0:
		goto g
	default:
		c = k
	case 8:
		goto h
	case 14:
		goto i
	case 27:
		goto j
	case 30:
		goto k
	case 35:
		goto l
	case 45:
		goto m
	}
a:
	m.G0 = b + 48
	return c
c:
	c = 0
	goto a
j:
	if l1-h < 4 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+1))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 5
	U = Fn11256(m, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	if p == 0 {
		goto n
	}
	A = l3 + 1
	B = p
o:
	W = Fn12089(m, l0, l1, b+24, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto c
	}
	Y = Fn12089(m, l0, l1, b+8, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		goto p
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	switch ab - 4 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	Fn11796(m, b+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
f:
	Fn11796(m, b+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	N = 1
	O = B - N
	if O != 0 {
		B = O
		goto o
	}
	c = N
	goto a
m:
	if l1-h < 4 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+1))
	o = d + 5
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if uint32(l1-o) < uint32(e) {
		c = k
		goto a
	}
	i = Fn9485(m, e&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	z = i + 16
	if e != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(z+e))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = T + e
	c = 1
	goto a
k:
	if l1-h < 8 {
		c = k
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(d)+1))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 9
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l2))) = ar
	c = 1
	goto a
l:
	if l1-h < 8 {
		c = k
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(d)+1))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 9
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(aq)
	c = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	c = 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	c = 1
	goto a
h:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = y
	c = y
	goto a
b:
	return 0
s:
	base.MemoryCopy(m, z, o, e)
	goto t
n:
	c = 1
	goto a
p:
	Fn11796(m, b+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto c
r:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < q {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if q <= 47 {
		goto u
	}
v:
	r = j + 16
	s = b + 44
	g = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	t = base.B2i32(D == 45)
	E = r + t
	u = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		f = g
		goto d
	}
	F = l - t
	if 10 < F {
		f = g
		goto d
	}
	if base.B2i32(F == 10)&base.B2i32(51 <= u) != 0 {
		f = g
		goto d
	}
	v = u - 48
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	if D == 45 {
		goto w
	}
	G = 1
x:
	if l != G {
		goto y
	}
	n = v
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ai == 45 {
		goto A
	}
	if n < 0 {
		f = g
		goto d
	}
B:
	f = 1
d:
	if f == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ak = Fn11302(m, C, aj, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto f
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = Fn11302(m, ac, ad, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto f
e:
	am = Fn11285(m, C, j, b+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto f
u:
	if q != 45 {
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if uint32((ag-58)&255) < 246 {
		goto e
	}
	goto v
w:
	G = 2
	goto x
y:
	H = t ^ -1 + l
	I = v
	w = E + 1
C:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	J = (ah - 48) & 255
	if 9 < uint32(J) {
		f = g
		goto d
	}
	x = I*10 + J
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	K = 1
	L = H - K
	if L != 0 {
		H = L
		I = x
		w = w + K
		goto C
	}
	n = x
	goto z
A:
	if n-1 < 0 {
		f = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - n
	goto B
}
func Fn12327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var b, d, U, x, j, y, k, V, z, W, A, B, C, D, E, X int32
	var Y, c, Z, aa, e, ab, ac, ad, l, n, f, F, ae, o, g, af int32
	var ag, ah, ai, aj, G, H, p, ak, I, J, al, K, am, L, N, q int32
	var r, s, an, t, u, v, h, O, P, ao, Q, ap, i, w, aq, ar int32
	var R, S, T, as, at, au int32
	b = 0
	if l3 == 2 {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < ac {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ad != 3 {
		f = 0
		goto c
	}
	n = 1
	if uint32(l-n) < 2 {
		f = n
		goto c
	}
	if uint32(l-115) < 2 {
		f = n
		goto c
	}
	f = base.B2i32(uint32(l-1500) < 100)
c:
	if f != 0 {
		goto a
	}
	if l4 == 1 {
		goto m
	}
	if l4 != 3 {
		g = 0
		goto d
	}
	o = 1
	if uint32(l3-o) < 2 {
		g = o
		goto d
	}
	if uint32(l3-115) < 2 {
		g = o
		goto d
	}
	g = base.B2i32(uint32(l3-1500) < 100)
d:
	if g != 0 {
		goto e
	}
	if l3 == 89 {
		goto e
	}
	if l3 == 114 {
		goto e
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+476)))
	if 100 <= uint32(af) {
		goto n
	}
o:
	if l4 != 3 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if ah != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l3
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+476)))
	aj = ai + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(aj)
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if G&32 != 0 {
		t = b
		u = b
		v = 0
		goto h
	}
	if l4 == 1 {
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if H != 0 {
		q = H
		r = b
		s = 500
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if ak == -554844497 {
		goto s
	}
t:
	switch l2 - 4 {
	case 0, 19:
		goto u
	default:
	}
	if l4 == 1 {
		goto v
	}
	K = 88
w:
	am = *(*int32)(unsafe.Add(a, uint32(p+K)))
	L = 0
	N = am
x:
	q = L
	r = N
	s = 4
i:
	an = *(*int32)(unsafe.Add(a, uint32(s+l0)))
	t = q
	u = r
	v = an
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O != 0 {
		i = h
		w = O
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if P < 2 {
		i = h
		w = 0
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(ao+P<<2-8)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = Q
	w = ap
j:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+28))
	R = w
	S = aq
	T = ar
z:
	as = Fn12205(m, t, u, v, l0, l1, l2, l3, l4, R, T, l5, l6, l7, l8, S, l9, l10)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if 0 <= as {
		goto a
	}
	Fn12324(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
a:
	return
k:
	if l0 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	x = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = x
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if y != 0 {
		goto B
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if V == -554844497 {
		goto C
	}
D:
	W = *(*int32)(unsafe.Add(a, uint32(k)+88))
	A = 0
	B = W
E:
	C = A
	D = B
	E = 4
F:
	X = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	Fn12202(m, C, D, X, 1, l0+384)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	return
A:
	d = 0
	Fn12202(m, d, d, d, 1, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
b:
	return
B:
	C = y
	D = j
	E = 500
	goto F
C:
	z = *(*int32)(unsafe.Add(a, uint32(k)+124))
	if z != 0 {
		A = z
		B = j
		goto E
	}
	goto D
l:
	c = 0
	Z = Fn12205(m, c, c, c, c, l1, l2, l3, l4, c, c, l5, l6, l7, l8, c, l9, l10)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto a
	}
	e = 0
	Fn12202(m, e, e, e, 1, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	return
m:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+478)))
	if 99 < uint32(F) {
		goto a
	}
	ae = F + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(ae)
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 2
	if l4 != 3 {
		goto f
	}
	goto g
n:
	if uint32(l4) < 3 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == 0 {
		goto a
	}
	goto o
q:
	if G&64 != 0 {
		t = b
		u = b
		v = 0
		goto h
	}
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if I != 0 {
		L = I
		N = b
		goto x
	}
	goto t
u:
	if l4 == 1 {
		goto G
	}
	J = 112
H:
	al = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	q = 0
	r = al
	s = 108
	goto i
G:
	J = 116
	goto H
v:
	K = 84
	goto w
y:
	R = b
	S = b
	T = 0
	goto z
}
func Fn12481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, ar, as, at, au, b, e, f, h, n, A, o, B, av, O, P int32
	var Q, R, S, C, aw, T, D, ax, U, ay, E, V, W, az, X, Y int32
	var Z, F, G, H, aA, aa, c, d, g, i, p, I, q, J, aB, ab int32
	var ac, ad, ae, af, K, aC, ag, L, aD, ah, aE, N, ai, aj, aF, r int32
	var s, t, u, v, w, ak, al, am, x, an, aG, ao, j, ap, k, aq int32
	var aH, y, z, aI, aJ, aK int32
	l = 0
	ar = m.G0
	m.G0 = ar - 32
	as = m.G0
	if as < l {
		goto o
	}
	if l1 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if at != 1 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if au != l0 {
		goto b
	}
	b = l1
	e = l
	f = l
	h = l
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n == 0 {
		goto e
	}
	A = 0
	if f <= A {
		Q = A
		R = n
		goto f
	}
	o = h
	B = A
q:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if n == av {
		goto r
	}
	P = B + 1
	if f != P {
		o = o + 8
		B = P
		goto q
	}
	S = n
s:
	C = Fn12454(m, l1, S)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	if f < e {
		goto t
	}
	if e <= 0 {
		goto u
	}
	if 268435455 < uint32(e) {
		goto c
	}
	T = 1
	D = int32(uint32(e+T)>>(uint(T)%32)) + e
v:
	ax = *(*int32)(unsafe.Add(a, _consts[104]))
	U = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, h, D<<3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	E = U
	V = D
w:
	W = E + f<<3
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = C
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(W))) = az
	X = E
	Y = V
	Z = f + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	F = X
	G = Y
	H = Z
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aA != 1 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aa == 0 {
		goto g
	}
	c = G
	d = H
	g = F
	i = aa
z:
	p = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if p == 0 {
		u = c
		v = d
		w = g
		goto h
	}
	I = 0
	if d <= I {
		ad = I
		ae = p
		goto i
	}
	q = g
	J = I
A:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if p == aB {
		goto B
	}
	ac = J + 1
	if d != ac {
		q = q + 8
		J = ac
		goto A
	}
	af = p
C:
	K = Fn12454(m, l1, af)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if K == 0 {
		r = c
		s = d
		t = g
		goto d
	}
	if d < c {
		goto D
	}
	if c <= 0 {
		goto E
	}
	if 268435455 < uint32(c) {
		r = c
		s = d
		t = g
		goto d
	}
	ag = 1
	L = int32(uint32(c+ag)>>(uint(ag)%32)) + c
F:
	aD = *(*int32)(unsafe.Add(a, _consts[104]))
	ah = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, g, L<<3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if ah != 0 {
		N = ah
		ai = L
		goto j
	}
	r = c
	s = d
	t = g
d:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = K
	u = r
	v = s
	w = t
h:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ak != 0 {
		c = u
		d = v
		g = w
		i = ak
		goto z
	}
	al = u
	am = v
	x = w
G:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an != 0 {
		goto H
	}
I:
	if l1 == b {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 0 {
		z = ao
		goto l
	}
	j = b
J:
	if l1 == j {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ap != 0 {
		goto L
	}
	k = j
M:
	if l1 != k {
		goto N
	}
m:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aH != 0 {
		j = k
		goto J
	}
	y = 0
n:
	if y == l1 {
		goto k
	}
	z = y
l:
	if z != 0 {
		b = z
		e = al
		f = am
		h = x
		goto p
	}
k:
	if x == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aI].(func(*base.Module, int32))(m, x)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	aK = m.G0
	m.G0 = aK + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = h
	G = e
	H = f
	goto y
f:
	if Q != f {
		goto e
	}
	S = R
	goto s
r:
	O = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	Q = B
	R = O
	goto f
c:
	X = h
	Y = e
	Z = f
	goto x
a:
	return
t:
	E = h
	V = e
	goto w
u:
	D = 10
	goto v
g:
	al = G
	am = H
	x = F
	goto G
i:
	if ad != d {
		u = c
		v = d
		w = g
		goto h
	}
	af = ae
	goto C
B:
	ab = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ab
	ad = J
	ae = ab
	goto i
j:
	aj = N + d<<3
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = K
	aF = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF
	r = ai
	s = d + 1
	t = N
	goto d
D:
	N = g
	ai = c
	goto j
E:
	L = 10
	goto F
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aG != 5 {
		z = an
		goto l
	}
	goto I
K:
	y = j
	goto n
L:
	k = ap
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aq != 0 {
		y = aq
		goto n
	}
	goto m
	goto m
}
func Fn12857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, am, an, ao, x, y, z, A, B, j, C, D, E, F, G, c int32
	var ap, b, aq, H, k, l, I, ar, as, J, K, L, N, n, o, at int32
	var au, O, f, P, av, p, h, q, aw, r, Q, R, d, s, t, g int32
	var ax, S, u, ay, az, aA, v, T, U, V, W, aB, X, aC, Y, Z int32
	var aa, ab, ac, ad, i, ae, af, aD, aE, ag, aF, aG, w, ah, ai, aH int32
	var aI, aJ, aK, aL, aM, aj, ak, aN, al, aO, aP, aQ int32
	e = 0
	if l1 == e {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch am - 4 {
	case 0, 14:
		goto h
	default:
	}
c:
	return
i:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak == aj {
		goto j
	}
	al = aj
k:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aO + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, ak, al, aP, 18, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return
h:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if an&32 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ao != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto l
	}
	y = x
	z = e
m:
	A = z + 1
	B = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if B != 0 {
		y = B
		z = A
		goto m
	}
	j = A
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C != 0 {
		goto o
	}
	c = j
p:
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	b = m.T0[ap].(func(*base.Module, int32) int32)(m, c<<2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if H != 0 {
		goto q
	}
	L = e
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if N != 0 {
		goto s
	}
t:
	if c == 0 {
		goto d
	}
	f = e
u:
	P = b + f<<2
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	p = 0
v:
	h = *(*int32)(unsafe.Add(a, uint32(b+p<<2)))
	if h == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	if q == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if aw == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto b
	}
	Q = h + 4
	if r != 0 {
		goto w
	}
	R = 0
x:
	d = q
	s = r
	t = R
	g = Q
f:
	if t == 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = Fn12861(m, ay, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	T = g + 4
	if v == 0 {
		Y = d
		Z = v
		aa = T
		goto g
	}
	U = d
	V = v
	W = T
A:
	d = U
	s = V
	t = 1
	g = W
	goto f
l:
	j = e
	goto n
o:
	D = C
	E = j
B:
	F = E + 1
	G = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if G != 0 {
		D = G
		E = F
		goto B
	}
	c = F
	goto p
a:
	return
q:
	k = H
	l = b
	I = e
C:
	ar = Fn12860(m, l0, k, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	J = I + 1
	K = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if K != 0 {
		k = K
		l = l + 4
		I = J
		goto C
	}
	L = J
	goto r
s:
	n = N
	o = b + L<<2
D:
	at = Fn12860(m, l0, n, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	O = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if O != 0 {
		n = O
		o = o + 4
		goto D
	}
	goto t
d:
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aJ].(func(*base.Module, int32))(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	aM = aL | 32
	*(*uint16)(unsafe.Add(a, uint32(l1)+50)) = uint16(aM)
	goto c
E:
	ad = 0
	if c != 1 {
		goto F
	}
	ah = ad
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b+ah<<2)))
	if ai == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aH].(func(*base.Module, int32))(m, ai)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
e:
	ac = f + 1
	if ac != c {
		f = ac
		goto u
	}
	goto E
b:
	ab = p + 1
	if ab != f {
		p = ab
		goto v
	}
	goto e
w:
	R = 1
	goto x
g:
	d = Y
	s = Z
	t = 0
	g = aa
	goto f
z:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = 0
	Fn12845(m, l0, aB, 1040, 9314699, X, X)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
y:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax == 0 {
		goto b
	}
	S = d + 4
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		Y = S
		Z = u
		aa = g
		goto g
	}
	U = S
	V = u
	W = Q
	goto A
F:
	i = b
	ae = ad
H:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af != 0 {
		goto I
	}
J:
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ag != 0 {
		goto K
	}
L:
	w = ae + 2
	if c&-2 != w {
		i = i + 8
		ae = w
		goto H
	}
	if c&1 == 0 {
		goto d
	}
	ah = w
	goto G
I:
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aD].(func(*base.Module, int32))(m, af)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto J
K:
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aF].(func(*base.Module, int32))(m, ag)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto L
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = aN
	goto k
}
func Fn13076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, J, b, K, L, u, N, v, O, j, w, P, Q, g, c, x int32
	var n, R, S, T, U, V, W, X, o, p, k, d, h, y, z, A int32
	var Y, Z, aa, ab, ac, q, e, ad, ae, r, B, af, ag, ah, ai, aj int32
	var ak, C, al, am, an, ao, ap, aq, l, ar, D, as, at, au, s, E int32
	var av, aw, ax, ay, az, F, aA, aB, aC, aD, aE, aF, G, aG, H, aH int32
	var aI, aJ, I, aK, t, f, aL, aM, aN, aO int32
	i = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Fn12939(m, b+8, l0, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = Fn12636(m, L, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = Fn12636(m, u, 9225378)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	j = l2 + l3
	if 0 < j {
		goto j
	}
	I = Fn12636(m, v, 9355080)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	t = I
d:
	f = 0
	Fn12930(m, l0, 2, 1871, f, f, t, f, f, f, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aN].(func(*base.Module, int32))(m, aM)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
j:
	if j == 1 {
		goto k
	}
	w = 9298169
l:
	P = Fn12622(m, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	g = i
m:
	c = *(*int32)(unsafe.Add(a, uint32(l4+g<<2)))
	if c == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x != 110 {
		goto n
	}
	n = 110
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if R != 111 {
		k = n
		d = c
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if S != 116 {
		k = n
		d = c
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if T != 32 {
		k = n
		d = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn12636(m, U, 8606870)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	o = X
	p = c + 4
o:
	if o&255 == 42 {
		goto p
	}
	k = o
	d = p
c:
	h = 0
	y = k
q:
	z = y & 255
	if z == 0 {
		goto e
	}
	if z == 124 {
		goto e
	}
	A = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+d+A))))
	h = h + A
	y = Y
	goto q
k:
	w = 9298153
	goto l
r:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = Fn12636(m, aA, 9342778)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = Fn12642(m, b+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	G = Fn12636(m, aD, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H == 0 {
		t = G
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aH].(func(*base.Module, int32))(m, H)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = aJ
	goto d
b:
	F = g + 1
	if F != j {
		g = F
		goto m
	}
	goto r
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad == 0 {
		goto s
	}
	r = q + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if l3 != 0 {
		goto t
	}
	if B&255 != 42 {
		goto g
	}
u:
	ai = Fn12622(m, 8389008)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = ai
v:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = Fn12636(m, ar, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l == 0 {
		s = D
		goto h
	}
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[at].(func(*base.Module, int32))(m, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = D
h:
	E = Fn12636(m, s, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	if e != 0 {
		goto w
	}
i:
	if j-1 <= g {
		goto b
	}
	ay = Fn12636(m, E, 9298037)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	goto b
p:
	ab = Fn12622(m, 9226329)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = p + 1
	e = ab
	goto f
n:
	o = x
	p = c
	goto o
x:
	Z = Fn12634(m, 0, d, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = h + d
	e = Z
	goto f
e:
	goto x
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = ae
	goto h
g:
	ak = Fn27955(m, r)
	a = m.M
	if g < l2 {
		goto y
	}
	C = 9157107
z:
	al = Fn12622(m, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn12634(m, al, r, ak)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn12636(m, an, 8389010)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = ap
	goto v
A:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 42 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[ag].(func(*base.Module, int32))(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
t:
	if B&255 == 42 {
		goto A
	}
	goto g
y:
	C = 8389264
	goto z
w:
	aw = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aw].(func(*base.Module, int32))(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn13230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, ab, d, ac, u, ad, A, ae, B, af, ag, h, C, D, E, F int32
	var G, v, ah, H, I, w, J, ai, x, y, K, aj, ak, al, e, L int32
	var N, O, am, P, Q, an, o, ao, p, i, R, z, S, T, U, ap int32
	var c, V, j, W, aq, X, f, ar, as, Y, at, au, k, q, av, aw int32
	var ax, Z, l, n, ay, az, aa, aA, b, aB, aC, aD, r, aE, aF, aG int32
	var s, aH, aI, aJ, aK, aL int32
	var g int64
	t = 0
	ab = m.G0
	d = ab - 32
	m.G0 = d
	if l0 == t {
		goto d
	}
	if l1 != 2 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u <= 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto l
	}
m:
	B = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = u
	G = B
	v = af
n:
	ah = *(*int32)(unsafe.Add(a, uint32(v+F<<2-8)))
	H = ah
	I = v
	w = G
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	J = I + w<<2
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	x = w
	y = ai
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		e = x
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj == 4 {
		e = x
		goto h
	}
	Fn13222(m, l0, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = al
h:
	if e <= 0 {
		goto q
	}
	L = 1
	N = e - L
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != L {
		goto r
	}
	P = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = O + N<<2
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	o = an
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	i = *(*int32)(unsafe.Add(a, uint32(y)+24))
	R = 0
	if p == R {
		goto b
	}
	if i == 0 {
		goto b
	}
	z = Fn27955(m, i)
	a = m.M
	if z <= 0 {
		goto u
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if S == 0 {
		goto b
	}
	T = 0
	if T < z {
		goto v
	}
	U = T
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = p
	V = S
x:
	if V&255 != ap {
		goto i
	}
	if c == i {
		goto y
	}
	j = 0
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	if W != aq {
		goto i
	}
	if j == U-1 {
		goto A
	}
	if W != 0 {
		j = j + 1
		goto z
	}
	f = c
c:
	if f == 0 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)+24))
	at = Fn12621(m, Y, f-Y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = at
C:
	if k == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(Z)+200))
	if l == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 4
	ay = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = k
	az = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = az - 1
	s = n
g:
	Fn13167(m, l0, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aI, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aK, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	return
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8503715
	Fn13163(m, l0, 12, 9313814, d+16)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto d
	}
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8591548
	Fn13163(m, l0, 23, 9313814, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
E:
	Fn13222(m, l0, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto F
	}
	C = 1
	D = h - C
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == C {
		H = t
		I = E
		w = 0
		goto o
	}
	F = h
	G = D
	v = E
	goto n
l:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if ae != 4 {
		goto E
	}
	goto m
F:
	x = h
	y = t
	goto p
q:
	o = 0
	goto t
r:
	am = *(*int32)(unsafe.Add(a, uint32(O+e<<2-8)))
	P = am
	goto s
b:
	f = R
	goto c
u:
	f = p
	goto c
v:
	U = z
	goto w
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X != 0 {
		c = c + 1
		V = X
		goto x
	}
	goto b
y:
	f = c
	goto c
A:
	f = c
	goto c
B:
	ar = Fn12622(m, 9355702)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	k = ar
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+132))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+128))
	Fn12202(m, av, 0, aw, 12, q+136)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
f:
	aa = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	b = m.T0[aA].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if b != 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aC].(func(*base.Module, int32))(m, k)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		s = aa
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+132))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+128))
	Fn12202(m, aE, 0, aF, 12, r+136)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	s = aa
	goto g
G:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	s = b
	goto g
}
func Fn13231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, ag, d, ah, u, ai, A, aj, B, ak, al, h, C, D, E, F int32
	var G, v, am, H, I, w, J, an, x, n, K, ao, ap, aq, e, L int32
	var N, O, ar, P, Q, as, y, at, o, i, R, z, S, T, U, au int32
	var c, V, j, W, av, X, f, Y, Z, aa, ab, ac, ad, p, aw, q int32
	var ax, ay, az, ae, k, l, aA, aB, af, aC, b, aD, aE, aF, r, aG int32
	var aH, aI, s, aJ, aK, aL, aM, aN int32
	var g int64
	t = 0
	ag = m.G0
	d = ag - 32
	m.G0 = d
	if l0 == t {
		goto d
	}
	if l1 != 2 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u <= 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto l
	}
m:
	B = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = u
	G = B
	v = ak
n:
	am = *(*int32)(unsafe.Add(a, uint32(v+F<<2-8)))
	H = am
	I = v
	w = G
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	J = I + w<<2
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	x = w
	n = an
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		e = x
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao == 4 {
		e = x
		goto h
	}
	Fn13222(m, l0, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = aq
h:
	if e <= 0 {
		goto q
	}
	L = 1
	N = e - L
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != L {
		goto r
	}
	P = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = O + N<<2
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	y = as
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(y)+24))
	i = *(*int32)(unsafe.Add(a, uint32(n)+24))
	R = 0
	if o == R {
		goto b
	}
	if i == 0 {
		goto b
	}
	z = Fn27955(m, i)
	a = m.M
	if z <= 0 {
		goto u
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S == 0 {
		goto b
	}
	T = 0
	if T < z {
		goto v
	}
	U = T
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = o
	V = S
x:
	if V&255 != au {
		goto i
	}
	if c == i {
		goto y
	}
	j = 0
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	if W != av {
		goto i
	}
	if j == U-1 {
		goto A
	}
	if W != 0 {
		j = j + 1
		goto z
	}
	f = c
c:
	if f != 0 {
		goto B
	}
	ad = 9355702
C:
	p = Fn12622(m, ad)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if p == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ae == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(ae)+200))
	if k == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	aA = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	aB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aB - 1
	s = l
g:
	Fn13167(m, l0, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aK, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, aM, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	return
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8503715
	Fn13163(m, l0, 12, 9313814, d+16)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto d
	}
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8591548
	Fn13163(m, l0, 23, 9313814, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
E:
	Fn13222(m, l0, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto F
	}
	C = 1
	D = h - C
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == C {
		H = t
		I = E
		w = 0
		goto o
	}
	F = h
	G = D
	v = E
	goto n
l:
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if aj != 4 {
		goto E
	}
	goto m
F:
	x = h
	n = t
	goto p
q:
	y = 0
	goto t
r:
	ar = *(*int32)(unsafe.Add(a, uint32(O+e<<2-8)))
	P = ar
	goto s
b:
	f = R
	goto c
u:
	f = o
	goto c
v:
	U = z
	goto w
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X != 0 {
		c = c + 1
		V = X
		goto x
	}
	goto b
y:
	f = c
	goto c
A:
	f = c
	goto c
B:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if Y == 0 {
		goto G
	}
	Z = Fn27955(m, Y)
	a = m.M
	aa = 0
	if aa < Z {
		goto H
	}
	ab = aa
I:
	ac = ab
J:
	ad = ac + f
	goto C
G:
	ac = 0
	goto J
H:
	ab = Z
	goto I
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+132))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+128))
	Fn12202(m, ax, 0, ay, 12, q+136)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
f:
	af = 0
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	b = m.T0[aC].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if b != 0 {
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aE].(func(*base.Module, int32))(m, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		s = af
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+132))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+128))
	Fn12202(m, aG, 0, aH, 12, r+136)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = af
	goto g
K:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	s = b
	goto g
}
func Fn13238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, R, b, S, u, T, v, U, V, w, W, X, h, x, y, z int32
	var Y, A, B, C, D, Z, E, p, q, aa, ab, i, ac, ad, ae, j int32
	var F, G, k, H, r, I, s, J, K, L, N, O, t, af, ag, l int32
	var ah, ai, P, g, e, aj, ak, Q, al, c, am, n, an, ao, ap, o int32
	var aq, ar int32
	var f int64
	d = 0
	R = m.G0
	b = R - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if l0 == d {
		goto b
	}
	if l1 != 1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u <= 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 4 {
		goto k
	}
	h = u
l:
	x = 1
	y = h - x
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != x {
		goto m
	}
	A = d
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = z + y<<2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if E == D {
		l = d
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(C)+24))
	q = E
o:
	aa = Fn12469(m, q, 8764604, 8873668, b+44)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= aa {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+132))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12202(m, ac, 0, ad, 12, i+136)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != 0 {
		q = F
		goto o
	}
	l = d
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, ah, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(P)+200))
	if g == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ak - 1
	o = e
e:
	Fn13167(m, l0, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, b+32)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8591548
	Fn13163(m, l0, 23, 9313814, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	Fn13222(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	if W != 4 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = X
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(z+h<<2-8)))
	A = Y
	goto n
p:
	if p == 0 {
		t = d
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G == 0 {
		goto q
	}
	k = 0
	H = G
r:
	r = H & 255
	if uint32(r-97) < 26 {
		goto s
	}
	I = r
t:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	if uint32(s-97) < 26 {
		goto u
	}
	J = s
v:
	if I != J {
		t = d
		goto h
	}
	K = k + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+(p+1)))))
	if L != 0 {
		k = K
		H = L
		goto r
	}
	N = K
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j+N))))
	t = base.B2i32(O == 0) | base.B2i32(O == 45)
h:
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[af].(func(*base.Module, int32))(m, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = t
	goto f
q:
	N = 0
	goto w
s:
	I = r & 95
	goto t
u:
	J = s & 95
	goto v
d:
	Q = 0
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	c = m.T0[al].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		o = Q
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+132))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Fn12202(m, an, 0, ao, 12, n+136)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = Q
	goto e
x:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	o = c
	goto e
}
func Fn13309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, p, Z, aa, ab, A, ac, ad, q, B, ae, af, ag, ah, ai, e int32
	var b, k, r, f, aj, ak, al, am, C, an, ao, D, ap, aq, ar, as int32
	var E, s, d, at, F, G, H, t, u, v, I, J, K, L, N, au int32
	var av, aw, ax, ay, az, aA, c, g, w, n, x, h, aB, O, i, P int32
	var aC, aD, Q, R, S, T, U, aE, aF, aG, aH, j int32
	var V, o, W, y, X, aI, Y, aJ, z, aK int64
	l = 0
	p = -1
	if l0 == l {
		j = p
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z != 7247 {
		j = p
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch aa + 5 {
	case 0, 5:
		goto g
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab == 0 {
		j = p
		goto c
	}
g:
	A = 0
	Fn13308(m, l0, A, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l2 < 0 {
		goto h
	}
	if l2 == 0 {
		i = l
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if V == 0 {
		goto e
	}
	o = V
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if af != 0 {
		goto k
	}
l:
	ah = Fn13310(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		i = l
		goto d
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	z = aJ
m:
	if z != 0 {
		o = z
		goto i
	}
e:
	e = l1
	b = l2
	k = l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if an != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D != 0 {
		goto r
	}
s:
	aq = Fn13310(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		w = e
		n = b
		x = 0
		h = k
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as != 0 {
		goto t
	}
	E = -1
u:
	w = e
	n = b
	x = E
	h = k
f:
	if n == 0 {
		i = h
		goto d
	}
	if x == 0 {
		e = w
		b = n
		k = h
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aB == 0 {
		i = h
		goto d
	}
	O = h
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	i = O
d:
	if i != 0 {
		j = i
		goto c
	}
	P = -1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch aC + 5 {
	case 0, 5:
		goto w
	default:
		j = P
	}
c:
	return j
a:
	return 0
h:
	Fn13308(m, l0, -2, 8459486)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return -1
j:
	W = base.I64_extend_i32_u(q)
	if o < W {
		goto x
	}
	y = W
y:
	B = base.I32_wrap_i64(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q - B
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae + B
	X = y & 4294967295
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X + aI
	Y = o - X
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = Y
	z = Y
	goto m
x:
	y = o
	goto y
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ag == 0 {
		goto e
	}
	goto l
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK + base.I64_extend_i32_u(c)
	w = e + c
	n = b - c
	x = g
	h = c + k
	goto f
o:
	if uint32(r) < uint32(b) {
		goto z
	}
	f = b
A:
	if f != 0 {
		goto B
	}
C:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak + f
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = al - f
	am = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if am != 0 {
		goto D
	}
	C = 0
E:
	c = f
	g = C
	goto b
z:
	f = r
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, aj, f)
	goto C
D:
	C = -1
	goto E
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ao == 0 {
		O = k
		goto v
	}
	goto q
F:
	if D == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
	ay = Fn13311(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = aA
	g = ay
	goto b
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ap<<1) <= uint32(b) {
		goto F
	}
	goto s
t:
	E = 0
	goto u
G:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = s
	d = s
H:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = 1073741824
	G = b - d
	if uint32(F) <= uint32(G) {
		goto I
	}
	H = G
J:
	t = Fn12017(m, at, e+d, H)
	a = m.M
	if t <= 0 {
		goto K
	}
	u = d + t
	if uint32(u) < uint32(b) {
		d = u
		goto H
	}
	c = u
	g = 0
	goto b
K:
	if t < 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	c = d
	g = 0
	goto b
I:
	H = F
	goto J
L:
	v = *(*int32)(unsafe.Add(a, _consts[33]))
	if v != 6 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	if d != 0 {
		c = d
		g = 0
		goto b
	}
M:
	I = -1
	J = *(*int32)(unsafe.Add(a, _consts[105]))
	if J == 0 {
		goto N
	}
	L = J
O:
	if uint32(v) <= 76 {
		goto P
	}
	N = 0
Q:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[106]))))
	av = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aw = Fn27816(m, au+24457136, av)
	a = m.M
	Fn13308(m, l0, I, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = d
	g = I
	goto b
N:
	K = 25709480
	*(*int32)(unsafe.Add(a, _consts[105])) = K
	L = K
	goto O
P:
	N = v
	goto Q
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aD == 0 {
		goto R
	}
	Q = *(*int32)(unsafe.Add(a, _consts[33]))
	R = *(*int32)(unsafe.Add(a, _consts[105]))
	if R == 0 {
		goto S
	}
	T = R
T:
	if uint32(Q) <= 76 {
		goto U
	}
	U = 0
V:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[106]))))
	aF = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aG = Fn27816(m, aE+24457136, aF)
	a = m.M
	Fn13308(m, l0, -1, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	j = P
	goto c
R:
	return 0
S:
	S = 25709480
	*(*int32)(unsafe.Add(a, _consts[105])) = S
	T = S
	goto T
U:
	U = Q
	goto V
}
func Fn13364(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, G, b, H, j, k, I, l, n, J, o, p, K, q, r, L int32
	var s, t, N, u, v, O, w, x, P, y, z, Q, A, B, R, C int32
	var D, S, T, h, i, U, V, E, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, c, F, ar int32
	var as, at, au, g int32
	var d, av, aw, e int64
	f = 0
	if l0 == f {
		g = f
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		g = f
		goto c
	}
	if l0 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2640)) = d
	av = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(l0)+2640)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(l0)+2648)) = aw
	H = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(l0)+2696)) = H
	j = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if j != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+540))
	if l != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if o != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+548))
	if q != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if s != 0 {
		goto o
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+556))
	if u != 0 {
		goto q
	}
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if w != 0 {
		goto s
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if y != 0 {
		goto u
	}
v:
	A = *(*int32)(unsafe.Add(a, uint32(b)+532))
	if A == 0 {
		goto e
	}
	B = Fn15852(m, A, 8978638, 115)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2656)) = B
	if B != 0 {
		goto e
	}
	h = 786691
	i = 116
f:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8978638, i, 8642310)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 20, h, E, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	Fn15841(m, X, 8978638, 127)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2692))
	Fn15841(m, Z, 8978638, 128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	Fn14339(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2664))
	Fn14339(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	Fn14339(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	Fn14339(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	Fn14339(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2680))
	Fn14339(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	Fn14339(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+2688))
	Fn14339(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = l0 + 2640
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
d:
	F = 0
w:
	if F == 0 {
		g = f
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = base.B2i32(at != 0)
c:
	return g
b:
	h = 524291
	i = 112
	goto f
g:
	k = Fn14343(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2660)) = k
	if k == 0 {
		goto b
	}
	goto h
a:
	return 0
i:
	n = Fn14343(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2664)) = n
	if n == 0 {
		goto b
	}
	goto j
k:
	p = Fn14343(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2668)) = p
	if p == 0 {
		goto b
	}
	goto l
m:
	r = Fn14343(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2672)) = r
	if r == 0 {
		goto b
	}
	goto n
o:
	t = Fn14343(m, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2676)) = t
	if t == 0 {
		goto b
	}
	goto p
q:
	v = Fn14343(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2680)) = v
	if v == 0 {
		goto b
	}
	goto r
s:
	x = Fn14343(m, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2688)) = x
	if x == 0 {
		goto b
	}
	goto t
u:
	z = Fn14343(m, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2684)) = z
	if z == 0 {
		goto b
	}
	goto v
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if C == 0 {
		goto x
	}
	D = Fn15852(m, C, 8978638, 119)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2692)) = D
	if D == 0 {
		h = 786691
		i = 120
		goto f
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+2700)) = T
	F = 1
	goto w
}
func Fn13419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, au, p, Q, B, e, av, q, aw, ax, ay, R, az, i, j, aA int32
	var S, aB, T, n, C, r, aC, aD, aE, s, aF, aG, U, V, aH, W int32
	var aI, aJ, aK, X, aL, D, aM, E, f, aN, aO, d, aP, aQ, aR, F int32
	var aS, aT, aU, aV, aW, aX, G, aY, aZ, a0, Y, a1, Z, a2, aa, a3 int32
	var a4, a5, ab, a6, H, b, a7, t, ac, I, a8, ad, ae, af, ag, ah int32
	var ai, a9, J, ba, bb, aj, bc, ak, K, u, bd, be, bf, v, bg, bh int32
	var L, N, al, bi, bj, bk, O, bl, bm, am, o, w, bn, bo, bp, x int32
	var an, bq, ao, ap, br, aq, bs, bt, P, bu, bv, ar, bw, bx, g, k int32
	var h, l, y, z, A, by, as, at, bz int32
	c = 0
	au = m.G0
	p = au - 16
	m.G0 = p
	if l0 != 0 {
		goto o
	}
	Q = l1 + 216
p:
	B = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	if l0 != 0 {
		goto q
	}
	q = l1
r:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw == 0 {
		goto s
	}
	i = l2 & 4
	if i != 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if X == 0 {
		goto u
	}
	D = X
v:
	if l2&1 == 0 {
		E = c
		f = D
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = aM
	f = D
h:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+672))
	d = Fn16923(m, aN, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = Fn16926(m, d, f, aT, E)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn16946(m, a0, aZ&196608)
	a = m.M
	Y = Fn16911(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if l2&8 == 0 {
		goto i
	}
	if 0 < Y {
		goto i
	}
	Z = 2
	if l2&16 == 0 {
		H = Z
		goto j
	}
	Fn14946(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	H = Z
j:
	b = Fn16920(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	t = 0
	if b == t {
		J = t
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == 0 {
		J = t
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	ad = 1
	ae = ac - ad
	if ae != 0 {
		goto y
	}
	ah = ad
	ai = t
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah | base.B2i32(a9 != 0)
	J = a8
k:
	Fn17028(m, J)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if l2&2 == 0 {
		goto c
	}
	if b == 0 {
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = bb
B:
	if aj <= 0 {
		goto c
	}
	if b == 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = bc
D:
	K = ak - 1
	u = 0
	if b == u {
		v = u
		goto d
	}
	if K < 0 {
		v = u
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd <= K {
		v = u
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be+K<<2)))
	v = bf
d:
	bg = Fn16730(m, v)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg&8192 == 0 {
		goto c
	}
	L = 0
	if b == L {
		O = L
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		O = L
		goto l
	}
	al = N - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(bi != 0) | base.B2i32(N < 3)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+al<<2)))
	O = bk
l:
	Fn17028(m, O)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
c:
	if b == 0 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	am = bm
F:
	if am <= 0 {
		ar = H
		goto m
	}
	o = 0
G:
	w = 0
	if b == w {
		x = w
		goto e
	}
	if o < 0 {
		x = w
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if bn <= o {
		x = w
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+o<<2)))
	x = bp
e:
	an = Fn13670(m, l0, l1, x, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if an == 1 {
		goto H
	}
	Fn14959(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14960(m, 8975150, 1180, 8675564)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 20, an, P, P)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn16528(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = P
	k = f
	h = d
	l = i
b:
	if l == 0 {
		as = g
		at = h
		goto I
	}
	y = g
	z = k
	A = h
f:
	Fn16858(m, z)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	as = y
	at = A
I:
	Fn16925(m, at)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.G0 = p + 16
	return as
o:
	Q = l0 + 1784
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = av
	goto r
s:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8975150, 1104, 8675564)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 20, 179, R, R)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		g = c
		k = c
		h = c
		l = l2 & 4
		goto b
	}
a:
	return 0
t:
	j = Fn16853(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if j == 0 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S == 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aB
L:
	if T <= 0 {
		goto n
	}
	n = c
M:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = 0
	if C == r {
		s = r
		goto g
	}
	if n < 0 {
		s = r
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if aC <= n {
		s = r
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+n<<2)))
	s = aE
g:
	aF = Fn16863(m, j, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto N
	}
	y = c
	z = j
	A = c
	goto f
J:
	y = c
	z = 0
	A = c
	goto f
n:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = Fn16863(m, j, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		E = c
		f = j
		goto h
	}
	y = c
	z = j
	A = c
	goto f
K:
	T = -1
	goto L
N:
	U = n + 1
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if V == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aH
P:
	if U < W {
		n = U
		goto M
	}
	goto n
O:
	W = -1
	goto P
u:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+20))
	D = aL
	goto v
w:
	Fn14959(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn14960(m, 8975150, 1132, 8675564)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 20, 524299, F, F)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = 0
	k = f
	h = F
	l = i
	goto b
x:
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8975150, 1136, 8675564)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 20, 524299, G, G)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = G
	k = f
	h = d
	l = i
	goto b
i:
	if 0 < Y {
		H = 1
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+100))
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8975150, 1154, 8675564)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if uint32(aa) <= 103 {
		goto Q
	}
	ab = 8590004
R:
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	Fn14961(m, 20, 134, 8560947, p)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = 0
	k = f
	h = d
	l = i
	goto b
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[107])))
	ab = a5
	goto R
y:
	af = ae << 2
	if af != 0 {
		goto S
	}
T:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = base.B2i32(ag < 3)
	ai = ag - 1
	goto z
S:
	base.MemoryCopy(m, I, I+4, af)
	goto T
A:
	aj = -1
	goto B
C:
	ak = -1
	goto D
m:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn16528(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	g = ar
	k = f
	h = d
	l = i
	goto b
E:
	am = -1
	goto F
H:
	ao = 1
	ap = o + ao
	if b == 0 {
		goto U
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = br
V:
	if ap < aq {
		o = ap
		goto G
	}
	ar = ao
	goto m
U:
	aq = -1
	goto V
}
func Fn14867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, L, N, O, P, x, y, g, z, h, k, Q, o, R, b, A int32
	var S, e, T, f, U, i, V, j, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, B, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, C, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, d, D, bp, E, p int32
	var bq, l, F, n, q, r, G, H, br, bs, s, t, u, I, bt, bu int32
	var v, bv, bw, J, K, bx, w, by int32
	c = 0
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < c {
		goto i
	}
	O = Fn14808(m, l0, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(z)+132))
	k = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if l3 != 0 {
		b = l3
		A = 0
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = Fn14312(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o != 0 {
		b = o
		A = o
		goto c
	}
	w = 0
d:
	by = m.G0
	m.G0 = by + 32
	return w
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	w = 1
	goto d
c:
	Fn14317(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = Fn14319(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = Fn14319(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = Fn14319(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = Fn14319(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if X != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ai != 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	az = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, ay, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		d = c
		goto b
	}
	aB = Fn14393(m, f, e, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		d = c
		goto b
	}
	aD = Fn14387(m, e, e, f, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		d = c
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aG = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, aF, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		d = c
		goto b
	}
	aI = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, f, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		d = c
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aL = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, aK, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = c
		goto b
	}
	aN = Fn14387(m, f, f, e, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		d = c
		goto b
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aP != 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aT = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, B, aS, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		d = c
		goto b
	}
n:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = Fn14393(m, aV, e, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aZ = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, j, aY, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		d = c
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a2 = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, a1, j, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		d = c
		goto b
	}
	a4 = Fn14394(m, i, i, 2, g)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		d = c
		goto b
	}
	a6 = Fn14393(m, e, i, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		d = c
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a8, f, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = Fn14390(m, C, C, e, g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		d = c
		goto b
	}
	bd = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, j, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		d = c
		goto b
	}
	bf = Fn14394(m, j, e, 3, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		d = c
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = Fn14390(m, e, i, bh, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		d = c
		goto b
	}
	bk = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, f, e, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		d = c
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = Fn14390(m, bm, e, j, g)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = base.B2i32(bn != 0)
b:
	if b != 0 {
		goto o
	}
f:
	Fn14316(m, A)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	w = d
	goto d
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Z = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, Y, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		d = c
		goto b
	}
	ab = Fn14393(m, f, e, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		d = c
		goto b
	}
	ad = Fn14387(m, e, e, f, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = c
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ag = Fn14387(m, f, e, af, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto e
	}
	d = c
	goto b
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ak = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, aj, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	an = Fn14387(m, e, am, f, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		d = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aq = Fn14390(m, i, ap, f, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		d = c
		goto b
	}
	as = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, e, i, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		d = c
		goto b
	}
	au = Fn14393(m, e, f, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		d = c
		goto b
	}
	aw = Fn14387(m, f, e, f, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto e
	}
	d = c
	goto b
m:
	aQ = Fn14344(m, e, B)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto n
	}
	d = c
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if D != 0 {
		goto p
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = bp - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(bq+E<<2)))
	if uint32(p) <= uint32(l) {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = p - l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F - n
	q = 1
	r = (F - q) & 15
	if n&q == 0 {
		s = n
		t = r
		goto h
	}
	G = 1
	H = n - G
	if r != 0 {
		s = H
		t = r - G
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	s = H
	t = 15
h:
	if p == l+q {
		goto g
	}
	u = t
	I = s
q:
	if u == 0 {
		goto r
	}
	v = u - 1
s:
	if v != 0 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	J = 15
u:
	K = I - 2
	if K != 0 {
		u = J
		I = K
		goto q
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D - 1
	goto f
r:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	v = 15
	goto s
t:
	J = v - 1
	goto u
}
func Fn14981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, b, t, u, v, w, x, y, l, z, n, A, B, j, f int32
	var h, g, c, i, d, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, e, o, aa, ab int32
	var p, ac, q, r, ad, ae, af, ag, ah int32
	k = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15839(m, 64, 8978202, 312)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8978202, 338, 8695484)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 524294, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	n = Fn15767(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if n != 0 {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q - r
	if q <= r {
		goto l
	}
e:
	return 0
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	u = Fn15978(m, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto i
	}
	Fn15841(m, b, 8978202, 320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	j = 0
	f = j
	h = j
	g = j
	c = s
	i = k
	d = k
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	switch C {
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
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	default:
		e = d
	}
b:
	c = c + 8
	d = e
	goto c
m:
	if h != 2 {
		goto d
	}
	switch g {
	case 0, 2:
		goto y
	default:
	}
d:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8978202, 435, 8695484)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 6, 193, p, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto k
f:
	e = d + 1
	goto b
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y != 0 {
		e = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto f
w:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W != 0 {
		e = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	goto f
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U != 0 {
		e = d
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	c = c + 8
	i = i + 1
	goto c
u:
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if S != 0 {
		e = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	c = c + 8
	i = i + 1
	goto c
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q != 0 {
		e = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	c = c + 8
	goto c
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O != 0 {
		e = d
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	h = h + 1
	c = c + 8
	goto c
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L != 0 {
		e = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	f = f + 1
	c = c + 8
	goto c
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J != 0 {
		e = d
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	f = f + 1
	c = c + 8
	goto c
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H != 0 {
		e = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	g = g + 1
	c = c + 8
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		e = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	g = g + 1
	c = c + 8
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D != 0 {
		e = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	h = h + 1
	c = c + 8
	goto c
y:
	switch f {
	case 0, 2:
	default:
		goto d
	}
	o = 2
	if base.B2i32(g != o)&base.B2i32(f != o) != 0 {
		goto d
	}
	if i&-3 != 0 {
		goto d
	}
	if d&-3 != 0 {
		goto d
	}
	return b
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, ad, 8978202, 454)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15975(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15841(m, b, 8978202, 457)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15171(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, g9, ha, l, ac, ad, ae, hb, cU, hc, af, v, cV, cW, cX, ag int32
	var cY, cZ, ah, ai, c0, c1, aj, ak, c2, al, am, c3, an, ao, c4, c5 int32
	var c6, c7, c8, c9, da, db, hd, ap, dc, dd, aq, de, ar, as, df, at int32
	var au, dg, av, aw, dh, di, ax, he, hf, dj, hg, h, ay, az, aA, hh int32
	var dk, hi, aB, w, dl, dm, dn, aC, do, dp, aD, aE, dq, dr, aF, aG int32
	var ds, aH, aI, dt, aJ, aK, du, dv, dw, dx, dy, dz, dA, dB, hj, aL int32
	var dC, dD, aM, dE, aN, aO, dF, aP, aQ, dG, aR, aS, dH, dI, aT, hk int32
	var hl, dJ, hm, n, o, aU, aV, aW, hn, dK, ho, aX, x, dL, dM, dN int32
	var aY, dO, dP, aZ, a0, dQ, dR, a1, a2, dS, a3, a4, dT, a5, a6, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, hp, a7, d2, d3, a8, d4, a9, ba, d5 int32
	var bb, bc, d6, bd, be, d7, d8, bf, hq, hr, d9, hs, ht, i, hu, bg int32
	var ea, hv, b, eb, ec, hw, c, hx, ed, p, bh, bi, bj, hy, ee, hz int32
	var bk, y, ef, eg, eh, bl, ei, ej, bm, bn, ek, el, bo, bp, em, bq int32
	var br, en, bs, bt, eo, ep, eq, er, es, et, eu, ev, hA, bu, ew, ex int32
	var bv, ey, bw, bx, ez, by, bz, eA, bA, bB, eB, eC, e, bC, eD, eE int32
	var hB, eF, hC, eG, hD, eH, hE, eI, hF, eJ, hG, eK, hH, eL, hI, eM int32
	var hJ, eN, hK, eO, hL, eP, hM, eQ, hN, eR, hO, eS, hP, eT, hQ, eU int32
	var hR, eV, hS, hT, eW, eX, bD, eY, hU, z, j, hV, bE, bF, bG, hW int32
	var eZ, hX, bH, A, e0, e1, e2, bI, e3, e4, bJ, bK, e5, e6, bL, bM int32
	var e7, bN, bO, e8, bP, bQ, e9, fa, fb, fc, fd, fe, ff, fg, hY, bR int32
	var fh, fi, bS, fj, bT, bU, fk, bV, bW, fl, bX, bY, fm, fn, bZ, hZ int32
	var h0, h1, h2, q, b0, b1, b2, h3, fo, h4, b3, B, fp, fq, fr, b4 int32
	var fs, ft, b5, b6, fu, fv, b7, b8, fw, b9, ca, fx, cb, cc, fy, fz int32
	var fA, fB, fC, fD, fE, fF, h5, cd, fG, fH, ce, fI, cf, cg, fJ, ch int32
	var ci, fK, cj, ck, fL, fM, C, D, cl, fN, fO, fP, h6, h7, cm, fQ int32
	var fR, h8, h9, ia, fS, fT, ib, ic, id, fU, ie, cn, ig, fV, E, F int32
	var co, ih, fW, cp, fX, cq, ii, ij, ik, r, cr, cs, ct, il, fY, im int32
	var cu, G, fZ, f0, f1, cv, f2, f3, cw, cx, f4, f5, cy, cz, f6, cA int32
	var cB, f7, cC, cD, f8, f9, ga, gb, gc, gd, ge, gf, in, cE, gg, gh int32
	var cF, gi, cG, cH, gj, cI, cJ, gk, cK, cL, gl, gm, cM, io, ip, iq int32
	var ir, d, cN, H, is, it, gn, iu, iv, iw, gp, ix, cO, gq, iy, iz int32
	var iA, I, iB int32
	var gr, k, cP, gs, s, gt, t, gu, gv, J, gw, gx, K, gy, gz, L int64
	var gA, gB, N, gC, gD, O, gE, gF, P, gG, gH, Q, gI, gJ, R, gK int64
	var gL, S, gM, gN, T, gO, gP, U, gQ, gR, V, gS, gT, W, gU, gV int64
	var X, gW, gX, cQ, gY, f, cR, u, gZ, g0, g1, Y, cS, g2, g3, g4 int64
	var Z, g5, aa, g6, g7, ab, g8, cT, iC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ
	_, _, _ = hR, hS, hT
	g = 0
	g9 = m.G0
	m.G0 = g9 - 32
	ha = m.G0
	if ha < g {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = ad - 1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if hb&4 != 0 {
		goto s
	}
	if ad == 0 {
		goto t
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(hd+ae<<2)))
	dc = 0
	dd = 16
	aq = int32(uint32(ap) >> (uint(dd) % 32))
	if aq != 0 {
		goto u
	}
	de = dc
v:
	if aq != 0 {
		goto w
	}
	ar = ap
x:
	as = int32(uint32(ar) >> 8)
	if as != 0 {
		goto y
	}
	df = 0
z:
	if as != 0 {
		goto A
	}
	at = ar
B:
	au = int32(uint32(at) >> 4)
	if au != 0 {
		goto C
	}
	dg = 0
D:
	if au != 0 {
		goto E
	}
	av = at
F:
	aw = int32(uint32(av) >> 2)
	if aw != 0 {
		goto G
	}
	dh = 0
H:
	if aw != 0 {
		goto I
	}
	di = av
J:
	ax = ae<<5 | base.B2i32(ap != dc) | de | df | dg | dh + base.B2i32(1 < uint32(di))
f:
	if 10001 <= ax {
		goto K
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto g
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = az - 1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if hh&4 != 0 {
		goto L
	}
	if az == 0 {
		goto M
	}
	hj = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(hj+aA<<2)))
	dC = 0
	dD = 16
	aM = int32(uint32(aL) >> (uint(dD) % 32))
	if aM != 0 {
		goto N
	}
	dE = dC
O:
	if aM != 0 {
		goto P
	}
	aN = aL
Q:
	aO = int32(uint32(aN) >> 8)
	if aO != 0 {
		goto R
	}
	dF = 0
S:
	if aO != 0 {
		goto T
	}
	aP = aN
U:
	aQ = int32(uint32(aP) >> 4)
	if aQ != 0 {
		goto V
	}
	dG = 0
W:
	if aQ != 0 {
		goto X
	}
	aR = aP
Y:
	aS = int32(uint32(aR) >> 2)
	if aS != 0 {
		goto Z
	}
	dH = 0
aa:
	if aS != 0 {
		goto ab
	}
	dI = aR
ac:
	aT = aA<<5 | base.B2i32(aL != dC) | dE | dF | dG | dH + base.B2i32(1 < uint32(dI))
h:
	if aT < 10001 {
		goto g
	}
	Fn14959(m)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	Fn14960(m, 8972880, 283, 8407407)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dJ = 0
	Fn14961(m, 5, 130, dJ, dJ)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	I = 0
d:
	iB = m.G0
	m.G0 = iB + 32
	return I
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < cU {
		goto ad
	}
	da = ac
ae:
	if ad != 0 {
		goto af
	}
	db = 0
ag:
	ax = db
	goto f
ad:
	hc = *(*int32)(unsafe.Add(a, uint32(l)))
	af = hc
	v = ae
	cV = ac
	cW = cU
	cX = ac
ah:
	if v != 0 {
		goto ai
	}
	ag = -1
aj:
	cY = 0
	cZ = 16
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	ai = int32(uint32(ah) >> (uint(cZ) % 32))
	if ai != 0 {
		goto ak
	}
	c0 = cY
al:
	c1 = 0
	if ai != 0 {
		goto am
	}
	aj = ah
an:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto ao
	}
	c2 = c1
ap:
	if ak != 0 {
		goto aq
	}
	al = aj
ar:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto as
	}
	c3 = 0
at:
	if am != 0 {
		goto au
	}
	an = al
av:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto aw
	}
	c4 = 0
ax:
	if ao != 0 {
		goto ay
	}
	c5 = an
az:
	if v != 0 {
		goto aA
	}
	c6 = c0 | base.B2i32(ah != c1) | c2 | c3 | c4 + base.B2i32(1 < uint32(c5))
aB:
	c7 = (ag^-1)&32 + cV + c6
	c8 = 1
	c9 = cW - c8
	if c9 != 0 {
		af = af + 4
		v = v - c8
		cV = c7
		cW = c9
		cX = ag
		goto ah
	}
	da = c7
	goto ae
ai:
	ag = cX
	goto aj
ak:
	c0 = cZ
	goto al
am:
	aj = ai
	goto an
ao:
	c2 = 8
	goto ap
aq:
	al = ak
	goto ar
as:
	c3 = 4
	goto at
au:
	an = am
	goto av
aw:
	c4 = 2
	goto ax
ay:
	c5 = ao
	goto az
aA:
	c6 = cY
	goto aB
af:
	db = da
	goto ag
t:
	ax = 0
	goto f
u:
	de = dd
	goto v
w:
	ar = aq
	goto x
y:
	df = 8
	goto z
A:
	at = as
	goto B
C:
	dg = 4
	goto D
E:
	av = au
	goto F
G:
	dh = 2
	goto H
I:
	di = aw
	goto J
K:
	Fn14959(m)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn14960(m, 8972880, 277, 8407407)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	dj = 0
	Fn14961(m, 5, 103, dj, dj)
	a = m.M
	hg = m.ExcPending
	if hg == 0 {
		I = 0
		goto d
	}
a:
	return 0
g:
	n = l0 + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = aV - 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if hn&4 != 0 {
		goto aC
	}
	if aV == 0 {
		goto aD
	}
	hp = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(hp+aW<<2)))
	d2 = 0
	d3 = 16
	a8 = int32(uint32(a7) >> (uint(d3) % 32))
	if a8 != 0 {
		goto aE
	}
	d4 = d2
aF:
	if a8 != 0 {
		goto aG
	}
	a9 = a7
aH:
	ba = int32(uint32(a9) >> 8)
	if ba != 0 {
		goto aI
	}
	d5 = 0
aJ:
	if ba != 0 {
		goto aK
	}
	bb = a9
aL:
	bc = int32(uint32(bb) >> 4)
	if bc != 0 {
		goto aM
	}
	d6 = 0
aN:
	if bc != 0 {
		goto aO
	}
	bd = bb
aP:
	be = int32(uint32(bd) >> 2)
	if be != 0 {
		goto aQ
	}
	d7 = 0
aR:
	if be != 0 {
		goto aS
	}
	d8 = bd
aT:
	bf = aW<<5 | base.B2i32(a7 != d2) | d4 | d5 | d6 | d7 + base.B2i32(1 < uint32(d8))
i:
	if bf <= 511 {
		goto aU
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	i = Fn14312(m, ht)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if i == 0 {
		cN = g
		H = g
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bg == 0 {
		goto aV
	}
	b = bg
aW:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if eb != 0 {
		c = eb
		goto k
	}
	ec = Fn14340(m)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if ec != 0 {
		c = ec
		goto k
	}
	d = 0
b:
	cN = b
	H = d
j:
	Fn14959(m)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	Fn14960(m, 8972880, 380, 8407407)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	gn = 0
	Fn14961(m, 5, 524291, gn, gn)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if iv != H {
		goto aX
	}
aY:
	cO = cN
	gq = g
aZ:
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if iy != cO {
		goto a0
	}
l:
	Fn14316(m, i)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	I = gq
	goto d
L:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < dk {
		goto a1
	}
	dA = ay
a2:
	if az != 0 {
		goto a3
	}
	dB = 0
a4:
	aT = dB
	goto h
a1:
	hi = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = hi
	w = aA
	dl = ay
	dm = dk
	dn = ay
a5:
	if w != 0 {
		goto a6
	}
	aC = -1
a7:
	do = 0
	dp = 16
	aD = *(*int32)(unsafe.Add(a, uint32(aB)))
	aE = int32(uint32(aD) >> (uint(dp) % 32))
	if aE != 0 {
		goto a8
	}
	dq = do
a9:
	dr = 0
	if aE != 0 {
		goto ba
	}
	aF = aD
bb:
	aG = int32(uint32(aF) >> 8)
	if aG != 0 {
		goto bc
	}
	ds = dr
bd:
	if aG != 0 {
		goto be
	}
	aH = aF
bf:
	aI = int32(uint32(aH) >> 4)
	if aI != 0 {
		goto bg
	}
	dt = 0
bh:
	if aI != 0 {
		goto bi
	}
	aJ = aH
bj:
	aK = int32(uint32(aJ) >> 2)
	if aK != 0 {
		goto bk
	}
	du = 0
bl:
	if aK != 0 {
		goto bm
	}
	dv = aJ
bn:
	if w != 0 {
		goto bo
	}
	dw = dq | base.B2i32(aD != dr) | ds | dt | du + base.B2i32(1 < uint32(dv))
bp:
	dx = (aC^-1)&32 + dl + dw
	dy = 1
	dz = dm - dy
	if dz != 0 {
		aB = aB + 4
		w = w - dy
		dl = dx
		dm = dz
		dn = aC
		goto a5
	}
	dA = dx
	goto a2
a6:
	aC = dn
	goto a7
a8:
	dq = dp
	goto a9
ba:
	aF = aE
	goto bb
bc:
	ds = 8
	goto bd
be:
	aH = aG
	goto bf
bg:
	dt = 4
	goto bh
bi:
	aJ = aI
	goto bj
bk:
	du = 2
	goto bl
bm:
	dv = aK
	goto bn
bo:
	dw = do
	goto bp
a3:
	dB = dA
	goto a4
M:
	aT = 0
	goto h
N:
	dE = dD
	goto O
P:
	aN = aM
	goto Q
R:
	dF = 8
	goto S
T:
	aP = aO
	goto U
V:
	dG = 4
	goto W
X:
	aR = aQ
	goto Y
Z:
	dH = 2
	goto aa
ab:
	dI = aS
	goto ac
aC:
	dK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < dK {
		goto bq
	}
	d0 = aU
br:
	if aV != 0 {
		goto bs
	}
	d1 = 0
bt:
	bf = d1
	goto i
bq:
	ho = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = ho
	x = aW
	dL = aU
	dM = dK
	dN = aU
bu:
	if x != 0 {
		goto bv
	}
	aY = -1
bw:
	dO = 0
	dP = 16
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	a0 = int32(uint32(aZ) >> (uint(dP) % 32))
	if a0 != 0 {
		goto bx
	}
	dQ = dO
by:
	dR = 0
	if a0 != 0 {
		goto bz
	}
	a1 = aZ
bA:
	a2 = int32(uint32(a1) >> 8)
	if a2 != 0 {
		goto bB
	}
	dS = dR
bC:
	if a2 != 0 {
		goto bD
	}
	a3 = a1
bE:
	a4 = int32(uint32(a3) >> 4)
	if a4 != 0 {
		goto bF
	}
	dT = 0
bG:
	if a4 != 0 {
		goto bH
	}
	a5 = a3
bI:
	a6 = int32(uint32(a5) >> 2)
	if a6 != 0 {
		goto bJ
	}
	dU = 0
bK:
	if a6 != 0 {
		goto bL
	}
	dV = a5
bM:
	if x != 0 {
		goto bN
	}
	dW = dQ | base.B2i32(aZ != dR) | dS | dT | dU + base.B2i32(1 < uint32(dV))
bO:
	dX = (aY^-1)&32 + dL + dW
	dY = 1
	dZ = dM - dY
	if dZ != 0 {
		aX = aX + 4
		x = x - dY
		dL = dX
		dM = dZ
		dN = aY
		goto bu
	}
	d0 = dX
	goto br
bv:
	aY = dN
	goto bw
bx:
	dQ = dP
	goto by
bz:
	a1 = a0
	goto bA
bB:
	dS = 8
	goto bC
bD:
	a3 = a2
	goto bE
bF:
	dT = 4
	goto bG
bH:
	a5 = a4
	goto bI
bJ:
	dU = 2
	goto bK
bL:
	dV = a6
	goto bM
bN:
	dW = dO
	goto bO
bs:
	d1 = d0
	goto bt
aD:
	bf = 0
	goto i
aE:
	d4 = d3
	goto aF
aG:
	a9 = a8
	goto aH
aI:
	d5 = 8
	goto aJ
aK:
	bb = ba
	goto aL
aM:
	d6 = 4
	goto aN
aO:
	bd = bc
	goto aP
aQ:
	d7 = 2
	goto aR
aS:
	d8 = be
	goto aT
aU:
	Fn14959(m)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	Fn14960(m, 8972880, 288, 8407407)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	d9 = 0
	Fn14961(m, 5, 126, d9, d9)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	I = 0
	goto d
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	gp = 1
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ix + gp
	cO = b
	gq = gp
	goto aZ
aV:
	ea = Fn14341(m)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if ea == 0 {
		cN = g
		H = g
		goto j
	}
	b = ea
	goto aW
k:
	if bg != 0 {
		goto c
	}
	if l0 == 0 {
		goto bQ
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ed = hx
bR:
	if ed != 0 {
		goto bS
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h2 == 0 {
		goto bT
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ij = Fn15710(m, ii, n, 1, 0)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij == 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cr = 0
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ct = cs - 1
	il = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if il&4 != 0 {
		goto bU
	}
	if cs == 0 {
		goto bV
	}
	in = *(*int32)(unsafe.Add(a, uint32(r)))
	cE = *(*int32)(unsafe.Add(a, uint32(in+ct<<2)))
	gg = 0
	gh = 16
	cF = int32(uint32(cE) >> (uint(gh) % 32))
	if cF != 0 {
		goto bW
	}
	gi = gg
bX:
	if cF != 0 {
		goto bY
	}
	cG = cE
bZ:
	cH = int32(uint32(cG) >> 8)
	if cH != 0 {
		goto b0
	}
	gj = 0
b1:
	if cH != 0 {
		goto b2
	}
	cI = cG
b3:
	cJ = int32(uint32(cI) >> 4)
	if cJ != 0 {
		goto b4
	}
	gk = 0
b5:
	if cJ != 0 {
		goto b6
	}
	cK = cI
b7:
	cL = int32(uint32(cK) >> 2)
	if cL != 0 {
		goto b8
	}
	gl = 0
b9:
	if cL != 0 {
		goto ca
	}
	gm = cK
cb:
	cM = ct<<5 | base.B2i32(cE != gg) | gi | gj | gk | gl + base.B2i32(1 < uint32(gm))
m:
	io = Fn15685(m, i, n, cM, 80, b)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if io == 0 {
		d = c
		goto b
	}
c:
	iq = Fn15168(m, i, l0, b, c)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if iq != 0 {
		goto bP
	}
	d = c
	goto b
bQ:
	ed = 0
	goto bR
bS:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bj = bi - 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if hy&4 != 0 {
		goto cc
	}
	if bi == 0 {
		goto cd
	}
	hA = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, uint32(hA+bj<<2)))
	ew = 0
	ex = 16
	bv = int32(uint32(bu) >> (uint(ex) % 32))
	if bv != 0 {
		goto ce
	}
	ey = ew
cf:
	if bv != 0 {
		goto cg
	}
	bw = bu
ch:
	bx = int32(uint32(bw) >> 8)
	if bx != 0 {
		goto ci
	}
	ez = 0
cj:
	if bx != 0 {
		goto ck
	}
	by = bw
cl:
	bz = int32(uint32(by) >> 4)
	if bz != 0 {
		goto cm
	}
	eA = 0
cn:
	if bz != 0 {
		goto co
	}
	bA = by
cp:
	bB = int32(uint32(bA) >> 2)
	if bB != 0 {
		goto cq
	}
	eB = 0
cr:
	if bB != 0 {
		goto cs
	}
	eC = bA
ct:
	e = bj<<5 | base.B2i32(bu != ew) | ey | ez | eA | eB + base.B2i32(1 < uint32(eC))
n:
	bC = base.I32_rotl(e-2048, int32(23))
	if base.B2i32(uint32(bC) <= 26)&(int32(base.Ui32(int32(67115285))>>(uint(bC)%32))&1) == 0 {
		goto cu
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[108]))))
	z = hU
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		d = c
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bG = bF - 1
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if hW&4 != 0 {
		goto cv
	}
	if bF == 0 {
		goto cw
	}
	hY = *(*int32)(unsafe.Add(a, uint32(j)))
	bR = *(*int32)(unsafe.Add(a, uint32(hY+bG<<2)))
	fh = 0
	fi = 16
	bS = int32(uint32(bR) >> (uint(fi) % 32))
	if bS != 0 {
		goto cx
	}
	fj = fh
cy:
	if bS != 0 {
		goto cz
	}
	bT = bR
cA:
	bU = int32(uint32(bT) >> 8)
	if bU != 0 {
		goto cB
	}
	fk = 0
cC:
	if bU != 0 {
		goto cD
	}
	bV = bT
cE:
	bW = int32(uint32(bV) >> 4)
	if bW != 0 {
		goto cF
	}
	fl = 0
cG:
	if bW != 0 {
		goto cH
	}
	bX = bV
cI:
	bY = int32(uint32(bX) >> 2)
	if bY != 0 {
		goto cJ
	}
	fm = 0
cK:
	if bY != 0 {
		goto cL
	}
	fn = bX
cM:
	bZ = bG<<5 | base.B2i32(bR != fh) | fj | fk | fl | fm + base.B2i32(1 < uint32(fn))
o:
	if bZ < hV {
		d = c
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h0 = Fn15685(m, i, n, hZ, z&65535, b)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if h0 != 0 {
		goto c
	}
	d = c
	goto b
cc:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < ee {
		goto cN
	}
	eu = bh
cO:
	if bi != 0 {
		goto cP
	}
	ev = 0
cQ:
	e = ev
	goto n
cN:
	hz = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = hz
	y = bj
	ef = bh
	eg = ee
	eh = bh
cR:
	if y != 0 {
		goto cS
	}
	bl = -1
cT:
	ei = 0
	ej = 16
	bm = *(*int32)(unsafe.Add(a, uint32(bk)))
	bn = int32(uint32(bm) >> (uint(ej) % 32))
	if bn != 0 {
		goto cU
	}
	ek = ei
cV:
	el = 0
	if bn != 0 {
		goto cW
	}
	bo = bm
cX:
	bp = int32(uint32(bo) >> 8)
	if bp != 0 {
		goto cY
	}
	em = el
cZ:
	if bp != 0 {
		goto c0
	}
	bq = bo
c1:
	br = int32(uint32(bq) >> 4)
	if br != 0 {
		goto c2
	}
	en = 0
c3:
	if br != 0 {
		goto c4
	}
	bs = bq
c5:
	bt = int32(uint32(bs) >> 2)
	if bt != 0 {
		goto c6
	}
	eo = 0
c7:
	if bt != 0 {
		goto c8
	}
	ep = bs
c9:
	if y != 0 {
		goto da
	}
	eq = ek | base.B2i32(bm != el) | em | en | eo + base.B2i32(1 < uint32(ep))
db:
	er = (bl^-1)&32 + ef + eq
	es = 1
	et = eg - es
	if et != 0 {
		bk = bk + 4
		y = y - es
		ef = er
		eg = et
		eh = bl
		goto cR
	}
	eu = er
	goto cO
cS:
	bl = eh
	goto cT
cU:
	ek = ej
	goto cV
cW:
	bo = bn
	goto cX
cY:
	em = 8
	goto cZ
c0:
	bq = bp
	goto c1
c2:
	en = 4
	goto c3
c4:
	bs = br
	goto c5
c6:
	eo = 2
	goto c7
c8:
	ep = bt
	goto c9
da:
	eq = ei
	goto db
cP:
	ev = eu
	goto cQ
cd:
	e = 0
	goto n
ce:
	ey = ex
	goto cf
cg:
	bw = bv
	goto ch
ci:
	ez = 8
	goto cj
ck:
	by = bx
	goto cl
cm:
	eA = 4
	goto cn
co:
	bA = bz
	goto cp
cq:
	eB = 2
	goto cr
cs:
	eC = bB
	goto ct
cu:
	if 687736 < e {
		z = 1200
		goto e
	}
	if e < 8 {
		z = 0
		goto e
	}
	gr = base.I64_extend_i32_u(e) * 181704
	k = gr
	eD = 0
dc:
	eE = eD + 262144
	cP = int64(uint64(k) >> 1)
	if 1048575 < uint64(k) {
		k = cP
		eD = eE
		goto dc
	}
	hB = base.B2i32(741455 < uint64(k))
	if 741455 < uint64(k) {
		goto dd
	}
	eF = 0
de:
	if 741455 < uint64(k) {
		goto df
	}
	gs = 18
dg:
	s = int64(uint64(cP*cP) >> (uint(gs) % 64))
	hC = base.B2i32(370727 < uint64(s))
	if 370727 < uint64(s) {
		goto dh
	}
	eG = 0
di:
	if 370727 < uint64(s) {
		goto dj
	}
	gt = 18
dk:
	t = int64(uint64(s*s) >> (uint(gt) % 64))
	hD = base.B2i32(370727 < uint64(t))
	if 370727 < uint64(t) {
		goto dl
	}
	eH = 0
dm:
	if 370727 < uint64(t) {
		goto dn
	}
	gu = 18
do:
	gv = int64(uint64(t*t) >> (uint(gu) % 64))
	J = gv * gv
	hE = base.B2i32(137438953471 < uint64(J))
	if 137438953471 < uint64(J) {
		goto dp
	}
	eI = 0
dq:
	if 137438953471 < uint64(J) {
		goto dr
	}
	gw = 18
ds:
	gx = int64(uint64(J) >> (uint(gw) % 64))
	K = gx * gx
	hF = base.B2i32(137438953471 < uint64(K))
	if 137438953471 < uint64(K) {
		goto dt
	}
	eJ = 0
du:
	if 137438953471 < uint64(K) {
		goto dv
	}
	gy = 18
dw:
	gz = int64(uint64(K) >> (uint(gy) % 64))
	L = gz * gz
	hG = base.B2i32(137438953471 < uint64(L))
	if 137438953471 < uint64(L) {
		goto dx
	}
	eK = 0
dy:
	if 137438953471 < uint64(L) {
		goto dz
	}
	gA = 18
dA:
	gB = int64(uint64(L) >> (uint(gA) % 64))
	N = gB * gB
	hH = base.B2i32(137438953471 < uint64(N))
	if 137438953471 < uint64(N) {
		goto dB
	}
	eL = 0
dC:
	if 137438953471 < uint64(N) {
		goto dD
	}
	gC = 18
dE:
	gD = int64(uint64(N) >> (uint(gC) % 64))
	O = gD * gD
	hI = base.B2i32(137438953471 < uint64(O))
	if 137438953471 < uint64(O) {
		goto dF
	}
	eM = 0
dG:
	if 137438953471 < uint64(O) {
		goto dH
	}
	gE = 18
dI:
	gF = int64(uint64(O) >> (uint(gE) % 64))
	P = gF * gF
	hJ = base.B2i32(137438953471 < uint64(P))
	if 137438953471 < uint64(P) {
		goto dJ
	}
	eN = 0
dK:
	if 137438953471 < uint64(P) {
		goto dL
	}
	gG = 18
dM:
	gH = int64(uint64(P) >> (uint(gG) % 64))
	Q = gH * gH
	hK = base.B2i32(137438953471 < uint64(Q))
	if 137438953471 < uint64(Q) {
		goto dN
	}
	eO = 0
dO:
	if 137438953471 < uint64(Q) {
		goto dP
	}
	gI = 18
dQ:
	gJ = int64(uint64(Q) >> (uint(gI) % 64))
	R = gJ * gJ
	hL = base.B2i32(137438953471 < uint64(R))
	if 137438953471 < uint64(R) {
		goto dR
	}
	eP = 0
dS:
	if 137438953471 < uint64(R) {
		goto dT
	}
	gK = 18
dU:
	gL = int64(uint64(R) >> (uint(gK) % 64))
	S = gL * gL
	hM = base.B2i32(137438953471 < uint64(S))
	if 137438953471 < uint64(S) {
		goto dV
	}
	eQ = 0
dW:
	if 137438953471 < uint64(S) {
		goto dX
	}
	gM = 18
dY:
	gN = int64(uint64(S) >> (uint(gM) % 64))
	T = gN * gN
	hN = base.B2i32(137438953471 < uint64(T))
	if 137438953471 < uint64(T) {
		goto dZ
	}
	eR = 0
d0:
	if 137438953471 < uint64(T) {
		goto d1
	}
	gO = 18
d2:
	gP = int64(uint64(T) >> (uint(gO) % 64))
	U = gP * gP
	hO = base.B2i32(137438953471 < uint64(U))
	if 137438953471 < uint64(U) {
		goto d3
	}
	eS = 0
d4:
	if 137438953471 < uint64(U) {
		goto d5
	}
	gQ = 18
d6:
	gR = int64(uint64(U) >> (uint(gQ) % 64))
	V = gR * gR
	hP = base.B2i32(137438953471 < uint64(V))
	if 137438953471 < uint64(V) {
		goto d7
	}
	eT = 0
d8:
	if 137438953471 < uint64(V) {
		goto d9
	}
	gS = 18
ea:
	gT = int64(uint64(V) >> (uint(gS) % 64))
	W = gT * gT
	hQ = base.B2i32(137438953471 < uint64(W))
	if 137438953471 < uint64(W) {
		goto eb
	}
	eU = 0
ec:
	if 137438953471 < uint64(W) {
		goto ed
	}
	gU = 18
ee:
	gV = int64(uint64(W) >> (uint(gU) % 64))
	X = gV * gV
	hR = base.B2i32(137438953471 < uint64(X))
	if 137438953471 < uint64(X) {
		goto ef
	}
	eV = 0
eg:
	if 137438953471 < uint64(X) {
		goto eh
	}
	gW = 18
ei:
	gX = int64(uint64(X) >> (uint(gW) % 64))
	cQ = 18
	gY = base.I64_div_u_s(base.I64_extend_i32_u(eE|(eF|eG|eH|eI|eJ|eK)+eL+eM+eN+eO+eP+eQ+eR+eS+eT+eU+eV+base.B2i32(137438953471 < uint64(gX*gX)))<<(uint(cQ)%64), int64(378193))
	f = 63
	cR = 0
	u = int64(uint64(int64(uint64(gY*gr)>>(uint(cQ)%64))*gY) >> (uint(cQ) % 64))
ej:
	gZ = 1
	g0 = cR << (uint(gZ) % 64)
	g1 = g0 | gZ
	Y = cR * g1 * 6
	hS = base.B2i32(uint64(Y) < uint64(int64(uint64(u)>>(uint(f)%64))))
	if uint64(Y) < uint64(int64(uint64(u)>>(uint(f)%64))) {
		goto ek
	}
	cS = g0
el:
	g2 = 1
	g3 = cS << (uint(g2) % 64)
	g4 = g3 | g2
	Z = cS * g4 * 6
	g5 = -1
	aa = f - 3
	g6 = 0
	if uint64(Y) < uint64(int64(uint64(u)>>(uint(f)%64))) {
		goto em
	}
	g7 = g6
en:
	ab = g7 + u
	hT = base.B2i32(uint64(Z) < uint64(int64(uint64(ab)>>(uint(aa)%64))))
	if uint64(Z) < uint64(int64(uint64(ab)>>(uint(aa)%64))) {
		goto eo
	}
	g8 = g6
ep:
	if uint64(Z) < uint64(int64(uint64(ab)>>(uint(aa)%64))) {
		goto eq
	}
	cT = g3
er:
	if 5 < f {
		f = f - 6
		cR = cT
		u = g8 + ab
		goto ej
	}
	iC = base.I64_div_u_s(int64(uint64(cT*2064801792)>>18)-1229455, int64(181704))
	eW = (base.I32_wrap_i64(iC) + 4) & 65528
	if uint32(e) < 15361 {
		goto es
	}
	eX = 1200
et:
	if uint32(e) < 7681 {
		goto eu
	}
	bD = eX
ev:
	if uint32(eW) < uint32(bD) {
		goto ew
	}
	eY = bD
ex:
	z = eY
	goto e
dd:
	eF = 131072
	goto de
df:
	gs = 19
	goto dg
dh:
	eG = 65536
	goto di
dj:
	gt = 19
	goto dk
dl:
	eH = 32768
	goto dm
dn:
	gu = 19
	goto do
dp:
	eI = 16384
	goto dq
dr:
	gw = 19
	goto ds
dt:
	eJ = 8192
	goto du
dv:
	gy = 19
	goto dw
dx:
	eK = 4096
	goto dy
dz:
	gA = 19
	goto dA
dB:
	eL = 2048
	goto dC
dD:
	gC = 19
	goto dE
dF:
	eM = 1024
	goto dG
dH:
	gE = 19
	goto dI
dJ:
	eN = 512
	goto dK
dL:
	gG = 19
	goto dM
dN:
	eO = 256
	goto dO
dP:
	gI = 19
	goto dQ
dR:
	eP = 128
	goto dS
dT:
	gK = 19
	goto dU
dV:
	eQ = 64
	goto dW
dX:
	gM = 19
	goto dY
dZ:
	eR = 32
	goto d0
d1:
	gO = 19
	goto d2
d3:
	eS = 16
	goto d4
d5:
	gQ = 19
	goto d6
d7:
	eT = 8
	goto d8
d9:
	gS = 19
	goto ea
eb:
	eU = 4
	goto ec
ed:
	gU = 19
	goto ee
ef:
	eV = 2
	goto eg
eh:
	gW = 19
	goto ei
ek:
	cS = g1
	goto el
em:
	g7 = (Y ^ g5) << (uint(f) % 64)
	goto en
eo:
	g8 = (Z ^ g5) << (uint(aa) % 64)
	goto ep
eq:
	cT = g4
	goto er
es:
	eX = 256
	goto et
eu:
	bD = 192
	goto ev
ew:
	eY = eW
	goto ex
cv:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < eZ {
		goto ey
	}
	ff = bE
ez:
	if bF != 0 {
		goto eA
	}
	fg = 0
eB:
	bZ = fg
	goto o
ey:
	hX = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = hX
	A = bG
	e0 = bE
	e1 = eZ
	e2 = bE
eC:
	if A != 0 {
		goto eD
	}
	bI = -1
eE:
	e3 = 0
	e4 = 16
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	bK = int32(uint32(bJ) >> (uint(e4) % 32))
	if bK != 0 {
		goto eF
	}
	e5 = e3
eG:
	e6 = 0
	if bK != 0 {
		goto eH
	}
	bL = bJ
eI:
	bM = int32(uint32(bL) >> 8)
	if bM != 0 {
		goto eJ
	}
	e7 = e6
eK:
	if bM != 0 {
		goto eL
	}
	bN = bL
eM:
	bO = int32(uint32(bN) >> 4)
	if bO != 0 {
		goto eN
	}
	e8 = 0
eO:
	if bO != 0 {
		goto eP
	}
	bP = bN
eQ:
	bQ = int32(uint32(bP) >> 2)
	if bQ != 0 {
		goto eR
	}
	e9 = 0
eS:
	if bQ != 0 {
		goto eT
	}
	fa = bP
eU:
	if A != 0 {
		goto eV
	}
	fb = e5 | base.B2i32(bJ != e6) | e7 | e8 | e9 + base.B2i32(1 < uint32(fa))
eW:
	fc = (bI^-1)&32 + e0 + fb
	fd = 1
	fe = e1 - fd
	if fe != 0 {
		bH = bH + 4
		A = A - fd
		e0 = fc
		e1 = fe
		e2 = bI
		goto eC
	}
	ff = fc
	goto ez
eD:
	bI = e2
	goto eE
eF:
	e5 = e4
	goto eG
eH:
	bL = bK
	goto eI
eJ:
	e7 = 8
	goto eK
eL:
	bN = bM
	goto eM
eN:
	e8 = 4
	goto eO
eP:
	bP = bO
	goto eQ
eR:
	e9 = 2
	goto eS
eT:
	fa = bQ
	goto eU
eV:
	fb = e3
	goto eW
eA:
	fg = ff
	goto eB
cw:
	bZ = 0
	goto o
cx:
	fj = fi
	goto cy
cz:
	bT = bS
	goto cA
cB:
	fk = 8
	goto cC
cD:
	bV = bU
	goto cE
cF:
	fl = 4
	goto cG
cH:
	bX = bW
	goto cI
cJ:
	fm = 2
	goto cK
cL:
	fn = bY
	goto cM
bT:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = b1 - 1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if h3&4 != 0 {
		goto eX
	}
	if b1 == 0 {
		goto eY
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(q)))
	cd = *(*int32)(unsafe.Add(a, uint32(h5+b2<<2)))
	fG = 0
	fH = 16
	ce = int32(uint32(cd) >> (uint(fH) % 32))
	if ce != 0 {
		goto eZ
	}
	fI = fG
e0:
	if ce != 0 {
		goto e1
	}
	cf = cd
e2:
	cg = int32(uint32(cf) >> 8)
	if cg != 0 {
		goto e3
	}
	fJ = 0
e4:
	if cg != 0 {
		goto e5
	}
	ch = cf
e6:
	ci = int32(uint32(ch) >> 4)
	if ci != 0 {
		goto e7
	}
	fK = 0
e8:
	if ci != 0 {
		goto e9
	}
	cj = ch
fa:
	ck = int32(uint32(cj) >> 2)
	if ck != 0 {
		goto fb
	}
	fL = 0
fc:
	if ck != 0 {
		goto fd
	}
	fM = cj
fe:
	C = b2<<5 | base.B2i32(cd != fG) | fI | fJ | fK | fL + base.B2i32(1 < uint32(fM))
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if C <= D {
		d = c
		goto b
	}
	cl = C - 2
	if D < cl {
		goto ff
	}
	fN = cl
fg:
	if D != 0 {
		goto fh
	}
	fO = cl
fi:
	fP = 0
	h6 = Fn14680(m, b, fO, fP, fP, i)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if h6 == 0 {
		d = c
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fQ = 2
	fR = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if fR == 1 {
		goto fj
	}
fk:
	fS = base.B2i32(fQ|fR == 0)
fl:
	if fS == 0 {
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(n)))
	ib = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if ib <= 0 {
		fU = 0
		goto fm
	}
	ic = *(*int32)(unsafe.Add(a, uint32(fT)))
	id = *(*int32)(unsafe.Add(a, uint32(ic+0)))
	fU = int32(uint32(id)>>2) & 1
fm:
	if fU != 0 {
		goto c
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ie <= 0 {
		cq = g
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	ig = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ig & -2
	fV = 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < E {
		goto fn
	}
	fX = E
fo:
	if fX != 0 {
		cq = fV
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cq = fV
q:
	if cq != 0 {
		goto c
	}
	d = c
	goto b
eX:
	fo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < fo {
		goto fp
	}
	fE = b0
fq:
	if b1 != 0 {
		goto fr
	}
	fF = 0
fs:
	C = fF
	goto p
fp:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b3 = h4
	B = b2
	fp = b0
	fq = fo
	fr = b0
ft:
	if B != 0 {
		goto fu
	}
	b4 = -1
fv:
	fs = 0
	ft = 16
	b5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b6 = int32(uint32(b5) >> (uint(ft) % 32))
	if b6 != 0 {
		goto fw
	}
	fu = fs
fx:
	fv = 0
	if b6 != 0 {
		goto fy
	}
	b7 = b5
fz:
	b8 = int32(uint32(b7) >> 8)
	if b8 != 0 {
		goto fA
	}
	fw = fv
fB:
	if b8 != 0 {
		goto fC
	}
	b9 = b7
fD:
	ca = int32(uint32(b9) >> 4)
	if ca != 0 {
		goto fE
	}
	fx = 0
fF:
	if ca != 0 {
		goto fG
	}
	cb = b9
fH:
	cc = int32(uint32(cb) >> 2)
	if cc != 0 {
		goto fI
	}
	fy = 0
fJ:
	if cc != 0 {
		goto fK
	}
	fz = cb
fL:
	if B != 0 {
		goto fM
	}
	fA = fu | base.B2i32(b5 != fv) | fw | fx | fy + base.B2i32(1 < uint32(fz))
fN:
	fB = (b4^-1)&32 + fp + fA
	fC = 1
	fD = fq - fC
	if fD != 0 {
		b3 = b3 + 4
		B = B - fC
		fp = fB
		fq = fD
		fr = b4
		goto ft
	}
	fE = fB
	goto fq
fu:
	b4 = fr
	goto fv
fw:
	fu = ft
	goto fx
fy:
	b7 = b6
	goto fz
fA:
	fw = 8
	goto fB
fC:
	b9 = b8
	goto fD
fE:
	fx = 4
	goto fF
fG:
	cb = ca
	goto fH
fI:
	fy = 2
	goto fJ
fK:
	fz = cc
	goto fL
fM:
	fA = fs
	goto fN
fr:
	fF = fE
	goto fs
eY:
	C = 0
	goto p
eZ:
	fI = fH
	goto e0
e1:
	cf = ce
	goto e2
e3:
	fJ = 8
	goto e4
e5:
	ch = cg
	goto e6
e7:
	fK = 4
	goto e8
e9:
	cj = ci
	goto fa
fb:
	fL = 2
	goto fc
fd:
	fM = ck
	goto fe
ff:
	fN = D
	goto fg
fh:
	fO = fN
	goto fi
fO:
	ia = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	fS = base.B2i32(ia == 0)
	goto fl
fj:
	h8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if h9 == fQ {
		goto fO
	}
	goto fk
fn:
	F = E
	co = E<<2 + cn - 4
fP:
	ih = *(*int32)(unsafe.Add(a, uint32(co)))
	if ih != 0 {
		cp = F
		goto fQ
	}
	fW = 1
	if fW < F {
		F = F - fW
		co = co - 4
		goto fP
	}
	cp = 0
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	fX = cp
	goto fo
bU:
	fY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < fY {
		goto fR
	}
	ge = cr
fS:
	if cs != 0 {
		goto fT
	}
	gf = 0
fU:
	cM = gf
	goto m
fR:
	im = *(*int32)(unsafe.Add(a, uint32(r)))
	cu = im
	G = ct
	fZ = cr
	f0 = fY
	f1 = cr
fV:
	if G != 0 {
		goto fW
	}
	cv = -1
fX:
	f2 = 0
	f3 = 16
	cw = *(*int32)(unsafe.Add(a, uint32(cu)))
	cx = int32(uint32(cw) >> (uint(f3) % 32))
	if cx != 0 {
		goto fY
	}
	f4 = f2
fZ:
	f5 = 0
	if cx != 0 {
		goto f0
	}
	cy = cw
f1:
	cz = int32(uint32(cy) >> 8)
	if cz != 0 {
		goto f2
	}
	f6 = f5
f3:
	if cz != 0 {
		goto f4
	}
	cA = cy
f5:
	cB = int32(uint32(cA) >> 4)
	if cB != 0 {
		goto f6
	}
	f7 = 0
f7:
	if cB != 0 {
		goto f8
	}
	cC = cA
f9:
	cD = int32(uint32(cC) >> 2)
	if cD != 0 {
		goto ga
	}
	f8 = 0
gb:
	if cD != 0 {
		goto gc
	}
	f9 = cC
gd:
	if G != 0 {
		goto ge
	}
	ga = f4 | base.B2i32(cw != f5) | f6 | f7 | f8 + base.B2i32(1 < uint32(f9))
gf:
	gb = (cv^-1)&32 + fZ + ga
	gc = 1
	gd = f0 - gc
	if gd != 0 {
		cu = cu + 4
		G = G - gc
		fZ = gb
		f0 = gd
		f1 = cv
		goto fV
	}
	ge = gb
	goto fS
fW:
	cv = f1
	goto fX
fY:
	f4 = f3
	goto fZ
f0:
	cy = cx
	goto f1
f2:
	f6 = 8
	goto f3
f4:
	cA = cz
	goto f5
f6:
	f7 = 4
	goto f7
f8:
	cC = cB
	goto f9
ga:
	f8 = 2
	goto gb
gc:
	f9 = cD
	goto gd
ge:
	ga = f2
	goto gf
fT:
	gf = ge
	goto fU
bV:
	cM = 0
	goto m
bW:
	gi = gh
	goto bX
bY:
	cG = cF
	goto bZ
b0:
	gj = 8
	goto b1
b2:
	cI = cH
	goto b3
b4:
	gk = 4
	goto b5
b6:
	cK = cJ
	goto b7
b8:
	gl = 2
	goto b9
ca:
	gm = cL
	goto cb
aX:
	Fn14339(m, H)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto aY
a0:
	Fn14339(m, cO)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn15539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, n, v, w, x, i, h, y, z, A, j, k, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, o, P, g, p, Q, f int32
	var R, q, r, d, S, T, U, V, W, X, Y, e, s, Z, aa, ab int32
	var ac, ad, ae, t, l, c int32
	var af, ag int64
	u = m.G0
	b = u - 48
	m.G0 = b
	n = Fn15524(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n <= 0 {
		c = n
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto g
	default:
	case 7:
		goto h
	}
e:
	f = Fn15523(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f <= 0 {
		c = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(l0 == 7)&base.B2i32(q == 2) == 0 {
		goto i
	}
j:
	r = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	S = Fn27948(m, d, 9199789)
	a = m.M
	if S == r {
		e = r
		goto c
	}
	T = Fn27948(m, d, 8817096)
	a = m.M
	if T == 0 {
		e = 1
		goto c
	}
	U = Fn27948(m, d, 8629785)
	a = m.M
	if U == 0 {
		e = 2
		goto c
	}
	V = Fn27948(m, d, 8630705)
	a = m.M
	if V == 0 {
		e = 3
		goto c
	}
	W = Fn27948(m, d, 9202936)
	a = m.M
	if W == 0 {
		e = 4
		goto c
	}
	X = Fn27948(m, d, 8509557)
	a = m.M
	if X == 0 {
		e = 5
		goto c
	}
	Y = Fn27948(m, d, 0)
	a = m.M
	if Y != 0 {
		goto k
	}
	e = 6
c:
	s = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[109])))
	if l0 == 2 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = s
	l = f
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	c = l
b:
	m.G0 = b + 48
	return c
a:
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A != 1 {
		goto e
	}
	j = l2 + 20
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch B - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	switch C - 1 {
	case 0:
		g = 0
		goto d
	default:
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
	}
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1327, 8851703)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	Fn14961(m, 4, 118, 8955075, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = -2
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch w - 1 {
	case 0:
		goto t
	case 1:
	default:
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	h = b + 28
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(i))) = ag
	c = 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 50
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	goto e
d:
	p = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = p
	Q = Fn27955(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = Q
	goto e
r:
	g = 5
	goto d
q:
	g = 4
	goto d
p:
	g = 2
	goto d
o:
	g = 1
	goto d
s:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1337, 8851703)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 6, 147, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = -2
	goto b
n:
	F = Fn15912(m, k, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
m:
	D = Fn15907(m, k, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
i:
	if l0 != 2 {
		c = f
		goto b
	}
	if q != 1 {
		c = f
		goto b
	}
	goto j
k:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1357, 8851703)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	Fn14961(m, 4, 118, 8567786, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = -2
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = t
	l = t
	goto f
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(Z))) = s
	l = f
	goto f
}
func Fn15870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ar, d, v, as, e, w, at, x, y, au, f, z, A, B, C int32
	var av, D, E, F, G, H, g, I, J, K, L, N, h, i, O, P int32
	var Q, aw, ax, ay, R, S, b, T, az, aA, aB, aC, j, U, V, W int32
	var X, k, Y, Z, aa, ab, ac, l, n, ad, ae, af, aD, aE, aF, ag int32
	var aG, ah, aH, ai, aI, aJ, c int32
	var aj, o, ak, p, q, al, am, an, r, ao, s, t, ap, aq int64
	u = 0
	ar = m.G0
	d = ar - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = v - as
	if e != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w&1 != 0 {
		c = u
		goto b
	}
	if w&2 == 0 {
		goto d
	}
	if l2 == 0 {
		c = u
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = at - x
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == au {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aw&1 == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
k:
	R = 0
	S = e
l:
	b = R + 1
	T = int32(uint32(S) >> 8)
	if T != 0 {
		R = b
		S = T
		goto l
	}
	if 8 < uint32(b) {
		goto e
	}
	az = Fn15868(m, l0, b, d+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if az == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + b
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC + b
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto f
	}
	an = base.I64_extend_i32_u(e)
	U = b & 3
	if U == 0 {
		goto m
	}
	V = b
	W = U
	r = an
n:
	X = 1
	k = V - X
	Y = k + j
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(r)
	ao = int64(uint64(r) >> 8)
	Z = W - X
	if Z != 0 {
		V = k
		W = Z
		r = ao
		goto n
	}
	aa = k
	s = ao
	ab = Y
o:
	if 4 <= uint32(b) {
		goto p
	}
	aq = s
q:
	if aq == 0 {
		goto f
	}
	c = 0
b:
	m.G0 = d + 16
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v - x
	goto h
e:
	c = 0
	goto b
a:
	ai = 1
	if l2 == 0 {
		c = ai
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI
	Fn15841(m, l1, 8976472, 314)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	c = ai
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto r
	}
	C = z
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = C + av
	aj = base.I64_extend_i32_u(e)
	E = f & 3
	if E == 0 {
		goto t
	}
	F = f
	G = E
	o = aj
u:
	H = 1
	g = F - H
	I = g + D
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(o)
	ak = int64(uint64(o) >> 8)
	J = G - H
	if J != 0 {
		F = g
		G = J
		o = ak
		goto u
	}
	K = g
	p = ak
	L = I
v:
	if 4 <= uint32(f) {
		goto w
	}
	am = p
x:
	if am == 0 {
		goto a
	}
	c = 0
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto a
	}
	C = B
	goto s
t:
	K = f
	p = aj
	L = D + f
	goto v
w:
	N = K
	h = L - 4
	q = p
y:
	i = base.I32_wrap_i64(q)
	O = 8
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(O)%32)) ^ base.I32_rotr(i, O)
	P = 4
	al = int64(uint64(q) >> 32)
	Q = N - P
	if Q != 0 {
		N = Q
		h = h - P
		q = al
		goto y
	}
	am = al
	goto x
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ay&2 != 0 {
		goto a
	}
	goto k
c:
	return 0
f:
	if uint32(e) < 128 {
		goto a
	}
	aD = Fn15868(m, l0, 1, d+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	if aD == 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF + ag
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG + ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah == 0 {
		goto a
	}
	aH = b | 128
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aH)
	goto a
m:
	aa = b
	s = an
	ab = b + j
	goto o
p:
	ac = aa
	l = ab - 4
	t = s
A:
	n = base.I32_wrap_i64(t)
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(ad)%32)) ^ base.I32_rotr(n, ad)
	ae = 4
	ap = int64(uint64(t) >> 32)
	af = ac - ae
	if af != 0 {
		ac = af
		l = l - ae
		t = ap
		goto A
	}
	aq = ap
	goto q
z:
	c = 0
	goto b
}
func Fn16150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, L, o, z, N, p, O, A, P, Q, f, e, R, g, k int32
	var q, B, S, r, T, U, V, W, X, Y, Z, aa, ab, ac, h, ad int32
	var ae, af, C, ag, s, ah, ai, aj, ak, al, D, am, E, an, F, G int32
	var ao, l, t, ap, aq, ar, u, as, at, i, au, j, av, H, v, w int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b, aJ, aK int32
	var aL, aM, aN, aO, I, n, x, aP, aQ, aR, y, aS, aT, aU, aV, aW int32
	var aX, J, aY, aZ, K int32
	_ = aU
	c = 0
	d = Fn15147(m, l1, 135, 9076920, 8637626)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	if d == o {
		p = o
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == 0 {
		p = o
		goto e
	}
	N = Fn16461(m, z)
	a = m.M
	p = N
e:
	if p == 0 {
		goto l
	}
	if l3 == 0 {
		goto m
	}
	v = l3
	w = c
n:
	if l2 == 0 {
		goto d
	}
	aw = Fn15108(m, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn15145(m, d, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto f
	}
	if v != 0 {
		goto o
	}
p:
	if w == 0 {
		goto d
	}
	aC = Fn14929(m, d, w, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto d
	}
f:
	Fn15139(m, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return 0
g:
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l1 != 0 {
		goto q
	}
	K = c
r:
	m.G0 = b + 96
	return K
a:
	return 0
l:
	Fn15139(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l1 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 0 {
		goto s
	}
t:
	Q = m.G0
	f = Q - 1024
	m.G0 = f
	e = Fn15147(m, l1, 135, 9076920, 8637626)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e != 0 {
		goto u
	}
	H = c
v:
	m.G0 = f + 1024
	return H
s:
	P = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if P == 0 {
		goto g
	}
	goto t
u:
	if l3 == 0 {
		goto w
	}
	g = l3
	k = 0
x:
	q = 0
	if e == q {
		r = q
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		r = q
		goto h
	}
	S = Fn16461(m, B)
	a = m.M
	r = S
h:
	if r != 0 {
		goto y
	}
	h = Fn15417(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h == 0 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	u = 0
	as = Fn16133(m, 10245, 9010890, l0, h, u, u, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	i = as
b:
	Fn14103(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	j = i
c:
	Fn15139(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = j
	goto v
w:
	g = 0
	k = 10243
	goto x
y:
	if l2 == 0 {
		goto i
	}
	T = Fn15108(m, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn15145(m, e, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		j = c
		goto c
	}
	if g != 0 {
		goto B
	}
C:
	if k == 0 {
		goto i
	}
	Z = Fn14929(m, e, k, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		j = c
		goto c
	}
i:
	ab = Fn15127(m, e, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = base.B2i32(ab != 0)
	goto c
B:
	X = Fn15146(m, e, g, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		j = c
		goto c
	}
	goto C
z:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8987856, 132, 8406094)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 9, 115, C, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = c
	goto b
A:
	if g == 0 {
		goto D
	}
	E = Fn16178(m, l2, g, l4, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g != f {
		l = E
		goto E
	}
	F = l4
	G = E
F:
	Fn15844(m, f, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = G
E:
	if l == 0 {
		i = c
		goto b
	}
	t = 0
	ap = Fn16133(m, 10244, 9010607, l0, l, t, t, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn16143(m, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = ap
	goto b
D:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, 1024, 1, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 <= s {
		goto G
	}
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8987856, 139, 8406094)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 9, 111, D, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	i = c
	goto b
G:
	ai = Fn16178(m, l2, f, s, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = s
	G = ai
	goto F
m:
	v = 0
	w = 10243
	goto n
d:
	aF = Fn15127(m, d, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15139(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return aF
o:
	aA = Fn15146(m, d, v, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto f
	}
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aJ == 0 {
		goto H
	}
I:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aL == 0 {
		n = l1
		goto j
	}
	aM = Fn15588(m, b+12, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM != 0 {
		goto J
	}
	I = l1
K:
	n = I
j:
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if x != 0 {
		goto L
	}
k:
	Fn14959(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn14960(m, 8972794, 359, 8716941)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 9, 110, y, y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = y
M:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15598(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	K = J
	goto r
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aK == 0 {
		n = l1
		goto j
	}
	goto I
J:
	I = aO
	goto K
N:
	aT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = Fn14270(m, b+16, 80, 9010352, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn16133(m, 10247, b+16, l0, n, l2, l3, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	J = aW
	goto M
L:
	aP = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if aP != 0 {
		goto N
	}
	goto k
	goto k
}
func Fn16868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ad, ae, i, af, ag, ah, j, ai, E, h, k, aj, ak, al, b int32
	var F, am, an, ao, ap, aq, ar, as, at, au, N, av, O, aw, ax, ay int32
	var az, l, P, n, aA, aB, Q, R, G, S, T, o, H, U, I, V int32
	var J, W, p int32
	var c, q, r, s, t, u, v, w, X, d, Y, e, x, y, z, A int64
	var B, C, D, Z, f, aa, ab, ac, K, L int64
	g = Fn16455(m, l0, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if g < 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= uint32(ae-1) {
		goto j
	}
	if l0 == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = ai
l:
	if E <= g {
		goto a
	}
	h = g
m:
	k = 0
	if l0 == k {
		b = k
		goto c
	}
	if h < 0 {
		b = k
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj <= h {
		b = k
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak+h<<2)))
	b = al
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F != am {
		goto a
	}
	switch F - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		O = F
	}
p:
	switch O - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		p = b
	}
d:
	return p
a:
	p = 0
	goto d
b:
	return 0
j:
	i = 0
	if l0 == i {
		j = i
		goto e
	}
	if g < 0 {
		j = i
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af <= g {
		j = i
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+g<<2)))
	j = ah
e:
	return j
k:
	E = -1
	goto l
f:
	if N != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = av
	goto p
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = Fn16825(m, ar, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	N = at
	goto f
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = Fn16824(m, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	N = ap
	goto f
g:
	W = h + 1
	if E != W {
		h = W
		goto m
	}
	goto a
r:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = -2
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+74)))
	if aA&16 != 0 {
		J = P
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+74)))
	if aB&16 != 0 {
		J = P
		goto h
	}
	c = *(*int64)(unsafe.Add(a, uint32(n)+104))
	q = 56
	r = 65280
	s = 40
	t = 16711680
	u = 24
	v = 4278190080
	w = 8
	X = c<<(uint(q)%64) | c&r<<(uint(s)%64) | (c&t<<(uint(u)%64) | c&v<<(uint(w)%64)) | (int64(uint64(c)>>(uint(w)%64))&v | int64(uint64(c)>>(uint(u)%64))&t | (int64(uint64(c)>>(uint(s)%64))&r | int64(uint64(c)>>(uint(q)%64))))
	d = *(*int64)(unsafe.Add(a, uint32(l)+104))
	Y = d<<(uint(q)%64) | d&r<<(uint(s)%64) | (d&t<<(uint(u)%64) | d&v<<(uint(w)%64)) | (int64(uint64(d)>>(uint(w)%64))&v | int64(uint64(d)>>(uint(u)%64))&t | (int64(uint64(d)>>(uint(s)%64))&r | int64(uint64(d)>>(uint(q)%64))))
	if X != Y {
		K = Y
		L = X
		goto i
	}
	Q = 112
	e = *(*int64)(unsafe.Add(a, uint32(n+Q)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	Z = e<<(uint(x)%64) | e&y<<(uint(z)%64) | (e&A<<(uint(B)%64) | e&C<<(uint(D)%64)) | (int64(uint64(e)>>(uint(D)%64))&C | int64(uint64(e)>>(uint(B)%64))&A | (int64(uint64(e)>>(uint(z)%64))&y | int64(uint64(e)>>(uint(x)%64))))
	f = *(*int64)(unsafe.Add(a, uint32(l+Q)))
	aa = f<<(uint(x)%64) | f&y<<(uint(z)%64) | (f&A<<(uint(B)%64) | f&C<<(uint(D)%64)) | (int64(uint64(f)>>(uint(D)%64))&C | int64(uint64(f)>>(uint(B)%64))&A | (int64(uint64(f)>>(uint(z)%64))&y | int64(uint64(f)>>(uint(x)%64))))
	if Z != aa {
		K = aa
		L = Z
		goto i
	}
	R = 120
	G = *(*int32)(unsafe.Add(a, uint32(n+R)))
	S = 16
	T = -16711936
	o = 8
	ab = base.I64_extend_i32_u(int32(uint32((G^base.I32_rotr(G, S))&T)>>(uint(o)%32)) ^ base.I32_rotr(G, o))
	H = *(*int32)(unsafe.Add(a, uint32(l+R)))
	ac = base.I64_extend_i32_u(int32(uint32((H^base.I32_rotr(H, S))&T)>>(uint(o)%32)) ^ base.I32_rotr(H, o))
	if ab == ac {
		I = 0
		goto s
	}
	K = ac
	L = ab
i:
	if uint64(L) < uint64(K) {
		goto t
	}
	U = 1
u:
	I = U
s:
	V = 0
	J = base.B2i32(V < I) - base.B2i32(I < V)
h:
	if J == 0 {
		p = b
		goto d
	}
	goto g
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = Fn16828(m, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto g
	}
	p = b
	goto d
t:
	U = -1
	goto u
}
func Fn17506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var do, b, v, w, x, y, S, ah, ai, dp, l, dq, n, c, aj, ak int32
	var al, am, an, ao, ap, z, aq, ar, A, as, at, au, av, aw, ax, ay int32
	var az, j, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, T, U, V, aS, aT, aU, aV, W, B, C, g, h int32
	var o, aW, dr, aX, aY, aZ, ds, a0, a1, a2, dt, a3, a4, a5, du, a6 int32
	var a7, a8, a9, dv, ba, bb, bc, bd, dw, be, bf, bg, dx, bh, bi, p int32
	var d, bj, bk, D, bl, bm, bn, bo, bp, E, bq, br, F, bs, bt, bu int32
	var bv, bw, bx, by, bz, k, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, G, H, X, bU, bV, Y int32
	var q, Z, r, e, bW, bX, bY, bZ, b0, b1, b2, b3, I, b4, b5, J int32
	var b6, b7, b8, b9, ca, cb, cc, cd, s, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, dy, dz, aa, cw, cx int32
	var cy, ab, cz, K, ac, ad, ae, af, t, f, cA, cB, cC, L, cD, cE int32
	var cF, cG, cH, N, cI, cJ, O, cK, cL, cM, cN, cO, cP, cQ, cR, u int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, i, dA, ag, dB, P, da, dC, db, dc, dD, dd, de, df, dg int32
	var dE, dh, di, dF, dj, dk, dG, dl, dm, dn, Q, R int32
	do = m.G0
	b = do - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l7 != 0 {
		goto o
	}
	if 8 <= l2 {
		goto p
	}
	ab = l0
	cz = l1
	K = l2
	ac = w
	ad = v
q:
	if K == 0 {
		dm = ac
		dn = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	t = 8
	f = b + t
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = 4
	cD = 252645135
	cE = (cB ^ int32(uint32(cC)>>(uint(L)%32))) & cD
	cF = cE<<(uint(L)%32) ^ cC
	cG = 65535
	cH = cB ^ cE
	N = 16
	cI = cF&cG ^ int32(uint32(cH)>>(uint(N)%32))
	cJ = cI ^ cF
	O = 2
	cK = cI<<(uint(N)%32) ^ cH
	cL = 858993459
	cM = (int32(uint32(cJ)>>(uint(O)%32)) ^ cK) & cL
	cN = cM ^ cK
	cO = cM<<(uint(O)%32) ^ cJ
	cP = 16711935
	cQ = (int32(uint32(cN)>>(uint(t)%32)) ^ cO) & cP
	cR = cQ ^ cO
	u = 1
	cS = cQ<<(uint(t)%32) ^ cN
	cT = 1431655765
	cU = (int32(uint32(cR)>>(uint(u)%32)) ^ cS) & cT
	*(*int32)(unsafe.Add(a, uint32(f))) = cU ^ cS
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cU<<(uint(u)%32) ^ cR
	Fn17502(m, f, l5, cA)
	a = m.M
	Fn17502(m, f, l4, u)
	a = m.M
	Fn17502(m, f, l3, cA)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cX = (cV ^ int32(uint32(cW)>>(uint(u)%32))) & cT
	cY = cX ^ cV
	cZ = cX<<(uint(u)%32) ^ cW
	c0 = (int32(uint32(cY)>>(uint(t)%32)) ^ cZ) & cP
	c1 = c0 ^ cZ
	c2 = c0<<(uint(t)%32) ^ cY
	c3 = (int32(uint32(c1)>>(uint(O)%32)) ^ c2) & cL
	c4 = c3<<(uint(O)%32) ^ c1
	c5 = c3 ^ c2
	c6 = c4&cG ^ int32(uint32(c5)>>(uint(N)%32))
	c7 = c6 ^ c4
	c8 = c6<<(uint(N)%32) ^ c5
	c9 = (int32(uint32(c7)>>(uint(L)%32)) ^ c8) & cD
	*(*int32)(unsafe.Add(a, uint32(f))) = c9 ^ c8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c9<<(uint(L)%32) ^ c7
	i = cz + K
	dA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = dA ^ ad
	dB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = dB ^ ac
	switch K - 1 {
	case 0:
		dl = i
		goto c
	case 1:
		dj = i
		goto d
	case 2:
		dh = i
		goto e
	case 3:
		df = i
		goto f
	case 4:
		dd = i
		goto g
	case 5:
		db = i
		goto h
	case 6:
		goto r
	default:
		Q = af
		R = ae
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l6))) = Q
	m.G0 = b + 16
	return
b:
	Q = dm
	R = dn
	goto a
o:
	if 8 <= l2 {
		goto s
	}
	aV = l0
	W = l1
	B = l2
	C = w
	g = v
t:
	if B == 0 {
		dm = C
		dn = g
		goto b
	}
	h = aV + B
	o = 0
	switch B - 1 {
	case 0:
		be = h
		bf = o
		bg = g
		goto i
	case 1:
		ba = h
		bb = o
		bc = g
		goto j
	case 2:
		a6 = h
		a7 = o
		a8 = g
		goto k
	case 3:
		a3 = h
		a4 = g
		goto l
	case 4:
		a0 = h
		a1 = o
		goto m
	case 5:
		aX = h
		aY = o
		goto n
	case 6:
		goto u
	default:
		bh = C
		bi = g
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	p = 8
	d = b + p
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = 4
	bl = 252645135
	bm = (bj ^ int32(uint32(bk)>>(uint(D)%32))) & bl
	bn = bm<<(uint(D)%32) ^ bk
	bo = 65535
	bp = bj ^ bm
	E = 16
	bq = bn&bo ^ int32(uint32(bp)>>(uint(E)%32))
	br = bq ^ bn
	F = 2
	bs = bq<<(uint(E)%32) ^ bp
	bt = 858993459
	bu = (int32(uint32(br)>>(uint(F)%32)) ^ bs) & bt
	bv = bu ^ bs
	bw = bu<<(uint(F)%32) ^ br
	bx = 16711935
	by = (int32(uint32(bv)>>(uint(p)%32)) ^ bw) & bx
	bz = by ^ bw
	k = 1
	bA = by<<(uint(p)%32) ^ bv
	bB = 1431655765
	bC = (int32(uint32(bz)>>(uint(k)%32)) ^ bA) & bB
	*(*int32)(unsafe.Add(a, uint32(d))) = bC ^ bA
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bC<<(uint(k)%32) ^ bz
	Fn17502(m, d, l3, k)
	a = m.M
	Fn17502(m, d, l4, 0)
	a = m.M
	Fn17502(m, d, l5, k)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = (bD ^ int32(uint32(bE)>>(uint(k)%32))) & bB
	bG = bF ^ bD
	bH = bF<<(uint(k)%32) ^ bE
	bI = (int32(uint32(bG)>>(uint(p)%32)) ^ bH) & bx
	bJ = bI ^ bH
	bK = bI<<(uint(p)%32) ^ bG
	bL = (int32(uint32(bJ)>>(uint(F)%32)) ^ bK) & bt
	bM = bL<<(uint(F)%32) ^ bJ
	bN = bK ^ bL
	bO = bM&bo ^ int32(uint32(bN)>>(uint(E)%32))
	bP = bO ^ bM
	bQ = bO<<(uint(E)%32) ^ bN
	bR = (int32(uint32(bP)>>(uint(D)%32)) ^ bQ) & bl
	*(*int32)(unsafe.Add(a, uint32(d))) = bR ^ bQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR<<(uint(D)%32) ^ bP
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = bT
	Q = bT
	R = bS
	goto a
s:
	x = l0
	y = l1
	S = l2
	ah = w
	ai = v
w:
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp ^ ah
	l = 4
	dq = *(*int32)(unsafe.Add(a, uint32(x+l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dq ^ ai
	n = 8
	c = b + n
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = 252645135
	am = (aj ^ int32(uint32(ak)>>(uint(l)%32))) & al
	an = am<<(uint(l)%32) ^ ak
	ao = 65535
	ap = aj ^ am
	z = 16
	aq = an&ao ^ int32(uint32(ap)>>(uint(z)%32))
	ar = aq ^ an
	A = 2
	as = aq<<(uint(z)%32) ^ ap
	at = 858993459
	au = (int32(uint32(ar)>>(uint(A)%32)) ^ as) & at
	av = au ^ as
	aw = au<<(uint(A)%32) ^ ar
	ax = 16711935
	ay = (int32(uint32(av)>>(uint(n)%32)) ^ aw) & ax
	az = ay ^ aw
	j = 1
	aA = ay<<(uint(n)%32) ^ av
	aB = 1431655765
	aC = (int32(uint32(az)>>(uint(j)%32)) ^ aA) & aB
	*(*int32)(unsafe.Add(a, uint32(c))) = aC ^ aA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC<<(uint(j)%32) ^ az
	Fn17502(m, c, l3, j)
	a = m.M
	Fn17502(m, c, l4, 0)
	a = m.M
	Fn17502(m, c, l5, j)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = (aD ^ int32(uint32(aE)>>(uint(j)%32))) & aB
	aG = aF ^ aD
	aH = aF<<(uint(j)%32) ^ aE
	aI = (int32(uint32(aG)>>(uint(n)%32)) ^ aH) & ax
	aJ = aI ^ aH
	aK = aI<<(uint(n)%32) ^ aG
	aL = (int32(uint32(aJ)>>(uint(A)%32)) ^ aK) & at
	aM = aL<<(uint(A)%32) ^ aJ
	aN = aK ^ aL
	aO = aM&ao ^ int32(uint32(aN)>>(uint(z)%32))
	aP = aO ^ aM
	aQ = aO<<(uint(z)%32) ^ aN
	aR = (int32(uint32(aP)>>(uint(l)%32)) ^ aQ) & al
	*(*int32)(unsafe.Add(a, uint32(c))) = aR ^ aQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aR<<(uint(l)%32) ^ aP
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(y+4))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	V = 8
	aS = x + V
	aT = y + V
	aU = S - V
	if 15 < uint32(S) {
		x = aS
		y = aT
		S = aU
		ah = U
		ai = T
		goto w
	}
	aV = aS
	W = aT
	B = aU
	C = U
	g = T
	goto t
i:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(be-1))))
	bh = bf | dx ^ C
	bi = bg
	goto v
j:
	bd = ba - 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = bd
	bf = dw<<8 | bb
	bg = bc
	goto i
k:
	a9 = a6 - 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = a9
	bb = dv<<16 | a7
	bc = a8
	goto j
l:
	a5 = a3 - 1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = a5
	a7 = du << 24
	a8 = a4
	goto k
m:
	a2 = a0 - 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = a2
	a4 = a1 | dt ^ g
	goto l
n:
	aZ = aX - 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = aZ
	a1 = ds<<8 | aY
	goto m
u:
	aW = h - 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = aW
	aY = dr << 16
	goto n
p:
	G = l0
	H = l1
	X = l2
	bU = w
	bV = v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	q = 4
	Z = *(*int32)(unsafe.Add(a, uint32(G+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	r = 8
	e = b + r
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bZ = 252645135
	b0 = (bX ^ int32(uint32(bY)>>(uint(q)%32))) & bZ
	b1 = b0<<(uint(q)%32) ^ bY
	b2 = 65535
	b3 = bX ^ b0
	I = 16
	b4 = b1&b2 ^ int32(uint32(b3)>>(uint(I)%32))
	b5 = b4 ^ b1
	J = 2
	b6 = b4<<(uint(I)%32) ^ b3
	b7 = 858993459
	b8 = (int32(uint32(b5)>>(uint(J)%32)) ^ b6) & b7
	b9 = b8 ^ b6
	ca = b8<<(uint(J)%32) ^ b5
	cb = 16711935
	cc = (int32(uint32(b9)>>(uint(r)%32)) ^ ca) & cb
	cd = cc ^ ca
	s = 1
	ce = cc<<(uint(r)%32) ^ b9
	cf = 1431655765
	cg = (int32(uint32(cd)>>(uint(s)%32)) ^ ce) & cf
	*(*int32)(unsafe.Add(a, uint32(e))) = cg ^ ce
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cg<<(uint(s)%32) ^ cd
	Fn17502(m, e, l5, bW)
	a = m.M
	Fn17502(m, e, l4, s)
	a = m.M
	Fn17502(m, e, l3, bW)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = (ch ^ int32(uint32(ci)>>(uint(s)%32))) & cf
	ck = cj ^ ch
	cl = cj<<(uint(s)%32) ^ ci
	cm = (int32(uint32(ck)>>(uint(r)%32)) ^ cl) & cb
	cn = cm ^ cl
	co = cm<<(uint(r)%32) ^ ck
	cp = (int32(uint32(cn)>>(uint(J)%32)) ^ co) & b7
	cq = cp<<(uint(J)%32) ^ cn
	cr = cp ^ co
	cs = cq&b2 ^ int32(uint32(cr)>>(uint(I)%32))
	ct = cs ^ cq
	cu = cs<<(uint(I)%32) ^ cr
	cv = (int32(uint32(ct)>>(uint(q)%32)) ^ cu) & bZ
	*(*int32)(unsafe.Add(a, uint32(e))) = cv ^ cu
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cv<<(uint(q)%32) ^ ct
	dy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(H+4))) = bV ^ dy
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = bU ^ dz
	aa = 8
	cw = G + aa
	cx = H + aa
	cy = X - aa
	if 15 < uint32(X) {
		G = cw
		H = cx
		X = cy
		bU = Y
		bV = Z
		goto x
	}
	ab = cw
	cz = cx
	K = cy
	ac = Y
	ad = Z
	goto q
c:
	*(*uint8)(unsafe.Add(a, uint32(dl-1))) = uint8(P)
	Q = af
	R = ae
	goto a
d:
	dk = dj - 1
	dG = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(dG)
	dl = dk
	goto c
e:
	di = dh - 1
	dF = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dF)
	dj = di
	goto d
f:
	dg = df - 1
	dE = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(dE)
	dh = dg
	goto e
g:
	de = dd - 1
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(ag)
	df = de
	goto f
h:
	dc = db - 1
	dD = int32(uint32(ag) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(dD)
	dd = dc
	goto g
r:
	da = i - 1
	dC = int32(uint32(ag) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(dC)
	db = da
	goto h
}
func Fn17535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, S, c, L, e, d, g, h, i, j, k, s, l, t, u, v int32
	var w, x, T, U, N, O, V, H, W, X, Y, Z, aa, ab, ac, ad int32
	var F, ae, af, ag, y, z, A, B, C, f, D, n, o, p, q, r int32
	var P, Q, G, ah, ai, I, aj, ak, R, al, am, an, ao, ap, J, aq int32
	var E int32
	var K int64
	b = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	if l0 == b {
		E = b
		goto d
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	if l1 == 0 {
		G = b
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == 0 {
		G = b
		goto f
	}
	e = l1
	d = L
	g = b
	h = b
	i = b
	j = b
	k = b
	s = b
	l = b
	t = b
	u = b
	v = b
	w = b
	x = b
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch T - 107 {
	case 0:
		goto i
	default:
		y = g
		z = h
		A = i
		B = j
		C = k
		f = s
		D = l
		n = t
		o = u
		p = v
		q = w
		r = x
	case 3:
		goto j
	case 5:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	}
b:
	P = e + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		e = P
		d = Q
		g = y
		h = z
		i = A
		j = B
		k = C
		s = f
		l = D
		t = n
		u = o
		v = p
		w = q
		x = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	G = f
f:
	ah = Fn17536(m, l0, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah == 0 {
		E = b
		goto d
	}
	I = 1
	if G == 0 {
		E = I
		goto d
	}
	aj = Fn15912(m, G, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj != 0 {
		goto n
	}
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	Fn14960(m, 8979176, 131, 8529417)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	J = 0
	Fn14961(m, 57, 103, J, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	E = J
d:
	m.G0 = c + 32
	return E
e:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	Fn14960(m, 8965235, F, 8611141)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	E = b
	goto d
o:
	if h == 0 {
		y = g
		z = e
		A = i
		B = j
		C = k
		f = s
		D = l
		n = t
		o = u
		p = v
		q = w
		r = e
		goto b
	}
	F = 544
	goto e
a:
	y = g
	z = h
	A = i
	B = j
	C = k
	f = s
	D = l
	n = t
	o = u
	p = v
	q = w
	r = x
	goto b
m:
	ad = Fn27948(m, 8507710, d+1)
	a = m.M
	if ad == 0 {
		goto o
	}
	goto a
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if X != 108 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if Y != 115 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if Z != 45 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch aa - 109 {
	case 0:
		goto p
	default:
		y = g
		z = h
		A = i
		B = j
		C = k
		f = s
		D = l
		n = t
		o = u
		p = v
		q = w
		r = x
		goto b
	case 9:
		goto q
	}
k:
	W = Fn27948(m, 8764248, d+1)
	a = m.M
	if W != 0 {
		goto a
	}
	if k == 0 {
		y = g
		z = h
		A = i
		B = j
		C = e
		f = s
		D = l
		n = t
		o = e
		p = v
		q = w
		r = x
		goto b
	}
	F = 491
	goto e
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if N != 117 {
		goto r
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if O != 109 {
		goto s
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	H = V
g:
	if H != 0 {
		goto a
	}
	if l == 0 {
		y = g
		z = h
		A = i
		B = j
		C = k
		f = s
		D = e
		n = e
		o = u
		p = v
		q = w
		r = x
		goto b
	}
	F = 480
	goto e
i:
	U = Fn27948(m, 8685434, d+1)
	a = m.M
	if U != 0 {
		goto a
	}
	if g == 0 {
		y = e
		z = h
		A = i
		B = j
		C = k
		f = e
		D = l
		n = t
		o = u
		p = v
		q = w
		r = x
		goto b
	}
	F = 469
	goto e
r:
	H = 117 - N
	goto g
s:
	H = 109 - O
	goto g
q:
	ac = Fn27948(m, 8671077, d+5)
	a = m.M
	if ac != 0 {
		goto a
	}
	if i == 0 {
		y = g
		z = h
		A = e
		B = j
		C = k
		f = s
		D = l
		n = t
		o = u
		p = v
		q = e
		r = x
		goto b
	}
	F = 529
	goto e
p:
	ab = Fn27948(m, 8773016, d+5)
	a = m.M
	if ab != 0 {
		goto a
	}
	if j == 0 {
		y = g
		z = h
		A = i
		B = e
		C = k
		f = s
		D = l
		n = t
		o = u
		p = e
		q = w
		r = x
		goto b
	}
	F = 518
	goto e
c:
	return 0
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if R == al {
		E = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = R
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	an = am & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(an)
	E = I
	goto d
}
func Fn18725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, c, D, E, F, l, G, k, H, n, q, I, J, o, K int32
	var L, N, r, O, P, Q, R, p, S, T, U, i, V, W, X, h int32
	var Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah, ai, aj, ak, al, d int32
	var am, t, e, an, ao, ap, aq, u, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, v, w, x, y, aC, aD, aE, aF, aG, aH, f, g, aI int32
	var aJ, aK, z, A, B, aL, aM, j int32
	C = m.G0
	b = C - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(D) <= 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = H + 32
	if l1 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l2 != 0 {
		goto f
	}
g:
	if I+J != l4 {
		goto h
	}
	p = c + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 32
	S = *(*int32)(unsafe.Add(a, uint32(k)+16))
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(q)+20))
	i = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = Fn15646(m, V, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if h == 0 {
		f = i
		g = i
		goto b
	}
	Z = Fn15444(m, h, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		goto i
	}
	ab = Fn15445(m, h, l1+S*o, b+28, l3+o*T, U)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab <= 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ad != 32 {
		goto k
	}
	Fn15645(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = Fn15646(m, aj, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	e = Fn15594(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = Fn15587(m, e, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap <= 0 {
		f = d
		g = e
		goto b
	}
	u = 1 - o
	ar = Fn15618(m, e, l3+ah*u, ai)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar <= 0 {
		f = d
		g = e
		goto b
	}
	at = Fn15427(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		f = d
		g = e
		goto b
	}
	av = Fn15428(m, d, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		f = d
		g = e
		goto b
	}
	ax = Fn15429(m, d, l1+u<<5, b+28)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		f = d
		g = e
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if az == aB {
		goto n
	}
	v = 359
	w = d
	x = e
	y = p
o:
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14960(m, 8979978, v, 8789666)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	Fn14961(m, 57, 786691, 8429635, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = w
	g = x
b:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	Fn15844(m, l1, aJ+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	z = i
	A = f
	B = g
p:
	Fn15645(m, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15598(m, B)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	j = z
c:
	m.G0 = b + 32
	return j
d:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8979978, 298, 8789666)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 128, l, l)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = l
		goto c
	}
a:
	return 0
e:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = n
		j = 1
		goto c
	}
	j = 0
	goto c
f:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(uint32(K) < uint32(n)) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = n
		goto g
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8979978, 313, 8789666)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 106, 8711183, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = r
	goto c
h:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8979978, 320, 8789666)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	Fn14961(m, 57, 251, 8429504, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	goto c
i:
	f = h
	g = i
	goto b
j:
	f = h
	g = i
	goto b
k:
	v = 337
	w = h
	x = i
	y = c + 8
	goto o
l:
	t = 0
	f = t
	g = t
	goto b
m:
	f = d
	g = 0
	goto b
n:
	z = 1
	A = d
	B = e
	goto p
}
func Fn19424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, D, q, w, r, o, h, i, j, k, l, n, E, F, G, H int32
	var I, J, K, L, t, N, O, P, b, c, d, e, f, g, x, y int32
	var z, Q, R, A, u, v, S, T, U, V, W, B, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, C, ah, ai, p int32
	s = 0
	D = m.G0
	q = D - 16
	m.G0 = q
	if l0 == s {
		goto h
	}
	if l1 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto d
	}
	r = l1
	o = w
	h = s
	i = s
	j = s
	k = s
	l = s
	n = s
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch E - 99 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
	case 10:
		goto l
	case 16:
		goto m
	case 17:
		goto n
	}
a:
	x = r + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		r = x
		o = y
		h = b
		i = c
		j = d
		k = e
		l = f
		n = g
		goto i
	}
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l0 + 8
	z = l0 + 264
	Q = Fn15926(m, g, q+12, 255, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto f
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	p = A
c:
	m.G0 = q + 16
	return p
h:
	p = 0
	goto c
d:
	p = 1
	goto c
e:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn14960(m, 8966135, t, 8611599)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = o
	Fn14961(m, 57, 252, 8908320, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	p = 0
	goto c
n:
	L = Fn27948(m, 8400488, o+1)
	a = m.M
	if L != 0 {
		goto o
	}
	if h == 0 {
		b = r
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	t = 215
	goto e
m:
	K = Fn27948(m, 8803431, o+1)
	a = m.M
	if K != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if i == 0 {
		b = h
		c = r
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	t = 204
	goto e
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	switch H - 101 {
	case 0:
		goto p
	default:
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	case 16:
		goto q
	}
k:
	G = Fn27948(m, 8967912, o+1)
	a = m.M
	if G != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if l == 0 {
		b = h
		c = i
		d = j
		e = k
		f = r
		g = n
		goto a
	}
	t = 164
	goto e
j:
	F = Fn27948(m, 8754946, o+1)
	a = m.M
	if F != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if n == 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = r
		goto a
	}
	t = 153
	goto e
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if J != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if j == 0 {
		b = h
		c = i
		d = r
		e = k
		f = l
		g = n
		goto a
	}
	t = 192
	goto e
p:
	I = Fn27948(m, 8761916, o+2)
	a = m.M
	if I != 0 {
		b = h
		c = i
		d = j
		e = k
		f = l
		g = n
		goto a
	}
	if k == 0 {
		b = h
		c = i
		d = j
		e = r
		f = l
		g = n
		goto a
	}
	t = 179
	goto e
o:
	b = h
	c = i
	d = j
	e = k
	f = l
	g = n
	goto a
b:
	return 0
f:
	if b == 0 {
		goto g
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l0 + 268
	v = l0 + 300
	S = Fn15926(m, b, q+8, 32, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		p = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U == 32 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn14960(m, 8983411, 411, 8529917)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	B = 0
	Fn14961(m, 57, 154, B, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	p = u
	goto c
g:
	if f == 0 {
		goto r
	}
	Y = Fn15907(m, f, l0+308)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		p = 0
		goto c
	}
r:
	if e == 0 {
		goto s
	}
	aa = Fn15907(m, e, l0+304)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		p = 0
		goto c
	}
s:
	if d == 0 {
		goto t
	}
	ac = Fn15907(m, d, l0+576)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		p = 0
		goto c
	}
t:
	if c == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if ae != 32768 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	Fn15841(m, af, 8983411, 426)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = 0
	C = 0
	ah = Fn15926(m, c, l0+588, C, l0+592)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		p = C
		goto c
	}
	goto d
	goto d
}
func Fn19571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, D, b, v, w, n, i, d, j, k, l, o, E, F, G, H int32
	var I, J, x, K, L, N, s, O, P, Q, p, e, f, g, h, y int32
	var z, r, R, S, T, U, V, W, X, Y, t, Z, aa, ab, ac, ad int32
	var ae, A, af, ag, B, ah, ai, aj, ak, u, al, am, an, ao, ap, C int32
	var aq, ar, c int32
	q = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	if l0 == q {
		c = q
		goto a
	}
	v = 1
	if l1 == 0 {
		c = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		c = v
		goto a
	}
	n = l1
	i = 0
	d = w
	j = q
	k = q
	l = q
	o = q
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch E - 100 {
	case 0:
		goto h
	default:
		p = i
		e = j
		f = k
		g = l
		h = o
	case 16:
		goto i
	}
d:
	y = n + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		n = y
		i = p
		d = z
		j = e
		k = f
		l = g
		o = h
		goto g
	}
	if e != 0 {
		goto j
	}
	if f == 0 {
		goto f
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Z&1 == t {
		c = t
		goto a
	}
	aa = Fn15912(m, f, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		c = t
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != 772 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15841(m, ad, 8983556, 482)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	A = 23
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = A
	af = Fn15855(m, 23719360, A, 8983556, 484)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = af
f:
	if h != 0 {
		goto k
	}
l:
	if g == 0 {
		c = 1
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	al = Fn15924(m, g, b+8, u)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		c = u
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = Fn19575(m, l0, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao == 0 {
		goto m
	}
	Fn15841(m, C, 8983556, 506)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = b + 16
	return c
e:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn14960(m, 8966286, s, 8611741)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = 0
	goto a
n:
	if k == 0 {
		p = i
		e = j
		f = n
		g = l
		h = o
		goto d
	}
	s = 203
	goto e
c:
	p = i
	e = j
	f = k
	g = l
	h = o
	goto d
i:
	N = Fn27948(m, 8668690, d+1)
	a = m.M
	if N == 0 {
		goto n
	}
	goto c
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if F != 105 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	switch G - 103 {
	case 0:
		goto o
	default:
		p = i
		e = j
		f = k
		g = l
		h = o
		goto d
	case 12:
	}
	L = Fn27948(m, 8889813, d+3)
	a = m.M
	if L != 0 {
		goto c
	}
	if j == 0 {
		p = i
		e = n
		f = k
		g = l
		h = o
		goto d
	}
	s = 190
	goto e
o:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if H != 101 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I != 115 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if J != 116 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if x != 0 {
		goto p
	}
	if l == 0 {
		p = i
		e = j
		f = k
		g = n
		h = o
		goto d
	}
	s = 176
	goto e
p:
	if x != 45 {
		goto c
	}
	K = Fn27948(m, 8773817, d+7)
	a = m.M
	if K != 0 {
		goto c
	}
	if i == 0 {
		p = n
		e = j
		f = k
		g = l
		h = n
		goto d
	}
	s = 167
	goto e
b:
	return 0
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if R&1 == r {
		c = r
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 0 {
		goto q
	}
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn15841(m, V, 8983556, 472)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = Y
	goto f
q:
	T = Fn15926(m, e, b+12, 0, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		c = r
		goto a
	}
	goto r
k:
	B = 0
	ah = Fn15912(m, h, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		c = B
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if aj != ak {
		c = B
		goto a
	}
	goto l
m:
	Fn15841(m, C, 8983556, 503)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = u
	goto a
}
func Fn19595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, b, al, am, i, D, an, ao, ap, aq, E, o, ar, F, p, G int32
	var j, H, as, at, au, av, I, q, aw, J, k, K, l, L, ax, ay int32
	var az, aA, N, r, aB, O, s, n, P, aC, aD, aE, aF, Q, t, aG int32
	var R, u, S, T, U, V, v, aH, aI, aJ, aK, aL, aM, w, W, x int32
	var aN, aO, aP, aQ, aR, aS, y, h, X, aT, aU, aV, aW, aX, c, aY int32
	var Y, aZ, a0, a1, a2, z, a3, d, Z, aa, a4, ab, A, ac, a5, a6 int32
	var ad, ae, af, a7, ag, a8, a9, f, ah, ba, bb, bc, bd, be, bf, B int32
	var bg, e, bh, ai, bi, bj, bk, bl, aj, bm, bn, bo, bp, bq, br, C int32
	var bs, g int32
	_, _, _, _, _, _, _ = al, aT, aV, a5, a8, be, bo
	ak = m.G0
	b = ak - 192
	m.G0 = b
	al = Fn14963(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	i = 0
m:
	D = l1 + i
	an = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ao = Fn15801(m, an)
	a = m.M
	ap = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[111]))))
	aq = Fn15801(m, ap)
	a = m.M
	E = ao - aq
	if E != 0 {
		p = E
		goto d
	}
	o = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ar == o {
		p = o
		goto d
	}
	F = i + 1
	if uint32(F) < 5 {
		i = F
		goto m
	}
	p = o
d:
	if p == 0 {
		goto n
	}
	V = 0
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH = Fn12064(m, v, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 0 {
		goto p
	}
	w = v
q:
	W = base.B2i32(w == 0)
	if V&W != 0 {
		goto r
	}
	h = w
	X = W
s:
	if X != 0 {
		goto t
	}
	aV = Fn14964(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX&61440 == 16384 {
		goto u
	}
	B = Fn14281(m, h, 8990680)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if B != 0 {
		goto v
	}
w:
	Fn14256(m, B)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
e:
	g = 0
b:
	m.G0 = b + 192
	return g
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	g = e
	goto b
x:
	bo = Fn14966(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn14960(m, 8984697, 233, 8684874)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 223, C, C)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	g = C
	goto b
n:
	G = l1 + 5
	j = 0
y:
	H = G + j
	as = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	at = Fn15801(m, as)
	a = m.M
	au = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))))
	av = Fn15801(m, au)
	a = m.M
	I = at - av
	if I != 0 {
		k = I
		goto g
	}
	q = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aw == q {
		k = q
		goto g
	}
	J = j + 1
	if uint32(J) < 2 {
		j = J
		goto y
	}
	k = q
g:
	if k != 0 {
		goto z
	}
	K = l1 + 7
	l = 0
A:
	L = K + l
	ax = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ay = Fn15801(m, ax)
	a = m.M
	az = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[113]))))
	aA = Fn15801(m, az)
	a = m.M
	N = ay - aA
	if N != 0 {
		s = N
		goto h
	}
	r = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aB == r {
		s = r
		goto h
	}
	O = l + 1
	if uint32(O) < 10 {
		l = O
		goto A
	}
	s = r
h:
	if s != 0 {
		goto B
	}
	S = 17
C:
	T = S + l1 - 1
	U = b + 44
D:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	V = base.B2i32(k != 0)
	goto o
z:
	T = G
	U = b + 40
	goto D
B:
	n = 0
E:
	P = K + n
	aC = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aD = Fn15801(m, aC)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[114]))))
	aF = Fn15801(m, aE)
	a = m.M
	Q = aD - aF
	if Q != 0 {
		u = Q
		goto i
	}
	t = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aG == t {
		u = t
		goto i
	}
	R = n + 1
	if uint32(R) < 1 {
		n = R
		goto E
	}
	u = t
i:
	if u != 0 {
		goto x
	}
	S = 8
	goto C
p:
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8984697, 253, 8684874)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	aL = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn14961(m, 2, aL, 9231999, b+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	w = 0
	goto q
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN = Fn12064(m, x, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		goto F
	}
	y = x
G:
	h = y
	X = base.B2i32(y == 0)
	goto s
F:
	Fn14959(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14960(m, 8984697, 253, 8684874)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	aR = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn14961(m, 2, aR, 9231999, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	y = 0
	goto G
t:
	aT = Fn14966(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto e
u:
	c = Fn15839(m, 48, 8984697, 132)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if c != 0 {
		goto H
	}
I:
	Fn19596(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8984697, 178, 8594174)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 524345, z, z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = z
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c + 12
	if h != 0 {
		goto J
	}
	Z = 0
K:
	if Z == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 0 {
		goto M
	}
	ab = Fn27979(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab == 0 {
		goto N
	}
	A = Fn27747(m, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	if A != 0 {
		ae = A
		goto k
	}
	a5 = 25709124
	a6 = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn27978(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[33])) = a6
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	f = ad
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	ah = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	if f != 0 {
		g = c
		goto b
	}
	if ah != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = c
	goto b
H:
	if l1 == 0 {
		goto j
	}
	Y = Fn15852(m, l1, 8984697, 133)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	if Y != 0 {
		goto j
	}
	goto I
J:
	Z = d
	goto K
L:
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	f = 0
	goto c
k:
	af = Fn27698(m, ae)
	a = m.M
	if af == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = 4
	a8 = Fn15856(m, a7+ag, af+9, 4097)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	f = a9 + ag
	goto c
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ae = a4
	goto k
N:
	*(*int32)(unsafe.Add(a, _consts[33])) = 48
	f = 0
	goto c
P:
	f = 0
	goto c
O:
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8984697, 186, 8594174)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn14961(m, 2, bc, 9257450, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn19597(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
v:
	e = Fn15839(m, 48, 8984697, 132)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if e != 0 {
		goto Q
	}
l:
	Fn19596(m, e)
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
	Fn14960(m, 8984697, 161, 8700128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 57, 524345, aj, aj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto w
Q:
	if l1 == 0 {
		goto f
	}
	ai = Fn15852(m, l1, 8984697, 133)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	if ai != 0 {
		goto f
	}
	goto l
	goto l
}
func Fn19600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, P, b, G, d, f, g, h, i, j, p, q, r, s, Q, R int32
	var S, T, U, y, V, W, X, t, u, v, w, k, l, n, o, H int32
	var I, z, A, B, C, Y, Z, aa, E, ab, ac, ad, ae, F, af, ag int32
	var ah, ai, x, aj, ak, J, D, al, am, K, L, an, ao, ap, aq, ar int32
	var as, N, at, O, au, av, aw, ax, ay, az, e int32
	_ = aw
	c = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	if l0 == c {
		goto i
	}
	if l1 == 0 {
		z = c
		A = c
		B = c
		C = c
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G == 0 {
		z = c
		A = c
		B = c
		C = c
		goto f
	}
	d = l1
	f = G
	g = c
	h = c
	i = c
	j = c
	p = c
	q = c
	r = c
	s = c
j:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch Q - 101 {
	case 0:
		goto k
	default:
		t = g
		u = h
		v = i
		w = j
		k = p
		l = q
		n = r
		o = s
	case 4:
		goto l
	case 11:
		goto m
	case 14:
		goto n
	}
c:
	H = d + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		d = H
		f = I
		g = t
		h = u
		i = v
		j = w
		p = k
		q = l
		r = n
		s = o
		goto j
	}
	z = k
	A = l
	B = n
	C = o
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 1 {
		goto g
	}
	if B != 0 {
		goto o
	}
p:
	if A == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, ad, 8984697, 318)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	af = Fn15924(m, A, l0+20, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		e = F
		goto b
	}
g:
	if z == 0 {
		goto h
	}
	ah = Fn15907(m, z, l0+40)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto h
	}
	e = 0
b:
	m.G0 = b + 48
	return e
i:
	e = 0
	goto b
d:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8966892, y, 8611989)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn14961(m, 57, 252, 8908320, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = 0
	goto b
q:
	if h == 0 {
		t = g
		u = d
		v = i
		w = j
		k = p
		l = q
		n = r
		o = d
		goto c
	}
	y = 80
	goto d
e:
	t = g
	u = h
	v = i
	w = j
	k = p
	l = q
	n = r
	o = s
	goto c
n:
	U = Fn27948(m, 8489705, f+1)
	a = m.M
	if U == 0 {
		goto q
	}
	goto e
m:
	T = Fn27948(m, 8549525, f+1)
	a = m.M
	if T != 0 {
		goto e
	}
	if i == 0 {
		t = g
		u = h
		v = d
		w = j
		k = p
		l = q
		n = d
		o = s
		goto c
	}
	y = 69
	goto d
l:
	S = Fn27948(m, 8808634, f+1)
	a = m.M
	if S != 0 {
		goto e
	}
	if j == 0 {
		t = g
		u = h
		v = i
		w = d
		k = p
		l = d
		n = r
		o = s
		goto c
	}
	y = 58
	goto d
k:
	R = Fn27948(m, 8488795, f+1)
	a = m.M
	if R != 0 {
		goto e
	}
	if g == 0 {
		t = d
		u = h
		v = i
		w = j
		k = d
		l = q
		n = r
		o = s
		goto c
	}
	y = 47
	goto d
a:
	return 0
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15841(m, Z, 8984697, 312)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	ab = Fn15924(m, B, l0+24, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		e = E
		goto b
	}
	goto p
h:
	if C == 0 {
		goto r
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	aj = Fn15943(m, C, b+44, b+40)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		e = x
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if J < 0 {
		e = x
		goto b
	}
	D = Fn16985(m, b+44, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if D == 0 {
		e = x
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am != 1 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = at
u:
	au = Fn16826(m, D, O, 0, b+36)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	aw = Fn14270(m, l0+20, 9, 8416829, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
v:
	Fn16987(m, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		e = 0
		goto b
	}
r:
	e = 1
	goto b
s:
	K = 0
	L = Fn16870(m, D, K, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8984697, 342, 8529719)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn14961(m, 57, 222, 8559924, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15841(m, L, 8984697, 344)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto v
t:
	O = 0
	goto u
}
func Fn19996(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var u, v, w, x, y, z, d, b, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, k, l, f int32
	var n, W, o, X, p, Y, Z, aa, ab, ac, q, i, ad, ae, af, ag int32
	var ah, e, ai, aj, ak, al, am, an, ao, j, g, ap, h, r, aq int32
	var c, ar, s, t int64
	_, _ = L, O
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	if l2 < 0 {
		goto j
	}
	c = l2
	d = 2
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = int64(*(*int32)(unsafe.Add(a, uint32(b)+120)))
	if ar < c {
		goto l
	}
	if l3 == -1 {
		goto m
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if af&144 == 0 {
		goto n
	}
o:
	Fn19982(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l3 == 14031 {
		goto q
	}
	if l3 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	g = d | 4096
c:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ap)
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(g)
f:
	h = 0
d:
	r = h
s:
	aq = m.G0
	m.G0 = aq + 32
	return r
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if w&144 == 0 {
		y = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(y)
		goto f
	}
	Fn19922(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto f
	}
a:
	return 0
j:
	z = Fn27955(m, l1)
	a = m.M
	c = base.I64_extend_i32_u(z)
	d = 514
	goto k
l:
	if 4294967293 < uint32(l3-1) {
		goto b
	}
	if l3 == 14031 {
		goto t
	}
	m.T0[l3].(func(*base.Module, int32))(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if T&144 != 0 {
		goto u
	}
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(V)
v:
	k = 18
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		h = k
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if f == 0 {
		h = k
		goto d
	}
	n = 18
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	W = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = W + 1
	r = n
	goto s
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(A) <= uint32(l1) {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(B) <= uint32(l1) {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if !(uint32(l1) < uint32(D)) {
		E = *(*int32)(unsafe.Add(a, uint32(b)+336))
		*(*int32)(unsafe.Add(a, uint32(l1))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1
		goto b
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if F != 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, _consts[115]))
	if H != 0 {
		goto z
	}
A:
	Q = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[Q].(func(*base.Module, int32))(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l1
	goto b
y:
	Fn19856(m, b, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
z:
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25702016
	N = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = N - J
	O = 25702052
	P = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = P - 1
	goto A
u:
	Fn19922(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto v
m:
	s = 31
	if uint64(c) <= uint64(s) {
		goto B
	}
	t = c
C:
	o = base.I32_wrap_i64(t) + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o <= X {
		goto D
	}
	aa = Fn19918(m, l0, o, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		h = 7
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = ac
E:
	i = base.I32_wrap_i64(c)
	if i != 0 {
		goto F
	}
G:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+i))) = uint8(ae)
	g = d
	goto c
B:
	t = s
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	Z = Y & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(Z)
	q = p
	goto E
F:
	base.MemoryCopy(m, q, l1, i)
	goto G
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == 0 {
		goto p
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(ai) <= uint32(l1) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(aj) <= uint32(l1) {
		j = 128
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(l1) < uint32(ak) {
		goto e
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+310)))
	j = al
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	g = d
	goto c
e:
	am = *(*int32)(unsafe.Add(a, _consts[117]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = an
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	g = d | 8192
	goto c
}
func Fn20438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, ab, ac, A, ad, ae, af, h, E, i, F, j, c, ag, G int32
	var B, ah, k, l, n, H, I, ai, J, K, L, aj, o, N, p, d int32
	var ak, O, C, al, q, r, s, P, Q, am, R, S, T, an, t, u int32
	var U, v, e, ao, V, D, ap, w, x, y, W, X, aq, Y, Z, aa int32
	var ar, z int32
	var f int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = Fn20562(m, l0, l1, 1, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	Fn20319(m, g, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return 0
e:
	i = E*48 + h - 40
	if l3 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if F == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = Fn19876(m, g, base.I64_extend_i32_u(j)+1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if j != 0 {
		goto i
	}
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c))) = uint8(G)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(B)+uint32(_consts[120]))))
	if G <= ah {
		goto b
	}
	if B == 91 {
		goto k
	}
	k = B
l:
	l = c
	n = 1
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	if k == H {
		goto n
	}
	J = n
	K = H
o:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(K)
	L = 1
	l = l + L
	n = J + L
	goto m
p:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	h = b
	E = 1
	goto e
g:
	b = Fn19876(m, g, 56)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
	return 0
a:
	return 0
h:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	h = A
	E = ae
	goto e
f:
	u = 0
	if l2 == u {
		z = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U == 0 {
		z = u
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = Fn19876(m, g, base.I64_extend_i32_u(v)+1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if e == 0 {
		z = u
		goto c
	}
	if v != 0 {
		goto q
	}
r:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(V)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(D)+uint32(_consts[120]))))
	if ap < V {
		goto s
	}
t:
	z = e
c:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	o = 0
	if l2 == o {
		t = o
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N == 0 {
		t = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = Fn19876(m, g, base.I64_extend_i32_u(p)+1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d == 0 {
		t = o
		goto d
	}
	if p != 0 {
		goto u
	}
v:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(p+d))) = uint8(O)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[120]))))
	if al < O {
		goto w
	}
x:
	t = d
d:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = t
	return h
i:
	base.MemoryCopy(m, c, F, j)
	goto j
k:
	k = 93
	goto l
y:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aj)
	goto b
n:
	I = n + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	if ai != k {
		goto y
	}
	J = I
	K = k
	goto o
u:
	base.MemoryCopy(m, d, N, p)
	goto v
w:
	if C == 91 {
		goto z
	}
	q = C
A:
	r = d
	s = 1
B:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s+d))))
	if q == P {
		goto C
	}
	R = s
	S = P
D:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(S)
	T = 1
	r = r + T
	s = R + T
	goto B
z:
	q = 93
	goto A
E:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(an)
	goto x
C:
	Q = s + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+Q))))
	if am != q {
		goto E
	}
	R = Q
	S = q
	goto D
q:
	base.MemoryCopy(m, e, U, v)
	goto r
s:
	if D == 91 {
		goto F
	}
	w = D
G:
	x = e
	y = 1
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y+e))))
	if w == W {
		goto I
	}
	Y = y
	Z = W
J:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Z)
	aa = 1
	x = x + aa
	y = Y + aa
	goto H
F:
	w = 93
	goto G
K:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ar)
	goto t
I:
	X = y + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+X))))
	if aq != w {
		goto K
	}
	Y = X
	Z = w
	goto J
}
func Fn20792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, g, w, x, N, O, P, Q, b, k, l, n, o, p, q, r int32
	var e, f, R, c, d, S, T, y, z, A, U, s, t, B, h, u int32
	var C, D, E, V, F, i, G, W, X, H, I, Y, Z, J, K, j int32
	var aa, ab, ac int32
	var L int64
	v = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == v {
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	x = 514
	if w&x != x {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if N != 1 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = O
g:
	if b == 0 {
		goto c
	}
	if b != 0 {
		goto h
	}
i:
	K = 0
j:
	L = base.I64_extend_i32_u(K)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if aa&144 != 0 {
		goto k
	}
	ac = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(j))) = L
c:
	return
d:
	if w&1 != 0 {
		goto c
	}
	P = Fn19870(m, g, 1)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = P
		goto g
	}
l:
	return
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k == 0 {
		goto m
	}
	if k&223 != 83 {
		goto n
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if l == 0 {
		goto o
	}
	if l&223 != 81 {
		goto p
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if n == 0 {
		goto q
	}
	if n&223 != 76 {
		goto r
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if o == 0 {
		goto s
	}
	if o&223 != 73 {
		goto t
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p == 0 {
		goto u
	}
	if p&223 != 84 {
		goto v
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if q == 0 {
		goto w
	}
	if q&223 != 69 {
		goto x
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if r == 0 {
		goto y
	}
	if r == 95 {
		z = 7
		goto z
	}
	e = r + 23762144
	f = 9004998
b:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	c = f
	d = R
a:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[121]))))
	if d == T {
		goto A
	}
	y = 0
B:
	z = y
z:
	A = z + b
	U = Fn27955(m, A)
	a = m.M
	s = U & 1073741823
	t = v
C:
	B = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[122])))
	if s == 0 {
		goto e
	}
	h = B
	u = A
	C = s + 1
D:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if D != 0 {
		goto E
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[121]))))
	H = 0
	I = X
F:
	if H != I {
		goto f
	}
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s+B))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[120]))))
	if Z&70 != 0 {
		goto f
	}
	K = 1
	goto j
m:
	c = 9004992
	d = 0
	goto a
n:
	e = k + 23762144
	f = 9004992
	goto b
o:
	c = 9004993
	d = 0
	goto a
p:
	e = l + 23762144
	f = 9004993
	goto b
q:
	c = 9004994
	d = 0
	goto a
r:
	e = n + 23762144
	f = 9004994
	goto b
s:
	c = 9004995
	d = 0
	goto a
t:
	e = o + 23762144
	f = 9004995
	goto b
u:
	c = 9004996
	d = 0
	goto a
v:
	e = p + 23762144
	f = 9004996
	goto b
w:
	c = 9004997
	d = 0
	goto a
x:
	e = q + 23762144
	f = 9004997
	goto b
y:
	c = 9004998
	d = 0
	goto a
A:
	y = 7
	goto B
f:
	J = t + 1
	if J != 43 {
		t = J
		goto C
	}
	goto i
E:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[121]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[121]))))
	if E != F {
		H = E
		I = F
		goto F
	}
	i = 1
	G = C - i
	if uint32(i) < uint32(G) {
		h = h + i
		u = u + i
		C = G
		goto D
	}
	goto e
k:
	Fn19920(m, j, L)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto l
	}
	return
}
func Fn20905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cw, b, cx, cy, cz, cA, i, cB, cC, cD, T, cE, U, V, cF, W int32
	var I, X, Y, Z, aa, ab, cG, cH, cI, cJ, cK, J, cL, ac, ad, cM int32
	var j, cN, cO, cP, ae, cQ, af, ag, cR, ah, K, ai, aj, ak, al, am int32
	var cS, cT, cU, cV, cW, L, cX, an, ao, cY, N, ap, cZ, c, c0, c1 int32
	var aq, ar, c2, c3, as, at, w, au, c4, c5, c6, av, aw, c7, ax, ay int32
	var c8, az, c9, da, db, dc, dd, aA, aB, de, aC, df, C, D, dg, d int32
	var dh, di, aD, aE, dj, dk, aF, aG, x, aH, dl, dm, dn, aI, aJ, do int32
	var aK, aL, dp, aM, dq, dr, ds, dt, du, aN, aO, dv, aP, E, aQ, aR int32
	var aS, dw, dx, O, aT, dy, e, dz, dA, aU, aV, dB, dC, aW, aX, y int32
	var aY, dD, dE, dF, aZ, a0, dG, a1, a2, dH, a3, dI, dJ, dK, dL, dM int32
	var a4, a5, dN, a6, a7, a8, P, dO, f, dP, dQ, a9, ba, dR, dS, bb int32
	var bc, z, bd, dT, dU, dV, be, bf, dW, bg, bh, dX, bi, dY, dZ, d0 int32
	var d1, d2, bj, bk, d3, d4, bl, F, G, d5, g, d6, d7, bm, bn, d8 int32
	var d9, bo, bp, A, bq, ea, eb, ec, br, bs, ed, bt, bu, ee, bv, ef int32
	var eg, eh, ei, ej, bw, bx, ek, by, H, bz, bA, bB, el, em, Q, bC int32
	var en, h, eo, ep, bD, bE, eq, er, bF, bG, B, bH, es, et, eu, bI int32
	var bJ, ev, bK, bL, ew, bM, ex, ey, ez, eA, eB, bN, bO, eC, bP, bQ int32
	var bR, bS, bT, bU, k, eD, eE, eF, bV, eG, bW, bX, eH, bY, R, bZ int32
	var b0, b1, b2, b3, eI, eJ, eK, eL, eM, S, eN, b4, b5, eO, b6, eP int32
	var eQ, eR int32
	var b7, n, b8, eS, eT, b9, o, ca, eU, eV, l, eW, p, cb, cc, q int64
	var cd, ce, cf, r, cg, ch, ci, cj, s, ck, cl, t, cm, cn, co, u int64
	var cp, cq, cr, cs, ct, cu, v, cv, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6 float64
	cw = m.G0
	b = cw - 160
	m.G0 = b
	cx = Fn20897(m, l0, 1, l2, b+112)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto h
	}
	cz = Fn20897(m, l0, 1, l2+4, b - -64)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto h
	}
	i = b + 112
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+41)))
	if cB != 0 {
		goto i
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if cC == 0 {
		goto l
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(i)))
	if 464269060800000 <= uint64(b7) {
		goto m
	}
	b8 = base.I64_div_u_s(b7+43200000, int64(86400000))
	T = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(b8), float64(32044.75)), float64(36524.25)))
	cE = base.I32_div_s(T+48, int32(-4))
	U = base.I32_wrap_i64(b8) + T + cE + 1498
	V = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(U), float64(-122.1)), float64(365.25)))
	cF = base.I32_div_u_s(V&32767*36525, int32(100))
	W = U - cF
	I = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(W), float64(30.6001)))
	if I < 14 {
		goto n
	}
	X = -13
o:
	Y = X + I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(I), float64(30.6001)))
	if 2 < Y {
		goto p
	}
	Z = -4715
q:
	aa = Z + V
	ab = 8
r:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+41)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(i+ab))) = aa
i:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+42)))
	if cH == 0 {
		goto s
	}
t:
	j = b - -64
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	if cN != 0 {
		goto j
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if cO == 0 {
		goto u
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(j)))
	if 464269060800000 <= uint64(b9) {
		goto v
	}
	ca = base.I64_div_u_s(b9+43200000, int64(86400000))
	ae = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ca), float64(32044.75)), float64(36524.25)))
	cQ = base.I32_div_s(ae+48, int32(-4))
	af = base.I32_wrap_i64(ca) + ae + cQ + 1498
	ag = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(af), float64(-122.1)), float64(365.25)))
	cR = base.I32_div_u_s(ag&32767*36525, int32(100))
	ah = af - cR
	K = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(ah), float64(30.6001)))
	if K < 14 {
		goto w
	}
	ai = -13
x:
	aj = ai + K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(K), float64(30.6001)))
	if 2 < aj {
		goto y
	}
	ak = -4715
z:
	al = ak + ag
	am = 8
A:
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+41)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(j+am))) = al
j:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+42)))
	if cT == 0 {
		goto B
	}
C:
	l = *(*int64)(unsafe.Add(a, uint32(b)+112))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if eW <= l {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a8 != P {
		goto E
	}
F:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	F = d4 - bl
	if F < 0 {
		goto G
	}
	G = F
H:
	if G != 0 {
		goto I
	}
J:
	by = a8 - P + F>>31
	co = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if co < l {
		goto K
	}
	bP = G
	bQ = by
	cs = co
L:
	bR = bP
	bS = bQ
	ct = cs - l
	bT = 45
M:
	bU = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+153)) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ct + 148699540800000
	k = b + 112
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+41)))
	if eD != 0 {
		goto k
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if eE == 0 {
		goto N
	}
	cu = *(*int64)(unsafe.Add(a, uint32(k)))
	if 464269060800000 <= uint64(cu) {
		goto O
	}
	cv = base.I64_div_u_s(cu+43200000, int64(86400000))
	bV = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(cv), float64(32044.75)), float64(36524.25)))
	eG = base.I32_div_s(bV+48, int32(-4))
	bW = base.I32_wrap_i64(cv) + bV + eG + 1498
	bX = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(bW), float64(-122.1)), float64(365.25)))
	eH = base.I32_div_u_s(bX&32767*36525, int32(100))
	bY = bW - eH
	R = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(bY), float64(30.6001)))
	if R < 14 {
		goto P
	}
	bZ = -13
Q:
	b0 = bZ + R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bY - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(R), float64(30.6001)))
	if 2 < b0 {
		goto R
	}
	b1 = -4715
S:
	b2 = b1 + bX
	b3 = 8
T:
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+41)) = uint8(eI)
	*(*int32)(unsafe.Add(a, uint32(k+b3))) = b2
k:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+42)))
	if eJ == 0 {
		goto U
	}
V:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = eZ
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(b+24))) = e6
	b6 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bR
	eP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eP - 1
	Fn19872(m, b+40, 8771826, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	Fn20790(m, l0, b+40)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
h:
	m.G0 = b + 160
	return
a:
	return
l:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4294969296
	aa = 1
	ab = 16
	goto r
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(i))) = n
	cD = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(cD)
	goto i
n:
	X = -1
	goto o
p:
	Z = -4716
	goto q
s:
	Fn20898(m, i)
	a = m.M
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+42)) = uint8(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	cK = cJ & 254
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(cK)
	eS = *(*int64)(unsafe.Add(a, uint32(i)))
	eT = base.I64_rem_s(eS+43200000, int64(86400000))
	J = base.I32_wrap_i64(eT)
	cL = base.I32_div_s(J, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cL
	ac = 60000
	ad = base.I32_div_s(J, ac)
	cM = base.I32_rem_s(base.I32_extend16_s(ad), int32(60))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cM
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_div(base.F64_convert_i32_s(J-ad*ac), float64(1000))
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4294969296
	al = 1
	am = 16
	goto A
v:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(j))) = o
	cP = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(cP)
	goto j
w:
	ai = -1
	goto x
y:
	ak = -4716
	goto z
B:
	Fn20898(m, j)
	a = m.M
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	cW = cV & 254
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(cW)
	eU = *(*int64)(unsafe.Add(a, uint32(j)))
	eV = base.I64_rem_s(eU+43200000, int64(86400000))
	L = base.I32_wrap_i64(eV)
	cX = base.I32_div_s(L, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cX
	an = 60000
	ao = base.I32_div_s(L, an)
	cY = base.I32_rem_s(base.I32_extend16_s(ao), int32(60))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cY
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_div(base.F64_convert_i32_s(L-ao*an), float64(1000))
	goto C
D:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N != ap {
		goto W
	}
X:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	df = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = aC - df
	if C < 0 {
		goto Y
	}
	D = C
Z:
	if D != 0 {
		goto aa
	}
ab:
	aP = N - ap + C>>31
	cf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if l < cf {
		goto ac
	}
	a6 = D
	a7 = aP
	cj = cf
ad:
	bR = a6
	bS = a7
	ct = l - cj
	bT = 43
	goto M
W:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	c = b - -64
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if c0 != 0 {
		goto b
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if c1 == 0 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ar-10000) < 4294952583 {
		goto af
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = ar
	at = c2
	w = c3
ag:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if au&1 == 0 {
		goto ah
	}
af:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	c4 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(c4)
ai:
	goto X
b:
	goto ai
ah:
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(c5)
	c6 = base.B2i32(w < 3)
	if w < 3 {
		goto aj
	}
	av = w
ak:
	aw = 306001
	c7 = base.I32_div_s(av*aw+aw, int32(10000))
	ax = as - c6
	ay = 100
	c8 = base.I32_div_u_s(ax*36525+172251900, ay)
	az = (ax + 4800) & 65535
	c9 = base.I32_div_u_s(az, ay)
	da = base.I32_div_u_s(az, int32(400))
	cb = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(at+c7+c8-c9+da+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cb
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if db == 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e0 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	cc = base.I64_extend_i32_s(dc*60000+dd*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e0, float64(1000)), float64(0.5))) + cb)
	*(*int64)(unsafe.Add(a, uint32(c))) = cc
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA == 0 {
		goto b
	}
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	de = au&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(de)
	*(*int64)(unsafe.Add(a, uint32(c))) = cc - base.I64_extend_i32_s(aA*60000)
	goto b
ae:
	aq = 1
	as = 2000
	at = aq
	w = aq
	goto ag
aj:
	av = w + 12
	goto ak
Y:
	D = C + 12
	goto Z
aa:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	d = b - -64
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if dh != 0 {
		goto c
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	if di == 0 {
		goto al
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aE-10000) < 4294952583 {
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = aE
	aG = dj
	x = dk
an:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if aH&1 == 0 {
		goto ao
	}
am:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	dl = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(dl)
ap:
	goto ab
c:
	goto ap
ao:
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(dm)
	dn = base.B2i32(x < 3)
	if x < 3 {
		goto aq
	}
	aI = x
ar:
	aJ = 306001
	do = base.I32_div_s(aI*aJ+aJ, int32(10000))
	aK = aF - dn
	aL = 100
	dp = base.I32_div_u_s(aK*36525+172251900, aL)
	aM = (aK + 4800) & 65535
	dq = base.I32_div_u_s(aM, aL)
	dr = base.I32_div_u_s(aM, int32(400))
	cd = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(aG+do+dp-dq+dr+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cd
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	if ds == 0 {
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	du = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e1 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	ce = base.I64_extend_i32_s(dt*60000+du*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e1, float64(1000)), float64(0.5))) + cd)
	*(*int64)(unsafe.Add(a, uint32(d))) = ce
	aN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aN == 0 {
		goto c
	}
	aO = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+41)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	dv = aH&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(dv)
	*(*int64)(unsafe.Add(a, uint32(d))) = ce - base.I64_extend_i32_s(aN*60000)
	goto c
al:
	aD = 1
	aF = 2000
	aG = aD
	x = aD
	goto an
aq:
	aI = x + 12
	goto ar
ac:
	E = D
	aQ = aP
as:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR - aS
	if aR <= aS {
		goto at
	}
au:
	dx = base.B2i32(E <= 0)
	if E <= 0 {
		goto av
	}
	O = E - 1
aw:
	aT = aQ - dx
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dy)
	e = b - -64
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if dz != 0 {
		goto d
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if dA == 0 {
		goto ax
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aV-10000) < 4294952583 {
		goto ay
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = aV
	aX = dB
	y = dC
az:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if aY&1 == 0 {
		goto aA
	}
ay:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	dD = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(dD)
aB:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if l < ci {
		E = O
		aQ = aT
		goto as
	}
	a6 = O
	a7 = aT
	cj = ci
	goto ad
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 12
	dw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw - 1
	goto au
av:
	O = 11
	goto aw
d:
	goto aB
aA:
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(dE)
	dF = base.B2i32(y < 3)
	if y < 3 {
		goto aC
	}
	aZ = y
aD:
	a0 = 306001
	dG = base.I32_div_s(aZ*a0+a0, int32(10000))
	a1 = aW - dF
	a2 = 100
	dH = base.I32_div_u_s(a1*36525+172251900, a2)
	a3 = (a1 + 4800) & 65535
	dI = base.I32_div_u_s(a3, a2)
	dJ = base.I32_div_u_s(a3, int32(400))
	cg = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(aX+dG+dH-dI+dJ+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cg
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if dK == 0 {
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e2 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	ch = base.I64_extend_i32_s(dL*60000+dM*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e2, float64(1000)), float64(0.5))) + cg)
	*(*int64)(unsafe.Add(a, uint32(e))) = ch
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if a4 == 0 {
		goto d
	}
	a5 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+41)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a5
	dN = aY&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(dN)
	*(*int64)(unsafe.Add(a, uint32(e))) = ch - base.I64_extend_i32_s(a4*60000)
	goto d
ax:
	aU = 1
	aW = 2000
	aX = aU
	y = aU
	goto az
aC:
	aZ = y + 12
	goto aD
E:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dO)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	f = b - -64
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if dP != 0 {
		goto e
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if dQ == 0 {
		goto aE
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ba-10000) < 4294952583 {
		goto aF
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = ba
	bc = dR
	z = dS
aG:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if bd&1 == 0 {
		goto aH
	}
aF:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	dT = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(dT)
aI:
	goto F
e:
	goto aI
aH:
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(dU)
	dV = base.B2i32(z < 3)
	if z < 3 {
		goto aJ
	}
	be = z
aK:
	bf = 306001
	dW = base.I32_div_s(be*bf+bf, int32(10000))
	bg = bb - dV
	bh = 100
	dX = base.I32_div_u_s(bg*36525+172251900, bh)
	bi = (bg + 4800) & 65535
	dY = base.I32_div_u_s(bi, bh)
	dZ = base.I32_div_u_s(bi, int32(400))
	ck = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bc+dW+dX-dY+dZ+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ck
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	if d0 == 0 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e3 = *(*float64)(unsafe.Add(a, uint32(f)+32))
	cl = base.I64_extend_i32_s(d1*60000+d2*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e3, float64(1000)), float64(0.5))) + ck)
	*(*int64)(unsafe.Add(a, uint32(f))) = cl
	bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bj == 0 {
		goto e
	}
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+41)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bk
	d3 = bd&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(d3)
	*(*int64)(unsafe.Add(a, uint32(f))) = cl - base.I64_extend_i32_s(bj*60000)
	goto e
aE:
	a9 = 1
	bb = 2000
	bc = a9
	z = a9
	goto aG
aJ:
	be = z + 12
	goto aK
G:
	G = F + 12
	goto H
I:
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(d5)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	g = b - -64
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if d6 != 0 {
		goto f
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if d7 == 0 {
		goto aL
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bn-10000) < 4294952583 {
		goto aM
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = bn
	bp = d8
	A = d9
aN:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if bq&1 == 0 {
		goto aO
	}
aM:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(g))) = t
	ea = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(ea)
aP:
	goto J
f:
	goto aP
aO:
	eb = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(eb)
	ec = base.B2i32(A < 3)
	if A < 3 {
		goto aQ
	}
	br = A
aR:
	bs = 306001
	ed = base.I32_div_s(br*bs+bs, int32(10000))
	bt = bo - ec
	bu = 100
	ee = base.I32_div_u_s(bt*36525+172251900, bu)
	bv = (bt + 4800) & 65535
	ef = base.I32_div_u_s(bv, bu)
	eg = base.I32_div_u_s(bv, int32(400))
	cm = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bp+ed+ee-ef+eg+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cm
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if eh == 0 {
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e4 = *(*float64)(unsafe.Add(a, uint32(g)+32))
	cn = base.I64_extend_i32_s(ei*60000+ej*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e4, float64(1000)), float64(0.5))) + cm)
	*(*int64)(unsafe.Add(a, uint32(g))) = cn
	bw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bw == 0 {
		goto f
	}
	bx = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+41)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bx
	ek = bq&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(ek)
	*(*int64)(unsafe.Add(a, uint32(g))) = cn - base.I64_extend_i32_s(bw*60000)
	goto f
aL:
	bm = 1
	bo = 2000
	bp = bm
	A = bm
	goto aN
aQ:
	br = A + 12
	goto aR
K:
	H = G
	bz = by
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA + 1
	if 12 <= bA {
		goto aT
	}
aU:
	em = base.B2i32(H <= 0)
	if H <= 0 {
		goto aV
	}
	Q = H - 1
aW:
	bC = bz - em
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(en)
	h = b - -64
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if eo != 0 {
		goto g
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h)+41)))
	if ep == 0 {
		goto aX
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bE-10000) < 4294952583 {
		goto aY
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	er = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = bE
	bG = eq
	B = er
aZ:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if bH&1 == 0 {
		goto a0
	}
aY:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(h))) = u
	es = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(es)
a1:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if cr < l {
		H = Q
		bz = bC
		goto aS
	}
	bP = Q
	bQ = bC
	cs = cr
	goto L
aT:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	el = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = el + bB
	goto aU
aV:
	Q = 11
	goto aW
g:
	goto a1
a0:
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(et)
	eu = base.B2i32(B < 3)
	if B < 3 {
		goto a2
	}
	bI = B
a3:
	bJ = 306001
	ev = base.I32_div_s(bI*bJ+bJ, int32(10000))
	bK = bF - eu
	bL = 100
	ew = base.I32_div_u_s(bK*36525+172251900, bL)
	bM = (bK + 4800) & 65535
	ex = base.I32_div_u_s(bM, bL)
	ey = base.I32_div_u_s(bM, int32(400))
	cp = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bG+ev+ew-ex+ey+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cp
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if ez == 0 {
		goto g
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e5 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	cq = base.I64_extend_i32_s(eA*60000+eB*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(e5, float64(1000)), float64(0.5))) + cp)
	*(*int64)(unsafe.Add(a, uint32(h))) = cq
	bN = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bN == 0 {
		goto g
	}
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+41)) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bO
	eC = bH&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(eC)
	*(*int64)(unsafe.Add(a, uint32(h))) = cq - base.I64_extend_i32_s(bN*60000)
	goto g
aX:
	bD = 1
	bF = 2000
	bG = bD
	B = bD
	goto aZ
a2:
	bI = B + 12
	goto a3
N:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294969296
	b2 = 1
	b3 = 16
	goto T
O:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k))) = v
	eF = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(eF)
	goto k
P:
	bZ = -1
	goto Q
R:
	b1 = -4716
	goto S
U:
	Fn20898(m, k)
	a = m.M
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+42)) = uint8(eK)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	eM = eL & 254
	*(*uint8)(unsafe.Add(a, uint32(k)+44)) = uint8(eM)
	eX = *(*int64)(unsafe.Add(a, uint32(k)))
	eY = base.I64_rem_s(eX+43200000, int64(86400000))
	S = base.I32_wrap_i64(eY)
	eN = base.I32_div_s(S, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = eN
	b4 = 60000
	b5 = base.I32_div_s(S, b4)
	eO = base.I32_rem_s(base.I32_extend16_s(b5), int32(60))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = eO
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_div(base.F64_convert_i32_s(S-b5*b4), float64(1000))
	goto V
}
func Fn20923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, o, B, C, D, E, F, d, p, G, q, H, I, J, K int32
	var L, g, N, O, P, Q, R, S, T, U, V, W, X, r, Y, Z int32
	var aa, e, s, t, ab, ac, ad, ae, af, c, j, h, ag, ah, u, ai int32
	var aj, ak, f, al, am, an, ao, ap, aq, v, ar, as, at, w, au, k int32
	var av, aw, ax int32
	var x, ay, y, i, az, l, aA, z, aB, n int64
	_, _, _, _ = C, I, R, T
	A = m.G0
	b = A - 128
	m.G0 = b
	if l1&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	E = 123
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(E)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(F)
	if l1 <= 0 {
		n = x
		goto e
	}
	d = l2
	p = 0
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = int64(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	if int64(1)<<(uint(ay)%64)&1125899907104772 == 0 {
		goto l
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if i == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = X + base.I32_wrap_i64(i)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r-1))))
	if Y&223 == 91 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(az) <= uint64(i) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i + 1
	aa = 44
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	t = 514
	if s&t != t {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if ab != 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = e
	j = ac
g:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if h&2 == 0 {
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ag != 1 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = ah
b:
	Fn20406(m, b, j, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(aA) <= uint64(l) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = 58
	*(*uint8)(unsafe.Add(a, uint32(an+base.I32_wrap_i64(l)))) = uint8(ao)
i:
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn20917(m, b, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = p + 2
	if v < l1 {
		d = d + 8
		p = v
		goto k
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(z) < uint64(aB) {
		n = z
		goto e
	}
	Fn20404(m, b, 125)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
o:
	w = 0
	Fn20402(m, b, w, w)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = 74
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	ax = aw | 2048
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ax)
c:
	m.G0 = b + 128
	return
j:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn19921(m, B, 8503664, -1, o, -1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = 125
	*(*uint8)(unsafe.Add(a, uint32(as+base.I32_wrap_i64(n)))) = uint8(at)
	goto o
l:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = Fn19921(m, H, 9018054, -1, q, -1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = L - 8
	y = *(*int64)(unsafe.Add(a, uint32(g)))
	if 2 <= uint64(y) {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, _consts[115]))
	if N != 0 {
		goto q
	}
r:
	V = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[V].(func(*base.Module, int32))(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(g))) = y - 1
	goto c
q:
	O = *(*int32)(unsafe.Add(a, _consts[117]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25702016
	S = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = S - P
	T = 25702052
	U = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = U - 1
	goto r
m:
	Fn20404(m, b, 44)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
f:
	if s&1 != 0 {
		c = e
		j = 0
		goto g
	}
	ad = Fn19870(m, e, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	c = af
	j = ad
	goto g
h:
	if h&16 != 0 {
		goto s
	}
	if h&1 != 0 {
		f = 0
		goto b
	}
	aj = Fn19987(m, c, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = aj
	goto b
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h&1024 == 0 {
		f = u
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	f = ai + u
	goto b
n:
	Fn20404(m, b, 58)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn21006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, g, H, I, J, j, s, t, u, v, K, w, L, e, b int32
	var k, N, x, O, l, P, Q, R, S, T, n, y, U, V, W, X int32
	var Y, Z, h, aa, ab, ac, z, ad, ae, af, ag, A, ah, ai, c, o int32
	var aj, B, ak, p, al, am, an, q, ao, C, ap, aq, ar, as, at, au int32
	var av, aw, D, ax, ay, az, aA, aB, f int32
	var aC, E, aD, aE, aF, i, aG, F, aH, aI, aJ, r int64
	_ = S
	G = m.G0
	d = G - 32
	m.G0 = d
	g = l0 + 48
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H == 0 {
		goto h
	}
i:
	w = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if L&2 == w {
		f = w
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aC {
		goto j
	}
k:
	x = Fn19915(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(P)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Q = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if x == l {
		goto l
	}
m:
	S = Fn19916(m, k, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 5 <= U {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(X)+24))
	i = aF
d:
	Y = Fn20025(m, n, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+100))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if aa&144 != 0 {
		goto p
	}
	ac = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(h))) = i
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+108))
	*(*int32)(unsafe.Add(a, uint32(z)+108)) = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = Fn19905(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+108))
	*(*int32)(unsafe.Add(a, uint32(A)+108)) = ah - 1
	if af == 100 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < aG {
		goto r
	}
s:
	B = Fn19915(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(al)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	am = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	if B == p {
		goto t
	}
u:
	q = Fn19916(m, o, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if q != 0 {
		goto v
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C != 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 5 <= ap {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(at)+24))
	r = aJ
g:
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	Fn20997(m, e, 8568178, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = 267
b:
	m.G0 = d + 32
	return f
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == 5 {
		goto y
	}
	j = 2
z:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if l1 != 0 {
		goto A
	}
	u = 0
B:
	v = Fn20998(m, t, j, g, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if v != 0 {
		f = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t+j<<2)+32)) = 0
	goto i
y:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = base.B2i32(J != 0)
	goto z
A:
	u = s + 8
	goto B
a:
	return 0
j:
	Fn19914(m, k, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if R == 0 {
		goto c
	}
	goto m
n:
	aD = *(*int64)(unsafe.Add(a, uint32(y)+8))
	i = aD
	goto d
o:
	aE = Fn19906(m, n, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = aE
	goto d
p:
	Fn19920(m, h, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ai & -3
	f = 0
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+160))
	if ax == 0 {
		f = q
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	az = Fn19928(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	Fn20997(m, e, 8580213, d+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = q
	goto b
r:
	Fn19914(m, o, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if an == 0 {
		goto f
	}
	goto u
w:
	aH = *(*int64)(unsafe.Add(a, uint32(C)+8))
	r = aH
	goto g
x:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = Fn19906(m, aq, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = aI
	goto g
}
func Fn21016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, as, b, L, N, at, i, e, j, h, k, au, p, d, y, q int32
	var r, av, O, P, s, aw, z, A, Q, B, C, R, ax, S, T, t int32
	var u, l, D, v, U, V, c, W, E, X, w, Y, Z, F, aa, ab int32
	var ac, n, G, ay, ad, x, az, aA, ae, aB, aC, aD, aE, H, af, ag int32
	var aF, f, g int32
	var ah, ai, aj, ak, aG, aH, aI, aJ, I, aK, aL, aM, aN, J, al, am int64
	var an, ao, aO, ap, aP, aq, K, ar, aQ int64
	_, _, _ = au, av, aw
	o = 0
	as = m.G0
	b = as - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l2 <= o {
		f = L
		g = o
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if at != 0 {
		f = N
		g = o
		goto a
	}
	i = l3
	e = N
	j = o
f:
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	au = base.B2i32(k <= h)
	if k <= h {
		B = h
		C = h
		goto b
	}
	p = e + 36
	d = h
	y = h
	q = 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(p-4)))
	if r != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = base.B2i32(d < s)
	if d < s {
		goto i
	}
	z = d
j:
	if d < s {
		goto k
	}
	A = y
l:
	Q = q + 1
	if k != Q {
		p = p + 12
		d = z
		y = A
		q = Q
		goto g
	}
	B = z
	C = A
b:
	if B < i {
		goto m
	}
	x = C
n:
	Fn21018(m, l0, b+8, x, b+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aA != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ae+x*12)+32))
	if aB != 0 {
		goto d
	}
	Fn21131(m, l0, x+1, ae)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aD <= 0 {
		goto o
	}
	H = 1
	if i == H {
		goto p
	}
	af = i
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aF == 0 {
		i = af
		e = ag
		j = H
		goto f
	}
	f = ag
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.G0 = b + 16
	return g
h:
	av = base.B2i32(d < r)
	if d < r {
		goto r
	}
	O = d
s:
	if d < r {
		goto t
	}
	P = y
u:
	B = O
	C = P
	goto b
r:
	O = i
	goto s
t:
	P = q
	goto u
i:
	z = s
	goto j
k:
	A = q
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if ax == 0 {
		f = e
		g = j
		goto a
	}
	if k <= h {
		f = e
		g = j
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+152))
	if S <= 0 {
		f = e
		g = j
		goto a
	}
	T = 0
	t = -1
	u = T
	l = T
v:
	D = e + 32 + u*12
	v = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if v <= 0 {
		n = t
		G = l
		goto e
	}
	U = v & 3
	V = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(v) < 4 {
		goto w
	}
	ai = 0
	c = V
	W = 0
	aj = ai
	ak = ai
x:
	aG = *(*int64)(unsafe.Add(a, uint32(c+208)))
	aH = *(*int64)(unsafe.Add(a, uint32(c+152)))
	aI = *(*int64)(unsafe.Add(a, uint32(c+96)))
	aJ = *(*int64)(unsafe.Add(a, uint32(c+40)))
	I = aG + (aH + (aI + (aJ + ak)))
	aK = *(*int64)(unsafe.Add(a, uint32(c+216)))
	aL = *(*int64)(unsafe.Add(a, uint32(c+160)))
	aM = *(*int64)(unsafe.Add(a, uint32(c+104)))
	aN = *(*int64)(unsafe.Add(a, uint32(c+48)))
	J = aK + (aL + (aM + (aN + aj)))
	E = W + 4
	if v&2147483644 != E {
		c = c + 224
		W = E
		aj = J
		ak = I
		goto x
	}
	if U == 0 {
		K = J
		ar = I
		goto y
	}
	X = E
	al = J
	am = I
z:
	w = V + X*56 + 40
	Y = U
	an = al
	ao = am
A:
	aO = *(*int64)(unsafe.Add(a, uint32(w)))
	ap = aO + ao
	aP = *(*int64)(unsafe.Add(a, uint32(w+8)))
	aq = aP + an
	Z = Y - 1
	if Z != 0 {
		w = w + 56
		Y = Z
		an = aq
		ao = ap
		goto A
	}
	K = aq
	ar = ap
y:
	if K <= 0 {
		n = t
		G = l
		goto e
	}
	aQ = base.I64_div_s(ar*100, K)
	F = base.I32_wrap_i64(aQ)
	aa = base.B2i32(S <= F) & base.B2i32(l < F)
	if aa != 0 {
		goto B
	}
	ab = t
C:
	if aa != 0 {
		goto D
	}
	ac = l
E:
	n = ab
	G = ac
e:
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if ay == 0 {
		goto F
	}
G:
	if n < 0 {
		f = e
		g = j
		goto a
	}
	x = n
	goto n
w:
	ah = 0
	X = 0
	al = ah
	am = ah
	goto z
B:
	ab = u
	goto C
D:
	ac = F
	goto E
F:
	ad = u + 1
	if ad != k {
		t = n
		u = ad
		l = G
		goto v
	}
	goto G
c:
	return 0
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = aE
	g = 1
	goto a
p:
	af = 2
	goto q
}
func Fn21129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, t, u, v, w, j, b, x, y, z, A, B, C, D, E int32
	var F, G, k, c, H, I, J, K, L, N, O, P, Q, R, l, d int32
	var S, T, U, V, W, X, Y, Z, aa, ab, n, e, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, o, am, f, p, an, g, h, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, q, ay, i, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI int32
	_, _, _, _, _, _, _, _, _, _, _, _ = B, D, L, O, W, Y, ag, ai, as, au, aD, aF
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 5 <= s {
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u - 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v < 2 {
		goto b
	}
	Fn21132(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	j = l1 + 36
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	k = l1 + 12
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	l = l1 + 24
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	n = l1 + 76
	e = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if e != 0 {
		goto k
	}
l:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if o < am {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if i != 0 {
		goto o
	}
p:
	return
c:
	Fn21128(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	if x != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
q:
	y = *(*int32)(unsafe.Add(a, _consts[117]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25702016
	C = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = C - z
	D = 25702052
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = E - 1
	goto r
g:
	H = *(*int32)(unsafe.Add(a, _consts[115]))
	if H != 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
s:
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25702016
	N = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = N - J
	O = 25702052
	P = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = P - 1
	goto t
i:
	S = *(*int32)(unsafe.Add(a, _consts[115]))
	if S != 0 {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[aa].(func(*base.Module, int32))(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
u:
	T = *(*int32)(unsafe.Add(a, _consts[117]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25702016
	X = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = X - U
	Y = 25702052
	Z = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = Z - 1
	goto v
k:
	ac = *(*int32)(unsafe.Add(a, _consts[115]))
	if ac != 0 {
		goto w
	}
x:
	ak = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[ak].(func(*base.Module, int32))(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto l
w:
	ad = *(*int32)(unsafe.Add(a, _consts[117]))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 25702016
	ah = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = ah - ae
	ai = 25702052
	aj = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = aj - 1
	goto x
m:
	f = 16
	p = 0
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	g = an + f
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	q = p + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if q < ay {
		f = f + 32
		p = q
		goto y
	}
	goto n
z:
	ao = *(*int32)(unsafe.Add(a, _consts[115]))
	if ao != 0 {
		goto B
	}
C:
	aw = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[aw].(func(*base.Module, int32))(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, _consts[117]))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 25702016
	at = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = at - aq
	au = 25702052
	av = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = av - 1
	goto C
o:
	az = *(*int32)(unsafe.Add(a, _consts[115]))
	if az != 0 {
		goto D
	}
E:
	aH = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[aH].(func(*base.Module, int32))(m, i)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto p
D:
	aA = *(*int32)(unsafe.Add(a, _consts[117]))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 25702016
	aE = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = aE - aB
	aF = 25702052
	aG = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = aG - 1
	goto E
}
func Fn21192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, L, d, t, g, h, p, j, q, u, N, O, v, k, i, l int32
	var n, P, Q, R, S, w, T, U, V, o, W, X, Y, Z, aa, r int32
	var ab, ac, ad, s, ae, af, x, ag, b, ah, y, ai, z, aj, A, B int32
	var C, D, ak, E, al, F, G, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, e, f int32
	var H, I, J, K, ay, az int64
	_, _, _ = ac, as, au
	c = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	t = 9202713
	if l2 <= c {
		k = l1
		i = l2
		l = t
		goto c
	}
	g = l1
	h = l2
h:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto i
	}
	j = 0
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j+p))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[123]))))
	if q == u {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[121]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[121]))))
	if N == O {
		goto e
	}
	k = g
	i = h
	l = p
c:
	n = 7
	P = Fn19861(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = n
		f = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[115]))
	if R != 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, _consts[124]))
	x = m.T0[af].(func(*base.Module, int32) int32)(m, 148)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if x == 0 {
		e = n
		f = c
		goto b
	}
	b = x
f:
	base.MemoryFill(m, b, int32(0), int32(148))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, d+12, d+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if y != 0 {
		F = y
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = 1
	if i <= A {
		goto m
	}
	B = i
n:
	C = B - 1
	if C != 0 {
		goto o
	}
	D = 0
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, aj, D, C, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E != 0 {
		F = E
		goto g
	}
	e = 0
	f = b
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	m.G0 = d + 16
	return e
i:
	k = g
	i = h
	l = 0
	goto c
e:
	j = j + 1
	goto j
q:
	v = 1
	if v < h {
		g = g + 4
		h = h - v
		goto h
	}
	k = l1 + l2<<2
	i = 0
	l = t
	goto c
k:
	if q == 0 {
		goto q
	}
	goto e
a:
	return 0
l:
	S = *(*int32)(unsafe.Add(a, _consts[125]))
	w = m.T0[S].(func(*base.Module, int32) int32)(m, 148)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[126]))
	if uint32(U) <= 147 {
		goto r
	}
s:
	H = *(*int64)(unsafe.Add(a, _consts[127]))
	if H <= 0 {
		goto d
	}
	I = base.I64_extend_i32_s(w)
	J = int64(*(*uint32)(unsafe.Add(a, _consts[118])))
	if H-I <= J {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = 0
d:
	V = *(*int32)(unsafe.Add(a, _consts[124]))
	o = m.T0[V].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if o == 0 {
		e = n
		f = c
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[117]))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[118]))
	r = Y + aa
	*(*int32)(unsafe.Add(a, _consts[118])) = r
	ab = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(ab) < uint32(r) {
		goto u
	}
v:
	ac = 25702052
	ad = *(*int32)(unsafe.Add(a, _consts[119]))
	s = ad + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = s
	ae = *(*int32)(unsafe.Add(a, _consts[130]))
	if uint32(s) <= uint32(ae) {
		b = o
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = s
	b = o
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[126])) = 148
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[128])) = 1
	K = *(*int64)(unsafe.Add(a, _consts[131]))
	if K == 0 {
		goto d
	}
	if J < K-I {
		goto d
	}
	e = n
	f = c
	goto b
u:
	*(*int32)(unsafe.Add(a, _consts[129])) = r
	goto v
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G != 0 {
		goto w
	}
x:
	ao = *(*int32)(unsafe.Add(a, _consts[115]))
	if ao != 0 {
		goto y
	}
z:
	aw = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[aw].(func(*base.Module, int32))(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = F
	f = c
	goto b
m:
	B = A
	goto n
o:
	D = k + 4
	goto p
w:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[am].(func(*base.Module, int32))(m, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, _consts[117]))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 25702016
	at = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = at - aq
	au = 25702052
	av = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = av - 1
	goto z
}
func Fn21396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, c, k, Q, s, R, S, T, U, V, W, b, l, X, t, Y int32
	var Z, aa, ab, ac, ad, ae, af, u, ag, ah, ai, aj, n, v, ak, al int32
	var am, an, w, ao, ap, aq, ar, e, x, as, at, au, av, y, aw, ax int32
	var ay, az, f, g, z, A, B, o, C, aA, D, aB, h, E, aC, F int32
	var i, G, aD, H, aE, aF, aG, I, p, aH, aI, aJ, J, aK, q, aL int32
	var aM, aN, aO, aP, r, j, K, d, L, N, O int64
	_ = aE
	P = m.G0
	c = P - 144
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if l1 == 0 {
		q = k
		goto f
	}
	if k&1 == 0 {
		q = k
		goto f
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if Q&8 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if s != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, _consts[132]))
	if T <= 0 {
		goto d
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	Fn21455(m, l1, 8528888, c+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(W)+144))
	l = b + 1056
	Fn22133(m, l)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aN
	if b == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if X&8 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if t != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, _consts[132]))
	if aa <= 0 {
		goto c
	}
n:
	Fn21455(m, b, 8712273, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto a
	}
o:
	Fn21397(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == 0 {
		goto p
	}
	n = b + 1056
	Fn22133(m, n)
	a = m.M
	v = c + 32
	aO = *(*int64)(unsafe.Add(a, uint32(n)))
	aP = *(*int64)(unsafe.Add(a, uint32(v)))
	r = aO - aP
	if 9223372036854774 < r {
		goto q
	}
	if r < -9223372036854774 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+8))
	al = *(*int32)(unsafe.Add(a, uint32(v)+8))
	am = base.I32_div_s(ak-al, int32(1000))
	j = base.I64_extend_i32_s(am) + r*1000
g:
	if 0 <= j {
		goto s
	}
	e = c + 48
	x = c - -64
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = K
	if x == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(e))) = x
t:
	as = Fn21398(m, l0, c+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto u
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g = *(*int32)(unsafe.Add(a, uint32(c)+52))
	z = 1000
	A = 0 - base.I32_wrap_i64(j)
	if z <= A {
		goto v
	}
	B = A
w:
	d = base.I64_extend_i32_s(B)
	if f == 0 {
		goto e
	}
	if g == 0 {
		goto e
	}
	o = f
	C = g
x:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if aA == -1 {
		goto y
	}
	L = 2147483647
	if uint64(L) <= uint64(d) {
		goto z
	}
	N = d
A:
	if 0 < d {
		goto B
	}
	O = d >> 63
C:
	aB = Fn12023(m, f, g, base.I32_wrap_i64(O))
	a = m.M
	if aB <= 0 {
		goto h
	}
	h = f
	E = g
D:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == -1 {
		goto i
	}
	F = h + 6
	i = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if i&12288 == 0 {
		goto i
	}
	if i&4096 != 0 {
		goto E
	}
	G = int32(uint32(i)>>13) & 1
F:
	aD = i | G
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aD)
i:
	H = E - 1
	if H != 0 {
		h = h + 8
		E = H
		goto D
	}
h:
	Fn21792(m, c+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aG != 0 {
		goto o
	}
a:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 0 {
		goto G
	}
j:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	q = aK
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aL = q & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aL)
	m.G0 = c + 144
	return
k:
	R = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if R <= 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[132]))
	if 0 < S {
		goto l
	}
	goto d
b:
	return
m:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Y <= 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[132]))
	if 0 < Z {
		goto n
	}
	goto c
p:
	if b == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if af&8 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if u != 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, _consts[132]))
	if ai <= 0 {
		goto a
	}
I:
	Fn21455(m, b, 8402820, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
H:
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ag <= 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[132]))
	if 0 < ah {
		goto I
	}
	goto a
q:
	j = 9223372036854775807
	goto g
r:
	j = int64(-9223372036854775807 - 1)
	goto g
s:
	if b == 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if an&8 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if w != 0 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, _consts[132]))
	if aq <= 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8817262
	Fn21455(m, b, 8579339, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
J:
	ao = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ao <= 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[132]))
	if 0 < ap {
		goto K
	}
	goto a
u:
	Fn21792(m, c+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if av&8 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if y != 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, _consts[132]))
	if ay <= 0 {
		goto a
	}
M:
	Fn21455(m, b, 8902748, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
L:
	aw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aw <= 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[132]))
	if 0 < ax {
		goto M
	}
	goto a
v:
	B = z
	goto w
e:
	aE = Fn22137(m, d)
	a = m.M
	goto h
y:
	D = C - 1
	if D != 0 {
		o = o + 8
		C = D
		goto x
	}
	goto e
z:
	N = L
	goto A
B:
	O = N
	goto C
E:
	G = 3
	goto F
G:
	p = I
N:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn21569(m, p)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	Fn21394(m, b, aH, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J != 0 {
		p = J
		goto N
	}
	goto j
	goto j
}
func Fn21881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, C, D, f, H, g, I, t, c, u, h, J, K, o, L, i int32
	var N, O, p, P, b, Q, R, S, T, v, w, U, x, y, V, W int32
	var n, d, z, A, j, X, Y, q, Z, k, aa, ab, r, ac, l, ad int32
	var ae, af, ag, B, ah, s, ai, aj int32
	var e, E, ak, al, am, an, F, ao, ap int64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1756)))
	C = G & 1
	if C != 0 {
		goto i
	}
j:
	return C
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l1 + 1728
	H = m.G0
	g = H - 32
	m.G0 = g
	if D == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if I&1 == 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	t = g
	c = D
	u = g
g:
	E = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if e < E {
		goto k
	}
	if e <= E {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == 0 {
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if e <= al {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if O == 0 {
		b = i
		goto c
	}
	p = i
m:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = p
	P = *(*int32)(unsafe.Add(a, uint32(p+4)))
	t = p
	c = P
	goto g
a:
	m.G0 = g + 32
	goto j
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if am != e {
		goto a
	}
	if b != f {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == 0 {
		goto p
	}
	if y != 0 {
		goto q
	}
	B = 0
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ah
	s = B
d:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	aj = ai & 254
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto a
s:
	b = c
	goto c
b:
	goto s
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if ak <= e {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == 0 {
		b = h
		goto c
	}
	o = h
u:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	c = L
	u = o
	goto g
t:
	o = c
	goto u
l:
	p = c
	goto m
n:
	v = b
v:
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w == 0 {
		goto a
	}
	if w != f {
		v = w
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	s = b
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	an = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(x))) = an
	s = x
	goto d
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = V
	goto d
q:
	W = m.G0
	n = W - 32
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	d = y
	z = n
	A = n
h:
	F = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if e < F {
		goto w
	}
	if e <= F {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if e <= ap {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ab == 0 {
		l = k
		goto f
	}
	r = k
y:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = r
	ac = *(*int32)(unsafe.Add(a, uint32(r+4)))
	d = ac
	z = r
	goto h
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ag
	B = l
	goto r
z:
	l = d
	goto f
e:
	goto z
w:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto e
	}
	ao = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if ao <= e {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y == 0 {
		l = j
		goto f
	}
	q = j
B:
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	d = Z
	A = q
	goto h
A:
	q = d
	goto B
x:
	r = d
	goto y
}
func Fn22340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, W, X, c, o, p, Y, g, q, r, Z, aa, h, ab, i, e int32
	var s, ac, t, u, ad, ae, v, w, x, y, z, A, B, C, D, E int32
	var F, G, j, d, af, H, I, ag, ah, J, K, ai, b, f, k, aj int32
	var l, ak, L, N, O, P, Q, R, S, al, am, T, an, U, ao, ap int32
	var aq, V, ar, as int32
	n = 0
	W = m.G0
	m.G0 = W - 32
	X = m.G0
	if X < n {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if o != 0 {
		goto e
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 0 < ab {
		goto g
	}
h:
	as = m.G0
	m.G0 = as + 32
	return 1
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if p != 0 {
		h = p
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if Y <= 0 {
		h = o
		goto b
	}
	g = c + 28
	q = 0
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	r = q + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if r < Z {
		g = g + 4
		q = r
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	h = aa
b:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h - 1
	goto f
g:
	i = n
j:
	e = 2
	s = i << (uint(e) % 32)
	ac = *(*int32)(unsafe.Add(a, uint32(l0+276+s)))
	t = ac << (uint(e) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(l0+248+t)))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+20))
	v = l1 + s
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = int32(*(*int16)(unsafe.Add(a, uint32(w))))
	y = t + (c + 28)
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if x != z {
		goto k
	}
	j = 0
l:
	d = *(*int32)(unsafe.Add(a, uint32(c+100+ad<<(uint(e)%32))))
	af = *(*int32)(unsafe.Add(a, uint32(c+84+ae<<(uint(e)%32))))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if H+3 < j {
		goto m
	}
n:
	J = 2
	K = af + j<<(uint(J)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
	b = 0
	f = 62
	k = 23881652
o:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(w+aj<<1))))
	if l != 0 {
		goto p
	}
	if f == 0 {
		goto q
	}
	U = b + 1
r:
	b = U
	f = f - 1
	k = k + 4
	goto o
k:
	A = x - z
	B = A >> 31
	C = 0
	D = A ^ B - B
s:
	E = 1
	F = C + E
	G = int32(uint32(D) >> (uint(E) % 32))
	if G != 0 {
		C = F
		D = G
		goto s
	}
	j = F
	goto l
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 6
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	m.T0[ag].(func(*base.Module, int32))(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto n
	}
t:
	return 0
a:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(ap))))
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	V = i + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if V < ar {
		i = V
		goto j
	}
	goto h
q:
	if b < 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	goto a
p:
	if 16 <= b {
		goto u
	}
	P = b
v:
	Q = base.I32_extend16_s(l) >> 15
	R = 33 - base.I32_clz(int32(uint32((l^Q-Q)&65534)>>1))
	if H+J < R {
		goto w
	}
c:
	T = d + P<<6 + R<<2
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
	if f == 0 {
		goto a
	}
	U = 0
	goto r
u:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+960))
	L = b - 31
	if uint32(L) <= uint32(b) {
		goto x
	}
	N = 0
y:
	O = N + 15
	*(*int32)(unsafe.Add(a, uint32(d)+960)) = ak + int32(uint32(O)>>4) + 1
	P = b - O&2147483632 - 16
	goto v
x:
	N = L
	goto y
w:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = 6
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto t
	}
	goto c
	goto c
}
func Fn22620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, aq, C, ar, D, as, E, F, G, H, I, f, j, J, K, L int32
	var N, O, P, b, c, k, l, s, t, Q, at, au, d, R, av, e int32
	var n, aw, u, ax, ay, S, az, v, o, aA, p, aB, q, aC, T, r int32
	var U, aD, w, aE, V, aF, W, aG, X, aH, x, aI, aJ, aK, aL, y int32
	var aM, aN, aO, Y, Z, aa, ab, ac, ad, ae, g, h, af, ag, ah, ai int32
	var aP, aQ, aj, ak, aR, i, al, aS, z, aT, aU, am, aV, an, aW, aX int32
	var ao, aY, ap, aZ, A, a0, a1, a2 int32
	B = l2 << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ar+B)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = as + l2<<3
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G = *(*int32)(unsafe.Add(a, uint32(E)))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	J = *(*int32)(unsafe.Add(a, uint32(j)+52))
	K = *(*int32)(unsafe.Add(a, uint32(j)+48))
	L = *(*int32)(unsafe.Add(a, uint32(j)+44))
	N = *(*int32)(unsafe.Add(a, uint32(j)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = int32(uint32(O) >> 1)
	if P != 0 {
		b = H
		c = I
		k = G
		l = F
		s = C
		t = D
		Q = P
		for {
			at = int32(*(*int16)(unsafe.Add(a, uint32(t))))
			au = int32(*(*int16)(unsafe.Add(a, uint32(s))))
			d = 2
			R = au << (uint(d) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(N+R)))
			e = 1
			n = f + av<<(uint(e)%32)
			aw = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			u = aw << (uint(e) % 32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(n+u))))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ax)
			ay = *(*int32)(unsafe.Add(a, uint32(R+K)))
			S = at << (uint(d) % 32)
			az = *(*int32)(unsafe.Add(a, uint32(J+S)))
			v = 16
			o = f + (ay+az)>>(uint(v)%32)<<(uint(e)%32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(o+u))))
			*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(aA)
			p = 4
			aB = *(*int32)(unsafe.Add(a, uint32(S+L)))
			q = f + aB<<(uint(e)%32)
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(q+u))))
			*(*uint16)(unsafe.Add(a, uint32(c+p))) = uint16(aC)
			T = 6
			r = 4095
			*(*uint16)(unsafe.Add(a, uint32(c+T))) = uint16(r)
			U = 8
			aD = int32(*(*int16)(unsafe.Add(a, uint32(k+d))))
			w = aD << (uint(e) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(n+w))))
			*(*uint16)(unsafe.Add(a, uint32(c+U))) = uint16(aE)
			V = 10
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(o+w))))
			*(*uint16)(unsafe.Add(a, uint32(c+V))) = uint16(aF)
			W = 12
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(w+q))))
			*(*uint16)(unsafe.Add(a, uint32(c+W))) = uint16(aG)
			X = 14
			*(*uint16)(unsafe.Add(a, uint32(c+X))) = uint16(r)
			aH = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			x = aH << (uint(e) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(n+x))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(o+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(x+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+p))) = uint16(aK)
			*(*uint16)(unsafe.Add(a, uint32(b+T))) = uint16(r)
			aL = int32(*(*int16)(unsafe.Add(a, uint32(l+d))))
			y = aL << (uint(e) % 32)
			aM = int32(*(*uint16)(unsafe.Add(a, uint32(n+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+U))) = uint16(aM)
			aN = int32(*(*uint16)(unsafe.Add(a, uint32(o+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+V))) = uint16(aN)
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+W))) = uint16(aO)
			*(*uint16)(unsafe.Add(a, uint32(b+X))) = uint16(r)
			Y = l + p
			Z = c + v
			aa = k + p
			ab = b + v
			ac = s + d
			ad = t + d
			ae = Q - e
			if ae != 0 {
				b = ab
				c = Z
				k = aa
				l = Y
				s = ac
				t = ad
				Q = ae
				continue
			}
			break
			break
		}
		g = ab
		h = Z
		af = aa
		ag = Y
		ah = ac
		ai = ad
	} else {
		g = H
		h = I
		af = G
		ag = F
		ah = C
		ai = D
	}
	if O&1 != 0 {
		aP = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
		aj = 2
		ak = aQ << (uint(aj) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(N+ak)))
		i = 1
		al = f + aR<<(uint(i)%32)
		aS = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		z = aS << (uint(i) % 32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(al+z))))
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aT)
		aU = *(*int32)(unsafe.Add(a, uint32(ak+K)))
		am = aP << (uint(aj) % 32)
		aV = *(*int32)(unsafe.Add(a, uint32(J+am)))
		an = f + (aU+aV)>>16<<(uint(i)%32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(an+z))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aW)
		aX = *(*int32)(unsafe.Add(a, uint32(am+L)))
		ao = f + aX<<(uint(i)%32)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(ao+z))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aY)
		ap = 4095
		*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ap)
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		A = aZ << (uint(i) % 32)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+A))))
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a0)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(A+an))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+A))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a2)
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ap)
	} else {
	}
	return
}
func Fn22765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, X, x, Y, Z, aa, ab, y, z, ac, d, k, e, ad, l, ae int32
	var af, A, f, n, o, B, h, ag, C, D, ah, E, g, p, c, ai int32
	var q, aj, F, G, ak, H, I, J, al, am, K, r, i, an, ao, ap int32
	var aq, L, s, N, j, O, P, ar, t, Q, u, R, as, at, au, av int32
	var S, T, v, aw, U, ax, w, V, ay, W, az int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if X != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if d <= 0 {
		f = d
		goto b
	}
	k = d<<2 + 23881648
	e = d
i:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(*(*int16)(unsafe.Add(a, uint32(z+ad<<1))))
	if 0 <= l {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if int32(uint32(0-l)>>(uint(af)%32)) != 0 {
		f = e
		goto b
	}
k:
	A = 1
	if A < e {
		k = k - 4
		e = e - A
		goto i
	}
	f = 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if o <= f {
		goto l
	}
	w = o
	V = d
m:
	if w <= V {
		goto n
	}
c:
	return 1
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn22769(m, l0, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = (aa + 1) & 7
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	y = ab
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y - 1
	goto h
o:
	y = x
	goto p
a:
	return 0
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if int32(uint32(l)>>(uint(ae)%32)) == 0 {
		goto k
	}
	f = e
	goto b
l:
	B = b + n<<2 + 148
	h = o
q:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 3
	D = ag + h*C
	Fn22770(m, l0, D-C, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	E = 2
	g = D - E
	p = h<<(uint(E)%32) + 23881648
	c = h
r:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(z+ai<<1))))
	if 0 <= q {
		goto s
	}
	G = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	H = int32(uint32(G-q) >> (uint(ak) % 32))
	if H == G {
		goto d
	}
	I = H
	J = 1
t:
	Fn22770(m, l0, g, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn22770(m, l0, b+212, J)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = 1
	r = g + K
	i = I - K
	if i == 0 {
		goto e
	}
	Fn22770(m, l0, r, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i == 1 {
		goto e
	}
	Fn22770(m, l0, r, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n+152))))
	if aq < c {
		goto u
	}
	L = 189
v:
	s = ap + L
	N = int32(uint32(i) >> 2)
	if N == 0 {
		goto w
	}
	j = s
	O = N
	P = 2
x:
	Fn22770(m, l0, j, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = 1
	Q = j + t
	u = P << (uint(t) % 32)
	R = int32(uint32(O) >> (uint(t) % 32))
	if R != 0 {
		j = Q
		O = R
		P = u
		goto x
	}
	Fn22770(m, l0, Q, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	S = u >> 1
	T = j + 15
y:
	v = S
z:
	Fn22770(m, l0, T, base.B2i32(v&i != 0))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = v >> 1
	if U != 0 {
		v = U
		goto z
	}
f:
	if c < f {
		h = c + 1
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	w = c + 1
	V = ax
	goto m
e:
	Fn22770(m, l0, r, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
w:
	Fn22770(m, l0, s, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	S = 1
	T = s + 14
	goto y
d:
	Fn22770(m, l0, g, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = g + 3
	p = p + 4
	c = c + 1
	goto r
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	F = int32(uint32(q) >> (uint(aj) % 32))
	if F == 0 {
		goto d
	}
	I = F
	J = 0
	goto t
u:
	L = 217
	goto v
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b+n<<2+148)))
	W = 3
	Fn22770(m, l0, ay+w*W-W, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aC, aD, k, aE, C, D, E, F, aF, aG, aH, e, aI, aJ, aK int32
	var c, aL, aM, aN, aO, aP, h, l, G, aQ, n, H, aR, I, q, aS int32
	var r, J, K, aT, L, aU, aV, N, aW, O, g, f, P, aX, o, Q int32
	var aY, R, s, aZ, t, S, T, a0, U, a1, a2, V, a3, W, a4, p int32
	var X, a5, Y, u, a6, v, Z, aa, a7, ab, a8, a9, ac, ba, ad, ae int32
	var af, ag, ah, bb, bc, ai, aj, w, bd, be, ak, al, x, bf, am, an int32
	var ao, ap, bg, bh, aq, ar, y, bi, bj, as, at, z, bk, au, av, aw int32
	var ax, bl, bm, ay, az, A, bn, bo, aA, aB, B, bp, d, i, j, bq int32
	b = 0
	aC = m.G0
	m.G0 = aC - 32
	aD = m.G0
	if aD < b {
		goto k
	}
	k = Fn12103(m, l1, 23895640, 23892336, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	if k == 0 {
		j = b
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		j = b
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if D == 0 {
		j = b
		goto b
	}
	E = 8
	F = 0
	aF = Fn23577(m, C+E, D+E, F)
	a = m.M
	if aF == F {
		j = b
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+156))
	e = m.T0[aH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+156))
	c = m.T0[aK].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	if c == e {
		i = 1
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2424)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2424)))
	if aM != aN {
		d = b
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2425)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2425)))
	if aO != aP {
		d = b
		goto a
	}
	h = 0
l:
	l = h + e
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l+8))))
	if G&1 != 0 {
		goto m
	}
	n = h + c
	H = int32(*(*uint16)(unsafe.Add(a, uint32(n+8))))
	if H&1 != 0 {
		d = b
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l+12)))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto n
	}
	q = I >> 5
o:
	aS = *(*int32)(unsafe.Add(a, uint32(n+12)))
	r = base.I32_extend16_s(H)
	if r < 0 {
		goto p
	}
	J = r >> 5
q:
	if q != J {
		d = b
		goto a
	}
	K = l + 4
	aT = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if r&2 != 0 {
		goto r
	}
	L = aT
s:
	aU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if aV&2 != 0 {
		goto t
	}
	N = aU
u:
	aW = Fn27942(m, N, L, q<<1)
	a = m.M
	if base.B2i32(aW == 0) == 0 {
		d = b
		goto a
	}
v:
	O = h - -64
	if O != 1856 {
		h = O
		goto l
	}
	g = 0
w:
	f = g + e
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f+2044))))
	if P&1 != 0 {
		goto x
	}
	o = g + c
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(o+2044))))
	if Q&1 != 0 {
		d = b
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f+2048)))
	R = base.I32_extend16_s(P)
	if R < 0 {
		goto y
	}
	s = R >> 5
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(o+2048)))
	t = base.I32_extend16_s(Q)
	if t < 0 {
		goto A
	}
	S = t >> 5
B:
	if s != S {
		d = b
		goto a
	}
	T = f + 2040
	a0 = *(*int32)(unsafe.Add(a, uint32(o+2056)))
	if t&2 != 0 {
		goto C
	}
	U = a0
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if a2&2 != 0 {
		goto E
	}
	V = a1
F:
	a3 = Fn27942(m, V, U, s<<1)
	a = m.M
	if base.B2i32(a3 == 0) == 0 {
		d = b
		goto a
	}
G:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f+2236))))
	if W&1 != 0 {
		goto H
	}
	p = g + c
	X = int32(*(*uint16)(unsafe.Add(a, uint32(p+2236))))
	if X&1 != 0 {
		d = b
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+2240)))
	Y = base.I32_extend16_s(W)
	if Y < 0 {
		goto I
	}
	u = Y >> 5
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(p+2240)))
	v = base.I32_extend16_s(X)
	if v < 0 {
		goto K
	}
	Z = v >> 5
L:
	if u != Z {
		d = b
		goto a
	}
	aa = f + 2232
	a7 = *(*int32)(unsafe.Add(a, uint32(p+2248)))
	if v&2 != 0 {
		goto M
	}
	ab = a7
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if a9&2 != 0 {
		goto O
	}
	ac = a8
P:
	ba = Fn27942(m, ac, ab, u<<1)
	a = m.M
	if base.B2i32(ba == 0) == 0 {
		d = b
		goto a
	}
Q:
	ad = g - -64
	if ad != 192 {
		g = ad
		goto w
	}
	ae = 1928
	af = e + ae
	ag = c + ae
	ah = 9355702
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	switch bb {
	case 0:
		w = ah
		goto e
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bq = m.G0
	m.G0 = bq + 32
	return j
b:
	goto U
d:
	return 0
c:
	j = i
	goto b
a:
	i = d
	goto c
m:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(h+c+8))))
	if aQ&1 != 0 {
		goto v
	}
	i = 0
	goto c
n:
	q = aR
	goto o
p:
	J = aS
	goto q
r:
	L = n + 10
	goto s
t:
	N = l + 10
	goto u
x:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(g+c+2044))))
	if aX&1 != 0 {
		goto G
	}
	i = 0
	goto c
y:
	s = aY
	goto z
A:
	S = aZ
	goto B
C:
	U = o + 2046
	goto D
E:
	V = f + 2046
	goto F
H:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(g+c+2236))))
	if a4&1 != 0 {
		goto Q
	}
	i = 0
	goto c
I:
	u = a5
	goto J
K:
	Z = a6
	goto L
M:
	ab = p + 2238
	goto N
O:
	ac = f + 2238
	goto P
V:
	if base.B2i32(bf == 0) == 0 {
		d = b
		goto a
	}
	am = 1964
	an = e + am
	ao = c + am
	ap = 9355702
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	switch bg {
	case 0:
		y = ap
		goto f
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = Fn27948(m, w, x)
	a = m.M
	goto V
Z:
	x = e + 1947
	goto g
e:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	switch bd {
	case 0:
		x = ah
		goto g
	case 1:
		goto Z
	case 2:
		goto aa
	default:
		goto T
	}
R:
	w = c + 1947
	goto e
S:
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if ai != 0 {
		goto ab
	}
	aj = 9355702
ac:
	w = aj
	goto e
ab:
	aj = ai
	goto ac
aa:
	be = *(*int32)(unsafe.Add(a, uint32(af)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if ak != 0 {
		goto ad
	}
	al = 9355702
ae:
	x = al
	goto g
ad:
	al = ak
	goto ae
af:
	if base.B2i32(bk == 0) == 0 {
		d = b
		goto a
	}
	au = 2000
	av = e + au
	aw = c + au
	ax = 9355702
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	switch bl {
	case 0:
		A = ax
		goto h
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = Fn27948(m, y, z)
	a = m.M
	goto af
aj:
	z = e + 1983
	goto i
f:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	switch bi {
	case 0:
		z = ap
		goto i
	case 1:
		goto aj
	case 2:
		goto ak
	default:
		goto Y
	}
W:
	y = c + 1983
	goto f
X:
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if aq != 0 {
		goto al
	}
	ar = 9355702
am:
	y = ar
	goto f
al:
	ar = aq
	goto am
ak:
	bj = *(*int32)(unsafe.Add(a, uint32(an)+28))
	as = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if as != 0 {
		goto an
	}
	at = 9355702
ao:
	z = at
	goto i
an:
	at = as
	goto ao
ap:
	d = base.B2i32(bp == 0)
	goto a
j:
	bp = Fn27948(m, A, B)
	a = m.M
	goto ap
aq:
	B = e + 2019
	goto j
h:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	switch bn {
	case 0:
		B = ax
		goto j
	case 1:
		goto aq
	case 2:
		goto ar
	default:
		goto ai
	}
ag:
	A = c + 2019
	goto h
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if ay != 0 {
		goto as
	}
	az = 9355702
at:
	A = az
	goto h
as:
	az = ay
	goto at
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(av)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if aA != 0 {
		goto au
	}
	aB = 9355702
av:
	B = aB
	goto j
au:
	aB = aA
	goto av
}
func Fn24138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var g, ak, c, b, al, am, B, an, ao, C, D, E, o, ap, aq, h int32
	var ar, F, p, i, as, at, au, e, q, G, H, I, av, J, aw, j int32
	var ax, ay, az, r, f, K, L, aA, N, aB, s, O, t, u, v, w int32
	var P, aC, k, aD, aE, Q, R, S, l, aF, aG, aH, aI, aJ, d, aK int32
	var aL, aM, x, aN, T, U, V, W, X, Y, Z, aa, ab, ac, aO, aP int32
	var aQ int32
	var ad, ae float64
	var af, y, n, ag, ah, z, ai, aj, A int64
	_, _, _, _, _, _, _ = as, ax, aD, aF, aH, aK, aP
	g = 0
	ak = m.G0
	c = ak - 176
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = g
	b = Fn26640(m, c+108, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if am != 0 {
		goto f
	}
	d = g
	ae = l3
g:
	aK = Fn24121(m, l0, b, l2, ae, l4, 0, l6, l7, l8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aM != 0 {
		goto h
	}
i:
	aP = Fn26647(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = c + 176
		return 1
	}
a:
	return 0
f:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 23988876
	B = Fn23174(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if C < 0 {
		goto j
	}
	D = C >> 5
k:
	if D <= 0 {
		k = g
		goto b
	}
	E = b + 6
	o = g
l:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn24109(m, ap, b, c+96, float64(1), l6, l7, B)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if h == 0 {
		k = o
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ar + h
	if h == 2147483647 {
		goto m
	}
	i = 0
	as = Fn26644(m, b, i, h, i, i, i)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = au
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = base.I32_extend16_s(e)
	H = G >> 5
	if G < 0 {
		goto o
	}
	I = H
p:
	if I <= 0 {
		t = e
		u = H
		v = q
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e&2 != 0 {
		goto q
	}
	J = av
r:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if aw == 32 {
		goto d
	}
	s = e
	O = q
s:
	t = s
	u = base.I32_extend16_s(s) >> 5
	v = O
c:
	w = o + 1
	if base.I32_extend16_s(t) < 0 {
		goto t
	}
	P = u
u:
	if P <= 0 {
		k = w
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aC != 0 {
		o = w
		goto l
	}
	k = w
b:
	aD = Fn26653(m, b, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q == 2147483647 {
		goto v
	}
	l = 0
	aF = Fn26644(m, b, l, Q, l, l, l)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	aH = Fn23181(m, B)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aJ != 0 {
		goto x
	}
	ad = l3
y:
	d = k
	ae = ad
	goto g
j:
	D = ao
	goto k
m:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if F&1 != 0 {
		goto z
	}
	p = F & 30
A:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	e = p
	goto n
z:
	p = 2
	goto A
o:
	I = q
	goto p
q:
	J = E
	goto r
d:
	j = 0
	ax = Fn26644(m, b, j, 1, j, j, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = az + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	K = f >> 5
	if f < 0 {
		goto B
	}
	L = K
C:
	if L <= 0 {
		t = f
		u = K
		v = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&2 != 0 {
		goto D
	}
	N = aA
E:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aB == 32 {
		goto d
	}
	s = f
	O = r
	goto s
B:
	L = r
	goto C
D:
	N = E
	goto E
t:
	P = v
	goto u
v:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if R&1 != 0 {
		goto F
	}
	S = R & 30
G:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(S)
	goto w
F:
	S = 2
	goto G
x:
	ad = float64(1)
	goto y
h:
	x = Fn23184(m, l8, c+172)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if x <= 0 {
		goto H
	}
	af = 1
I:
	y = af * 10
	if uint64(y) <= uint64(base.I64_extend_i32_s(x)) {
		af = y
		goto I
	}
	n = y
J:
	if d <= 0 {
		A = n
		goto e
	}
	T = d & 7
	if T == 0 {
		goto K
	}
	U = T
	V = d
	ag = n
L:
	W = 1
	X = V - W
	ah = ag * 10
	Y = U - W
	if Y != 0 {
		U = Y
		V = X
		ag = ah
		goto L
	}
	Z = X
	z = ah
M:
	if uint32(d) < 8 {
		A = z
		goto e
	}
	aa = Z + 8
	ai = z
N:
	aj = ai * 100000000
	ab = 8
	ac = aa - ab
	if ab < ac {
		aa = ac
		ai = aj
		goto N
	}
	A = aj
e:
	Fn23187(m, l8, base.F64_div(base.F64_convert_i32_s(x), base.F64_convert_i64_u(A)))
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto i
H:
	n = 1
	goto J
K:
	Z = d
	z = n
	goto M
}
func Fn24985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, g, aa, ab, ac, ad, ae, d, t, af, ag, ah, ai, u, aj int32
	var v, h, ak, al, w, x, am, y, i, an, ao, z, c, A, B, C int32
	var D, j, ap, E, aq, ar, k, F, e, as, at, au, G, H, I, J int32
	var l, av, K, aw, ax, n, L, ay, az, aA, f, aB, aC, N, O, P int32
	var Q, o, aD, R, aE, aF, p, S, aG, aH, aI, aJ, aK, T, U, V int32
	var W, q, aL, X, aM, aN, r, Y, aO, aP, aQ, s int32
	Z = m.G0
	b = Z - 224
	m.G0 = b
	g = 2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa != g {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	s = g
c:
	m.G0 = b + 224
	return s
h:
	Fn24984(m, b+160, l0, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn24984(m, b+96, l1, l2, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ae {
		f = g
		goto d
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(d)
	t = 8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b - -64
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn24986(m, b+48, b+160, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn24986(m, b, b+160, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn24986(m, b+48, b+96, -1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn24986(m, b, b+96, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u <= 0 {
		c = 1
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = u
	h = aj
i:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 0 {
		goto j
	}
	w = v - 1
	if w != 0 {
		v = w
		h = h + 4
		goto i
	}
	c = 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= 0 {
		e = c
		goto e
	}
	B = 0
	C = B
	D = A
	j = B
k:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap+j)))
	if E != 0 {
		goto l
	}
	k = D
m:
	F = C + 1
	if F < k {
		C = F
		D = k
		j = j + 4
		goto k
	}
	e = c
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if as != 0 {
		goto n
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < G {
		goto p
	}
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if ay == 0 {
		f = e
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn25407(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = e
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn24872(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if 0 < N {
		goto r
	}
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if aG != 0 {
		goto t
	}
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn24872(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if 0 < T {
		goto v
	}
w:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if aO == 0 {
		s = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25407(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	s = f
	goto c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab != 2 {
		goto h
	}
	goto g
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x <= 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = x
	i = am
y:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao != 0 {
		goto z
	}
	z = y - 1
	if z != 0 {
		y = z
		i = i + 4
		goto y
	}
	c = 0
	goto b
x:
	e = 0
	goto e
z:
	c = 2
	goto b
l:
	Fn24872(m, E)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ar
	goto m
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25407(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto o
p:
	H = 0
	I = H
	J = G
	l = H
A:
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(av+l)))
	if K != 0 {
		goto B
	}
	n = J
C:
	L = I + 1
	if L < n {
		I = L
		J = n
		l = l + 4
		goto A
	}
	goto q
B:
	Fn24872(m, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n = ax
	goto C
r:
	O = 0
	P = O
	Q = N
	o = O
D:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(aD+o)))
	if R != 0 {
		goto E
	}
	p = Q
F:
	S = P + 1
	if S < p {
		P = S
		Q = p
		o = o + 4
		goto D
	}
	goto s
E:
	Fn24872(m, R)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = aF
	goto F
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn25407(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto u
v:
	U = 0
	V = U
	W = T
	q = U
G:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	X = *(*int32)(unsafe.Add(a, uint32(aL+q)))
	if X != 0 {
		goto H
	}
	r = W
I:
	Y = V + 1
	if Y < r {
		V = Y
		W = r
		q = q + 4
		goto G
	}
	goto w
H:
	Fn24872(m, X)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r = aN
	goto I
}
func Fn25092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, b, d, e, J, j, K, k, L, l, n, N, O, P, Q, R int32
	var S, T, U, V, W, o, p, X, q, r, Y, Z, aa, ab, ac, s int32
	var t, u, v, w, ad, x, y, ae, af, ag, z, A, ah, ai, aj, B int32
	var ak, C, D, al, am, an, ao, E, ap, F, G, aq, ar, as, H, f int32
	var g, at, au, av, aw, ax, ay, c, az, h, i, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q, S, V, ae, al, an, aq, at, av, ax, aA, aC, aE, aG, aI
	I = m.G0
	b = I - 272
	m.G0 = b
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(d)
	e = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if l0 != 0 {
		goto c
	}
d:
	c = Fn25405(m, 196)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	aE = Fn26647(m, b+76)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn26647(m, b+140)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn26647(m, b+204)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.G0 = b + 272
	return c
c:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	if l1 == 0 {
		goto f
	}
	p = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	if q < p {
		goto g
	}
	r = q >> 5
h:
	Y = Fn26686(m, b+12, l0+68, p, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+270)) = uint16(aa)
	ab = Fn26628(m, Y, b+270, 0, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = ab
	t = 8
	u = 4
	v = 12
i:
	w = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0+t))))
	if x < w {
		goto j
	}
	y = x >> 5
k:
	ae = Fn26686(m, s, l0+u, w, y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if z < 0 {
		goto l
	}
	A = z >> 5
m:
	if A != 0 {
		goto n
	}
o:
	an = Fn26653(m, b+140, b+76)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if F < E {
		goto p
	}
	G = F >> 5
q:
	aq = Fn26686(m, b+140, b+12, E, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+200)))
	if H < 0 {
		goto r
	}
	f = H >> 5
s:
	if f != 0 {
		goto t
	}
u:
	av = Fn26653(m, b+204, b+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26647(m, b+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
f:
	j = l0 + 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if K != 0 {
		goto v
	}
	S = Fn26653(m, b+76, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+270)) = uint16(U)
	V = Fn26628(m, b+76, b+270, 0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = b + 12
w:
	s = o
	t = 72
	u = 68
	v = 76
	goto i
v:
	k = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if l < k {
		goto x
	}
	n = l >> 5
y:
	N = Fn26686(m, b+12, j, k, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+270)) = uint16(P)
	Q = Fn26628(m, N, b+270, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = b + 12
	goto w
x:
	n = L
	goto y
a:
	return 0
g:
	r = X
	goto h
j:
	y = ad
	goto k
l:
	A = ag
	goto m
n:
	ah = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+270)) = uint16(ah)
	ai = Fn26628(m, b+12, b+270, 0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if C < B {
		goto z
	}
	D = C >> 5
A:
	al = Fn26686(m, ai, l0+132, B, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
z:
	D = ak
	goto A
p:
	G = ap
	goto q
r:
	f = as
	goto s
t:
	g = 0
	at = Fn26684(m, b+12, g, g, l0+196, g, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto u
e:
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(h)
	i = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	aA = Fn26653(m, c+4, b+204)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn26653(m, c+68, b+140)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26714(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, b, aW, f, aX, aY, aZ, a0, a1, a2, g, a3 int32
	var a4, a5, a6, a7, a8, a9, h, ba, e, c, i, bb, j, k, bc, bd int32
	var be, l, d, n, bf int32
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto b
	}
	switch l0 - 17 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	a8 = Fn26715(m, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto b
	}
	h = l0 - 12
	if 3 <= uint32(h) {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[133])))
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	if e == 0 {
		goto f
	}
	c = 0
	i = Fn26320(m, e, c, c, c, c, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if i < 0 {
		goto b
	}
	j = 0
	k = i
g:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bd].(func(*base.Module, int32, int32))(m, bc, j)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	l = k + 1
	d = 0
	n = Fn26320(m, e, l, d, d, d, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 <= n {
		j = l
		k = n
		goto g
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	return
c:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[at].(func(*base.Module, int32, int32))(m, as, 178)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aw].(func(*base.Module, int32, int32))(m, av, 180)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[az].(func(*base.Module, int32, int32))(m, ay, 185)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aC].(func(*base.Module, int32, int32))(m, aB, 186)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aF].(func(*base.Module, int32, int32))(m, aE, 8304)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aI].(func(*base.Module, int32, int32))(m, aH, 8305)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aL].(func(*base.Module, int32, int32))(m, aK, 8308)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aO].(func(*base.Module, int32, int32))(m, aN, 8319)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aR].(func(*base.Module, int32, int32))(m, aQ, 8320)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aU].(func(*base.Module, int32, int32))(m, aT, 8335)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b = -48
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aX].(func(*base.Module, int32, int32))(m, aW, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[a0].(func(*base.Module, int32, int32))(m, aZ, f+1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[a3].(func(*base.Module, int32, int32))(m, a2, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[a6].(func(*base.Module, int32, int32))(m, a5, g+1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b = b + 8
	goto h
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[q].(func(*base.Module, int32, int32))(m, p, 1620)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[t].(func(*base.Module, int32, int32))(m, s, 1622)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[w].(func(*base.Module, int32, int32))(m, v, 1624)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[z].(func(*base.Module, int32, int32))(m, y, 1625)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[C].(func(*base.Module, int32, int32))(m, B, 1756)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[F].(func(*base.Module, int32, int32))(m, E, 1757)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[I].(func(*base.Module, int32, int32))(m, H, 1763)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[L].(func(*base.Module, int32, int32))(m, K, 1764)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[P].(func(*base.Module, int32, int32))(m, O, 1767)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[S].(func(*base.Module, int32, int32))(m, R, 1769)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[V].(func(*base.Module, int32, int32))(m, U, 2250)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[Y].(func(*base.Module, int32, int32))(m, X, 2252)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ab].(func(*base.Module, int32, int32))(m, aa, 2253)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ae].(func(*base.Module, int32, int32))(m, ad, 2256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ah].(func(*base.Module, int32, int32))(m, ag, 2259)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ak].(func(*base.Module, int32, int32))(m, aj, 2260)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[an].(func(*base.Module, int32, int32))(m, am, 2291)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aq].(func(*base.Module, int32, int32))(m, ap, 2292)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		return
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn26835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, o, g, p, w, G, H, c, h, q, x, I, J int32
	var K, L, N, r, O, i, j, P, Q, R, S, T, U, V, e, y int32
	var s, z, W, A, X, Y, f, t, B, Z, aa, d, k, u, C, ab int32
	var ac, ad, ae, af, v, ag, l, n, ah, ai int32
	D = m.G0
	b = D - 32
	m.G0 = b
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&-268435456 == 1610612736 {
		goto f
	}
	if 268435455 < uint32(g) {
		goto g
	}
	if g != 0 {
		goto h
	}
	r = 24325648
i:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	i = O
	j = r + 4
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn26639(m, l0, 1, b+28, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
a:
	m.G0 = b + 32
	return
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+40))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, b+12, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < U {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V <= 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	f = Y
k:
	if f&-268435456 == 1610612736 {
		goto l
	}
	if 268435455 < uint32(f) {
		goto e
	}
	if f != 0 {
		goto m
	}
	v = 24325648
n:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	l = ag
	n = v + 4
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	Fn26639(m, l0, 1, b+8, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	goto a
f:
	p = g & 268435455
	w = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if p < w {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = H + (p-w)<<1
p:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if h&64512 != 56320 {
		goto q
	}
	if uint32(h) <= 57326 {
		goto r
	}
	if uint32(h) <= 57342 {
		goto s
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	i = K | L<<16
	j = c + 6
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(o)+24))
	c = G + p<<1
	goto p
q:
	q = 0
t:
	x = q + 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+q))))
	if I != 0 {
		q = x
		goto t
	}
	i = (x - 2) >> 1
	j = c
	goto b
r:
	i = h & 1023
	j = c + 2
	goto b
s:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	i = J | h<<16 + 537985024
	j = c + 4
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r = N + g<<2
	goto i
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	goto a
j:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if z <= s {
		goto u
	}
	A = s
v:
	f = A | 1610612736
	goto k
u:
	W = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = W + (s - z)
	goto v
l:
	t = f & 268435455
	B = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if t < B {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = aa + (t-B)<<1
x:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if k&64512 != 56320 {
		goto y
	}
	if uint32(k) <= 57326 {
		goto z
	}
	if uint32(k) <= 57342 {
		goto A
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	l = ad | ae<<16
	n = d + 6
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = Z + t<<1
	goto x
y:
	u = 0
B:
	C = u + 2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d+u))))
	if ab != 0 {
		u = C
		goto B
	}
	l = (C - 2) >> 1
	n = d
	goto c
z:
	l = k & 1023
	n = d + 2
	goto c
A:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	l = ac | k<<16 + 537985024
	n = d + 4
	goto c
m:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = af + f<<2
	goto n
}
func Fn27429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, iV, O, c, p, s, t, u, v, w, iW, iX, x, P, b, iY int32
	var Q, R, o, iZ, S, i0, T, U, i1, V, i2, W, X, i3, Y, i4 int32
	var Z, aa, i5, ab, i6, ac, ad, i7, ae, d, af, i8, ag, ah, i9, ai int32
	var ja, aj, ak, jb, al, am, jc, an, ao, jd, ap, aq, je, ar, as, at int32
	var jf, au, av, jg, aw, ax, jh, ay, az, ji, aA, aB, jj, aC, aD, jk int32
	var aE, aF, jl, aG, aH, jm, aI, aJ, jn, aK, aL, jo, aM, aN, jp, aO int32
	var aP, jq, aQ, aR, jr, aS, aT, js, jt, aU, ju, aV, aW, jv, aX, aY int32
	var jw, aZ, a0, jx, a1, a2, jy, a3, a4, jz, a5, a6, jA, a7, a8, jB int32
	var a9, ba, jC, bb, bc, e, bd, jD, be, bf, jE, bg, bh, jF, bi, bj int32
	var jG, bk, bl, jH, bm, bn, jI, bo, bp, jJ, bq, br, bs, jK, bt, bu int32
	var jL, bv, bw, jM, bx, by, jN, bz, bA, jO, bB, bC, jP, bD, bE, jQ int32
	var bF, bG, jR, bH, bI, jS, bJ, bK, jT, bL, bM, jU, bN, bO, jV, bP int32
	var bQ, jW, bR, bS, jX, jY, jZ, bT, bU, j0, bV, bW, j1, bX, bY, j2 int32
	var bZ, b0, j3, b1, b2, j4, b3, b4, j5, b5, b6, j6, b7, b8, j7, b9 int32
	var ca, f, cb, j8, cc, cd, j9, ce, cf, ka, cg, ch, kb, ci, cj, kc int32
	var ck, cl, kd, cm, cn, ke, co, cp, cq, kf, cr, cs, kg, ct, cu, kh int32
	var cv, cw, ki, cx, cy, kj, cz, cA, kk, cB, cC, kl, cD, cE, km, cF int32
	var cG, kn, cH, cI, ko, cJ, cK, kp, cL, cM, kq, cN, cO, kr, cP, cQ int32
	var ks, kt, cR, ku, cS, cT, kv, cU, cV, kw, cW, cX, kx, cY, cZ, ky int32
	var c0, c1, kz, c2, c3, kA, c4, c5, kB, c6, c7, kC, c8, c9, g, da int32
	var kD, db, dc, kE, dd, de, kF, df, dg, kG, dh, di, kH, dj, dk, kI int32
	var dl, dm, kJ, dn, do, dp, kK, dq, dr, kL, ds, dt, kM, du, dv, kN int32
	var dw, dx, kO, dy, dz, kP, dA, dB, kQ, dC, dD, kR, dE, dF, kS, dG int32
	var dH, kT, dI, dJ, kU, dK, dL, kV, dM, dN, kW, dO, dP, kX, kY, kZ int32
	var dQ, dR, k0, dS, dT, k1, dU, dV, k2, dW, dX, k3, dY, dZ, k4, d0 int32
	var d1, k5, d2, d3, k6, d4, d5, k7, d6, d7, h, d8, k8, d9, ea, k9 int32
	var eb, ec, la, ed, ee, lb, ef, eg, lc, eh, ei, ld, ej, ek, le, el int32
	var em, en, lf, eo, ep, lg, eq, er, lh, es, et, li, eu, ev, lj, ew int32
	var ex, lk, ey, ez, ll, eA, eB, lm, eC, eD, ln, eE, eF, lo, eG, eH int32
	var lp, eI, eJ, lq, eK, eL, lr, eM, eN, ls, lt, lu, eO, eP, lv, eQ int32
	var eR, lw, eS, eT, lx, eU, eV, ly, eW, eX, lz, eY, eZ, lA, e0, e1 int32
	var lB, e2, e3, lC, e4, e5, i, e6, lD, e7, e8, lE, e9, fa, lF, fb int32
	var fc, lG, fd, fe, lH, ff, fg, lI, fh, fi, lJ, fj, fk, fl, lK, fm int32
	var fn, lL, fo, fp, lM, fq, fr, lN, fs, ft, lO, fu, fv, lP, fw, fx int32
	var lQ, fy, fz, lR, fA, fB, lS, fC, fD, lT, fE, fF, lU, fG, fH, lV int32
	var fI, fJ, lW, fK, fL, lX, lY, lZ, fM, fN, l3, fO, fP, l4, fQ, fR int32
	var l5, fS, fT, l6, fU, fV, l7, fW, fX, l8, fY, fZ, l9, f0, f1, ma int32
	var f2, f3, j, f4, mb, f5, f6, mc, f7, f8, md, f9, ga, me, gb, gc int32
	var mf, gd, ge, mg, gf, gg, mh, gh, gi, gj, mi, gk, gl, mj, gm, gn int32
	var mk, gp, gq, ml, gr, gs, mm, gt, gu, mn, gv, gw, mo, gx, gy, mp int32
	var gz, gA, mq, gB, gC, mr, gD, gE, ms, gF, gG, mt, gH, gI, mu, gJ int32
	var gK, mv, mw, gL, mx, gM, gN, my, gO, gP, mz, gQ, gR, mA, gS, gT int32
	var mB, gU, gV, mC, gW, gX, mD, gY, gZ, mE, g0, g1, mF, g2, g3, k int32
	var g4, mG, g5, g6, mH, g7, g8, mI, g9, ha, mJ, hb, hc, mK, hd, he int32
	var mL, hf, hg, mM, hh, hi, hj, mN, hk, hl, mO, hm, hn, mP, ho, hp int32
	var mQ, hq, hr, mR, hs, ht, mS, hu, hv, mT, hw, hx, mU, hy, hz, mV int32
	var hA, hB, mW, hC, hD, mX, hE, hF, mY, hG, hH, mZ, hI, hJ, m0, y int32
	var hK, z, hL, A, hM, B, hN, C, n, hO, D, m1, hP, E, m2, hQ int32
	var F, m3, hR, G, m4, hS, H, m5, hT, I, m6, hU, J, m7, hV, K int32
	var m8, hW, L, m9, hX, N, na, hY, hZ, nb, h0, h1, nc, h2, h3, nd int32
	var h4, h5, ne, h6, h7, nf, h8, h9, ng, ia, ib, nh, ic, id, ni, ie int32
	var ig, nj, ih, ii, l, ij, nk, ik, nl, il, im, nm, in, nn, io, ip int32
	var no, iq, np, ir, is, nq, it, nr, iu, iv, ns, iw, nt, ix, iy, nu int32
	var iz, nv, iA, nw, iB, nx, iC, ny, iD, nz, iE, nA, iF, nB, iG, nC int32
	var iH, nD, iI, nE, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var q, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO int64
	_ = iW
	r = 0
	iV = m.G0
	O = 128
	c = iV - O
	m.G0 = c
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	s = l0 + 4
	q = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = q
	t = l0 + 12
	*(*int64)(unsafe.Add(a, uint32(t))) = q
	u = l0 + 20
	*(*int64)(unsafe.Add(a, uint32(u))) = q
	v = l0 + 28
	*(*int64)(unsafe.Add(a, uint32(v))) = q
	w = l0 + 36
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967296
	iW = 25709076
	iX = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	x = l0 + 44
	P = 76
	base.MemoryFill(m, x, r, P)
	b = l1 * 960
	iY = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	Q = 2
	R = int32(uint32(iX)>>(uint(Q)%32)) ^ int32(uint32(l2&O)>>7)
	o = l2 - l2&(r-R)<<(uint(p)%32)
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	T = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	W = l0 + 16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	Z = l0 + 24
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	ac = l0 + 32
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	d = r - (int32(uint32(iY)>>(uint(Q)%32)) ^ int32(uint32((o^p)&255-p)>>31))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d&(af^i8) ^ af
	*(*int32)(unsafe.Add(a, uint32(w))) = ae ^ (ae^i7)&d
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad ^ (ad^i6)&d
	*(*int32)(unsafe.Add(a, uint32(v))) = ab ^ (ab^i5)&d
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa ^ (aa^i4)&d
	*(*int32)(unsafe.Add(a, uint32(u))) = Y ^ (Y^i3)&d
	*(*int32)(unsafe.Add(a, uint32(W))) = X ^ (X^i2)&d
	*(*int32)(unsafe.Add(a, uint32(t))) = V ^ (V^i1)&d
	*(*int32)(unsafe.Add(a, uint32(T))) = U ^ (U^i0)&d
	*(*int32)(unsafe.Add(a, uint32(s))) = S ^ (S^iZ)&d
	ag = l0 + 40
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	aj = l0 + 48
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	al = l0 + 52
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	an = l0 + 56
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	ap = l0 + 60
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	je = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	ar = -64
	as = l0 - ar
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	jf = *(*int32)(unsafe.Add(a, uint32(b+24424256-ar)))
	au = l0 + 68
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	aw = l0 + 72
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	ay = l0 + P
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(ay))) = (az^ji)&d ^ az
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax ^ (ax^jh)&d
	*(*int32)(unsafe.Add(a, uint32(au))) = av ^ (av^jg)&d
	*(*int32)(unsafe.Add(a, uint32(as))) = at ^ (at^jf)&d
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq ^ (aq^je)&d
	*(*int32)(unsafe.Add(a, uint32(an))) = ao ^ (ao^jd)&d
	*(*int32)(unsafe.Add(a, uint32(al))) = am ^ (am^jc)&d
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak ^ (ak^jb)&d
	*(*int32)(unsafe.Add(a, uint32(x))) = ai ^ (ai^ja)&d
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah ^ (ah^i9)&d
	aA = l0 + 80
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	aC = l0 + 84
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	aE = l0 + 88
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	aG = l0 + 92
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	aI = l0 + 96
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	aK = l0 + 100
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	aM = l0 + 104
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	aO = l0 + 108
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	aQ = l0 + 112
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	aS = l0 + 116
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	js = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(aS))) = (aT^js)&d ^ aT
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR ^ (aR^jr)&d
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP ^ (aP^jq)&d
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN ^ (aN^jp)&d
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL ^ (aL^jo)&d
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ ^ (aJ^jn)&d
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH ^ (aH^jm)&d
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF ^ (aF^jl)&d
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD ^ (aD^jk)&d
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB ^ (aB^jj)&d
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	aU = 2
	ju = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	aV = l0 + 4
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	aX = l0 + 8
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	aZ = l0 + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	a1 = l0 + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	a3 = l0 + 20
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	a5 = l0 + 24
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	a7 = l0 + 28
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	a9 = l0 + 32
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	bb = l0 + 36
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = 0 - (int32(uint32(jt)>>(uint(aU)%32)) ^ int32(uint32((o^aU)&255-1)>>31))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e&(bd^jD) ^ bd
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc ^ (bc^jC)&e
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba ^ (ba^jB)&e
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8 ^ (a8^jA)&e
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 ^ (a6^jz)&e
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4 ^ (a4^jy)&e
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2 ^ (a2^jx)&e
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 ^ (a0^jw)&e
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY ^ (aY^jv)&e
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW ^ (aW^ju)&e
	be = l0 + 40
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	bg = l0 + 44
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	bi = l0 + 48
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	bk = l0 + 52
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	bm = l0 + 56
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	bo = l0 + 60
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	bq = -64
	br = l0 - bq
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	jK = *(*int32)(unsafe.Add(a, uint32(b+24424376-bq)))
	bt = l0 + 68
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	bv = l0 + 72
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	bx = l0 + 76
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(bx))) = (by^jN)&e ^ by
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw ^ (bw^jM)&e
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu ^ (bu^jL)&e
	*(*int32)(unsafe.Add(a, uint32(br))) = bs ^ (bs^jK)&e
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp ^ (bp^jJ)&e
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn ^ (bn^jI)&e
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl ^ (bl^jH)&e
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj ^ (bj^jG)&e
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh ^ (bh^jF)&e
	*(*int32)(unsafe.Add(a, uint32(be))) = bf ^ (bf^jE)&e
	bz = l0 + 80
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	bB = l0 + 84
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	bD = l0 + 88
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	bF = l0 + 92
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	bH = l0 + 96
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	bJ = l0 + 100
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	bL = l0 + 104
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	bN = l0 + 108
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	bP = l0 + 112
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	bR = l0 + 116
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(bR))) = (bS^jX)&e ^ bS
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ ^ (bQ^jW)&e
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO ^ (bO^jV)&e
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM ^ (bM^jU)&e
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK ^ (bK^jT)&e
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI ^ (bI^jS)&e
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG ^ (bG^jR)&e
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE ^ (bE^jQ)&e
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC ^ (bC^jP)&e
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA ^ (bA^jO)&e
	jY = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	bT = l0 + 4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	bV = l0 + 8
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	bX = l0 + 12
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	bZ = l0 + 16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	b1 = l0 + 20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	b3 = l0 + 24
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	b5 = l0 + 28
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	b7 = l0 + 32
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	b9 = l0 + 36
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	f = 0 - (int32(uint32(jY)>>2) ^ int32(uint32((o^3)&255-1)>>31))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f&(cb^j8) ^ cb
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca ^ (ca^j7)&f
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8 ^ (b8^j6)&f
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 ^ (b6^j5)&f
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4 ^ (b4^j4)&f
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2 ^ (b2^j3)&f
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0 ^ (b0^j2)&f
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY ^ (bY^j1)&f
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW ^ (bW^j0)&f
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU ^ (bU^jZ)&f
	cc = l0 + 40
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	ce = l0 + 44
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	cg = l0 + 48
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	ci = l0 + 52
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	ck = l0 + 56
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	cm = l0 + 60
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	co = -64
	cp = l0 - co
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	kf = *(*int32)(unsafe.Add(a, uint32(b+24424496-co)))
	cr = l0 + 68
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	ct = l0 + 72
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	cv = l0 + 76
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(cv))) = (cw^ki)&f ^ cw
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu ^ (cu^kh)&f
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs ^ (cs^kg)&f
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq ^ (cq^kf)&f
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn ^ (cn^ke)&f
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl ^ (cl^kd)&f
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj ^ (cj^kc)&f
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch ^ (ch^kb)&f
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf ^ (cf^ka)&f
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd ^ (cd^j9)&f
	cx = l0 + 80
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	cz = l0 + 84
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	cB = l0 + 88
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	cD = l0 + 92
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	km = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	cF = l0 + 96
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	cH = l0 + 100
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	cJ = l0 + 104
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	kp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	cL = l0 + 108
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	cN = l0 + 112
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	cP = l0 + 116
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(cP))) = (cQ^ks)&f ^ cQ
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO ^ (cO^kr)&f
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM ^ (cM^kq)&f
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK ^ (cK^kp)&f
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI ^ (cI^ko)&f
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG ^ (cG^kn)&f
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE ^ (cE^km)&f
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC ^ (cC^kl)&f
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA ^ (cA^kk)&f
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy ^ (cy^kj)&f
	kt = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	cR = 4
	ku = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	cS = l0 + cR
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	cU = l0 + 8
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	cW = l0 + 12
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	cY = l0 + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	c0 = l0 + 20
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	c2 = l0 + 24
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	c4 = l0 + 28
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	c6 = l0 + 32
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	c8 = l0 + 36
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	g = 0 - (int32(uint32(kt)>>2) ^ int32(uint32((o^cR)&255-1)>>31))
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g&(da^kD) ^ da
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9 ^ (c9^kC)&g
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7 ^ (c7^kB)&g
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5 ^ (c5^kA)&g
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3 ^ (c3^kz)&g
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1 ^ (c1^ky)&g
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ ^ (cZ^kx)&g
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX ^ (cX^kw)&g
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV ^ (cV^kv)&g
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT ^ (cT^ku)&g
	db = l0 + 40
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	dd = l0 + 44
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	df = l0 + 48
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	dh = l0 + 52
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	dj = l0 + 56
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	dl = l0 + 60
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	dn = -64
	do = l0 - dn
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	kK = *(*int32)(unsafe.Add(a, uint32(b+24424616-dn)))
	dq = l0 + 68
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	ds = l0 + 72
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	du = l0 + 76
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(du))) = (dv^kN)&g ^ dv
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt ^ (dt^kM)&g
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr ^ (dr^kL)&g
	*(*int32)(unsafe.Add(a, uint32(do))) = dp ^ (dp^kK)&g
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm ^ (dm^kJ)&g
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk ^ (dk^kI)&g
	*(*int32)(unsafe.Add(a, uint32(dh))) = di ^ (di^kH)&g
	*(*int32)(unsafe.Add(a, uint32(df))) = dg ^ (dg^kG)&g
	*(*int32)(unsafe.Add(a, uint32(dd))) = de ^ (de^kF)&g
	*(*int32)(unsafe.Add(a, uint32(db))) = dc ^ (dc^kE)&g
	dw = l0 + 80
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	dy = l0 + 84
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	dA = l0 + 88
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	dC = l0 + 92
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	dE = l0 + 96
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	dG = l0 + 100
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	dI = l0 + 104
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	dK = l0 + 108
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	dM = l0 + 112
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	dO = l0 + 116
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(dO))) = (dP^kX)&g ^ dP
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN ^ (dN^kW)&g
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL ^ (dL^kV)&g
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ ^ (dJ^kU)&g
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH ^ (dH^kT)&g
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF ^ (dF^kS)&g
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD ^ (dD^kR)&g
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB ^ (dB^kQ)&g
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz ^ (dz^kP)&g
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx ^ (dx^kO)&g
	kY = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	dQ = l0 + 4
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	dS = l0 + 8
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	dU = l0 + 12
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	dW = l0 + 16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	dY = l0 + 20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	d0 = l0 + 24
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	d2 = l0 + 28
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	d4 = l0 + 32
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	d6 = l0 + 36
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	h = 0 - (int32(uint32(kY)>>2) ^ int32(uint32((o^5)&255-1)>>31))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h&(d8^k8) ^ d8
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7 ^ (d7^k7)&h
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5 ^ (d5^k6)&h
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3 ^ (d3^k5)&h
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1 ^ (d1^k4)&h
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ ^ (dZ^k3)&h
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX ^ (dX^k2)&h
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV ^ (dV^k1)&h
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT ^ (dT^k0)&h
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR ^ (dR^kZ)&h
	d9 = l0 + 40
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	eb = l0 + 44
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	la = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	ed = l0 + 48
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	ef = l0 + 52
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	eh = l0 + 56
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	ej = l0 + 60
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	le = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	el = -64
	em = l0 - el
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	lf = *(*int32)(unsafe.Add(a, uint32(b+24424736-el)))
	eo = l0 + 68
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	eq = l0 + 72
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	es = l0 + 76
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	li = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(es))) = (et^li)&h ^ et
	*(*int32)(unsafe.Add(a, uint32(eq))) = er ^ (er^lh)&h
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep ^ (ep^lg)&h
	*(*int32)(unsafe.Add(a, uint32(em))) = en ^ (en^lf)&h
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek ^ (ek^le)&h
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei ^ (ei^ld)&h
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg ^ (eg^lc)&h
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee ^ (ee^lb)&h
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec ^ (ec^la)&h
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea ^ (ea^k9)&h
	eu = l0 + 80
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	ew = l0 + 84
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	lk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	ey = l0 + 88
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ll = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	eA = l0 + 92
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	eC = l0 + 96
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	eE = l0 + 100
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	eG = l0 + 104
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	eI = l0 + 108
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	eK = l0 + 112
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	lr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	eM = l0 + 116
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(eM))) = (eN^ls)&h ^ eN
	*(*int32)(unsafe.Add(a, uint32(eK))) = eL ^ (eL^lr)&h
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ ^ (eJ^lq)&h
	*(*int32)(unsafe.Add(a, uint32(eG))) = eH ^ (eH^lp)&h
	*(*int32)(unsafe.Add(a, uint32(eE))) = eF ^ (eF^lo)&h
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD ^ (eD^ln)&h
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB ^ (eB^lm)&h
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez ^ (ez^ll)&h
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex ^ (ex^lk)&h
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev ^ (ev^lj)&h
	lt = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	eO = l0 + 4
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	lv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	eQ = l0 + 8
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	eS = l0 + 12
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	eU = l0 + 16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	eW = l0 + 20
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	eY = l0 + 24
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	e0 = l0 + 28
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	e2 = l0 + 32
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	e4 = l0 + 36
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	i = 0 - (int32(uint32(lt)>>2) ^ int32(uint32((o^6)&255-1)>>31))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i&(e6^lD) ^ e6
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5 ^ (e5^lC)&i
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3 ^ (e3^lB)&i
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1 ^ (e1^lA)&i
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ ^ (eZ^lz)&i
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX ^ (eX^ly)&i
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV ^ (eV^lx)&i
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT ^ (eT^lw)&i
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR ^ (eR^lv)&i
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP ^ (eP^lu)&i
	e7 = l0 + 40
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	e9 = l0 + 44
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	fb = l0 + 48
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	fd = l0 + 52
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	ff = l0 + 56
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	fh = l0 + 60
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	fj = -64
	fk = l0 - fj
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	lK = *(*int32)(unsafe.Add(a, uint32(b+24424856-fj)))
	fm = l0 + 68
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	fo = l0 + 72
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	fq = l0 + 76
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(fq))) = (fr^lN)&i ^ fr
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp ^ (fp^lM)&i
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn ^ (fn^lL)&i
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl ^ (fl^lK)&i
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi ^ (fi^lJ)&i
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg ^ (fg^lI)&i
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe ^ (fe^lH)&i
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc ^ (fc^lG)&i
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa ^ (fa^lF)&i
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8 ^ (e8^lE)&i
	fs = l0 + 80
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	fu = l0 + 84
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	fw = l0 + 88
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	fy = l0 + 92
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	fA = l0 + 96
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	fC = l0 + 100
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	fE = l0 + 104
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	fG = l0 + 108
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	fI = l0 + 112
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	fK = l0 + 116
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(fK))) = (fL^lX)&i ^ fL
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ ^ (fJ^lW)&i
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH ^ (fH^lV)&i
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF ^ (fF^lU)&i
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD ^ (fD^lT)&i
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB ^ (fB^lS)&i
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz ^ (fz^lR)&i
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx ^ (fx^lQ)&i
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv ^ (fv^lP)&i
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft ^ (ft^lO)&i
	lY = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	fM = l0 + 4
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	fO = l0 + 8
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	fQ = l0 + 12
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	fS = l0 + 16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	fU = l0 + 20
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	fW = l0 + 24
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	fY = l0 + 28
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	f0 = l0 + 32
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	f2 = l0 + 36
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	j = 0 - (int32(uint32(lY)>>2) ^ int32(uint32((o^7)&255-1)>>31))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j&(f4^mb) ^ f4
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3 ^ (f3^ma)&j
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1 ^ (f1^l9)&j
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ ^ (fZ^l8)&j
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX ^ (fX^l7)&j
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV ^ (fV^l6)&j
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT ^ (fT^l5)&j
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR ^ (fR^l4)&j
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP ^ (fP^l3)&j
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN ^ (fN^lZ)&j
	f5 = l0 + 40
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	mc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	f7 = l0 + 44
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	md = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	f9 = l0 + 48
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	me = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	gb = l0 + 52
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	gd = l0 + 56
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	mg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	gf = l0 + 60
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	gh = -64
	gi = l0 - gh
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	mi = *(*int32)(unsafe.Add(a, uint32(b+24424976-gh)))
	gk = l0 + 68
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	gm = l0 + 72
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	gp = l0 + 76
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(gp))) = (gq^ml)&j ^ gq
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn ^ (gn^mk)&j
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl ^ (gl^mj)&j
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj ^ (gj^mi)&j
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg ^ (gg^mh)&j
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge ^ (ge^mg)&j
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc ^ (gc^mf)&j
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga ^ (ga^me)&j
	*(*int32)(unsafe.Add(a, uint32(f7))) = f8 ^ (f8^md)&j
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6 ^ (f6^mc)&j
	gr = l0 + 80
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	gt = l0 + 84
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	gv = l0 + 88
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	gx = l0 + 92
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	gz = l0 + 96
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	gB = l0 + 100
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	gD = l0 + 104
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	gF = l0 + 108
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	gH = l0 + 112
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	gJ = l0 + 116
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = (gK^mv)&j ^ gK
	*(*int32)(unsafe.Add(a, uint32(gH))) = gI ^ (gI^mu)&j
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG ^ (gG^mt)&j
	*(*int32)(unsafe.Add(a, uint32(gD))) = gE ^ (gE^ms)&j
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC ^ (gC^mr)&j
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA ^ (gA^mq)&j
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy ^ (gy^mp)&j
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw ^ (gw^mo)&j
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu ^ (gu^mn)&j
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs ^ (gs^mm)&j
	mw = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	gL = 8
	mx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	gM = l0 + 4
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	my = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	gO = l0 + gL
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	gQ = l0 + 12
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	gS = l0 + 16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[344])))
	gU = l0 + 20
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	gW = l0 + 24
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	gY = l0 + 28
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	g0 = l0 + 32
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	g2 = l0 + 36
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	k = 0 - (int32(uint32(mw)>>2) ^ int32(uint32((o^gL)&255-1)>>31))
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k&(g4^mG) ^ g4
	*(*int32)(unsafe.Add(a, uint32(g2))) = g3 ^ (g3^mF)&k
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1 ^ (g1^mE)&k
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ ^ (gZ^mD)&k
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX ^ (gX^mC)&k
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV ^ (gV^mB)&k
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT ^ (gT^mA)&k
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR ^ (gR^mz)&k
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP ^ (gP^my)&k
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN ^ (gN^mx)&k
	g5 = l0 + 40
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	g7 = l0 + 44
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	g9 = l0 + 48
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	hb = l0 + 52
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[353])))
	hd = l0 + 56
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[354])))
	hf = l0 + 60
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[355])))
	hh = -64
	hi = l0 - hh
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	mN = *(*int32)(unsafe.Add(a, uint32(b+24425096-hh)))
	hk = l0 + 68
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[356])))
	hm = l0 + 72
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[357])))
	ho = l0 + 76
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(ho))) = (hp^mQ)&k ^ hp
	*(*int32)(unsafe.Add(a, uint32(hm))) = hn ^ (hn^mP)&k
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl ^ (hl^mO)&k
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj ^ (hj^mN)&k
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg ^ (hg^mM)&k
	*(*int32)(unsafe.Add(a, uint32(hd))) = he ^ (he^mL)&k
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc ^ (hc^mK)&k
	*(*int32)(unsafe.Add(a, uint32(g9))) = ha ^ (ha^mJ)&k
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8 ^ (g8^mI)&k
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6 ^ (g6^mH)&k
	hq = l0 + 80
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[359])))
	hs = l0 + 84
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[360])))
	hu = l0 + 88
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[361])))
	hw = l0 + 92
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[362])))
	hy = l0 + 96
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	hA = l0 + 100
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	hC = l0 + 104
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	hE = l0 + 108
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	hG = l0 + 112
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	hI = l0 + 116
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(hI))) = (hJ^m0)&k ^ hJ
	*(*int32)(unsafe.Add(a, uint32(hG))) = hH ^ (hH^mZ)&k
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF ^ (hF^mY)&k
	*(*int32)(unsafe.Add(a, uint32(hC))) = hD ^ (hD^mX)&k
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB ^ (hB^mW)&k
	*(*int32)(unsafe.Add(a, uint32(hy))) = hz ^ (hz^mV)&k
	*(*int32)(unsafe.Add(a, uint32(hw))) = hx ^ (hx^mU)&k
	*(*int32)(unsafe.Add(a, uint32(hu))) = hv ^ (hv^mT)&k
	*(*int32)(unsafe.Add(a, uint32(hs))) = ht ^ (ht^mS)&k
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr ^ (hr^mR)&k
	y = l0 + 72
	nF = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = nF
	hK = -64
	z = l0 - hK
	nG = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = nG
	hL = 56
	A = l0 + hL
	nH = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = nH
	hM = 48
	B = l0 + hM
	nI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = nI
	hN = 40
	C = l0 + hN
	nJ = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = nO
	n = 0
	hO = 80
	D = l0 + hO
	m1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n - m1
	hP = 84
	E = l0 + hP
	m2 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n - m2
	hQ = 88
	F = l0 + hQ
	m3 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n - m3
	hR = 92
	G = l0 + hR
	m4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = n - m4
	hS = 96
	H = l0 + hS
	m5 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = n - m5
	hT = 100
	I = l0 + hT
	m6 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = n - m6
	hU = 104
	J = l0 + hU
	m7 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = n - m7
	hV = 108
	K = l0 + hV
	m8 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = n - m8
	hW = 112
	L = l0 + hW
	m9 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = n - m9
	hX = 116
	N = l0 + hX
	na = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = n - na
	hY = 8
	hZ = c + hY
	iJ = 12
	nb = *(*int32)(unsafe.Add(a, uint32(c+iJ)))
	h0 = l0 + 4
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	iK = 16
	nc = *(*int32)(unsafe.Add(a, uint32(c+iK)))
	h2 = l0 + hY
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	iL = 20
	nd = *(*int32)(unsafe.Add(a, uint32(c+iL)))
	h4 = l0 + iJ
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	iM = 24
	ne = *(*int32)(unsafe.Add(a, uint32(c+iM)))
	h6 = l0 + iK
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	iN = 28
	nf = *(*int32)(unsafe.Add(a, uint32(c+iN)))
	h8 = l0 + iL
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	iO = 32
	ng = *(*int32)(unsafe.Add(a, uint32(c+iO)))
	ia = l0 + iM
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	iP = 36
	nh = *(*int32)(unsafe.Add(a, uint32(c+iP)))
	ic = l0 + iN
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ni = *(*int32)(unsafe.Add(a, uint32(c+hN)))
	ie = l0 + iO
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	iQ = 44
	nj = *(*int32)(unsafe.Add(a, uint32(c+iQ)))
	ih = l0 + iP
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	l = n - R
	ij = *(*int32)(unsafe.Add(a, uint32(l0)))
	nk = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l&(ij^nk) ^ ij
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii ^ (ii^nj)&l
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig ^ (ig^ni)&l
	*(*int32)(unsafe.Add(a, uint32(ic))) = id ^ (id^nh)&l
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib ^ (ib^ng)&l
	*(*int32)(unsafe.Add(a, uint32(h8))) = h9 ^ (h9^nf)&l
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7 ^ (h7^ne)&l
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5 ^ (h5^nd)&l
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3 ^ (h3^nc)&l
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1 ^ (h1^nb)&l
	ik = *(*int32)(unsafe.Add(a, uint32(C)))
	nl = *(*int32)(unsafe.Add(a, uint32(c+hM)))
	il = l0 + iQ
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	iR = 52
	nm = *(*int32)(unsafe.Add(a, uint32(c+iR)))
	in = *(*int32)(unsafe.Add(a, uint32(B)))
	nn = *(*int32)(unsafe.Add(a, uint32(c+hL)))
	io = l0 + iR
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iS = 60
	no = *(*int32)(unsafe.Add(a, uint32(c+iS)))
	iq = *(*int32)(unsafe.Add(a, uint32(A)))
	np = *(*int32)(unsafe.Add(a, uint32(c+64)))
	ir = l0 + iS
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	iT = 68
	nq = *(*int32)(unsafe.Add(a, uint32(c+iT)))
	it = *(*int32)(unsafe.Add(a, uint32(z)))
	nr = *(*int32)(unsafe.Add(a, uint32(hZ-hK)))
	iu = l0 + iT
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iU = 76
	ns = *(*int32)(unsafe.Add(a, uint32(c+iU)))
	iw = *(*int32)(unsafe.Add(a, uint32(y)))
	nt = *(*int32)(unsafe.Add(a, uint32(c+hO)))
	ix = l0 + iU
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	nu = *(*int32)(unsafe.Add(a, uint32(c+hP)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = (iy^nu)&l ^ iy
	*(*int32)(unsafe.Add(a, uint32(y))) = iw ^ (iw^nt)&l
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv ^ (iv^ns)&l
	*(*int32)(unsafe.Add(a, uint32(z))) = it ^ (it^nr)&l
	*(*int32)(unsafe.Add(a, uint32(ir))) = is ^ (is^nq)&l
	*(*int32)(unsafe.Add(a, uint32(A))) = iq ^ (iq^np)&l
	*(*int32)(unsafe.Add(a, uint32(io))) = ip ^ (ip^no)&l
	*(*int32)(unsafe.Add(a, uint32(B))) = in ^ (in^nn)&l
	*(*int32)(unsafe.Add(a, uint32(il))) = im ^ (im^nm)&l
	*(*int32)(unsafe.Add(a, uint32(C))) = ik ^ (ik^nl)&l
	iz = *(*int32)(unsafe.Add(a, uint32(D)))
	nv = *(*int32)(unsafe.Add(a, uint32(c+hQ)))
	iA = *(*int32)(unsafe.Add(a, uint32(E)))
	nw = *(*int32)(unsafe.Add(a, uint32(c+hR)))
	iB = *(*int32)(unsafe.Add(a, uint32(F)))
	nx = *(*int32)(unsafe.Add(a, uint32(c+hS)))
	iC = *(*int32)(unsafe.Add(a, uint32(G)))
	ny = *(*int32)(unsafe.Add(a, uint32(c+hT)))
	iD = *(*int32)(unsafe.Add(a, uint32(H)))
	nz = *(*int32)(unsafe.Add(a, uint32(c+hU)))
	iE = *(*int32)(unsafe.Add(a, uint32(I)))
	nA = *(*int32)(unsafe.Add(a, uint32(c+hV)))
	iF = *(*int32)(unsafe.Add(a, uint32(J)))
	nB = *(*int32)(unsafe.Add(a, uint32(c+hW)))
	iG = *(*int32)(unsafe.Add(a, uint32(K)))
	nC = *(*int32)(unsafe.Add(a, uint32(c+hX)))
	iH = *(*int32)(unsafe.Add(a, uint32(L)))
	nD = *(*int32)(unsafe.Add(a, uint32(c+120)))
	iI = *(*int32)(unsafe.Add(a, uint32(N)))
	nE = *(*int32)(unsafe.Add(a, uint32(c+124)))
	*(*int32)(unsafe.Add(a, uint32(N))) = (iI^nE)&l ^ iI
	*(*int32)(unsafe.Add(a, uint32(L))) = iH ^ (iH^nD)&l
	*(*int32)(unsafe.Add(a, uint32(K))) = iG ^ (iG^nC)&l
	*(*int32)(unsafe.Add(a, uint32(J))) = iF ^ (iF^nB)&l
	*(*int32)(unsafe.Add(a, uint32(I))) = iE ^ (iE^nA)&l
	*(*int32)(unsafe.Add(a, uint32(H))) = iD ^ (iD^nz)&l
	*(*int32)(unsafe.Add(a, uint32(G))) = iC ^ (iC^ny)&l
	*(*int32)(unsafe.Add(a, uint32(F))) = iB ^ (iB^nx)&l
	*(*int32)(unsafe.Add(a, uint32(E))) = iA ^ (iA^nw)&l
	*(*int32)(unsafe.Add(a, uint32(D))) = iz ^ (iz^nv)&l
	m.G0 = c + 128
	return
}
