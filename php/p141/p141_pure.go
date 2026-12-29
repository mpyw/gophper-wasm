//go:build !arm64 && !amd64

package p141

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p140"
	"math"
	"unsafe"
)

func Fn321(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var t, R, S, h, u, i, v, w, x, e int64
	var c, T, y, U, V, d, j, W, z, X, A, Y, Z, aa, B, k int32
	var C, l, f, n, ab, D, E, o, F, G, p, q, H, I, J, K int32
	var b, L, ac, g, ad, N, ae, af, r, O, P, s, ag, Q int32
	t = 0
	if l1&3 != t {
		c = 0
		goto b
	}
	R = base.I64_rem_s(l1, int64(100))
	if R != 0 {
		c = 1
		goto b
	}
	S = base.I64_rem_s(l1, int64(400))
	c = base.B2i32(S == 0)
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch T - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		e = t
	}
a:
	return e
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(d < 3)))
	W = base.I32_div_s(j, int32(400))
	z = base.I32_rem_s(j, int32(100))
	X = base.I32_div_s(j, int32(-100))
	A = 1
	Y = base.I32_rem_s(d+9, int32(12))
	Z = base.I32_div_s(base.I32_extend16_s(Y*26+24), int32(10))
	aa = base.I32_div_s(base.I32_extend8_s(z), int32(4))
	B = 7
	k = base.I32_rem_s(W+z+X<<(uint(A)%32)+base.I32_extend16_s(Z+A)+base.I32_extend8_s(aa), B)
	if k < 0 {
		goto g
	}
	C = k
h:
	l = V - C
	if l < 0 {
		goto i
	}
	f = l
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n < 2 {
		p = f
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c*48+d<<2)+uint32(_consts[0])))
	D = 7
	E = n - 1
	o = f
k:
	F = o + 7
	if ab <= F {
		p = o
		goto c
	}
	G = E - 1
	if G != 0 {
		E = G
		o = F
		goto k
	}
	p = f + n*D - D
c:
	h = base.I64_extend_i32_s(p * 86400)
	q = d - 1
	if q <= 0 {
		e = h
		goto a
	}
	H = 3
	I = q & H
	J = c * 48
	K = 0
	if uint32(H) <= uint32(d-2) {
		goto l
	}
	O = K
	v = h
m:
	P = I
	s = J + O<<2 + 9749888
	w = v
n:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	x = w + base.I64_extend_i32_s(ag*86400)
	Q = P - 1
	if Q != 0 {
		P = Q
		s = s + 4
		w = x
		goto n
	}
	e = x
	goto a
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	return base.I64_extend_i32_s(U * 86400)
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	return (base.I64_extend_i32_u(c&base.B2i32(59 < y)) + base.I64_extend_i32_s(y-1)) * 86400
g:
	C = k + B
	goto h
i:
	f = l + 7
	goto j
l:
	b = J + 9749888
	L = K
	u = h
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = 86400
	ad = *(*int32)(unsafe.Add(a, uint32(b+8)))
	N = 4
	ae = *(*int32)(unsafe.Add(a, uint32(b+N)))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	i = base.I64_extend_i32_s(ac*g) + (base.I64_extend_i32_s(ad*g) + (base.I64_extend_i32_s(ae*g) + (u + base.I64_extend_i32_s(af*g))))
	r = L + N
	if q&2147483644 != r {
		b = b + 16
		L = r
		u = i
		goto o
	}
	if I == 0 {
		e = i
		goto a
	}
	O = r
	v = i
	goto m
}
func Fn516(m *base.Module, l0 int32) int64 {
	a := m.M
	var bX, b, bY, bZ, W, b0, d, q, b1, X, b2, Y, b3, b4, b5, Z int32
	var b6, f, aa, r, h, z, ab, ac, ad, b7, ae, af, ag, ah, ai, A int32
	var aj, ak, al, am, b8, an, B, ao, b9, ap, s, i, C, aq, ar, as int32
	var ca, at, au, av, aw, ax, D, ay, az, aA, aB, cb, aC, E, aD, cc int32
	var aE, t, j, F, aF, aG, aH, cd, aI, aJ, aK, aL, aM, G, aN, aO int32
	var aP, aQ, ce, aR, H, aS, cf, aT, u, k, I, aU, aV, aW, cg, aX int32
	var aY, aZ, a0, a1, J, a2, a3, a4, a5, ch, a6, K, a7, ci, a8, v int32
	var l, L, a9, ba, bb, cj, bc, bd, be, bf, bg, N, bh, bi, bj, bk int32
	var ck, bl, O, bm, cl, cm, w, n, P, bn, bo, bp, cn, bq, br, bs int32
	var bt, bu, Q, bv, bw, bx, by, co, bz, R, x, cp, y, o, S, bA int32
	var bB, bC, cq, bD, bE, bF, bG, bH, T, bI, bJ, bK, bL, cr, bM, U int32
	var bN, e, g, c, bO, bP, bQ, cs, bR, bS, ct, cu, cv int32
	var V, cw, bT, bU, bV, cx, cy, cz, cA, cB, cC, cD, bW, cE, p int64
	bX = m.G0
	b = bX - 80
	m.G0 = b
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bY == 23 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bZ == 24 {
		goto d
	}
	W = 0
	Fn8929(m, W, 2, 8627961, W)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	p = -1
b:
	m.G0 = b + 80
	return p
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = Fn28008(m, q, 0, d)
	a = m.M
	if b1 != 0 {
		goto u
	}
	if 12 < uint32(d) {
		goto v
	}
	Y = q
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn8929(m, 0, 2, 8401003, b)
	a = m.M
	b3 = m.ExcPending
	if b3 == 0 {
		p = -1
		goto b
	}
a:
	return 0
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 14 < uint32(d) {
		goto e
	}
	if b4 != 24 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn8929(m, 0, 2, 8401003, b+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	p = -1
	goto b
t:
	Y = 9357320
	goto w
u:
	X = 0
	Fn8929(m, X, 2, 8627998, X)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	p = -1
	goto b
e:
	Z = Fn9500(m, q, d)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = V
	f = d + Z
	aa = f - 3
	r = aa
f:
	h = r + 1
	z = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	ab = z & 255
	if ab == 32 {
		r = h
		goto f
	}
	if 4294967290 < uint32(z-14) {
		r = h
		goto f
	}
	ac = 1
	switch ab - 43 {
	case 0:
		ad = ac
		goto g
	default:
	case 2:
		goto x
	}
	ae = h - 1
	af = z
	ag = ac
y:
	ah = 0
	ai = af - 48
	if uint32(ai) <= 9 {
		goto z
	}
	B = ah
A:
	if ag != 0 {
		goto B
	}
	ao = B
C:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = f - 5
	s = ap
h:
	i = s + 1
	C = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	aq = C & 255
	if aq == 32 {
		s = i
		goto h
	}
	if 4294967290 < uint32(C-14) {
		s = i
		goto h
	}
	ar = 1
	switch aq - 43 {
	case 0:
		as = ar
		goto i
	default:
	case 2:
		goto D
	}
	at = i - 1
	au = C
	av = ar
E:
	aw = 0
	ax = au - 48
	if uint32(ax) <= 9 {
		goto F
	}
	E = aw
G:
	if av != 0 {
		goto H
	}
	aD = E
I:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD
	aE = f - 7
	t = aE
j:
	j = t + 1
	F = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aF = F & 255
	if aF == 32 {
		t = j
		goto j
	}
	if 4294967290 < uint32(F-14) {
		t = j
		goto j
	}
	aG = 1
	switch aF - 43 {
	case 0:
		aH = aG
		goto k
	default:
	case 2:
		goto J
	}
	aI = j - 1
	aJ = F
	aK = aG
K:
	aL = 0
	aM = aJ - 48
	if uint32(aM) <= 9 {
		goto L
	}
	H = aL
M:
	if aK != 0 {
		goto N
	}
	aS = H
O:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = f - 9
	u = aT
l:
	k = u + 1
	I = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aU = I & 255
	if aU == 32 {
		u = k
		goto l
	}
	if 4294967290 < uint32(I-14) {
		u = k
		goto l
	}
	aV = 1
	switch aU - 43 {
	case 0:
		aW = aV
		goto m
	default:
	case 2:
		goto P
	}
	aX = k - 1
	aY = I
	aZ = aV
Q:
	a0 = 0
	a1 = aY - 48
	if uint32(a1) <= 9 {
		goto R
	}
	K = a0
S:
	if aZ != 0 {
		goto T
	}
	a7 = K
U:
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	a8 = f - 11
	v = a8
n:
	l = v + 1
	L = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	a9 = L & 255
	if a9 == 32 {
		v = l
		goto n
	}
	if 4294967290 < uint32(L-14) {
		v = l
		goto n
	}
	ba = 1
	switch a9 - 43 {
	case 0:
		bb = ba
		goto o
	default:
	case 2:
		goto V
	}
	bc = l - 1
	bd = L
	be = ba
W:
	bf = 0
	bg = bd - 48
	if uint32(bg) <= 9 {
		goto X
	}
	O = bf
Y:
	if be != 0 {
		goto Z
	}
	bm = O
aa:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm - 1
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cm == 23 {
		goto ab
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cp != 24 {
		goto c
	}
	y = f - 15
p:
	o = y + 1
	S = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	bA = S & 255
	if bA == 32 {
		y = o
		goto p
	}
	if 4294967290 < uint32(S-14) {
		y = o
		goto p
	}
	bB = 1
	switch bA - 43 {
	case 0:
		bC = bB
		goto q
	default:
	case 2:
		goto ac
	}
	bD = o - 1
	bE = S
	bF = bB
ad:
	bG = 0
	bH = bE - 48
	if uint32(bH) <= 9 {
		goto ae
	}
	U = bG
af:
	if bF != 0 {
		goto ag
	}
	bN = U
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN - 1900
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	e = b + 32
	g = m.G0
	c = g + -64
	m.G0 = c
	cw = Fn27854(m, e)
	a = m.M
	bO = g + -16
	bP = g + -12
	bQ = g + -8
	Fn27852(m, bO, bP, g+-52, bQ)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bS != ct {
		goto ai
	}
	bT = 0
aj:
	if 0 <= bS {
		goto ak
	}
	bU = 0
al:
	bV = cw - (bU + base.I64_extend_i32_s(bR))
	Fn27852(m, bO, bP, g+-52, bQ)
	a = m.M
	cx = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	cu = Fn27849(m, bV+cx, g+-48)
	a = m.M
	if 0 <= cu {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 61
	bW = -1
an:
	m.G0 = c - -64
	cE = int64(*(*int32)(unsafe.Add(a, uint32(b)+68)))
	Fn9443(m, Z)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	p = bW + cE
	goto b
g:
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	ae = h
	af = b7
	ag = ad
	goto y
x:
	ad = 0
	goto g
z:
	A = ae + 1
	aj = ai
	ak = ah
ao:
	al = 10
	am = ak*al - aj
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	an = b8 - 48
	if uint32(an) < uint32(al) {
		A = A + 1
		aj = an
		ak = am
		goto ao
	}
	B = am
	goto A
B:
	ao = 0 - B
	goto C
i:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	at = i
	au = ca
	av = as
	goto E
D:
	as = 0
	goto i
F:
	D = at + 1
	ay = ax
	az = aw
ap:
	aA = 10
	aB = az*aA - ay
	cb = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	aC = cb - 48
	if uint32(aC) < uint32(aA) {
		D = D + 1
		ay = aC
		az = aB
		goto ap
	}
	E = aB
	goto G
H:
	aD = 0 - E
	goto I
k:
	cd = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aI = j
	aJ = cd
	aK = aH
	goto K
J:
	aH = 0
	goto k
L:
	G = aI + 1
	aN = aM
	aO = aL
aq:
	aP = 10
	aQ = aO*aP - aN
	ce = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	aR = ce - 48
	if uint32(aR) < uint32(aP) {
		G = G + 1
		aN = aR
		aO = aQ
		goto aq
	}
	H = aQ
	goto M
N:
	aS = 0 - H
	goto O
m:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	aX = k
	aY = cg
	aZ = aW
	goto Q
P:
	aW = 0
	goto m
R:
	J = aX + 1
	a2 = a1
	a3 = a0
ar:
	a4 = 10
	a5 = a3*a4 - a2
	ch = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	a6 = ch - 48
	if uint32(a6) < uint32(a4) {
		J = J + 1
		a2 = a6
		a3 = a5
		goto ar
	}
	K = a5
	goto S
T:
	a7 = 0 - K
	goto U
o:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	bc = l
	bd = cj
	be = bb
	goto W
V:
	bb = 0
	goto o
X:
	N = bc + 1
	bh = bg
	bi = bf
as:
	bj = 10
	bk = bi*bj - bh
	ck = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	bl = ck - 48
	if uint32(bl) < uint32(bj) {
		N = N + 1
		bh = bl
		bi = bk
		goto as
	}
	O = bk
	goto Y
Z:
	bm = 0 - O
	goto aa
ab:
	w = f - 13
r:
	n = w + 1
	P = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	bn = P & 255
	if bn == 32 {
		w = n
		goto r
	}
	if 4294967290 < uint32(P-14) {
		w = n
		goto r
	}
	bo = 1
	switch bn - 43 {
	case 0:
		bp = bo
		goto s
	default:
	case 2:
		goto at
	}
	bq = n - 1
	br = P
	bs = bo
au:
	bt = 0
	bu = br - 48
	if uint32(bu) <= 9 {
		goto av
	}
	R = bt
aw:
	if bs != 0 {
		goto ax
	}
	x = R
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	if 67 < x {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 100
	goto c
s:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	bq = n
	br = cn
	bs = bp
	goto au
at:
	bp = 0
	goto s
av:
	Q = bq + 1
	bv = bu
	bw = bt
az:
	bx = 10
	by = bw*bx - bv
	co = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	bz = co - 48
	if uint32(bz) < uint32(bx) {
		Q = Q + 1
		bv = bz
		bw = by
		goto az
	}
	R = by
	goto aw
ax:
	x = 0 - R
	goto ay
q:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	bD = o
	bE = cq
	bF = bC
	goto ad
ac:
	bC = 0
	goto q
ae:
	T = bD + 1
	bI = bH
	bJ = bG
aA:
	bK = 10
	bL = bJ*bK - bI
	cr = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	bM = cr - 48
	if uint32(bM) < uint32(bK) {
		T = T + 1
		bI = bM
		bJ = bL
		goto aA
	}
	U = bL
	goto af
ag:
	bN = 0 - U
	goto ah
ai:
	bT = base.I64_extend_i32_s(cs - bR)
	goto aj
ak:
	bU = bT
	goto al
am:
	cy = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cD
	bW = bV
	goto an
}
func Fn854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, K, b, k, L, d, N, O, l, n, P, e, f, Q, R, o int32
	var p, S, g, q, h, r, s, t, T, U, u, V, v, W, i, w int32
	var x, X, j, y, Y, Z, aa, z, ab, A, ac, ad, ae, af, ag, ah int32
	var ai, aj, B, C, D, E, F, G, H, I, J, ak int32
	c = 0
	K = m.G0
	b = K - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto h
	}
	d = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	l = 1
	n = Fn9547(m, d, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n == 0 {
		B = d
		C = l
		goto d
	}
	e = n
j:
	f = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 6 {
		goto k
	}
	o = 2
	p = Fn9547(m, f, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if p == 0 {
		B = f
		C = o
		goto d
	}
	g = p
l:
	q = 25533812
	if k == 2 {
		i = q
		goto b
	}
	h = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 4 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = u
	v = u
n:
	if 0 <= v {
		i = b + 284
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 3, 8959838, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	m.G0 = b + 288
	return
f:
	Fn9530(m, J, H, 0, I, G)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
h:
	Fn9529(m, 2, 3)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		G = c
		H = c
		I = 0
		J = 1
		goto f
	}
a:
	return
g:
	G = D
	H = E
	I = F
	J = 9
	goto f
d:
	D = B
	E = C
	F = 4
	goto g
i:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	e = O
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = R
	goto l
b:
	w = 16
	*(*int32)(unsafe.Add(a, _consts[2])) = b + w
	x = e + w
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	y = 0
	Y = Fn910(m, b+280, x, x+X, j, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto o
	}
	z = g + 16
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = 0
	ac = Fn910(m, b+276, z, z+ab, j, A, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ah = Fn881(m, af, ag, j, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
c:
	Fn895(m, b+280)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn895(m, b+276)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[2])) = 0
	goto e
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+284))
	v = V
	goto n
m:
	s = 1
	if r == s {
		goto r
	}
	t = 3
	T = Fn9553(m, h, b+284, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto q
	}
	D = h
	E = t
	F = s
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	i = q
	goto b
o:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
p:
	Fn9538(m, 2, 8923640, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, q, h, r, s, t, u, i, v, w, x, y, z, A, d int32
	var B, C, D, E, F, j, G, H, I, J, K, L, N, O, e, P int32
	var Q, R, S, T, k, U, V, W, X, l, n, Y, Z, aa, f, ab int32
	var ac, ad, ae, af, o, ag, ah, ai, aj, g, p, ak, al, am int32
	_, _, _, _ = z, N, Z, al
	c = m.G0
	b = c + -64
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if q == 0 {
		goto e
	}
	h = l0 + 24
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = Fn11512(m, h, 0, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	if l1 != 0 {
		goto g
	}
h:
	Fn11805(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	z = Fn21927(m, x, 10037, c+-16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = Fn11512(m, d+32, 0, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	if l1 != 0 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11805(m, H+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+20)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	N = Fn21927(m, L, 10009, c+-32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = Fn11512(m, e+40, 0, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto c
	}
	if l1 != 0 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11805(m, V+40)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 7
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = l
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Z = Fn21927(m, Y, 10029, c+-48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if ab == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = Fn11512(m, f+40, 0, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	if l1 != 0 {
		goto m
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11805(m, ah+40)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+48)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = g
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	al = Fn21927(m, ak, 10001, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	m.G0 = b - -64
	return
a:
	return
g:
	i = 0
	Fn8929(m, i, 2, 8582169, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
i:
	j = 0
	Fn8929(m, j, 2, 8472772, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	k = 0
	Fn8929(m, k, 2, 8472649, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
m:
	o = 0
	Fn8929(m, o, 2, 8472714, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, d, T, z, U, g, V, h, c, W, X, i, Y, A, Z, q int32
	var r, B, C, D, j, E, k, F, aa, s, ab, ac, ad, t, ae, af int32
	var ag, G, ah, ai, l, u, n, aj, v, H, ak, al, e, o, I, J int32
	var am, an, f, ao, ap, aq, w, K, p, ar, as, L, at, x, y, au int32
	var av, aw, N, O, ax, P, Q, ay, az, aA, R, b, aB int32
	S = m.G0
	d = S - 16
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 2 {
		goto g
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 8 {
		goto h
	}
	s = c
i:
	if s == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn9530(m, 3, 1, ac+16, 0, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
g:
	z = 2
	Fn9529(m, z, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto c
	}
a:
	return
d:
	t = l0 - -64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae != 7 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if G == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(ai-8)))
	u = 0
	n = Fn9493(m, G, 4, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if H != 0 {
		goto m
	}
	p = u
n:
	ar = Fn2089(m, 4, p)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	if L != 0 {
		goto o
	}
p:
	x = p << 2
	y = Fn9502(m, x)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7]))) = y
	if y == 0 {
		goto f
	}
	if x != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9]))) = p
f:
	Fn9443(m, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
h:
	if c == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if i == c {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Y&1 != 0 {
		goto s
	}
	D = i
t:
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(j == c)
	if j == c {
		k = E
		goto e
	}
	if j != 0 {
		D = j
		goto t
	}
	k = E
e:
	F = k
u:
	if F != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	s = aa
	goto i
s:
	A = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if A == 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+288))
	q = Z
	r = A - 1
w:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = base.B2i32(B == c)
	if B == c {
		k = C
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto w
	}
	k = C
	goto e
v:
	F = 0
	goto u
j:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
k:
	Fn9530(m, 9, 2, 0, 6, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
l:
	Fn9543(m, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
x:
	Fn9443(m, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N == 10 {
		goto y
	}
	P = f
	Q = N
z:
	switch Q&255 - 2 {
	case 0, 1, 16:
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
	case 7:
		goto G
	case 8, 9, 13, 15:
		goto H
	case 10:
		goto I
	case 11:
		goto J
	case 12:
		goto K
	case 14:
		goto L
	case 17:
		goto M
	default:
		R = 8710982
	}
N:
	b = R
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn9537(m, 2, 8678822, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
m:
	ak = *(*int32)(unsafe.Add(a, uint32(v)+8))
	al = *(*int32)(unsafe.Add(a, uint32(v)+16))
	e = al
	o = u
	I = H
O:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if J != 0 {
		goto P
	}
	w = o
Q:
	K = I - 1
	if K != 0 {
		e = e + (ak<<1&8 ^ 24)
		o = w
		I = K
		goto O
	}
	p = w
	goto n
P:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(am)
	if J == 10 {
		goto R
	}
	f = e
S:
	ao = Fn11639(m, f, d+15)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if aq != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n+o<<2))) = ao
	w = o + 1
	goto Q
R:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	f = an + 8
	goto S
o:
	Fn9443(m, L)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto p
q:
	base.MemoryCopy(m, y, n, x)
	goto r
A:
	R = 8705109
	goto N
H:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b = 8493992
	goto b
L:
	b = 8896023
	goto b
K:
	b = 8891287
	goto b
E:
	b = 8414685
	goto b
J:
	b = 8839066
	goto b
I:
	b = 8839331
	goto b
G:
	b = 8869551
	goto b
D:
	b = 8758555
	goto b
C:
	b = 8494133
	goto b
B:
	b = 8459864
	goto b
F:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	b = aA + 16
	goto b
y:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	Q = ax
	goto z
}
func Fn2284(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, p, C, q, c, D, l, r, E, F, G, d, e, f, H, I int32
	var J, K, L, N, g, s, O, P, Q, R, b, t, u, v, w, S int32
	var h, i, j, x, T, y, U, z, V, A, n, k, o int32
	if l1 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = B + l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C | base.B2i32(uint32(q) < uint32(l2|p))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(c+l2) <= uint32(q) {
		goto b
	}
	l = l1 + l2
	if c != 0 {
		goto c
	}
	g = l1
d:
	s = l - 16
	if uint32(g) <= uint32(s) {
		goto e
	}
	k = g
f:
	if uint32(l) <= uint32(k) {
		goto a
	}
	o = l - k
	if o != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
a:
	return
b:
	if l2 != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = D + l2
	return
i:
	base.MemoryCopy(m, l0+c+24, l1, l2)
	goto j
c:
	r = 16 - c
	if r != 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = -2048144777
	e = 13
	f = -1640531535
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.I32_rotl(F+G*d, e) * f
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_rotl(H+I*d, e) * f
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.I32_rotl(J+K*d, e) * f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = base.I32_rotl(L+N*d, e) * f
	g = l1 - E + 16
	goto d
k:
	base.MemoryCopy(m, l0+24+c, l1, r)
	goto l
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = g
	t = O
	u = P
	v = Q
	w = R
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	h = -2048144777
	i = 13
	j = -1640531535
	x = base.I32_rotl(S*h+w, i) * j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	y = base.I32_rotl(T*h+v, i) * j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	U = *(*int32)(unsafe.Add(a, uint32(b+8)))
	z = base.I32_rotl(U*h+u, i) * j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	A = base.I32_rotl(V*h+t, i) * j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	n = b + 16
	if uint32(n) <= uint32(s) {
		b = n
		t = A
		u = z
		v = y
		w = x
		goto m
	}
	k = n
	goto f
g:
	base.MemoryCopy(m, l0+24, k, o)
	goto h
}
func Fn2358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, b, aa, ab, ac, ad, ae, x, af, h, y, z, A, i, j, B int32
	var ag, C, ah, D, k, E, l, F, ai, n, o, G, H, p, q, I int32
	var aj, J, ak, K, r, L, s, N, al, O, P, Q, R, S, t, u int32
	var T, am, U, an, V, v, W, w, c, ao, ap, d, aq, ar, as, e int32
	var at, au, f, av, aw, ax, ay, az, X, aA, Y, g int32
	var aB, aC, aD, aE, aF, aG, aH, aI int64
	Z = m.G0
	b = Z - 32
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	ab = Fn9565(m, aa, 9041110, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != -1 {
		goto h
	}
i:
	m.G0 = b + 32
	return
a:
	return
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if 64 <= uint32(ae) {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if y == 14 {
		goto k
	}
	n = y
	o = h
l:
	if n == 15 {
		goto m
	}
	O = n
	P = o
n:
	Q = 2
	if O != 17 {
		g = Q
		goto b
	}
	R = P + 16
	S = 8762757
	if R == S {
		goto o
	}
	t = R
	u = S
	T = 17
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[10]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[10]))))
	if U == V {
		goto q
	}
	w = U - V
c:
	if w != 0 {
		g = Q
		goto b
	}
	c = Fn9466(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 98784247808
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(ap)
	aB = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+31)) = aD
	f = c
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = Fn11415(m, f, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ay&64 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	X = az - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto e
	}
	Fn9443(m, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	if aw != 0 {
		goto r
	}
	Y = 3
s:
	g = Y
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	x = 2
	Fn8929(m, 0, x, 8518263, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = x
	goto b
t:
	e = Fn9466(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(au)
	aG = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(e)+29)) = aI
	f = e
	goto d
u:
	d = Fn9466(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ar)
	aE = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aF
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	f = d
	goto d
k:
	z = h + 16
	A = 8762446
	if z == A {
		goto v
	}
	i = z
	j = A
	B = 14
w:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[10]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[10]))))
	if C == D {
		goto x
	}
	l = C - D
f:
	if l == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+12))
	n = ai
	o = F
	goto l
v:
	l = 0
	goto f
y:
	l = 0
	goto f
x:
	k = 1
	E = B - k
	if E != 0 {
		i = i + k
		j = j + k
		B = E
		goto w
	}
	goto y
m:
	G = o + 16
	H = 8762424
	if G == H {
		goto z
	}
	p = G
	q = H
	I = 15
A:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[10]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[10]))))
	if J == K {
		goto B
	}
	s = J - K
g:
	if s == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = al
	P = N
	goto n
z:
	s = 0
	goto g
C:
	s = 0
	goto g
B:
	r = 1
	L = I - r
	if L != 0 {
		p = p + r
		q = q + r
		I = L
		goto A
	}
	goto C
o:
	w = 0
	goto c
D:
	w = 0
	goto c
q:
	v = 1
	W = T - v
	if W != 0 {
		t = t + v
		u = u + v
		T = W
		goto p
	}
	goto D
r:
	Y = 2
	goto s
}
func Fn2910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, N, b, O, s, P, t, Q, k, u, v, w, x, R, S, y int32
	var z, A, B, T, C, U, V, n, o, W, X, c, Y, D, Z, aa int32
	var ab, g, h, i, E, e, F, ac, ad, ae, af, G, ag, ah, p, H int32
	var q, d, ai, aj, ak, I, J, K, al, r, am, f, an, j, ao, L int32
	var ap int32
	l = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	Fn2376(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	s = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != s {
		goto h
	}
	k = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto i
	}
	if u == 4 {
		goto j
	}
	x = 1
	R = Fn9560(m, k, b+24, b+20, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto k
	}
	y = k
	z = x
	A = 9
	B = 28
l:
	Fn9530(m, A, z, 0, B, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
d:
	W = Fn2855(m, b+28, n, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) <= 55295 {
		goto n
	}
	if uint32(c) <= 65535 {
		goto o
	}
	if 1114111 < uint32(c) {
		g = 3596
		goto b
	}
	if 919551 < uint32(c) {
		g = 13540
		goto b
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[20]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aa<<1)+uint32(_consts[21]))))
	g = c&31 + ab<<2
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[21]))))
	if h&8 == 0 {
		goto p
	}
	i = int32(uint32(h)>>3) & 8190
	E = i + 24077218
	e = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))))
	if h&2 == 0 {
		goto f
	}
	if e&16 == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[23]))))
	if e&256 != 0 {
		goto q
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(E+F<<1))))
	p = ac
r:
	if e&1024 != 0 {
		goto s
	}
	H = p
t:
	q = H + c
g:
	d = q
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ai != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = V
	o = U
	goto d
i:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	n = C
	o = -1
	goto d
h:
	t = 1
	Fn9529(m, t, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = l
	z = l
	A = s
	B = 0
	goto l
j:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	n = v
	o = w
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
n:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[21]))))
	g = c&31 + Y<<2
	goto b
o:
	if uint32(c) < 56320 {
		goto v
	}
	D = 0
w:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+D)+uint32(_consts[21]))))
	g = c&31 + Z<<2
	goto b
v:
	D = 640
	goto w
p:
	if h&2 == 0 {
		q = c
		goto g
	}
	d = c + base.I32_extend16_s(h)>>7
	goto e
q:
	G = E + F<<2
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(G)+2)))
	p = ag<<16 | ah
	goto r
f:
	if e&1 == 0 {
		q = c
		goto g
	}
	if e&256 != 0 {
		ae = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[24]))))
		af = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
		d = ae<<16 | af
		goto e
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[24]))))
	d = ad
	goto e
s:
	H = 0 - p
	goto t
u:
	if uint32(d) <= 127 {
		goto x
	}
	if uint32(d) <= 2047 {
		goto y
	}
	if uint32(d) <= 65535 {
		goto z
	}
	ak = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ak)
	I = b + 17
	J = int32(uint32(d)>>18) | -16
	K = 3
A:
	al = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(J)
	r = K
B:
	am = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+15+r))) = uint8(am)
	f = r + 1
C:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(f+(b+15)))) = uint8(an)
	j = Fn9464(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	L = j + 16
	if f != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(f+L))) = uint8(ap)
	goto c
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	f = 1
	goto C
y:
	aj = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aj)
	r = 1
	goto B
z:
	I = b + 16
	J = int32(uint32(d)>>12) | -32
	K = 2
	goto A
D:
	base.MemoryCopy(m, L, b+15, f)
	goto E
}
func Fn2913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, I, b, J, o, K, p, L, g, q, r, s, t, N, O, u int32
	var v, w, x, P, y, Q, R, k, l, S, T, c, U, z, V, W int32
	var X, h, A, B, i, C, D, Y, d, Z, aa, ab, E, F, G, ac int32
	var n, ad, e, ae, f, af, H, ag int32
	j = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	Fn2376(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	o = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != o {
		goto g
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 6 {
		goto h
	}
	if q == 4 {
		goto i
	}
	t = 1
	N = Fn9560(m, g, b+24, b+20, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto j
	}
	u = g
	v = t
	w = 9
	x = 28
k:
	Fn9530(m, w, v, 0, x, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	S = Fn2855(m, b+28, k, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) <= 55295 {
		goto m
	}
	if uint32(c) <= 65535 {
		goto n
	}
	if 1114111 < uint32(c) {
		h = 3796
		goto d
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[26]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+W<<1)+uint32(_consts[27]))))
	h = c&31 + X<<2
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[27]))))
	if A&768 == 0 {
		goto e
	}
	B = base.I32_extend16_s(A) >> 13
	if B != -4 {
		goto o
	}
	i = -156
p:
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	D = C & 2097151
	if D == c {
		goto q
	}
	if c < D {
		goto e
	}
	if i != 0 {
		i = i + 4
		goto p
	}
e:
	d = c
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = R
	l = Q
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	k = y
	l = -1
	goto c
g:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = j
	v = j
	w = o
	x = 0
	goto k
i:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	k = r
	l = s
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
o:
	d = c + B
	goto f
m:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[27]))))
	h = c&31 + U<<2
	goto d
n:
	if uint32(c) < 56320 {
		goto s
	}
	z = 0
t:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+z)+uint32(_consts[27]))))
	h = c&31 + V<<2
	goto d
s:
	z = 640
	goto t
q:
	Y = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>19)&8188)+uint32(_consts[29])))
	d = Y & 2097151
	goto f
r:
	if uint32(d) <= 127 {
		goto u
	}
	if uint32(d) <= 2047 {
		goto v
	}
	if uint32(d) <= 65535 {
		goto w
	}
	ab = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ab)
	E = b + 17
	F = int32(uint32(d)>>18) | -16
	G = 3
x:
	ac = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(F)
	n = G
y:
	ad = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+15+n))) = uint8(ad)
	e = n + 1
z:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(e+(b+15)))) = uint8(ae)
	f = Fn9464(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	H = f + 16
	if e != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(ag)
	goto b
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	e = 1
	goto z
v:
	aa = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aa)
	n = 1
	goto y
w:
	E = b + 16
	F = int32(uint32(d)>>12) | -32
	G = 2
	goto x
A:
	base.MemoryCopy(m, H, b+15, e)
	goto B
}
func Fn3504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, h, v, n, w, x, y, z, A, B, C, D, E, F, G int32
	var H, o, I, J, K, p, L, d, i, g, j, N, q, r, s, k int32
	var l, O, P, Q, t, R, S, T, U, c int32
	var e, f int64
	u = m.G0
	b = u - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if v&1 != 0 {
		goto f
	}
	switch h - 2 {
	case 0:
		goto g
	case 1:
		goto d
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	switch h - 97 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 97
	t = Fn3475(m, l0, b, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(U)+128)) = t
	c = 0
a:
	m.G0 = b + 48
	return c
f:
	switch h - 97 {
	case 0, 4:
		goto m
	case 1, 2, 3:
		goto e
	default:
	}
	if 2 <= uint32(h-31) {
		goto e
	}
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 97
	n = Fn3475(m, l0, b, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if n == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+128)) = n
	c = 0
	goto a
e:
	Fn3472(m, l0, l1, 9)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = 1
		goto a
	}
b:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = 3
	c = 1
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(i) <= uint32(d) {
		goto o
	}
	g = d
	j = d
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = N - 9
	if 23 < uint32(q) {
		goto q
	}
	if int32(1)<<(uint(q)%32)&8388627 == 0 {
		goto r
	}
	r = 1
	s = g + r
	if s != i {
		g = s
		j = j + r
		goto p
	}
	k = i
	l = i
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + (k - d)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if P != Q {
		goto d
	}
	c = 1
	goto a
j:
	o = Fn3475(m, l0, l1, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(p)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+128)) = o
	c = p
	goto a
k:
	G = Fn3510(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = G
	goto a
i:
	Fn3472(m, l0, l1, 8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = 1
	goto a
h:
	B = Fn3481(m, l0, l1, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
		D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(E)+144)) = 3
		c = 1
		goto a
	}
	c = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+144)) = 3
	c = 1
	goto a
o:
	k = d
	l = d
	goto c
q:
	k = j
	l = g
	goto c
r:
	k = j
	l = g
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+144)) = 3
	c = 1
	goto a
}
func Fn3575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var c, d, f, C, D, E, o, p, q, i, r, s, F, t, G, H int32
	var u, v, j, I, e, g, J, k, K, L, w, N, O, l, x, y int32
	var z, P, A, h, n, Q, R, B, b int32
	if uint32(l3) <= uint32(l2) {
		b = l2
		goto a
	}
	c = l2
	d = -1
i:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 92 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 1 {
		goto k
	}
l:
	if l8 != 0 {
		goto m
	}
n:
	switch f - 37 {
	case 0:
		goto o
	default:
		b = l2
	case 9:
		o = c
		goto e
	}
a:
	return b
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J != 7 {
		goto f
	}
	k = 1
	K = *(*int32)(unsafe.Add(a, uint32(l7)))
	if K != k {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = l4 + 1
	if uint32(L+(w^-1)) < 2 {
		l = k
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 25 < uint32((N&223-65)&255) {
		l = k
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	l = base.B2i32(O != 58)
g:
	if l == 0 {
		b = e
		goto a
	}
	if g == 2 {
		y = 1
		goto h
	}
	b = e
	goto a
k:
	if uint32(d-2) < 4294967294 {
		b = l2
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto p
	}
	v = r
q:
	j = Fn2951(m, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if j == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 94489280512
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	e = c
	g = d + 1
	goto b
s:
	if uint32(d-2) < 4294967294 {
		b = l2
		goto a
	}
	e = c
	g = d + 1
	goto b
t:
	if 1 < uint32(q) {
		b = l2
		goto a
	}
	e = i
	g = d + 2
	goto b
j:
	if f != 47 {
		goto l
	}
	if uint32(d-2) < 4294967294 {
		b = l2
		goto a
	}
	e = c
	g = d + 1
	goto b
m:
	if base.B2i32(f == 63)|base.B2i32(f == 35) != 0 {
		goto s
	}
	goto n
e:
	p = 1
	q = d + p
	i = o + p
	if uint32(i) < uint32(l3) {
		c = i
		d = q
		goto i
	}
	goto t
o:
	if uint32(l3) < uint32(c+3) {
		b = l2
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if D != 50 {
		b = l2
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if E|32 != 101 {
		b = l2
		goto a
	}
	o = c + 2
	goto e
p:
	s = Fn3536(m, 1, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	t = 0
	G = Fn2990(m, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G != 0 {
		b = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		b = t
		goto a
	}
	v = u
	goto q
c:
	return 0
r:
	return 0
h:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = y - z
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = P - z
	if uint32(A) <= uint32(l4) {
		goto d
	}
	h = A
u:
	n = h - 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Q != 47 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	B = h
w:
	*(*int32)(unsafe.Add(a, uint32(l6))) = B
	b = e
	goto a
f:
	if g != 2 {
		b = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l7)))
	if x == 0 {
		b = e
		goto a
	}
	y = x
	goto h
d:
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	B = R
	goto w
v:
	if uint32(l4) < uint32(n) {
		h = n
		goto u
	}
	goto d
	goto d
}
func Fn3591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, s, t, g, u, v, b, c, Q, w int64
	var d, h, x, i, R, S, y, j, e, k, l, n, T, z, A, B int32
	var U, C, V, D, E, o, W, F, G, X, H, Y, I, J, p, Z int32
	var K, L, aa, N, ab, O, P, q, ac, ad, f int32
	r = 0
	d = l3 + l5<<3
	if uint32(l2) <= uint32(l1) {
		goto e
	}
	h = 1
	x = 20852720
	s = 10
	i = l1 + h
	if uint32(l2) <= uint32(i) {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 48 {
		e = l1
		k = x
		g = s
		l = h
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if S|32 != 120 {
		goto l
	}
	y = 20852976
	t = 16
	j = l1 + 2
m:
	if uint32(j) < uint32(l2) {
		e = j
		k = y
		g = t
		l = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != 0 {
		J = F
		goto f
	}
	G = Fn3536(m, 1, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	H = Fn2990(m, G)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H != 0 {
		f = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		J = I
		goto f
	}
	return 2
b:
	return f
g:
	if uint64(w) < 256 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 0 {
		P = K
		goto h
	}
	L = Fn3536(m, 1, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	N = Fn2990(m, L)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if N != 0 {
		f = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 0 {
		P = O
		goto h
	}
	return 2
e:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A != 0 {
		E = A
		goto i
	}
	B = Fn3536(m, 1, 16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	C = Fn2990(m, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 0 {
		f = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D != 0 {
		E = D
		goto i
	}
	return 2
c:
	if uint32(l2) <= uint32(e) {
		c = r
		goto j
	}
	n = e
	u = r
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = int64(*(*uint8)(unsafe.Add(a, uint32(k+T))))
	if v == 255 {
		goto e
	}
	b = u*g + v
	if 4294967295 < uint64(b) {
		c = b
		goto j
	}
	z = n + 1
	if uint32(z) < uint32(l2) {
		n = z
		u = b
		goto o
	}
	c = b
j:
	*(*int64)(unsafe.Add(a, uint32(d))) = c
	if l == 0 {
		goto n
	}
	w = c
	goto g
k:
	e = l1
	k = x
	g = s
	l = h
	goto c
l:
	y = 21951056
	t = 8
	j = i
	goto m
i:
	o = Fn2951(m, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 25769803776
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	return 12
a:
	return 0
p:
	return 2
f:
	p = Fn2951(m, J)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if p != 0 {
		*(*int64)(unsafe.Add(a, uint32(p)+4)) = 30064771072
		*(*int32)(unsafe.Add(a, uint32(p))) = l1
		Q = *(*int64)(unsafe.Add(a, uint32(d)))
		w = Q
		goto g
	}
	return 2
d:
	f = 0
	goto b
h:
	q = Fn2951(m, P)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if q == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ad == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l5
	goto d
q:
	return 2
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var k, s, h, l, e, g, n, o, c, t, u, p, f, q, v, w int32
	var x, y, b, a, i, r, j int32
	k = *(*int32)(unsafe.Add(d, uint32(l0)))
	s = *(*int32)(unsafe.Add(d, uint32(l1)))
	h = k + s
	if s == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	l = l2
	e = k
g:
	g = e + 1
	n = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	o = base.I32_extend8_s(n)
	if 0 <= o {
		b = n
		a = g
		goto a
	}
	if 93 < uint32((o+95)&255) {
		goto c
	}
	if uint32(h) <= uint32(g) {
		goto c
	}
	c = e + 2
	t = int32(*(*uint8)(unsafe.Add(d, uint32(e)+1)))
	if 93 < uint32((t+95)&255) {
		goto h
	}
	u = n*94 + t
	p = u - 15295
	f = u - 15134
	if uint32(f) <= 298 {
		goto i
	}
	if uint32(f-1289) <= 93 {
		q = f<<1 + 22137630
		goto d
	}
	if 7968 < uint32(f) {
		goto j
	}
e:
	q = p<<1 + 22056768
d:
	v = int32(*(*uint16)(unsafe.Add(d, uint32(q))))
	if v != 0 {
		b = v
		a = c
		goto a
	}
k:
	b = -1
	a = c
a:
	*(*int32)(unsafe.Add(d, uint32(l))) = b
	i = l + 4
	if uint32(h) <= uint32(a) {
		r = i
		j = a
		goto f
	}
	if uint32(i) < uint32(l2+l3<<2) {
		l = i
		e = a
		goto g
	}
	r = i
	j = a
f:
	*(*int32)(unsafe.Add(d, uint32(l0))) = j
	*(*int32)(unsafe.Add(d, uint32(l1))) = h - j
	return (r - l2) >> 2
b:
	r = l2
	j = k
	goto f
c:
	w = -1
	if o != -114 {
		b = w
		a = g
		goto a
	}
	if uint32(h) <= uint32(g) {
		b = w
		a = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(d, uint32(e)+1)))
	if 63 <= uint32((x+95)&255) {
		goto l
	}
	y = x + 65216
m:
	b = y
	a = e + 2
	goto a
h:
	b = -1
	a = c
	goto a
j:
	if 375 < uint32(f-8433) {
		goto k
	}
	q = f<<1 + 22123870
	goto d
i:
	switch p - 31 {
	case 0:
		b = 65340
		a = c
		goto a
	case 1:
		goto n
	case 2:
		goto o
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto e
	case 29:
		goto p
	case 49:
		goto q
	case 50:
		goto r
	default:
	}
	if p != 137 {
		goto e
	}
	b = 65506
	a = c
	goto a
r:
	b = 65505
	a = c
	goto a
q:
	b = 65504
	a = c
	goto a
p:
	b = 65293
	a = c
	goto a
o:
	b = 8741
	a = c
	goto a
n:
	b = 65374
	a = c
	goto a
l:
	y = -1
	goto m
}
func Fn3881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, l, n, x, y, z, A, B, C, q, ac, ad, D, E, r, s int32
	var t, F, d, b, e, c, G, ae, H, I, J, K, L, N, u, af int32
	var ag, O, P, Q, f, R, S, ah, ai, aj, v, o, p, T, U, V int32
	var W, X, Y, w, ak, al, Z, aa, g, h, ab, i, j int32
	k = l1 << 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l-n) < uint32(k) {
		goto d
	}
	r = l
	s = n
e:
	if l1 == 0 {
		i = r
		j = s
		goto a
	}
	t = l0
	F = l1
	d = r
	b = s
	e = k + 2
f:
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c) <= 65535 {
		goto g
	}
	if uint32(c) <= 1114111 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, c, 2905, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	v = e - 4
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(v) <= uint32(o-p) {
		g = o
		h = p
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	U = 1
	V = o - T - 16
	W = int32(uint32(V) >> (uint(U) % 32))
	if uint32(v) < uint32(W) {
		goto i
	}
	X = v
j:
	Y = X + V
	w = Fn9507(m, T, U, Y, 17)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if w == 0 {
		i = o
		j = p
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
	Z = 16
	aa = w + Z
	g = aa + Y
	h = aa + (p - al) - Z
c:
	ab = F - 1
	if ab != 0 {
		t = t + 4
		F = ab
		d = g
		b = h
		e = e - 2
		goto f
	}
	i = g
	j = h
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = 1
	z = l - x - 16
	A = int32(uint32(z) >> (uint(y) % 32))
	if uint32(k) < uint32(A) {
		goto k
	}
	B = k
l:
	C = B + z
	q = Fn9507(m, x, y, C, 17)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if q == 0 {
		i = l
		j = n
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	D = 16
	E = q + D
	r = C + E
	s = E + (n - ad) - D
	goto e
k:
	B = A
	goto l
b:
	return
g:
	G = 8
	ae = c<<(uint(G)%32) | int32(uint32(c&65280)>>(uint(G)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ae)
	g = d
	h = b + 2
	goto c
h:
	if uint32(d-b) < uint32(e) {
		goto m
	}
	Q = d
	f = b
n:
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(c)
	R = int32(uint32(c)>>10) + 16320
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(R)
	S = 8
	ah = int32(uint32(c)>>(uint(S)%32))&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ah)
	ai = int32(uint32(R)>>(uint(S)%32)) | 216
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ai)
	g = Q
	h = f + 4
	goto c
m:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	I = 1
	J = d - H - 16
	K = int32(uint32(J) >> (uint(I) % 32))
	if uint32(e) < uint32(K) {
		goto o
	}
	L = e
p:
	N = L + J
	u = Fn9507(m, H, I, N, 17)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if u == 0 {
		i = d
		j = b
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	O = 16
	P = u + O
	Q = P + N
	f = b - ag + P - O
	goto n
o:
	L = K
	goto p
i:
	X = W
	goto j
}
func Fn4062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, s, b, t, u, v, g, w, x, y, e, f, z, A, B, C int32
	var D, E, F, c, h, G, H, I, i, J, j, K, k, L, N, l int32
	var O, n, P, Q, R, S, T, U, o, V, W, X, Y, Z, p, aa int32
	var ab, ac, ad, ae, q, af, ag, ah, ai, aj, r, ak, al, am, an, ao int32
	d = 0
	s = m.G0
	b = s - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 84
	if u == 8 {
		goto e
	}
	g = d
f:
	w = Fn9566(m, t, g, 9288694, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i < 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L != 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if N == 8 {
		goto k
	}
	l = 3
l:
	Fn9543(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
e:
	g = l0 + 16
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
	Fn11878(m, 0, 8895217, b+16)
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
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if J == 8 {
		goto m
	}
	j = 2
n:
	Fn9538(m, j, 8506079, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	j = 1
	goto n
c:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(n)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+204))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, n, i, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	l = 2
	goto l
o:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if T&1 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(o)+856))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(q)+856))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+68))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+856))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn4099(m, ac, ah, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, k, O, P, t, Q, R, u, S, f, T, g, b, U, V, h int32
	var W, v, X, l, n, w, x, y, i, z, j, A, Y, o, Z, aa int32
	var ab, p, ac, ad, B, ae, af, C, ag, D, E, ah, F, G, H, ai int32
	var aj, q, r, I, J, ak, al, K, am, an, ao, c, L, ap, d, e int32
	var aq, N, ar int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch s {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if uint32(s) < 3 {
		goto j
	}
h:
	u = 2
	Fn9529(m, u, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
d:
	if c == 0 {
		goto k
	}
	d = Fn28022(m, c)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	N = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(d+N))) = uint8(ar)
	Fn28045(m, c)
	a = m.M
	return
n:
	an = Fn27198(m, r, I, J)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = an
	goto d
o:
	K = 0
	Fn11878(m, K, 8479709, K)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
e:
	I = q + 16
	J = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if l2 == 0 {
		goto n
	}
	ak = Fn27196(m, r, I, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = ak
	goto d
f:
	G = *(*int32)(unsafe.Add(a, _consts[32]))
	H = 0
	Fn8929(m, H, 8192, 8911708, H)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G-16)))
	q = F
	r = aj
	goto e
j:
	g = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[33]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 8 {
		goto p
	}
	o = b
q:
	if o == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, aa+16, 0, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
i:
	k = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto s
	}
	t = Fn9547(m, k, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t != 0 {
		F = t
		goto f
	}
	Fn9530(m, 9, 1, 0, 4, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
s:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	F = P
	goto f
a:
	return
b:
	p = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto t
	}
	B = Fn9547(m, p, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if B != 0 {
		C = B
		goto g
	}
	Fn9530(m, 9, 2, 0, 4, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
p:
	if b == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if h == b {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto u
	}
	y = h
v:
	i = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(i == b)
	if i == b {
		j = z
		goto c
	}
	if i != 0 {
		y = i
		goto v
	}
	j = z
c:
	A = j
w:
	if A != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	o = Y
	goto q
u:
	v = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if v == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = X
	n = v - 1
y:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = base.B2i32(w == b)
	if w == b {
		j = x
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto y
	}
	j = x
	goto c
x:
	A = 0
	goto w
r:
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
g:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(ag-16)))
	if D != 0 {
		q = C
		r = D
		goto e
	}
	E = 0
	Fn11878(m, E, 8916859, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
t:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	C = ad
	goto g
k:
	L = 0
	Fn8929(m, L, 2, 8817244, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
l:
	base.MemoryCopy(m, N, c, d)
	goto m
}
func Fn4959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, c, J, j, y, o, z, A, k, e, K, L, p, N, O int64
	var P, Q, R, S, l, q, f, T, U, r, V, W, X, Y, Z, s int64
	var g, aa, ab, t, ac, ad, ae, af, ag, ah, n, B, C, D, ai, aj int64
	var ak, al, am, an, E, aP, F, aQ, aR, ao, ap, aS, aT, aq, ar, as int64
	var at, u, G, aU, h, au, av, v, aw, ax, ay, az, aA, aB, aC, aV int64
	var H, aW, b, aX, w, aD, aY, aE, aZ, I, a0, aF, aG, a1, a2, aH int32
	var aI, aJ, aK, a3, a4, x, a5, aL, aM, a6, aN, aO int32
	_ = a6
	d = 0
	H = 0
	aW = m.G0
	b = aW - 96
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	aD = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aY != aD {
		goto d
	}
	I = l0 + 48
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a0 == 4 {
		goto e
	}
	aG = 1
	a1 = Fn9553(m, I, b+92, aG)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto f
	}
	aH = I
	aI = aG
	aJ = 9
g:
	aK = 0
	Fn9530(m, aJ, aI, aK, aK, aH)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
c:
	if x < 0 {
		goto h
	}
	if x == 0 {
		goto i
	}
	i = 2549297995355413924
	c = 4865540595714422341
	J = d
	j = d
	y = d
	o = 1
	z = base.I64_extend_i32_u(x)
	A = 6364136223846793005
	k = 1442695040888963407
j:
	aL = b + 48
	e = 32
	K = int64(uint64(j) >> (uint(e) % 64))
	L = int64(uint64(c) >> (uint(e) % 64))
	p = 4294967295
	N = j & p
	O = c & p
	P = N * O
	Q = int64(uint64(P)>>(uint(e)%64)) + N*L
	R = O*K + Q&p
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = c*y + i*j + K*L + int64(uint64(Q)>>(uint(e)%64)) + int64(uint64(R)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(aL))) = P&p | R<<(uint(e)%64)
	aM = b + 16
	S = 1
	l = z & S
	a6 = base.B2i32(l == 0)
	if l == 0 {
		goto k
	}
	q = c
l:
	f = 32
	T = int64(uint64(o) >> (uint(f) % 64))
	U = int64(uint64(q) >> (uint(f) % 64))
	r = 4294967295
	V = o & r
	W = q & r
	X = V * W
	Y = int64(uint64(X)>>(uint(f)%64)) + V*U
	Z = W*T + Y&r
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = q*J + (0-l)&i*o + T*U + int64(uint64(Y)>>(uint(f)%64)) + int64(uint64(Z)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(aM))) = X&r | Z<<(uint(f)%64)
	aN = b + 32
	s = c + 1
	g = 32
	aa = int64(uint64(k) >> (uint(g) % 64))
	ab = int64(uint64(s) >> (uint(g) % 64))
	t = 4294967295
	ac = k & t
	ad = s & t
	ae = ac * ad
	af = int64(uint64(ae)>>(uint(g)%64)) + ac*ab
	ag = ad*aa + af&t
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = s*A + (i+base.I64_extend_i32_u(base.B2i32(s == 0)))*k + aa*ab + int64(uint64(af)>>(uint(g)%64)) + int64(uint64(ag)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(aN))) = ae&t | ag<<(uint(g)%64)
	aO = b - -64
	ah = c * i
	n = 32
	B = int64(uint64(c) >> (uint(n) % 64))
	C = 4294967295
	D = c & C
	ai = D * D
	aj = D * B
	ak = int64(uint64(ai)>>(uint(n)%64)) + aj
	al = aj + ak&C
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = ah + ah + B*B + int64(uint64(ak)>>(uint(n)%64)) + int64(uint64(al)>>(uint(n)%64))
	*(*int64)(unsafe.Add(a, uint32(aO))) = ai&C | al<<(uint(n)%64)
	am = *(*int64)(unsafe.Add(a, uint32(b)+48))
	an = am + k
	if l == 0 {
		goto m
	}
	E = an
n:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto o
	}
	F = base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(am))) + (aP + A)
p:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aq = int64(uint64(z) >> 1)
	if aq != 0 {
		i = aQ
		c = aR
		J = ao
		j = E
		y = F
		o = ap
		z = aq
		A = aS
		k = aT
		goto j
	}
	ar = ao
	as = E
	at = F
	u = ap
q:
	G = *(*int64)(unsafe.Add(a, uint32(w)))
	aU = *(*int64)(unsafe.Add(a, uint32(w)+8))
	h = 32
	au = int64(uint64(u) >> (uint(h) % 64))
	av = int64(uint64(G) >> (uint(h) % 64))
	v = 4294967295
	aw = u & v
	ax = G & v
	ay = aw * ax
	az = int64(uint64(ay)>>(uint(h)%64)) + aw*av
	aA = ax*au + az&v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G*ar + aU*u + au*av + int64(uint64(az)>>(uint(h)%64)) + int64(uint64(aA)>>(uint(h)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay&v | aA<<(uint(h)%64)
	aB = *(*int64)(unsafe.Add(a, uint32(b)))
	aC = aB + as
	*(*int64)(unsafe.Add(a, uint32(w))) = aC
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aC) < uint64(aB))) + (aV + at)
	goto b
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = a4
	goto c
d:
	aE = 1
	Fn9529(m, aE, aE)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		aH = H
		aI = H
		aJ = aD
		goto g
	}
a:
	return
e:
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	x = aF
	goto c
h:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
i:
	ar = d
	as = d
	at = d
	u = 1
	goto q
k:
	q = S
	goto l
m:
	E = j
	goto n
o:
	F = y
	goto p
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, aj, b, ak, al, am, D, n, E, an, F, g, e, G, h, ao int32
	var ap, i, H, o, aq, j, I, J, K, p, q, L, ar, N, as, O int32
	var r, P, s, at, au, av, aw, ax, Q, R, S, t, u, T, ay, U int32
	var az, V, v, W, w, aA, aB, X, aC, Y, Z, x, y, aa, aD, ab int32
	var aE, ac, z, ad, A, c, d, ae, k, B, af, ag, C, l, ah, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, ai int32
	f = 0
	aj = m.G0
	b = aj - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	al = Fn9565(m, ak, 8994925, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al != -1 {
		goto g
	}
	ai = -1
h:
	m.G0 = b + 48
	return ai
b:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == 0 {
		k = f
		B = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E == 0 {
		k = f
		B = f
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = 0
	g = f
	e = f
	G = E
	h = an
i:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ao&4 != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = ap
	H = h + 24
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o == 0 {
		c = g
		d = e
		goto a
	}
	if i != 0 {
		goto l
	}
	if o != 6 {
		c = g
		d = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aC != 10 {
		c = g
		d = e
		goto a
	}
	Y = X + 16
	Z = 9046952
	if Y == Z {
		goto m
	}
	x = Y
	y = Z
	aa = 10
n:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[10]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[10]))))
	if ab == ac {
		goto o
	}
	A = ab - ac
d:
	c = g
	d = base.B2i32(A == 0) | e
a:
	ae = G - 1
	if ae != 0 {
		F = i
		g = c
		e = d
		G = ae
		h = H
		goto i
	}
	k = c
	B = d
c:
	af = 1
	if k != 0 {
		goto p
	}
	ag = af
q:
	C = B & 1
	if C != 0 {
		goto r
	}
	l = k
s:
	if l != 0 {
		goto t
	}
	ah = af
u:
	Fn5445(m, b+24, ah+C, 9121372, 10)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5485(m, b+24, aG, aH, l1, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if l != 0 {
		goto v
	}
w:
	if C != 0 {
		goto x
	}
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM
	ai = 0
	goto h
j:
	i = F
	H = h + 16
	goto k
l:
	if o == 10 {
		goto z
	}
	j = h
A:
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I == 5 {
		goto B
	}
	Q = I
C:
	if Q != 10 {
		c = g
		d = e
		goto a
	}
	R = i + 16
	S = 8538834
	if R == S {
		goto D
	}
	t = R
	u = S
	T = 10
E:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[10]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[10]))))
	if U == V {
		goto F
	}
	w = U - V
e:
	if w != 0 {
		c = g
		d = e
		goto a
	}
	aA = Fn11668(m, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	c = g
	d = aA
	goto a
z:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	j = aq + 8
	goto A
B:
	J = i + 16
	K = 8456596
	if J == K {
		goto G
	}
	p = J
	q = K
	L = 5
H:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[10]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[10]))))
	if N == O {
		goto I
	}
	s = N - O
f:
	if s == 0 {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = ax
	goto C
G:
	s = 0
	goto f
K:
	s = 0
	goto f
I:
	r = 1
	P = L - r
	if P != 0 {
		p = p + r
		q = q + r
		L = P
		goto H
	}
	goto K
J:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if at == 4 {
		goto L
	}
	av = Fn11642(m, j, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	c = av
	d = e
	goto a
L:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	c = au
	d = e
	goto a
D:
	w = 0
	goto e
M:
	w = 0
	goto e
F:
	v = 1
	W = T - v
	if W != 0 {
		t = t + v
		u = u + v
		T = W
		goto E
	}
	goto M
m:
	A = 0
	goto d
N:
	A = 0
	goto d
o:
	z = 1
	ad = aa - z
	if ad != 0 {
		x = x + z
		y = y + z
		aa = ad
		goto n
	}
	goto N
p:
	ag = k
	goto q
r:
	l = ag
	goto s
t:
	ah = 2
	goto u
v:
	Fn5481(m, b+24, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto w
x:
	Fn5446(m, b+24, 9046952, 10)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038241
	goto y
}
func Fn5511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bQ, c, b, bR, Q, bS, f, B, bT, bU, R, S, bV, aR, bW, T int32
	var U, bX, aS, V, j, k, bY, aT, bZ, W, X, b0, aU, aV, b1, Y int32
	var Z, b2, aW, p, b3, aa, b4, b5, aX, C, aY, D, E, q, b6, aZ int32
	var b7, ab, ac, b8, a0, b9, ad, ae, ca, a1, K, a2, r, af, F, d int32
	var s, cb, a3, cc, ag, ah, cd, a4, ce, ai, aj, cf, a5, h, a6, cg int32
	var ch, ak, al, ci, a7, am, an, cj, a8, t, G, H, u, ck, a9, cl int32
	var ao, ap, cm, ba, cn, aq, ar, co, bb, L, bc, v, w, g, cp, N int32
	var I, as, bd, be, bf, cq, bg, bh, bi, bj, bk, at, bl, bm, bn, bo int32
	var cr, bp, au, bq, cs, ct, cu, br, cv, av, bs, cw, cx, aw, O, cy int32
	var ax, ay, x, bt, az, bu, aA, bv, aB, bw, bx, by, aC, cz, bz, aD int32
	var bA, bB, P, cA, l, cB, cC, cD, cE, cF, e, y, cG, bC, cH, aE int32
	var aF, cI, bD, cJ, aG, aH, cK, bE, i, bF, cL, cM, aI, aJ, cN, bG int32
	var aK, aL, cO, bH, z, n, o, cP, bI, cQ, aM, aN, cR, bJ, bK, cS int32
	var aO, aP, cT, bL, A, cU, aQ, cV, cW, bM, J, bN, cX, bO, cY, bP int32
	var cZ, c0 int32
	var c1 float64
	_, _, _, _ = b3, cC, cE, cU
	bQ = m.G0
	c = bQ - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = Fn11264(m, int32(uint32(bR)>>1))
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	f = b + 32
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bT&4 != 0 {
		goto A
	}
	if B != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
q:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = bY & 4
	if aT == 0 {
		goto C
	}
	aV = 3
	if uint32(j) <= uint32(k) {
		C = aV
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = k
	Z = b1 + k<<4 + 8
D:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if b2 != 0 {
		p = Y
		goto m
	}
	aW = Y + 1
	if j != aW {
		Y = aW
		Z = Z + 16
		goto D
	}
	C = aV
j:
	aY = C
E:
	if aY != 3 {
		goto r
	}
F:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if cX == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = cY - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = c + 32
	return
b:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	goto q
t:
	V = B
	goto n
B:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = 0
	U = bW + 8
G:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bX != 0 {
		V = T
		goto n
	}
	aS = T + 1
	if B != aS {
		T = aS
		U = U + 24
		goto G
	}
	goto t
H:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = 0
	S = bU + 8
I:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bV != 0 {
		V = R
		goto n
	}
	aR = R + 1
	if B != aR {
		R = aR
		S = S + 16
		goto I
	}
	goto t
A:
	if B != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto q
m:
	b3 = base.B2i32(uint32(j) <= uint32(p))
	if uint32(j) <= uint32(p) {
		goto J
	}
	aa = 2
K:
	if aT != 0 {
		C = aa
		goto j
	}
	if uint32(j) <= uint32(p) {
		C = aa
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+p*24)+20))
	if b5 != 0 {
		goto L
	}
	aX = 2
M:
	C = aX
	goto j
C:
	if uint32(j) <= uint32(k) {
		p = k
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = k
	X = bZ + k*24 + 8
N:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if b0 != 0 {
		p = W
		goto m
	}
	aU = W + 1
	if j != aU {
		W = aU
		X = X + 24
		goto N
	}
	aY = 3
	goto E
J:
	aa = 3
	goto K
L:
	aX = 1
	goto M
r:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = b6 & 4
	if aZ != 0 {
		goto O
	}
	if uint32(E) <= uint32(q) {
		r = D
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = q
	ae = b9 + q*24 + 8
P:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ca != 0 {
		K = ad
		goto u
	}
	a1 = ad + 1
	if E != a1 {
		ad = a1
		ae = ae + 24
		goto P
	}
	r = D
c:
	af = r
Q:
	if af == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(af)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a3 = cb & 4
	if a3 != 0 {
		goto R
	}
	if uint32(d) <= uint32(s) {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = s
	aj = ce + s*24 + 8
S:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cf != 0 {
		h = ai
		goto v
	}
	a5 = ai + 1
	if d != a5 {
		ai = a5
		aj = aj + 24
		goto S
	}
d:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = ck & 4
	if a9 != 0 {
		goto T
	}
	if uint32(H) <= uint32(u) {
		v = G
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = u
	ar = cn + u*24 + 8
U:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if co != 0 {
		L = aq
		goto w
	}
	bb = aq + 1
	if H != bb {
		aq = bb
		ar = ar + 24
		goto U
	}
	v = G
e:
	w = v
V:
	if w == 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	switch l1 - 1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
Y:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if ct != 10 {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bs
	cw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	if bs&65280 == 0 {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cx + 1
f:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(F)+16)))
	if 57 < aw {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aw <= 47 {
		goto aa
	}
ab:
	ax = F + 16
	ay = c + 28
	x = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	az = base.B2i32(bt == 45)
	bu = ax + az
	aA = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	if base.B2i32(aA == 48)&base.B2i32(2 <= uint32(O)) != 0 {
		l = x
		goto a
	}
	bv = O - az
	if 10 < bv {
		l = x
		goto a
	}
	if base.B2i32(bv == 10)&base.B2i32(51 <= aA) != 0 {
		l = x
		goto a
	}
	aB = aA - 48
	*(*int32)(unsafe.Add(a, uint32(ay))) = aB
	if bt == 45 {
		goto ac
	}
	bw = 1
ad:
	if O != bw {
		goto ae
	}
	P = aB
af:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cA == 45 {
		goto ag
	}
	if P < 0 {
		l = x
		goto a
	}
ah:
	l = 1
a:
	if l == 0 {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = Fn11310(m, Q, cB, c+8)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = cG & 4
	if bC != 0 {
		goto ai
	}
	if uint32(e) <= uint32(y) {
		goto g
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aG = y
	aH = cJ + y*24 + 8
aj:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cK != 0 {
		i = aG
		goto x
	}
	bE = aG + 1
	if e != bE {
		aG = bE
		aH = aH + 24
		goto aj
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = cP & 4
	if bI == 0 {
		goto ak
	}
	bK = 3
	if uint32(n) <= uint32(o) {
		J = bK
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = o
	aP = cS + o<<4 + 8
al:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cT != 0 {
		A = aO
		goto p
	}
	bL = aO + 1
	if n != bL {
		aO = bL
		aP = aP + 16
		goto al
	}
	J = bK
l:
	bN = J
am:
	if bN != 3 {
		goto r
	}
	goto F
u:
	if uint32(E) <= uint32(K) {
		r = D
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aZ != 0 {
		goto an
	}
	r = a2 + K*24
	goto c
O:
	if uint32(E) <= uint32(q) {
		r = D
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = q
	ac = b7 + q<<4 + 8
ao:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if b8 != 0 {
		K = ab
		goto u
	}
	a0 = ab + 1
	if E != a0 {
		ab = a0
		ac = ac + 16
		goto ao
	}
	r = D
	goto c
an:
	af = a2 + K<<4
	goto Q
v:
	if uint32(d) <= uint32(h) {
		goto d
	}
	a6 = d - 1
	if a3 != 0 {
		goto ap
	}
	if h == a6 {
		t = d
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = ch + h*24 + 32
	an = h + 1
aq:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cj == 0 {
		goto ar
	}
	t = an
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	goto d
R:
	if uint32(d) <= uint32(s) {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = s
	ah = cc + s<<4 + 8
as:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cd != 0 {
		h = ag
		goto v
	}
	a4 = ag + 1
	if d != a4 {
		ag = a4
		ah = ah + 16
		goto as
	}
	goto d
at:
	ak = cg + h<<4 + 24
	al = h + 1
au:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if ci == 0 {
		goto av
	}
	t = al
	goto h
ap:
	if h == a6 {
		t = d
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto at
av:
	a7 = al + 1
	if a7 != d {
		ak = ak + 16
		al = a7
		goto au
	}
	t = d
	goto h
ar:
	a8 = an + 1
	if a8 != d {
		am = am + 24
		an = a8
		goto aq
	}
	t = d
	goto h
w:
	if uint32(H) <= uint32(L) {
		v = G
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a9 != 0 {
		goto aw
	}
	v = bc + L*24
	goto e
T:
	if uint32(H) <= uint32(u) {
		v = G
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = u
	ap = cl + u<<4 + 8
ax:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cm != 0 {
		L = ao
		goto w
	}
	ba = ao + 1
	if H != ba {
		ao = ba
		ap = ap + 16
		goto ax
	}
	v = G
	goto e
aw:
	w = bc + L<<4
	goto V
X:
	c1 = Fn27993(m, g+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = c1
	goto f
W:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cp == 0 {
		goto Y
	}
	N = g + 17
y:
	I = N + 1
	as = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	bd = as & 255
	if bd == 32 {
		N = I
		goto y
	}
	if 4294967290 < uint32(as-14) {
		N = I
		goto y
	}
	be = 1
	switch bd - 43 {
	case 0:
		bf = be
		goto z
	default:
	case 2:
		goto ay
	}
	bg = I - 1
	bh = as
	bi = be
az:
	bj = 0
	bk = bh - 48
	if uint32(bk) <= 9 {
		goto aA
	}
	au = bj
aB:
	if bi != 0 {
		goto aC
	}
	bq = au
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	goto f
z:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	bg = I
	bh = cq
	bi = bf
	goto az
ay:
	bf = 0
	goto z
aA:
	at = bg + 1
	bl = bk
	bm = bj
aE:
	bn = 10
	bo = bm*bn - bl
	cr = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	bp = cr - 48
	if uint32(bp) < uint32(bn) {
		at = at + 1
		bl = bp
		bm = bo
		goto aE
	}
	au = bo
	goto aB
aC:
	bq = 0 - au
	goto aD
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	cu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	br = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu
	if br&65280 == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cv + 1
	goto f
k:
	cE = Fn11293(m, Q, F, c+8)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	goto o
aa:
	if aw != 45 {
		goto k
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if uint32((cy-58)&255) < 246 {
		goto k
	}
	goto ab
ac:
	bw = 2
	goto ad
ae:
	bx = az ^ -1 + O
	by = aB
	aC = bu + 1
aF:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bz = (cz - 48) & 255
	if 9 < uint32(bz) {
		l = x
		goto a
	}
	aD = by*10 + bz
	*(*int32)(unsafe.Add(a, uint32(ay))) = aD
	bA = 1
	bB = bx - bA
	if bB != 0 {
		bx = bB
		by = aD
		aC = aC + bA
		goto aF
	}
	P = aD
	goto af
ag:
	if P-1 < 0 {
		l = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0 - P
	goto ah
x:
	if uint32(e) <= uint32(i) {
		goto g
	}
	bF = e - 1
	if bC != 0 {
		goto aG
	}
	if i == bF {
		z = e
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = cM + i*24 + 32
	aL = i + 1
aH:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cO == 0 {
		goto aI
	}
	z = aL
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	goto g
ai:
	if uint32(e) <= uint32(y) {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = y
	aF = cH + y<<4 + 8
aJ:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cI != 0 {
		i = aE
		goto x
	}
	bD = aE + 1
	if e != bD {
		aE = bD
		aF = aF + 16
		goto aJ
	}
	goto g
aK:
	aI = cL + i<<4 + 24
	aJ = i + 1
aL:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cN == 0 {
		goto aM
	}
	z = aJ
	goto i
aG:
	if i == bF {
		z = e
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto aK
aM:
	bG = aJ + 1
	if bG != e {
		aI = aI + 16
		aJ = bG
		goto aL
	}
	z = e
	goto i
aI:
	bH = aL + 1
	if bH != e {
		aK = aK + 24
		aL = bH
		goto aH
	}
	z = e
	goto i
p:
	cU = base.B2i32(uint32(n) <= uint32(A))
	if uint32(n) <= uint32(A) {
		goto aN
	}
	aQ = 2
aO:
	if bI != 0 {
		J = aQ
		goto l
	}
	if uint32(n) <= uint32(A) {
		J = aQ
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(cV+A*24)+20))
	if cW != 0 {
		goto aP
	}
	bM = 2
aQ:
	J = bM
	goto l
ak:
	if uint32(n) <= uint32(o) {
		A = o
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = o
	aN = cQ + o*24 + 8
aR:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cR != 0 {
		A = aM
		goto p
	}
	bJ = aM + 1
	if n != bJ {
		aM = bJ
		aN = aN + 24
		goto aR
	}
	bN = 3
	goto am
aN:
	aQ = 3
	goto aO
aP:
	bM = 1
	goto aQ
}
func Fn5955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aL, aM, aN, aO, T, U, A, b, B, h, V, C, W, X, o, p int32
	var Y, Z, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aa, ab, D, c int32
	var E, i, ac, F, ad, ae, q, r, af, ag, aZ, a0, a1, a2, ah, ai int32
	var G, d, H, j, aj, I, ak, al, s, t, am, an, a3, a4, a5, a6 int32
	var ao, ap, J, e, K, k, aq, L, ar, as, u, v, at, au, a7, a8 int32
	var a9, av, ba, aw, ax, N, f, O, l, ay, P, az, aA, w, x, aB int32
	var aC, bb, bc, bd, be, bf, aD, aE, aF, Q, g, R, n, aG, S, aH int32
	var aI, y, z, aJ, aK, bg, bh, bi int32
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[34])))
	if aL != 43 {
		goto i
	}
	T = 8758555
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[35]))))
	if U == 0 {
		goto j
	}
	A = l2 + 81999
	b = T
	B = 5
	h = U
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != V {
		o = b
		p = h
		goto b
	}
	if V == 0 {
		o = b
		p = h
		goto b
	}
	if B == 0 {
		o = b
		p = h
		goto b
	}
	C = 1
	W = b + C
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if X != 0 {
		A = A + C
		b = W
		B = B - C
		h = X
		goto k
	}
	o = W
	p = 0
b:
	Y = o
	Z = p
l:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z-aP == 0 {
		goto m
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[35]))))
	if aT != 115 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[36]))))
	if aU != 101 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[37]))))
	if aV != 116 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+120)))
	if aX != 1 {
		goto n
	}
	Fn9591(m, l2+81952, 2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	return
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+120)))
	if aN != 1 {
		goto o
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	return
j:
	Y = T
	Z = 0
	goto l
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+120)))
	if aR != 1 {
		goto p
	}
	Fn9591(m, l2+81952, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return
c:
	aa = 8443368
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[35]))))
	if ab == 0 {
		goto q
	}
	D = l2 + 81999
	c = aa
	E = 3
	i = ab
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i != ac {
		q = c
		r = i
		goto d
	}
	if ac == 0 {
		q = c
		r = i
		goto d
	}
	if E == 0 {
		q = c
		r = i
		goto d
	}
	F = 1
	ad = c + F
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ae != 0 {
		D = D + F
		c = ad
		E = E - F
		i = ae
		goto r
	}
	q = ad
	r = 0
d:
	af = q
	ag = r
s:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag-aZ == 0 {
		goto t
	}
	ah = 8741141
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[35]))))
	if ai == 0 {
		goto u
	}
	G = l2 + 81999
	d = ah
	H = 3
	j = ai
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if j != aj {
		s = d
		t = j
		goto e
	}
	if aj == 0 {
		s = d
		t = j
		goto e
	}
	if H == 0 {
		s = d
		t = j
		goto e
	}
	I = 1
	ak = d + I
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if al != 0 {
		G = G + I
		d = ak
		H = H - I
		j = al
		goto v
	}
	s = ak
	t = 0
e:
	am = s
	an = t
w:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if an-a3 == 0 {
		goto x
	}
	ao = 8479839
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[35]))))
	if ap == 0 {
		goto y
	}
	J = l2 + 81999
	e = ao
	K = 3
	k = ap
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != aq {
		u = e
		v = k
		goto f
	}
	if aq == 0 {
		u = e
		v = k
		goto f
	}
	if K == 0 {
		u = e
		v = k
		goto f
	}
	L = 1
	ar = e + L
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if as != 0 {
		J = J + L
		e = ar
		K = K - L
		k = as
		goto z
	}
	u = ar
	v = 0
f:
	at = u
	au = v
A:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au-a7 == 0 {
		goto B
	}
	aw = 8702188
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[35]))))
	if ax == 0 {
		goto C
	}
	N = l2 + 81999
	f = aw
	O = 5
	l = ax
D:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != ay {
		w = f
		x = l
		goto g
	}
	if ay == 0 {
		w = f
		x = l
		goto g
	}
	if O == 0 {
		w = f
		x = l
		goto g
	}
	P = 1
	az = f + P
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aA != 0 {
		N = N + P
		f = az
		O = O - P
		l = aA
		goto D
	}
	w = az
	x = 0
g:
	aB = w
	aC = x
E:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC-bb == 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+120)))
	aE = 8479955
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[35]))))
	if aF == 0 {
		goto G
	}
	Q = l2 + 81999
	g = aE
	R = 8
	n = aF
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n != aG {
		y = g
		z = n
		goto h
	}
	if aG == 0 {
		y = g
		z = n
		goto h
	}
	if R == 0 {
		y = g
		z = n
		goto h
	}
	S = 1
	aH = g + S
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aI != 0 {
		Q = Q + S
		g = aH
		R = R - S
		n = aI
		goto H
	}
	y = aH
	z = 0
h:
	aJ = y
	aK = z
I:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aK-bg == 0 {
		goto J
	}
	if aD != 1 {
		goto K
	}
	Fn9591(m, l2+81952, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	return
q:
	af = aa
	ag = 0
	goto s
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+120)))
	if a1 != 1 {
		goto L
	}
	Fn9591(m, l2+81952, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return
u:
	am = ah
	an = 0
	goto w
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+120)))
	if a5 != 1 {
		goto M
	}
	Fn9591(m, l2+81952, 5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	return
y:
	at = ao
	au = 0
	goto A
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+120)))
	if a9 != 1 {
		goto N
	}
	Fn9591(m, l2+81952, 4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return
N:
	av = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	return
C:
	aB = aw
	aC = 0
	goto E
F:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+120)))
	if bd != 1 {
		goto O
	}
	Fn9591(m, l2+81952, 6)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 6
	return
G:
	aJ = aE
	aK = 0
	goto I
J:
	if aD != 1 {
		goto P
	}
	Fn9591(m, l2+81952, 7)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	return
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	return
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
}
func Fn5988(m *base.Module, l0 float64, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, J, f, o, b, K, p, L, q, N, O, d, r, s, t, P int32
	var u, v, w, Q, x, g, R, S, T, U, V, y, z, A, W, B int32
	var X, C, D, h, e, E, Y, Z, c, F, aa, ab, ac, j, G, H int32
	var I, ad, ae, i, k, l, af int32
	n = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	if base.F64_gt(l0, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_gt(l1, float64(2.147483647e+09)) != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if o == 0 {
		goto h
	}
	b = Fn9467(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	Fn11260(m, b, o, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if q != 0 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z != 0 {
		goto k
	}
	I = n
l:
	Fn11320(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9487(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = I
m:
	if l4 == 0 {
		l = i
		goto c
	}
	if i != 0 {
		l = i
		goto c
	}
	k = 8907174
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
e:
	l = 0
c:
	m.G0 = f + 16
	return l
n:
	Fn11874(m, 1, 8740945, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l4 == 0 {
		goto e
	}
	k = 8437703
	goto d
g:
	if l4 == 0 {
		goto e
	}
	k = 8437719
	goto d
h:
	i = n
	goto m
a:
	return 0
i:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = O
	r = q
o:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	switch s {
	case 0:
		goto b
	default:
		u = s
		v = d
	case 10:
		goto p
	}
q:
	if u&255 != 6 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	g = x + 16
	R = Fn28022(m, g)
	a = m.M
	S = Fn28010(m, g, 58, R+1)
	a = m.M
	if S == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn11306(m, b, g, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	y = r - 1
	if y != 0 {
		d = d + (N<<1&8 ^ 24)
		r = y
		goto o
	}
	goto j
p:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = P
	v = t + 8
	goto q
r:
	w = 0
	Fn8929(m, w, 2, 8413757, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	Fn8929(m, 0, 2, 8759190, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	A = Fn9498(m, z, 4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = 0
	D = C
	h = C
	e = X
	E = B
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Y&4 != 0 {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = Z
	F = e + 24
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aa != 0 {
		goto x
	}
	j = h
y:
	G = E - 1
	if G != 0 {
		D = c
		h = j
		e = F
		E = G
		goto u
	}
	H = j
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	I = A
	goto l
t:
	H = 0
	goto z
v:
	c = D
	F = e + 16
	goto w
x:
	if c == 0 {
		goto n
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&64 == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(A+h<<2))) = c
	j = h + 1
	goto y
A:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
	goto B
}
func Fn6434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, aw, b, ax, ay, az, aA, aB, aC, aD, t, aE, aF, aG, aH, aI int32
	var aJ, aK, G, aL, aM, k, aN, u, aO, aP, H, aQ, g, I, aR, aS int32
	var v, w, aT, J, x, K, l, n, aU, L, aV, aW, N, y, O, z int32
	var A, P, aX, aY, B, e, aZ, a0, f, a1, Q, C, a2, R, o, D int32
	var a3, S, a4, a5, T, p, U, a6, h, i, V, a7, E, W, X, a8 int32
	var Y, a9, Z, aa, ab, q, ac, r, ad, ae, af, ag, ah, ai, c, d int32
	var aj, ak, al, am, an, ao, ap, aq, j, ba, bb, bc, ar, bd, be, as int32
	var s, bf, at, au, bg, av int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int64
	_, _, _, _, _, _ = aC, aE, aG, aI, aK, aR
	F = 0
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ay = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(F)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	aA = Fn9565(m, az, 8994813, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != -1 {
		goto i
	}
j:
	m.G0 = b + 48
	return
a:
	return
i:
	aC = 25697564
	aD = *(*int32)(unsafe.Add(a, _consts[40]))
	t = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = t
	aE = 25697552
	aF = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = t
	aG = 25697568
	aH = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = t
	aI = 25697572
	aJ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	aK = 25697560
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = Fn12384(m, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = aD
	*(*int32)(unsafe.Add(a, _consts[41])) = aF
	*(*int32)(unsafe.Add(a, _consts[42])) = aH
	*(*int32)(unsafe.Add(a, _consts[43])) = aJ
	*(*int32)(unsafe.Add(a, _consts[44])) = G
	if G == 0 {
		goto k
	}
l:
	if k != 0 {
		goto m
	}
	av = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	goto j
k:
	*(*int32)(unsafe.Add(a, _consts[45])) = 1
	goto l
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto o
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aP == 2 {
		goto p
	}
q:
	B = 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = Fn9490(m, (aZ-int32(uint32(a0^-1)>>30)&1)<<4+120)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Q = 72
	base.MemoryFill(m, f, int32(0), Q)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = B
	C = f + Q
	Fn11602(m, C, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = R
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == R {
		goto b
	}
	D = f + 104
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if a3&2 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if S == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[46]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+S)))
	T = a5
r:
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = p + o<<4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a6 != 1 {
		goto s
	}
	ab = o & 3
	if ab != 0 {
		goto t
	}
	ah = D
	ai = p
u:
	if uint32((o-1)&268435455) < 3 {
		goto b
	}
	c = ah
	d = ai
v:
	bj = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bk
	aj = 24
	bl = *(*int64)(unsafe.Add(a, uint32(d+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bl
	ak = 16
	bm = *(*int64)(unsafe.Add(a, uint32(d+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = bm
	al = 40
	bn = *(*int64)(unsafe.Add(a, uint32(d+al)))
	*(*int64)(unsafe.Add(a, uint32(c+al))) = bn
	am = 32
	bo = *(*int64)(unsafe.Add(a, uint32(d+am)))
	*(*int64)(unsafe.Add(a, uint32(c+am))) = bo
	an = 48
	bp = *(*int64)(unsafe.Add(a, uint32(d+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bp
	ao = 56
	bq = *(*int64)(unsafe.Add(a, uint32(d+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bq
	ap = -64
	aq = d - ap
	if aq != U {
		c = c - ap
		d = aq
		goto v
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ba != 0 {
		goto w
	}
	ar = 0
x:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ar
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bd
	Fn399(m, f, k)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		goto f
	}
	s = as
y:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bf == 1 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if at != 0 {
		s = at
		goto y
	}
f:
	au = 0
A:
	Fn397(m, f, au, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	av = 776
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	B = 0
	goto d
p:
	H = u + 44
	aQ = *(*int32)(unsafe.Add(a, _consts[47]))
	g = *(*int32)(unsafe.Add(a, uint32(aQ)+304))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I == 0 {
		goto B
	}
	v = I
C:
	w = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w+(aT|v)<<2)))
	if J == -1 {
		goto D
	}
	x = J + w
	K = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if K == g {
		z = x
		goto g
	}
	l = x
	n = K
E:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aU != v {
		goto c
	}
	if n == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != aV {
		goto c
	}
	aW = Fn28009(m, n+16, g+16, L)
	a = m.M
	if aW == 0 {
		z = l
		goto g
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N == -1 {
		goto F
	}
	y = N + w
	O = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if O != g {
		l = y
		n = O
		goto E
	}
	z = y
g:
	A = z
h:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aY = *(*int32)(unsafe.Add(a, _consts[39]))
	if aX != aY {
		B = P
		goto d
	}
	goto q
B:
	aR = Fn11774(m, g)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = aS
	goto C
D:
	A = 0
	goto h
F:
	A = 0
	goto h
e:
	T = e + 32
	goto r
s:
	h = D
	i = p
G:
	V = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(i+V)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	W = 8
	X = *(*int32)(unsafe.Add(a, uint32(i+W)))
	*(*int32)(unsafe.Add(a, uint32(h+W))) = X
	*(*int32)(unsafe.Add(a, uint32(h+V))) = a7
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if X&65280 != 0 {
		goto H
	}
I:
	Y = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(i+Y)))
	*(*int32)(unsafe.Add(a, uint32(h+Y))) = a9
	Z = 16
	aa = i + Z
	if aa != U {
		h = h + Z
		i = aa
		goto G
	}
	goto b
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
	goto I
t:
	q = D
	ac = ab
	r = p
J:
	bh = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bi
	ad = 16
	ae = q + ad
	af = r + ad
	ag = ac - 1
	if ag != 0 {
		q = ae
		ac = ag
		r = af
		goto J
	}
	ah = ae
	ai = af
	goto u
w:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bb&64 == 0 {
		goto K
	}
L:
	ar = j
	goto x
K:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bc + 1
	goto L
z:
	au = s
	goto A
}
func Fn6501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, c, ab, ac, ad, ae, af, ag, ah, ai, x, aj, ak, al, y, d int32
	var am, f, an, z, A, b, ao, ap, B, aq, ar, C, r, g, as, D int32
	var E, l, s, F, h, t, G, at, au, H, av, I, J, u, i, aw int32
	var K, L, n, v, N, j, w, O, ax, ay, P, az, Q, aA, aB, aC int32
	var aD, aE, k, e, aF, o, aG, aH, aI, R, S, aJ, aK, aL, aM, aN int32
	var aO, aP int32
	var T, p, U, V, aQ, W, q, X, Y, aR, Z, aS, aT, aU, aV int64
	_, _, _, _ = ak, aq, aA, aM
	aa = m.G0
	c = aa - 32
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ac = Fn9565(m, ab, 8514543, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ag != 32 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(x+73) <= 48 {
		goto e
	}
	y = x + 48
	d = Fn9490(m, y&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = m.G0
	b = (A - 512) & -64
	m.G0 = b
	if uint64(T) < 4294967280 {
		goto f
	}
	Fn27549(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	return
a:
	return
c:
	ae = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn6481(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
d:
	ah = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn9541(m, ah, 2, 8748531, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
e:
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	ak = Fn9987(m, aj, 8424513, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
g:
	if S != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aO+48))) = uint8(aP)
	goto b
f:
	ao = Fn27405(m, b - -64, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto i
	}
	S = -1
j:
	m.G0 = A
	goto g
i:
	B = 0
	aq = Fn27418(m, b+128, B, B, 24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = b + 128
	r = b + 224
	g = b + 480
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	D = C - -64
	E = b + 200
	l = b - -64
	p = 32
	s = as
k:
	F = r + s
	h = 256 - s
	U = base.I64_extend_i32_u(h)
	if uint64(p) <= uint64(U) {
		goto l
	}
	if h != 0 {
		goto m
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = au + h
	V = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(D))) = V + 128
	aQ = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aQ + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(V)))
	Fn27415(m, C, r)
	a = m.M
	H = 128
	base.MemoryCopy(m, r, b+352, H)
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	I = av - H
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	W = p - U
	if W != 0 {
		l = l + h
		p = W
		s = I
		goto k
	}
o:
	J = b + 128
	u = b + 224
	i = b + 480
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	K = J - -64
	L = b + 200
	n = z
	q = 32
	v = aw
p:
	N = u + v
	j = 256 - v
	X = base.I64_extend_i32_u(j)
	if uint64(q) <= uint64(X) {
		goto q
	}
	if j != 0 {
		goto r
	}
s:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + j
	Y = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(K))) = Y + 128
	aR = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(L))) = aR + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(Y)))
	Fn27415(m, J, u)
	a = m.M
	P = 128
	base.MemoryCopy(m, u, b+352, P)
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = az - P
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	Z = q - X
	if Z != 0 {
		n = n + j
		q = Z
		v = Q
		goto p
	}
t:
	aA = Fn27420(m, b+128, b+96, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn27403(m, d+48, an, T, b+96, z, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f))) = aV
	aE = m.G0
	k = aE - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b + 32
	e = 0
u:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+e))) = uint8(o)
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG+e+1))) = uint8(o)
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aH+e+2))) = uint8(o)
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aI+e+3))) = uint8(o)
	R = e + 4
	if 32 != R {
		e = R
		goto u
	}
	S = aC
	goto j
l:
	t = base.I32_wrap_i64(p)
	if t != 0 {
		goto v
	}
w:
	G = b + 480
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = at + t
	goto o
v:
	base.MemoryCopy(m, F, l, t)
	goto w
m:
	base.MemoryCopy(m, F, l, h)
	goto n
q:
	w = base.I32_wrap_i64(q)
	if w != 0 {
		goto x
	}
y:
	O = b + 480
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + w
	goto t
x:
	base.MemoryCopy(m, N, n, w)
	goto y
r:
	base.MemoryCopy(m, N, n, j)
	goto s
h:
	Fn9443(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[49]))
	aM = Fn9987(m, aL, 8591181, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, v, R, S, g, h, l, i, T, n, o, f, w, p, x int32
	var q, y, r, z, A, B, s, U, C, t, D, E, j, V, d, F int32
	var W, X, k, Y, Z, aa, ab, ac, ad, G, H, I, J, K, L, N int32
	var ae, af, ag, ah, ai, e int32
	var b, O, u, P float64
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Q)
	c = l2
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 10 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aa + 8
	goto h
a:
	return e
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if G&33554432 != 0 {
		goto j
	}
	L = l1
	N = G
k:
	if N&16777216 == 0 {
		goto l
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = Fn11648(m, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	e = 0
	goto a
m:
	Fn10095(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	goto b
i:
	switch v - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	default:
		e = -1
		goto a
	case 8:
	}
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
r:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	b = *(*float64)(unsafe.Add(a, uint32(c)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto t
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto u
	}
	k = base.I32_trunc_sat_f64_s(b)
g:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_eq(b, base.F64_convert_i32_s(k)) != 0 {
		goto e
	}
	Fn11652(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto b
s:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = 0
	l = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < l {
		e = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l <= 47 {
		goto v
	}
w:
	n = g + 16
	o = l0 + 4
	f = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = base.B2i32(w == 45)
	x = n + p
	q = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		d = f
		goto c
	}
	y = i - p
	if 10 < y {
		d = f
		goto c
	}
	if base.B2i32(y == 10)&base.B2i32(51 <= q) != 0 {
		d = f
		goto c
	}
	r = q - 48
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if w == 45 {
		goto x
	}
	z = 1
y:
	if i != z {
		goto z
	}
	j = r
A:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if V == 45 {
		goto B
	}
	if j < 0 {
		d = f
		goto c
	}
C:
	d = 1
c:
	if d == 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
n:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[38]))
		*(*int32)(unsafe.Add(a, uint32(l0))) = S
		return 0
	}
d:
	return 0
v:
	if l != 45 {
		e = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((T-58)&255) < 246 {
		e = h
		goto a
	}
	goto w
x:
	z = 2
	goto y
z:
	A = p ^ -1 + i
	B = r
	s = x + 1
D:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = (U - 48) & 255
	if 9 < uint32(C) {
		d = f
		goto c
	}
	t = B*10 + C
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	D = 1
	E = A - D
	if E != 0 {
		A = E
		B = t
		s = s + D
		goto D
	}
	j = t
	goto A
B:
	if j-1 < 0 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - j
	goto C
t:
	Fn11653(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	k = F
	goto g
u:
	Fn11653(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	O = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), O)), b)
	if base.F64_lt(u, float64(0)) != 0 {
		goto E
	}
	P = u
F:
	k = base.I32_trunc_sat_f64_u(P)
	goto g
E:
	P = base.F64_add(base.F64_ceil(u), O)
	goto F
j:
	H = l1
G:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = I - 56
	K = *(*int32)(unsafe.Add(a, uint32(I-32)))
	if K&33554432 != 0 {
		H = J
		goto G
	}
	L = J
	N = K
	goto k
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ae != 8 {
		e = 0
		goto a
	}
	goto f
	goto f
}
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, e, A, B, l, C, D, E, F, G, H, n, I, J, K int32
	var L, o, p, i, N, O, P, Q, R, S, T, q, r, U, V, s int32
	var W, c, f, X, t, Y, j, u, Z, v, k, aa, ab, d, g, ac int32
	var w, x, ad, ae, af, y, ag, ah, ai, aj, h int32
	_, _ = K, ai
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		goto g
	}
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if D != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = Fn9242(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if o != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = 0
	r = Fn9249(m, T, q, q, b+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = V
	f = r
m:
	if l3 != 0 {
		d = c
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X&1 == 0 {
		d = c
		goto b
	}
	if c == 0 {
		d = c
		goto b
	}
	t = c + f
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t-1))))
	if Y != 10 {
		d = c
		goto b
	}
	j = c - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = 0
	if j == u {
		k = u
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t-2))))
	if Z != 13 {
		k = j
		goto e
	}
	v = c - 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	k = v
e:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = ab
b:
	g = Fn9490(m, d&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	w = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	x = g + 16
	if d != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d+x))) = uint8(ad)
	Fn9443(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = af + l2
	h = w
c:
	m.G0 = b + 32
	return h
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto f
	}
	Fn9443(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto h
a:
	return 0
i:
	Fn11805(m, l0+56)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto j
k:
	n = -1
	if l1 != 0 {
		h = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = *(*int32)(unsafe.Add(a, _consts[50]))
	K = Fn10008(m, J, 0, 9037401, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = n
	goto c
d:
	y = -1
	if l1 != 0 {
		h = y
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[50]))
	ai = Fn10008(m, ah, 0, 9037401, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = y
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(W)
	c = s
	f = i
	goto m
l:
	p = 1
	i = Fn9493(m, o+p, p, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = Fn9249(m, O, i, P+1, b+28)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto p
	}
	Fn9443(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
n:
	base.MemoryCopy(m, x, f, d)
	goto o
}
func Fn6833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, p, q, B, e, i, c, C, j, k, D int32
	var r, E, F, f, s, G, H, I, J, t, g, l, u, h, d, K int32
	var n, v, L, o, N, O, P, Q, R, S int32
	var T int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 43
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	z = Fn9565(m, y, 8389972, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = p - 24
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if B == 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 <= f {
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn9541(m, H, 1, 8846060, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c = Fn9464(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if r&65280 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	if j != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F + 1
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(p-12)))
	t = J << 1 & 4
	g = *(*int32)(unsafe.Add(a, uint32(s+t)))
	if f == 0 {
		d = g
		goto c
	}
	if g == 0 {
		d = g
		goto c
	}
	l = 1
	u = g
l:
	h = *(*int32)(unsafe.Add(a, uint32(u+(t^4))))
	if h == 0 {
		d = h
		goto c
	}
	if l < f {
		l = l + 1
		u = h
		goto l
	}
	d = h
c:
	if d != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11805(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn9541(m, R, 1, 8480791, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if f < G {
		goto k
	}
	goto f
m:
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(n)+8))
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	if v&65280 != 0 {
		goto n
	}
o:
	Fn11805(m, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	goto o
}
func Fn6846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, j, s, t, e, u, E, F, k, c, G, l int32
	var n, H, v, I, J, d, K, g, L, w, h, x, o, y, i, f int32
	var p, q, N, z, O, r, P int32
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	C = Fn9565(m, B, 8389723, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 <= j {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn9541(m, E, 1, 8846060, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	if u == j {
		goto g
	}
	d = Fn9464(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(s-12)))
	w = L << 1 & 4
	h = *(*int32)(unsafe.Add(a, uint32(g+w)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x <= 0 {
		f = h
		goto c
	}
	if h == 0 {
		f = h
		goto c
	}
	o = 1
	y = h
h:
	i = *(*int32)(unsafe.Add(a, uint32(y+(w^4))))
	if i == 0 {
		f = i
		goto c
	}
	if o < x {
		o = o + 1
		y = i
		goto h
	}
	f = i
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	if z&65280 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P + 1
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = s - 24
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j <= u {
		goto f
	}
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if v&65280 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	if l != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
p:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J + 1
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	goto p
i:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	goto l
}
func Fn7300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, S, T, l, U, n, z, A, B, V, C, o, D, E, W, b int32
	var p, F, G, H, I, J, X, q, i, Y, d, e, Z, K, aa, ab int32
	var ac, ad, ae, af, j, L, r, ag, s, N, t, u, ah, O, ai, P int32
	var f, k, g, h, aj, Q, ak, R, v, w, x, y, al, am int32
	c = 0
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < c {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(l) {
		goto l
	}
	if l == 0 {
		goto d
	}
	n = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		o = C
		goto g
	}
	b = 0
	p = c
h:
	F = 0
	if l != 2 {
		q = F
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 3 {
		goto n
	}
	H = 2
	if G == H {
		q = F
		goto i
	}
	I = l0 - -64
	J = Fn9550(m, I, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if J == 2 {
		goto o
	}
	q = base.B2i32(J != 0)
i:
	if b == 0 {
		goto d
	}
	if q != 0 {
		goto e
	}
	i = Fn9108(m, b, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	d = Fn28022(m, i)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	K = e + 16
	if d != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(K+d))) = uint8(aa)
	Fn9443(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	am = m.G0
	m.G0 = am + 32
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9530(m, y, x, 0, w, v)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
l:
	Fn9529(m, 0, 2)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		v = c
		w = c
		x = c
		y = 1
		goto f
	}
a:
	return
j:
	v = n
	w = 17
	x = R
	y = 9
	goto f
e:
	j = 0
	Fn27800(m)
	a = m.M
	L = Fn28014(m, b, 61)
	a = m.M
	if b == L {
		goto r
	}
	r = L - b
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	if ag != 0 {
		f = j
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[52]))
	if s == 0 {
		f = j
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N == 0 {
		f = j
		goto c
	}
	t = N
	u = s + 4
s:
	ah = Fn28025(m, b, t, r)
	a = m.M
	if ah == 0 {
		goto t
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P != 0 {
		t = P
		u = u + 4
		goto s
	}
	f = j
c:
	k = f
v:
	if k != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	ac = Fn11261(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[ae].(func(*base.Module, int32))(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = o + 16
	W = Fn28022(m, E)
	a = m.M
	if D == W {
		b = E
		p = D
		goto h
	}
	R = 1
	goto j
m:
	A = 1
	if z == A {
		b = c
		p = c
		goto h
	}
	B = Fn9547(m, n, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		o = B
		goto g
	}
	R = A
	goto j
n:
	if b != 0 {
		goto e
	}
	goto d
o:
	v = I
	w = H
	x = 2
	y = 9
	goto f
p:
	base.MemoryCopy(m, K, i, d)
	goto q
r:
	k = 0
	goto v
x:
	f = O + 1
	goto c
t:
	O = t + r
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ai == 61 {
		goto x
	}
	goto u
w:
	g = Fn28022(m, k)
	a = m.M
	h = Fn9490(m, g&-8+24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	Q = h + 16
	if g != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+g))) = uint8(ak)
	goto b
y:
	base.MemoryCopy(m, Q, k, g)
	goto z
}
func Fn7353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var am, b, an, G, ao, H, g, t, l, ap, u, f, I, v, J, w int32
	var K, x, L, N, O, y, aq, P, z, Q, R, n, ar, e, as, at int32
	var au, av, aw, h, S, T, i, ax, ay, U, V, j, az, k, W, aA int32
	var aB, aC, X, aD, Y, aE, Z, aa, o, aF, aG, ab, A, p, aH, aI int32
	var aJ, aK, aL, d, ac, ad, aM, aN, B, C, aO, ae, D, af, q, r int32
	var aP, ag, aQ, aR, ah, E, ai, F, s, aS, aT, aU, aV, aW, aX, c int32
	var aY, aZ, aj, a0, ak, a1, a2, a3, a4, a5, a6, a7, a8, al, a9, ba int32
	var bb, bc, bd, be, bf int32
	_, _, _, _, _ = at, av, aM, bb, be
	am = m.G0
	b = am - 16
	m.G0 = b
	switch l3 - 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
b:
	m.G0 = b + 16
	return
p:
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if base.B2i32(1 < uint32(S))&base.B2i32(T == 48) != 0 {
		d = h
		goto e
	}
	if 57 < base.I32_extend8_s(T) {
		d = h
		goto e
	}
	i = 0
	ax = Fn11638(m, h+16, S, i, i, i, i, i)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax != 4 {
		d = U
		goto e
	}
	V = 0
	j = Fn28006(m, U+16, V, V)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	W = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aA&4 != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+(aE|j)<<2)))
	if Z == -1 {
		A = W
		goto f
	}
	aa = Z
r:
	o = aa + Y
	aF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aF != j {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aG != 0 {
		goto i
	}
	p = o
j:
	if p != 0 {
		c = p
		goto g
	}
	aH = Fn11261(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	aK = Fn11307(m, aJ, j, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = aK
g:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aY != 7 {
		goto s
	}
t:
	if l2 != 0 {
		goto u
	}
v:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if a8 != 0 {
		goto w
	}
x:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = Fn11308(m, ba, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
o:
	if l1 == 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if an != 0 {
		goto y
	}
z:
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < t {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t <= 47 {
		goto A
	}
B:
	u = g + 16
	f = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = base.B2i32(I == 45)
	J = u + v
	w = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(w == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		e = f
		goto c
	}
	K = l - v
	if 10 < K {
		e = f
		goto c
	}
	if base.B2i32(K == 10)&base.B2i32(51 <= w) != 0 {
		e = f
		goto c
	}
	x = w - 48
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if I == 45 {
		goto C
	}
	L = 1
D:
	if l != L {
		goto E
	}
	n = x
F:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ar == 45 {
		goto G
	}
	if n < 0 {
		e = f
		goto c
	}
H:
	e = 1
c:
	if e == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	at = Fn11310(m, H, as, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
	goto z
d:
	av = Fn11293(m, H, g, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
A:
	if t != 45 {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((ap-58)&255) < 246 {
		goto d
	}
	goto B
C:
	L = 2
	goto D
E:
	N = v ^ -1 + l
	O = x
	y = J + 1
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	P = (aq - 48) & 255
	if 9 < uint32(P) {
		e = f
		goto c
	}
	z = O*10 + P
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Q = 1
	R = N - Q
	if R != 0 {
		N = R
		O = z
		y = y + Q
		goto I
	}
	n = z
	goto F
G:
	if n-1 < 0 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0 - n
	goto H
a:
	return
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l4)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad == 0 {
		goto J
	}
	B = ad
K:
	C = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(C+(aO|B)<<2)))
	if ae == -1 {
		goto L
	}
	D = ae + C
	af = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if af == d {
		F = D
		goto k
	}
	q = D
	r = af
M:
	aP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aP != B {
		goto h
	}
	if r == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != aQ {
		goto h
	}
	aR = Fn28009(m, r+16, d+16, ag)
	a = m.M
	if aR == 0 {
		F = q
		goto k
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ah == -1 {
		goto N
	}
	E = ah + C
	ai = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ai != d {
		q = E
		r = ai
		goto M
	}
	F = E
k:
	s = F
l:
	if s != 0 {
		c = s
		goto g
	}
	aS = Fn11261(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = Fn11292(m, aU, aV, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = aW
	goto g
f:
	p = A
	goto j
q:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(j) < uint32(aB) {
		goto O
	}
P:
	p = 0
	goto j
O:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	X = aC + j<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aD != 0 {
		A = X
		goto f
	}
	goto P
Q:
	A = W
	goto f
i:
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ab != -1 {
		aa = ab
		goto r
	}
	goto Q
J:
	aM = Fn11774(m, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = aN
	goto K
L:
	s = 0
	goto l
N:
	s = 0
	goto l
s:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aZ == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
m:
	a3 = Fn11261(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	goto t
n:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = Fn9599(m, bd, l2, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
u:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a5 != 6 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if a7 != 0 {
		goto n
	}
	goto v
w:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a9 + 1
	goto x
}
func Fn7397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, l, n, x, I, i, J, y, z, K, A, j, B, L, N, e int32
	var C, D, E, b, o, O, P, Q, p, R, S, F, T, c, d, U int32
	var V, W, X, Y, G, Z, aa, k, ab, f, ac, ad, ae, g, af, ag int32
	var H, ah, ai, q, r, h, aj, ak, al, s, t, u, v, am int32
	w = 0
	if l2 != 0 {
		goto g
	}
	l = 3
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l) <= uint32(n-1) {
		goto i
	}
	i = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A != 0 {
		j = A
		goto d
	}
	e = 0
k:
	C = 0
	if l2 != 0 {
		goto l
	}
	if n == 1 {
		goto m
	}
	D = 3
	E = 64
	b = l0 - -64
n:
	if uint32(D) <= uint32(n) {
		goto o
	}
	o = C
p:
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O == 0 {
		goto e
	}
	if b != 0 {
		goto q
	}
	H = o
r:
	ah = Fn7395(m, l2, e+16, 0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = H
	r = ah
s:
	if q == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aj != 0 {
		goto t
	}
	Fn11806(m, h+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
f:
	return
c:
	Fn9530(m, s, v, 0, u, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
g:
	l = 2
	goto h
i:
	x = 1
	Fn9529(m, x, l)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		s = x
		t = 0
		u = w
		v = w
		goto c
	}
a:
	return
d:
	B = 16
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = Fn28022(m, j+B)
	a = m.M
	if L == N {
		e = j
		goto k
	}
	s = 9
	t = i
	u = B
	v = 1
	goto c
j:
	y = 1
	z = Fn9547(m, i, y)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if z != 0 {
		j = z
		goto d
	}
	s = 9
	t = i
	u = 16
	v = y
	goto c
q:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if R == 7 {
		goto u
	}
	G = Fn11261(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aa == 10 {
		goto v
	}
	f = b
w:
	Fn11806(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	g = f
b:
	af = Fn7395(m, 2, e+16, g, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = o
	r = af
	goto s
e:
	Fn9543(m, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
m:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != 0 {
		H = C
		goto r
	}
	goto e
l:
	D = 2
	E = 48
	b = 0
	goto n
o:
	o = l0 + E + 16
	goto p
u:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if S == 10 {
		goto x
	}
	c = p
	d = b
y:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(U) < 2 {
		g = d
		goto b
	}
	V = Fn11286(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		g = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y - 1
	g = d
	goto b
x:
	F = p + 8
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	c = T
	d = F
	goto y
z:
	ad = Fn9646(m, k, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto f
	}
	g = k + 8
	goto b
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ab != 0 {
		goto z
	}
	f = k + 8
	goto w
t:
	Fn9640(m, h, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
}
func Fn7416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, Q, c, R, r, S, f, T, s, t, U, u, g, v, V, W int32
	var w, j, X, Y, x, y, Z, z, A, B, k, l, n, o, aa, p int32
	var C, d, b, ab, h, D, q, ac, ad, ae, af, E, ag, F, G, H int32
	var I, J, ah, ai, aj, ak, al, am, e, an, K, L, N, O, P, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	i = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != 2 {
		goto h
	}
	f = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != 6 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != 0 {
		g = u
		goto d
	}
	w = 0
j:
	j = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X == 6 {
		goto k
	}
	x = 2
	y = Fn9547(m, j, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y != 0 {
		p = y
		goto e
	}
	z = j
	A = x
	B = 4
l:
	k = z
	l = B
	n = A
	o = 9
f:
	Fn9530(m, o, n, 0, l, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	return
e:
	C = p + 16
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = Fn9500(m, C, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = Fn28008(m, b, 98, d)
	a = m.M
	if h != 0 {
		goto m
	}
	q = d
n:
	if 2 < uint32(q) {
		goto b
	}
	switch q - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
c:
	E = Fn12057(m, w+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if E == 0 {
		goto q
	}
	Fn9213(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = Fn9190(m, E, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	au = at | 16
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(au)
s:
	Fn9216(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
t:
	Fn9443(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
h:
	r = 2
	Fn9529(m, r, r)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		k = i
		l = i
		n = i
		o = 1
		goto f
	}
a:
	return
d:
	v = 16
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = Fn28022(m, g+v)
	a = m.M
	if V == W {
		w = g
		goto j
	}
	k = f
	l = v
	n = 1
	o = 9
	goto f
i:
	s = 1
	t = Fn9547(m, f, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t != 0 {
		g = t
		goto d
	}
	z = f
	A = s
	B = 16
	goto l
k:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	p = Y
	goto e
m:
	D = d + b - h
	if D != 0 {
		goto u
	}
v:
	q = d - 1
	goto n
u:
	base.MemoryCopy(m, h, h+1, D)
	goto v
b:
	Fn9538(m, 2, 9284395, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto t
p:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ad == 25202 {
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ae == 25207 {
		goto c
	}
	goto b
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ac - 114 {
	case 0, 5:
		goto c
	default:
		goto b
	}
q:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, _consts[54]))
	if G == 0 {
		goto w
	}
	I = G
x:
	if uint32(F) <= 76 {
		goto y
	}
	J = 0
z:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[55]))))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aj = Fn27883(m, ah+24459168, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	Fn8929(m, 0, 2, 8580673, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
w:
	H = 25711880
	*(*int32)(unsafe.Add(a, _consts[54])) = H
	I = H
	goto x
y:
	J = F
	goto z
r:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, _consts[54]))
	if L == 0 {
		goto A
	}
	O = L
B:
	if uint32(K) <= 76 {
		goto C
	}
	P = 0
D:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[55]))))
	ap = *(*int32)(unsafe.Add(a, uint32(O)+20))
	aq = Fn27883(m, ao+24459168, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	Fn8929(m, 0, 2, 8580673, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto s
A:
	N = 25711880
	*(*int32)(unsafe.Add(a, _consts[54])) = N
	O = N
	goto B
C:
	P = K
	goto D
}
func Fn7770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, H, c, l, I, n, J, o, p, q, K, r, s, t, u, L int32
	var N, O, b, P, Q, R, f, S, T, U, V, W, X, Y, Z, aa int32
	var g, v, ab, d, ac, h, w, i, x, j, ad, y, k, ae, z, A int32
	var B, C, D, E, F, G, af, ag, ah, ai, aj, ak, al, am int32
	e = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	l = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != l {
		goto d
	}
	p = l0 + 48
	q = 9
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == q {
		goto e
	}
	r = 14
	s = q
	t = p
	u = 1
f:
	Fn9530(m, s, u, 0, r, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
e:
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	b = Fn11510(m, N, 8511909, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	Q = Fn11261(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 == 0 {
		goto g
	}
h:
	Fn9581(m, l1, 8885807, 7, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9577(m, l1, 8891283, 3, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if X == 1 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn12054(m, aa, c+12, 3)
	a = m.M
	if g <= 0 {
		d = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v&127 != 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ab)
	d = g
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac == d {
		goto j
	}
	A = -1
	B = 0
	C = A
	D = base.B2i32(d != A)
	E = e
	F = e
	G = e
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	Fn9579(m, l1, 8933821, 6, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn9579(m, l1, 8760129, 7, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9579(m, l1, 8930282, 8, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9579(m, l1, 8920110, 7, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn9577(m, l1, 8855587, 8, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9577(m, l1, 8766103, 7, G)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9577(m, l1, 8766088, 7, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		o = 0
		r = o
		s = l
		t = e
		u = o
		goto f
	}
a:
	return
g:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	goto h
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Z
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = int32(uint32(h)>>8) & 255
	i = h & 127
	if i != 0 {
		goto l
	}
	x = w
m:
	j = h & 65535
	ad = base.B2i32(2130771967 < j*16777472)
	if 2130771967 < j*16777472 {
		goto n
	}
	y = 0
o:
	k = j - 1
	ae = base.B2i32(uint32(k) < 255)
	if uint32(k) < 255 {
		goto p
	}
	z = 0
q:
	B = ad
	C = x
	D = base.B2i32(i != 0) & base.B2i32(254 < uint32(k))
	E = y
	F = ae
	G = z
	goto k
l:
	x = -1
	goto m
n:
	y = w
	goto o
p:
	z = i
	goto q
}
func Fn7885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, h, z, l, A, B, C, p, D, q, r, E, F, i, c int32
	var G, s, H, I, J, K, d, n, t, L, f, o, N, O, u, e int32
	var g, P, v, Q, R, S, T, j, U, w, k, x, V int32
	y = m.G0
	b = y - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z == 6 {
		i = l1
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if l&65280 != 0 {
		goto g
	}
	p = l
h:
	if p&255 == 6 {
		goto i
	}
	q = b + 16
	r = Fn9559(m, q, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r != 0 {
		i = q
		c = r
		goto b
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = b + 16
j:
	Fn11805(m, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
k:
	m.G0 = b + 32
	return
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 4 {
		goto l
	}
	H = Fn9554(m, l2, b+12, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = K
n:
	if d < 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) <= uint32(t) {
		f = d
		o = t
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	k = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
p:
	if i != b+16 {
		goto k
	}
	x = i
	goto j
g:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	p = C
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = b + 16
	c = D
	goto b
a:
	return
l:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	d = s
	goto n
m:
	Fn9535(m, 2, 0, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	u = f + c + 16
	e = o - f
	if 2 <= uint32(e) {
		goto r
	}
	if f == o {
		goto s
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[57])))
	j = T
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if U&64 != 0 {
		goto t
	}
	w = 262
u:
	k = w
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		k = 6
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	k = 262
	goto c
d:
	if f != 0 {
		goto q
	}
	goto f
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(n) < uint32(0-d) {
		goto f
	}
	f = d + n
	o = n
	goto d
r:
	g = Fn9493(m, e, 1, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	v = g + 16
	if e != 0 {
		goto v
	}
w:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(Q)
	j = g
	goto e
v:
	base.MemoryCopy(m, v, u, e)
	goto w
s:
	R = *(*int32)(unsafe.Add(a, _consts[38]))
	j = R
	goto e
t:
	w = 6
	goto u
}
func Fn7924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, R, x, y, S, b, z, k, A, f, d, T, B, C, D, U int32
	var c, V, e, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, h, ah int32
	var ai, E, aj, ak, al, am, l, n, o, F, G, H, p, I, q, an int32
	var ao, ap, aq, g, ar, J, as, at, r, s, t, K, L, N, u, O int32
	var v, au, av, i, j, aw, P, ax, Q int32
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 1 {
		goto m
	}
	if uint32(w) < 255 {
		b = l1
		goto h
	}
	y = 0
	Fn8929(m, y, 2, 8751058, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	return 0
h:
	z = 0
	k = b + 16
	if b != 0 {
		goto n
	}
	A = z
o:
	f = Fn27885(m, l0, A)
	a = m.M
	if f != 0 {
		goto p
	}
	Q = z
q:
	return Q
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if R != 48 {
		goto r
	}
	x = 0
s:
	b = x
	goto h
r:
	x = l1
	goto s
e:
	return 0
n:
	A = k
	goto o
p:
	if b == 0 {
		goto f
	}
	d = Fn28022(m, f)
	a = m.M
	T = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(T)
	switch l0 {
	case 0, 6:
		goto t
	default:
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if at != d {
		goto f
	}
	r = 0
	if d == r {
		v = r
		goto i
	}
	s = k
	t = f
	K = d
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if L == N {
		goto v
	}
	v = L - N
i:
	if v != 0 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if au&64 != 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	return b
f:
	i = Fn28022(m, f)
	a = m.M
	j = Fn9490(m, i&-8+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	P = j + 16
	if i != 0 {
		goto x
	}
y:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(P+i))) = uint8(ax)
	Q = j
	goto q
t:
	B = *(*int32)(unsafe.Add(a, _consts[54]))
	if B != 0 {
		goto z
	}
	C = 25711880
	*(*int32)(unsafe.Add(a, _consts[54])) = C
	D = C
A:
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if U != 0 {
		goto B
	}
	af = 0
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(af)
b:
	ag = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(ag)
a:
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	if h == 0 {
		goto g
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ai - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto g
	}
	Fn9443(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
g:
	if d != 1 {
		goto j
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ak != 67 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	al = *(*int32)(unsafe.Add(a, _consts[62]))
	return al
z:
	D = B
	goto A
B:
	c = Fn27882(m, 14)
	a = m.M
	V = 1
	*(*uint16)(unsafe.Add(a, _consts[59])) = uint16(V)
	if c == 0 {
		goto a
	}
	e = Fn28022(m, c)
	a = m.M
	if c == 9165248 {
		goto b
	}
	if e == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W&223 != 85 {
		goto d
	}
	if e == 1 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X&223 != 84 {
		goto d
	}
	if e == 2 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Y&223 != 70 {
		goto d
	}
	if e == 3 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if Z != 45 {
		goto d
	}
	if e == 4 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa != 56 {
		goto d
	}
c:
	if e == 5 {
		goto b
	}
	if c == 9162254 {
		goto b
	}
C:
	if e == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab&223 != 85 {
		goto a
	}
	if e == 1 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac&223 != 84 {
		goto a
	}
	if e == 2 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ad&223 != 70 {
		goto a
	}
	if e == 3 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ae != 56 {
		goto a
	}
	if e == 4 {
		goto b
	}
	goto a
d:
	if c == 9162254 {
		goto b
	}
	goto C
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am != d {
		goto k
	}
	l = 0
	if d == l {
		q = l
		goto l
	}
	n = k
	o = f
	F = d
D:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if G == H {
		goto E
	}
	q = G - H
l:
	if q != 0 {
		goto k
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if an&64 == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[61])) = b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ap&64 != 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
	return b
k:
	g = Fn9490(m, d&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 22
	J = g + 16
	if d != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[61])) = g
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(J+d))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	return g
E:
	p = 1
	I = F - p
	if I != 0 {
		n = n + p
		o = o + p
		F = I
		goto D
	}
	q = l
	goto l
F:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 1
	goto G
H:
	return b
I:
	base.MemoryCopy(m, J, f, d)
	goto J
v:
	u = 1
	O = K - u
	if O != 0 {
		s = s + u
		t = t + u
		K = O
		goto u
	}
	v = r
	goto i
w:
	return b
x:
	base.MemoryCopy(m, P, f, i)
	goto y
}
func Fn8266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, t, k, u, f, v, w, x, y, l, z, h, n, i, A, B int32
	var C, D, E, o, F, G, H, I, J, K, L, p, N, O, P, j int32
	var e, Q, g, R, c, S, q, T, r, s, d, U, V, W, X int32
	_ = T
	if uint32(l2) <= uint32(l1) {
		e = l1
		goto b
	}
	b = l1
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch t - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto g
	default:
	case 4:
		goto h
	case 14:
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = Fn8268(m, l0, J, b, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	O = Fn8270(m, l0, b, l2, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
c:
	return j
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8272(m, V, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = Fn8268(m, l0, w, b, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto l
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	n = b + 1
	i = Fn8267(m, l0, n, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		j = h
		goto c
	}
	B = Fn8268(m, l0, n, i, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto m
	}
	o = Fn8269(m, l0, i, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o == 0 {
		j = h
		goto c
	}
	G = Fn8270(m, l0, o, l2, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
d:
	if uint32(f) < uint32(l2) {
		b = f
		goto f
	}
	e = f
	goto b
g:
	f = b + 1
	goto d
h:
	k = Fn8265(m, l0, b, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto d
	}
	return 0
a:
	return 0
l:
	Fn8272(m, l, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8272(m, D, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
j:
	Fn8272(m, p, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	return l2
n:
	X = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = c
	goto e
k:
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	T = base.B2i32(e == g)
	if e == g {
		goto o
	}
	r = e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	if e == g {
		goto q
	}
	s = g
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if U != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c
	goto e
o:
	r = q
	goto p
q:
	s = q
	goto r
}
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, g, G, H, h, I, J, i, j, K, L, k, N, O int32
	var l, n, o, P, Q, p, R, S, q, r, T, U, s, V, W, t int32
	var u, v, X, c, Y, Z, d, aa, ab, e, ac, ad, f, ae, af, w int32
	var ag, x, ah, ai, aj, y, ak, z, al, am, an, A, ao, B, ap, aq int32
	var ar, C, as, D, at, au int32
	E = m.G0
	b = E - 80
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if F == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 280
	g = 2
	if l1 != 0 {
		goto g
	}
	j = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l2 != 0 {
		goto i
	}
	n = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = 2
	if l3 != 0 {
		goto k
	}
	r = o
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if l4 != 0 {
		goto m
	}
	u = o
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if X&4 == 0 {
		e = v
		goto c
	}
	c = Fn9474(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	base.MemoryCopy(m, c, Z, int32(156))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		e = c
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	e = c
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = 0
	Fn10039(m, e, ac, ad, f, 5, b, f, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if af == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ag - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if aj == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ak - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9443(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if an == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ao - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9443(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if ar == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	D = as - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9443(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
g:
	G = Fn28022(m, l1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn8311(m, l1, G, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if J&64 != 0 {
		goto o
	}
	i = 262
p:
	j = i
	goto h
a:
	return
o:
	i = 6
	goto p
i:
	K = Fn28022(m, l2)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn8311(m, l2, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if O&64 != 0 {
		goto q
	}
	l = 262
r:
	n = l
	goto j
q:
	l = 6
	goto r
k:
	P = Fn28022(m, l3)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = Fn8311(m, l3, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if S&64 != 0 {
		goto s
	}
	q = 262
t:
	r = q
	goto l
s:
	q = 6
	goto t
m:
	T = Fn28022(m, l4)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn8311(m, l4, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if W&64 != 0 {
		goto u
	}
	t = 262
v:
	u = t
	goto n
u:
	t = 6
	goto v
}
func Fn8571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var A, L, aq, ar, as, N, b, at, c, o, d, B, O, P, au, p int32
	var h, Q, q, R, S, T, C, U, i, e, D, r, V, E, W, av int32
	var s, j, X, t, Y, Z, aa, F, ab, k, f, u, ac, G, ad, aw int32
	var v, l, ae, w, af, ag, ah, H, ai, g, x, aj, I, ak, ax, y int32
	var n, al, z, am, an, ao, J, ap, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, K int32
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	if uint32(l7) <= 19 {
		L = *(*int32)(unsafe.Add(a, uint32(l2)+128))
		aq = *(*int32)(unsafe.Add(a, uint32(L)+556))
		ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
		m.T0[ar].(func(*base.Module, int32, int32, int32, int32))(m, L, 2027, 9210829, 8836477)
		a = m.M
		as = m.ExcPending
		if as != 0 {
			return 0
		}
		return 0
	}
	if l4 == 0 {
		K = A
	} else {
		if l5 == 0 {
			K = A
		} else {
			N = 20
			b = Fn28044(m, N)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l1))) = N
			at = m.G0
			c = at - 144
			m.G0 = c
			o = c + 52
			*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
			*(*int64)(unsafe.Add(a, uint32(o)+16)) = 3285377520
			*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1167088121787636990
			*(*int64)(unsafe.Add(a, uint32(o))) = -1167088121787636991
			d = c + 52
			B = *(*int32)(unsafe.Add(a, uint32(d)+20))
			O = 3
			P = B + l5<<(uint(O)%32)
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
			au = *(*int32)(unsafe.Add(a, uint32(d)+24))
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = au + base.B2i32(uint32(P) < uint32(B)) + int32(uint32(l5)>>29)
			p = int32(uint32(B)>>(uint(O)%32)) & 63
			h = 64 - p
			if uint32(h) <= uint32(l5) {
				Q = c + 80
				if h != 0 {
					base.MemoryCopy(m, Q+p, l4, h)
				} else {
				}
				Fn7776(m, d, Q)
				a = m.M
				if uint32(p^127) < uint32(l5) {
					q = h
					for {
						Fn7776(m, d, l4+q)
						a = m.M
						R = q - -64
						if uint32(q+127) < uint32(l5) {
							q = R
							continue
						}
						break
						break
					}
					S = R
				} else {
					S = h
				}
				T = 0
				C = S
			} else {
				T = p
				C = 0
			}
			U = l5 - C
			if U != 0 {
				base.MemoryCopy(m, d+T+28, l4+C, U)
			} else {
			}
			i = c + 52
			Fn7777(m, c+32, i)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
			*(*int64)(unsafe.Add(a, uint32(i)+16)) = 3285377520
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1167088121787636990
			*(*int64)(unsafe.Add(a, uint32(i))) = -1167088121787636991
			e = c + 52
			D = c + 32
			r = 20
			V = 0
			E = *(*int32)(unsafe.Add(a, uint32(e)+20))
			W = E + 160
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = W
			av = *(*int32)(unsafe.Add(a, uint32(e)+24))
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = av + base.B2i32(uint32(W) < uint32(E)) + V
			s = int32(uint32(E)>>3) & 63
			j = 64 - s
			if uint32(j) <= uint32(r) {
				X = c + 80
				if j != 0 {
					base.MemoryCopy(m, X+s, D, j)
				} else {
				}
				Fn7776(m, e, X)
				a = m.M
				if uint32(s^127) < uint32(r) {
					t = j
					for {
						Fn7776(m, e, D+t)
						a = m.M
						Y = t - -64
						if uint32(t+127) < uint32(r) {
							t = Y
							continue
						}
						break
						break
					}
					Z = Y
				} else {
					Z = j
				}
				aa = 0
				F = Z
			} else {
				aa = s
				F = V
			}
			ab = r - F
			if ab != 0 {
				base.MemoryCopy(m, e+aa+28, D+F, ab)
			} else {
			}
			k = c + 52
			Fn7777(m, c, k)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
			*(*int64)(unsafe.Add(a, uint32(k)+16)) = 3285377520
			*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1167088121787636990
			*(*int64)(unsafe.Add(a, uint32(k))) = -1167088121787636991
			f = c + 52
			u = 20
			ac = 0
			G = *(*int32)(unsafe.Add(a, uint32(f)+20))
			ad = G + 160
			*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
			aw = *(*int32)(unsafe.Add(a, uint32(f)+24))
			*(*int32)(unsafe.Add(a, uint32(f)+24)) = aw + base.B2i32(uint32(ad) < uint32(G)) + ac
			v = int32(uint32(G)>>3) & 63
			l = 64 - v
			if uint32(l) <= uint32(u) {
				ae = c + 80
				if l != 0 {
					base.MemoryCopy(m, ae+v, l6, l)
				} else {
				}
				Fn7776(m, f, ae)
				a = m.M
				if uint32(v^127) < uint32(u) {
					w = l
					for {
						Fn7776(m, f, l6+w)
						a = m.M
						af = w - -64
						if uint32(w+127) < uint32(u) {
							w = af
							continue
						}
						break
						break
					}
					ag = af
				} else {
					ag = l
				}
				ah = 0
				H = ag
			} else {
				ah = v
				H = ac
			}
			ai = u - H
			if ai != 0 {
				base.MemoryCopy(m, f+ah+28, l6+H, ai)
			} else {
			}
			g = c + 52
			x = 20
			aj = 0
			I = *(*int32)(unsafe.Add(a, uint32(g)+20))
			ak = I + 160
			*(*int32)(unsafe.Add(a, uint32(g)+20)) = ak
			ax = *(*int32)(unsafe.Add(a, uint32(g)+24))
			*(*int32)(unsafe.Add(a, uint32(g)+24)) = ax + base.B2i32(uint32(ak) < uint32(I)) + aj
			y = int32(uint32(I)>>3) & 63
			n = 64 - y
			if uint32(n) <= uint32(x) {
				al = c + 80
				if n != 0 {
					base.MemoryCopy(m, al+y, c, n)
				} else {
				}
				Fn7776(m, g, al)
				a = m.M
				if uint32(y^127) < uint32(x) {
					z = n
					for {
						Fn7776(m, g, c+z)
						a = m.M
						am = z - -64
						if uint32(z+127) < uint32(x) {
							z = am
							continue
						}
						break
						break
					}
					an = am
				} else {
					an = n
				}
				ao = 0
				J = an
			} else {
				ao = y
				J = aj
			}
			ap = x - J
			if ap != 0 {
				base.MemoryCopy(m, g+ao+28, c+J, ap)
			} else {
			}
			Fn7777(m, b, c+52)
			a = m.M
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
			az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			aA = ay ^ az
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aA)
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
			aD = aB ^ aC
			*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aD)
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
			aG = aE ^ aF
			*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aG)
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
			aJ = aH ^ aI
			*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aJ)
			aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
			aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
			aM = aK ^ aL
			*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aM)
			aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
			aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
			aP = aN ^ aO
			*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aP)
			aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
			aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
			aS = aQ ^ aR
			*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aS)
			aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
			aV = aT ^ aU
			*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aV)
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
			aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
			aY = aW ^ aX
			*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aY)
			aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
			a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
			a1 = aZ ^ a0
			*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(a1)
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
			a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
			a4 = a2 ^ a3
			*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(a4)
			a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
			a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
			a7 = a5 ^ a6
			*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(a7)
			a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
			a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
			ba = a8 ^ a9
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ba)
			bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
			bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
			bd = bb ^ bc
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bd)
			be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
			bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
			bg = be ^ bf
			*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bg)
			bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
			bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			bj = bh ^ bi
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bj)
			bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
			bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
			bm = bk ^ bl
			*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bm)
			bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
			bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
			bp = bn ^ bo
			*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bp)
			bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
			br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
			bs = bq ^ br
			*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bs)
			bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
			bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
			bv = bt ^ bu
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bv)
			m.G0 = c + 144
			K = b
		}
	}
	return K
}
func Fn8763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, f, b, c, n, w, x, y, o, z, A, B, C, D, E int32
	var F, g, G, H, I, J, K, L, N, O, P, Q, R, S, h, i int32
	var T, p, U, V, W, X, Y, Z, aa, ab, ac, j, ad, d, q, k int32
	var ae, r, l, af, s, t, ag, ah, ai, aj, ak, al, am, an, ao, e int32
	var ap int32
	var aq, ar, as int64
	_, _ = E, an
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto h
	}
	f = 1
	if l0 == 0 {
		e = f
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		e = f
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		e = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w = *(*int32)(unsafe.Add(a, uint32(n)+556))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[x].(func(*base.Module, int32))(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+128))
	z = *(*int32)(unsafe.Add(a, uint32(o)+556))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	m.T0[A].(func(*base.Module, int32))(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C == 3 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+24))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R == 0 {
		goto p
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if S != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	if h == 0 {
		goto d
	}
	if l1 != 0 {
		goto q
	}
	i = 61
r:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == T {
		goto d
	}
	p = h + i<<3
	aq = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aq + 1
d:
	U = *(*int32)(unsafe.Add(a, uint32(c)+696))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, c+692)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 1 {
		j = 0
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+852))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = ab
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+700))
	switch ad {
	case 0:
		d = 32
		goto g
	case 1:
		goto s
	default:
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+692))
	if t != 0 {
		goto t
	}
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	m.T0[aj].(func(*base.Module, int32))(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+856))
	am = *(*int32)(unsafe.Add(a, uint32(al)+168))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = j
c:
	ap = m.G0
	m.G0 = ap + 32
	return e
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+648))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(g)+64))
	m.T0[G].(func(*base.Module, int32))(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	goto o
p:
	j = 0
	goto f
q:
	i = 62
	goto r
g:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if q != 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[65]))
	if k == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == ae {
		goto e
	}
	r = k + d<<3
	ar = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ar + 1
e:
	if q == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+780))
	if l == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == af {
		goto b
	}
	s = l + d<<3
	as = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = as + 1
	goto b
s:
	d = 33
	goto g
t:
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[ag].(func(*base.Module, int32))(m, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 0
	goto u
}
func Fn9037(m *base.Module, l0 int32) {
	a := m.M
	var n, b, d, o, p, e, q, r, s, t, i, u, j, v, k, g int32
	var c, w, x, y, z, A, B, C, l, D, E, F, h, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, f, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	_, _, _, _, _, _ = r, z, B, G, I, U
	n = m.G0
	b = n - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 47 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[67]))
	i = Fn11258(m, t, 8594747, 13)
	a = m.M
	if i != 0 {
		goto f
	}
	g = 0
g:
	if g != 0 {
		goto h
	}
	c = 0
i:
	if c == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w == 0 {
		goto b
	}
	x = Fn28022(m, c)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+c-1))))
	if y != 47 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	z = Fn11852(m, b+108, 0, 8559703, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = Fn7386(m, D, b+104)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	S = m.G0
	f = S - 208
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = R
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = Fn27967(m, T, 9317345, f+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = f + 208
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9443(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	m.G0 = b + 112
	return
e:
	p = m.G0
	e = p - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8937226
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn27967(m, q, 9315223, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = e + 16
		goto c
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 47
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = Fn11852(m, b+108, 0, 8559870, b - -64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 1
	goto j
f:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(u+20)))
	v = *(*int32)(unsafe.Add(a, _consts[38]))
	if j != 0 {
		goto m
	}
	k = v
n:
	g = k
	goto g
m:
	k = j
	goto n
h:
	c = g + 16
	goto i
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	Fn11872(m, 32, 9250736, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9443(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9443(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9443(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9443(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 47
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	I = Fn11852(m, b+108, 0, 8633289, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = Fn7386(m, K, b+100)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto o
	}
	Fn9443(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9443(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	G = Fn11852(m, b+108, 0, 8633281, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, v, l, d, n, f, w, o, x, y, i, j, z, A, R, k int32
	var g, h, S, B, T, c, b, U, V, W, X, Y, Z, aa, C, p int32
	var q, ab, ac, ad, ae, D, af, E, ag, F, G, H, ah, ai, I, r int32
	var J, aj, ak, al, am, an, e, ao, K, s, L, ap, N, aq, ar, as int32
	var O, t, P, at, Q, au, av, aw, ax int32
	u = 9215632
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if v == 0 {
		goto f
	}
	l = l1 + 1
	d = u
	n = 6
	f = v
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != w {
		i = d
		j = f
		goto b
	}
	if w == 0 {
		i = d
		j = f
		goto b
	}
	if n == 0 {
		i = d
		j = f
		goto b
	}
	o = 1
	x = d + o
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		l = l + o
		d = x
		n = n - o
		f = y
		goto g
	}
	i = x
	j = 0
b:
	z = i
	A = j
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A-R != 0 {
		c = l1
		goto c
	}
	k = l1 + 7
	if l4 == 0 {
		c = k
		goto c
	}
	g = Fn28022(m, k)
	a = m.M
	h = Fn9490(m, g&-8+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	B = h + 16
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(g+B))) = uint8(T)
	c = k
c:
	b = Fn9498(m, 1, 84)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	W = Fn9044(m, c, V&-1073741825, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	switch W + 3 {
	case 0, 3:
		goto k
	default:
	}
	Fn9443(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
f:
	z = u
	A = 0
	goto h
a:
	return 0
i:
	base.MemoryCopy(m, B, k, g)
	goto j
k:
	if l3&1024 != 0 {
		goto d
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa == 0 {
		goto d
	}
	C = 0
	p = C
	q = C
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+q)))
	ad = Fn8909(m, ac, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto m
	}
n:
	H = p + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(H) < uint32(ah) {
		p = H
		q = q + 4
		goto l
	}
d:
	ai = Fn28022(m, c)
	a = m.M
	I = Fn28010(m, c, 47, ai+1)
	a = m.M
	if I != 0 {
		goto o
	}
	r = c
p:
	J = Fn28022(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	aj = Fn9500(m, r, J)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al | 1
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 0 {
		goto q
	}
	as = Fn28022(m, c)
	a = m.M
	O = Fn28010(m, c, 47, as+1)
	a = m.M
	if O != 0 {
		goto r
	}
	t = c
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P != 0 {
		goto t
	}
e:
	Q = t - base.B2i32(1 < t-c) - c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	au = Fn9500(m, c, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
u:
	aw = Fn9233(m, 23127440, b, 0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return aw
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto v
	}
	F = D
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G + 1
	*(*int32)(unsafe.Add(a, uint32(F+G<<2))) = p
	goto n
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	E = Fn9493(m, af, 4, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = E
	goto w
o:
	r = I + 1
	goto p
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = Fn28022(m, e)
	a = m.M
	K = Fn28010(m, e, 47, ao+1)
	a = m.M
	if K != 0 {
		goto x
	}
	s = e
y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L != 0 {
		goto z
	}
A:
	N = s - base.B2i32(1 < s-e) - e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aq = Fn9500(m, e, N)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	goto u
x:
	s = K + 1
	goto y
z:
	Fn9443(m, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto A
r:
	t = O + 1
	goto s
t:
	Fn9443(m, P)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, b, d, A, n, o, p, e, B, g, C, D, f, E int32
	var q, r, s, t, F, G, i, u, v, w, h, H, x, I, y, J int32
	var K, z, L, N, O, j int32
	k = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l&1 != 0 {
		j = k
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l&4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	n = d
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = o & 64
	e = l2 + n
	if uint32(d) < uint32(e) {
		goto h
	}
	if p == 0 {
		goto i
	}
j:
	h = Fn9490(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	x = h + 16
	if d != 0 {
		goto k
	}
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(x+d))) = uint8(I)
	y = h
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
c:
	if l2 == 0 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(z)+12))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(z+L)+16)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O + l2
	j = l2
a:
	return j
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = A
	goto g
h:
	if p != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 1 {
		goto d
	}
	g = Fn9507(m, b, 1, e, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g == 0 {
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D & -513
	i = g
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(u) <= uint32(d) {
		goto c
	}
	v = u - d
	if v == 0 {
		goto c
	}
	base.MemoryFill(m, i+d+16, int32(0), v)
	goto c
d:
	f = Fn9502(m, e&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if f == 0 {
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(q) {
		goto q
	}
	r = q
r:
	s = r + 1
	if s != 0 {
		goto s
	}
t:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F&64 != 0 {
		i = f
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G - 1
	i = f
	goto e
b:
	return 0
q:
	r = e
	goto r
s:
	t = 16
	base.MemoryCopy(m, f+t, b+t, s)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o & -577
	y = b
	goto m
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(w) < 2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w - 1
	goto j
k:
	base.MemoryCopy(m, x, b+16, d)
	goto l
n:
	return 0
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, J+K+16, l1, l2)
	goto p
}
func Fn9207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, L, b, r, s, l, f, n, g, o, N, O, p, t, u, v int32
	var i, j, P, Q, R, w, c, S, T, U, V, x, W, X, Y, Z int32
	var aa, ab, ac, ad, d, y, z, ae, A, af, B, C, ag, ah, D, ai int32
	var aj, E, F, ak, al, G, am, an, H, ao, ap, I, J, aq, ar, as int32
	var at, au, av, k, aw, ax, ay, az, q, aA, e int32
	var K, aB, aC int64
	_ = ab
	h = 0
	L = m.G0
	b = L - 352
	m.G0 = b
	r = 9215624
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s != 0 {
		goto g
	}
	v = r
h:
	i = v
	j = 0
d:
	P = Fn27873(m, j)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	R = Fn27873(m, Q)
	a = m.M
	if P-R != 0 {
		goto i
	}
	w = 7
j:
	c = l1 + w
	S = Fn8912(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		e = h
		goto b
	}
	switch l2 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn11882(m, 8996208, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = h
b:
	m.G0 = b + 352
	return e
g:
	l = l1 + 1
	f = r
	n = 6
	g = s
q:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		i = f
		j = g
		goto d
	}
	if n == 0 {
		i = f
		j = g
		goto d
	}
	if g != o {
		goto r
	}
s:
	p = 1
	t = f + p
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u != 0 {
		l = l + p
		f = t
		n = n - p
		g = u
		goto q
	}
	v = t
	goto h
r:
	N = Fn27873(m, g)
	a = m.M
	O = Fn27873(m, o)
	a = m.M
	if N != O {
		i = f
		j = g
		goto d
	}
	goto s
i:
	w = h
	goto j
a:
	return 0
c:
	if k == -1 {
		goto t
	}
	q = 0
	Fn7456(m, q, q, q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = 1
	goto b
p:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	au = Fn12076(m, c, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	k = au
	goto c
e:
	aq = Fn12078(m, c, -1, J)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = aq
	goto c
o:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = I
	J = I
	goto e
n:
	G = Fn12068(m, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if G == 0 {
		H = -1
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(b+348))) = an
	H = 0
u:
	if H == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	Fn9220(m, l0, l4, 8, 2, 1, 29, 8565121, b - -64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = h
	goto b
f:
	ak = Fn12078(m, c, F, -1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = ak
	goto c
m:
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = E
	F = E
	goto f
l:
	C = Fn12067(m, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if C == 0 {
		D = -1
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b+348))) = ah
	D = 0
w:
	if D == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	Fn9220(m, l0, l4, 8, 2, 1, 29, 8565095, b+48)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = h
	goto b
k:
	U = Fn12075(m, c, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto y
	}
z:
	ad = m.G0
	d = ad - 48
	m.G0 = d
	y = Fn27799(m, c, d+44, 25711556, 25711560, 1)
	a = m.M
	z = -1
	if y == z {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, _consts[68]))
	if l3 != 0 {
		goto B
	}
	A = 0
C:
	af = Fn27794(m, y, ae, A)
	a = m.M
	B = af
D:
	m.G0 = d + 48
	k = B
	goto c
y:
	x = Fn27962(m, c, 8425811)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x == 0 {
		goto E
	}
	ab = Fn27952(m, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto z
E:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = Fn8977(m, X, b+80, 256)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn9220(m, l0, l4, 8, 2, 1, 17, 8567609, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[1])) = 44
	B = z
	goto D
B:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aC
	A = d + 8
	goto C
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+348))
	F = ai
	goto f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+348))
	J = ao
	goto e
t:
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = Fn8977(m, aw, b+80, 256)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	Fn9220(m, l0, l4, 8, 2, 1, 29, 8576296, b+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn9671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, u, e, f, L, v, w, x, l, n, y, N, z, O, A, o int32
	var B, p, C, P, D, Q, j, E, q, F, G, r, g, R, h, S int32
	var k, H, s, I, J, t, i, T, c, U, V, b, d, W int32
	K = *(*int32)(unsafe.Add(a, _consts[47]))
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[10]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[10]))))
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
	Fn9443(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[69]))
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
	g = Fn9490(m, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[69])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + r
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 32
	h = g + 16
n:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(h))) = 275
	if l0 == 0 {
		b = h
		d = 25637640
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
	k = *(*int32)(unsafe.Add(a, _consts[69]))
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
	i = Fn9490(m, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[69])) = i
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
	Fn28045(m, f)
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
func Fn9934(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, j, f, y, z, A, B, C, k, D, l, E, F, G int32
	var H, I, J, n, K, o, L, N, O, P, Q, c, R, S, d, p int32
	var T, U, V, q, W, r, X, s, t, e, Y, Z, u, g, h, i int32
	var aa, ab, v, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am int64
	_, _, _, _ = z, F, H, R
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	if x == 1 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, _consts[71]))
	p = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T&4 != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r+(X|l1)<<2)))
	if s == -1 {
		g = p
		goto b
	}
	t = s
n:
	e = t + r
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Y != l1 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Z != 0 {
		goto d
	}
	h = e
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 1 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ab == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
c:
	m.G0 = b + 48
	return
f:
	Fn9882(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch f - 512 {
	case 0, 1, 2, 3, 4, 38:
		goto g
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto h
	default:
	}
	if uint32(f-768) < 3 {
		goto g
	}
	if f != 256 {
		goto h
	}
g:
	if uint32(b) <= uint32(j) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[73]))
	z = Fn9919(m, l0, l1, l2, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = y
o:
	Fn9911(m, k, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, _consts[70])) = l
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch E - l {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
i:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
j:
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if L&128 != 0 {
		goto s
	}
	P = Fn9464(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
t:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	R = Fn11310(m, o, l1, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
h:
	if uint32(b) <= uint32(j) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn9910(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		k = B
		goto o
	}
a:
	return
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if J == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	goto i
q:
	H = Fn9906(m, b+8, 167, l0, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
r:
	F = Fn9866(m, b+8, 167, l0, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
s:
	N = Fn9441(m, 24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto t
b:
	h = g
	goto e
m:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l1) < uint32(U) {
		goto u
	}
v:
	h = 0
	goto e
u:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = V + l1<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if W != 0 {
		g = q
		goto b
	}
	goto v
k:
	g = p
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != -1 {
		t = u
		goto n
	}
	goto k
	goto k
}
func Fn10326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, J, K, f, l, n, L, d, o, p, q, N, r, s, O int32
	var g, P, Q, h, R, S, T, U, V, W, b, t, X, Y, u, Z int32
	var aa, ab, v, ac, ad, c, w, x, y, ae, i, z, af, e, ag, A int32
	var B, C, ah, j, ai, D, aj, E, ak, al, am, k, an, F, ao, G int32
	var ap, aq, ar, as int32
	var at int64
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + K
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l == 12 {
		goto k
	}
	d = f
	o = l
l:
	p = o & 255
	if p != 8 {
		goto m
	}
	r = d
n:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if P == 6 {
		goto o
	}
	h = Fn11650(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h != 0 {
		b = h
		t = h
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = T
	C = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = C
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ai == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aj - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if an == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 56
j:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w&65280 == 0 {
		e = c
		goto h
	}
	if w&255 == 10 {
		goto q
	}
	i = c
r:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
	e = i
h:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+A))) = at
	B = A
	C = ag
	goto p
d:
	X = *(*int32)(unsafe.Add(a, uint32(s)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	u = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, J, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	v = ab - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad == 0 {
		goto b
	}
	if u == 0 {
		goto b
	}
	c = u
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, d, l0+U, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto b
	}
	c = 25638056
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	d = n
	o = L
	goto l
m:
	if p != 10 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if N != 8 {
		goto i
	}
	r = q + 8
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	b = 0
	t = Q
	goto d
a:
	return 0
q:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = x + 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if ae == 0 {
		e = y
		goto h
	}
	i = y
	goto r
}
func Fn10596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, c, ar, J, as, k, K, L, N, at, O, d, h, P, au, e int32
	var t, l, av, u, v, i, Q, w, R, x, S, y, T, U, V, z int32
	var aw, W, A, X, Y, n, ax, g, ay, az, aA, aB, aC, Z, aD, b int32
	var aa, aE, aF, B, C, aG, ab, D, ac, o, p, aH, ad, aI, aJ, ae int32
	var E, af, F, q, aK, j, aL, aM, aN, ag, aO, ah, aP, ai, aj, r int32
	var aQ, aR, ak, G, aS, H, aT, f, al, am, an, aU, I, ao, aV, s int32
	var aW, ap, aX, aY int32
	var aZ int64
	_ = aE
	aq = m.G0
	c = aq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + as
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 7 {
		goto m
	}
	O = k
n:
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	h = J
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if P != 4 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aL&4 != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+(aP|j)<<2)))
	if ai != -1 {
		goto r
	}
s:
	G = 0
t:
	if G != 0 {
		f = G
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aS
g:
	Fn10088(m, H)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	f = 25638056
c:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if al&65280 == 0 {
		s = f
		goto h
	}
	if al&255 == 10 {
		goto u
	}
	I = f
v:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV + 1
	s = I
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = l0 + aW
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(ap))) = aZ
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aY + 28
i:
	f = 25638056
	goto c
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa == 0 {
		goto x
	}
	B = aa
y:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(C+(aG|B)<<2)))
	if ab == -1 {
		goto z
	}
	D = ab + C
	ac = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ac == b {
		F = D
		goto j
	}
	o = D
	p = ac
A:
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != B {
		goto e
	}
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad != aI {
		goto e
	}
	aJ = Fn28009(m, p+16, b+16, ad)
	a = m.M
	if aJ == 0 {
		F = o
		goto j
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ae == -1 {
		goto B
	}
	E = ae + C
	af = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if af != b {
		o = E
		p = af
		goto A
	}
	F = E
j:
	q = F
k:
	if q != 0 {
		f = q
		goto c
	}
	Fn10090(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	goto i
l:
	Fn10591(m, Z, J, l1, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	goto w
m:
	if K != 10 {
		Z = k
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = L + 8
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if at != 7 {
		Z = N
		goto l
	}
	O = N
	goto n
C:
	az = Fn10097(m, d, h, c, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	switch az - 4 {
	case 0:
		goto D
	default:
		goto i
	case 2:
		goto E
	}
F:
	goto C
G:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	h = ay + 8
	goto o
H:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < t {
		b = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t <= 47 {
		goto I
	}
J:
	u = e + 16
	v = c + 12
	i = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = base.B2i32(Q == 45)
	R = u + w
	x = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		g = i
		goto a
	}
	S = l - w
	if 10 < S {
		g = i
		goto a
	}
	if base.B2i32(S == 10)&base.B2i32(51 <= x) != 0 {
		g = i
		goto a
	}
	y = x - 48
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	if Q == 45 {
		goto K
	}
	T = 1
L:
	if l != T {
		goto M
	}
	n = y
N:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ax == 45 {
		goto O
	}
	if n < 0 {
		g = i
		goto a
	}
P:
	g = 1
a:
	if g != 0 {
		goto f
	}
	b = e
	goto b
p:
	switch P - 6 {
	case 0:
		goto H
	default:
		goto F
	case 4:
		goto G
	}
I:
	if t != 45 {
		b = e
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((av-58)&255) < 246 {
		b = e
		goto b
	}
	goto J
K:
	T = 2
	goto L
M:
	U = w ^ -1 + l
	V = y
	z = R + 1
Q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	W = (aw - 48) & 255
	if 9 < uint32(W) {
		g = i
		goto a
	}
	A = V*10 + W
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	X = 1
	Y = U - X
	if Y != 0 {
		U = Y
		V = A
		z = z + X
		goto Q
	}
	n = A
	goto N
O:
	if n-1 < 0 {
		g = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - n
	goto P
D:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC
	goto f
E:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	b = aB
	goto b
d:
	return 0
x:
	aE = Fn11774(m, b)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aF
	goto y
z:
	q = 0
	goto k
B:
	q = 0
	goto k
q:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aM) <= uint32(j) {
		H = j
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = aN + j<<4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if aO == 0 {
		H = j
		goto g
	}
	f = ag
	goto c
r:
	aj = ai
R:
	r = aj + ah
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aQ != j {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aR == 0 {
		G = r
		goto t
	}
S:
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ak != -1 {
		aj = ak
		goto R
	}
	goto s
u:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = am + 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	if aU == 0 {
		s = an
		goto h
	}
	I = an
	goto v
}
func Fn10759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, d, P, e, Q, R, r, s, S, t, u, T, U, V, v, b int32
	var W, X, h, Y, w, Z, x, aa, ab, ac, i, y, ad, z, ae, af int32
	var ag, j, ah, A, ai, B, aj, ak, al, am, c, C, an, f, ao, D int32
	var E, k, l, F, n, G, H, o, ap, aq, ar, p, as, I, at, J int32
	var au, av, aw, ax, ay, az, aA, K, aB, q, aC, L, aD, N, aE, aF int32
	var aG, g int32
	O = m.G0
	d = O - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q != 8 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if z == 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if c == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C&1 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == ao {
		goto c
	}
	if C&4 == 0 {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11581(m, c, ap, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if as == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	J = at - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ax
d:
	m.G0 = d + 32
	return g
k:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r == 10 {
		goto o
	}
	t = e
	u = r
p:
	switch u&255 - 2 {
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
		v = 8710982
	}
F:
	b = v
a:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn11880(m, 8679860, d+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Y == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ac
	goto d
D:
	v = 8705109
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
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b = V + 16
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	u = S
	goto p
b:
	return 0
l:
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	Fn11878(m, 0, 9034659, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ah == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
g:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = am
	goto d
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = m.T0[z].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	K = l0 + ay
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(K))) = az
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aC == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aD - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aG + 28
	goto d
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != 0 {
		goto G
	}
	E = c
H:
	k = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if k != 0 {
		goto I
	}
J:
	if f == 0 {
		goto K
	}
	n = f
L:
	G = base.B2i32(k == n)
	if G == 0 {
		goto M
	}
i:
	o = G
j:
	if o != 0 {
		goto c
	}
	goto n
G:
	E = D
	goto H
I:
	l = k
N:
	if f == l {
		goto O
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F != 0 {
		l = F
		goto N
	}
	goto J
O:
	o = 1
	goto j
K:
	o = 0
	goto j
M:
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if H != 0 {
		n = H
		goto L
	}
	goto i
	goto i
}
func Fn10785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, N, O, P, b, Q, R, u, S, T, k, v, w, U, V, W int32
	var X, c, Y, Z, aa, ab, ac, ad, ae, af, ag, x, ah, l, ai, aj int32
	var y, ak, d, al, am, z, A, f, an, B, ao, n, o, C, D, E int32
	var g, F, h, G, ap, p, i, j, aq, H, ar, as, I, J, K, q int32
	var at, r, au, av, e, L, aw, ax, ay, s, az int32
	t = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = Q + R
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if b == S {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if w != 0 {
		goto j
	}
	W = Fn11584(m, b, v, k+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = W
k:
	if c == 0 {
		goto l
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ac&12 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if ae&2 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = af + ag
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = b
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		d = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto m
	}
	y = l
n:
	if y != 0 {
		d = c
		goto b
	}
	Fn10117(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = c
b:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&16 != 0 {
		p = b
		i = t
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if am != 8 {
		goto f
	}
	z = 776
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if b == f {
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if an&1 != 0 {
		goto p
	}
	E = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(g == b)
	if g == b {
		h = F
		goto c
	}
	if g != 0 {
		E = g
		goto q
	}
	h = F
c:
	G = h
r:
	if G == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = ap
	i = z
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+44))
	H = j + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ar != 1 {
		goto s
	}
	K = H
t:
	q = K << 4
	at = *(*int32)(unsafe.Add(a, _consts[74]))
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(at-r) < uint32(q) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = r + q
	e = r
	L = i
v:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	s = l1 + 28
g:
	az = m.G0
	m.G0 = az + 32
	return s
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(u+4)))
	d = T
	goto b
j:
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		c = U
		goto k
	}
a:
	return 0
l:
	Y = *(*int32)(unsafe.Add(a, _consts[48]))
	if Y == 0 {
		goto w
	}
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = ab
	goto g
w:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn10091(m, b, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto x
m:
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+l)))
	y = aj
	goto n
f:
	Fn10092(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = ay
	goto g
o:
	p = A
	i = z
	goto e
p:
	B = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if B == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = ao
	o = B - 1
z:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = base.B2i32(C == b)
	if C == b {
		h = D
		goto c
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto z
	}
	h = D
	goto c
y:
	G = 0
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(d)+60))
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(I) < uint32(j) {
		goto A
	}
	J = j
B:
	K = as + H - J
	goto t
A:
	J = I
	goto B
u:
	au = Fn10060(m, q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	L = i | 262144
	goto v
}
func Fn10819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, G, b, H, I, J, K, L, q, c, r, s, N, i, t, u int32
	var f, O, g, j, v, k, P, Q, w, x, R, S, T, U, V, W int32
	var X, Y, Z, aa, y, l, ab, z, A, h, ac, B, C, D, E, n int32
	var ad, o, ae, af, d, F, ag, p int32
	e = 0
	G = m.G0
	b = G - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = Fn9632(m, H, e, e, e, b+12, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	Fn11880(m, 8579592, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Y
b:
	m.G0 = b + 32
	return p
c:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ag
	p = l1 + 28
	goto b
d:
	n = E << 4
	ad = *(*int32)(unsafe.Add(a, _consts[74]))
	o = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(ad-o) < uint32(n) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = o + n
	d = o
	F = g
	goto c
e:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+60))
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) < uint32(h) {
		goto j
	}
	C = h
k:
	D = h
	E = ac + A - C
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	z = l + ab + 3
	if y&255 == 1 {
		D = l
		E = z
		goto d
	}
	A = z
	h = l
	goto e
l:
	Fn10117(m, c)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		y = aa
		goto f
	}
a:
	return 0
h:
	K = *(*int32)(unsafe.Add(a, _consts[48]))
	if K != 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&4194304 != 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	g = 35652360
	j = f
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if v != 2 {
		y = v
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto p
	}
	w = k
q:
	if w == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = x + R + 3
	h = x
	goto e
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = L
	goto b
n:
	s = c - 48
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		goto r
	}
	t = 37748736
s:
	if i != 0 {
		goto t
	}
	u = q
u:
	g = r&8388608 | t
	j = u
	goto g
r:
	t = 37749512
	goto s
t:
	u = i
	goto u
o:
	g = 33554432
	j = q
	goto g
p:
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+k)))
	w = Q
	goto q
j:
	C = B
	goto k
i:
	ae = Fn10060(m, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
	F = g | 262144
	goto c
}
func Fn10902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, C, D, E, l, F, G, H, f, I, J, g, K, c, n, o int32
	var L, p, N, O, P, Q, e, R, S, q, T, b, U, h, V, r int32
	var W, s, X, Y, Z, i, aa, t, ab, u, ac, ad, ae, af, v, ag int32
	var w, ah, ai, x, y, aj, ak, al, z, A, am, B, an, ao, j, d int32
	var ap int32
	_, _ = ah, ak
	k = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F != 8 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if I == 6 {
		goto j
	}
	g = Fn11650(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		b = k
		goto b
	}
	c = g
	n = g
k:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = L & 1
	N = *(*int32)(unsafe.Add(a, uint32(o)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+40))
	P = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, n, p, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P ^ p
	if c == 0 {
		b = e
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		b = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	q = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		b = e
		goto b
	}
	Fn9443(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = e
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if V == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	s = W - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if aa == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ab - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(a, _consts[48]))
	if ae != 0 {
		goto l
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 18 {
		goto m
	}
	if b != 0 {
		goto n
	}
	ah = 25493620
	ai = *(*int32)(unsafe.Add(a, _consts[76]))
	x = ai - 1
	*(*int32)(unsafe.Add(a, _consts[76])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto o
	}
p:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if aj == 1 {
		B = y
		goto f
	}
	j = y
g:
	d = j
c:
	ap = m.G0
	m.G0 = ap + 32
	return d
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = G & 1
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	n = J
	goto k
a:
	return 0
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = af
	goto c
f:
	an = Fn10127(m, l0, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = an
	goto g
q:
	if b == 0 {
		goto r
	}
	ak = 25493620
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	z = al - 1
	*(*int32)(unsafe.Add(a, _consts[76])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto s
	}
t:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if am != 1 {
		j = A
		goto g
	}
	B = A
	goto f
m:
	if v == 34 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto u
	}
	w = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = w
	d = l1 + 28
	goto c
u:
	w = 3
	goto v
n:
	d = l1 + 56
	goto c
o:
	*(*int32)(unsafe.Add(a, _consts[76])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
r:
	d = l1 + 56
	goto c
s:
	*(*int32)(unsafe.Add(a, _consts[76])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto t
}
func Fn11167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, Q, f, s, t, u, R, j, S, c, d, T, U, V, v, W int32
	var X, Y, k, Z, w, aa, x, y, ab, z, A, g, ac, ad, B, l int32
	var e, C, D, E, ae, n, F, af, h, ag, G, ah, ai, o, aj, H int32
	var ak, I, J, al, K, am, an, p, ao, L, ap, N, aq, ar, as, q int32
	var at, O, au, P, i, av, aw, ax, r int32
	var ay int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + Q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if s != 7 {
		goto i
	}
	j = f
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if S == 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10587(m, j, b, 1, l1, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aa - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x == 0 {
		i = k
		goto c
	}
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = ax
e:
	return r + 28
c:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10088(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if at == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	P = au - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto a
	}
	i = q
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al == 1 {
		goto l
	}
	K = 0
m:
	Fn10591(m, J, b+K, l1, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ao == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ap - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto a
	}
	i = p
	goto c
i:
	if s != 10 {
		J = f
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = t + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if R != 7 {
		J = u
		goto f
	}
	j = u
	goto j
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C&65280 == 0 {
		h = e
		goto h
	}
	if C&255 == 10 {
		goto n
	}
	n = e
o:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
	h = n
h:
	ay = *(*int64)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(G))) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aj == 0 {
		r = l1
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ak - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I == 0 {
		i = o
		goto c
	}
	r = l1
	goto e
p:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y+(ab|c)<<2)))
	if z != -1 {
		goto q
	}
r:
	l = 0
s:
	if l == 0 {
		goto d
	}
	e = l
	goto g
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T&4 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(U) <= uint32(c) {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = V + c<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if W != 0 {
		e = v
		goto g
	}
	goto d
b:
	return 0
q:
	A = z
t:
	g = A + y
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ac != c {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ad == 0 {
		l = g
		goto s
	}
u:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != -1 {
		A = B
		goto t
	}
	goto r
n:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	E = D + 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ae == 0 {
		h = E
		goto h
	}
	n = E
	goto o
l:
	K = 16
	goto m
}
func Fn11398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, c, A, f, g, B, j, C, D, E, k, F, G, l, n int32
	var o, H, I, J, b, K, L, h, p, N, O, P, Q, R, S, e int32
	var T, q, U, V, W, X, r, d, s, Y, t, u, Z, aa, i, v int32
	var ab, w, x int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	c = Fn11655(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G&64 != 0 {
		goto f
	}
	l = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H != 6 {
		goto h
	}
	b = n
i:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	h = L + o
	p = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 1 {
		goto c
	}
	if p&1 != 0 {
		goto j
	}
	R = Fn9495(m, b, 1, h, 24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T & -513
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = ab + 1
	if w != 0 {
		goto l
	}
m:
	return
a:
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn9441(m, f&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	j = g + 16
	if f != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	k = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	base.MemoryCopy(m, j, c+16, f)
	goto o
f:
	l = 6
	goto g
h:
	Fn11647(m, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = J
	goto i
c:
	q = h&-8 + 24
	if p&1 != 0 {
		goto p
	}
	W = Fn9490(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 22
	d = W
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	s = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = Y + s
	if t != 0 {
		goto r
	}
s:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		i = d
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa - 1
	i = d
	goto d
j:
	P = Fn9496(m, b, 1, h, 24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
	goto k
p:
	U = Fn9441(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 150
	d = U
	goto q
r:
	u = 16
	base.MemoryCopy(m, d+u, b+u, t)
	goto s
l:
	x = 16
	base.MemoryCopy(m, i+o+x, v+x, w)
	goto m
}
func Fn11412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, d, s, t, c, b, u, v, w, x, i, y, z, A, B, C int32
	var D, e, E, F, j, k, l, G, H, I, g, J, n, K, L, N int32
	var O, P, Q, R, S, f, T, U, V, W, o, X, Y, Z, aa, h int32
	var p, ab, ac, ad, ae, af, q, ag int32
	var ah, ai int64
	_ = ae
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[79]))
	c = l0
f:
	b = Fn9441(m, 44)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c+32))))
	x = *(*int32)(unsafe.Add(a, _consts[80]))
	i = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, w, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+37)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	ah = *(*int64)(unsafe.Add(a, uint32(c+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ai
	A = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	C = Fn11291(m, t, i, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn11866(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 0 {
		goto h
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R != H {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 == 0 {
		goto j
	}
k:
	V = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
b:
	q = c + 36
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag != 0 {
		c = q
		goto f
	}
d:
	m.G0 = d + 16
	return
a:
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	j = F - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	Fn28045(m, e)
	a = m.M
c:
	Fn28045(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if l2 == 2 {
		goto l
	}
	k = 25642244
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[82])) = l
	Fn11326(m, l, 8495, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
l:
	k = 25638664
	goto m
e:
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o != 0 {
		goto n
	}
	h = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, h, ab, ac, ad, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, K, L, N, O, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
	goto k
n:
	X = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Y = *(*int32)(unsafe.Add(a, _consts[80]))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, o, X, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
	goto o
}
func Fn11688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, x, V, W, l, X, Y, y, z, A, B, Z, C, D, g int32
	var n, E, F, aa, o, ab, ac, h, G, p, H, I, ad, q, d, e int32
	var ae, J, af, c, f, i, ag, r, s, t, u, K, L, N, v, O int32
	var j, k, P, ah, Q, ai, R, w int32
	var S, T float64
	U = m.G0
	b = U - 32
	m.G0 = b
	x = l1 + 16
	V = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < V {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = 0
	X = Fn11638(m, x, W, b+16, b+8, l, l, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch X - 4 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
f:
	if uint32(l0) <= 9 {
		goto i
	}
	C = b + 31
	if l0 < 0 {
		goto j
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ac)
	h = l0
	G = C
k:
	p = G - 1
	H = 10
	I = base.I32_div_u_s(h, H)
	ad = h - I*H | 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ad)
	if 9 < uint32(h) {
		h = I
		G = p
		goto k
	}
	q = p
l:
	d = C - q
	e = Fn9490(m, d&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	J = e + 16
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 534
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(d+J))) = uint8(af)
	c = e
	f = d
o:
	if c == l1 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = base.B2i32(uint32(f) < uint32(i))
	if uint32(f) < uint32(i) {
		goto q
	}
	r = i
r:
	s = 0
	if r == s {
		j = s
		goto c
	}
	t = c + 16
	u = x
	K = r
s:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L == N {
		goto t
	}
	j = L - N
c:
	if j != 0 {
		k = j
		goto d
	}
	k = base.B2i32(uint32(i) < uint32(f)) - ag
d:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P&64 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto b
	}
	if P&128 != 0 {
		goto u
	}
	Fn9443(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	R = 0
	w = base.B2i32(R < k) - base.B2i32(k < R)
e:
	m.G0 = b + 32
	return w
h:
	S = *(*float64)(unsafe.Add(a, uint32(b)+8))
	T = base.F64_convert_i32_s(l0)
	if base.F64_gt(S, T) != 0 {
		goto v
	}
	z = 1
w:
	if base.F64_ne(S, T) != 0 {
		goto x
	}
	A = 0
y:
	w = A
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = base.B2i32(y < l0) - base.B2i32(l0 < y)
	goto e
a:
	return 0
v:
	z = -1
	goto w
x:
	A = z
	goto y
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[83])))
	Z = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c = B
	f = Z
	goto o
j:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	g = D - l0
	n = b + 30
z:
	E = 10
	F = base.I32_div_u_s(g, E)
	aa = g - F*E | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aa)
	o = n - 1
	if 9 < uint32(g) {
		g = F
		n = o
		goto z
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ab)
	q = o
	goto l
m:
	base.MemoryCopy(m, J, q, d)
	goto n
p:
	k = 0
	goto d
q:
	r = f
	goto r
t:
	v = 1
	O = K - v
	if O != 0 {
		t = t + v
		u = u + v
		K = O
		goto s
	}
	j = s
	goto c
u:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn11797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, aa, ab, z, A, B, C, ac, ad, D int64
	var E, h, F, c, G, H, l, I, n, o, ae, J, i, K, j, p int32
	var L, N, af, ag, q, r, ah, O, P, d, e, b, Q, f, R, S int32
	var T, k, s, U, V, W, X, ai, t, u, aj, Y, Z, v, g int32
	w = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E < h {
		g = 0
		goto a
	}
	F = 1
	c = h - F
	G = c << 2
	H = l0 + G
	l = 20
	I = *(*int32)(unsafe.Add(a, uint32(H+l)))
	n = l1 + l
	o = n + G
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	J = ae + F
	i = base.I32_div_u_s(I, J)
	K = l0 + l
	if uint32(I) < uint32(J) {
		e = E
		b = c
		goto b
	}
	j = K
	p = n
	x = w
	y = w
f:
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	z = ab*base.I64_extend_i32_u(i) + y
	A = aa - (x + z&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(A)
	L = 4
	B = 32
	N = p + L
	if uint32(N) <= uint32(o) {
		j = j + L
		p = N
		x = int64(uint64(A)>>(uint(B)%64)) & 1
		y = int64(uint64(z) >> (uint(B) % 64))
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(H+20)))
	if af != 0 {
		goto g
	}
	if h < 3 {
		goto h
	}
	q = c
	r = h<<2 + 16
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+r-4)))
	if ah != 0 {
		d = q
		goto c
	}
	O = q - 1
	P = r - 4
	if 24 < P {
		q = O
		r = P
		goto i
	}
	d = O
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	e = d
	b = d
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q == e {
		goto j
	}
	if e < Q {
		g = i
		goto a
	}
d:
	k = K
	C = 0
	s = n
k:
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	D = ac - (C + ad)
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(D)
	U = 4
	V = s + U
	if uint32(V) <= uint32(o) {
		k = k + U
		C = int64(uint64(D)>>32) & 1
		s = V
		goto k
	}
	W = i + 1
	X = b << 2
	ai = *(*int32)(unsafe.Add(a, uint32(l0+X+20)))
	if ai != 0 {
		g = W
		goto a
	}
	if b < 2 {
		v = b
		goto e
	}
	t = X + 20
	u = b
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+t-4)))
	if aj != 0 {
		v = u
		goto e
	}
	Y = u - 1
	Z = t - 4
	if 24 < Z {
		t = Z
		u = Y
		goto l
	}
	v = Y
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	g = W
a:
	return g
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = ag
	b = c
	goto b
h:
	d = c
	goto c
j:
	f = e<<2 + 16
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	S = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	if R != S {
		goto n
	}
	T = 4
	if 24 < f+T {
		f = f - T
		goto m
	}
	goto d
n:
	if uint32(S) <= uint32(R) {
		goto d
	}
	g = i
	goto a
}
func Fn12258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var p, q, w, x, L, r, a, b, g, N, y, O, z, A, i, B int32
	var C, s, t, j, D, h, k, E, P, F, Q, G, R, S, H, I int32
	var l, u, n, v, d, e, f, J, K, o int32
	_ = O
	p = -1
	if l1 == 0 {
		o = p
		goto b
	}
	if l2 == 0 {
		o = p
		goto b
	}
	if l4 == 0 {
		o = p
		goto b
	}
	if l3 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(c, uint32(l4)))
	if w <= 0 {
		n = l1
		v = l3
		goto c
	}
	x = w + l3
	L = *(*int32)(unsafe.Add(c, uint32(l2)))
	r = l1 + L&-2
	a = l1
	b = l3
e:
	g = int32(*(*int8)(unsafe.Add(c, uint32(b))))
	if 0 <= g {
		goto f
	}
	y = g & 255
	if uint32(g) <= 4294967263 {
		goto g
	}
	O = base.B2i32(uint32(g) < 4294967280)
	if uint32(g) < 4294967280 {
		goto h
	}
	z = 65536
i:
	if uint32(g) < 4294967280 {
		goto j
	}
	A = 4
k:
	i = A
	B = z
	C = y & 15
l:
	if x-b < i {
		n = a
		v = b
		goto c
	}
	s = C
	t = 1
m:
	j = -2
	D = int32(*(*uint8)(unsafe.Add(c, uint32(t+b))))
	if D&192 != 128 {
		d = a
		e = b
		f = j
		goto a
	}
	h = s << 6
	k = h | D&63
	E = t + 1
	if i != E {
		s = k
		t = E
		goto m
	}
	if uint32(k) < uint32(B) {
		d = a
		e = b
		f = j
		goto a
	}
	if 1114111 < uint32(h) {
		d = a
		e = b
		f = j
		goto a
	}
	if s&67108832 == 864 {
		d = a
		e = b
		f = j
		goto a
	}
	if uint32(h) <= 65535 {
		goto n
	}
	if r-a < 4 {
		goto o
	}
	F = k - 65536
	Q = int32(uint32(F) >> 10)
	*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(Q)
	G = 3
	R = int32(uint32(h)>>8)&G | 220
	*(*uint8)(unsafe.Add(c, uint32(a)+2)) = uint8(R)
	S = int32(uint32(F)>>18) | 216
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(S)
	H = 4
	I = G
p:
	*(*uint8)(unsafe.Add(c, uint32(I+a))) = uint8(k)
	l = b + i
	u = a + H
q:
	if uint32(l) < uint32(x) {
		a = u
		b = l
		goto e
	}
	n = u
	v = l
c:
	d = n
	e = v
	f = n - l1
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = d - l1
	J = f
	K = e - l3
r:
	*(*int32)(unsafe.Add(c, uint32(l4))) = K
	o = J
b:
	return o
d:
	q = 0
	*(*int32)(unsafe.Add(c, uint32(l2))) = q
	J = q
	K = q
	goto r
f:
	if !(uint32(r) <= uint32(a)) {
		*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(g)
		N = 0
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(N)
		l = b + 1
		u = a + 2
		goto q
	}
	d = a
	e = b
	f = -3
	goto a
g:
	if !(uint32(g) < 4294967234) {
		i = 2
		B = 128
		C = y & 31
		goto l
	}
	d = a
	e = b
	f = -2
	goto a
h:
	z = 2048
	goto i
j:
	A = 3
	goto k
n:
	if !(uint32(r) <= uint32(a)) {
		P = int32(uint32(h) >> 8)
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(P)
		H = 2
		I = 1
		goto p
	}
	d = a
	e = b
	f = -3
	goto a
o:
	d = a
	e = b
	f = -3
	goto a
}
func Fn12269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, p, q, d, r, s, e, t, u, f, v, w, g, x, y, h int32
	var z, A, B, i, C, D, j, E, F, k, G, H, l, I, J, n int32
	var K, L, N, O, P, Q, R, S, T int32
	var b, c int64
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[84]))
	if q != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[88])) = 3
	*(*int32)(unsafe.Add(a, _consts[84])) = 2
	*(*int32)(unsafe.Add(a, _consts[89])) = l3
	if l4 != 0 {
		goto f
	}
g:
	if l0 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[90]))
	if O != 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
b:
	T = m.G0
	m.G0 = T + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, _consts[85]))
	if d != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, _consts[87]))
	if e != 0 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, _consts[91]))
	if f != 0 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, _consts[92]))
	if g != 0 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, _consts[93]))
	if h != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	b = 0
	*(*int64)(unsafe.Add(a, _consts[95])) = b
	*(*int64)(unsafe.Add(a, _consts[93])) = b
	*(*int64)(unsafe.Add(a, _consts[91])) = b
	*(*int64)(unsafe.Add(a, _consts[87])) = b
	*(*int64)(unsafe.Add(a, _consts[85])) = b
	*(*int64)(unsafe.Add(a, _consts[89])) = b
	goto e
k:
	r = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto l
	}
a:
	return
m:
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[t].(func(*base.Module, int32))(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto n
o:
	v = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
q:
	x = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[x].(func(*base.Module, int32))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto r
s:
	z = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[z].(func(*base.Module, int32))(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto t
f:
	B = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if B != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3
	goto g
u:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if i != 0 {
		goto w
	}
x:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if j != 0 {
		goto y
	}
z:
	k = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if k != 0 {
		goto A
	}
B:
	l = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if l != 0 {
		goto C
	}
D:
	n = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if n != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l4)+48)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l4)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c
	goto v
w:
	C = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[C].(func(*base.Module, int32))(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto x
y:
	E = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[E].(func(*base.Module, int32))(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto z
A:
	G = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[G].(func(*base.Module, int32))(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto B
C:
	I = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[I].(func(*base.Module, int32))(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto D
E:
	K = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[K].(func(*base.Module, int32))(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto F
h:
	m.T0[l0].(func(*base.Module, int32, int32))(m, l2, 25697500)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	P = *(*int32)(unsafe.Add(a, _consts[96]))
	Q = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[Q].(func(*base.Module, int32, int32))(m, P, 25697500)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
j:
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, l2, 9303199, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12285(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, G, H, b, I, J, K, g, L, k, q, c, l, N, d int32
	var O, n, r, f, s, P, t, u, h, Q, R, S, v, e, w, x int32
	var o, T, y, z, i, U, j, V, A, W, B, C, X, Y, Z, p int32
	var aa int32
	var D, ab, ac int64
	_, _ = J, K
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto f
	}
	Fn12462(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[97]))
	b = m.T0[H].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	p = 0
b:
	aa = m.G0
	m.G0 = aa + 32
	return p
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	p = b
	goto b
d:
	e = v
	w = 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != 0 {
		goto j
	}
k:
	A = e + 20
	if uint32(s) <= uint32(A) {
		goto l
	}
	B = A
m:
	C = w + 1
	if C != n {
		e = B
		w = C
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[Y].(func(*base.Module, int32))(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
g:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	J = 25697496
	K = 25697492
	g = *(*int32)(unsafe.Add(a, _consts[98]))
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	k = g ^ L
	*(*int32)(unsafe.Add(a, _consts[99])) = base.I32_rotl(k, int32(13))
	q = 9
	*(*int32)(unsafe.Add(a, _consts[98])) = k<<(uint(q)%32) ^ base.I32_rotl(g, int32(26)) ^ k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (g*-957401248 | int32(uint32(g*-1640531525)>>27)) * 5
	if l0 < q {
		goto n
	}
	c = 16
o:
	if uint32(c) < uint32(l0) {
		goto p
	}
q:
	if 214748364 < uint32(c) {
		goto e
	}
	l = c * 20
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	d = m.T0[N].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if l != 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto c
	}
	r = 20
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	s = f + n*r
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P == 0 {
		goto t
	}
	t = f
u:
	u = t + 20
	if uint32(u) < uint32(s) {
		goto v
	}
	h = f
w:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q != 0 {
		t = h
		goto u
	}
	v = h
	goto d
n:
	p = b
	goto b
p:
	if 0 <= c {
		c = c << 1
		goto o
	}
	goto q
e:
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[R].(func(*base.Module, int32))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
r:
	base.MemoryFill(m, d, int32(0), l)
	goto s
t:
	v = f
	goto d
v:
	h = u
	goto w
j:
	o = d + x&(c-1)*20
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if T != 0 {
		goto x
	}
	j = o
y:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ac
	goto k
x:
	y = o
z:
	z = y + 20
	if uint32(z) < uint32(d+c*r) {
		goto A
	}
	i = d
B:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U != 0 {
		y = i
		goto z
	}
	j = i
	goto y
A:
	i = z
	goto B
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	B = W
	goto m
}
func Fn12401(m *base.Module, l0 int32) {
	b := m.M
	var A, f, h, B, p, q, C, D, k, l, r, c, d, i, e, s int32
	var t, u, E, F, n, G, v, H, I, w, J, o, K, L, x, a int32
	var g, N, j, O, P, y, z int32
	_ = C
	A = m.G0
	f = A - 16
	m.G0 = f
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if h == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+20))
	p = *(*int32)(unsafe.Add(b, uint32(h)+16))
	q = B - p
	if uint32(q) <= 249 {
		goto f
	}
	c = h
	d = p
	i = q
g:
	e = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	s = e & 255
	if 0 <= e {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = I + 1
	if uint32(i) < 2 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if w&192 != 128 {
		goto b
	}
	if uint32(e) <= 4294967263 {
		goto i
	}
	if i == 2 {
		goto b
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(d)+2)))
	if -65 < J {
		goto b
	}
	o = s<<8 | w
	if uint32(e) <= 4294967279 {
		goto j
	}
	if uint32(i) < 4 {
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(d)+3)))
	if -65 < K {
		goto b
	}
	if uint32(o-62608) < 4294966272 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + 4
c:
	m.G0 = f + 16
	return
f:
	C = Fn12398(m, l0)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(b, uint32(k)+16))
	r = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if uint32(r) <= uint32(l) {
		goto c
	}
	c = k
	d = l
	i = r - l
	goto g
d:
	return
h:
	t = d + 1
	switch s - 10 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = t
	H = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = H + 1
	goto c
l:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	n = 1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = n
	G = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = G + n
	if F == 10 {
		goto m
	}
	v = n
n:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + v
	goto c
k:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = t
	u = 1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = u
	E = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = E + u
	goto c
m:
	v = 2
	goto n
b:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if L&32 == 0 {
		goto o
	}
	y = c
	z = d
p:
	*(*int32)(unsafe.Add(b, uint32(y)+16)) = z + 1
	goto c
i:
	if uint32(e) < 4294967234 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + 2
	goto c
j:
	if uint32(o) < 57504 {
		goto b
	}
	if base.B2i32(uint32(e) <= 4294967277)&base.B2i32(60831 < uint32(o)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d + 3
	goto c
o:
	switch int32(80) {
	case 0:
		goto q
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		x = 8783152
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 17:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	case 20:
		goto B
	case 22:
		goto C
	case 23:
		goto D
	case 24:
		goto E
	case 31:
		goto F
	case 32:
		goto G
	case 33:
		goto H
	case 35, 36:
		goto I
	case 37:
		goto J
	case 38:
		goto K
	case 42:
		goto L
	case 43:
		goto M
	case 45:
		goto N
	case 47:
		goto O
	case 48:
		goto P
	case 49:
		goto Q
	case 50:
		goto R
	case 51:
		goto S
	case 53:
		goto T
	case 54:
		goto U
	case 55:
		goto V
	case 56:
		goto W
	case 58:
		goto X
	case 59:
		goto Y
	case 60:
		goto Z
	case 61:
		goto aa
	case 63:
		goto ab
	case 66:
		goto ac
	case 68:
		goto ad
	case 69:
		goto ae
	case 70:
		goto af
	case 72:
		goto ag
	case 73:
		goto ah
	case 74:
		goto ai
	case 77:
		goto aj
	case 78:
		goto ak
	case 79:
		goto al
	case 80:
		goto am
	case 81:
		goto an
	case 82:
		goto ao
	case 83:
		goto ap
	case 84:
		goto aq
	case 85:
		goto ar
	case 87:
		goto as
	case 88:
		goto at
	case 91:
		goto au
	case 94:
		goto av
	case 95:
		goto aw
	case 109:
		goto ax
	case 113:
		goto ay
	case 114:
		goto e
	case 115:
		goto az
	case 116:
		goto aA
	case 117:
		goto aB
	default:
	}
	switch int32(-1419) {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	case 8:
		goto aK
	case 9:
		goto aL
	case 10:
		goto aM
	case 11:
		goto aN
	case 12:
		goto aO
	case 13:
		goto aP
	case 14:
		goto aQ
	case 15:
		goto e
	case 16:
		goto aR
	case 17:
		goto aS
	case 18:
		goto aT
	case 19:
		goto aU
	case 20:
		goto aV
	case 21:
		goto aW
	case 22:
		goto aX
	case 23:
		goto aY
	case 24:
		goto aZ
	case 25:
		goto a0
	case 26:
		goto a1
	case 27:
		goto a2
	case 28:
		goto a3
	case 29:
		goto a4
	case 30:
		goto a5
	case 31:
		goto a6
	case 32:
		goto a7
	case 33:
		goto a8
	case 34:
		goto a9
	case 35:
		goto ba
	case 36:
		goto bb
	case 37:
		goto bc
	case 38:
		goto bd
	case 39:
		goto be
	case 40:
		goto bf
	case 41:
		goto bg
	case 42:
		goto bh
	case 43:
		goto bi
	case 44:
		goto bj
	case 45:
		goto bk
	case 46:
		goto bl
	case 47:
		goto bm
	case 48:
		goto bn
	case 49:
		goto bo
	case 50:
		goto bp
	case 51:
		goto bq
	case 52:
		goto br
	case 53:
		goto bs
	case 54:
		goto bt
	case 55:
		goto bu
	case 56:
		goto bv
	case 57:
		goto bw
	default:
	}
r:
	x = 8849150
u:
	a = x
a:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(f))) = a
	Fn12393(m, l0, 8, 81, 3, g, g, g, g, 9315432, f)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	O = *(*int32)(unsafe.Add(b, uint32(j)+52))
	*(*int32)(unsafe.Add(b, uint32(j)+52)) = O | 32
	P = *(*int32)(unsafe.Add(b, uint32(j)+16))
	y = j
	z = P
	goto p
bw:
	a = 8705372
	goto a
bv:
	a = 8403390
	goto a
bu:
	a = 8797792
	goto a
bt:
	a = 8797866
	goto a
bs:
	a = 8720747
	goto a
br:
	a = 8914424
	goto a
bq:
	a = 8908609
	goto a
bp:
	a = 8484656
	goto a
bo:
	a = 8591578
	goto a
bn:
	a = 8711045
	goto a
bm:
	a = 8436836
	goto a
bl:
	a = 8591656
	goto a
bk:
	a = 8591383
	goto a
bj:
	a = 8589915
	goto a
bi:
	a = 8392765
	goto a
bh:
	a = 8722360
	goto a
bg:
	a = 8438022
	goto a
bf:
	a = 8511833
	goto a
be:
	a = 8723254
	goto a
bd:
	a = 8698931
	goto a
bc:
	a = 8844622
	goto a
bb:
	a = 8817127
	goto a
ba:
	a = 8899119
	goto a
a9:
	a = 8510796
	goto a
a8:
	a = 8660561
	goto a
a7:
	a = 8903238
	goto a
a6:
	a = 8391061
	goto a
a5:
	a = 8396221
	goto a
a4:
	a = 8905222
	goto a
a3:
	a = 8873814
	goto a
a2:
	a = 8875556
	goto a
a1:
	a = 8839939
	goto a
a0:
	a = 8589450
	goto a
aZ:
	a = 8395835
	goto a
aY:
	a = 8873838
	goto a
aX:
	a = 8698858
	goto a
aW:
	a = 8751694
	goto a
aV:
	a = 8736943
	goto a
aU:
	a = 8533830
	goto a
aT:
	a = 8547924
	goto a
aS:
	a = 8396347
	goto a
aR:
	a = 8589069
	goto a
aQ:
	a = 8712721
	goto a
aP:
	a = 8510709
	goto a
aO:
	a = 8845017
	goto a
aN:
	a = 8510917
	goto a
aM:
	a = 8501176
	goto a
aL:
	a = 8590756
	goto a
aK:
	a = 8935961
	goto a
aJ:
	a = 8543838
	goto a
aI:
	a = 8929153
	goto a
aH:
	a = 8394606
	goto a
aG:
	a = 8849449
	goto a
aF:
	a = 8583321
	goto a
aE:
	a = 8839376
	goto a
aD:
	a = 8931064
	goto a
aC:
	a = 8592838
	goto a
x:
	a = 8602389
	goto a
F:
	a = 8763428
	goto a
aA:
	a = 8392796
	goto a
az:
	a = 8552143
	goto a
e:
	a = 8464349
	goto a
ay:
	a = 8936248
	goto a
am:
	a = 8763089
	goto a
ax:
	a = 8751793
	goto a
aw:
	a = 8670256
	goto a
ar:
	a = 8721832
	goto a
aq:
	a = 8937337
	goto a
t:
	a = 8464831
	goto a
s:
	a = 8391081
	goto a
aj:
	a = 9266922
	goto a
ak:
	a = 8827326
	goto a
G:
	a = 9287843
	goto a
H:
	a = 9272893
	goto a
ai:
	a = 9270200
	goto a
ah:
	a = 8881637
	goto a
Z:
	a = 8908880
	goto a
C:
	a = 9270217
	goto a
an:
	a = 8818044
	goto a
W:
	a = 8908325
	goto a
V:
	a = 8918549
	goto a
X:
	a = 8916617
	goto a
av:
	a = 8907959
	goto a
Y:
	a = 8481290
	goto a
aB:
	a = 8481430
	goto a
ao:
	a = 8908250
	goto a
ag:
	a = 9270187
	goto a
B:
	a = 8481369
	goto a
U:
	a = 8908404
	goto a
T:
	a = 8908442
	goto a
ad:
	a = 8908287
	goto a
S:
	a = 8908364
	goto a
R:
	a = 8661045
	goto a
ac:
	a = 8661005
	goto a
Q:
	a = 8660963
	goto a
au:
	a = 8896529
	goto a
ap:
	a = 8918363
	goto a
P:
	a = 8661506
	goto a
O:
	a = 8807457
	goto a
ab:
	a = 8827872
	goto a
N:
	a = 8826295
	goto a
al:
	a = 9236958
	goto a
af:
	a = 8753954
	goto a
ae:
	a = 8754105
	goto a
aa:
	a = 8460419
	goto a
M:
	a = 8908507
	goto a
L:
	a = 8908477
	goto a
J:
	a = 8539076
	goto a
K:
	a = 8908583
	goto a
as:
	a = 8481327
	goto a
I:
	a = 8908554
	goto a
at:
	a = 8626875
	goto a
E:
	a = 9270242
	goto a
D:
	a = 8826919
	goto a
A:
	a = 8746451
	goto a
z:
	a = 8746413
	goto a
y:
	a = 8464776
	goto a
q:
	a = 8591181
	goto a
w:
	a = 8784159
	goto a
v:
	a = 8783187
	goto a
}
func Fn12441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var B, b, k, l, n, C, D, E, o, d, F, p, e, G, q, f int32
	var H, r, c, I, J, K, g, L, h, s, N, t, u, O, v, P int32
	var Q, i, R, w, j, S, x, y, z, A, T, U, V, W, X, Y int32
	B = m.G0
	b = B - 80
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	n = Fn12233(m, k, base.B2i32(l == 2), l1, l2, l3, l4, l5, b+76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	switch n {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	switch n - 107 {
	case 0:
		goto f
	default:
	case 10:
		goto g
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	r = 1
	c = 0
	Fn12393(m, l0, r, r, 3, c, c, c, c, 9303039, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	m.G0 = b + 80
	return
c:
	if l4 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = *(*int32)(unsafe.Add(a, uint32(J)+64))
	if K != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < g {
		goto h
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	v = O
j:
	P = Fn12580(m, l4, v, b+72)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto k
	}
	if i == 0 {
		goto l
	}
	x = Fn28022(m, i)
	a = m.M
	y = 0
	if y < x {
		goto m
	}
	z = y
n:
	A = z
o:
	if 2001 <= A {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = Y
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	q = 1
	f = 0
	Fn12393(m, l0, q, 117, q, l1, f, f, f, 9262516, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if E == 0 {
		goto a
	}
	if l == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	p = 1
	e = 0
	Fn12393(m, l0, p, 107, p, l1, e, e, e, 9306505, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
e:
	Fn12391(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto a
	}
b:
	return
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	o = 1
	d = 0
	Fn12393(m, l0, o, 107, o, l1, d, d, d, 9306454, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = L + g<<2 - 4
	s = g + 1
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if t != 0 {
		v = t
		goto j
	}
	u = s - 1
	if 2 <= u {
		h = h - 4
		s = u
		goto r
	}
	goto i
k:
	if P < 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	w = 1
	j = 0
	Fn12393(m, l0, w, 91, w, l4, j, j, j, 9314497, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
s:
	Fn12391(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
l:
	A = 0
	goto o
m:
	z = x
	goto n
p:
	Fn12396(m, l0, 114, 8751897)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12797(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, h, i, K, L, j, N, O, P, D, Q, k, R, S, l int32
	var T, U, V, W, X, n, Y, Z, o, aa, ab, p, ac, ad, q, ae int32
	var af, ag, ah, g, E, ai, aj, r, ak, al, s, am, an, t, ao, ap int32
	var u, aq, F, ar, as, at, v, au, G, H, e, av, c, f, aw, I int32
	var ax, ay, d, az, w, aA, aB, x, aC, aD, y, aE, aF, z, aG, aH int32
	var aI, A, aJ, aK, B, J, aL, aM, aN int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = -1
q:
	i = 0
	if b == i {
		j = i
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if K&3 != 0 {
		j = i
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = L
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(N+512) <= uint32(j) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 3 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
t:
	if h == 5 {
		goto a
	}
	w = 0
	if b == w {
		x = w
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aA&3 != 0 {
		x = w
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aB
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = 0
	if b == y {
		z = y
		goto i
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aE&3 != 0 {
		z = y
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	z = aF
i:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aH = Fn12373(m, aD, z+aG, x-aC, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	A = 0
	if b == A {
		B = A
		goto j
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aJ&3 != 0 {
		B = A
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aK
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = B
	if aH == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aL == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
a:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
c:
	return -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch av - 1 {
	case 0:
		goto v
	default:
		goto a
	case 2:
		goto t
	}
k:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	e = G
	goto d
w:
	r = 0
	if b == r {
		s = r
		goto l
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ak&3 != 0 {
		s = r
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = al
l:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = 0
	if b == t {
		u = t
		goto m
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ao&3 != 0 {
		u = t
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	u = ap
m:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	F = s - am
	ar = Fn12373(m, an, u+aq, F, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	v = at + F
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
	if ar == 0 {
		e = v
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = v
	H = au
	goto k
f:
	n = 0
	if b == n {
		o = n
		goto n
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if Y&3 != 0 {
		o = n
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Z
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(aa+512) <= uint32(o) {
		goto x
	}
	goto w
y:
	if 0 <= D {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	Fn12392(m, U, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = Fn12683(m, P, 4096)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if D != 0 {
		goto y
	}
	k = 0
	if b == k {
		l = k
		goto o
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if R&3 != 0 {
		l = k
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = S
o:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l != T {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto s
b:
	return 0
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 0
	if b == p {
		q = p
		goto p
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ac&3 != 0 {
		q = p
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	q = ad
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	af = Fn12373(m, ab, q+ae, 512, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = ah + 512
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if af != 0 {
		G = g
		H = E
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ai == 0 {
		e = g
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != -1 {
		e = g
		goto d
	}
	goto q
v:
	if uint32(e) < 81 {
		goto a
	}
	c = e - 80
	f = 0
	if b == f {
		d = f
		goto e
	}
	if c == 0 {
		d = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aw&3 != 0 {
		d = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(I) < uint32(c) {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I - c
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + c
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay - c
	d = c
e:
	if d < 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = az - d
	goto a
u:
	return 0
}
func Fn12801(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, e, f, p, j, H, q, r, I, J, s, K, L, k, N, l int32
	var O, P, Q, t, R, S, T, g, U, V, u, d, b, v, n, W int32
	var w, h, x, y, z, A, X, Y, B, o, C, D, Z, E, aa, F int32
	var ab, i, ac, c int32
	G = m.G0
	e = G + -64
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 1 {
		goto f
	}
	u = p
g:
	d = 0
	if u != 2 {
		c = d
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b == 0 {
		c = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if v != 0 {
		goto h
	}
	n = -1
	if b == 0 {
		i = n
		goto d
	}
	if f == 0 {
		i = n
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		i = n
		goto d
	}
	w = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w < h {
		goto i
	}
	o = w
j:
	C = 0
	D = Fn12843(m, o, C, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	F = D>>31 | 1
l:
	Fn12842(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = F
d:
	if i == 1 {
		c = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ac + 1
	c = d
b:
	m.G0 = e - -64
	return c
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if H != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if q != 0 {
		goto m
	}
n:
	I = Fn12641(m, j+108)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(s)+100))
	*(*int32)(unsafe.Add(a, uint32(s)+100)) = I & K
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = V
	goto g
o:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = Fn12464(m, L, r, e, 50)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto p
	}
	P = Fn12641(m, l+108)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(t)+100))
	*(*int32)(unsafe.Add(a, uint32(t)+100)) = P & R
	if k == e {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[S].(func(*base.Module, int32))(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
m:
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != 0 {
		goto o
	}
	goto n
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	c = -1
	goto b
q:
	g = 0
	Fn12269(m, g, g, g, 1, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
p:
	if l == 0 {
		goto q
	}
	Fn12391(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
h:
	if f != v {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	c = d
	goto b
i:
	x = 1
	y = h - x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	A = z + y<<2
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	if h != x {
		goto r
	}
	B = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	o = X
	goto j
r:
	Y = *(*int32)(unsafe.Add(a, uint32(z+h<<2-8)))
	B = Y
	goto s
k:
	E = 0
	Fn12931(m, b, 22, 9357320, E, E)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = -1
	goto l
}
func Fn12927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, O, c, P, t, u, v, b, d, g, h, Q, w, R, p, S int32
	var x, T, l, i, y, j, z, U, A, V, W, B, C, D, X, Y int32
	var Z, q, r, e, E, F, n, G, s, H, o, I, aa, J, ab, ac int32
	var K, L, N, ad, f int32
	k = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if P != 0 {
		f = k
		goto a
	}
	t = l1
	u = k
	v = k
g:
	b = t
	d = u
	g = v
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch l2 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if 2 <= uint32(h-3) {
		goto c
	}
e:
	if d == 0 {
		goto j
	}
	p = g + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p < S {
		goto k
	}
	x = Fn12687(m, d, 4, c+12, 10)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if x == 0 {
		goto l
	}
	l = p
	i = x
f:
	y = 2
	*(*int32)(unsafe.Add(a, uint32(i+g<<(uint(y)%32)))) = b
	*(*int32)(unsafe.Add(a, uint32(i+l<<(uint(y)%32)))) = 0
	r = l
	e = i
m:
	if l1 == b {
		f = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if E != 0 {
		t = E
		u = e
		v = r
		goto g
	}
	F = b
n:
	n = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if n == 0 {
		f = e
		goto a
	}
	if l1 == n {
		f = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if G == 0 {
		F = n
		goto n
	}
	b = G
	d = e
	g = r
	goto d
a:
	m.G0 = c + 16
	return f
o:
	o = 0
	if l0 != 0 {
		goto p
	}
	K = o
	L = o
	N = o
q:
	Fn12269(m, N, K, L, 18, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	f = 0
	goto a
r:
	s = q
s:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = b
	H = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if H != 0 {
		s = H
		goto s
	}
	b = q
	goto d
c:
	if uint32(h-10) <= 9 {
		goto t
	}
u:
	r = g
	e = d
	goto m
i:
	if 8 < uint32(h) {
		goto c
	}
	if int32(1)<<(uint(h)%32)&440 == 0 {
		goto c
	}
	goto e
h:
	if h == 9 {
		goto e
	}
	goto c
l:
	j = 0
	if l0 != 0 {
		goto v
	}
	B = j
	C = j
	D = j
w:
	Fn12269(m, D, C, B, 18, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[Y].(func(*base.Module, int32))(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	f = j
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	Q = *(*int32)(unsafe.Add(a, _consts[97]))
	w = m.T0[Q].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if w == 0 {
		goto o
	}
	l = g + 1
	i = w
	goto f
b:
	return 0
k:
	l = p
	i = d
	goto f
v:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		goto x
	}
	A = j
y:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = W
	C = A
	D = z
	goto w
x:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = U
	goto y
t:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != 0 {
		goto r
	}
	goto u
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto z
	}
	J = o
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = J
	L = ac
	N = I
	goto q
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = aa
	goto A
}
func Fn12931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, l, H, I, e, n, J, K, f, g, L, o, N, p, O, h int32
	var P, q, Q, r, R, S, T, i, s, U, V, c, W, t, u, X int32
	var v, Y, Z, aa, w, x, y, z, A, d, B, ab, ac, ad, b, ae int32
	var af, ag, ah, C, D, j, E, ai, aj, F, G, ak int32
	k = 0
	if l0 == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&8 != 0 {
		goto b
	}
	if l&3 != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if p == 0 {
		goto e
	}
	i = p
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s < U {
		goto g
	}
	c = Fn12687(m, i, 24, l0+52, 8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = 24
	y = c + w*x - x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	z = c
	A = w
	d = y
i:
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab != ac {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == l1 {
		goto b
	}
c:
	b = z + A*24
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l4 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	C = 0
	D = l3
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	F = ai
	G = aj
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ak + 1
b:
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H != 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	f = J
	g = K
q:
	if g|f != 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = L
s:
	Fn12935(m, l0, l1, o, f, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
n:
	Fn12934(m, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto o
	}
a:
	return
p:
	n = 0
	f = n
	g = n
	goto q
r:
	o = g
	goto s
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 34359738368
	O = *(*int32)(unsafe.Add(a, _consts[97]))
	h = m.T0[O].(func(*base.Module, int32) int32)(m, 192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		i = h
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto t
	}
	r = k
u:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, q, r, S, 19, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Q
	goto u
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = i
	A = s
	d = V
	goto i
h:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == t {
		goto v
	}
	v = t
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, u, v, Z, 19, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = X
	goto w
j:
	ae = Fn12689(m, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	ag = Fn12689(m, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 1
	D = ag
	goto k
l:
	E = 0
	F = E
	G = E
	goto m
}
func Fn13018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, aj, A, n, o, B, ak, C, g, c, D, E, F, G, d, H int32
	var al, b, am, I, p, q, J, an, K, h, L, N, r, s, O, ao int32
	var P, i, Q, R, t, u, S, ap, T, j, U, V, v, w, W, aq int32
	var X, k, Y, Z, aa, x, y, ab, ar, ac, l, ad, f, e, as, at int32
	var ae, au, av, af, ag, ah, ai int32
	z = 0
	if l0 == z {
		goto m
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aj == 0 {
		goto n
	}
	A = 8713177
	if l0 == A {
		goto o
	}
	if l0 == 0 {
		goto p
	}
	n = l0
	o = A
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != ak {
		goto r
	}
	C = 1
	if B != 0 {
		n = n + C
		o = o + C
		goto q
	}
	g = 1
d:
	if g == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != -1 {
		goto t
	}
	af = 0
u:
	if l4 != -1 {
		goto v
	}
	ag = 0
w:
	if l5 != -1 {
		goto x
	}
	ah = 0
y:
	ai = av | af | ag | ah | l3
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	if l6 == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai | l6
	return 0
m:
	return -1
n:
	return 0
e:
	return z
o:
	g = 1
	goto d
p:
	g = 0
	goto d
r:
	g = 0
	goto d
s:
	c = l0
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = D - 9
	if int32(1)<<(uint(E)%32)&8388627 != 0 {
		goto z
	}
	F = 0
A:
	if F != 0 {
		goto B
	}
	G = D
	d = 0
C:
	switch G & 255 {
	case 0, 9, 10, 13, 32:
		goto D
	default:
	}
	H = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+d+H))))
	G = al
	d = d + H
	goto C
z:
	F = base.B2i32(uint32(E) <= 23)
	goto A
B:
	c = c + 1
	goto k
D:
	if d == 0 {
		goto e
	}
	b = Fn12688(m, c, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto l
	}
	I = 8672826
	if b == I {
		goto E
	}
	if b == 0 {
		goto F
	}
	p = b
	q = I
G:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if J != an {
		goto H
	}
	K = 1
	if J != 0 {
		p = p + K
		q = q + K
		goto G
	}
	h = 1
f:
	if h != 0 {
		goto I
	}
	N = 8653581
	if b == N {
		goto J
	}
	if b == 0 {
		goto K
	}
	r = b
	s = N
L:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if O != ao {
		goto M
	}
	P = 1
	if O != 0 {
		r = r + P
		s = s + P
		goto L
	}
	i = 1
g:
	if i != 0 {
		goto N
	}
	R = 8645136
	if b == R {
		goto O
	}
	if b == 0 {
		goto P
	}
	t = b
	u = R
Q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if S != ap {
		goto R
	}
	T = 1
	if S != 0 {
		t = t + T
		u = u + T
		goto Q
	}
	j = 1
h:
	if j != 0 {
		goto S
	}
	V = 8443368
	if b == V {
		goto T
	}
	if b == 0 {
		goto U
	}
	v = b
	w = V
V:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if W != aq {
		goto W
	}
	X = 1
	if W != 0 {
		v = v + X
		w = w + X
		goto V
	}
	k = 1
i:
	if k != 0 {
		goto X
	}
	Z = 0
	aa = 8673404
	if b == aa {
		goto Y
	}
	if b == 0 {
		goto Z
	}
	x = b
	y = aa
aa:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ab != ar {
		goto ab
	}
	ac = 1
	if ab != 0 {
		x = x + ac
		y = y + ac
		goto aa
	}
	l = 1
j:
	if l6 == -1 {
		e = Z
		goto a
	}
	if l == 0 {
		e = Z
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad&l6 != 0 {
		goto b
	}
	f = l6 | ad
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
b:
	e = 1
a:
	if b != 0 {
		goto ac
	}
ad:
	if e == 0 {
		goto ae
	}
	ae = c + d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if au != 0 {
		c = ae
		goto k
	}
	goto e
l:
	return 0
E:
	h = 1
	goto f
F:
	h = 0
	goto f
H:
	h = 0
	goto f
I:
	if l2 == -1 {
		goto af
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L&l2 != 0 {
		goto b
	}
	f = l2 | L
	goto c
af:
	e = 0
	goto a
J:
	i = 1
	goto g
K:
	i = 0
	goto g
M:
	i = 0
	goto g
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q&l3 != 0 {
		goto b
	}
	f = l3 | Q
	goto c
O:
	j = 1
	goto h
P:
	j = 0
	goto h
R:
	j = 0
	goto h
S:
	if l4 == -1 {
		goto ag
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U&l4 != 0 {
		goto b
	}
	f = l4 | U
	goto c
ag:
	e = 0
	goto a
T:
	k = 1
	goto i
U:
	k = 0
	goto i
W:
	k = 0
	goto i
X:
	if l5 == -1 {
		goto ah
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y&l5 != 0 {
		goto b
	}
	f = l5 | Y
	goto c
ah:
	e = 0
	goto a
Y:
	l = 1
	goto j
Z:
	l = 0
	goto j
ab:
	l = 0
	goto j
ac:
	as = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[as].(func(*base.Module, int32))(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto l
	}
	goto ad
ae:
	return 1
t:
	af = l2
	goto u
v:
	ag = l4
	goto w
x:
	ah = l5
	goto y
}
func Fn13102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, c, p, q, d, r, s, e, t, u, f, v, w, g, x int32
	var y, h, z, A, i, B, C, j, D, E, k, F, b, I, G, l int32
	var H int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch n - 2 {
	case 0, 19:
		goto b
	case 1, 7, 8, 9, 10, 11, 17, 18:
		goto c
	case 2, 3:
		goto d
	case 4, 5, 6:
		goto e
	case 12:
		goto f
	case 13:
		goto g
	case 14:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	case 20, 21, 22, 23:
		goto k
	default:
	}
	if uint32(n-1000) < 12 {
		goto l
	}
c:
	b = 0
	Fn13022(m, b, 3069, b, b, 8463281, b, b, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto m
	}
a:
	return
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto n
	}
	l = G
o:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H != 0 {
		l = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == 0 {
		goto p
	}
	k = E
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F != 0 {
		k = F
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	return
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C == 0 {
		goto r
	}
	j = C
s:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D != 0 {
		j = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == 0 {
		goto t
	}
	i = A
u:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		i = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	return
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto v
	}
	h = y
w:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z != 0 {
		h = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == 0 {
		goto x
	}
	g = w
y:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		g = x
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto z
	}
	f = u
A:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		f = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto B
	}
	e = s
C:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != 0 {
		e = t
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q == 0 {
		goto D
	}
	d = q
E:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		d = r
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	return
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto F
	}
	c = o
G:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		c = p
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	return
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
m:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	return
}
func Fn13110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, b, S, j, z, k, l, A, T, B, f, C, D, U int32
	var V, W, n, X, c, Y, Z, aa, ab, ac, ad, ae, af, E, o, p int32
	var F, ag, G, g, H, I, ah, d, h, J, ai, K, q, r, L, N int32
	var s, t, u, O, i, P, v, Q, aj, R, ak, e int32
	w = 0
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y == w {
		e = x
		goto b
	}
	b = y
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S == 0 {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C != 0 {
		b = C
		goto g
	}
	e = x
b:
	return e
j:
	D = Fn12523(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	n = D
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = Fn12225(m, X, n, -1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[Z].(func(*base.Module, int32))(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	E = 8935120
	if c == E {
		goto n
	}
	if c == 0 {
		goto o
	}
	o = c
	p = E
p:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if F != ag {
		goto q
	}
	G = 1
	if F != 0 {
		o = o + G
		p = p + G
		goto p
	}
	g = 1
c:
	if g == 0 {
		goto r
	}
	H = 1073741824
	if l3 == H {
		e = H
		goto b
	}
	I = 0
	Fn13017(m, l0, 3037, b, I, l4, c, I)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	e = 1
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = 8514573
	if j == z {
		goto s
	}
	if j == 0 {
		goto t
	}
	k = j
	l = z
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if A != T {
		goto v
	}
	B = 1
	if A != 0 {
		k = k + B
		l = l + B
		goto u
	}
	f = 1
d:
	if f != 0 {
		goto j
	}
	goto i
s:
	f = 1
	goto d
t:
	f = 0
	goto d
v:
	f = 0
	goto d
a:
	return 0
k:
	V = Fn12689(m, 9357320)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = V
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, ac, ad, ae, 16, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return 1
r:
	d = c
w:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch h {
	case 0:
		goto x
	default:
	case 9, 10, 13, 32:
		goto y
	}
	if uint32((h-48)&255) <= 9 {
		goto z
	}
	O = d
	i = 0
	P = h
A:
	v = O + 1
	Q = P
B:
	switch Q {
	case 0:
		goto C
	default:
	case 9, 10, 13, 32:
		goto D
	}
f:
	R = 0
	Fn13017(m, l0, 3037, b, R, l4, c, R)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
n:
	g = 1
	goto c
o:
	g = 0
	goto c
q:
	g = 0
	goto c
x:
	J = 0
	Fn13017(m, l0, 3037, b, J, l4, c, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
y:
	d = d + 1
	goto w
z:
	K = d
	q = h
	r = w
E:
	if r <= 214748364 {
		goto F
	}
	s = 2147483647
G:
	t = K + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((u-48)&255) < 10 {
		K = t
		q = u
		r = s
		goto E
	}
	O = t
	i = s
	P = u
	goto A
F:
	L = r * 10
	if -2147483601-q < L {
		goto H
	}
	N = q + L - 48
I:
	s = N
	goto G
H:
	N = 2147483647
	goto I
C:
	if i < l2 {
		goto f
	}
	if i <= l3 {
		e = i
		goto b
	}
	goto f
D:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	v = v + 1
	Q = aj
	goto B
}
func Fn13145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, D, b, c, o, p, q, r, s, E, F, G, H, t, I int32
	var d, u, J, v, h, K, L, i, N, O, P, Q, R, S, T, w int32
	var j, x, U, V, W, X, y, k, Y, Z, aa, z, A, e, B, ab int32
	var l, n, C, ac, ad, ae, af, ag int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g == f {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = g
	c = f
	o = f
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if base.B2i32(l1 != 1) == 0 {
		goto f
	}
	G = Fn12790(m, p, s, r, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = G
g:
	switch t + 1 {
	case 0:
		goto h
	case 1:
		e = c
		goto b
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u < d {
		goto i
	}
	if d <= 0 {
		goto j
	}
	if 536870911 < uint32(d) {
		goto k
	}
	v = 1
	h = int32(uint32(d+v)>>(uint(v)%32)) + d
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	i = m.T0[L].(func(*base.Module, int32, int32) int32)(m, K, h<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = i
	j = T
n:
	x = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + x
	*(*int32)(unsafe.Add(a, uint32(w+j<<2))) = D + base.B2i32(l1 == 2)
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	switch U - x {
	case 0:
		goto o
	case 1:
		goto p
	default:
		e = c
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B == 0 {
		goto q
	}
	l = B
	n = o
r:
	if l != n {
		b = l
		c = e
		o = n
		goto e
	}
	C = e
s:
	return C
d:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ac + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, ad, ae, af, 17, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return -1
h:
	Fn12994(m, l0, 8789194, 9256166)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return -1
f:
	E = Fn12790(m, p, s, r, 1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		t = E
		goto g
	}
a:
	return 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = J
	j = u
	goto n
j:
	h = 5
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, P, Q, R, 17, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return -1
p:
	if c != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	A = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if A&16 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = A | 16
c:
	e = c + 1
	goto b
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	y = X + 28
t:
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	if k == 0 {
		e = c
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = Fn13144(m, l0, Y, k, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != -1 {
		y = k
		goto t
	}
	C = -1
	goto s
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	l = ab
	n = g
	goto r
}
func Fn13211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, F, e, G, n, H, I, h, J, i, o, K, L, l, N, O int32
	var P, p, Q, q, j, R, f, S, T, c, U, V, r, W, X, d int32
	var Y, Z, aa, ab, ac, ad, ae, af, s, t, u, v, w, x, k, y int32
	var z, ag, ah, ai, aj, A, B, C, ak, D, al, am, E, an, b int32
	_, _, _ = U, Y, ad
	g = 0
	F = m.G0
	e = F - 32
	m.G0 = e
	if l0 == g {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	h = I
h:
	if h == 0 {
		goto i
	}
	if h == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = J
k:
	if i == 0 {
		j = g
		goto c
	}
	o = -1
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch K {
	case 0, 8:
		j = g
		goto c
	default:
		b = o
	case 7:
		goto l
	}
a:
	m.G0 = e + 32
	return b
d:
	b = -1
	goto a
e:
	b = -1
	goto a
f:
	b = -1
	goto a
g:
	h = 0
	goto h
i:
	b = -1
	goto a
c:
	R = *(*int32)(unsafe.Add(a, _consts[97]))
	f = m.T0[R].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if f == 0 {
		goto m
	}
	r = Fn12689(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 9
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = Fn12593(m, ac, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af != 0 {
		goto o
	}
	C = j
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = Fn12685(m, ak, 9295326)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if D < 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12685(m, am, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if E < 0 {
		b = -1
		goto a
	}
	b = C + D + E
	goto a
j:
	i = 0
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn12685(m, L, 9007855)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if l < 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto s
	}
	q = l
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8
	j = q
	goto c
b:
	return 0
r:
	b = o
	goto a
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12685(m, P, 9356698)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if !(p < 0) {
		q = p + l
		goto t
	}
	b = -1
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e))) = 9349531
	c = 0
	U = Fn12280(m, c, c, c, T, c, 25, 2, 3, c, c, c, c, c, 8580673, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = -1
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9349531
	d = 0
	Y = Fn12280(m, d, d, d, X, d, 25, 2, 3, d, d, d, d, d, 8580673, e+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aa].(func(*base.Module, int32))(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	b = -1
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = t
	v = -1
v:
	w = v + 1
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if x != t {
		u = x
		v = w
		goto v
	}
	k = w
w:
	if k <= 0 {
		goto x
	}
	if k != 1 {
		goto y
	}
	B = g
z:
	C = j + B
	goto p
u:
	k = -1
	goto w
x:
	b = -1
	goto a
y:
	y = k - 1
	z = y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = Fn12685(m, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == -1 {
		b = -1
		goto a
	}
	A = z - 1
	if A != 0 {
		z = A
		goto A
	}
	B = y
	goto z
q:
	b = -1
	goto a
}
func Fn13212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, F, e, G, n, H, I, h, J, i, o, K, L, l, N, O int32
	var P, p, Q, q, j, R, f, S, T, c, U, V, r, W, X, d int32
	var Y, Z, aa, ab, ac, ad, ae, af, s, t, u, v, w, x, k, y int32
	var z, ag, ah, ai, aj, A, B, C, ak, D, al, am, E, an, b int32
	_, _, _ = U, Y, ad
	g = 0
	F = m.G0
	e = F - 32
	m.G0 = e
	if l0 == g {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if G == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	h = I
h:
	if h == 0 {
		goto i
	}
	if h == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = J
k:
	if i == 0 {
		j = g
		goto c
	}
	o = -1
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch K {
	case 0, 8:
		j = g
		goto c
	default:
		b = o
	case 7:
		goto l
	}
a:
	m.G0 = e + 32
	return b
d:
	b = -1
	goto a
e:
	b = -1
	goto a
f:
	b = -1
	goto a
g:
	h = 0
	goto h
i:
	b = -1
	goto a
c:
	R = *(*int32)(unsafe.Add(a, _consts[97]))
	f = m.T0[R].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if f == 0 {
		goto m
	}
	r = Fn12689(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 11
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = Fn12593(m, ac, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af != 0 {
		goto o
	}
	C = j
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = Fn12685(m, ak, 9295307)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if D < 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12685(m, am, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if E < 0 {
		b = -1
		goto a
	}
	b = C + D + E
	goto a
j:
	i = 0
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn12685(m, L, 9007855)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if l < 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto s
	}
	q = l
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8
	j = q
	goto c
b:
	return 0
r:
	b = o
	goto a
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12685(m, P, 9356698)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if !(p < 0) {
		q = p + l
		goto t
	}
	b = -1
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e))) = 9349440
	c = 0
	U = Fn12280(m, c, c, c, T, c, 25, 2, 3, c, c, c, c, c, 8580673, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = -1
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9349440
	d = 0
	Y = Fn12280(m, d, d, d, X, d, 25, 2, 3, d, d, d, d, d, 8580673, e+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aa].(func(*base.Module, int32))(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	b = -1
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = t
	v = -1
v:
	w = v + 1
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if x != t {
		u = x
		v = w
		goto v
	}
	k = w
w:
	if k <= 0 {
		goto x
	}
	if k != 1 {
		goto y
	}
	B = g
z:
	C = j + B
	goto p
u:
	k = -1
	goto w
x:
	b = -1
	goto a
y:
	y = k - 1
	z = y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = Fn12685(m, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == -1 {
		b = -1
		goto a
	}
	A = z - 1
	if A != 0 {
		z = A
		goto A
	}
	B = y
	goto z
q:
	b = -1
	goto a
}
func Fn13341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, Q, R, S, T, U, V, W, X, Y, Z, u, aa, f, v, w int32
	var b, x, g, y, h, ab, d, ac, z, A, B, C, p, D, E, i int32
	var F, ad, ae, j, k, G, H, I, af, J, K, ag, c, q, ah, ai int32
	var aj, ak, al, L, l, am, an, e, n, N, O, o, r, ao, ap, aq int32
	var ar, s, as, P, at int32
	_, _ = ab, ac
	if l1 == 0 {
		goto j
	}
	T = Fn13252(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn13234(m, l0, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[W].(func(*base.Module, int32))(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn13285(m, l0, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto e
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aa != 47 {
		goto e
	}
	f = u
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((v-48)&255) <= 9 {
		goto l
	}
	i = 0
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F != 0 {
		goto n
	}
o:
	Fn13229(m, l0, 11)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if at == 47 {
		f = P
		goto k
	}
e:
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Q != 47 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if R == 49 {
		goto c
	}
	Fn13340(m, l0, 1901, 9339309, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto c
	}
a:
	return
l:
	w = 0
	b = w
	x = v
	g = f + 2
	y = w
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = x & 255
	ab = base.B2i32(214748364 < b)
	if 214748364 < b {
		goto q
	}
	d = b * 10
r:
	ac = base.B2i32(-2147483601-h < d)
	if -2147483601-h < d {
		goto s
	}
	z = h - 48
t:
	A = z + d
	B = 1
	if -2147483601-h < d {
		goto u
	}
	C = y
v:
	if 214748364 < b {
		goto w
	}
	p = C
x:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((D-48)&255) < 10 {
		b = A
		x = D
		g = g + 1
		y = p
		goto p
	}
	if p != 0 {
		goto y
	}
	E = A
z:
	i = E
	goto m
q:
	d = b
	goto r
s:
	z = 0
	goto t
u:
	C = B
	goto v
w:
	p = B
	goto x
y:
	E = 0
	goto z
A:
	j = 0
	if l0 == j {
		c = j
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		c = j
		goto f
	}
	G = 1
	H = k - G
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != G {
		goto B
	}
	J = j
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	K = I + H<<2
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	c = ag
f:
	if i <= 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if ah == 1 {
		goto D
	}
g:
	Fn13232(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn13244(m, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn13234(m, l0, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
n:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 1 {
		goto A
	}
	goto o
B:
	af = *(*int32)(unsafe.Add(a, uint32(I+k<<2-8)))
	J = af
	goto C
D:
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if am == 18 {
		s = l
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e = an
	n = 0
E:
	if e == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 13 < uint32(N) {
		o = n
		goto i
	}
	if int32(1)<<(uint(N)%32)&8706 == 0 {
		o = n
		goto i
	}
	O = n + 1
	if O == i {
		s = e
		goto d
	}
	o = O
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o <= i {
		e = r
		n = o
		goto E
	}
	if r != 0 {
		s = r
		goto d
	}
h:
	Fn13232(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn13244(m, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn13234(m, l0, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	Fn13234(m, l0, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13541(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, I, g, J, k, K, b, l, L, c, N, n, o, O, p, P int32
	var q, r, s, Q, R, S, t, T, u, h, U, v, i, V, w, x int32
	var W, y, X, Y, Z, aa, ab, ac, ad, ae, af, z, ag, A, ah, B int32
	var ai, C, D, E, aj, ak, F, G, j, al, am, d, e, f, an, ao int32
	var ap, aq, ar int32
	_, _ = ad, aq
	if l0 != 0 {
		goto i
	}
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	if b == l2 {
		goto a
	}
c:
	if l1 == 0 {
		goto f
	}
	if l1 != l2 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l + 1
	if base.B2i32(0 < l) == 0 {
		goto a
	}
f:
	if l0 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto j
	}
	u = 0
	if l1 == u {
		goto a
	}
	h = u
g:
	if l2 == h {
		goto k
	}
	if l0 == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = W
l:
	if y != 0 {
		goto a
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14323(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, aa, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ag != 0 {
		goto n
	}
	B = z
o:
	Fn14323(m, B)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	C = 2732
	D = 2724
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if E == 0 {
		goto p
	}
	aj = Fn14319(m, E, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	F = C
	G = D
	j = aj
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	d = j
	e = F
	f = G
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, an, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
a:
	return
r:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = K
	goto d
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto s
	}
	if l1 != 0 {
		goto c
	}
	b = 0
	goto d
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 != I {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
		goto r
	}
	if g == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+44))
	k = J
u:
	b = k
	goto d
t:
	k = 0
	goto u
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14323(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	d = l1
	e = 2728
	f = 2720
	goto e
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N == l1 {
		goto v
	}
	if c != 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = T
	goto g
v:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c != 0 {
		goto x
	}
	p = n
y:
	Fn14323(m, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	q = 2732
	r = 2724
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if s == 0 {
		goto z
	}
	Q = Fn14319(m, s, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	F = q
	G = r
	j = Q
	goto q
x:
	o = Fn14320(m, n)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
		p = o
		goto y
	}
b:
	return
z:
	d = l2
	e = q
	f = r
	goto e
w:
	if c == 0 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = S
B:
	h = t
	goto g
A:
	t = 0
	goto B
C:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v != X {
		goto h
	}
	goto m
k:
	if l0 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == 0 {
		goto C
	}
	if i == 0 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+44))
	w = V
E:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == w {
		y = x
		goto l
	}
	if x != 0 {
		goto a
	}
	goto h
D:
	w = 0
	goto E
n:
	A = Fn14320(m, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	B = A
	goto o
p:
	d = l2
	e = C
	f = D
	goto e
}
func Fn13940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var G, d, o, H, k, e, p, I, q, b, J, r, s, t, h, l int32
	var u, K, L, v, w, x, i, f, j, y, z, N, A, B, O, g int32
	var P, Q, R, n, C, S, D, T, E, U, V, W, X, Y, Z, aa int32
	var F, ab, c int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	if l1&384 != 0 {
		goto g
	}
	k = 2
h:
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if p == 0 {
		c = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+68))
	q = p
	b = I
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if J == l2 {
		goto j
	}
k:
	s = q - 1
	if s != 0 {
		q = s
		b = b + 36
		goto i
	}
	c = e
a:
	m.G0 = d + 16
	return c
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = base.B2i32(H != 0)
	goto h
l:
	t = 8
	h = *(*int32)(unsafe.Add(a, uint32(b+t)))
	l = l1 & 2048
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(u)+116))
	L = *(*int32)(unsafe.Add(a, uint32(K)+40))
	v = L & t
	if l|v == 0 {
		goto m
	}
	x = int32(uint32(l) >> 11)
	if h&4 == 0 {
		f = x
		goto e
	}
	i = 0
	if base.B2i32(v == i)&base.B2i32(l != i) == i {
		g = i
		goto c
	}
	f = x
e:
	j = 0
	if f != 0 {
		goto n
	}
	y = j
o:
	if y != 0 {
		g = j
		goto c
	}
	z = h & 32
	if base.B2i32(z == 0)|int32(uint32(l1&128)>>7)|f != 1 {
		g = j
		goto c
	}
	if z != 0 {
		goto p
	}
q:
	B = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	g = base.B2i32(h&64 == B) | base.B2i32(O == B)
c:
	if g == 0 {
		c = e
		goto a
	}
	if l1&1792 == 0 {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if P&2 != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn15027(m, 8976519, 141, 8798139)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	n = 0
	C = 110
	Fn13998(m, l0, C, C, n, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = n
	goto a
d:
	goto l
j:
	if k == 2 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k == r {
		goto d
	}
	if r == 2 {
		goto d
	}
	goto k
m:
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	f = base.B2i32(771 < w) & base.B2i32(w != 65536)
	goto e
n:
	y = h & 16
	goto o
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = 0
	if f|base.B2i32(N == A) == A {
		g = j
		goto c
	}
	goto q
f:
	if l1&16512 != 0 {
		goto r
	}
s:
	E = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if E == 0 {
		c = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(b+32)))
	W = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, U, l2, l1, l3, l4, l5, l6, d+12, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if 0 < W {
		c = e
		goto a
	}
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn15027(m, 8976519, 162, 8798139)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = 0
	Fn13998(m, l0, aa, 110, F, F)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		c = 0
		goto a
	}
b:
	return 0
r:
	D = b + 12
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = T | 1
	goto s
}
func Fn14035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, b, s, f, t, g, u, v, w, x, y, h, z, A, B int32
	var i, C, D, E, F, G, H, I, J, K, L, N, j, O, P, Q int32
	var R, S, T, k, U, V, l, W, n, X, Y, Z, aa, ab, ac, o int32
	var d, ad, ae, p, q, af, ag, ah, ai, aj, ak, al, c int32
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if f == e {
		goto c
	}
	if l1 != 22 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	if t&1 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(g) < 4 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	x = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v, g, b+8, b+4, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(h) < 4 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	A = Fn14501(m, z, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = H + 4
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	N = L | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(N)
c:
	j = -1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	S = Fn13772(m, l0, l1, P+Q, R, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		c = j
		goto b
	}
	if l1 != 22 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(k)+116))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+40)))
	if V&8 != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l < 772 {
		goto d
	}
	if l == 65536 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = W - 37
	if 10 < uint32(n) {
		goto d
	}
	if int32(1)<<(uint(n)%32)&1537 != 0 {
		goto f
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = Fn13425(m, l0, Y+Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		c = j
		goto b
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == d {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = o - d
	al = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = al + d
	c = 0
b:
	m.G0 = b + 16
	return c
e:
	c = -1
	goto b
a:
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, D, E, i)
	goto h
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	ae = ad & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(ae)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if p == 0 {
		goto j
	}
	q = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, q, af, l1, ah, ai+d, s, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = q
	goto b
j:
	c = 1
	goto b
}
func Fn15024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, l, g, al, B, C, D, am, E, F, G, H, an, I, n, ao int32
	var ap, h, o, aq, i, J, p, K, q, L, b, ar, r, N, O, as int32
	var at, f, c, P, e, Q, au, R, S, j, T, U, V, k, s, t int32
	var av, u, aw, W, X, v, Y, d, ax, Z, aa, ab, ac, ad, w, ay int32
	var ae, az, x, af, y, z, aA, A, ag, aB, aC, ah, ai, aj, aD int32
	_ = aw
	ak = m.G0
	l = ak - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1
	g = Fn15014(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+576))
	C = g + B<<2
	D = C + 320
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 3
	if am&E != E {
		goto c
	}
	F = C + 192
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	*(*int32)(unsafe.Add(a, uint32(D))) = H
	an = *(*int32)(unsafe.Add(a, uint32(g+B<<2+256)))
	h = G
	o = an
h:
	if l0 <= 0 {
		goto i
	}
	aq = Fn28022(m, h)
	a = m.M
	i = h
	J = aq
	p = l1
	K = l0 + 1
	q = o
j:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L != 0 {
		goto k
	}
	b = 9156002
l:
	ar = Fn28022(m, b)
	a = m.M
	r = ar + J
	if uint32(r) < uint32(q) {
		goto m
	}
	N = r + 20
	O = Fn15907(m, i, N, 8979401, 845)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if O != 0 {
		f = O
		c = N
		goto d
	}
	Fn15908(m, i, 8979401, 847)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = l + 16
	return
a:
	return
c:
	I = 81
	n = Fn15905(m, I, 8979401, 829)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ap)
	h = n
	o = I
	goto h
e:
	d = Fn15014(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	Fn15908(m, v, 8979401, 855)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
i:
	v = h
	Y = o
	goto e
o:
	v = f
	Y = c
	goto e
d:
	P = 0
	if c == P {
		goto p
	}
	e = P
q:
	Q = f + e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if au == 0 {
		goto r
	}
	R = e + 1
	if c != R {
		e = R
		goto q
	}
	u = b
f:
	aw = Fn28022(m, u)
	a = m.M
	W = 1
	X = K - W
	if uint32(W) < uint32(X) {
		i = f
		J = r
		p = p + 4
		K = X
		q = c
		goto j
	}
	goto o
k:
	b = L
	goto l
m:
	f = i
	c = q
	goto d
p:
	u = b
	goto f
r:
	if e == c-1 {
		goto s
	}
	S = f + e
	j = 0
t:
	T = j + S
	U = b + j
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if V == 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(V)
	k = j + 1
	if e^-1+c != k {
		j = k
		goto t
	}
	s = b + k
	t = k + S
g:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(av)
	u = s
	goto f
s:
	s = b
	t = Q
	goto g
u:
	s = U
	t = T
	goto g
n:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+576))
	aa = Z << 2
	ab = d + aa
	ac = ab + 192
	ad = d + 320
	w = ad + aa
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ay&1 != 0 {
		goto v
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+256)) = x
	af = x
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	y = *(*int32)(unsafe.Add(a, uint32(d)+576))
	z = ad + y<<2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aA&1 == 0 {
		ah = y
		ai = z
		goto x
	}
	A = y
	ag = z
y:
	aB = *(*int32)(unsafe.Add(a, uint32(d+A<<2)+192))
	Fn15908(m, aB, 8745591, 96)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ah = A
	ai = ag
x:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 3
	aj = d + ah<<2
	*(*int32)(unsafe.Add(a, uint32(aj)+256)) = Y
	*(*int32)(unsafe.Add(a, uint32(aj)+192)) = v
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ae == 0 {
		A = Z
		ag = w
		goto y
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(az)
	af = 1
	goto w
}
func Fn16314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, b, d, C, o, h, p, D, q, E, r, F, k, c, G int32
	var H, I, J, s, K, L, N, O, t, P, u, l, v, Q, w, R int32
	var S, T, U, V, W, X, i, Y, x, j, y, Z, z, A, aa, ab int32
	var ac, ad, ae, af, ag, f, g, ah, ai, n int32
	e = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	if l1 == e {
		n = e
		goto c
	}
	d = Fn16514(m, 10328)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	if d != 0 {
		goto h
	}
i:
	if d == 0 {
		n = e
		goto c
	}
	o = l1 - 1
j:
	h = o + 1
	p = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if uint32(p) <= 127 {
		goto k
	}
	q = 0
l:
	if q != 0 {
		o = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E == 0 {
		goto d
	}
	r = Fn15905(m, 24, 8986130, 361)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	k = h
	c = r
m:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	H = G & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(H)
	I = Fn16316(m, l0, b+44, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		f = c
		g = e
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K == s {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if P == 61 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
p:
	W = Fn16524(m, d, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		f = c
		g = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Y == 44 {
		goto q
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ab == 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8986130, 392, 8390534)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn15028(m, 55, 110, 8560041, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	f = 0
	g = e
b:
	Fn15908(m, f, 8986130, 399)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d != 0 {
		goto r
	}
s:
	Fn16527(m, d, 10331)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = g
c:
	m.G0 = b + 48
	return n
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10329
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10330
	goto i
k:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[101]))))
	q = base.B2i32(8&D != 0)
	goto l
d:
	af = Fn16318(m, l0, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 0
	g = af
	goto b
n:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8986130, 370, 8390534)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn15028(m, 55, 108, 8560028, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = c
	g = e
	goto b
o:
	u = t
t:
	l = u + 1
	v = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if uint32(v) <= 127 {
		goto u
	}
	w = 0
v:
	if w != 0 {
		u = l
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	R = Fn16317(m, l0, b+44, c, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto p
	}
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8986130, 376, 8390534)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn15028(m, 55, 107, 8560041, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = c
	g = e
	goto b
u:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[101]))))
	w = base.B2i32(8&Q != 0)
	goto v
q:
	x = i
w:
	j = x + 1
	y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if uint32(y) <= 127 {
		goto x
	}
	z = 0
y:
	if z != 0 {
		x = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	A = Fn15905(m, 24, 8986130, 361)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	k = j
	c = A
	goto m
x:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[101]))))
	z = base.B2i32(8&Z != 0)
	goto y
r:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10330
	goto s
}
func Fn16565(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, h, U, r, V, W, s, X, Y, t, Z, u, f, aa, v, n int32
	var i, ab, ac, ad, j, ae, af, w, x, y, ag, z, ah, A, B, ai int32
	var aj, C, ak, D, g, al, E, F, o, k, am, an, ao, l, ap, aq int32
	var G, H, I, ar, J, K, L, N, as, O, b, c, d, e, at, P int32
	var Q, au, p, av, R, S, aw, ax, ay, q int32
	T = m.G0
	h = T - 16
	m.G0 = h
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if r == 0 {
		goto f
	}
	V = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 < V {
		goto f
	}
	s = 8665989
	b = -1
	c = s
	d = 1
	e = s
b:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if P != 0 {
		goto h
	}
	if d == 0 {
		q = b
		goto g
	}
	S = c
i:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8988715, 553, 8511642)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	Fn15028(m, 40, 107, 8568134, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = -1
g:
	m.G0 = h + 16
	return q
f:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if X&1 != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Z
m:
	if 0 < u {
		goto n
	}
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if A == 0 {
		goto p
	}
	B = 8761897
	ai = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	switch ai + 1 {
	case 0:
		goto c
	case 1:
		b = -1
		c = B
		d = 1
		e = B
		goto b
	default:
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ak
r:
	if D <= 0 {
		goto s
	}
	g = 0
t:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if E == 0 {
		goto c
	}
	F = 8536357
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 0
	if o == k {
		l = k
		goto d
	}
	if g < 0 {
		l = k
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am <= g {
		l = k
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an+g<<2)))
	l = ao
d:
	ap = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	switch ap + 1 {
	case 0:
		goto c
	case 1:
		b = -1
		c = F
		d = 1
		e = F
		goto b
	default:
	}
	G = 0
	H = g + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == G {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ar
v:
	if H < J {
		g = H
		goto t
	}
	K = G
w:
	L = 0
	b = L
	c = L
	d = K
	e = 8665973
	goto b
a:
	return 0
j:
	Fn16556(m, 10430, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto k
l:
	u = -1
	goto m
n:
	f = 0
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if v == 0 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 0
	if n == i {
		j = i
		goto e
	}
	if f < 0 {
		j = i
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if ab <= f {
		j = i
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+f<<2)))
	j = ad
e:
	ae = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if !(0 < ae) {
		w = 8536341
		b = -1
		c = w
		d = 1
		e = w
		goto b
	}
y:
	x = f + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ag
A:
	if x < z {
		f = x
		goto x
	}
	goto o
z:
	z = -1
	goto A
c:
	N = -2
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as & N
	O = 8754389
	b = N
	c = O
	d = 0
	e = O
	goto b
q:
	D = -1
	goto r
s:
	K = 0
	goto w
u:
	J = -1
	goto v
h:
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = 0
	av = base.B2i32(Q <= p)
	if d|av == p {
		q = b
		goto g
	}
	if Q <= p {
		goto B
	}
	R = c
C:
	S = R
	goto i
B:
	R = e
	goto C
}
func Fn17124(m *base.Module, l0 int32) int32 {
	b := m.M
	var y, z, A, B, C, D, E, F, G, H, a, e, f, g, h, i int32
	var j, k, l, n, c, I, o, p, q, r, s, t, u, v, w, x int32
	var d int32
	y = *(*int32)(unsafe.Add(b, _consts[102]))
	z = *(*int32)(unsafe.Add(b, _consts[103]))
	A = *(*int32)(unsafe.Add(b, _consts[104]))
	B = *(*int32)(unsafe.Add(b, _consts[105]))
	C = *(*int32)(unsafe.Add(b, _consts[106]))
	D = *(*int32)(unsafe.Add(b, _consts[107]))
	E = *(*int32)(unsafe.Add(b, _consts[108]))
	F = *(*int32)(unsafe.Add(b, _consts[109]))
	G = *(*int32)(unsafe.Add(b, _consts[110]))
	H = *(*int32)(unsafe.Add(b, _consts[111]))
	a = l0
	e = y
	f = z
	g = A
	h = B
	i = C
	j = D
	k = E
	l = F
	n = G
	c = H
b:
	I = *(*int32)(unsafe.Add(b, uint32(a)))
	switch I {
	case 0:
		goto c
	default:
		d = c
	case 40:
		goto d
	case 41:
		goto e
	case 42:
		goto f
	case 43:
		goto g
	case 44:
		goto h
	case 45:
		goto i
	case 46:
		goto j
	case 48:
		goto k
	case 49:
		goto l
	case 50:
		goto m
	}
a:
	a = a + 8
	c = d
	goto b
c:
	return 1
j:
	if c != 0 {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[111])) = x
	d = x
	goto a
i:
	if n != 0 {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[110])) = w
	a = a + 8
	n = w
	goto b
h:
	if l != 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[109])) = v
	a = a + 8
	l = v
	goto b
m:
	if k != 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[108])) = u
	a = a + 8
	k = u
	goto b
k:
	if j != 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[107])) = t
	a = a + 8
	j = t
	goto b
l:
	if i != 0 {
		d = c
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[106])) = s
	a = a + 8
	i = s
	goto b
g:
	if h != 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[105])) = r
	a = a + 8
	h = r
	goto b
f:
	if g != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[104])) = q
	a = a + 8
	g = q
	goto b
e:
	if f != 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[103])) = p
	a = a + 8
	f = p
	goto b
d:
	if e != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a+4)))
	*(*int32)(unsafe.Add(b, _consts[102])) = o
	a = a + 8
	e = o
	goto b
}
func Fn17495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, o, y, z, A, B, p, e, c, q, l, C, D, E, F int32
	var f, i, G, H, I, J, r, j, s, g, t, u, K, v, L, N int32
	var w, O, P, Q, n, k, R, S, T, U, V, W, X, h int32
	var Y, Z, aa, x, ab, ac, ad, ae, af int64
	d = m.G0
	b = d + -64
	m.G0 = b
	if l3 == 16 {
		goto d
	}
	e = l3 & 15
	if e != 0 {
		goto e
	}
	c = 16
f:
	q = c + 16
	if q != l3 {
		goto g
	}
	f = l1
	i = l2
h:
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, f, 16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
	if c != 0 {
		goto j
	}
k:
	if e == 0 {
		goto c
	}
	r = 16 - e
	if r == 0 {
		goto c
	}
	base.MemoryCopy(m, d+-32+e, b+e, r)
c:
	j = l0 + 32
	s = 0
	if c != 1 {
		goto l
	}
	k = s
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k+b))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+-32+k))))
	T = R ^ S
	*(*uint8)(unsafe.Add(a, uint32(i+16+k))) = uint8(T)
n:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(j))) = ad
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, d+-32, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto o
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	h = l3
b:
	m.G0 = b - -64
	return h
d:
	o = 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l1, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto p
	}
	p = 0
q:
	h = p
	goto b
a:
	return 0
p:
	p = o
	goto q
e:
	c = e
	goto f
g:
	l = l3 - q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l1, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		f = l1 + l
		i = l2 + l
		goto h
	}
	h = 0
	goto b
i:
	h = 0
	goto b
j:
	base.MemoryCopy(m, d+-32, f+16, c)
	goto k
l:
	g = s
r:
	t = g + i
	u = g + b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = d + -32 + g
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	N = K ^ L
	*(*uint8)(unsafe.Add(a, uint32(t+16))) = uint8(N)
	w = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u+w))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v+w))))
	Q = O ^ P
	*(*uint8)(unsafe.Add(a, uint32(t+17))) = uint8(Q)
	n = g + 2
	if c&30 != n {
		g = n
		goto r
	}
	if c&1 == 0 {
		goto n
	}
	k = n
	goto m
o:
	h = 0
	goto b
}
func Fn17984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, c, o, C, i, j, k, d, l, D, p, q, E, r, s int32
	var t, u, v, f, F, g, w, G, x, H, e, I, J, K, L, N int32
	var O, n, P, y, z, Q, R, S, T, U, h, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, A int32
	var af, ag, ah, ai int64
	B = m.G0
	b = B - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 < o {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = l0 + F
	af = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	w = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	J = Fn15089(m, l1, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		h = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 32
	L = Fn15090(m, l1, l0, G)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		h = x
		goto b
	}
	if l1 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = O
h:
	if n == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = 1
	z = int32(uint32(P)>>(uint(y)%32)) & y
j:
	if z != 0 {
		goto k
	}
	S = Fn15092(m, l1, w, e+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = base.B2i32(S != 0) & base.B2i32(U == 32)
b:
	m.G0 = e + 16
	if h != 0 {
		goto l
	}
c:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8981648, 1319, 8406668)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	Fn15028(m, 15, 786691, 8409704, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
m:
	A = 0
n:
	m.G0 = b + 32
	return A
d:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8981648, 1306, 8406668)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	Fn15028(m, 57, 158, 8584782, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto m
e:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	i = l0
	j = o
	k = C
o:
	d = i
	l = 0
p:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = l + k
	q = 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	r = 4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	t = E<<(uint(r)%32) | int32(uint32(s)>>(uint(r)%32))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(t)
	u = D | s<<8&3840
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(u)
	if 3328 < uint32(u) {
		goto d
	}
	if 3328 < uint32(t) {
		goto d
	}
	v = l + 4
	if v != 512 {
		d = d + 3
		l = v
		goto p
	}
	if 1 < j {
		i = i + 384
		j = j - 1
		k = k + 512
		goto o
	}
	goto f
a:
	return 0
g:
	n = 0
	goto h
i:
	z = 0
	goto j
k:
	Q = Fn15093(m, l1, w, 32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = base.B2i32(Q != 0)
	goto b
l:
	V = Fn17985(m, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		A = 1
		goto n
	}
	goto c
	goto c
}
func Fn18541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, aW, b, az, aX, aY, I, aZ, J, K, aA, L, N, a0, a1, a2 int32
	var a3, a4, d, O, p, u, P, a5, a6, aB, a7, e, a8, Q, aC, j int32
	var a9, aD, R, S, T, aE, g, v, w, aF, aG, U, V, aH, ba, W int32
	var aI, X, aJ, bb, Y, Z, aa, aK, h, x, y, aL, aM, ab, ac, aN int32
	var bc, bd, k, z, ad, be, A, bf, f, B, C, ae, aO, bg, bh, l int32
	var q, c, bi, bj, bk, bl, bm, n, bn, af, aP, ag, bo, D, aQ, ah int32
	var ai, aj, aR, i, E, F, aS, aT, ak, al, aU, bp, G, am, bq, br int32
	var aV, bs, bt, bu, an, ao, ap, r, s, t, bv, bw, H int32
	var bx, by, bz, bA, bB, bC, bD, bE, aq, ar, as, at, au, av, bF, bG int64
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, aw, ax, ay, bR, bS, bT int64
	var bU int64
	o = 0
	aW = m.G0
	b = aW - 112
	m.G0 = b
	if l1 != 0 {
		goto p
	}
	az = o
q:
	if az == 0 {
		goto r
	}
	J = 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if l2&J == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a0 != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a1 != 0 {
		goto e
	}
	l = 0
	q = J
	c = o
c:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bi != 0 {
		goto t
	}
	if q == 0 {
		goto u
	}
	Fn15026(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15027(m, 8979108, 616, 8435590)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn15028(m, 57, 128, 8840041, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	an = c
f:
	ao = 0
	ap = an
g:
	r = 0
	s = ao
	t = ap
b:
	Fn15908(m, s, 8979108, 621)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15908(m, t, 8979108, 622)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	H = r
d:
	m.G0 = b + 112
	return H
p:
	az = l0
	goto q
r:
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8979108, 571, 8435590)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 59, 786690, I, I)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		H = I
		goto d
	}
a:
	return 0
h:
	ao = 0
	ap = o
	goto g
s:
	l = 0
	q = J
	c = o
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	a2 = Fn14335(m, l0, 9338084, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 <= 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a4 != 0 {
		goto w
	}
x:
	aB = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a7 == 0 {
		goto y
	}
	e = Fn15905(m, N, 8979108, 591)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if e == 0 {
		goto z
	}
	Q = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aC == Q {
		ae = Q
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N != a9 {
		ae = Q
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 < aD {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = bd
	z = e + bc
	ad = j
j:
	be = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	A = z + be
	bF = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(A))) = bI
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = z + bf
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bJ = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bM
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bN = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bQ
	ae = 1
i:
	if ae == 0 {
		an = e
		goto f
	}
	aO = 0
	bg = Fn15200(m, l0, 9159013, e, N)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		ao = aO
		ap = e
		goto g
	}
	l = aB
	q = aO
	c = e
	goto c
v:
	H = 0
	goto d
w:
	d = b + 48
	O = 0
	if l1 == O {
		P = O
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if p == 0 {
		P = O
		goto k
	}
	bx = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bA
	u = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bB = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bE
	P = 1
k:
	if P == 0 {
		goto h
	}
	a5 = Fn15200(m, l0, 9159389, b+48, 64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto h
	}
	goto x
y:
	l = aB
	q = 0
	c = o
	goto c
z:
	H = 0
	goto d
A:
	R = aC
	S = aD
	T = e
B:
	aE = 0
	g = aE
	aq = 0
	v = T
	w = aE
C:
	aF = g + 12
	ar = int64(*(*uint16)(unsafe.Add(a, uint32(R+w))))
	if g <= 51 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = ar<<(uint(base.I64_extend_i32_u(g))%64) | aq
	aG = v + 8
	if aF == 64 {
		goto E
	}
	as = int64(uint64(ar) >> (uint(base.I64_extend_i32_u(64-g)) % 64))
	U = aG
	V = g - 52
l:
	if uint32(w) < 510 {
		g = V
		aq = as
		v = U
		w = w + 2
		goto C
	}
	aH = 1
	if aH < S {
		R = R + 512
		S = S - aH
		T = T + 384
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)+24))
	W = e + ba
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+40))
	if aJ <= 0 {
		k = aI
		z = W
		ad = X
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Y = bb
	Z = aJ
	aa = W
F:
	aK = 0
	h = aK
	at = 0
	x = aa
	y = aK
G:
	aL = h + 12
	au = int64(*(*uint16)(unsafe.Add(a, uint32(Y+y))))
	if h <= 51 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = au<<(uint(base.I64_extend_i32_u(h))%64) | at
	aM = x + 8
	if aL == 64 {
		goto I
	}
	av = int64(uint64(au) >> (uint(base.I64_extend_i32_u(64-h)) % 64))
	ab = aM
	ac = h - 52
m:
	if uint32(y) < 510 {
		h = ac
		at = av
		x = ab
		y = y + 2
		goto G
	}
	aN = 1
	if aN < Z {
		Y = Y + 512
		Z = Z - aN
		aa = aa + 384
		goto F
	}
	k = aI
	z = W
	ad = X
	goto j
D:
	as = ar<<(uint(base.I64_extend_i32_u(g))%64) | aq
	U = v
	V = aF
	goto l
E:
	as = 0
	U = aG
	V = 0
	goto l
H:
	av = au<<(uint(base.I64_extend_i32_u(h))%64) | at
	ab = x
	ac = aL
	goto m
I:
	av = 0
	ab = aM
	ac = 0
	goto m
t:
	if q != 0 {
		goto J
	}
K:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	n = Fn15905(m, bm, 8979108, 607)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if n == 0 {
		goto L
	}
	af = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aP == af {
		am = af
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if aA != bo {
		am = af
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	if 0 < aQ {
		goto M
	}
N:
	bp = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	G = n + bp
	bR = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(G))) = bU
	am = 1
n:
	if am == 0 {
		r = l
		s = n
		t = c
		goto b
	}
	bq = Fn15200(m, l0, 9159009, n, aA)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto O
	}
	aV = l
P:
	r = aV
	s = n
	t = c
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	bj = Fn14335(m, l0, 9338104, b+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj <= 0 {
		an = c
		goto f
	}
	goto K
L:
	r = l
	s = 0
	t = c
	goto b
M:
	ah = aP
	ai = aQ
	aj = n
Q:
	aR = 0
	i = aR
	aw = 0
	E = aj
	F = aR
R:
	aS = i + 12
	ax = int64(*(*uint16)(unsafe.Add(a, uint32(ah+F))))
	if i <= 51 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = ax<<(uint(base.I64_extend_i32_u(i))%64) | aw
	aT = E + 8
	if aS == 64 {
		goto T
	}
	ay = int64(uint64(ax) >> (uint(base.I64_extend_i32_u(64-i)) % 64))
	ak = aT
	al = i - 52
o:
	if uint32(F) < 510 {
		i = al
		aw = ay
		E = ak
		F = F + 2
		goto R
	}
	aU = 1
	if aU < ai {
		ah = ah + 512
		ai = ai - aU
		aj = aj + 384
		goto Q
	}
	goto N
S:
	ay = ax<<(uint(base.I64_extend_i32_u(i))%64) | aw
	ak = E
	al = aS
	goto o
T:
	ay = 0
	ak = aT
	al = 0
	goto o
O:
	aV = 1
	goto P
u:
	r = 1
	s = 0
	t = c
	goto b
}
func Fn19136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, H, s, w, c, d, h, l, i, j, n, o, I, J, x, y int32
	var K, t, L, u, N, O, P, p, b, q, r, g, k, z, A, B int32
	var Q, C, D, R, S, E, T, F, U, V, v, W, X, Y, Z, aa int32
	var G, ab, ac, ad, ae, af, e int32
	f = 0
	H = m.G0
	s = H - 16
	m.G0 = s
	if l0 == f {
		goto i
	}
	if l1 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto f
	}
	c = l1
	d = w
	h = f
	l = f
	i = f
	j = f
	n = f
	o = f
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch I - 99 {
	case 0:
		goto k
	default:
		p = h
		b = l
		q = i
		r = j
		g = n
		k = o
	case 8:
		goto l
	case 13:
		goto m
	}
c:
	z = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		c = z
		d = A
		h = p
		l = b
		i = q
		j = r
		n = g
		o = k
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = Q
o:
	if g == 0 {
		goto g
	}
	D = l0 + 8
	R = Fn17137(m, D, g, k, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(E)+16))
	F = T & 983047
r:
	if F == 2 {
		goto g
	}
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8975676, 258, 8529997)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 125, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = v
b:
	m.G0 = s + 16
	return e
i:
	e = 0
	goto b
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != 0 {
	}
s:
	e = 1
	goto b
d:
	p = h
	b = l
	q = i
	r = j
	g = n
	k = o
	goto c
e:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8965381, u, 8612790)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 0
	goto b
m:
	L = Fn28015(m, 8549721, d+1)
	a = m.M
	if L != 0 {
		goto d
	}
	if i == 0 {
		p = h
		b = l
		q = c
		r = j
		g = n
		k = c
		goto c
	}
	u = 161
	goto e
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if x != 101 {
		goto t
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if y != 121 {
		goto u
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	t = K
h:
	if t != 0 {
		goto d
	}
	if j == 0 {
		p = h
		b = c
		q = i
		r = c
		g = n
		k = o
		goto c
	}
	u = 150
	goto e
k:
	J = Fn28015(m, 8608071, d+1)
	a = m.M
	if J != 0 {
		goto d
	}
	if h == 0 {
		p = c
		b = l
		q = i
		r = j
		g = c
		k = o
		goto c
	}
	u = 126
	goto e
t:
	t = 101 - x
	goto h
u:
	t = 121 - y
	goto h
a:
	return 0
n:
	C = 0
	goto o
g:
	if b == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X != 5 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	ac = Fn19130(m, Y, Z, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn17135(m, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = ac
	goto b
p:
	e = 0
	goto b
q:
	F = 0
	goto r
v:
	e = 1
	goto b
w:
	e = 0
	goto b
	goto s
}
func Fn19213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, r, c, d, h, s, t, i, u, e, v, w, j, x, y int32
	var z, A, B, C, D, E, k, F, G, H, I, J, K, l, L, N int32
	var O, n, P, Q, R, o, S, b int32
	var T, U, V, p int64
	var f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		goto e
	}
	q = Fn15979(m, g, l0+100)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		return 0
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c == 0 {
		goto c
	}
	d = l0 + 112
	if d != 0 {
		goto f
	}
	h = 0
g:
	if h == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch y - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8978721, 773, 9182119)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 15, 129, o, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = 0
b:
	if b != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	return 1
f:
	h = c
	goto g
h:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8978721, 708, 9182119)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 15, 786690, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = 0
	goto b
i:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8978721, 713, 9182119)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 786690, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I == 8 {
		goto m
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8978721, 769, 9182119)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 15, 130, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = 0
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch C - 4 {
	case 0:
		goto n
	default:
	case 4:
		goto o
	}
	G = Fn15975(m, c, d, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = G
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch z - 4 {
	case 0:
		goto p
	default:
	case 4:
		goto q
	}
	A = Fn15975(m, c, d, 8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
	goto b
q:
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	b = 1
	goto b
p:
	T = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(d))) = T
	b = 1
	goto b
o:
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	if 0 <= p {
		goto r
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8978721, 743, 9182119)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 15, 126, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = 0
	goto b
n:
	V = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	b = 1
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	b = 1
	goto b
m:
	f = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ge(f, float64(-9.223372036854776e+18)) == 0 {
		goto d
	}
	if base.F64_lt(f, float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	if base.F64_ne(f, base.F64_trunc(f)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_trunc_sat_f64_s(f)
		b = 1
		goto b
	}
d:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8978721, 766, 9182119)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 15, 123, l, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn19383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, D, s, u, c, b, i, j, k, l, o, p, E, F, G, H int32
	var I, J, K, v, L, N, t, O, P, Q, q, d, e, r, f, g int32
	var w, x, y, z, A, R, S, T, U, V, B, W, X, C, Y, Z int32
	var aa, ab, ac, n int32
	h = 0
	D = m.G0
	s = D - 16
	m.G0 = s
	if l0 == h {
		goto h
	}
	if l1 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto e
	}
	c = l1
	b = u
	i = h
	j = h
	k = h
	l = h
	o = h
	p = h
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch E - 97 {
	case 0:
		goto j
	default:
		q = i
		d = j
		e = k
		r = l
		f = o
		g = p
	case 3:
		goto k
	case 13:
		goto l
	}
d:
	w = c + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		c = w
		b = x
		i = q
		j = d
		k = e
		l = r
		o = f
		p = g
		goto i
	}
	if f != 0 {
		goto m
	}
n:
	if g == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	U = Fn15981(m, g, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto g
	}
	n = 0
c:
	m.G0 = s + 16
	return n
h:
	n = 0
	goto c
e:
	n = 1
	goto c
f:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn15027(m, 8967611, t, 8614343)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	n = 0
	goto c
o:
	if j == 0 {
		q = i
		d = c
		e = k
		r = l
		f = o
		g = p
		goto d
	}
	t = 133
	goto f
a:
	q = i
	d = j
	e = k
	r = l
	f = o
	g = p
	goto d
l:
	N = Fn28015(m, 8809671, b+1)
	a = m.M
	if N == 0 {
		goto o
	}
	goto a
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if G != 105 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if H != 103 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if I != 101 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J != 115 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if K != 116 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if v != 0 {
		goto p
	}
	if k == 0 {
		q = i
		d = j
		e = c
		r = l
		f = o
		g = p
		goto d
	}
	t = 104
	goto f
j:
	F = Fn28015(m, 8894238, b+1)
	a = m.M
	if F != 0 {
		goto a
	}
	if i == 0 {
		q = c
		d = j
		e = k
		r = l
		f = c
		g = p
		goto d
	}
	t = 60
	goto f
p:
	if v != 45 {
		goto a
	}
	L = Fn28015(m, 8774738, b+7)
	a = m.M
	if L != 0 {
		goto a
	}
	if l == 0 {
		q = i
		d = j
		e = k
		r = c
		f = o
		g = c
		goto d
	}
	t = 95
	goto f
b:
	return 0
m:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if z != 0 {
		goto q
	}
	A = y
r:
	R = Fn15996(m, f, A, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		n = y
		goto c
	}
	goto n
q:
	A = l0 + 17
	goto r
g:
	if e == 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if B != 0 {
		goto t
	}
	C = l0 + 280
u:
	Y = Fn15994(m, e, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		n = 0
		goto c
	}
s:
	if d == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	ab = Fn15981(m, d, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		goto e
	}
	n = 0
	goto c
t:
	W = Fn15176(m, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	C = W
	goto u
}
func Fn19616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, G, d, z, c, i, j, k, l, n, p, q, r, s, H, I int32
	var J, K, L, x, N, O, P, t, u, v, w, e, f, g, h, A int32
	var B, C, Q, R, D, S, T, E, y, U, V, W, F, X, Y, Z int32
	var aa, o int32
	b = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	if l0 == b {
		o = b
		goto b
	}
	if l1 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto d
	}
	c = l1
	i = z
	j = b
	k = b
	l = b
	n = b
	p = b
	q = b
	r = b
	s = b
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch H - 99 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		t = j
		u = k
		v = l
		w = n
		e = p
		f = q
		g = r
		h = s
	case 10:
		goto m
	case 17:
		goto n
	}
c:
	A = c + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		c = A
		i = B
		j = t
		k = u
		l = v
		n = w
		p = e
		q = f
		r = g
		s = h
		goto j
	}
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 8
	C = l0 + 264
	Q = Fn15993(m, e, d+12, 255, C)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto g
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	o = D
b:
	m.G0 = d + 16
	return o
d:
	o = 1
	goto b
e:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8967712, x, 8612934)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = 0
	goto b
o:
	if j == 0 {
		t = c
		u = k
		v = l
		w = n
		e = p
		f = q
		g = r
		h = c
		goto c
	}
	x = 81
	goto e
f:
	t = j
	u = k
	v = l
	w = n
	e = p
	f = q
	g = r
	h = s
	goto c
n:
	L = Fn28015(m, 8400498, i+1)
	a = m.M
	if L == 0 {
		goto o
	}
	goto f
m:
	K = Fn28015(m, 8762836, i+1)
	a = m.M
	if K != 0 {
		goto f
	}
	if k == 0 {
		t = j
		u = c
		v = l
		w = n
		e = p
		f = q
		g = c
		h = s
		goto c
	}
	x = 70
	goto e
l:
	J = Fn28015(m, 8969438, i+1)
	a = m.M
	if J != 0 {
		goto f
	}
	if l == 0 {
		t = j
		u = k
		v = c
		w = n
		e = p
		f = c
		g = r
		h = s
		goto c
	}
	x = 59
	goto e
k:
	I = Fn28015(m, 8755867, i+1)
	a = m.M
	if I != 0 {
		goto f
	}
	if n == 0 {
		t = j
		u = k
		v = l
		w = c
		e = c
		f = q
		g = r
		h = s
		goto c
	}
	x = 48
	goto e
a:
	return 0
g:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 268
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+144))
	E = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = l0 + 300
	U = Fn15993(m, h, d+8, E, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto p
	}
q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = F
	o = F
	goto b
h:
	if f == 0 {
		goto i
	}
	X = Fn15974(m, f, l0+308)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto i
	}
	o = 0
	goto b
p:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if W == E {
		goto h
	}
	goto q
i:
	if g == 0 {
		goto d
	}
	Z = Fn15974(m, g, l0+304)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto d
	}
	o = 0
	goto b
}
func Fn19831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, g, C, D, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, E, b, c, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, e, x, y, z, f, W, A, X, Y, B int32
	if l2 != 0 {
		goto a
	}
b:
	return
a:
	d = 0
c:
	g = int32(uint32(d) >> 3)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+10)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+11)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+15)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	b = 1
	c = 7
	F = w<<(uint(b)%32) | int32(uint32(v)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+14)) = uint8(F)
	G = u<<(uint(b)%32) | int32(uint32(w)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+13)) = uint8(G)
	H = t<<(uint(b)%32) | int32(uint32(u)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+12)) = uint8(H)
	I = s<<(uint(b)%32) | int32(uint32(t)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+11)) = uint8(I)
	J = r<<(uint(b)%32) | int32(uint32(s)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+10)) = uint8(J)
	K = q<<(uint(b)%32) | int32(uint32(r)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(K)
	L = p<<(uint(b)%32) | int32(uint32(q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(L)
	N = o<<(uint(b)%32) | int32(uint32(p)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(N)
	O = n<<(uint(b)%32) | int32(uint32(o)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(O)
	P = l<<(uint(b)%32) | int32(uint32(n)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(P)
	Q = k<<(uint(b)%32) | int32(uint32(l)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(Q)
	R = j<<(uint(b)%32) | int32(uint32(k)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(R)
	S = int32(uint32(j)>>(uint(c)%32))&b | i<<(uint(b)%32)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(S)
	T = int32(uint32(i)>>(uint(c)%32))&b | h<<(uint(b)%32)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	V = D<<(uint(b)%32) | int32(uint32(h)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(V)
	e = d & c
	x = C << (uint(e) % 32) << 24 >> 31 & -128
	y = U ^ x
	if l5 != 0 {
		goto e
	}
	z = x
f:
	f = 1
	W = int32(uint32(z)>>7)&f | v<<(uint(f)%32)
	*(*uint8)(unsafe.Add(a, uint32(l4)+15)) = uint8(W)
	A = l1 + g
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Y = X&(int32(-129)>>(uint(e)%32)) | int32(uint32(y&128)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Y)
	B = d + f
	if l2 != B {
		d = B
		goto c
	}
	goto b
d:
	return
e:
	z = y
	goto f
}
func Fn19885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, q, r, k, s, g, t, h, u, l, v, w, n, x, y, z int32
	var o, A, c, d, e, B, C, D, E, F, p, G, i, f, H, I int32
	var J, K, L, N, b int32
	var O, P, Q, R int64
	j = 0
	if l1 == j {
		b = j
		goto b
	}
	if l1 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	r = *(*int32)(unsafe.Add(a, _consts[112]))
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, _consts[113]))
	Q = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	R = *(*int64)(unsafe.Add(a, _consts[114]))
	k = base.B2i32(base.I64_extend_i32_u(q^r)|(O^P|(Q^R)) == 0)
h:
	if k != 0 {
		b = j
		goto b
	}
	if l1 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = s
j:
	if l1 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = t
l:
	if l1 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = u
n:
	if h < 0 {
		goto o
	}
	if l != 1 {
		goto p
	}
	c = 0
	switch g - 672 {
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
	switch g - 1094 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if g != 64 {
		b = c
		goto b
	}
	d = 23762171
	e = 11
c:
	B = Fn18739(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		b = c
		goto b
	}
	if h != 20 {
		goto w
	}
x:
	if l1 == 0 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = F
z:
	if p != 911 {
		b = c
		goto b
	}
	if l1 == 0 {
		goto A
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = G
B:
	switch i - 672 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		f = 23762272
		goto d
	default:
	}
	switch i - 1094 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if i == 64 {
		goto e
	}
	b = c
b:
	return b
g:
	k = 1
	goto h
i:
	g = 64
	goto j
k:
	h = 20
	goto l
m:
	l = 1
	goto n
o:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8974444, 308, 8531562)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 4, 150, n, n)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
p:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974444, 312, 8531562)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 4, 139, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
v:
	d = 23762257
	e = 15
	goto c
u:
	d = 23762242
	e = 15
	goto c
s:
	d = 23762227
	e = 15
	goto c
r:
	d = 23762212
	e = 15
	goto c
q:
	d = 23762197
	e = 15
	goto c
t:
	d = 23762182
	e = 15
	goto c
w:
	D = Fn18737(m, l0, 2, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		b = c
		goto b
	}
	goto x
y:
	p = 911
	goto z
e:
	if g != 64 {
		goto H
	}
f:
	L = Fn18740(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = base.B2i32(L != 0)
	goto b
d:
	H = Fn18734(m, l0, 1, f, 28)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		b = c
		goto b
	}
	goto e
G:
	f = 23762432
	goto d
F:
	f = 23762400
	goto d
E:
	f = 23762368
	goto d
D:
	f = 23762336
	goto d
C:
	f = 23762304
	goto d
A:
	i = 64
	goto B
H:
	J = Fn18734(m, l0, 0, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		b = c
		goto b
	}
	goto f
	goto f
}
func Fn19926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, k, e, l, n, h, o, c, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, i, f, H, d, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var j int32
	_, _, _, _ = A, C, U, W
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	g = l0 + l1*40
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if k == 0 {
		goto g
	}
	f = l0
h:
	H = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if H == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(I) <= uint32(d) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(J) <= uint32(d) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(L) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
b:
	j = f + 40
	if uint32(j) < uint32(g) {
		f = j
		goto h
	}
d:
	return
g:
	e = l0
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if l&144 != 0 {
		goto k
	}
	h = e + 24
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+32)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(p) <= uint32(c) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(q) <= uint32(c) {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(s) {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
n:
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(e+16))) = uint16(G)
l:
	i = e + 40
	if uint32(i) < uint32(g) {
		e = i
		goto j
	}
	goto d
k:
	Fn20049(m, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto n
	}
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if u != 0 {
		goto o
	}
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[115]))
	if w != 0 {
		goto p
	}
q:
	E = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto c
o:
	Fn19923(m, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
p:
	x = *(*int32)(unsafe.Add(a, _consts[117]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25704416
	B = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = B - y
	C = 25704452
	D = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = D - 1
	goto q
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if O != 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, _consts[115]))
	if Q != 0 {
		goto s
	}
t:
	Y = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[Y].(func(*base.Module, int32))(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
r:
	Fn19923(m, b, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
s:
	R = *(*int32)(unsafe.Add(a, _consts[117]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 25704416
	V = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = V - S
	W = 25704452
	X = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = X - 1
	goto t
}
func Fn19942(m *base.Module, l0 int64, l1 int32) float64 {
	a := m.M
	var A, e float64
	var aC, f, B, C, k, l, g, D, E, n, F, G, H, I, o, J int32
	var K, aD, L, N, O, P, Q, R, p, S, aE, T int32
	var U, aF, aG, V, W, aH, q, X, c, r, b, Y, Z, s, aa, ab int64
	var ac, ad, ae, t, af, u, ag, ah, h, ai, d, aj, ak, i, v, al int64
	var w, am, an, x, y, ao, ap, aq, ar, as, at, au, j, av, aw, z int64
	var ax, ay, az, aA, aB int64
	A = float64(0)
	aC = m.G0
	f = aC - 16
	m.G0 = f
	if l1 < -348 {
		e = A
		goto a
	}
	if 347 < l1 {
		goto d
	}
	U = base.I64_clz(l0)
	B = base.I32_wrap_i64(U)
	C = l1 * 108853 >> 15
	k = B - C - 11
	if 1075 <= k {
		goto e
	}
	l = k
f:
	g = f + 12
	if l1 < 0 {
		goto g
	}
	if uint32(l1) <= 26 {
		goto h
	}
	H = 27
	I = base.I32_div_u_s(l1, H)
	o = I + 13
	V = *(*int64)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[120])))
	J = l1 - I*H
	if J != 0 {
		N = J
		q = V
		O = o
		goto c
	}
	W = V
	K = o
i:
	aD = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	h = W
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = h + base.I64_extend_i32_u(base.B2i32(p != 0))
	d = 32
	aj = int64(uint64(ai) >> (uint(d) % 64))
	ak = l0 << (uint(U) % 64)
	i = 4294967295
	v = ak & i
	al = aj * v
	w = int64(uint64(ak) >> (uint(d) % 64))
	am = ai & i
	an = am * w
	x = al&i + int64(uint64(am*v)>>(uint(d)%64)) + an&i
	y = int64(uint64(al)>>(uint(d)%64)) + aj*w + int64(uint64(an)>>(uint(d)%64)) + int64(uint64(x)>>(uint(d)%64))
	ao = -1
	ap = base.I64_extend_i32_u(B - (l + C) - 3)
	if y&(ao<<(uint(ap)%64)^ao) != 0 {
		goto j
	}
	if p != 0 {
		goto k
	}
	S = 0
l:
	aq = base.I64_extend_i32_u(S)
	ar = 32
	as = int64(uint64(int64(uint64(v*aq)>>(uint(ar)%64))+aq*w) >> (uint(ar) % 64))
	at = y - base.I64_extend_i32_u(base.B2i32(uint64(x&4294967295) < uint64(as)))
	au = base.I64_extend_i32_u(base.B2i32(1 < uint32(base.I32_wrap_i64(x)-base.I32_wrap_i64(as))))
m:
	j = int64(uint64(at) >> (uint(ap) % 64))
	aE = base.B2i32(36028797018963965 < uint64(j))
	T = l - aE
	if T < -971 {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	av = j | au
	aw = 1
	if 36028797018963965 < uint64(j) {
		goto n
	}
	z = av
o:
	ax = 2
	ay = 1
	az = z + int64(uint64(z)>>(uint(ax)%64))&ay + ay
	aA = int64(uint64(az) >> (uint(ax) % 64))
	if az&18014398509481984 != 0 {
		goto p
	}
	aB = aA
q:
	e = base.F64_reinterpret_i64(aB)
a:
	m.G0 = f + 16
	return e
d:
	e = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
e:
	if 1129 < uint32(k) {
		e = A
		goto a
	}
	l = 1074
	goto f
c:
	X = *(*int64)(unsafe.Add(a, uint32(N<<3)+uint32(_consts[121])))
	c = 4294967295
	r = X & c
	b = 32
	Y = int64(uint64(q) >> (uint(b) % 64))
	Z = r * Y
	s = int64(uint64(X) >> (uint(b) % 64))
	aa = q & c
	ab = s * aa
	ac = aa * r
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[122]))))
	ae = s * ad
	t = Z&c + ab&c + int64(uint64(ac)>>(uint(b)%64)) + int64(uint64(ae)>>(uint(b)%64)) + int64(uint64(ac&c+ae&c+int64(uint64(r*ad)>>(uint(b)%64)))>>(uint(b)%64))
	P = base.I32_wrap_i64(t)
	af = s * Y
	u = af&c + int64(uint64(Z)>>(uint(b)%64)) + int64(uint64(ab)>>(uint(b)%64)) + af&-4294967296 + int64(uint64(t)>>(uint(b)%64))
	if 0 <= u {
		goto r
	}
	ah = u
	R = P
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	h = ah
	goto b
t:
	L = 12 - n
	aH = *(*int64)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[120])))
	N = 27 - F
	q = aH
	O = L
	goto c
g:
	if l1 == -1 {
		goto u
	}
	D = 0 - l1
	E = 27
	n = base.I32_div_u_s(D, E)
	F = D - n*E
	if F != 0 {
		goto t
	}
	G = 13 - n
	aF = *(*int64)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[120])))
	W = aF
	K = G
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(g))) = -858993460
	h = -3689348814741910324
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	aG = *(*int64)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[121])))
	h = aG
	goto b
r:
	ag = 1
	Q = 1
	ah = int64(uint64(t)>>31)&ag | u<<(uint(ag)%64)
	R = P<<(uint(Q)%32) | Q
	goto s
j:
	at = y
	au = 1
	goto m
k:
	S = p ^ -1
	goto l
n:
	z = av&aw | int64(uint64(j)>>(uint(aw)%64))
	goto o
p:
	aB = aA&4607182418800017407 | base.I64_extend_i32_u(1075-T)<<52
	goto q
}
func Fn20008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, I, J, i, K, u, j, o, v, p, w, x, L, N, O int32
	var P, Q, R, y, S, d, g, T, U, V, W, X, Y, z, Z, aa int32
	var ab, ac, ad, ae, k, af, A, ag, B, l, ah, ai, aj, ak, q, C int32
	var c, e, al, n, am, an, ao, f, r int32
	var s, D, E, t, h, F, ap, G int64
	H = m.G0
	b = H - 16
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if i <= 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if i < j {
		goto h
	}
	o = j
i:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	s = base.I64_extend_i32_s(i)
	D = s * base.I64_extend_i32_u(l1)
	E = D - s
	t = base.I64_extend_i32_s(j)
	p = base.I32_wrap_i64(E)
	h = E
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	F = base.I64_div_s(h, t)
	x = base.I32_wrap_i64(F)
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	Q = base.I32_div_u_s(L, P)
	if x == Q {
		f = w
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+220))
	y = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, x+1, b+12, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if T&4 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+28))
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(U) < uint32(V) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if W == 0 {
		A = d
		goto k
	}
	X = Fn20013(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = X
e:
	if k != 0 {
		c = k
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = af
k:
	ap = base.I64_rem_s(h, s)
	ag = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = ag - base.I32_wrap_i64(t*F) + p
	if o != 0 {
		goto l
	}
m:
	l = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(l)
	if l3 != 0 {
		c = l
		goto b
	}
	if h != 0 {
		c = l
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	q = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	C = 8
	*(*int32)(unsafe.Add(a, uint32(B+28))) = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(C)%32)) ^ base.I32_rotr(q, C)
	c = l
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		f = c
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if al&32 != 0 {
		goto n
	}
	Fn19977(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = c
c:
	if f != 0 {
		r = f
		goto f
	}
	G = h + t
	if G < D {
		p = p + j
		h = G
		goto j
	}
	r = f
f:
	m.G0 = b + 16
	return r
g:
	r = 0
	goto f
h:
	o = i
	goto i
a:
	return 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if z != 0 {
		c = z
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+156))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+168))
	if uint32(aa) < uint32(Z) {
		goto o
	}
	ad = Fn20015(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = ad
	goto e
o:
	ab = Fn20014(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = ab
	goto e
l:
	base.MemoryCopy(m, B, l2+base.I32_wrap_i64(ap), o)
	goto m
n:
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(n)+144))
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = an - 1
	f = c
	goto c
}
func Fn20163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var c, w, e, j, k, l, x, n, y, h, o, p, z, q, A, f int32
	var r, i, B, C, D, E, s, F, t, g, G, H, u, b, I, J int32
	var K, v, L, d int32
	c = l2
	w = m.G0
	e = w - 16
	m.G0 = e
	if l1 == 0 {
		goto c
	}
	if l7 != 0 {
		goto g
	}
	j = 0
h:
	if j != 0 {
		goto c
	}
	k = 0
	if base.B2i32(l7 == k) == base.B2i32(l6 != k) {
		goto c
	}
	if uint32(c-1001) < 4294966294 {
		goto c
	}
	l = 0
	if base.B2i32(l8 == l)^base.B2i32(l9 == l) != 0 {
		goto c
	}
	x = Fn28022(m, l1)
	a = m.M
	if x&1073741568 == 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 189341
	*(*int32)(unsafe.Add(a, uint32(e))) = 8796958
	n = 21
	Fn19918(m, n, 9006668, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = n
b:
	m.G0 = e + 16
	return d
i:
	h = l3 & 54003712
	o = l3 & 7
	switch o - 1 {
	case 0, 1, 2:
		f = o
		goto d
	case 3:
		goto j
	case 4:
		goto k
	default:
	}
	f = 1
d:
	r = 0
	i = Fn20165(m, l0, l1, c, f, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if C&3 != f {
		goto e
	}
	D = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	if c != D {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if E != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto f
	}
	g = t
m:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(g)+152)))
	H = G&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(g)+152)) = uint16(H)
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if u != 0 {
		g = u
		goto m
	}
f:
	b = Fn20165(m, l0, l1, c, f, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	Fn20045(m, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l10 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l10
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	if l5 != 0 {
		goto q
	}
	v = l6
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L&3 | h ^ 2097152
	d = 0
	goto b
g:
	j = l5
	goto h
a:
	return 0
k:
	p = Fn20163(m, l0, l1, c, h|1, l4, l5, l6, l7, l8, l9, l10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto b
	}
	q = Fn20163(m, l0, l1, c, h|2, l4, l5, l6, l7, l8, l9, l10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto b
	}
	f = 3
	goto d
j:
	f = 2
	goto d
e:
	if l5|l7 == 0 {
		d = r
		goto b
	}
	goto f
l:
	s = 5
	Fn19997(m, l0, s, 8504574, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = s
	goto b
n:
	d = 7
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(l10)))
	*(*int32)(unsafe.Add(a, uint32(l10))) = K + 1
	goto p
q:
	v = l5
	goto r
}
func Fn20466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, u, v, d, w, x, y, h, z, A, B, b, C int32
	var D, E, F, G, H, I, J, K, L, N, i, j, O, P, Q, e int32
	var R, S, k, T, U, V, W, X, Y, Z, aa, ab, ac, ad, l, ae int32
	var af, n, f, ag int32
	var g, o, c, p int64
	_, _, _, _ = G, I, Y, aa
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto f
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	o = base.I64_extend_i32_u(l1)
	if uint64(o) < uint64(g) {
		goto g
	}
	c = o + g + 10
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s != 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Q - 8
	R = Fn19928(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, _consts[115]))
	if U != 0 {
		goto l
	}
m:
	ac = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[ac].(func(*base.Module, int32))(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	af = ae | l
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(af)
	f = 7
b:
	ag = m.G0
	m.G0 = ag + 32
	return f
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = g << 1
	goto h
c:
	f = n
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	n = 0
	goto c
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if t != 0 {
		n = 1
		goto c
	}
	u = Fn19928(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto n
	}
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	y = x | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(y)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto p
	}
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = B - 8
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	if 2 <= uint64(p) {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, _consts[115]))
	if C != 0 {
		goto s
	}
t:
	K = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
	f = 7
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	i = d + 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto v
	}
w:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto d
a:
	return 0
n:
	d = Fn19930(m, c+9)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d != 0 {
		goto u
	}
	goto o
p:
	Fn20064(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(b))) = p - 1
	goto e
s:
	D = *(*int32)(unsafe.Add(a, _consts[117]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25704416
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = H - E
	I = 25704452
	J = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = J - 1
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, i, O, j)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + 8
	goto d
j:
	k = Fn19932(m, e, c+9)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if k != 0 {
		goto x
	}
	goto k
l:
	V = *(*int32)(unsafe.Add(a, _consts[117]))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 25704416
	Z = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = Z - W
	aa = 25704452
	ab = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = ab - 1
	goto m
}
func Fn20852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, H, b, c, t, u, I, J, K, L, d, i, v, N, l, w int32
	var x, e, f, j, O, n, o, p, y, z, P, Q, R, A, S, q int32
	var r, T, U, B, V, C, W, X, Y, D, k, s, E, Z, aa, F int32
	var g, ab, ac, G, ad, ae, af int32
	_ = ae
	h = 0
	H = m.G0
	b = H - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == h {
		d = h
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	u = 514
	if t&u != u {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if I != 1 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = J
c:
	if d != 0 {
		goto h
	}
	i = 9357320
i:
	v = 8574210
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(N)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w <= 0 {
		g = v
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	e = h
j:
	f = x + e<<4
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	n = i
	o = O
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p == y {
		goto l
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[124]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[124]))))
	if X != Y {
		goto m
	}
n:
	D = 1
	n = n + D
	o = o + D
	goto k
f:
	if t&1 != 0 {
		d = h
		goto c
	}
	K = Fn19937(m, c, 1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		d = K
		goto c
	}
b:
	return
h:
	i = d
	goto i
g:
	m.G0 = b + 144
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ab = Fn19949(m, 128, b+16, g, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = Fn19988(m, ad, ab, -1, G, -1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto g
o:
	g = 8567711
	goto a
e:
	goto o
d:
	F = e + 1
	if F != w {
		e = F
		goto j
	}
	g = v
	goto a
m:
	if e != 0 {
		goto d
	}
	k = 0
p:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[125]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	if s == E {
		goto q
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[124]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[124]))))
	if Z != aa {
		goto d
	}
r:
	k = k + 1
	goto p
l:
	if p != 0 {
		goto n
	}
	if uint32(e) < 2 {
		goto e
	}
	z = 8930772
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if P != 0 {
		g = z
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if Q != 0 {
		g = z
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+28))
	A = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if A != 0 {
		goto s
	}
t:
	Fn20044(m, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	Fn20022(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto g
s:
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = A
u:
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	T = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if S == T {
		goto v
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B != 0 {
		q = B
		goto u
	}
	goto t
v:
	U = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = U
	goto w
q:
	if s != 0 {
		goto r
	}
	goto e
	goto e
}
func Fn20881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, u, v, w, x, c, n, f, q int64
	var r, y, g, o, H, I, z, J, K, L, i, A, N, O, j, P int32
	var Q, B, p, h, b, k, R, S, C, T, U, V, D, d, e, E int32
	var F, W, X, Y, Z, s, l, G, aa, ab int32
	t = 0
	if 0 < l1 {
		goto j
	}
	w = t
k:
	N = Fn19928(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	x = base.I64_extend_i32_s(l3)
	j = Fn19930(m, x*base.I64_extend_i32_s(l1-1)+w+1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	if 0 < l1 {
		goto l
	}
	q = 0
m:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(q)))) = uint8(aa)
	Fn20071(m, l0, j, q, 14052, 16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
j:
	r = l2
	u = t
	y = l1
n:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if o&2 == 0 {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if H != 1 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = I
b:
	v = u + base.I64_extend_i32_s(i)
	A = y - 1
	if A != 0 {
		r = r + 4
		u = v
		y = A
		goto n
	}
	w = v
	goto k
f:
	if o&16 != 0 {
		goto o
	}
	if o&1 != 0 {
		i = 0
		goto b
	}
	K = Fn20054(m, g, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o&1024 == 0 {
		i = z
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	i = J + z
	goto b
a:
	return
l:
	B = l1
	p = l2
	c = 0
	h = 0
p:
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&-6148914691236517206 != 0 {
		f = c
		l = h
		goto c
	}
	if k&2 == 0 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if R != 1 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = b
	e = S
d:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	F = 514
	if E&F != F {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if W != 1 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = X
q:
	if s == 0 {
		f = c
		l = h
		goto c
	}
	if l3 <= 0 {
		n = c
		goto i
	}
	if h == 0 {
		n = c
		goto i
	}
	if l3 != 0 {
		goto r
	}
s:
	n = c + x
i:
	if e != 0 {
		goto t
	}
u:
	f = n + base.I64_extend_i32_s(e)
	l = 1
c:
	G = B - 1
	if G != 0 {
		B = G
		p = p + 4
		c = f
		h = l
		goto p
	}
	q = f
	goto m
e:
	Fn20064(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
g:
	if k&16 != 0 {
		goto v
	}
	if k&1 != 0 {
		d = b
		e = 0
		goto d
	}
	U = Fn20054(m, b, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D == 0 {
		f = c
		l = h
		goto c
	}
	d = D
	e = U
	goto d
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k&1024 == 0 {
		d = b
		e = C
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	d = b
	e = T + C
	goto d
h:
	if E&1 != 0 {
		f = c
		l = h
		goto c
	}
	Y = Fn19937(m, d, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = Y
	goto q
r:
	base.MemoryCopy(m, j+base.I32_wrap_i64(c), l4, l3)
	goto s
t:
	base.MemoryCopy(m, j+base.I32_wrap_i64(n), s, e)
	goto u
}
func Fn21142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, x, y, c, f, j, z, G, H, p, d, I, q, J, K, L int32
	var N, A, O, k, B, P, Q, b, R, r, s, t, g, S, h, C int32
	var D, T, U, l, V, E, n, o, u, W, X, Y, e, F int32
	var i, v int64
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == w {
		goto g
	}
	F = x
h:
	return F
g:
	y = 32768
	if y <= l3 {
		goto i
	}
	c = l3
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1&1 == 0 {
		goto c
	}
	if j <= 0 {
		goto c
	}
	z = 7
	G = Fn19928(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = z
		goto b
	}
	p = c + 37
	d = Fn19930(m, base.I64_extend_i32_u(p))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		e = z
		goto b
	}
	if p != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	q = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	if c != 0 {
		goto n
	}
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if K != 0 {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = f + N*24 + 16
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(A))) = d
r:
	e = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	F = e
	goto h
i:
	c = y
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = s + 1
	t = r + s*24
	g = t + 20
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	*(*int64)(unsafe.Add(a, uint32(t+28))) = v
	*(*int64)(unsafe.Add(a, uint32(t+36))) = v
	if l3 < 0 {
		goto s
	}
	h = c
t:
	C = 0
	D = 7
	T = Fn19928(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto u
	}
	l = Fn19930(m, base.I64_extend_i32_s(h)+1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l == 0 {
		goto v
	}
	if h != 0 {
		goto w
	}
x:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l+h))) = uint8(E)
	n = l
	o = E
	u = 1
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	if u == 0 {
		e = o
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+60))
	if X == 0 {
		e = o
		goto b
	}
	Y = Fn28022(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	goto r
f:
	B = 7
	P = Fn19928(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = B
		goto b
	}
	b = Fn19932(m, f, base.I64_extend_i32_u(k*24+236))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		e = B
		goto b
	}
	if f == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	r = b
	s = k
	goto d
k:
	k = w
	goto f
c:
	if j&7 == 0 {
		k = j
		goto f
	}
	r = f
	s = j
	goto d
a:
	return 0
l:
	base.MemoryFill(m, d, int32(0), p)
	goto m
n:
	base.MemoryCopy(m, q, l2, c)
	goto o
p:
	L = Fn28022(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	goto q
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	goto z
s:
	S = Fn28022(m, l2)
	a = m.M
	h = S
	goto t
u:
	n = 0
	o = D
	u = C
	goto e
v:
	n = 0
	o = D
	u = C
	goto e
w:
	base.MemoryCopy(m, l, l2, h)
	goto x
}
func Fn21232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aT, k, aU, aV, aW, P, Q, b, R, aX, aY, d, z, S, T, U int32
	var A, V, l, W, p, X, B, Y, Z, C, q, aa, ab, ac, ad, ae int32
	var af, aZ, ag, e, r, D, ah, E, ai, aj, ak, f, g, F, al, am int32
	var an, G, ao, n, ap, s, aq, H, ar, as, I, t, at, au, av, aw int32
	var ax, ay, a0, az, h, a1, u, c, a2, aA, J, aB, aC, aD, i, K int32
	var aE, aF, aG, L, aH, o, aI, v, aJ, N, aK, aL, O, w, aM, aN int32
	var aO, aP, aQ, aR, a3, aS, j, a4, x, y, a5 int32
	aT = m.G0
	k = aT - 16
	m.G0 = k
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+68))
	if aW != 2 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a2) <= uint32(c) {
		goto i
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	J = aA & 255
	if 0 <= aA {
		x = J
		y = 1
		goto d
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	aC = aB & 255
	if 0 <= aB {
		goto j
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= aD {
		goto k
	}
	i = k + 8
	K = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= K {
		goto l
	}
	aE = 255
	aF = K & aE
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	L = aG & aE
	if 0 <= aG {
		goto m
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	o = (aH&127 | aF<<14) & 2080895
	if 0 <= aH {
		goto n
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	v = (L<<14 | aI&127) & 2080895
	if 0 <= aI {
		goto o
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	N = aJ | o<<14
	aK = base.I32_extend8_s(aJ)
	if 0 <= aK {
		goto p
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	O = aL&255 | v<<14
	w = v | o<<7
	if 0 <= aL {
		goto q
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	aN = aM&255 | N<<14
	if 0 <= aM {
		goto r
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aQ = aP&255 | O<<14
	aR = aN & 2080895
	if 0 <= aP {
		goto s
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aS = 15
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aQ<<8&532709120|(a3|aR<<(uint(aS)%32))) | base.I64_extend_i32_u(int32(uint32(aK)>>3)&aS|w<<4)<<32
	j = 9
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = a4 & 2147483647
	y = j
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + y
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + a5 - 2
e:
	m.G0 = k + 16
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(P) < uint32(Q) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto e
v:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	E = ah & 255
	if 0 <= ah {
		goto w
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	aj = ai & 255
	if 0 <= ai {
		goto x
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if 0 <= ak {
		goto y
	}
	f = b + 1
	g = k + 8
	F = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= F {
		goto z
	}
	al = 255
	am = F & al
	an = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	G = an & al
	if 0 <= an {
		goto A
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	n = (ao&127 | am<<14) & 2080895
	if 0 <= ao {
		goto B
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	s = (G<<14 | ap&127) & 2080895
	if 0 <= ap {
		goto C
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	H = aq | n<<14
	ar = base.I32_extend8_s(aq)
	if 0 <= ar {
		goto D
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	I = as&255 | s<<14
	t = s | n<<7
	if 0 <= as {
		goto E
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	au = at&255 | H<<14
	if 0 <= at {
		goto F
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ax = aw&255 | I<<14
	ay = au & 2080895
	if 0 <= aw {
		goto G
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	az = 15
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ax<<8&532709120|(a0|ay<<(uint(az)%32))) | base.I64_extend_i32_u(int32(uint32(ar)>>3)&az|t<<4)<<32
	h = 9
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1 & 2147483647
	u = h
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + u + 1
	goto e
t:
	b = P
H:
	R = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if R == 1 {
		goto v
	}
	if 0 <= R {
		r = 1
		goto g
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= aX {
		r = 2
		goto g
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= aY {
		r = 3
		goto g
	}
	d = k + 8
	z = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= z {
		goto I
	}
	S = 255
	T = z & S
	U = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	A = U & S
	if 0 <= U {
		goto J
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	l = (V&127 | T<<14) & 2080895
	if 0 <= V {
		goto K
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	p = (A<<14 | W&127) & 2080895
	if 0 <= W {
		goto L
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	B = X | l<<14
	Y = base.I32_extend8_s(X)
	if 0 <= Y {
		goto M
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	C = Z&255 | p<<14
	q = p | l<<7
	if 0 <= Z {
		goto N
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	ab = aa&255 | B<<14
	if 0 <= aa {
		goto O
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	ae = ad&255 | C<<14
	af = ab & 2080895
	if 0 <= ad {
		goto P
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ag = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ae<<8&532709120|(aZ|af<<(uint(ag)%32))) | base.I64_extend_i32_u(int32(uint32(Y)>>3)&ag|q<<4)<<32
	e = 9
c:
	r = e
g:
	D = r + b
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if uint32(D) < uint32(Q) {
		b = D
		goto H
	}
	goto u
I:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(z) & 255
	e = 1
	goto c
J:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(T<<7&16256 | A)
	e = 2
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(l | A<<7&16256)
	e = 3
	goto c
L:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(p | l<<7)
	e = 4
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(B|p<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	e = 5
	goto c
N:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(C|B<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
	e = 6
	goto c
O:
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ab&-266354561|C<<(uint(ac)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
	e = ac
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ae&-266354561|af<<7) | base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
	e = 8
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	u = 1
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E<<7&16256 | aj
	u = 2
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj<<7&16256 | E<<14&2080768 | ak
	u = 3
	goto f
z:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(F) & 255
	h = 1
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(am<<7&16256 | G)
	h = 2
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(n | G<<7&16256)
	h = 3
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(s | n<<7)
	h = 4
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(H|s<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	h = 5
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(I|H<<7&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
	h = 6
	goto b
F:
	av = 7
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(au&-266354561|I<<(uint(av)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>11))<<32
	h = av
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ax&-266354561|ay<<7) | base.I64_extend_i32_u(int32(uint32(t)>>4))<<32
	h = 8
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	goto e
j:
	x = J<<7&16256 | aC
	y = 2
	goto d
k:
	x = aC<<7&16256 | J<<14&2080768 | aD
	y = 3
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(K) & 255
	j = 1
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aF<<7&16256 | L)
	j = 2
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(o | L<<7&16256)
	j = 3
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(v | o<<7)
	j = 4
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(N|v<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	j = 5
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(O|N<<7&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	j = 6
	goto a
r:
	aO = 7
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aN&-266354561|O<<(uint(aO)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
	j = aO
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aQ&-266354561|aR<<7) | base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
	j = 8
	goto a
}
func Fn21276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, e, v, w, x, y, f, z, g, h, c, A, B, i, C int32
	var D, E, F, j, G, k, l, H, n, I, o, p, q, J, K, L int32
	var r, s, N, O, P, t, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	var d, ae, af int64
	_, _, _, _ = x, U, X, aa
	u = m.G0
	b = u - 80
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	e = Fn21278(m, b+28, 9268327, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	f = 7
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == f {
		goto g
	}
	g = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	h = -1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c = Fn21278(m, b+28, 9064221, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	i = h + B
	C = base.I32_div_s(i, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	if i <= 1 {
		goto j
	}
	E = Fn19972(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 100 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if j == 0 {
		goto d
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if uint32(G) < 2 {
		goto d
	}
	n = j + 40
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p == 0 {
		goto l
	}
m:
	K = Fn19983(m, o, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = K
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = base.I32_wrap_i64(int64(base.Ui64(int64(1347440720))>>(uint(base.I64_extend_i32_u(I&63))%64))) & 1
c:
	s = Fn19978(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s == 11 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < O {
		goto o
	}
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	U = Fn19978(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = Fn19978(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = Fn19978(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l3))) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
		m.G0 = b + 80
		return ad
	}
a:
	return 0
f:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	x = Fn19978(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 1 - w
	goto i
g:
	g = f
	goto h
j:
	Fn21279(m, b+28, 8851104, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 25
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = l
	Fn19992(m, k, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 23768744
	goto k
l:
	q = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if J == q {
		r = q
		goto n
	}
	goto m
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto q
	}
e:
	ae = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	Fn21281(m, b+28, 8890741, ae)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	af = int64(*(*int32)(unsafe.Add(a, uint32(b)+64)))
	Fn21281(m, b+28, 8462756, af)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
q:
	t = 0
	Fn21280(m, b+28, t, t, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, c, G, n, H, I, J, s, h, t, K, L, u, N, O int32
	var P, Q, v, R, w, S, o, i, x, j, T, k, U, y, z, f int32
	var V, W, X, Y, A, p, g, Z, aa, ab, B, C, q, ac, D, ad int32
	var ae, af, r, E, ag, ah, d, e, ai, aj, l int32
	_, _, _ = O, ae, ah
	F = m.G0
	b = F - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	c = Fn27962(m, l1, 8425811)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if c == 0 {
		goto g
	}
	n = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if H < n {
		goto h
	}
	J = Fn27949(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if J == 0 {
		h = s
		goto e
	}
	Fn27950(m, c)
	a = m.M
	h = s
e:
	if h < 0 {
		goto i
	}
	t = h
j:
	K = Fn12044(m, t, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		l = n
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u&61440 != 32768 {
		l = n
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = Fn27952(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v = 0
	R = Fn12060(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	w = Fn21835(m, l0, b+176, 41)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w != 0 {
		d = w
		e = v
		goto b
	}
	o = b + 224
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	i = 0
	x = Fn28022(m, l1)
	a = m.M
	if x == i {
		f = i
		goto d
	}
	j = x
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j+(l1-1)))))
	if T == 47 {
		goto l
	}
	z = j - 1
	if z != 0 {
		j = z
		goto k
	}
	f = i
d:
	V = Fn22169(m, b+224, l1, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto m
	}
n:
	d = 27
	e = 0
b:
	ai = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[ai].(func(*base.Module, int32))(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = d
c:
	m.G0 = b + 240
	return l
a:
	return 0
g:
	d = 23
	e = 0
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = I
	goto e
i:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	t = -1
	goto j
l:
	k = j
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l1-1)))))
	if U != 47 {
		goto p
	}
	y = k - 1
	if y != 0 {
		k = y
		goto o
	}
	f = i
	goto d
p:
	f = k
	goto d
f:
	A = 27
	p = *(*int32)(unsafe.Add(a, uint32(b+224)))
	if p == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 176
	g = Fn21687(m, 8627316, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[aa].(func(*base.Module, int32))(m, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		d = A
		e = 0
		goto b
	}
	B = 384
	if Q != R {
		goto r
	}
	C = u | B
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	q = Fn12042(m, g, 268455936, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if q != -1 {
		goto t
	}
u:
	d = 23
	e = g
	goto b
m:
	if f == 0 {
		goto f
	}
	X = Fn22169(m, b+224, 9216739, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	goto n
q:
	d = A
	e = 0
	goto b
r:
	C = B
	goto s
t:
	D = Fn27944(m, q, 8425811)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	if D != 0 {
		goto v
	}
	ae = Fn12030(m, q)
	a = m.M
	af = m.G0
	r = af - 16
	m.G0 = r
	E = Fn27799(m, g, r+12, 25711556, 25711560, 1)
	a = m.M
	if E == -1 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, _consts[68]))
	ah = Fn27795(m, E, ag)
	a = m.M
x:
	m.G0 = r + 16
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	l = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, _consts[1])) = 44
	goto x
}
func Fn21518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, q, b, r, l, s, t, u, v, w, x, y, z, A, B, C int32
	var c, D, E, F, d, n, o, G, H, I, J, f, K, L, h, N int32
	var O, p, i, j, P, Q, R int32
	var g, k int64
	e = 0
	q = m.G0
	b = q - 2144
	m.G0 = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if r&8 == e {
		c = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if l != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[127]))
	if u <= 0 {
		c = e
		goto b
	}
e:
	g = *(*int64)(unsafe.Add(a, uint32(l0)+1528))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= k {
		goto f
	}
	if 0 <= g {
		goto g
	}
	B = Fn21683(m, b+96, 2048, 9294967, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
b:
	if l1 != 0 {
		goto h
	}
	d = c
i:
	if l2 == 0 {
		f = d
		goto c
	}
	n = 2048 - d
	o = b + 96 + d
	if 0 < l3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	I = Fn21683(m, o, n, 9294984, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I + d
c:
	K = Fn21679(m, b+96+f, 2048-f, l4, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K + f
	if 2046 <= uint32(h) {
		goto k
	}
	p = h
	i = h + 1
l:
	j = b + 96
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(P)
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(j+p))) = uint8(Q)
	Fn21515(m, l0, j, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = b + 2144
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if s <= 0 {
		c = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	if 0 < t {
		goto e
	}
	c = e
	goto b
f:
	if 0 <= g {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	x = Fn21683(m, b+96, 2048, 9294974, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	v = Fn21683(m, b+96, 2048, 9295017, b+48)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = v
		goto b
	}
a:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	z = Fn21683(m, b+96, 2048, 9295007, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = Fn21683(m, b+96+c, 2048-c, 9294984, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E + c
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	G = Fn21683(m, o, n, 9295030, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G + d
	goto c
k:
	N = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+2141)) = uint8(N)
	O = 11822
	*(*uint16)(unsafe.Add(a, uint32(b)+2139)) = uint16(O)
	p = 2046
	i = 2047
	goto l
}
func Fn21624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var B, k, C, e, D, f, E, c, F, d, G, g, h, r, s, H int32
	var I, J, K, t, j, u, L, b, N, n, v, o, w, p, x, q int32
	var y, z, A, l, i int32
	B = l5
	k = 0
	if l0 != 0 {
		goto j
	}
	e = k
k:
	if l1 != 0 {
		goto l
	}
	f = k
m:
	if l2 != 0 {
		goto n
	}
	c = k
o:
	if l3 != 0 {
		goto p
	}
	d = k
q:
	if l4 != 0 {
		goto r
	}
	g = 0
s:
	h = *(*int32)(unsafe.Add(a, uint32(l6)))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r != 0 {
		goto t
	}
u:
	H = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Fn22181(m, h, H+36)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[J].(func(*base.Module, int32))(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
e:
	if l0 != 0 {
		goto b
	}
	if l1 != 0 {
		goto b
	}
	if c != 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	t = 0
	if g == t {
		l = t
		goto d
	}
b:
	j = 43
	if 8000000 < uint32(e) {
		i = j
		goto a
	}
	if 8000000 < uint32(f) {
		i = j
		goto a
	}
	if 8000000 < uint32(c) {
		i = j
		goto a
	}
	if 8000000 < uint32(d) {
		i = j
		goto a
	}
	if 8000000 < uint32(g) {
		i = j
		goto a
	}
	u = e + f + c + d + g
	L = *(*int32)(unsafe.Add(a, _consts[128]))
	b = m.T0[L].(func(*base.Module, int32, int32) int32)(m, 1, u+40)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if b == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 4
	n = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if e == 0 {
		goto f
	}
	v = e + 1
	if v == 0 {
		goto f
	}
	base.MemoryCopy(m, n, l0, v)
f:
	o = n + e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if f == 0 {
		goto g
	}
	w = f + 1
	if w == 0 {
		goto g
	}
	base.MemoryCopy(m, o, l1, w)
g:
	p = o + f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if c == 0 {
		goto h
	}
	x = c + 1
	if x == 0 {
		goto h
	}
	base.MemoryCopy(m, p, l2, x)
h:
	q = p + c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if d == 0 {
		goto i
	}
	y = d + 1
	if y == 0 {
		goto i
	}
	base.MemoryCopy(m, q, l3, y)
i:
	z = q + d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if g == 0 {
		l = b
		goto d
	}
	A = g + 1
	if A == 0 {
		l = b
		goto d
	}
	base.MemoryCopy(m, z, l4, A)
	l = b
d:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l
	i = 0
a:
	return i
j:
	C = Fn28022(m, l0)
	a = m.M
	e = C
	goto k
l:
	D = Fn28022(m, l1)
	a = m.M
	f = D
	goto m
n:
	E = Fn28022(m, l2)
	a = m.M
	c = E
	goto o
p:
	F = Fn28022(m, l3)
	a = m.M
	d = F
	goto q
r:
	G = Fn28022(m, l4)
	a = m.M
	g = G
	goto s
t:
	s = r - 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	if s != 0 {
		goto e
	}
	goto u
c:
	return 0
v:
	return 27
}
func Fn21845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, y, z, A, B, C, D, E, F, G, H, n, I, c, J, o int32
	var K, p, L, N, O, P, d, Q, R, j, S, q, T, U, V, W int32
	var e, X, Y, Z, aa, ab, ac, ad, ae, af, f, b, ag, ah, r, ai int32
	var aj, s, ak, g, k, t, l, u, al, am, an, ao, v int32
	var i, w, x int64
	h = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	z = y & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+159)) = uint8(z)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+157)))
	B = A & 63620
	*(*uint16)(unsafe.Add(a, uint32(l0)+157)) = uint16(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	D = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	G = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[G].(func(*base.Module, int32))(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = n
	I = m.G0
	c = I - 16
	m.G0 = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+277)))
	if J&128 == n {
		f = h
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if K&8 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[129]))
	if O <= 0 {
		goto b
	}
f:
	Fn21523(m, l1, 8520758, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	if o != 0 {
		goto g
	}
h:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+277)))
	U = T & 65407
	*(*uint16)(unsafe.Add(a, uint32(l1)+277)) = uint16(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+279)))
	W = V & 223
	*(*uint8)(unsafe.Add(a, uint32(l1)+279)) = uint8(W)
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if e == 0 {
		f = h
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+208)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.T0[Z].(func(*base.Module, int32, int32))(m, l1, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[126]))
	m.T0[ab].(func(*base.Module, int32))(m, e)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto i
	}
a:
	return 0
c:
	m.G0 = c + 16
	if f != 0 {
		goto d
	}
	b = l0 + 92
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	if ag&4 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if al == am {
		goto d
	}
	Fn21339(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
d:
	return f
e:
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if L <= 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[129]))
	if 0 < N {
		goto f
	}
	goto b
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	Fn21514(m, l1, 8962764, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = j
	goto c
g:
	d = o
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	j = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if j != 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q != 0 {
		d = q
		goto n
	}
	goto h
j:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+740))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+159)))
	aj = ai | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+159)) = uint8(aj)
	return f
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = s
	l = ak
	g = k
	t = l
o:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if u != 0 {
		k = u
		l = g
		g = k
		t = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto l
}
func Fn22385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, I, f, J, K, g, L, b, h, n, N, o, O, P, Q, p int32
	var R, S, T, U, q, r, s, c, d, i, t, e, u, v, w, x int32
	var V, W, X, y, Y, Z, aa, j, z, A, ab, ac, ad, B, ae, af int32
	var C, k, D, E, ag, F, ah, G, ai, aj, ak, al, am, H, an, ao int32
	var ap int32
	l = 0
	I = m.G0
	f = I - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l < J {
		goto d
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 0 < af {
		goto f
	}
c:
	ao = Fn22384(m, l0, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.G0 = f + 16
	return ao
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = L
	h = l
g:
	n = h << 2
	N = *(*int32)(unsafe.Add(a, uint32(g+152+n)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+28))
	p = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, N, o*O, o, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(S) < uint32(K-1) {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = base.I32_rem_u_s(U, q)
	if r != 0 {
		goto i
	}
	s = q
j:
	c = s
k:
	if c <= 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = l1 + n
	t = 0
	if c != 1 {
		goto l
	}
	z = t
m:
	if d == 0 {
		goto b
	}
	A = z << 2
	ab = *(*int32)(unsafe.Add(a, uint32(p+A)))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+A)))
	base.MemoryCopy(m, ab, ad, d)
b:
	B = h + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B < ae {
		b = b + 84
		h = B
		goto g
	}
	goto e
a:
	return 0
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = T
	goto k
i:
	s = r
	goto j
l:
	e = 0
	u = t
n:
	v = e + p
	w = 0
	x = base.B2i32(d == w)
	if x == w {
		goto o
	}
p:
	if x == 0 {
		goto q
	}
r:
	j = u + 2
	if c&2147483646 != j {
		e = e + 8
		u = j
		goto n
	}
	if c&1 == 0 {
		goto b
	}
	z = j
	goto m
o:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(W+e)))
	base.MemoryCopy(m, V, X, d)
	goto p
q:
	y = 4
	Y = *(*int32)(unsafe.Add(a, uint32(v+y)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+e+y)))
	base.MemoryCopy(m, Y, aa, d)
	goto r
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	k = l0 + 248
	D = 0
s:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = ag << 2
	ah = *(*int32)(unsafe.Add(a, uint32(C+152+F)))
	G = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, ah, G*ai, G, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+F))) = al
	H = D + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if H < an {
		k = k + 4
		D = H
		goto s
	}
	goto c
	goto c
}
func Fn22388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, J, f, K, L, g, N, b, h, n, O, o, P, Q, R, p int32
	var S, T, U, V, q, r, s, c, W, t, d, i, u, e, v, w int32
	var x, y, X, Y, Z, z, aa, ab, ac, j, A, B, ad, ae, af, C int32
	var ag, ah, D, k, E, F, ai, G, aj, H, ak, al, am, an, ao, I int32
	var ap, aq, ar int32
	l = 0
	J = m.G0
	f = J - 16
	m.G0 = f
	K = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l < K {
		goto d
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 0 < ah {
		goto f
	}
c:
	aq = Fn22384(m, l0, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.G0 = f + 16
	return aq
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = N
	h = l
g:
	n = h << 2
	O = *(*int32)(unsafe.Add(a, uint32(g+152+n)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	p = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, O, o*P, o, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(T) < uint32(L-1) {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = base.I32_rem_u_s(V, q)
	if r != 0 {
		goto i
	}
	s = q
j:
	c = s
k:
	if c <= 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = 1
	d = W << (uint(t) % 32)
	i = l1 + n
	u = 0
	if c != t {
		goto l
	}
	A = u
m:
	if d == 0 {
		goto b
	}
	B = A << 2
	ad = *(*int32)(unsafe.Add(a, uint32(p+B)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+B)))
	base.MemoryCopy(m, ad, af, d)
b:
	C = h + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if C < ag {
		b = b + 84
		h = C
		goto g
	}
	goto e
a:
	return 0
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = U
	goto k
i:
	s = r
	goto j
l:
	e = 0
	v = u
n:
	w = e + p
	x = 0
	y = base.B2i32(d == x)
	if y == x {
		goto o
	}
p:
	if y == 0 {
		goto q
	}
r:
	j = v + 2
	if c&2147483646 != j {
		e = e + 8
		v = j
		goto n
	}
	if c&1 == 0 {
		goto b
	}
	A = j
	goto m
o:
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+e)))
	base.MemoryCopy(m, X, Z, d)
	goto p
q:
	z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(w+z)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+e+z)))
	base.MemoryCopy(m, aa, ac, d)
	goto r
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	k = l0 + 248
	E = 0
s:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = ai << 2
	aj = *(*int32)(unsafe.Add(a, uint32(D+152+G)))
	H = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(D)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+28))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aj, H*ak, H, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+G))) = an
	I = E + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if I < ap {
		k = k + 4
		E = I
		goto s
	}
	goto c
	goto c
}
func Fn22403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, C, D, b, E, c, h, i, j, k, F, G, l, H, I, d int32
	var n, o, f, g, p, J, K, L, q, N, O, P, r, s, Q, R int32
	var t, S, u, v, w, x, T, U, y, V, z, A, B, W, X, Y int32
	e = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < e {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15016
	I = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if I <= 0 {
		goto b
	}
	d = 248
	n = e
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	f = *(*int32)(unsafe.Add(a, uint32(o)+24))
	g = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if 4 <= uint32(g) {
		goto f
	}
g:
	if 4 <= uint32(f) {
		goto h
	}
i:
	r = b + 84 + g<<2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto j
	}
	u = s
k:
	v = 0
	base.MemoryFill(m, u, v, int32(1028))
	w = b + 100 + f<<2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == v {
		goto l
	}
	z = x
m:
	A = 0
	base.MemoryFill(m, z, A, int32(1028))
	*(*int32)(unsafe.Add(a, uint32(d+b-220))) = A
	B = n + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if B < W {
		d = d + 4
		n = B
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	Y = m.G0
	m.G0 = Y + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15013
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15014
	E = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if E <= 0 {
		goto b
	}
	c = 248
	h = e
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	k = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn22401(m, l0, 1, k, b+52+k<<2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn22401(m, l0, 0, j, b+68+j<<2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+b-220))) = 0
	l = h + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if l < H {
		c = c + 4
		h = l
		goto n
	}
	goto b
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 50
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 50
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.T0[O].(func(*base.Module, int32))(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1028)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = t
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	y = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1028)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	z = y
	goto m
}
func Fn22638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, H, I, J, K, n, o, L, N, O, P, Q, R, S, T, b int32
	var d, U, c, V, p, W, X, Y, Z, aa, ab, ac, ad, q, r, s int32
	var e, t, u, ae, af, ag, ah, ai, f, g, h, v, i, aj, ak, al int32
	var j, k, w, am, x, y, z, an, A, B, C, D, ao, ap, E, aq int32
	var F, G, ar int32
	l = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < l {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+428))
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if o <= n {
		goto f
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto e
	}
	G = 0
h:
	ar = m.G0
	m.G0 = ar + 32
	return G
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < S {
		goto i
	}
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	E = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(E) < uint32(aq) {
		goto k
	}
	F = 4
l:
	G = F
	goto h
f:
	if n != o {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(N) < uint32(L) {
		goto c
	}
	goto g
a:
	return 0
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = T
	d = l
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if U == 0 {
		goto b
	}
	c = d << 2
	V = *(*int32)(unsafe.Add(a, uint32(K+96+c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+32))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, V, p*W, p, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(ab) < uint32(J-1) {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = base.I32_rem_u_s(ad, q)
	if r != 0 {
		goto o
	}
	s = q
p:
	e = s
q:
	if e <= 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	u = t + c
	ae = *(*int32)(unsafe.Add(a, uint32(u)+24))
	af = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if uint32(af) < uint32(ae) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+c)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	f = ai
	g = 0
	h = t
r:
	v = c + h
	i = *(*int32)(unsafe.Add(a, uint32(v)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if uint32(aj) < uint32(i) {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+g<<2)))
	j = al + i<<7
	k = 0
	w = i
t:
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b, j, f, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	y = w + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	an = *(*int32)(unsafe.Add(a, uint32(z+c)+64))
	if uint32(y) <= uint32(an) {
		j = j + 128
		k = x + k
		w = y
		goto t
	}
	A = z
	B = x
u:
	C = g + 1
	if C != e {
		f = f + B<<2
		g = C
		h = A
		goto r
	}
b:
	D = d + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D < ao {
		b = b + 84
		d = D
		goto m
	}
	goto j
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = ac
	goto q
o:
	s = r
	goto p
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = h
	B = ak
	goto u
k:
	F = 3
	goto l
}
func Fn22643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, H, I, J, K, n, o, L, N, O, P, Q, R, S, T, b int32
	var d, U, c, V, p, W, X, Y, Z, aa, ab, ac, ad, q, r, s int32
	var e, t, u, ae, af, ag, ah, ai, f, g, h, v, i, aj, ak, al int32
	var j, k, w, am, x, y, z, an, A, B, C, D, ao, ap, E, aq int32
	var F, G, ar int32
	l = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < l {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+428))
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if o <= n {
		goto f
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto e
	}
	G = 0
h:
	ar = m.G0
	m.G0 = ar + 32
	return G
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < S {
		goto i
	}
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	E = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(E) < uint32(aq) {
		goto k
	}
	F = 4
l:
	G = F
	goto h
f:
	if n != o {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(N) < uint32(L) {
		goto c
	}
	goto g
a:
	return 0
i:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = T
	d = l
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if U == 0 {
		goto b
	}
	c = d << 2
	V = *(*int32)(unsafe.Add(a, uint32(K+96+c)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+32))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, V, p*W, p, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(ab) < uint32(J-1) {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = base.I32_rem_u_s(ad, q)
	if r != 0 {
		goto o
	}
	s = q
p:
	e = s
q:
	if e <= 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	u = t + c
	ae = *(*int32)(unsafe.Add(a, uint32(u)+24))
	af = *(*int32)(unsafe.Add(a, uint32(u)+64))
	if uint32(af) < uint32(ae) {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	f = ai
	g = 0
	h = t
r:
	v = c + h
	i = *(*int32)(unsafe.Add(a, uint32(v)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if uint32(aj) < uint32(i) {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+g<<2)))
	j = al + i<<7
	k = 0
	w = i
t:
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b, j, f, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	y = w + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	an = *(*int32)(unsafe.Add(a, uint32(z+c)+64))
	if uint32(y) <= uint32(an) {
		j = j + 128
		k = x + k
		w = y
		goto t
	}
	A = z
	B = x
u:
	C = g + 1
	if C != e {
		f = f + B<<2
		g = C
		h = A
		goto r
	}
b:
	D = d + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D < ao {
		b = b + 84
		d = D
		goto m
	}
	goto j
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = ac
	goto q
o:
	s = r
	goto p
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = h
	B = ak
	goto u
k:
	F = 3
	goto l
}
func Fn22957(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) float64 {
	a := m.M
	var h, i, j, k, l, n, o, b, f, p, g, q, r, s, t, u float64
	var v, c, w, x, d, y, e, z float64
	var A, B, C, D, E, F, G, H, I int32
	if l4 != 0 {
		goto b
	}
	h = float64(-6.283185307179586)
c:
	i = base.F64_mul(l3, float64(8.64e+07))
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	j = m.T0[B].(func(*base.Module, int32, int32) float64)(m, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = base.F64_sub(l2, j)
	l = float64(6.283185307179586)
	n = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = base.F64_div(base.F64_mul(i, base.F64_add(h, base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(k, l)), float64(-6.283185307179586)), k))), l)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(n, base.F64_ceil(o))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(D)
	b = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = b
	f = o
	p = j
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	g = m.T0[F].(func(*base.Module, int32, int32) float64)(m, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = float64(3.141592653589793)
	r = base.F64_add(base.F64_sub(g, p), q)
	s = float64(6.283185307179586)
	t = float64(-6.283185307179586)
	u = float64(-3.141592653589793)
	v = base.F64_add(base.F64_sub(l2, g), q)
	c = base.F64_mul(base.F64_abs(base.F64_div(f, base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(r, s)), t), r), u))), base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(v, s)), t), v), u))
	if base.F64_gt(base.F64_abs(c), base.F64_abs(f)) != 0 {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(y, base.F64_ceil(c))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(I)
	e = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = e
	if base.F64_gt(base.F64_abs(c), float64(60000)) != 0 {
		f = c
		p = g
		goto e
	}
	z = *(*float64)(unsafe.Add(a, uint32(l0)))
	return z
b:
	h = float64(0)
	goto c
a:
	return float64(0)
f:
	w = base.F64_ceil(base.F64_mul(i, float64(0.125)))
	if l4 != 0 {
		goto g
	}
	x = base.F64_neg(w)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(n, x)
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(H)
	d = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = d
	goto d
g:
	x = w
	goto h
}
func Fn23120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, c, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, f, H, I, d, g, h, e, J, i, j, k, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, l, n, o, X, Y, Z int32
	var aa, ab, ac, ad, ae, b, af int32
	var ag float64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= 0 {
		goto e
	}
f:
	b = -1
a:
	af = m.G0
	m.G0 = af + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto g
	}
	switch l1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4, 5:
		goto l
	case 6:
		goto m
	case 7, 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12, 20:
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
	case 21:
		goto z
	case 22:
		goto A
	case 23:
		goto B
	default:
	}
	switch l1 - 4096 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	b = -1
	goto a
C:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	b = ae
	goto a
G:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+740)))
	b = ad
	goto a
F:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	b = ac
	goto a
A:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b = ab
	goto a
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if Z != 0 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b = aa
	goto a
E:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	b = Y
	goto a
D:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+456)))
	b = X
	goto a
u:
	l = *(*int32)(unsafe.Add(a, uint32(c)+736))
	n = 0
	if n < l {
		goto I
	}
	o = n
J:
	b = o
	goto a
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+224))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	b = V
	goto a
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+208))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	b = R
	goto a
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+136))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = N
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j = 0
	if j < i {
		goto K
	}
	k = j
L:
	b = k
	goto a
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b = J
	goto a
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f == 0 {
		goto M
	}
	d = f + 8
N:
	g = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if g != 1 {
		e = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if h == 0 {
		e = 1
		goto c
	}
	ag = Fn27915(m, float64(10), base.F64_convert_i32_s(h))
	a = m.M
	e = base.I32_trunc_sat_f64_s(ag)
c:
	b = e
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)+3488))
	b = G
	goto a
x:
	F = *(*int32)(unsafe.Add(a, uint32(c)+3468))
	b = F
	goto a
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if D != -1 {
		goto O
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b = base.B2i32(E != -1)
	goto a
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = C
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b = B
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = A
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = z
	goto a
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	b = y
	goto a
i:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0)+76)))
	b = x
	goto a
h:
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+96)))
	b = w
	goto a
y:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+100))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto a
	}
b:
	return 0
O:
	b = 1
	goto a
M:
	H = Fn23645(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	d = H
	goto N
K:
	k = i
	goto L
I:
	o = l
	goto J
H:
	b = 0
	goto a
}
func Fn24366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, h, B, C, ah, ai, o, aj, d, p, e, f, q, r, D int32
	var ak, al, E, F, G, am, an, b, ao, H, I, ap, aq, x, J, K int32
	var g, L, y, i, s, j, t, N, O, ar, as, P, at, au, c, av int32
	var Q, R, aw, ax, z, S, T, A, U, V, ay, u, W, X, v, Y int32
	var Z, aa, w, ab, ac, ad, ae, af, k int32
	var ag int64
	l = 0
	n = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == l {
		k = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B&12 != 0 {
		goto f
	}
	o = 3071
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aj != 0 {
		goto h
	}
	V = 1
i:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = 0
j:
	W = l2 + u
	X = u + (h + ay<<1)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if uint32(o) < uint32(v) {
		goto k
	}
	Y = 0
l:
	if 4095 < uint32(v) {
		goto m
	}
	Z = Y
n:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(Z)
	aa = 2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(X+aa))))
	if uint32(o) < uint32(w) {
		goto o
	}
	ab = 0
p:
	if 4095 < uint32(w) {
		goto q
	}
	ac = ab
r:
	*(*uint16)(unsafe.Add(a, uint32(W+aa))) = uint16(ac)
	ad = u + 4
	if ad != 768 {
		u = ad
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = 0
	if V&base.B2i32(ae&2 == af) == af {
		goto s
	}
t:
	k = ae | o<<16
a:
	return k
f:
	C = int32(uint32(B)>>4)&7 + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(ah) <= uint32(C) {
		k = n
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h+C<<1))))
	o = ai
	goto g
h:
	d = 4096
	p = 0
	e = l
	f = l
	q = l
u:
	r = 0
	if d < r {
		b = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d < D {
		goto v
	}
	if d&2147483640 != 4096 {
		b = r
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = 1
	F = al + D<<(uint(E)%32) + d<<(uint(E)%32) + -8192
w:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if G == 0 {
		b = r
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am+G<<1))))
	b = an << 16
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>24)))))
	I = 0
	if base.B2i32(2 <= uint32(b))&base.B2i32(H == I) == I {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(b) < uint32(ap) {
		goto y
	}
	K = b
z:
	g = K
A:
	if d == 4100 {
		goto B
	}
	if g == 0 {
		i = p
		s = e
		j = f
		t = q
		goto c
	}
	if uint32(g) < uint32(e) {
		k = n
		goto a
	}
	if p == 0 {
		y = f
		goto d
	}
	if f != 0 {
		y = f
		goto d
	}
	if e == q {
		goto C
	}
	L = 0
D:
	y = L
d:
	i = p
	s = g
	j = y
	t = q
c:
	N = d + 1
	if N != 4104 {
		d = N
		p = i
		e = s
		f = j
		q = t
		goto u
	}
	O = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 25 < ar {
		goto E
	}
	c = O
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(c)>>24)))))
	R = 0
	if base.B2i32(2 <= uint32(c))&base.B2i32(Q == R) == R {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(c) < uint32(aw) {
		goto G
	}
	T = c
H:
	A = T
I:
	if uint32(A) < uint32(s) {
		k = n
		goto a
	}
	if j != 0 {
		goto J
	}
	U = A
K:
	V = base.B2i32(uint32(i) < uint32(U)) & base.B2i32(uint32(t) < uint32(i))
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = ak + d<<1
	goto w
x:
	g = b&16777215 | H<<24
	goto A
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = aq
L:
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(J) <= uint32(b|65535) {
		x = x + 4
		goto L
	}
	K = J<<24 + b
	goto z
B:
	i = g
	s = e
	j = f
	t = e
	goto c
C:
	L = g
	goto D
M:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(as+50))))
	if P == 0 {
		c = O
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at+P<<1))))
	c = au << 16
	goto e
E:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	goto M
F:
	A = c&16777215 | Q<<24
	goto I
G:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = ax
N:
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(S) <= uint32(c|65535) {
		z = z + 4
		goto N
	}
	T = S<<24 + c
	goto H
J:
	U = j
	goto K
k:
	Y = v & 4088
	goto l
m:
	Z = v & 64512
	goto n
o:
	ab = w & 4088
	goto p
q:
	ac = w & 64512
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l2+112))) = 0
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l2+104))) = ag
	*(*int64)(unsafe.Add(a, uint32(l2+96))) = ag
	goto t
}
func Fn24604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, e, j, k, c, f, l, n, g, r, s, o, t, u int32
	var v, h, d, w, x, y, i, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _ = u, B
	p = m.G0
	b = p - 496
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q <= 0 {
		goto c
	}
d:
	m.G0 = b + 496
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 23936176
	k = 0
	if k <= l2 {
		goto e
	}
	c = k
f:
	f = 1
	l = int32(uint32(j)>>(uint(f)%32)) & f
	if j&f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 0
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23944864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+420)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 24309316
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+480)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = x
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn24561(m, b+8, z, e, l3, i, b+492, i, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn25123(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if E&-4096 == 61440 {
		goto i
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, l3, 23936421, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
e:
	c = l1 + l2<<1
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = 0
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23944792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(g)+44))
	o = 1
	Fn24561(m, b+8, s, e, l3, o, b+492, o, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn24238(m, b+8)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto h
	}
a:
	return
i:
	Fn24605(m, l0, l1, c, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24731(m *base.Module, l0 int32) int32 {
	a := m.M
	var cD, b, aQ, cE, Q, aR, aS, cF, aT, aU, aV, aW, aX, e, aY, cG int32
	var R, y, S, aZ, h, cH, a0, cI, T, U, a1, a2, V, a3, W, a4 int32
	var a5, a6, a7, a8, i, X, cJ, a9, z, A, ba, cK, Y, B, Z, bb int32
	var bc, bd, j, cL, be, cM, aa, ab, bf, bg, ac, bh, ad, bi, bj, bk int32
	var bl, bm, k, bn, f, bo, cN, ae, C, af, bp, l, cO, bq, cP, ag int32
	var ah, br, bs, ai, bt, aj, bu, bv, bw, bx, by, n, ak, cQ, bz, D int32
	var E, bA, cR, al, F, am, bB, bC, bD, o, cS, bE, cT, an, ao, bF int32
	var bG, ap, bH, aq, bI, bJ, bK, bL, bM, p, ar, cU, bN, G, H, bO int32
	var cV, as, I, at, bP, bQ, bR, q, cW, bS, cX, au, av, bT, bU, aw int32
	var bV, ax, bW, bX, bY, bZ, b0, r, d, b1, b2, cY, ay, J, az, b3 int32
	var s, cZ, b4, c0, aA, aB, b5, b6, aC, b7, aD, b8, b9, ca, cb, cc int32
	var t, K, c1, cd, L, N, ce, c2, aE, O, aF, cf, cg, ch, u, c3 int32
	var ci, c4, aG, aH, cj, ck, aI, cl, aJ, cm, cn, co, cp, cq, v, cr int32
	var g, cs, c5, aK, P, aL, ct, w, c6, cu, c7, aM, aN, cv, cw, aO int32
	var cx, aP, cy, cz, cA, cB, cC, x, c int32
	cD = m.G0
	b = cD - 32
	m.G0 = b
	aQ = 5
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Q < 0 {
		goto k
	}
	aR = Q >> (uint(aQ) % 32)
l:
	switch aR - 1 {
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
	default:
	}
b:
	c = -1
a:
	m.G0 = b + 32
	return c
q:
	cr = 0
	g = 5
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if cs&1 != 0 {
		x = 255
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = base.I32_extend16_s(cs)
	if aK < 0 {
		goto r
	}
	P = aK >> 5
s:
	if cr < P {
		goto t
	}
	aL = P
u:
	ct = P - aL
	if g < ct {
		goto v
	}
	w = ct
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cu = 23940200
	c7 = base.B2i32(w < g)
	aM = base.B2i32(g < w) - c7
	if w < g {
		goto x
	}
	aN = g
y:
	if aN <= 0 {
		x = aM
		goto c
	}
	if aK&2 != 0 {
		goto z
	}
	cv = c6
A:
	cw = aL<<1 + cv
	if cw == cu {
		x = aM
		goto c
	}
	aO = cw
	cx = aN + 1
	aP = cu
B:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if cy == cz {
		goto C
	}
	x = int32(uint32(cy-cz)>>15) | 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23940200
	if base.I32_extend8_s(x) == 0 {
		c = aQ
		goto a
	}
	goto b
p:
	d = 4
	b1 = 0
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b2&1 != 0 {
		t = 255
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = base.I32_extend16_s(b2)
	if ay < 0 {
		goto D
	}
	J = ay >> 5
E:
	if b1 < J {
		goto F
	}
	az = J
G:
	b3 = J - az
	if d < b3 {
		goto H
	}
	s = b3
I:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = 23940180
	c0 = base.B2i32(s < d)
	aA = base.B2i32(d < s) - c0
	if s < d {
		goto J
	}
	aB = d
K:
	if aB <= 0 {
		t = aA
		goto d
	}
	if ay&2 != 0 {
		goto L
	}
	b5 = cZ
M:
	b6 = az<<1 + b5
	if b6 == b4 {
		t = aA
		goto d
	}
	aC = b6
	b7 = aB + 1
	aD = b4
N:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if b8 == b9 {
		goto O
	}
	t = int32(uint32(b8-b9)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23940180
	if base.I32_extend8_s(t) == 0 {
		c = d
		goto a
	}
	K = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cd = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if cd < K {
		goto P
	}
	L = cd >> 5
Q:
	N = 4
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if ce&1 != 0 {
		v = 255
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = base.I32_extend16_s(ce)
	if aE < 0 {
		goto R
	}
	O = aE >> 5
S:
	if K < O {
		goto T
	}
	aF = O
U:
	cf = O - aF
	if L < cf {
		goto V
	}
	cg = cf
W:
	ch = 0
	if ch <= L {
		goto X
	}
	u = ch
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ci = 23940190
	c4 = base.B2i32(u < N)
	aG = base.B2i32(N < u) - c4
	if u < N {
		goto Z
	}
	aH = N
aa:
	if aH <= 0 {
		v = aG
		goto e
	}
	if aE&2 != 0 {
		goto ab
	}
	cj = c3
ac:
	ck = aF<<1 + cj
	if ck == ci {
		v = aG
		goto e
	}
	aI = ck
	cl = aH + 1
	aJ = ci
ad:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if cm == cn {
		goto ae
	}
	v = int32(uint32(cm-cn)>>15) | 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23940190
	if base.I32_extend8_s(v) != 0 {
		goto b
	}
	c = K
	goto a
o:
	bn = 0
	f = 3
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if bo&1 != 0 {
		n = 255
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = base.I32_extend16_s(bo)
	if ae < 0 {
		goto af
	}
	C = ae >> 5
ag:
	if bn < C {
		goto ah
	}
	af = C
ai:
	bp = C - af
	if f < bp {
		goto aj
	}
	l = bp
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = 23940156
	cP = base.B2i32(l < f)
	ag = base.B2i32(f < l) - cP
	if l < f {
		goto al
	}
	ah = f
am:
	if ah <= 0 {
		n = ag
		goto f
	}
	if ae&2 != 0 {
		goto an
	}
	br = cO
ao:
	bs = af<<1 + br
	if bs == bq {
		n = ag
		goto f
	}
	ai = bs
	bt = ah + 1
	aj = bq
ap:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if bu == bv {
		goto aq
	}
	n = int32(uint32(bu-bv)>>15) | 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23940156
	if base.I32_extend8_s(n) == 0 {
		goto ar
	}
	ak = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bz < ak {
		goto as
	}
	D = bz >> 5
at:
	E = 3
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if bA&1 != 0 {
		p = 255
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = base.I32_extend16_s(bA)
	if al < 0 {
		goto au
	}
	F = al >> 5
av:
	if ak < F {
		goto aw
	}
	am = F
ax:
	bB = F - am
	if D < bB {
		goto ay
	}
	bC = bB
az:
	bD = 0
	if bD <= D {
		goto aA
	}
	o = bD
aB:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = 23940164
	cT = base.B2i32(o < E)
	an = base.B2i32(E < o) - cT
	if o < E {
		goto aC
	}
	ao = E
aD:
	if ao <= 0 {
		p = an
		goto g
	}
	if al&2 != 0 {
		goto aE
	}
	bF = cS
aF:
	bG = am<<1 + bF
	if bG == bE {
		p = an
		goto g
	}
	ap = bG
	bH = ao + 1
	aq = bE
aG:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if bI == bJ {
		goto aH
	}
	p = int32(uint32(bI-bJ)>>15) | 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23940164
	if base.I32_extend8_s(p) == 0 {
		goto aI
	}
	ar = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bN < ar {
		goto aJ
	}
	G = bN >> 5
aK:
	H = 3
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if bO&1 != 0 {
		r = 255
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = base.I32_extend16_s(bO)
	if as < 0 {
		goto aL
	}
	I = as >> 5
aM:
	if ar < I {
		goto aN
	}
	at = I
aO:
	bP = I - at
	if G < bP {
		goto aP
	}
	bQ = bP
aQ:
	bR = 0
	if bR <= G {
		goto aR
	}
	q = bR
aS:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = 23940172
	cX = base.B2i32(q < H)
	au = base.B2i32(H < q) - cX
	if q < H {
		goto aT
	}
	av = H
aU:
	if av <= 0 {
		r = au
		goto h
	}
	if as&2 != 0 {
		goto aV
	}
	bT = cW
aW:
	bU = at<<1 + bT
	if bU == bS {
		r = au
		goto h
	}
	aw = bU
	bV = av + 1
	ax = bS
aX:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if bW == bX {
		goto aY
	}
	r = int32(uint32(bW-bX)>>15) | 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23940172
	if base.I32_extend8_s(r) != 0 {
		goto b
	}
	c = 3
	goto a
n:
	aX = 0
	e = 2
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if aY&1 != 0 {
		i = 255
		goto i
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = base.I32_extend16_s(aY)
	if R < 0 {
		goto aZ
	}
	y = R >> 5
a0:
	if aX < y {
		goto a1
	}
	S = y
a2:
	aZ = y - S
	if e < aZ {
		goto a3
	}
	h = aZ
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = 23940144
	cI = base.B2i32(h < e)
	T = base.B2i32(e < h) - cI
	if h < e {
		goto a5
	}
	U = e
a6:
	if U <= 0 {
		i = T
		goto i
	}
	if R&2 != 0 {
		goto a7
	}
	a1 = cH
a8:
	a2 = S<<1 + a1
	if a2 == a0 {
		i = T
		goto i
	}
	V = a2
	a3 = U + 1
	W = a0
a9:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if a4 == a5 {
		goto ba
	}
	i = int32(uint32(a4-a5)>>15) | 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23940144
	if base.I32_extend8_s(i) == 0 {
		goto bb
	}
	X = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if a9 < X {
		goto bc
	}
	z = a9 >> 5
bd:
	A = 2
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if ba&1 != 0 {
		k = 255
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = base.I32_extend16_s(ba)
	if Y < 0 {
		goto be
	}
	B = Y >> 5
bf:
	if X < B {
		goto bg
	}
	Z = B
bh:
	bb = B - Z
	if z < bb {
		goto bi
	}
	bc = bb
bj:
	bd = 0
	if bd <= z {
		goto bk
	}
	j = bd
bl:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	be = 23940150
	cM = base.B2i32(j < A)
	aa = base.B2i32(A < j) - cM
	if j < A {
		goto bm
	}
	ab = A
bn:
	if ab <= 0 {
		k = aa
		goto j
	}
	if Y&2 != 0 {
		goto bo
	}
	bf = cL
bp:
	bg = Z<<1 + bf
	if bg == be {
		k = aa
		goto j
	}
	ac = bg
	bh = ab + 1
	ad = be
bq:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if bi == bj {
		goto br
	}
	k = int32(uint32(bi-bj)>>15) | 1
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23940150
	if base.I32_extend8_s(k) != 0 {
		goto b
	}
	c = 7
	goto a
m:
	aS = 6
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q&2 != 0 {
		goto bs
	}
	aT = cF
bt:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if aU == 49 {
		goto bu
	}
	aV = -1
bv:
	if aU == 48 {
		goto bw
	}
	aW = aV
bx:
	c = aW
	goto a
k:
	aR = cE
	goto l
bs:
	aT = l0 + aS
	goto bt
bu:
	aV = 7
	goto bv
bw:
	aW = aS
	goto bx
aZ:
	y = cG
	goto a0
a1:
	S = aX
	goto a2
a3:
	h = e
	goto a4
a5:
	U = h
	goto a6
a7:
	a1 = l0 + 6
	goto a8
ba:
	a6 = 2
	a7 = 1
	a8 = a3 - a7
	if a7 < a8 {
		V = V + a6
		a3 = a8
		W = W + a6
		goto a9
	}
	i = T
	goto i
bb:
	c = 6
	goto a
bc:
	z = cJ
	goto bd
be:
	B = cK
	goto bf
bg:
	Z = X
	goto bh
bi:
	bc = z
	goto bj
bk:
	j = bc
	goto bl
bm:
	ab = j
	goto bn
bo:
	bf = l0 + 6
	goto bp
br:
	bk = 2
	bl = 1
	bm = bh - bl
	if bl < bm {
		ac = ac + bk
		bh = bm
		ad = ad + bk
		goto bq
	}
	k = aa
	goto j
af:
	C = cN
	goto ag
ah:
	af = bn
	goto ai
aj:
	l = f
	goto ak
al:
	ah = l
	goto am
an:
	br = l0 + 6
	goto ao
aq:
	bw = 2
	bx = 1
	by = bt - bx
	if bx < by {
		ai = ai + bw
		bt = by
		aj = aj + bw
		goto ap
	}
	n = ag
	goto f
ar:
	c = 1
	goto a
as:
	D = cQ
	goto at
au:
	F = cR
	goto av
aw:
	am = ak
	goto ax
ay:
	bC = D
	goto az
aA:
	o = bC
	goto aB
aC:
	ao = o
	goto aD
aE:
	bF = l0 + 6
	goto aF
aH:
	bK = 2
	bL = 1
	bM = bH - bL
	if bL < bM {
		ap = ap + bK
		bH = bM
		aq = aq + bK
		goto aG
	}
	p = an
	goto g
aI:
	c = 2
	goto a
aJ:
	G = cU
	goto aK
aL:
	I = cV
	goto aM
aN:
	at = ar
	goto aO
aP:
	bQ = G
	goto aQ
aR:
	q = bQ
	goto aS
aT:
	av = q
	goto aU
aV:
	bT = l0 + 6
	goto aW
aY:
	bY = 2
	bZ = 1
	b0 = bV - bZ
	if bZ < b0 {
		aw = aw + bY
		bV = b0
		ax = ax + bY
		goto aX
	}
	r = au
	goto h
D:
	J = cY
	goto E
F:
	az = b1
	goto G
H:
	s = d
	goto I
J:
	aB = s
	goto K
L:
	b5 = l0 + 6
	goto M
O:
	ca = 2
	cb = 1
	cc = b7 - cb
	if cb < cc {
		aC = aC + ca
		b7 = cc
		aD = aD + ca
		goto N
	}
	t = aA
	goto d
P:
	L = c1
	goto Q
R:
	O = c2
	goto S
T:
	aF = K
	goto U
V:
	cg = L
	goto W
X:
	u = cg
	goto Y
Z:
	aH = u
	goto aa
ab:
	cj = l0 + 6
	goto ac
ae:
	co = 2
	cp = 1
	cq = cl - cp
	if cp < cq {
		aI = aI + co
		cl = cq
		aJ = aJ + co
		goto ad
	}
	v = aG
	goto e
r:
	P = c5
	goto s
t:
	aL = cr
	goto u
v:
	w = g
	goto w
x:
	aN = w
	goto y
z:
	cv = l0 + 6
	goto A
C:
	cA = 2
	cB = 1
	cC = cx - cB
	if cB < cC {
		aO = aO + cA
		cx = cC
		aP = aP + cA
		goto B
	}
	x = aM
	goto c
}
func Fn25612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, D, c, E, F, G, q, r, l, s, t, H, k, u, v, I int32
	var w, x, J, e, K, f, i, L, n, N, O, P, b, Q, y, d int32
	var R, o, S, z, A, T, p, U, V, W, B, j, X, Y, Z, g int32
	var aa, C int64
	h = 0
	D = m.G0
	c = D - 80
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < E {
		g = h
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch F {
	case 0:
		g = h
		goto a
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 80
	return g
e:
	s = 64
	t = Fn28014(m, l, s)
	a = m.M
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if H == s {
		goto i
	}
	k = 0
j:
	if k == 0 {
		g = h
		goto a
	}
	u = 61
	v = Fn28014(m, l, u)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if I == u {
		goto k
	}
	w = 0
l:
	if uint32(k) < uint32(w) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	g = h
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if q != 0 {
		goto n
	}
	r = 9357320
o:
	l = r
	goto e
g:
	l = l0 + 19
	goto e
n:
	r = q
	goto o
i:
	k = t
	goto j
k:
	w = v
	goto l
m:
	x = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	J = Fn28022(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	aa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	e = 0
	K = m.G0
	f = K - 32
	m.G0 = f
	i = c + 24
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 33
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L <= e {
		goto p
	}
q:
	m.G0 = f + 32
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < O {
		j = e
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if P == 0 {
		j = e
		goto c
	}
	b = Fn25472(m, 120)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if b != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	j = e
c:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if X == 0 {
		g = j
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn25474(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	g = j
	goto a
p:
	n = f + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(n))) = 23950596
	C = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	Fn26490(m, f+8, n, 0, l1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto q
	}
b:
	return 0
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	R = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 23953076
	if d == o {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < S {
		goto d
	}
	z = 0
	if z <= d {
		goto s
	}
	A = z
t:
	if A == 0 {
		goto u
	}
	Fn24939(m, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = Fn25472(m, d+1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
f:
	j = b
	goto c
d:
	goto f
s:
	A = y
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	goto d
v:
	if d != 0 {
		goto y
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(V+d))) = uint8(W)
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B != 0 {
		goto x
	}
	goto w
y:
	base.MemoryCopy(m, p, y, d)
	goto z
}
func Fn25681(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var C, D, b, c, f, E, p, q, F, h, G, r, s, i, j, t int32
	var u, H, I, J, K, L, v, w, N, e, d, O, k, P, x, y int32
	var l, n, z, A, Q, R, S, T, U, o, B, V, g int32
	C = l3
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F <= b {
		goto g
	}
h:
	if 32767 < b {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	v = L
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = w + 1
	*(*float64)(unsafe.Add(a, uint32(v+w<<3))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < N {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O <= e {
		goto k
	}
	o = e
	B = d
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = o + 1
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	g = V + o<<4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 13
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	return
f:
	f = Fn25472(m, 80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	return
a:
	return
m:
	p = 8
	base.MemoryFill(m, f+p, int32(0), int32(72))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	q = f + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	v = q
	goto j
g:
	if b <= 0 {
		goto d
	}
	h = Fn25472(m, b<<4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b < s {
		goto n
	}
	i = s
o:
	j = b << 1
	if i < j {
		goto p
	}
	t = j
q:
	u = t << 3
	if u != 0 {
		goto r
	}
s:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 0 {
		goto t
	}
u:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	goto h
n:
	i = b
	goto o
p:
	t = i
	goto q
r:
	base.MemoryCopy(m, h, r, u)
	goto s
t:
	Fn25474(m, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto u
k:
	if e <= 0 {
		goto c
	}
	k = Fn25472(m, e<<5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e < y {
		goto v
	}
	l = y
w:
	n = e << 1
	if l < n {
		goto x
	}
	z = n
y:
	A = z << 4
	if A != 0 {
		goto z
	}
A:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Q != 0 {
		goto B
	}
e:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = U
	B = T
	goto l
v:
	l = e
	goto w
x:
	z = l
	goto y
z:
	base.MemoryCopy(m, k, x, A)
	goto A
B:
	Fn25474(m, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn25740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, ab, ac, e, ad, D, E, f, k, ae, F, h, af, i, l, ag int32
	var s, t, G, n, H, ah, u, I, J, ai, aj, v, w, K, o, ak int32
	var L, al, am, N, an, x, ao, ap, O, y, z, aq, ar, P, as, A int32
	var p, at, B, j, au, Q, R, b, S, av, g, aw, ax, ay, az, aA int32
	var aB, aC, q, T, U, V, r, W, C, X, aD, Y, c, aE, aF, Z int32
	var aa, aG int32
	d = l2
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab <= 1 {
		goto i
	}
j:
	if d != 0 {
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(d)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = l1&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(ao)
	ap = int32(uint32(l1)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ap)
	O = x + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	if uint32(d) < 2 {
		aa = O
		goto e
	}
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG - 2
	return 1
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = ad - D
	f = E >> 1
	if f < -1 {
		goto g
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if k&16 == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = k & 2
	if F != 0 {
		goto m
	}
	h = ae
n:
	if f == -1 {
		goto o
	}
	if f < h {
		goto p
	}
	G = h
q:
	n = G
r:
	if n <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	H = k | -32
t:
	ah = H & 65519
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ah)
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = 2
	J = f + I
	ai = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if aj&I != 0 {
		goto u
	}
	v = ai << 1
v:
	if v < J {
		goto w
	}
	w = v
x:
	if w <= 256 {
		goto y
	}
	K = w
z:
	o = Fn26718(m, u, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	if o == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o + E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + (ac - D)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(L)+12))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if am&2 != 0 {
		goto C
	}
	N = al
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N - f
	goto j
m:
	h = 29
	goto n
o:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F != 0 {
		goto E
	}
	i = af
F:
	if h <= 0 {
		t = i
		goto h
	}
	l = i
G:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ag == 0 {
		t = l
		goto h
	}
	s = l + 2
	if uint32(s) < uint32(i+h<<1) {
		l = s
		goto G
	}
	t = s
h:
	n = (t - i) >> 1
	goto r
E:
	i = e + 6
	goto F
p:
	G = f
	goto q
s:
	H = k&31 | n<<5
	goto t
u:
	v = 58
	goto v
w:
	w = J
	goto x
y:
	K = 256
	goto z
A:
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return 0
C:
	N = 29
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	goto f
H:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	z = y - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aq&64512 != 56320 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(ar) {
		goto a
	}
	P = y - 4
	as = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if as&64512 != 55296 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = P
a:
	A = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(p) <= uint32(at) {
		r = A
		goto b
	}
	B = p - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	j = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if j&64512 != 56320 {
		b = j
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(B) <= uint32(au) {
		b = j
		goto c
	}
	Q = p - 4
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if R&64512 != 55296 {
		b = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
	b = j + R<<10 - 56613888
c:
	if b&-1024 == 55296 {
		r = A
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	if uint32(b) < uint32(av) {
		r = A
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(S)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(b) <= 65535 {
		goto I
	}
	if uint32(b) <= 1114111 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = aC - 1
d:
	T = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aw+q<<(uint(T)%32)))))
	if 64511 < uint32(U) {
		goto K
	}
	V = 0
L:
	r = V
b:
	if uint32(d) < uint32(r&255) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l1) < 65536 {
		goto M
	}
	C = 2
N:
	X = C << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W + X
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = W
O:
	c = Y - 2
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(c+X))) = uint16(aE)
	if aD != c {
		Y = c
		goto O
	}
	if 65535 < l1 {
		goto P
	}
	Z = l1
Q:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	if 1 < uint32(d) {
		goto f
	}
	aa = c + C<<1
	goto e
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(d) < uint32(an) {
		goto H
	}
	goto l
I:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax+int32(uint32(b)>>5)&134217726))))
	q = ay + b&63
	goto d
J:
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if !(az <= b) {
		aB = Fn26383(m, g, b)
		a = m.M
		q = aB
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = aA - 2
	goto d
K:
	V = int32(uint32(U) >> (uint(T) % 32))
	goto L
M:
	C = 1
	goto N
P:
	aF = l1&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(aF)
	Z = int32(uint32(l1)>>10) - 10304
	goto Q
}
func Fn25952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, f, I, J, K, L, N, q, b, O, r, P, j, Q, R, s int32
	var t, k, u, l, n, S, T, U, g, V, W, X, Y, v, w, Z int32
	var e, aa, x, ab, ac, y, c, ad, ae, d, af, ag, z, A, B, C int32
	var D, ah, E, h, o, ai, F, i, p, aj, ak, al, am, an, ao, G int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay int32
	H = m.G0
	f = H - 16
	m.G0 = f
	Fn27068(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J <= 0 {
		goto j
	}
k:
	m.G0 = f + 16
	return
a:
	return
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 15819
	Fn26561(m, 25708816)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		c = 0
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if q != 0 {
		c = q
		goto b
	}
	b = Fn25472(m, 56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = y
	c = y
b:
	if c == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	d = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ag {
		goto e
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = f + 12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = B + 1
	D = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if D <= C {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	E = 12
	h = ah + B*E + E
	o = C
o:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= ai {
		goto p
	}
	F = o + 1
	if F < D {
		h = h + 12
		o = F
		goto o
	}
	i = 0
f:
	if i == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if d != 0 {
		goto q
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+28))
	G = m.T0[ao].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aq {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
g:
	Fn27072(m, l1, G, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
s:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as <= 0 {
		goto m
	}
e:
	if d == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.T0[au].(func(*base.Module, int32))(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	aw = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn27846(m, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ax {
		goto t
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = K
	goto k
l:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < P {
		goto u
	}
	j = b + 4
	Fn26436(m, j, 15835, 15836, 0, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(0 < R) {
		*(*int32)(unsafe.Add(a, uint32(b))) = j
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = 15819
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		c = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 0 < t {
		goto v
	}
	e = b
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa <= 0 {
		c = e
		goto b
	}
	if e == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != 0 {
		goto x
	}
y:
	Fn24939(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
v:
	k = t + 1
z:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = k - 2
	n = 0
	if l < n {
		g = n
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if S <= l {
		g = n
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T+l<<2)))
	g = U
i:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	m.T0[X].(func(*base.Module, int32, int32, int32))(m, g, V, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = 1
	w = k - v
	if uint32(v) < uint32(w) {
		k = w
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	e = Z
	goto w
x:
	Fn26438(m, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto y
n:
	i = 0
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	i = h
	goto f
q:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto s
	}
	goto r
t:
	Fn27068(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn26131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, i, j, r, k, b, s, J, g, K, L, N, l, n, o, t int32
	var d, f, u, v, w, c, O, x, h, y, P, Q, R, p, q, z int32
	var A, B, C, S, D, e, E, T, F, G, H int32
	if l2 != 0 {
		goto e
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	i = I
	j = l1 + 2
f:
	r = i + 1
	if 5 <= i {
		goto g
	}
	u = r
	v = j
h:
	w = u + 1
	c = v
i:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if O == l3 {
		goto j
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	D = S & 32767
	if uint32(D) < 16384 {
		e = c + 4
		goto b
	}
	if D != 32767 {
		e = c + 6
		goto b
	}
	e = c + 8
b:
	E = w - 1
	if 2 < E {
		w = E
		c = e
		goto i
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if T == l3 {
		goto k
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	H = G
l:
	return H
e:
	i = l2
	j = l1
	goto f
g:
	k = r
	b = j
m:
	s = int32(uint32(k) >> 1)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if l3 < J {
		goto n
	}
	o = k - s
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(t) < 64512 {
		goto o
	}
	if t == 65535 {
		goto p
	}
	d = o
	f = b + 6
a:
	if 5 < d {
		k = d
		b = f
		goto m
	}
	u = d
	v = f
	goto h
n:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(g) < 64512 {
		l = g
		n = b + 4
		goto c
	}
	if g == 65535 {
		goto q
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	l = N | g<<16 + 67108864
	n = b + 6
c:
	d = s
	f = n + l<<1
	goto a
q:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	l = K | L<<16
	n = b + 8
	goto c
o:
	d = o
	f = b + 4
	goto a
p:
	d = o
	f = b + 8
	goto a
j:
	x = c + 2
	h = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	if h < 0 {
		goto r
	}
	y = h & 65535
	if uint32(h) < 16384 {
		p = y
		q = c + 4
		goto d
	}
	if h != 32767 {
		goto s
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = Q | R<<16
	q = c + 8
d:
	z = 1
	A = q + p<<(uint(z)%32)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if 64 <= uint32(B) {
		goto t
	}
	C = z
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	return C
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	return 2
s:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	p = P | y<<16 - 1073741824
	q = c + 6
	goto d
t:
	C = int32(uint32(B)>>15) ^ 3
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 2
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(F) < 64 {
		H = 1
		goto l
	}
	return int32(uint32(F)>>15) ^ 3
}
func Fn26537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, l, y, z, A, B, f, b, n, C, D, g, o, E, p int32
	var F, G, H, I, h, c, q, J, K, r, s, L, t, N, O, P int32
	var Q, i, d, u, R, S, j, v, e, k int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch w {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		e = 0
	}
a:
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return 1
l:
	if l2 < 0 {
		goto m
	}
	t = l2
n:
	if t != 2 {
		goto c
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((N&223-65)&255) < 26) == 0 {
		goto o
	}
p:
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if base.B2i32(uint32((P&223-65)&255) < 26) == 0 {
		goto c
	}
	k = 1
	goto b
k:
	if l2 < 0 {
		goto q
	}
	p = l2
r:
	if p != 2 {
		goto d
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((F&223-65)&255) < 26) == 0 {
		goto s
	}
t:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((H&223-65)&255) < 26 {
		e = 1
		goto a
	}
d:
	if l2 < 0 {
		goto u
	}
	h = l2
v:
	if 5 < uint32(h-3) {
		goto w
	}
	c = l1
	q = h
x:
	J = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if uint32((J&223-65)&255) < 26 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((K-48)&255) <= 9 {
		goto e
	}
	return 0
j:
	if l2 < 0 {
		goto y
	}
	l = l2
z:
	if l != 2 {
		goto f
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(uint32((y&223-65)&255) < 26) == 0 {
		goto A
	}
B:
	A = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if base.B2i32(uint32((A&223-65)&255) < 26) != 0 {
		k = 1
		goto b
	}
f:
	if l2 < 0 {
		goto C
	}
	f = l2
D:
	if 5 < uint32(f-3) {
		goto E
	}
	b = l1
	n = f
F:
	C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if uint32((C&223-65)&255) < 26 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((D-48)&255) <= 9 {
		goto g
	}
	return 0
y:
	x = Fn28022(m, l1)
	a = m.M
	l = x
	goto z
A:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((z-48)&255) {
		goto f
	}
	goto B
C:
	B = Fn28022(m, l1)
	a = m.M
	f = B
	goto D
E:
	return 0
G:
	e = g
	goto a
g:
	g = 1
	o = n - g
	if o != 0 {
		b = b + g
		n = o
		goto F
	}
	goto G
q:
	E = Fn28022(m, l1)
	a = m.M
	p = E
	goto r
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((G-48)&255) {
		goto d
	}
	goto t
u:
	I = Fn28022(m, l1)
	a = m.M
	h = I
	goto v
w:
	return 0
H:
	k = 2
	goto b
e:
	r = 1
	s = q - r
	if s != 0 {
		c = c + r
		q = s
		goto x
	}
	goto H
c:
	if l2 < 0 {
		goto I
	}
	i = l2
J:
	if 5 < uint32(i-3) {
		goto K
	}
	d = l1
	u = i
L:
	R = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if uint32((R&223-65)&255) < 26 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((S-48)&255) <= 9 {
		goto h
	}
	return 0
m:
	L = Fn28022(m, l1)
	a = m.M
	t = L
	goto n
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 9 < uint32((O-48)&255) {
		goto c
	}
	goto p
I:
	Q = Fn28022(m, l1)
	a = m.M
	i = Q
	goto J
K:
	return 0
i:
	e = j
	goto a
h:
	j = 1
	v = u - j
	if v != 0 {
		d = d + j
		u = v
		goto L
	}
	goto i
	goto i
}
func Fn26567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bt, p, bu, aM, aN, S, G, aO, aP, aQ, aR, T, U, bv, V, aS int32
	var W, X, aT, aU, Y, bw, bx, by, bz, Z, v, aa, g, h, H, ab int32
	var w, aV, ac, ad, x, aW, aX, aY, aZ, ae, af, ag, I, ah, a0, a1 int32
	var bA, ai, aj, bB, a2, bC, a3, ak, a4, al, J, bD, y, z, a5, am int32
	var a6, an, K, bE, A, B, a7, ao, a8, ap, L, bF, q, i, N, a9 int32
	var ba, C, aq, b, c, j, bb, bc, bd, r, be, bG, bH, bf, O, D int32
	var ar, s, bI, E, as, bg, bh, bi, t, bj, bJ, bK, bk, P, F, at int32
	var au, av, bl, aw, ax, ay, az, aA, aB, bm, Q, aC, aD, bn, bo, bp int32
	var aE, aF, bq, br, bs, aG, aH, aI, R, aJ, u, k, l, n, o, d int32
	var e, f, bL, aK, bM, aL int32
	_ = bv
	bt = m.G0
	p = bt - 160
	m.G0 = p
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = l0 + bu
	aN = aM + 2
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if uint32(S) <= 1 {
		goto l
	}
	G = int32(uint32(l1) >> 5)
	aO = 0
	aP = S
	aQ = 0
	aR = S
m:
	T = int32(uint32(aO+aP) >> 1)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aN+T*6))))
	bv = base.B2i32(uint32(G) < uint32(U))
	if uint32(G) < uint32(U) {
		goto n
	}
	V = aR
o:
	aS = V & 65535
	if uint32(G) < uint32(U) {
		goto p
	}
	W = T
q:
	X = W & 65535
	if X < aS-1 {
		aO = X
		aP = aS
		aQ = W
		aR = V
		goto m
	}
	aT = G
	aU = X * 6
r:
	Y = aU + aN
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if bw == aT {
		goto s
	}
	aK = 0
	if l4 == aK {
		aL = aK
		goto d
	}
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bM)
	aL = aK
d:
	m.G0 = p + 160
	return aL
l:
	aT = int32(uint32(l1) >> 5)
	aU = 0
	goto r
n:
	V = T
	goto o
p:
	W = aQ
	goto q
s:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	Z = 0
	v = Z
	aa = Z
	g = p
	h = p + 80
	H = Z
	ab = bx + (l0 + by + bz<<16)
t:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 12 <= uint32(aa&65535) {
		goto u
	}
	if 191 < uint32(w) {
		goto v
	}
	ac = int32(uint32(w&240) >> 4)
w:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	ad = v + ac
	x = w & 15
	if 11 < uint32(x) {
		goto x
	}
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ad)
	aX = 4
	ae = ad + x
	af = x
	ag = g + aX
	I = H + 2
	ah = h + aX
e:
	a0 = ab + 1
	if uint32(I&65535) < 32 {
		v = ae
		aa = af
		g = ag
		h = ah
		H = I
		ab = a0
		goto t
	}
	a1 = l1 << 1 & 62
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(a1+(p+80)))))
	ai = a0 + bA
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(a1+p))))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if l2&-3 == 0 {
		q = ai
		i = aj
		goto b
	}
	if uint32(a2&65535) < 60 {
		goto f
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if bC == 65535 {
		goto f
	}
	d = l3
	e = l4
	f = 0
a:
	if e&65535 != 0 {
		goto y
	}
z:
	aL = f & 65535
	goto d
v:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(v)
	aY = w&63 + 12
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aY)
	aZ = 2
	ae = v + aY
	af = 0
	ag = g + aZ
	I = H + 1
	ah = h + aZ
	goto e
u:
	aV = 4
	ac = aa<<(uint(aV)%32)&48 | int32(uint32(w&240)>>(uint(aV)%32)) + 12
	goto w
x:
	aW = 2
	ae = ad
	af = x
	ag = g + aW
	I = H + 1
	ah = h + aW
	goto e
b:
	if i&65535 == 0 {
		goto A
	}
	N = l0 + 18
	a9 = l0 + bB
	ba = a2 & 65535
	C = q
	aq = i
	b = l3
	c = l4
	j = 0
B:
	bb = 1
	bc = C + bb
	bd = aq - bb
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32(ba) <= uint32(r) {
		goto C
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(N+r<<1))))
	if be == 65534 {
		goto D
	}
	O = bc
	D = bd
	ar = be
E:
	if ar != 65535 {
		goto F
	}
	if r != 59 {
		goto G
	}
	if l2 != 2 {
		d = b
		e = c
		f = j
		goto a
	}
	if j&65535 != 0 {
		d = b
		e = c
		f = j
		goto a
	}
	s = 0
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if bI != 65535 {
		d = b
		e = c
		f = s
		goto a
	}
	if D&65535 == 0 {
		d = b
		e = c
		f = s
		goto a
	}
	E = O
	as = D
H:
	bg = 1
	bh = E + bg
	bi = as - bg
	t = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32(ba) <= uint32(t) {
		goto I
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(N+t<<1))))
	if bj == 65534 {
		goto J
	}
	P = bh
	F = bi
	at = bj
K:
	if at != 65535 {
		goto L
	}
	if t != 59 {
		goto M
	}
	if F&65535 != 0 {
		E = P
		as = F
		goto H
	}
	d = b
	e = c
	f = s
	goto a
f:
	if aj == 0 {
		goto N
	}
	a3 = aj
	ak = ai
O:
	a4 = 1
	al = ak + a4
	J = a3 - a4
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bD == 59 {
		y = al
		z = J
		goto g
	}
	if J&65535 != 0 {
		a3 = J
		ak = al
		goto O
	}
	y = al
	z = J
g:
	if l2 < 2 {
		q = y
		i = z
		goto b
	}
	if z&65535 == 0 {
		goto P
	}
	a5 = z
	am = y
Q:
	a6 = 1
	an = am + a6
	K = a5 - a6
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bE == 59 {
		A = an
		B = K
		goto h
	}
	if K&65535 != 0 {
		a5 = K
		am = an
		goto Q
	}
	A = an
	B = K
h:
	if l2 == 2 {
		q = A
		i = B
		goto b
	}
	if B&65535 == 0 {
		goto R
	}
	a7 = B
	ao = A
S:
	a8 = 1
	ap = ao + a8
	L = a7 - a8
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bF == 59 {
		q = ap
		i = L
		goto b
	}
	if L&65535 != 0 {
		a7 = L
		ao = ap
		goto S
	}
	q = ap
	i = L
	goto b
N:
	y = ai
	z = 0
	goto g
P:
	A = y
	B = 0
	goto h
R:
	q = A
	i = 0
	goto b
A:
	d = l3
	e = l4
	f = 0
	goto a
T:
	d = l
	e = n
	f = o
	goto a
c:
	if k&65535 != 0 {
		C = u
		aq = k
		b = l
		c = n
		j = o
		goto B
	}
	goto T
i:
	if aI == 59 {
		d = b
		e = c
		f = R
		goto a
	}
	if c&65535 == 0 {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	aJ = 1
	u = aG
	k = aH
	l = b + aJ
	n = c - aJ
	o = R + aJ
	goto c
C:
	aG = bc
	aH = bd
	aI = r
	R = j
	goto i
D:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(N+r<<9+bG<<1))))
	bf = 2
	O = C + bf
	D = aq - bf
	ar = bH
	goto E
j:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(a9+aB))))
	if bm == 0 {
		u = ay
		k = az
		l = b
		n = c
		o = aA
		goto c
	}
	Q = b
	aC = c
	aD = aB + (a9 + 1)
	bn = aA
	bo = bm
V:
	if aC&65535 != 0 {
		goto W
	}
	aE = Q
	aF = 0
X:
	bq = 1
	br = bn + bq
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bs != 0 {
		Q = aE
		aC = aF
		aD = aD + bq
		bn = br
		bo = bs
		goto V
	}
	u = ay
	k = az
	l = aE
	n = aF
	o = br
	goto c
F:
	ay = O
	az = D
	aA = j
	aB = ar
	goto j
k:
	if c&65535 == 0 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bl)
	ax = 1
	u = au
	k = av
	l = b + ax
	n = c - ax
	o = aw + ax
	goto c
G:
	au = O
	av = D
	bl = r
	aw = j
	goto k
I:
	aG = bh
	aH = bi
	aI = t
	R = s
	goto i
J:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(N+t<<9+bJ<<1))))
	bk = 2
	P = E + bk
	F = as - bk
	at = bK
	goto K
L:
	ay = P
	az = F
	aA = s
	aB = at
	goto j
M:
	au = P
	av = F
	bl = t
	aw = s
	goto k
Y:
	u = au
	k = av
	l = b
	n = 0
	o = aw + 1
	goto c
W:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bo)
	bp = 1
	aE = Q + bp
	aF = aC - bp
	goto X
U:
	u = aG
	k = aH
	l = b
	n = 0
	o = R + 1
	goto c
y:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bL)
	goto z
}
func Fn26987(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, y, o, e, z, A, B, C, D, E, F, G, H, I, i, f int32
	var p, q, J, K, L, N, O, r, P, h, s, Q, t, b, R, S int32
	var T, U, V, j, W, X, Y, Z, aa, ab, k, u, l, v, ac, ad int32
	var ae, af, ag, ah, ai, aj, n, w, ak int32
	var al, am, x, an, ao, ap, c, aq, ar, d int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < g {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	H = m.T0[G].(func(*base.Module, int32, int64, int32) int32)(m, l0, x, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if H == 0 {
		b = i
		goto c
	}
	f = i - 1
	p = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(q+f<<1))))
	if J&64512 != 56320 {
		goto h
	}
	if p <= 1 {
		goto i
	}
	h = f
	s = q
j:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(s+h<<1-2))))
	if Q&64512 != 55296 {
		goto k
	}
	t = h - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	b = t
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b <= R {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	ap = m.T0[T].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = V
	c = ap
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if W <= j {
		goto n
	}
	k = j
o:
	u = 1
	l = k + u
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(v+k<<(uint(u)%32)))))
	if ac&64512 != 55296 {
		d = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ad <= l {
		goto p
	}
	n = l
	w = v
q:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(w+n<<1))))
	if ak&64512 != 56320 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	d = c
b:
	return d
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = 1
	e = g - o
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y+e<<(uint(o)%32)))))
	if z&64512 == 56320 {
		f = e
		p = g
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e <= A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = *(*int32)(unsafe.Add(a, uint32(B)+40))
	am = m.T0[C].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = E + 1
	return am
r:
	al = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	return al + base.I64_extend_i32_u(e)
a:
	return 0
e:
	if x == 0 {
		d = 0
		goto b
	}
	goto f
h:
	b = f
	goto c
i:
	an = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	N = m.T0[L].(func(*base.Module, int32, int64, int32) int32)(m, l0, an, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		h = r
		s = P
		goto j
	}
	b = r
	goto c
k:
	b = h
	goto c
l:
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	j = b
	c = ao + base.I64_extend_i32_s(b)
	goto m
n:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	Z = m.T0[Y].(func(*base.Module, int32, int64, int32) int32)(m, l0, aq, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		d = c
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = ab
	goto o
p:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	ag = m.T0[af].(func(*base.Module, int32, int64, int32) int32)(m, l0, ar, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		d = c
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = aj
	w = ai
	goto q
}
func Fn27428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, d, ab, c, ac, P, Q, j, G, k, ad, H, l, R, I int32
	var ae, af, S, ag, ah, T, ai, U, V, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, J, W, K, L, N, az, aA int32
	var aB, aC, aD, aE, aF, aG, O, n, aH, aI, aJ, aK, o, p, q, aL int32
	var r, s, e, aM, t, u, aN, v, w, aO, x, y, z, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, X, a5, a6 int32
	var a7, a8, A, g, B, a9, C, h, f, ba, D, bb, E, bc, F, i int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, Y, Z int64
	aa = m.G0
	b = aa - 304
	m.G0 = b
	d = b - -64
	ab = m.G0
	c = ab - 176
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	P = 4
	bt = *(*int64)(unsafe.Add(a, uint32(l3+P)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bt
	Q = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	j = c
	G = Q
	k = P
	for {
		if k&3 != 0 {
			T = G
		} else {
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>2))+uint32(_consts[131]))))
			H = 24
			l = base.I32_rotl(G, H)
			R = 8
			I = 255
			ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(R)%32))&I)+uint32(_consts[132]))))
			af = int32(*(*uint8)(unsafe.Add(a, uint32(l&I)+uint32(_consts[132]))))
			S = 16
			ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(S)%32))&I)+uint32(_consts[132]))))
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>(uint(H)%32)))+uint32(_consts[132]))))
			T = ad ^ (ae<<(uint(R)%32) | af | ag<<(uint(S)%32) | ah<<(uint(H)%32))
		}
		ai = *(*int32)(unsafe.Add(a, uint32(j)))
		U = T ^ ai
		*(*int32)(unsafe.Add(a, uint32(j+16))) = U
		V = k + 1
		if V != 44 {
			j = j + 4
			G = U
			k = V
			continue
		}
		break
		break
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	bu = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(d+4))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d+12))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d+20))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(d+28))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(d+36))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(d+44))) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(d+52))) = bA
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d+60))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = al
	bB = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(d+68))) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(d+76))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(d+84))) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(d+92))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(d+100))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(d+108))) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(d+116))) = bH
	am = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(d+124))) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(d+128))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(d+132))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(d+136))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(d+140))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(d+144))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(d+148))) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(d+152))) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(d+156))) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(d+160))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(d+164))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(d+168))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(d+172))) = ay
	m.G0 = c + 176
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bI
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l2+2))))
	W = 4
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l2+W))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l2+6))))
	az = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = N ^ (az ^ aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = K ^ (aB ^ aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l1+W)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = J ^ (aD ^ aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = L ^ (aF ^ aG)
	O = 0
	for {
		n = b - -64 + O
		aH = *(*int32)(unsafe.Add(a, uint32(n+20)))
		*(*int32)(unsafe.Add(a, uint32(b)+260)) = aH ^ J
		aI = *(*int32)(unsafe.Add(a, uint32(n+16)))
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = aI ^ L
		aJ = *(*int32)(unsafe.Add(a, uint32(n+28)))
		*(*int32)(unsafe.Add(a, uint32(b)+268)) = aJ ^ N
		aK = *(*int32)(unsafe.Add(a, uint32(n+24)))
		*(*int32)(unsafe.Add(a, uint32(b)+264)) = aK ^ K
		bJ = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(b)+296))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
		bL = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
		o = b + 272
		p = b + 48
		q = b + 32
		aL = *(*int32)(unsafe.Add(a, uint32(q)))
		r = *(*int32)(unsafe.Add(a, uint32(p)+12))
		s = 22
		e = 1020
		aM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(s)%32))&e)+uint32(_consts[133])))
		t = *(*int32)(unsafe.Add(a, uint32(p)+8))
		u = 14
		aN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(u)%32))&e)+uint32(_consts[134])))
		v = *(*int32)(unsafe.Add(a, uint32(p)+4))
		w = 6
		aO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(w)%32))&e)+uint32(_consts[135])))
		x = *(*int32)(unsafe.Add(a, uint32(p)))
		y = 255
		z = 2
		aP = *(*int32)(unsafe.Add(a, uint32(x&y<<(uint(z)%32))+uint32(_consts[136])))
		*(*int32)(unsafe.Add(a, uint32(o))) = aL ^ (aM ^ (aN ^ (aO ^ aP)))
		aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
		aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(s)%32))&e)+uint32(_consts[133])))
		aS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(u)%32))&e)+uint32(_consts[134])))
		aT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(w)%32))&e)+uint32(_consts[135])))
		aU = *(*int32)(unsafe.Add(a, uint32(v&y<<(uint(z)%32))+uint32(_consts[136])))
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = aQ ^ (aR ^ (aS ^ (aT ^ aU)))
		aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
		aW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(s)%32))&e)+uint32(_consts[133])))
		aX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(u)%32))&e)+uint32(_consts[134])))
		aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(w)%32))&e)+uint32(_consts[135])))
		aZ = *(*int32)(unsafe.Add(a, uint32(t&y<<(uint(z)%32))+uint32(_consts[136])))
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = aV ^ (aW ^ (aX ^ (aY ^ aZ)))
		a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
		a1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(s)%32))&e)+uint32(_consts[133])))
		a2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(u)%32))&e)+uint32(_consts[134])))
		a3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(w)%32))&e)+uint32(_consts[135])))
		a4 = *(*int32)(unsafe.Add(a, uint32(r&y<<(uint(z)%32))+uint32(_consts[136])))
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = a0 ^ (a1 ^ (a2 ^ (a3 ^ a4)))
		bN = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+296)) = bN
		bO = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+288)) = bO
		X = O + 16
		if X != 144 {
			O = X
			continue
		}
		break
		break
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a5 ^ J
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a6 ^ L
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a7 ^ N
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a8 ^ K
	bP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	A = b + 272
	g = 16
	B = b + g
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = 8
	f = 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&f)+uint32(_consts[132]))))
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(D&f)+uint32(_consts[132]))))
	E = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(g)%32))&f)+uint32(_consts[132]))))
	F = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i = 24
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(i)%32)))+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 ^ (ba<<(uint(h)%32) | bb | bc<<(uint(g)%32) | bd<<(uint(i)%32))
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C&f)+uint32(_consts[132]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(h)%32))&f)+uint32(_consts[132]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(g)%32))&f)+uint32(_consts[132]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(i)%32)))+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = be ^ (bf | bg<<(uint(h)%32) | bh<<(uint(g)%32) | bi<<(uint(i)%32))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(E&f)+uint32(_consts[132]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(h)%32))&f)+uint32(_consts[132]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(g)%32))&f)+uint32(_consts[132]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32)))+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bj ^ (bk | bl<<(uint(h)%32) | bm<<(uint(g)%32) | bn<<(uint(i)%32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(F&f)+uint32(_consts[132]))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(h)%32))&f)+uint32(_consts[132]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&f)+uint32(_consts[132]))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(i)%32)))+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bo ^ (bp | bq<<(uint(h)%32) | br<<(uint(g)%32) | bs<<(uint(i)%32))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = Z
	m.G0 = b + 304
	return
}
func Fn27628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, s, Q, R, f, S, at, j, b, T, au, d, U, av, aw, V int32
	var W, X, ax, t, ay, az, Y, Z, aa, aA, u, g, aB, ab, ac, k int32
	var aC, aD, v, l, ad, aE, c, ae, w, x, n, y, aF, aG, o, af int32
	var aH, z, aI, h, aJ, ag, aK, aL, ah, ai, p, A, B, C, D, aj int32
	var ak, al, E, am, F, aM, aN, G, q, an, aO, aP, aQ, ao, r, ap int32
	var aR, e int32
	var H, aS, aT, aq, I, ar, aU, J, as, aV, K, L, aW, aX, aY, aZ int64
	var a0, N, O, P, a1 int64
	i = 0
	H = base.I64_extend_i32_u(l1)
	if 4294967295 < uint64(H) {
		j = i
		goto b
	}
	if l0 == 0 {
		goto q
	}
	R = Fn28044(m, 24)
	a = m.M
	if R == 0 {
		j = i
		goto b
	}
	f = R
	S = l0
r:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(base.B2i32(l0 == 0))
	j = f
b:
	b = j
s:
	if b != 0 {
		goto t
	}
	if l4 != 0 {
		goto u
	}
v:
	return 0
q:
	s = Fn28044(m, base.I32_wrap_i64(H))
	a = m.M
	if s == 0 {
		j = i
		goto b
	}
	Q = Fn28044(m, 24)
	a = m.M
	if Q != 0 {
		f = Q
		S = s
		goto r
	}
	Fn28045(m, s)
	a = m.M
	b = 0
	goto s
t:
	T = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au == T {
		h = T
		goto c
	}
	d = 0
	U = i
w:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if av == 1 {
		goto x
	}
	aq = 0
y:
	if uint64(aq) < 4 {
		goto z
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw != 1 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(I) {
		goto d
	}
	ar = I + 2
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ar) <= uint64(aU) {
		goto A
	}
d:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(V)
	t = V
e:
	ay = t & 65535
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 1 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(J) {
		goto f
	}
	as = J + 2
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(as) <= uint64(aV) {
		goto B
	}
f:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	u = Y
g:
	g = u & 65535
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aB != 1 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = K + base.I64_extend_i32_u(g)
	if uint64(L) < uint64(K) {
		goto h
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(L) <= uint64(aW) {
		goto C
	}
h:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
	k = ab
i:
	if k == 0 {
		goto D
	}
	c = Fn28044(m, 16)
	a = m.M
	if c != 0 {
		goto E
	}
F:
	y = 0
	if l4 != 0 {
		goto G
	}
H:
	if b != 0 {
		goto I
	}
J:
	if d == 0 {
		e = y
		goto a
	}
	o = d
K:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn28045(m, aH)
	a = m.M
	Fn28045(m, o)
	a = m.M
	if af != 0 {
		o = af
		goto K
	}
	e = y
a:
	return e
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aJ == 1 {
		goto L
	}
	ag = 0
M:
	if ag != 0 {
		goto j
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aK == 1 {
		goto N
	}
	N = 0
O:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aL != 1 {
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	P = O + N&4294967295
	if uint64(P) < uint64(O) {
		goto k
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(P) <= uint64(a1) {
		goto P
	}
k:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ah)
	p = ah
l:
	A = base.I32_wrap_i64(N)
	if 3 < uint32(A) {
		goto m
	}
	if p == 0 {
		goto m
	}
	B = 0
	if A == B {
		F = B
		goto n
	}
	C = p
	D = 24458081
	aj = A
Q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ak == al {
		goto R
	}
	F = ak - al
n:
	if F == 0 {
		goto j
	}
m:
	if l4 != 0 {
		goto S
	}
T:
	if b != 0 {
		goto U
	}
V:
	G = 0
	if h == G {
		e = G
		goto a
	}
	q = h
W:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn28045(m, aO)
	a = m.M
	Fn28045(m, q)
	a = m.M
	if an != 0 {
		q = an
		goto W
	}
	e = G
	goto a
X:
	h = z
	goto c
x:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aq = aS - aT
	goto y
z:
	h = d
	goto c
A:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X == W {
		t = W
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(X+base.I32_wrap_i64(I)))))
	t = ax
	goto e
B:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa == Z {
		u = Z
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(aa+base.I32_wrap_i64(J)))))
	u = aA
	goto g
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
		k = ac + base.I32_wrap_i64(K)
		goto i
	}
	k = 0
	goto i
D:
	if l4 != 0 {
		goto Y
	}
Z:
	if b != 0 {
		goto aa
	}
ab:
	v = 0
	if d == v {
		e = v
		goto a
	}
	l = d
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn28045(m, aE)
	a = m.M
	Fn28045(m, l)
	a = m.M
	if ad != 0 {
		l = ad
		goto ac
	}
	e = v
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(l4))) = 21
	goto Z
aa:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aC == 1 {
		goto ad
	}
ae:
	Fn28045(m, b)
	a = m.M
	goto ab
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, aD)
	a = m.M
	goto ae
o:
	if d != 0 {
		goto af
	}
	z = c
ag:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aI != 0 {
		d = z
		U = c
		goto w
	}
	goto X
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto o
E:
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if g == ae {
		goto ah
	}
	if g == 0 {
		goto ai
	}
	w = Fn28044(m, g)
	a = m.M
	if w == 0 {
		goto aj
	}
	if g != 0 {
		goto ak
	}
al:
	n = w
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if n != 0 {
		goto o
	}
	Fn28045(m, c)
	a = m.M
	goto F
ai:
	n = 0
	goto p
aj:
	x = 0
	Fn27619(m, x, 14, x)
	a = m.M
	n = x
	goto p
ak:
	base.MemoryCopy(m, w, k, g)
	goto al
G:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto H
I:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aF == 1 {
		goto am
	}
an:
	Fn28045(m, b)
	a = m.M
	goto J
am:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, aG)
	a = m.M
	goto an
af:
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	z = d
	goto ag
j:
	if b != 0 {
		goto ao
	}
ap:
	if l3 != 0 {
		goto aq
	}
	ao = 1
	if h == 0 {
		e = ao
		goto a
	}
	r = h
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn28045(m, aR)
	a = m.M
	Fn28045(m, r)
	a = m.M
	if ap != 0 {
		r = ap
		goto ar
	}
	e = ao
	goto a
L:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ag = base.B2i32(aX == aY)
	goto M
N:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	N = aZ - a0
	goto O
P:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ai != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
		p = ai + base.I32_wrap_i64(O)
		goto l
	}
	p = 0
	goto l
R:
	E = 1
	am = aj - E
	if am != 0 {
		C = C + E
		D = D + E
		aj = am
		goto Q
	}
	F = B
	goto n
S:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(l4))) = 21
	goto T
U:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aM == 1 {
		goto as
	}
at:
	Fn28045(m, b)
	a = m.M
	goto V
as:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, aN)
	a = m.M
	goto at
ao:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aP == 1 {
		goto au
	}
av:
	Fn28045(m, b)
	a = m.M
	goto ap
au:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, aQ)
	a = m.M
	goto av
aq:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	return 1
u:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto v
}
func Fn27715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var e, I, J, K, L, N, O, aB, p, P, Q, R, aC, u, S, T int64
	var aD, c int64
	var aE, b, d, U, aF, aG, h, v, aH, aI, q, V, r, aJ, W, aK int32
	var X, aL, aM, aN, aO, i, Y, aP, aQ, Z, w, x, aR, j, y, z int32
	var aa, ab, ac, ad, aS, s, ae, k, aT, af, aU, ag, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, A, ah, B, C, f, ai, a4, aj, ak, al, a5 int32
	var am, a6, a7, a8, a9, ba, bb, D, an, bc, bd, E, be, l, ao, bf int32
	var bg, ap, g, bh, n, F, G, aq, ar, as, at, bi, t, au, o, bj int32
	var av, bk, aw, bl, bm, bn, bo, ax, bp, ay, H, az, aA, bq, br, bs int32
	var bt int32
	e = 0
	aE = m.G0
	b = aE - 112
	m.G0 = b
	switch l4 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		c = e
		goto a
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	case 14:
		goto l
	}
	aD = Fn27710(m, l0, l2, l3, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	c = aD
a:
	m.G0 = b + 112
	return c
k:
	if l1 == 0 {
		c = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn28045(m, bs)
	a = m.M
	Fn28045(m, l1)
	a = m.M
	c = e
	goto a
j:
	aA = l1 + 16
	if 8 <= uint64(l3) {
		goto m
	}
	T = -1
n:
	c = T
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = -1
	ax = 16
	*(*int64)(unsafe.Add(a, uint32(b+ax))) = 85899345925
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(b))) = 8589934593
	bp = m.G0
	ay = bp - ax
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = b
	H = b
	u = int64(1) << (uint(base.I64_extend_i32_u(int32(0))) % 64)
o:
	az = H + 4
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	S = int64(*(*int32)(unsafe.Add(a, uint32(H))))
	if 0 <= S {
		H = az
		u = u | int64(1)<<(uint(S)%64)
		goto o
	}
	c = u
	goto a
i:
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(bo)
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = R | 128
	if R&8 == 0 {
		c = e
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aC - 12
	c = e
	goto a
h:
	p = Fn27718(m, l0, l2, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if p < 0 {
		goto p
	}
	g = l1 + 4
	bh = m.G0
	n = bh - 16
	m.G0 = n
	if p != 0 {
		goto q
	}
r:
	m.G0 = n + 16
	c = p
	goto a
g:
	d = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 878082192
	*(*int64)(unsafe.Add(a, uint32(d))) = 2541551403134113400
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = Fn28022(m, U)
	a = m.M
	I = base.I64_extend_i32_u(aF)
	aG = m.G0
	h = aG - 16
	m.G0 = h
	if I != 0 {
		goto s
	}
t:
	m.G0 = h + 16
	L = Fn27718(m, l0, b+100, 12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if L < 0 {
		goto u
	}
	if L != 12 {
		goto v
	}
	x = b + 100
	aR = m.G0
	j = aR - 16
	m.G0 = j
	y = x
	N = 12
	z = x
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if x != 0 {
		goto x
	}
	ad = aa
y:
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(ad)
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	s = -1
	ae = j + 15
	k = 1
	aT = Fn13342(m, aS^s, ae, k)
	a = m.M
	af = aT ^ s
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = (aU+af&255)*134775813 + k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	aV = int32(uint32(ag) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = Fn13342(m, aW^s, ae, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX ^ s
	O = N - 1
	if O != 0 {
		y = y + k
		N = O
		z = z + k
		goto w
	}
	m.G0 = j + 16
	aY = Fn27723(m, l0, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY < 0 {
		c = e
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a0&32 == 0 {
		c = e
		goto a
	}
	a1 = Fn27704(m, l0, b+28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 <= 0 {
		goto z
	}
A:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if an == bc {
		c = e
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if bd == an {
		c = e
		goto a
	}
	E = l1 + 16
	if E != 0 {
		goto B
	}
c:
	c = -1
	goto a
s:
	v = U
	J = I
C:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	q = -1
	V = h + 15
	r = 1
	aJ = Fn13342(m, aI^q, V, r)
	a = m.M
	W = aJ ^ q
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = (aK+W&255)*134775813 + r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	aL = int32(uint32(X) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = Fn13342(m, aM^q, V, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN ^ q
	K = J - 1
	if K != 0 {
		v = v + r
		J = K
		goto C
	}
	goto t
b:
	return 0
u:
	i = l1 + 16
	if l0 == 0 {
		goto D
	}
	Y = Fn27692(m, l0)
	a = m.M
	if i == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = aQ
E:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
d:
	c = -1
	goto a
D:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 18
	Z = 0
	goto E
v:
	w = l1 + 16
	if w != 0 {
		goto F
	}
G:
	c = -1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = 17
	goto G
x:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = aa ^ int32(uint32((ab&65533^3)*(ab|2))>>8)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ac)
	ad = ac
	goto y
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a3&16 == 0 {
		c = e
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	A = b + 28
	ah = l1 + 16
	B = m.G0
	C = B + -64
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+56)) = aB
	f = Fn27853(m, B+-8, B+-56)
	a = m.M
	if f == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aj <= 79 {
		goto I
	}
	al = aj
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = 5
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = a5<<(uint(am)%32) + a6<<11 + int32(uint32(a7)>>1)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bb = a9 + (al<<9 + ba<<(uint(am)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(bb)
	D = 0
e:
	m.G0 = C - -64
	if D < 0 {
		goto c
	}
	goto A
H:
	*(*int32)(unsafe.Add(a, uint32(A))) = 2162688
	ai = -1
	if ah == 0 {
		D = ai
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn27619(m, ah, 18, a4)
	a = m.M
	D = ai
	goto e
I:
	ak = 80
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ak
	al = ak
	goto J
B:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 27
	goto c
p:
	l = l1 + 16
	if l0 == 0 {
		goto K
	}
	ao = Fn27692(m, l0)
	a = m.M
	if l == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = bg
L:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ap
f:
	c = -1
	goto a
K:
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 18
	ap = 0
	goto L
q:
	F = l2
	P = p
	G = l2
M:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if l2 != 0 {
		goto N
	}
	at = aq
O:
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(at)
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	t = -1
	au = n + 15
	o = 1
	bj = Fn13342(m, bi^t, au, o)
	a = m.M
	av = bj ^ t
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = (bk+av&255)*134775813 + o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	bl = int32(uint32(aw) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = Fn13342(m, bm^t, au, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bn ^ t
	Q = P - 1
	if Q != 0 {
		F = F + o
		P = Q
		G = G + o
		goto M
	}
	goto r
N:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = aq ^ int32(uint32((ar&65533^3)*(ar|2))>>8)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(as)
	at = as
	goto O
m:
	bq = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = br
	T = 8
	goto n
}
func Fn27849(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var u, v, w, X, c, x, Y, d, j, y, Z, e, k, z, aa, f int32
	var b, l, n, A, o, B, C, D, p, E, g, F, ab, G, H, I int32
	var J, K, h, ac, L, N, ad, O, q int32
	var P, Q, R, r, s, S, t, i, T, U, V, W int64
	_ = X
	u = -1
	if uint64(l0-67908586878892801) < 18310926899920143615 {
		q = u
	} else {
		v = 3
		P = l0 - 951868800
		Q = 86400
		R = base.I64_div_s(P, Q)
		r = P - R*Q
		s = r>>63 + R
		S = 146097
		t = base.I64_div_s(s, S)
		i = s - t*S
		w = base.I32_wrap_i64(i)
		X = base.B2i32(i < 0)
		if i < 0 {
			c = w + 146097
		} else {
			c = w
		}
		x = 36524
		Y = base.I32_div_u_s(c, x)
		if uint32(c-146096) < uint32(x) {
			d = v
		} else {
			d = Y
		}
		j = d*-36524 + c
		y = 1461
		Z = base.I32_div_s(j, y)
		if uint32(j-36525) < uint32(y) {
			e = 24
		} else {
			e = Z
		}
		k = e*-1461 + j
		z = 365
		aa = base.I32_div_s(k, z)
		if uint32(k-1460) < uint32(z) {
			f = v
		} else {
			f = aa
		}
		b = f*-365 + k
		T = base.I64_rem_s(s+3, int64(7))
		U = 32
		if i < 0 {
			V = (t<<(uint(U)%64) - 4294967296) >> (uint(U) % 64)
		} else {
			V = t
		}
		l = 0
		if f != 0 {
			n = l
		} else {
			if e != 0 {
				n = 1
			} else {
				n = base.B2i32(d == 0)
			}
		}
		A = 31
		if A <= b {
			o = l
			B = b
			C = A
			for {
				D = o + 1
				p = B - C
				E = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[137]))))
				if E <= p {
					o = D
					B = p
					C = E
					continue
				}
				break
				break
			}
			g = D
			F = p
		} else {
			g = l
			F = b
		}
		ab = base.B2i32(9 < uint32(g))
		W = base.I64_extend_i32_s(d*100+e<<2+f) + V*400 + base.I64_extend_i32_u(ab)
		if uint64(W-2147483548) < 18446744069414584320 {
			q = u
		} else {
			G = 306
			if b < G {
				H = b + n + 59
			} else {
				H = b - G
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = H
			I = base.I32_wrap_i64(T)
			if T < 0 {
				J = I + 7
			} else {
				J = I
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = J
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = F + 1
			K = base.I32_wrap_i64(r)
			if r < 0 {
				h = K + 86400
			} else {
				h = K
			}
			ac = base.I32_div_u_s(h, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(W) + 100
			L = 60
			N = base.I32_div_u_s(h, L)
			ad = base.I32_rem_u_s(N, L)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
			if 9 < uint32(g) {
				O = -10
			} else {
				O = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = O + g
			*(*int32)(unsafe.Add(a, uint32(l1))) = h - N*60
			q = 0
		}
	}
	return q
}
