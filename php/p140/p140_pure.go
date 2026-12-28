//go:build !arm64 && !amd64

package p140

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p139"
	"unsafe"
)

func Fn417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, j, k, l, w, h, x, y, n, z, A, o, p, q, r int32
	var B, C, i, s, D, E, F, G, g, H, I, J, K, c, L, t int32
	var N, O, P, Q, d, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, e, ad, ae, f, af, u, ag, ah, ai, aj int32
	_, _, _, _, _, _, _ = E, J, O, T, Y, ab, ah
	v = m.G0
	b = v - 16
	m.G0 = b
	j = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j) <= uint32(k) {
		goto d
	}
	if k == 0 {
		goto c
	}
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	n = 1
	z = Fn9548(m, h, b+12, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	o = 9
	p = h
	q = n
f:
	r = 0
	Fn9525(m, o, q, r, r, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = C - 8
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch G {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	Fn9533(m, 1, 9076839, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
d:
	l = 1
	Fn9524(m, 0, l)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		o = l
		p = 0
		q = 0
		goto f
	}
a:
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	goto c
g:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn9980(m, D, 8891476, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	d = Fn14229(m, 23329356)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = Fn13609(m, d, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto k
	}
	e = Fn14237(m, d, 3, 0, b+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = Fn9485(m, e&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto l
	}
m:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(ag)
	ah = Fn14230(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
h:
	g = Fn13392(m, s, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g <= 0 {
		goto n
	}
	c = Fn9485(m, g&2147483640+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = Fn13392(m, N, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(Q)
	goto b
n:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn9980(m, I, 8665158, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn9980(m, S, 9066778, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	Y = Fn14230(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = Fn9980(m, aa, 9076892, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	base.MemoryCopy(m, u, ae, e)
	goto m
}
func Fn511(m *base.Module, l0 int32) int64 {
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
	Fn8924(m, W, 2, 8627374, W)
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
	b1 = Fn27941(m, q, 0, d)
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
	Fn8924(m, 0, 2, 8400993, b)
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
	Fn8924(m, 0, 2, 8400993, b+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	p = -1
	goto b
t:
	Y = 9355702
	goto w
u:
	X = 0
	Fn8924(m, X, 2, 8627411, X)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	p = -1
	goto b
e:
	Z = Fn9495(m, q, d)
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
	cw = Fn27787(m, e)
	a = m.M
	bO = g + -16
	bP = g + -12
	bQ = g + -8
	Fn27785(m, bO, bP, g+-52, bQ)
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
	Fn27785(m, bO, bP, g+-52, bQ)
	a = m.M
	cx = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	cu = Fn27782(m, bV+cx, g+-48)
	a = m.M
	if 0 <= cu {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 61
	bW = -1
an:
	m.G0 = c - -64
	cE = int64(*(*int32)(unsafe.Add(a, uint32(b)+68)))
	Fn9438(m, Z)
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
func Fn822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, p, q, d, r, s, e, t, u, v, w, c int32
	var x, f, y, z, A, B, C, D, g, h int32
	var i, j int64
	_, _ = v, A
	k = m.G0
	b = k - 416
	m.G0 = b
	Fn11404(m, 9897952, l1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	base.MemoryFill(m, b+84, int32(0), int32(332))
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, 8618354, 13, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = 9898032
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	d = Fn9617(m, b+84, 0, 73760)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn9618(m, d, 1, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	v = Fn9629(m, d, u, b - -64, 641, e, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c = Fn9436(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(f)
	y = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	j = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	A = Fn9629(m, d, c, b+40, 641, f, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	g = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn27978(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, _consts[7])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 501
	h = 25531796
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = h
	base.MemoryCopy(m, h, int32(23221520), int32(92))
	*(*int32)(unsafe.Add(a, _consts[8])) = 502
	*(*int32)(unsafe.Add(a, _consts[9])) = 503
	*(*int32)(unsafe.Add(a, _consts[10])) = 504
	*(*int32)(unsafe.Add(a, _consts[11])) = 505
	*(*int32)(unsafe.Add(a, _consts[12])) = 16
	*(*int32)(unsafe.Add(a, _consts[13])) = 506
	*(*int32)(unsafe.Add(a, _consts[14])) = 507
	*(*int32)(unsafe.Add(a, _consts[15])) = 508
	*(*int32)(unsafe.Add(a, _consts[16])) = 509
	*(*int32)(unsafe.Add(a, _consts[17])) = 510
	*(*int32)(unsafe.Add(a, _consts[18])) = 511
	*(*int32)(unsafe.Add(a, _consts[19])) = 512
	m.G0 = b + 416
	return 0
a:
	return 0
}
func Fn853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, J, b, i, K, d, L, j, N, O, v, P, Q, k, w, l int32
	var R, S, T, U, x, V, e, c, W, n, f, X, y, Y, o, p int32
	var z, A, B, g, C, h, D, Z, aa, q, ab, E, ac, ad, r, F int32
	var G, ae, s, t, af, H, ag, I, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as int32
	u = 0
	J = m.G0
	b = J - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto i
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto j
	}
	v = Fn9542(m, j, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v != 0 {
		k = v
		goto f
	}
	Fn9525(m, 9, 1, 0, 4, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 272
	return
i:
	Fn9524(m, 1, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return
f:
	w = 1
	if i == w {
		s = w
		goto c
	}
	l = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto k
	}
	T = Fn9548(m, l, b+268, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto g
	}
	x = 0
	Fn9525(m, 9, 2, x, x, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	k = O
	goto f
c:
	*(*int32)(unsafe.Add(a, _consts[20])) = b
	t = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b+260))) = t
	af = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = af + 1
	H = k + 16
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	I = 0
	ah = Fn905(m, b+264, H, H+ag, I, I, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+264))
	al = *(*int32)(unsafe.Add(a, uint32(b)+268))
	am = Fn903(m, ak, al, s, b+260)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ap = Fn896(m, ao, am)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
h:
	Fn890(m, b+264)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn890(m, b+260)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[20])) = 0
	goto b
g:
	if i != 3 {
		s = 1
		goto c
	}
	e = l0 + 80
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 8 {
		goto m
	}
	q = c
n:
	if q == 0 {
		goto o
	}
	E = 3
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9525(m, E, E, ac+16, 0, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = S
	goto g
d:
	F = 8
	G = *(*int32)(unsafe.Add(a, uint32(r-F)))
	if uint32(G-1) < uint32(F) {
		s = G
		goto c
	}
	Fn9533(m, 3, 8853362, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		r = n
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if f == c {
		r = n
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if X&1 != 0 {
		goto p
	}
	B = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(g == c)
	if g == c {
		h = C
		goto e
	}
	if g != 0 {
		B = g
		goto q
	}
	h = C
e:
	D = h
r:
	if D != 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, _consts[22]))
	q = aa
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+288))
	o = Y
	p = y - 1
u:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = base.B2i32(z == c)
	if z == c {
		h = A
		goto e
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto u
	}
	h = A
	goto e
t:
	D = 0
	goto r
s:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	r = Z
	goto d
o:
	Fn9525(m, 9, 3, 0, 18, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, d, ah, A, B, c, b, e, f, n, C, D, E, F, ai, G int32
	var o, p, q, H, i, I, J, K, L, aj, N, O, ak, r, P, Q int32
	var R, S, T, s, al, U, t, u, v, V, j, W, X, Y, w, am int32
	var Z, x, an, y, aa, ab, ac, k, l, g, z, h, ad, ae, ao, af int32
	var ap int32
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = l2 - ah
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(A) < uint32(B) {
		goto c
	}
	c = B
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto e
	}
	if uint32(c) <= uint32(b) {
		g = e
		z = b
		h = f
		goto b
	}
	R = 1
	S = b + R
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if (c-b)&R != 0 {
		goto f
	}
	t = e
	u = b
	v = f
g:
	if S == c {
		k = t
		l = v
		goto a
	}
	V = t
	j = u + T
	W = v
	X = c - u
h:
	Y = 1
	w = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	am = base.B2i32(w&255 == 10)
	if w&255 == 10 {
		goto i
	}
	Z = W + base.B2i32(-65 < w)
j:
	x = int32(*(*int8)(unsafe.Add(a, uint32(j+1))))
	an = base.B2i32(x&255 == 10)
	if x&255 == 10 {
		goto k
	}
	y = Z + base.B2i32(-65 < x)
l:
	aa = V + am + an
	ab = 2
	ac = X - ab
	if ac != 0 {
		V = aa
		j = j + ab
		W = y
		X = ac
		goto h
	}
	k = aa
	l = y
a:
	g = k
	z = c
	h = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ae) <= 48 {
		goto m
	}
	af = 8589549
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	Fn373(m, ad, g, h, 9302509, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto o
	}
	m.G0 = d + 16
	return
c:
	c = A
	goto d
e:
	if uint32(c) <= uint32(b) {
		g = e
		z = b
		h = f
		goto b
	}
	C = 1
	D = b + C
	if (c-b)&C != 0 {
		goto p
	}
	o = e
	p = b
	q = f
q:
	if D == c {
		k = o
		l = q
		goto a
	}
	H = o
	i = n + p<<2
	I = q
	J = c - p
r:
	K = 2
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = base.B2i32(L == 10)
	if L == 10 {
		goto s
	}
	N = I + K
t:
	O = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ak = base.B2i32(O == 10)
	if O == 10 {
		goto u
	}
	r = N
v:
	P = H + aj + ak
	Q = J - 2
	if Q != 0 {
		H = P
		i = i + 8
		I = r
		J = Q
		goto r
	}
	k = P
	l = r
	goto a
p:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+b<<2)))
	ai = base.B2i32(F == 10)
	if F == 10 {
		goto w
	}
	G = f + E
x:
	o = e + ai
	p = D
	q = G
	goto q
w:
	G = E
	goto x
s:
	N = K
	goto t
u:
	r = 1
	goto v
f:
	s = int32(*(*int8)(unsafe.Add(a, uint32(b+T))))
	al = base.B2i32(s&255 == 10)
	if s&255 == 10 {
		goto y
	}
	U = f + base.B2i32(-65 < s)
z:
	t = e + al
	u = S
	v = U
	goto g
y:
	U = 1
	goto z
i:
	Z = Y
	goto j
k:
	y = Y
	goto l
m:
	ao = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[23])))
	af = ao
	goto n
o:
	return
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, f, c, L, N, k, l, t, O, u, d, v, w, x, y, n int32
	var o, P, z, g, h, Q, A, B, C, p, D, R, b, q, S, T int32
	var E, F, G, U, e, V, W, X, Y, H, I, Z, r, s, aa, J int32
	var K, ab, i int64
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	c = int32(1) << (uint(f) % 32)
	L = base.B2i32(l3 == -2)
	if l3 == -2 {
		d = j
		goto f
	}
	if l3 < 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = j
	l = l3
l:
	if 9999 < uint32(k) {
		goto c
	}
	if uint32(int32(uint32(N<<(uint(f)%32))>>2)) <= uint32(l) {
		goto c
	}
	t = k + 1
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(O+l<<2)))
	if 0 <= u {
		k = t
		l = u
		goto l
	}
	d = t
f:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(l4) < uint32(v) {
		goto m
	}
	w = l4
n:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = w
	if l4 != 0 {
		goto o
	}
	x = 1
p:
	if x != 0 {
		goto q
	}
	n = 0
	if d == -1 {
		r = n
		goto d
	}
	o = Fn9499(m, d, c, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	if o != 0 {
		goto r
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l5))) = K
	s = n
h:
	Fn9438(m, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	J = -1
s:
	return J
c:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	d = -1
	goto f
m:
	w = v
	goto n
o:
	x = L
	goto p
q:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(l5)+4)) = 0
	s = y
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	s = r
	goto h
t:
	g = l3
	h = 0
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if uint32(Q) <= uint32(h) {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(int32(base.Ui32(int32(-1))>>(uint(A)%32))) < uint32(g) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	C = int32(int64(B) + int64(h<<(uint(f)%32)))
	p = (g + 1) << (uint(A) % 32)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(R) < uint32(int32(int64(p)+int64(c))) {
		goto i
	}
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, C, int32(int64(p)+int64(D)), c)
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(Y+g<<2)))
	if 0 <= H {
		goto v
	}
	return 0
g:
	return 0
r:
	z = d << (uint(f) % 32)
	if z != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	if l3 < 0 {
		J = n
		goto s
	}
	goto t
w:
	base.MemoryFill(m, o, int32(0), z)
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	r = B
	goto d
a:
	Z = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = Z
	goto d
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == -1 {
		goto y
	}
	q = 0
	S = base.B2i32(b < q)
	if b < q {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, _consts[24]))
	if T <= b {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	if E == 0 {
		goto z
	}
	F = E + b*20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 <= G {
		e = G
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if U != 1 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	i = -1
e:
	if i == -1 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = Fn12017(m, W, C, c)
	a = m.M
	if X != c {
		goto a
	}
	goto j
b:
	V = Fn12000(m, e)
	a = m.M
	if V != 0 {
		goto A
	}
	ab = Fn27710(m, e, base.I64_extend_i32_s(p), q)
	a = m.M
	i = ab
	goto e
k:
	if S == 0 {
		e = b
		goto b
	}
	i = -1
	goto e
z:
	e = b
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[1])) = 70
	i = -1
	goto e
v:
	I = h + 1
	if I == 10000 {
		goto a
	}
	g = H
	h = I
	goto u
}
func Fn1870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, T, aw, o, ax, p, b, ay, az, q, aA, U, aB, G, H, V int32
	var W, X, r, Y, s, Z, aa, I, aC, aD, aE, c, J, aF, K, t int32
	var aG, ab, aH, L, N, ac, ad, ae, u, af, v, ag, aI, ah, aJ, aK int32
	var aL, O, aM, ai, aj, ak, aN, aO, w, aP, al, d, f, aQ, aR, aS int32
	var x, g, aT, P, y, aU, aV, aW, aX, z, A, B, C, am, aY, j int32
	var an, e, h, D, E, k, aZ, a0, a1, ao, a2, ap, a3, aq, a4, ar int32
	var Q, i, l, F, as, R, n, at, S, au, a5 int32
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != 2 {
		goto k
	}
	p = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[26]))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay == 8 {
		goto l
	}
	I = b
m:
	if I == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn9525(m, 3, 1, aD+16, 0, p)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return
k:
	T = 2
	Fn9524(m, T, T)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = 0
	Fn9525(m, 1, o, o, o, o)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		return
	}
a:
	return
b:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	al = 8
	d = *(*int32)(unsafe.Add(a, uint32(aP-al)))
	f = *(*int32)(unsafe.Add(a, uint32(w-al)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if aQ != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if aR != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aS <= 0 {
		goto d
	}
	x = 5156
	g = 0
o:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if aT != 0 {
		goto p
	}
	y = x + f
	aU = *(*int32)(unsafe.Add(a, uint32(y+1044)))
	aV = *(*int32)(unsafe.Add(a, uint32(y-3092)))
	aW = *(*int32)(unsafe.Add(a, uint32(y-4116)))
	aX = *(*int32)(unsafe.Add(a, uint32(y-5140)))
	z = aU
	A = aV
	B = aW
	C = aX
q:
	am = 0
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if aY == am {
		goto r
	}
	S = B<<8 + C<<16 + A + z<<24
g:
	*(*int32)(unsafe.Add(a, uint32(x+d))) = S
	au = g + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if au < a5 {
		x = x + 4
		g = au
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
s:
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = aO
	goto b
h:
	if O == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ai = 0
	aj = aM + 16
	ak = 3
u:
	Fn9525(m, ak, 2, aj, ai, J)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return
v:
	aL = *(*int32)(unsafe.Add(a, _consts[26]))
	O = aL
	goto h
w:
	ah = l0 - -64
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aJ == 8 {
		goto s
	}
	Fn9525(m, 9, 2, 0, 18, ah)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	return
i:
	J = l0 - -64
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aF != 8 {
		O = c
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if c == 0 {
		w = K
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if t == c {
		w = K
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aG&1 != 0 {
		goto x
	}
	ae = t
y:
	u = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = base.B2i32(u == c)
	if u == c {
		v = af
		goto e
	}
	if u != 0 {
		ae = u
		goto y
	}
	v = af
e:
	ag = v
z:
	if ag == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	w = aI
	goto b
l:
	if b == 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if q == b {
		c = b
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aA&1 != 0 {
		goto A
	}
	X = q
B:
	r = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(r == b)
	if r == b {
		s = Y
		goto f
	}
	if r != 0 {
		X = r
		goto B
	}
	s = Y
f:
	Z = s
C:
	aa = *(*int32)(unsafe.Add(a, _consts[26]))
	if Z != 0 {
		c = aa
		goto i
	}
	I = aa
	goto m
A:
	U = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if U == 0 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+288))
	G = aB
	H = U - 1
E:
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	W = base.B2i32(V == b)
	if V == b {
		s = W
		goto f
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto E
	}
	s = W
	goto f
D:
	Z = 0
	goto C
n:
	Fn9525(m, 9, 1, 0, 18, p)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return
x:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ab == 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+288))
	L = aH
	N = ab - 1
G:
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	ad = base.B2i32(ac == c)
	if ac == c {
		v = ad
		goto e
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto G
	}
	v = ad
	goto e
F:
	ag = 0
	goto z
t:
	ai = 18
	aj = 0
	ak = 9
	goto u
p:
	P = 255
	z = int32(uint32(g) >> 24)
	A = g & P
	B = int32(uint32(g)>>8) & P
	C = int32(uint32(g)>>16) & P
	goto q
r:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < j {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + 1
	R = j
J:
	n = d + R<<2
	*(*int32)(unsafe.Add(a, uint32(n+1040))) = B
	*(*int32)(unsafe.Add(a, uint32(n+16))) = C
	*(*int32)(unsafe.Add(a, uint32(n+2064))) = A
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29]))) = z
	*(*int32)(unsafe.Add(a, uint32(n+3088))) = 0
	S = R
	goto g
j:
	S = at
	goto g
H:
	an = -1
	e = d + 6200
	h = am
	D = an
	E = an
	k = 260100
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if aZ != 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if h == a0 {
		i = D
		l = E
		F = k
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	ao = a1 - B
	a2 = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	ap = a2 - C
	a3 = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	aq = a3 - A
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = a4 - z
	Q = ao*ao + ap*ap + aq*aq + ar*ar
	if k <= Q {
		i = D
		l = E
		F = k
		goto c
	}
	if Q != 0 {
		i = D
		l = h
		F = Q
		goto c
	}
	at = h
	goto j
M:
	if i != -1 {
		R = i
		goto J
	}
	if j == 256 {
		at = l
		goto j
	}
	goto I
c:
	as = h + 1
	if j != as {
		e = e + 4
		h = as
		D = i
		E = l
		k = F
		goto K
	}
	goto M
L:
	i = h
	l = E
	F = k
	goto c
}
func Fn1871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, T, ax, o, ay, p, b, az, aA, q, aB, U, aC, G, H, V int32
	var W, X, r, Y, s, Z, aa, I, aD, aE, aF, c, J, aG, K, t int32
	var aH, ab, aI, L, N, ac, ad, ae, u, af, v, ag, aJ, ah, aK, aL int32
	var aM, O, aN, ai, aj, ak, aO, aP, w, aQ, al, d, f, aR, aS, aT int32
	var x, g, aU, P, y, am, aV, aW, aX, aY, z, A, B, C, an, aZ int32
	var j, ao, e, h, D, E, k, a0, a1, a2, ap, a3, aq, a4, ar, a5 int32
	var as, Q, i, l, F, at, R, n, au, S, av, a6 int32
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw != 2 {
		goto k
	}
	p = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[26]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 8 {
		goto l
	}
	I = b
m:
	if I == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn9525(m, 3, 1, aE+16, 0, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return
k:
	T = 2
	Fn9524(m, T, T)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = 0
	Fn9525(m, 1, o, o, o, o)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		return
	}
a:
	return
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	al = 8
	d = *(*int32)(unsafe.Add(a, uint32(aQ-al)))
	f = *(*int32)(unsafe.Add(a, uint32(w-al)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = f
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if aR != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if aS != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aT <= 0 {
		goto d
	}
	x = 4132
	g = 0
o:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	if aU != 0 {
		goto p
	}
	y = x + f
	am = 2068
	aV = *(*int32)(unsafe.Add(a, uint32(y+am)))
	aW = *(*int32)(unsafe.Add(a, uint32(y-am)))
	aX = *(*int32)(unsafe.Add(a, uint32(y-3092)))
	aY = *(*int32)(unsafe.Add(a, uint32(y-4116)))
	z = aV
	A = aW
	B = aX
	C = aY
q:
	an = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if aZ == an {
		goto r
	}
	S = B<<8 + C<<16 + A + z<<24
g:
	*(*int32)(unsafe.Add(a, uint32(x+d))) = S
	av = g + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if av < a6 {
		x = x + 4
		g = av
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
s:
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = aP
	goto b
h:
	if O == 0 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ai = 0
	aj = aN + 16
	ak = 3
u:
	Fn9525(m, ak, 2, aj, ai, J)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return
v:
	aM = *(*int32)(unsafe.Add(a, _consts[26]))
	O = aM
	goto h
w:
	ah = l0 - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aK == 8 {
		goto s
	}
	Fn9525(m, 9, 2, 0, 18, ah)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return
i:
	J = l0 - -64
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aG != 8 {
		O = c
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if c == 0 {
		w = K
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if t == c {
		w = K
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aH&1 != 0 {
		goto x
	}
	ae = t
y:
	u = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = base.B2i32(u == c)
	if u == c {
		v = af
		goto e
	}
	if u != 0 {
		ae = u
		goto y
	}
	v = af
e:
	ag = v
z:
	if ag == 0 {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	w = aJ
	goto b
l:
	if b == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if q == b {
		c = b
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aB&1 != 0 {
		goto A
	}
	X = q
B:
	r = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(r == b)
	if r == b {
		s = Y
		goto f
	}
	if r != 0 {
		X = r
		goto B
	}
	s = Y
f:
	Z = s
C:
	aa = *(*int32)(unsafe.Add(a, _consts[26]))
	if Z != 0 {
		c = aa
		goto i
	}
	I = aa
	goto m
A:
	U = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if U == 0 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+288))
	G = aC
	H = U - 1
E:
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	W = base.B2i32(V == b)
	if V == b {
		s = W
		goto f
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto E
	}
	s = W
	goto f
D:
	Z = 0
	goto C
n:
	Fn9525(m, 9, 1, 0, 18, p)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return
x:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ab == 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)+288))
	L = aI
	N = ab - 1
G:
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	ad = base.B2i32(ac == c)
	if ac == c {
		v = ad
		goto e
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto G
	}
	v = ad
	goto e
F:
	ag = 0
	goto z
t:
	ai = 18
	aj = 0
	ak = 9
	goto u
p:
	P = 255
	z = int32(uint32(g) >> 24)
	A = g & P
	B = int32(uint32(g)>>8) & P
	C = int32(uint32(g)>>16) & P
	goto q
r:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < j {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + 1
	R = j
J:
	n = d + R<<2
	*(*int32)(unsafe.Add(a, uint32(n+1040))) = B
	*(*int32)(unsafe.Add(a, uint32(n+16))) = C
	*(*int32)(unsafe.Add(a, uint32(n+2064))) = A
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29]))) = z
	*(*int32)(unsafe.Add(a, uint32(n+3088))) = 0
	S = R
	goto g
j:
	S = au
	goto g
H:
	ao = -1
	e = d + 6200
	h = an
	D = ao
	E = ao
	k = 260100
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if a0 != 0 {
		goto L
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if h == a1 {
		i = D
		l = E
		F = k
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	ap = a2 - B
	a3 = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	aq = a3 - C
	a4 = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	ar = a4 - A
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	as = a5 - z
	Q = ap*ap + aq*aq + ar*ar + as*as
	if k <= Q {
		i = D
		l = E
		F = k
		goto c
	}
	if Q != 0 {
		i = D
		l = h
		F = Q
		goto c
	}
	au = h
	goto j
M:
	if i != -1 {
		R = i
		goto J
	}
	if j == 256 {
		au = l
		goto j
	}
	goto I
c:
	at = h + 1
	if j != at {
		e = e + 4
		h = at
		D = i
		E = l
		k = F
		goto K
	}
	goto M
L:
	i = h
	l = E
	F = k
	goto c
}
func Fn1919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, ab, H, ac, h, ad, i, c, ae, af, j, ag, I, ah, p int32
	var q, J, K, L, k, N, l, O, ai, r, aj, s, ak, al, am, an int32
	var P, ao, ap, aq, t, ar, as, at, au, Q, av, u, aw, ax, ay, az int32
	var R, aA, v, aB, aC, aD, aE, S, aF, w, aG, T, aH, aI, U, aJ int32
	var aK, x, aL, n, d, e, f, g, y, V, z, A, aM, W, B, C int32
	var X, D, E, aN, Y, F, o, G, Z int32
	aa = m.G0
	b = aa - 32
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != 6 {
		goto k
	}
	i = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[26]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 8 {
		goto l
	}
	r = c
m:
	if r != 0 {
		goto n
	}
	Fn9525(m, 9, 1, 0, 18, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
k:
	H = 6
	Fn9524(m, H, H)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 0
	Fn9525(m, 1, h, h, h, h)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	return
e:
	t = l0 + 80
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ar == 4 {
		goto o
	}
	at = Fn9548(m, t, b+24, 3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto f
	}
	Q = 0
	Fn9525(m, 9, 3, Q, Q, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
n:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, ap+16, 0, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
c:
	s = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 4 {
		goto p
	}
	am = Fn9548(m, s, b+28, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto e
	}
	P = 0
	Fn9525(m, 9, 2, P, P, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if j == c {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ag&1 != 0 {
		goto q
	}
	L = j
r:
	k = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(k == c)
	if k == c {
		l = N
		goto d
	}
	if k != 0 {
		L = k
		goto r
	}
	l = N
d:
	O = l
s:
	if O != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[26]))
	r = ai
	goto m
q:
	I = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if I == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+288))
	p = ah
	q = I - 1
u:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = base.B2i32(J == c)
	if J == c {
		l = K
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto u
	}
	l = K
	goto d
t:
	O = 0
	goto s
p:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	goto e
f:
	u = l0 + 96
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aw == 4 {
		goto v
	}
	ay = Fn9548(m, u, b+20, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto g
	}
	R = 0
	Fn9525(m, 9, 4, R, R, u)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
o:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	goto f
g:
	v = l0 + 112
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aB == 4 {
		goto w
	}
	aD = Fn9548(m, v, b+16, 5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto h
	}
	S = 0
	Fn9525(m, 9, 5, S, S, v)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
v:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	goto g
h:
	w = l0 + 128
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aG == 4 {
		goto x
	}
	aH = Fn9548(m, w, b+12, 6)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = aK
z:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	n = *(*int32)(unsafe.Add(a, uint32(aL-8)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != f {
		goto i
	}
	if e != g {
		goto i
	}
	Fn2115(m, n, d, e, x)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
w:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	goto h
x:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	x = T
	goto z
y:
	U = 0
	Fn9525(m, 9, 6, U, U, w)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
i:
	if e < g {
		goto B
	}
	y = g
C:
	V = 0
	if V < y {
		goto D
	}
	z = V
E:
	if g < e {
		goto F
	}
	A = g
G:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = aM - 1
	if A < W {
		goto H
	}
	B = W
I:
	if B < z {
		goto j
	}
	if d < f {
		goto J
	}
	C = f
K:
	X = 0
	if X < C {
		goto L
	}
	D = X
M:
	if f < d {
		goto N
	}
	E = f
O:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = aN - 1
	if E < Y {
		goto P
	}
	F = Y
Q:
	if F < D {
		goto j
	}
	o = z
R:
	G = D
S:
	Fn2115(m, n, G, o, x)
	a = m.M
	Z = G + 1
	if F+1 != Z {
		G = Z
		goto S
	}
	if o < B {
		o = o + 1
		goto R
	}
j:
	goto A
B:
	y = e
	goto C
D:
	z = y
	goto E
F:
	A = e
	goto G
H:
	B = A
	goto I
J:
	C = d
	goto K
L:
	D = C
	goto M
N:
	E = d
	goto O
P:
	F = E
	goto Q
}
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, W, b, k, X, Y, u, l, n, o, v, w, x, p, Z, d int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, q, N int32
	var c, e, f, O, aa, ab, r, P, j, ac, ad, ae, af, ag, ah, Q int32
	var R, ai, aj, S, T, U, g, ak, V, al, am, an, ao, h, ap, s int32
	var aq, ar, as, at, i, au int64
	_, _, _ = ad, ag, an
	t = 0
	W = m.G0
	b = W - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == t {
		goto d
	}
	X = Fn11253(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	u = l2
	l = 0
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if n != 0 {
		goto g
	}
h:
	s = 0
e:
	m.G0 = b + 48
	return s
d:
	s = -1
	goto e
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = ap
	l = h
	goto f
i:
	g = Fn9485(m, c&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	V = g + 16
	if c != 0 {
		goto j
	}
k:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(V+c))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = Fn11300(m, am, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = c + f
	goto b
g:
	if n != 46 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = (S - 1) & l
	if T != 0 {
		goto m
	}
	U = 0
n:
	if aj != U+l {
		s = -1
		goto e
	}
	goto h
l:
	o = b + 44
	v = b + 40
	w = b + 36
	x = 0
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[32]))))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	z = y & (d - 1)
	if z != 0 {
		goto o
	}
	A = x
p:
	*(*int32)(unsafe.Add(a, uint32(v))) = A + y
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(d) < uint32(B) {
		goto q
	}
	C = d
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	D = p + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32((E-48)&255) {
		goto s
	}
	F = E
	G = x
	H = D
t:
	I = 10
	J = 255
	K = 48
	L = G*I + F&J - K
	q = H + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32((N-K)&J) < uint32(I) {
		F = N
		G = L
		H = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	c = L
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = c*e + f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if uint32(ab) < uint32(O) {
		goto d
	}
	if uint32((n-65)&255) < 26 {
		h = O
		goto b
	}
	if base.B2i32(e == 1)&base.B2i32(2 <= uint32(c)) != 0 {
		goto i
	}
	if c == 0 {
		h = f
		goto b
	}
	r = f
	P = c
v:
	j = r + k
	switch e - 2 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	case 6:
		goto y
	}
	at = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	i = at
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(i)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = Fn11300(m, ac, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e == 8 {
		goto z
	}
A:
	Q = e + r
	R = P - 1
	if R != 0 {
		r = Q
		P = R
		goto v
	}
	h = Q
	goto b
o:
	A = d - z
	goto p
q:
	C = B
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	c = 1
	goto u
y:
	as = *(*int64)(unsafe.Add(a, uint32(j)))
	i = as
	goto c
x:
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	i = ar
	goto c
w:
	aq = int64(*(*uint16)(unsafe.Add(a, uint32(j))))
	i = aq
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	au = int64(uint64(i) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(au)
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = Fn11300(m, af, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto A
m:
	U = S - T
	goto n
j:
	base.MemoryCopy(m, V, f+k, c)
	goto k
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var F, e, b, G, H, I, J, K, q, L, g, r, h, s, N, t int32
	var u, v, O, P, c, Q, R, k, S, w, T, U, l, V, x, W int32
	var X, Y, Z, y, aa, ab, ac, z, d, ad, n, ae, af, ag, ah, A int32
	var ai, o, aj, f, ak, B, C, i, j, D, al, am, p, an, ao, E int32
	var ap, aq, ar int32
	_ = W
	F = m.G0
	e = F - 1024
	m.G0 = e
	b = Fn11251(m, 25536168, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if l5 == 0 {
		g = 0
		goto c
	}
	I = Fn27955(m, l2)
	a = m.M
	if I != l3 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[33]))
	q = Fn9264(m, l2, 8990680, 8, 0, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
b:
	m.G0 = e + 1024
	return
a:
	return
e:
	Fn9533(m, 1, 8696607, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h != 0 {
		goto g
	}
	O = Fn9493(m, 1, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[Q].(func(*base.Module, int32, int32))(m, c, l6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l5 != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, c, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = Fn9485(m, z&-8+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	n = d + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[ae].(func(*base.Module, int32, int32))(m, n, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ag != 0 {
		goto k
	}
	A = c
l:
	Fn9438(m, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l4 != 0 {
		goto m
	}
	f = Fn9488(m, o, 2, 24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o << 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	B = f + 16
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C != 0 {
		goto n
	}
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(B+ap<<1))) = uint8(aq)
	Fn9438(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto b
f:
	Fn9533(m, 2, 8540414, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	s = Fn9493(m, 1, h+r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 1
	u = h - s&(h-t)
	v = s + u
	*(*uint8)(unsafe.Add(a, uint32(v-t))) = uint8(u)
	c = v
	goto h
i:
	k = Fn9235(m, g, e, 1024)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 < k {
		goto o
	}
	x = k
p:
	W = Fn9230(m, g, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= x {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y != 0 {
		goto q
	}
	y = c
r:
	Fn9438(m, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
o:
	w = k
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[T].(func(*base.Module, int32, int32, int32))(m, c, e, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = Fn9235(m, g, e, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 0 < l {
		w = l
		goto s
	}
	x = l
	goto p
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	y = c - Z
	goto r
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	A = c - ah
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(n+o))) = uint8(aj)
	goto b
n:
	i = B
	j = n
	D = C
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al)>>4))+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(am)
	p = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an&15)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(i+p))) = uint8(ao)
	E = D - p
	if E != 0 {
		i = i + 2
		j = j + p
		D = E
		goto t
	}
	goto d
	goto d
}
func Fn2353(m *base.Module, l0 int32, l1 int32) {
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
	ab = Fn9560(m, aa, 9039558, b+16)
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
	S = 8761836
	if R == S {
		goto o
	}
	t = R
	u = S
	T = 17
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[35]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[35]))))
	if U == V {
		goto q
	}
	w = U - V
c:
	if w != 0 {
		g = Q
		goto b
	}
	c = Fn9461(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 98784247808
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(ap)
	aB = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(c)+31)) = aD
	f = c
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = Fn11407(m, f, av)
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
	Fn9438(m, f)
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
	Fn8924(m, 0, x, 8518105, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = x
	goto b
t:
	e = Fn9461(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(au)
	aG = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(e)+29)) = aI
	f = e
	goto d
u:
	d = Fn9461(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ar)
	aE = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aF
	as = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	f = d
	goto d
k:
	z = h + 16
	A = 8761525
	if z == A {
		goto v
	}
	i = z
	j = A
	B = 14
w:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[35]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[35]))))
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
	H = 8761503
	if G == H {
		goto z
	}
	p = G
	q = H
	I = 15
A:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[35]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[35]))))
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
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, h, y, c, d, z, k, A, B, l, n, e, C, o, D int32
	var E, p, q, F, f, G, r, s, t, H, g, I, J, i, K, L int32
	var j, N, O, u, P, Q, R, S, T, U, v, V, W, w, X, Y int32
	var Z, aa int32
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[45]))
	l = B
	n = 6
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if l2 != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	p = E
	q = 6
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	f = Fn9460(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	s = 4
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	if H&s == r {
		j = t
		goto b
	}
	g = Fn9469(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, g, J, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if K&64 != 0 {
		j = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	j = g
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 0
	Fn10032(m, j, N, O, b - -64, 4, b, u, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if Q != 0 {
		goto i
	}
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	switch T - 4 {
	case 0:
		goto k
	default:
	case 6:
		goto l
	}
c:
	Fn11796(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = b + 80
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = y - h
	d = Fn9485(m, c&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto m
	}
n:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(A)
	l = d
	n = 262
	goto f
a:
	return
m:
	base.MemoryCopy(m, k, h, c)
	goto n
g:
	e = Fn9485(m, l3&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if l3 != 0 {
		goto o
	}
p:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+o))) = uint8(D)
	p = e
	q = 262
	goto h
o:
	base.MemoryCopy(m, o, l2, l3)
	goto p
i:
	Fn2480(m, b - -64, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11796(m, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if V != 4 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = W
	goto d
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = U
	goto d
}
func Fn2904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, H, b, I, o, J, p, K, g, q, r, s, t, L, N, u int32
	var v, w, x, O, y, P, Q, k, l, R, S, c, T, z, U, V int32
	var W, h, X, A, i, B, C, Y, d, Z, aa, ab, D, E, F, ac int32
	var n, ad, e, ae, f, af, G, ag int32
	j = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	Fn2371(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	o = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != o {
		goto f
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 6 {
		goto g
	}
	if q == 4 {
		goto h
	}
	t = 1
	L = Fn9555(m, g, b+24, b+20, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	u = g
	v = t
	w = 9
	x = 28
j:
	Fn9525(m, w, v, 0, x, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	R = Fn2850(m, b+28, k, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) <= 55295 {
		goto l
	}
	if uint32(c) <= 65535 {
		goto m
	}
	if 1114111 < uint32(c) {
		h = 3796
		goto d
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[46]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+V<<1)+uint32(_consts[47]))))
	h = c&31 + W<<2
d:
	X = int32(*(*int16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[47]))))
	A = X >> 13
	if A == -4 {
		goto n
	}
	d = c + A
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = Q
	l = P
	goto c
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	k = y
	l = -1
	goto c
f:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = j
	v = j
	w = o
	x = 0
	goto j
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	k = r
	l = s
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[47]))))
	h = c&31 + T<<2
	goto d
m:
	if uint32(c) < 56320 {
		goto p
	}
	z = 0
q:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+z)+uint32(_consts[47]))))
	h = c&31 + U<<2
	goto d
p:
	z = 640
	goto q
n:
	i = -156
r:
	B = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	C = B & 2097151
	if C == c {
		goto s
	}
	if C <= c {
		goto t
	}
u:
	d = c
	goto e
s:
	Y = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>19)&8188)+uint32(_consts[49])))
	d = Y & 2097151
	goto e
t:
	if i != 0 {
		i = i + 4
		goto r
	}
	goto u
o:
	if uint32(d) <= 127 {
		goto v
	}
	if uint32(d) <= 2047 {
		goto w
	}
	if uint32(d) <= 65535 {
		goto x
	}
	ab = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ab)
	D = b + 17
	E = int32(uint32(d)>>18) | -16
	F = 3
y:
	ac = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	n = F
z:
	ad = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+15+n))) = uint8(ad)
	e = n + 1
A:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(e+(b+15)))) = uint8(ae)
	f = Fn9459(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	G = f + 16
	if e != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(e+G))) = uint8(ag)
	goto b
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	e = 1
	goto A
w:
	aa = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aa)
	n = 1
	goto z
x:
	D = b + 16
	E = int32(uint32(d)>>12) | -32
	F = 2
	goto y
B:
	base.MemoryCopy(m, G, b+15, e)
	goto C
}
func Fn2905(m *base.Module, l0 int32, l1 int32) {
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
	Fn2371(m, l)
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
	R = Fn9555(m, k, b+24, b+20, x)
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
	Fn9525(m, A, z, 0, B, y)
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
	W = Fn2850(m, b+28, n, o)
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
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[50]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aa<<1)+uint32(_consts[51]))))
	g = c&31 + ab<<2
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[51]))))
	if h&8 == 0 {
		goto p
	}
	i = int32(uint32(h)>>3) & 8190
	E = i + 24075186
	e = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[52]))))
	if h&2 == 0 {
		goto f
	}
	if e&16 == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[53]))))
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
	Fn9524(m, t, t)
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
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[51]))))
	g = c&31 + Y<<2
	goto b
o:
	if uint32(c) < 56320 {
		goto v
	}
	D = 0
w:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+D)+uint32(_consts[51]))))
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
		ae = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))))
		af = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[55]))))
		d = ae<<16 | af
		goto e
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[54]))))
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
	j = Fn9459(m)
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
func Fn2908(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, I, b, J, o, K, p, L, g, q, r, s, t, N, O, u int32
	var v, w, x, P, y, Q, R, k, l, S, T, c, U, z, V, W int32
	var X, h, A, B, i, C, D, Y, d, Z, aa, ab, E, F, G, ac int32
	var n, ad, e, ae, f, af, H, ag int32
	j = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	Fn2371(m, j)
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
	N = Fn9555(m, g, b+24, b+20, t)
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
	Fn9525(m, w, v, 0, x, u)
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
	S = Fn2850(m, b+28, k, l)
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
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[46]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+W<<1)+uint32(_consts[47]))))
	h = c&31 + X<<2
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[47]))))
	if A&768 == 0 {
		goto e
	}
	B = base.I32_extend16_s(A) >> 13
	if B != -4 {
		goto o
	}
	i = -156
p:
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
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
	Fn9524(m, p, p)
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
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[47]))))
	h = c&31 + U<<2
	goto d
n:
	if uint32(c) < 56320 {
		goto s
	}
	z = 0
t:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+z)+uint32(_consts[47]))))
	h = c&31 + V<<2
	goto d
s:
	z = 640
	goto t
q:
	Y = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>19)&8188)+uint32(_consts[49])))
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
	f = Fn9459(m)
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
func Fn3064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, w, J, e, x, d, y, f, z, A, K, B, C, L, N, g int32
	var h, i, j, O, D, P, E, k, l, n, o, Q, F, R, G, p int32
	var S, q, T, H, U, V, r, W, X, Y, Z, s, t, aa, ab, ac int32
	var ad, ae, I, af, ag, ah, c, ai int32
	var u, v float64
	b = l1
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w != 10 {
		goto i
	}
	Fn3067(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	I = Fn3066(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if I != 0 {
		b = I
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	return ah
d:
	Fn3067(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	c = 12
	goto b
i:
	switch w - 1 {
	case 0:
		goto j
	default:
		goto c
	case 10:
		goto k
	case 11:
		goto l
	case 13:
		goto m
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa|32 != 110 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ac = Fn3065(m, l0, l2, t+1, t+ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return ac
l:
	H = 12
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U != 43 {
		c = H
		goto b
	}
	Fn3067(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = Fn3066(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if r == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if Z != 1 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	s = r
	goto e
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	v = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_gt(v, float64(2.147483647e+09)) != 0 {
		q = 2147483647
		goto f
	}
	if base.F64_lt(v, float64(-2.147483648e+09)) != 0 {
		q = -2147483647
		goto f
	}
	q = base.I32_trunc_sat_f64_s(v)
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	Fn3067(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
j:
	x = 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = d + x
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if z&223 != 78 {
		goto o
	}
	B = y
	C = x
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	L = Fn3065(m, l0, l2, B, f+d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return L
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if J != 0 {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_gt(u, float64(2.147483647e+09)) != 0 {
		e = 2147483647
		goto g
	}
	if base.F64_lt(u, float64(-2.147483648e+09)) != 0 {
		e = -2147483647
		goto g
	}
	e = base.I32_trunc_sat_f64_s(u)
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	s = b + 32
	goto e
q:
	g = 12
	switch f - 3 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		c = g
		goto b
	}
o:
	if z != 45 {
		goto q
	}
	A = 12
	if uint32(f) < 2 {
		c = A
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if K&223 != 78 {
		c = A
		goto b
	}
	B = d + 2
	C = -1
	goto p
a:
	return 0
s:
	l = d
	n = 20858590
	o = 3
t:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[56]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[56]))))
	if F != G {
		goto u
	}
	p = 1
	if o != 0 {
		l = l + p
		n = n + p
		o = o - p
		goto t
	}
u:
	if base.B2i32(F == G) == 0 {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 2
	goto d
r:
	h = d
	i = 20858586
	j = 2
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[56]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[56]))))
	if D != E {
		goto w
	}
	k = 1
	if j != 0 {
		h = h + k
		i = i + k
		j = j - k
		goto v
	}
w:
	if base.B2i32(D == E) == 0 {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = 4294967298
	goto d
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	return Y
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn3470(m, l0, b, 2)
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
	n = Fn3470(m, l0, b, 2)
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
	Fn3467(m, l0, l1, 9)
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
	o = Fn3470(m, l0, l1, 2)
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
	G = Fn3505(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = G
	goto a
i:
	Fn3467(m, l0, l1, 8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = 1
	goto a
h:
	B = Fn3476(m, l0, l1, 0)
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
func Fn3712(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var j, b, e, h, k, f, A, p, q, l, r, s, t, B, n, u int32
	var o, i, v, w, x, y, z, C, D, c, d, a int32
	if l1 == 0 {
		goto d
	}
	j = l0 + l1
	b = l0
	e = 0
e:
	h = b + 1
	k = int32(*(*uint8)(unsafe.Add(g, uint32(b))))
	switch k - 14 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 13:
		goto h
	}
	o = base.I32_extend8_s(k)
	if 1 < uint32(e-3) {
		goto c
	}
	if 93 < uint32((o-33)&255) {
		goto c
	}
	i = 0
	if h == j {
		a = i
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(g, uint32(b)+1)))
	if 93 < uint32((v-33)&255) {
		a = i
		goto a
	}
	w = b + 2
	x = k*94 + v
	y = x - 3135
	z = x - 3102
	if e == 3 {
		goto i
	}
	if 7243 < uint32(z) {
		a = i
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(g, uint32(y<<1)+uint32(_consts[57]))))
	if D == 0 {
		a = i
		goto a
	}
	c = w
	d = 4
b:
	if uint32(c) < uint32(j) {
		b = c
		e = d
		goto e
	}
	a = base.B2i32(d == 0)
a:
	return a
d:
	return 1
j:
	c = n
	d = 2
	goto b
g:
	u = 0
	if e == 5 {
		c = h
		d = u
		goto b
	}
	a = u
	goto a
f:
	if e != 0 {
		goto k
	}
	c = h
	d = 5
	goto b
h:
	f = 0
	if e == 5 {
		a = f
		goto a
	}
	if j-h < 2 {
		a = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(g, uint32(b)+1)))
	switch A - 36 {
	case 0:
		goto l
	default:
		a = f
		goto a
	case 4:
	}
	B = int32(*(*uint8)(unsafe.Add(g, uint32(b)+2)))
	n = b + 3
	switch B - 66 {
	case 0, 6:
		goto m
	default:
		a = f
		goto a
	case 7:
		goto j
	case 8:
		c = n
		d = 1
		goto b
	}
l:
	p = b + 3
	q = int32(*(*uint8)(unsafe.Add(g, uint32(b)+2)))
	if q&253 == 64 {
		goto n
	}
	if q != 40 {
		a = f
		goto a
	}
	if p == j {
		a = f
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(g, uint32(b)+3)))
	r = l + -64
	if 4 < uint32(r) {
		a = f
		goto a
	}
	if int32(1)<<(uint(r)%32)&21 == 0 {
		a = f
		goto a
	}
	if l == 68 {
		goto o
	}
	s = e
p:
	if l&253 == 64 {
		goto q
	}
	t = s
r:
	c = b + 4
	d = t
	goto b
n:
	c = p
	d = 3
	goto b
o:
	s = 4
	goto p
q:
	t = 3
	goto r
m:
	c = n
	d = 0
	goto b
k:
	return 0
c:
	if 0 <= o {
		goto s
	}
	if uint32((o+95)&255) <= 62 {
		c = h
		d = e
		goto b
	}
	return 0
i:
	if 7840 < uint32(z) {
		a = i
		goto a
	}
	C = int32(*(*uint16)(unsafe.Add(g, uint32(y<<1)+uint32(_consts[58]))))
	if C == 0 {
		a = i
		goto a
	}
	c = w
	d = 3
	goto b
s:
	c = h
	d = e
	goto b
}
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		q = f<<1 + 22135966
		goto d
	}
	if 7968 < uint32(f) {
		goto j
	}
e:
	q = p<<1 + 22055104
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
	q = f<<1 + 22122206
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
func Fn3772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, t, i, b, d, j, l, c, u, D, E, F, q, v, w, x int32
	var y, z, r, s, A, B, e, G, C, f, n, g, h, k, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = p + t
	if t == 0 {
		goto g
	}
	if l3 == 0 {
		goto g
	}
	b = l2
	d = p
j:
	j = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == 126 {
		goto k
	}
	q = base.I32_extend8_s(l)
	v = 255
	w = (q - 33) & v
	if base.B2i32(8 < uint32(w))&base.B2i32(71 < uint32((q-48)&v)) != 0 {
		goto h
	}
	if uint32(i) <= uint32(j) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if x != 1 {
		C = x
		goto i
	}
	y = -1
	if 93 < uint32(w) {
		e = y
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 93 < uint32((z-33)&255) {
		e = y
		goto b
	}
	r = l*192 + z
	switch r - 6372 {
	case 0:
		e = 12539
		goto b
	default:
	case 6:
		goto l
	case 8:
		goto m
	}
	s = r - 192
	if s&32736 == 7200 {
		goto c
	}
	if uint32(s-6368) < 11 {
		goto c
	}
	A = r - 128
	if A == 6499 {
		goto c
	}
	if uint32(s-7547) < 10 {
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[59]))))
	if B != 0 {
		e = B
		goto b
	}
c:
	e = -1
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	n = d + 2
d:
	g = n
	h = b + 4
e:
	if uint32(i) <= uint32(g) {
		k = g
		o = h
		goto f
	}
	if uint32(h) < uint32(l2+l3<<2) {
		b = h
		d = g
		goto j
	}
	k = g
	o = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - k
	return (o - l2) >> 2
g:
	k = p
	o = l2
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	n = f
	goto d
k:
	if j == i {
		goto n
	}
	c = d + 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch u - 123 {
	case 0:
		goto o
	case 1:
		f = c
		goto a
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
	if u == 10 {
		g = c
		h = b
		goto e
	}
	f = c
	goto a
n:
	k = i
	o = b
	goto f
q:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if F != 0 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 126
	n = c
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	if E != 0 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	g = c
	h = b
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if D != 1 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	g = c
	h = b
	goto e
i:
	if C != 0 {
		f = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = j
	goto d
h:
	if q < 0 {
		f = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	C = G
	goto i
m:
	e = 8741
	goto b
l:
	e = 8213
	goto b
}
func Fn3991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, b, t, u, v, h, w, x, y, d, e, z, A, B, C int32
	var D, E, F, c, f, G, H, I, J, i, K, L, N, O, P, j int32
	var k, Q, R, S, T, U, V, W, X, l, Y, Z, aa, ab, ac, n int32
	var ad, ae, af, ag, ah, o, ai, aj, ak, al, am, p, an, ao, ap, aq int32
	var ar, as, q, at, au, av, aw, ax, ay, az, r, aA, aB, aC, aD, aE int32
	_ = N
	g = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if u == 8 {
		goto e
	}
	h = g
f:
	w = Fn9561(m, t, h, 8556645, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(C) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		goto j
	}
	j = f
k:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	S = *(*int32)(unsafe.Add(a, uint32(k)+856))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, k, Q, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(q)+856))
	au = *(*int32)(unsafe.Add(a, uint32(at)+132))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if ax&4 == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+856))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+136))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn4095(m, ay, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
e:
	h = l0 + 16
	goto f
a:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn11869(m, 0, 8914978, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+856))
	L = *(*int32)(unsafe.Add(a, uint32(K)+140))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, i, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	j = P
	goto k
l:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if W&1 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+856))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+856))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+72))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn4094(m, af, ak, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, t, b, u, v, w, l, x, y, z, f, h, A, B, C, D int32
	var E, F, G, n, H, I, J, K, o, c, L, N, O, p, q, P int32
	var Q, R, S, i, T, U, g, V, W, e, X, Y, d, Z, r, s int32
	var aa, ab, j int32
	k = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if v == 8 {
		goto e
	}
	l = k
f:
	x = Fn9561(m, u, l, 8556645, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	h = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if h == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(D) <= 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = Fn9488(m, 2, o, 24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 39
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o<<1 + 2
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	q = c + 17
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = *(*int32)(unsafe.Add(a, uint32(p)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	i = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, q, P, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 39
	*(*uint16)(unsafe.Add(a, uint32(i+q))) = uint16(U)
	g = i + 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 1 {
		goto c
	}
	e = Fn9490(m, c, 1, g, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y & -513
	j = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
b:
	m.G0 = b + 80
	return
e:
	l = l0 + 16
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
c:
	d = Fn9485(m, g&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = i + 3
	if r != 0 {
		goto j
	}
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		j = d
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab - 1
	j = d
	goto d
j:
	s = 16
	base.MemoryCopy(m, d+s, c+s, r)
	goto k
}
func Fn4007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, c, h, d, f, i, s, j, t, u, v, e, g int32
	var w, x, y, z, A, B, C, D, k, E, F, G, H, I, J, l int32
	var n, o, K, L, N, O, P, Q, R, S, T, U, V int32
	_ = R
	p = m.G0
	b = p - 160
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	c = b + 128
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = c | h
	d = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+68))) = d | h
	f = 8
	*(*int32)(unsafe.Add(a, uint32(b+72))) = c | f
	*(*int32)(unsafe.Add(a, uint32(b+76))) = d | f
	i = 12
	*(*int32)(unsafe.Add(a, uint32(b+80))) = c | i
	*(*int32)(unsafe.Add(a, uint32(b+84))) = d | i
	*(*int32)(unsafe.Add(a, uint32(b+88))) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b+92))) = b + 112
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if r == f {
		goto c
	}
	j = 0
d:
	t = Fn9561(m, q, j, 9287334, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	g = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if g == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	if k != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
c:
	j = l0 + 16
	goto d
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11869(m, 0, 8914978, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto l
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I != 0 {
		goto p
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	n = l
q:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	P = *(*int32)(unsafe.Add(a, uint32(o)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+184))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, o, K, L, N, O, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	n = J
	goto q
}
func Fn4644(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9524(m, u, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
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
	d = Fn27955(m, c)
	a = m.M
	e = Fn9485(m, d&-8+24)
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
	Fn27978(m, c)
	a = m.M
	return
n:
	an = Fn27131(m, r, I, J)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = an
	goto d
o:
	K = 0
	Fn11869(m, K, 8479551, K)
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
	ak = Fn27129(m, r, I, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = ak
	goto d
f:
	G = *(*int32)(unsafe.Add(a, _consts[62]))
	H = 0
	Fn8924(m, H, 8192, 8910371, H)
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
	b = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn9525(m, 3, 1, aa+16, 0, g)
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
	t = Fn9542(m, k, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t != 0 {
		F = t
		goto f
	}
	Fn9525(m, 9, 1, 0, 4, k)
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
	B = Fn9542(m, p, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if B != 0 {
		C = B
		goto g
	}
	Fn9525(m, 9, 2, 0, 4, p)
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
	Y = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn9525(m, 9, 1, 0, 18, g)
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
	Fn11869(m, E, 8915501, E)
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
	Fn8924(m, L, 2, 8816323, L)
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
func Fn4654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, s, Q, e, R, f, c, S, T, g, U, t, V, k, l, u int32
	var v, w, h, x, i, y, W, n, X, Y, Z, o, aa, ab, z, ac int32
	var ad, A, ae, b, B, af, p, ag, ah, j, ai, aj, C, ak, D, E int32
	var al, am, F, an, G, ao, ap, aq, ar, as, H, at, au, av, q, aw int32
	var I, ax, d, J, K, L, N, ay, az, aA, O, aB, r int32
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 2 {
		goto k
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 8 {
		goto l
	}
	n = c
m:
	if n == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, Y+16, 0, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
k:
	s = 2
	Fn9524(m, s, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return
	}
a:
	return
b:
	o = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 6 {
		goto o
	}
	z = Fn9542(m, o, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z != 0 {
		A = z
		goto f
	}
	Fn9525(m, 9, 2, 0, 4, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
l:
	if c == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if g == c {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if U&1 != 0 {
		goto p
	}
	w = g
q:
	h = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(h == c)
	if h == c {
		i = x
		goto c
	}
	if h != 0 {
		w = h
		goto q
	}
	i = x
c:
	y = i
r:
	if y != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[63]))
	n = W
	goto m
p:
	t = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if t == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = V
	l = t - 1
t:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = base.B2i32(u == c)
	if u == c {
		i = v
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto t
	}
	i = v
	goto c
s:
	y = 0
	goto r
n:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
f:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, uint32(ae-16)))
	if b == 0 {
		goto u
	}
	p = 0
	if b == p {
		j = p
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ag == 1 {
		j = p
		goto g
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	j = ah
g:
	if j != 0 {
		goto h
	}
	ai = Fn27124(m, b, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		goto h
	}
	C = 0
	Fn8924(m, C, 8, 8853183, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
o:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	A = ab
	goto f
u:
	B = 0
	Fn11869(m, B, 8915501, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
h:
	D = A + 16
	E = Fn27096(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E != 0 {
		goto v
	}
w:
	G = Fn27083(m, b, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if j != 0 {
		goto x
	}
	if G != 0 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if ar&2 == 0 {
		goto i
	}
	if b == 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+256))
	H = as
z:
	if H == 0 {
		goto i
	}
	Fn27062(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
i:
	au = Fn27083(m, b, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
v:
	Fn27076(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = 0
	Fn8924(m, F, 8, 9105924, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
e:
	switch r + 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
x:
	if G == 0 {
		goto C
	}
	ap = Fn27126(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
d:
	q = Fn27126(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	switch q + 1 {
	case 0:
		goto D
	case 1:
		goto j
	default:
	}
	I = 10000
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	J = 1000000
	K = base.I32_div_u_s(I, J)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(K)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = (I - K*J) * 1000
	L = Fn27707(m, d)
	a = m.M
	if L != 0 {
		goto E
	}
F:
	m.G0 = d + 16
	goto d
y:
	H = 1
	goto z
j:
	az = Fn27124(m, b, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		r = q
		goto e
	}
	O = 0
	Fn8924(m, O, 8, 8853225, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = q
	goto e
D:
	N = 0
	Fn8924(m, N, 8, 8609577, N)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto j
E:
	*(*int32)(unsafe.Add(a, _consts[1])) = L
	goto F
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn4660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, v, H, f, I, g, c, J, K, h, L, w, N, n, o int32
	var x, y, z, i, A, j, B, O, p, P, Q, R, q, S, T, U int32
	var V, C, W, X, e, D, Y, Z, aa, ab, ac, d, ad, ae, af, ag int32
	var ah, ai, aj, ak, r, E, k, al, am, an, s, ao, ap, aq, ar, as int32
	var at, au, av, t, F, l, aw, ax, ay, u, az, aA, aB int32
	var aC, aD float64
	_ = ab
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto j
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto k
	}
	p = c
l:
	if p == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, Q+16, 0, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
j:
	Fn9524(m, 1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return
c:
	if v == 1 {
		goto d
	}
	q = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto n
	}
	U = Fn9548(m, q, b+12, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	C = 0
	Fn9525(m, 9, 2, C, C, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	if c == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if h == c {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto o
	}
	z = h
p:
	i = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(i == c)
	if i == c {
		j = A
		goto e
	}
	if i != 0 {
		z = i
		goto p
	}
	j = A
e:
	B = j
q:
	if B != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[63]))
	p = O
	goto l
o:
	w = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if w == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+288))
	n = N
	o = w - 1
s:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = base.B2i32(x == c)
	if x == c {
		j = y
		goto e
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto s
	}
	j = y
	goto e
r:
	B = 0
	goto q
m:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
d:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	e = *(*int32)(unsafe.Add(a, uint32(X-16)))
	if e == 0 {
		goto t
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Z&3 == 0 {
		goto u
	}
	ab = Fn27094(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = Fn27106(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	ae = Fn11253(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ag&2 == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9584(m, l1, 0, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9580(m, l1, 1, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = 0
	if e == r {
		s = r
		goto g
	}
	E = e + 580
w:
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	if k == 0 {
		s = r
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = Fn27948(m, al, 8668354)
	a = m.M
	if am != 0 {
		E = k
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	s = an
g:
	aC = Fn11780(m, s, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F64_ge(aC, float64(9)) == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn9584(m, l1, 2, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ar&1 == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9577(m, l1, 8848424, 7, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9572(m, l1, 8890049, 3, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = 0
	if e == t {
		u = t
		goto i
	}
	F = e + 580
x:
	l = *(*int32)(unsafe.Add(a, uint32(F)))
	if l == 0 {
		u = t
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ax = Fn27948(m, aw, 8668354)
	a = m.M
	if ax != 0 {
		F = l
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = ay
i:
	aD = Fn11780(m, u, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if base.F64_ge(aD, float64(9)) == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn9577(m, l1, 8936796, 7, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	Fn27978(m, d)
	a = m.M
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	goto d
t:
	D = 0
	Fn11869(m, D, 8915501, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
u:
	Fn9533(m, 2, 9089417, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, V, b, s, W, t, X, u, v, w, k, Y, x, y, Z, aa int32
	var z, A, B, C, ab, ac, c, D, ad, d, ae, e, af, ag, ah, ai int32
	var l, E, F, G, H, I, J, K, g, n, f, h, o, L, p, N int32
	var aj, ak, al, am, an, ao, O, P int32
	var q, Q, R, i, j, S, T, ap, U int64
	r = 0
	V = m.G0
	b = V - 32
	m.G0 = b
	s = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != s {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u-12)))
	w = *(*int32)(unsafe.Add(a, uint32(u-16)))
	k = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 4 {
		goto g
	}
	y = 1
	Z = Fn9548(m, k, b+28, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	z = y
	A = k
	B = 9
i:
	C = 0
	Fn9525(m, B, z, C, C, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	D = 0
	if c <= D {
		goto j
	}
	d = Fn9485(m, c&2147483640+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if 8 <= uint32(c) {
		goto k
	}
	G = D
	Q = 0
	H = r
l:
	I = G
	R = Q
	J = H
	K = 1
m:
	g = I
	n = K
	i = R
	f = J
d:
	if n == 0 {
		goto n
	}
	if uint32(g) < uint32(c) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d)+16)) = uint8(ao)
	goto b
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = ac
	goto c
f:
	t = 1
	Fn9524(m, t, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		z = 0
		A = r
		B = s
		goto i
	}
a:
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	c = x
	goto c
j:
	Fn9533(m, 1, 9211844, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	e = 0
p:
	af = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[af].(func(*base.Module, int32, int32))(m, b+8, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[65]))
	if ah != 0 {
		goto q
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 8 {
		goto r
	}
	E = 16
	*(*int64)(unsafe.Add(a, uint32(e+d+E))) = q
	F = e + 8
	if uint32(e+E) <= uint32(c) {
		e = F
		goto p
	}
	G = F
	Q = q
	H = l
	goto l
q:
	Fn9438(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
r:
	I = e
	R = q
	J = l
	K = 0
	goto m
e:
	g = O
	n = 1
	i = U
	f = P
	goto d
n:
	if f == 0 {
		O = g
		U = i
		P = f
		goto e
	}
	h = g
	j = i
	o = f
s:
	*(*uint8)(unsafe.Add(a, uint32(d+16+h))) = uint8(j)
	L = h + 1
	if uint32(c) <= uint32(L) {
		T = j
		N = o
		goto t
	}
	S = int64(uint64(j) >> 8)
	p = o - 1
	if p != 0 {
		h = L
		j = S
		o = p
		goto s
	}
	T = S
	N = p
t:
	O = h + 1
	U = T
	P = N
	goto e
u:
	n = 0
	i = ap
	f = al
	goto d
o:
	aj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[aj].(func(*base.Module, int32, int32))(m, b+8, v)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	am = *(*int32)(unsafe.Add(a, _consts[65]))
	if am == 0 {
		goto u
	}
	Fn9438(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, Q, b, o, w, R, p, S, T, x, y, U, z, q, A, B int32
	var C, V, D, e, E, W, X, g, Y, r, F, G, H, Z, s, t int32
	var f, d, u, v, aa, ab, ac, ad, ae, af, I, ag, ah, h, J, ai int32
	var aj, K, L, ak, al, i, N, am, an, O, ao, ap, j, k, l, n int32
	var aq, P int32
	c = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto h
	}
	p = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto i
	}
	x = 1
	y = Fn9542(m, p, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if y != 0 {
		z = y
		goto c
	}
	j = p
	k = 4
	l = 9
	n = x
b:
	Fn9525(m, l, n, 0, k, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	P = -1
j:
	m.G0 = b + 16
	return P
h:
	w = 1
	Fn9524(m, w, 3)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		j = c
		k = c
		l = w
		n = c
		goto b
	}
a:
	return 0
c:
	q = 1
	if o == q {
		goto k
	}
	A = l0 - -64
	B = 9
	C = 6
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V != 7 {
		goto l
	}
	D = 3
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if o != D {
		goto m
	}
	E = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W != 7 {
		j = E
		k = C
		l = B
		n = D
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	g = X
n:
	if e != 0 {
		goto o
	}
	r = 2
p:
	F = 0
	G = base.B2i32(e == F)
	if g == F {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	s = r
	t = G
	f = g
	d = e
	u = 0
	v = Z
d:
	aa = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b, s+v, l2, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn5479(m, b, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if t != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn5476(m, b, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if I == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = ah
	J = I
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if ai != 0 {
		goto t
	}
u:
	K = J - 1
	if K != 0 {
		h = h + (ag<<1&8 ^ 24)
		J = K
		goto s
	}
e:
	if u != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if L == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i = al
	N = L
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if am != 0 {
		goto w
	}
g:
	O = N - 1
	if O != 0 {
		i = i + (ak<<1&8 ^ 24)
		N = O
		goto v
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	P = 0
	goto j
i:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	z = T
	goto c
k:
	s = 2
	t = 1
	f = c
	d = c
	u = q
	v = 0
	goto d
l:
	j = A
	k = C
	l = B
	n = 2
	goto b
m:
	g = 0
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = Y + 2
	goto p
q:
	H = 0
	s = r
	t = G
	f = H
	d = e
	u = q
	v = H
	goto d
r:
	Fn5476(m, b, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
t:
	Fn5482(m, b, h, l1, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto u
w:
	Fn5478(m, b, i, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, L, b, u, j, N, g, O, P, v, w, Q, k, R, l, n int32
	var o, p, S, q, x, e, y, T, U, z, A, V, W, r, B, X int32
	var C, D, h, c, E, Y, Z, aa, i, F, G, H, ab, ac, I, ad int32
	var ae, af, J, ag, ah, s, t, ai, K, aj, ak, f int32
	d = 0
	L = m.G0
	b = L - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	u = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j) <= uint32(u) {
		goto g
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto h
	}
	v = 1
	w = Fn9542(m, g, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 0 {
		k = w
		goto d
	}
	l = g
	n = 9
	o = 4
	p = v
e:
	Fn9525(m, n, p, 0, o, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = b + 16
	return f
i:
	q = l0 - -64
	x = 1
	e = j - x
	if e == x {
		goto j
	}
	if e&1 != 0 {
		f = -1
		goto b
	}
	Fn5440(m, b, e|1, 9027525, 4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn5481(m, b, k, l1, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e <= 0 {
		goto c
	}
	s = 0
	t = q
k:
	Fn5478(m, b, t, (0-s&1)&l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = s + 1
	if e != K {
		s = K
		t = t + 16
		goto k
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
	f = 0
	goto b
g:
	Fn9524(m, 2, -1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		l = d
		n = u
		o = d
		p = d
		goto e
	}
a:
	return 0
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if R&8 == 0 {
		goto i
	}
	l = g
	n = 10
	o = d
	p = j
	goto e
h:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	k = P
	goto d
j:
	y = -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T != 7 {
		f = y
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if z == 0 {
		f = y
		goto b
	}
	A = 1
	Fn5440(m, b, z<<(uint(A)%32)|A, 9027525, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn5481(m, b, k, l1, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if B == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+16))
	C = 0
	D = C
	h = C
	c = X
	E = B
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if Y&4 != 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = Z
	F = h
	G = aa
	H = c + 24
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch ab {
	case 0:
		goto o
	default:
		I = c
	case 10:
		goto p
	}
q:
	if i == 0 {
		goto r
	}
	Fn5479(m, b, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	Fn5478(m, b, I, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
o:
	J = E - 1
	if J != 0 {
		D = i
		h = F
		c = H
		E = J
		goto l
	}
	goto c
m:
	i = D
	F = h + 1
	G = h
	H = c + 16
	goto n
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ac + 8
	goto q
r:
	Fn5476(m, b, G)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5983(m *base.Module, l0 float64, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn9462(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	Fn11252(m, b, o, p, p)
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
	Fn11312(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9482(m, b)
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
	k = 8905878
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
e:
	l = 0
c:
	m.G0 = f + 16
	return l
n:
	Fn11865(m, 1, 8740024, 0)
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
	k = 8437595
	goto d
g:
	if l4 == 0 {
		goto e
	}
	k = 8437611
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
	R = Fn27955(m, g)
	a = m.M
	S = Fn27943(m, g, 58, R+1)
	a = m.M
	if S == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn11298(m, b, g, U)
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
	Fn8924(m, w, 2, 8413696, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	Fn8924(m, 0, 2, 8758269, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	A = Fn9493(m, z, 4)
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
func Fn6208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, af, z, h, A, i, B, ag, ah, C, ai, aj, D, ak, E, F int32
	var al, am, j, G, c, an, H, ao, q, r, I, J, K, k, L, l int32
	var N, d, ap, aq, O, ar, P, as, at, e, b, Q, R, f, S, au int32
	var T, U, av, aw, s, t, ax, V, u, W, n, o, ay, X, az, aA int32
	var Y, v, Z, w, p, aB, g, aC, aD, aE, aF, aa, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, x, aQ, ab, ac, ad, ae, aR int32
	_, _, _, _ = av, aE, aH, aL
	y = 0
	af = m.G0
	z = 16
	h = af - z
	m.G0 = h
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A-z)))
	if i == y {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aj != 2 {
		goto m
	}
	F = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al != 8 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(am)+16))
	G = A - 12
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == c {
		goto g
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if an&1 != 0 {
		goto o
	}
	K = j
p:
	k = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(k == c)
	if k == c {
		l = L
		goto c
	}
	if k != 0 {
		K = k
		goto p
	}
	l = L
c:
	N = l
q:
	if N != 0 {
		goto g
	}
	d = Fn10019(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	Fn11863(m, 8192, 8910472, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto d
	}
	if O&128 != 0 {
		goto r
	}
	Fn9438(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	at = *(*int32)(unsafe.Add(a, _consts[65]))
	if at != 0 {
		goto b
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	b = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = l0 - -64
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if R != S {
		goto s
	}
	if e == 0 {
		goto e
	}
	g = e
h:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aC&16 != 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aa == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aG != 0 {
		goto u
	}
e:
	aH = 25636348
	aI = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = R
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b, Q, i+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = aI
b:
	m.G0 = h + 16
	return
l:
	B = *(*int32)(unsafe.Add(a, _consts[65]))
	if B != 0 {
		goto v
	}
w:
	C = 0
	Fn11869(m, C, 8491073, C)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
v:
	ag = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ah = *(*int32)(unsafe.Add(a, _consts[67]))
	if ag == ah {
		goto b
	}
	goto w
a:
	return
i:
	Fn9525(m, ab, ac, 0, ad, ae)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
m:
	D = 2
	Fn9524(m, D, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = 0
	ab = 1
	ac = E
	ad = E
	ae = y
	goto i
n:
	ab = 9
	ac = 1
	ad = 18
	ae = F
	goto i
o:
	H = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if H == 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+288))
	q = ao
	r = H - 1
y:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = base.B2i32(I == c)
	if I == c {
		l = J
		goto c
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto y
	}
	l = J
	goto c
x:
	N = 0
	goto q
r:
	Fn27978(m, d)
	a = m.M
	goto d
u:
	aN = Fn11570(m, g, 1, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	x = 0
	Fn10032(m, aN, f, aP, x, 1, Q, x, x)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
s:
	if e != 0 {
		goto z
	}
A:
	T = S + 88
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U == 0 {
		goto B
	}
	s = U
C:
	t = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(t+(ax|s)<<2)))
	if V == -1 {
		goto D
	}
	u = V + t
	W = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if W == b {
		w = u
		goto j
	}
	n = u
	o = W
E:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ay != s {
		goto f
	}
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X != az {
		goto f
	}
	aA = Fn27942(m, o+16, b+16, X)
	a = m.M
	if aA == 0 {
		w = n
		goto j
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Y == -1 {
		goto F
	}
	v = Y + t
	Z = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Z != b {
		n = v
		o = Z
		goto E
	}
	w = v
j:
	p = w
k:
	if p == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	g = aB
	goto h
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if au&4 != 0 {
		g = e
		goto h
	}
	goto A
B:
	av = Fn11765(m, b)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = aw
	goto C
D:
	p = 0
	goto k
F:
	p = 0
	goto k
t:
	aD = *(*int32)(unsafe.Add(a, _consts[67]))
	aE = Fn9980(m, aD, 8549352, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6386(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, b, K, g, c, L, s, f, e, t, d, N, u, l, h, i int32
	var v, j, n, w, x, O, y, P, z, o, A, B, C, D, p, E int32
	var Q, F, R, q, r, G, S, T, H, U, V, W, X, Y, I, Z int32
	var k int32
	J = m.G0
	b = J - 4256
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	g = 3
f:
	c = Fn6305(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, b+16, int32(0), int32(144))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(f) <= uint32(e) {
		k = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(d+(f+e<<1)-4086) < 4294963199 {
		k = c
		goto b
	}
	if d != 0 {
		goto h
	}
i:
	N = 47
	*(*uint8)(unsafe.Add(a, uint32(b+160+d))) = uint8(N)
	u = d + 1
	l = c + 16
	if e <= 0 {
		q = u
		r = d
		goto c
	}
	if e == 1 {
		goto j
	}
	h = l
	i = d
	v = e & 2147483646
k:
	j = b + 160 + i
	n = 2
	w = 47
	*(*uint8)(unsafe.Add(a, uint32(j+n))) = uint8(w)
	x = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(j+x))) = uint8(O)
	y = 4
	*(*uint8)(unsafe.Add(a, uint32(j+y))) = uint8(w)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+x))))
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(P)
	z = h + n
	o = i + y
	A = v - n
	if A != 0 {
		h = z
		i = o
		v = A
		goto k
	}
	B = i + 5
	if e&1 == 0 {
		q = B
		r = o
		goto c
	}
	C = z
	D = B
	p = o
l:
	E = b + 160
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(E+D))) = uint8(Q)
	F = p + 2
	R = 47
	*(*uint8)(unsafe.Add(a, uint32(F+E))) = uint8(R)
	q = p + 3
	r = F
c:
	G = b + 160 + q
	S = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(G))) = T
	H = b + r + 166
	if f != 0 {
		goto m
	}
n:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(H+f))) = uint8(U)
	V = Fn12064(m, b+160, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		k = c
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	I = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	if 0 < g {
		goto e
	}
o:
	k = 0
b:
	m.G0 = b + 4256
	return k
e:
	g = g - 1
	goto f
a:
	return 0
g:
	if g <= 0 {
		goto o
	}
	goto e
h:
	base.MemoryCopy(m, b+160, t+16, d)
	goto i
j:
	C = l
	D = u
	p = d
	goto l
m:
	base.MemoryCopy(m, H, l, f)
	goto n
}
func Fn6636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = Fn11639(m, af)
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
	Fn10087(m, c)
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
	Fn11643(m, b)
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
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn11644(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	k = F
	goto g
u:
	Fn11644(m, b)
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
func Fn6638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, P, Q, p, R, d, w, x, S, y, T, U, V, W, z int32
	var f, A, X, Y, q, r, Z, B, s, C, i, j, aa, D, ab, ac int32
	var E, t, F, u, g, ad, h, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, e, ao, k, ap, aq, G, ar, l, H, as, at, au, I, av, J int32
	var aw, K, L, n, ax, ay, N, v, o, az, aA, aB, aC, aD, aE, aF int32
	var c int32
	_ = X
	O = m.G0
	b = O - 112
	m.G0 = b
	P = Fn6635(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = 25636024
	if l2 == 0 {
		c = p
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if R == 0 {
		c = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(P)))
	if d == 0 {
		c = p
		goto b
	}
	w = 1
	x = l3 - w
	if uint32(w) < uint32(x) {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if S == 0 {
		goto h
	}
	y = 0
	Fn11869(m, y, 8904310, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 25636040
b:
	m.G0 = b + 112
	return c
a:
	return 0
h:
	U = Fn6636(m, b+100, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if f != 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if as&4 != 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+(aw|l)<<2)))
	if K == -1 {
		v = H
		goto d
	}
	L = K
s:
	n = L + J
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ax != l {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ay != 0 {
		goto i
	}
	o = n
j:
	if o != 0 {
		c = o
		goto b
	}
	switch l3 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	case 3, 5:
		goto e
	default:
		c = 0
		goto b
	}
p:
	Fn11870(m, l1, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if uint32(x) < 2 {
		goto v
	}
	z = 25636024
w:
	c = z
	goto b
v:
	z = 25636040
	goto w
q:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A == 0 {
		goto x
	}
	q = A
y:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(r+(Z|q)<<2)))
	if B == -1 {
		goto z
	}
	s = B + r
	C = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if C == f {
		u = s
		goto l
	}
	i = s
	j = C
A:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aa != q {
		goto f
	}
	if j == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != ab {
		goto f
	}
	ac = Fn27942(m, j+16, f+16, D)
	a = m.M
	if ac == 0 {
		u = i
		goto l
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if E == -1 {
		goto B
	}
	t = E + r
	F = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if F != f {
		i = t
		j = F
		goto A
	}
	u = t
l:
	g = u
m:
	if g != 0 {
		goto C
	}
	switch l3 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto D
	case 3, 5:
		goto g
	default:
		e = 0
	}
c:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if ao != 1 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ap&64 != 0 {
		c = e
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	G = aq - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		c = e
		goto b
	}
	Fn9438(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = e
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	am = Fn11285(m, d, al, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	goto c
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn11863(m, 2, 9282927, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto o
g:
	e = 25636024
	goto c
n:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn11863(m, 2, 9282927, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
x:
	X = Fn11765(m, f)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = Y
	goto y
z:
	g = 0
	goto m
B:
	g = 0
	goto m
C:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ad != 12 {
		e = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ae != 0 {
		e = h
		goto c
	}
	switch l3 {
	case 0:
		goto n
	case 1:
	case 2:
		goto E
	case 3, 5:
		goto g
	default:
		e = h
		goto c
	}
F:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	e = h
	goto c
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	Fn11863(m, 2, 9282927, b - -64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto F
d:
	o = v
	goto j
r:
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l) < uint32(at) {
		goto G
	}
H:
	o = 0
	goto j
G:
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = au + l<<4
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if av != 0 {
		v = I
		goto d
	}
	goto H
I:
	v = H
	goto d
i:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if N != -1 {
		L = N
		goto s
	}
	goto I
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aE = Fn11302(m, d, aD, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = aE
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	Fn11863(m, 2, 8953157, b+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto k
e:
	c = 25636024
	goto b
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	Fn11863(m, 2, 8953157, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6828(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9560(m, y, 8389962, b)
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
	H = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9536(m, H, 1, 8844894, 0)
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
	c = Fn9459(m)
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
	Fn11796(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn9536(m, R, 1, 8480633, 0)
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
	Fn11796(m, b+16)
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
func Fn7093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, c, ag, aR, t, aS, u, e, aT, C, v, aU, ah, aV, D, E int32
	var ai, aj, ak, w, al, x, am, aW, y, aX, F, aY, aZ, a0, G, an int32
	var ao, a1, a2, a3, a4, z, H, ap, a5, aq, a6, ar, as, at, a7, b int32
	var au, av, aw, g, o, a8, a9, I, J, ba, ax, bb, K, L, bc, ay int32
	var N, p, q, h, bd, az, be, O, P, bf, aA, bg, Q, R, bh, aB int32
	var A, aC, i, S, aD, aE, aF, bi, bj, bk, bl, bm, bn, d, j, bo int32
	var aG, bp, T, U, bq, aH, br, V, W, bs, aI, f, aJ, bt, bu, X int32
	var Y, bv, aK, Z, aa, bw, aL, k, r, s, l, bx, aM, by, ab, ac int32
	var bz, aN, bA, ad, ae, bB, aO, B, aP, n, af, bC, bD, bE, bF, bG int32
	_, _, _ = bm, bC, bF
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ag-3) <= 4294967293 {
		goto r
	}
	u = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 8 {
		goto s
	}
	F = e
t:
	if F == 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn9525(m, 3, 1, aZ+16, 0, u)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
r:
	Fn9524(m, 1, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	t = 0
	Fn9525(m, 1, t, t, t, t)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		goto b
	}
a:
	return
i:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bF = Fn7064(m, bE+-64, y, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
v:
	G = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an != 6 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	z = ao
x:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = H + -64
	if z == 0 {
		as = H
		at = ap
		goto j
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a5&64 != 0 {
		goto y
	}
	aq = 262
z:
	b = ap
	au = z
	av = H
	aw = aq
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	g = av - 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a8&4 != 0 {
		goto B
	}
	if o != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
k:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = bd & 4
	if az != 0 {
		goto D
	}
	if uint32(q) <= uint32(h) {
		i = p
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = h
	R = bg + h*24 + 8
E:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bh != 0 {
		A = Q
		goto l
	}
	aB = Q + 1
	if q != aB {
		Q = aB
		R = R + 24
		goto E
	}
	i = p
c:
	S = i
F:
	if S != 0 {
		goto G
	}
H:
	bC = Fn7064(m, b, y, c+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
s:
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == 0 {
		y = C
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if v == e {
		y = C
		goto m
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aU&1 != 0 {
		goto I
	}
	ak = v
J:
	w = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(w == e)
	if w == e {
		x = al
		goto g
	}
	if w != 0 {
		ak = w
		goto J
	}
	x = al
g:
	am = x
K:
	if am == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	y = aW
m:
	if ag != 1 {
		goto v
	}
	goto i
L:
	aX = *(*int32)(unsafe.Add(a, _consts[71]))
	F = aX
	goto t
I:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if ah == 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)+288))
	D = aV
	E = ah - 1
N:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = base.B2i32(ai == e)
	if ai == e {
		x = aj
		goto g
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto N
	}
	x = aj
	goto g
M:
	am = 0
	goto K
u:
	Fn9525(m, 9, 1, 0, 18, u)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = at
	au = a7
	av = as
	aw = 4
	goto A
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = ar
	at = ar + -64
	goto j
P:
	a1 = Fn9555(m, G, c+12, c+8, 2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = a4
	goto x
w:
	switch an - 1 {
	case 0:
		goto i
	default:
		goto P
	case 3:
		goto O
	}
Q:
	Fn9525(m, 9, 2, 0, 29, G)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
y:
	aq = 6
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	goto k
n:
	N = o
	goto h
C:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = 0
	L = bb + 8
R:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bc != 0 {
		N = K
		goto h
	}
	ay = K + 1
	if o != ay {
		K = ay
		L = L + 24
		goto R
	}
	goto n
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = 0
	J = a9 + 8
T:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ba != 0 {
		N = I
		goto h
	}
	ax = I + 1
	if o != ax {
		I = ax
		J = J + 16
		goto T
	}
	goto n
B:
	if o != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto k
l:
	if uint32(q) <= uint32(A) {
		i = p
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if az != 0 {
		goto U
	}
	i = aC + A*24
	goto c
D:
	if uint32(q) <= uint32(h) {
		i = p
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = h
	P = be + h<<4 + 8
V:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bf != 0 {
		A = O
		goto l
	}
	aA = O + 1
	if q != aA {
		O = aA
		P = P + 16
		goto V
	}
	i = p
	goto c
U:
	S = aC + A<<4
	goto F
G:
	aD = S
W:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if aE != bi {
		goto o
	}
	if 4 <= uint32(aE) {
		goto X
	}
Y:
	bl = *(*int32)(unsafe.Add(a, _consts[72]))
	bm = Fn9980(m, bl, 8589982, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = bo & 4
	if aG != 0 {
		goto Z
	}
	if uint32(d) <= uint32(j) {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = j
	W = br + j*24 + 8
aa:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bs != 0 {
		f = V
		goto p
	}
	aI = V + 1
	if d != aI {
		V = aI
		W = W + 24
		goto aa
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = bx & 4
	if aM != 0 {
		goto ab
	}
	if uint32(s) <= uint32(l) {
		n = r
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = l
	ae = bA + l*24 + 8
ac:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bB != 0 {
		B = ad
		goto q
	}
	aO = ad + 1
	if s != aO {
		ad = aO
		ae = ae + 24
		goto ac
	}
	n = r
e:
	af = n
ad:
	if af != 0 {
		aD = af
		goto W
	}
	goto H
X:
	bj = Fn11682(m, c+16, aF+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto o
	}
	goto Y
p:
	if uint32(d) <= uint32(f) {
		goto d
	}
	aJ = d - 1
	if aG != 0 {
		goto ae
	}
	if f == aJ {
		k = d
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = bu + f*24 + 32
	aa = f + 1
af:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bw == 0 {
		goto ag
	}
	k = aa
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	goto d
Z:
	if uint32(d) <= uint32(j) {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = j
	U = bp + j<<4 + 8
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bq != 0 {
		f = T
		goto p
	}
	aH = T + 1
	if d != aH {
		T = aH
		U = U + 16
		goto ah
	}
	goto d
ai:
	X = bt + f<<4 + 24
	Y = f + 1
aj:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bv == 0 {
		goto ak
	}
	k = Y
	goto f
ae:
	if f == aJ {
		k = d
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto ai
ak:
	aK = Y + 1
	if aK != d {
		X = X + 16
		Y = aK
		goto aj
	}
	k = d
	goto f
ag:
	aL = aa + 1
	if aL != d {
		Z = Z + 24
		aa = aL
		goto af
	}
	k = d
	goto f
q:
	if uint32(s) <= uint32(B) {
		n = r
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM != 0 {
		goto al
	}
	n = aP + B*24
	goto e
ab:
	if uint32(s) <= uint32(l) {
		n = r
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = l
	ac = by + l<<4 + 8
am:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bz != 0 {
		B = ab
		goto q
	}
	aN = ab + 1
	if s != aN {
		ab = aN
		ac = ac + 16
		goto am
	}
	n = r
	goto e
al:
	af = aP + B<<4
	goto ad
}
func Fn7348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	ax = Fn11629(m, h+16, S, i, i, i, i, i)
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
	j = Fn27939(m, U+16, V, V)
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
	aH = Fn11253(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	aK = Fn11299(m, aJ, j, b)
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
	bb = Fn11300(m, ba, l1)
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
	at = Fn11302(m, H, as, l1)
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
	av = Fn11285(m, H, g, l1)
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
	aR = Fn27942(m, r+16, d+16, ag)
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
	aS = Fn11253(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = Fn11284(m, aU, aV, b)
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
	aM = Fn11765(m, d)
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
	Fn11795(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
m:
	a3 = Fn11253(m)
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
	be = Fn9594(m, bd, l2, l1)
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
func Fn7367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, o, p, G, e, H, q, r, I, s, J, f, t, u, K, c int32
	var v, w, x, y, g, h, i, j, L, N, O, P, z, A, Q, n int32
	var B, b, R, S, k, C, T, U, V, W, X, D, d, Y, E, Z int32
	var aa, F, ab, ac, ad, ae, af int32
	_ = W
	l = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		f = s
		goto d
	}
	J = *(*int32)(unsafe.Add(a, 12))
	c = J
	v = 0
h:
	if o == 1 {
		goto e
	}
	w = l0 - -64
	x = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == x {
		goto i
	}
	if y == 1 {
		goto e
	}
	g = w
	h = x
	i = 2
	j = 15
b:
	Fn9525(m, h, i, 0, j, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
c:
	B = v + 16
	b = Fn9262(m, B, 8, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S | 128
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C = *(*int32)(unsafe.Add(a, _consts[73]))
	if C != 0 {
		goto k
	}
l:
	if k != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[73])) = k
	if l2 != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	af = ae | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(af)
	return
e:
	z = *(*int32)(unsafe.Add(a, _consts[33]))
	if z != 0 {
		n = z
		goto c
	}
	A = Fn9266(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = A
	n = A
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[74]))
	O = Fn11503(m, w, 8435288, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = O
	goto c
f:
	p = 1
	Fn9524(m, p, 2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		g = l
		h = p
		i = l
		j = l
		goto b
	}
a:
	return
d:
	t = 16
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = Fn27955(m, f+t)
	a = m.M
	if u == K {
		c = u
		v = f
		goto h
	}
	g = e
	h = 9
	i = 1
	j = t
	goto b
g:
	q = 1
	r = Fn9542(m, e, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto d
	}
	g = e
	h = 9
	i = q
	j = 16
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
k:
	Fn11497(m, C)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto l
m:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	goto n
o:
	V = *(*int32)(unsafe.Add(a, _consts[75]))
	W = Fn9569(m, l1, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn9485(m, c&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	E = d + 16
	if c != 0 {
		goto p
	}
q:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(E+c))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = 265
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = aa
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	ac = ab | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(ac)
	return
p:
	base.MemoryCopy(m, E, B, c)
	goto q
}
func Fn7880(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	r = Fn9554(m, q, 1)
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
	Fn9530(m, 1, 4, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = b + 16
j:
	Fn11796(m, x)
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
	H = Fn9549(m, l2, b+12, 2)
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
	L = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn9530(m, 2, 0, l2)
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
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[76])))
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
	g = Fn9488(m, e, 1, 24)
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
	R = *(*int32)(unsafe.Add(a, _consts[45]))
	j = R
	goto e
t:
	w = 6
	goto u
}
func Fn8033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, e, x, n, y, i, z, o, T, g, U, V, f, c, W, X int32
	var h, Y, Z, b, A, d, B, j, p, C, D, aa, q, ab, ac, k int32
	var E, r, F, G, ad, s, l, H, t, I, u, ae, v, af, ag, J int32
	var ah, w, K, L, N, ai, O, P, aj, Q, ak, al, am, R, an int32
	var ao, ap, aq int64
	_ = af
	S = m.G0
	e = S - 32
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = *(*int32)(unsafe.Add(a, _consts[77]))
	if n == y {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Y&64 != 0 {
		b = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
	b = h
b:
	A = e + 31
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d < 0 {
		goto f
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(ac)
	k = d
	E = A
g:
	r = E - 1
	F = 10
	G = base.I32_div_u_s(k, F)
	ad = k - G*F | 48
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ad)
	if 9 < uint32(k) {
		k = G
		E = r
		goto g
	}
	s = r
h:
	l = A - s
	H = d + l + 6
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto i
	}
	v = H
j:
	af = Fn11736(m, l0, v, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)+12))
	w = J
	K = v
	L = ah
k:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = K
	N = w + L
	ai = 14927
	*(*uint16)(unsafe.Add(a, uint32(N)+16)) = uint16(ai)
	O = N + 18
	if l != 0 {
		goto l
	}
m:
	P = O + l
	aj = 8762
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(aj)
	Q = P + 2
	if d != 0 {
		goto n
	}
o:
	ak = 14882
	*(*uint16)(unsafe.Add(a, uint32(Q+d))) = uint16(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	R = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
d:
	m.G0 = e + 32
	return base.B2i32(n == y)
e:
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if z == i {
		f = i
		goto a
	}
	o = Fn11250(m, z, 8828034, 27)
	a = m.M
	if o == 0 {
		f = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if T != 6 {
		f = i
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if U&64 != 0 {
		f = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
	f = g
a:
	if f != 0 {
		b = f
		goto b
	}
	c = Fn9461(m)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 94489280512
		*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(X)
		ao = *(*int64)(unsafe.Add(a, _consts[78]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = ao
		ap = *(*int64)(unsafe.Add(a, _consts[79]))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
		aq = *(*int64)(unsafe.Add(a, _consts[80]))
		*(*int64)(unsafe.Add(a, uint32(c)+30)) = aq
		b = c
		goto b
	}
c:
	return 0
f:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(B)
	j = B - d
	p = e + 30
p:
	C = 10
	D = base.I32_div_u_s(j, C)
	aa = j - D*C | 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aa)
	q = p - 1
	if 9 < uint32(j) {
		j = D
		p = q
		goto p
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ab)
	s = q
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = I + H
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(ae) {
		w = t
		K = u
		L = I
		goto k
	}
	v = u
	goto j
l:
	base.MemoryCopy(m, O, s, l)
	goto m
n:
	base.MemoryCopy(m, Q, b+16, d)
	goto o
}
func Fn8188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var g, e, h, i, j, k, l, n, c, f, a, b, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _ = i, z
	g = m.G0
	e = g - 32
	m.G0 = e
	h = *(*int32)(unsafe.Add(d, _consts[81]))
	i = Fn9569(m, e+16, h)
	d = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(d, _consts[81]))
	l = *(*int32)(unsafe.Add(d, uint32(e)+16))
	Fn9651(m, k, l, 8435126, 7, l2)
	d = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	c = 1
	switch l1 - c {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	case 27:
		goto E
	default:
		a = 8729468
		b = c
	}
a:
	*(*int32)(unsafe.Add(d, uint32(l3))) = a
	o = *(*int32)(unsafe.Add(d, _consts[82]))
	p = Fn9970(m, o, a)
	d = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(d, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(d, uint32(e))) = p
	r = *(*int32)(unsafe.Add(d, _consts[81]))
	s = *(*int32)(unsafe.Add(d, uint32(e)+16))
	t = *(*int32)(unsafe.Add(d, _consts[4]))
	u = *(*int32)(unsafe.Add(d, uint32(t)+20))
	Fn9644(m, r, s, u, e)
	d = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(d, _consts[81]))
	x = *(*int32)(unsafe.Add(d, uint32(e)+16))
	Fn9648(m, w, x, 8805118, 7, b)
	d = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = Fn11300(m, l0, e+16)
	d = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = e + 32
		return b
	}
c:
	return 0
b:
	a = f
	b = 0
	goto a
E:
	f = 8439276
	goto b
D:
	f = 8597403
	goto b
C:
	a = 8891356
	b = c
	goto a
B:
	a = 8846458
	b = c
	goto a
A:
	a = 8753426
	b = c
	goto a
z:
	f = 8533022
	goto b
y:
	f = 8498907
	goto b
x:
	a = 8703197
	b = c
	goto a
w:
	f = 8499104
	goto b
v:
	f = 8475106
	goto b
u:
	a = 8501754
	b = c
	goto a
t:
	a = 8450947
	b = c
	goto a
s:
	a = 8457822
	b = c
	goto a
r:
	a = 8552531
	b = c
	goto a
q:
	a = 8552555
	b = c
	goto a
p:
	a = 8457828
	b = c
	goto a
o:
	a = 8667552
	b = c
	goto a
n:
	a = 8552537
	b = c
	goto a
m:
	a = 8667576
	b = c
	goto a
l:
	a = 8914897
	b = c
	goto a
k:
	a = 8450972
	b = c
	goto a
j:
	f = 8450912
	goto b
i:
	a = 8450991
	b = c
	goto a
h:
	a = 8501737
	b = c
	goto a
g:
	f = 8450884
	goto b
f:
	a = 8457778
	b = c
	goto a
e:
	a = 8457799
	b = c
	goto a
d:
	f = 8864637
	goto b
}
func Fn8261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	K = Fn8263(m, l0, J, b, l3)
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
	O = Fn8265(m, l0, b, l2, l3)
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
	Fn8267(m, V, l3)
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
	x = Fn8263(m, l0, w, b, l3)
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
	i = Fn8262(m, l0, n, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		j = h
		goto c
	}
	B = Fn8263(m, l0, n, i, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto m
	}
	o = Fn8264(m, l0, i, l2, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o == 0 {
		j = h
		goto c
	}
	G = Fn8265(m, l0, o, l2, l3)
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
	k = Fn8260(m, l0, b, l2, l3)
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
	Fn8267(m, l, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, D, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
j:
	Fn8267(m, p, l3)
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
	q = *(*int32)(unsafe.Add(a, _consts[83]))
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
func Fn8314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	c = Fn9469(m)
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
	Fn10032(m, e, ac, ad, f, 5, b, f, f)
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
	Fn9438(m, ah)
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
	Fn9438(m, al)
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
	Fn9438(m, ap)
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
	Fn9438(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
g:
	G = Fn27955(m, l1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn8306(m, l1, G, H)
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
	K = Fn27955(m, l2)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn8306(m, l2, K, L)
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
	P = Fn27955(m, l3)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = Fn8306(m, l3, P, Q)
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
	T = Fn27955(m, l4)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn8306(m, l4, T, U)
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
func Fn8325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, k, b, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, h, A, B, d, C, D, e, E, f, i, F, G, j, H, I int32
	var J, K, L, N int32
	var c, O, P int64
	g = 0
	k = m.G0
	b = k - 160
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 156
	o = Fn9556(m, l, 9289635, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 76
	w = Fn9556(m, u, 9041271, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	K = Fn9560(m, I, 8389917, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto a
	}
	Fn9532(m, 2, 8709414, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	m.G0 = b + 160
	return
b:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r - 280
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = t
	O = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = P
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z - 280
	h = 0
	Fn8924(m, h, 8192, 9182507, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[65]))
	if B != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = Fn11251(m, f+44, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto a
e:
	Fn9533(m, 2, 8879028, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + j
	*(*int32)(unsafe.Add(a, uint32(b))) = G + j
	Fn9533(m, 2, 8440402, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn8392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, x, y, z, A, B, b, C, D, E, c, o, F, G, p, l int32
	var H, I, J, K, L, N, O, P, f, g, Q, q, R, j, S, T int32
	var r, n, U, s, t, V, W, X, Y, Z, aa, ab, k, d, h, e int32
	var ac, ad, u, ae, v, w, af, ag, ah, ai int32
	_ = aa
	i = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < i {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if b == 0 {
		goto f
	}
	if b == 0 {
		k = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		k = i
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E == 0 {
		k = i
		goto b
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(o)+212))
	if 1 < F {
		f = c
		goto c
	}
	if c == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if G != 0 {
		goto d
	}
	p = c
l:
	l = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if l == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if H == 0 {
		p = l
		goto l
	}
	f = c
c:
	if f != 0 {
		goto d
	}
	d = 0
e:
	if d == 0 {
		goto f
	}
	h = Fn27955(m, d)
	a = m.M
	e = Fn9499(m, h, 1, 24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if h != 0 {
		goto n
	}
o:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(h+u))) = uint8(ae)
	v = e
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	af = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[af].(func(*base.Module, int32))(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	ai = m.G0
	m.G0 = ai + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9523(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto h
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ah = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	d = 0
	goto e
b:
	d = k
	goto e
d:
	g = Fn12595(m, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	r = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if r != 0 {
		goto s
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if t != 0 {
		goto u
	}
v:
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = Fn12134(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn12596(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = Y
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = P
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(o)+56))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I < J {
		f = c
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 3 {
		f = c
		goto c
	}
	L = Fn12730(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 3 {
		goto k
	}
	goto w
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q != 0 {
		goto x
	}
	j = 0
	Fn12202(m, j, j, j, 1, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	d = 0
	goto e
x:
	Fn12324(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto y
s:
	n = r
z:
	Fn12742(m, b, g, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if s != 0 {
		n = s
		goto z
	}
	goto t
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12325(m, V, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto v
m:
	ad = *(*int32)(unsafe.Add(a, _consts[45]))
	v = ad
	w = 6
	goto p
n:
	base.MemoryCopy(m, u, d, h)
	goto o
}
func Fn8566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
		m.T0[ar].(func(*base.Module, int32, int32, int32, int32))(m, L, 2027, 9209277, 8835347)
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
			b = Fn27977(m, N)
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
				Fn7771(m, d, Q)
				a = m.M
				if uint32(p^127) < uint32(l5) {
					q = h
					for {
						Fn7771(m, d, l4+q)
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
			Fn7772(m, c+32, i)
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
				Fn7771(m, e, X)
				a = m.M
				if uint32(s^127) < uint32(r) {
					t = j
					for {
						Fn7771(m, e, D+t)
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
			Fn7772(m, c, k)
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
				Fn7771(m, f, ae)
				a = m.M
				if uint32(v^127) < uint32(u) {
					w = l
					for {
						Fn7771(m, f, l6+w)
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
				Fn7771(m, g, al)
				a = m.M
				if uint32(y^127) < uint32(x) {
					z = n
					for {
						Fn7771(m, g, c+z)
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
			Fn7772(m, b, c+52)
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
func Fn8764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, f, c, p, h, q, O, P, Q, R, S, r, T, U, V int32
	var s, e, t, u, v, i, w, x, W, y, X, Y, Z, j, z, aa int32
	var A, ab, ac, ad, k, B, l, C, ae, af, ag, g, D, d, E, ah int32
	var F, ai, aj, ak, G, al, am, n, H, I, o, an, J, ao, ap, b int32
	var K, aq int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto e
	}
	f = 1
	if l0 == 0 {
		b = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		b = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		b = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	q = *(*int32)(unsafe.Add(a, uint32(h)+556))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	m.T0[R].(func(*base.Module, int32))(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)+128))
	T = *(*int32)(unsafe.Add(a, uint32(r)+556))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.T0[U].(func(*base.Module, int32))(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s != 0 {
		goto g
	}
	l = 0
	if l1 == l {
		b = l
		goto a
	}
	C = l
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+140))
	m.T0[af].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = C
a:
	K = b
i:
	aq = m.G0
	m.G0 = aq + 32
	return K
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = 0
	if g != 1 {
		goto j
	}
	I = D
k:
	o = l1 + I*24
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if an != 0 {
		goto l
	}
m:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(ap)
	K = 0
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	g = s
	goto c
f:
	P = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32))(m, h, 2030, 9209277, 8918484)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if l1 != 0 {
		C = f
		goto h
	}
	b = f
	goto a
b:
	return 0
g:
	if l1 == 0 {
		b = f
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u != 0 {
		goto n
	}
	A = t
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+140))
	m.T0[ac].(func(*base.Module, int32, int32))(m, l0, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if B == k {
		b = k
		goto a
	}
	g = B
	goto c
n:
	v = 0
	i = v
	w = v
	x = u
p:
	W = *(*int32)(unsafe.Add(a, uint32(e)+36))
	y = W + i
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if X == 1 {
		goto q
	}
	j = x
r:
	z = w + 1
	if uint32(z) < uint32(j) {
		i = i + 24
		w = z
		x = j
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+36))
	A = aa
	goto o
q:
	Fn11796(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	j = Z
	goto r
j:
	d = l1
	E = D
s:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ah != 0 {
		goto t
	}
u:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+33))))
	if ak != 0 {
		goto v
	}
w:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(d+40))) = uint8(am)
	n = E + 2
	if g&-2 != n {
		d = d + 48
		E = n
		goto s
	}
	H = 0
	if g&1 == H {
		b = H
		goto a
	}
	I = n
	goto k
t:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
	goto u
v:
	G = *(*int32)(unsafe.Add(a, uint32(d+24)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
	goto w
l:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
	goto m
}
func Fn9032(m *base.Module, l0 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	i = Fn11250(m, t, 8594160, 13)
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
	x = Fn27955(m, c)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+c-1))))
	if y != 47 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	z = Fn11843(m, b+108, 0, 8559507, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = Fn7381(m, D, b+104)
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
	T = *(*int32)(unsafe.Add(a, _consts[86]))
	U = Fn27900(m, T, 9315727, f+96)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = f + 208
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9438(m, W)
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8935741
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	q = *(*int32)(unsafe.Add(a, _consts[86]))
	r = Fn27900(m, q, 9313605, e)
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
	B = Fn11843(m, b+108, 0, 8559674, b - -64)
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
	v = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn11863(m, 32, 9249184, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9438(m, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9438(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9438(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9438(m, ah)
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
	I = Fn11843(m, b+108, 0, 8632653, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = Fn7381(m, K, b+100)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto o
	}
	Fn9438(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9438(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	G = Fn11843(m, b+108, 0, 8632645, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn9485(m, d&-8+24)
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
	g = Fn9502(m, b, 1, e, 24)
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
	f = Fn9497(m, e&-8+24)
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
func Fn9193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, e, g, f, F, G, H, j, h, k, I, d, l, n, o, J int32
	var p, q, K, L, r, c, N, O, P, Q, i, R, s, t, u, S int32
	var T, v, U, V, w, x, y, z, W, A, B, C, X, Y, Z, aa int32
	var D, ab, ac, b int32
	E = m.G0
	e = E - 48
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if f != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = I
e:
	l = -2
	switch l1 - 1 {
	case 0:
		goto f
	default:
		b = l
	case 2:
		goto g
	case 5:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 13:
		goto k
	}
a:
	m.G0 = e + 48
	return b
d:
	F = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if F < 0 {
		goto l
	}
	H = Fn27882(m, f)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if H == 0 {
		h = j
		goto c
	}
	Fn27883(m, f)
	a = m.M
	h = j
c:
	if h < 0 {
		goto m
	}
	k = h
n:
	d = k
	goto e
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)+56))
	h = G
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[1])) = 8
	k = -1
	goto n
j:
	B = -1
	if d == B {
		b = B
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	X = Fn12022(m, d, 3, e+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn9574(m, l3, 8437811, 9, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	Fn9574(m, l3, 8929180, 7, base.B2i32(X&4 == 0))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	D = 3
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	Fn9574(m, l3, 8768745, D, int32(uint32(ab&8)>>(uint(D)%32)))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	b = C
	goto a
i:
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		b = l
		goto a
	}
k:
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
		b = -1
		goto a
	}
h:
	i = -1
	if d == i {
		b = i
		goto a
	}
	if l3 == 1 {
		goto t
	}
	R = Fn12060(m, d, l2)
	a = m.M
	if R != 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	b = 0
	goto a
g:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto u
	}
	if l3 == 0 {
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		b = -1
		goto a
	}
f:
	n = -1
	if d == n {
		b = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	o = Fn12022(m, d, 3, e+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l2 != 0 {
		goto y
	}
	p = 4
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = o&-5 | p
	q = -1
	K = Fn12022(m, d, 4, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto A
	}
	r = int32(uint32(o^q)>>2) & 1
B:
	b = r
	goto a
b:
	return 0
y:
	p = 0
	goto z
A:
	r = q
	goto B
u:
	b = -1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q | 64
	b = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	O = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if O == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 10
C:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P | 64
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N | 64
	b = 0
	goto a
t:
	b = 0
	goto a
s:
	U = Fn9194(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto D
	}
	w = 0
E:
	b = w
	goto a
r:
	u = 0
	S = Fn9194(m, l0, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto F
	}
	v = u
G:
	b = v
	goto a
q:
	s = -1
	if d == s {
		goto H
	}
	t = 0
I:
	b = t
	goto a
H:
	t = s
	goto I
F:
	v = -1
	goto G
D:
	w = -1
	goto E
p:
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if z < 0 {
		b = -1
		goto a
	}
	W = Fn12037(m, d, base.I64_extend_i32_u(z))
	a = m.M
	if W != 0 {
		goto J
	}
	A = 0
K:
	b = A
	goto a
o:
	x = -1
	if d == x {
		goto L
	}
	y = 0
M:
	b = y
	goto a
L:
	y = x
	goto M
J:
	A = -1
	goto K
}
func Fn9380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var j, e, k, a, l, f, n, c, d, t, g, u, v, w, o, x int32
	var h, y, z, A, p, q, i, r, s int32
	j = 0
	e = l2 | l3
	if int32(uint32(e&256)>>8) != 0 {
		goto g
	}
	k = j
h:
	if l5&65536 != 0 {
		goto i
	}
	a = k
j:
	l = 1
	f = 2
	n = 1022
	c = l3<<(uint(l)%32)&f | l3&n
	d = l2<<(uint(l)%32)&f | l2&n
	switch l1 - f {
	case 0, 1:
		goto k
	case 2, 10:
		goto l
	case 3:
		goto m
	case 4, 5:
		goto n
	case 6, 51:
		s = -1073741760
		goto c
	case 7, 8, 9:
		goto o
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50:
		goto p
	default:
	}
	if d != 16 {
		goto d
	}
	if c != 16 {
		goto d
	}
	if l4 < 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	g = t + l4*24
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if u&1 == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(g)+17)))
	if w != 1 {
		goto q
	}
a:
	return a | 48
g:
	k = 1073742084
	goto h
i:
	a = j
	goto j
c:
	return s
q:
	s = a | 16
	goto c
p:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return a | 16
o:
	if l2&l3&64 != 0 {
		goto r
	}
	i = a
s:
	if (c|d)&958 != 0 {
		goto t
	}
	r = i
u:
	return r
m:
	return a | 16
l:
	q = 32
	if base.B2i32(d != q)&base.B2i32(c != q) == 0 {
		goto v
	}
	return a | 48
k:
	if d != 16 {
		goto e
	}
	if c != 16 {
		goto e
	}
	if l4 < 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	h = x + l4*24
	y = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if y&1 == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	if z != 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h)+17)))
	if A != 1 {
		goto w
	}
b:
	return a | 48
d:
	o = 32
	if base.B2i32(d != o)&base.B2i32(c != o) == 0 {
		goto x
	}
	if d != 128 {
		goto f
	}
	if c != 128 {
		goto f
	}
	return e&553646080 | a | 1073741952
x:
	return a | 32
f:
	if l2&l3&128 != 0 {
		return e&553646080 | a | 1073742000
	}
	return a | 48
e:
	p = 32
	if base.B2i32(d != p)&base.B2i32(c != p) == 0 {
		goto y
	}
	return a | 48
w:
	return a | 16
y:
	return a | 32
v:
	return a | 32
r:
	i = a | -1073741760
	goto s
t:
	r = i | 16
	goto u
}
func Fn9408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, d, u, v, w, e, x, y, z, A, f, B, C, D, g, E int32
	var h, i, F, G, H, c, j, I, J, b, k, K, l, L, n, o int32
	var N, p, q, O, r, s, P int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch t - 42 {
	case 0, 120:
		goto b
	case 1, 2, 4, 5, 35, 83, 109, 110, 127, 156, 161, 166:
		goto c
	default:
	case 36, 84:
		goto d
	case 65:
		goto e
	case 145, 146, 153:
		goto f
	}
a:
	return
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(G+H<<4)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = 28
	s = base.I32_div_s(l1+O-q, r)
	P = *(*int32)(unsafe.Add(a, uint32(l2+s<<2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q + (s-P)*r - l1
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = 28
	i = base.I32_div_s(l1+E-g, h)
	F = *(*int32)(unsafe.Add(a, uint32(l2+i<<2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g + (i-F)*h - l1
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if A&1 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	C = base.I32_div_s(f-B, int32(7))
	D = *(*int32)(unsafe.Add(a, uint32(l2+C)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f + D*-28
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	y = base.I32_div_s(e-x, int32(7))
	z = *(*int32)(unsafe.Add(a, uint32(l2+y)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + z*-28
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = base.I32_div_s(d-u, int32(7))
	w = *(*int32)(unsafe.Add(a, uint32(l2+v)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d + w*-28
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = J
	k = j
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if K != 0 {
		goto j
	}
k:
	p = k - 1
	if p != 0 {
		b = b + (I<<1&8 ^ 24)
		k = p
		goto i
	}
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 28
	o = base.I32_div_s(l1+L-l, n)
	N = *(*int32)(unsafe.Add(a, uint32(l2+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l + (o-N)*n - l1
	goto k
}
func Fn9447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, i, b, J, K, L, j, k, t, e, u, l, v, w, x, c int32
	var d, n, y, o, z, p, q, A, B, C, r, f, D, E, F, N int32
	var h, g, G, H, I int32
	s = l1 << 2
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	b = Fn9478(m, l0, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	j = b & -2097152
	k = int32(uint32(b)>>12) & 511
	*(*int32)(unsafe.Add(a, uint32(j|k<<2)+432)) = l1 | -2147483648
	t = 1
	if t<<(uint(l1)%32)&1072889856 == 0 {
		goto a
	}
	e = l1 | -1073741824
	u = 2
	if uint32(i) <= uint32(u) {
		goto d
	}
	l = i
e:
	v = l - 1
	w = 3
	x = v & w
	if uint32(w) <= uint32(l-2) {
		goto f
	}
	o = t
g:
	z = 2
	p = o<<(uint(z)%32) + k<<(uint(z)%32) + j + 432
	q = o << 16
	A = x
h:
	*(*int32)(unsafe.Add(a, uint32(p))) = q | e
	B = A - 1
	if B != 0 {
		p = p + 4
		q = q + 65536
		A = B
		goto h
	}
a:
	C = 2
	r = l1 << (uint(C) % 32)
	f = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89])))
	D = b + f
	*(*int32)(unsafe.Add(a, uint32(l0+r)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	F = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
i:
	g = b + f<<(uint(F)%32) + h
	*(*int32)(unsafe.Add(a, uint32(h+D))) = g
	G = g - 4
	H = 8
	*(*int32)(unsafe.Add(a, uint32(G))) = G ^ (int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(H)%32)) ^ base.I32_rotr(g, H) ^ N)
	I = h + f
	if f*(E-C) != I {
		h = I
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+f*(E-F)))) = 0
	return b
b:
	return 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K - L
	return b
d:
	l = u
	goto e
f:
	c = j + k<<2
	d = 262144
	n = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c+448))) = d | e
	*(*int32)(unsafe.Add(a, uint32(c+444))) = d - 65536 | e
	*(*int32)(unsafe.Add(a, uint32(c+440))) = d - 131072 | e
	*(*int32)(unsafe.Add(a, uint32(c+436))) = d - 196608 | e
	y = n + 4
	if v&-4 != y {
		c = c + 16
		d = d + 262144
		n = y
		goto j
	}
	if x == 0 {
		goto a
	}
	o = n + 5
	goto g
}
func Fn9751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, F, b, j, G, f, H, I, k, l, J, c, n, o, p, q int32
	var r, K, s, t, u, v, w, x, y, L, d, N, O, P, z, A int32
	var B, e, g, Q, R, S, T, U, V, C, W, X, Y, Z, D, aa int32
	var h, ab, ac, ad, ae, af, E int32
	i = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto h
	}
	f = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto i
	}
	k = 1
	l = Fn9542(m, f, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto e
	}
	s = f
	t = 4
	u = k
j:
	v = s
	w = t
	x = u
	y = 9
k:
	Fn9525(m, y, x, 0, w, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N == 3 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) < 2 {
		goto d
	}
	A = c + 16
	B = A + z
	e = A
n:
	if uint32(B-2) < uint32(e) {
		goto d
	}
	g = Fn27941(m, e, 58, B-1-e)
	a = m.M
	if g == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if Q != 58 {
		e = g + 1
		goto n
	}
	Fn9533(m, 1, 8469957, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
o:
	d = 0
	goto c
h:
	Fn9524(m, 2, 3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		v = i
		w = 0
		x = i
		y = 1
		goto k
	}
a:
	return
e:
	if j == 2 {
		d = 0
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if n == 3 {
		d = 1
		goto c
	}
	o = 2
	if n == o {
		goto o
	}
	p = 3
	q = l0 + 80
	r = Fn9545(m, q, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 2 {
		s = q
		t = o
		u = p
		goto j
	}
	d = base.B2i32(r != 0)
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	c = I
	goto e
l:
	Fn11863(m, 8192, 8399552, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[65]))
	if P != 0 {
		goto b
	}
	goto m
d:
	if d != 0 {
		goto p
	}
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U != 7 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if V == 0 {
		goto f
	}
	C = l0 - -64
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	X = Fn9752(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Fn9753(m, b, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ae = Fn9946(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto t
	}
	E = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
p:
	Fn11863(m, 2, 9209779, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[65]))
	if T != 0 {
		goto b
	}
	goto q
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if D&65280 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	goto g
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	goto s
t:
	E = 3
	goto u
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, c, h, f, i, t, u, v, w, x, y, z, A, B, C, D int32
	var b, E, j, F, G, k, H, I, J, g, l, n, K, L, N, O int32
	var P, o, p, Q, R, d, e, q, S, T, r, U, V, W, X int32
	s = m.G0
	c = s - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if base.B2i32(4 <= uint32(i-512))&base.B2i32(2 < uint32(i-768)) == 0 {
		goto e
	}
f:
	Fn9922(m, c+24, f, 512)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(w) < uint32(c) {
		goto g
	}
	Fn9876(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	u = t | 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(u)
	goto f
a:
	return 0
g:
	x = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn9904(m, c, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9905(m, x, c, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l4 != 0 {
		goto h
	}
	C = Fn9860(m, l0, 173, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = C
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if E == 1 {
		goto j
	}
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if n == 1 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(n)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
c:
	if l3 == 0 {
		goto d
	}
	switch l2 - 1 {
	case 0, 3:
		goto m
	default:
	}
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if d == 173 {
		goto n
	}
	e = 3
o:
	switch l2 - 1 {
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
	default:
	}
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(q)
b:
	m.G0 = c + 48
	return b
h:
	A = Fn9921(m, l0, 173, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
	goto i
j:
	j = *(*int32)(unsafe.Add(a, _consts[93]))
	F = *(*int32)(unsafe.Add(a, uint32(j)+124))
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = F + G<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H != 6 {
		goto u
	}
	g = j
v:
	l = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = l + 12
	goto k
u:
	Fn11638(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	g = J
	goto v
l:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = Fn9917(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if P == 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[93]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = p + 4
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R | 1
	goto d
n:
	e = 1
	goto o
t:
	W = e*5 + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(W)
	goto b
s:
	V = e<<2 + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(V)
	goto b
r:
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(r)
	U = e*3 + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(U)
	goto b
q:
	T = e<<1 + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(T)
	goto b
p:
	S = e + d
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	goto b
}
func Fn10318(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn11641(m, g)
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
	Fn11795(m, ak)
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
	Fn11795(m, ap)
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
	Fn9438(m, b)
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
	Fn10314(m, d, l0+U, l1, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 0 {
		goto b
	}
	c = 25636024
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
func Fn10342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, n, B, C, D, o, E, p, q, r, s, F, G, H, I int32
	var c, t, g, u, J, K, L, N, O, h, P, Q, R, S, T, v int32
	var U, i, V, d, j, W, w, X, e, Y, k, Z, aa, l, x, ab int32
	var f, ac, y, ad, ae, af, ag, z int32
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B != 1 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch C {
	case 0:
		goto i
	case 1:
		goto e
	default:
	}
c:
	r = b + 12
	s = Fn10095(m, r, n, 1, l1, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		c = s
		t = r
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G&6 != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = I
l:
	m.G0 = b + 16
	return z
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if J&33554431 != 0 {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		d = c
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O == 10 {
		goto n
	}
	i = c
o:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	d = i
g:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if w&65280 == 0 {
		e = d
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	e = d
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + aa
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if x&65280 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ae&-1008 != 0 {
		goto b
	}
	Fn11207(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = ag + 56
	goto l
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = E + n
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 0 {
		goto c
	}
	c = q
	t = p + 8
	goto f
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = 1
	if uint32(o) < uint32(D&15-o) {
		goto c
	}
	goto e
a:
	return 0
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 0
	goto k
m:
	K = Fn10315(m, u, c, g, b+8, 1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto d
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if P != 0 {
		goto q
	}
	v = h + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if U == 0 {
		d = v
		goto g
	}
	i = v
	goto o
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = Fn10099(m, c, g, 1, int32(uint32(R)>>31), b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto d
p:
	Fn11795(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10588(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10080(m, H)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	f = 25636024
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
	f = 25636024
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
	aJ = Fn27942(m, p+16, b+16, ad)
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
	Fn10082(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	goto i
l:
	Fn10583(m, Z, J, l1, l0)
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
	az = Fn10089(m, d, h, c, l0)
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
	aE = Fn11765(m, b)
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
func Fn10730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, w, i, H, I, f, J, K, g, L, j, k, e, l, n int32
	var N, o, p, q, x, y, z, r, A, s, O, P, Q, R, B, t int32
	var S, T, C, b, D, U, u, V, d, h, E, W, F, X, G, Y int32
	var Z, aa, ab int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = w | 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = H + I
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == J {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&16384 == 0 {
		u = v
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch S - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		b = g
	}
a:
	D = b + 1
	if D != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = U
k:
	V = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = V & 2147483647
b:
	return l1 + 28
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(D) <= 12 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(F) <= uint32(b) {
		goto p
	}
	G = b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+28))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+G*20)+11)))
	if Z&6 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa | -2147483648
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = K
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	k = w
	e = 0
r:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != j {
		goto s
	}
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		b = e
		goto a
	}
w:
	goto j
f:
	B = e + 1
	if g != B {
		k = k + 20
		e = B
		goto r
	}
	goto w
s:
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != N {
		goto f
	}
	o = 0
	if n == o {
		s = o
		goto g
	}
	p = j + 16
	q = l + 16
	x = n
x:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y == z {
		goto y
	}
	s = y - z
g:
	if s != 0 {
		goto f
	}
	goto t
y:
	r = 1
	A = x - r
	if A != 0 {
		p = p + r
		q = q + r
		x = A
		goto x
	}
	s = o
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	b = e
	goto a
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if R&8 != 0 {
		b = e
		goto a
	}
	goto c
v:
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if P == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if Q&64 == 0 {
		goto c
	}
	b = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	b = C
	goto a
l:
	if t&524288 != 0 {
		b = g
		goto a
	}
	goto d
m:
	if t&4194304 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if T == 0 {
		goto d
	}
	b = g
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if int32(uint32(W)>>(uint(b<<1)%32))&768 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = E & 2147483647
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E | -2147483648
	goto b
e:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab & 2147483647
	goto b
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if X&64 == 0 {
		goto e
	}
	G = F
	goto q
}
func Fn10811(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn9626(m, H, e, e, e, b+12, b+8)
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
	Fn11871(m, 8579132, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, W)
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
	ad = *(*int32)(unsafe.Add(a, _consts[94]))
	o = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(ad-o) < uint32(n) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = o + n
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
	Fn10109(m, c)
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
	K = *(*int32)(unsafe.Add(a, _consts[65]))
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
	P = *(*int32)(unsafe.Add(a, _consts[96]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+k)))
	w = Q
	goto q
j:
	C = B
	goto k
i:
	ae = Fn10053(m, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
	F = g | 262144
	goto c
}
func Fn10894(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn11641(m, f)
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
	Fn9438(m, c)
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
	Fn11795(m, X)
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
	Fn11795(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(a, _consts[65]))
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
	ah = 25491588
	ai = *(*int32)(unsafe.Add(a, _consts[97]))
	x = ai - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto o
	}
p:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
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
	an = Fn10119(m, l0, B)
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
	ak = 25491588
	al = *(*int32)(unsafe.Add(a, _consts[97]))
	z = al - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto s
	}
t:
	am = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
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
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
r:
	d = l1 + 56
	goto c
s:
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto t
}
func Fn10900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, f, k, l, F, n, g, G, H, I, J, h, K int32
	var c, o, p, L, q, N, O, P, Q, e, R, S, r, T, b, U int32
	var i, V, s, W, t, X, Y, Z, aa, u, ab, v, ac, ad, w, x int32
	var ae, af, ag, y, z, ah, A, ai, aj, j, d, ak int32
	_, _ = ac, af
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + E
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k != 8 {
		goto h
	}
	n = f
i:
	g = l0 + D
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if G != 6 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	o = H
k:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = L & 1
	N = *(*int32)(unsafe.Add(a, uint32(p)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+40))
	P = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, o, q, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = P ^ q
	if c == 0 {
		b = e
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		b = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		b = e
		goto a
	}
	Fn9438(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = e
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if V == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	t = W - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[65]))
	if Z != 0 {
		goto l
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u != 18 {
		goto m
	}
	if b != 0 {
		goto n
	}
	ac = 25491588
	ad = *(*int32)(unsafe.Add(a, _consts[97]))
	w = ad - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto o
	}
p:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if ae == 1 {
		A = x
		goto e
	}
	j = x
f:
	d = j
c:
	ak = m.G0
	m.G0 = ak + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = Fn11641(m, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h == 0 {
		b = 0
		goto a
	}
	c = h
	o = h
	goto k
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = J & 1
	goto a
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = I & 1
	goto a
h:
	if k != 10 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if F != 8 {
		goto r
	}
	n = l + 8
	goto i
b:
	return 0
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aa
	goto c
e:
	ai = Fn10119(m, l0, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	j = ai
	goto f
s:
	if b == 0 {
		goto t
	}
	af = 25491588
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
	y = ag - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto u
	}
v:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if ah != 1 {
		j = z
		goto f
	}
	A = z
	goto e
m:
	if u == 34 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto w
	}
	v = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = v
	d = l1 + 28
	goto c
w:
	v = 3
	goto x
n:
	d = l1 + 56
	goto c
o:
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
t:
	d = l1 + 56
	goto c
u:
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto v
}
func Fn11040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, w, x, y, k, c, d, e, z, A, f, B, C, D, b, E int32
	var F, G, g, H, l, I, n, J, K, L, N, o, p, h, O, P int32
	var q, Q, r, R, S, T, U, V, W, X, Y, i, Z, s, aa, t int32
	var ab, ac, ad, ae, u, af, ag, ah, v, ai int32
	_ = ad
	j = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if d&6 != 0 {
		goto g
	}
	switch d - 1 {
	case 0:
		goto h
	default:
		b = j
	case 7:
		goto i
	}
a:
	E = *(*int32)(unsafe.Add(a, _consts[65]))
	if E != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[99]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(N+o<<2)))
	h = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if h&1 != 0 {
		goto k
	}
	q = h
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 1 {
		goto m
	}
	r = 25641160
n:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(q+R<<2)))
	if S != 3 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, _consts[100]))
	V = *(*int32)(unsafe.Add(a, uint32(U+o<<2)))
	m.T0[V].(func(*base.Module, int32, int32))(m, k, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if X&6 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Z == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
c:
	ad = 25491588
	ae = *(*int32)(unsafe.Add(a, _consts[97]))
	u = ae - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = u
	if u == 0 {
		goto q
	}
r:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if af == 1 {
		goto s
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = ah + 28
t:
	ai = m.G0
	m.G0 = ai + 32
	return v
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d == 2 {
		goto u
	}
	e = l0 + c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 10 {
		b = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	b = A + 8
	goto a
u:
	b = l0 + c
	goto a
i:
	f = l0 + c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch B {
	case 0:
		goto v
	default:
		b = f
		goto a
	case 10:
		goto w
	}
h:
	b = c
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	b = D + 8
	goto a
v:
	Fn10097(m, c, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = 25636024
		goto a
	}
b:
	return 0
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if F&6 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = L
	goto t
k:
	O = *(*int32)(unsafe.Add(a, _consts[96]))
	P = *(*int32)(unsafe.Add(a, uint32(O+h)))
	q = P
	goto l
m:
	r = 25641164
	goto n
o:
	Fn10071(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
s:
	Fn10106(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn11159(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10579(m, j, b, 1, l1, l0)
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
	Fn11795(m, av)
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
	Fn10080(m, c)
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
	Fn10583(m, J, b+K, l1, l0)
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
func Fn11351(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11350(m, e, g, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11379(m *base.Module, l0 int32) {
	a := m.M
	var o, H, c, d, I, J, K, p, L, q, N, r, s, e, O, P int32
	var t, i, j, k, u, Q, R, f, v, S, b, T, l, w, U, V int32
	var W, x, X, y, Y, z, Z, aa, ab, ac, n, g, ad, ae, af, ag int32
	var ah, ai, aj, A, B, ak, al, am, C, an, h, ao, D, ap, aq, ar int32
	var E, as, at, au, av, F, aw, ax, G, ay, az, aA, aB int32
	var aC, aD, aE, aF int64
	_, _, _ = U, aw, aA
	o = 0
	H = m.G0
	c = H - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[101]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I&4 != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(N|l0)<<2)))
	if r == -1 {
		i = o
		goto c
	}
	s = r
g:
	e = s + q
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if O != l0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if P != 0 {
		goto d
	}
	j = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u != 0 {
		goto h
	}
i:
	Fn11371(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az&-524297 | 8
	aA = Fn11311(m, d, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = c + 32
	return
c:
	j = i
	goto e
f:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(l0) < uint32(J) {
		goto j
	}
k:
	j = 0
	goto e
j:
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = K + l0<<4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if L != 0 {
		i = p
		goto c
	}
	goto k
l:
	i = o
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != -1 {
		s = t
		goto g
	}
	goto l
h:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	R = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = R
	v = u
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if S == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	switch T {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(am)+28))
	an = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if an&33554431 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ao&33554431 != 0 {
		goto r
	}
	E = h
s:
	Fn11351(m, E)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto i
b:
	G = v - 1
	if G != 0 {
		f = f + (Q<<1&8 ^ 24)
		v = G
		goto m
	}
	goto t
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 1
	aw = Fn11364(m, at, au, av, F, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if ad&33554431 != 0 {
		goto u
	}
	A = n
	B = g
v:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11369(m, B, A, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	x = b + 160
	X = *(*int32)(unsafe.Add(a, uint32(b)+316))
	y = b + 4
	Y = *(*int32)(unsafe.Add(a, uint32(b)+320))
	z = Fn11380(m, x, X, y, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z == 2 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn11381(m, x, aa, y, ab, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w&524288 == 0 {
		goto b
	}
	U = 25635928
	V = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = w << 8 >> 31 & l
	Fn11379(m, l)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		*(*int32)(unsafe.Add(a, _consts[102])) = V
		goto b
	}
a:
	return
u:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+24))
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aC = *(*int64)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(n)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aD
	ag = Fn11352(m, af, c+24, ae, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 2 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = aj
	B = ai
	goto v
r:
	D = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(C+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aF
	ap = Fn11352(m, D, c+8, D, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 2 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = ar
	goto s
}
func Fn11634(m *base.Module, l0 int32) {
	a := m.M
	var p, b, g, q, r, s, t, c, u, v, w, h, x, y, z, A int32
	var i, B, C, D, E, F, G, H, I, J, K, j, L, d, k, N int32
	var O, e, f, P, l, Q int32
	var R, n, S, o float64
	var T int64
	p = m.G0
	b = p - 32
	m.G0 = b
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g != 10 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k - 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if l&65280 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	goto c
a:
	m.G0 = b + 32
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	switch g - 3 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto a
	case 3:
		goto i
	case 4:
		goto j
	case 5:
	case 6:
		goto k
	default:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, i, b+16, 5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto l
	}
m:
	Fn11796(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	j = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	S = *(*float64)(unsafe.Add(a, uint32(b)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if L == j {
		goto n
	}
	o = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	Fn11796(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	if z != 0 {
		goto p
	}
	n = float64(0)
q:
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	goto a
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = Fn11780(m, c+16, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = R
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(t)
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Fn11796(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(r)
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
b:
	return
p:
	n = float64(1)
	goto q
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn11863(m, 2, 8565717, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto m
n:
	o = S
	goto o
e:
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	Fn9481(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11637(m *base.Module, l0 int32) {
	a := m.M
	var v, b, i, w, x, y, j, z, k, A, B, l, n, c, C, D int32
	var e, E, F, o, G, H, I, J, p, q, K, L, N, O, P, Q int32
	var R, S, T, U, r, s, d, t, V, W, f, g, X, u, Y int32
	var h float64
	var Z int64
	v = m.G0
	b = v - 32
	m.G0 = b
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 10 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t - 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if u&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	goto c
a:
	m.G0 = b + 32
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto a
e:
	switch i - 2 {
	case 0, 1:
		goto a
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
	case 7:
		goto l
	default:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+72))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, q, b+16, 18)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == -1 {
		goto m
	}
n:
	Fn11796(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r&-2 != 2 {
		goto o
	}
	s = r
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	Fn11796(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I != 0 {
		goto q
	}
	p = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	goto a
j:
	n = 2
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch C {
	case 0:
		e = n
		goto d
	case 1:
		goto s
	default:
	}
t:
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
i:
	h = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(h, h) != 0 {
		goto u
	}
v:
	if base.F64_ne(h, float64(0)) != 0 {
		goto w
	}
	l = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto y
	}
	k = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Fn11796(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto A
	}
	j = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto a
b:
	return
A:
	j = 3
	goto B
y:
	k = 3
	goto z
u:
	Fn11636(m, 18)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn11796(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto v
w:
	l = 3
	goto x
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if D == 48 {
		e = n
		goto d
	}
	goto t
q:
	p = 3
	goto r
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	Fn11863(m, 2, 8565717, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto n
o:
	s = 3
	goto p
f:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	Fn9481(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn11719(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, ap, e, b, f, A, l, aq, B, C, D, r, E, ar, as, F int32
	var at, G, c, au, av, H, aw, I, J, K, s, L, ax, ay, az, h int32
	var t, N, aA, O, aB, aC, aD, n, P, Q, aE, R, aF, S, o, aG int32
	var aH, i, T, aI, aJ, U, aK, aL, aM, aN, V, W, j, u, aO, aP int32
	var aQ, aR, v, X, aS, Y, Z, aa, w, ab, aT, aU, ac, aV, ad, d int32
	var aW, aX, ae, aY, af, ag, ah, x, ai, aZ, a0, a1, k, y, aj, a2 int32
	var ak, a3, a4, a5, p, al, am, a6, an, a7, ao, q, a8, a9, g int32
	var ba, bb int64
	z = 0
	ap = m.G0
	e = ap - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b&33554431 == z {
		goto h
	}
	if b&262144 != 0 {
		goto g
	}
	f = b & 262143
	if f != 0 {
		goto i
	}
	A = 0
j:
	if A != 0 {
		goto g
	}
	if f&(f-1) == 0 {
		goto c
	}
	if f == 12 {
		goto c
	}
	if f == 1022 {
		goto c
	}
g:
	l = Fn9674(m, 144)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b&4194304 != 0 {
		goto k
	}
	if b&16777216 == 0 {
		i = l
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 == 0 {
		goto l
	}
m:
	H = Fn9663(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+260))
	s = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if I == s {
		goto n
	}
	h = I
	t = J
o:
	N = *(*int32)(unsafe.Add(a, uint32(t)+264))
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aA == h {
		goto p
	}
	n = h
	P = t
q:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if aE != n {
		goto r
	}
	R = 16
	aF = Fn11669(m, c+R, n, Q+R, n)
	a = m.M
	if aF != 0 {
		goto s
	}
	S = 3
t:
	o = S
e:
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(base.B2i32(o != 0))
	aG = Fn9678(m, l, H)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	i = aG
d:
	T = 12
	if b&T != T {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+212))
	U = Fn9663(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(aL)
	aM = Fn9678(m, i, U)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = aM
	W = b & 262131
v:
	j = 1
	u = V
w:
	if j&W != 0 {
		goto x
	}
	v = u
y:
	if uint32(j) < 131072 {
		j = j << 1
		u = v
		goto w
	}
	g = v
b:
	m.G0 = e + 16
	return g
h:
	g = z
	goto b
c:
	if b&524288 != 0 {
		goto z
	}
	if b&16777216 != 0 {
		goto A
	}
	a8 = Fn11722(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = a8
	goto b
i:
	A = b & 29360128
	goto j
a:
	return 0
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		i = l
		goto d
	}
	D = B + 4
	r = D
	E = l
B:
	ba = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ba
	ar = Fn11719(m, e+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = Fn9678(m, E, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = r + 8
	if uint32(G) < uint32(D+C<<3) {
		r = G
		E = F
		goto B
	}
	i = F
	goto d
l:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
	goto m
n:
	L = 16
	ax = Fn11669(m, c+L, s, K+L, s)
	a = m.M
	if ax != 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[4]))
		az = *(*int32)(unsafe.Add(a, uint32(c)+12))
		h = az
		t = ay
		goto o
	}
	o = 1
	goto e
p:
	O = 16
	aB = Fn11669(m, c+O, h, N+O, h)
	a = m.M
	if aB != 0 {
		aC = *(*int32)(unsafe.Add(a, _consts[4]))
		aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
		n = aD
		P = aC
		goto q
	}
	o = 2
	goto e
r:
	o = 0
	goto e
s:
	S = 0
	goto t
u:
	V = i
	W = b & 262143
	goto v
x:
	aO = Fn11722(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9678(m, u, aO)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	v = aQ
	goto y
z:
	X = Fn9674(m, 145)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		g = X
		goto b
	}
	aa = Y + 4
	w = aa
	ab = X
C:
	bb = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bb
	aT = Fn11719(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ac = Fn9678(m, ab, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ad = w + 8
	if uint32(ad) < uint32(aa+Z<<3) {
		w = ad
		ab = ac
		goto C
	}
	g = ac
	goto b
A:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aW&64 == 0 {
		goto D
	}
E:
	ae = Fn9663(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+260))
	x = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if af == x {
		goto F
	}
	k = af
	y = ag
G:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+264))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if a2 == k {
		goto H
	}
	p = k
	al = y
I:
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if a6 != p {
		goto J
	}
	an = 16
	a7 = Fn11669(m, d+an, p, am+an, p)
	a = m.M
	if a7 != 0 {
		goto K
	}
	ao = 3
L:
	q = ao
f:
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(base.B2i32(q != 0))
	g = ae
	goto b
D:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aX + 1
	goto E
F:
	ai = 16
	aZ = Fn11669(m, d+ai, x, ah+ai, x)
	a = m.M
	if aZ != 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[4]))
		a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		k = a1
		y = a0
		goto G
	}
	q = 1
	goto f
H:
	ak = 16
	a3 = Fn11669(m, d+ak, k, aj+ak, k)
	a = m.M
	if a3 != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[4]))
		a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		p = a5
		al = a4
		goto I
	}
	q = 2
	goto f
J:
	q = 0
	goto f
K:
	ao = 0
	goto L
}
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, J, e, k, i, f, j, v, l, w, x, y, z, n, o, p int32
	var K, A, L, N, O, B, P, Q, R, S, T, b, C, q, U, V int32
	var W, D, r, d, E, X, Y, Z, aa, ab, ac, ad, F, s, c, t int32
	var ae, af, ag, ah, G, u, ai, aj, ak, al, g int32
	var H, I int64
	_ = ak
	h = 0
	J = m.G0
	e = J - 16
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	if l2 == h {
		g = h
		goto a
	}
	k = l2
	i = h
	f = 9
	j = h
i:
	v = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch l - 114 {
	case 0:
		n = v
		o = f
		p = j
		goto d
	case 1:
		goto j
	case 2, 3, 4:
		goto k
	case 5:
		goto l
	default:
	}
	if l == 0 {
		goto m
	}
k:
	w = base.I32_extend8_s(l) - 48
	if uint32(w) < 10 {
		goto n
	}
	x = f
o:
	y = x
	z = j
p:
	n = i
	o = y
	p = z
d:
	k = k + 1
	i = n
	f = o
	j = p
	goto i
a:
	m.G0 = e + 16
	return g
m:
	K = Fn27955(m, e)
	a = m.M
	if i != 0 {
		goto q
	}
	A = 114
r:
	*(*uint16)(unsafe.Add(a, uint32(K+e))) = uint16(A)
	L = Fn27955(m, e)
	a = m.M
	N = 98
	*(*uint16)(unsafe.Add(a, uint32(L+e))) = uint16(N)
	if l3 == 0 {
		goto s
	}
	S = Fn27877(m, l1, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	b = S
e:
	if b == 0 {
		g = v
		goto a
	}
	if i != 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab < 0 {
		goto u
	}
	ad = Fn27882(m, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad == 0 {
		s = F
		goto f
	}
	Fn27883(m, b)
	a = m.M
	s = F
f:
	if int32(uint32(s)>>5)&1 != 0 {
		goto b
	}
	c = Fn27977(m, 5068)
	a = m.M
	if c == 0 {
		goto b
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = uint8(t)
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = I
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = I
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	ae = Fn12124(m, c+5012, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if ae != 0 {
		G = c
		goto g
	}
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = c + 4
	g = c
	goto a
j:
	y = f
	z = 1
	goto p
l:
	n = 1
	o = f
	p = j
	goto d
n:
	x = w
	goto o
q:
	A = 119
	goto r
s:
	if l0 != 0 {
		goto v
	}
w:
	if i != 0 {
		goto x
	}
	B = 24628608
y:
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	b = P
	goto e
z:
	Q = Fn27895(m, l0, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	b = Q
	goto e
v:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O != 0 {
		goto z
	}
	goto w
x:
	B = 24628612
	goto y
c:
	return 0
b:
	u = 0
	ai = *(*int32)(unsafe.Add(a, _consts[112]))
	if b == ai {
		g = u
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[113]))
	if b == aj {
		g = u
		goto a
	}
	ak = Fn27885(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	g = u
	goto a
g:
	Fn27978(m, G)
	a = m.M
	goto b
t:
	C = 1
	if f <= C {
		goto A
	}
	q = f
B:
	if uint32(q-10) < 4294967287 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U < 0 {
		goto C
	}
	W = Fn27882(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if W == 0 {
		r = D
		goto h
	}
	Fn27883(m, b)
	a = m.M
	r = D
h:
	if int32(uint32(r)>>5)&1 != 0 {
		goto b
	}
	d = Fn27977(m, 5068)
	a = m.M
	if d == 0 {
		goto b
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = uint8(E)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))) = H
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))) = E
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = H
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[108]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Y = Fn12117(m, d+5012, q, 30)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		G = d
		goto g
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110]))) = 0
	g = d
	goto a
A:
	q = C
	goto B
C:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	r = V
	goto h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ac
	goto f
}
func Fn12189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var p, q, w, x, N, r, a, b, g, O, y, P, z, A, j, B int32
	var C, s, t, k, D, h, i, E, F, Q, R, G, H, I, J, l int32
	var u, n, v, d, e, f, K, L, o int32
	_ = P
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
	N = *(*int32)(unsafe.Add(c, uint32(l2)))
	r = l1 + N&-2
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
	P = base.B2i32(uint32(g) < 4294967280)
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
	j = A
	B = z
	C = y & 15
l:
	if x-b < j {
		n = a
		v = b
		goto c
	}
	s = C
	t = 1
m:
	k = -2
	D = int32(*(*uint8)(unsafe.Add(c, uint32(t+b))))
	if D&192 != 128 {
		d = a
		e = b
		f = k
		goto a
	}
	h = s << 6
	i = h | D&63
	E = t + 1
	if j != E {
		s = i
		t = E
		goto m
	}
	if uint32(i) < uint32(B) {
		d = a
		e = b
		f = k
		goto a
	}
	if 1114111 < uint32(h) {
		d = a
		e = b
		f = k
		goto a
	}
	if s&67108832 == 864 {
		d = a
		e = b
		f = k
		goto a
	}
	if uint32(h) <= 65535 {
		goto n
	}
	if r-a < 4 {
		goto o
	}
	*(*uint8)(unsafe.Add(c, uint32(a)+2)) = uint8(i)
	F = i - 65536
	Q = int32(uint32(F) >> 10)
	*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(Q)
	R = int32(uint32(F)>>18) | 216
	*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(R)
	G = 3
	H = G
	I = int32(uint32(h)>>8)&G | -36
	J = 4
p:
	*(*uint8)(unsafe.Add(c, uint32(a+H))) = uint8(I)
	l = b + j
	u = a + J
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
	K = f
	L = e - l3
r:
	*(*int32)(unsafe.Add(c, uint32(l4))) = L
	o = K
b:
	return o
d:
	q = 0
	*(*int32)(unsafe.Add(c, uint32(l2))) = q
	K = q
	L = q
	goto r
f:
	if !(uint32(r) <= uint32(a)) {
		O = 0
		*(*uint8)(unsafe.Add(c, uint32(a)+1)) = uint8(O)
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(g)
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
		j = 2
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
		*(*uint8)(unsafe.Add(c, uint32(a))) = uint8(i)
		H = 1
		I = int32(uint32(h) >> 8)
		J = 2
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
func Fn12202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[114]))
	if q != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[117])) = 3
	*(*int32)(unsafe.Add(a, _consts[114])) = 2
	*(*int32)(unsafe.Add(a, _consts[118])) = l3
	if l4 != 0 {
		goto f
	}
g:
	if l0 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[119]))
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
	d = *(*int32)(unsafe.Add(a, _consts[115]))
	if d != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, _consts[116]))
	if e != 0 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	if f != 0 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, _consts[121]))
	if g != 0 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, _consts[122]))
	if h != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[123])) = 0
	b = 0
	*(*int64)(unsafe.Add(a, _consts[124])) = b
	*(*int64)(unsafe.Add(a, _consts[122])) = b
	*(*int64)(unsafe.Add(a, _consts[120])) = b
	*(*int64)(unsafe.Add(a, _consts[116])) = b
	*(*int64)(unsafe.Add(a, _consts[115])) = b
	*(*int64)(unsafe.Add(a, _consts[118])) = b
	goto e
k:
	r = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto l
	}
a:
	return
m:
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[t].(func(*base.Module, int32))(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto n
o:
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
q:
	x = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[x].(func(*base.Module, int32))(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto r
s:
	z = *(*int32)(unsafe.Add(a, _consts[85]))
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
	C = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[C].(func(*base.Module, int32))(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto x
y:
	E = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[E].(func(*base.Module, int32))(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto z
A:
	G = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[G].(func(*base.Module, int32))(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto B
C:
	I = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[I].(func(*base.Module, int32))(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto D
E:
	K = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[K].(func(*base.Module, int32))(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto F
h:
	m.T0[l0].(func(*base.Module, int32, int32))(m, l2, 25695100)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	P = *(*int32)(unsafe.Add(a, _consts[125]))
	Q = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[Q].(func(*base.Module, int32, int32))(m, P, 25695100)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
j:
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, l2, 9301581, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, p, q, z, A, j, r, s, b, k, t, g, c, d int32
	var B, C, h, l, u, n, v, w, D, E, x, F, y, i int32
	_ = z
	e = 0
	if l0 == e {
		i = e
		goto b
	}
	if l1 == 0 {
		i = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		i = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = o - p
	if uint32(q) <= 249 {
		goto e
	}
	b = p
	k = f
	t = o
	g = q
f:
	c = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	d = c & 255
	if 0 <= c {
		goto g
	}
	if uint32(g) < 2 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if h&192 != 128 {
		goto a
	}
	if uint32(c) <= 4294967263 {
		goto h
	}
	if g == 2 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if l&192 != 128 {
		goto a
	}
	if uint32(c) <= 4294967279 {
		goto i
	}
	if uint32(g) < 4 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if v&192 != 128 {
		goto a
	}
	w = h<<12&258048 | d<<18&3932160
	if uint32(w-1114112) < 4293918720 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4
	return l<<6&4032 | v&63 | w
b:
	return i
e:
	z = Fn12331(m, l0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		r = *(*int32)(unsafe.Add(a, uint32(j)+20))
		s = *(*int32)(unsafe.Add(a, uint32(j)+16))
		b = s
		k = j
		t = r
		g = r - s
		goto f
	}
d:
	return 0
c:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	i = y
	goto b
g:
	if !(uint32(c) <= 31) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		return d
	}
	switch d {
	case 0:
		goto j
	default:
	case 13:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return d
j:
	if uint32(t) <= uint32(b) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	Fn12329(m, l0, 9, 9321321)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	return 0
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if B == 10 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 10
l:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b + 1
	goto m
a:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	if D&32 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return 2097152
h:
	if uint32(c) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	return h&63 | d<<6&1984
i:
	u = d << 12 & 61440
	n = u | h<<6&4032
	if uint32(n) < 2048 {
		goto a
	}
	if base.B2i32(uint32(u) < 57344)&base.B2i32(55296 <= uint32(n)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	return l&63 | n
n:
	Fn12325(m, l0, 81)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(x)+52))
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = F | 32
	goto o
}
func Fn12462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, Q, R, f, S, v, w, T, ay, U, j, az, V, d, aA, W int32
	var b, aB, X, g, x, y, z, Y, aC, Z, h, k, aa, l, aD, ab int32
	var A, B, aE, ac, n, ad, ae, C, D, af, o, E, F, G, ag, aF int32
	var ah, i, p, ai, q, aG, aj, H, I, aH, ak, r, al, am, J, K int32
	var an, L, ao, N, O, ap, aI, aq, s, t, aJ, aK, ar, e, as, aL int32
	var c, aM, at, aN, au, aO, av, aP, aQ, aw, aR, aS, aT, aU, ax int32
	var P int64
	u = 1
	if l2 == 0 {
		e = u
		goto b
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	if l0 == Q {
		e = u
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R == 18 {
		e = u
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto s
	}
	V = R
t:
	d = l0
u:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA == 1 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ar != 0 {
		d = ar
		goto u
	}
	return 0
w:
	as = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if as == 0 {
		goto x
	}
	ax = as
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ax
	return 0
b:
	return e
s:
	S = 8873668
	if l1 == S {
		goto z
	}
	if l1 == 0 {
		goto A
	}
	v = l1
	w = S
B:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if T != ay {
		goto C
	}
	U = 1
	if T != 0 {
		v = v + U
		w = w + U
		goto B
	}
	j = 1
f:
	if j != 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = az
	goto t
z:
	j = 1
	goto f
A:
	j = 0
	goto f
C:
	j = 0
	goto f
v:
	W = base.B2i32(V != 2)
	b = d
D:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aB == 1 {
		goto E
	}
F:
	L = 0
	if f != 0 {
		e = L
		goto b
	}
	ao = 8873668
	if l1 == ao {
		goto G
	}
	if l1 == 0 {
		goto H
	}
	N = l1
	O = ao
I:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ap != aI {
		goto J
	}
	aq = 1
	if ap != 0 {
		N = N + aq
		O = O + aq
		goto I
	}
	s = 1
g:
	if s == 0 {
		e = L
		goto b
	}
	t = Fn12461(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if t == 0 {
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	e = L
	goto b
E:
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if X != 0 {
		goto L
	}
M:
	if l0 == b {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if E == l1 {
		goto N
	}
	if E == 0 {
		goto O
	}
	if l1 == 0 {
		goto P
	}
	F = E
	G = l1
Q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ag != aF {
		goto R
	}
	ah = 1
	if ag != 0 {
		F = F + ah
		G = G + ah
		goto Q
	}
	i = 1
d:
	if i == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if W|p == 0 {
		goto c
	}
	ai = 0
	if l0 == b {
		goto S
	}
	q = l0
T:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	switch aG - 1 {
	case 0:
		goto U
	default:
	case 4, 16:
		goto V
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r != b {
		goto W
	}
	al = 0
X:
	if al != 0 {
		q = r
		goto T
	}
	if r != b {
		goto Y
	}
	am = 1
Z:
	K = am
k:
	if K != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return 0
L:
	g = X
aa:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x == l1 {
		goto ab
	}
	if x == 0 {
		goto ac
	}
	if l1 == 0 {
		goto ad
	}
	y = x
	z = l1
ae:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Y != aC {
		goto af
	}
	Z = 1
	if Y != 0 {
		y = y + Z
		z = z + Z
		goto ae
	}
	h = 1
e:
	if h == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if W|k == 0 {
		goto l
	}
	aa = 0
	if l0 == b {
		goto ag
	}
	l = l0
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch aD - 1 {
	case 0:
		goto ai
	default:
	case 4, 16:
		goto aj
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != b {
		goto ak
	}
	ad = 0
al:
	if ad != 0 {
		l = n
		goto ah
	}
	if n != b {
		goto am
	}
	ae = 1
an:
	D = ae
n:
	if D == 1 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
		return 0
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if af != 0 {
		g = af
		goto aa
	}
	goto M
ab:
	h = 1
	goto e
ac:
	h = 0
	goto e
ad:
	h = 0
	goto e
af:
	h = 0
	goto e
ag:
	D = 1
	goto n
h:
	D = C
	goto n
aj:
	C = -1
	goto h
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if ab == 0 {
		goto m
	}
	A = ab
ao:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if k|B == 0 {
		C = aa
		goto h
	}
	if k == 0 {
		goto o
	}
	if B == 0 {
		goto o
	}
	aE = Fn12625(m, B, k)
	a = m.M
	if aE != 0 {
		C = aa
		goto h
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if ac != 0 {
		A = ac
		goto ao
	}
	goto m
ak:
	ad = n
	goto al
am:
	ae = -1
	goto an
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if an != 0 {
		b = an
		goto D
	}
	goto F
N:
	i = 1
	goto d
O:
	i = 0
	goto d
P:
	i = 0
	goto d
R:
	i = 0
	goto d
S:
	K = 1
	goto k
i:
	K = J
	goto k
V:
	J = -1
	goto i
U:
	aj = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if aj == 0 {
		goto j
	}
	H = aj
ap:
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if p|I == 0 {
		J = ai
		goto i
	}
	if p == 0 {
		goto p
	}
	if I == 0 {
		goto p
	}
	aH = Fn12625(m, I, p)
	a = m.M
	if aH != 0 {
		J = ai
		goto i
	}
p:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if ak != 0 {
		H = ak
		goto ap
	}
	goto j
W:
	al = r
	goto X
Y:
	am = -1
	goto Z
G:
	s = 1
	goto g
H:
	s = 0
	goto g
J:
	s = 0
	goto g
a:
	return 0
K:
	return -1
x:
	aL = *(*int32)(unsafe.Add(a, _consts[126]))
	c = m.T0[aL].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if c != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 0
	return -1
as:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = c
	ax = c
	goto y
aq:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	at = Fn12622(m, 8873668)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	if at != 0 {
		goto at
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aw == 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[aR].(func(*base.Module, int32))(m, aw)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
r:
	aT = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[aT].(func(*base.Module, int32))(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto ar
at:
	au = Fn12622(m, 8708488)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	if au != 0 {
		goto as
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == 0 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[aP].(func(*base.Module, int32))(m, av)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn12558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, E, q, ao, e, ap, b, aq, F, ar, as, at, au, av, G, aw int32
	var H, ax, ay, f, I, J, K, L, N, O, r, P, Q, s, R, S int32
	var t, T, U, V, W, u, v, w, x, X, Y, y, Z, aa, ab, c int32
	var ac, z, ad, az, aA, aB, aC, aD, aE, ae, A, B, af, aF, d, o int32
	var aG, aH, aI, aJ, n, ag, aK, ah, i, aL, aM, aN, aO, aP, aQ, j int32
	var aR, ai, C, g, D, aS, aT, aU, aj, aV, aW, aX, p, aY, k, ak int32
	var al, aZ, a0, am, a1, a2, a3, a4, l int32
	var an int64
	h = 0
	if l1 == h {
		l = h
		goto d
	}
	if l2 == 0 {
		l = h
		goto d
	}
	if l3 == 0 {
		l = h
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if E == 0 {
		goto n
	}
	e = E
o:
	ap = *(*int32)(unsafe.Add(a, _consts[126]))
	b = m.T0[ap].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b == 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	F = Fn12622(m, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if F == 0 {
		goto p
	}
	if l0 == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if as&2 == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+436))
	if au != 5 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	G = Fn12622(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if G != 0 {
		H = 0
		goto h
	}
	D = b
q:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aS&2 != 0 {
		goto r
	}
	aj = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, aj, aV, aW, 23, aj)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	k = D
i:
	ak = 0
	if k == ak {
		l = ak
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if al != 0 {
		goto s
	}
t:
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if am != 0 {
		goto u
	}
j:
	a3 = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[a3].(func(*base.Module, int32))(m, k)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	l = 0
d:
	return l
v:
	p = 0
	Fn12202(m, p, p, p, 23, p)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	k = g
	goto i
b:
	if l0 == 0 {
		goto v
	}
	D = g
	goto q
n:
	q = Fn12218(m, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = q
	if q == 0 {
		g = h
		goto b
	}
	e = q
	goto o
a:
	return 0
p:
	g = b
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ay = Fn12465(m, ax, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	f = 0
	if e == f {
		d = f
		goto c
	}
	if l2 == 0 {
		d = f
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I == 0 {
		d = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = base.I32_rotl(J, int32(15))
	L = J ^ 15104
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if N != 0 {
		goto w
	}
	t = L
	T = K
x:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = t * 81
	W = 7
	u = 5
	v = base.I32_rotl(V+base.I32_rotl(T+t*9, W)*u, W) * u
	w = v ^ V + base.I32_rotl(v, int32(14))
	x = w ^ v + base.I32_rotl(w, int32(26))
	X = x ^ w + base.I32_rotl(x, u)
	Y = X ^ x + base.I32_rotl(X, int32(24))
	y = I - 1
	Z = Y & y
	aa = U + Z*20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		d = f
		goto c
	}
	c = aa
	ac = ab
	z = 0
y:
	if ac != Y|-2147483648 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if az == 0 {
		goto g
	}
	if l2 != ad {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aB == 0 {
		goto k
	}
g:
	aC = Fn27948(m, ad, l2)
	a = m.M
	if aC != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aE == 0 {
		goto k
	}
f:
	ae = z + (Z + 1)
	if ae&y != 0 {
		goto z
	}
	A = U
A:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		d = f
		goto c
	}
	af = z + 1
	if uint32(af) <= uint32((ae-B)&y) {
		c = A
		ac = B
		z = af
		goto y
	}
	d = f
c:
	if d != 0 {
		n = d
		goto l
	}
	o = Fn12518(m, 8824, 8825)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if o == 0 {
		goto B
	}
	aH = Fn12222(m, e, l2, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 < aH {
		n = o
		goto l
	}
	Fn12522(m, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = b
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	H = l3
	goto h
l:
	ag = 1
	if n == 0 {
		C = ag
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = aK
C:
	i = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if i != aL {
		goto D
	}
E:
	aQ = *(*int32)(unsafe.Add(a, _consts[126]))
	j = m.T0[aQ].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if j == 0 {
		C = ag
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	C = 0
m:
	if C == 0 {
		l = b
		goto d
	}
	g = b
	goto b
w:
	O = N
	r = l2 + 1
	P = L
	Q = K
F:
	s = (P + O&255) * 9
	R = base.I32_rotl(s+Q, int32(7)) * 5
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if S != 0 {
		O = S
		r = r + 1
		P = s
		Q = R
		goto F
	}
	t = s
	T = R
	goto x
G:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = aF
	goto c
k:
	goto G
z:
	A = c + 20
	goto A
B:
	g = b
	goto b
D:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, aM, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if 0 < aO {
		ah = i
		goto C
	}
	goto E
r:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = D
	goto i
s:
	aZ = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[aZ].(func(*base.Module, int32))(m, al)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto t
u:
	a1 = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[a1].(func(*base.Module, int32))(m, am)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn12666(m *base.Module) {
	a := m.M
	var J, K, L, i, j, x, p, N, q, y, r, s, O, z, P, A int32
	var f, t, Q, R, b, S, k, T, u, B, l, d, g, C, U, D int32
	var h, E, V, F, v, W, X, Y, c, Z, n, aa, ab, ac, G, ad int32
	var ae, o, w, H, af int32
	var e, I int64
	J = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if J == 0 {
		goto f
	}
g:
	return
f:
	Fn12395(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[128]))
	if L != 0 {
		goto d
	}
	i = 9049812
	j = 0
	Fn27733(m)
	a = m.M
	x = Fn27947(m, i, 61)
	a = m.M
	if i == x {
		goto h
	}
	p = x - i
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[129]))))
	if N != 0 {
		f = j
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[130]))
	if q == 0 {
		f = j
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if y == 0 {
		f = j
		goto b
	}
	r = y
	s = q + 4
i:
	O = Fn27958(m, i, r, p)
	a = m.M
	if O == 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if A != 0 {
		r = A
		s = s + 4
		goto i
	}
	f = j
b:
	t = f
l:
	Q = *(*int32)(unsafe.Add(a, _consts[131]))
	R = *(*int32)(unsafe.Add(a, _consts[126]))
	b = m.T0[R].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 10
	if t != 0 {
		goto n
	}
	u = 8745605
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if B != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[128])) = b
d:
	af = 1
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(af)
	goto g
a:
	return
h:
	t = 0
	goto l
r:
	f = z + 1
	goto b
j:
	z = r + p
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if P == 61 {
		goto r
	}
	goto k
m:
	k = 0
	Fn12202(m, k, k, k, 20, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
n:
	u = t
	goto o
p:
	l = B
	d = u
	g = b + 60
e:
	switch l & 255 {
	case 0:
		o = d
		w = g
		goto c
	default:
	case 9, 10, 13, 32:
		goto s
	}
	D = l
	h = 0
t:
	switch D & 255 {
	case 0, 9, 10, 13, 32:
		goto u
	default:
	}
	E = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+h+E))))
	D = V
	h = h + E
	goto t
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H != 0 {
		l = H
		d = o
		g = w
		goto e
	}
	goto q
s:
	C = d + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	l = U
	d = C
	goto e
u:
	F = d + h
	v = Fn12621(m, d, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, _consts[131]))
	Y = *(*int32)(unsafe.Add(a, _consts[126]))
	c = m.T0[Y].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	ab = Fn12622(m, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	G = c
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[ad].(func(*base.Module, int32))(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = F
	w = G
	goto c
v:
	o = F
	w = g
	goto c
w:
	n = 0
	Fn12202(m, n, n, n, 20, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = g
	goto x
}
func Fn12951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	A = 8712256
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
	b = Fn12621(m, c, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto l
	}
	I = 8672045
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
	N = 8652826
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
	R = 8644431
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
	V = 8443260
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
	aa = 8672623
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
	as = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn13102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, j, k, F, l, n, G, f, o, p, q, r, H, s, t int32
	var I, u, v, w, x, y, g, z, A, B, J, c int32
	var h, C, D, E, i, e float64
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((j-58)&255) < 246 {
		c = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((k-58)&255) < 246 {
		c = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if F != 58 {
		c = d
		goto a
	}
	l = j*10 + k
	if 552 < uint32(l) {
		goto d
	}
	n = l << 9 & 15872
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = n | G&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32((o-58)&255) < 246 {
		c = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32((p-58)&255) < 246 {
		c = d
		goto a
	}
	q = o*10 + p
	if 587 < uint32(q) {
		goto e
	}
	r = q<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r | f&-1032193
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if H != 58 {
		c = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if uint32((s-58)&255) < 246 {
		c = d
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if uint32((t-58)&255) < 246 {
		c = d
		goto a
	}
	h = base.F64_convert_i32_u(s*10 + t - 528)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = h
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I != 46 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if 9 < uint32((u-48)&255) {
		c = d
		goto a
	}
	v = b + 9
	w = u
	C = h
	D = float64(1)
g:
	x = 255
	y = 48
	E = base.F64_div(D, float64(10))
	i = base.F64_add(base.F64_mul(base.F64_convert_i32_u(w&x-y), E), C)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = i
	g = v + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((z-y)&x) < 10 {
		v = g
		w = z
		C = i
		D = E
		goto g
	}
	A = g
	e = i
h:
	B = 12288
	if f&B == B {
		goto b
	}
	if base.F64_ge(e, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(e, float64(60)) != 0 {
		goto c
	}
b:
	if n != 4096 {
		goto i
	}
	if r&1032192 != 0 {
		goto j
	}
	if base.F64_eq(e, float64(0)) != 0 {
		goto c
	}
	return 2
a:
	return c
d:
	return 2
e:
	return 2
f:
	A = b + 8
	e = h
	goto h
c:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 1680 < uint32(base.I32_extend16_s(J<<3)>>4+840) {
		c = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	c = 0
	goto a
i:
	return 2
j:
	return 2
}
func Fn13144(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[126]))
	f = m.T0[R].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if f == 0 {
		goto m
	}
	r = Fn12622(m, l1)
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
	ad = Fn12526(m, ac, f)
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
	D = Fn12618(m, ak, 9293708)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if D < 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12618(m, am, l1)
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
	l = Fn12618(m, L, 9006303)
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
	p = Fn12618(m, P, 9355080)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 9347913
	c = 0
	U = Fn12213(m, c, c, c, T, c, 25, 2, 3, c, c, c, c, c, 8580213, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = -1
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9347913
	d = 0
	Y = Fn12213(m, d, d, d, X, d, 25, 2, 3, d, d, d, d, d, 8580213, e+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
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
	ai = Fn12618(m, ag, ah)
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
func Fn13145(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[126]))
	f = m.T0[R].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if f == 0 {
		goto m
	}
	r = Fn12622(m, l1)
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
	ad = Fn12526(m, ac, f)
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
	D = Fn12618(m, ak, 9293689)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if D < 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12618(m, am, l1)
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
	l = Fn12618(m, L, 9006303)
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
	p = Fn12618(m, P, 9355080)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 9347822
	c = 0
	U = Fn12213(m, c, c, c, T, c, 25, 2, 3, c, c, c, c, c, 8580213, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = -1
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9347822
	d = 0
	Y = Fn12213(m, d, d, d, X, d, 25, 2, 3, d, d, d, d, d, 8580213, e+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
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
	ai = Fn12618(m, ag, ah)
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
func Fn13279(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, z, A, b, B, h, i, C, j, p, k, q, r, s, l, t int32
	var u, v, c, D, e, d, E, w, F, n, x, G, o, H, g, I int32
	var J, K, L int32
	var y int64
	f = -2
	if l0 == 0 {
		e = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z == 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A == 0 {
		e = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		e = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != l0 {
		e = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch h - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = f
		goto a
	default:
	}
	if h == 666 {
		goto b
	}
	if h != 42 {
		e = f
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j < i {
		goto c
	}
	k = j
d:
	if k == 2 {
		goto e
	}
	q = 42
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if k == 2 {
		goto g
	}
	r = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 0
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 25496592
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = 25496572
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 25496552
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	l = s
i:
	t = b + l
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(t+152))) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(t+148))) = uint16(u)
	v = l + 8
	if v != 1144 {
		l = v
		goto i
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 0
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1172)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	e = 0
a:
	if e == 0 {
		goto j
	}
k:
	return e
c:
	p = 0 - j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	k = p
	goto d
e:
	q = 57
	goto f
g:
	r = 0
	goto h
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = *(*int32)(unsafe.Add(a, uint32(d)+44))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = E << (uint(w) % 32)
	F = *(*int32)(unsafe.Add(a, uint32(d)+76))
	n = F<<(uint(w)%32) - 2
	x = *(*int32)(unsafe.Add(a, uint32(d)+68))
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(n+x))) = uint16(G)
	if n != 0 {
		goto l
	}
m:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137]))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138]))) = o
	y = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = o
	H = *(*int32)(unsafe.Add(a, uint32(d)+132))
	g = H * 12
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[139]))))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = I
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[140]))))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = K
	L = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = L
	goto k
l:
	base.MemoryFill(m, x, int32(0), n)
	goto m
}
func Fn14026(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, F, b, o, p, q, G, H, I, J, K, L, N, O, P, r int32
	var Q, s, R, S, t, T, d, u, v, U, V, f, g, h, w, x int32
	var y, i, z, j, k, W, A, X, Y, B, Z, C, aa, ab, l, ac int32
	var ad, ae, af, n, ag, D, ah, ai, aj, ak, E, al, c int32
	e = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(e)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+420))
	if p == e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+916))
	if q == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	I = *(*int32)(unsafe.Add(a, uint32(o)+424))
	J = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, G, b+12, b+11, q, H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	switch J {
	case 0:
		goto e
	default:
	case 3:
		goto c
	}
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2452, 8642547)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 120, 235, n, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = n
b:
	m.G0 = b + 16
	return c
f:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2435, 8642547)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 786691, E, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = k
	goto b
c:
	D = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+760))
	if ai == 0 {
		c = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = 0
	c = D
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	Fn15841(m, L, 8977723, 2405)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	r = Fn15855(m, O, P, 8977723, 2406)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+908)) = r
	if r == 0 {
		goto g
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*int32)(unsafe.Add(a, uint32(l0)+912)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+904)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	v = *(*int32)(unsafe.Add(a, uint32(u)+760))
	if v != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = 0
	A = 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if X != 0 {
		c = A
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = Fn15855(m, Y, d, 8977723, 2439)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(C)+760)) = B
	if B == 0 {
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*int32)(unsafe.Add(a, uint32(C)+764)) = ad
	c = A
	goto b
a:
	return 0
g:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+912)) = s
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2409, 8642547)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 80, 786691, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = s
	goto b
h:
	U = *(*int32)(unsafe.Add(a, uint32(u)+764))
	if U != d {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = 0
	if d == f {
		j = f
		goto d
	}
	g = V
	h = v
	w = d
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x == y {
		goto l
	}
	j = x - y
d:
	if j == 0 {
		c = 1
		goto b
	}
j:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = k
	W = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if W == k {
		goto f
	}
	c = 1
	goto b
l:
	i = 1
	z = w - i
	if z != 0 {
		g = g + i
		h = h + i
		w = z
		goto k
	}
	j = f
	goto d
i:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8977723, 2442, 8642547)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = 0
	Fn13931(m, l0, 80, 786691, l, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = l
	goto b
}
func Fn14117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, h, q, g, d, y, z, A, B, i, C, e, D, E, F int32
	var G, j, H, I, J, K, k, L, N, O, P, Q, f, r, s, R int32
	var S, l, T, U, V, W, X, n, Y, t, Z, o, u, v, aa, ab int32
	var p, ac, w, c int32
	x = m.G0
	b = x - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	q = l3 & 1
	if 0 < l2 {
		goto f
	}
	v = h
g:
	if q == 0 {
		w = v
		goto d
	}
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1133, 8489485)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 13, 137, p, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = p
b:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	c = 1
	goto b
f:
	g = l2
	d = h
h:
	if g == 1 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if z != 0 {
		goto c
	}
	if q != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1107, 8489485)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, 159, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = i
	goto b
j:
	v = o
	goto g
c:
	e = 0
	D = Fn14115(m, b+8, e, e, b+6, b+7, b+12, g, -1, e, e, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if I != 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r + f
	if s < 0 {
		goto m
	}
	U = Fn14435(m, l0, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + t
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = g + d - o
	if 0 < u {
		g = u
		d = o
		goto h
	}
	goto j
i:
	w = d + 2
	goto d
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1116, 8489485)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 13, 524554, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
l:
	if base.B2i32(uint32(l4) < 5) == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	P = Fn14117(m, l0, b+12, N, O, l4+1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	c = 0
	goto b
q:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1123, 8489485)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 13, 197, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = k
	goto b
m:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1147, 8995393)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 13, 231, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = l
	goto b
n:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8986523, 1151, 8995393)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 13, 524295, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = n
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, Z+r, t, f)
	goto p
}
func Fn14679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, d, y, g, o, h, p, c, b, z, A, B, C, D, q, r int32
	var e, s, E, F, k, G, H, I, t, u, J, K, i, L, N, O int32
	var P, Q, j, R, v, w, S, T, U, V, f, W, X, Y, l, Z int32
	var n int32
	x = m.G0
	d = x - 16
	m.G0 = d
	if l5 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	g = y
i:
	if l2 == 0 {
		goto j
	}
	if l2 < 0 {
		goto c
	}
	if base.B2i32(l2 == 1)&base.B2i32(0 < l3) != 0 {
		goto c
	}
	h = 0
	p = l2 + 7
	c = int32(uint32(p) >> 3)
	b = Fn15838(m, c, 8985738, 45)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		f = h
		goto b
	}
	if l0 != 0 {
		goto k
	}
	J = Fn16293(m, g, b, c, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		f = h
		goto b
	}
d:
	i = p & 7
	if l3 < 0 {
		goto l
	}
	if l3 != 0 {
		goto m
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = int32(int64(Q) | int64(int32(1)<<(uint(i)%32)))
e:
	R = int32(int64(int32(510)<<(uint(i)%32))^int64(int32(-1))) & j
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if l4 != 0 {
		goto n
	}
o:
	U = Fn14349(m, b, c, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = base.B2i32(U != 0)
b:
	Fn15843(m, b, c, 8985738, 93)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = f
g:
	m.G0 = d + 16
	return n
h:
	g = 0
	goto i
c:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8985738, 98, 8884087)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 3, 118, l, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = l
	goto g
j:
	if l3 != -1 {
		goto c
	}
	if l4 != 0 {
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	n = 1
	goto g
a:
	return 0
k:
	A = Fn16289(m, g, b, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		f = h
		goto b
	}
	if l0 != 1 {
		goto d
	}
	C = Fn16293(m, g, d+15, 1, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		f = h
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if uint32(q) < 42 {
		goto p
	}
	if 83 < uint32(q) {
		goto q
	}
	r = 255
r:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
q:
	if c == 1 {
		goto d
	}
	e = b
	s = c - 1
s:
	E = Fn16293(m, g, d+15, 1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		f = h
		goto b
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+15)))
	if k < 0 {
		goto t
	}
	if uint32(k) <= 41 {
		goto u
	}
	if 83 < uint32(k) {
		goto f
	}
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(I)
f:
	t = 1
	u = s - t
	if u != 0 {
		e = e + t
		s = u
		goto s
	}
	goto d
p:
	r = 0
	goto r
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(G)
	goto f
u:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(H)
	goto f
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = L
	goto e
m:
	if i != 0 {
		P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		j = int32(int64(P) | int64(int32(3)<<(uint(i-1)%32)))
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	O = N | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(O)
	j = 1
	goto e
n:
	v = 1
	w = b + c - v
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	T = S | v
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(T)
	goto o
}
func Fn15516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, C, d, D, n, E, F, o, G, j, H, c, I, J, K, p int32
	var L, q, e, N, O, P, r, Q, s, R, S, T, U, t, V, u int32
	var W, X, Y, v, Z, aa, ab, ac, w, ad, ae, af, ag, k, ah, ai int32
	var aj, x, ak, y, al, am, an, z, ao, A, ap, aq, ar, as, at, au int32
	var av, B, aw, ax, l, ay, f, g, h, i, az, aA, aB int32
	b = 0
	C = m.G0
	d = C - 80
	m.G0 = d
	if l0 == b {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = D
g:
	if n == 0 {
		goto h
	}
	j = Fn15107(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 65 <= uint32(j) {
		goto i
	}
	c = Fn14072(m, 23349000, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8988456, 202, 8419936)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 6, 114, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = j
k:
	f = 0
	g = q
	h = b
	i = b
b:
	Fn15844(m, d+16, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14572(m, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15012(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = d + 80
	return i
c:
	f = c
	g = e
	h = 0
	i = b
	goto b
i:
	Fn15797(m, 9227113, 8988456, 195)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = Fn15107(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e < 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto d
	}
	R = Fn14033(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == e {
		goto d
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8988456, 216, 8419936)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 6, 123, t, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
f:
	n = 0
	goto g
h:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8988456, 191, 8419936)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 6, 131, o, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		q = 0
		goto k
	}
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8988456, 208, 8419936)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 6, 130, r, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = c
	g = j
	h = b
	i = b
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		goto m
	}
	v = 163
n:
	Z = Fn15125(m, v, d+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = Fn16069(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = Fn15034(m, l7, af, l8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al != 4 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = Fn14033(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn15512(m, l1, l2, ap, aq, as, k, e, d+16, l7, l8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		l = b
		goto e
	}
	B = 0
	aw = Fn15060(m, l0, B, d+16, B, l6)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = aw
e:
	f = c
	g = e
	h = k
	i = l
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = Fn16077(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = X
	goto n
o:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8988456, 226, 8419936)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 6, 125, w, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
p:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8988456, 232, 8419936)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 6, 125, x, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
q:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8988456, 237, 8419936)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 6, 126, z, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = b
	goto e
}
func Fn15810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, V, f, H, W, u, X, Y, Z, I, aa, J, ab, K, L, ac int32
	var v, N, ad, w, b, O, ae, g, x, h, y, j, af, ag, ah, k int32
	var P, l, n, z, ai, Q, A, o, aj, ak, al, p, B, am, an, d int32
	var C, D, E, ao, R, F, q, ap, aq, ar, r, i, s, S, as, at int32
	var au, av, aw, G, ax, ay, T, U, t, az, c int32
	_ = ax
	e = 0
	V = m.G0
	f = V - 48
	m.G0 = f
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if W == e {
		goto j
	}
	u = Fn15763(m, H)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u == 0 {
		c = e
		goto b
	}
	if 18 <= uint32(l0) {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J == 0 {
		c = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(ab == 1) == 0 {
		c = e
		goto b
	}
	K = u + l0<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	v = ac
m:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if N == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	w = ad
o:
	if w < v {
		goto p
	}
	b = v
q:
	if 0 < b {
		goto r
	}
	c = base.B2i32(b == 0)
b:
	m.G0 = f + 48
	return c
j:
	c = 1
	goto b
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8987578, 37, 8722876)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 15, 524550, I, I)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = e
	goto b
l:
	v = -1
	goto m
n:
	w = -1
	goto o
p:
	b = w
	goto q
r:
	if 10 <= uint32(b) {
		goto s
	}
	g = f
t:
	x = g
	h = e
u:
	y = *(*int32)(unsafe.Add(a, uint32(K+4)))
	j = 0
	if y == j {
		k = j
		goto c
	}
	if h < 0 {
		k = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if af <= h {
		k = j
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h<<2)))
	k = ah
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	P = h + 1
	if b != P {
		x = x + 4
		h = P
		goto u
	}
	l = b - 1
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == n {
		B = n
		goto f
	}
	if z == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = ai
w:
	if Q < b {
		B = n
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = 0
	if A == o {
		p = o
		goto d
	}
	if l < 0 {
		p = o
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if aj <= l {
		p = o
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak+l<<2)))
	p = al
d:
	B = p
f:
	am = Fn15811(m, l1, l, B)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		t = n
		goto g
	}
	d = 0
	C = g
x:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E == D {
		i = D
		goto h
	}
	if E == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	R = ao
z:
	if R <= d {
		i = D
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = 0
	if F == q {
		r = q
		goto e
	}
	if d < 0 {
		r = q
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if ap <= d {
		r = q
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+d<<2)))
	r = ar
e:
	i = r
h:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = i
	s = *(*int32)(unsafe.Add(a, uint32(C)))
	if s == 0 {
		G = i
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if S == 0 {
		G = i
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(s)+4))
	au = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2, f+44, d, as, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+44))
	G = aw
i:
	ax = Fn15811(m, l1, d, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = 1
	U = d + T
	if b != U {
		d = U
		C = C + 4
		goto x
	}
	t = T
g:
	if f == g {
		c = t
		goto b
	}
	Fn15841(m, g, 8987578, 336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = t
	goto b
B:
	c = e
	goto b
s:
	O = Fn15743(m, b, 4, 8987578, 304)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if O == 0 {
		goto B
	}
	g = O
	goto t
v:
	Q = -1
	goto w
y:
	R = -1
	goto z
A:
	t = 0
	goto g
}
func Fn16247(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn16447(m, 10305)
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
	r = Fn15838(m, 24, 8984578, 361)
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
	I = Fn16249(m, l0, b+44, c)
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
	W = Fn16457(m, d, c)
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
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8984578, 392, 8390524)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn14961(m, 55, 110, 8559845, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	f = 0
	g = e
b:
	Fn15841(m, f, 8984578, 399)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d != 0 {
		goto r
	}
s:
	Fn16460(m, d, 10308)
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
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10306
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10307
	goto i
k:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[143]))))
	q = base.B2i32(8&D != 0)
	goto l
d:
	af = Fn16251(m, l0, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 0
	g = af
	goto b
n:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8984578, 370, 8390524)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn14961(m, 55, 108, 8559832, b)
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
	R = Fn16250(m, l0, b+44, c, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto p
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8984578, 376, 8390524)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	Fn14961(m, 55, 107, 8559845, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = c
	g = e
	goto b
u:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[143]))))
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
	A = Fn15838(m, 24, 8984578, 361)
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
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[143]))))
	z = base.B2i32(8&Z != 0)
	goto y
r:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10307
	goto s
}
func Fn16392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aw, e, k, ax, ay, az, f, A, aA, aB, aC, g, L, aD, aE int32
	var aF, aG, aH, aI, aJ, l, n, N, O, P, Q, R, aK, o, p, S int32
	var T, U, V, W, aL, aM, X, aN, Y, q, aO, aP, aQ, B, C, aR int32
	var aS, aT, D, r, aU, aV, aW, E, aX, aY, s, t, Z, aa, ab, ac int32
	var ad, aZ, u, v, ae, af, ag, ah, ai, a0, w, x, aj, ak, al, am int32
	var an, a1, j, b, a2, ao, F, G, ap, a3, a4, a5, i, H, I, aq int32
	var a6, a7, a8, y, J, K, ar, a9, ba, bb, z, h, bc, bd, as, be int32
	var at, bf, bg, bh, au, bi, bj, bk, bl, av, bm, d int32
	_ = bg
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	if l3 == 0 {
		d = c
		goto a
	}
	if l1 == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = aw
s:
	if e < 2 {
		d = c
		goto a
	}
	k = 0
	if l1 == k {
		f = k
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax <= k {
		f = k
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay+0)))
	f = az
e:
	A = 0
	if l1 == A {
		g = A
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA <= 1 {
		g = A
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	g = aC
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f|L == 0 {
		d = c
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g|aD == 0 {
		d = c
		goto a
	}
	if f != 0 {
		goto t
	}
u:
	if g != 0 {
		goto v
	}
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aJ + 1
	l = 0
	if l1 == l {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n <= l {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n-1 != l {
		goto x
	}
	Q = n
	R = l
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(aK != 0) | base.B2i32(Q < 3)
g:
	o = 0
	if l1 == o {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= o {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p-1 != o {
		goto z
	}
	V = p
	W = o
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(aL != 0) | base.B2i32(V < 3)
h:
	if l2 == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = aM
C:
	if X != e {
		goto c
	}
	if l3 == 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = aN
E:
	if e != Y+1 {
		goto c
	}
	q = 0
	if l2 == q {
		B = q
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO <= q {
		B = q
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+0)))
	B = aQ
i:
	C = 0
	if l2 == C {
		D = C
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR <= 1 {
		D = C
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	D = aT
j:
	r = 0
	if l3 == r {
		E = r
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aU <= r {
		E = r
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+0)))
	E = aW
k:
	aX = Fn16383(m, l0, B, D, E)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX == 0 {
		d = c
		goto a
	}
	s = 0
	if l2 == s {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t <= s {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t-1 != s {
		goto F
	}
	ac = t
	ad = s
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = base.B2i32(aZ != 0) | base.B2i32(ac < 3)
l:
	u = 0
	if l2 == u {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= u {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v-1 != u {
		goto H
	}
	ah = v
	ai = u
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = base.B2i32(a0 != 0) | base.B2i32(ah < 3)
m:
	w = 0
	if l3 == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x <= w {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if x-1 != w {
		goto J
	}
	am = x
	an = w
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = an
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = base.B2i32(a1 != 0) | base.B2i32(am < 3)
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e == 2 {
		goto n
	}
	b = Fn16445(m, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if b != 0 {
		goto L
	}
M:
	if b != 0 {
		goto N
	}
O:
	if b == 0 {
		d = c
		goto a
	}
	ao = e - 2
P:
	F = 0
	if l1 == F {
		i = F
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G == 0 {
		i = F
		goto o
	}
	ap = G - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(a3 != 0) | base.B2i32(G < 3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+ap<<2)))
	i = a5
o:
	H = 0
	if l2 == H {
		y = H
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		y = H
		goto p
	}
	aq = I - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = base.B2i32(a6 != 0) | base.B2i32(I < 3)
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aq<<2)))
	y = a8
p:
	J = 0
	if l3 == J {
		z = J
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K == 0 {
		z = J
		goto q
	}
	ar = K - 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = base.B2i32(a9 != 0) | base.B2i32(K < 3)
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+ar<<2)))
	z = bb
q:
	if i == 0 {
		goto d
	}
	if y == 0 {
		goto d
	}
	if z == 0 {
		goto d
	}
	h = Fn15839(m, 20, 8987356, 795)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bd | 4
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(as)+16))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = be | 4
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bf | 4
	bg = Fn16457(m, b, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	au = ao - 1
	if au != 0 {
		ao = au
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	bi = Fn16403(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = j
d:
	if b != 0 {
		goto Q
	}
R:
	Fn16460(m, b, 10370)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	return 0
a:
	return d
r:
	e = -1
	goto s
t:
	Fn14337(m, L)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
		aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = aF | 4
		goto u
	}
b:
	return 0
v:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn14337(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aI | 4
	goto w
x:
	O = (n + -1) << 2
	if O != 0 {
		goto S
	}
T:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = P
	R = P - 1
	goto y
S:
	base.MemoryCopy(m, N+0, N+4, O)
	goto T
z:
	T = (p + -1) << 2
	if T != 0 {
		goto U
	}
V:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = U
	W = U - 1
	goto A
U:
	base.MemoryCopy(m, S+0, S+4, T)
	goto V
B:
	X = -1
	goto C
D:
	Y = -1
	goto E
F:
	aa = (t + -1) << 2
	if aa != 0 {
		goto W
	}
X:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = ab
	ad = ab - 1
	goto G
W:
	base.MemoryCopy(m, Z+0, Z+4, aa)
	goto X
H:
	af = (v + -1) << 2
	if af != 0 {
		goto Y
	}
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	ah = ag
	ai = ag - 1
	goto I
Y:
	base.MemoryCopy(m, ae+0, ae+4, af)
	goto Z
J:
	ak = (x + -1) << 2
	if ak != 0 {
		goto aa
	}
ab:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	am = al
	an = al - 1
	goto K
aa:
	base.MemoryCopy(m, aj+0, aj+4, ak)
	goto ab
n:
	if j != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = base.B2i32(e != 2)
	av = 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bm + av
	d = av
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10369
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10368
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10368
	goto R
ac:
	if j != 0 {
		goto ae
	}
af:
	Fn16460(m, j, 10365)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 10368
	goto af
}
func Fn16498(m *base.Module, l0 int32) int32 {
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
	s = 8665234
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
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8987163, 553, 8511484)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	Fn14961(m, 40, 107, 8567863, h)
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
	B = 8760976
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
	F = 8536161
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
	e = 8665218
	goto b
a:
	return 0
j:
	Fn16489(m, 10407, l0)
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
		w = 8536145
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
	O = 8753468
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
func Fn16612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, s, t, D, E, F, u, G, v, g, h, ad, ae, H, d, i int32
	var c, af, ag, I, k, l, J, K, n, w, L, ah, e, x, ai, aj int32
	var b, ak, o, al, am, N, an, ao, ap, O, aq, P, ar, as, p, Q int32
	var R, S, y, q, at, au, av, aw, z, ax, T, ay, az, A, U, aA int32
	var V, aB, j, W, X, Y, B, r, aC, aD, aE, aF, aG, Z, aH, aI int32
	var C, aa, ab, aJ, ac, aK, aL int32
	f = 0
	if l3 == f {
		v = f
		goto f
	}
	s = l1
	t = l2
	D = l3
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if E == F {
		goto k
	}
	v = E - F
f:
	if 0 < v {
		goto d
	}
	g = 0
	if l3 == g {
		d = g
		goto g
	}
	h = g
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	if ad != ae {
		d = h
		goto g
	}
	H = h + 1
	if l3 != H {
		h = H
		goto l
	}
	d = l3
g:
	i = -1
	if l3 == 0 {
		goto m
	}
	c = l3 - 1
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	if af != 0 {
		goto o
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
	if ag != 255 {
		goto p
	}
	I = 1
	if 2 <= c+I {
		c = c - I
		goto n
	}
	k = -1
	l = g
e:
	if d < k {
		e = i
		goto b
	}
	if l <= d {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2+d))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	n = J ^ K
	w = base.I32_rotl(n-1, int32(31))
	if 63 < uint32(w) {
		e = i
		goto b
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(w))%64)))&1 == 0 {
		e = i
		goto b
	}
	if K&n&255 != 0 {
		e = i
		goto b
	}
	L = 255
	if n&J&L != n&L {
		e = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[144]))))
	e = ah | d<<3
b:
	x = e
r:
	if 0 <= x {
		goto s
	}
	b = Fn14131(m, 23553960)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	o = Fn14131(m, 23553880)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if o == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if am != 0 {
		goto t
	}
	N = Fn14086(m, 3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ao))) = N
	if N == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = ap
u:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aq == 0 {
		goto v
	}
w:
	if l3 == 0 {
		goto x
	}
	p = l3
y:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p+(l1-1)))))
	R = base.B2i32(Q == 0)
	if Q != 0 {
		goto z
	}
	S = p - 1
	if S != 0 {
		p = S
		goto y
	}
	y = R
	q = f
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = Fn14081(m, au, l1, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	z = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = z | ay&-16 | 8
	if y == 0 {
		goto A
	}
B:
	if l3 == 0 {
		goto C
	}
	j = l3
D:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j+(l2-1)))))
	X = base.B2i32(W != 255)
	if W != 255 {
		goto E
	}
	Y = 1
	if Y < j {
		j = j - Y
		goto D
	}
	B = X
	r = z
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = Fn14081(m, aD, l2, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 0 | aH&-16 | 8
	if B != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
d:
	return 0
k:
	u = 1
	G = D - u
	if G != 0 {
		s = s + u
		t = t + u
		D = G
		goto j
	}
	v = f
	goto f
m:
	k = -1
	l = g
	goto e
o:
	k = c
	l = c + 1
	goto e
p:
	k = c
	l = c + 1
	goto e
q:
	x = d << 3
	goto r
s:
	ai = Fn16609(m, l0, l1, x, l3)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		return ai
	}
a:
	return 0
c:
	Fn14126(m, b, 23553960)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
t:
	O = o
	goto u
v:
	P = Fn14086(m, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = P
	if P == 0 {
		goto c
	}
	goto w
x:
	y = 1
	q = f
	goto h
z:
	y = R
	q = p
	goto h
A:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q-1))))
	A = -8
H:
	U = A + 1
	if az<<(uint(A+9)%32)&255 != 0 {
		A = U
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aB | (0 - U)
	goto B
C:
	B = 0
	r = z
	goto i
E:
	B = X
	r = j
	goto i
F:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+r-1))))
	C = -8
I:
	aa = C + 1
	ab = int32(base.Ui32(int32(255)) >> (uint(C+9) % 32))
	if ab&aI != ab {
		C = aa
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aK | (0 - aa)
	goto G
}
func Fn18704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, A, b, q, k, c, B, C, D, r, l, E, F, G, n, H int32
	var I, J, o, K, d, s, t, p, u, v, L, N, O, P, i, Q int32
	var w, e, x, y, R, z, S, T, U, V, W, X, f, g, h, Y int32
	var Z int32
	j = 0
	A = m.G0
	b = A - 368
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	B = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	C = Fn15374(m, l3, l2, B, b+176, b, 112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	l = 0
	if q != 0 {
		goto f
	}
	d = c
	s = j
g:
	t = d + c
	if uint32(t) <= 168 {
		goto h
	}
	w = l
i:
	f = w
	g = d
	h = 0
b:
	Fn15844(m, b+176, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15431(m, h)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		m.G0 = b + 368
		return f
	}
a:
	return 0
e:
	r = 0
	f = r
	g = r
	h = j
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l4)+72))
	F = Fn15374(m, l5, l4, E, b+176+c, b, 112-c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n != 0 {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8980018, 153, 8406633)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 220, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = l
	g = c
	h = o
	goto b
j:
	f = l
	g = c
	h = j
	goto b
m:
	d = c << 1
	s = n + 9
	goto g
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if H&1 != 0 {
		goto m
	}
	goto l
n:
	e = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if 64 < uint32(e) {
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	y = 8
	R = x<<(uint(y)%32) | int32(uint32(x&65280)>>(uint(y)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+366)) = uint16(R)
	z = 0
	S = Fn15728(m, i, b+288, e, z, z, 23684716, b+366, 2, 8719818, b+176, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto o
	}
	V = Fn15729(m, i, l1, e, b+288, e, 23684716, b+366, 2, 8483440, b, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15844(m, b+288, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	f = 1
	g = d
	h = i
	goto b
h:
	p = 0
	u = base.B2i32(c == p)
	if u == p {
		goto p
	}
q:
	if u == 0 {
		goto r
	}
s:
	if q == 0 {
		goto d
	}
	if c == p {
		goto d
	}
	base.MemoryCopy(m, b+c<<1, s, c)
d:
	v = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = Fn15730(m, L, N, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	w = v
	goto i
p:
	base.MemoryCopy(m, b, l6, c)
	goto q
r:
	base.MemoryCopy(m, c+b, l7, c)
	goto s
c:
	f = v
	g = d
	h = i
	goto b
o:
	Fn15844(m, b+288, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, s, z, e, d, k, h, i, j, l, n, G, H, I, J int32
	var A, K, B, L, v, N, O, P, b, o, p, q, f, g, C, D int32
	var Q, R, S, w, T, U, x, V, E, W, X, t, u, Y, Z, aa int32
	var ab, ac, y, ad, r int32
	c = 0
	F = m.G0
	s = F - 16
	m.G0 = s
	if l0 == c {
		goto g
	}
	if l1 == 0 {
		t = c
		u = c
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		t = c
		u = c
		goto e
	}
	e = l1
	d = z
	k = c
	h = c
	i = c
	j = c
	l = c
	n = c
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch G - 99 {
	case 0:
		goto i
	default:
		b = k
		o = h
		p = i
		q = j
		f = l
		g = n
	case 13:
		goto j
	}
b:
	C = e + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		e = C
		d = D
		k = b
		h = o
		i = p
		j = q
		l = f
		n = g
		goto h
	}
	if b == 0 {
		t = f
		u = g
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Q != 5 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = Fn15838(m, U, 8975701, 429)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	if x == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	t = f
	u = g
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = Fn17070(m, l0+16, t, u, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto o
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8975701, 463, 8530778)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 57, 524550, y, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = y
c:
	m.G0 = s + 16
	return r
g:
	r = 0
	goto c
d:
	b = k
	o = h
	p = i
	q = j
	f = l
	g = n
	goto b
f:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8964295, v, 8614285)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	Fn14961(m, 57, 252, 8908320, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	goto c
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if I != 114 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	switch J - 105 {
	case 0:
		goto p
	default:
		b = k
		o = h
		p = i
		q = j
		f = l
		g = n
		goto b
	case 6:
		goto q
	}
i:
	H = Fn27948(m, 8607484, d+1)
	a = m.M
	if H != 0 {
		goto d
	}
	if h == 0 {
		b = k
		o = e
		p = i
		q = j
		f = e
		g = n
		goto b
	}
	v = 355
	goto f
q:
	L = Fn27948(m, 8549527, d+3)
	a = m.M
	if L != 0 {
		goto d
	}
	if i == 0 {
		b = k
		o = h
		p = e
		q = j
		f = l
		g = e
		goto b
	}
	v = 385
	goto f
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if A != 118 {
		goto r
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = K
s:
	if B != 0 {
		goto d
	}
	if j == 0 {
		b = e
		o = h
		p = i
		q = e
		f = l
		g = n
		goto b
	}
	v = 374
	goto f
r:
	B = 118 - A
	goto s
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8975701, 426, 8644136)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 524550, w, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = w
	goto c
l:
	r = 0
	goto c
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, x, W, E)
	goto n
o:
	r = 1
	goto c
}
func Fn18991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, al, br, bs, am, an, ao, d, bt, bu, ap, E, q, bv, i, aq int32
	var ar, as, bw, bx, F, G, at, au, av, aw, ax, r, s, j, k, ay int32
	var az, H, t, by, l, aA, aB, aC, bz, bA, I, J, aD, aE, aF, aG int32
	var aH, u, v, n, aI, b, bB, w, e, bC, K, L, N, bD, aJ, bE int32
	var O, x, aK, aL, aM, P, aN, aO, Q, R, aP, aQ, S, T, aR, U int32
	var V, aS, W, X, aT, aU, aV, aW, aX, aY, aZ, a0, bF, Y, a1, a2 int32
	var Z, a3, aa, ab, a4, ac, ad, a5, ae, af, a6, a7, y, bG, bH, a8 int32
	var bI, a9, bJ, bK, bL, ba, bM, bN, bb, bO, c, bP, bQ, bR, bc, bS int32
	var bd, ag, z, bT, o, be, bf, bg, bU, bV, ah, ai, bh, bi, bj, bk int32
	var bl, A, B, bW, bX, bm, bY, bZ, C, b0, f, b1, b2, b3, b4, bn int32
	var b5, b6, b7, b8, aj, b9, ca, bo, cb, ak, cc, cd, ce, bp, cf, cg int32
	var bq, ch, g, ci, cj, h, D int32
	_, _ = bu, bS
	p = 0
	if l1&131 == p {
		goto s
	}
	al = 3
	if l1&al == al {
		goto t
	}
	am = 1
	if l1&am != 0 {
		goto u
	}
	if l1&2 == 0 {
		D = am
		goto g
	}
v:
	b = 0
	bB = m.G0
	w = bB - 16
	m.G0 = w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == b {
		h = b
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bC == 0 {
		h = b
		goto b
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = L - 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bD&4 != 0 {
		goto w
	}
	if L == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(bF+N<<2)))
	a1 = 0
	a2 = 16
	Z = int32(uint32(Y) >> (uint(a2) % 32))
	if Z != 0 {
		goto y
	}
	a3 = a1
z:
	if Z != 0 {
		goto A
	}
	aa = Y
B:
	ab = int32(uint32(aa) >> 8)
	if ab != 0 {
		goto C
	}
	a4 = 0
D:
	if ab != 0 {
		goto E
	}
	ac = aa
F:
	ad = int32(uint32(ac) >> 4)
	if ad != 0 {
		goto G
	}
	a5 = 0
H:
	if ad != 0 {
		goto I
	}
	ae = ac
J:
	af = int32(uint32(ae) >> 2)
	if af != 0 {
		goto K
	}
	a6 = 0
L:
	if af != 0 {
		goto M
	}
	a7 = ae
N:
	y = N<<5 | base.B2i32(Y != a1) | a3 | a4 | a5 | a6 + base.B2i32(1 < uint32(a7))
l:
	if 16385 <= y {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if bJ <= 0 {
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(a9)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ba = bL & 1
Q:
	if ba == 0 {
		goto R
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bP <= 0 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bc = bR & 1
T:
	if bc != 0 {
		goto U
	}
V:
	Fn14959(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn14960(m, 8981678, 314, 8968763)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bm = 0
	Fn14961(m, 4, 178, bm, bm)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	h = b
b:
	m.G0 = w + 16
	D = h
g:
	return D
s:
	return 1
t:
	br = Fn16365(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		return base.B2i32(0 < br)
	}
a:
	return 0
u:
	an = l1 & 2
	ao = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == ao {
		n = p
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bt == 0 {
		n = p
		goto h
	}
	bu = 23344248
	if d == 0 {
		goto W
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != 0 {
		goto X
	}
	q = 1
Y:
	bv = *(*int32)(unsafe.Add(a, _consts[145]))
	if E != bv {
		r = q
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, _consts[146]))
	if aq < i {
		r = q
		goto d
	}
	if E != 0 {
		goto Z
	}
	ar = -1
aa:
	if i < aq {
		goto m
	}
	if i <= 0 {
		goto ab
	}
	as = i<<2 - 4
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, _consts[147]))
	F = as + bw
	G = bx + as
	at = i + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(av) < uint32(au) {
		r = q
		goto d
	}
	if uint32(au) < uint32(av) {
		goto m
	}
	aw = 4
	ax = at - 1
	if 2 <= ax {
		F = F - aw
		G = G - aw
		at = ax
		goto ac
	}
	s = 0
i:
	if s < 0 {
		n = p
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto ad
	}
	ay = 0
ae:
	if ay == 0 {
		goto af
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto ag
	}
	t = 1
ah:
	by = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != by {
		u = t
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aA < l {
		u = t
		goto e
	}
	if H != 0 {
		goto ai
	}
	aB = -1
aj:
	if l < aA {
		goto n
	}
	if l <= 0 {
		goto ak
	}
	aC = l<<2 - 4
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	I = aC + bz
	J = bA + aC
	aD = l + 1
al:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(aF) < uint32(aE) {
		u = t
		goto e
	}
	if uint32(aE) < uint32(aF) {
		goto n
	}
	aG = 4
	aH = aD - 1
	if 2 <= aH {
		I = I - aG
		J = J - aG
		aD = aH
		goto al
	}
	v = 0
j:
	n = int32(uint32(v) >> 31)
h:
	aI = base.B2i32(an == ao) & n
	if an == 0 {
		D = aI
		goto g
	}
	if n != 0 {
		goto v
	}
	D = aI
	goto g
W:
	if d != 0 {
		goto am
	}
	ap = 1
an:
	s = ap
	goto i
am:
	ap = -1
	goto an
X:
	q = -1
	goto Y
d:
	s = r
	goto i
Z:
	ar = 1
	goto aa
m:
	r = ar
	goto d
ab:
	s = 0
	goto i
ad:
	ay = j
	goto ae
af:
	if j != 0 {
		goto ao
	}
	az = base.B2i32(k != 0)
ap:
	v = az
	goto j
ao:
	az = -1
	goto ap
ag:
	t = -1
	goto ah
e:
	v = u
	goto j
ai:
	aB = 1
	goto aj
n:
	u = aB
	goto e
ak:
	v = 0
	goto j
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < aJ {
		goto aq
	}
	aZ = K
ar:
	if L != 0 {
		goto as
	}
	a0 = 0
at:
	y = a0
	goto l
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	O = bE
	x = N
	aK = K
	aL = aJ
	aM = K
au:
	if x != 0 {
		goto av
	}
	P = -1
aw:
	aN = 0
	aO = 16
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	R = int32(uint32(Q) >> (uint(aO) % 32))
	if R != 0 {
		goto ax
	}
	aP = aN
ay:
	aQ = 0
	if R != 0 {
		goto az
	}
	S = Q
aA:
	T = int32(uint32(S) >> 8)
	if T != 0 {
		goto aB
	}
	aR = aQ
aC:
	if T != 0 {
		goto aD
	}
	U = S
aE:
	V = int32(uint32(U) >> 4)
	if V != 0 {
		goto aF
	}
	aS = 0
aG:
	if V != 0 {
		goto aH
	}
	W = U
aI:
	X = int32(uint32(W) >> 2)
	if X != 0 {
		goto aJ
	}
	aT = 0
aK:
	if X != 0 {
		goto aL
	}
	aU = W
aM:
	if x != 0 {
		goto aN
	}
	aV = aP | base.B2i32(Q != aQ) | aR | aS | aT + base.B2i32(1 < uint32(aU))
aO:
	aW = (P^-1)&32 + aK + aV
	aX = 1
	aY = aL - aX
	if aY != 0 {
		O = O + 4
		x = x - aX
		aK = aW
		aL = aY
		aM = P
		goto au
	}
	aZ = aW
	goto ar
av:
	P = aM
	goto aw
ax:
	aP = aO
	goto ay
az:
	S = R
	goto aA
aB:
	aR = 8
	goto aC
aD:
	U = T
	goto aE
aF:
	aS = 4
	goto aG
aH:
	W = V
	goto aI
aJ:
	aT = 2
	goto aK
aL:
	aU = X
	goto aM
aN:
	aV = aN
	goto aO
as:
	a0 = aZ
	goto at
x:
	y = 0
	goto l
y:
	a3 = a2
	goto z
A:
	aa = Z
	goto B
C:
	a4 = 8
	goto D
E:
	ac = ab
	goto F
G:
	a5 = 4
	goto H
I:
	ae = ad
	goto J
K:
	a6 = 2
	goto L
M:
	a7 = af
	goto N
O:
	Fn14959(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn14960(m, 8981678, 294, 8968763)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	a8 = 0
	Fn14961(m, 4, 105, a8, a8)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	h = b
	goto b
P:
	ba = 0
	goto Q
R:
	Fn14959(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn14960(m, 8981678, 309, 8968763)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bb = 0
	Fn14961(m, 4, 174, bb, bb)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	h = b
	goto b
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = Fn14312(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	f = Fn14340(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if C == 0 {
		g = b
		goto c
	}
	if f == 0 {
		g = b
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b3 = Fn14397(m, f, b2, 23376780, C)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto aQ
	}
o:
	Fn14959(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn14960(m, 8981678, 329, 8968763)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	bo = 0
	Fn14961(m, 4, 174, bo, bo)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = b
c:
	Fn14339(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn14316(m, C)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	h = g
	goto b
S:
	bc = 0
	goto T
U:
	bS = 23344248
	if c == 0 {
		goto aR
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != 0 {
		goto aS
	}
	z = 1
aT:
	bT = *(*int32)(unsafe.Add(a, _consts[145]))
	if ag != bT {
		A = z
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, _consts[146]))
	if be < o {
		A = z
		goto f
	}
	if ag != 0 {
		goto aU
	}
	bf = -1
aV:
	if o < be {
		goto p
	}
	if o <= 0 {
		goto aW
	}
	bg = o<<2 - 4
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, _consts[147]))
	ah = bg + bU
	ai = bV + bg
	bh = o + 1
aX:
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(bj) < uint32(bi) {
		A = z
		goto f
	}
	if uint32(bi) < uint32(bj) {
		goto p
	}
	bk = 4
	bl = bh - 1
	if 2 <= bl {
		ah = ah - bk
		ai = ai - bk
		bh = bl
		goto aX
	}
	B = 0
k:
	if 0 < B {
		goto aP
	}
	goto V
aR:
	if c != 0 {
		goto aY
	}
	bd = 1
aZ:
	B = bd
	goto k
aY:
	bd = -1
	goto aZ
aS:
	z = -1
	goto aT
f:
	B = A
	goto k
aU:
	bf = 1
	goto aV
p:
	A = bf
	goto f
aW:
	B = 0
	goto k
a0:
	ak = 1
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cd = Fn15159(m, cc, 5, C, 0, ak, w+12)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 1 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bp == 2 {
		g = ak
		goto c
	}
	if 511 < y {
		goto q
	}
	if bp == 1 {
		g = ak
		goto c
	}
q:
	Fn14959(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn14960(m, 8981678, 340, 8968763)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	bq = 0
	Fn14961(m, 4, 174, bq, bq)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	g = 0
	goto c
aQ:
	bn = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b5 != 1 {
		aj = bn
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != 1 {
		aj = bn
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = base.B2i32(b8 == 0)
r:
	if aj != 0 {
		goto a0
	}
	goto o
	goto o
}
func Fn19227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, E, w, z, d, b, i, j, k, l, n, o, p, q, F, G int32
	var H, I, J, A, B, K, y, L, x, N, O, P, r, s, t, u int32
	var e, f, g, h, C, D, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, v int32
	c = 0
	E = m.G0
	w = E - 16
	m.G0 = w
	if l0 == c {
		v = c
		goto b
	}
	if l1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto e
	}
	d = l1
	b = z
	i = c
	j = c
	k = c
	l = c
	n = c
	o = c
	p = c
	q = c
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch F - 103 {
	case 0:
		goto j
	default:
		r = i
		s = j
		t = k
		u = l
		e = n
		f = o
		g = p
		h = q
	case 6:
		goto k
	case 12:
		goto l
	}
c:
	C = d + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		d = C
		b = D
		i = r
		j = s
		k = t
		l = u
		n = e
		o = f
		p = g
		q = h
		goto i
	}
	if g == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn15909(m, g, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto g
	}
	v = 0
b:
	m.G0 = w + 16
	return v
e:
	v = 1
	goto b
d:
	r = i
	s = j
	t = k
	u = l
	e = n
	f = o
	g = p
	h = q
	goto c
f:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8965942, x, 8613171)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	Fn14961(m, 57, 252, 8908320, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	goto b
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if I != 116 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch J - 97 {
	case 0:
		goto m
	default:
		r = i
		s = j
		t = k
		u = l
		e = n
		f = o
		g = p
		h = q
		goto c
	case 17:
		goto n
	}
k:
	H = Fn27948(m, 8443726, b+1)
	a = m.M
	if H != 0 {
		goto d
	}
	if j == 0 {
		r = i
		s = d
		t = k
		u = l
		e = n
		f = d
		g = p
		h = q
		goto c
	}
	x = 78
	goto f
j:
	G = Fn27948(m, 8789406, b+1)
	a = m.M
	if G != 0 {
		goto d
	}
	if k == 0 {
		r = i
		s = j
		t = d
		u = l
		e = d
		f = o
		g = p
		h = q
		goto c
	}
	x = 67
	goto f
n:
	L = Fn27948(m, 8737316, b+3)
	a = m.M
	if L != 0 {
		goto d
	}
	if l == 0 {
		r = i
		s = j
		t = k
		u = d
		e = n
		f = o
		g = p
		h = d
		goto c
	}
	x = 108
	goto f
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if A != 116 {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B != 101 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	y = K
h:
	if y != 0 {
		goto d
	}
	if i == 0 {
		r = d
		s = j
		t = k
		u = l
		e = n
		f = o
		g = d
		h = q
		goto c
	}
	x = 97
	goto f
o:
	y = 116 - A
	goto h
p:
	y = 101 - B
	goto h
a:
	return 0
g:
	if h == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = Fn15914(m, h, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		v = 0
		goto b
	}
q:
	if f == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = Fn15914(m, f, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		v = 0
		goto b
	}
r:
	if e == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = Fn15914(m, e, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto e
	}
	v = 0
	goto b
}
func Fn19316(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = Fn15914(m, g, T)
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
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn14960(m, 8966085, t, 8613756)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	Fn14961(m, 57, 252, 8908320, s)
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
	N = Fn27948(m, 8808750, b+1)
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
	F = Fn27948(m, 8893004, b+1)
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
	L = Fn27948(m, 8773817, b+7)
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
	R = Fn15929(m, f, A, z)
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
	Y = Fn15927(m, e, C)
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
	ab = Fn15914(m, d, aa)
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
	W = Fn15109(m, B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	C = W
	goto u
}
func Fn19549(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn15926(m, e, d+12, 255, C)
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
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8966186, x, 8612347)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	Fn14961(m, 57, 252, 8908320, d)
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
	L = Fn27948(m, 8400488, i+1)
	a = m.M
	if L == 0 {
		goto o
	}
	goto f
m:
	K = Fn27948(m, 8761915, i+1)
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
	J = Fn27948(m, 8967912, i+1)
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
	I = Fn27948(m, 8754946, i+1)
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
	U = Fn15926(m, h, d+8, E, y)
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
	X = Fn15907(m, f, l0+308)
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
	Z = Fn15907(m, g, l0+304)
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
func Fn19692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, c, p, R, S, q, T, r, U, s, V, t, W, u, X, v int32
	var Y, w, Z, x, aa, y, ab, z, ac, A, ad, B, ae, C, af, D int32
	var g, h, i, j, k, l, n, o, b, d, e, f, E, F, G, H int32
	var I, J, K, L, N, O, P int32
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = 8
	p = Q << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p | R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	q = S << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	r = q | T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	s = U << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	t = s | V
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	u = W << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	v = u | X
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = v
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	w = Y << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = w
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	x = w | Z
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = x
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	y = aa << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = y
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	z = y | ab
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = z
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	A = ac << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	B = A | ad
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = B
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	C = ae << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = C
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	D = C | af
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D
	g = -160
	h = t
	i = v
	j = r
	k = x
	l = z
	n = B
	o = D
	for {
		b = l1 + g
		d = 9
		e = 7
		f = 65535
		E = (n<<(uint(d)%32) | int32(uint32(o)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+212))) = E
		F = (l<<(uint(d)%32) | int32(uint32(n)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+208))) = F
		G = (k<<(uint(d)%32) | int32(uint32(l)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+204))) = G
		H = (i<<(uint(d)%32) | int32(uint32(k)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+200))) = H
		I = (h<<(uint(d)%32) | int32(uint32(i)>>(uint(e)%32))) & f
		*(*int32)(unsafe.Add(a, uint32(b+196))) = I
		*(*int32)(unsafe.Add(a, uint32(b+192))) = (j<<(uint(d)%32) | int32(uint32(h)>>(uint(e)%32))) & f
		if g != 0 {
			J = *(*int32)(unsafe.Add(a, uint32(b+160)))
			K = 9
			L = 7
			N = 65535
			O = (J<<(uint(K)%32) | int32(uint32(j)>>(uint(L)%32))) & N
			*(*int32)(unsafe.Add(a, uint32(b+220))) = O
			P = (o<<(uint(K)%32) | int32(uint32(J)>>(uint(L)%32))) & N
			*(*int32)(unsafe.Add(a, uint32(b+216))) = P
			g = g + 32
			h = H
			i = G
			j = I
			k = F
			l = E
			n = P
			o = O
			continue
		}
		break
		break
	}
	return
}
func Fn19818(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, _consts[149]))
	Q = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	R = *(*int64)(unsafe.Add(a, _consts[150]))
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
	d = 23760139
	e = 11
c:
	B = Fn18672(m, l0)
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
		f = 23760240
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
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8972918, 308, 8531366)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 4, 150, n, n)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
p:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972918, 312, 8531366)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 4, 139, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
v:
	d = 23760225
	e = 15
	goto c
u:
	d = 23760210
	e = 15
	goto c
s:
	d = 23760195
	e = 15
	goto c
r:
	d = 23760180
	e = 15
	goto c
q:
	d = 23760165
	e = 15
	goto c
t:
	d = 23760150
	e = 15
	goto c
w:
	D = Fn18670(m, l0, 2, h)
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
	L = Fn18673(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = base.B2i32(L != 0)
	goto b
d:
	H = Fn18667(m, l0, 1, f, 28)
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
	f = 23760400
	goto d
F:
	f = 23760368
	goto d
E:
	f = 23760336
	goto d
D:
	f = 23760304
	goto d
C:
	f = 23760272
	goto d
A:
	i = 64
	goto B
H:
	J = Fn18667(m, l0, 0, d, e)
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
func Fn20250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, A, c, n, o, p, q, B, r, s, t, C, d, e int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, u, V, W, X, Y, f, v, Z, b, w, x, aa, h int32
	var y, g, i, z int64
	_, _ = P, R
	j = l2
	k = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if 0 < l1 {
		goto e
	}
	c = l
f:
	n = j<<3 + 96
	y = base.I64_extend_i32_u(n)
	if k != 0 {
		goto g
	}
	g = y + 200
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p = l1 << 2
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	if q != 0 {
		goto i
	}
	s = o
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g <= base.I64_extend_i32_s(t) {
		goto k
	}
	if t <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(D) <= uint32(d) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(E) <= uint32(d) {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(d) < uint32(G) {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = d
a:
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u != 0 {
		goto m
	}
	X = Fn19863(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	f = X
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	if f == 0 {
		goto o
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(g)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = f
	w = Z
p:
	x = 2
	*(*int32)(unsafe.Add(a, uint32(w+l1<<(uint(x)%32)))) = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + j<<(uint(x)%32) + 84
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	if k == 0 {
		goto q
	}
r:
	return b
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = l + (A-l1)*40
	goto f
g:
	g = y
	goto h
i:
	Fn20225(m, l0, q)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		*(*int32)(unsafe.Add(a, uint32(r+p))) = 0
		s = r
		goto j
	}
b:
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b = C
	w = s
	goto p
c:
	if d == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[151]))
	if K != 0 {
		goto s
	}
t:
	T = *(*int32)(unsafe.Add(a, _consts[152]))
	m.T0[T].(func(*base.Module, int32))(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if I == 0 {
		goto c
	}
	Fn19856(m, e, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
l:
	F = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
	goto a
s:
	L = *(*int32)(unsafe.Add(a, _consts[153]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = 25702016
	Q = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = Q - N
	R = 25702052
	S = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = S - 1
	goto t
m:
	V = Fn19876(m, u, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	f = V
	goto n
o:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	return v
q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = aa + n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	goto r
}
func Fn20397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, K, e, g, x, y, L, p, z, N, A, q, r, s, d int32
	var h, k, t, B, u, i, j, O, P, Q, R, C, S, T, l, v int32
	var D, E, w, F, G, H, I, n, c, U, o, V, W, X, Y, Z int32
	var aa, ab, ac, J, ad int32
	b = l2
	f = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if K == f {
		goto f
	}
	J = f
g:
	return J
h:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(ad)
	return 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = e + l1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(x) < 192 {
		p = 0
		goto c
	}
	y = int32(uint32(x)>>4) - 12
	if 2 < uint32(y) {
		p = -8
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[156])))
	p = L
c:
	if uint32(b) < 12 {
		q = f
		r = f
		s = 0
		goto d
	}
	if uint32(b) < 256 {
		goto i
	}
	N = base.B2i32(uint32(b) < 65536)
	if uint32(b) < 65536 {
		goto j
	}
	A = 4
k:
	q = f
	r = N
	s = A
d:
	d = p + s
	if d != 0 {
		goto l
	}
	c = g
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	o = U & 15
	if uint32(b) <= 11 {
		goto n
	}
	if q != 0 {
		goto o
	}
	if r != 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(b)
	Z = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(Z)
	aa = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aa)
	ab = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ab)
	ac = o | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ac)
	J = d
	goto g
i:
	z = 1
	q = z
	r = f
	s = z
	goto d
j:
	A = 2
	goto k
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = h + d
	if 0 < d {
		goto q
	}
	H = d + (l1 ^ -1) + h
	if H == 0 {
		n = g
		goto a
	}
	I = 1
	base.MemoryCopy(m, g+I, g-d+I, H)
	n = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	c = n
	goto m
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(k) {
		goto r
	}
	D = e
	E = h
s:
	w = l1 + D
	F = E + (l1 ^ -1)
	if F == 0 {
		n = w
		goto a
	}
	G = w + 1
	base.MemoryCopy(m, G+d, G, F)
	n = w
	goto a
r:
	B = 100
	if t != 0 {
		goto t
	}
	u = B
u:
	if uint32(u) < uint32(k) {
		goto v
	}
	i = u
w:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(j)+356))
	if uint32(O) <= uint32(e) {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+348))
	if uint32(P) <= uint32(e) {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+352))
	if uint32(e) < uint32(Q) {
		goto b
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(j)+310)))
	if uint32(i) <= uint32(R) {
		l = e
		v = h
		goto e
	}
b:
	C = Fn19877(m, j, e, base.I64_extend_i32_u(i))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto y
	}
	if C == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = C
	v = T
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	D = l
	E = v
	goto s
t:
	u = t << 1
	goto u
v:
	i = k + B
	goto w
x:
	if 129 <= uint32(i) {
		goto b
	}
	l = e
	v = h
	goto e
y:
	return 0
n:
	V = o | b<<4
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	return d
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b)
	W = o | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(W)
	return d
p:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b)
	X = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(X)
	Y = o | 208
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	return d
}
func Fn20545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, k, l, g, n, e, o, p, q, r, s, t, u, b, v int32
	var h, j, w, x, y, z, A, B, C, D, f int32
	var d, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U int64
	_ = o
	i = m.G0
	c = i + -64
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k == 44 {
		f = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14119
	e = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	o = Fn20461(m, i+-56, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if q == 0 {
		f = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r&536870913 == 536870912 {
		f = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if s != 0 {
		f = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	b = Fn19876(m, u, 52)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if b == 0 {
		f = e
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	w = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(w)
	x = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	y = *(*int32)(unsafe.Add(a, uint32(g)+28))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	G = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = h
	P = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn20455(m, A, y, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = B
	f = e
a:
	m.G0 = c - -64
	return f
b:
	return 0
}
func Fn20814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	N = Fn19861(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	x = base.I64_extend_i32_s(l3)
	j = Fn19863(m, x*base.I64_extend_i32_s(l1-1)+w+1)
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
	Fn20004(m, l0, j, q, 14029, 16)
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
	K = Fn19987(m, g, 1)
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
	Fn19997(m, l0)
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
	U = Fn19987(m, b, 1)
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
	Y = Fn19870(m, d, 1)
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
func Fn20949(m *base.Module, l0 int32) {
	a := m.M
	var s, t, c, u, d, j, e, v, k, l, f, w, n, b, x, y int32
	var g, o, p, z, A, B, C, D, E, q, F, G, r, H, h, I int32
	var J, K, L, N, O, P, Q, R, S, i, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	_, _, _, _, _, _, _ = v, N, P, X, Z, ah, aj
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = int32(uint32(d) >> 1)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto d
	}
	k = j
e:
	if uint32(e) < uint32(d) {
		goto f
	}
	l = j - 1
g:
	f = k
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = w + f<<2
i:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b != 0 {
		goto j
	}
	if f == l {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = base.I32_rem_u_s(f+1, B)
	f = C
	goto h
c:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	an = m.G0
	m.G0 = an + 32
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = D - E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = F - G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q - r + 10
	Fn20951(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, _consts[151]))
	if ad != 0 {
		goto p
	}
q:
	al = *(*int32)(unsafe.Add(a, _consts[152]))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto k
d:
	k = 0
	goto e
f:
	l = e
	goto g
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y - 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto r
	}
s:
	Fn20954(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
r:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = z - 1
	goto s
a:
	return
l:
	I = *(*int32)(unsafe.Add(a, _consts[151]))
	if I != 0 {
		goto t
	}
u:
	R = *(*int32)(unsafe.Add(a, _consts[152]))
	m.T0[R].(func(*base.Module, int32))(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
t:
	J = *(*int32)(unsafe.Add(a, _consts[153]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25702016
	O = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = O - K
	P = 25702052
	Q = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = Q - 1
	goto u
n:
	T = *(*int32)(unsafe.Add(a, _consts[151]))
	if T != 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, _consts[152]))
	m.T0[ab].(func(*base.Module, int32))(m, i)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto o
v:
	U = *(*int32)(unsafe.Add(a, _consts[153]))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 25702016
	Y = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = Y - V
	Z = 25702052
	aa = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = aa - 1
	goto w
p:
	ae = *(*int32)(unsafe.Add(a, _consts[153]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25702016
	ai = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, _consts[154])) = ai - af
	aj = 25702052
	ak = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = ak - 1
	goto q
}
func Fn21075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	G = Fn19861(m)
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
	d = Fn19863(m, base.I64_extend_i32_u(p))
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
	T = Fn19861(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto u
	}
	l = Fn19863(m, base.I64_extend_i32_s(h)+1)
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
	Y = Fn27955(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y
	goto r
f:
	B = 7
	P = Fn19861(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = B
		goto b
	}
	b = Fn19865(m, f, base.I64_extend_i32_u(k*24+236))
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
	L = Fn27955(m, q)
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
	S = Fn27955(m, l2)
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
func Fn21733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, f, g, R, S, T, U, l, V, W, X, Y, Z, n int32
	var aa, c, ab, o, p, q, r, s, t, h, ac, u, ad, v, ae, af int32
	var ag, ah, ai, w, d, aj, ak, al, am, x, y, z, A, B, C, D int32
	var i, E, F, j, G, an, H, ao, ap, aq, ar, as, I, at, au, av int32
	var aw, J, e int32
	var K, L, k, N, ax, O, ay int64
	_, _ = X, aq
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(Q)+216))
	g = l1 + 48
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if R == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 251 < uint32((T-52)&255) {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if U&8 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if l != 0 {
		goto k
	}
l:
	Fn21450(m, l0, 8489217, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
e:
	X = Fn21730(m, l0, b+16, b+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	e = 10
c:
	m.G0 = b + 32
	return e
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if Z == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ad&8 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto o
	}
p:
	Fn21450(m, l0, 8673099, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(ag) < 4 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	d = ah + w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if uint32(ai-w) < 4 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 9 < uint32((aj-48)&255) {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((ak-48)&255) {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if 9 < uint32((al-48)&255) {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if am != 32 {
		goto a
	}
	x = b + 28
	y = b + 16
	L = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = L
	z = 8
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((B-58)&255) < 246 {
		j = z
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[157]))))
	if C == 0 {
		j = z
		goto g
	}
	D = C
	i = A + 1
	k = L
q:
	N = base.I64_extend_i32_u(D) & 15
	ax = base.I64_div_s(999-N, int64(10))
	if ax < k {
		goto r
	}
	O = k*10 + N
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((E-58)&255) < 246 {
		goto s
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[157]))))
	if F != 0 {
		D = F
		i = i + 1
		k = O
		goto q
	}
s:
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int64)(unsafe.Add(a, uint32(y))) = O
	j = 0
g:
	G = j
t:
	if G != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if ay != 226 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if an&8 == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if H != 0 {
		goto u
	}
v:
	Fn21450(m, l0, 8392230, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
h:
	e = 0
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if V <= 0 {
		goto e
	}
	goto l
b:
	return 0
m:
	n = -1
	K = 0
	aa = m.G0
	c = aa - 32
	m.G0 = c
	if f&n == n {
		goto w
	}
	if f == -1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 513
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	o = 1
y:
	p = Fn21789(m, c, o, K)
	a = m.M
	if p <= 0 {
		h = p
		goto i
	}
	if f == -1 {
		goto z
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	r = base.B2i32(q&12289 != 0)
	if q&16896 != 0 {
		goto A
	}
	s = r
B:
	t = s
C:
	h = t
i:
	m.G0 = c + 32
	if h == -1 {
		goto D
	}
	u = 0
	if h&1 == u {
		e = u
		goto c
	}
	goto n
w:
	ab = Fn22137(m, K)
	a = m.M
	h = ab
	goto i
x:
	o = 0
	goto y
z:
	t = 0
	goto C
A:
	s = r | 4
	goto B
D:
	Fn21447(m, l0, 8489272, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	e = 10
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ae <= 0 {
		goto f
	}
	goto p
a:
	aq = Fn21730(m, l0, b+16, b+28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if as&8 == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if I != 0 {
		goto E
	}
F:
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	Fn21450(m, l0, 8948986, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 399 < aw {
		goto G
	}
	J = 8
H:
	e = J
	goto c
r:
	G = 7
	goto t
u:
	ao = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ao <= 0 {
		goto h
	}
	goto v
E:
	at = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if at <= 0 {
		goto j
	}
	goto F
G:
	J = 10
	goto H
}
func Fn21782(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, b, K, j, L, N, O, P, Q, k, l, e, R, S, T, n int32
	var o, c, p, U, d, h, q, i, r, V, s, t, W, X, u, Y int32
	var Z, aa, v, ab, ac, ad, w, ae, af, x, ag, y, z, f, ah, A int32
	var B, ai, aj, C, D, g, ak, E, F, al, am, G int32
	var H, I, an int64
	_, _ = ai, al
	J = m.G0
	b = J - 32
	m.G0 = b
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	j = K | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(j)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	N = L & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 10 <= uint32(O) {
		goto d
	}
	k = j
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if l != 0 {
		goto f
	}
g:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if o&512 != 0 {
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if I != 0 {
		goto i
	}
	if o&8 != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ad&8 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if w != 0 {
		goto j
	}
k:
	an = Fn21837(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if an == 0 {
		goto l
	}
	x = 8818721
m:
	Fn21450(m, l0, x, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if z != 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if D != 0 {
		goto p
	}
q:
	m.G0 = b + 32
	return 0
d:
	Fn21702(m, l0, 9)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
		k = Q
		goto e
	}
b:
	return 0
f:
	e = l
r:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+36))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, l0, e, int32(uint32(k)>>9)&1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		e = n
		goto r
	}
	goto g
h:
	c = l0 + 212
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	s = V & 134217728
	H = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if H != 0 {
		goto u
	}
	if s == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if u != 0 {
		goto v
	}
w:
	Fn21450(m, l0, 8936843, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = p
	i = U
	d = h
	q = i
x:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if r != 0 {
		h = r
		i = d
		d = h
		q = i
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto t
u:
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn21450(m, l0, 8541015, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
y:
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if W <= 0 {
		goto a
	}
	goto z
v:
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if Y <= 0 {
		goto a
	}
	goto w
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aa&8 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn21450(m, l0, 8541159, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
A:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ab <= 0 {
		goto a
	}
	goto B
j:
	ae = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ae <= 0 {
		goto a
	}
	goto k
l:
	x = 8770399
	goto m
n:
	f = z
C:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	if A != 14560 {
		goto D
	}
E:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C != 0 {
		f = C
		goto C
	}
	goto o
D:
	B = 0
	ai = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, l0, 8, B, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto E
p:
	g = D
F:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if E != 14560 {
		goto G
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G != 0 {
		g = G
		goto F
	}
	goto q
G:
	F = 0
	al = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, l0, 8, F, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn21929(m *base.Module, l0 int32) {
	a := m.M
	var b, j, k, l, n, o, p, e, g, h, q, r, s, f, i, t int32
	var u, c, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var d int64
	b = l0 + 780
	Fn21919(m, b, 46)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn21919(m, b, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn21919(m, b, 51)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn21919(m, b, 49)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn21919(m, b, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = 0
	g = p
	h = -1
c:
	q = *(*int32)(unsafe.Add(a, uint32(e+g)))
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f+e))) = 0
	i = h + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[159]))))
	if uint32(i) < uint32(u) {
		e = e + 4
		g = f
		h = i
		goto c
	}
	c = l0 + 792
	if c != f {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	x = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 824
	y = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	z = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	C = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[C].(func(*base.Module, int32))(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+844)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+848))
	F = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+848)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	I = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+852)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	L = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[L].(func(*base.Module, int32))(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	P = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+860)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	S = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	V = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+868)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	Y = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[Y].(func(*base.Module, int32))(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+872)) = 0
	Fn21462(m, l0+1932)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn21462(m, l0+1920)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	Fn21571(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	af = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	Fn21869(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+2020)) = 0
		return
	}
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, y, b, n, z, A, o, p, B, C, D, E, k, F, G, g int32
	var H, f, I, q, r, J, s, K, L, t, N, O, u, h, P, v int32
	var e, Q, R, S, w, T, U, i, V, W, x, l, X, Y, Z, aa int32
	var ab, j, ac, c int32
	_, _, _ = z, B, Z
	d = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch n {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
	o = 1
	p = n - o
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = p
	if p != o {
		goto d
	}
	B = Fn22194(m, l0, l2, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn22175(m, l0, 8842927)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 32
	return c
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(E) < uint32(l2) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if k != 0 {
		goto h
	}
i:
	g = Fn22183(m, l0, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	if l2 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = g
	f = g
l:
	Fn22187(m, l0, f, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	r = 768
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if J&32 != 0 {
		goto m
	}
	s = base.B2i32(q&2048 == 0)
n:
	if s == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	L = Fn13275(m, K, f, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = L
f:
	t = 0
	N = Fn22194(m, l0, t, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		c = d
		goto b
	}
	u = 8876631
	if l2 == 0 {
		j = u
		goto c
	}
	h = 0
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+f))))
	if P == 0 {
		e = h
		goto p
	}
	v = h + 1
	if l2 != v {
		h = v
		goto o
	}
	e = l2
p:
	if uint32(e-80) < 4294967217 {
		j = u
		goto c
	}
	if uint32(l2) < uint32(e+3) {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+1)))
	if R != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	w = e + 2
	T = Fn22221(m, l0, l2, w, b+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 1 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	j = W
c:
	Fn22175(m, l0, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = d
	goto b
g:
	z = Fn22194(m, l0, l2, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = d
		goto b
	}
a:
	return 0
e:
	Z = Fn22194(m, l0, l2, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn22175(m, l0, 8397341)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = d
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(l2) <= uint32(F) {
		f = k
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22180(m, l0, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	base.MemoryFill(m, g, int32(0), l2)
	goto k
m:
	s = base.B2i32(q&r != r)
	goto n
q:
	Fn22175(m, l0, 8908894)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = d
	goto b
r:
	Fn22175(m, l0, 8811394)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(i+x+w))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	X = Fn22238(m, l0, l1, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		j = 8397341
		goto c
	}
	c = 3
	goto b
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if i != 0 {
		goto t
	}
	Fn22175(m, l0, 8495805)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn22806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, r, s, t, u, b, v, w, e, x, f, y, g, z int32
	var h, A, i, B, C, D, E, F, c, G, H, I, d, J, K, L int32
	var N, O, P, j, Q, R, k, S, T, U, V, W, l, X, n, Y int32
	var Z int32
	var aa, ab, ac int64
	var ad float64
	_, _ = r, t
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23882744
	r = Fn25525(m, l0+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn25525(m, l0+196)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l0 != l1 {
		goto c
	}
d:
	Z = m.G0
	m.G0 = Z + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	b = 4
	base.MemoryCopy(m, l0+b, l1+b, int32(96))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = ac
	ad = *(*float64)(unsafe.Add(a, uint32(l1)+128))
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ad
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	e = v&-2 | w&1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(e)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	f = e&-5 | x&b
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(f)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	g = f&-3 | y&2
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(g)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	h = g&-9 | z&8
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(h)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	i = h&-17 | A&16
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(i)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	C = i&31 | B&224
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(C)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
	F = D&65528 | E&7
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(F)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if d != 0 {
		goto g
	}
h:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
	j = O&-121 | P&120
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(j)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+143)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+143)) = uint8(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
	k = R&1920 | j&-1921
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(k)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = S
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
	U = T&30720 | k&34815
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(W)
	l = 160
	Fn25530(m, l0+l, l1+l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 196
	Fn25530(m, l0+n, l1+n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+48))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = L
	goto h
}
func Fn23299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var k, Q, l, n, o, R, p, q, r, s, t, S, u, v, w, T int64
	var x, c int64
	var U, b, V, y, z, A, d, B, C, D, e, E, f, g, F, G int32
	var H, I, W, X, Y, Z, aa, J, K, ab, ac, ad, ae, af, L, ag int32
	var h, i, N, O, j, ah, ai, P int32
	k = 0
	U = m.G0
	b = U - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < V {
		c = k
		goto a
	}
	if uint32(l2-235) <= 4294966826 {
		goto g
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 <= d {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = C
	if 1^base.B2i32(C < B) == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = 0
a:
	m.G0 = b + 16
	return c
g:
	y = base.I32_div_s(l2, int32(235))
	z = y * 19
	A = l1 + z
	*(*int32)(unsafe.Add(a, uint32(b+12))) = A
	if base.B2i32(z < 0)^base.B2i32(A < l1) == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2 - y*235
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = k
	goto a
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = Fn23294(m, W, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	s = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Z {
		c = s
		goto a
	}
	t = base.I64_extend_i32_s(X)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa != 0 {
		goto k
	}
	x = t
l:
	c = x + 347997
	goto a
m:
	f = d
n:
	R = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	p = 12
	q = base.I64_rem_s(R*p+17, int64(19))
	if q < 0 {
		goto o
	}
	r = p
p:
	if q < r {
		goto q
	}
	g = -13
r:
	F = f + g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = F
	if base.B2i32(g < 0)^base.B2i32(F < f) != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = H
	if 0^base.B2i32(H < G) != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 13 <= I {
		f = I
		goto n
	}
	goto d
h:
	if uint32(d) < 13 {
		goto d
	}
	goto m
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	l = 12
	n = base.I64_rem_s(Q*l+17, int64(19))
	if n < 0 {
		goto s
	}
	o = l
t:
	if n < o {
		goto u
	}
	e = 13
v:
	E = D + e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = E
	if base.B2i32(e < 0)^base.B2i32(E < D) == 0 {
		goto c
	}
	goto j
s:
	o = -7
	goto t
u:
	e = 12
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = 0
	goto a
e:
	goto w
o:
	r = -7
	goto p
q:
	g = -12
	goto r
b:
	return 0
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if K < ab {
		j = K
		goto f
	}
	ac = Fn23294(m, J+1, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = Fn23294(m, J, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	L = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if L < ag {
		j = L
		goto f
	}
	h = ac - ae
	if 380 < h {
		goto x
	}
	i = h
y:
	if i == 355 {
		goto z
	}
	N = 1
A:
	if i != 353 {
		goto B
	}
	O = 0
C:
	j = O
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ah {
		c = s
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	u = 12
	v = base.I64_rem_s(S*u+17, int64(19))
	if v < 0 {
		goto D
	}
	w = u
E:
	if v < w {
		goto F
	}
	P = 23897536
G:
	T = int64(*(*int16)(unsafe.Add(a, uint32(ai*6+P+j<<1))))
	x = T + t
	goto l
x:
	i = h - 30
	goto y
z:
	N = 2
	goto A
B:
	O = N
	goto C
D:
	w = -7
	goto E
F:
	P = 23897632
	goto G
}
func Fn23710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, b, I, J, K, L, N, O, s, t, P, Q, R, S, e int32
	var u, T, U, f, V, v, W, X, o, Y, Z, aa, ab, ac, w, g int32
	var x, ad, ae, h, af, y, ag, ah, p, ai, aj, ak, al, am, z, i int32
	var A, an, ao, j, ap, B, aq, ar, q, as, at, au, av, aw, C, k int32
	var D, ax, ay, l, az, E, aA, aB, r, aC, n, aD, aE, aF, aG, F int32
	var G, c int32
	d = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	m.T0[J].(func(*base.Module, int32, int32))(m, l0, b+20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	m.T0[N].(func(*base.Module, int32, int32))(m, l1, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s|t == 0 {
		goto d
	}
	if s == 0 {
		c = d
		goto b
	}
	if t == 0 {
		c = d
		goto b
	}
	e = 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	f = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, u, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	o = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, v, 0, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f != o {
		goto f
	}
g:
	w = e + 1
	if w != 8 {
		e = w
		goto e
	}
	g = 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	h = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, x, 1, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	p = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, y, 1, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h != p {
		goto i
	}
j:
	z = g + 1
	if z != 8 {
		g = z
		goto h
	}
	i = 0
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	j = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, A, 2, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	q = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, B, 2, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if j != q {
		goto l
	}
m:
	C = i + 1
	if C != 8 {
		i = C
		goto k
	}
	k = 0
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	l = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, D, 3, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	r = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, E, 3, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l != r {
		goto o
	}
c:
	F = 1
	G = k + F
	if G != 8 {
		k = G
		goto n
	}
	c = F
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto b
f:
	if f == 0 {
		c = d
		goto b
	}
	if o == 0 {
		c = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, f, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		c = d
		goto b
	}
	goto g
i:
	if h == 0 {
		c = d
		goto b
	}
	if p == 0 {
		c = d
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, h, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = d
		goto b
	}
	goto j
l:
	if j == 0 {
		c = d
		goto b
	}
	if q == 0 {
		c = d
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+32))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		c = d
		goto b
	}
	goto m
o:
	n = 0
	if l == n {
		c = n
		goto b
	}
	if r == 0 {
		c = n
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, l, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		c = n
		goto b
	}
	goto c
	goto c
}
func Fn24517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, v, b, w, f, l, x, g, e, h, y, n, o, p, q, r int32
	var z, A, B, C, D, i, j, s, E, F, G, H, I, J, K, L int32
	var N, O, P, d int32
	var Q, R, S, T, k, t, u int64
	_, _ = C, K
	c = 0
	v = m.G0
	b = v - 480
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < w {
		d = c
		goto b
	}
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = c
b:
	m.G0 = b + 480
	return d
c:
	if l2 < 0 {
		goto d
	}
	g = l2
e:
	if g == 0 {
		goto f
	}
	e = 1
	h = l1 + g<<(uint(e)%32)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(y)+16))
	o = int32(uint32(n)>>(uint(e)%32)) & e
	if n&e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 23942832
	s = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + s
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 24307284
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(j)+24))
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = G
	S = Fn24199(m, b, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	T = Fn24199(m, b, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn25056(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = S
	t = T
h:
	u = 4311744768
	if base.B2i32(t == u)&base.B2i32(k != u) == 0 {
		goto i
	}
	Fn24518(m, l0, base.I32_wrap_i64(int64(uint64(k)>>32)), l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	d = P
	goto b
d:
	f = 0
j:
	l = f + 2
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1+f))))
	if x != 0 {
		f = l
		goto j
	}
	g = (l - 2) >> 1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = c
	goto b
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = 23942760
	r = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + r
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	Q = Fn24199(m, b, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = Fn24199(m, b, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn24171(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		k = Q
		t = R
		goto h
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 21
	d = c
	goto b
}
func Fn25688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, c, K, L, j, N, O, P, Q, R, d, S, T, b, U, V int32
	var W, X, h, Y, q, Z, r, s, k, t, u, aa, l, v, w, ab int32
	var x, ac, y, ad, i, ae, e, f, z, A, af, ag, ah, ai, B, aj int32
	var n, ak, al, C, D, am, an, E, ao, F, ap, aq, ar, as, G, H int32
	var o, p, at, I, au, av, g int32
	J = m.G0
	c = J - 16
	m.G0 = c
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(l2) < uint32(K) {
		e = l1
		f = l2
		goto d
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(L) <= uint32(l2) {
		goto e
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(R) <= uint32(l2) {
		e = l1
		f = l2
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	b = l1 + int32(uint32(l2)>>3) - T
	if uint32(b) <= 65535 {
		goto f
	}
	if uint32(b) <= 1114111 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ad - 1
c:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(S+i<<1))))
	e = b
	f = ae
d:
	z = f & 65535
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(z) < uint32(A) {
		goto h
	}
	if z != A {
		goto i
	}
j:
	n = e - 44032
	ak = base.I32_div_s(n, int32(588))
	al = ak + 4352
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(al)
	C = 28
	D = base.I32_div_s(n, C)
	am = base.I32_rem_s(D, int32(21))
	an = am + 4449
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(an)
	E = n - D*C
	if E != 0 {
		goto k
	}
	F = c + 14
l:
	ap = Fn25676(m, l3, c+10, F, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = ap
b:
	m.G0 = c + 16
	return g
e:
	if 64511 < uint32(l2) {
		goto m
	}
	j = 0
n:
	if l1 <= 65535 {
		goto o
	}
	P = Fn25673(m, l3, l1, j&255, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto b
m:
	j = int32(uint32(l2) >> 1)
	goto n
o:
	N = Fn25675(m, l3, l1&65535, j&255, l4)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = N
		goto b
	}
a:
	return 0
f:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+int32(uint32(b)>>5)&134217726))))
	i = V + b&63
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W <= b {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if Y != 0 {
		goto q
	}
	q = 2040
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h+b>>14<<1+q))))
	r = int32(*(*int16)(unsafe.Add(a, uint32(h+int32(uint32(b)>>8)&62+Z<<1))))
	s = r & 65535
	k = int32(uint32(b) >> 4)
	t = k & 31
	if 0 <= r {
		goto s
	}
	l = 1
	v = 2
	w = h + s&32767<<(uint(l)%32) + k&24<<(uint(l)%32) + int32(uint32(t)>>(uint(v)%32))&6
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	x = k & 7 << (uint(l) % 32)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
	y = ab<<(uint(x+v)%32)&196608 | ac
t:
	i = y + b&15
	goto c
p:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = X - 2
	goto c
q:
	q = 128
	goto r
s:
	u = 1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(h+t<<(uint(u)%32)+s<<(uint(u)%32)))))
	y = aa
	goto t
h:
	if e <= 65535 {
		goto u
	}
	ah = Fn25673(m, l3, e, 0, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto b
u:
	af = Fn25675(m, l3, e&65535, 0, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	g = af
	goto b
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(B) < uint32(G) {
		goto w
	}
	H = as + (f - G)
x:
	o = ar + H&65534
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if p&128 != 0 {
		goto y
	}
	I = 0
z:
	au = Fn25674(m, l3, o+2, p&31, 1, I&255, int32(uint32(p)>>8), l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = au
	goto b
i:
	B = f & 65535
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if B != aj|1 {
		goto v
	}
	goto j
k:
	ao = E + 4519
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(ao)
	F = c + 16
	goto l
w:
	H = f
	goto x
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	I = at
	goto z
}
func Fn25711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, f, q, r, g, j, s, t, k, u, v, w, x, y int32
	var z, h, A, B, C, i, l, I, D, E, n, J, o, F, G, p int32
	var K, H, a int32
	c = 0
	if l0 < c {
		a = c
		goto a
	}
	if uint32(l0) < 76 {
		d = 3
		e = 0
		goto b
	}
	if uint32(l0) < 4096 {
		a = c
		goto a
	}
	if uint32(l0) < 4123 {
		goto d
	}
	if uint32(l0) < 8192 {
		a = c
		goto a
	}
	if l0 == 8192 {
		goto e
	}
	if uint32(l0) < 12288 {
		a = c
		goto a
	}
	if l0 == 12288 {
		goto f
	}
	if uint32(l0) < 16384 {
		a = c
		goto a
	}
	if uint32(l0) < 16398 {
		goto g
	}
	if l0&2147483646 != 28672 {
		a = c
		goto a
	}
	d = 251
	e = -28672
b:
	f = *(*int32)(unsafe.Add(b, uint32((e+l0)<<3+d<<2)+uint32(_consts[160])))
	if f == 0 {
		goto h
	}
	q = 2
	r = f + q
	g = *(*int32)(unsafe.Add(b, uint32(f<<(uint(q)%32))+uint32(_consts[160])))
	if g <= 15 {
		goto i
	}
	z = r
	h = f<<2 + 23989384
j:
	A = *(*int32)(unsafe.Add(b, uint32(h)))
	if l1 < A {
		goto k
	}
	if l1 == A {
		goto l
	}
	B = z + 1
	if B < f+g-14 {
		z = B
		h = h + 4
		goto j
	}
	return 0
a:
	return a
d:
	d = 157
	e = -4096
	goto b
e:
	d = 213
	e = -8192
	goto b
f:
	d = 217
	e = -12288
	goto b
g:
	d = 221
	e = -16384
	goto b
h:
	return 0
c:
	i = 0
	l = *(*int32)(unsafe.Add(b, uint32(C)))
	if l == i {
		a = i
		goto a
	}
	if l2 < 0 {
		a = i
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(b, uint32(l)+uint32(_consts[161]))))
	if I <= l2 {
		a = i
		goto a
	}
	D = l + 24011729
	if l2 != 0 {
		goto m
	}
	p = D
n:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if K != 0 {
		goto o
	}
	H = 0
p:
	a = H
	goto a
i:
	if g <= 0 {
		goto q
	}
	j = r
	s = g + 1
r:
	t = j << 2
	k = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[162])))
	if l1 < k {
		goto s
	}
	u = 2
	v = j + u
	w = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[160])))
	if l1 < w {
		C = (v+l1-k)<<(uint(u)%32) + 23989376
		goto c
	}
	x = 1
	y = s - x
	if x < y {
		j = v - k + w
		s = y
		goto r
	}
	return 0
q:
	return 0
s:
	return 0
l:
	C = h + g<<2 + -64
	goto c
k:
	return 0
m:
	E = l2 + 1
	n = D
t:
	J = Fn27955(m, n)
	b = m.M
	o = 1
	F = J + n + o
	G = E - o
	if uint32(o) < uint32(G) {
		E = G
		n = F
		goto t
	}
	p = F
	goto n
o:
	H = p
	goto p
}
func Fn25885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, f, I, J, K, L, N, q, b, O, r, P, j, Q, R, s int32
	var t, k, u, l, n, S, T, U, g, V, W, X, Y, v, w, Z int32
	var e, aa, x, ab, ac, y, c, ad, ae, d, af, ag, z, A, B, C int32
	var D, ah, E, h, o, ai, F, i, p, aj, ak, al, am, an, ao, G int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay int32
	H = m.G0
	f = H - 16
	m.G0 = f
	Fn27001(m, l1)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 15796
	Fn26494(m, 25706416)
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
	b = Fn25405(m, 56)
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
	Fn27005(m, l1, G, l2)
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
	aw = *(*int32)(unsafe.Add(a, _consts[163]))
	Fn27779(m, aw)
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
	Fn26369(m, j, 15812, 15813, 0, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(0 < R) {
		*(*int32)(unsafe.Add(a, uint32(b))) = j
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = 15796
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
	Fn24872(m, e)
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
	Fn26371(m, x)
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
	Fn27001(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn26288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, t, X, aD, z, aE, Y, A, B, aF, c, Z, u, aa, ab, H int32
	var ac, ad, I, J, K, L, aG, C, N, ae, af, aH, aI, O, ag, o int32
	var ah, aJ, aK, b, v, aL, w, ai, d, aM, aN, aj, ak, al, p, q int32
	var am, P, an, e, f, ao, Q, R, x, g, aO, S, y, ap, aP, aq int32
	var r, h, i, ar, aQ, as, aR, T, aS, at, U, V, aT, D, E, au int32
	var s, l, av, aw, F, j, n, W, ax, ay, az, aA, aB, aC, k int32
	_, _ = aG, aT
	G = 0
	t = 65535
	if l2 <= G {
		k = t
		goto b
	}
	X = l0 + 28
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = aD
	A = G
	B = G
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	c = *(*int32)(unsafe.Add(a, uint32(aE+Y<<10+aF<<2)))
	if 0 <= c {
		goto i
	}
	switch int32(uint32(c)>>20) & 15 {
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
		b = 65534
		goto a
	default:
		k = t
	}
b:
	return k
i:
	Z = A + 1
	if l2 != Z {
		Y = int32(uint32(c) >> 24)
		A = Z
		B = c&16777215 + B
		goto h
	}
	k = t
	goto b
a:
	if l2-1 != A {
		k = t
		goto b
	}
	if b != 65534 {
		k = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if v == 0 {
		k = 65534
		goto b
	}
	aL = m.G0
	w = aL - 16
	m.G0 = w
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	if l2 <= ai {
		goto p
	}
	d = 0
	if v == d {
		W = d
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aM <= 0 {
		W = d
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aj = 0
	ak = d
	al = d
	p = d
	q = d
q:
	am = v + aN + aj<<2
	P = *(*int32)(unsafe.Add(a, uint32(am)))
	an = P & 16777215
	if an == 0 {
		e = ak
		f = al
		goto r
	}
	e = p + q
	f = an
r:
	if p < l2 {
		goto s
	}
	if d <= q {
		goto t
	}
	ao = d + q
	Q = p
	R = q + 1
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	g = am + 4
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	S = int32(uint32(aO) >> 24)
	if uint32(x) < uint32(S) {
		j = e
		n = f
		goto c
	}
	y = int32(uint32(P) >> 24)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g+y<<2-1))))
	if uint32(ap) < uint32(x) {
		j = e
		n = f
		goto c
	}
	if y != ap-S+1 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+(x-S)<<2)))
	aw = aP
w:
	F = aw & 16777215
	if F == 0 {
		j = e
		n = f
		goto c
	}
	if uint32(F) < 2031616 {
		aj = F
		ak = e
		al = f
		p = Q
		q = R
		goto q
	}
	j = Q + R
	n = F
c:
	if j == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w+12))) = n & -8388609
	W = j
e:
	ax = W
y:
	ay = 65534
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 3145728 <= uint32(az) {
		goto z
	}
	aA = az - 2031616
A:
	if ax != l2 {
		goto B
	}
	aB = aA
C:
	aC = aB
D:
	m.G0 = w + 16
	k = aC
	goto b
m:
	b = c&1048575 + 65536
	goto a
l:
	b = c & 65535
	goto a
k:
	b = c&1048575 + 65536
	goto a
o:
	ag = c&65535 + B
	o = int32(*(*uint16)(unsafe.Add(a, uint32(z+ag<<1))))
	if uint32(o) < 55296 {
		b = o
		goto a
	}
	ah = ag + 1
	if uint32(o) <= 57343 {
		goto E
	}
	if o&65534 == 57344 {
		goto F
	}
	if base.B2i32(o == 65535) == 0 {
		b = 65534
		goto a
	}
	k = t
	goto b
j:
	b = c & 65535
	goto a
n:
	u = c&65535 + B
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(z+u<<1))))
	if aa != 65534 {
		b = aa
		goto a
	}
	ab = 65534
	H = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if H == 0 {
		O = ab
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(X)+20))
	ad = 0
	if H != 1 {
		goto G
	}
	ae = ad
H:
	af = ac + ae<<3
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if u != aH {
		O = ab
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	O = aI
f:
	b = O
	goto a
G:
	I = ad
	J = H
I:
	K = int32(uint32(I+J) >> 1)
	L = *(*int32)(unsafe.Add(a, uint32(ac+K<<3)))
	aG = base.B2i32(uint32(u) < uint32(L))
	if uint32(u) < uint32(L) {
		goto J
	}
	C = K
K:
	if uint32(u) < uint32(L) {
		goto L
	}
	N = J
M:
	if uint32(C) < uint32(N-1) {
		I = C
		J = N
		goto I
	}
	ae = C
	goto H
J:
	C = I
	goto K
L:
	N = K
	goto M
E:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+ah<<1))))
	b = aJ + o<<10&1047552 + 9216
	goto a
F:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(z+ah<<1))))
	b = aK
	goto a
p:
	aC = 65535
	goto D
v:
	aq = 0
	if uint32(P) < 33554432 {
		s = y
		l = aq
		goto d
	}
	r = x << 24
	h = y
	i = aq
	ar = y
N:
	if uint32(ar) <= 4 {
		goto O
	}
	at = 2
	U = base.I32_div_s(h+i, at)
	V = *(*int32)(unsafe.Add(a, uint32(g+U<<(uint(at)%32))))
	aT = base.B2i32(uint32(r|16777215) < uint32(V))
	if uint32(r|16777215) < uint32(V) {
		goto P
	}
	D = h
Q:
	if uint32(r|16777215) < uint32(V) {
		goto R
	}
	E = U
S:
	au = D - E
	if 1 < au {
		h = D
		i = E
		ar = au
		goto N
	}
	s = D
	l = E
d:
	if s <= l {
		j = e
		n = f
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+l<<2)))
	if int32(uint32(av)>>24) != x {
		j = e
		n = f
		goto c
	}
	aw = av
	goto w
t:
	j = e
	n = f
	goto c
s:
	ao = l1 + p
	Q = p + 1
	R = q
	goto u
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(g+i<<2)))
	if uint32(r) <= uint32(aQ) {
		s = h
		l = i
		goto d
	}
	as = i + 1
	aR = *(*int32)(unsafe.Add(a, uint32(g+as<<2)))
	if uint32(r) <= uint32(aR) {
		goto T
	}
	T = i + 2
	if h <= T {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g+T<<2)))
	if uint32(aS) < uint32(r) {
		goto g
	}
	s = h
	l = T
	goto d
T:
	s = h
	l = as
	goto d
g:
	s = h
	l = i + 3
	goto d
P:
	D = U
	goto Q
R:
	E = i
	goto S
x:
	ax = 0
	goto y
z:
	aA = ay
	goto A
B:
	aB = ay
	goto C
}
func Fn26455(m *base.Module) int32 {
	a := m.M
	var q, P, b, r, s, f, t, Q, g, u, R, S, T, h, v, U int32
	var V, W, X, c, w, x, y, i, z, Y, A, Z, aa, j, B, ab int32
	var ac, ad, ae, d, C, D, E, k, F, af, G, ag, ah, l, H, ai int32
	var aj, ak, al, e, I, J, K, n, L, am, o, an, ao, ap, aq, p int32
	var N, ar, as, at, au, O int32
	q = *(*int32)(unsafe.Add(a, _consts[164]))
	if q != 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, _consts[165]))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[165])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[166]))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[166])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[167]))
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[167])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[168]))
	if e != 0 {
		goto k
	}
l:
	O = 0
	*(*int32)(unsafe.Add(a, _consts[169])) = O
	*(*int32)(unsafe.Add(a, _consts[168])) = O
	return 1
c:
	Fn26371(m, q)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		*(*int32)(unsafe.Add(a, _consts[164])) = 0
		goto d
	}
a:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < r {
		goto m
	}
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if U != 0 {
		goto o
	}
p:
	Fn24872(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
m:
	s = 0
	f = 0
	t = r
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(Q+f)))
	if g != 0 {
		goto r
	}
	h = t
s:
	v = s + 1
	if v < h {
		s = v
		f = f + 4
		t = h
		goto q
	}
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if u != 0 {
		goto t
	}
u:
	Fn24872(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	h = T
	goto s
t:
	Fn26371(m, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto u
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25407(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto p
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < w {
		goto v
	}
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ab != 0 {
		goto x
	}
y:
	Fn24872(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto h
v:
	x = 0
	y = w
	i = x
	z = x
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(Y+i)))
	if A != 0 {
		goto A
	}
	j = y
B:
	B = z + 1
	if B < j {
		y = j
		i = i + 4
		z = B
		goto z
	}
	goto w
A:
	Fn24872(m, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aa
	goto B
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn25407(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto y
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < C {
		goto C
	}
D:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ai != 0 {
		goto E
	}
F:
	Fn24872(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto j
C:
	D = 0
	E = C
	k = D
	F = D
G:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(af+k)))
	if G != 0 {
		goto H
	}
	l = E
I:
	H = F + 1
	if H < l {
		E = l
		k = k + 4
		F = H
		goto G
	}
	goto D
H:
	Fn24872(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ah
	goto I
E:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn25407(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto F
k:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < I {
		goto J
	}
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ar != 0 {
		goto L
	}
b:
	Fn24872(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
J:
	J = 0
	K = J
	n = J
	L = I
M:
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = *(*int32)(unsafe.Add(a, uint32(am+n)))
	if o != 0 {
		goto N
	}
	p = L
O:
	N = K + 1
	if N < p {
		K = N
		n = n + 4
		L = p
		goto M
	}
	goto K
N:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn24872(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn24872(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aq
	goto O
L:
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn25407(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, cO, c, cP, an, bi, bj, bk, cQ, bl, bm, bn, bo, cR, f, g int32
	var ao, ap, bp, aq, bq, br, ar, h, i, j, k, l, n, o, p, bs int32
	var bt, as, bu, bv, bw, at, au, cS, cT, cU, q, av, cV, r, s, aw int32
	var ax, bx, ay, by, bz, az, t, u, v, bA, bB, bC, w, x, bD, bE int32
	var aA, bF, bG, bH, aB, aC, cW, cX, cY, b, cZ, aD, bI, bJ, bK, c0 int32
	var bL, bM, bN, bO, c1, y, z, aE, aF, bP, aG, bQ, bR, aH, A, B int32
	var C, D, E, F, G, H, bS, bT, aI, bU, bV, bW, aJ, aK, c2, c3 int32
	var c4, c5, c6, aL, bX, bY, bZ, c7, b0, b1, b2, b3, c8, I, J, aM int32
	var aN, b4, aO, b5, b6, aP, K, L, N, O, P, Q, R, S, b7, b8 int32
	var aQ, b9, ca, cb, aR, aS, c9, da, cc, db, dc, dd, de, aT, cd, ce int32
	var cf, df, cg, ch, ci, cj, dg, T, U, aU, aV, ck, aW, cl, cm, aX int32
	var V, W, X, Y, Z, aa, ab, ac, cn, co, aY, cp, cq, cr, aZ, a0 int32
	var dh, di, a1, cs, ct, dj, cu, dk, dl, dm, dn, a2, cv, cw, cx, cy int32
	var cz, do, ad, ae, a3, a4, cA, a5, cB, cC, a6, af, ag, ah, a7, a8 int32
	var a9, ai, aj, cD, cE, ba, cF, cG, cH, bb, bc, dp, dq, dr, bd, ds int32
	var dt, ak, be, cI, du, dv, al, dw, dx, dy, dz, cJ, bf, cK, am, cL int32
	var bg, cM, cN, bh, dA, dB, dC, dD, e int32
	_, _, _, _, _, _, _, _ = cT, cX, c3, da, di, dm, dq, dD
	d = 0
	cO = m.G0
	c = cO - 32
	m.G0 = c
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == d {
		goto x
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cU == 0 {
		goto y
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	b = Fn12002(m, cY, 6)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto h
	}
	if b == -1 {
		goto z
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if c4 == 3 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	c6 = Fn12014(m, b, 2147483647, 9, c, 4)
	a = m.M
	if 0 <= c6 {
		goto b
	}
	aL = 9297010
	bX = 255
	if (l1^aL)&3 != 0 {
		goto A
	}
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bY)
	if bY == 0 {
		goto B
	}
	bZ = l1 + 1
	c7 = 9297011
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(b0)
	if b0 == 0 {
		O = bZ
		P = c7
		Q = 254
		goto c
	}
	b1 = l1 + 2
	b2 = 253
	b3 = 9297012
	c8 = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if c8 == 0 {
		K = b1
		L = b3
		N = b2
		goto i
	}
	I = b1
	J = b3
	aM = b2
C:
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	b4 = -2139062144
	if (16843008-aN|aN)&b4 != b4 {
		O = I
		P = J
		Q = aM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aN
	aO = 4
	b5 = I + aO
	b6 = J + aO
	aP = aM - aO
	if 3 < uint32(aP) {
		I = b5
		J = b6
		aM = aP
		goto C
	}
	K = b5
	L = b6
	N = aP
i:
	if N == 0 {
		aR = K
		aS = L
		goto j
	}
	O = K
	P = L
	Q = N
c:
	R = O
	S = P
	b7 = Q
D:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(b8)
	if b8 == 0 {
		aR = R
		aS = S
		goto j
	}
	aQ = 1
	b9 = R + aQ
	ca = S + aQ
	cb = b7 - aQ
	if cb != 0 {
		R = b9
		S = ca
		b7 = cb
		goto D
	}
	aR = b9
	aS = ca
j:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(c9)
	da = Fn27955(m, aS)
	a = m.M
d:
	dr = Fn27955(m, l1)
	a = m.M
	bd = 254 - dr
	if 0 <= bd {
		goto E
	}
F:
	if b == -1 {
		e = d
		goto a
	}
	dD = Fn12021(m, b)
	a = m.M
	e = d
a:
	*(*int32)(unsafe.Add(a, _consts[1])) = cP
	m.G0 = c + 32
	return e
x:
	an = 8929750
	bi = 255
	if (l1^an)&3 != 0 {
		goto G
	}
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[173])))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bj)
	if bj == 0 {
		goto H
	}
	bk = l1 + 1
	cQ = 8929751
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bl)
	if bl == 0 {
		k = bk
		l = cQ
		n = 254
		goto e
	}
	bm = l1 + 2
	bn = 253
	bo = 8929752
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if cR == 0 {
		h = bm
		i = bo
		j = bn
		goto k
	}
	f = bm
	g = bo
	ao = bn
I:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = -2139062144
	if (16843008-ap|ap)&bp != bp {
		k = f
		l = g
		n = ao
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	aq = 4
	bq = f + aq
	br = g + aq
	ar = ao - aq
	if 3 < uint32(ar) {
		f = bq
		g = br
		ao = ar
		goto I
	}
	h = bq
	i = br
	j = ar
k:
	if j == 0 {
		at = h
		au = i
		goto l
	}
	k = h
	l = i
	n = j
e:
	o = k
	p = l
	bs = n
J:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bt)
	if bt == 0 {
		at = o
		au = p
		goto l
	}
	as = 1
	bu = o + as
	bv = p + as
	bw = bs - as
	if bw != 0 {
		o = bu
		p = bv
		bs = bw
		goto J
	}
	at = bu
	au = bv
l:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cS)
	cT = Fn27955(m, au)
	a = m.M
	e = d
	goto a
G:
	h = l1
	i = an
	j = bi
	goto k
H:
	k = l1
	l = an
	n = bi
	goto e
y:
	q = 8897184
	av = 255
	if (l1^q)&3 != 0 {
		goto K
	}
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[176])))
	if cV == 0 {
		t = l1
		u = q
		v = av
		goto m
	}
	r = l1
	s = q
	aw = av
L:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	bx = -2139062144
	if (16843008-ax|ax)&bx != bx {
		bA = r
		bB = s
		bC = aw
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	ay = 4
	by = r + ay
	bz = s + ay
	az = aw - ay
	if 3 < uint32(az) {
		r = by
		s = bz
		aw = az
		goto L
	}
	t = by
	u = bz
	v = az
m:
	if v == 0 {
		aB = t
		aC = u
		goto n
	}
	bA = t
	bB = u
	bC = v
M:
	w = bA
	x = bB
	bD = bC
N:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bE)
	if bE == 0 {
		aB = w
		aC = x
		goto n
	}
	aA = 1
	bF = w + aA
	bG = x + aA
	bH = bD - aA
	if bH != 0 {
		w = bF
		x = bG
		bD = bH
		goto N
	}
	aB = bF
	aC = bG
n:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(cW)
	cX = Fn27955(m, aC)
	a = m.M
	e = d
	goto a
K:
	t = l1
	u = q
	v = av
	goto m
h:
	return 0
z:
	aD = 9297058
	bI = 255
	if (l1^aD)&3 != 0 {
		goto O
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bJ)
	if bJ == 0 {
		goto P
	}
	bK = l1 + 1
	c0 = 9297059
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(bL)
	if bL == 0 {
		D = bK
		E = c0
		F = 254
		goto f
	}
	bM = l1 + 2
	bN = 253
	bO = 9297060
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	if c1 == 0 {
		A = bM
		B = bO
		C = bN
		goto o
	}
	y = bM
	z = bO
	aE = bN
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	bP = -2139062144
	if (16843008-aF|aF)&bP != bP {
		D = y
		E = z
		F = aE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	aG = 4
	bQ = y + aG
	bR = z + aG
	aH = aE - aG
	if 3 < uint32(aH) {
		y = bQ
		z = bR
		aE = aH
		goto Q
	}
	A = bQ
	B = bR
	C = aH
o:
	if C == 0 {
		aJ = A
		aK = B
		goto p
	}
	D = A
	E = B
	F = C
f:
	G = D
	H = E
	bS = F
R:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bT)
	if bT == 0 {
		aJ = G
		aK = H
		goto p
	}
	aI = 1
	bU = G + aI
	bV = H + aI
	bW = bS - aI
	if bW != 0 {
		G = bU
		H = bV
		bS = bW
		goto R
	}
	aJ = bU
	aK = bV
p:
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(c2)
	c3 = Fn27955(m, aK)
	a = m.M
	goto d
O:
	A = l1
	B = aD
	C = bI
	goto o
P:
	D = l1
	E = aD
	F = bI
	goto f
b:
	cc = l0 + 88
S:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dc = Fn12004(m, b, l0, db)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto h
	}
	if 0 <= dc {
		goto T
	}
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	if de == 27 {
		goto S
	}
	aT = 9297090
	cd = 255
	if (l1^aT)&3 != 0 {
		goto U
	}
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ce)
	if ce == 0 {
		goto V
	}
	cf = l1 + 1
	df = 9297091
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(cg)
	if cg == 0 {
		Y = cf
		Z = df
		aa = 254
		goto g
	}
	ch = l1 + 2
	ci = 253
	cj = 9297092
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if dg == 0 {
		V = ch
		W = cj
		X = ci
		goto q
	}
	T = ch
	U = cj
	aU = ci
W:
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = -2139062144
	if (16843008-aV|aV)&ck != ck {
		Y = T
		Z = U
		aa = aU
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV
	aW = 4
	cl = T + aW
	cm = U + aW
	aX = aU - aW
	if 3 < uint32(aX) {
		T = cl
		U = cm
		aU = aX
		goto W
	}
	V = cl
	W = cm
	X = aX
q:
	if X == 0 {
		aZ = V
		a0 = W
		goto r
	}
	Y = V
	Z = W
	aa = X
g:
	ab = Y
	ac = Z
	cn = aa
X:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(co)
	if co == 0 {
		aZ = ab
		a0 = ac
		goto r
	}
	aY = 1
	cp = ab + aY
	cq = ac + aY
	cr = cn - aY
	if cr != 0 {
		ab = cp
		ac = cq
		cn = cr
		goto X
	}
	aZ = cp
	a0 = cq
r:
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(dh)
	di = Fn27955(m, a0)
	a = m.M
	goto d
A:
	K = l1
	L = aL
	N = bX
	goto i
B:
	O = l1
	P = aL
	Q = bX
	goto c
T:
	a1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cs = 8
	ct = int32(uint32((a1^base.I32_rotr(a1, int32(16)))&-16711936)>>(uint(cs)%32)) ^ base.I32_rotr(a1, cs)
Y:
	dj = Fn12016(m, b, cc, ct, 0)
	a = m.M
	if dj == ct {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	if dn == 27 {
		goto Y
	}
	a2 = 9297123
	cv = 255
	if (l1^a2)&3 != 0 {
		goto Z
	}
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cw)
	if cw == 0 {
		goto aa
	}
	cx = l1 + 1
	cy = 254
	cz = 9297124
	do = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if do == 0 {
		af = cx
		ag = cz
		ah = cy
		goto t
	}
	ad = cx
	ae = cz
	a3 = cy
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	cA = -2139062144
	if (16843008-a4|a4)&cA != cA {
		a7 = ad
		a8 = ae
		a9 = a3
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a4
	a5 = 4
	cB = ad + a5
	cC = ae + a5
	a6 = a3 - a5
	if 3 < uint32(a6) {
		ad = cB
		ae = cC
		a3 = a6
		goto ab
	}
	af = cB
	ag = cC
	ah = a6
t:
	if ah == 0 {
		bb = af
		bc = ag
		goto v
	}
	a7 = af
	a8 = ag
	a9 = ah
u:
	ai = a7
	aj = a8
	cD = a9
ac:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cE)
	if cE == 0 {
		bb = ai
		bc = aj
		goto v
	}
	ba = 1
	cF = ai + ba
	cG = aj + ba
	cH = cD - ba
	if cH != 0 {
		ai = cF
		aj = cG
		cD = cH
		goto ac
	}
	bb = cF
	bc = cG
v:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(dp)
	dq = Fn27955(m, bc)
	a = m.M
	goto d
U:
	V = l1
	W = aT
	X = cd
	goto q
V:
	Y = l1
	Z = aT
	aa = cd
	goto g
s:
	cu = 0
	dk = Fn12015(m, b, c, 1, cu)
	a = m.M
	if dk < cu {
		goto ad
	}
ae:
	dm = Fn12021(m, b)
	a = m.M
	e = 1
	goto a
ad:
	dl = *(*int32)(unsafe.Add(a, _consts[1]))
	if dl == 27 {
		goto s
	}
	goto ae
Z:
	af = l1
	ag = a2
	ah = cv
	goto t
aa:
	a7 = l1
	a8 = a2
	a9 = cv
	goto u
E:
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(dt)
	ak = ds
	be = c + 25
af:
	cI = 10
	du = base.I32_rem_s(ak, cI)
	dv = du + 48
	*(*uint8)(unsafe.Add(a, uint32(be+5))) = uint8(dv)
	al = be - 1
	dw = base.I32_div_u_s(ak, cI)
	if 9 < ak {
		ak = dw
		be = al
		goto af
	}
	dx = int32(*(*uint16)(unsafe.Add(a, _consts[185])))
	*(*uint16)(unsafe.Add(a, uint32(al)+4)) = uint16(dx)
	dy = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, uint32(al))) = dy
	dz = Fn27955(m, l1)
	a = m.M
	cJ = dz + l1
	if bd == 0 {
		bh = cJ
		goto w
	}
	bf = al
	cK = bd
	am = cJ
ag:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cL == 0 {
		bh = am
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cL)
	bg = 1
	cM = am + bg
	cN = cK - bg
	if cN != 0 {
		bf = bf + bg
		cK = cN
		am = cM
		goto ag
	}
	bh = cM
w:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(dA)
	dB = Fn27955(m, l1)
	a = m.M
	dC = 10
	*(*uint16)(unsafe.Add(a, uint32(dB+l1))) = uint16(dC)
	goto F
}
func Fn27351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, l, n, b, i, j, o, d, c, p, e, q, r, s, k int32
	var t, f int32
	g = -1
	if 64 < uint32(l2) {
		f = g
		goto b
	}
	if uint32(l3-65) < 4294967232 {
		f = g
		goto b
	}
	if l2 != 0 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	n = m.G0
	b = n - 128
	m.G0 = b
	if uint32((l3-65)&255) <= 191 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	if uint32((l2-65)&255) <= 191 {
		goto a
	}
	i = 0
	base.MemoryFill(m, l0 - -64, i, int32(293))
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(l3) | base.I64_extend_i32_u(l2)<<8 ^ 7640891576939301128
	base.MemoryFill(m, b, i, int32(128))
	if l2 != 0 {
		goto g
	}
h:
	j = 128
	base.MemoryCopy(m, l0+96, b, j)
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = j
	o = m.G0
	d = o - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	c = 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+c+1))) = uint8(e)
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+c+2))) = uint8(e)
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(s+c+3))) = uint8(e)
	k = c + 4
	if 128 != k {
		c = k
		goto i
	}
	m.G0 = b + 128
j:
	f = 0
b:
	return f
d:
	h = l1
	goto e
f:
	if !(uint32((l3-65)&255) <= 191) {
		base.MemoryFill(m, l0 - -64, int32(0), int32(293))
		*(*int64)(unsafe.Add(a, uint32(l0+56))) = 6620516959819538809
		*(*int64)(unsafe.Add(a, uint32(l0+48))) = 2270897969802886507
		*(*int64)(unsafe.Add(a, uint32(l0+40))) = -7276294671716946913
		*(*int64)(unsafe.Add(a, uint32(l0+32))) = 5840696475078001361
		*(*int64)(unsafe.Add(a, uint32(l0+24))) = -6534734903238641935
		*(*int64)(unsafe.Add(a, uint32(l0+16))) = 4354685564936845355
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = -4942790177534073029
		*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(l3) ^ 7640891576939301128
		goto j
	}
	Fn27482(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
a:
	Fn27482(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.MemoryCopy(m, b, l1, l2)
	goto h
}
func Fn27561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	R = Fn27977(m, 24)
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
	s = Fn27977(m, base.I32_wrap_i64(H))
	a = m.M
	if s == 0 {
		j = i
		goto b
	}
	Q = Fn27977(m, 24)
	a = m.M
	if Q != 0 {
		f = Q
		S = s
		goto r
	}
	Fn27978(m, s)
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
	c = Fn27977(m, 16)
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
	Fn27978(m, aH)
	a = m.M
	Fn27978(m, o)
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
	D = 24456049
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
	Fn27978(m, aO)
	a = m.M
	Fn27978(m, q)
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
	Fn27978(m, aE)
	a = m.M
	Fn27978(m, l)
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
	Fn27978(m, b)
	a = m.M
	goto ab
ad:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, aD)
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
	w = Fn27977(m, g)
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
	Fn27978(m, c)
	a = m.M
	goto F
ai:
	n = 0
	goto p
aj:
	x = 0
	Fn27552(m, x, 14, x)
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
	Fn27978(m, b)
	a = m.M
	goto J
am:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, aG)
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
	Fn27978(m, aR)
	a = m.M
	Fn27978(m, r)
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
	Fn27978(m, b)
	a = m.M
	goto V
as:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, aN)
	a = m.M
	goto at
ao:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aP == 1 {
		goto au
	}
av:
	Fn27978(m, b)
	a = m.M
	goto ap
au:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, aQ)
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
func Fn27973(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var h, E, F, G, H, b, i, I, J, K, L, d, s, j, N, e int32
	var k, l, t, u, n, O, P, Q, R, f, v, w, o, x, p, S int32
	var T, U, V, q, y, r, W, X, Y, Z, z, aa, ab int32
	var ac, A, B, g, c, ad, C, ae, D int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if h != E {
		goto e
	}
	G = Fn27935(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = G
f:
	switch b - 43 {
	case 0, 2:
		goto g
	default:
	}
	e = b
	k = b - 58
	l = 0
d:
	if uint32(k) < 4294967286 {
		goto b
	}
	if 9 < uint32(e-48) {
		c = 0
		goto c
	}
	t = e
	u = 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if n != O {
		goto i
	}
	Q = Fn27935(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
j:
	v = 48
	w = f - v
	o = t + u*10 - v
	if base.B2i32(uint32(w) <= 9)&base.B2i32(o < 214748364) != 0 {
		t = f
		u = o
		goto h
	}
	A = base.I64_extend_i32_s(o)
	if 9 < uint32(w) {
		c = A
		goto c
	}
	x = f
	B = A
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if p != S {
		goto l
	}
	U = Fn27935(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = U
m:
	y = q - 48
	g = base.I64_extend_i32_u(x) + B*10 - 48
	if base.B2i32(uint32(y) <= 9)&base.B2i32(g < 92233720368547758) != 0 {
		x = q
		B = g
		goto k
	}
	if 9 < uint32(y) {
		c = g
		goto c
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if r != W {
		goto o
	}
	Y = Fn27935(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = Y
p:
	if uint32(z-48) < 10 {
		goto n
	}
	c = g
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= ad {
		goto q
	}
r:
	if l != 0 {
		goto s
	}
	C = c
t:
	D = C
u:
	return D
b:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if ae < 0 {
		D = int64(-9223372036854775807 - 1)
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab - 1
	return int64(-9223372036854775807 - 1)
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if i != I {
		goto v
	}
	K = Fn27935(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
w:
	s = base.B2i32(b == 45)
	j = d - 58
	if l1 == 0 {
		e = d
		k = j
		l = s
		goto d
	}
	if 4294967285 < uint32(j) {
		e = d
		k = j
		l = s
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if ac < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N - 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	b = F
	goto f
a:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = J
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	f = P
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = T
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	z = X
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa - 1
	goto r
s:
	C = 0 - c
	goto t
}
