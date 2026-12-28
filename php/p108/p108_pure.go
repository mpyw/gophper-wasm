//go:build !arm64 && !amd64

package p108

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p107"
	"unsafe"
)

func Fn170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, P, b, o, f, Q, i, R, j, p, q, r, s, t, S, T int32
	var U, u, v, c, V, w, W, e, X, Y, Z, aa, g, ab, ac, k int32
	var x, ad, ae, y, af, ag, ah, ai, aj, z, ak, l, A, al, am, B int32
	var an, ao, ap, aq, ar, as, C, d, at, D, au, av, aw, ax, ay, az int32
	var aA, aB, aC, E, F, h int32
	var G, H, I, J, K, L, N, O, aD, aE, aF, aG, aH, aI, aJ int64
	_ = ag
	n = 0
	P = m.G0
	b = P - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = o - 8
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == n {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto i
	}
	v = 9748244
j:
	c = Fn288(m, l1, l2, b+92, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if e == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Y != 0 {
		goto g
	}
	Fn329(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
f:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	C = 72
	base.MemoryCopy(m, as+C, c+C, int32(104))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = at
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	if G != -9999999 {
		goto m
	}
n:
	H = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if H != -9999999 {
		goto o
	}
p:
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if I != -9999999 {
		goto q
	}
r:
	J = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if J == -9999999 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if K != -9999999 {
		goto s
	}
	D = d + 32
	N = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(D))) = N
d:
	O = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if O != -9999999 {
		goto t
	}
u:
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	if aD != 1970 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aE != 1 {
		goto b
	}
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aF != 1 {
		goto b
	}
	aG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aG != 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if aH != 0 {
		goto b
	}
	aI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if aI != 0 {
		goto b
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if aJ != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if au == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if av != 1 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ax != 0 {
		goto b
	}
	Fn343(m, d, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	Fn320(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn338(m, aA, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn341(m, aC)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(E)+196)) = F
	base.MemoryFill(m, E+72, F, int32(104))
	h = 1
c:
	m.G0 = b + 96
	return h
v:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn11869(m, aq, 8583228, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = 0
	goto c
h:
	i = *(*int32)(unsafe.Add(a, uint32(o)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if R == 1 {
		goto v
	}
	j = i
w:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if q == 0 {
		goto x
	}
	if p&255 == 2 {
		j = q
		goto w
	}
x:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if p&255 != 1 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	Fn11869(m, t, 8583334, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = s
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	Fn11869(m, t, 8583457, b+32)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		h = s
		goto c
	}
a:
	return 0
i:
	v = u
	goto j
k:
	Fn329(m, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	goto l
g:
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aa == 0 {
		goto f
	}
	if l3 != 0 {
		goto z
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	if A != 0 {
		goto A
	}
	B = 32
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = base.I32_extend8_s(B)
	Fn8924(m, 0, 2, 8577787, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	Fn320(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = 0
	goto c
z:
	g = Fn10019(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if x != 0 {
		goto C
	}
	y = 32
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = base.I32_extend8_s(y)
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = Fn10001(m, af, 0, 8577781, b - -64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ai&64 != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	Fn9438(m, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
C:
	y = x
	goto D
A:
	B = A
	goto B
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if L == -9999999 {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = L
	goto d
t:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = O
	goto u
}
func Fn314(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, az, x, aA, y, aB, z, aC, A, g, aD, aE, aF, k, B, aG int64
	var l, aH, C, D, E, i, F int64
	var cs, ct, G, b, cu, h, aI, aJ, H, aK, aL, I, aM, J, K, aN int32
	var aO, L, aP, aQ, aR, aS, aT, aU, aV, N, aW, aX, d, cv, O, aY int32
	var aZ, P, a0, a1, Q, a2, R, S, a3, a4, T, a5, a6, a7, a8, a9 int32
	var ba, bb, U, bc, bd, e, cw, V, be, bf, W, bg, bh, X, bi, bj int32
	var Y, Z, aa, bk, bl, bm, bn, bo, bp, bq, br, ab, bs, bt, bu, n int32
	var bv, bw, bx, cx, ac, o, p, by, bz, ad, ae, q, bA, bB, bC, bD int32
	var bE, bF, bG, bH, af, r, cy, s, bI, bJ, cz, ag, j, t, bK, bL int32
	var ah, u, v, bM, bN, bO, bP, bQ, bR, ai, bS, c, bT, aj, bU, bV int32
	var ak, bW, bX, al, bY, am, w, bZ, an, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, ao, ap, b8, b9, f, aq, ca, cb, ar, cc, cd, as, ce, at, au int32
	var cf, av, cg, ch, ci, cj, ck, cl, cm, cn, aw, co, cp, cq, ax, cr int32
	var cA int32
	ay = 0
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	G = 1
	b = Fn9493(m, G, 20)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	if ct == 77 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7200
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bv != 74 {
		goto g
	}
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = n + bw
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	ac = cx
	o = bx
h:
	if ac&255 == 48 {
		goto i
	}
	ad = o
	ae = ac
j:
	if uint32((ae-48)&255) <= 9 {
		goto k
	}
	af = ad
	aC = ay
l:
	if af == o {
		goto m
	}
	A = aC
n:
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(A)
	if A == -9999999 {
		goto a
	}
	r = af
o:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cy == 47 {
		goto p
	}
q:
	return b
c:
	return 0
a:
	Fn9438(m, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7200
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aJ == 48 {
		goto r
	}
	J = aJ
	K = G
	aN = aI
s:
	if uint32((J-48)&255) <= 9 {
		goto t
	}
	aX = K
	d = aN
	az = ay
u:
	if aX == 1 {
		goto v
	}
	x = az
w:
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(x)
	if x == -9999999 {
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cv != 46 {
		goto a
	}
	O = 1
	aY = d + O
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aZ == 48 {
		goto x
	}
	R = aZ
	S = O
	a3 = aY
y:
	if uint32((R-48)&255) <= 9 {
		goto z
	}
	bd = S
	aA = 0
	e = a3
A:
	if bd == 1 {
		goto B
	}
	y = aA
C:
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(y)
	if y == -9999999 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cw != 46 {
		goto a
	}
	V = 1
	be = e + V
	*(*int32)(unsafe.Add(a, uint32(l0))) = be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bf == 48 {
		goto D
	}
	bj = be
	Y = V
	Z = bf
E:
	if uint32((Z-48)&255) <= 9 {
		goto F
	}
	bt = bj
	bu = Y
	aB = 0
G:
	if bu == 1 {
		goto H
	}
	z = aB
I:
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(z)
	if z != -9999999 {
		r = bt
		goto o
	}
	goto a
r:
	H = G
J:
	aK = 1
	aL = H + h + aK
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	I = H + aK
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aM == 48 {
		H = I
		goto J
	}
	J = aM
	K = I
	aN = I + h
	goto s
t:
	aO = J
	L = K
	aP = 0
K:
	aQ = 1
	aR = L + h + aQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR
	aS = 10
	aT = 48
	aU = 255
	aV = aP*aS + (aO-aT)&aU
	N = L + aQ
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if uint32((aW-aT)&aU) < uint32(aS) {
		aO = aW
		L = N
		aP = aV
		goto K
	}
	aX = N
	d = N + h
	az = base.I64_extend_i32_s(aV)
	goto u
v:
	x = -9999999
	goto w
x:
	P = O
L:
	a0 = 1
	a1 = P + d + a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
	Q = P + a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if a2 == 48 {
		P = Q
		goto L
	}
	R = a2
	S = Q
	a3 = Q + d
	goto y
z:
	a4 = R
	T = S
	a5 = 0
M:
	a6 = 1
	a7 = T + d + a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	a8 = 10
	a9 = 48
	ba = 255
	bb = a5*a8 + (a4-a9)&ba
	U = T + a6
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if uint32((bc-a9)&ba) < uint32(a8) {
		a4 = bc
		T = U
		a5 = bb
		goto M
	}
	bd = U
	aA = base.I64_extend_i32_s(bb)
	e = U + d
	goto A
B:
	y = -9999999
	goto C
D:
	W = V
N:
	bg = 1
	bh = W + e + bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh
	X = W + bg
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if bi == 48 {
		W = X
		goto N
	}
	bj = X + e
	Y = X
	Z = bi
	goto E
F:
	aa = Y
	bk = 0
	bl = Z
O:
	bm = 1
	bn = aa + e + bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn
	bo = 10
	bp = 48
	bq = 255
	br = bk*bo + (bl-bp)&bq
	ab = aa + bm
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if uint32((bs-bp)&bq) < uint32(bo) {
		aa = ab
		bk = br
		bl = bs
		goto O
	}
	bt = ab + e
	bu = ab
	aB = base.I64_extend_i32_s(br)
	goto G
H:
	z = -9999999
	goto I
g:
	ac = bv
	o = n
	goto h
i:
	p = o + 1
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	by = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bz = p + 1
	if by == 48 {
		p = bz
		goto P
	}
	ad = bz - 1
	ae = by
	goto j
k:
	q = ad + 1
	bA = ae
	bB = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	bC = 10
	bD = 48
	bE = 255
	bF = bB*bC + (bA-bD)&bE
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bH = q + 1
	if uint32((bG-bD)&bE) < uint32(bC) {
		q = bH
		bA = bG
		bB = bF
		goto Q
	}
	af = bH - 1
	aC = base.I64_extend_i32_s(bF)
	goto l
m:
	A = -9999999
	goto n
p:
	s = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	g = 0
	aD = 4294967296
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch bI - 43 {
	case 0:
		aE = aD
		goto d
	default:
		ag = bI
		j = s
		aF = aD
	case 2:
		goto R
	}
S:
	if ag&255 == 48 {
		goto T
	}
	ah = j
	u = ag
U:
	k = -9999999
	if uint32((u-48)&255) <= 9 {
		goto V
	}
	c = ah
	bT = u
	B = g
W:
	if c == j {
		i = k
		goto b
	}
	if B == -9999999 {
		i = k
		goto b
	}
	if bT&255 != 58 {
		goto X
	}
	aj = 1
	bU = c + aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bV == 48 {
		goto Y
	}
	am = aj
	w = bV
	bZ = bU
Z:
	if 9 < uint32((w-48)&255) {
		goto aa
	}
	an = am
	b0 = w
	b1 = 0
ab:
	b2 = 1
	b3 = c + an + b2
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3
	b4 = 10
	b5 = 48
	b6 = 255
	b7 = b1*b4 + (b0-b5)&b6
	ao = an + b2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if uint32((ap-b5)&b6) < uint32(b4) {
		an = ao
		b0 = ap
		b1 = b7
		goto ab
	}
	b8 = ao
	b9 = ap
	aG = base.I64_extend_i32_s(b7)
	f = c + ao
ac:
	if b8 == 1 {
		goto ad
	}
	l = aG
ae:
	if l == -9999999 {
		i = k
		goto b
	}
	if b9&255 != 58 {
		goto af
	}
	aq = 1
	ca = f + aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cb == 48 {
		goto ag
	}
	at = aq
	au = cb
	cf = ca
ah:
	if 9 < uint32((au-48)&255) {
		goto ai
	}
	av = at
	cg = au
	ch = 0
aj:
	ci = 1
	cj = f + av + ci
	*(*int32)(unsafe.Add(a, uint32(l0))) = cj
	ck = 10
	cl = 48
	cm = 255
	cn = ch*ck + (cg-cl)&cm
	aw = av + ci
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if uint32((co-cl)&cm) < uint32(ck) {
		av = aw
		cg = co
		ch = cn
		goto aj
	}
	cp = aw
	aH = base.I64_extend_i32_s(cn)
	cq = f + aw
ak:
	if cp == 1 {
		goto al
	}
	C = aH
am:
	if C == -9999999 {
		i = k
		goto b
	}
	ax = cq
	D = C
	E = l
e:
	if ax == j {
		goto an
	}
	i = aF * (E*4294967236 + B*4294963696 - D) >> 32
b:
	F = i
ao:
	cr = base.I32_wrap_i64(F)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	if F == -9999999 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0 - cr
	goto q
d:
	bJ = r + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	ag = cz
	j = bJ
	aF = aE
	goto S
R:
	aE = -4294967296
	goto d
T:
	t = j + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bL = t + 1
	if bK == 48 {
		t = bL
		goto ap
	}
	ah = bL - 1
	u = bK
	goto U
V:
	v = ah + 1
	bM = u
	bN = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	bO = 10
	bP = 48
	bQ = 255
	bR = bN*bO + (bM-bP)&bQ
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bS = v + 1
	if uint32((ai-bP)&bQ) < uint32(bO) {
		v = bS
		bM = ai
		bN = bR
		goto aq
	}
	c = bS - 1
	bT = ai
	B = base.I64_extend_i32_s(bR)
	goto W
X:
	ax = c
	D = g
	E = g
	goto e
Y:
	ak = aj
ar:
	bW = 1
	bX = c + ak + bW
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX
	al = ak + bW
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if bY == 48 {
		ak = al
		goto ar
	}
	am = al
	w = bY
	bZ = c + al
	goto Z
aa:
	b8 = am
	b9 = w
	aG = g
	f = bZ
	goto ac
ad:
	l = -9999999
	goto ae
af:
	ax = f
	D = g
	E = l
	goto e
ag:
	ar = aq
as:
	cc = 1
	cd = f + ar + cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd
	as = ar + cc
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ce == 48 {
		ar = as
		goto as
	}
	at = as
	au = ce
	cf = f + as
	goto ah
ai:
	cp = at
	aH = g
	cq = cf
	goto ak
al:
	C = -9999999
	goto am
an:
	F = -9999999
	goto ao
}
func Fn335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, aP, P, v, Q, R, i, S, T, aQ, U, aR, c, aS, V, w int64
	var W, X, j, Y, Z, aT, aa, aU, d, aV, ab, x, ac, ad, k, ae int64
	var af, aW, ag, aX, e, aY, ah, y, ai, aj, l, ak, al, aZ, n, a0 int64
	var am, z, an, ao, o, ap, aq, a1, ar, p, A, as, at, au, B, f int64
	var av, aw, ax, ay, C, D, q, r, g, s, az, aA, a2, a3, E, aB int64
	var aC, a4, F, aD, G, aE, aF, H, I, t, a5, a6, aG, a7, J, K int64
	var aH, b, a8, aI, L, aJ, aK, u, aL, aM, a9 int64
	var ba, aN, N, bb, bc, aO, O int32
	h = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if h < 0 {
		goto d
	}
	i = h
e:
	if 1000000 <= i {
		goto f
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	c = aR
g:
	if c < 0 {
		goto h
	}
	j = c
i:
	if 60 <= j {
		goto j
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	d = aU
k:
	if d < 0 {
		goto l
	}
	k = d
m:
	if 60 <= k {
		goto n
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	e = aX
o:
	if e < 0 {
		goto p
	}
	l = e
q:
	if 24 <= l {
		goto r
	}
s:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n < 0 {
		goto t
	}
	o = n
u:
	if 12 <= o {
		goto v
	}
w:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if p <= 0 {
		goto x
	}
	B = ar
	f = p
y:
	if 13 <= f {
		goto z
	}
	C = B
	D = f
A:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if ba != 0 {
		goto B
	}
	if 0 <= r {
		b = q
		goto a
	}
	aD = C
	G = D
	aE = q
	aF = r
C:
	H = G - 1
	bc = base.B2i32(H <= 0)
	if H <= 0 {
		goto D
	}
	I = H
E:
	t = aD - base.I64_extend_i32_u(bc)
	if t&3 == 0 {
		goto F
	}
G:
	O = 9748688
b:
	aG = aE - 1
	a7 = int64(*(*int32)(unsafe.Add(a, uint32(O+base.I32_wrap_i64(I)<<2))))
	J = aF + a7
	if J < 0 {
		aD = t
		G = I
		aE = aG
		aF = J
		goto C
	}
	K = aG
	aH = J
H:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aH
	b = K
a:
	if b < 0 {
		goto I
	}
	u = b
J:
	if 12 <= u {
		goto K
	}
L:
	return
d:
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	P = -1
	v = 1000000
	Q = base.I64_div_u_s(h^P, v)
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = aP + (Q ^ P)
	R = h + Q*v + v
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = R
	i = R
	goto e
f:
	S = 1000000
	T = base.I64_div_u_s(i, S)
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	U = T + aQ
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = i - T*S
	c = U
	goto g
h:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	V = -1
	w = 60
	W = base.I64_div_u_s(c^V, w)
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = aS + (W ^ V)
	X = c + W*w + w
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = X
	j = X
	goto i
j:
	Y = 60
	Z = base.I64_div_u_s(j, Y)
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aa = Z + aT
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = j - Z*Y
	d = aa
	goto k
l:
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ab = -1
	x = 60
	ac = base.I64_div_u_s(d^ab, x)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = aV + (ac ^ ab)
	ad = d + ac*x + x
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = ad
	k = ad
	goto m
n:
	ae = 60
	af = base.I64_div_u_s(k, ae)
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ag = af + aW
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = k - af*ae
	e = ag
	goto o
p:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ah = -1
	y = 24
	ai = base.I64_div_u_s(e^ah, y)
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aY + (ai ^ ah)
	aj = e + ai*y + y
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = aj
	l = aj
	goto q
r:
	ak = 24
	al = base.I64_div_u_s(l, ak)
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = al + aZ
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = l - al*ak
	goto s
t:
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	am = -1
	z = 12
	an = base.I64_div_u_s(n^am, z)
	*(*int64)(unsafe.Add(a, uint32(l1))) = a0 + (an ^ am)
	ao = n + an*z + z
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ao
	o = ao
	goto u
v:
	ap = 12
	aq = base.I64_div_u_s(o, ap)
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aq + a1
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = o - aq*ap
	goto w
x:
	A = 12
	as = base.I64_div_s(0-p, A)
	at = ar + (as ^ -1)
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	au = p + as*A + A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	B = at
	f = au
	goto y
z:
	av = 12
	aw = base.I64_div_u_s(f, av)
	ax = B + aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	ay = f - aw*av
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	C = ax
	D = ay
	goto A
B:
	if 0 <= r {
		b = q
		goto a
	}
	g = C
	s = D
	az = q
	aA = r
M:
	if g&3 == 0 {
		goto N
	}
O:
	N = 9748688
c:
	E = s + 1
	bb = base.B2i32(12 < E)
	if 12 < E {
		goto P
	}
	aB = E
Q:
	aC = az - 1
	a4 = int64(*(*int32)(unsafe.Add(a, uint32(N+base.I32_wrap_i64(s)<<2))))
	F = aA + a4
	if F < 0 {
		g = g + base.I64_extend_i32_u(bb)
		s = aB
		az = aC
		aA = F
		goto M
	}
	K = aC
	aH = F
	goto H
N:
	a2 = base.I64_rem_s(g, int64(400))
	aN = 9748624
	a3 = base.I64_rem_s(g, int64(100))
	if a3 != 0 {
		N = aN
		goto c
	}
	if a2 == 0 {
		N = aN
		goto c
	}
	goto O
P:
	aB = s - 11
	goto Q
D:
	I = G + 11
	goto E
F:
	a5 = base.I64_rem_s(t, int64(400))
	aO = 9748624
	a6 = base.I64_rem_s(t, int64(100))
	if a6 != 0 {
		O = aO
		goto b
	}
	if a5 == 0 {
		O = aO
		goto b
	}
	goto G
I:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	aI = -1
	L = 12
	aJ = base.I64_div_u_s(b^aI, L)
	*(*int64)(unsafe.Add(a, uint32(l1))) = a8 + (aJ ^ aI)
	aK = b + aJ*L + L
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aK
	u = aK
	goto J
K:
	aL = 12
	aM = base.I64_div_u_s(u, aL)
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aM + a9
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = u - aM*aL
	goto L
}
func Fn341(m *base.Module, l0 int32) {
	a := m.M
	var aE, b, s, t, aF, u, v, w, aG, aH, aI, x, y, z, aJ, g int32
	var A, aK, B, C, aL, aM, aN, D, E, aO, aP, aQ, F int32
	var c, G, h, H, I, J, K, L, i, N, O, P, d, aR, Q, aS int64
	var aT, j, aU, aV, R, S, T, U, V, W, X, aW, aX, aY, k, l int64
	var Y, Z, aa, ab, ac, n, ad, ae, af, e, aZ, ag, a0, a1, o, a2 int64
	var a3, ah, ai, aj, ak, al, am, an, a4, p, ao, ap, aq, ar, as, q int64
	var at, au, av, f, a5, aw, a6, a7, r, a8, a9, ax, ay, az, aA, aB int64
	var aC, aD, ba int64
	aE = m.G0
	b = aE - 16
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch aF - 1 {
	case 0, 1:
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		u = 3600
		G = base.I64_extend_i32_s(s*u) + (c + base.I64_extend_i32_s(t))
		h = 86400
		H = base.I64_div_s(G, h)
		I = G - H*h
		J = I >> 63
		K = J&h + I
		v = base.I32_wrap_i64(K)
		w = 60
		aG = base.I32_rem_u_s(v, w)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(aG)
		aH = base.I32_div_u_s(v, u)
		L = base.I64_extend_i32_u(aH)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
		aI = base.I32_div_s(base.I32_wrap_i64(L*4294963696+K), w)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(aI)
		i = H + J
		N = i + 719468
		if i < -719468 {
			O = i + 573372
		} else {
			O = N
		}
		P = base.I64_div_s(O, int64(146097))
		d = P*-146097 + N
		aR = base.I64_div_u_s(d, int64(36524))
		Q = 1460
		aS = base.I64_div_u_s(d, Q)
		aT = base.I64_div_u_s(d, int64(146096))
		j = d + aR - (aS + aT)
		aU = base.I64_div_u_s(j, Q)
		aV = base.I64_div_u_s(j, int64(36500))
		R = base.I64_div_u_s(j, int64(365))
		S = d - aU + aV + R*-365
		T = S*5 + 2
		if uint64(T) < 1530 {
			U = 3
		} else {
			U = -9
		}
		V = 153
		W = base.I64_div_u_s(T, V)
		X = U + W
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
		aW = base.I64_div_u_s(W*V+2, int64(5))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S - aW + 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(base.B2i32(X < 3)) + (R + P*400)
	case 2:
		x = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
		y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		z = b + 12
		aJ = m.G0
		g = aJ - 16
		m.G0 = g
		if y == x {
		} else {
			A = Fn309(m, y, c, g+8)
			a = m.M
			if A == 0 {
			} else {
				if z != 0 {
					aK = *(*int32)(unsafe.Add(a, uint32(A)))
					*(*int32)(unsafe.Add(a, uint32(z))) = aK
				} else {
				}
			}
		}
		m.G0 = g + 16
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		aX = *(*int64)(unsafe.Add(a, uint32(l0)+176))
		aY = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
		k = aX + aY
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = k
		l = 86400
		Y = base.I64_div_s(k, l)
		Z = k - Y*l
		aa = Z >> 63
		ab = aa&l + Z
		B = base.I32_wrap_i64(ab)
		C = 60
		aL = base.I32_rem_u_s(B, C)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(aL)
		aM = base.I32_div_u_s(B, int32(3600))
		ac = base.I64_extend_i32_u(aM)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
		aN = base.I32_div_s(base.I32_wrap_i64(ac*4294963696+ab), C)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(aN)
		n = Y + aa
		ad = n + 719468
		if n < -719468 {
			ae = n + 573372
		} else {
			ae = ad
		}
		af = base.I64_div_s(ae, int64(146097))
		e = af*-146097 + ad
		aZ = base.I64_div_u_s(e, int64(36524))
		ag = 1460
		a0 = base.I64_div_u_s(e, ag)
		a1 = base.I64_div_u_s(e, int64(146096))
		o = e + aZ - (a0 + a1)
		a2 = base.I64_div_u_s(o, ag)
		a3 = base.I64_div_u_s(o, int64(36500))
		ah = base.I64_div_u_s(o, int64(365))
		ai = e - a2 + a3 + ah*-365
		aj = ai*5 + 2
		if uint64(aj) < 1530 {
			ak = 3
		} else {
			ak = -9
		}
		al = 153
		am = base.I64_div_u_s(aj, al)
		an = ak + am
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
		a4 = base.I64_div_u_s(am*al+2, int64(5))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai - a4 + 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(base.B2i32(an < 3)) + (ah + af*400)
	default:
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		p = 86400
		ao = base.I64_div_s(c, p)
		ap = c - ao*p
		aq = ap >> 63
		ar = aq&p + ap
		D = base.I32_wrap_i64(ar)
		E = 60
		aO = base.I32_rem_u_s(D, E)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(aO)
		aP = base.I32_div_u_s(D, int32(3600))
		as = base.I64_extend_i32_u(aP)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = as
		aQ = base.I32_div_s(base.I32_wrap_i64(as*4294963696+ar), E)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(aQ)
		q = ao + aq
		at = q + 719468
		if q < -719468 {
			au = q + 573372
		} else {
			au = at
		}
		av = base.I64_div_s(au, int64(146097))
		f = av*-146097 + at
		a5 = base.I64_div_u_s(f, int64(36524))
		aw = 1460
		a6 = base.I64_div_u_s(f, aw)
		a7 = base.I64_div_u_s(f, int64(146096))
		r = f + a5 - (a6 + a7)
		a8 = base.I64_div_u_s(r, aw)
		a9 = base.I64_div_u_s(r, int64(36500))
		ax = base.I64_div_u_s(r, int64(365))
		ay = f - a8 + a9 + ax*-365
		az = ay*5 + 2
		if uint64(az) < 1530 {
			aA = 3
		} else {
			aA = -9
		}
		aB = 153
		aC = base.I64_div_u_s(az, aB)
		aD = aA + aC
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
		ba = base.I64_div_u_s(aC*aB+2, int64(5))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ay - ba + 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(base.B2i32(aD < 3)) + (ax + av*400)
	}
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = t
	m.G0 = b + 16
	return
}
func Fn445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, ao, b, B, ap, i, aq, d, C, x, c, j, ar, D, as, y int32
	var z, E, F, G, k, H, l, I, at, au, J, av, K, aw, L, ax int32
	var ay, az, N, n, h, o, aA, O, aB, aC, P, aD, p, Q, aE, aF int32
	var R, A, S, T, U, aG, aH, q, r, aI, V, aJ, aK, W, aL, aM int32
	var aN, X, Y, aO, aP, aQ, s, aR, aS, aT, aU, aV, Z, aW, aa, ab int32
	var aX, e, ac, aY, t, aZ, a0, ad, a1, ae, a2, af, ag, a3, f, ah int32
	var a4, u, a5, a6, ai, a7, a8, a9, ba, aj, bb, ak, al, bc, g, am int32
	var bd, v, be, bf, an, bg, bh int32
	w = 0
	ao = m.G0
	b = ao - 4128
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto k
	}
	d = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto l
	}
	J = C
m:
	if J&255 == 6 {
		goto n
	}
	K = Fn9542(m, d, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K != 0 {
		N = K
		goto h
	}
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if L == 0 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn9525(m, 5, 1, ay+16, 0, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 4128
	return
k:
	Fn9524(m, 2, 3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		goto b
	}
a:
	return
c:
	o = l0 - -64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aA != 6 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != 0 {
		p = P
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, 12))
	R = 0
	A = aD
q:
	if B == 2 {
		q = 1
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if S == 3 {
		q = 1
		goto e
	}
	if S != 2 {
		goto r
	}
	q = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	r = Fn516(m, n, h, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if r == 0 {
		goto s
	}
	if A == 0 {
		goto t
	}
	W = R + 16
	aL = Fn27955(m, W)
	a = m.M
	if aL != A {
		goto u
	}
	aM = Fn8905(m, W, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto v
	}
	X = 2
	Y = 8738233
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn443(m, 2, X, 8580213, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	if h == 0 {
		goto b
	}
	Fn17028(m, r)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
h:
	n = 0
	h = N
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == 0 {
		n = x
		h = w
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if j == c {
		n = x
		h = w
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ar&1 != 0 {
		goto x
	}
	G = j
y:
	k = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(k == c)
	if k == c {
		l = H
		goto f
	}
	if k != 0 {
		G = k
		goto y
	}
	l = H
f:
	I = l
z:
	if I != 0 {
		goto A
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	J = au
	goto m
x:
	D = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if D == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+288))
	y = as
	z = D - 1
C:
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	F = base.B2i32(E == c)
	if E == c {
		l = F
		goto f
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto C
	}
	l = F
	goto f
B:
	I = 0
	goto z
A:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	n = at
	h = w
	goto c
n:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	N = av
	goto h
o:
	Fn9525(m, 9, 1, 0, 34, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = Fn27955(m, p+16)
	a = m.M
	if Q == aE {
		R = p
		A = Q
		goto q
	}
	Fn9525(m, 9, 2, 0, 16, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
p:
	O = Fn9542(m, o, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if O != 0 {
		p = O
		goto i
	}
	Fn9525(m, 9, 2, 0, 16, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
r:
	T = l0 + 80
	U = Fn9545(m, T, 3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if U != 2 {
		q = base.B2i32(U != 0)
		goto e
	}
	Fn9525(m, 9, 3, 0, 2, T)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
s:
	V = 0
	Fn8924(m, V, 2, 8897616, V)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
j:
	s = Fn14281(m, b+32, 8425703)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s != 0 {
		goto D
	}
	ae = Fn14949(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ae != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	Fn8924(m, 0, 2, 8568034, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
g:
	a9 = Fn14230(m, s)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto d
	}
	aj = Fn14949(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aj == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if ak == 0 {
		goto G
	}
	g = ak
H:
	am = aj
I:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+64))
	v = base.I32_rem_s(bd+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = v
	be = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if be == v {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g+v<<2))) = am
	an = Fn14949(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if an != 0 {
		am = an
		goto I
	}
	goto d
t:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(aK)
	goto j
v:
	aP = Fn8907(m, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto d
	}
	goto j
u:
	X = 1
	Y = 8540414
	goto w
D:
	if q == 0 {
		goto L
	}
M:
	aU = Fn16152(m, s, r)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto g
	}
N:
	Z = Fn14949(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if Z == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if aa == 0 {
		goto O
	}
	e = aa
P:
	ac = Z
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+64))
	t = base.I32_rem_s(aY+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = t
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aZ == t {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(e+t<<2))) = ac
	ad = Fn14949(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ad != 0 {
		ac = ad
		goto Q
	}
	goto g
L:
	aS = Fn16529(m, s, r)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto N
	}
	goto M
O:
	ab = Fn9514(m, 1, 72)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = ab
	e = ab
	goto P
R:
	a0 = base.I32_rem_s(base.I32_extend8_s(t+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = a0
	goto S
E:
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	if af == 0 {
		goto T
	}
	f = af
U:
	ah = ae
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	u = base.I32_rem_s(a4+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = u
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if a5 == u {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(f+u<<2))) = ah
	ai = Fn14949(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ai != 0 {
		ah = ai
		goto V
	}
	goto F
T:
	ag = Fn9514(m, 1, 72)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = ag
	f = ag
	goto U
W:
	a6 = base.I32_rem_s(base.I32_extend8_s(u+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = a6
	goto X
G:
	al = Fn9514(m, 1, 72)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = al
	g = al
	goto H
J:
	bf = base.I32_rem_s(base.I32_extend8_s(v+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bf
	goto K
}
func Fn489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, S, b, T, U, V, W, w, u, X, Y, x, Z, d, aa, ab int32
	var ac, v, y, ad, ae, k, af, z, ag, ah, ai, g, aj, ak, al, am int32
	var e, A, an, B, C, ao, h, D, ap, s, aq, ar, E, F, as, G int32
	var c, at, H, au, av, aw, ax, I, ay, J, az, K, aA, L, N, aB int32
	var i, O, aC, t, aD, aE, P, Q, aF, l, aG, aH, n, aI, aJ, j int32
	var aK, R, aL, aM, o, aN, aO, aP, p, aQ, aR, aS, q, r, aT, aU int32
	var aV int32
	f = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 76
	U = Fn9560(m, T, 9287484, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = 0
	u = Fn526(m, W, w, 9355702, w, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	d = Fn15648(m, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto b
	}
	ab = Fn14985(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab <= 0 {
		e = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ad = Fn16395(m, d, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		e = f
		goto b
	}
	if v == 0 {
		g = f
		goto f
	}
	k = Fn539(m, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	if y != 4 {
		g = k
		goto f
	}
	ah = Fn16397(m, d, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		e = k
		goto b
	}
	g = k
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = Fn14986(m, d, 0, b+48, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 < al {
		goto l
	}
	e = g
b:
	A = Fn14949(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if A == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if B == 0 {
		goto n
	}
	h = B
o:
	D = A
p:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = base.I32_rem_s(ap+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = s
	aq = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aq == s {
		goto q
	}
r:
	E = 2
	*(*int32)(unsafe.Add(a, uint32(h+s<<(uint(E)%32)))) = D
	F = Fn14949(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if F != 0 {
		D = F
		goto p
	}
	q = E
	r = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	Fn541(m, r)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15645(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15598(m, u)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	m.G0 = b + 80
	return
a:
	return
j:
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	if Y == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
s:
	x = 0
	Fn8924(m, x, 2, 8408885, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto t
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c = Fn9485(m, G&-8+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	H = c + 16
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aw = Fn14986(m, d, H, b+48, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw <= 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH != 1 {
		goto g
	}
	n = Fn9490(m, c, 1, l, 24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aJ & -513
	o = n
h:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(o+aN)+16)) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aQ != 0 {
		goto v
	}
	Fn11797(m, p+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = o
i:
	q = 3
	r = g
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	z = 0
	Fn8924(m, z, 2, 8572858, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = z
	goto b
m:
	q = 2
	r = e
	goto c
n:
	C = Fn9514(m, 1, 72)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = C
	h = C
	goto o
q:
	ar = base.I32_rem_s(base.I32_extend8_s(s+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ar
	goto r
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I&64 != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto d
	}
	if I&128 != 0 {
		goto w
	}
	Fn9438(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	K = Fn14949(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if K == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	if L == 0 {
		goto y
	}
	i = L
z:
	O = K
A:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+64))
	t = base.I32_rem_s(aC+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = t
	aD = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aD == t {
		goto B
	}
C:
	P = 2
	*(*int32)(unsafe.Add(a, uint32(i+t<<(uint(P)%32)))) = O
	Q = Fn14949(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if Q != 0 {
		O = Q
		goto A
	}
	q = P
	r = g
	goto c
w:
	Fn27978(m, c)
	a = m.M
	goto d
x:
	q = 2
	r = g
	goto c
y:
	N = Fn9514(m, 1, 72)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = N
	i = N
	goto z
B:
	aE = base.I32_rem_s(base.I32_extend8_s(t+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aE
	goto C
g:
	j = Fn9485(m, l&-8+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	R = l + 1
	if R != 0 {
		goto D
	}
E:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&64 != 0 {
		o = j
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM - 1
	o = j
	goto h
D:
	base.MemoryCopy(m, j+16, H, R)
	goto E
v:
	Fn9637(m, p, o)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, V, e, w, W, r, X, Y, x, y, Z, z, A, B, aa, s int32
	var ab, ac, C, ad, ae, j, k, l, n, af, d, ag, ah, ai, aj, g int32
	var ak, D, al, am, an, ao, E, ap, o, t, F, G, aq, ar, b, p int32
	var H, I, as, at, au, u, J, f, K, L, N, av, aw, c, v, ax int32
	var ay, az, h, aA, O, aB, aC, P, aD, aE, aF, aG, Q, aH, aI, aJ int32
	var aK, aL, R, q, aM, aN, S, aO, aP, aQ, aR, aS, T, aT, U, aU int32
	var aV, aW, aX, aY, aZ int32
	_, _, _, _ = aE, aI, aK, aP
	i = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w&-2 != 2 {
		goto l
	}
	r = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto m
	}
	x = 1
	y = Fn9542(m, r, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y != 0 {
		z = y
		goto h
	}
	j = r
	k = 9
	l = x
	n = 4
f:
	Fn9525(m, k, l, 0, n, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
i:
	m.G0 = e + 16
	return
g:
	d = Fn640(m, z, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah + 1
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = Fn11253(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	D = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if D != 0 {
		goto j
	}
	if uint32(aj-32) < 4294967263 {
		goto j
	}
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(al)
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	o = am
o:
	t = *(*int32)(unsafe.Add(a, uint32(A)))
	F = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if F == 0 {
		goto b
	}
	G = ai & 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b = ar
	p = 0
	H = i
	I = F
p:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if as&4 != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = au
	J = p
	f = at
	K = b + 24
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L != 6 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	c = 0
	v = aw
t:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	h = Fn624(m, ax, v+16, ay, 0, (aq^-1)<<11&1073741824, o, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= h {
		goto u
	}
	if h != -1 {
		goto v
	}
	if G == 0 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aG != 0 {
		goto w
	}
x:
	if f != 0 {
		goto y
	}
	aK = Fn11302(m, g, u, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	if c == 0 {
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aR&64 != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aS - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	U = I - 1
	if U != 0 {
		b = K
		p = J
		H = f
		I = U
		goto p
	}
b:
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	if aU != o {
		goto z
	}
A:
	*(*uint8)(unsafe.Add(a, _consts[8])) = uint8(D)
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	if aW != 0 {
		goto B
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aZ - 1
	goto i
l:
	Fn9524(m, 2, 3)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		j = i
		k = 1
		l = i
		n = 0
		goto f
	}
a:
	return
h:
	A = l0 - -64
	B = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa != 7 {
		goto C
	}
	if w == 2 {
		goto g
	}
	s = l0 + 80
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ab == 4 {
		goto D
	}
	C = 3
	ad = Fn9548(m, s, e+12, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto g
	}
	j = s
	k = B
	l = C
	n = 0
	goto f
m:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	z = Y
	goto h
C:
	j = A
	k = B
	l = 2
	n = 6
	goto f
D:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
j:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, _consts[11]))
	E = Fn621(m, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if E != 0 {
		o = E
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	goto k
q:
	u = p
	J = p + 1
	f = H
	K = b + 16
	goto r
s:
	if L == 0 {
		goto d
	}
	N = Fn11646(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = N
	v = N
	goto t
E:
	aP = Fn11302(m, g, u, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
u:
	if h == 0 {
		goto F
	}
G:
	if G != 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aC != 0 {
		goto H
	}
I:
	if f == 0 {
		goto E
	}
	aE = Fn11285(m, g, f, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
F:
	O = 0
	Fn8924(m, O, 8, 8535820, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto G
H:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aD + 1
	goto I
e:
	*(*int32)(unsafe.Add(a, _consts[7])) = q
	if c == 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
J:
	q = 5
	goto e
K:
	q = 3
	goto e
L:
	q = 2
	goto e
M:
	if uint32(h+23) < 21 {
		goto N
	}
	R = 1
O:
	q = R
	goto e
v:
	switch h + 53 {
	case 0:
		goto K
	default:
		goto M
	case 6:
		goto L
	case 17:
		goto J
	}
w:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH + 1
	goto x
y:
	aI = Fn11285(m, g, f, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
N:
	R = 4
	goto O
z:
	Fn622(m, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto k
}
func Fn923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, S, T, U, r, V, n, W, s, X, j, Y, f, Z, t int32
	var o, y, u, aa, b, z, A, ab, ac, e, B, p, ad, ae, C, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, v, k, ap, D, aq, ar, as int32
	var E, at, au, av, F, G, H, l, aw, I, ax, ay, az, J, aA, aB int32
	var aC, K, L, N, h, i, aD, O, aE, aF, aG, P, aH, aI, aJ, Q int32
	var w, x, aK, aL, aM, q, aN, aO, aP, aQ, d, aR, R, aS int32
	g = m.G0
	c = g + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g + -12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g + -8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + -4
	T = Fn9560(m, S, 8709025, g+-48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(r-10) <= 4294967286 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if 251 <= uint32(n) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+48))
	X = base.I32_div_u_s(s, int32(100))
	j = s + X + 600
	if base.B2i32(uint32(s) <= uint32(j))&base.B2i32(uint32(j) < 4294967272) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	f = Fn9497(m, j&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	o = g + -20
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	u = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aa = m.G0
	b = aa - 48
	m.G0 = b
	if 250 < uint32(n) {
		goto l
	}
	if t == 0 {
		goto m
	}
	if o == 0 {
		goto n
	}
	if y == 0 {
		goto o
	}
	if uint32(r-10) < 4294967287 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	if n != 0 {
		goto q
	}
	z = 30
r:
	A = Fn12117(m, b, r, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e == 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B != b {
		d = -2
		goto b
	}
	p = -1
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch ad - 1 {
	case 0, 2:
		h = e
		i = p
		goto d
	case 1:
		goto t
	case 3:
		goto u
	default:
	}
	h = e
	i = 0
d:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD != b {
		d = i
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if O != 0 {
		goto v
	}
w:
	P = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if P != 0 {
		goto x
	}
y:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Q == 0 {
		q = i
		goto e
	}
	w = Q
	x = i
g:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.T0[aL].(func(*base.Module, int32, int32))(m, aK, w)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = x
e:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.T0[aP].(func(*base.Module, int32, int32))(m, aN, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = q
b:
	m.G0 = b + 48
	if d != 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(R+t))) = uint8(aS)
c:
	m.G0 = c - -64
	return
a:
	return
i:
	Fn9533(m, 2, 9159726, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
j:
	Fn9533(m, 3, 9207797, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = -25
	Fn9533(m, 1, 8427739, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
l:
	d = -2
	goto b
m:
	d = -2
	goto b
n:
	d = -2
	goto b
o:
	d = -2
	goto b
p:
	d = -2
	goto b
q:
	z = n
	goto r
s:
	d = -2
	goto b
h:
	af = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != af {
		h = e
		i = p
		goto d
	}
	ag = Fn12121(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if N == 0 {
		d = p
		goto b
	}
	h = N
	i = p
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	C = u
	goto h
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = ae
	goto h
A:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if uint32(aj) <= 255 {
		goto B
	}
C:
	al = *(*int32)(unsafe.Add(a, uint32(e)+80))
	am = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if al < am {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(o))) = an - ao
	v = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k == v {
		d = v
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if ap != b {
		d = v
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if D != 0 {
		goto D
	}
E:
	E = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if E != 0 {
		goto F
	}
G:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if G != 0 {
		w = G
		x = F
		goto g
	}
	q = F
	goto e
f:
	H = -8
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l == 0 {
		d = H
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw != b {
		d = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if I != 0 {
		goto H
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if J != 0 {
		goto J
	}
K:
	K = -8
	L = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if L != 0 {
		w = L
		x = K
		goto g
	}
	q = K
	goto e
B:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if 0 < ak {
		goto f
	}
	goto C
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.T0[ar].(func(*base.Module, int32, int32))(m, aq, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto E
F:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.T0[au].(func(*base.Module, int32, int32))(m, at, E)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto G
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.T0[ay].(func(*base.Module, int32, int32))(m, ax, I)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto I
J:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.T0[aB].(func(*base.Module, int32, int32))(m, aA, J)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto K
v:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.T0[aF].(func(*base.Module, int32, int32))(m, aE, O)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto w
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.T0[aI].(func(*base.Module, int32, int32))(m, aH, P)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto y
z:
	Fn9438(m, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
}
func Fn1362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, z, X, b, Y, Z, A, aa, g, B, ab, k, u, v, C, ac int32
	var ad, D, ae, d, E, t, F, af, ag, G, H, w, x, c, ah, ai int32
	var aj, ak, I, J, l, n, al, K, L, y, o, p, am, N, O, P int32
	var q, r, an, Q, R, h, ao, S, s, ap, T, i, aq, U, ar, e int32
	var as, V, at, j, au, W, av, aw, ax int32
	var ay, az, aA, aB, aC int64
	f = 0
	if l0 == f {
		b = f
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		b = f
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	b = X
d:
	if b == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch Z - 2 {
	case 0:
		t = f
		goto c
	case 1:
		goto g
	case 2:
		goto h
	case 3, 5, 10, 15:
		goto i
	case 4, 13, 14:
		goto j
	case 6:
		goto k
	case 7, 11:
		goto l
	case 8, 12:
		goto m
	case 9:
		goto n
	case 16:
		goto o
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A == 0 {
		t = f
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	if aa != 2 {
		t = f
		goto c
	}
	g = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B == g {
		d = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ab != 13 {
		d = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k == 0 {
		d = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	if u == v {
		goto p
	}
	if u&1 != 0 {
		goto q
	}
	C = u
r:
	if C != 0 {
		d = g
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = Fn12625(m, ac, v)
	a = m.M
	if ad == 0 {
		d = g
		goto b
	}
	D = 1
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ae != 0 {
		d = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	d = D
b:
	E = d
s:
	t = E
c:
	F = Fn1361(m, b, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ag&64 != 0 {
		goto t
	}
	G = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	return 0
f:
	Fn1201(m, 11, 1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		return -1
	}
a:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ax = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	return 0
j:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = Fn9459(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+21)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	av = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = av
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(aw)
	return W
n:
	e = Fn9461(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+34)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aB = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	at = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(e)+32)) = uint16(at)
	return V
l:
	i = Fn9460(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+25)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aA = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aA
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(ar)
	return U
k:
	s = Fn9460(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 8389754676499669795
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	return T
h:
	h = Fn9460(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+30)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ay = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(h)+22)) = az
	return S
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = Fn27955(m, P)
	a = m.M
	r = Fn9485(m, q&-8+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	Q = r + 16
	if q != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(q+Q))) = uint8(R)
	return R
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		goto v
	}
	o = Fn27955(m, y)
	a = m.M
	p = Fn9485(m, o&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	N = p + 16
	if o != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(o+N))) = uint8(O)
	return O
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if w == 0 {
		goto e
	}
	x = Fn27955(m, w)
	a = m.M
	c = Fn9488(m, 1, x, 24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ai = 58
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ak)
	I = x + 1
	if I != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 0
p:
	E = 1
	goto s
q:
	C = 0
	goto r
t:
	G = 6
	goto u
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = Fn27955(m, J)
	a = m.M
	n = Fn9485(m, l&-8+24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	K = n + 16
	if l != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l+K))) = uint8(L)
	return L
A:
	base.MemoryCopy(m, c+22, w, I)
	goto B
C:
	base.MemoryCopy(m, K, J, l)
	goto D
y:
	base.MemoryCopy(m, N, y, o)
	goto z
w:
	base.MemoryCopy(m, Q, P, q)
	goto x
}
func Fn1942(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, b, am, E, an, f, ao, g, c, ap, aq, h, ar, F, as, p int32
	var q, G, H, I, i, J, j, K, L, r, at, d, e, au, av, k int32
	var aw, N, ax, s, t, O, P, Q, l, R, n, S, ay, u, T, az int32
	var U, V, W, aA, aB, aC, o, v, aD, aE, aF, aG, X, aH, aI, aJ int32
	var w, aK, aL, aM, aN, Y, aO, x, aP, aQ, aR, aS, Z, aT, y, aU int32
	var aV, aW, aX, aa, aY, z, aZ, a0, a1, a2, ab, a3, A, a4, a5, a6 int32
	var a7, ac, a8, B, a9, ba, bb, bc, ad, ae, bd, C, be, af, bf, bg int32
	var ag, bh, bi, D, ah, bj, ai, bk, aj, bl, bm, bn, ak, bo, bp, bq int32
	var br, bs, bt, bu, bv int32
	al = m.G0
	b = al - 32
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if am != 10 {
		goto o
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[25]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto p
	}
	r = c
q:
	if r != 0 {
		goto r
	}
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
o:
	E = 10
	Fn9524(m, E, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto b
	}
a:
	return
f:
	w = l0 + 96
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aK == 4 {
		goto s
	}
	aM = Fn9548(m, w, b+8, 4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto g
	}
	Y = 0
	Fn9525(m, 9, 4, Y, Y, w)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
r:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, aI+16, 0, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
c:
	v = l0 + 80
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aD == 4 {
		goto t
	}
	aF = Fn9548(m, v, b+12, 3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto f
	}
	X = 0
	Fn9525(m, 9, 3, X, X, v)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn9525(m, 3, 2, aB+16, 0, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
h:
	Fn9525(m, 9, U, 0, W, V)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
v:
	T = l0 - -64
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if az == 8 {
		o = T
		goto c
	}
	U = 2
	V = T
	W = 18
	goto h
i:
	e = l0 - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 8 {
		goto w
	}
	u = d
x:
	if u != 0 {
		goto u
	}
	U = 2
	V = e
	W = 18
	goto h
p:
	if c == 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if h == c {
		d = c
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ar&1 != 0 {
		goto y
	}
	I = h
z:
	i = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(i == c)
	if i == c {
		j = J
		goto d
	}
	if i != 0 {
		I = i
		goto z
	}
	j = J
d:
	K = j
A:
	L = *(*int32)(unsafe.Add(a, _consts[25]))
	if K != 0 {
		d = L
		goto i
	}
	r = L
	goto q
y:
	F = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if F == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+288))
	p = as
	q = F - 1
C:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = base.B2i32(G == c)
	if G == c {
		j = H
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto C
	}
	j = H
	goto d
B:
	K = 0
	goto A
w:
	if d == 0 {
		o = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if k == d {
		o = e
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aw&1 != 0 {
		goto D
	}
	Q = k
E:
	l = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(l == d)
	if l == d {
		n = R
		goto e
	}
	if l != 0 {
		Q = l
		goto E
	}
	n = R
e:
	S = n
F:
	if S != 0 {
		o = e
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[25]))
	u = ay
	goto x
D:
	N = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if N == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)+288))
	s = ax
	t = N - 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = base.B2i32(O == d)
	if O == d {
		n = P
		goto e
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto H
	}
	n = P
	goto e
G:
	S = 0
	goto F
t:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	goto f
g:
	x = l0 + 112
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aP == 4 {
		goto I
	}
	aR = Fn9548(m, x, b+28, 5)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto j
	}
	Z = 0
	Fn9525(m, 9, 5, Z, Z, x)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
s:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	goto g
j:
	y = l0 + 128
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aU == 4 {
		goto J
	}
	aW = Fn9548(m, y, b+24, 6)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto k
	}
	aa = 0
	Fn9525(m, 9, 6, aa, aa, y)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	goto j
k:
	z = l0 + 144
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if aZ == 4 {
		goto K
	}
	a1 = Fn9548(m, z, b+4, 7)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto l
	}
	ab = 0
	Fn9525(m, 9, 7, ab, ab, z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
J:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	goto k
l:
	A = l0 + 160
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if a4 == 4 {
		goto L
	}
	a6 = Fn9548(m, A, b, 8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto m
	}
	ac = 0
	Fn9525(m, 9, 8, ac, ac, A)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	goto l
m:
	B = l0 + 176
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if a9 == 4 {
		goto M
	}
	bb = Fn9548(m, B, b+20, 9)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto n
	}
	ad = 9
	ae = 0
	Fn9525(m, ad, ad, ae, ae, B)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	goto m
n:
	C = l0 + 192
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if be == 4 {
		goto N
	}
	bf = Fn9548(m, C, b+16, 10)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto O
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = bi
P:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah <= 0 {
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai <= 0 {
		goto R
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj <= 0 {
		goto S
	}
	if D <= 0 {
		goto T
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = 8
	bo = *(*int32)(unsafe.Add(a, uint32(bn-ak)))
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp-ak)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2134(m, bo, bq, br, bs, bt, bu, ah, ai, aj, D)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
M:
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	goto n
N:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	D = af
	goto P
O:
	ag = 0
	Fn9525(m, 9, 10, ag, ag, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
Q:
	Fn9533(m, 7, 9211844, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
R:
	Fn9533(m, 8, 9211844, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
S:
	Fn9533(m, 9, 9211844, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
T:
	Fn9533(m, 10, 9211844, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, Y, Z, I, aa, u, J, K, d, L, N, O, b, v, w, c int32
	var x, y, z, o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, i int32
	var P, e, Q, am, f, A, p, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, j, B, ay, k, C, q, l, R, D, r, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, g, S, E, T, aK, F, s, n, U int32
	var G, t, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, h, V, H int32
	var W, aW int32
	X = m.G0
	m.G0 = X - 32
	Y = m.G0
	if Y < 0 {
		goto k
	}
	if l3|l4 < 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if Z == 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = u
	if u < l1 {
		goto n
	}
	J = u
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < K {
		goto p
	}
	d = K - 1
q:
	if d < 0 {
		goto e
	}
	L = 0
	if L < l2 {
		goto r
	}
	N = L
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2 < O {
		goto t
	}
	b = O - 1
u:
	w = d << 2
	x = d
	z = -1
	v = w
	c = x
	y = z
v:
	o = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if b < ab {
		i = o
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	if ac < b {
		i = o
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	if c < ad {
		i = o
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if ae < c {
		i = o
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if af != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+b<<2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+c))))
	i = al
a:
	if l3 != i {
		goto x
	}
	if y == -1 {
		goto e
	}
	e = y
y:
	Q = d + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if am <= Q {
		k = d
		goto g
	}
	f = Q
	A = d<<2 + 4
z:
	p = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if b < an {
		j = p
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	if ao < b {
		j = p
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	if f < ap {
		j = p
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if aq <= f-1 {
		j = p
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if ar != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+b<<2)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+f))))
	j = ax
b:
	if l3 == j {
		goto B
	}
	Fn2115(m, l0, f, b, l4)
	a = m.M
	B = f + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B < ay {
		f = B
		A = A + 4
		goto z
	}
	k = B - 1
g:
	if b <= 0 {
		goto h
	}
	if k < e {
		goto h
	}
	C = 1
	q = b - C
	l = e
	R = C
	D = e << 2
C:
	r = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if b <= az {
		g = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	if aA < q {
		g = r
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	if l < aB {
		g = r
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if aC < l {
		g = r
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if aD != 0 {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+q<<2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+l))))
	g = aJ
c:
	S = base.B2i32(g == l3) | base.B2i32(g == l4)
	if R != 0 {
		goto E
	}
	E = S
i:
	T = l + 1
	if k+C != T {
		l = T
		R = E
		D = D + 4
		goto C
	}
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aK-1 <= b {
		goto e
	}
	if k < e {
		goto e
	}
	F = 1
	s = b + F
	n = e
	U = F
	G = e << 2
F:
	t = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if s < aL {
		h = t
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	if aM <= b {
		h = t
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	if n < aN {
		h = t
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if aO < n {
		h = t
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if aP != 0 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+s<<2)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+n))))
	h = aV
d:
	V = base.B2i32(h == l3) | base.B2i32(h == l4)
	if U != 0 {
		goto H
	}
	H = V
j:
	W = n + 1
	if k+F != W {
		n = W
		U = H
		G = G + 4
		goto F
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27]))) = aa
f:
	aW = m.G0
	m.G0 = aW + 32
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I <= l4 {
		goto f
	}
	if I <= l3 {
		goto f
	}
	goto m
n:
	J = l1
	goto o
p:
	d = J
	goto q
r:
	N = l2
	goto s
t:
	b = N
	goto u
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+b<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+v)))
	i = ai
	goto a
x:
	Fn2115(m, l0, c, b, l4)
	a = m.M
	P = 0
	if P < c {
		w = v - 4
		x = c - 1
		z = c
		v = w
		c = x
		y = z
		goto v
	}
	e = P
	goto y
B:
	k = f - 1
	goto g
A:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	at = *(*int32)(unsafe.Add(a, uint32(as+b<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(at+A)))
	j = au
	goto b
D:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+q<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+D)))
	g = aG
	goto c
E:
	if S != 0 {
		E = 1
		goto i
	}
	Fn2128(m, l0, l, q, l3, l4)
	a = m.M
	E = 0
	goto i
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+s<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+G)))
	h = aS
	goto d
H:
	if V != 0 {
		H = 1
		goto j
	}
	Fn2128(m, l0, n, s, l3, l4)
	a = m.M
	H = 0
	goto j
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aa, aF, ab, o, ac, y, p, i, aG, z, ad, ae, A, q, B, aH int32
	var C, af, ag, D, r, E, aI, F, ah, ai, s, t, u, b, h, c int32
	var d, j, v, G, aj, ak, H, al, am, I, J, an, ao, ap, K, aq int32
	var ar, L, N, as, at, O, au, av, P, Q, aw, ax, ay, R, e, g int32
	var f, S, aJ, T, az, aA, U, w, V, aK, W, aB, aC, X, x, Y int32
	var aL, Z, aD, aE, k, l, n int32
	aa = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF + l2
	ab = l0 + 4
	o = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 3
	y = o & ac
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = (aa - l1) & ac
	if i == aa {
		b = l1
		h = l2
		c = o
		d = p
		j = y
	} else {
		if l2 < i {
			b = l1
			h = l2
			c = o
			d = p
			j = y
		} else {
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			z = aG<<24 | int32(uint32(o)>>8)
			ad = y + 1
			if ad == 4 {
				ae = (z*380141568 | int32(uint32(z*-862048943)>>17)) * 461845907
				A = ae
				q = base.I32_rotl(ae^p, int32(13))*5 - 430675100
				B = 0
			} else {
				A = z
				q = p
				B = ad
			}
			if i == 1 {
				s = A
				t = q
				u = B
			} else {
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				C = aH<<24 | int32(uint32(A)>>8)
				af = B + 1
				if af == 4 {
					ag = (C*380141568 | int32(uint32(C*-862048943)>>17)) * 461845907
					D = ag
					r = base.I32_rotl(ag^q, int32(13))*5 - 430675100
					E = 0
				} else {
					D = C
					r = q
					E = af
				}
				if i == 2 {
					s = D
					t = r
					u = E
				} else {
					aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					F = aI<<24 | int32(uint32(D)>>8)
					ah = E + 1
					if ah != 4 {
						s = F
						t = r
						u = ah
					} else {
						ai = (F*380141568 | int32(uint32(F*-862048943)>>17)) * 461845907
						s = ai
						t = base.I32_rotl(ai^r, int32(13))*5 - 430675100
						u = 0
					}
				}
			}
			b = l1 + i
			h = l2 - i
			c = s
			d = t
			j = u
		}
	}
	v = b + h&-4
	switch j - 1 {
	case 0:
		if h < 4 {
			e = b
			g = c
			f = d
		} else {
			N = b
			as = c
			at = d
			for {
				O = *(*int32)(unsafe.Add(a, uint32(N)))
				au = int32(uint32(as)>>24) | O<<8
				av = base.I32_rotl(at^(int32(uint32(au*-862048943)>>17)|au*380141568)*461845907, int32(13))*5 - 430675100
				P = N + 4
				if uint32(P) < uint32(v) {
					N = P
					as = O
					at = av
					continue
				}
				break
				break
			}
			e = P
			g = O
			f = av
		}
	case 1:
		if h < 4 {
			e = b
			g = c
			f = d
		} else {
			J = b
			an = c
			ao = d
			for {
				ap = 16
				K = *(*int32)(unsafe.Add(a, uint32(J)))
				aq = int32(uint32(an)>>(uint(ap)%32)) | K<<(uint(ap)%32)
				ar = base.I32_rotl(ao^(int32(uint32(aq*-862048943)>>17)|aq*380141568)*461845907, int32(13))*5 - 430675100
				L = J + 4
				if uint32(L) < uint32(v) {
					J = L
					an = K
					ao = ar
					continue
				}
				break
				break
			}
			e = L
			g = K
			f = ar
		}
	case 2:
		if h < 4 {
			e = b
			g = c
			f = d
		} else {
			G = b
			aj = c
			ak = d
			for {
				H = *(*int32)(unsafe.Add(a, uint32(G)))
				al = int32(uint32(aj)>>8) | H<<24
				am = base.I32_rotl(ak^(int32(uint32(al*-862048943)>>17)|al*380141568)*461845907, int32(13))*5 - 430675100
				I = G + 4
				if uint32(I) < uint32(v) {
					G = I
					aj = H
					ak = am
					continue
				}
				break
				break
			}
			e = I
			g = H
			f = am
		}
	default:
		if h < 4 {
			e = b
			g = c
			f = d
		} else {
			Q = b
			aw = d
			for {
				ax = *(*int32)(unsafe.Add(a, uint32(Q)))
				ay = base.I32_rotl(aw^(int32(uint32(ax*-862048943)>>17)|ax*380141568)*461845907, int32(13))*5 - 430675100
				R = Q + 4
				if uint32(R) < uint32(v) {
					Q = R
					aw = ay
					continue
				}
				break
				break
			}
			e = R
			g = c
			f = ay
		}
	}
	S = h & 3
	if S == 0 {
		k = g
		l = f
		n = j
	} else {
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		T = aJ<<24 | int32(uint32(g)>>8)
		az = j + 1
		if az == 4 {
			aA = (T*380141568 | int32(uint32(T*-862048943)>>17)) * 461845907
			U = aA
			w = base.I32_rotl(aA^f, int32(13))*5 - 430675100
			V = 0
		} else {
			U = T
			w = f
			V = az
		}
		if S == 1 {
			k = U
			l = w
			n = V
		} else {
			aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
			W = aK<<24 | int32(uint32(U)>>8)
			aB = V + 1
			if aB == 4 {
				aC = (W*380141568 | int32(uint32(W*-862048943)>>17)) * 461845907
				X = aC
				x = base.I32_rotl(aC^w, int32(13))*5 - 430675100
				Y = 0
			} else {
				X = W
				x = w
				Y = aB
			}
			if S == 2 {
				k = X
				l = x
				n = Y
			} else {
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
				Z = aL<<24 | int32(uint32(X)>>8)
				aD = Y + 1
				if aD != 4 {
					k = Z
					l = x
					n = aD
				} else {
					aE = (Z*380141568 | int32(uint32(Z*-862048943)>>17)) * 461845907
					k = aE
					l = base.I32_rotl(aE^x, int32(13))*5 - 430675100
					n = 0
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(ab))) = k&-256 | n
	return
}
func Fn2673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, X, b, Y, Z, aa, ab, A, ac, ad, ae, t, g, af, B, ag int32
	var C, ah, ai, aj, ak, c, al, am, an, ao, ap, n, aq, ar, as, at int32
	var D, au, av, u, aw, o, E, F, h, ax, G, ay, p, az, aA, aB int32
	var aC, H, aD, aE, f, aF, aG, I, aH, aI, J, v, aJ, q, aK, w int32
	var d, K, aL, e, r, L, aM, aN, i, N, O, P, Q, s, aO, j int32
	var aP, aQ, aR, aS, aT, x, aU, R, aV, y, S, T, aW, U, aX, z int32
	var aY, aZ, a0, a1, a2, k, a3, a4, a5, a6, V, W, a7, a8, a9, ba int32
	var bb, bc, bd, be int32
	var bf float64
	var bg int64
	_, _, _ = al, a7, bd
	l = 0
	X = m.G0
	b = X - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l
	Fn2371(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 212
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 208
	if aa == 8 {
		goto j
	}
	A = 0
k:
	ac = Fn9561(m, Z, A, 9286293, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+192))
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	g = t - 16
	Fn2371(m, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = t - 8
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if ag == 0 {
		goto l
	}
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 24307284
	aj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+208))
	c = t - 12
	al = Fn2390(m, b+128, aj, ak, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[34])) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ao {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if n == 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aq == 4 {
		goto n
	}
	as = Fn11633(m, n, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = as
o:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	au = *(*int32)(unsafe.Add(a, uint32(b)+212))
	av = *(*int32)(unsafe.Add(a, uint32(b)+208))
	u = b + 204
	aw = m.G0
	o = aw - 16
	m.G0 = o
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if F < 0 {
		p = E
		goto c
	}
	if uint32(av) < uint32(F) {
		p = E
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn26911(m, h, h, o+12, au, ax, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(G != 15)&base.B2i32(h < G) != 0 {
		p = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	p = 1
c:
	m.G0 = o + 16
	if p != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[34])) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA <= 0 {
		goto b
	}
	Fn2379(m, g, 8480684)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
f:
	bd = Fn26647(m, b+128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
e:
	m.G0 = b + 224
	return
a:
	return
j:
	A = l0 + 16
	goto k
l:
	C = 0
	Fn11869(m, C, 8597536, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
m:
	Fn2379(m, g, 8926580)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 23988876
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = -1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	f = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, H, b+128, b+116)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if f != 0 {
		goto p
	}
q:
	I = 9
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, _consts[34])) = I
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < aH {
		goto r
	}
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aI == 0 {
		goto g
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+132)))
	v = base.I32_extend16_s(J)
	if J&17 != 0 {
		q = 0
		goto h
	}
	if v&2 != 0 {
		q = b + 134
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	q = aJ
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v < 0 {
		goto t
	}
	w = v >> 5
u:
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	K = 0
	aL = m.G0
	e = aL - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	if d < K {
		s = d
		goto i
	}
	if w < d {
		s = d
		goto i
	}
	r = 0
	if d == r {
		i = r
		goto d
	}
	if w <= d {
		i = d
		goto d
	}
	L = q + d<<1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(L-2))))
	if aM&64512 != 55296 {
		i = d
		goto d
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	i = d - base.B2i32(aN&64512 == 56320)
d:
	Fn26913(m, r, r, e+12, q, i, e+8)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < O {
		goto v
	}
	P = N
w:
	if O != 15 {
		goto x
	}
	Q = N
y:
	s = Q
i:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
	aO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	j = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aP != 0 {
		goto z
	}
	Fn11797(m, j+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4
	aS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aS
g:
	bf = Fn23185(m, f+8, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24307284
	R = 0
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(x)+12)))
	if aV != 0 {
		goto A
	}
	U = R
B:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x + 12
	bg = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	Fn26687(m, b+52, b+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = Fn2391(m, b+52, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[34])) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < a0 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	k = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if a3 != 0 {
		goto D
	}
	Fn11797(m, k+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a6&64 != 0 {
		goto E
	}
	V = 262
F:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
G:
	*(*float64)(unsafe.Add(a, uint32(l1))) = bf
	W = 5
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	a7 = Fn26647(m, b+52)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
I:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.T0[bb].(func(*base.Module, int32))(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
J:
	goto f
n:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	D = ar
	goto o
r:
	Fn2379(m, g, 8925431)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	if f == 0 {
		goto J
	}
	goto I
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aG < 0 {
		goto s
	}
	goto q
t:
	w = aK
	goto u
v:
	P = i
	goto w
x:
	Q = P
	goto y
z:
	Fn9634(m, j, s)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto g
A:
	y = x + 14
	S = R
K:
	T = S + 1
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aW != 0 {
		y = y + 2
		S = T
		goto K
	}
	U = T
	goto B
C:
	Fn2379(m, g, 8926463)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	W = 2
	goto H
D:
	Fn9637(m, k, z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto G
E:
	V = 6
	goto F
}
func Fn3533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var au, E, bi, o, F, p, bj, av, bk, bl, bm, f, G, aw, ax, H int32
	var ay, az, bn, aA, aB, aC, I, J, q, K, L, N, r, aD, aE, O int32
	var s, P, aF, Q, aG, g, aH, aI, aJ, bo, aK, t, u, h, R, d int32
	var v, S, aL, aM, e, aN, aO, aP, aQ, T, U, i, j, b, w, aR int32
	var x, V, y, bp, aS, bq, br, bs, k, W, aT, aU, X, Y, Z, aV int32
	var aW, z, aX, aY, bt, aZ, a0, aa, ab, l, c, ac, A, ad, B, bu int32
	var a1, bv, bw, bx, n, ae, a2, a3, af, a4, a5, a6, by, a7, bz, ag int32
	var bA, ah, ai, a8, a9, ba, aj, bb, bB, ak, al, am, an, ao, ap, bc int32
	var aq, bd, ar, be, bf, as, bg, bh, C, bC, bD, D, at, bE, bF int32
	_ = bE
	au = l2 - l3
	E = l0 + au<<2
	bi = base.B2i32(uint32(l1) <= uint32(E))
	if uint32(l1) <= uint32(E) {
		goto m
	}
	if uint32(l2) <= uint32(l3) {
		goto n
	}
	if uint32(l2) < uint32(l4) {
		goto o
	}
	o = l4 - l3
	F = o << 1
	if l3 == l5 {
		goto p
	}
	av = Fn3530(m, l3, F)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if av != 0 {
		f = av
		goto b
	}
	bl = Fn3532(m, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	G = bl
	aw = l4
	ax = l3
q:
	if G != 0 {
		H = G
		ay = aw
		az = ax
		goto f
	}
	return 2
c:
	if l5 != D {
		goto r
	}
g:
	return at
h:
	bC = Fn3547(m, C, bh-C, l6, bi)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	D = C
	at = bC
	goto c
m:
	bh = l2
	C = l3
	goto h
i:
	I = aA
	J = aB
	q = aC
	K = 0
	L = 128
	N = 72
	r = E
s:
	aD = -1
	aE = base.B2i32(uint32(l1) <= uint32(l0))
	if aE == 0 {
		goto t
	}
	g = aD
u:
	aH = 13
	aI = g - L
	aJ = (r-l0)>>2 + 1
	bo = base.I32_div_u_s(K^-1, aJ)
	if uint32(bo) < uint32(aI) {
		D = q
		at = aH
		goto c
	}
	aK = aI*aJ + K
	if aE == 0 {
		goto v
	}
	aq = I
	bd = J
	ar = q
	be = aK
	bf = N
	as = r
w:
	bg = 1
	if uint32(as) < uint32(l1) {
		I = aq
		J = bd
		q = ar
		K = be + bg
		L = g + bg
		N = bf
		r = as
		goto s
	}
	bh = aq
	C = ar
	goto h
n:
	aA = l2
	aB = l4
	aC = l3
	goto i
f:
	bn = 45
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bn)
	aA = H + 1
	aB = ay
	aC = az
	goto i
o:
	H = l2
	ay = l4
	az = l3
	goto f
b:
	G = o + f
	aw = f + F
	ax = f
	goto q
p:
	p = Fn3529(m, F)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if p == 0 {
		goto x
	}
	if o == 0 {
		f = p
		goto b
	}
	base.MemoryCopy(m, p, l3, o)
	f = p
	goto b
a:
	return 0
x:
	return 2
t:
	O = l0
	s = aD
y:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(P) < uint32(s) {
		goto z
	}
	aF = s
A:
	if uint32(P) < uint32(L) {
		goto B
	}
	Q = aF
C:
	aG = O + 4
	if uint32(aG) < uint32(l1) {
		O = aG
		s = Q
		goto y
	}
	g = Q
	goto u
z:
	aF = P
	goto A
B:
	Q = s
	goto C
v:
	t = I
	u = J
	h = q
	R = aK
	d = N
	v = r
	S = l0
D:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aL) < uint32(g) {
		goto E
	}
	e = R
F:
	if aL == g {
		goto G
	}
	ak = t
	al = u
	am = h
	an = e
	ao = d
	ap = v
H:
	bc = S + 4
	if uint32(bc) < uint32(l1) {
		t = ak
		u = al
		h = am
		R = an
		d = ao
		v = ap
		S = bc
		goto D
	}
	aq = ak
	bd = al
	ar = am
	be = an
	bf = ao
	as = ap
	goto w
E:
	aM = R + 1
	if aM == 0 {
		D = h
		at = aH
		goto c
	}
	e = aM
	goto F
G:
	aN = 26
	aO = 36
	aP = d + aN
	if uint32(aP) <= uint32(aO) {
		goto I
	}
	aQ = aO - d
J:
	if 36 <= uint32(d) {
		goto K
	}
	T = aQ
L:
	if uint32(e) < uint32(T) {
		goto M
	}
	U = t
	i = 72
	j = u
	b = h
	w = T
	aR = e
N:
	if uint32(U) < uint32(j) {
		goto O
	}
	x = j - b
	V = x << 1
	if l5 == b {
		goto P
	}
	aS = Fn3530(m, b, V)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if aS != 0 {
		k = aS
		goto d
	}
	br = Fn3532(m, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	W = br
	aT = j
	aU = b
Q:
	if W != 0 {
		X = W
		Y = aT
		Z = aU
		goto j
	}
	return 2
k:
	if uint32(ab) < uint32(l) {
		goto R
	}
	A = l - c
	ad = A << 1
	if l5 == c {
		goto S
	}
	a1 = Fn3530(m, c, ad)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if a1 != 0 {
		n = a1
		goto e
	}
	bw = Fn3532(m, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ae = bw
	a2 = l
	a3 = c
T:
	if ae != 0 {
		af = ae
		a4 = a2
		a5 = a3
		goto l
	}
	return 2
I:
	aQ = aN
	goto J
K:
	T = 1
	goto L
M:
	ab = t
	l = u
	c = h
	ac = e
	goto k
U:
	ab = aZ
	l = Y
	c = Z
	ac = z
	goto k
j:
	aV = aR - w
	aW = 36 - w
	z = base.I32_div_u_s(aV, aW)
	aX = aV - z*aW + w
	if uint32(aX) < 26 {
		goto V
	}
	aY = 0
W:
	bt = aX + aY + 22
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bt)
	aZ = X + 1
	if uint32(i) < uint32(aP) {
		goto X
	}
	a0 = 26
Y:
	if uint32(d) < uint32(i) {
		goto Z
	}
	aa = 1
aa:
	if uint32(aa) <= uint32(z) {
		U = aZ
		i = i + 36
		j = Y
		b = Z
		w = aa
		aR = z
		goto N
	}
	goto U
O:
	X = U
	Y = j
	Z = b
	goto j
d:
	W = x + k
	aT = k + V
	aU = k
	goto Q
P:
	y = Fn3529(m, V)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if y == 0 {
		goto ab
	}
	if x == 0 {
		k = y
		goto d
	}
	base.MemoryCopy(m, y, b, x)
	k = y
	goto d
ab:
	return 2
V:
	aY = 75
	goto W
X:
	a0 = i + (0 - d)
	goto Y
Z:
	aa = a0
	goto aa
l:
	if uint32(ac) < 26 {
		goto ac
	}
	a6 = 0
ad:
	by = ac + a6 + 22
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(by)
	a7 = (v - l0) >> 2
	if a7 == au {
		goto ae
	}
	ag = int32(uint32(e) >> 1)
af:
	bA = base.I32_div_u_s(ag, a7+1)
	ah = bA + ag
	if uint32(ah) < 456 {
		goto ag
	}
	ai = ah
	a8 = 0
ah:
	a9 = a8 + 36
	ba = base.I32_div_u_s(ai, int32(35))
	if 15959 < uint32(ai) {
		ai = ba
		a8 = a9
		goto ah
	}
	aj = ba
	bb = a9
ai:
	bB = base.I32_div_u_s(aj*36&65532, (aj+38)&65535)
	ak = af + 1
	al = a4
	am = a5
	an = 0
	ao = bb + bB
	ap = v + 4
	goto H
R:
	af = ab
	a4 = l
	a5 = c
	goto l
e:
	ae = A + n
	a2 = ad + n
	a3 = n
	goto T
S:
	B = Fn3529(m, ad)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if B == 0 {
		goto aj
	}
	if A == 0 {
		n = B
		goto e
	}
	base.MemoryCopy(m, B, c, A)
	n = B
	goto e
aj:
	return 2
ac:
	a6 = 75
	goto ad
ae:
	bz = base.I32_div_u_s(e, int32(700))
	ag = bz
	goto af
ag:
	aj = ah
	bb = 0
	goto ai
r:
	bE = Fn3532(m, D)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, a3, d, ab, a4, E, a5, a6, ac, ad, a7, f, F, a8, a9, ae int32
	var af, ba, e, G, ag, ah, ai, bb, bc, A, bd, be, q, bf, bg, bh int32
	var aj, bi, H, bj, bk, ak, n, bl, al, bm, I, bn, bo, am, an, bp int32
	var ao, B, bq, br, ap, w, bs, bt, aq, bu, ar, bv, bw, g, c, as int32
	var at, au, r, av, x, h, b, o, bx, by, aw, J, ax, ay, bz, az int32
	var bA, K, y, bB, L, N, O, aA, aB, aC, P, aD, Q, aE, R, bC int32
	var i, aF, j, S, k, aG, aH, aI, s, T, C, bD, t, aJ, bE, bF int32
	var aK, bG, aL, U, V, W, X, aM, bH, Y, aN, Z, p, z, bI, bJ int32
	var aO, aP, bK, bL, aQ, u, D, bM, aR, aa, v, aS, bN, aT, bO, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, bP int32
	l = 0
	a3 = m.G0
	d = a3 - 16
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab&-2 != 2 {
		goto q
	}
	E = l0 + 48
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a5 == 6 {
		goto r
	}
	ac = 1
	ad = Fn9542(m, E, ac)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ad == 0 {
		aU = E
		aV = ac
		goto j
	}
	f = ad
s:
	F = l0 - -64
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a8 == 6 {
		goto t
	}
	ae = 2
	af = Fn9542(m, F, ae)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if af == 0 {
		aU = F
		aV = ae
		goto j
	}
	e = af
u:
	if ab == 2 {
		A = l
		goto f
	}
	G = l0 + 80
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ag != 6 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	A = bc
f:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bd == 0 {
		goto w
	}
	q = Fn3616(m, A, 3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bg-21) <= 4 {
		goto x
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = 4
	B = Fn3931(m, f+16, bp, q, 22730240, an, ao, d+ao)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = 4
	w = Fn3931(m, e+16, br, q, 22730240, 0, ap, d+ap)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bt != 0 {
		g = B
		c = w
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aq&64 != 0 {
		goto k
	}
	if aq&128 != 0 {
		goto y
	}
	Fn9438(m, B)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
k:
	ar = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ar&64 != 0 {
		goto l
	}
	if ar&128 != 0 {
		goto z
	}
	Fn9438(m, w)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
l:
	Fn9538(m, 2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	return
m:
	Fn9525(m, a2, a1, 0, a0, aZ)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto e
q:
	Fn9524(m, 2, 3)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		aZ = l
		a0 = l
		a1 = l
		a2 = 1
		goto m
	}
a:
	return
n:
	aZ = aW
	a0 = aY
	a1 = aX
	a2 = 9
	goto m
j:
	aW = aU
	aX = aV
	aY = 4
	goto n
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	f = a6
	goto s
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	e = a9
	goto u
v:
	if ag == 1 {
		A = l
		goto f
	}
	ah = 3
	ai = Fn9542(m, G, ah)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ai != 0 {
		A = ai
		goto f
	}
	aW = G
	aX = ah
	aY = 5
	goto n
w:
	Fn9538(m, 2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto e
c:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(as) < uint32(at) {
		v = l
		goto b
	}
	au = 16
	r = c + au
	av = g + au
	x = av + as
	h = av
	b = at
	o = l
A:
	switch b {
	case 0:
		D = h
		goto o
	case 1:
		goto B
	default:
	}
	aw = x - h
	if uint32(aw) < uint32(b) {
		v = o
		goto b
	}
	if base.B2i32(1023 < uint32(aw))&base.B2i32(9 <= uint32(b)) == 0 {
		goto C
	}
	R = 0
	bC = m.G0
	i = bC - 1024
	m.G0 = i
	aF = b - 1
	if uint32(x-h) <= uint32(aF) {
		goto D
	}
	j = b + 1
	S = -1024
E:
	k = i + S
	*(*int32)(unsafe.Add(a, uint32(k+1052))) = j
	*(*int32)(unsafe.Add(a, uint32(k+1048))) = j
	*(*int32)(unsafe.Add(a, uint32(k+1044))) = j
	*(*int32)(unsafe.Add(a, uint32(k+1040))) = j
	*(*int32)(unsafe.Add(a, uint32(k+1036))) = j
	*(*int32)(unsafe.Add(a, uint32(k+1032))) = j
	*(*int32)(unsafe.Add(a, uint32(k+1028))) = j
	*(*int32)(unsafe.Add(a, uint32(k+1024))) = j
	aG = S + 32
	if aG != 0 {
		S = aG
		goto E
	}
	aH = 3
	aI = b & aH
	if uint32(aH) <= uint32(aF) {
		goto F
	}
	V = R
G:
	W = b - V
	X = r + V
	aM = aI
H:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*int32)(unsafe.Add(a, uint32(i+bH<<2))) = W
	Y = 1
	aN = aM - Y
	if aN != 0 {
		W = W - Y
		X = X + Y
		aM = aN
		goto H
	}
I:
	Z = x - b
	if uint32(Z) < uint32(h) {
		goto J
	}
	p = h
K:
	z = 0
L:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(r+z))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(p+z))))
	if bI != bJ {
		goto M
	}
	aO = z + 1
	if b != aO {
		z = aO
		goto L
	}
	u = p
d:
	m.G0 = i + 1024
	D = u
o:
	if D == 0 {
		v = o
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = D
	aa = bM
N:
	h = aR + aa
	b = aa
	o = o + 1
	goto A
x:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bh&2 != 0 {
		n = f
		goto g
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = Fn3931(m, f+16, bi, q, 22730240, aj, 4, d+12)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bk != 0 {
		n = H
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ak&64 != 0 {
		n = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak | 512
	n = H
g:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bl&2 != 0 {
		goto O
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = Fn3931(m, e+16, bm, q, 22730240, al, 4, d+8)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bo != 0 {
		g = n
		c = I
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am&64 != 0 {
		g = n
		c = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am | 512
	g = n
	c = I
	goto c
O:
	g = n
	c = e
	goto c
y:
	Fn27978(m, B)
	a = m.M
	goto k
z:
	Fn27978(m, w)
	a = m.M
	goto l
b:
	if g == f {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aS&64 != 0 {
		goto h
	}
	if aS&128 != 0 {
		goto P
	}
	Fn9438(m, g)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
h:
	if c == e {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aT&64 != 0 {
		goto i
	}
	if aT&128 != 0 {
		goto Q
	}
	Fn9438(m, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto e
B:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	by = Fn27941(m, h, bx, x-h)
	a = m.M
	D = by
	goto o
C:
	J = x - b
	if uint32(J) < uint32(h) {
		v = o
		goto b
	}
	ax = b - 2
	ay = 1
	bz = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	az = b - ay
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(r+az))))
	K = h
R:
	y = Fn27941(m, K, bz, J+ay-K)
	a = m.M
	if y == 0 {
		v = o
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(y+az))))
	if bB == bA {
		goto S
	}
T:
	aE = y + 1
	if uint32(aE) <= uint32(J) {
		K = aE
		goto R
	}
	v = o
	goto b
S:
	L = 0
	if ax == L {
		Q = L
		goto p
	}
	N = c + 17
	O = y + 1
	aA = ax
U:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aB == aC {
		goto V
	}
	Q = aB - aC
p:
	if Q == 0 {
		aR = y
		aa = b
		goto N
	}
	goto T
V:
	P = 1
	aD = aA - P
	if aD != 0 {
		N = N + P
		O = O + P
		aA = aD
		goto U
	}
	Q = L
	goto p
D:
	u = R
	goto d
F:
	s = b
	T = R
W:
	C = r + T
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	t = 2
	*(*int32)(unsafe.Add(a, uint32(i+bD<<(uint(t)%32)))) = s
	aJ = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(C+aJ))))
	*(*int32)(unsafe.Add(a, uint32(i+bE<<(uint(t)%32)))) = s - aJ
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(C+t))))
	*(*int32)(unsafe.Add(a, uint32(i+bF<<(uint(t)%32)))) = s - t
	aK = 3
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(C+aK))))
	*(*int32)(unsafe.Add(a, uint32(i+bG<<(uint(t)%32)))) = s - aK
	aL = 4
	U = T + aL
	if b&-4 != U {
		s = s - aL
		T = U
		goto W
	}
	if aI == 0 {
		goto I
	}
	V = U
	goto G
J:
	u = 0
	goto d
X:
	u = aP
	goto d
M:
	if b == z {
		goto Y
	}
	aP = 0
	if p == Z {
		u = aP
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(p+b))))
	bL = *(*int32)(unsafe.Add(a, uint32(i+bK<<2)))
	aQ = p + bL
	if uint32(aQ) <= uint32(Z) {
		p = aQ
		goto K
	}
	goto X
Y:
	u = p
	goto d
P:
	Fn27978(m, g)
	a = m.M
	goto h
Q:
	Fn27978(m, c)
	a = m.M
	goto i
}
func Fn3761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var u, D, l, j, g, q, e, k, h, f, d, v, E, r, w, F int32
	var G, H, I, s, x, y, z, J, A, R, S, B, C, K, T, L int32
	var N, O, P, i, o, U, V, Q, W, a, b, t, p, n int32
	u = *(*int32)(unsafe.Add(c, uint32(l0)))
	D = *(*int32)(unsafe.Add(c, uint32(l1)))
	l = u + D
	if D == 0 {
		goto g
	}
	if l3 == 0 {
		goto g
	}
	j = l2
	g = u
i:
	q = g + 1
	e = int32(*(*int8)(unsafe.Add(c, uint32(g))))
	k = e & 255
	if 0 <= e {
		goto j
	}
	h = -1
	if k == 128 {
		a = q
		b = h
		goto a
	}
	if k == 255 {
		a = q
		b = h
		goto a
	}
	if q == l {
		goto k
	}
	f = g + 2
	d = int32(*(*uint8)(unsafe.Add(c, uint32(g)+1)))
	if 4294967173 <= uint32(e) {
		goto l
	}
	if uint32(d) < 48 {
		goto c
	}
m:
	if 57 < uint32(d) {
		goto e
	}
	if uint32(l) <= uint32(f) {
		goto n
	}
	v = g + 3
	E = int32(*(*uint8)(unsafe.Add(c, uint32(g)+2)))
	if 125 < uint32((E+127)&255) {
		a = v
		b = h
		goto a
	}
	if uint32(l) <= uint32(v) {
		a = v
		b = h
		goto a
	}
	r = g + 4
	w = int32(*(*uint8)(unsafe.Add(c, uint32(g)+3)))
	if 9 < uint32((w-48)&255) {
		a = r
		b = h
		goto a
	}
	F = 10
	G = ((k*F+d)*126 + E) * F
	if uint32((e+112)&255) <= 83 {
		goto o
	}
	s = w + G - 1687218
	if 39419 < uint32(s) {
		a = r
		b = h
		goto a
	}
	x = 205
	y = 0
p:
	z = x + y
	J = 1
	A = z >> (uint(J) % 32)
	R = int32(*(*uint16)(unsafe.Add(c, uint32(z&2147483646<<(uint(J)%32))+uint32(_consts[35]))))
	if uint32(s) < uint32(R) {
		goto q
	}
	S = int32(*(*uint16)(unsafe.Add(c, uint32(z<<1|2)+uint32(_consts[35]))))
	if uint32(s&65535) <= uint32(S) {
		K = A
		goto r
	}
	B = x
	C = A + 1
s:
	if C <= B {
		x = B
		y = C
		goto p
	}
	K = -1
r:
	T = int32(*(*uint16)(unsafe.Add(c, uint32(K<<1)+uint32(_consts[36]))))
	a = r
	b = s + T
a:
	*(*int32)(unsafe.Add(c, uint32(j))) = b
	t = j + 4
	if uint32(l) <= uint32(a) {
		p = t
		n = a
		goto d
	}
	if uint32(t) < uint32(l2+l3<<2) {
		j = t
		g = a
		goto i
	}
	p = t
	n = a
d:
	*(*int32)(unsafe.Add(c, uint32(l0))) = n
	*(*int32)(unsafe.Add(c, uint32(l1))) = l - n
	return (p - l2) >> 2
g:
	p = l2
	n = u
	goto d
j:
	a = q
	b = k
	goto a
k:
	*(*int32)(unsafe.Add(c, uint32(j))) = -1
	p = j + 4
	n = l
	goto d
c:
	N = d + -64
	if 6 < uint32((e+95)&255) {
		goto f
	}
	if d == 127 {
		goto f
	}
	if 96 < uint32(N&255) {
		goto f
	}
	if base.I32_extend8_s(d) < 0 {
		goto t
	}
	O = -64
u:
	a = f
	b = k*96 + d + O + 43110
	goto a
e:
	if 6 <= uint32((e+86)&255) {
		goto v
	}
	if uint32((d+1)&255) < 162 {
		goto c
	}
w:
	if 4294967287 < uint32(e) {
		goto x
	}
	L = -170
y:
	a = f
	b = (L+k)*94 + d + 57183
	goto a
l:
	if 83 < uint32((e+112)&255) {
		goto e
	}
	if 47 < uint32(d) {
		goto m
	}
	goto e
n:
	*(*int32)(unsafe.Add(c, uint32(j))) = -1
	p = j + 4
	n = f
	goto d
o:
	H = w + G
	if 2924793 < uint32(H) {
		goto z
	}
	I = H - 1810682
A:
	a = r
	b = I
	goto a
z:
	I = -1
	goto A
q:
	B = A - 1
	C = y
	goto s
v:
	if uint32(e) < 4294967288 {
		goto c
	}
	if 162 <= uint32((d+1)&255) {
		goto w
	}
	goto c
x:
	L = -242
	goto y
f:
	if d == 127 {
		a = f
		b = h
		goto a
	}
	if 190 < uint32(N&255) {
		a = f
		b = h
		goto a
	}
	P = k*192 + d
	i = P - 24832
	if uint32(i) < 6443 {
		goto b
	}
	o = P - 24768
	if uint32(i) <= 7870 {
		goto B
	}
	if uint32(i) < 16698 {
		goto b
	}
	if uint32(i) <= 16702 {
		goto C
	}
	if 80 < uint32(o-24080) {
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(c, uint32(o<<1)+uint32(_consts[37]))))
	if Q == 0 {
		goto b
	}
	a = f
	b = Q
	goto a
t:
	O = -65
	goto u
b:
	if uint32(e) < 4294967210 {
		goto h
	}
	if uint32((e+80)&255) < 72 {
		goto h
	}
	if 160 < uint32(d) {
		a = f
		b = h
		goto a
	}
h:
	W = int32(*(*uint16)(unsafe.Add(c, uint32(i<<1)+uint32(_consts[38]))))
	a = f
	b = W
	goto a
B:
	if i == 6499 {
		goto b
	}
	if i == 7615 {
		goto b
	}
	if 4294967282 < uint32(o-7830) {
		goto b
	}
	if i == 7807 {
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(c, uint32(o<<1)+uint32(_consts[39]))))
	a = f
	b = U
	goto a
C:
	V = int32(*(*uint16)(unsafe.Add(c, uint32(o<<1)+uint32(_consts[40]))))
	a = f
	b = V
	goto a
}
func Fn3906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, F, G, H, I, J, K, u, aL, aM, L, N, O, P, v int32
	var d, b, g, c, Q, R, S, T, U, V, w, aN, aO, W, X, Y int32
	var p, aP, aQ, j, aR, aS, q, r, Z, aa, ab, ac, ad, ae, x, aT int32
	var aU, af, ag, y, ah, ai, aj, ak, al, am, z, aV, aW, an, ao, ap int32
	var o, aq, ar, aX, aY, aZ, A, as, at, au, av, aw, ax, B, a0, a1 int32
	var ay, az, aA, k, C, D, a2, a3, a4, a5, a6, s, t, aB, aC, aD int32
	var aE, aF, aG, E, a7, a8, aH, aI, e, f, aJ, aK, h, i int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l-n) < uint32(l1) {
		goto d
	}
	if l1 == 0 {
		h = l
		i = n
		goto b
	}
	O = l
	P = n
e:
	v = l0
	d = O
	b = P
	g = l1 + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(c) <= 127 {
		goto g
	}
	if uint32(c) <= 2047 {
		goto h
	}
	j = g - 2
	if c&-2048 == 55296 {
		goto i
	}
	if 65535 < uint32(c) {
		goto j
	}
k:
	y = g + 1
	if uint32(d-b) < uint32(y) {
		goto l
	}
	ap = d
	o = b
m:
	aq = 63
	ar = 128
	aX = c&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(aX)
	aY = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aY)
	aZ = int32(uint32(c)>>6)&aq | ar
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(aZ)
	e = ap
	f = o + 3
c:
	aJ = 1
	aK = g - aJ
	if aK != aJ {
		v = v + 4
		d = e
		b = f
		g = aK
		goto f
	}
	h = e
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	return
d:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = 1
	H = l - F - 16
	I = int32(uint32(H) >> (uint(G) % 32))
	if uint32(l1) < uint32(I) {
		goto n
	}
	J = l1
o:
	K = J + H
	u = Fn9502(m, F, G, K, 17)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if u == 0 {
		h = l
		i = n
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	L = 16
	N = u + L
	O = K + N
	P = N + (n - aM) - L
	goto e
n:
	J = I
	goto o
a:
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	e = d
	f = b + 1
	goto c
h:
	if uint32(d-b) < uint32(g) {
		goto p
	}
	Y = d
	p = b
q:
	aP = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(aP)
	aQ = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aQ)
	e = Y
	f = p + 2
	goto c
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = 1
	S = d - Q - 16
	T = int32(uint32(S) >> (uint(R) % 32))
	if uint32(g) < uint32(T) {
		goto r
	}
	U = g
s:
	V = U + S
	w = Fn9502(m, Q, R, V, 17)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if w == 0 {
		h = d
		i = b
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = w
	W = 16
	X = w + W
	Y = X + V
	p = b - aO + X - W
	goto q
r:
	U = T
	goto s
j:
	if uint32(c) <= 1114111 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3932(m, c, 2932, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(j) <= uint32(s-t) {
		e = s
		f = t
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aC = 1
	aD = s - aB - 16
	aE = int32(uint32(aD) >> (uint(aC) % 32))
	if uint32(j) < uint32(aE) {
		goto u
	}
	aF = j
v:
	aG = aF + aD
	E = Fn9502(m, aB, aC, aG, 17)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if E == 0 {
		h = s
		i = t
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = E
	aH = 16
	aI = E + aH
	e = aI + aG
	f = aI + (t - a8) - aH
	goto c
i:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aR == 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3932(m, c, 2932, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(j) <= uint32(q-r) {
		e = q
		f = r
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aa = 1
	ab = q - Z - 16
	ac = int32(uint32(ab) >> (uint(aa) % 32))
	if uint32(j) < uint32(ac) {
		goto w
	}
	ad = j
x:
	ae = ad + ab
	x = Fn9502(m, Z, aa, ae, 17)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if x == 0 {
		h = q
		i = r
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	af = 16
	ag = x + af
	e = ag + ae
	f = ag + (r - aU) - af
	goto c
w:
	ad = ac
	goto x
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ai = 1
	aj = d - ah - 16
	ak = int32(uint32(aj) >> (uint(ai) % 32))
	if uint32(y) < uint32(ak) {
		goto y
	}
	al = y
z:
	am = al + aj
	z = Fn9502(m, ah, ai, am, 17)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if z == 0 {
		h = d
		i = b
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = z
	an = 16
	ao = z + an
	ap = ao + am
	o = b - aW + ao - an
	goto m
y:
	al = ak
	goto z
t:
	A = g + 2
	if uint32(d-b) < uint32(A) {
		goto A
	}
	aA = d
	k = b
B:
	C = 63
	D = 128
	a2 = c&C | D
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(a2)
	a3 = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(a3)
	a4 = int32(uint32(c)>>6)&C | D
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(a4)
	a5 = int32(uint32(c)>>12)&C | D
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(a5)
	e = aA
	f = k + 4
	goto c
A:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	at = 1
	au = d - as - 16
	av = int32(uint32(au) >> (uint(at) % 32))
	if uint32(A) < uint32(av) {
		goto C
	}
	aw = A
D:
	ax = aw + au
	B = Fn9502(m, as, at, ax, 17)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if B == 0 {
		h = d
		i = b
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = B
	ay = 16
	az = B + ay
	aA = az + ax
	k = b - a1 + az - ay
	goto B
C:
	aw = av
	goto D
u:
	aF = aE
	goto v
}
func Fn5912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bl, b, l, ad, bm, ae, bn, af, n, bo, ag, bp, bq, D, br, ah int32
	var bs, E, F, bt, bu, G, bv, bw, bx, by, bz, ai, aj, ak, al, bA int32
	var bB, am, H, an, ao, bC, d, bD, ap, e, bE, I, bF, u, J, aq int32
	var ar, as, K, at, au, av, L, aw, ax, ay, N, az, f, g, i, q int32
	var bG, O, v, w, P, aA, Q, aB, aC, R, x, y, S, aD, aE, aF int32
	var T, z, U, aG, V, aH, aI, W, h, j, aJ, A, r, X, aK, aL int32
	var aM, bH, aN, aO, aP, aQ, aR, Y, aS, aT, aU, aV, bI, aW, Z, aX int32
	var B, s, aa, aY, aZ, a0, bJ, a1, a2, a3, a4, a5, ab, a6, a7, a8 int32
	var a9, bK, ba, ac, bb, bL, k, o, bc, bM, bd, bN, t, bO, C, be int32
	var bP, bQ, bR, bf, bS, bT, bU, bV, bW, p, bg, bX, bh, bY, bi, c int32
	var bj int32
	var bZ, b0, b1, b2, bk int64
	bl = m.G0
	b = bl - 4112
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	if l != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = 0
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = uint8(af)
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = uint16(af)
	n = -1
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	ag = 1
	bp = Fn5443(m, bo, ag, ag)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp == -1 {
		c = n
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = Fn9241(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	E = 255
	F = ah & E
	bt = base.B2i32(F == E)
	if bt == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_extend8_s(ah)
	if F == E {
		c = n
		goto a
	}
	if F == 45 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	bf = l0 + 81998
	bS = Fn5444(m, bR, bf, 1024, b+16)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if bS < 0 {
		c = n
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bU != 43 {
		goto u
	}
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	bk = b2
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = bk
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	if p != 0 {
		goto w
	}
x:
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = uint16(bi)
	c = bi
a:
	m.G0 = b + 4112
	return c
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ad&64 != 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = bm - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto g
	}
	if ad&128 != 0 {
		goto y
	}
	Fn9438(m, l)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = 0
	goto q
y:
	Fn27978(m, l)
	a = m.M
	goto g
b:
	return 0
r:
	bu = *(*int32)(unsafe.Add(a, uint32(D)+168))
	*(*int32)(unsafe.Add(a, uint32(D)+168)) = bu + 1
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	bw = Fn9244(m, bv, b+16, 4096, b+12)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if bw == 0 {
		c = n
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)+168))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+168)) = by + bz
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if al != 77 {
		goto d
	}
	if ak&255 != 79 {
		goto d
	}
	if aj&255 != 86 {
		goto d
	}
	if ai&255 != 69 {
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bA != 68 {
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if bB == 32 {
		goto z
	}
d:
	if al != 65 {
		goto e
	}
	if ak&255 != 83 {
		goto e
	}
	if aj&255 != 75 {
		goto e
	}
	if ai&255 != 32 {
		goto e
	}
	am = 2
	H = b + 16 | 4
A:
	an = 32
	ao = Fn27947(m, H, an)
	a = m.M
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bC == an {
		goto B
	}
	d = 0
C:
	if d == 0 {
		c = n
		goto a
	}
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bD)
	ap = 1
	e = d + ap
	bE = Fn27955(m, e)
	a = m.M
	I = Fn27943(m, e, 58, bE+ap)
	a = m.M
	if I == 0 {
		c = n
		goto a
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))) = am
	u = l0 + 83044
	J = 254
	if (u^e)&3 != 0 {
		goto D
	}
	if e&3 == 0 {
		goto E
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = uint8(aq)
	if aq == 0 {
		goto F
	}
	ar = l0 + 83045
	as = 253
	K = d + 2
	if K&3 == 0 {
		goto G
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = uint8(at)
	if at == 0 {
		h = as
		j = ar
		goto c
	}
	au = l0 + 83046
	av = 252
	bj = 3
	L = d + bj
	if L&bj == 0 {
		goto H
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint8(aw)
	if aw == 0 {
		h = av
		j = au
		goto c
	}
	ax = l0 + 83047
	ay = 251
	N = d + 4
	if N&3 == 0 {
		goto I
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint8(az)
	if az == 0 {
		h = ay
		j = ax
		goto c
	}
	f = 250
	g = l0 + 83048
	i = d + 5
	q = 1
f:
	if q == 0 {
		W = g
		goto j
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bG == 0 {
		goto J
	}
	if uint32(f) < 4 {
		x = f
		y = g
		S = i
		goto k
	}
	O = f
	v = g
	w = i
K:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aA = -2139062144
	if (16843008-P|P)&aA != aA {
		aD = O
		aE = v
		aF = w
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	Q = 4
	aB = v + Q
	aC = w + Q
	R = O - Q
	if 3 < uint32(R) {
		O = R
		v = aB
		w = aC
		goto K
	}
	x = R
	y = aB
	S = aC
k:
	if x == 0 {
		W = y
		goto j
	}
	aD = x
	aE = y
	aF = S
L:
	T = aD
	z = aE
	U = aF
M:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aG)
	if aG == 0 {
		goto N
	}
	V = 1
	aH = z + V
	aI = T - V
	if aI != 0 {
		T = aI
		z = aH
		U = U + V
		goto M
	}
	W = aH
j:
	h = 0
	j = W
c:
	if h != 0 {
		goto O
	}
P:
	aJ = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = aJ + (e ^ -1)
	A = H
l:
	r = A + 1
	X = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	aK = X & 255
	if aK == 32 {
		A = r
		goto l
	}
	if 4294967290 < uint32(X-14) {
		A = r
		goto l
	}
	aL = 1
	switch aK - 43 {
	case 0:
		aM = aL
		goto m
	default:
	case 2:
		goto Q
	}
	aN = r - 1
	aO = X
	aP = aL
R:
	aQ = 0
	aR = aO - 48
	if uint32(aR) <= 9 {
		goto S
	}
	Z = aQ
T:
	if aP != 0 {
		goto U
	}
	aX = Z
V:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = uint16(aX)
	B = aJ
n:
	s = B + 1
	aa = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	aY = aa & 255
	if aY == 32 {
		B = s
		goto n
	}
	if 4294967290 < uint32(aa-14) {
		B = s
		goto n
	}
	aZ = 1
	switch aY - 43 {
	case 0:
		a0 = aZ
		goto o
	default:
	case 2:
		goto W
	}
	a1 = s - 1
	a2 = aa
	a3 = aZ
X:
	a4 = 0
	a5 = a2 - 48
	if uint32(a5) <= 9 {
		goto Y
	}
	ac = a4
Z:
	if a3 != 0 {
		goto aa
	}
	bb = ac
ab:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = uint16(bb)
	c = 1
	goto a
e:
	bL = Fn27955(m, b+16)
	a = m.M
	k = bL - 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	if o != 0 {
		goto ac
	}
ad:
	if k <= 0 {
		goto ae
	}
	t = Fn9485(m, k&2147483640+24)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	C = 0
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	be = t + 16
	if k != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = t
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(k+be))) = uint8(bP)
	if uint32(k) < 11 {
		c = C
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+19))
	if b0^4923073571147041859|(b1^5645067812788851795) != 0 {
		c = C
		goto a
	}
	bQ = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = uint16(bQ)
	c = C
	goto a
z:
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = bZ + 1
	am = 1
	H = b + 16 | 6
	goto A
B:
	d = ao
	goto C
D:
	x = J
	y = u
	S = e
	goto k
E:
	f = J
	g = u
	i = e
	q = 1
	goto f
F:
	h = J
	j = u
	goto c
G:
	f = as
	g = ar
	i = K
	q = 1
	goto f
H:
	f = av
	g = au
	i = L
	q = 1
	goto f
I:
	f = ay
	g = ax
	i = N
	q = 1
	goto f
J:
	h = f
	j = g
	goto c
N:
	h = T
	j = z
	goto c
O:
	base.MemoryFill(m, j, int32(0), h)
	goto P
m:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	aN = r
	aO = bH
	aP = aM
	goto R
Q:
	aM = 0
	goto m
S:
	Y = aN + 1
	aS = aR
	aT = aQ
ah:
	aU = 10
	aV = aT*aU - aS
	bI = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aW = bI - 48
	if uint32(aW) < uint32(aU) {
		Y = Y + 1
		aS = aW
		aT = aV
		goto ah
	}
	Z = aV
	goto T
U:
	aX = 0 - Z
	goto V
o:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	a1 = s
	a2 = bJ
	a3 = a0
	goto X
W:
	a0 = 0
	goto o
Y:
	ab = a1 + 1
	a6 = a5
	a7 = a4
ai:
	a8 = 10
	a9 = a7*a8 - a6
	bK = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	ba = bK - 48
	if uint32(ba) < uint32(a8) {
		ab = ab + 1
		a6 = ba
		a7 = a9
		goto ai
	}
	ac = a9
	goto Z
aa:
	bb = 0 - ac
	goto ab
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bc&64 != 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = bM - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto h
	}
	if bc&128 != 0 {
		goto aj
	}
	Fn9438(m, o)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = 0
	goto ad
aj:
	Fn27978(m, o)
	a = m.M
	goto h
ae:
	c = 0
	goto a
af:
	base.MemoryCopy(m, be, b+16, k)
	goto ag
u:
	bV = Fn27940(m, bf, 0, 10)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	bk = base.I64_extend_i32_s(bV)
	goto v
w:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bg&64 != 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	bh = bX - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bh
	if bh != 0 {
		goto i
	}
	if bg&128 != 0 {
		goto ak
	}
	Fn9438(m, p)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41]))) = 0
	goto x
ak:
	Fn27978(m, p)
	a = m.M
	goto i
}
func Fn6481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a6, b, a7, a8, a9, ba, bb, bc, bd, be, j, bf, t, k, u, v int32
	var l, o, w, d, bg int32
	var x, y, z, A, B, C, p, q, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, n, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, r, af, ag, ah, e, bh, ai, bi, aj, bj, ak, bk int64
	var al, bl, am, bm, an, bn, s, ao, f, ap, aq, g, ar, c, as, at int64
	var h, au, av, aw, ax, i, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5 int64
	a6 = m.G0
	b = a6 - 32
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	a8 = Fn9560(m, a7, 8514385, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == -1 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bc != 16 {
		goto j
	}
	j = Fn9460(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int64)(unsafe.Add(a, uint32(t)))
	y = x ^ 8317987319222330741
	z = x ^ 7816392313619706465
	A = *(*int64)(unsafe.Add(a, uint32(t+8)))
	B = A ^ 7237128888997146477
	C = A ^ 8387220255154660723
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	u = base.I32_wrap_i64(p)
	v = u & 7
	if p == 0 {
		goto k
	}
	l = k + u - v
l:
	if k != l {
		goto m
	}
	r = B
	af = y
	ag = C
	ah = z
	d = k
n:
	e = p << 56
	switch v - 1 {
	case 0:
		an = e
		goto b
	case 1:
		am = e
		goto c
	case 2:
		al = e
		goto d
	case 3:
		ak = e
		goto e
	case 4:
		aj = e
		goto f
	case 5:
		ai = e
		goto g
	case 6:
		goto o
	default:
		s = e
	}
p:
	ao = s ^ ag
	f = 16
	ap = ao + ah
	aq = base.I64_rotl(ao, f) ^ ap
	g = 21
	ar = r + af
	c = 32
	as = aq + base.I64_rotl(ar, c)
	at = base.I64_rotl(aq, g) ^ as
	h = 13
	au = ar ^ base.I64_rotl(r, h)
	av = ap + au
	aw = at + base.I64_rotl(av, c)
	ax = base.I64_rotl(at, f) ^ aw
	i = 17
	ay = av ^ base.I64_rotl(au, i)
	az = as + ay
	aA = ax + base.I64_rotl(az, c)
	aB = base.I64_rotl(ax, g) ^ aA
	aC = base.I64_rotl(ay, h) ^ az
	aD = aw + aC
	aE = base.I64_rotl(aD, c) ^ 255 + aB
	aF = base.I64_rotl(aB, f) ^ aE
	aG = base.I64_rotl(aC, i) ^ aD
	aH = aG + (s ^ aA)
	aI = base.I64_rotl(aH, c) + aF
	aJ = base.I64_rotl(aF, g) ^ aI
	aK = aH ^ base.I64_rotl(aG, h)
	aL = aK + aE
	aM = base.I64_rotl(aL, c) + aJ
	aN = base.I64_rotl(aJ, f) ^ aM
	aO = base.I64_rotl(aK, i) ^ aL
	aP = aO + aI
	aQ = base.I64_rotl(aP, c) + aN
	aR = base.I64_rotl(aN, g) ^ aQ
	aS = base.I64_rotl(aO, h) ^ aP
	aT = aS + aM
	aU = base.I64_rotl(aT, c) + aR
	aV = base.I64_rotl(aR, f) ^ aU
	aW = base.I64_rotl(aS, i) ^ aT
	aX = aW + aQ
	aY = base.I64_rotl(aX, c) + aV
	aZ = base.I64_rotl(aV, g) ^ aY
	a0 = base.I64_rotl(aW, h) ^ aX
	a1 = a0 + aU
	a2 = base.I64_rotl(a1, c) + aZ
	a3 = base.I64_rotl(a0, i) ^ a1
	a4 = base.I64_rotl(a3, h) ^ (a3 + aY)
	a5 = a4 + a2
	*(*int64)(unsafe.Add(a, uint32(j+16))) = base.I64_rotl(base.I64_rotl(aZ, f)^a2, g) ^ base.I64_rotl(a4, i) ^ base.I64_rotl(a5, c) ^ a5
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(bg)
h:
	m.G0 = b + 32
	return
a:
	return
i:
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto h
j:
	bd = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn9536(m, bd, 2, 8746850, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto h
k:
	l = k
	goto l
m:
	q = B
	D = y
	E = C
	F = z
	o = k
q:
	G = *(*int64)(unsafe.Add(a, uint32(o)))
	H = G ^ E
	I = H + F
	J = q + D
	K = 13
	L = J ^ base.I64_rotl(q, K)
	N = I + L
	O = 17
	P = N ^ base.I64_rotl(L, O)
	Q = 16
	R = base.I64_rotl(H, Q) ^ I
	n = 32
	S = R + base.I64_rotl(J, n)
	T = S + P
	U = base.I64_rotl(P, K) ^ T
	V = 21
	W = base.I64_rotl(R, V) ^ S
	X = W + base.I64_rotl(N, n)
	Y = X + U
	Z = base.I64_rotl(U, O) ^ Y
	aa = base.I64_rotl(W, Q) ^ X
	ab = aa + base.I64_rotl(T, n)
	ac = base.I64_rotl(aa, V) ^ ab
	ad = base.I64_rotl(Y, n)
	ae = ab ^ G
	w = o + 8
	if w != l {
		q = Z
		D = ae
		E = ac
		F = ad
		o = w
		goto q
	}
	r = Z
	af = ae
	ag = ac
	ah = ad
	d = l
	goto n
b:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = an | bn
	goto p
c:
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	an = bm<<8 | am
	goto b
d:
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	am = bl<<16 | al
	goto c
e:
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	al = bk<<24 | ak
	goto d
f:
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ak = bj<<32 | aj
	goto e
g:
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aj = bi<<40 | ai
	goto f
o:
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ai = bh<<48 | e
	goto g
}
func Fn6513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, E, F, G, o, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, p, c, ak, q, al, am, an, r int32
	var ao, ap, s, e, i, t, f, j, k, u, aq, ar, v, d, as, at int32
	var l, w, au, av, aw, ax, ay, az int32
	var aA, aB, aC, g, n, h int64
	_, _ = V, aw
	x = m.G0
	b = x - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	z = Fn9560(m, y, 8701616, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D <= 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == -1 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K <= 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P <= 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(T-3) <= 4294967293 {
		goto j
	}
	if o == 0 {
		goto k
	}
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y != 16 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(ag) <= 8191 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = Fn9485(m, p&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 2 {
		goto p
	}
	s = q
q:
	e = c + 16
	g = int64(*(*int32)(unsafe.Add(a, uint32(b)+84)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	n = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h = int64(*(*int32)(unsafe.Add(a, uint32(b)+76)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch s - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	l = -1
d:
	w = l
t:
	if w != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(c+ay+16))) = uint8(az)
b:
	m.G0 = b + 96
	return
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	Fn9533(m, 1, 9211844, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	Fn9533(m, 2, 8541786, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	Fn9533(m, 4, 9211844, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	Fn9533(m, 5, 9211844, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	U = *(*int32)(unsafe.Add(a, _consts[55]))
	V = Fn9980(m, U, 8696568, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	Fn11863(m, 2, 8876846, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto l
m:
	Fn9533(m, 3, 8748044, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Fn9533(m, 4, 8955406, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8192
	Fn9533(m, 5, 8955406, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
p:
	aA = int64(*(*int32)(unsafe.Add(a, uint32(b)+84)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aC = int64(*(*int32)(unsafe.Add(a, uint32(b)+76)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	r = Fn27407(m, c+16, aA, al, aB, am, aC, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if r != -1 {
		w = r
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = ap
	goto q
s:
	as = Fn27407(m, e, g, i, n, t, h, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = as
	goto d
r:
	j = base.I32_wrap_i64(g)
	if j != 0 {
		goto v
	}
w:
	if 4294967296 <= uint64(g) {
		goto x
	}
	if uint64(g) <= 15 {
		goto y
	}
	if base.B2i32(uint32(f) < 2147483649)&base.B2i32(uint64(n|h) <= 4294967295) == 0 {
		goto z
	}
	if base.B2i32(8191 < uint32(f))&base.B2i32(3 <= uint64(h)) == 0 {
		goto A
	}
	if e == i {
		goto B
	}
	k = 0
	u = 1
	aq = Fn27405(m, base.I32_wrap_i64(h), int32(uint32(f)>>10), u, i, base.I32_wrap_i64(n), t, 16, e, j, k, k, u)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto C
	}
	v = k
D:
	d = v
c:
	l = d
	goto d
v:
	base.MemoryFill(m, e, int32(0), j)
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[56])) = 22
	d = -1
	goto c
y:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	d = -1
	goto c
z:
	*(*int32)(unsafe.Add(a, _consts[56])) = 22
	d = -1
	goto c
A:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	d = -1
	goto c
B:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	d = -1
	goto c
C:
	v = -1
	goto D
u:
	Fn9438(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[55]))
	aw = Fn9980(m, av, 8590594, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, Y, A, Z, o, aa, ab, B, C, ac, D, E, F, G, ad int32
	var p, c, ae, q, b, af, H, k, I, l, r, J, K, ag, s, t int32
	var L, N, O, u, P, n, d, Q, ah, f, R, S, ai, g, T, aj int32
	var h, U, ak, v, V, W, w, al, i, am, an, j, ao, ap, e, aq int32
	var X, ar, as, x int32
	y = 0
	z = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != z {
		goto e
	}
	o = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 6 {
		goto f
	}
	B = 1
	C = Fn9542(m, o, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if C != 0 {
		p = C
		goto b
	}
	D = o
	E = 9
	F = B
	G = 4
g:
	Fn9525(m, E, F, 0, G, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if c == 0 {
		goto h
	}
	q = p + 16
	b = Fn9488(m, 2, c, 24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c << 1
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	k = b + 16
	I = c & 3
	if I == H {
		goto i
	}
	l = k
	r = q
	J = I
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch K - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58:
		goto k
	default:
		s = l
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(K)
	t = 1
	L = r + t
	N = s + t
	O = J - t
	if O != 0 {
		l = N
		r = L
		J = O
		goto j
	}
	u = N
	P = L
m:
	if 4 <= uint32(c) {
		goto n
	}
	w = u
o:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(al)
	i = w - k
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an != 1 {
		goto c
	}
	j = Fn9490(m, b, 1, i, 24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ap & -513
	x = j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	return
e:
	A = 1
	Fn9524(m, A, A)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		D = y
		E = z
		F = y
		G = 0
		goto g
	}
a:
	return
f:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	p = ab
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	return
i:
	u = k
	P = q
	goto m
k:
	ag = 92
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ag)
	s = l + 1
	goto l
n:
	n = u
	d = P
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch Q - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58:
		goto q
	default:
		f = n
	}
r:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Q)
	R = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+R))))
	switch S - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58:
		goto s
	default:
		g = f + R
	}
t:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	switch T - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58:
		goto u
	default:
		h = g + 1
	}
v:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	switch U - 36 {
	case 0, 4, 5, 6, 7, 10, 27, 55, 56, 57, 58:
		goto w
	default:
		v = h + 1
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(U)
	V = v + 1
	W = d + 4
	if W != c+q {
		n = V
		d = W
		goto p
	}
	w = V
	goto o
q:
	ah = 92
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ah)
	f = n + 1
	goto r
s:
	ai = 92
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ai)
	g = f + 2
	goto t
u:
	aj = 92
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aj)
	h = g + 2
	goto v
w:
	ak = 92
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(ak)
	v = h + 2
	goto x
c:
	e = Fn9485(m, i&-8+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	X = i + 1
	if X != 0 {
		goto y
	}
z:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ar&64 != 0 {
		x = e
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = as - 1
	x = e
	goto d
y:
	base.MemoryCopy(m, e+16, k, X)
	goto z
}
func Fn8239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, N, O, b, r, P, g, Q, R, S, T, U, f, k, V, W int32
	var s, X, Y, Z, t, aa, ab, u, ac, ad, v, ae, af, ag, w, ah int32
	var ai, x, aj, ak, al, am, l, an, ao, ap, aq, ar, as, h, at, au int32
	var y, av, z, aw, ax, ay, A, az, aA, aB, B, i, n, o, aC, d int32
	var aD, aE, C, aF, aG, D, aH, aI, E, aJ, aK, aL, aM, j, aN, aO int32
	var aP, aQ, aR, aS, F, aT, aU, G, aV, aW, H, aX, aY, aZ, I, p int32
	var J, a0, a1, a2, K, a3, a4, a5, a6, e, c, a7 int32
	var a8, a9, ba, L int64
	_ = P
	q = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < q {
		goto h
	}
	b = 23095016
	r = 2
	if l0 == 0 {
		e = r
		goto c
	}
	if l1 == 0 {
		e = r
		goto c
	}
	P = 23095016
	g = 0
	Q = *(*int32)(unsafe.Add(a, _consts[57]))
	if Q == 0 {
		f = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[58]))
	if R == 0 {
		f = g
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[59]))
	if S == 0 {
		f = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	if T == 0 {
		f = g
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[61]))
	f = base.B2i32(U != 0)
d:
	if f != 1 {
		e = 10
		goto c
	}
	if l0 != 0 {
		goto i
	}
j:
	k = 3
	V = Fn8228(m, l0, l1, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		e = k
		goto c
	}
	s = 8
	X = Fn8228(m, l0+s, l1+s, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto k
	}
	v = 16
	ae = Fn8228(m, l0+v, l1+v, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if al == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, _consts[57]))
	l = m.T0[am].(func(*base.Module, int32, int32) int32)(m, b, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ar == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, _consts[57]))
	h = m.T0[as].(func(*base.Module, int32, int32) int32)(m, b, 16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	if h == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a8 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(h))) = a9
r:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if av != 0 {
		goto s
	}
	z = 32
	aw = Fn8228(m, l0+z, l1+z, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto e
	}
	Fn8240(m, l0, 7, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = 3
b:
	a7 = m.G0
	m.G0 = a7 + 32
	return c
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = e
	goto b
i:
	base.MemoryFill(m, l0, int32(0), int32(84))
	goto j
a:
	return 0
k:
	Fn8251(m, l0, 1, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t != 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		e = k
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[ac].(func(*base.Module, int32, int32))(m, b, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = 3
	goto b
t:
	aa = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aa].(func(*base.Module, int32, int32))(m, b, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	c = 3
	goto b
l:
	Fn8251(m, l0, 3, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x == 0 {
		e = k
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aj].(func(*base.Module, int32, int32))(m, b, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = 3
	goto b
u:
	ah = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[ah].(func(*base.Module, int32, int32))(m, b, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	c = 3
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto o
n:
	Fn8240(m, l0, 7, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = 3
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto r
q:
	Fn8240(m, l0, 7, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = 3
	goto b
e:
	A = 40
	az = Fn8228(m, l0+A, l1+A, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if B == 0 {
		goto w
	}
	i = 71
	n = B
	o = q
x:
	aC = *(*int32)(unsafe.Add(a, _consts[57]))
	d = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, b, 16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aM == 0 {
		goto z
	}
	j = i
A:
	aN = Fn8228(m, d, n, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto B
	}
	if o != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	I = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if I != 0 {
		i = j
		n = I
		o = d
		goto x
	}
	p = j
E:
	J = 56
	a0 = Fn8228(m, l0+J, l1+J, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto F
	}
	K = -64
	a3 = Fn8228(m, l0-K, l1-K, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a6
	e = 0
	goto c
s:
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ba
	goto e
v:
	Fn8240(m, l0, 7, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = 3
	goto b
w:
	p = 71
	goto E
y:
	Fn8251(m, l0, i, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C != 0 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aH].(func(*base.Module, int32, int32))(m, b, D)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if E != aJ {
		goto I
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	c = 3
	goto b
H:
	aF = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aF].(func(*base.Module, int32, int32))(m, b, C)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto f
I:
	aK = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aK].(func(*base.Module, int32, int32))(m, b, E)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	j = i | 8
	goto A
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != aP {
		goto K
	}
L:
	Fn8251(m, l0, j, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F != 0 {
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aV].(func(*base.Module, int32, int32))(m, b, G)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if H != aX {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	c = 3
	goto b
K:
	aQ = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aQ].(func(*base.Module, int32, int32))(m, b, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto L
M:
	aT = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aT].(func(*base.Module, int32, int32))(m, b, F)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto g
N:
	aY = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aY].(func(*base.Module, int32, int32))(m, b, H)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto O
C:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	goto D
F:
	Fn8240(m, l0, p, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = 3
	goto b
G:
	Fn8240(m, l0, p|16, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	c = 3
	goto b
}
func Fn9333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var av, f, c, aw, ax, ay, az, aA, aB, u, I, o, d, p, aC, i int32
	var j, J, aD, K, aE, aF, aG, L, aH, N, aI, aJ, aK, O, aL, P int32
	var aM, aN, aO, aP, aQ, aR, Q, aS, g, b, aT, e, k, aU, R, S int32
	var v, aV, aW, aX, T, aY, aZ, U, V, w, a0, a1, a2, W, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, X, bt, bu, bv, bw, Y, bx, by int32
	var bz, bA, bB, x, bC, bD, Z, aa, ab, l, ac, ad, q, ae, bE, bF int32
	var bG, af, bH, ag, bI, ah, ai, r, bJ, bK, aj, y, z, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, n, bV, bW, bX, A, ak, al, h, am int32
	var bY, bZ, B, C, b0, an, D, ao, s, t, b1, ap, b2, b3, aq, E int32
	var ar, F, G, as, at, H, b4, au, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf int32
	_ = bY
	av = m.G0
	f = av - 16
	m.G0 = f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if uint32(c) <= 150 {
		goto v
	}
	if c == 203 {
		goto f
	}
	if c != 151 {
		goto g
	}
f:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	Fn9354(m, l0, l1, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	Fn9354(m, l0, l1, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
g:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if aw == 1 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	u = aA + aB<<4
x:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if I == 254 {
		goto y
	}
	e = I
	k = u
z:
	switch e - 254 {
	case 0:
		goto j
	case 1:
		goto b
	default:
	}
	switch c - 152 {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 37, 38, 39, 40, 41, 42, 44, 45:
		goto l
	case 17:
		goto A
	case 35, 36, 43:
		goto B
	case 46:
		goto C
	default:
	}
	switch c - 43 {
	case 0, 3:
		goto D
	case 1, 4:
		goto k
	case 2, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		goto l
	case 34:
		goto m
	default:
	}
	if c == 125 {
		goto m
	}
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aZ == 0 {
		goto b
	}
	U = 0
	V = U
	w = U
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+w)))
	Fn9354(m, l0, l1, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = V + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(W) < uint32(a3) {
		V = W
		w = w + 4
		goto E
	}
	goto b
F:
	if c == 78 {
		goto f
	}
	goto g
v:
	switch c - 107 {
	case 0, 19:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto g
	default:
		goto F
	}
j:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aU == 0 {
		goto b
	}
	R = 0
	S = R
	v = R
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+v)))
	Fn9354(m, l0, l1, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	T = S + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(T) < uint32(aY) {
		S = T
		v = v + 4
		goto G
	}
	goto b
w:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+124))
	az = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = ay + az<<4
	goto x
y:
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+44))
	i = aC + o*24
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j&1022 == d {
		b = d
		goto c
	}
	if j&1 != 0 {
		b = d
		goto c
	}
	if j&1020 == 0 {
		goto H
	}
	if j&1018 == 0 {
		goto I
	}
	if j&1014 == 0 {
		goto J
	}
	if j&1006 != 0 {
		b = d
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aP&1 == 0 {
		b = d
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if aQ != 0 {
		b = d
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aR != 0 {
		b = d
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q != aS {
		b = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	g = 4
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	b = f
c:
	if b == 0 {
		goto j
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	e = aT
	k = b
	goto z
H:
	J = 1
	aD = *(*int32)(unsafe.Add(a, uint32(p)+40))
	K = *(*int32)(unsafe.Add(a, uint32(aD+o<<5)+8))
	if K < 0 {
		g = J
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+K*28)+24)))
	if aG != 124 {
		g = J
		goto d
	}
	b = d
	goto c
I:
	L = 2
	aH = *(*int32)(unsafe.Add(a, uint32(p)+40))
	N = *(*int32)(unsafe.Add(a, uint32(aH+o<<5)+8))
	if N < 0 {
		g = L
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+N*28)+24)))
	if aK != 124 {
		g = L
		goto d
	}
	b = d
	goto c
J:
	O = 3
	aL = *(*int32)(unsafe.Add(a, uint32(p)+40))
	P = *(*int32)(unsafe.Add(a, uint32(aL+o<<5)+8))
	if P < 0 {
		g = O
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+P*28)+24)))
	if aO != 124 {
		g = O
		goto d
	}
	b = d
	goto c
a:
	return
n:
	b4 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if H != 0 {
		goto K
	}
	au = l3 + 16
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	b6 = *(*int32)(unsafe.Add(a, uint32(at)+68))
	b7 = base.I32_div_s(l3+b5-b6, int32(7))
	b8 = *(*int32)(unsafe.Add(a, uint32(b4+b7)))
	Fn9354(m, l0, l1, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am == 0 {
		goto M
	}
	B = am
N:
	C = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C+(b0|B)<<2)))
	if an == -1 {
		goto O
	}
	D = an + C
	ao = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ao == h {
		F = D
		goto p
	}
	s = D
	t = ao
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if b1 != B {
		goto h
	}
	if t == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ap != b2 {
		goto h
	}
	b3 = Fn27942(m, t+16, h+16, ap)
	a = m.M
	if b3 == 0 {
		F = s
		goto p
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aq == -1 {
		goto Q
	}
	E = aq + C
	ar = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ar != h {
		s = E
		t = ar
		goto P
	}
	F = E
p:
	G = F
q:
	as = ak
	at = al
	H = G
	goto n
e:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+n<<2)))
	Fn9354(m, l0, l1, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
R:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	n = base.B2i32(bU == 3)
	goto e
B:
	if c != 187 {
		goto r
	}
	if e != 4 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(X)+124))
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(bt+bu<<4)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = bv
	ac = bw
	ad = X
S:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = 0
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bE&4 != 0 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+(bI|q)<<2)))
	if ah == -1 {
		y = ae
		goto i
	}
	ai = ah
U:
	r = ai + ag
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bJ != q {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bK != 0 {
		goto s
	}
	z = r
t:
	as = ac
	at = ad
	H = z
	goto n
m:
	if e != 7 {
		goto V
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+24))
	n = base.B2i32(bs != 0)
	goto e
C:
	n = base.B2i32(e != 1)
	goto e
A:
	n = base.B2i32(e == 1)
	goto e
k:
	bc = Fn9347(m, f, k)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == -1 {
		goto W
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	n = base.B2i32(bk == 2)
	goto e
D:
	a4 = Fn9347(m, f, k)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != -1 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Fn9354(m, l0, l1, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	Fn9354(m, l0, l1, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
W:
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	Fn9354(m, l0, l1, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Fn9354(m, l0, l1, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
V:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	Fn9354(m, l0, l1, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	Fn9354(m, l0, l1, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
u:
	if bB == 0 {
		goto X
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = bT - 1
	goto e
r:
	if c != 188 {
		goto Y
	}
	if e == 6 {
		Y = *(*int32)(unsafe.Add(a, uint32(l0)))
		bx = *(*int32)(unsafe.Add(a, uint32(Y)+124))
		by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		bz = *(*int32)(unsafe.Add(a, uint32(bx+by<<4)))
		bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		A = bz
		ak = bA
		al = Y
		goto o
	}
Y:
	bB = base.B2i32(c != 195)
	if c != 195 {
		goto u
	}
	if base.B2i32(e == 4)|base.B2i32(e == 6) == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+124))
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(bC+bD<<(uint(Z)%32))))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != Z {
		A = aa
		ak = ab
		al = x
		goto o
	}
	l = aa
	ac = ab
	ad = x
	goto S
i:
	z = y
	goto t
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(q) < uint32(bF) {
		goto Z
	}
aa:
	z = 0
	goto t
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	af = bG + q<<4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if bH != 0 {
		y = af
		goto i
	}
	goto aa
ab:
	y = ae
	goto i
s:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aj != -1 {
		ai = aj
		goto U
	}
	goto ab
X:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+68))
	bQ = base.I32_div_s(l3+bN-bP, int32(7))
	bR = *(*int32)(unsafe.Add(a, uint32(bM+bQ)))
	Fn9354(m, l0, l1, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
M:
	bY = Fn11765(m, h)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = bZ
	goto N
O:
	G = 0
	goto q
Q:
	G = 0
	goto q
K:
	au = H
	goto L
}
func Fn10022(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, f, d, g, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		if l1 == 0 {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0)+20))
			if uint32(e) < uint32(l1) {
				b = a
			} else {
				f = *(*int32)(unsafe.Add(c, uint32(l0)+28))
				d = 20
				g = *(*int32)(unsafe.Add(c, uint32(f+l1*d-d)))
				b = g + 16
			}
		}
	}
	return b
}
func Fn10101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, c, z, j, f, Y, u, p, q, Z, aa, ab, ac, ad, A, ae int32
	var v, r, s, t, af, ag, ah, ai, aj, ak, w, al, am, x, B, an int32
	var ao, ap, aq, ar, C, D, E, y, h, g, k, as, l, at, F, G int32
	var au, H, I, av, aw, ax, J, d, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, K, aL, L, aM, N, aN, O, aO, aP, aQ, i int32
	var aR, aS, b, aT, n, aU, P, Q, aV, R, S, aW, aX, aY, T, e int32
	var aZ, U, a0, a1, a2, a3, a4, V, a5, W, a6, o int32
	var a7, a8, a9, ba, bb int64
	_, _, _ = aB, aH, a1
	X = m.G0
	c = X - 32
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z != 10 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = j + 8
	Y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if Y != 0 {
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	v = ae
	r = f
o:
	s = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if int32(uint32(t)>>(uint(v)%32))&s != 0 {
		o = s
		goto e
	}
	if t&29360128 == 0 {
		w = t
		goto j
	}
	if v&255 != 8 {
		w = t
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	a8 = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a8
	ai = Fn10066(m, af, c, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		o = s
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = ak
j:
	al = Fn10057(m, w, r, l2, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		o = s
		goto e
	}
	i = r
d:
	if l3 == 0 {
		goto p
	}
	aS = m.G0
	b = aS - 48
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	if aT != 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	n = Fn9850(m, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if P == 10 {
		goto q
	}
	R = i
	S = P
r:
	switch S&255 - 2 {
	case 0, 1, 16:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8, 9, 13, 15:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 14:
		goto D
	case 17:
		goto E
	default:
		T = 8710061
	}
F:
	e = T
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = Fn9852(m, a0, b+44, b+40, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	Fn11871(m, 9035064, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if V&64 != 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	W = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto f
	}
	if V&128 != 0 {
		goto G
	}
	Fn9438(m, n)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
f:
	m.G0 = b + 48
k:
	o = 0
e:
	m.G0 = c + 32
	return o
g:
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	B = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	if B&65280 != 0 {
		goto H
	}
I:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aq = Fn10058(m, ap, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto J
	}
	Fn11796(m, c+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = f
	goto d
K:
	if p&32 == 0 {
		i = f
		goto d
	}
	if q != 4 {
		i = f
		goto d
	}
	goto g
m:
	v = z
	r = l1
	goto o
n:
	u = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if int32(uint32(p)>>(uint(q)%32))&u != 0 {
		o = u
		goto e
	}
	if p&29360128 == 0 {
		goto l
	}
	if q != 8 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a7 = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	ac = Fn10066(m, Z, c+8, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		o = u
		goto e
	}
	if l2 != 0 {
		i = f
		goto d
	}
L:
	if p&112 != 0 {
		goto g
	}
	A = 12
	if p&A != A {
		i = f
		goto d
	}
	goto g
l:
	if l2 != 0 {
		goto K
	}
	if q == 1 {
		i = f
		goto d
	}
	goto L
a:
	return 0
H:
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	goto I
J:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D&1 != 0 {
		goto M
	}
	E = C + 24
N:
	y = *(*int32)(unsafe.Add(a, uint32(E)))
	h = m.G0
	g = h + -64
	m.G0 = g
	a9 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = a9
	k = Fn9850(m, h+-16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ba
	l = Fn9850(m, h+-24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 10 {
		goto O
	}
	H = f
	I = F
P:
	switch I&255 - 2 {
	case 0, 1, 16:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto V
	case 7:
		goto W
	case 8, 9, 13, 15:
		goto X
	case 10:
		goto Y
	case 11:
		goto Z
	case 12:
		goto aa
	case 14:
		goto ab
	case 17:
		goto ac
	default:
		J = 8710061
	}
ad:
	d = J
c:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aB = Fn9852(m, aA, h+-4, h+-8, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = Fn9852(m, aG, h+-4, h+-8, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+-48))) = aF
	*(*int32)(unsafe.Add(a, uint32(h+-40))) = l
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(h+-44))) = aJ
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	Fn11871(m, 9035218, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if K&64 != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	L = aL - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto h
	}
	if K&128 != 0 {
		goto ae
	}
	Fn9438(m, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if N&64 != 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	O = aN - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto i
	}
	if N&128 != 0 {
		goto af
	}
	Fn9438(m, l)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	m.G0 = g - -64
	Fn11796(m, c+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto k
M:
	E = D&-2 + 8
	goto N
Q:
	J = 8704188
	goto ad
X:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	d = 8493834
	goto c
ab:
	d = 8894789
	goto c
aa:
	d = 8890053
	goto c
U:
	d = 8414624
	goto c
Z:
	d = 8837936
	goto c
Y:
	d = 8838188
	goto c
W:
	d = 8868385
	goto c
T:
	d = 8757634
	goto c
S:
	d = 8493975
	goto c
R:
	d = 8459706
	goto c
V:
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	d = ax + 16
	goto c
O:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	I = au
	goto P
ae:
	Fn27978(m, k)
	a = m.M
	goto h
af:
	Fn27978(m, l)
	a = m.M
	goto i
p:
	Fn10067(m, l0, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto k
s:
	T = 8704188
	goto F
z:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	e = 8493834
	goto b
D:
	e = 8894789
	goto b
C:
	e = 8890053
	goto b
w:
	e = 8414624
	goto b
B:
	e = 8837936
	goto b
A:
	e = 8838188
	goto b
y:
	e = 8868385
	goto b
v:
	e = 8757634
	goto b
u:
	e = 8493975
	goto b
t:
	e = 8459706
	goto b
x:
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	e = aY + 16
	goto b
q:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aV
	goto r
G:
	Fn27978(m, n)
	a = m.M
	goto f
}
func Fn10526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, d, ak, n, t, al, H, am, e, I, J, an, o, ao, ap, aq int32
	var u, ar, K, as, L, at, au, h, av, N, aw, ax, v, ay, O, az int32
	var b, aA, i, P, g, w, r, aB, x, y, l, Q, z, R, A, S int32
	var B, T, U, V, C, aC, W, D, X, Y, s, aD, j, aE, aF, aG int32
	var p, E, aH, aI, aJ, aK, aL, Z, aM, aN, aO, aP, q, aQ, aR, aS int32
	var aT, aU, aV, k, aW, aX, aa, aY, aZ, a0, a1, a2, ab, a3, ac, a4 int32
	var a5, f, ad, a6, a7, a8, a9, ba, F, bb, ae, bc, af, bd, be, bf int32
	var ag int32
	var bg, bh int64
	var c, ah, G, ai float64
	_, _ = aS, a8
	aj = m.G0
	d = aj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ak
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if al&1 != 0 {
		goto j
	}
	if t&255 != 10 {
		b = n
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	N = av - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N == 0 {
		goto k
	}
	v = h + 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ay == 0 {
		b = v
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	b = v
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + aA
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if P != 6 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < w {
		q = g
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w <= 47 {
		goto m
	}
n:
	x = g + 16
	y = d + 12
	l = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = base.B2i32(Q == 45)
	R = x + z
	A = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(A == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		j = l
		goto d
	}
	S = r - z
	if 10 < S {
		j = l
		goto d
	}
	if base.B2i32(S == 10)&base.B2i32(51 <= A) != 0 {
		j = l
		goto d
	}
	B = A - 48
	*(*int32)(unsafe.Add(a, uint32(y))) = B
	if Q == 45 {
		goto o
	}
	T = 1
p:
	if r != T {
		goto q
	}
	s = B
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aD == 45 {
		goto s
	}
	if s < 0 {
		j = l
		goto d
	}
t:
	j = 1
d:
	if j == 0 {
		q = g
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = aE
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	a8 = Fn11302(m, a7, ad, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if bb == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	bc = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bc - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn11795(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
g:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = bf + 28
v:
	m.G0 = d + 32
	return ag
j:
	if t&255 == 12 {
		goto w
	}
	e = n
	I = t
x:
	if I&255 == 10 {
		goto y
	}
	o = Fn9460(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 111669149698
	bg = *(*int64)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = o
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ar == 0 {
		b = e
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	L = as - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		b = e
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11795(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = e
	goto c
w:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	e = H
	I = am
	goto x
y:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = an + 1
	goto z
a:
	return 0
k:
	bh = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bh
	Fn9481(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	b = d + 16
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	ad = f
	goto u
A:
	Fn10540(m, i)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if a2 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
B:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	Fn11863(m, 2, 9241943, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	f = a0
	goto b
C:
	f = 1
	goto b
D:
	f = 0
	goto b
E:
	c = *(*float64)(unsafe.Add(a, uint32(i)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto F
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto G
	}
	k = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		f = k
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		f = k
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(k)) != 0 {
		f = k
		goto b
	}
	Fn11643(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = k
	goto b
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	aS = Fn11285(m, aR, q, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
H:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E&65280 != 0 {
		goto I
	}
J:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	if aK != 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	q = aP
	goto e
L:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	f = aF
	goto b
l:
	switch P - 1 {
	case 0:
		goto H
	case 1:
		goto D
	case 2:
		goto C
	case 3:
		goto L
	case 4:
		goto E
	default:
		goto A
	case 8:
		goto B
	}
m:
	if w != 45 {
		q = g
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((aB-58)&255) < 246 {
		q = g
		goto e
	}
	goto n
o:
	T = 2
	goto p
q:
	U = z ^ -1 + r
	V = B
	C = R + 1
M:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	W = (aC - 48) & 255
	if 9 < uint32(W) {
		j = l
		goto d
	}
	D = V*10 + W
	*(*int32)(unsafe.Add(a, uint32(y))) = D
	X = 1
	Y = U - X
	if Y != 0 {
		U = Y
		V = D
		C = C + X
		goto M
	}
	s = D
	goto r
s:
	if s-1 < 0 {
		j = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0 - s
	goto t
I:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
	goto J
K:
	if E&65280 == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = aL - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = aO
	goto v
F:
	Fn11644(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = 0
	goto h
G:
	Fn11644(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ah)), c)
	if base.F64_lt(G, float64(0)) != 0 {
		goto N
	}
	ai = G
O:
	k = base.I32_trunc_sat_f64_u(ai)
	goto h
N:
	ai = base.F64_add(base.F64_ceil(G), ah)
	goto O
}
func Fn10849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, ax, b, ay, d, az, aA, aB, aC, aD, aE, aF, z, g, aG, l int32
	var n, i, aH, aI, A, aJ, aK, B, q, C, aL, D, E, F, G, h int32
	var H, I, o, J, K, L, N, r, O, P, Q, R, s, S, T, U int32
	var j, V, W, X, aM, aN, p, Y, Z, t, u, aa, ab, ac, ad, ae int32
	var c, af, f, ag, ah, v, aO, aP, ai, aQ, aR, aj, aS, aT, aU, aV int32
	var ak, aW, aX, al, k, am, aY, an, aZ, ao, a0, a1, ap, w, a2, a3 int32
	var a4, e, aq, a5, ar, as, a6, a7, a8, at, a9, ba, bb, bc, bd, x int32
	var be, au, av, y, bf int32
	var bg, bh, bi, bj int64
	_, _, _, _ = aU, a4, a6, ba
	aw = m.G0
	m.G0 = aw - 32
	ax = m.G0
	if ax < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if az&8 == 0 {
		goto c
	}
	Fn10074(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	if aB == 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC&6 == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 0
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al != 0 {
		goto l
	}
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w&134479872 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = b
b:
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	if bd != 0 {
		goto o
	}
	av = l1 + 28
p:
	y = av
e:
	bf = m.G0
	m.G0 = bf + 32
	return y
k:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aE == 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = l0 + aR
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.T0[aS].(func(*base.Module, int32, int32))(m, b, aj)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25491588
	aV = *(*int32)(unsafe.Add(a, _consts[64]))
	ak = aV - 1
	*(*int32)(unsafe.Add(a, _consts[64])) = ak
	if ak == 0 {
		goto r
	}
s:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if aW == 1 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[63])) = l0
	goto d
a:
	return 0
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + aF
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aG) < uint32(g) {
		goto v
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aN&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + g*28
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(p) <= uint32(g) {
		goto g
	}
	Y = b + g<<4 + 48
	Z = p - g
	t = Z & 7
	if t != 0 {
		goto w
	}
	ad = Y
	ae = Z
x:
	if 4294967288 < uint32(g-p) {
		goto g
	}
	c = ad
	af = ae
y:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = f
	*(*int32)(unsafe.Add(a, uint32(c+104))) = f
	*(*int32)(unsafe.Add(a, uint32(c+88))) = f
	*(*int32)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(c+56))) = f
	*(*int32)(unsafe.Add(a, uint32(c+40))) = f
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(c+ag))) = f
	ah = af - ag
	if ah != 0 {
		c = c + 128
		af = ah
		goto y
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if v&1 != 0 {
		goto z
	}
	ai = v
A:
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	y = aQ | 1
	goto e
v:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if aH&1 == 0 {
		goto B
	}
C:
	A = l << 4
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+60))
	B = aJ + aK
	if i == B {
		goto D
	}
	E = b + A
	F = (B - i) << 4
	if i+1 == l {
		goto E
	}
	G = l - i
	h = E
	H = 0
	I = G & -2
F:
	o = h + F
	J = 40
	K = h + J
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(o+J))) = L
	N = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	r = 32
	bg = *(*int64)(unsafe.Add(a, uint32(h+r)))
	*(*int64)(unsafe.Add(a, uint32(o+r))) = bg
	O = 24
	P = h + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(o+O))) = Q
	R = 16
	bh = *(*int64)(unsafe.Add(a, uint32(h+R)))
	*(*int64)(unsafe.Add(a, uint32(o+R))) = bh
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	s = Q | (H | L)
	S = h - r
	T = I - 2
	if T != 0 {
		h = S
		H = s
		I = T
		goto F
	}
	if G&1 == 0 {
		X = s
		goto G
	}
	U = s
	j = S + 32
H:
	V = F + j
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = W
	bi = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(V))) = bi
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	X = U | W
G:
	if X&65280 == 0 {
		goto h
	}
I:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM | 524288
h:
	goto f
B:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + i*28
	goto C
D:
	q = b + A + 41
	C = i - l
J:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aL != 0 {
		goto I
	}
	D = C + 1
	if D != 0 {
		q = q - 16
		C = D
		goto J
	}
	goto h
E:
	U = 0
	j = E + 32
	goto H
w:
	u = Y
	aa = t
K:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 0
	ab = u + 16
	ac = aa - 1
	if ac != 0 {
		u = ab
		aa = ac
		goto K
	}
	ad = ab
	ae = p - g - t
	goto x
z:
	aO = *(*int32)(unsafe.Add(a, _consts[66]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+v)))
	ai = aP
	goto A
r:
	*(*int32)(unsafe.Add(a, _consts[64])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
t:
	Fn10106(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto u
l:
	k = b + 48
	am = al
L:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if aY == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
i:
	ap = am - 1
	if ap != 0 {
		k = k + 16
		am = ap
		goto L
	}
	goto m
n:
	if w&134217728 != 0 {
		goto M
	}
N:
	if w&262144 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	goto b
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10114(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto N
O:
	a4 = 25636336
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[67])) = aq
	bj = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, _consts[62])) = bj
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = a5 - e
	if ar == 16384 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, _consts[68]))
	if 31 < uint32(at) {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[69]))
	if ar != a9 {
		goto j
	}
	ba = 25637460
	bb = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bb
	*(*int32)(unsafe.Add(a, _consts[68])) = at + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = e
	goto b
P:
	as = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(as) <= 31 {
		goto Q
	}
	Fn9438(m, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
Q:
	a6 = 25637468
	a7 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7
	*(*int32)(unsafe.Add(a, _consts[71])) = as + 1
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	goto b
j:
	Fn9438(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if be == 149 {
		av = x
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = x
	au = 25636712
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	y = au
	goto e
}
func Fn11355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bG, b, y, bH, am, an, bI, ao, ap, t, z, bJ, bK, aq, c int32
	var l, bL, ar, as, at, A, B, au, bM, av, bN, aw, C, ax, D, E int32
	var bO, bP, ay, d, bQ, az, aA, aB, F, G, aC, bR, aD, bS, aE, H int32
	var aF, I, aG, aH, q, aI, bT, u, aJ, aK, aL, aM, bU, aN, aO, aP int32
	var r, v, aQ, bV, bW, bX, aR, e, n, bY, aS, aT, aU, J, K, aV int32
	var bZ, aW, b0, aX, L, aY, N, O, b1, b2, aZ, f, b3, a0, a1, a2 int32
	var P, Q, a3, b4, a4, b5, a5, R, a6, S, a7, a8, g, a9, ba, b6 int32
	var bb, bc, bd, be, bf, T, U, b7, bg, h, o, b8, bh, bi, bj, V int32
	var W, bk, b9, bl, ca, bm, X, bn, Y, Z, cb, cc, bo, i, cd, bp int32
	var bq, br, aa, ab, bs, ce, bt, cf, bu, ac, bv, ad, bw, cg, j, k int32
	var ch, bx, ae, af, by, ci, bz, cj, bA, ag, bB, ah, ck, cl, s, bC int32
	var ai, cm, cn, co, cp, cq, w, bD, p, x, bE, bF, cr, aj int32
	var cs, ct, ak int64
	al = 0
	bG = m.G0
	b = bG - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if y&256 != 0 {
		goto E
	}
	aK = al
F:
	if y&4194304 != 0 {
		goto G
	}
	aN = l3
	aO = l3 + 8
H:
	aP = int32(uint32(y)>>18) & 2
	r = aN
	v = aK
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aQ&524288 != 0 {
		goto J
	}
	if aQ&16777216 == 0 {
		x = v
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, _consts[74]))
	aR = *(*int32)(unsafe.Add(a, uint32(bX)+264))
	e = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	n = *(*int32)(unsafe.Add(a, uint32(r)))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if e != bY {
		goto b
	}
	aS = 16
	aT = n + aS
	aU = aR + aS
	if aT == aU {
		goto K
	}
	if e == 0 {
		goto k
	}
	J = aT
	K = aU
	aV = e
L:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[75]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[75]))))
	if aW == aX {
		goto M
	}
	N = aW - aX
l:
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 0 {
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if b1&2 != 0 {
		a7 = O
		goto m
	}
	g = O
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	if base.I32_wrap_i64(int64(uint64(ak)>>32))&4194304 != 0 {
		goto N
	}
	bb = b + 24
	bc = b + 32
O:
	bd = g + 16
	be = 0
	bf = be
	T = bb
	U = be
P:
	b7 = *(*int32)(unsafe.Add(a, _consts[74]))
	bg = *(*int32)(unsafe.Add(a, uint32(b7)+264))
	h = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if h != b8 {
		goto d
	}
	bh = 16
	bi = o + bh
	bj = bg + bh
	if bi == bj {
		goto Q
	}
	if h == 0 {
		goto n
	}
	V = bi
	W = bj
	bk = h
R:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[75]))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[75]))))
	if bl == bm {
		goto S
	}
	Y = bl - bm
o:
	if Y != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z == 0 {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if cb&2 != 0 {
		bw = Z
		goto p
	}
	j = Z
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != ch {
		goto q
	}
	bx = j + 16
	if bx == bd {
		goto T
	}
	if k == 0 {
		goto r
	}
	ae = bx
	af = bd
	by = k
U:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[75]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[75]))))
	if bz == bA {
		goto V
	}
	ah = bz - bA
s:
	if ah != 0 {
		goto q
	}
	p = 2
f:
	if aP^p == 2 {
		aj = p
		goto t
	}
	x = base.B2i32(p == -1) | v
j:
	bE = r + 8
	if uint32(bE) < uint32(aO) {
		r = bE
		v = x
		goto I
	}
	if x&1 != 0 {
		goto W
	}
	bF = aP
X:
	aj = bF
t:
	m.G0 = b + 32
	return aj
Y:
	Fn11383(m, aI, q)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aj = 2
	goto t
E:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if bH&64 != 0 {
		goto Z
	}
	ao = l1
	ap = l1 + 8
aa:
	t = ao
	z = al
ab:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	if bJ&1 == 0 {
		u = z
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, _consts[74]))
	aq = *(*int32)(unsafe.Add(a, uint32(bK)+264))
	c = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c != bL {
		goto g
	}
	ar = 16
	as = l + ar
	at = aq + ar
	if as == at {
		goto ac
	}
	if c == 0 {
		goto v
	}
	A = as
	B = at
	au = c
ad:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[75]))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[75]))))
	if av == aw {
		goto ae
	}
	D = av - aw
w:
	if D != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		goto g
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if bO&2 != 0 {
		aG = E
		goto x
	}
	q = E
h:
	aI = Fn11353(m, l0, q, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if aI != 0 {
		goto Y
	}
	u = 1
u:
	aJ = t + 8
	if uint32(aJ) < uint32(ap) {
		t = aJ
		z = u
		goto ab
	}
	aK = u
	goto F
Z:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = am + 4
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = an
	ap = an + bI<<3
	goto aa
x:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == 0 {
		u = z
		goto u
	}
	q = aH
	goto h
g:
	bP = *(*int32)(unsafe.Add(a, _consts[74]))
	ay = *(*int32)(unsafe.Add(a, uint32(bP)+260))
	d = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if d != bQ {
		q = l
		goto h
	}
	az = 16
	aA = l + az
	aB = ay + az
	if aA == aB {
		goto af
	}
	if d == 0 {
		goto y
	}
	F = aA
	G = aB
	aC = d
ag:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[75]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[75]))))
	if aD == aE {
		goto ah
	}
	I = aD - aE
z:
	if I != 0 {
		q = l
		goto h
	}
	aG = l0
	goto x
ac:
	D = 0
	goto w
v:
	D = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto w
ae:
	C = 1
	ax = au - C
	if ax != 0 {
		A = A + C
		B = B + C
		au = ax
		goto ad
	}
	goto v
af:
	I = 0
	goto z
y:
	I = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto z
ah:
	H = 1
	aF = aC - H
	if aF != 0 {
		F = F + H
		G = G + H
		aC = aF
		goto ag
	}
	goto y
a:
	return 0
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	aM = aL + 4
	bU = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = aM
	aO = aM + bU<<3
	goto H
J:
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	bV = Fn11355(m, l0, b+16, l2, b+8)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	p = bV
	goto f
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		x = v
		goto j
	}
	g = a8
	goto c
b:
	b2 = *(*int32)(unsafe.Add(a, _consts[74]))
	aZ = *(*int32)(unsafe.Add(a, uint32(b2)+260))
	f = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if f != b3 {
		g = n
		goto c
	}
	a0 = 16
	a1 = n + a0
	a2 = aZ + a0
	if a1 == a2 {
		goto ai
	}
	if f == 0 {
		goto A
	}
	P = a1
	Q = a2
	a3 = f
aj:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[75]))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[75]))))
	if a4 == a5 {
		goto ak
	}
	S = a4 - a5
B:
	if S != 0 {
		g = n
		goto c
	}
	a7 = l2
	goto m
K:
	N = 0
	goto l
k:
	N = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto l
M:
	L = 1
	aY = aV - L
	if aY != 0 {
		J = J + L
		K = K + L
		aV = aY
		goto L
	}
	goto k
ai:
	S = 0
	goto B
A:
	S = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto B
ak:
	R = 1
	a6 = a3 - R
	if a6 != 0 {
		P = P + R
		Q = Q + R
		a3 = a6
		goto aj
	}
	goto A
N:
	a9 = base.I32_wrap_i64(ak)
	ba = a9 + 4
	b6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = ba
	bc = ba + b6<<3
	goto O
al:
	p = 0 - w&1
	goto f
p:
	cg = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	j = cg
	goto e
d:
	cc = *(*int32)(unsafe.Add(a, _consts[74]))
	bo = *(*int32)(unsafe.Add(a, uint32(cc)+260))
	i = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if i != cd {
		j = o
		goto e
	}
	bp = 16
	bq = o + bp
	br = bo + bp
	if bq == br {
		goto am
	}
	if i == 0 {
		goto C
	}
	aa = bq
	ab = br
	bs = i
an:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[75]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[75]))))
	if bt == bu {
		goto ao
	}
	ad = bt - bu
D:
	if ad != 0 {
		j = o
		goto e
	}
	bw = l0
	goto p
Q:
	Y = 0
	goto o
n:
	Y = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto o
S:
	X = 1
	bn = bk - X
	if bn != 0 {
		V = V + X
		W = W + X
		bk = bn
		goto R
	}
	goto n
am:
	ad = 0
	goto D
C:
	ad = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto D
ao:
	ac = 1
	bv = bs - ac
	if bv != 0 {
		aa = aa + ac
		ab = ab + ac
		bs = bv
		goto an
	}
	goto C
q:
	if U == 0 {
		goto ap
	}
	s = U
aq:
	bC = 1
	ai = Fn11353(m, l0, j, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if ai == 0 {
		w = bC
		goto i
	}
	if s == 0 {
		w = bC
		goto i
	}
	cn = Fn11354(m, ai, s)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		w = bf
		goto i
	}
	Fn11383(m, ai, j)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn11383(m, s, g)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	p = 2
	goto f
T:
	ah = 0
	goto s
r:
	ah = base.B2i32(uint32(k) < uint32(k)) - base.B2i32(uint32(k) < uint32(k))
	goto s
V:
	ag = 1
	bB = by - ag
	if bB != 0 {
		ae = ae + ag
		af = af + ag
		by = bB
		goto U
	}
	goto r
ap:
	ck = Fn11353(m, l2, g, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	s = ck
	goto aq
i:
	bD = T + 8
	if uint32(bD) < uint32(bc) {
		bf = w
		T = bD
		U = s
		goto P
	}
	goto al
W:
	bF = -1
	goto X
}
func Fn12034(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, af, C, D, E, ag, f, F, ah, j, ai, r, G, H, d, I int32
	var l, i, w, n, J, K, x, b, L, s, N, O, o, t, y, P int32
	var e, p, k, z, q, Q, R, A, c, S, u, T, U, v, aj, V int32
	var W, X, Y, B, Z, aa, ab int32
	var ac, g, ad, h int64
	_, _ = ae, aj
	ae = base.B2i32(l0 < 0)
	if l0 < 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[76]))
	if af <= l0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[77]))
	if C == 0 {
		goto g
	}
	D = C + l0*20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 <= E {
		f = E
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ag != 1 {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 8
c:
	*(*int32)(unsafe.Add(a, _consts[56])) = 8
	return -1
h:
	j = Fn12033(m, 8484008, 67108864, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	if 0 <= j {
		goto j
	}
	ab = -1
k:
	return ab
a:
	F = 0
	ah = Fn27699(m, f, 1, F)
	a = m.M
	if F <= ah {
		goto h
	}
	goto c
b:
	if l0 < 0 {
		goto c
	}
	f = l0
	goto a
g:
	f = l0
	goto a
i:
	return 0
j:
	r = *(*int32)(unsafe.Add(a, _consts[76]))
	if f < r {
		goto l
	}
	if r != 0 {
		goto m
	}
	H = 64
n:
	d = H
o:
	if d <= f {
		d = d << 1
		goto o
	}
	I = *(*int32)(unsafe.Add(a, _consts[77]))
	l = Fn27980(m, I, d*20)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	if l == 0 {
		goto p
	}
	if d <= i {
		goto d
	}
	w = (d - i) & 3
	if w != 0 {
		goto q
	}
	x = i
r:
	if 4294967292 < uint32(i-d) {
		goto d
	}
	b = l + x*20
	L = d - x
s:
	s = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	N = 4
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b+N))) = g
	*(*int64)(unsafe.Add(a, uint32(b+12))) = g
	*(*int64)(unsafe.Add(a, uint32(b+24))) = g
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	*(*int64)(unsafe.Add(a, uint32(b+32))) = g
	*(*int64)(unsafe.Add(a, uint32(b+44))) = g
	*(*int32)(unsafe.Add(a, uint32(b+40))) = s
	*(*int64)(unsafe.Add(a, uint32(b+52))) = g
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = g
	*(*int32)(unsafe.Add(a, uint32(b+60))) = s
	*(*int64)(unsafe.Add(a, uint32(b+72))) = g
	O = L - N
	if O != 0 {
		b = b + 80
		L = O
		goto s
	}
d:
	*(*int32)(unsafe.Add(a, _consts[76])) = d
	*(*int32)(unsafe.Add(a, _consts[77])) = l
	o = d
	t = l
	y = 0
e:
	if o <= j {
		goto t
	}
	v = t
u:
	if y|base.B2i32(v == 0) != 1 {
		goto v
	}
w:
	aj = Fn27712(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[56])) = 48
	aa = -1
x:
	ab = aa
	goto k
l:
	G = *(*int32)(unsafe.Add(a, _consts[77]))
	o = r
	t = G
	y = base.B2i32(G == 0)
	goto e
m:
	H = r
	goto n
p:
	o = i
	t = I
	y = 1
	goto e
q:
	n = l + i*20
	J = w
y:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(n+4))) = ac
	*(*int64)(unsafe.Add(a, uint32(n+12))) = ac
	K = J - 1
	if K != 0 {
		n = n + 20
		J = K
		goto y
	}
	x = i + w
	goto r
v:
	V = v + f*20
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(X) <= uint32(W) {
		goto z
	}
	Y = X
A:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = Y + 1
	B = v + j*20
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	aa = j
	goto x
t:
	if o != 0 {
		goto B
	}
	P = 64
C:
	e = P
D:
	if e <= j {
		e = e << 1
		goto D
	}
	p = Fn27980(m, t, e*20)
	a = m.M
	if p == 0 {
		goto w
	}
	k = *(*int32)(unsafe.Add(a, _consts[76]))
	if e <= k {
		goto f
	}
	z = (e - k) & 3
	if z != 0 {
		goto E
	}
	A = k
F:
	if 4294967292 < uint32(k-e) {
		goto f
	}
	c = p + A*20
	S = e - A
G:
	u = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	T = 4
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c+T))) = h
	*(*int64)(unsafe.Add(a, uint32(c+12))) = h
	*(*int64)(unsafe.Add(a, uint32(c+24))) = h
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	*(*int64)(unsafe.Add(a, uint32(c+32))) = h
	*(*int64)(unsafe.Add(a, uint32(c+44))) = h
	*(*int32)(unsafe.Add(a, uint32(c+40))) = u
	*(*int64)(unsafe.Add(a, uint32(c+52))) = h
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = h
	*(*int32)(unsafe.Add(a, uint32(c+60))) = u
	*(*int64)(unsafe.Add(a, uint32(c+72))) = h
	U = S - T
	if U != 0 {
		c = c + 80
		S = U
		goto G
	}
f:
	*(*int32)(unsafe.Add(a, _consts[76])) = e
	*(*int32)(unsafe.Add(a, _consts[77])) = p
	v = p
	goto u
B:
	P = o
	goto C
E:
	q = p + k*20
	Q = z
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(q+4))) = ad
	*(*int64)(unsafe.Add(a, uint32(q+12))) = ad
	R = Q - 1
	if R != 0 {
		q = q + 20
		Q = R
		goto H
	}
	A = k + z
	goto F
z:
	Y = W
	goto A
}
func Fn13458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, W, e, X, Y, A, Z, t, aa, ab, ac, ad, ae, af, ag, j int32
	var ah, h, k, u, B, o, f, ai, d, aj, ak, C, D, p, E, F int32
	var v, al, am, q, G, H, r, I, w, an, ao, J, K, L, N, x int32
	var i, l, ap, O, y, s, aq, ar, z, g, P, Q, R, as, at, S int32
	var T, b, U, au, av, V, aw, ax, ay, az, aA, aB, aC, n int32
	c = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	if l0 == c {
		n = c
		goto d
	}
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	if l5 == 0 {
		goto b
	}
	if l6 == 0 {
		goto b
	}
	if l7 != 0 {
		goto f
	}
b:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	Fn14960(m, 8981437, 1140, 8507952)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	A = 0
	Fn13931(m, l0, 47, 110, A, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	n = c
d:
	m.G0 = e + 16
	return n
f:
	t = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2472))
	if aa == t {
		goto g
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	*(*int32)(unsafe.Add(a, uint32(l7))) = j
	ah = 65535
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(ah)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = e + 4
	B = e + 8
	o = e + 12
	if o == j {
		b = c
		goto a
	}
	if h == 0 {
		b = c
		goto a
	}
	if k == 0 {
		b = c
		goto a
	}
	if l2 == 0 {
		b = c
		goto a
	}
	if l3 == 0 {
		b = c
		goto a
	}
	if l4 == 0 {
		b = c
		goto a
	}
	if l5 == 0 {
		b = c
		goto a
	}
	if u == 0 {
		b = c
		goto a
	}
	if l7 == 0 {
		b = c
		goto a
	}
	if l6 == 0 {
		b = c
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(l7))) = f
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	*(*int32)(unsafe.Add(a, uint32(l6))) = -1
	ai = 65535
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	if k < 2 {
		b = c
		goto a
	}
	d = 1
	if uint32(k) < 34 {
		b = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aj|ak<<8 != 771 {
		b = d
		goto a
	}
	C = 34
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	if k == C {
		b = d
		goto a
	}
	D = k - 35
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+34)))
	if uint32(D) < uint32(p) {
		b = d
		goto a
	}
	E = D - p
	if uint32(E) < 2 {
		b = d
		goto a
	}
	F = E - 2
	v = p + h
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v)+35)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v)+36)))
	q = al<<8 | am
	if uint32(F) <= uint32(q) {
		b = d
		goto a
	}
	G = F + (q ^ -1)
	H = v + 35 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if uint32(G) < uint32(r) {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + q + r + 38
	I = G - r
	if uint32(I) < 2 {
		b = d
		goto a
	}
	w = H + 2 + r
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	J = an<<8 | ao
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J == 0 {
		b = d
		goto a
	}
	K = I - 2
	if K == 0 {
		b = d
		goto a
	}
	L = -4 - h
	N = w + 3
	x = K
	i = N
	l = 0
h:
	if uint32(x-1) < 3 {
		b = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ap) <= uint32(i-N) {
		b = d
		goto a
	}
	if 1 < l {
		b = d
		goto a
	}
	O = 4
	y = x - O
	s = i + O
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	z = 8
	g = aq | ar<<(uint(z)%32)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	Q = (P<<(uint(z)%32) | int32(uint32(P)>>(uint(z)%32))) & 65535
	if Q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = s + L
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	R = l + 1
j:
	if uint32(g) <= uint32(y) {
		S = R
		goto e
	}
	b = d
a:
	U = b
k:
	if U != 1 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2476)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2480)) = ay
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	*(*int32)(unsafe.Add(a, uint32(l0)+2492)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2484)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2496)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+2472)) = 1
	aC = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2488)) = aC
	n = t
	goto d
c:
	return 0
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+2480))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2484))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2496))
	*(*int32)(unsafe.Add(a, uint32(l6))) = af
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(ae)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	*(*int32)(unsafe.Add(a, uint32(l7))) = ag
	n = t
	goto d
m:
	b = d
	goto a
e:
	T = y - g
	if T != 0 {
		x = T
		i = g + s
		l = S
		goto h
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s + L
	as = 65037
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	if uint32(y) < uint32(g) {
		b = d
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(l6))) = at
	S = l + 1
	goto e
i:
	if Q != 65037 {
		R = l
		goto j
	}
	if g != 0 {
		goto n
	}
	U = 0
	goto k
l:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	Fn14960(m, 8981437, 1168, 8507952)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	V = 0
	Fn13931(m, l0, 47, 110, V, V)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	n = 0
	goto d
}
func Fn13913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, I, h, J, K, L, n, N, O, P, Q, R, S, T, U int32
	var s, V, t, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, j, an, ao, ap, aq, ar, as, at, au, av, o, aw int32
	var i, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, u, aP, aQ, aR, aS, aT, aU, aV, v, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, w, a4, x, a5, a6, a7, a8, y, a9, ba, bb, z int32
	var bc, bd, p, be, l, bf, A, B, bg, bh, bi, q, bj, g, C, D int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, E, bt, k, bu, bv, F, bw int32
	var bx, by, bz, bA, bB, bC, d, e, bD, bE, r, bF, G, bG, bH, f int32
	var bI, H, bJ, bK int64
	_ = an
	c = m.G0
	b = c + -64
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if I&8 == 0 {
		f = 2
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(h)+144))
	if J == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = Fn15882(m, l1, 44, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	R = Fn15871(m, l1, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn15871(m, l1, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	s = c + -32
	if s == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	t = 1
i:
	if t == 0 {
		goto b
	}
	W = Fn15868(m, l1, 4214, c+-20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	Y = Fn15882(m, l1, 1, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	aa = Fn15882(m, l1, 772, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	bI = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	ac = Fn15882(m, l1, bI, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+96))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, ae, l1, c+-36)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	ak = Fn15882(m, l1, base.I64_extend_i32_u(base.B2i32(aj == 0)), 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	am = m.G0
	j = am - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	H = 1000000000
	an = Fn27713(m, 0, H, j+8)
	a = m.M
	bJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bK = base.I64_div_u_s(bJ, H)
	m.G0 = j + 16
	ao = Fn15882(m, l1, bK, 8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn15871(m, l1, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn15868(m, l1, 64, c+-4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto j
	}
b:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2117, 8842031)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 80, 786691, o, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = o
c:
	m.G0 = b - -64
	return f
g:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2098, 8842031)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 80, 287, n, n)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		f = n
		goto c
	}
a:
	return 0
j:
	i = 0
	ax = Fn13359(m, l0, i)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		f = i
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aA = Fn13530(m, l0, az, 64, c+-44)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		f = i
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = Fn15867(m, l1, aC, c+-8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF != aG {
		goto e
	}
	aH = Fn15872(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto e
	}
	aJ = Fn15871(m, l1, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto e
	}
	aL = Fn15868(m, l1, 4096, c+-12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto k
	}
e:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2137, 8842031)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 80, 786691, u, u)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = i
	goto c
h:
	t = 0
	goto i
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+144))
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, O, aQ, c+-52)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = Fn15867(m, l1, aX, c+-16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a0 != a1 {
		goto f
	}
	a2 = Fn15872(m, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto f
	}
	w = c + -40
	if w == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	x = 1
n:
	if x == 0 {
		goto f
	}
	a5 = Fn15868(m, l1, 32, c+-24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto o
	}
f:
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2154, 8842031)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 80, 786691, y, y)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = i
	goto c
l:
	Fn14959(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2145, 8842031)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	v = 0
	Fn13931(m, l0, 80, 400, v, v)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = i
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 32
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = ba - bb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	if 4183 <= uint32(z) {
		goto p
	}
	l = Fn15015(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	A = 524294
	B = 2172
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+672))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	q = Fn15600(m, bg, bh, bi+452, 32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if l == 0 {
		d = B
		e = A
		goto d
	}
	if q == 0 {
		d = B
		e = A
		goto d
	}
	g = 786691
	C = 2182
	D = 0
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+672))
	bm = Fn15475(m, l, D, 9171683, bk, bl, q, D)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm <= 0 {
		d = C
		e = g
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	br = Fn15483(m, l, bo, c+-48, bp, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br <= 0 {
		d = C
		e = g
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 4214 < uint32(E+bt) {
		goto q
	}
	k = 2196
	bu = Fn15867(m, l1, E, c+-28)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		d = k
		e = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F != bw {
		d = k
		e = g
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bx != F-by {
		d = k
		e = g
		goto d
	}
	bz = Fn15872(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		d = k
		e = g
		goto d
	}
	bB = Fn15872(m, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		G = 1
		goto r
	}
	d = k
	e = g
d:
	Fn14959(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn14960(m, 8977694, d, 8842031)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	r = 0
	Fn13931(m, l0, 80, e, r, r)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	G = r
r:
	Fn15016(m, l)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15598(m, q)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	f = G
	goto c
m:
	x = 0
	goto n
p:
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2161, 8842031)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 80, 786691, p, p)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = p
	goto c
q:
	d = 2187
	e = g
	goto d
}
func Fn13974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, at, b, g, E, au, av, F, aw, G, s, H, ax, ay, I, J int32
	var K, L, az, aA, t, aB, c, aC, aD, aE, u, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, v, aP, l, n, N, j, w, aQ, O, aR, P int32
	var aS, o, x, aT, Q, aU, aV, R, aW, aX, aY, aZ, a0, a1, y, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, z, bc, S, bd, T, be, bf int32
	var bg, bh, U, bi, bj, f, bk, bl, bm, bn, bo, bp, V, bq, W, A int32
	var B, X, Y, h, k, Z, aa, ab, br, bs, ac, ad, bt, ae, bu, af int32
	var ag, bv, ah, bw, C, p, bx, ai, by, aj, ak, al, am, q, r, an int32
	var bz, bA, D, ao, bB, bC, bD, bE, bF, ap, bG, bH, bI, bJ, d, e int32
	var bK, aq, ar, bL int32
	var bM, bN, bO, as, bP, bQ int64
	i = 0
	at = m.G0
	b = at - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i
	g = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if g != 0 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8987079, 329, 8404295)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = 0
	Fn13931(m, l0, 80, 786691, F, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = i
	e = 0
b:
	Fn15841(m, d, 8987079, 425)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aq = e
	ar = 0
i:
	Fn15016(m, aq)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.G0 = b + 288
	return ar
j:
	G = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if G != 0 {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8987079, 335, 8404295)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 80, 786691, t, t)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = t
	e = 0
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if E != 0 {
		goto j
	}
	goto h
a:
	return 0
m:
	c = Fn15015(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	aG = Fn13975(m, l0, b+96, b+268, b+276)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+116))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+40)))
	if aK&2 == 0 {
		goto c
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	aL = Fn15882(m, l1, bM, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8987079, 352, 8404295)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = 0
	Fn13931(m, l0, 80, 786691, v, v)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = v
	e = c
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = b + 284
	if g != 0 {
		goto p
	}
q:
	K = 0
r:
	L = K
s:
	if L != 0 {
		goto m
	}
	goto l
d:
	if H == 0 {
		K = 1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	L = 1
	goto s
p:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ax == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = Fn13430(m, s, ay)
	a = m.M
	if I != 0 {
		J = I
		goto d
	}
	goto q
t:
	J = 0
	goto d
n:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8987079, 341, 8404295)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 80, 524294, u, u)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = u
	e = 0
	goto b
o:
	d = 0
	e = c
	goto b
c:
	l = b + 32
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = 8668689
	n = b + 52
	N = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if N != 0 {
		goto u
	}
	o = n
v:
	x = b + 12
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	as = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(x))) = as
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aT
	bP = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(o))) = bQ
	Q = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if Q != 0 {
		goto w
	}
	R = 0
x:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+672))
	aY = Fn15475(m, c, b+280, R, aW, aX, G, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY <= 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if a3 != 912 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	a5 = Fn16395(m, a4, 6)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 < a5 {
		goto z
	}
A:
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8987079, 379, 8404295)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 80, 524294, z, z)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = z
	e = c
	goto b
u:
	j = b + 12
	w = Fn15109(m, N)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = 0
	if w == O {
		P = O
		goto B
	}
	aR = Fn27955(m, w)
	a = m.M
	P = aR
B:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8445505
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aS
	bN = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(n))) = bO
	o = b + 72
	goto v
w:
	aU = Fn15109(m, Q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = aU
	goto x
y:
	Fn14959(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14960(m, 8987079, 370, 8404295)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 80, 524294, y, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = y
	e = c
	goto b
e:
	S = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+268))
	T = *(*int32)(unsafe.Add(a, uint32(b)+276))
	be = Fn15483(m, c, S, b+272, bd, T)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+272))
	f = Fn15838(m, bj, 8987079, 392)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if f != 0 {
		goto D
	}
E:
	Fn14959(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn14960(m, 8987079, 395, 8404295)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	V = 0
	Fn13931(m, l0, 80, 524294, V, V)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	d = f
	e = c
	goto b
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	a8 = Fn16400(m, a7, -1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 < a8 {
		goto e
	}
	goto A
C:
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8987079, 389, 8404295)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	U = 0
	Fn13931(m, l0, 80, 524294, U, U)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = S
	e = c
	goto b
F:
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if base.B2i32(2 <= uint32(W-979))&base.B2i32(W != 811) == 0 {
		goto G
	}
H:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bC = Fn15885(m, l1, f, bB, 2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto I
	}
	bH = Fn13359(m, l0, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		d = f
		e = c
		goto b
	}
	Fn15841(m, f, 8987079, 421)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aq = c
	ar = 1
	goto i
D:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	bm = Fn15483(m, c, f, b+272, bl, T)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if 0 < bm {
		goto F
	}
	goto E
G:
	A = *(*int32)(unsafe.Add(a, uint32(b)+272))
	B = int32(uint32(A) >> 1)
	if B == 0 {
		goto f
	}
	X = B & 3
	Y = f + A
	if 8 <= uint32(A) {
		goto J
	}
	al = f
	am = Y
K:
	q = al
	r = am - 1
	an = X
L:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bz)
	D = 1
	ao = an - D
	if ao != 0 {
		q = q + D
		r = r - D
		an = ao
		goto L
	}
f:
	goto H
J:
	h = f
	k = Y
	Z = B & 2147483644
M:
	aa = 1
	ab = k - aa
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(br)
	ac = 2
	ad = k - ac
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = h + aa
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bt)
	af = 3
	ag = k - af
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = h + ac
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bv)
	C = 4
	p = k - C
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ai = h + af
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bx)
	aj = h + C
	ak = Z - C
	if ak != 0 {
		h = aj
		k = p
		Z = ak
		goto M
	}
	if X == 0 {
		goto f
	}
	al = aj
	am = p
	goto K
I:
	Fn14959(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn14960(m, 8987079, 411, 8404295)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ap = 0
	Fn13931(m, l0, 80, 786691, ap, ap)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = f
	e = c
	goto b
}
func Fn14837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, bQ, ey, ez, bR, eA, aB, bS, bT, eB, aC, eC, eD, bU, eE, eF int32
	var b, eG, eH, eI, bV, eJ, eK, l, eL, C, eM, N, eN, aD, eO, eP int32
	var eQ, aE, eR, c, eS, eT, aF, eU, eV, eW, eX, eY, s, aG, eZ, d int32
	var bW, bX, O, P, e0, e1, t, u, i, aH, bY, aI, bZ, D, E, b0 int32
	var b1, aJ, b2, b3, aK, b4, b5, b6, b7, b8, Q, e2, b9, aL, ca, aM int32
	var cb, aN, cc, cd, ce, cf, cg, R, ch, e3, S, ci, cj, aO, aP, T int32
	var ck, cl, e4, U, cm, cn, e5, V, co, cp, cq, cr, F, cs, e6, W int32
	var ct, aQ, aR, X, cu, cv, e7, Y, cw, cx, e8, Z, cy, cz, cA, n int32
	var cB, e9, fa, fb, fc, v, aS, fd, e, cC, cD, aa, ab, fe, ff, w int32
	var x, j, aT, cE, aU, cF, G, H, cG, cH, aV, cI, cJ, aW, cK, cL int32
	var cM, cN, cO, ac, fg, cP, aX, cQ, aY, cR, aZ, cS, cT, cU, cV, cW int32
	var ad, cX, fh, ae, cY, cZ, a0, a1, af, c0, c1, fi, ag, c2, c3, fj int32
	var ah, c4, c5, c6, c7, I, c8, fk, ai, c9, a2, a3, aj, da, db, fl int32
	var ak, dc, dd, fm, al, de, df, dg, o, dh, fn, fo, a4, fp, fq, fr int32
	var fs, ft, fu, a5, fv, a6, a7, a8, fw, di, fx, a9, am, dj, dk, dl int32
	var ba, dm, dn, bb, bc, do, dp, bd, be, dq, bf, bg, dr, bh, bi, ds int32
	var dt, du, dv, dw, dx, dy, dz, fy, bj, dA, dB, bk, dC, bl, bm, dD int32
	var bn, bo, dE, bp, bq, dF, dG, y, fz, br, fA, fB, fC, fD, bs, fE int32
	var fF, fG, fH, fI, bt, fJ, fK, fL, fM, fN, bu, fO, fP, fQ, fR, fS int32
	var fT, bv, fU, p, fV, fW, fX, bw, fY, fZ, f0, f1, f2, dH, f3, f4 int32
	var f5, f6, f7, dI, f8, f9, ga, gb, gc, dJ, gd, z, bx, ge, f, dK int32
	var dL, an, ao, gf, gg, A, B, k, by, dM, bz, dN, J, K, dO, dP int32
	var bA, dQ, dR, bB, dS, dT, dU, dV, dW, ap, gh, dX, bC, dY, bD, dZ int32
	var bE, d0, d1, d2, d3, d4, aq, d5, gi, ar, d6, d7, bF, bG, as, d8 int32
	var d9, gj, at, ea, eb, gk, au, ec, ed, ee, ef, L, eg, gl, av, eh int32
	var bH, bI, aw, ei, ej, gm, ax, ek, el, gn, ay, em, en, eo, q, ep int32
	var g, h, eq, gp, er, bJ, gq, az, es, aA, bK, bL, et, eu, gr, gs int32
	var bM, bN, bO, ev, gt, gu, bP, gv, gw, ew, ex, gx, gy int32
	if l3 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if l2 == 0 {
		goto g
	}
	if bQ != 0 {
		goto q
	}
g:
	Fn14959(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn14960(m, 8980841, 455, 8765213)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bR = 0
	Fn14961(m, 16, 124, bR, bR)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	return -1
q:
	aB = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS == aB {
		aC = aB
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT == 0 {
		aC = aB
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bT)))
	aC = int32(uint32(eB^-1)>>2) & 1
h:
	if aC == 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	b = Fn14312(m, eF)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	Fn14317(m, b)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	l = Fn14319(m, b)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	C = Fn14319(m, b)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	N = Fn14319(m, b)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aD = Fn14319(m, b)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if aD == 0 {
		goto t
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if c == 0 {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l2)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	if eW == 0 {
		goto f
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l2)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	if eY != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = 0
	eZ = m.G0
	d = eZ - 16
	if c != 0 {
		goto v
	}
	bW = aG
w:
	if bW == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if e0&4 == 0 {
		goto y
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t < u {
		goto A
	}
	i = u
B:
	if i <= 0 {
		R = aG
		goto C
	}
	aH = P
	bY = aG
	aI = O
	bZ = i
D:
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	E = *(*int32)(unsafe.Add(a, uint32(aI)))
	b0 = D ^ E
	b1 = 31
	aJ = (D - E ^ E | b0 ^ D) >> (uint(b1) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	b2 = -1
	b3 = aJ ^ b2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b3
	aK = (E ^ (D ^ (E - D) | b0)) >> (uint(b1) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aK
	b4 = aK ^ b2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b4
	b5 = 1
	b6 = b4&(aJ|bY&b3) | aK&b5
	b7 = 4
	b8 = bZ - b5
	if b8 != 0 {
		aH = aH + b7
		bY = b6
		aI = aI + b7
		bZ = b8
		goto D
	}
	R = b6
C:
	if t <= u {
		F = R
		goto i
	}
	ch = t - i
	if ch&1 != 0 {
		goto E
	}
	aO = R
	aP = i
F:
	if ch == 1 {
		F = aO
		goto i
	}
	T = P + aP<<2
	ck = t - aP
	cl = aO
G:
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e4 != 0 {
		goto H
	}
	U = -1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	cm = -1
	cn = U ^ cm
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cn
	e5 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if e5 != 0 {
		goto J
	}
	V = cm
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	co = V ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	cp = 1
	cq = co&cp | V&(cn&cp|cl&U)
	cr = ck - 2
	if cr != 0 {
		T = T + 8
		ck = cr
		cl = cq
		goto G
	}
	F = cq
i:
	if u <= t {
		n = F
		goto c
	}
	cs = u - i
	if cs&1 != 0 {
		goto L
	}
	aQ = F
	aR = i
M:
	if cs == 1 {
		n = aQ
		goto c
	}
	X = O + aR<<2
	cu = u - aR
	cv = aQ
N:
	e7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if e7 != 0 {
		goto O
	}
	Y = -1
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	cw = -1
	cx = Y ^ cw
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cx
	e8 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if e8 != 0 {
		goto Q
	}
	Z = cw
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	cy = Z ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cy
	cz = cy | Z&(cx|cv&Y)
	cA = cu - 2
	if cA != 0 {
		X = X + 8
		cu = cA
		cv = cz
		goto N
	}
	n = cz
c:
	cB = n
S:
	if 0 <= cB {
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	if fa == 0 {
		goto f
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	if fc != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aS = 0
	fd = m.G0
	e = fd - 16
	if c != 0 {
		goto T
	}
	cC = aS
U:
	if cC == 0 {
		goto V
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if fe&4 == 0 {
		goto W
	}
X:
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w < x {
		goto Y
	}
	j = x
Z:
	if j <= 0 {
		ad = aS
		goto aa
	}
	aT = ab
	cE = aS
	aU = aa
	cF = j
ab:
	G = *(*int32)(unsafe.Add(a, uint32(aT)))
	H = *(*int32)(unsafe.Add(a, uint32(aU)))
	cG = G ^ H
	cH = 31
	aV = (G - H ^ H | cG ^ G) >> (uint(cH) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aV
	cI = -1
	cJ = aV ^ cI
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cJ
	aW = (H ^ (G ^ (H - G) | cG)) >> (uint(cH) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW
	cK = aW ^ cI
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cK
	cL = 1
	cM = cK&(aV|cE&cJ) | aW&cL
	cN = 4
	cO = cF - cL
	if cO != 0 {
		aT = aT + cN
		cE = cM
		aU = aU + cN
		cF = cO
		goto ab
	}
	ad = cM
aa:
	if w <= x {
		I = ad
		goto j
	}
	cX = w - j
	if cX&1 != 0 {
		goto ac
	}
	a0 = ad
	a1 = j
ad:
	if cX == 1 {
		I = a0
		goto j
	}
	af = ab + a1<<2
	c0 = w - a1
	c1 = a0
ae:
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if fi != 0 {
		goto af
	}
	ag = -1
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	c2 = -1
	c3 = ag ^ c2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c3
	fj = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if fj != 0 {
		goto ah
	}
	ah = c2
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	c4 = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c4
	c5 = 1
	c6 = c4&c5 | ah&(c3&c5|c1&ag)
	c7 = c0 - 2
	if c7 != 0 {
		af = af + 8
		c0 = c7
		c1 = c6
		goto ae
	}
	I = c6
j:
	if x <= w {
		o = I
		goto d
	}
	c8 = x - j
	if c8&1 != 0 {
		goto aj
	}
	a2 = I
	a3 = j
ak:
	if c8 == 1 {
		o = a2
		goto d
	}
	aj = aa + a3<<2
	da = x - a3
	db = a2
al:
	fl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fl != 0 {
		goto am
	}
	ak = -1
an:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	dc = -1
	dd = ak ^ dc
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dd
	fm = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if fm != 0 {
		goto ao
	}
	al = dc
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al
	de = al ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = de
	df = de | al&(dd|db&ak)
	dg = da - 2
	if dg != 0 {
		aj = aj + 8
		da = dg
		db = df
		goto al
	}
	o = df
d:
	dh = o
aq:
	if dh < 0 {
		goto ar
	}
f:
	Fn14959(m)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	Fn14960(m, 8980841, 486, 8765213)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	a4 = 0
	Fn14961(m, 16, 156, a4, a4)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	g = 0
	h = a4
b:
	if b != 0 {
		goto as
	}
k:
	Fn14316(m, b)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	Fn14787(m, g)
	a = m.M
	gy = m.ExcPending
	if gy == 0 {
		return h
	}
a:
	return 0
r:
	Fn14959(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	Fn14960(m, 8980841, 460, 8765213)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bU = 0
	Fn14961(m, 16, 159, bU, bU)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	return -1
s:
	Fn14959(m)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn14960(m, 8980841, 466, 8765213)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bV = 0
	Fn14961(m, 16, 524291, bV, bV)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	return -1
t:
	Fn14959(m)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn14960(m, 8980841, 475, 8765213)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aE = 0
	Fn14961(m, 16, 524291, aE, aE)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	g = aE
	h = -1
	goto b
u:
	Fn14959(m)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	Fn14960(m, 8980841, 481, 8765213)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	aF = 0
	Fn14961(m, 16, 524304, aF, aF)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	g = aF
	h = -1
	goto b
ar:
	fq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fr = Fn14814(m, r, C, fq, b)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr == 0 {
		goto at
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = a7 - 1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if fw&4 != 0 {
		goto au
	}
	if a7 == 0 {
		goto av
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(fy+a8<<2)))
	dA = 0
	dB = 16
	bk = int32(uint32(bj) >> (uint(dB) % 32))
	if bk != 0 {
		goto aw
	}
	dC = dA
ax:
	if bk != 0 {
		goto ay
	}
	bl = bj
az:
	bm = int32(uint32(bl) >> 8)
	if bm != 0 {
		goto aA
	}
	dD = 0
aB:
	if bm != 0 {
		goto aC
	}
	bn = bl
aD:
	bo = int32(uint32(bn) >> 4)
	if bo != 0 {
		goto aE
	}
	dE = 0
aF:
	if bo != 0 {
		goto aG
	}
	bp = bn
aH:
	bq = int32(uint32(bp) >> 2)
	if bq != 0 {
		goto aI
	}
	dF = 0
aJ:
	if bq != 0 {
		goto aK
	}
	dG = bp
aL:
	y = a8<<5 | base.B2i32(bj != dA) | dC | dD | dE | dF + base.B2i32(1 < uint32(dG))
l:
	if y < l1<<3 {
		goto aM
	}
	br = l1
aN:
	fA = Fn14349(m, l0, br, N)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		goto aO
	}
	if br<<3 <= y {
		goto m
	}
	fF = Fn14421(m, N, N, 8-y&7)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF != 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn14960(m, 8980841, 508, 8765213)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	bt = 0
	Fn14961(m, 16, 524291, bt, bt)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	g = bt
	h = -1
	goto b
v:
	bW = s
	goto w
x:
	bX = 0
	cB = base.B2i32(c == bX) - base.B2i32(s == bX)
	goto S
aP:
	Q = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = Q - e2
	if b9 != 0 {
		n = b9
		goto c
	}
	aL = 0
	if Q <= aL {
		n = aL
		goto c
	}
	ca = Q<<2 - 4
	aM = ca + O
	cb = Q + 1
	aN = P + ca
aQ:
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	cd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cc == cd {
		goto aR
	}
	if uint32(cd) < uint32(cc) {
		goto aS
	}
	cg = -1
aT:
	n = cg
	goto c
y:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if e1&4 == 0 {
		goto aP
	}
	goto z
A:
	i = t
	goto B
aR:
	ce = 4
	cf = cb - 1
	if 2 <= cf {
		aM = aM - ce
		cb = cf
		aN = aN - ce
		goto aQ
	}
	n = aL
	goto c
aS:
	cg = 1
	goto aT
E:
	e3 = *(*int32)(unsafe.Add(a, uint32(P+i<<2)))
	if e3 != 0 {
		goto aU
	}
	S = -1
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	ci = S ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ci
	cj = 1
	aO = ci&cj | S&R
	aP = i + cj
	goto F
aU:
	S = 0
	goto aV
H:
	U = 0
	goto I
J:
	V = 0
	goto K
L:
	e6 = *(*int32)(unsafe.Add(a, uint32(O+i<<2)))
	if e6 != 0 {
		goto aW
	}
	W = -1
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	ct = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ct
	aQ = ct | W&F
	aR = i + 1
	goto M
aW:
	W = 0
	goto aX
O:
	Y = 0
	goto P
Q:
	Z = 0
	goto R
T:
	cC = v
	goto U
V:
	cD = 0
	dh = base.B2i32(c == cD) - base.B2i32(v == cD)
	goto aq
aY:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = ac - fg
	if cP != 0 {
		o = cP
		goto d
	}
	aX = 0
	if ac <= aX {
		o = aX
		goto d
	}
	cQ = ac<<2 - 4
	aY = cQ + aa
	cR = ac + 1
	aZ = ab + cQ
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cS == cT {
		goto a0
	}
	if uint32(cT) < uint32(cS) {
		goto a1
	}
	cW = -1
a2:
	o = cW
	goto d
W:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ff&4 == 0 {
		goto aY
	}
	goto X
Y:
	j = w
	goto Z
a0:
	cU = 4
	cV = cR - 1
	if 2 <= cV {
		aY = aY - cU
		cR = cV
		aZ = aZ - cU
		goto aZ
	}
	o = aX
	goto d
a1:
	cW = 1
	goto a2
ac:
	fh = *(*int32)(unsafe.Add(a, uint32(ab+j<<2)))
	if fh != 0 {
		goto a3
	}
	ae = -1
a4:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	cY = ae ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cY
	cZ = 1
	a0 = cY&cZ | ae&ad
	a1 = j + cZ
	goto ad
a3:
	ae = 0
	goto a4
af:
	ag = 0
	goto ag
ah:
	ah = 0
	goto ai
aj:
	fk = *(*int32)(unsafe.Add(a, uint32(aa+j<<2)))
	if fk != 0 {
		goto a5
	}
	ai = -1
a6:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	c9 = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c9
	a2 = c9 | ai&I
	a3 = j + 1
	goto ak
a5:
	ai = 0
	goto a6
am:
	ak = 0
	goto an
ao:
	al = 0
	goto ap
at:
	Fn14959(m)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	Fn14960(m, 8980841, 492, 8765213)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	a5 = 0
	Fn14961(m, 16, 524291, a5, a5)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	g = a5
	h = -1
	goto b
au:
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < di {
		goto a7
	}
	dy = a6
a8:
	if a7 != 0 {
		goto a9
	}
	dz = 0
ba:
	y = dz
	goto l
a7:
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = fx
	am = a8
	dj = a6
	dk = di
	dl = a6
bb:
	if am != 0 {
		goto bc
	}
	ba = -1
bd:
	dm = 0
	dn = 16
	bb = *(*int32)(unsafe.Add(a, uint32(a9)))
	bc = int32(uint32(bb) >> (uint(dn) % 32))
	if bc != 0 {
		goto be
	}
	do = dm
bf:
	dp = 0
	if bc != 0 {
		goto bg
	}
	bd = bb
bh:
	be = int32(uint32(bd) >> 8)
	if be != 0 {
		goto bi
	}
	dq = dp
bj:
	if be != 0 {
		goto bk
	}
	bf = bd
bl:
	bg = int32(uint32(bf) >> 4)
	if bg != 0 {
		goto bm
	}
	dr = 0
bn:
	if bg != 0 {
		goto bo
	}
	bh = bf
bp:
	bi = int32(uint32(bh) >> 2)
	if bi != 0 {
		goto bq
	}
	ds = 0
br:
	if bi != 0 {
		goto bs
	}
	dt = bh
bt:
	if am != 0 {
		goto bu
	}
	du = do | base.B2i32(bb != dp) | dq | dr | ds + base.B2i32(1 < uint32(dt))
bv:
	dv = (ba^-1)&32 + dj + du
	dw = 1
	dx = dk - dw
	if dx != 0 {
		a9 = a9 + 4
		am = am - dw
		dj = dv
		dk = dx
		dl = ba
		goto bb
	}
	dy = dv
	goto a8
bc:
	ba = dl
	goto bd
be:
	do = dn
	goto bf
bg:
	bd = bc
	goto bh
bi:
	dq = 8
	goto bj
bk:
	bf = be
	goto bl
bm:
	dr = 4
	goto bn
bo:
	bh = bg
	goto bp
bq:
	ds = 2
	goto br
bs:
	dt = bi
	goto bt
bu:
	du = dm
	goto bv
a9:
	dz = dy
	goto ba
av:
	y = 0
	goto l
aw:
	dC = dB
	goto ax
ay:
	bl = bk
	goto az
aA:
	dD = 8
	goto aB
aC:
	bn = bm
	goto aD
aE:
	dE = 4
	goto aF
aG:
	bp = bo
	goto aH
aI:
	dF = 2
	goto aJ
aK:
	dG = bq
	goto aL
aM:
	fz = base.I32_div_s(y+7, int32(8))
	br = fz
	goto aN
aO:
	Fn14959(m)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	Fn14960(m, 8980841, 503, 8765213)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	bs = 0
	Fn14961(m, 16, 524291, bs, bs)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	g = bs
	h = -1
	goto b
m:
	fK = Fn14391(m, l, N, C, c, b)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if fK == 0 {
		goto bw
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l2)))
	fQ = Fn14391(m, C, fP, C, c, b)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto bx
	}
	p = Fn14790(m, r)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if p == 0 {
		goto by
	}
	fZ = Fn14812(m, r, p, l, bQ, C, b)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ == 0 {
		goto bz
	}
	f4 = Fn14807(m, r, p, aD, 0, b)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		goto bA
	}
	f9 = Fn14384(m, l, aD, c, b)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 == 0 {
		goto bB
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	bx = 0
	ge = m.G0
	f = ge - 16
	if z != 0 {
		goto bC
	}
	dK = bx
bD:
	if dK == 0 {
		goto bE
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if gf&4 == 0 {
		goto bF
	}
bG:
	A = *(*int32)(unsafe.Add(a, uint32(l)+4))
	B = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A < B {
		goto bH
	}
	k = B
bI:
	if k <= 0 {
		aq = bx
		goto bJ
	}
	by = ao
	dM = bx
	bz = an
	dN = k
bK:
	J = *(*int32)(unsafe.Add(a, uint32(by)))
	K = *(*int32)(unsafe.Add(a, uint32(bz)))
	dO = J ^ K
	dP = 31
	bA = (J - K ^ K | dO ^ J) >> (uint(dP) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	dQ = -1
	dR = bA ^ dQ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dR
	bB = (K ^ (J ^ (K - J) | dO)) >> (uint(dP) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bB
	dS = bB ^ dQ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dS
	dT = 1
	dU = dS&(bA|dM&dR) | bB&dT
	dV = 4
	dW = dN - dT
	if dW != 0 {
		by = by + dV
		dM = dU
		bz = bz + dV
		dN = dW
		goto bK
	}
	aq = dU
bJ:
	if A <= B {
		L = aq
		goto n
	}
	d5 = A - k
	if d5&1 != 0 {
		goto bL
	}
	bF = aq
	bG = k
bM:
	if d5 == 1 {
		L = bF
		goto n
	}
	as = ao + bG<<2
	d8 = A - bG
	d9 = bF
bN:
	gj = *(*int32)(unsafe.Add(a, uint32(as)))
	if gj != 0 {
		goto bO
	}
	at = -1
bP:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	ea = -1
	eb = at ^ ea
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eb
	gk = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if gk != 0 {
		goto bQ
	}
	au = ea
bR:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	ec = au ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ec
	ed = 1
	ee = ec&ed | au&(eb&ed|d9&at)
	ef = d8 - 2
	if ef != 0 {
		as = as + 8
		d8 = ef
		d9 = ee
		goto bN
	}
	L = ee
n:
	if B <= A {
		q = L
		goto e
	}
	eg = B - k
	if eg&1 != 0 {
		goto bS
	}
	bH = L
	bI = k
bT:
	if eg == 1 {
		q = bH
		goto e
	}
	aw = an + bI<<2
	ei = B - bI
	ej = bH
bU:
	gm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if gm != 0 {
		goto bV
	}
	ax = -1
bW:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	ek = -1
	el = ax ^ ek
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = el
	gn = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if gn != 0 {
		goto bX
	}
	ay = ek
bY:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ay
	em = ay ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = em
	en = em | ay&(el|ej&ax)
	eo = ei - 2
	if eo != 0 {
		aw = aw + 8
		ei = eo
		ej = en
		goto bU
	}
	q = en
e:
	ep = q
bZ:
	g = p
	h = base.B2i32(ep == 0)
	goto b
bw:
	Fn14959(m)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	Fn14960(m, 8980841, 513, 8765213)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	bu = 0
	Fn14961(m, 16, 524291, bu, bu)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	g = bu
	h = -1
	goto b
bx:
	Fn14959(m)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	Fn14960(m, 8980841, 518, 8765213)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bv = 0
	Fn14961(m, 16, 524291, bv, bv)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	g = bv
	h = -1
	goto b
by:
	Fn14959(m)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	Fn14960(m, 8980841, 523, 8765213)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	bw = 0
	Fn14961(m, 16, 524304, bw, bw)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	g = bw
	h = -1
	goto b
bz:
	Fn14959(m)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	Fn14960(m, 8980841, 527, 8765213)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	dH = 0
	Fn14961(m, 16, 524304, dH, dH)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	g = p
	h = -1
	goto b
bA:
	Fn14959(m)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	Fn14960(m, 8980841, 532, 8765213)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dI = 0
	Fn14961(m, 16, 524304, dI, dI)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	g = p
	h = -1
	goto b
bB:
	Fn14959(m)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	Fn14960(m, 8980841, 537, 8765213)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dJ = 0
	Fn14961(m, 16, 524291, dJ, dJ)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	g = p
	h = -1
	goto b
bC:
	dK = l
	goto bD
bE:
	dL = 0
	ep = base.B2i32(z == dL) - base.B2i32(l == dL)
	goto bZ
b0:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = ap - gh
	if dX != 0 {
		q = dX
		goto e
	}
	bC = 0
	if ap <= bC {
		q = bC
		goto e
	}
	dY = ap<<2 - 4
	bD = dY + an
	dZ = ap + 1
	bE = ao + dY
b1:
	d0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if d0 == d1 {
		goto b2
	}
	if uint32(d1) < uint32(d0) {
		goto b3
	}
	d4 = -1
b4:
	q = d4
	goto e
bF:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if gg&4 == 0 {
		goto b0
	}
	goto bG
bH:
	k = A
	goto bI
b2:
	d2 = 4
	d3 = dZ - 1
	if 2 <= d3 {
		bD = bD - d2
		dZ = d3
		bE = bE - d2
		goto b1
	}
	q = bC
	goto e
b3:
	d4 = 1
	goto b4
bL:
	gi = *(*int32)(unsafe.Add(a, uint32(ao+k<<2)))
	if gi != 0 {
		goto b5
	}
	ar = -1
b6:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	d6 = ar ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d6
	d7 = 1
	bF = d6&d7 | ar&aq
	bG = k + d7
	goto bM
b5:
	ar = 0
	goto b6
bO:
	at = 0
	goto bP
bQ:
	au = 0
	goto bR
bS:
	gl = *(*int32)(unsafe.Add(a, uint32(an+k<<2)))
	if gl != 0 {
		goto b7
	}
	av = -1
b8:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	eh = av ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eh
	bH = eh | av&L
	bI = k + 1
	goto bT
b7:
	av = 0
	goto b8
bV:
	ax = 0
	goto bW
bX:
	ay = 0
	goto bY
as:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if eq != 0 {
		goto b9
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	er = gp - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = er
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(gq+er<<2)))
	if uint32(bJ) <= uint32(az) {
		goto o
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = bJ - az
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = es - aA
	bK = 1
	bL = (es - bK) & 15
	if aA&bK == 0 {
		bM = aA
		bN = bL
		goto p
	}
	et = 1
	eu = aA - et
	if bL != 0 {
		bM = eu
		bN = bL - et
		goto p
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	bM = eu
	bN = 15
p:
	if bJ == az+bK {
		goto o
	}
	bO = bN
	ev = bM
ca:
	if bO == 0 {
		goto cb
	}
	bP = bO - 1
cc:
	if bP != 0 {
		goto cd
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gw
	ew = 15
ce:
	ex = ev - 2
	if ex != 0 {
		bO = ew
		ev = ex
		goto ca
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	goto k
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eq - 1
	goto k
cb:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gu
	bP = 15
	goto cc
cd:
	ew = bP - 1
	goto ce
}
func Fn14980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, S, c, T, U, x, V, W, X, Y, j, y, Z, aa, ab, ac int32
	var k, ad, z, ae, af, ag, ah, l, ai, n, aj, e, g, A, B, ak int32
	var al, am, an, ao, ap, aq, ar, as, o, at, C, au, D, av, E, aw int32
	var ax, p, F, ay, az, aA, q, aB, aC, aD, aE, G, aF, aG, H, aH int32
	var b, f, h, I, J, aI, aJ, aK, aL, aM, aN, aO, aP, K, aQ, L int32
	var r, aR, aS, aT, s, aU, N, t, O, aV, aW, aX, aY, P, aZ, a0 int32
	var a1, a2, a3, a4, u, a5, Q, R, a6, a7, a8, a9, ba, bb, bc, v int32
	var bd, d, be, bf, bg, w int32
	_, _, _, _, _ = X, Z, ae, aN, a9
	i = 0
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	if l0 == i {
		goto i
	}
	Fn15647(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = Fn14963(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		d = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if y == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if z == 0 {
		goto d
	}
	if j == z {
		goto d
	}
	ae = Fn14966(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8978202, 67, 8473988)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 786691, l, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = l
b:
	Fn15647(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15461(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	w = d
e:
	m.G0 = c + 32
	return w
i:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8978202, 43, 8473988)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 6, 150, x, x)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		w = -2
		goto e
	}
a:
	return 0
j:
	Z = Fn14966(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8978202, 57, 8473988)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 154, k, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = k
	goto b
d:
	n = Fn15457(m, j, 13)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if n != 0 {
		goto k
	}
	a9 = Fn14966(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8978202, 75, 8473988)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 6, 134, v, v)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = v
	goto b
k:
	e = 0
	g = 1
l:
	if e == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A - B
	if B < A {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn15841(m, ak, 8978202, 454)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn15975(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15841(m, e, 8978202, 457)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15461(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if g == 1 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(au)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = Fn15082(m, D, 13, n, av, 9764, 9765, 9766)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if E != 0 {
		p = E
		F = D
		goto g
	}
	d = 0
	goto b
n:
	if f == 0 {
		goto o
	}
	aN = Fn14964(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+108))
	L = aQ
q:
	r = m.T0[aP].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	if r == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 0 {
		goto s
	}
	t = 9355702
t:
	if l1 != 1024 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P != 0 {
		Q = P
		goto h
	}
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8978202, 177, 8473988)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1
	Fn14961(m, 6, 235, 8560567, c+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = -2
	goto b
c:
	if uint32(g) <= 1 {
		goto v
	}
w:
	goto n
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = Fn15458(m, F, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	if q == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = Fn15592(m, aC, aD, c+28, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aG != 0 {
		b = p
		f = G
		goto c
	}
	H = G
y:
	Fn15461(m, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b = p
	f = H
	goto c
z:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = o
	F = ax
	goto g
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = Fn15080(m, ar, 13, n, as, 9764, 9765, 9766)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if o != 0 {
		goto z
	}
	C = 0
	b = C
	f = C
	goto c
x:
	H = 0
	goto y
v:
	if f == 0 {
		e = b
		g = g + 1
		goto l
	}
	goto w
o:
	h = 0
	if b == h {
		d = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I - J
	if J < I {
		d = h
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, aI, 8978202, 454)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15975(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15841(m, b, 8978202, 457)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = h
	goto b
p:
	L = 0
	goto q
r:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8978202, 160, 8473988)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 6, 134, s, s)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = s
	goto b
s:
	t = N
	goto t
h:
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, r, f, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if R <= 0 {
		d = R
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15461(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = 1
	goto e
A:
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8978202, 185, 8473988)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, 134, u, u)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = u
	goto b
u:
	if l1 != 512 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		Q = O
		goto h
	}
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8978202, 168, 8473988)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	Fn14961(m, 6, 235, 8560548, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = -2
	goto b
}
func Fn15149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, Q, R, S, i, T, U, V, W, u, v, X, o, w, c, p int32
	var Y, Z, aa, ab, q, j, ac, ad, ae, k, af, ag, x, ah, ai, aj int32
	var ak, al, am, l, f, an, d, y, ao, ap, z, aq, ar, as, at, A int32
	var au, B, av, aw, C, ax, r, ay, b, az, aA, D, aB, aC, g, aD int32
	var aE, E, aF, aG, n, aH, aI, aJ, aK, aL, aM, F, aN, aO, aP, aQ int32
	var aR, aS, G, aT, aU, aV, H, aW, s, aX, aY, aZ, a0, a1, a2, a3 int32
	var I, a4, a5, a6, J, h, a7, a8, a9, K, ba, L, bb, bc, N, O int32
	var bd, be, bf, bg, P, bh, bi, e, bj int32
	t = 0
	Q = m.G0
	m.G0 = Q - 32
	R = m.G0
	if R < t {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if S == 0 {
		goto h
	}
i:
	bj = m.G0
	m.G0 = bj + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	i = Fn15136(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if base.B2i32(i != U) == V&1 {
		goto b
	}
	if i == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+108))
	u = W
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	o = X
m:
	if o <= 0 {
		goto b
	}
	w = o - 1
	c = 0
	p = t
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if Y&1 != 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 0
	if q == j {
		k = j
		goto e
	}
	if c < 0 {
		k = j
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if ac <= c {
		k = j
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+c<<2)))
	k = ae
e:
	af = Fn14917(m, l0, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto d
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto q
	}
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != al {
		goto s
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = 0
	an = m.G0
	d = an - 32
	m.G0 = d
	if l0 != 0 {
		goto u
	}
	y = f
v:
	if y == 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if ar != 0 {
		goto x
	}
	B = Fn15136(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if B == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)+108))
	C = aw
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = m.T0[ax].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if r == 0 {
		e = f
		goto c
	}
	b = Fn15839(m, 16, 8986818, 240)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if b != 0 {
		goto A
	}
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.T0[a2].(func(*base.Module, int32))(m, r)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = f
c:
	m.G0 = d + 32
	if e != 0 {
		goto b
	}
	if c == w {
		goto b
	}
C:
	c = c + 1
	p = p + 4
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto i
a:
	return
j:
	u = 0
	goto k
l:
	o = -1
	goto m
d:
	if c == w {
		goto b
	}
	goto C
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+p)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aa == ab {
		goto p
	}
	goto d
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.T0[x].(func(*base.Module, int32, int32) int32)(m, u, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto d
	}
	goto r
s:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if am == 0 {
		goto d
	}
	goto t
u:
	y = l
	goto v
w:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8986818, 331, 8610347)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 59, 786690, z, z)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = f
	goto c
x:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8986818, 336, 8610347)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 59, 786689, A, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = f
	goto c
y:
	C = 0
	goto z
D:
	I = Fn16260(m, n, g, 8802267)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if I != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J != 0 {
		L = J
		goto f
	}
	h = Fn16444(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if h != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	if h != 0 {
		L = h
		goto f
	}
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8986818, 303, 8439379)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 59, 524303, K, K)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
I:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 0 {
		goto J
	}
	P = N
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn15135(m, P)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn15841(m, b, 8986818, 292)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	e = N
	goto c
A:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA + 1
	D = Fn15136(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if D == 0 {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)+40))
	g = aC
M:
	if l0 == 0 {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = aG
O:
	if n == 0 {
		goto P
	}
	aL = Fn16260(m, n, g, 8436624)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	F = Fn16261(m, g, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if F != 0 {
		goto D
	}
	Fn14959(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn14960(m, 8986818, 262, 8425012)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l0 == 0 {
		goto Q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	H = aV
R:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aQ
	Fn14961(m, 60, 524558, 9233686, d+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
S:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn15135(m, s)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn15841(m, b, 8986818, 292)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto B
L:
	g = 0
	goto M
N:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8982381, 490, 8548956)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 59, 786690, E, E)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = 0
	goto O
P:
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8986818, 252, 8425012)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	Fn14961(m, 60, 524558, 8565141, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto S
Q:
	Fn14959(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn14960(m, 8982381, 479, 8549034)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 59, 786690, G, G)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	H = 0
	goto R
T:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+28))
	m.T0[aY].(func(*base.Module, int32))(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto U
E:
	a5 = Fn16261(m, g, I)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	goto F
f:
	bb = Fn16457(m, L, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if 0 < bb {
		e = 1
		goto c
	}
	goto I
G:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 9818
	goto H
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(O)+28))
	m.T0[be].(func(*base.Module, int32))(m, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	P = bg
	goto K
}
func Fn16412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, cy, cz, i, cA, b, cB, cC, e, cD, k, cE, s, T, U, V int32
	var cF, aT, cG, W, x, aU, aV, aW, X, aX, aY, Y, Z, aZ, a0, aa int32
	var ab, a1, ac, ad, a2, ae, af, a3, a4, a5, a6, a7, a8, a9, ba, cH int32
	var ag, bb, bc, ah, bd, ai, aj, be, ak, al, bf, am, an, bg, bh, ao int32
	var d, c, cI, y, cJ, cK, bi, cL, cM, cN, ap, aq, ar, cO, bj, bk int32
	var cP, bl, cQ, cR, cS, cT, bm, cU, cV, cW, bn, cX, cY, bo, as, bp int32
	var cZ, bq, at, c0, c1, p, au, c2, j, br, bs, z, A, c3, c4, q int32
	var r, l, av, bt, aw, bu, t, u, bv, bw, ax, bx, by, ay, bz, bA int32
	var bB, bC, bD, B, c5, bE, az, bF, aA, bG, aB, bH, bI, bJ, bK, bL int32
	var C, bM, c6, D, bN, bO, aC, aD, E, bP, bQ, c7, F, bR, bS, c8 int32
	var G, bT, bU, bV, bW, v, bX, c9, H, bY, aE, aF, I, bZ, b0, da int32
	var J, b1, b2, db, K, b3, b4, b5, o, b6, dc, dd, b7, de, b8, df int32
	var dg, dh, di, dj, aG, aH, dk, dl, dm, b9, dn, do, dp, dq, aI, ca int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, n, dB, dC, dD, cb, dE int32
	var L, dF, dG, cc, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, cd, ce, aJ, N, dX, w, cf, cg, ch, dY, dZ, aK int32
	var aL, ci, cj, ck, cl, cm, O, P, cn, co, d0, cp, f, g, h, cq int32
	var d1, cr, aM, d2, Q, cs, R, aN, aO, ct, cu, d3, d4, aP, aQ, aR int32
	var cv, d5, d6, aS, d7, d8, cw, cx, d9, ea, eb int32
	var ec, ed int64
	S = 0
	cy = m.G0
	m.G0 = cy - 32
	cz = m.G0
	if cz < S {
		goto p
	}
	i = -1
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b = Fn14312(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if b == 0 {
		f = S
		g = S
		h = i
		goto b
	}
	Fn14317(m, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e = Fn14319(m, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	k = Fn14319(m, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(s)+4))
	V = U - 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if cF&4 != 0 {
		goto q
	}
	if U == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(cH+V<<2)))
	bb = 0
	bc = 16
	ah = int32(uint32(ag) >> (uint(bc) % 32))
	if ah != 0 {
		goto s
	}
	bd = bb
t:
	if ah != 0 {
		goto u
	}
	ai = ag
v:
	aj = int32(uint32(ai) >> 8)
	if aj != 0 {
		goto w
	}
	be = 0
x:
	if aj != 0 {
		goto y
	}
	ak = ai
z:
	al = int32(uint32(ak) >> 4)
	if al != 0 {
		goto A
	}
	bf = 0
B:
	if al != 0 {
		goto C
	}
	am = ak
D:
	an = int32(uint32(am) >> 2)
	if an != 0 {
		goto E
	}
	bg = 0
F:
	if an != 0 {
		goto G
	}
	bh = am
H:
	ao = V<<5 | base.B2i32(ag != bb) | bd | be | bf | bg + base.B2i32(1 < uint32(bh))
h:
	d = base.I32_div_s(ao+7, int32(8))
	c = Fn15838(m, d, 8980819, 344)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if k == 0 {
		f = d
		g = c
		h = i
		goto b
	}
	if c == 0 {
		f = d
		g = c
		h = i
		goto b
	}
	switch l4 - 1 {
	case 0:
		goto I
	default:
	case 2:
		goto J
	case 4:
		goto K
	}
	Fn14959(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn14960(m, 8980819, 359, 8451510)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bm = 0
	Fn14961(m, 4, 118, bm, bm)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f = d
	g = c
	h = i
b:
	if b != 0 {
		goto L
	}
i:
	Fn14316(m, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn15843(m, g, f, 8980819, 438)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = m.G0
	m.G0 = eb + 32
	return h
p:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
q:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < aT {
		goto M
	}
	a9 = T
N:
	if U != 0 {
		goto O
	}
	ba = 0
P:
	ao = ba
	goto h
M:
	cG = *(*int32)(unsafe.Add(a, uint32(s)))
	W = cG
	x = V
	aU = T
	aV = aT
	aW = T
Q:
	if x != 0 {
		goto R
	}
	X = -1
S:
	aX = 0
	aY = 16
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	Z = int32(uint32(Y) >> (uint(aY) % 32))
	if Z != 0 {
		goto T
	}
	aZ = aX
U:
	a0 = 0
	if Z != 0 {
		goto V
	}
	aa = Y
W:
	ab = int32(uint32(aa) >> 8)
	if ab != 0 {
		goto X
	}
	a1 = a0
Y:
	if ab != 0 {
		goto Z
	}
	ac = aa
aa:
	ad = int32(uint32(ac) >> 4)
	if ad != 0 {
		goto ab
	}
	a2 = 0
ac:
	if ad != 0 {
		goto ad
	}
	ae = ac
ae:
	af = int32(uint32(ae) >> 2)
	if af != 0 {
		goto af
	}
	a3 = 0
ag:
	if af != 0 {
		goto ah
	}
	a4 = ae
ai:
	if x != 0 {
		goto aj
	}
	a5 = aZ | base.B2i32(Y != a0) | a1 | a2 | a3 + base.B2i32(1 < uint32(a4))
ak:
	a6 = (X^-1)&32 + aU + a5
	a7 = 1
	a8 = aV - a7
	if a8 != 0 {
		W = W + 4
		x = x - a7
		aU = a6
		aV = a8
		aW = X
		goto Q
	}
	a9 = a6
	goto N
R:
	X = aW
	goto S
T:
	aZ = aY
	goto U
V:
	aa = Z
	goto W
X:
	a1 = 8
	goto Y
Z:
	ac = ab
	goto aa
ab:
	a2 = 4
	goto ac
ad:
	ae = ad
	goto ae
af:
	a3 = 2
	goto ag
ah:
	a4 = af
	goto ai
aj:
	a5 = aX
	goto ak
O:
	ba = a9
	goto P
r:
	ao = 0
	goto h
s:
	bd = bc
	goto t
u:
	ai = ah
	goto v
w:
	be = 8
	goto x
y:
	ak = aj
	goto z
A:
	bf = 4
	goto B
C:
	am = al
	goto D
E:
	bg = 2
	goto F
G:
	bh = an
	goto H
f:
	if at <= 0 {
		f = d
		g = c
		h = i
		goto b
	}
	c0 = Fn14349(m, c, d, e)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		f = d
		g = c
		h = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	au = 0
	c2 = m.G0
	j = c2 - 16
	if p != 0 {
		goto al
	}
	br = au
am:
	if br == 0 {
		goto an
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if c3&4 == 0 {
		goto ao
	}
ap:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q < r {
		goto aq
	}
	l = r
ar:
	if l <= 0 {
		C = au
		goto as
	}
	av = A
	bt = au
	aw = z
	bu = l
at:
	t = *(*int32)(unsafe.Add(a, uint32(av)))
	u = *(*int32)(unsafe.Add(a, uint32(aw)))
	bv = t ^ u
	bw = 31
	ax = (t - u ^ u | bv ^ t) >> (uint(bw) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ax
	bx = -1
	by = ax ^ bx
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = by
	ay = (u ^ (t ^ (u - t) | bv)) >> (uint(bw) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ay
	bz = ay ^ bx
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bz
	bA = 1
	bB = bz&(ax|bt&by) | ay&bA
	bC = 4
	bD = bu - bA
	if bD != 0 {
		av = av + bC
		bt = bB
		aw = aw + bC
		bu = bD
		goto at
	}
	C = bB
as:
	if q <= r {
		v = C
		goto j
	}
	bM = q - l
	if bM&1 != 0 {
		goto au
	}
	aC = C
	aD = l
av:
	if bM == 1 {
		v = aC
		goto j
	}
	E = A + aD<<2
	bP = q - aD
	bQ = aC
aw:
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if c7 != 0 {
		goto ax
	}
	F = -1
ay:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	bR = -1
	bS = F ^ bR
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bS
	c8 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if c8 != 0 {
		goto az
	}
	G = bR
aA:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	bT = G ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bT
	bU = 1
	bV = bT&bU | G&(bS&bU|bQ&F)
	bW = bP - 2
	if bW != 0 {
		E = E + 8
		bP = bW
		bQ = bV
		goto aw
	}
	v = bV
j:
	if r <= q {
		o = v
		goto c
	}
	bX = r - l
	if bX&1 != 0 {
		goto aB
	}
	aE = v
	aF = l
aC:
	if bX == 1 {
		o = aE
		goto c
	}
	I = z + aF<<2
	bZ = r - aF
	b0 = aE
aD:
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	if da != 0 {
		goto aE
	}
	J = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	b1 = -1
	b2 = J ^ b1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b2
	db = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if db != 0 {
		goto aG
	}
	K = b1
aH:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	b3 = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b3
	b4 = b3 | K&(b2|b0&J)
	b5 = bZ - 2
	if b5 != 0 {
		I = I + 8
		bZ = b5
		b0 = b4
		goto aD
	}
	o = b4
c:
	b6 = o
aI:
	if 0 <= b6 {
		goto aJ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if b8&2 != 0 {
		goto aK
	}
	aG = b8
aL:
	if aG&128 != 0 {
		goto aM
	}
	aH = Fn16413(m, l3, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if aH == 0 {
		goto aN
	}
	do = Fn16368(m, e, aH, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == 0 {
		f = d
		g = c
		h = i
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	aI = aH
	ca = dq
aO:
	if ca&32 != 0 {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dr == 1 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if ds == 0 {
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if dt == 0 {
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if du == 0 {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if dv == 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if dw == 0 {
		goto d
	}
k:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+20))
	dz = m.T0[dy].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, e, l3, b)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		goto l
	}
	f = d
	g = c
	h = i
	goto b
I:
	if d-11 < l0 {
		goto aP
	}
	cY = 256
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cY)
	bo = c + 2
	as = d - l0 - 3
	if as != 0 {
		goto aQ
	}
aR:
	bp = as + bo
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(cZ)
	if l0 != 0 {
		goto aS
	}
aT:
	bq = 1
aU:
	at = bq
	goto f
J:
	cQ = Fn16408(m, c, d, l1, l0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	at = cQ
	goto f
K:
	y = d - l0
	if y <= 1 {
		goto aV
	}
	if y == 2 {
		goto aW
	}
	cN = 107
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cN)
	ap = c + 1
	if 4 <= uint32(y) {
		goto aX
	}
	ar = ap
aY:
	cO = 186
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cO)
	bj = ar
aZ:
	bk = bj + 1
	if l0 != 0 {
		goto a0
	}
a1:
	cP = 204
	*(*uint8)(unsafe.Add(a, uint32(l0+bk))) = uint8(cP)
	bl = 1
a2:
	at = bl
	goto f
aV:
	Fn14959(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn14960(m, 8988859, 56, 9202964)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bi = 0
	Fn14961(m, 4, 110, bi, bi)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bl = -1
	goto a2
aW:
	cM = 106
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cM)
	bj = c
	goto aZ
aX:
	aq = y - 3
	if aq != 0 {
		goto a3
	}
a4:
	ar = ap + aq
	goto aY
a3:
	base.MemoryFill(m, ap, int32(187), aq)
	goto a4
a0:
	base.MemoryCopy(m, bk, l1, l0)
	goto a1
aP:
	Fn14959(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn14960(m, 8988772, 38, 9201021)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bn = 0
	Fn14961(m, 4, 110, bn, bn)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bq = 0
	goto aU
aQ:
	base.MemoryFill(m, bo, int32(255), as)
	goto aR
aS:
	base.MemoryCopy(m, bp+1, l1, l0)
	goto aT
al:
	br = e
	goto am
an:
	bs = 0
	b6 = base.B2i32(p == bs) - base.B2i32(e == bs)
	goto aI
a5:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bE = B - c5
	if bE != 0 {
		o = bE
		goto c
	}
	az = 0
	if B <= az {
		o = az
		goto c
	}
	bF = B<<2 - 4
	aA = bF + z
	bG = B + 1
	aB = A + bF
a6:
	bH = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bH == bI {
		goto a7
	}
	if uint32(bI) < uint32(bH) {
		goto a8
	}
	bL = -1
a9:
	o = bL
	goto c
ao:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if c4&4 == 0 {
		goto a5
	}
	goto ap
aq:
	l = q
	goto ar
a7:
	bJ = 4
	bK = bG - 1
	if 2 <= bK {
		aA = aA - bJ
		bG = bK
		aB = aB - bJ
		goto a6
	}
	o = az
	goto c
a8:
	bL = 1
	goto a9
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(A+l<<2)))
	if c6 != 0 {
		goto ba
	}
	D = -1
bb:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	bN = D ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bN
	bO = 1
	aC = bN&bO | D&C
	aD = l + bO
	goto av
ba:
	D = 0
	goto bb
ax:
	F = 0
	goto ay
az:
	G = 0
	goto aA
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(z+l<<2)))
	if c9 != 0 {
		goto bc
	}
	H = -1
bd:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	bY = H ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bY
	aE = bY | H&v
	aF = l + 1
	goto aC
bc:
	H = 0
	goto bd
aE:
	J = 0
	goto aF
aG:
	K = 0
	goto aH
aJ:
	Fn14959(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn14960(m, 8980819, 370, 8451510)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	b7 = 0
	Fn14961(m, 4, 132, b7, b7)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	f = d
	g = c
	h = i
	goto b
aK:
	df = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dh = Fn14408(m, l3+92, df, dg, b)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		f = d
		g = c
		h = i
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	aG = dj
	goto aL
l:
	if aI != 0 {
		goto be
	}
bf:
	if l4 == 5 {
		goto bg
	}
	co = k
bh:
	if d < 0 {
		goto bi
	}
	d0 = Fn14352(m, co, l2, d, 0, 1)
	a = m.M
	cp = d0
bj:
	f = d
	g = c
	h = cp
	goto b
d:
	n = Fn14340(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if n == 0 {
		goto bk
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if L == 0 {
		goto bl
	}
	ec = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(n))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = ed
	dJ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dJ&-4 | (dK&1 | 4) | 2
	dL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+24))
	dP = m.T0[dO].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, k, e, n, dL, b, dM)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn14339(m, n)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dP == 0 {
		f = d
		g = c
		h = i
		goto b
	}
	goto l
aM:
	aI = 0
	ca = aG
	goto aO
aN:
	Fn14959(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn14960(m, 8980819, 382, 8451510)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	b9 = 0
	Fn14961(m, 4, 786691, b9, b9)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	f = d
	g = c
	h = i
	goto b
bk:
	Fn14959(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn14960(m, 8980819, 396, 8451510)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	cb = 0
	Fn14961(m, 4, 524291, cb, cb)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f = d
	g = c
	h = i
	goto b
bl:
	Fn14959(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn14960(m, 8980819, 400, 8451510)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	cc = 0
	Fn14961(m, 4, 179, cc, cc)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn14339(m, n)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	f = d
	g = c
	h = i
	goto b
be:
	dS = Fn16414(m, aI, k, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		f = d
		g = c
		h = i
		goto b
	}
	goto bf
bg:
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	dV = Fn14383(m, e, dU, k)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		f = d
		g = c
		h = i
		goto b
	}
	if e != 0 {
		goto bm
	}
	cd = 0
bn:
	if cd == 0 {
		goto bo
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aJ != 0 {
		goto bp
	}
	N = 1
bq:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ != dX {
		O = N
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cf < w {
		O = N
		goto e
	}
	if aJ != 0 {
		goto br
	}
	cg = -1
bs:
	if w < cf {
		goto m
	}
	if w <= 0 {
		goto bt
	}
	ch = w<<2 - 4
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = ch + dY
	aL = dZ + ch
	ci = w + 1
bu:
	cj = *(*int32)(unsafe.Add(a, uint32(aK)))
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(ck) < uint32(cj) {
		O = N
		goto e
	}
	if uint32(cj) < uint32(ck) {
		goto m
	}
	cl = 4
	cm = ci - 1
	if 2 <= cm {
		aK = aK - cl
		aL = aL - cl
		ci = cm
		goto bu
	}
	P = 0
g:
	if 0 < P {
		goto bv
	}
	cn = k
bw:
	co = cn
	goto bh
bm:
	cd = k
	goto bn
bo:
	if k != 0 {
		goto bx
	}
	ce = base.B2i32(e != 0)
by:
	P = ce
	goto g
bx:
	ce = -1
	goto by
bp:
	N = -1
	goto bq
e:
	P = O
	goto g
br:
	cg = 1
	goto bs
m:
	O = cg
	goto e
bt:
	P = 0
	goto g
bv:
	cn = e
	goto bw
bi:
	cp = -1
	goto bj
L:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cq != 0 {
		goto bz
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cr = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cr
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(d2+cr<<2)))
	if uint32(aM) <= uint32(Q) {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = aM - Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs - R
	aN = 1
	aO = (cs - aN) & 15
	if R&aN == 0 {
		aP = R
		aQ = aO
		goto o
	}
	ct = 1
	cu = R - ct
	if aO != 0 {
		aP = cu
		aQ = aO - ct
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	aP = cu
	aQ = 15
o:
	if aM == Q+aN {
		goto n
	}
	aR = aQ
	cv = aP
bA:
	if aR == 0 {
		goto bB
	}
	aS = aR - 1
bC:
	if aS != 0 {
		goto bD
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	cw = 15
bE:
	cx = cv - 2
	if cx != 0 {
		aR = cw
		cv = cx
		goto bA
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	goto i
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq - 1
	goto i
bB:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	aS = 15
	goto bC
bD:
	cw = aS - 1
	goto bE
}
func Fn17354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cn, b, fl, fm, ad, co, fn, cp, fo, aA, cq, aJ, cr, bE, fp, ah int32
	var V, aF, I, fq, aK, aL, J, fr, aM, fs, aN, ft, aO, fu, cs, fv int32
	var ct, cu, bF, fw, W, fx, aP, fy, fz, fA, fB, cv, cw, fC, cx, cy int32
	var bG, fD, X, fE, aQ, fF, fG, fH, fI, cz, cA, cB, fJ, cC, cD, bH int32
	var fK, Y, fL, aR, fM, fN, fO, fP, cE, bI, cF, cG, cH, bJ, cI, cJ int32
	var bK, bL, bM, fQ, bN, cK, cL, aS, cM, bO, cN, bP, cO, cP, aT, bQ int32
	var g, bR, h, bS, l, e, n, o, p, q, r, s, fR, aU, ai, c int32
	var fS, aj, fT, ak, fU, al, am, fV, cQ, fW, aV, fX, fY, fZ, f0, cR int32
	var cS, f1, aW, f2, f3, f4, f5, cT, bT, aX, aY, an, f6, aZ, f7, f8 int32
	var f9, ga, cU, cV, cW, cX, cY, cZ, A, c0, c1, c2, c3, B, C, D int32
	var gb, a0, gc, gd, ge, gf, c4, gg, a1, gh, gi, gj, gk, c5, c6, gl int32
	var a2, gm, gn, gp, gq, c7, c8, gr, a3, gs, gt, gu, gv, c9, bU, da int32
	var db, dc, K, a4, bV, dd, L, de, N, O, ao, ap, a5, a6, a7, a8 int32
	var aB, ae, df, gw, dg, gx, aC, dh, a9, di, bW, gy, aq, Z, aG, P int32
	var gz, ba, bb, Q, gA, bc, gB, bd, gC, be, gD, dj, gE, dk, dl, bX int32
	var gF, aa, gG, bf, gH, gI, gJ, gK, dm, dn, gL, do, dp, bY, gM, ab int32
	var gN, bg, gO, gP, gQ, gR, dq, dr, ds, gS, dt, du, bZ, gT, ac, gU int32
	var bh, gV, gW, gX, gY, dv, b0, dw, dx, dy, b1, dz, dA, b2, b3, b4 int32
	var gZ, b5, dB, dC, bi, dD, b6, dE, b7, dF, dG, bj, b8, i, b9, j int32
	var ca, t, f, u, v, w, x, y, z, g0, bk, ar, d, g1, as, g2 int32
	var at, g3, au, av, g4, dH, g5, bl, g6, g7, g8, g9, dI, dJ, ha, bm int32
	var hb, hc, hd, he, dK, cb, bn, bo, aw, hf, bp, hg, hh, hi, hj, dL int32
	var dM, dN, dO, dP, dQ, E, dR, dS, dT, dU, F, G, H, hk, bq, hl int32
	var hm, hn, ho, dV, hp, br, hq, hr, hs, ht, dW, dX, hu, bs, hv, hw int32
	var hx, hy, dY, dZ, hz, bt, hA, hB, hC, hD, d0, cc, d1, d2, d3, R int32
	var bu, cd, d4, S, d5, T, U, ax, ay, bv, bw, bx, by, az, d6, d7 int32
	var aD, ce, cf, bz, k, d8, d9, aH, ea, eb, af, ec, ed, ag, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, bA, eo, ep, eq, er, es, cg, et int32
	var eu, ev, ew, ex, ch, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, ci, eO, eP, eQ, cj, eR, eS, eT, eU, ck, eV int32
	var eW, bB, bC, eX, eY, eZ, bD, e0, aE, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, aI, fa, fb, fc, fd, cl, fe, ff, fg, cm, fh, fi, fj, hE int32
	var hF, fk, hG int32
	var hH, hI, hJ, hK int64
	_, _ = fQ, gZ
	cn = 0
	b = l0 + 128
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if fl&2 == cn {
		goto h
	}
i:
	ad = l2 << 3
	co = 0
	fn = base.I32_div_s(ad+256, int32(32))
	cp = -1
	if l1 == co {
		aB = cp
		goto a
	}
	if b == 0 {
		aB = cp
		goto a
	}
	if ad == 128 {
		goto c
	}
	if ad == 256 {
		goto c
	}
	if ad != 192 {
		aB = -2
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fn
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aA = 16
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aJ = 24
	cr = fo<<(uint(aA)%32) | cq<<(uint(aJ)%32)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	ah = 8
	V = cr | (bE | fp<<(uint(ah)%32))
	aF = 2
	I = int32(uint32(ad-128) >> (uint(aF) % 32))
	fq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	aK = V ^ fq
	aL = 14
	J = 1020
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aL)%32))&J)+uint32(_consts[79])))
	aM = 22
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aM)%32))&J)+uint32(_consts[80])))
	aN = 6
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aN)%32))&J)+uint32(_consts[81])))
	aO = 255
	fu = *(*int32)(unsafe.Add(a, uint32(aK&aO<<(uint(aF)%32))+uint32(_consts[82])))
	cs = fr ^ fs ^ ft ^ fu
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	cu = fv<<(uint(aA)%32) | ct<<(uint(aJ)%32)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	W = cu | (bF | fw<<(uint(ah)%32))
	fx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[83])))
	aP = W ^ fx
	fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aL)%32))&J)+uint32(_consts[79])))
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&J)+uint32(_consts[80])))
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aN)%32))&J)+uint32(_consts[81])))
	fB = *(*int32)(unsafe.Add(a, uint32(aP&aO<<(uint(aF)%32))+uint32(_consts[82])))
	cv = fy ^ fz ^ fA ^ fB
	cw = cs ^ cv
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cy = fC<<(uint(aA)%32) | cx<<(uint(aJ)%32)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	X = cy | (bG | fD<<(uint(ah)%32))
	fE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84])))
	aQ = X ^ fE
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aL)%32))&J)+uint32(_consts[79])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aM)%32))&J)+uint32(_consts[80])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aN)%32))&J)+uint32(_consts[81])))
	fI = *(*int32)(unsafe.Add(a, uint32(aQ&aO<<(uint(aF)%32))+uint32(_consts[82])))
	cz = fF ^ fG ^ fH ^ fI
	cA = cw ^ cz
	cB = -16711936
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	cD = fJ<<(uint(aA)%32) | cC<<(uint(aJ)%32)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	Y = cD | (bH | fK<<(uint(ah)%32))
	fL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	aR = Y ^ fL
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aL)%32))&J)+uint32(_consts[79])))
	fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&J)+uint32(_consts[80])))
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aN)%32))&J)+uint32(_consts[81])))
	fP = *(*int32)(unsafe.Add(a, uint32(aR&aO<<(uint(aF)%32))+uint32(_consts[82])))
	cE = fM ^ fN ^ fO ^ fP ^ cv
	bI = cE ^ cz
	cF = base.I32_rotl(cw^bI, aA)
	cG = cA<<(uint(ah)%32)&cB | int32(uint32(cA)>>(uint(ah)%32))&16711935 ^ cF
	cH = cG ^ bI
	bJ = cE ^ cs
	cI = int32(uint32((bJ^base.I32_rotr(bJ, aA))&cB)>>(uint(ah)%32)) ^ base.I32_rotr(bJ, ah)
	cJ = cF ^ cI
	bK = cH ^ cJ
	bL = cG ^ cI
	bM = 0
	fQ = base.B2i32(uint32(ad) < 129)
	if uint32(ad) < 129 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cK = 16
	cL = -16711936
	aS = 8
	cM = int32(uint32((bN^base.I32_rotr(bN, cK))&cL)>>(uint(aS)%32)) ^ base.I32_rotr(bN, aS)
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cN = int32(uint32((bO^base.I32_rotr(bO, cK))&cL)>>(uint(aS)%32)) ^ base.I32_rotr(bO, aS)
	if uint32(ad) < 193 {
		g = bK
		bR = cN
		h = bL
		bS = cM
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cO = 16
	cP = -16711936
	aT = 8
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = int32(uint32((bQ^base.I32_rotr(bQ, cO))&cP)>>(uint(aT)%32)) ^ base.I32_rotr(bQ, aT) ^ bK
	bR = cN
	h = int32(uint32((bP^base.I32_rotr(bP, cO))&cP)>>(uint(aT)%32)) ^ base.I32_rotr(bP, aT) ^ bL
	bS = cM
d:
	l = 31
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g<<(uint(l)%32) | int32(uint32(h)>>(uint(e)%32)) ^ W
	n = 29
	o = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g<<(uint(n)%32) | int32(uint32(h)>>(uint(o)%32)) ^ Y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g<<(uint(e)%32) | int32(uint32(h)>>(uint(l)%32)) ^ V
	p = 13
	q = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g<<(uint(p)%32) | int32(uint32(h)>>(uint(q)%32)) ^ V
	r = bR ^ cH
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h<<(uint(l)%32) | int32(uint32(r)>>(uint(e)%32)) ^ V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h<<(uint(n)%32) | int32(uint32(r)>>(uint(o)%32)) ^ W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h<<(uint(e)%32) | int32(uint32(r)>>(uint(l)%32)) ^ X
	*(*int32)(unsafe.Add(a, uint32(b))) = h<<(uint(p)%32) | int32(uint32(r)>>(uint(q)%32)) ^ X
	s = bS ^ bI ^ cJ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s<<(uint(l)%32) | int32(uint32(g)>>(uint(e)%32)) ^ Y
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = r<<(uint(l)%32) | int32(uint32(s)>>(uint(e)%32)) ^ X
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r<<(uint(n)%32) | int32(uint32(s)>>(uint(o)%32)) ^ V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s<<(uint(n)%32) | int32(uint32(g)>>(uint(o)%32)) ^ X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s<<(uint(e)%32) | int32(uint32(g)>>(uint(l)%32)) ^ W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r<<(uint(e)%32) | int32(uint32(s)>>(uint(l)%32)) ^ Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s<<(uint(p)%32) | int32(uint32(g)>>(uint(q)%32)) ^ W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r<<(uint(p)%32) | int32(uint32(s)>>(uint(q)%32)) ^ Y
	fR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	aU = fR ^ h
	ai = 14
	c = 1020
	fS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(ai)%32))&c)+uint32(_consts[82])))
	aj = 22
	fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aj)%32))&c)+uint32(_consts[81])))
	ak = 6
	fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(ak)%32))&c)+uint32(_consts[80])))
	al = 255
	am = 2
	fV = *(*int32)(unsafe.Add(a, uint32(aU&al<<(uint(am)%32))+uint32(_consts[79])))
	cQ = fS ^ fT ^ fU ^ fV
	fW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	aV = fW ^ g
	fX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(ai)%32))&c)+uint32(_consts[82])))
	fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aj)%32))&c)+uint32(_consts[81])))
	fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(ak)%32))&c)+uint32(_consts[80])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aV&al<<(uint(am)%32))+uint32(_consts[79])))
	cR = fX ^ fY ^ fZ ^ f0
	cS = cQ ^ cR
	f1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	aW = f1 ^ r
	f2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(ai)%32))&c)+uint32(_consts[82])))
	f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aj)%32))&c)+uint32(_consts[81])))
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(ak)%32))&c)+uint32(_consts[80])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aW&al<<(uint(am)%32))+uint32(_consts[79])))
	cT = f2 ^ f3 ^ f4 ^ f5
	bT = cS ^ cT
	aX = 16
	aY = -16711936
	an = 8
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	aZ = f6 ^ s
	f7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(ai)%32))&c)+uint32(_consts[82])))
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aj)%32))&c)+uint32(_consts[81])))
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(ak)%32))&c)+uint32(_consts[80])))
	ga = *(*int32)(unsafe.Add(a, uint32(aZ&al<<(uint(am)%32))+uint32(_consts[79])))
	cU = f7 ^ f8 ^ f9 ^ ga ^ cR
	cV = cU ^ cT
	cW = cS ^ cV
	cX = int32(uint32((bT^base.I32_rotr(bT, aX))&aY)>>(uint(an)%32)) ^ base.I32_rotr(bT, an) ^ cW
	cY = base.I32_rotl(cV, aX)
	cZ = cX ^ cY
	A = cZ ^ X
	c0 = cQ ^ cU
	c1 = 16711935
	c2 = c0<<(uint(an)%32)&aY | int32(uint32(c0)>>(uint(an)%32))&c1
	c3 = c2 ^ cW
	B = c3 ^ (cY ^ Y)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A<<(uint(n)%32) | int32(uint32(B)>>(uint(o)%32)) ^ h
	C = cX ^ V ^ c2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C<<(uint(n)%32) | int32(uint32(A)>>(uint(o)%32)) ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A<<(uint(e)%32) | int32(uint32(B)>>(uint(l)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C<<(uint(e)%32) | int32(uint32(A)>>(uint(l)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A<<(uint(p)%32) | int32(uint32(B)>>(uint(q)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C<<(uint(p)%32) | int32(uint32(A)>>(uint(q)%32)) ^ r
	D = W ^ cZ ^ c3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = D<<(uint(n)%32) | int32(uint32(C)>>(uint(o)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B<<(uint(n)%32) | int32(uint32(D)>>(uint(o)%32)) ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D<<(uint(e)%32) | int32(uint32(C)>>(uint(l)%32)) ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B<<(uint(e)%32) | int32(uint32(D)>>(uint(l)%32)) ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D<<(uint(p)%32) | int32(uint32(C)>>(uint(q)%32)) ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B<<(uint(p)%32) | int32(uint32(D)>>(uint(q)%32)) ^ g
	gb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[90])))
	a0 = C ^ gb
	gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(ai)%32))&c)+uint32(_consts[79])))
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aj)%32))&c)+uint32(_consts[80])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(ak)%32))&c)+uint32(_consts[81])))
	gf = *(*int32)(unsafe.Add(a, uint32(a0&al<<(uint(am)%32))+uint32(_consts[82])))
	c4 = gc ^ gd ^ ge ^ gf
	gg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	a1 = D ^ gg
	gh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(ai)%32))&c)+uint32(_consts[79])))
	gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aj)%32))&c)+uint32(_consts[80])))
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(ak)%32))&c)+uint32(_consts[81])))
	gk = *(*int32)(unsafe.Add(a, uint32(a1&al<<(uint(am)%32))+uint32(_consts[82])))
	c5 = gh ^ gi ^ gj ^ gk
	c6 = c4 ^ c5
	gl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	a2 = A ^ gl
	gm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(ai)%32))&c)+uint32(_consts[79])))
	gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(aj)%32))&c)+uint32(_consts[80])))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(ak)%32))&c)+uint32(_consts[81])))
	gq = *(*int32)(unsafe.Add(a, uint32(a2&al<<(uint(am)%32))+uint32(_consts[82])))
	c7 = gm ^ gn ^ gp ^ gq
	c8 = c6 ^ c7
	gr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	a3 = B ^ gr
	gs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(ai)%32))&c)+uint32(_consts[79])))
	gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aj)%32))&c)+uint32(_consts[80])))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(ak)%32))&c)+uint32(_consts[81])))
	gv = *(*int32)(unsafe.Add(a, uint32(a3&al<<(uint(am)%32))+uint32(_consts[82])))
	c9 = gs ^ gt ^ gu ^ gv ^ c5
	bU = c9 ^ c7
	da = base.I32_rotl(c6^bU, aX)
	db = c8<<(uint(an)%32)&aY | int32(uint32(c8)>>(uint(an)%32))&c1 ^ da
	dc = db ^ bU
	K = dc ^ r
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K ^ (bH<<(uint(n)%32) | int32(uint32(W)>>(uint(o)%32)))
	a4 = 7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K ^ (V<<(uint(e)%32) | int32(uint32(cx)>>(uint(a4)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K ^ (V<<(uint(p)%32) | int32(uint32(cy)>>(uint(q)%32)))
	bV = c4 ^ c9
	dd = int32(uint32((bV^base.I32_rotr(bV, aX))&aY)>>(uint(an)%32)) ^ base.I32_rotr(bV, an)
	L = db ^ (dd ^ h)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L ^ (bG<<(uint(n)%32) | int32(uint32(Y)>>(uint(o)%32)))
	de = dd ^ da
	N = de ^ (s ^ bU)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N ^ (bF<<(uint(n)%32) | int32(uint32(V)>>(uint(o)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L ^ (W<<(uint(e)%32) | int32(uint32(cq)>>(uint(a4)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N ^ (X<<(uint(e)%32) | int32(uint32(cC)>>(uint(a4)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L ^ (W<<(uint(p)%32) | int32(uint32(cr)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N ^ (X<<(uint(p)%32) | int32(uint32(cD)>>(uint(q)%32)))
	O = g ^ de ^ dc
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O ^ (bE<<(uint(n)%32) | int32(uint32(X)>>(uint(o)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O ^ (Y<<(uint(e)%32) | int32(uint32(ct)>>(uint(a4)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O ^ (Y<<(uint(p)%32) | int32(uint32(cu)>>(uint(q)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K<<(uint(n)%32) | int32(uint32(N)>>(uint(o)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = L<<(uint(n)%32) | int32(uint32(K)>>(uint(o)%32)) ^ D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K<<(uint(e)%32) | int32(uint32(N)>>(uint(l)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L<<(uint(e)%32) | int32(uint32(K)>>(uint(l)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K<<(uint(p)%32) | int32(uint32(N)>>(uint(q)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L<<(uint(p)%32) | int32(uint32(K)>>(uint(q)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O<<(uint(n)%32) | int32(uint32(L)>>(uint(o)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N<<(uint(n)%32) | int32(uint32(O)>>(uint(o)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O<<(uint(e)%32) | int32(uint32(L)>>(uint(l)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N<<(uint(e)%32) | int32(uint32(O)>>(uint(l)%32)) ^ D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O<<(uint(p)%32) | int32(uint32(L)>>(uint(q)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N<<(uint(p)%32) | int32(uint32(O)>>(uint(q)%32)) ^ D
	if uint32(ad) < 129 {
		aB = bM
		goto a
	}
	ao = 31
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = L<<(uint(ao)%32) | int32(uint32(K)>>(uint(ap)%32)) ^ C
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = O<<(uint(ao)%32) | int32(uint32(L)>>(uint(ap)%32)) ^ D
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = N<<(uint(ao)%32) | int32(uint32(O)>>(uint(ap)%32)) ^ B
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = K<<(uint(ao)%32) | int32(uint32(N)>>(uint(ap)%32)) ^ A
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = C<<(uint(ao)%32) | int32(uint32(A)>>(uint(ap)%32)) ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D<<(uint(ao)%32) | int32(uint32(C)>>(uint(ap)%32)) ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = B<<(uint(ao)%32) | int32(uint32(D)>>(uint(ap)%32)) ^ s
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A<<(uint(ao)%32) | int32(uint32(B)>>(uint(ap)%32)) ^ r
	if uint32(ad) < 193 {
		aB = bM
		goto a
	}
	a5 = 19
	a6 = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h<<(uint(a5)%32) | int32(uint32(r)>>(uint(a6)%32)) ^ V
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g<<(uint(a5)%32) | int32(uint32(h)>>(uint(a6)%32)) ^ W
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = s<<(uint(a5)%32) | int32(uint32(g)>>(uint(a6)%32)) ^ Y
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r<<(uint(a5)%32) | int32(uint32(s)>>(uint(a6)%32)) ^ X
	a7 = 31
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = L ^ (bE<<(uint(a7)%32) | int32(uint32(X)>>(uint(a8)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = O ^ (bF<<(uint(a7)%32) | int32(uint32(V)>>(uint(a8)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = N ^ (bH<<(uint(a7)%32) | int32(uint32(W)>>(uint(a8)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = K ^ (bG<<(uint(a7)%32) | int32(uint32(Y)>>(uint(a8)%32)))
	aB = bM
a:
	fj = aB
k:
	if fj < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 11111
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	return 1
m:
	ae = l2 << 3
	df = 0
	gw = base.I32_div_s(ae+256, int32(32))
	dg = -1
	if l1 == df {
		az = dg
		goto b
	}
	if b == 0 {
		az = dg
		goto b
	}
	if ae == 128 {
		goto e
	}
	if ae == 256 {
		goto e
	}
	if ae != 192 {
		az = -2
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gw
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aC = 16
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	a9 = 24
	di = gx<<(uint(aC)%32) | dh<<(uint(a9)%32)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aq = 8
	Z = di | (bW | gy<<(uint(aq)%32))
	aG = 2
	P = int32(uint32(ae-128) >> (uint(aG) % 32))
	gz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	ba = Z ^ gz
	bb = 14
	Q = 1020
	gA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bb)%32))&Q)+uint32(_consts[79])))
	bc = 22
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bc)%32))&Q)+uint32(_consts[80])))
	bd = 6
	gC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bd)%32))&Q)+uint32(_consts[81])))
	be = 255
	gD = *(*int32)(unsafe.Add(a, uint32(ba&be<<(uint(aG)%32))+uint32(_consts[82])))
	dj = gA ^ gB ^ gC ^ gD
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	dl = gE<<(uint(aC)%32) | dk<<(uint(a9)%32)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aa = dl | (bX | gF<<(uint(aq)%32))
	gG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[83])))
	bf = aa ^ gG
	gH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bb)%32))&Q)+uint32(_consts[79])))
	gI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bc)%32))&Q)+uint32(_consts[80])))
	gJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bd)%32))&Q)+uint32(_consts[81])))
	gK = *(*int32)(unsafe.Add(a, uint32(bf&be<<(uint(aG)%32))+uint32(_consts[82])))
	dm = gH ^ gI ^ gJ ^ gK
	dn = dj ^ dm
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dp = gL<<(uint(aC)%32) | do<<(uint(a9)%32)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ab = dp | (bY | gM<<(uint(aq)%32))
	gN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[84])))
	bg = ab ^ gN
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bb)%32))&Q)+uint32(_consts[79])))
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bc)%32))&Q)+uint32(_consts[80])))
	gQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bd)%32))&Q)+uint32(_consts[81])))
	gR = *(*int32)(unsafe.Add(a, uint32(bg&be<<(uint(aG)%32))+uint32(_consts[82])))
	dq = gO ^ gP ^ gQ ^ gR
	dr = dn ^ dq
	ds = -16711936
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	du = gS<<(uint(aC)%32) | dt<<(uint(a9)%32)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ac = du | (bZ | gT<<(uint(aq)%32))
	gU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	bh = ac ^ gU
	gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bb)%32))&Q)+uint32(_consts[79])))
	gW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bc)%32))&Q)+uint32(_consts[80])))
	gX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bd)%32))&Q)+uint32(_consts[81])))
	gY = *(*int32)(unsafe.Add(a, uint32(bh&be<<(uint(aG)%32))+uint32(_consts[82])))
	dv = gV ^ gW ^ gX ^ gY ^ dm
	b0 = dv ^ dq
	dw = base.I32_rotl(dn^b0, aC)
	dx = dr<<(uint(aq)%32)&ds | int32(uint32(dr)>>(uint(aq)%32))&16711935 ^ dw
	dy = dx ^ b0
	b1 = dv ^ dj
	dz = int32(uint32((b1^base.I32_rotr(b1, aC))&ds)>>(uint(aq)%32)) ^ base.I32_rotr(b1, aq)
	dA = dw ^ dz
	b2 = dy ^ dA
	b3 = dx ^ dz
	b4 = 0
	gZ = base.B2i32(uint32(ae) < 129)
	if uint32(ae) < 129 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dB = 16
	dC = -16711936
	bi = 8
	dD = int32(uint32((b5^base.I32_rotr(b5, dB))&dC)>>(uint(bi)%32)) ^ base.I32_rotr(b5, bi)
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dE = int32(uint32((b6^base.I32_rotr(b6, dB))&dC)>>(uint(bi)%32)) ^ base.I32_rotr(b6, bi)
	if uint32(ae) < 193 {
		i = b2
		b9 = dE
		j = b3
		ca = dD
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dF = 16
	dG = -16711936
	bj = 8
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = int32(uint32((b8^base.I32_rotr(b8, dF))&dG)>>(uint(bj)%32)) ^ base.I32_rotr(b8, bj) ^ b2
	b9 = dE
	j = int32(uint32((b7^base.I32_rotr(b7, dF))&dG)>>(uint(bj)%32)) ^ base.I32_rotr(b7, bj) ^ b3
	ca = dD
f:
	t = 31
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i<<(uint(t)%32) | int32(uint32(j)>>(uint(f)%32)) ^ aa
	u = 29
	v = 3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i<<(uint(u)%32) | int32(uint32(j)>>(uint(v)%32)) ^ ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i<<(uint(f)%32) | int32(uint32(j)>>(uint(t)%32)) ^ Z
	w = 13
	x = 19
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i<<(uint(w)%32) | int32(uint32(j)>>(uint(x)%32)) ^ Z
	y = b9 ^ dy
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j<<(uint(t)%32) | int32(uint32(y)>>(uint(f)%32)) ^ Z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j<<(uint(u)%32) | int32(uint32(y)>>(uint(v)%32)) ^ aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j<<(uint(f)%32) | int32(uint32(y)>>(uint(t)%32)) ^ ab
	*(*int32)(unsafe.Add(a, uint32(b))) = j<<(uint(w)%32) | int32(uint32(y)>>(uint(x)%32)) ^ ab
	z = ca ^ b0 ^ dA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = z<<(uint(t)%32) | int32(uint32(i)>>(uint(f)%32)) ^ ac
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = y<<(uint(t)%32) | int32(uint32(z)>>(uint(f)%32)) ^ ab
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y<<(uint(u)%32) | int32(uint32(z)>>(uint(v)%32)) ^ Z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z<<(uint(u)%32) | int32(uint32(i)>>(uint(v)%32)) ^ ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z<<(uint(f)%32) | int32(uint32(i)>>(uint(t)%32)) ^ aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y<<(uint(f)%32) | int32(uint32(z)>>(uint(t)%32)) ^ ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z<<(uint(w)%32) | int32(uint32(i)>>(uint(x)%32)) ^ aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y<<(uint(w)%32) | int32(uint32(z)>>(uint(x)%32)) ^ ac
	g0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[86])))
	bk = g0 ^ j
	ar = 14
	d = 1020
	g1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(ar)%32))&d)+uint32(_consts[82])))
	as = 22
	g2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(as)%32))&d)+uint32(_consts[81])))
	at = 6
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(at)%32))&d)+uint32(_consts[80])))
	au = 255
	av = 2
	g4 = *(*int32)(unsafe.Add(a, uint32(bk&au<<(uint(av)%32))+uint32(_consts[79])))
	dH = g1 ^ g2 ^ g3 ^ g4
	g5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
	bl = g5 ^ i
	g6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(ar)%32))&d)+uint32(_consts[82])))
	g7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(as)%32))&d)+uint32(_consts[81])))
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(at)%32))&d)+uint32(_consts[80])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bl&au<<(uint(av)%32))+uint32(_consts[79])))
	dI = g6 ^ g7 ^ g8 ^ g9
	dJ = dH ^ dI
	ha = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
	bm = ha ^ y
	hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(ar)%32))&d)+uint32(_consts[82])))
	hc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(as)%32))&d)+uint32(_consts[81])))
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(at)%32))&d)+uint32(_consts[80])))
	he = *(*int32)(unsafe.Add(a, uint32(bm&au<<(uint(av)%32))+uint32(_consts[79])))
	dK = hb ^ hc ^ hd ^ he
	cb = dJ ^ dK
	bn = 16
	bo = -16711936
	aw = 8
	hf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[89])))
	bp = hf ^ z
	hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(ar)%32))&d)+uint32(_consts[82])))
	hh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(as)%32))&d)+uint32(_consts[81])))
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(at)%32))&d)+uint32(_consts[80])))
	hj = *(*int32)(unsafe.Add(a, uint32(bp&au<<(uint(av)%32))+uint32(_consts[79])))
	dL = hg ^ hh ^ hi ^ hj ^ dI
	dM = dL ^ dK
	dN = dJ ^ dM
	dO = int32(uint32((cb^base.I32_rotr(cb, bn))&bo)>>(uint(aw)%32)) ^ base.I32_rotr(cb, aw) ^ dN
	dP = base.I32_rotl(dM, bn)
	dQ = dO ^ dP
	E = dQ ^ ab
	dR = dH ^ dL
	dS = 16711935
	dT = dR<<(uint(aw)%32)&bo | int32(uint32(dR)>>(uint(aw)%32))&dS
	dU = dT ^ dN
	F = dU ^ (dP ^ ac)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E<<(uint(u)%32) | int32(uint32(F)>>(uint(v)%32)) ^ j
	G = dO ^ Z ^ dT
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G<<(uint(u)%32) | int32(uint32(E)>>(uint(v)%32)) ^ i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E<<(uint(f)%32) | int32(uint32(F)>>(uint(t)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G<<(uint(f)%32) | int32(uint32(E)>>(uint(t)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E<<(uint(w)%32) | int32(uint32(F)>>(uint(x)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G<<(uint(w)%32) | int32(uint32(E)>>(uint(x)%32)) ^ y
	H = aa ^ dQ ^ dU
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H<<(uint(u)%32) | int32(uint32(G)>>(uint(v)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F<<(uint(u)%32) | int32(uint32(H)>>(uint(v)%32)) ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H<<(uint(f)%32) | int32(uint32(G)>>(uint(t)%32)) ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F<<(uint(f)%32) | int32(uint32(H)>>(uint(t)%32)) ^ i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H<<(uint(w)%32) | int32(uint32(G)>>(uint(x)%32)) ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F<<(uint(w)%32) | int32(uint32(H)>>(uint(x)%32)) ^ i
	hk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[90])))
	bq = G ^ hk
	hl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(ar)%32))&d)+uint32(_consts[79])))
	hm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(as)%32))&d)+uint32(_consts[80])))
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(at)%32))&d)+uint32(_consts[81])))
	ho = *(*int32)(unsafe.Add(a, uint32(bq&au<<(uint(av)%32))+uint32(_consts[82])))
	dV = hl ^ hm ^ hn ^ ho
	hp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[91])))
	br = H ^ hp
	hq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(ar)%32))&d)+uint32(_consts[79])))
	hr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(as)%32))&d)+uint32(_consts[80])))
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(at)%32))&d)+uint32(_consts[81])))
	ht = *(*int32)(unsafe.Add(a, uint32(br&au<<(uint(av)%32))+uint32(_consts[82])))
	dW = hq ^ hr ^ hs ^ ht
	dX = dV ^ dW
	hu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[92])))
	bs = E ^ hu
	hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(ar)%32))&d)+uint32(_consts[79])))
	hw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(as)%32))&d)+uint32(_consts[80])))
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(at)%32))&d)+uint32(_consts[81])))
	hy = *(*int32)(unsafe.Add(a, uint32(bs&au<<(uint(av)%32))+uint32(_consts[82])))
	dY = hv ^ hw ^ hx ^ hy
	dZ = dX ^ dY
	hz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93])))
	bt = F ^ hz
	hA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(ar)%32))&d)+uint32(_consts[79])))
	hB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(as)%32))&d)+uint32(_consts[80])))
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(at)%32))&d)+uint32(_consts[81])))
	hD = *(*int32)(unsafe.Add(a, uint32(bt&au<<(uint(av)%32))+uint32(_consts[82])))
	d0 = hA ^ hB ^ hC ^ hD ^ dW
	cc = d0 ^ dY
	d1 = base.I32_rotl(dX^cc, bn)
	d2 = dZ<<(uint(aw)%32)&bo | int32(uint32(dZ)>>(uint(aw)%32))&dS ^ d1
	d3 = d2 ^ cc
	R = d3 ^ y
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = R ^ (bZ<<(uint(u)%32) | int32(uint32(aa)>>(uint(v)%32)))
	bu = 7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R ^ (Z<<(uint(f)%32) | int32(uint32(do)>>(uint(bu)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R ^ (Z<<(uint(w)%32) | int32(uint32(dp)>>(uint(x)%32)))
	cd = dV ^ d0
	d4 = int32(uint32((cd^base.I32_rotr(cd, bn))&bo)>>(uint(aw)%32)) ^ base.I32_rotr(cd, aw)
	S = d2 ^ (d4 ^ j)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S ^ (bY<<(uint(u)%32) | int32(uint32(ac)>>(uint(v)%32)))
	d5 = d4 ^ d1
	T = d5 ^ (z ^ cc)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = T ^ (bX<<(uint(u)%32) | int32(uint32(Z)>>(uint(v)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S ^ (aa<<(uint(f)%32) | int32(uint32(dh)>>(uint(bu)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T ^ (ab<<(uint(f)%32) | int32(uint32(dt)>>(uint(bu)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S ^ (aa<<(uint(w)%32) | int32(uint32(di)>>(uint(x)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T ^ (ab<<(uint(w)%32) | int32(uint32(du)>>(uint(x)%32)))
	U = i ^ d5 ^ d3
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U ^ (bW<<(uint(u)%32) | int32(uint32(ab)>>(uint(v)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U ^ (ac<<(uint(f)%32) | int32(uint32(dk)>>(uint(bu)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U ^ (ac<<(uint(w)%32) | int32(uint32(dl)>>(uint(x)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R<<(uint(u)%32) | int32(uint32(T)>>(uint(v)%32)) ^ G
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S<<(uint(u)%32) | int32(uint32(R)>>(uint(v)%32)) ^ H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R<<(uint(f)%32) | int32(uint32(T)>>(uint(t)%32)) ^ F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S<<(uint(f)%32) | int32(uint32(R)>>(uint(t)%32)) ^ E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R<<(uint(w)%32) | int32(uint32(T)>>(uint(x)%32)) ^ F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S<<(uint(w)%32) | int32(uint32(R)>>(uint(x)%32)) ^ E
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U<<(uint(u)%32) | int32(uint32(S)>>(uint(v)%32)) ^ F
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T<<(uint(u)%32) | int32(uint32(U)>>(uint(v)%32)) ^ E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U<<(uint(f)%32) | int32(uint32(S)>>(uint(t)%32)) ^ G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T<<(uint(f)%32) | int32(uint32(U)>>(uint(t)%32)) ^ H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U<<(uint(w)%32) | int32(uint32(S)>>(uint(x)%32)) ^ G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T<<(uint(w)%32) | int32(uint32(U)>>(uint(x)%32)) ^ H
	if uint32(ae) < 129 {
		az = b4
		goto b
	}
	ax = 31
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = S<<(uint(ax)%32) | int32(uint32(R)>>(uint(ay)%32)) ^ G
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = U<<(uint(ax)%32) | int32(uint32(S)>>(uint(ay)%32)) ^ H
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = T<<(uint(ax)%32) | int32(uint32(U)>>(uint(ay)%32)) ^ F
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = R<<(uint(ax)%32) | int32(uint32(T)>>(uint(ay)%32)) ^ E
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = G<<(uint(ax)%32) | int32(uint32(E)>>(uint(ay)%32)) ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = H<<(uint(ax)%32) | int32(uint32(G)>>(uint(ay)%32)) ^ i
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = F<<(uint(ax)%32) | int32(uint32(H)>>(uint(ay)%32)) ^ z
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = E<<(uint(ax)%32) | int32(uint32(F)>>(uint(ay)%32)) ^ y
	if uint32(ae) < 193 {
		az = b4
		goto b
	}
	bv = 19
	bw = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = j<<(uint(bv)%32) | int32(uint32(y)>>(uint(bw)%32)) ^ Z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i<<(uint(bv)%32) | int32(uint32(j)>>(uint(bw)%32)) ^ aa
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = z<<(uint(bv)%32) | int32(uint32(i)>>(uint(bw)%32)) ^ ac
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = y<<(uint(bv)%32) | int32(uint32(z)>>(uint(bw)%32)) ^ ab
	bx = 31
	by = 1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = S ^ (bW<<(uint(bx)%32) | int32(uint32(ab)>>(uint(by)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = U ^ (bX<<(uint(bx)%32) | int32(uint32(Z)>>(uint(by)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = T ^ (bZ<<(uint(bx)%32) | int32(uint32(aa)>>(uint(by)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = R ^ (bY<<(uint(bx)%32) | int32(uint32(ac)>>(uint(by)%32)))
	az = b4
b:
	if az == 0 {
		goto o
	}
p:
	fj = az
	goto k
h:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 4294967293 < uint32(fm-3) {
		goto m
	}
	goto i
j:
	g = bK
	bR = 0
	h = bL
	bS = co
	goto d
n:
	i = b2
	b9 = 0
	j = b3
	ca = df
	goto f
o:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	d7 = d6 << 4
	aD = b + d7
	hI = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)))
	hK = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hK
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = hH
	*(*int64)(unsafe.Add(a, uint32(aD))) = hJ
	if uint32(d6) < 3 {
		goto q
	}
	ce = d7
	cf = cn
r:
	bz = b + cf
	k = 16
	d8 = bz + k
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aH = b + ce
	ea = aH - 4
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	af = 24
	ec = base.I32_rotl(eb, af)
	ed = base.I32_rotl(ec^eb, k) ^ ec
	ag = 8
	ee = aH - ag
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = base.I32_rotl(ef, af)
	eh = base.I32_rotl(eg^ef, k) ^ eg
	ei = ed ^ eh
	ej = aH - k
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = base.I32_rotl(ek, af)
	em = base.I32_rotl(el^ek, k) ^ el
	en = ei ^ em
	bA = -16711936
	eo = 16711935
	ep = aH - 12
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = base.I32_rotl(eq, af)
	es = base.I32_rotl(er^eq, k) ^ er ^ eh
	cg = es ^ em
	et = base.I32_rotl(ei^cg, k)
	eu = en<<(uint(ag)%32)&bA | int32(uint32(en)>>(uint(ag)%32))&eo ^ et
	ev = eu ^ cg
	*(*int32)(unsafe.Add(a, uint32(d8))) = ev
	ew = bz + 28
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ch = ed ^ es
	ey = int32(uint32((ch^base.I32_rotr(ch, k))&bA)>>(uint(ag)%32)) ^ base.I32_rotr(ch, ag)
	*(*int32)(unsafe.Add(a, uint32(ew))) = eu ^ ey
	ez = bz + af
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = et ^ ey
	*(*int32)(unsafe.Add(a, uint32(ez))) = ev ^ eB
	eC = bz + 20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cg ^ eB
	eE = base.I32_rotl(ex, af)
	eF = base.I32_rotl(ex^eE, k) ^ eE
	eG = base.I32_rotl(eA, af)
	eH = base.I32_rotl(eA^eG, k) ^ eG
	eI = eF ^ eH
	eJ = base.I32_rotl(d9, af)
	eK = base.I32_rotl(d9^eJ, k) ^ eJ
	eL = eI ^ eK
	eM = base.I32_rotl(eD, af)
	eN = base.I32_rotl(eD^eM, k) ^ eM ^ eH
	ci = eN ^ eK
	eO = base.I32_rotl(eI^ci, k)
	eP = eL<<(uint(ag)%32)&bA | int32(uint32(eL)>>(uint(ag)%32))&eo ^ eO
	eQ = eP ^ ci
	*(*int32)(unsafe.Add(a, uint32(ej))) = eQ
	cj = eN ^ eF
	eR = int32(uint32((cj^base.I32_rotr(cj, k))&bA)>>(uint(ag)%32)) ^ base.I32_rotr(cj, ag)
	*(*int32)(unsafe.Add(a, uint32(ea))) = eP ^ eR
	eS = eR ^ eO
	*(*int32)(unsafe.Add(a, uint32(ee))) = eQ ^ eS
	*(*int32)(unsafe.Add(a, uint32(ep))) = ci ^ eS
	eT = ce - k
	eU = cf + k
	ck = b + eU
	if uint32(ck+k) < uint32(aH-32) {
		ce = eT
		cf = eU
		goto r
	}
	eV = b + eT
	eW = 16
	bB = ck
	bC = eV
	eX = eV - eW
	eY = ck + eW
s:
	eZ = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	bD = 24
	e0 = base.I32_rotl(eZ, bD)
	aE = 16
	e1 = base.I32_rotl(e0^eZ, aE) ^ e0
	e2 = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	e3 = base.I32_rotl(e2, bD)
	e4 = base.I32_rotl(e3^e2, aE) ^ e3
	e5 = e1 ^ e4
	e6 = *(*int32)(unsafe.Add(a, uint32(eY)))
	e7 = base.I32_rotl(e6, bD)
	e8 = base.I32_rotl(e7^e6, aE) ^ e7
	e9 = e5 ^ e8
	aI = 8
	fa = -16711936
	fb = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	fc = base.I32_rotl(fb, bD)
	fd = base.I32_rotl(fc^fb, aE) ^ fc ^ e4
	cl = fd ^ e8
	fe = base.I32_rotl(e5^cl, aE)
	ff = e9<<(uint(aI)%32)&fa | int32(uint32(e9)>>(uint(aI)%32))&16711935 ^ fe
	fg = ff ^ cl
	*(*int32)(unsafe.Add(a, uint32(eX))) = fg
	cm = fd ^ e1
	fh = int32(uint32((cm^base.I32_rotr(cm, aE))&fa)>>(uint(aI)%32)) ^ base.I32_rotr(cm, aI)
	*(*int32)(unsafe.Add(a, uint32(bC-4))) = ff ^ fh
	fi = fh ^ fe
	*(*int32)(unsafe.Add(a, uint32(bC-aI))) = fg ^ fi
	*(*int32)(unsafe.Add(a, uint32(bC-12))) = cl ^ fi
	goto p
q:
	bB = b
	bC = aD
	eX = aD - 16
	eY = l0 + 144
	goto s
l:
	Fn14959(m)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto g
	}
	Fn14960(m, 8973609, 25, 8405466)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto g
	}
	fk = 0
	Fn14961(m, 57, 101, fk, fk)
	a = m.M
	hG = m.ExcPending
	if hG == 0 {
		return 0
	}
g:
	return 0
}
func Fn17573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, Z, aa, ab, x, h, ac, ad, y, ae, z, n, af, ag, ah, ai int32
	var aj, A, o, i, ak, e, B, C, al, p, D, am, q, E, an, r int32
	var F, ao, s, G, ap, t, H, aq, u, I, ar, v, J, as, at, K int32
	var L, N, au, av, aw, ax, O, j, ay, P, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, Q, aS, R int32
	var aT, aU, aV, w, f, g, S, aW, T, k, U, aX, V, aY, aZ, a0 int32
	var a1, a2, W, a3, X, c, d, l, a4 int32
	var a5, Y, a6 int64
	b = 0
	Z = m.G0
	m.G0 = Z - 32
	aa = m.G0
	if aa < b {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab != -1 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if O&4 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch ay {
	case 0:
		goto l
	case 1:
		goto h
	default:
	case 3:
		f = b
		g = b
		goto d
	}
m:
	if l3 != 0 {
		goto n
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aO&1 != 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aP != -1 {
		goto i
	}
	Fn14959(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn14960(m, 8980292, 491, 8716464)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 57, 119, Q, Q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	l = R
f:
	a4 = m.G0
	m.G0 = a4 + 32
	return l
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	l = c
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = 8
	k = l4 - 24
	U = l1 + T
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aX&1 != 0 {
		goto o
	}
	V = l3
p:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l0+181, aW, l3+T, k, U, k+V+8, 16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	W = a2 & 1
	if a0 == 0 {
		goto q
	}
	if W != 0 {
		goto r
	}
	X = k
s:
	c = 1
	d = X
	goto b
k:
	x = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if h&4 == x {
		c = b
		d = x
		goto b
	}
	if l1 != l3 {
		c = b
		d = 0
		goto b
	}
	if uint32(l4) < 24 {
		c = b
		d = 0
		goto b
	}
	if h&1 != 0 {
		goto t
	}
	K = 20
	if h&K != K {
		c = b
		d = 0
		goto b
	}
	L = l0 + 53
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(L+N-8))) = a6
	au = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, l0, L, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto c
	}
	c = b
	d = 0
	goto b
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	Y = a5 + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	if Y == 0 {
		goto u
	}
	z = 20
	if h&z != z {
		c = b
		d = 0
		goto b
	}
	n = l0 + 53
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, af)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		c = b
		d = 0
		goto b
	}
	A = 8
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A) <= uint32(o) {
		goto v
	}
	i = o
w:
	if i != 0 {
		goto x
	}
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = n + ak
	B = 1
	C = e - B
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	p = al + B
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(p)
	if p&255 == p {
		goto c
	}
	D = e - 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	q = am + 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(q)
	if q&255 == q {
		goto c
	}
	E = e - 3
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	r = an + 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(r)
	if r&255 == r {
		goto c
	}
	F = e - 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	s = ao + 1
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(s)
	if s&255 == s {
		goto c
	}
	G = e - 5
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	t = ap + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(t)
	if t&255 == t {
		goto c
	}
	H = e - 6
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	u = aq + 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(u)
	if u&255 == u {
		goto c
	}
	I = e - 7
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	v = ar + 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(v)
	if v&255 == v {
		goto c
	}
	J = e - 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	at = as + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(at)
	goto c
u:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8980292, 593, 8607036)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 57, 126, y, y)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		c = b
		d = 0
		goto b
	}
a:
	return 0
v:
	i = A
	goto w
x:
	base.MemoryCopy(m, l1, n+o-i, i)
	goto y
e:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	l = S
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	l = g
	goto f
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, l0, l0+53, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	goto m
l:
	if O&1 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P < 12 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	aA = Fn16293(m, az, l0+53, P, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		f = b
		g = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	aD = aC | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(aD)
	goto h
g:
	f = w
	g = 1
	goto d
n:
	if l1 == 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, l4, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		w = l4
		goto g
	}
	f = b
	g = b
	goto d
z:
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, l0, l3, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		w = l4
		goto g
	}
	f = b
	g = b
	goto d
i:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l0, l0+181)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		f = b
		g = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3
	w = 0
	goto g
o:
	V = l1
	goto p
q:
	if W != 0 {
		c = b
		d = 0
		goto b
	}
	Fn15844(m, U, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = b
	d = 0
	goto b
r:
	X = l4
	goto s
}
func Fn19434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, J, g, K, L, N, O, P, y, Q, b, R, h, S, T, U int32
	var j, V, W, X, Y, k, Z, z, aa, ab, A, B, C, ac, ad, l int32
	var ae, af, ag, ah, ai, n, aj, ak, al, o, am, p, f, an, ao, q int32
	var ap, r, i, aq, ar, s, as, t, u, v, D, E, F, w, G, x int32
	var at, au, H, av, d, e, aw, ax, ay, I int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var aP, aQ int64
	c = 0
	J = m.G0
	g = J - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	L = Fn14336(m, K)
	a = m.M
	N = base.I32_div_s(L+7, int32(8))
	if N != l6 {
		goto l
	}
	b = Fn15838(m, l6, 8979550, 358)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	h = Fn16374(m, l6, l5, b, l7, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h <= 0 {
		goto n
	}
	if l0 == 114 {
		goto o
	}
	if l0 != 95 {
		goto d
	}
	if h != 18 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if af != 4 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ag != 16 {
		goto d
	}
	if l3 != 0 {
		goto p
	}
	if l2 != 16 {
		goto q
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2))
	aP = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b+10)))
	if aN^aO|(aP^aQ) == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8979550, 410, 8404736)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 4, 104, o, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = o
	e = c
b:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn15843(m, aw, d, 8979550, 455)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15843(m, b, l6, 8979550, 456)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	I = e
r:
	m.G0 = g + 16
	return I
l:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8979550, 353, 8404736)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 4, 119, y, y)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		I = c
		goto r
	}
a:
	return 0
m:
	d = 0
	e = c
	goto b
n:
	d = 0
	e = c
	goto b
e:
	d = 0
	e = 1
	goto b
o:
	if h != 36 {
		goto s
	}
	if l3 != 0 {
		goto t
	}
	if l2 != 36 {
		goto u
	}
	z = 32
	aa = *(*int32)(unsafe.Add(a, uint32(b+z)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	A = 8
	aF = *(*int64)(unsafe.Add(a, uint32(b+A)))
	aG = *(*int64)(unsafe.Add(a, uint32(l1+A)))
	B = 16
	aH = *(*int64)(unsafe.Add(a, uint32(b+B)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1+B)))
	C = 24
	aJ = *(*int64)(unsafe.Add(a, uint32(b+C)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1+C)))
	if base.I64_extend_i32_u(aa^ab)|(aD^aE|(aF^aG)|(aH^aI|(aJ^aK))) == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8979550, 390, 8404736)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 4, 104, l, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = l
	e = c
	goto b
s:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8979550, 376, 8404736)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 4, 104, j, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = j
	e = c
	goto b
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = W
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aC
	*(*int32)(unsafe.Add(a, uint32(l4))) = 36
	goto e
u:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8979550, 385, 8404736)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 4, 131, k, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = k
	e = c
	goto b
d:
	if l3 != 0 {
		goto v
	}
	r = l1
	i = l2
w:
	aq = Fn19433(m, g+8, g+12, l0, r, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aq == 0 {
		d = s
		e = c
		goto b
	}
	if h == s {
		goto x
	}
y:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8979550, 441, 8404736)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 4, 104, H, H)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = s
	e = c
	goto b
p:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+10))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aM
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	goto e
q:
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8979550, 405, 8404736)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 4, 131, n, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = n
	e = c
	goto b
v:
	if l0 <= 1093 {
		goto z
	}
	switch l0 - 1094 {
	case 0, 2:
		goto f
	case 1, 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
		d = 0
		e = c
		goto b
	}
c:
	if uint32(h) < uint32(f) {
		goto A
	}
	r = h + b - f
	i = f
	goto w
i:
	f = 64
	goto c
h:
	f = 48
	goto c
g:
	f = 32
	goto c
f:
	f = 28
	goto c
j:
	f = 20
	goto c
z:
	p = 16
	if l0 <= 116 {
		goto B
	}
	switch l0 - 672 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto f
	default:
	}
	if l0 == 117 {
		goto j
	}
	if l0 == 257 {
		f = p
		goto c
	}
	d = 0
	e = c
	goto b
B:
	if l0 == 4 {
		f = p
		goto c
	}
	if l0 == 64 {
		goto j
	}
	if l0 == 95 {
		f = p
		goto c
	}
	d = 0
	e = c
	goto b
A:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8979550, 429, 8404736)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 4, 143, q, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = q
	e = c
	goto b
C:
	if l3 != 0 {
		goto D
	}
E:
	d = h
	e = 1
	goto b
x:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = 0
	if h == t {
		x = t
		goto k
	}
	u = as
	v = b
	D = h
F:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if E == F {
		goto G
	}
	x = E - F
k:
	if x == 0 {
		goto C
	}
	goto y
G:
	w = 1
	G = D - w
	if G != 0 {
		u = u + w
		v = v + w
		D = G
		goto F
	}
	x = t
	goto k
D:
	if i != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	goto E
H:
	base.MemoryCopy(m, l3, r, i)
	goto I
}
func Fn20325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, R, b, g, E, j, e, h, S, T, f, q, U, V, c, F int32
	var W, X, Y, Z, G, H, aa, r, ab, ac, x, I, ad, ae, af, s int32
	var l, k, n, ag, ah, y, z, A, t, J, K, ai, aj, i, o, B int32
	var p, C, ak, al, L, am, an, N, ao, O, ap, D, aq, ar, u, as int32
	var v, at, au, av, P, aw, Q, ax, d int32
	w = 0
	R = m.G0
	b = R - 128
	m.G0 = b
	g = l1 + l2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	j = E + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = e + E
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if S != 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+j))))
	if T != 0 {
		goto d
	}
	i = l1
	o = 0
	B = j
	p = l2
	C = g
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	L = ak | al<<8
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+24)))
	if an&12 == 0 {
		goto e
	}
	if p == 0 {
		goto e
	}
	base.MemoryFill(m, i+e, int32(0), p)
e:
	if i <= L {
		goto i
	}
	u = 8
	as = i<<(uint(u)%32) | int32(uint32(i&65280)>>(uint(u)%32))
	*(*uint16)(unsafe.Add(a, uint32(B+e))) = uint16(as)
	v = i + e
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(p)
	at = int32(uint32(p) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(o)
	au = int32(uint32(o) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(au)
j:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + l2
	d = 0
a:
	m.G0 = b + 128
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75178
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	Q = 11
	Fn19851(m, Q, 9005116, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	d = Q
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 75206
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8645452
	P = 11
	Fn19851(m, P, 9005116, b - -64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	d = P
	goto a
d:
	f = j
l:
	q = e + f
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	c = U<<8 | V
	if l1 <= c {
		goto m
	}
	if uint32(f) < uint32(c) {
		f = c
		goto l
	}
	if c != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	if 3 < Y {
		s = 0
		l = g
		k = w
		n = l2
		goto c
	}
	goto f
c:
	if f <= j {
		z = l1
		A = n
		t = k
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	y = ag | ah<<8 + f
	if y+3 < l1 {
		z = l1
		A = n
		t = k
		goto g
	}
	if l1 < y {
		goto k
	}
	z = f
	A = l - f
	t = l1 + k - y
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if J < t {
		goto o
	}
	aj = J - t
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(aj)
	i = z
	o = s
	B = f
	p = A
	C = l
	goto h
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if G-4 < c {
		goto f
	}
	if c == 0 {
		goto p
	}
	if g+3 < c {
		s = c
		l = g
		k = w
		n = l2
		goto c
	}
	if c < g {
		goto q
	}
	r = c + e
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	x = ab<<8 | ac + c
	if G < x {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = ae | af<<8
	l = x
	k = c - g
	n = x - l1
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 75173
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8645452
	F = 11
	Fn19851(m, F, 9005116, b+80)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		d = F
		goto a
	}
b:
	return 0
p:
	s = 0
	l = g
	k = w
	n = l2
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 75190
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8645452
	H = 11
	Fn19851(m, H, 9005116, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	d = H
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 75193
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8645452
	I = 11
	Fn19851(m, I, 9005116, b+112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	d = I
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 75212
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8645452
	K = 11
	Fn19851(m, K, 9005116, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	d = K
	goto a
i:
	if i < L {
		goto s
	}
	if B != j {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(C)
	D = 8
	aq = int32(uint32(C) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(aq)
	ar = o<<(uint(D)%32) | int32(uint32(o)>>(uint(D)%32))
	*(*uint16)(unsafe.Add(a, uint32(e+j))) = uint16(ar)
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75226
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	N = 11
	Fn19851(m, N, 9005116, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	d = N
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75227
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	O = 11
	Fn19851(m, O, 9005116, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	d = O
	goto a
}
func Fn20394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, c, f, w, d, H, I, an, J, K, ao, ap, l, aq, L int32
	var h, N, e, g, i, ar, O, P, Q, x, y, z, R, S, n, A int32
	var T, B, U, j, k, C, V, W, X, Y, Z, aa, as, ab, ac, o int32
	var ad, p, q, r, D, ae, af, ag, E, at, au, ah, s, ai, t, u int32
	var v, F, aj, ak, al, am int32
	G = 0
	if 2 <= uint32(l1) {
		goto h
	}
	P = l1
	Q = G
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	return P + Q
j:
	if uint32(c) <= 5 {
		goto k
	}
	o = b + 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	p = 1
	q = 7
	r = 9
	D = 15
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	E = (int32(uint32(base.I32_extend8_s(ad<<(uint(p)%32)))>>(uint(q)%32))&r+ad)&D<<8 | (int32(uint32(base.I32_extend8_s(ae<<(uint(p)%32)))>>(uint(q)%32))&r+ae)&D<<12 | (int32(uint32(base.I32_extend8_s(af<<(uint(p)%32)))>>(uint(q)%32))&r+af)<<4&240 | (int32(uint32(base.I32_extend8_s(ag<<(uint(p)%32)))>>(uint(q)%32))&r+ag)&D
	if uint32(c) < 12 {
		goto c
	}
	if E&64512 != 55296 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if at != 92 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if au != 117 {
		goto c
	}
	ah = 8
	s = b + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	t = 1
	u = 7
	v = 9
	F = 15
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	am = (int32(uint32(base.I32_extend8_s(ai<<(uint(t)%32)))>>(uint(u)%32))&v+ai)&F<<(uint(ah)%32) | (int32(uint32(base.I32_extend8_s(aj<<(uint(t)%32)))>>(uint(u)%32))&v+aj)&F<<12 | (int32(uint32(base.I32_extend8_s(ak<<(uint(t)%32)))>>(uint(u)%32))&v+ak)<<4&240 | (int32(uint32(base.I32_extend8_s(al<<(uint(t)%32)))>>(uint(u)%32))&v+al)&F
	if am&64512 != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = E<<10&1047552 | am&1023 + 65536
	return f + 12
a:
	return f + 2
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 13
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	goto a
r:
	if c != 2 {
		goto s
	}
	ac = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto a
v:
	if uint32(c) <= 3 {
		goto w
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	W = 1
	X = 7
	Y = 9
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = ((int32(uint32(base.I32_extend8_s(V<<(uint(W)%32)))>>(uint(X)%32))&Y+V)&15 | (int32(uint32(base.I32_extend8_s(Z<<(uint(W)%32)))>>(uint(X)%32))&Y+Z)<<(uint(aa)%32)) & 255
	return f + aa
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	goto a
x:
	x = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(y) < 192 {
		j = y
		k = x
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[94]))))
	if g < 2 {
		j = z
		k = x
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if R&192 != 128 {
		j = z
		k = x
		goto d
	}
	S = 4
	if S <= g {
		goto y
	}
	n = g
z:
	A = R&63 | z<<6
	if g == 2 {
		j = A
		k = n
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if T&192 != 128 {
		goto A
	}
	B = T&63 | A<<6
	if g == 3 {
		j = B
		k = n
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if U&192 != 128 {
		goto B
	}
	j = U&63 | B<<6
	k = n
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	C = k
g:
	return f + (C + e)
h:
	b = l0
	c = l1
	f = G
C:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch w - 10 {
	case 0, 3:
		goto D
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 83, 84, 85, 86, 87, 89, 90, 91, 93, 94, 95, 96, 97, 98, 99, 101, 102, 103, 105, 109:
		goto f
	case 24, 29, 37, 82:
		goto u
	case 38:
		goto r
	case 88:
		goto l
	case 92:
		goto m
	case 100:
		goto n
	case 104:
		goto o
	case 106:
		goto p
	case 107:
		goto j
	case 108:
		goto q
	case 110:
		goto v
	default:
	}
	if w != 226 {
		goto f
	}
D:
	d = 0
	H = 1
E:
	I = b + d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if an != 92 {
		e = d
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+H))))
	switch J - 10 {
	case 0:
		goto F
	case 1, 2:
		e = d
		goto b
	case 3:
		goto G
	default:
	}
	if J != 226 {
		e = d
		goto b
	}
	K = d + 3
	if uint32(c) <= uint32(K) {
		e = d
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	if ao != 128 {
		e = d
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b+K))))
	if ap&254 != 168 {
		e = d
		goto b
	}
	h = d + 4
e:
	N = h + 1
	if uint32(N) < uint32(c) {
		d = h
		H = N
		goto E
	}
	e = h
b:
	if e == 0 {
		goto H
	}
	if c == e {
		goto I
	}
	g = c - e
	i = b + e
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ar != 92 {
		goto x
	}
	O = e + f
	if 2 <= uint32(g) {
		b = i
		c = g
		f = O
		goto C
	}
	P = g
	Q = O
	goto i
G:
	l = d + 2
	if uint32(c) <= uint32(l) {
		goto J
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	if aq == 10 {
		goto K
	}
	L = l
L:
	h = L
	goto e
F:
	h = d + 2
	goto e
J:
	h = l
	goto e
K:
	L = d + 3
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	return c + f
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return c + f
y:
	n = S
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	C = 2
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	C = 3
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	return c + f
s:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((as-48)&255) < 10 {
		goto M
	}
	ab = 0
N:
	ac = ab
	goto t
M:
	ab = 629145
	goto N
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	return c + f
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	return f + 6
}
func Fn20625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, f, v, F, G, H, I, w, J, b, K, d, x, y, e int32
	var L, N, O, P, Q, R, S, o, T, z, U, V, p, W, g, X int32
	var Y, n, h, Z, A, q, aa, ab, ac, ad, ae, af, ag, r, ah, ai int32
	var aj, ak, i, B, al, C, s, am, an, ao, ap, aq, ar, as, t, at int32
	var au, av, aw, j, D, u, ax, ay, az, aA, k, E, aB int32
	_, _, _, _ = U, ai, au, ay
	l = m.G0
	c = l + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto k
	}
	b = v
l:
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = K + l1<<4
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = Fn20055(m, f, 9196085, x)
	a = m.M
	if y != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8493683
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9196085
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	Fn20495(m, l0, 9232027, l+-32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	n = 16
	h = Y
b:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = Fn20055(m, f, 9177162, Z)
	a = m.M
	if A == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if l1 == 1 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+l1<<4)+4))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+9)))
	if ad == 0 {
		goto e
	}
	Fn20637(m, l0, l1, q, 1, 9177162)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	if l3 != 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah <= r {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = ak + r*20
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i))) = 147
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	C = Fn20055(m, f, 9183694, al)
	a = m.M
	if C == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if l1 == 1 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an+l1<<4)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if ap == 0 {
		goto f
	}
	Fn20637(m, l0, l1, s, 1, 9183694)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	if l3 != 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at <= t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = aw + t*20
	D = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(j))) = 147
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ax <= u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = aA + u*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(k))) = 64884
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E <= 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(aB+E*20-18))) = uint16(n)
h:
	m.G0 = c - -64
	return
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if F != 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if G&8 != 0 {
		goto i
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	I = H | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(I)
i:
	w = Fn20048(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	b = w
	goto l
a:
	return
m:
	e = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if l1 == 1 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N+l1<<4)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if P == 0 {
		goto j
	}
	Fn20637(m, l0, l1, e, 1, 9196085)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	if l3 != 0 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T <= o {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	p = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = W + o*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = 147
	n = p
	h = e
	goto b
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9196085
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	Fn20495(m, l0, 9062568, l+-16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = 0
	h = e
	goto b
t:
	z = 0
	U = Fn20060(m, b, 147, e, l1, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = z
	h = e
	goto b
n:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9177162
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	Fn20495(m, l0, 9062568, l+-48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
o:
	ai = Fn20060(m, b, 147, q, l1, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
p:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9183694
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	Fn20495(m, l0, 9062568, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
q:
	au = Fn20060(m, b, 147, s, l1, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
r:
	ay = Fn20049(m, b, 116, l2, h, l1, 3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn20724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, A, B, f, C, D, r, g, o, p, N, s, O, E, e int32
	var P, Q, R, h, S, T, U, i, V, W, X, Y, t, F, Z, aa int32
	var ab, u, ac, ad, G, q, v, ae, af, ag, ah, j, H, ai, I, J int32
	var aj, d, w, ak, al, am, an, k, x, ao, ap, aq, ar, l, y, as int32
	var at, au, av, n, K, aw, ax, z, ay, L int32
	_, _, _, _, _, _ = P, S, af, al, ap, at
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch l1 - 1 {
	case 0:
		L = 0
		goto e
	case 1:
		goto f
	default:
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if H == 0 {
		goto g
	}
	J = H - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(J)
	aj = *(*int32)(unsafe.Add(a, uint32(l0+J&255<<2)+136))
	d = aj
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak <= w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = an + w*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(k))) = 64797
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao <= x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = ar + x*20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(l))) = 99
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as <= y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = av + y*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(n))) = 64908
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < K {
		goto o
	}
p:
	if d == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(z) {
		goto d
	}
	ay = z + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0+z<<2)+136)) = d
d:
	L = l2
e:
	return L
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = A + c
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = A + 1
	if c <= 0 {
		goto q
	}
	C = B + c
	D = c - 1
	r = l4 + 8
	g = 0
r:
	o = g + f
	p = g + l5
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Fn20086(m, l0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g < D {
		goto s
	}
	if E <= e {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = U + e*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i))) = 54
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if W != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	t = X + Y*20
	F = t - 19
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Z != 0 {
		goto u
	}
	if s == 0 {
		goto c
	}
	ab = 254
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(t-4))) = s
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < u {
		goto v
	}
w:
	G = g + 1
	if c != G {
		r = r + 16
		g = G
		goto r
	}
	q = u
	v = D
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae <= q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = ah + q*20
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(j))) = 82
	return f
q:
	q = B
	v = c - 1
	goto x
a:
	return 0
s:
	if !(E <= e) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = e + 1
		R = *(*int32)(unsafe.Add(a, uint32(b)+104))
		h = R + e*20
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(h))) = 53
		goto b
	}
	P = Fn20060(m, b, 53, p, C, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
t:
	S = Fn20060(m, b, 54, p, l3, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
u:
	Fn20051(m, b, t-20, s, -2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = 128
	*(*uint16)(unsafe.Add(a, uint32(ac+u*20-18))) = uint16(ad)
	goto w
y:
	af = Fn20060(m, b, 82, l5, f, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return f
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	I = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = I
	d = I
	goto h
i:
	al = Fn20049(m, b, 29, l2, l3, l5, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto j
k:
	ap = Fn20060(m, b, 99, l5, c, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto l
m:
	at = Fn20049(m, b, 140, l2, d, l5, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto n
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ax = 16
	*(*uint16)(unsafe.Add(a, uint32(aw+K*20-18))) = uint16(ax)
	goto p
}
func Fn20917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, c, b, E, F, G, H, I, q, J, K, L, N, O, h int32
	var k, P, Q, r, s, R, S, T, f, U, V, t, W, X, Y, Z int32
	var aa, e, i, ab, ac, u, v, ad, ae, af, ag, j, d, ah, ai, aj int32
	var ak, al, am, an, ao, ap, w, x, aq, ar, as, at, au, av, l, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, y, aI, aJ, aK, z, A, aL, aM, B, C, aN, g, D int64
	var aO, aP, n float64
	_, _, _, _ = an, ar, aA, aC
	o = 0
	p = m.G0
	c = p + -64
	m.G0 = c
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b&63)+uint32(_consts[95]))))
	switch E - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	case 4:
		goto q
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	al = Fn20372(m, l1, p+-56)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto r
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if ap != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = Fn19921(m, aq, 8539319, -1, x, -1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if au != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = av - 8
	D = *(*int64)(unsafe.Add(a, uint32(l)))
	if 2 <= uint64(D) {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, _consts[96]))
	if aw != 0 {
		goto t
	}
u:
	aE = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[aE].(func(*base.Module, int32))(m, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 26
b:
	m.G0 = c - -64
	return
p:
	t = 514
	if b&t != t {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if W != 1 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = b
	i = X
h:
	if e&2 == 0 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if ab != 1 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = e
	d = ac
c:
	if j&2048 == 0 {
		goto j
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if ah != 74 {
		goto j
	}
	if d == 0 {
		goto b
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	C = base.I64_extend_i32_u(d)
	if uint64(aM) <= uint64(B+C) {
		goto v
	}
	if d != 0 {
		goto w
	}
x:
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN + C
	goto b
n:
	q = 514
	if b&q != q {
		goto k
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if J != 1 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = b
	k = K
l:
	if h&2 == 0 {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if P != 1 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = Q
d:
	if f == 0 {
		goto b
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	A = base.I64_extend_i32_u(f)
	if uint64(aK) <= uint64(z+A) {
		goto y
	}
	if f != 0 {
		goto z
	}
A:
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aL + A
	goto b
o:
	if b&8 != 0 {
		goto B
	}
	if b&36 != 0 {
		goto C
	}
	if b&18 == 0 {
		n = float64(0)
		goto e
	}
	aP = Fn19869(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = aP
e:
	*(*float64)(unsafe.Add(a, uint32(c))) = n
	Fn20400(m, 100, l0, 8767486, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
q:
	aH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if !(uint64(aH) <= uint64(y+4)) {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(G+base.I32_wrap_i64(y)))) = 1819047278
		aI = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI + 4
		goto b
	}
	Fn20377(m, l0, 8710061, 4)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
B:
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = aO
	goto e
C:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = base.F64_convert_i64_s(aJ)
	goto e
k:
	if b&1 != 0 {
		h = b
		k = o
		goto l
	}
	L = Fn19870(m, l1, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	h = O
	k = L
	goto l
m:
	r = h & 65535
	if h&16 != 0 {
		goto D
	}
	if r&1 != 0 {
		goto b
	}
	S = Fn19987(m, l1, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
	goto d
D:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r&1024 == 0 {
		f = s
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = R + s
	goto d
y:
	Fn20377(m, l0, k, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
z:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, V+base.I32_wrap_i64(z), k, f)
	goto A
g:
	if b&1 != 0 {
		e = b
		i = o
		goto h
	}
	Y = Fn19870(m, l1, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	e = aa
	i = Y
	goto h
i:
	u = e & 65535
	if e&16 != 0 {
		goto E
	}
	if u&1 != 0 {
		j = e
		d = o
		goto c
	}
	ae = Fn19987(m, l1, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	j = ag
	d = ae
	goto c
E:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&1024 == 0 {
		j = e
		d = v
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = e
	d = ad + v
	goto c
j:
	Fn20406(m, l0, i, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
v:
	Fn20377(m, l0, i, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aj+base.I32_wrap_i64(B), i, d)
	goto x
r:
	an = Fn20401(m, p+-56, 0, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(l))) = D - 1
	goto f
t:
	ax = *(*int32)(unsafe.Add(a, _consts[98]))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 25702016
	aB = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = aB - ay
	aC = 25702052
	aD = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = aD - 1
	goto u
}
func Fn20965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, T, U, c int64
	var V, b, B, W, X, Y, d, r, Z, aa, C, i, ab, ac, ad, ae int32
	var j, k, D, E, af, ag, ah, ai, n, s, l, F, G, aj, ak, al int32
	var am, o, an, p, ao, ap, aq, t, ar, as, u, at, H, au, av, aw int32
	var ax, ay, az, aA, aB, f, aC, v, aD, aE, I, aF, J, g, K, L int32
	var N, aG, O, aH, P, aI, w, aJ, aK, Q, R, aL, q, x, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, e, aW, aX, S, y, aY, h, aZ int32
	var z float64
	_, _, _, _ = X, ae, aQ, aS
	A = 0
	V = m.G0
	b = V - 112
	m.G0 = b
	if l3 != 3 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if r&36 != 0 {
		goto p
	}
	if r&8 != 0 {
		goto q
	}
	if r&18 == 0 {
		c = A
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z == 0 {
		c = A
		goto b
	}
	aa = m.G0
	C = 16
	i = aa - C
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	ae = Fn20042(m, ab, i+8, ac, ad)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + C
	c = U
b:
	j = 0
	base.MemoryFill(m, b+44, j, int32(68))
	k = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if k == j {
		n = j
		goto e
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	E = 514
	if D&E != E {
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if af != 1 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = ag
e:
	s = base.I32_wrap_i64(c)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if l == 0 {
		o = j
		goto f
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	G = 514
	if F&G != G {
		goto i
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	if aj != 1 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = ak
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, s, b+60, b - -64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if p == 25 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		e = p
		goto j
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	if p == t {
		goto s
	}
	u = p
t:
	if u != 0 {
		f = u
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, s, b+40, b+36)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if H != 0 {
		f = H
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, av, aw, ax, ay, b+44, 14155)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = aA
k:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC == 0 {
		g = f
		goto g
	}
	if f != 0 {
		g = f
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		g = f
		goto g
	}
	aD = Fn27955(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	I = Fn19881(m, 8557544, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto u
	}
	J = 7
v:
	g = J
g:
	if g != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	N = K + L
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	O = aG - L
	if O < 0 {
		goto w
	}
	P = O
x:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	w = Fn19881(m, 8557544, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w != 0 {
		Q = w
		goto m
	}
	q = 7
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		e = q
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, _consts[96]))
	if aM != 0 {
		goto y
	}
z:
	aU = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[aU].(func(*base.Module, int32))(m, x)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = q
j:
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = e
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	if aX&1 == 0 {
		goto d
	}
	switch e - 100 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	if e == 516 {
		h = 9086583
		goto c
	}
	S = 8589549
	y = e & 255
	if 28 < uint32(y) {
		h = S
		goto c
	}
	if int32(1)<<(uint(y)%32)&21037060 != 0 {
		h = S
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[101])))
	h = aY
c:
	Fn19995(m, l2, h, -1, 1, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
d:
	m.G0 = b + 112
	return
o:
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = B
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = Fn19921(m, W, 9251370, -1, B, -1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto d
	}
a:
	return
p:
	T = *(*int64)(unsafe.Add(a, uint32(d)))
	c = T
	goto b
q:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(z, float64(-9.223372036854775e+18)) != 0 {
		goto C
	}
	if base.F64_gt(z, float64(9.223372036854775e+18)) != 0 {
		goto D
	}
	c = base.I64_trunc_sat_f64_s(z)
	goto b
C:
	c = int64(-9223372036854775807 - 1)
	goto b
D:
	c = 9223372036854775807
	goto b
h:
	if D&1 != 0 {
		n = 0
		goto e
	}
	ah = Fn19870(m, k, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = ah
	goto e
i:
	if F&1 != 0 {
		o = j
		goto f
	}
	al = Fn19870(m, l, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = al
	goto f
r:
	Fn19995(m, l2, 9355702, -1, 1, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
s:
	ar = Fn21180(m, l0, l1, s, b+68)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	u = ar
	goto t
u:
	J = 0
	goto v
m:
	R = -1
	Fn19995(m, l2, Q, R, 1, R)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = 0
	goto n
l:
	if g != 0 {
		q = g
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = aK
	goto m
w:
	aH = Fn27955(m, N)
	a = m.M
	P = aH
	goto x
y:
	aN = *(*int32)(unsafe.Add(a, _consts[98]))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 25702016
	aR = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = aR - aO
	aS = 25702052
	aT = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = aT - 1
	goto z
B:
	h = 8838729
	goto c
A:
	h = 8838418
	goto c
}
func Fn21101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cy, r, W, aJ, cz, cA, cB, cC, cD, aK, cE, aL, aM, aN, X, cF int32
	var cG, aO, cH, e, v, cI, cJ, cK, g, h, Y, aP, aQ, aR, Z, aS int32
	var w, aT, G, aU, aa, aV, aW, ab, H, aX, aY, aZ, a0, a1, a2, cL int32
	var a3, i, cM, I, cN, j, cO, cP, cQ, a4, a5, a6, ac, a7, cR, a8 int32
	var ad, cS, cT, cU, J, a9, ae, ba, bb, bc, cV, cW, af, ag, ah, bd int32
	var be, cX, x, cY, bf, bg, cZ, c, bh, ai, bi, bj, bk, k, aj, bl int32
	var bm, bn, ak, bo, y, bp, K, bq, al, br, bs, am, L, bt, bu, bv int32
	var bw, bx, c0, by, c1, N, d, bz, an, bA, bB, bC, l, ao, bD, bE int32
	var bF, ap, bG, z, bH, O, bI, aq, bJ, bK, ar, P, bL, bM, bN, bO int32
	var bP, bQ, c2, bR, n, c3, Q, R, bS, bT, c4, as, c5, b, s, A int32
	var u, c6, c7, bU, bV, c8, c9, da, B, t, bW, at, bX, db, dc, bY int32
	var dd, bZ, de, df, b0, C, b1, b2, au, b3, b4, f, dg, av, aw, dh int32
	var b5, di, dj, dk, ax, dl, dm, b6, b7, dn, ay, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, o, az, b8, b9, ca, aA, cb, D, cc, S, cd int32
	var aB, ce, cf, aC, T, cg, ch, ci, cj, ck, cl, dy, cm, p, dz, U int32
	var dA, q, dB, dC, dD, cn, co, cp, aD, cq, dE, cr, aE, dF, dG, dH int32
	var V, cs, aF, ct, cu, cv, dI, dJ, aG, aH, aI, cw, cx, dK, E int32
	var dL, dM, F int64
	_, _, _ = dc, ds, du
	cy = m.G0
	r = cy - 16
	m.G0 = r
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = 1
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cz == 0 {
		e = W
		v = aJ
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if W < cB {
		goto t
	}
	Fn21084(m, l0, l1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if cD != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aK == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cE == 0 {
		goto u
	}
	aL = aK
v:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aN = base.B2i32(aM < 5)
	X = 4
	if X < aM {
		e = X
		v = aN
		goto g
	}
	Fn21084(m, l0, l1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if cG != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aO == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cH != 0 {
		aL = aO
		goto v
	}
	e = X
	v = aN
g:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if e < cI {
		goto w
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cY&1 != 0 {
		goto m
	}
	if v == 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	b = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = b
	if b == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A == 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if c6 == 1 {
		goto z
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	B = u + (A ^ -1)
	t = da + B<<1
	if t <= 127 {
		goto A
	}
	if 16384 <= uint32(t) {
		goto B
	}
	if B != 0 {
		goto C
	}
D:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bZ = b + dd
	de = t & 127
	*(*uint8)(unsafe.Add(a, uint32(bZ)+1)) = uint8(de)
	df = int32(uint32(t)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(df)
	b0 = 2
E:
	C = u + b0 - 1
h:
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
y:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = b2
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b3 = 40
	b4 = b + b3
	f = s + b4
	*(*int32)(unsafe.Add(a, uint32(au))) = f
	dg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = dg - s - b3
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = av
	if s == b2 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if uint32(s) <= uint32(aw) {
		goto F
	}
	if aw != 0 {
		goto G
	}
	b5 = 64
H:
	F = base.I64_extend_i32_s(b5)
I:
	if uint64(F) < uint64(base.I64_extend_i32_u(s)) {
		F = F << 1
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	dj = Fn19861(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto e
	}
	if dj != 0 {
		goto o
	}
	ax = Fn19865(m, di, F)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto e
	}
	if ax == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = ax
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(F)
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	b6 = ax
	b7 = dm
J:
	if s != 0 {
		goto K
	}
L:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = dn + s
n:
	o = l1 + 88
	az = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= az {
		goto M
	}
	b8 = 255
	b9 = az & b8
	ca = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aA = ca & b8
	if 0 <= ca {
		goto N
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	D = (cb&127 | b9<<14) & 2080895
	if 0 <= cb {
		goto O
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	S = (aA<<14 | cc&127) & 2080895
	if 0 <= cc {
		goto P
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aB = cd | D<<14
	ce = base.I32_extend8_s(cd)
	if 0 <= ce {
		goto Q
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	aC = cf&255 | S<<14
	T = S | D<<7
	if 0 <= cf {
		goto R
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	ch = cg&255 | aB<<14
	if 0 <= cg {
		goto S
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ck = cj&255 | aC<<14
	cl = ch & 2080895
	if 0 <= cj {
		goto T
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	cm = 15
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(ck<<8&532709120|(dy|cl<<(uint(cm)%32))) | base.I64_extend_i32_u(int32(uint32(ce)>>3)&cm|T<<4)<<32
	p = 9
a:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_u(p)
U:
	if l2 != 0 {
		goto V
	}
W:
	dz = m.G0
	U = dz - 16
	m.G0 = U
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dA == 0 {
		goto X
	}
Y:
	m.G0 = U + 16
f:
	m.G0 = r + 16
	return
t:
	e = W
	v = 0
	goto g
e:
	return
u:
	e = 4
	v = aJ
	goto g
w:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	g = cK + e
	h = r + 8
	Y = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= Y {
		goto Z
	}
	aP = 255
	aQ = Y & aP
	aR = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	Z = aR & aP
	if 0 <= aR {
		goto aa
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	w = (aS&127 | aQ<<14) & 2080895
	if 0 <= aS {
		goto ab
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	G = (Z<<14 | aT&127) & 2080895
	if 0 <= aT {
		goto ac
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aa = aU | w<<14
	aV = base.I32_extend8_s(aU)
	if 0 <= aV {
		goto ad
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	ab = aW&255 | G<<14
	H = G | w<<7
	if 0 <= aW {
		goto ae
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	aY = aX&255 | aa<<14
	if 0 <= aX {
		goto af
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	a1 = a0&255 | ab<<14
	a2 = aY & 2080895
	if 0 <= a0 {
		goto ag
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	a3 = 15
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(a1<<8&532709120|(cL|a2<<(uint(a3)%32))) | base.I64_extend_i32_u(int32(uint32(aV)>>3)&a3|H<<4)<<32
	i = 9
b:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(i + e)
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	dM = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = dL + dM
	cM = m.G0
	I = cM - 16
	m.G0 = I
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if cN == 0 {
		goto ah
	}
ai:
	m.G0 = I + 16
	goto f
Z:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(Y) & 255
	i = 1
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aQ<<7&16256 | Z)
	i = 2
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(w | Z<<7&16256)
	i = 3
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(G | w<<7)
	i = 4
	goto b
ad:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aa|G<<7) | base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
	i = 5
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(ab|aa<<7&266354560) | base.I64_extend_i32_u(int32(uint32(H)>>18))<<32
	i = 6
	goto b
af:
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aY&-266354561|ab<<(uint(aZ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(H)>>11))<<32
	i = aZ
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(a1&-266354561|a2<<7) | base.I64_extend_i32_u(int32(uint32(H)>>4))<<32
	i = 8
	goto b
ah:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+68))
	if cP == 1 {
		goto aj
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	J = cU + j
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ae = a9 & 255
	if 0 <= a9 {
		goto ak
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(J)+1)))
	bb = ba & 255
	if 0 <= ba {
		goto al
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(J)+2)))
	if 0 <= bc {
		goto am
	}
	cV = Fn21085(m, J, I+8)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(I)+8))
	af = cV
	ag = cW & 2147483647
p:
	ah = ag
	bd = af + j
an:
	be = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(ah) >> (uint(be) % 32))
	cX = ah & be
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(cX)
	x = bd
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(x)
	goto ai
aj:
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if a4 < a6 {
		goto ao
	}
	ac = a6
ap:
	if ac <= j {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a7+j))))
	if cR != 0 {
		goto ar
	}
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(a8)
	ad = j + a8
	if ac <= ad {
		goto q
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ad+a7))))
	if cS != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	x = j + 2
	goto i
ao:
	ac = a4
	goto ap
aq:
	x = j
	goto i
ar:
	x = j
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	x = ad
	goto i
ak:
	ah = ae
	bd = j + 1
	goto an
al:
	af = 2
	ag = ae<<7&16256 | bb
	goto p
am:
	af = 3
	ag = bb<<7&16256 | ae<<14&2080768 | bc
	goto p
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto n
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ay != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto f
x:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	c = bg + cZ
	bh = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	ai = bh & 255
	if 0 <= bh {
		N = ai
		goto k
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	bj = bi & 255
	if 0 <= bi {
		goto au
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= bk {
		goto av
	}
	k = r + 8
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= aj {
		goto aw
	}
	bl = 255
	bm = aj & bl
	bn = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	ak = bn & bl
	if 0 <= bn {
		goto ax
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	y = (bo&127 | bm<<14) & 2080895
	if 0 <= bo {
		goto ay
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	K = (ak<<14 | bp&127) & 2080895
	if 0 <= bp {
		goto az
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	al = bq | y<<14
	br = base.I32_extend8_s(bq)
	if 0 <= br {
		goto aA
	}
	bs = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	am = bs&255 | K<<14
	L = K | y<<7
	if 0 <= bs {
		goto aB
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	bu = bt&255 | al<<14
	if 0 <= bt {
		goto aC
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	bw = bv&255 | am<<14
	bx = bu & 2080895
	if 0 <= bv {
		goto aD
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	by = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bw<<8&532709120|(c0|bx<<(uint(by)%32))) | base.I64_extend_i32_u(int32(uint32(br)>>3)&by|L<<4)<<32
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	N = c1 & 2147483647
k:
	if e != N {
		goto aE
	}
	bS = 0
	bT = e
aF:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(bT)
	Fn21103(m, l0, l1, bS)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto e
	}
	goto U
au:
	N = ai<<7&16256 | bj
	goto k
av:
	N = bj<<7&16256 | ai<<14&2080768 | bk
	goto k
aw:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aj) & 255
	goto c
ax:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bm<<7&16256 | ak)
	goto c
ay:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(y | ak<<7&16256)
	goto c
az:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(K | y<<7)
	goto c
aA:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(al|K<<7) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
	goto c
aB:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(am|al<<7&266354560) | base.I64_extend_i32_u(int32(uint32(L)>>18))<<32
	goto c
aC:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bu&-266354561|am<<7&266354560) | base.I64_extend_i32_u(int32(uint32(L)>>11))<<32
	goto c
aD:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bw&-266354561|bx<<7) | base.I64_extend_i32_u(int32(uint32(L)>>4))<<32
	goto c
aE:
	d = e + bg
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	an = bz & 255
	if 0 <= bz {
		Q = an
		R = 1
		goto l
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	bB = bA & 255
	if 0 <= bA {
		goto aG
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= bC {
		goto aH
	}
	l = r + 8
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= ao {
		goto aI
	}
	bD = 255
	bE = ao & bD
	bF = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	ap = bF & bD
	if 0 <= bF {
		goto aJ
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	z = (bG&127 | bE<<14) & 2080895
	if 0 <= bG {
		goto aK
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	O = (ap<<14 | bH&127) & 2080895
	if 0 <= bH {
		goto aL
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	aq = bI | z<<14
	bJ = base.I32_extend8_s(bI)
	if 0 <= bJ {
		goto aM
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	ar = bK&255 | O<<14
	P = O | z<<7
	if 0 <= bK {
		goto aN
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	bM = bL&255 | aq<<14
	if 0 <= bL {
		goto aO
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	bP = bO&255 | ar<<14
	bQ = bM & 2080895
	if 0 <= bO {
		goto aP
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bR = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bP<<8&532709120|(c2|bQ<<(uint(bR)%32))) | base.I64_extend_i32_u(int32(uint32(bJ)>>3)&bR|P<<4)<<32
	n = 9
d:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Q = c3 & 2147483647
	R = n
l:
	bS = Q
	bT = e + R
	goto aF
aG:
	Q = an<<7&16256 | bB
	R = 2
	goto l
aH:
	Q = bB<<7&16256 | an<<14&2080768 | bC
	R = 3
	goto l
aI:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ao) & 255
	n = 1
	goto d
aJ:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bE<<7&16256 | ap)
	n = 2
	goto d
aK:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(z | ap<<7&16256)
	n = 3
	goto d
aL:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(O | z<<7)
	n = 4
	goto d
aM:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aq|O<<7) | base.I64_extend_i32_u(int32(uint32(z)>>18))<<32
	n = 5
	goto d
aN:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(ar|aq<<7&266354560) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	n = 6
	goto d
aO:
	bN = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bM&-266354561|ar<<(uint(bN)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(P)>>11))<<32
	n = bN
	goto d
aP:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bP&-266354561|bQ<<7) | base.I64_extend_i32_u(int32(uint32(P)>>4))<<32
	n = 8
	goto d
z:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if c7 == 0 {
		C = u
		goto h
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(u+b))) = uint8(bU)
	bV = u + 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if c8 != bU {
		c9 = 0
		*(*uint8)(unsafe.Add(a, uint32(bV+b))) = uint8(c9)
		C = u + 2
		goto h
	}
	C = bV
	goto h
A:
	*(*uint8)(unsafe.Add(a, uint32(A+b))) = uint8(t)
	C = u
	goto h
B:
	if uint32(t) < 268435456 {
		goto aQ
	}
	bW = 5
aR:
	if uint32(t) < 2097152 {
		goto aS
	}
	at = bW
aT:
	if B != 0 {
		goto aU
	}
aV:
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = Fn20280(m, b+db, base.I64_extend_i32_u(t))
	a = m.M
	b0 = at
	goto E
aQ:
	bW = 4
	goto aR
aS:
	at = 3
	goto aT
aU:
	bX = A + b
	base.MemoryCopy(m, bX+at, bX+1, B)
	goto aV
C:
	bY = A + b
	base.MemoryCopy(m, bY+2, bY+1, B)
	goto D
F:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b6 = dh
	b7 = 0
	goto J
G:
	b5 = aw
	goto H
K:
	base.MemoryCopy(m, b6+b7, b4, s)
	goto L
as:
	do = *(*int32)(unsafe.Add(a, _consts[96]))
	if do != 0 {
		goto aW
	}
aX:
	dw = *(*int32)(unsafe.Add(a, _consts[97]))
	m.T0[dw].(func(*base.Module, int32))(m, ay)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto e
	}
	goto at
aW:
	dp = *(*int32)(unsafe.Add(a, _consts[98]))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto e
	}
	ds = 25702016
	dt = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = dt - dq
	du = 25702052
	dv = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = dv - 1
	goto aX
M:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(az) & 255
	p = 1
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(b9<<7&16256 | aA)
	p = 2
	goto a
O:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(D | aA<<7&16256)
	p = 3
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(S | D<<7)
	p = 4
	goto a
Q:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aB|S<<7) | base.I64_extend_i32_u(int32(uint32(D)>>18))<<32
	p = 5
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aC|aB<<7&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	p = 6
	goto a
S:
	ci = 7
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(ch&-266354561|aC<<(uint(ci)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>11))<<32
	p = ci
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(ck&-266354561|cl<<7) | base.I64_extend_i32_u(int32(uint32(T)>>4))<<32
	p = 8
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto W
X:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+68))
	if dC == 1 {
		goto aY
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	V = dH + q
	cs = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aF = cs & 255
	if 0 <= cs {
		goto aZ
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(V)+1)))
	cu = ct & 255
	if 0 <= ct {
		goto a0
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(V)+2)))
	if 0 <= cv {
		goto a1
	}
	dI = Fn21085(m, V, U+8)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aG = dI
	aH = dJ & 2147483647
r:
	aI = aH
	cw = aG + q
a2:
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(aI) >> (uint(cx) % 32))
	dK = aI & cx
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(dK)
	E = cw
j:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(E)
	goto Y
aY:
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(dD)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if cn < cp {
		goto a3
	}
	aD = cp
a4:
	if aD <= q {
		goto a5
	}
	cq = *(*int32)(unsafe.Add(a, uint32(co)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(cq+q))))
	if dE != 0 {
		goto a6
	}
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(cr)
	aE = q + cr
	if aD <= aE {
		goto s
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cq))))
	if dF != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	E = q + 2
	goto j
a3:
	aD = cn
	goto a4
a5:
	E = q
	goto j
a6:
	E = q
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	E = aE
	goto j
aZ:
	aI = aF
	cw = q + 1
	goto a2
a0:
	aG = 2
	aH = aF<<7&16256 | cu
	goto r
a1:
	aG = 3
	aH = cu<<7&16256 | aF<<14&2080768 | cv
	goto r
}
func Fn21746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var w, b, x, e, y, z, A, B, C, D, E, F, f, G, H, I int32
	var J, K, L, g, N, O, h, P, i, Q, R, S, T, U, j, V int32
	var k, W, X, l, Y, n, Z, o, aa, ab, ac, ad, ae, af, ag, p int32
	var ah, q, ai, r, aj, ak, al, am, an, ao, d int32
	var s, c, ap, t, u, v, aq, ar int64
	w = m.G0
	b = w - 144
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if x&8 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, _consts[102]))
	if A <= 0 {
		goto d
	}
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	Fn21459(m, l0, 9252438, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+752))
	if s == 0 {
		goto h
	}
	if l3 <= s {
		goto h
	}
	Fn21447(m, l0, 8935163, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 63
b:
	m.G0 = b + 144
	return d
k:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y <= 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[102]))
	if 0 < z {
		goto l
	}
	goto d
a:
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = l3
	c = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	if c != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	p = Fn21717(m, l0, l1, 8569078, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if q == 34 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ai&8 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if r != 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, _consts[102]))
	if al <= 0 {
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9052514
	am = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	Fn21459(m, l0, 9005384, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	ao = 34
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(ao)
p:
	d = 0
	goto b
m:
	if l3 == -1 {
		goto q
	}
	if c < 0 {
		goto r
	}
	if l3 < c {
		goto s
	}
	u = l3 - c
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = u
	v = u
t:
	if v != 0 {
		goto g
	}
	Fn21895(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if L&8 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g != 0 {
		goto u
	}
v:
	Fn21450(m, l0, 8935373, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if h == 0 {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if P&8 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if i != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, _consts[102]))
	if S <= 0 {
		goto e
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9063818
	T = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	Fn21459(m, l0, 9005384, b+80)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(j)
	d = j
	goto b
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if V&8 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto y
	}
z:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn21450(m, l0, 8885654, b - -64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	l = Fn21717(m, l0, l1, 8885911, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if n == 29 {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if Z&8 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o != 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, _consts[102]))
	if ac <= 0 {
		goto f
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9019667
	ad = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn21459(m, l0, 9005384, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	af = 29
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(af)
	goto p
C:
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = l3 + c
	goto g
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if F&8 == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if f != 0 {
		goto D
	}
E:
	Fn21450(m, l0, 9101231, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	v = ap
	goto t
D:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G <= 0 {
		goto g
	}
	goto E
r:
	t = 0 - c
	if t <= l3 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	Fn21447(m, l0, 9238712, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 36
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	Fn21447(m, l0, 9238712, b+112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 36
	goto b
u:
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if N <= 0 {
		goto i
	}
	goto v
w:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q <= 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[102]))
	if 0 < R {
		goto x
	}
	goto e
y:
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if W <= 0 {
		goto j
	}
	goto z
A:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aa <= 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[102]))
	if 0 < ab {
		goto B
	}
	goto f
n:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aj <= 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[102]))
	if 0 < ak {
		goto o
	}
	goto c
	goto c
}
func Fn21988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, g, al, am, v, w, j, x, y, k, an, z, ao, ap, aq, A int32
	var l, B, n, c, o, C, D, ar, E, as, at, au, av, p, aw, b int32
	var ax, ay, F, d, q, G, az, H, I, J, K, aA, L, N, O, r int32
	var P, aB, aC, Q, aD, h, aE, aF, aG, i, s, aH, aI, R, aJ, S int32
	var aK, T, U, V, t, e, aL, W, X, aM, aN, Y, aO, aP, Z, aQ int32
	var aR, aa, aS, ab, ac, u, ad, aT, ae, aU, af, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, ag, ah, a3, a4, f, ai, a5, aj, a6 int32
	ak = m.G0
	g = ak - 16
	m.G0 = g
	if l1 == 0 {
		goto i
	}
	al = 65
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(al)
	am = l2 & 3
	*(*uint8)(unsafe.Add(a, uint32(l1)+35)) = uint8(am)
	if l3 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
e:
	if l4 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if w == 0 {
		goto f
	}
	j = l1
j:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x != 0 {
		j = x + 28
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
f:
	if l2&1 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto d
	}
	k = y
k:
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if an != 1 {
		goto l
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	ap = ao | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(ap)
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1034)))
	if aq&8 == 0 {
		f = l1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		f = l1
		goto b
	}
	l = -1
	B = A
	n = -4
m:
	c = l + 1
	o = n + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if C != 0 {
		l = c
		B = C
		n = o
		goto m
	}
	if c == 0 {
		f = l1
		goto b
	}
	D = l + 2
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ar&8 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if E != 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, _consts[104]))
	if au <= 0 {
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	Fn21458(m, l0, 8543560, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	p = n + 8
	aw = *(*int32)(unsafe.Add(a, _consts[105]))
	b = m.T0[aw].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn21359(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ag = 0
	ah = l1
r:
	a3 = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[a3].(func(*base.Module, int32))(m, ah)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = ag
b:
	if l3 == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ai == 0 {
		goto g
	}
	Fn21359(m, ai)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
g:
	if l4 == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aj == 0 {
		goto h
	}
	Fn21359(m, aj)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
h:
	m.G0 = g + 16
	return f
i:
	f = 0
	goto b
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if z != 0 {
		k = z
		goto k
	}
	goto d
n:
	as = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if as <= 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, _consts[104]))
	if 0 < at {
		goto o
	}
	goto c
a:
	return 0
p:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	F = c & 3
	if 4 <= uint32(c) {
		goto s
	}
	N = 1
t:
	O = F
	r = N<<2 + b - 4
u:
	P = r + 4
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	*(*int32)(unsafe.Add(a, uint32(P))) = aC
	Q = O - 1
	if Q != 0 {
		O = Q
		r = P
		goto u
	}
v:
	aD = *(*int32)(unsafe.Add(a, _consts[105]))
	h = m.T0[aD].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if h != 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[aZ].(func(*base.Module, int32))(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto q
s:
	d = b
	q = 0
x:
	G = 4
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(az)+28))
	*(*int32)(unsafe.Add(a, uint32(d+G))) = H
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = J
	K = d + 16
	aA = *(*int32)(unsafe.Add(a, uint32(J)+28))
	*(*int32)(unsafe.Add(a, uint32(K))) = aA
	L = q + G
	if c&-4 != L {
		d = K
		q = L
		goto x
	}
	if F == 0 {
		goto v
	}
	N = q + 5
	goto t
w:
	aF = Fn21767(m, l0, h, p)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto y
	}
z:
	aX = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[aX].(func(*base.Module, int32))(m, h)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ag = l1
	ah = b
	goto r
y:
	i = o
	s = D
A:
	aH = *(*int32)(unsafe.Add(a, uint32(i+h)))
	aI = base.I32_rem_u_s(aH, s)
	R = b + aI<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = i + b
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ
	T = 1
	U = s - T
	if T < U {
		i = i - 4
		s = U
		goto A
	}
	V = c & 3
	if 4 <= uint32(c) {
		goto B
	}
	ac = 1
C:
	u = ac<<2 + b - 4
	ad = V
D:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = u + 4
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(aT)+28)) = aU
	af = ad - 1
	if af != 0 {
		u = ae
		ad = af
		goto D
	}
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b+o)))
	*(*int32)(unsafe.Add(a, uint32(aV)+28)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	goto z
B:
	t = 0
	e = b
F:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	W = 4
	X = e + W
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = e + 8
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = e + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(aP)+28)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = e + 16
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aR)+28)) = aS
	ab = t + W
	if c&-4 != ab {
		t = ab
		e = aa
		goto F
	}
	if V == 0 {
		goto E
	}
	ac = t + 5
	goto C
}
func Fn22241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aP, b, ac, aQ, f, ad, k, t, ae, u, af, v, F, ag, ah int32
	var ai, G, aj, l, n, g, H, w, ak, I, J, o, K, x, L, N int32
	var al, aR, aS, am, p, O, an, q, ao, P, ap, y, aT, aq, aU, h int32
	var ar, z, Q, R, as, at, au, av, A, S, r, T, aw, ax, U, B int32
	var V, ay, s, az, W, aA, X, aV, aW, c, d, i, C, Y, Z, D int32
	var aB, aC, aD, aX, j, aE, aF, aG, aH, aI, aJ, aK, E, aL, aM, aN int32
	var aO, aY, aZ, aa int32
	var ab int64
	e = 0
	aP = m.G0
	b = aP - 256
	m.G0 = b
	if l1 != 0 {
		goto m
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aQ)
	aa = e
c:
	m.G0 = b + 256
	return aa
a:
	L = 0
	N = base.B2i32(x != L) & K
	*(*uint8)(unsafe.Add(a, uint32(I-N))) = uint8(L)
	al = x - N
	if al == L {
		aa = e
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aR != 0 {
		goto n
	}
	if o != 0 {
		goto o
	}
	am = 32
p:
	if N != 0 {
		goto q
	}
	p = o
r:
	if p == 0 {
		goto d
	}
	if b != 0 {
		goto s
	}
t:
	aq = 0
	aU = m.G0
	h = aU - 32
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(h))) = ab
	ar = p >> 31
	z = p ^ ar - ar
	Q = aq
	R = h + 23
	as = 1
	at = aq
u:
	au = 0
	if base.B2i32(z == au)&base.B2i32(as <= Q) == au {
		goto v
	}
	r = R
	T = at
w:
	if 0 <= p {
		U = r
		B = T
		goto e
	}
	if uint32(r) <= uint32(h) {
		U = r
		B = T
		goto e
	}
	aw = 45
	ax = r - 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(aw)
	U = ax
	B = aw
e:
	V = b + 32
	if V != 0 {
		goto x
	}
y:
	aW = m.G0
	c = aW - 192
	m.G0 = c
	d = 0
	i = 9268655
z:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if C != 0 {
		goto A
	}
	aM = d
B:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+c))) = uint8(aN)
	if l0 == aN {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if aO == 0 {
		goto f
	}
	m.T0[aO].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
h:
	m.G0 = c + 192
d:
	aa = al
	goto c
C:
	f = l2
	ad = l1
	k = e
	t = ac
	ae = 1
	u = e
D:
	af = 255
	v = t & af
	F = base.B2i32(uint32(v) < 161) & base.B2i32(uint32((t-127)&af) < 162)
	if F == 0 {
		goto E
	}
	if ae == 0 {
		goto F
	}
	if k != 0 {
		goto G
	}
	aj = v
H:
	l = f
	n = aj
	g = u
	H = 1
i:
	w = ad + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ak == 0 {
		I = l
		J = w
		o = n
		K = F
		x = g
		goto a
	}
	if uint32(g) < 79 {
		f = l
		ad = w
		k = n
		t = ak
		ae = H
		u = g
		goto D
	}
	I = l
	J = w
	o = n
	K = F
	x = g
	goto a
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ac != 0 {
		goto C
	}
	I = l2
	J = l1
	o = e
	K = 1
	x = e
	goto a
E:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(t)
	ag = 1
	l = f + ag
	n = k
	g = u + ag
	H = 0
	goto i
F:
	ah = 32
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ah)
	if v == ah {
		goto I
	}
	ai = v
J:
	G = 1
	l = f + G
	n = ai
	g = u + G
	H = G
	goto i
I:
	ai = k
	goto J
G:
	aj = k
	goto H
n:
	Fn22167(m, l0, 8908671)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		goto d
	}
g:
	return 0
o:
	am = o
	goto p
q:
	p = am
	goto r
s:
	O = 0
	if l1 == O {
		y = O
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an == 0 {
		y = O
		goto b
	}
	q = 0
	ao = an
K:
	*(*uint8)(unsafe.Add(a, uint32(q+b))) = uint8(ao)
	P = q + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q+(l1+1)))))
	if ap == 0 {
		y = P
		goto b
	}
	if uint32(q) < 30 {
		q = P
		ao = ap
		goto K
	}
	y = P
b:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(y+b))) = uint8(aT)
	goto t
v:
	av = 1
	A = R - av
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(S)
	if uint32(h) < uint32(A) {
		z = int32(uint32(z) >> 4)
		Q = Q + av
		R = A
		as = 2
		at = S
		goto u
	}
	r = A
	T = S
	goto w
x:
	ay = 0
	if B == ay {
		X = ay
		goto j
	}
	s = 0
	az = B
L:
	*(*uint8)(unsafe.Add(a, uint32(s+V))) = uint8(az)
	W = s + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s+(U+1)))))
	if aA == 0 {
		X = W
		goto j
	}
	if uint32(s) < 30 {
		s = W
		az = aA
		goto L
	}
	X = W
j:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(X+V))) = uint8(aV)
	goto y
A:
	if b == 0 {
		Z = C
		goto k
	}
	if C != 64 {
		Z = C
		goto k
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if Y != 0 {
		goto M
	}
	Z = 64
k:
	aI = i
	aJ = Z
N:
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(aJ)
	aK = 1
	E = d + aK
	aL = aI + aK
O:
	if uint32(E) < 191 {
		d = E
		i = aL
		goto z
	}
	aM = E
	goto B
M:
	D = -1
	aB = b - 32
P:
	aC = D + 1
	aD = aB + 32
	if D == 8 {
		goto Q
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[108]))))
	if aX != Y {
		D = aC
		aB = aD
		goto P
	}
Q:
	if 7 < uint32(aC) {
		aI = i + 1
		aJ = Y
		goto N
	}
	j = 0
R:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j+aD))))
	if aE == 0 {
		goto l
	}
	if 31 < uint32(j) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(j+(d+c)))) = uint8(aE)
	aF = 191
	aG = j + 1
	if d+aG != aF {
		j = aG
		goto R
	}
	aH = aF
S:
	E = aH
	aL = i + 2
	goto O
T:
	aH = j + d
	goto S
l:
	goto T
f:
	Fn22168(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto g
	}
	goto h
	goto h
}
func Fn22278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, J, K, r, s, t, e, L, ax, N, O, u, v, l, ay int32
	var P, az, Q, aA, R, aB, S, w, T, U, x, y, V, aC, W, X int32
	var Y, z, A, B, C, n, aD, Z, aE, aa, aF, ab, aG, ac, ad, ae int32
	var c, g, af, aH, ag, h, aI, ah, ai, aJ, aj, aK, aL, aM, aN, aO int32
	var ak, D, i, j, aP, aQ, aR, aS, al, E, F, G, H, aT, am, aU int32
	var an, aV, ao, ap, aq, f, k, ar, aW, as, o, aX, at, au, aY, aZ int32
	var a0, a1, av, I, p, q, a2, a3, a4, aw int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	switch d - 3 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	if l4 <= 0 {
		goto a
	}
	if d <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	J = 3
	K = b & J
	r = l1
	s = l3
	t = l4
d:
	e = 0
e:
	L = 2
	ax = *(*int32)(unsafe.Add(a, uint32(l2+e<<(uint(L)%32))))
	N = *(*int32)(unsafe.Add(a, uint32(ax+s<<(uint(L)%32))))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(b-1) < uint32(J) {
		goto f
	}
	u = O
	v = 0
g:
	l = v + N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u+e))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ay)
	P = d + u
	az = int32(*(*uint8)(unsafe.Add(a, uint32(P+e))))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(az)
	Q = d + P
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Q+e))))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(aA)
	R = d + Q
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(R+e))))
	*(*uint8)(unsafe.Add(a, uint32(l)+3)) = uint8(aB)
	S = d + R
	w = v + 4
	if w != b&-4 {
		u = S
		v = w
		goto g
	}
	if K == 0 {
		goto h
	}
	T = S
	U = w
i:
	x = T + e
	y = U + N
	V = K
j:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aC)
	W = 1
	X = V - W
	if X != 0 {
		x = d + x
		y = y + W
		V = X
		goto j
	}
h:
	Y = e + 1
	if Y != d {
		e = Y
		goto e
	}
	z = 1
	if z < t {
		r = r + 4
		s = s + z
		t = t - z
		goto d
	}
a:
	return
k:
	E = l1
	F = l3
	G = l4
l:
	H = F << 2
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int32)(unsafe.Add(a, uint32(H+aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aU+H)))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	ao = *(*int32)(unsafe.Add(a, uint32(aV+H)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	aq = 0
	if b != 1 {
		goto m
	}
	p = ap
	q = aq
n:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(q+ao))) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	*(*uint8)(unsafe.Add(a, uint32(q+an))) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	*(*uint8)(unsafe.Add(a, uint32(q+am))) = uint8(a4)
o:
	aw = 1
	if 2 <= G {
		E = E + 4
		F = F + aw
		G = G - aw
		goto l
	}
	goto a
p:
	A = l1
	B = l3
	C = l4
q:
	n = B << 2
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(n+aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aE+n)))
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aF+n)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(aG+n)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = 0
	if b != 1 {
		goto r
	}
	i = ad
	j = ae
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j+ac))) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(j+ab))) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*uint8)(unsafe.Add(a, uint32(j+aa))) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	*(*uint8)(unsafe.Add(a, uint32(Z+j))) = uint8(aS)
t:
	al = 1
	if 2 <= C {
		A = A + 4
		B = B + al
		C = C - al
		goto q
	}
	goto a
b:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	goto k
c:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	goto p
f:
	T = O
	U = 0
	goto i
r:
	c = ad
	g = ae
u:
	af = g + ac
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aH)
	ag = g + ab
	h = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aI)
	ah = g + aa
	ai = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+ai))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aJ)
	aj = Z + g
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	*(*uint8)(unsafe.Add(a, uint32(af+h))) = uint8(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint8)(unsafe.Add(a, uint32(ag+h))) = uint8(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	*(*uint8)(unsafe.Add(a, uint32(ah+h))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint8)(unsafe.Add(a, uint32(aj+h))) = uint8(aO)
	ak = c + 8
	D = g + ai
	if b&-2 != D {
		c = ak
		g = D
		goto u
	}
	if b&1 == 0 {
		goto t
	}
	i = ak
	j = D
	goto s
m:
	f = ap
	k = aq
v:
	ar = k + ao
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(aW)
	as = k + an
	o = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(aX)
	at = k + am
	au = 2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f+au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint8)(unsafe.Add(a, uint32(ar+o))) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	*(*uint8)(unsafe.Add(a, uint32(as+o))) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint8)(unsafe.Add(a, uint32(at+o))) = uint8(a1)
	av = f + 6
	I = k + au
	if b&-2 != I {
		f = av
		k = I
		goto v
	}
	if b&1 == 0 {
		goto o
	}
	p = av
	q = I
	goto n
}
func Fn22332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, l, d, n, b, o, p, q, r, s, t, u, v, e, w, x int32
	var y, z, A, B, C, D, E, f, F, G, H, I, J, K, L, N int32
	var O, g, P, Q, R, S, T, U, V, W, X, h, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, i, ah, ai, aj, ak, al, am, an, ao, ap, j int32
	var aq, ar, as, at, au, av, aw, ax, ay, k, az, aA, aB, aC, aD, aE int32
	var aF, aG int32
	c = l1 << 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = c + l
	n = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	b = 2048
	*(*int32)(unsafe.Add(a, uint32(l2))) = n - b
	o = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o - b
	p = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p - b
	q = int32(*(*int16)(unsafe.Add(a, uint32(d)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = q - b
	r = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = r - b
	s = int32(*(*int16)(unsafe.Add(a, uint32(d)+10)))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = s - b
	t = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t - b
	u = int32(*(*int16)(unsafe.Add(a, uint32(d)+14)))
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = u - b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = v + c
	w = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = w - b
	x = int32(*(*int16)(unsafe.Add(a, uint32(e)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = x - b
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = y - b
	z = int32(*(*int16)(unsafe.Add(a, uint32(e)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = z - b
	A = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = A - b
	B = int32(*(*int16)(unsafe.Add(a, uint32(e)+10)))
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = B - b
	C = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = C - b
	D = int32(*(*int16)(unsafe.Add(a, uint32(e)+14)))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = D - b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = E + c
	F = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = F - b
	G = int32(*(*int16)(unsafe.Add(a, uint32(f)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = G - b
	H = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+72)) = H - b
	I = int32(*(*int16)(unsafe.Add(a, uint32(f)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = I - b
	J = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = J - b
	K = int32(*(*int16)(unsafe.Add(a, uint32(f)+10)))
	*(*int32)(unsafe.Add(a, uint32(l2)+84)) = K - b
	L = int32(*(*int16)(unsafe.Add(a, uint32(f)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+88)) = L - b
	N = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = N - b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = O + c
	P = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(l2)+96)) = P - b
	Q = int32(*(*int16)(unsafe.Add(a, uint32(g)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+100)) = Q - b
	R = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+104)) = R - b
	S = int32(*(*int16)(unsafe.Add(a, uint32(g)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+108)) = S - b
	T = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = T - b
	U = int32(*(*int16)(unsafe.Add(a, uint32(g)+10)))
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = U - b
	V = int32(*(*int16)(unsafe.Add(a, uint32(g)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+120)) = V - b
	W = int32(*(*int16)(unsafe.Add(a, uint32(g)+14)))
	*(*int32)(unsafe.Add(a, uint32(l2)+124)) = W - b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = X + c
	Y = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(l2)+128)) = Y - b
	Z = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = Z - b
	aa = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+136)) = aa - b
	ab = int32(*(*int16)(unsafe.Add(a, uint32(h)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = ab - b
	ac = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+144)) = ac - b
	ad = int32(*(*int16)(unsafe.Add(a, uint32(h)+10)))
	*(*int32)(unsafe.Add(a, uint32(l2)+148)) = ad - b
	ae = int32(*(*int16)(unsafe.Add(a, uint32(h)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+152)) = ae - b
	af = int32(*(*int16)(unsafe.Add(a, uint32(h)+14)))
	*(*int32)(unsafe.Add(a, uint32(l2)+156)) = af - b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = ag + c
	ah = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(l2)+160)) = ah - b
	ai = int32(*(*int16)(unsafe.Add(a, uint32(i)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = ai - b
	aj = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+168)) = aj - b
	ak = int32(*(*int16)(unsafe.Add(a, uint32(i)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+172)) = ak - b
	al = int32(*(*int16)(unsafe.Add(a, uint32(i)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = al - b
	am = int32(*(*int16)(unsafe.Add(a, uint32(i)+10)))
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = am - b
	an = int32(*(*int16)(unsafe.Add(a, uint32(i)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = an - b
	ao = int32(*(*int16)(unsafe.Add(a, uint32(i)+14)))
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = ao - b
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = ap + c
	aq = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(l2)+192)) = aq - b
	ar = int32(*(*int16)(unsafe.Add(a, uint32(j)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+196)) = ar - b
	as = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = as - b
	at = int32(*(*int16)(unsafe.Add(a, uint32(j)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+204)) = at - b
	au = int32(*(*int16)(unsafe.Add(a, uint32(j)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+208)) = au - b
	av = int32(*(*int16)(unsafe.Add(a, uint32(j)+10)))
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = av - b
	aw = int32(*(*int16)(unsafe.Add(a, uint32(j)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = aw - b
	ax = int32(*(*int16)(unsafe.Add(a, uint32(j)+14)))
	*(*int32)(unsafe.Add(a, uint32(l2)+220)) = ax - b
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = ay + c
	az = int32(*(*int16)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(l2)+224)) = az - b
	aA = int32(*(*int16)(unsafe.Add(a, uint32(k)+2)))
	*(*int32)(unsafe.Add(a, uint32(l2)+228)) = aA - b
	aB = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+232)) = aB - b
	aC = int32(*(*int16)(unsafe.Add(a, uint32(k)+6)))
	*(*int32)(unsafe.Add(a, uint32(l2)+236)) = aC - b
	aD = int32(*(*int16)(unsafe.Add(a, uint32(k)+8)))
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = aD - b
	aE = int32(*(*int16)(unsafe.Add(a, uint32(k)+10)))
	*(*int32)(unsafe.Add(a, uint32(l2)+244)) = aE - b
	aF = int32(*(*int16)(unsafe.Add(a, uint32(k)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+248)) = aF - b
	aG = int32(*(*int16)(unsafe.Add(a, uint32(k)+14)))
	*(*int32)(unsafe.Add(a, uint32(l2)+252)) = aG - b
	return
}
func Fn22342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, aJ, e, S, T, aK, U, aL, aM, c, s, V, f, C, p, g int32
	var l, t, u, v, q, W, X, Y, D, E, b, aN, aO, Z, d, aa int32
	var w, F, G, aP, aQ, aR, ab, aS, H, ac, aT, aU, aV, aW, I, aX int32
	var ad, h, J, x, ae, aY, af, aZ, a0, ag, K, i, ah, a1, a2, y int32
	var a3, a4, a5, ai, L, aj, a6, a7, ak, j, al, am, a8, r, an, n int32
	var ao, a9, ba, ap, bb, bc, N, aq, O, ar, bd, as, k, at, au, be int32
	var bf, P, av, aw, bg, bh, bi, bj, ax, bk, z, ay, Q, A, az, aA int32
	var aB, aC, aD, aE, aF, bl, B, o, R, bm, bn, aG, bo, bp, bq, br int32
	var aH, bs int32
	aI = m.G0
	m.G0 = aI - 32
	aJ = m.G0
	if aJ < 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	T = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if S < T {
		goto e
	}
	B = l0
	o = e
	R = e
f:
	bm = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bm + 1
	bn = *(*int32)(unsafe.Add(a, uint32(B)+244))
	if 2 <= bn {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)+248))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+240))
	if uint32(bo) < uint32(bp-1) {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = br
b:
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 0
	aH = 1
i:
	bs = m.G0
	m.G0 = bs + 32
	return aH
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	U = 1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = l0
	s = l1
	V = T
	f = e
	C = aM
	p = S
	g = e + 32
	l = aL - U
	t = aK - U
	u = e + 44
	v = l0 + 248
j:
	if uint32(C) <= uint32(l) {
		goto k
	}
	z = c
	ay = s
	Q = V
	A = f
	az = g
	aA = l
	aB = t
	aC = u
	aD = v
l:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aE
	aF = p + 1
	if aF < Q {
		c = z
		s = ay
		V = Q
		f = A
		C = aE
		p = aF
		g = az
		l = aA
		t = aB
		u = aC
		v = aD
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)+344))
	B = z
	o = bl
	R = A
	goto f
k:
	q = C
m:
	W = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if 0 < W {
		goto n
	}
o:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+364))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	if bi == 0 {
		goto p
	}
	ax = q + 1
	if uint32(ax) <= uint32(l) {
		q = ax
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	z = c
	ay = s
	Q = bk
	A = f
	az = g
	aA = l
	aB = t
	aC = u
	aD = v
	goto l
n:
	X = 0
	Y = W
	D = X
	E = X
q:
	b = *(*int32)(unsafe.Add(a, uint32(v+E<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 < aN {
		goto r
	}
	P = Y
	av = D
s:
	aw = E + 1
	if aw < P {
		Y = P
		D = av
		E = aw
		goto q
	}
	goto o
r:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(q) < uint32(l) {
		goto t
	}
	Z = 68
u:
	d = *(*int32)(unsafe.Add(a, uint32(b+Z)))
	aa = d << 2
	w = D
	F = 0
	G = p << 3
v:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(t) <= uint32(aP) {
		goto w
	}
x:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 2
	aS = *(*int32)(unsafe.Add(a, uint32(s+aR<<(uint(ab)%32))))
	H = w << (uint(ab) % 32)
	ac = g + H
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+360))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, c, b, aS, aT, G, aO*q, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I <= d {
		k = I
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac+aa)))
	ad = (I - d) << 7
	if ad != 0 {
		goto y
	}
z:
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h <= d {
		k = h
		goto a
	}
	J = (h - d) & 3
	if J != 0 {
		goto A
	}
	K = d
B:
	if 4294967292 < uint32(d-h) {
		k = h
		goto a
	}
	i = f + (H + K<<2)
	ah = K
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(i+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(y)
	a3 = *(*int32)(unsafe.Add(a, uint32(i+36)))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(y)
	a4 = *(*int32)(unsafe.Add(a, uint32(i+40)))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(y)
	a5 = *(*int32)(unsafe.Add(a, uint32(i+44)))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(y)
	ai = ah + 4
	if h != ai {
		i = i + 16
		ah = ai
		goto C
	}
	k = h
a:
	at = k + w
	au = F + 1
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au < be {
		w = at
		F = au
		G = G + 8
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+244))
	P = bf
	av = at
	goto s
t:
	Z = 52
	goto u
D:
	L = w << 2
	aj = g + L
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = a7 << 7
	if ak != 0 {
		goto E
	}
F:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j <= 0 {
		k = j
		goto a
	}
	al = j & 3
	am = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(aj-am)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	an = 0
	if uint32(am) <= uint32(j) {
		goto G
	}
	aq = an
H:
	O = g + (L + aq<<2)
	ar = al
I:
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(r)
	as = ar - 1
	if as != 0 {
		O = O + 4
		ar = as
		goto I
	}
	k = j
	goto a
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ <= p+F {
		goto D
	}
	goto x
c:
	return 0
y:
	base.MemoryFill(m, aX, int32(0), ad)
	goto z
A:
	x = H + (g + aa)
	ae = J
J:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	af = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(x-af)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(a0)
	ag = ae - 1
	if ag != 0 {
		x = x + af
		ae = ag
		goto J
	}
	K = J + d
	goto B
E:
	base.MemoryFill(m, a6, int32(0), ak)
	goto F
G:
	n = L + u
	ao = an
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(n-12)))
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(r)
	ba = *(*int32)(unsafe.Add(a, uint32(n-8)))
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(r)
	ap = 4
	bb = *(*int32)(unsafe.Add(a, uint32(n-ap)))
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(r)
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(r)
	N = ao + ap
	if j&2147483644 != N {
		n = n + 16
		ao = N
		goto K
	}
	if al == 0 {
		k = j
		goto a
	}
	aq = N
	goto H
p:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	aH = 0
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 1
	goto b
h:
	bq = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bq
	goto b
}
func Fn22346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, aJ, e, S, T, aK, U, aL, aM, c, s, V, f, C, p, g int32
	var l, t, u, v, q, W, X, Y, D, E, b, aN, aO, Z, d, aa int32
	var w, F, G, aP, aQ, aR, ab, aS, H, ac, aT, aU, aV, aW, I, aX int32
	var ad, h, J, x, ae, aY, af, aZ, a0, ag, K, i, ah, a1, a2, y int32
	var a3, a4, a5, ai, L, aj, a6, a7, ak, j, al, am, a8, r, an, n int32
	var ao, a9, ba, ap, bb, bc, N, aq, O, ar, bd, as, k, at, au, be int32
	var bf, P, av, aw, bg, bh, bi, bj, ax, bk, z, ay, Q, A, az, aA int32
	var aB, aC, aD, aE, aF, bl, B, o, R, bm, bn, aG, bo, bp, bq, br int32
	var aH, bs int32
	aI = m.G0
	m.G0 = aI - 32
	aJ = m.G0
	if aJ < 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	S = *(*int32)(unsafe.Add(a, uint32(e)+24))
	T = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if S < T {
		goto e
	}
	B = l0
	o = e
	R = e
f:
	bm = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bm + 1
	bn = *(*int32)(unsafe.Add(a, uint32(B)+244))
	if 2 <= bn {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)+248))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+240))
	if uint32(bo) < uint32(bp-1) {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = br
b:
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 0
	aH = 1
i:
	bs = m.G0
	m.G0 = bs + 32
	return aH
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	U = 1
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = l0
	s = l1
	V = T
	f = e
	C = aM
	p = S
	g = e + 32
	l = aL - U
	t = aK - U
	u = e + 44
	v = l0 + 248
j:
	if uint32(C) <= uint32(l) {
		goto k
	}
	z = c
	ay = s
	Q = V
	A = f
	az = g
	aA = l
	aB = t
	aC = u
	aD = v
l:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aE
	aF = p + 1
	if aF < Q {
		c = z
		s = ay
		V = Q
		f = A
		C = aE
		p = aF
		g = az
		l = aA
		t = aB
		u = aC
		v = aD
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)+344))
	B = z
	o = bl
	R = A
	goto f
k:
	q = C
m:
	W = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if 0 < W {
		goto n
	}
o:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+364))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	if bi == 0 {
		goto p
	}
	ax = q + 1
	if uint32(ax) <= uint32(l) {
		q = ax
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)+28))
	z = c
	ay = s
	Q = bk
	A = f
	az = g
	aA = l
	aB = t
	aC = u
	aD = v
	goto l
n:
	X = 0
	Y = W
	D = X
	E = X
q:
	b = *(*int32)(unsafe.Add(a, uint32(v+E<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 < aN {
		goto r
	}
	P = Y
	av = D
s:
	aw = E + 1
	if aw < P {
		Y = P
		D = av
		E = aw
		goto q
	}
	goto o
r:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(q) < uint32(l) {
		goto t
	}
	Z = 68
u:
	d = *(*int32)(unsafe.Add(a, uint32(b+Z)))
	aa = d << 2
	w = D
	F = 0
	G = p << 3
v:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(t) <= uint32(aP) {
		goto w
	}
x:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 2
	aS = *(*int32)(unsafe.Add(a, uint32(s+aR<<(uint(ab)%32))))
	H = w << (uint(ab) % 32)
	ac = g + H
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+360))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m.T0[aV].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, c, b, aS, aT, G, aO*q, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I <= d {
		k = I
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac+aa)))
	ad = (I - d) << 7
	if ad != 0 {
		goto y
	}
z:
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h <= d {
		k = h
		goto a
	}
	J = (h - d) & 3
	if J != 0 {
		goto A
	}
	K = d
B:
	if 4294967292 < uint32(d-h) {
		k = h
		goto a
	}
	i = f + (H + K<<2)
	ah = K
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(i+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(y)
	a3 = *(*int32)(unsafe.Add(a, uint32(i+36)))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(y)
	a4 = *(*int32)(unsafe.Add(a, uint32(i+40)))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(y)
	a5 = *(*int32)(unsafe.Add(a, uint32(i+44)))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(y)
	ai = ah + 4
	if h != ai {
		i = i + 16
		ah = ai
		goto C
	}
	k = h
a:
	at = k + w
	au = F + 1
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au < be {
		w = at
		F = au
		G = G + 8
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+244))
	P = bf
	av = at
	goto s
t:
	Z = 52
	goto u
D:
	L = w << 2
	aj = g + L
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = a7 << 7
	if ak != 0 {
		goto E
	}
F:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j <= 0 {
		k = j
		goto a
	}
	al = j & 3
	am = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(aj-am)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	an = 0
	if uint32(am) <= uint32(j) {
		goto G
	}
	aq = an
H:
	O = g + (L + aq<<2)
	ar = al
I:
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(r)
	as = ar - 1
	if as != 0 {
		O = O + 4
		ar = as
		goto I
	}
	k = j
	goto a
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ <= p+F {
		goto D
	}
	goto x
c:
	return 0
y:
	base.MemoryFill(m, aX, int32(0), ad)
	goto z
A:
	x = H + (g + aa)
	ae = J
J:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	af = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(x-af)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(a0)
	ag = ae - 1
	if ag != 0 {
		x = x + af
		ae = ag
		goto J
	}
	K = J + d
	goto B
E:
	base.MemoryFill(m, a6, int32(0), ak)
	goto F
G:
	n = L + u
	ao = an
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(n-12)))
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(r)
	ba = *(*int32)(unsafe.Add(a, uint32(n-8)))
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(r)
	ap = 4
	bb = *(*int32)(unsafe.Add(a, uint32(n-ap)))
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(r)
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(r)
	N = ao + ap
	if j&2147483644 != N {
		n = n + 16
		ao = N
		goto K
	}
	if al == 0 {
		k = j
		goto a
	}
	aq = N
	goto H
p:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	aH = 0
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 1
	goto b
h:
	bq = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = bq
	goto b
}
func Fn22464(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, ar, as, b, A, R, d, q, at, au, av, aw, ax, S, B, ay int32
	var T, az, aA, aB, aC, aD, U, C, V, W, X, aE, Y, Z, r, aa int32
	var ab, ac, s, aF, aG, e, aH, ad, ae, aI, af, aJ, aK, ag, f, D int32
	var E, g, F, t, h, u, G, aL, aM, aN, aO, aP, k, v, H, I int32
	var ah, J, aQ, w, K, L, N, x, y, l, n, o, ai, aj, O, aR int32
	var ak, aS, aT, i, al, p, am, c, an, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, j, ao, P, a6, a7, ap, a8, a9, ba, aq, bb int32
	var bc, bd, be, bf, bg, bh, z, bi int32
	Q = 0
	ar = m.G0
	m.G0 = ar - 32
	as = m.G0
	if as < Q {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	q = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if q == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+168))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ag = af + aJ
	f = q
	D = af
	E = A
	g = aK
	F = R
i:
	if uint32(D) < uint32(g) {
		goto j
	}
	ai = E
	aj = F
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if aR != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = f
	*(*int32)(unsafe.Add(a, uint32(O)+112)) = f
n:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	i = aS - g
	al = ai
	p = g
	am = aj
	c = aT
o:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	switch an - 224 {
	case 0:
		goto p
	default:
	case 14:
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 91
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bb)+28)) = i + p
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.T0[bd].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if 0 < i {
		goto r
	}
f:
	z = 1
d:
	bi = m.G0
	m.G0 = bi + 32
	return z
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if A == 0 {
		goto s
	}
	S = A
	B = R
t:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	T = S - 1
	if T != 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	U = aC
	C = aD
w:
	V = 1
	W = C + V
	X = U - V
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	Y = aE | ay<<8
	Z = 2
	r = Y - Z
	if uint32(Y) < uint32(Z) {
		i = r
		al = X
		p = Q
		am = W
		c = 0
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if aa == 254 {
		goto x
	}
	ab = d + aa<<2 - 796
y:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(r) < uint32(ac) {
		goto z
	}
	s = ac
A:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	e = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, s+20)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = e
	ae = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ae
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aI)
	ag = ae
	f = e
	D = 0
	E = X
	g = s
	F = W
	goto i
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = ax
	B = aw
	goto t
a:
	return 0
B:
	z = 0
	goto d
u:
	U = T
	C = B + 1
	goto w
v:
	z = 0
	goto d
x:
	ab = d + 96
	goto y
z:
	s = r
	goto A
j:
	t = ag
	h = D
	u = E
	G = F
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = h
	if u == 0 {
		goto D
	}
	k = u
	v = G
E:
	if uint32(g) <= uint32(h) {
		y = t
		l = h
		n = k
		o = v
		goto e
	}
	if k == 0 {
		y = t
		l = h
		n = k
		o = v
		goto e
	}
	H = k
	I = t
	ah = h
	J = v
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aQ)
	w = 1
	K = H - w
	L = I + w
	N = J + w
	x = ah + w
	if uint32(g) <= uint32(x) {
		y = L
		l = x
		n = K
		o = N
		goto e
	}
	if H != 1 {
		H = K
		I = L
		ah = x
		J = N
		goto F
	}
	y = L
	l = x
	n = K
	o = N
e:
	if uint32(l) < uint32(g) {
		t = y
		h = l
		u = n
		G = o
		goto C
	}
	ai = n
	aj = o
	goto k
D:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(b)))
		aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
		k = aP
		v = aO
		goto E
	}
	z = 0
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(O)+112)) = f
	*(*int32)(unsafe.Add(a, uint32(ak))) = f
	goto n
l:
	ak = *(*int32)(unsafe.Add(a, uint32(O)+112))
	if ak != 0 {
		goto G
	}
	goto m
q:
	if uint32(p) < 12 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aV != 65 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aW != 100 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aX != 111 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aY != 98 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ != 101 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 76
	P = 8
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = a4 | a5<<(uint(P)%32)
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = a2 | a3<<(uint(P)%32)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = a0 | a1<<(uint(P)%32)
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[a6].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+296)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 1
	goto c
p:
	Fn22463(m, l0, c, p, i)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = i + p
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = 78
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.T0[a9].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
r:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	m.T0[bg].(func(*base.Module, int32, int32))(m, l0, i)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn22481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, J, K, r, s, t, e, L, ax, N, O, u, v, l, ay int32
	var P, az, Q, aA, R, aB, S, w, T, U, x, y, V, aC, W, X int32
	var Y, z, A, B, C, n, aD, Z, aE, aa, aF, ab, aG, ac, ad, ae int32
	var c, g, af, aH, h, ag, aI, ah, ai, aJ, aj, aK, aL, aM, aN, aO int32
	var ak, D, i, j, aP, aQ, aR, aS, al, E, F, G, H, aT, am, aU int32
	var an, aV, ao, ap, aq, f, k, ar, aW, o, as, aX, at, au, aY, aZ int32
	var a0, a1, av, I, p, q, a2, a3, a4, aw int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch d - 3 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	if l4 <= 0 {
		goto a
	}
	if d <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	J = 3
	K = b & J
	r = l2
	s = l3
	t = l4
d:
	e = 0
e:
	L = 2
	ax = *(*int32)(unsafe.Add(a, uint32(l1+e<<(uint(L)%32))))
	N = *(*int32)(unsafe.Add(a, uint32(ax+r<<(uint(L)%32))))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(b-1) < uint32(J) {
		goto f
	}
	u = O
	v = 0
g:
	l = v + N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(ay)
	P = d + u
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	*(*uint8)(unsafe.Add(a, uint32(P+e))) = uint8(az)
	Q = d + P
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	*(*uint8)(unsafe.Add(a, uint32(Q+e))) = uint8(aA)
	R = d + Q
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	*(*uint8)(unsafe.Add(a, uint32(R+e))) = uint8(aB)
	S = d + R
	w = v + 4
	if w != b&-4 {
		u = S
		v = w
		goto g
	}
	if K == 0 {
		goto h
	}
	T = S
	U = w
i:
	x = T + e
	y = U + N
	V = K
j:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aC)
	W = 1
	X = V - W
	if X != 0 {
		x = d + x
		y = y + W
		V = X
		goto j
	}
h:
	Y = e + 1
	if Y != d {
		e = Y
		goto e
	}
	z = 1
	if z < t {
		r = r + z
		s = s + 4
		t = t - z
		goto d
	}
a:
	return
k:
	E = l2
	F = l3
	G = l4
l:
	H = E << 2
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(H+aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aU+H)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(aV+H)))
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = 0
	if b != 1 {
		goto m
	}
	p = ap
	q = aq
n:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q+ao))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+an))))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(q+am))))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(a4)
o:
	aw = 1
	if 2 <= G {
		E = E + aw
		F = F + 4
		G = G - aw
		goto l
	}
	goto a
p:
	A = l2
	B = l3
	C = l4
q:
	n = A << 2
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(n+aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aE+n)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aF+n)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(aG+n)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	ae = 0
	if b != 1 {
		goto r
	}
	i = ad
	j = ae
s:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j+ac))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+ab))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j+aa))))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Z+j))))
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(aS)
t:
	al = 1
	if 2 <= C {
		A = A + al
		B = B + 4
		C = C - al
		goto q
	}
	goto a
b:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	goto k
c:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	goto p
f:
	T = O
	U = 0
	goto i
r:
	c = ad
	g = ae
u:
	af = g + ac
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aH)
	h = 1
	ag = g + ab
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(aI)
	ah = 2
	ai = g + aa
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(c+ah))) = uint8(aJ)
	aj = Z + g
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(af+h))))
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ag+h))))
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(aM)
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ai+h))))
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aj+h))))
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(aO)
	ak = c + 8
	D = g + ah
	if b&-2 != D {
		c = ak
		g = D
		goto u
	}
	if b&1 == 0 {
		goto t
	}
	i = ak
	j = D
	goto s
m:
	f = ap
	k = aq
v:
	ar = k + ao
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aW)
	o = 1
	as = k + an
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(aX)
	at = 2
	au = k + am
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(f+at))) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar+o))))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(as+o))))
	*(*uint8)(unsafe.Add(a, uint32(f+4))) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(au+o))))
	*(*uint8)(unsafe.Add(a, uint32(f+5))) = uint8(a1)
	av = f + 6
	I = k + at
	if b&-2 != I {
		f = av
		k = I
		goto v
	}
	if b&1 == 0 {
		goto o
	}
	p = av
	q = I
	goto n
}
func Fn22558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, aA, c, b, o, w, U, x, V, d, W, g, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, y, z, j, A, aL, aM, aN, aO, aP, aQ int32
	var B, C, X, aR, aS, Y, Z, aT, aU, k, D, E, aa, ab, ac, ad int32
	var l, ae, F, G, H, af, ag, p, I, q, ah, aV, aW, ai, J, r int32
	var s, K, aj, L, ak, al, am, an, aX, aY, aZ, e, n, h, a0, a1 int32
	var a2, a3, ao, N, O, ap, aq, ar, as, t, P, u, a4, at, au, av int32
	var aw, ax, a5, a6, a7, Q, R, S, ay, T, v, az, a8, a9, ba, f int32
	i = 0
	aA = m.G0
	c = aA - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if i < o {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aU != 0 {
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	if l4 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 0 < ac {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	f = l4
a:
	m.G0 = c + 32
	return f
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	f = l4
	goto a
f:
	if o != 1 {
		goto j
	}
	z = i
k:
	j = 2
	A = b + 128 + z*12
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1+aL<<(uint(j)%32))))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM+l2<<(uint(j)%32)+aN<<(uint(j)%32))))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b+84+z<<(uint(j)%32)))) = aO + aP*l3<<(uint(j)%32)
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aQ == 0 {
		goto g
	}
	B = b + 136
	C = b + 84
	X = 0
m:
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = l4 << 2 * aS
	if Y != 0 {
		goto n
	}
o:
	Z = X + 1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z < aT {
		B = B + 12
		C = C + 4
		X = Z
		goto m
	}
	goto c
j:
	w = i
	U = i
	x = i
p:
	V = w + b
	d = 2
	W = l2 << (uint(d) % 32)
	g = x + b
	aB = *(*int32)(unsafe.Add(a, uint32(g+128)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1+aB<<(uint(d)%32))))
	aD = *(*int32)(unsafe.Add(a, uint32(g+132)))
	aE = *(*int32)(unsafe.Add(a, uint32(W+aC+aD<<(uint(d)%32))))
	aF = *(*int32)(unsafe.Add(a, uint32(g+136)))
	*(*int32)(unsafe.Add(a, uint32(V+84))) = aE + aF*l3<<(uint(d)%32)
	aG = *(*int32)(unsafe.Add(a, uint32(g+140)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1+aG<<(uint(d)%32))))
	aI = *(*int32)(unsafe.Add(a, uint32(g+144)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH+W+aI<<(uint(d)%32))))
	aK = *(*int32)(unsafe.Add(a, uint32(g+148)))
	*(*int32)(unsafe.Add(a, uint32(V+88))) = aJ + aK*l3<<(uint(d)%32)
	y = U + d
	if o&2147483646 != y {
		w = w + 8
		U = y
		x = x + 24
		goto p
	}
	if o&1 == 0 {
		goto l
	}
	z = y
	goto k
n:
	base.MemoryFill(m, aR, int32(0), Y)
	goto o
h:
	f = 0
	goto a
i:
	ad = E
	l = 0
	ae = D
	F = aa
	G = ac
	H = ab
	af = k
q:
	if 0 < G {
		goto r
	}
	Q = ad
	R = ae
	S = F
	ay = G
	T = H
	v = af
s:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	az = l + 1
	if az != l4 {
		ad = Q
		l = az
		ae = R
		F = S
		G = ay
		H = T
		af = v
		goto q
	}
	f = l4
	goto a
r:
	ag = 0
	p = F
	I = H
	q = b + 248
t:
	ah = *(*int32)(unsafe.Add(a, uint32(q-204)))
	if p <= 7 {
		goto u
	}
	r = p
	s = I
v:
	K = 8
	aj = *(*int32)(unsafe.Add(a, uint32(ah+int32(uint32(s)>>(uint(r-K)%32))&255<<2)+148))
	L = aj >> (uint(K) % 32)
	if K < L {
		ak = L
		al = r
		am = s
		goto d
	}
	e = aj & 255
	n = s
	h = r - L
w:
	switch e {
	case 0:
		t = h
		P = e
		u = n
		goto e
	default:
	case 16:
		goto x
	}
	if h < e {
		goto y
	}
	ao = h
	N = n
z:
	O = -1
	ap = O << (uint(e) % 32)
	aq = ao - e
	ar = int32(int64(ap)^int64(O)) & int32(uint32(N)>>(uint(aq)%32))
	as = 1
	t = aq
	P = int32(int64(ar)+int64(O<<(uint(e-as)%32)))>>31&int32(int64(ap)+int64(as)) + ar
	u = N
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	at = b + 84 + a4<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = P
	av = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = au + av
	aw = ag + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if aw < ax {
		ag = aw
		p = t
		I = u
		q = q + av
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = a7
	R = a6
	S = t
	ay = ax
	T = u
	v = a5
	goto s
d:
	an = Fn22554(m, c+12, am, al, ah, ak)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if an < 0 {
		goto A
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = an
	n = aY
	h = aZ
	goto w
u:
	aV = Fn22553(m, c+12, I, p, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J < 8 {
		ak = 1
		al = J
		am = ai
		goto d
	}
	r = J
	s = ai
	goto v
b:
	return 0
B:
	f = l
	goto a
A:
	f = l
	goto a
x:
	t = h
	P = 32768
	u = n
	goto e
y:
	a0 = Fn22553(m, c+12, n, h, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		a3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
		ao = a3
		N = a2
		goto z
	}
	f = l
	goto a
}
func Fn23030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, ae, af, ag, ah, ai, aj, e, f, w, i, ak, al, x, y int32
	var am, an, z, ao, ap, A, aq, ar, B, as, at, C, au, av, D, aw int32
	var ax, E, ay, F, az, G, aA, aB, aC, aD, H, j, g, aE, I, J int32
	var p, K, L, q, N, O, r, P, d, h, k, Q, R, S, s, T int32
	var U, t, l, V, u, n, o, v, W, X, Y, Z, aa, ab, ac, ad int32
	_, _, _, _, _, _, _, _, _, _ = ae, ag, ai, ak, am, ao, aq, as, au, aw
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1864)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1800)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1672)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1608)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1416)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1352)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1288)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1224)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1160)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1096)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1032)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+968)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+904)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+840)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+776)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+648)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+584)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+392)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+328)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+264)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+200)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+136)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(b)
	c = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+1860)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1796)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1732)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1668)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1604)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1476)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1348)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1284)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1220)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1156)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1092)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+900)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23891328
	ae = Fn25525(m, l0+1928)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn25525(m, l0+1964)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn25525(m, l0+2000)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2426)) = 0
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2364)) = uint16(e)
	f = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+2360)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2300)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2296)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2236)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2232)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2172)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2168)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2108)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2104)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+2044)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+2040)) = f
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = w
	*(*uint8)(unsafe.Add(a, uint32(l0)+2434)) = uint8(w)
	if l0 != l1 {
		goto e
	}
f:
	return l0
a:
	return 0
e:
	i = 4
g:
	ak = Fn26654(m, l0+i, l1+i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	x = i - -64
	if x != 1860 {
		i = x
		goto g
	}
	y = 2040
	am = Fn26654(m, l0+y, l1+y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = 2232
	ao = Fn26654(m, l0+z, l1+z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	A = 2104
	aq = Fn26654(m, l0+A, l1+A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = 2296
	as = Fn26654(m, l0+B, l1+B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = 2168
	au = Fn26654(m, l0+C, l1+C)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 2360
	aw = Fn26654(m, l0+D, l1+D)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = 1928
	Fn25530(m, l0+E, l1+E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = 1964
	Fn25530(m, l0+F, l1+F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 2000
	Fn25530(m, l0+G, l1+G)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2424)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+2424)) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+1924))
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+2036))
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = aD
	H = 2426
	j = l0 + H
	g = l1 + H
	if (g^j)&3 != 0 {
		goto h
	}
	if g&3 == 0 {
		d = g
		h = j
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(I)
	if I == 0 {
		goto b
	}
	aa = 2427
	J = l0 + aa
	p = l1 + aa
	if p&3 == 0 {
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K == 0 {
		goto b
	}
	ab = 2428
	L = l0 + ab
	q = l1 + ab
	if q&3 == 0 {
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
	if N == 0 {
		goto b
	}
	ac = 2429
	O = l0 + ac
	r = l1 + ac
	if r&3 == 0 {
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	if P == 0 {
		goto b
	}
	ad = 2430
	d = l1 + ad
	h = l0 + ad
c:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = -2139062144
	if (16843008-k|k)&Q != Q {
		u = d
		n = k
		o = h
		goto d
	}
	R = d
	S = k
	s = h
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	T = 4
	U = s + T
	t = R + T
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	V = -2139062144
	if (16843008-l|l)&V == V {
		R = t
		S = l
		s = U
		goto l
	}
	u = t
	n = l
	o = U
d:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(n)
	if n&255 == 0 {
		goto b
	}
	v = u + 1
	W = o
m:
	X = 1
	Y = W + X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	if Z != 0 {
		v = v + X
		W = Y
		goto m
	}
b:
	goto f
h:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = g
	n = aE
	o = j
	goto d
i:
	d = p
	h = J
	goto c
j:
	d = q
	h = L
	goto c
k:
	d = r
	h = O
	goto c
}
func Fn23552(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var p, J, K, L, N, O, P, Q, R, S, T, U, V, W, u, X int64
	var Y, q, e, Z, aa, ab int64
	var v, au, r float64
	var w, av, aw, f, ac, b, ax, ad, s, ae, ay, c, x, y, az, g int32
	var af, t, ag, aA, d, z, A, aB, h, ah, i, B, ai, aj, aC, aD int32
	var j, C, D, E, aE, k, l, ak, al, aF, aG, n, F, G, H, aH int32
	var o, aI, am, an, ao, ap, aq, ar, I, aJ, aK, as, at, aL, aM, aN int32
	p = 0
	v = float64(0)
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	}
	au = Fn23553(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto m
	}
	r = base.F64_abs(au)
e:
	return r
l:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	return base.F64_convert_i32_s(aM)
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	return base.F64_convert_i32_s(aL)
j:
	I = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	as = I - (aJ + aK)
	if I < as {
		goto n
	}
	at = I
o:
	return base.F64_convert_i32_u(at)
i:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am < an {
		goto p
	}
	ao = an
q:
	ap = 0 - (aI + ao)
	aq = 0
	if aq < ap {
		goto r
	}
	ar = aq
s:
	return base.F64_convert_i32_u(ar)
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	al = ak ^ -1
	if al < l {
		r = v
		goto e
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	n = al
	Y = p
	F = (ak + l ^ -1) << 2
t:
	G = n + (0 - l)
	if aG&1 != 0 {
		goto u
	}
	if 15 < uint32(G) {
		o = 0
		goto a
	}
	o = base.I32_wrap_i64(int64(uint64(X)>>(uint(base.I64_extend_i32_u(F))%64))) & 15
a:
	q = base.I64_extend8_s(base.I64_extend_i32_u(o)) + Y*10
	if l < n {
		goto v
	}
w:
	if q == 0 {
		r = v
		goto e
	}
	e = q
x:
	Z = 10
	aa = base.I64_div_u_s(e, Z)
	if e != aa*Z {
		ab = e
		goto y
	}
	if 9 < uint64(e) {
		e = aa
		goto x
	}
	ab = 0
y:
	return base.F64_convert_i64_u(ab)
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah < i {
		goto z
	}
	B = i
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aj = ai ^ -1
	if aj < B {
		r = v
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	j = aj
	W = p
	C = (i + ai ^ -1) << 2
B:
	D = j + (0 - i)
	if aD&1 != 0 {
		goto C
	}
	if 15 < uint32(D) {
		k = 0
		goto b
	}
	k = base.I32_wrap_i64(int64(uint64(V)>>(uint(base.I64_extend_i32_u(C))%64))) & 15
b:
	u = base.I64_extend8_s(base.I64_extend_i32_u(k)) + W*10
	if B < j {
		goto D
	}
E:
	return base.F64_convert_i64_u(u)
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = av + aw
	ac = 1
	b = w + f - ac
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ax&ac != 0 {
		goto F
	}
	if b < 0 {
		goto G
	}
	af = 17
	if uint32(af) <= uint32(b) {
		goto H
	}
	t = b
I:
	ag = 2
	P = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	d = t - f
	z = t<<(uint(ag)%32) - f<<(uint(ag)%32)
	Q = p
	R = base.I64_extend_i32_u(t) + 1
J:
	if aA&1 != 0 {
		goto K
	}
	if 15 < uint32(d) {
		h = 0
		goto c
	}
	h = base.I32_wrap_i64(int64(uint64(P)>>(uint(base.I64_extend_i32_u(z))%64))) & 15
c:
	S = base.I64_extend8_s(base.I64_extend_i32_u(h)) + Q*10
	T = R - 1
	if 0 < T {
		d = d - 1
		z = z - 4
		Q = S
		R = T
		goto J
	}
	U = S
L:
	return base.F64_convert_i64_s(U)
F:
	if b < 0 {
		goto M
	}
	ad = 17
	if uint32(ad) <= uint32(b) {
		goto N
	}
	s = b
O:
	ae = 2
	J = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	c = s - f
	x = s<<(uint(ae)%32) - f<<(uint(ae)%32)
	K = p
	L = base.I64_extend_i32_u(s) + 1
P:
	if ay&1 != 0 {
		goto Q
	}
	if 15 < uint32(c) {
		g = 0
		goto d
	}
	g = base.I32_wrap_i64(int64(uint64(J)>>(uint(base.I64_extend_i32_u(x))%64))) & 15
d:
	N = base.I64_extend8_s(base.I64_extend_i32_u(g)) + K*10
	O = L - 1
	if 0 < O {
		c = c - 1
		x = x - 4
		K = N
		L = O
		goto P
	}
	U = N
	goto L
M:
	return float64(0)
N:
	s = ad
	goto O
Q:
	y = 0
	if c < y {
		g = y
		goto d
	}
	if w <= c {
		g = y
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(J)))))
	g = az
	goto d
G:
	return float64(0)
H:
	t = af
	goto I
K:
	A = 0
	if d < A {
		h = A
		goto c
	}
	if w <= d {
		h = A
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(P)))))
	h = aB
	goto c
z:
	B = ah
	goto A
C:
	E = 0
	if D < E {
		k = E
		goto b
	}
	if aC <= D {
		k = E
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j+(base.I32_wrap_i64(V)-i)))))
	k = aE
	goto b
D:
	if uint64(u) < 1000000000000000001 {
		j = j - 1
		W = u
		C = C - 4
		goto B
	}
	goto E
u:
	H = 0
	if G < H {
		o = H
		goto a
	}
	if aF <= G {
		o = H
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n+(base.I32_wrap_i64(X)-l)))))
	o = aH
	goto a
v:
	if uint64(q) < 1000000000000000001 {
		n = n - 1
		Y = q
		F = F - 4
		goto t
	}
	goto w
p:
	ao = am
	goto q
r:
	ar = ap
	goto s
n:
	at = as
	goto o
m:
	return float64(0)
}
func Fn23577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, ad, bN, bO, ae, af, ag, ah, b, c, bP, ai, bQ, bR, bS, bT int32
	var bU, aj, ak, al, am, an, ao, bV, x, bW, ap, aq, ar, as, at, au int32
	var av, bX, y, bY, aw, bZ, z, b0, b1, ax, ay, b2, b3, az, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, aA, A, d, aB, aC, cs, aD, ct, aE, B int32
	var cu, C, aF, cv, aG, cw, e, aH, D, f, aI, aJ, cx, aK, cy, aL int32
	var E, cz, F, aM, cA, aN, cB, g, aO, aP, cC, cD, aQ, aR, G, h int32
	var aS, aT, cE, aU, cF, aV, H, cG, I, aW, cH, aX, cI, i, aY, J int32
	var j, aZ, a0, cJ, a1, cK, a2, K, cL, L, a3, cM, a4, cN, k, a5 int32
	var N, l, a6, a7, cO, a8, cP, a9, O, cQ, P, ba, cR, bb, cS, n int32
	var bc, bd, cT, cU, be, cV, cW, bf, bg, bh, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, bi, Q, o, bj, bk, c9, bl, da, bm, R int32
	var db, S, bn, dc, bo, dd, p, bp, T, q, bq, br, de, bs, df, bt int32
	var U, dg, V, bu, dh, bv, di, r, bw, W, s, bx, by, dj, bz, dk int32
	var bA, X, dl, Y, bB, dm, bC, dn, t, bD, Z, u, bE, bF, do, bG int32
	var dp, bH, aa, dq, ab, bI, dr, bJ, ds, v, dt, du, dv, dw, dx, dy int32
	var bK, bL, dz, dA, bM, dB, dC, dD, dE, dF, dG, w int32
	var dH, dI float64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (ac|ad)&1 != 0 {
		goto o
	}
	ae = base.B2i32(bN == bO)
p:
	if ae&1 == 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if (af|ag)&1 == 0 {
		goto r
	}
	if af&ag != 0 {
		goto k
	}
	return 0
o:
	ae = ac & ad
	goto p
q:
	return 0
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b0 != b1 {
		goto s
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if (ax|ay)&1 != 0 {
		goto t
	}
	az = base.B2i32(b2 == b3)
u:
	if az&1 == 0 {
		goto v
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if b4 != b5 {
		goto w
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if b6 != b7 {
		goto x
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+47)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if b8 != b9 {
		goto y
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if ca != cb {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cc != cd {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if ce != cf {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if cg != ch {
		goto C
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if ci != cj {
		goto D
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ck != cl {
		goto E
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if cm != cn {
		goto F
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if co != cp {
		goto G
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cq != cr {
		goto H
	}
	aA = 108
	A = l0 + aA
	d = l1 + aA
	aB = 0
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if aC&1 != 0 {
		goto I
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aD&1 != 0 {
		e = aB
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aE = base.I32_extend16_s(aC)
	if aE < 0 {
		goto J
	}
	B = aE >> 5
K:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = base.I32_extend16_s(aD)
	if C < 0 {
		goto L
	}
	aF = C >> 5
M:
	if B != aF {
		e = aB
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C&2 != 0 {
		goto N
	}
	aG = cv
O:
	cw = Fn26659(m, A, aG, B)
	a = m.M
	e = base.B2i32(cw != 0)
a:
	if e&1 == 0 {
		goto P
	}
	aH = 236
	D = l0 + aH
	f = l1 + aH
	aI = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	if aJ&1 != 0 {
		goto Q
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aK&1 != 0 {
		g = aI
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aL = base.I32_extend16_s(aJ)
	if aL < 0 {
		goto R
	}
	E = aL >> 5
S:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = base.I32_extend16_s(aK)
	if F < 0 {
		goto T
	}
	aM = F >> 5
U:
	if E != aM {
		g = aI
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if F&2 != 0 {
		goto V
	}
	aN = cA
W:
	cB = Fn26659(m, D, aN, E)
	a = m.M
	g = base.B2i32(cB != 0)
b:
	if g&1 == 0 {
		goto X
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+364)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+364)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if (aO|aP)&1 != 0 {
		goto Y
	}
	aQ = base.B2i32(cC == cD)
Z:
	if aQ&1 == 0 {
		goto aa
	}
	aR = 372
	G = l0 + aR
	h = l1 + aR
	aS = 0
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if aT&1 != 0 {
		goto ab
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if aU&1 != 0 {
		i = aS
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aV = base.I32_extend16_s(aT)
	if aV < 0 {
		goto ac
	}
	H = aV >> 5
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = base.I32_extend16_s(aU)
	if I < 0 {
		goto ae
	}
	aW = I >> 5
af:
	if H != aW {
		i = aS
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if I&2 != 0 {
		goto ag
	}
	aX = cH
ah:
	cI = Fn26659(m, G, aX, H)
	a = m.M
	i = base.B2i32(cI != 0)
c:
	if i&1 == 0 {
		goto ai
	}
	aY = 456
	J = l0 + aY
	j = l1 + aY
	aZ = 0
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if a0&1 != 0 {
		goto aj
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if a1&1 != 0 {
		k = aZ
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a2 = base.I32_extend16_s(a0)
	if a2 < 0 {
		goto ak
	}
	K = a2 >> 5
al:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = base.I32_extend16_s(a1)
	if L < 0 {
		goto am
	}
	a3 = L >> 5
an:
	if K != a3 {
		k = aZ
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if L&2 != 0 {
		goto ao
	}
	a4 = cM
ap:
	cN = Fn26659(m, J, a4, K)
	a = m.M
	k = base.B2i32(cN != 0)
d:
	if k&1 == 0 {
		goto aq
	}
	a5 = 584
	N = l0 + a5
	l = l1 + a5
	a6 = 0
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if a7&1 != 0 {
		goto ar
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if a8&1 != 0 {
		n = a6
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a9 = base.I32_extend16_s(a7)
	if a9 < 0 {
		goto as
	}
	O = a9 >> 5
at:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = base.I32_extend16_s(a8)
	if P < 0 {
		goto au
	}
	ba = P >> 5
av:
	if O != ba {
		n = a6
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if P&2 != 0 {
		goto aw
	}
	bb = cR
ax:
	cS = Fn26659(m, N, bb, O)
	a = m.M
	n = base.B2i32(cS != 0)
e:
	if n&1 == 0 {
		goto ay
	}
	dH = *(*float64)(unsafe.Add(a, uint32(l0)+712))
	dI = *(*float64)(unsafe.Add(a, uint32(l1)+712))
	if base.F64_ne(dH, dI) != 0 {
		goto az
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+720)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+720)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if (bc|bd)&1 != 0 {
		goto aA
	}
	be = base.B2i32(cT == cU)
aB:
	if be&1 == 0 {
		goto aC
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+728))
	if cV != cW {
		goto aD
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+732)))
	bh = l2 & base.B2i32(bf == bg)
	if l2 != 0 {
		w = bh
		goto f
	}
	if bf != bg {
		w = bh
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cX != cY {
		goto aE
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if cZ != c0 {
		goto aF
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c1 != c2 {
		goto aG
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if c3 != c4 {
		goto aH
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if c5 != c6 {
		goto aI
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if c7 != c8 {
		goto aJ
	}
	bi = 172
	Q = l0 + bi
	o = l1 + bi
	bj = 0
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if bk&1 != 0 {
		goto aK
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bl&1 != 0 {
		p = bj
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bm = base.I32_extend16_s(bk)
	if bm < 0 {
		goto aL
	}
	R = bm >> 5
aM:
	db = *(*int32)(unsafe.Add(a, uint32(o)+8))
	S = base.I32_extend16_s(bl)
	if S < 0 {
		goto aN
	}
	bn = S >> 5
aO:
	if R != bn {
		p = bj
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if S&2 != 0 {
		goto aP
	}
	bo = dc
aQ:
	dd = Fn26659(m, Q, bo, R)
	a = m.M
	p = base.B2i32(dd != 0)
g:
	if p&1 == 0 {
		goto aR
	}
	bp = 300
	T = l0 + bp
	q = l1 + bp
	bq = 0
	br = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if br&1 != 0 {
		goto aS
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if bs&1 != 0 {
		r = bq
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bt = base.I32_extend16_s(br)
	if bt < 0 {
		goto aT
	}
	U = bt >> 5
aU:
	dg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	V = base.I32_extend16_s(bs)
	if V < 0 {
		goto aV
	}
	bu = V >> 5
aW:
	if U != bu {
		r = bq
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if V&2 != 0 {
		goto aX
	}
	bv = dh
aY:
	di = Fn26659(m, T, bv, U)
	a = m.M
	r = base.B2i32(di != 0)
h:
	if r&1 == 0 {
		goto aZ
	}
	bw = 520
	W = l0 + bw
	s = l1 + bw
	bx = 0
	by = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	if by&1 != 0 {
		goto a0
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if bz&1 != 0 {
		t = bx
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bA = base.I32_extend16_s(by)
	if bA < 0 {
		goto a1
	}
	X = bA >> 5
a2:
	dl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Y = base.I32_extend16_s(bz)
	if Y < 0 {
		goto a3
	}
	bB = Y >> 5
a4:
	if X != bB {
		t = bx
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if Y&2 != 0 {
		goto a5
	}
	bC = dm
a6:
	dn = Fn26659(m, W, bC, X)
	a = m.M
	t = base.B2i32(dn != 0)
i:
	if t&1 == 0 {
		goto a7
	}
	bD = 648
	Z = l0 + bD
	u = l1 + bD
	bE = 0
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if bF&1 != 0 {
		goto a8
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if bG&1 != 0 {
		v = bE
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bH = base.I32_extend16_s(bF)
	if bH < 0 {
		goto a9
	}
	aa = bH >> 5
ba:
	dq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ab = base.I32_extend16_s(bG)
	if ab < 0 {
		goto bb
	}
	bI = ab >> 5
bc:
	if aa != bI {
		v = bE
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if ab&2 != 0 {
		goto bd
	}
	bJ = dr
be:
	ds = Fn26659(m, Z, bJ, aa)
	a = m.M
	v = base.B2i32(ds != 0)
j:
	if v&1 == 0 {
		goto bf
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if dt != du {
		goto bg
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+436)))
	if dv != dw {
		goto bh
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+437)))
	if dx != dy {
		goto bi
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+440)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if (bK|bL)&1 != 0 {
		goto bj
	}
	bM = base.B2i32(dz == dA)
bk:
	if bM&1 == 0 {
		goto bl
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+448)))
	if dB != dC {
		goto bm
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+449)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+449)))
	if dD != dE {
		w = 0
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	w = base.B2i32(dF == dG)
f:
	return w
r:
	ah = 12
	b = l0 + ah
	c = l1 + ah
	if b == c {
		goto bn
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP-ai)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS-ai)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bR != bU {
		goto bo
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj != 0 {
		goto bp
	}
	am = -1
	an = int32(*(*int8)(unsafe.Add(a, uint32(b)+10)))
	if an < 0 {
		x = am
		goto l
	}
	ao = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if ao < 0 {
		x = am
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[109])))
	x = bV + ao
l:
	bW = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[110])))
	ap = bW
bq:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq != 0 {
		goto br
	}
	at = -1
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	if au < 0 {
		y = at
		goto m
	}
	av = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if av < 0 {
		y = at
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[109])))
	y = bX + av
m:
	bY = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[110])))
	aw = bY
bs:
	bZ = Fn27948(m, ap, aw)
	a = m.M
	z = base.B2i32(bZ == 0)
n:
	if z != 0 {
		goto k
	}
	return 0
bn:
	z = 1
	goto n
bo:
	z = 0
	goto n
bp:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	if ak != 0 {
		goto bt
	}
	al = 9355702
bu:
	ap = al
	goto bq
bt:
	al = ak
	goto bu
br:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	if ar != 0 {
		goto bv
	}
	as = 9355702
bw:
	aw = as
	goto bs
bv:
	as = ar
	goto bw
s:
	return 0
t:
	az = ax & ay
	goto u
v:
	return 0
w:
	return 0
x:
	return 0
y:
	return 0
z:
	return 0
A:
	return 0
B:
	return 0
C:
	return 0
D:
	return 0
E:
	return 0
F:
	return 0
G:
	return 0
H:
	return 0
I:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	e = cs
	goto a
J:
	B = ct
	goto K
L:
	aF = cu
	goto M
N:
	aG = l1 + 114
	goto O
P:
	return 0
Q:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	g = cx
	goto b
R:
	E = cy
	goto S
T:
	aM = cz
	goto U
V:
	aN = l1 + 242
	goto W
X:
	return 0
Y:
	aQ = aO & aP
	goto Z
aa:
	return 0
ab:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	i = cE
	goto c
ac:
	H = cF
	goto ad
ae:
	aW = cG
	goto af
ag:
	aX = l1 + 378
	goto ah
ai:
	return 0
aj:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	k = cJ
	goto d
ak:
	K = cK
	goto al
am:
	a3 = cL
	goto an
ao:
	a4 = l1 + 462
	goto ap
aq:
	return 0
ar:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	n = cO
	goto e
as:
	O = cP
	goto at
au:
	ba = cQ
	goto av
aw:
	bb = l1 + 590
	goto ax
ay:
	return 0
az:
	return 0
aA:
	be = bc & bd
	goto aB
aC:
	return 0
aD:
	return 0
aE:
	return 0
aF:
	return 0
aG:
	return 0
aH:
	return 0
aI:
	return 0
aJ:
	return 0
aK:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	p = c9
	goto g
aL:
	R = da
	goto aM
aN:
	bn = db
	goto aO
aP:
	bo = l1 + 178
	goto aQ
aR:
	return 0
aS:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	r = de
	goto h
aT:
	U = df
	goto aU
aV:
	bu = dg
	goto aW
aX:
	bv = l1 + 306
	goto aY
aZ:
	return 0
a0:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	t = dj
	goto i
a1:
	X = dk
	goto a2
a3:
	bB = dl
	goto a4
a5:
	bC = l1 + 526
	goto a6
a7:
	return 0
a8:
	do = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	v = do
	goto j
a9:
	aa = dp
	goto ba
bb:
	bI = dq
	goto bc
bd:
	bJ = l1 + 654
	goto be
bf:
	return 0
bg:
	return 0
bh:
	return 0
bi:
	return 0
bj:
	bM = bK & bL
	goto bk
bl:
	return 0
bm:
	return 0
}
func Fn23588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aC, aD, c, d, l, Q, aE, R, n, q, S, T, aF, U, aG, aH int32
	var V, w, aI, W, x, aJ, aK, aL, aM, aN, aO, o, X, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, y, p, aY, b, aZ, a0, a1, z, a2, a3 int32
	var Y, r, a4, Z, f, a5, a6, s, a7, aa, t, a8, a9, ba, ab, ac int32
	var ad, bb, bc, bd, be, bf, ae, bg, bh, bi, bj, A, bk, bl, e, af int32
	var ag, bm, g, bn, bo, bp, ah, bq, br, bs, B, C, bt, h, bu, ai int32
	var D, u, E, aj, ak, al, F, am, G, H, bv, bw, an, bx, ao, ap int32
	var by, bz, bA, bB, bC, bD, bE, i, bF, bG, bH, aq, bI, bJ, bK, I int32
	var bL, J, bM, j, bN, ar, K, v, as, at, L, au, av, aw, N, ax int32
	var O, P, bO, bP, ay, bQ, az, aA, bR, bS, bT, bU, bV, bW, bX int32
	var aB, k int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aR, a6, bd, bk, br, bv, by, bA, bC, bJ, bO, bR, bT, bV
	aC = 0
	aD = m.G0
	c = aD - 272
	m.G0 = c
	d = c + 140
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 20
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aC)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if l < 0 {
		n = l
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if Q < l {
		n = l
		goto b
	}
	if Q <= 0 {
		n = l
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	R = aE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = R
	n = R
b:
	if l2 != 0 {
		goto i
	}
	q = 3
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if n != S {
		goto c
	}
	if S <= 0 {
		goto c
	}
	T = Fn25405(m, 464)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if T == 0 {
		goto k
	}
	U = Fn23629(m, T, l0, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = U
	V = U
l:
	w = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if w < aI {
		y = w
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+444))
	x = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if aJ == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, x, q, 5)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	o = aN
n:
	X = 0
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, d, X, X, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aT {
		y = w
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = aW
d:
	e = y
o:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if af&1 != 0 {
		goto p
	}
	ag = af & 30
q:
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(ag)
	if l1 != 0 {
		goto r
	}
	bE = m.G0
	i = bE - 16
	m.G0 = i
	bF = *(*int32)(unsafe.Add(a, uint32(d)+124))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bH != 0 {
		goto s
	}
	aq = c + 144
t:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bF<<1 + aq
	bI = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bJ = Fn26636(m, c+12, 0, i+12, bI)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bK
	m.G0 = i + 16
	I = c + 12
	bL = *(*int32)(unsafe.Add(a, uint32(d)+128))
	J = bL - e
	bM = m.G0
	j = bM - 16
	m.G0 = j
	bN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	K = base.I32_extend16_s(ar)
	if K < 0 {
		goto u
	}
	v = K >> 5
v:
	if e < v {
		goto w
	}
	as = v
x:
	at = 0
	if at <= e {
		goto y
	}
	L = at
z:
	if ar&17 == 0 {
		goto A
	}
B:
	O = -2
	P = c + 18
e:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P + L<<1
	bO = Fn26636(m, c+76, 0, j+12, O)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bP
	m.G0 = j + 16
	ay = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	az = int32(*(*int16)(unsafe.Add(a, uint32(c)+80)))
	if az < ay {
		goto C
	}
	aA = az >> 5
D:
	bR = Fn26686(m, l3, c+76, ay, aA)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn26647(m, c+76)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn26647(m, c+12)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
E:
	Fn23206(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.G0 = c + 272
	return
i:
	q = 0
	goto j
f:
	p = 0
	aY = m.G0
	b = aY - 464
	m.G0 = b
	aZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	a0 = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23908748
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 24307284
	Fn26629(m, b+36)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = z
	a3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(a3)
	Y = b + 200
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(Y))) = 23912496
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 23911232
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(a4)
	Z = 23909656
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Z
	f = b + 248
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(r)
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(f))) = 23910712
	a6 = Fn23708(m, b+332)
	a = m.M
	s = b + 344
	a7 = 17
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(a7)
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(s))) = 23903124
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+408)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+368)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 376
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	a8 = Fn23630(m, b, l0, t, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ba {
		A = p
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(ab)+256)) = 5
	*(*int32)(unsafe.Add(a, uint32(ab)+252)) = q
	ac = *(*int32)(unsafe.Add(a, uint32(b)+440))
	ad = 0
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ac, d, ad, ad, l4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bf {
		A = p
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+440))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = bi
g:
	bk = Fn23583(m, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.G0 = b + 464
	e = A
	goto o
c:
	if 0 <= n {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	V = aH
	goto l
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto f
m:
	aK = *(*int32)(unsafe.Add(a, uint32(x+q<<2)+108))
	o = aK
	goto n
p:
	ag = 2
	goto q
r:
	bm = m.G0
	g = bm - 16
	m.G0 = g
	bn = *(*int32)(unsafe.Add(a, uint32(d)+124))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bp != 0 {
		goto F
	}
	ah = c + 144
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bn<<1 + ah
	bq = *(*int32)(unsafe.Add(a, uint32(d)+128))
	br = Fn26636(m, c+12, 0, g+12, bq)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bs
	m.G0 = g + 16
	B = c + 12
	C = 0
	bt = m.G0
	h = bt - 16
	m.G0 = h
	bu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	D = base.I32_extend16_s(ai)
	if D < C {
		goto H
	}
	u = D >> 5
I:
	if C < u {
		goto J
	}
	E = u
K:
	if ai&17 == 0 {
		goto L
	}
M:
	G = -2
	H = c + 18
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H + E<<1
	bv = Fn26636(m, c+76, 0, h+12, G)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bw
	m.G0 = h + 16
	an = 0
	bx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(c)+80)))
	if ao < an {
		goto N
	}
	ap = ao >> 5
O:
	by = Fn26686(m, l3, c+76, an, ap)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn26647(m, c+76)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn26647(m, c+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto E
F:
	ah = bo
	goto G
H:
	u = bu
	goto I
J:
	E = C
	goto K
L:
	aj = u - E
	if e < aj {
		goto P
	}
	ak = aj
Q:
	al = 0
	if al <= e {
		goto R
	}
	F = al
S:
	if D&2 != 0 {
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if am != 0 {
		G = F
		H = am
		goto h
	}
	goto M
P:
	ak = e
	goto Q
R:
	F = ak
	goto S
T:
	G = F
	H = c + 18
	goto h
N:
	ap = bx
	goto O
s:
	aq = bG
	goto t
u:
	v = bN
	goto v
w:
	as = e
	goto x
y:
	L = as
	goto z
A:
	au = v - L
	if J < au {
		goto U
	}
	av = au
V:
	aw = 0
	if aw <= J {
		goto W
	}
	N = aw
X:
	if K&2 != 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if ax != 0 {
		O = N
		P = ax
		goto e
	}
	goto B
U:
	av = J
	goto V
W:
	N = av
	goto X
Y:
	O = N
	P = c + 18
	goto e
C:
	aA = bQ
	goto D
}
func Fn23651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, aH, b, T, d, c, aI, aJ, aK, aL, aM, aN, aO, U, V, aP int32
	var aQ, W, aR, aS, aT, aU, aV, aW, aX, aY, aZ, X, Y, a0, a1, a2 int32
	var a3, a4, a5, a6, Z, a7, a8, a9, ba, bb, bc, bd, be, aa, bf, u int32
	var o, v, w, bg, p, bh, x, bi, h, ab, y, ac, bj, z, q, A int32
	var ad, ae, af, f, bk, ag, B, bl, i, bm, C, D, ah, ai, E, aj int32
	var F, ak, al, am, an, ao, j, ap, aq, bn, bo, bp, bq, br, bs, bt int32
	var bu, G, r, H, I, bv, s, bw, J, bx, k, ar, K, as, by, L int32
	var t, N, at, au, av, g, bz, aw, O, bA, l, bB, P, Q, ax, ay int32
	var R, az, S, aA, aB, aC, aD, aE, n, aF, aG, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aJ, aL, aP, aR, aT, aV, aX, bn, br, bC, bG, bI, bK
	e = 0
	aH = m.G0
	b = aH - 464
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e
	T = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 17
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l0 + 73
	d = b + 344
	base.MemoryFill(m, d, e, int32(112))
	c = b + 232
	base.MemoryFill(m, c, int32(0), int32(112))
	Fn26806(m, d, 8544432, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn26792(m, d, 8998727, d, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn26792(m, d, 8525583, d, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aN <= 0 {
		goto g
	}
h:
	Fn26767(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn26767(m, d)
	a = m.M
	bN = m.ExcPending
	if bN == 0 {
		m.G0 = b + 464
		return l0
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch aO {
	case 0:
		U = 9355702
		goto d
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = Fn26792(m, d, V, c, b+228)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if W == 2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
l:
	aT = Fn26792(m, c, 8463221, c, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn26792(m, c, l2, c, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn26792(m, c, l3, c, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 24307284
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = Fn26782(m, c, X, b+100, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a1 <= 0 {
		goto m
	}
	Fn26629(m, b+164)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
n:
	a6 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Z = Fn26782(m, c, 1, b+36, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a8 <= 0 {
		goto o
	}
	Fn26629(m, b+100)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
p:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < bd {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23910252
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(be)
	aa = 8
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 24307284
	bO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	Fn26687(m, b+36, b+aa)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	u = int32(*(*int16)(unsafe.Add(a, uint32(b)+168)))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+40)))
	if o&1 != 0 {
		goto q
	}
	v = b + 164
	w = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u < w {
		goto r
	}
	p = u >> 5
s:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o&2 != 0 {
		goto t
	}
	x = bh
u:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o < 0 {
		goto v
	}
	h = o >> 5
w:
	ab = 0
	if ab < h {
		goto x
	}
	y = ab
y:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if ac&1 != 0 {
		j = 255
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	z = base.I32_extend16_s(ac)
	if z < 0 {
		goto z
	}
	q = z >> 5
A:
	if w < q {
		goto B
	}
	A = q
C:
	ad = q - A
	if p < ad {
		goto D
	}
	ae = ad
E:
	af = 0
	if af <= p {
		goto F
	}
	f = af
G:
	if x == 0 {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ag = h & (h >> 31) << 1
	B = x + ag
	if y < 0 {
		goto I
	}
	i = y
J:
	bm = base.B2i32(f < i)
	C = base.B2i32(i < f) - bm
	if f < i {
		goto K
	}
	D = i
L:
	if D <= 0 {
		j = C
		goto b
	}
	if z&2 != 0 {
		goto M
	}
	ah = bk
N:
	ai = A<<1 + ah
	if ai == B {
		j = C
		goto b
	}
	E = ai
	aj = D + 1
	F = B
O:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if ak == al {
		goto P
	}
	j = int32(uint32(ak-al)>>15) | 1
b:
	ap = base.I32_extend8_s(j)
Q:
	aq = ap
R:
	bn = Fn26647(m, b+36)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if aq == 0 {
		goto S
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bq)
	br = Fn25403(m, l0+8, b+164, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23910252
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 24307284
	bP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	Fn26687(m, b+36, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	G = int32(*(*int16)(unsafe.Add(a, uint32(b)+104)))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+40)))
	if r&1 != 0 {
		goto U
	}
	H = b + 100
	I = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G < I {
		goto V
	}
	s = G >> 5
W:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r&2 != 0 {
		goto X
	}
	J = bw
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r < 0 {
		goto Z
	}
	k = r >> 5
aa:
	ar = 0
	if ar < k {
		goto ab
	}
	K = ar
ac:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	if as&1 != 0 {
		n = 255
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)+8))
	L = base.I32_extend16_s(as)
	if L < 0 {
		goto ad
	}
	t = L >> 5
ae:
	if I < t {
		goto af
	}
	N = t
ag:
	at = t - N
	if s < at {
		goto ah
	}
	au = at
ai:
	av = 0
	if av <= s {
		goto aj
	}
	g = av
ak:
	if J == 0 {
		goto al
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aw = k & (k >> 31) << 1
	O = J + aw
	if K < 0 {
		goto am
	}
	l = K
an:
	bB = base.B2i32(g < l)
	P = base.B2i32(l < g) - bB
	if g < l {
		goto ao
	}
	Q = l
ap:
	if Q <= 0 {
		n = P
		goto c
	}
	if L&2 != 0 {
		goto aq
	}
	ax = bz
ar:
	ay = N<<1 + ax
	if ay == O {
		n = P
		goto c
	}
	R = ay
	az = Q + 1
	S = O
as:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if aA == aB {
		goto at
	}
	n = int32(uint32(aA-aB)>>15) | 1
c:
	aF = base.I32_extend8_s(n)
au:
	aG = aF
av:
	bC = Fn26647(m, b+36)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aG == 0 {
		goto aw
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bF)
	bG = Fn25403(m, l0 - -64, b+100, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
f:
	bI = Fn26647(m, b+100)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn26647(m, b+164)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto h
d:
	V = U
	goto e
i:
	U = l1 + 5
	goto d
j:
	V = l1 + 5
	goto e
k:
	aR = Fn26792(m, d, 8454269, c, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn26639(m, b+164, 1, b+36, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = Z
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn26639(m, b+100, 1, b+456, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	goto p
q:
	aq = (u ^ -1) & 1
	goto R
r:
	p = bg
	goto s
t:
	x = b + 42
	goto u
v:
	h = bi
	goto w
x:
	y = h
	goto y
z:
	q = bj
	goto A
B:
	A = w
	goto C
D:
	ae = p
	goto E
F:
	f = ae
	goto G
H:
	ap = base.I32_extend8_s(base.B2i32(f != 0))
	goto Q
I:
	bl = Fn26892(m, B+ag)
	a = m.M
	i = bl
	goto J
K:
	D = f
	goto L
M:
	ah = b + 170
	goto N
P:
	am = 2
	an = 1
	ao = aj - an
	if an < ao {
		E = E + am
		aj = ao
		F = F + am
		goto O
	}
	j = C
	goto b
S:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bp)
	goto T
U:
	aG = (G ^ -1) & 1
	goto av
V:
	s = bv
	goto W
X:
	J = b + 42
	goto Y
Z:
	k = bx
	goto aa
ab:
	K = k
	goto ac
ad:
	t = by
	goto ae
af:
	N = I
	goto ag
ah:
	au = s
	goto ai
aj:
	g = au
	goto ak
al:
	aF = base.I32_extend8_s(base.B2i32(g != 0))
	goto au
am:
	bA = Fn26892(m, O+aw)
	a = m.M
	l = bA
	goto an
ao:
	Q = g
	goto ap
aq:
	ax = b + 106
	goto ar
at:
	aC = 2
	aD = 1
	aE = az - aD
	if aD < aE {
		R = R + aC
		az = aE
		S = S + aC
		goto as
	}
	n = P
	goto c
aw:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bE)
	goto f
}
func Fn24078(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var d, X, b, Y, w, Z, aa, ab, x, ac, ad, ae, y, af, ag, ah int32
	var ai, aj, z, ak, al, am, an, A, ao, ap, aq, ar, o, B, as, e int32
	var f, j, p, k, g, at, C, q, au, av, D, l, E, aw, ax, F int32
	var ay, G, h, n, az, i, aA, H, r, aB, aC, I, J, K, aD, aE int32
	var L, aF, N, aG, O, s, aH, t, P, Q, aI, R, aJ, aK, S, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, T, a4, a5, a6, a7, U, a8, c int32
	var a9, ba, V, W float64
	var bb, bc, bd, be, bf, u, bg, bh, bi, bj, bk, v int64
	_, _ = a4, a6
	d = 0
	X = m.G0
	b = X - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if Y == 2 {
		goto d
	}
	w = l0 + 148
	Z = Fn26496(m, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	Fn24077(m, l0, b+140)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = x
	Fn26497(m, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = x
k:
	if 0 < y {
		c = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if af == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	a9 = *(*float64)(unsafe.Add(a, uint32(ag)+8))
	if base.F64_ne(l1, a9) != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Fn24917(m, l3, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 144
	return c
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if 0 < ad {
		c = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	y = ae
	goto k
a:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if o == 0 {
		c = d
		goto b
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	j = base.I32_extend16_s(as+(e+f)) - 1
	p = base.I32_extend16_s(j)
	if p < B {
		E = p
		goto l
	}
	k = j
	g = p
m:
	if base.I32_extend16_s(k) < f {
		goto n
	}
	q = base.I32_extend16_s(k - f)
	if q < e {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	D = av + base.I32_extend16_s(q-e)<<3
	be = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(D+4))))
	u = be<<32 | bf
g:
	V = base.F64_mul(base.F64_convert_i64_s(u), float64(1000))
	if base.F64_gt(l1, V) != 0 {
		goto h
	}
	if base.B2i32(l2 != 0)|base.F64_ne(l1, V) == 0 {
		goto h
	}
	l = base.I32_extend16_s(k - 1)
	if B <= l {
		k = l
		g = l
		goto m
	}
	E = l
l:
	if E == j {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Fn24917(m, l3, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = 1
	goto b
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ba = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	if base.F64_ge(l1, ba) == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		c = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	aq = m.T0[ap].(func(*base.Module, int32, float64, int32, int32) int32)(m, A, l1, l2, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = aq
	goto b
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if U == 0 {
		c = d
		goto b
	}
	Fn24917(m, l3, U)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = 1
	goto b
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F+g))))
	G = 2
	h = *(*int32)(unsafe.Add(a, uint32(o+ay<<(uint(G)%32))))
	n = g + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(F+n))))
	i = *(*int32)(unsafe.Add(a, uint32(o+az<<(uint(G)%32))))
	if base.I32_extend16_s(n) < f {
		goto q
	}
	r = base.I32_extend16_s(n - f)
	if r < e {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	I = aC + base.I32_extend16_s(r-e)<<3
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(I+4))))
	v = bj<<32 | bk
j:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(J)
	K = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	Fn24878(m, h, b+76)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn24878(m, i, b+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = base.F64_mul(base.F64_convert_i64_s(v), float64(1000))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if L&1 != 0 {
		goto s
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if N&1 != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = base.I32_extend16_s(L)
	if O < 0 {
		goto t
	}
	s = O >> 5
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = base.I32_extend16_s(N)
	if t < 0 {
		goto v
	}
	P = t >> 5
w:
	if s != P {
		goto c
	}
	Q = b + 76
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t&2 != 0 {
		goto x
	}
	R = aI
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if aK&2 != 0 {
		goto z
	}
	S = aJ
A:
	aL = Fn27942(m, S, R, s<<1)
	a = m.M
	if base.B2i32(aL == 0) == 0 {
		goto c
	}
B:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+68))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aM != aN {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if aO != aP {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+56))
	aS = m.T0[aR].(func(*base.Module, int32, float64, int32, int32) int32)(m, l0, W, 0, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	T = aS
C:
	a4 = Fn26647(m, b+12)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn26647(m, b+76)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c = T
	goto b
D:
	if g != j {
		goto p
	}
	goto i
h:
	goto D
n:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	C = at + g<<3
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(C+4))))
	u = bb<<32 | bc
	goto g
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(au+q<<2))))
	u = bd
	goto g
q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = aA + n<<16>>13
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(H+4))))
	v = bg<<32 | bh
	goto j
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(aB+r<<2))))
	v = bi
	goto j
c:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = W
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn24920(m, l3, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn24921(m, l3, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	T = 1
	goto C
s:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if aF&1 != 0 {
		goto B
	}
	goto c
t:
	s = aG
	goto u
v:
	P = aH
	goto w
x:
	R = b + 18
	goto y
z:
	S = b + 82
	goto A
}
func Fn24608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, D, b, E, g, F, s, G, H, I, o, J, K, j, L, e int32
	var h, f, l, t, N, O, u, q, v, P, w, x, y, Q, R, S int32
	var T, U, p, V, W, z, X, A, Y, c, Z, aa, B, ab, ac, C int32
	var ad, ae, af, ag, k, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax int32
	var i, d, n, ay, az int64
	_, _, _, _, _, _, _ = S, V, af, aq, as, au, aw
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	D = m.G0
	b = D - 784
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r < E {
		goto b
	}
	g = Fn25405(m, 92)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	s = 0
	base.MemoryFill(m, g, s, int32(92))
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	H = 65533
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(H)
	Fn26629(m, g+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	o = Fn23884(m, l1, l2+2426, 0, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < K {
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+496)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 281474976645120
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(L)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+488)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 23912296
	e = b + 504
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23908372
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = d
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+568)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(b)+580)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+656)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = 281474976645120
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+648)) = uint8(h)
	f = b + 664
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = d
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23908372
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = n
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+728)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(b)+740)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+772)) = n
	t = b + 376 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+780)) = uint8(l)
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 24307284
	if o != 0 {
		goto d
	}
	x = l
	y = r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn26687(m, b+36, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn23800(m, b+36, b+376, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn26647(m, b+36)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if U <= 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 23912296
	as = Fn23530(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn23530(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn26647(m, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = b + 784
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
d:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if O != 0 {
		goto h
	}
	w = l
i:
	x = w
	y = o
	goto e
h:
	u = l
	q = o + 2
j:
	v = u + 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if P != 0 {
		u = v
		q = q + 2
		goto j
	}
	w = v
	goto i
f:
	p = b + 364
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	V = 0
	W = int32(*(*uint16)(unsafe.Add(a, _consts[111])))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(W)
	z = int32(*(*uint16)(unsafe.Add(a, _consts[112])))
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(z)
	Fn23638(m, b+364, b+376, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Y
	az = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = az
	c = Fn23767(m, b+36)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 376
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 5
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	C = Fn22968(m, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn23770(m, c, ac, C, 1, 0, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn23435(m, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = Fn25405(m, 20)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if k != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	aq = Fn23789(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3
	*(*int32)(unsafe.Add(a, uint32(k))) = 23910656
	ai = Fn23772(m, c, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ai
	ak = Fn23772(m, c, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	am = Fn23772(m, c, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	ao = Fn23772(m, c, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	goto l
}
func Fn26966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, ah, b, j, c, I, v, J, ai, w, aj, K, L, N, ak, al int32
	var am, an, ao, ap, aq, k, ar, as, l, d, O, at, x, au, e, n int32
	var y, P, z, o, f, p, Q, q, av, A, g, aw, ax, ay, az, aA int32
	var aB, R, S, r, s, T, U, t, V, B, h, aC, aD, aE, W, aF int32
	var X, Y, aG, aH, aI, aJ, aK, Z, aL, aM, aN, C, aa, aO, i, ab int32
	var aP, aQ, aR, aS, aT, aU, ac, ad, aV, D, E, aW, ae, aX, aY, aZ int32
	var a0, a1, a2, a3, af, F, a4, a5, a6, a7, a8, G, a9, H, ag, ba int32
	var bb, bc, bd, be, bf int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ap, ar, aD, aG, aJ, aT, aY, a1, a5, a7, ba, bc, be
	u = 0
	ah = m.G0
	b = ah - 16
	m.G0 = b
	if l2 == u {
		goto n
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	I = c >> 5
	if c < 0 {
		goto p
	}
	v = I
q:
	if v <= 0 {
		goto f
	}
	if v != 1 {
		goto r
	}
	y = c
	P = I
	z = j
s:
	if base.I32_extend16_s(y) < 0 {
		goto t
	}
	o = P
u:
	if 2 <= o {
		goto v
	}
	V = o
	B = u
w:
	if V != 1 {
		i = B
		goto c
	}
	h = B
g:
	aC = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aC)
	aD = Fn26628(m, l0, b+6, 0, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	W = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if X < W {
		goto x
	}
	Y = X >> 5
y:
	aG = Fn26686(m, l0, l4, W, Y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(aI)
	aJ = Fn26628(m, l0, b+8, 0, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if Z&1 != 0 {
		goto z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	C = base.I32_extend16_s(Z)
	if C < 0 {
		goto A
	}
	aa = C >> 5
B:
	if aa == 0 {
		i = h
		goto c
	}
	aO = C & 30
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aO)
	i = h
c:
	if i <= 0 {
		goto f
	}
	ab = i + 1
C:
	aP = 92
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(aP)
	aQ = Fn26628(m, l0, b+10, 0, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aS)
	aT = Fn26628(m, aQ, b+12, 0, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ac = 1
	ad = ab - ac
	if uint32(ac) < uint32(ad) {
		ab = ad
		goto C
	}
f:
	if l1 == -1 {
		goto b
	}
	if l1 == 32 {
		goto D
	}
	if uint32(l1-32) < 95 {
		goto h
	}
	if l3 == 0 {
		goto h
	}
	Fn26962(m, l0, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if af < 0 {
		goto E
	}
	F = af >> 5
F:
	if F == 0 {
		goto G
	}
	if 0 < F {
		goto j
	}
H:
	if uint32(l1-127) < 4294967202 {
		goto d
	}
	if uint32(l1-48) < 10 {
		goto d
	}
	if uint32(l1-65) < 26 {
		goto d
	}
	if 25 < uint32(l1-97) {
		goto j
	}
d:
	G = 0
	if l1 < G {
		H = G
		goto k
	}
	if uint32(l1) <= 255 {
		goto I
	}
	if 27 < uint32(l1-8206) {
		H = G
		goto k
	}
	H = base.B2i32(uint32(l1-8232) < 4294967272)
k:
	ag = H
J:
	if ag == 0 {
		goto K
	}
j:
	ba = Fn26658(m, l4, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if l1 != 39 {
		goto b
	}
	bc = Fn26658(m, l4, 39)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
n:
	if uint32(l1-32) < 95 {
		goto i
	}
	if l3 == 0 {
		goto i
	}
	goto o
p:
	v = j
	goto q
r:
	J = l4 + 6
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if c&2 != 0 {
		goto L
	}
	w = ai
M:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aj != 39 {
		e = c
		n = j
		goto e
	}
	K = c
	L = w
	N = j
N:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if ak != 39 {
		e = K
		n = N
		goto e
	}
	al = 92
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(al)
	am = Fn26628(m, l0, b+2, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ao)
	ap = Fn26628(m, am, b+4, 0, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	k = 0
	ar = Fn26644(m, l4, k, 2, k, k, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if d < 0 {
		goto O
	}
	O = d >> 5
P:
	if O <= 1 {
		e = d
		n = l
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if d&2 != 0 {
		goto Q
	}
	x = at
R:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if au == 39 {
		K = d
		L = x
		N = l
		goto N
	}
	e = d
	n = l
e:
	y = e
	P = base.I32_extend16_s(e) >> 5
	z = n
	goto s
L:
	w = J
	goto M
a:
	return
O:
	O = l
	goto P
Q:
	x = J
	goto R
t:
	o = z
	goto u
v:
	f = y
	p = o
	Q = z
	q = u
S:
	av = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if f&2 != 0 {
		goto T
	}
	A = av
U:
	g = p - 2
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(A+g<<1))))
	if aw != 39 {
		h = q
		goto g
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(A+p<<1-2))))
	if ax != 39 {
		h = q
		goto g
	}
	if g != 0 {
		goto l
	}
	if f&1 == 0 {
		goto l
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if ay&1 != 0 {
		goto V
	}
W:
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	r = aB
	s = aA
m:
	T = q + 1
	U = base.I32_extend16_s(r)
	if U < 0 {
		goto X
	}
	t = U >> 5
Y:
	if 1 < t {
		f = r
		p = t
		Q = s
		q = T
		goto S
	}
	V = t
	B = T
	goto w
T:
	A = l4 + 6
	goto U
l:
	if uint32(p) <= 1025 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = g
	S = f | -32
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(S)
	r = S
	s = g
	goto m
V:
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(az)
	goto W
Z:
	R = f&31 | g<<5
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(R)
	r = R
	s = Q
	goto m
X:
	t = s
	goto Y
x:
	Y = aF
	goto y
z:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aL&1 != 0 {
		goto aa
	}
ab:
	i = h
	goto c
aa:
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aM)
	goto ab
A:
	aa = aN
	goto B
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if D < 0 {
		goto ac
	}
	E = D >> 5
ad:
	if E <= 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D&2 != 0 {
		goto ae
	}
	ae = aW
af:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1+ae-2))))
	if aX == 32 {
		goto b
	}
	aY = Fn26658(m, l0, 32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
ac:
	E = aV
	goto ad
ae:
	ae = l0 + 6
	goto af
h:
	a1 = Fn26658(m, l0, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
K:
	be = Fn26658(m, l0, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
E:
	F = a3
	goto F
G:
	if base.B2i32(l1 != 92)&base.B2i32(l1 != 39) != 0 {
		goto H
	}
	a4 = 92
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(a4)
	a5 = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn26658(m, l0, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
I:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[113]))))
	ag = int32(uint32(a9)>>2) & 1
	goto J
}
func Fn27414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var arw, b, Bc, cf, Bd, Be, sw, Bf, sx, Bg, Bh, Bi, Bj, sy, sz, Bk int32
	var cg, Bl, Bm, sA, Bn, sB, Bo, Bp, Bq, Br, sC, sD, Bs, Bt, Bu, Bv int32
	var ch, Bw, Bx, By, Bz, BA, sE, BB, BC, sF, BD, BE, BF, BG, BH, BI int32
	var sG, BJ, sH, sI, sJ, BK, ci, BL, BM, sK, BN, sL, BO, BP, BQ, BR int32
	var sM, sN, sO, BS, BT, cj, BU, BV, sP, BW, sQ, BX, BY, BZ, B0, sR int32
	var sS, B1, B2, B3, B4, ck, B5, B6, B7, B8, B9, sT, Ca, Cb, sU, Cc int32
	var Cd, Ce, Cf, Cg, Ch, sV, Ci, sW, Cj, Ck, Cl, Cm, cl, Cn, Co, Cp int32
	var Cq, Cr, sX, Cs, Ct, sY, Cu, Cv, Cw, Cx, Cy, Cz, sZ, CA, s0, CB int32
	var CC, CD, CE, cm, CF, CG, CH, CI, CJ, s1, CK, CL, s2, CM, CN, CO int32
	var CP, CQ, CR, s3, CS, s4, CT, CU, CV, CW, cn, CX, CY, CZ, C0, C1 int32
	var s5, C2, C3, s6, C4, C5, C6, C7, C8, C9, s7, Da, s8, s9, Db, Dc int32
	var co, Dd, De, ta, Df, tb, Dg, Dh, Di, Dj, tc, td, Dk, Dl, Dm, Dn int32
	var cp, Do, Dp, Dq, Dr, Ds, te, Dt, Du, tf, Dv, Dw, Dx, Dy, Dz, DA int32
	var tg, DB, th, DC, DD, DE, DF, cq, DG, DH, DI, DJ, DK, ti, DL, DM int32
	var tj, DN, DO, DP, DQ, DR, DS, tk, DT, tl, DU, DV, DW, DX, cr, DY int32
	var DZ, D0, D1, D2, tm, D3, D4, tn, D5, D6, D7, D8, D9, Ea, to, Eb int32
	var tp, Ec, Ed, Ee, Ef, cs, Eg, Eh, Ei, Ej, Ek, tq, El, Em, tr, En int32
	var Eo, Ep, Eq, Er, Es, ts, Et, tt, Eu, Ev, Ew, Ex, ct, Ey, Ez, EA int32
	var EB, EC, tu, ED, EE, tv, EF, EG, EH, EI, EJ, EK, tw, EL, tx, EM int32
	var EN, EO, EP, cu, EQ, ER, ES, ET, EU, ty, EV, EW, tz, EX, EY, EZ int32
	var E0, E1, E2, tA, E3, tB, E4, E5, E6, E7, cv, E8, E9, Fa, Fb, Fc int32
	var tC, Fd, Fe, tD, Ff, Fg, Fh, Fi, Fj, Fk, tE, Fl, tF, Fm, Fn, Fo int32
	var Fp, cw, Fq, Fr, Fs, Ft, Fu, tG, Fv, Fw, tH, Fx, Fy, Fz, FA, FB int32
	var FC, tI, FD, tJ, FE, FF, FG, FH, cx, FI, FJ, FK, FL, FM, tK, FN int32
	var FO, tL, FP, FQ, FR, FS, FT, FU, tM, FV, tN, tO, FW, cy, FX, FY int32
	var tP, FZ, tQ, F0, F1, F2, F3, tR, tS, F4, F5, F6, cz, F7, F8, F9 int32
	var Ga, Gb, tT, Gc, Gd, tU, Ge, Gf, Gg, Gh, Gi, Gj, tV, Gk, tW, Gl int32
	var Gm, Gn, cA, Go, Gp, Gq, Gr, Gs, tX, Gt, Gu, tY, Gv, Gw, Gx, Gy int32
	var Gz, GA, tZ, GB, t0, GC, GD, GE, cB, GF, GG, GH, GI, GJ, t1, GK int32
	var GL, t2, GM, GN, GO, GP, GQ, GR, t3, GS, t4, GT, GU, GV, cC, GW int32
	var GX, GY, GZ, G1, t5, G2, G3, t6, G4, G5, G6, G7, G8, G9, t7, Ha int32
	var t8, Hb, Hc, Hd, cD, He, Hf, Hg, Hh, Hi, t9, Hj, Hk, ua, Hl, Hm int32
	var Hn, Ho, Hp, Hq, ub, Hr, uc, Hs, Ht, Hu, cE, Hv, Hw, Hx, Hy, Hz int32
	var ud, HA, HB, ue, HC, HD, HE, HF, HG, HH, uf, HI, ug, HJ, HK, HL int32
	var cF, HM, HN, HO, HP, HQ, uh, HR, HS, ui, HT, HU, HV, HW, HX, HY int32
	var uj, HZ, uk, H0, H1, H2, cG, H3, H4, H5, H6, H7, ul, H8, H9, um int32
	var Ia, Ib, Ic, Id, Ie, If, un, Ig, uo, Ih, Ii, Ij, cH, Ik, Il, Im int32
	var In, Io, up, Ip, Iq, uq, Ir, Is, It, Iu, Iv, Iw, ur, Ix, us, Iy int32
	var Iz, IA, cI, IB, IC, ID, IE, IF, ut, IG, IH, uu, II, IJ, IK, IL int32
	var IM, IN, uv, IO, uw, IP, IQ, IR, cJ, IS, IT, IU, IV, IW, ux, IX int32
	var IY, uy, IZ, I0, I1, I2, I3, I4, uz, I5, uA, I6, I7, I8, cK, I9 int32
	var Ja, Jb, Jc, Jd, uB, Je, Jf, uC, Jg, Jh, Ji, Jj, Jk, Jl, uD, Jm int32
	var uE, Jn, Jo, Jp, cL, Jq, Jr, Js, Jt, Ju, uF, Jv, Jw, uG, Jx, Jy int32
	var Jz, JA, JB, JC, uH, JD, uI, JE, JF, JG, cM, JH, JI, JJ, JK, JL int32
	var uJ, JM, JN, uK, JO, JP, JQ, JR, JS, JT, uL, JU, uM, JV, JW, JX int32
	var cN, JY, JZ, J0, J1, J2, uN, J3, J4, uO, J5, J6, J7, J8, J9, Ka int32
	var uP, Kb, uQ, Kc, Kd, Ke, cO, Kf, Kg, Kh, Ki, Kj, uR, Kk, Kl, uS int32
	var Km, Kn, Ko, Kp, Kq, Kr, uT, Ks, uU, Kt, Ku, Kv, cP, Kw, Kx, Ky int32
	var Kz, KA, uV, KB, KC, uW, KD, KE, KF, KG, KH, KI, uX, KJ, uY, KK int32
	var KL, KM, cQ, KN, KO, KP, KQ, KR, uZ, KS, KT, u0, KU, KV, KW, KX int32
	var KY, KZ, u1, K0, u2, K1, K2, K3, cR, K4, K5, K6, K7, K8, u3, K9 int32
	var La, u4, Lb, Lc, Ld, Le, Lf, Lg, u5, Lh, u6, qA, Li, Lj, Lk, cS int32
	var Ll, Lm, Ln, Lo, Lp, u7, Lq, Lr, u8, Ls, Lt, Lu, Lv, Lw, Lx, u9 int32
	var Ly, va, Lz, LA, LB, LC, cT, LD, LE, LF, LG, LH, vb, LI, LJ, vc int32
	var LK, LL, LM, LN, LO, LP, vd, LQ, ve, LR, LS, LT, LU, cU, LV, LW int32
	var LX, LY, LZ, vf, L0, L1, vg, L2, L3, L4, L5, L6, L7, vh, L8, vi int32
	var L9, Ma, Mb, Mc, cV, Md, Me, Mf, Mg, Mh, vj, Mi, Mj, vk, Mk, Ml int32
	var Mm, Mn, Mo, Mp, vl, Mq, vm, Mr, Ms, Mt, Mu, cW, Mv, Mw, Mx, My int32
	var Mz, vn, MA, MB, vo, MC, MD, ME, MF, MG, MH, vp, MI, vq, MJ, MK int32
	var ML, MM, cX, MN, MO, MP, MQ, MR, vr, MS, MT, vs, MU, MV, MW, MX int32
	var MY, MZ, vt, M0, vu, M1, M2, M3, M4, cY, M5, M6, M7, M8, M9, vv int32
	var Na, Nb, vw, Nc, Nd, Ne, Nf, Ng, Nh, vx, Ni, vy, Nj, Nk, Nl, Nm int32
	var cZ, Nn, No, Np, Nq, Nr, vz, Ns, Nt, vA, Nu, Nv, Nw, Nx, Ny, Nz int32
	var vB, NA, vC, NB, NC, ND, NE, c0, NF, NG, NH, NI, NJ, vD, NK, NL int32
	var vE, NM, NN, NO, NP, NQ, NR, vF, NS, vG, NT, NU, NV, NW, c1, NX int32
	var NY, NZ, N0, N1, vH, N2, N3, vI, N4, N5, N6, N7, N8, N9, vJ, Oa int32
	var vK, vL, Ob, Oc, c2, Od, Oe, vM, Of, vN, Og, Oh, Oi, Oj, vO, vP int32
	var Ok, Ol, Om, On, Oo, c3, Op, Oq, Or, Os, Ot, vQ, Ou, Ov, vR, Ow int32
	var Ox, Oy, Oz, OA, OB, vS, OC, vT, OD, vU, OE, c4, OF, OG, vV, OH int32
	var vW, OI, OJ, OK, OL, vX, vY, OM, ON, OO, OP, c5, OQ, OR, OS, OT int32
	var OU, vZ, OV, OW, v0, OX, OY, OZ, O0, O1, O2, v1, O3, v2, O4, O5 int32
	var O6, O7, O8, O9, Pa, c6, Pb, Pc, Pd, Pe, Pf, v3, Pg, Ph, v4, Pi int32
	var Pj, Pk, Pl, Pm, Pn, v5, Po, v6, Pp, qB, Pq, Pr, Ps, c7, Pt, Pu int32
	var Pv, Pw, Px, v7, Py, Pz, v8, PA, PB, PC, PD, PE, PF, v9, PG, wa int32
	var PH, PI, PJ, PK, c8, PL, PM, PN, PO, PP, wb, PQ, PR, wc, PS, PT int32
	var PU, PV, PW, PX, wd, PY, we, PZ, P0, P1, P2, c9, P3, P4, P5, P6 int32
	var P7, wf, P8, P9, wg, Qa, Qb, Qc, Qd, Qe, Qf, wh, Qg, wi, Qh, Qi int32
	var Qj, Qk, da, Ql, Qm, Qn, Qo, Qp, wj, Qq, Qr, wk, Qs, Qt, Qu, Qv int32
	var Qw, Qx, wl, Qy, wm, Qz, QA, QB, QC, db, QD, QE, QF, QG, QH, wn int32
	var QI, QJ, wo, QK, QL, QM, QN, QO, QP, wp, QQ, wq int32
	var dc, wr, dd, iW, iX, c, e6, d, e7, qC, e, ws, qD, kQ, kR, wt int64
	var QR, e8, QS, e9, QT, kS, QU, kT, QV, QW, kU, arx, QX, wu, wv, QY int64
	var QZ, Q0, Q1, Q2, Q3, Q4, ary, Q5, Q6, kV, arz, Q7, Q8, arA, Q9, Ra int64
	var Rb, arB, Rc, Rd, Re, arC, arD, Rf, Rg, arE, Rh, Ri, arF, arG, de, ww int64
	var df, iY, iZ, f, fa, g, fb, qE, h, wx, qF, kW, kX, wy, Rj, fc int64
	var Rk, fd, Rl, kY, Rm, kZ, Rn, Ro, k0, arH, Rp, wz, wA, Rq, Rr, Rs int64
	var Rt, Ru, Rv, Rw, arI, Rx, Ry, k1, arJ, Rz, RA, arK, RB, RC, RD, arL int64
	var RE, RF, RG, arM, arN, RH, RI, arO, RJ, RK, arP, arQ, dg, wB, dh, i0 int64
	var i1, i, fe, j, ff, qG, k, wC, qH, k2, k3, wD, RL, fg, RM, fh int64
	var RN, k4, RO, k5, RP, RQ, k6, arR, RR, wE, wF, RS, RT, RU, RV, RW int64
	var RX, RY, arS, RZ, R0, k7, arT, R1, R2, arU, R3, R4, R5, arV, R6, R7 int64
	var R8, arW, arX, R9, Sa, arY, Sb, Sc, arZ, ar0, di, wG, dj, i2, i3, l int64
	var fi, n, fj, qI, o, wH, qJ, k8, k9, wI, Sd, fk, Se, fl, Sf, la int64
	var Sg, lb, Sh, Si, lc, ar1, Sj, wJ, wK, Sk, Sl, Sm, Sn, So, Sp, Sq int64
	var ar2, Sr, Ss, ld, ar3, St, Su, ar4, Sv, Sw, Sx, ar5, Sy, Sz, SA, ar6 int64
	var ar7, SB, SC, ar8, SD, SE, ar9, asa, dk, wL, dl, i4, i5, p, fm, q int64
	var fn, qK, r, wM, qL, le, lf, wN, SF, fo, SG, fp, SH, lg, SI, lh int64
	var SJ, SK, li, asb, SL, wO, wP, SM, SN, SO, SP, SQ, SR, SS, asc, ST int64
	var SU, lj, asd, SV, SW, ase, SX, SY, SZ, asf, S0, S1, S2, asg, ash, S3 int64
	var S4, asi, S5, S6, asj, ask, dm, wQ, dn, i6, i7, s, fq, t, fr, qM int64
	var u, wR, qN, lk, ll, wS, S7, fs, S8, ft, S9, lm, Ta, ln, Tb, Tc int64
	var lo, asl, Td, wT, wU, Te, Tf, Tg, Th, Ti, Tj, Tk, asm, Tl, Tm, lp int64
	var asn, Tn, To, aso, Tp, Tq, Tr, asp, Ts, Tt, Tu, asq, asr, Tv, Tw, ass int64
	var Tx, Ty, ast, asu, do, wV, dp, i8, i9, v, fu, w, fv, qO, x, wW int64
	var qP, lq, lr, wX, Tz, fw, TA, fx, TB, ls, TC, lt, TD, TE, lu, asv int64
	var TF, wY, wZ, TG, TH, TI, TJ, TK, TL, TM, asw, TN, TO, lv, asx, TP int64
	var TQ, asy, TR, TS, TT, asz, TU, TV, TW, asA, asB, TX, TY, asC, TZ, T0 int64
	var asD, asE, dq, w0, dr, ja, jb, y, fy, z, fz, qQ, A, w1, qR, lw int64
	var lx, w2, T1, fA, T2, fB, T3, ly, T4, lz, T5, T6, lA, asF, T7, w3 int64
	var w4, T8, T9, Ua, Ub, Uc, Ud, Ue, asG, Uf, Ug, lB, asH, Uh, Ui, asI int64
	var Uj, Uk, Ul, asJ, Um, Un, Uo, asK, asL, Up, Uq, asM, Ur, Us, asN, asO int64
	var ds, w5, dt, jc, jd, B, fC, C, fD, qS, D, w6, qT, lC, lD, w7 int64
	var Ut, fE, Uu, fF, Uv, lE, Uw, lF, Ux, Uy, lG, asP, Uz, w8, w9, UA int64
	var UB, UC, UD, UE, UF, UG, asQ, UH, UI, lH, asR, UJ, UK, asS, UL, UM int64
	var UN, asT, UO, UP, UQ, asU, asV, UR, US, asW, UT, UU, asX, asY, du, xa int64
	var dv, je, jf, E, fG, F, fH, qU, G, xb, qV, lI, lJ, xc, UV, fI int64
	var UW, fJ, UX, lK, UY, lL, UZ, U0, lM, asZ, U1, xd, xe, U2, U3, U4 int64
	var U5, U6, U7, U8, as0, U9, Va, lN, as1, Vb, Vc, as2, Vd, Ve, Vf, as3 int64
	var Vg, Vh, Vi, as4, as5, Vj, Vk, as6, Vl, Vm, as7, as8, dw, xf, dx, jg int64
	var jh, H, fK, I, fL, qW, J, xg, qX, lO, lP, xh, Vn, fM, Vo, fN int64
	var Vp, lQ, Vq, lR, Vr, Vs, lS, as9, Vt, xi, xj, Vu, Vv, Vw, Vx, Vy int64
	var Vz, VA, ata, VB, VC, lT, atb, VD, VE, atc, VF, VG, VH, atd, VI, VJ int64
	var VK, ate, atf, VL, VM, atg, VN, VO, ath, ati, dy, xk, dz, ji, jj, K int64
	var fO, L, fP, qY, N, xl, qZ, lU, lV, xm, VP, fQ, VQ, fR, VR, lW int64
	var VS, lX, VT, VU, lY, atj, VV, xn, xo, VW, VX, VY, VZ, V0, V1, V2 int64
	var atk, V3, V4, lZ, atl, V5, V6, atm, V7, V8, V9, atn, Wa, Wb, Wc, ato int64
	var atp, Wd, We, atq, Wf, Wg, atr, ats, dA, xp, dB, jk, jl, O, fS, P int64
	var fT, q0, Q, xq, q1, l2, l3, xr, Wh, fU, Wi, fV, Wj, l4, Wk, l5 int64
	var Wl, Wm, l6, att, Wn, xs, xt, Wo, Wp, Wq, Wr, Ws, Wt, Wu, atu, Wv int64
	var Ww, l7, atv, Wx, Wy, atw, Wz, WA, WB, atx, WC, WD, WE, aty, atz, WF int64
	var WG, atA, WH, WI, atB, atC, dC, xu, dD, jm, jn, R, fW, S, fX, q2 int64
	var T, xv, q3, l8, l9, xw, WJ, fY, WK, fZ, WL, ma, WM, mb, WN, WO int64
	var mc, atD, WP, xx, xy, WQ, WR, WS, WT, WU, WV, WW, atE, WX, WY, md int64
	var atF, WZ, W0, atG, W1, W2, W3, atH, W4, W5, W6, atI, atJ, W7, W8, atK int64
	var W9, Xa, atL, atM, dE, xz, dF, jo, jp, U, f0, V, f1, q4, W, xA int64
	var q5, me, mf, xB, Xb, f2, Xc, f3, Xd, mg, Xe, mh, Xf, Xg, mi, atN int64
	var Xh, xC, xD, Xi, Xj, Xk, Xl, Xm, Xn, Xo, atO, Xp, Xq, mj, atP, Xr int64
	var Xs, atQ, Xt, Xu, Xv, atR, Xw, Xx, Xy, atS, atT, Xz, XA, atU, XB, XC int64
	var atV, atW, dG, xE, dH, jq, jr, X, f4, Y, f5, q6, Z, xF, q7, mk int64
	var ml, xG, XD, f6, XE, f7, XF, mm, XG, mn, XH, XI, mo, atX, XJ, xH int64
	var xI, XK, XL, XM, XN, XO, XP, XQ, atY, XR, XS, mp, atZ, XT, XU, at0 int64
	var XV, XW, XX, at1, XY, XZ, X0, at2, at3, X1, X2, at4, X3, X4, at5, at6 int64
	var dI, xJ, dJ, js, jt, aa, f8, ab, f9, q8, ac, xK, q9, mq, mr, xL int64
	var X5, ga, X6, gb, X7, ms, X8, mt, X9, Ya, mu, at7, Yb, xM, xN, Yc int64
	var Yd, Ye, Yf, Yg, Yh, Yi, at8, Yj, Yk, mv, at9, Yl, Ym, aua, Yn, Yo int64
	var Yp, aub, Yq, Yr, Ys, auc, aud, Yt, Yu, aue, Yv, Yw, auf, aug, dK, xO int64
	var dL, ju, jv, ad, gc, ae, gd, ra, af, xP, rb, mw, mx, xQ, Yx, ge int64
	var Yy, gf, Yz, my, YA, mz, YB, YC, mA, auh, YD, xR, xS, YE, YF, YG int64
	var YH, YI, YJ, YK, aui, YL, YM, mB, auj, YN, YO, auk, YP, YQ, YR, aul int64
	var YS, YT, YU, aum, aun, YV, YW, auo, YX, YY, aup, auq, dM, xT, dN, jw int64
	var jx, ag, gg, ah, gh, rc, ai, xU, rd, mC, mD, xV, YZ, gi, Y0, gj int64
	var Y1, mE, Y2, mF, Y3, Y4, mG, aur, Y5, xW, xX, Y6, Y7, Y8, Y9, Za int64
	var Zb, Zc, aus, Zd, Ze, mH, aut, Zf, Zg, auu, Zh, Zi, Zj, auv, Zk, Zl int64
	var Zm, auw, aux, Zn, Zo, auy, Zp, Zq, auz, auA, dO, xY, dP, jy, jz, aj int64
	var gk, ak, gl, re, al, xZ, rf, mI, mJ, x0, Zr, gm, Zs, gn, Zt, mK int64
	var Zu, mL, Zv, Zw, mM, auB, Zx, x1, x2, Zy, Zz, ZA, ZB, ZC, ZD, ZE int64
	var auC, ZF, ZG, mN, auD, ZH, ZI, auE, ZJ, ZK, ZL, auF, ZM, ZN, ZO, auG int64
	var auH, ZP, ZQ, auI, ZR, ZS, auJ, auK, dQ, x3, dR, jA, jB, am, gp, an int64
	var gq, rg, ao, x4, rh, mO, mP, x5, ZT, gr, ZU, gs, ZV, mQ, ZW, mR int64
	var ZX, ZY, mS, auL, ZZ, x6, x7, Z0, Z1, Z2, Z3, Z4, Z5, Z6, auM, Z7 int64
	var Z8, mT, auN, Z9, aaa, auO, aab, aac, aad, auP, aae, aaf, aag, auQ, auR, aah int64
	var aai, auS, aaj, aak, auT, auU, dS, x8, dT, jC, jD, ap, gt, aq, gu, ri int64
	var ar, x9, rj, mU, mV, ya, aal, gv, aam, gw, aan, mW, aao, mX, aap, aaq int64
	var mY, auV, aar, yb, yc, aas, aat, aau, aav, aaw, aax, aay, auW, aaz, aaA, mZ int64
	var auX, aaB, aaC, auY, aaD, aaE, aaF, auZ, aaG, aaH, aaI, au0, au1, aaJ, aaK, au2 int64
	var aaL, aaM, au3, au4, dU, yd, dV, jE, jF, as, gx, at, gy, rk, au, ye int64
	var rl, m0, m1, yf, aaN, gz, aaO, gA, aaP, m2, aaQ, m3, aaR, aaS, m4, au5 int64
	var aaT, yg, yh, aaU, aaV, aaW, aaX, aaY, aaZ, aa0, au6, aa1, aa2, m5, au7, aa3 int64
	var aa4, au8, aa5, aa6, aa7, au9, aa8, aa9, aba, ava, avb, abb, abc, avc, abd, abe int64
	var avd, ave, dW, yi, dX, jG, jH, av, gB, aw, gC, rm, ax, yj, rn, m6 int64
	var m7, yk, abf, gD, abg, gE, abh, m8, abi, m9, abj, abk, na, avf, abl, yl int64
	var ym, abm, abn, abo, abp, abq, abr, abs, avg, abt, abu, nb, avh, abv, abw, avi int64
	var abx, aby, abz, avj, abA, abB, abC, avk, avl, abD, abE, avm, abF, abG, avn, avo int64
	var dY, yn, dZ, jI, jJ, ay, gF, az, gG, ro, aA, yo, rp, nc, nd, yp int64
	var abH, gH, abI, gI, abJ, ne, abK, nf, abL, abM, ng, avp, abN, yq, yr, abO int64
	var abP, abQ, abR, abS, abT, abU, avq, abV, abW, nh, avr, abX, abY, avs, abZ, ab0 int64
	var ab1, avt, ab2, ab3, ab4, avu, avv, ab5, ab6, avw, ab7, ab8, avx, avy, d0, ys int64
	var d1, jK, jL, aB, gJ, aC, gK, rq, aD, yt, rr, ni, nj, yu, ab9, gL int64
	var aca, gM, acb, nk, acc, nl, acd, ace, nm, avz, acf, yv, yw, acg, ach, aci int64
	var acj, ack, acl, acm, avA, acn, aco, nn, avB, acp, acq, avC, acr, acs, act, avD int64
	var acu, acv, acw, avE, avF, acx, acy, avG, acz, acA, avH, avI, d2, yx, d3, jM int64
	var jN, aE, gN, aF, gO, rs, aG, yy, rt, no, np, yz, acB, gP, acC, gQ int64
	var acD, nq, acE, nr, acF, acG, ns, avJ, acH, yA, yB, acI, acJ, acK, acL, acM int64
	var acN, acO, avK, acP, acQ, nt, avL, acR, acS, avM, acT, acU, acV, avN, acW, acX int64
	var acY, avO, avP, acZ, ac0, avQ, ac1, ac2, avR, avS, d4, yC, d5, jO, jP, aH int64
	var gR, aI, gS, ru, aJ, yD, rv, nu, nv, yE, ac3, gT, ac4, gU, ac5, nw int64
	var ac6, nx, ac7, ac8, ny, avT, ac9, yF, yG, ada, adb, adc, add, ade, adf, adg int64
	var avU, adh, adi, nz, avV, adj, adk, avW, adl, adm, adn, avX, ado, adp, adq, avY int64
	var avZ, adr, ads, av0, adt, adu, av1, av2, d6, yH, d7, jQ, jR, aK, gV, aL int64
	var gW, rw, aM, yI, rx, nA, nB, yJ, adv, gX, adw, gY, adx, nC, ady, nD int64
	var adz, adA, nE, av3, adB, yK, yL, adC, adD, adE, adF, adG, adH, adI, av4, adJ int64
	var adK, nF, av5, adL, adM, av6, adN, adO, adP, av7, adQ, adR, adS, av8, av9, adT int64
	var adU, awa, adV, adW, awb, awc, d8, yM, d9, jS, jT, aN, gZ, aO, g0, ry int64
	var aP, yN, rz, nG, nH, yO, adX, g1, adY, g2, adZ, nI, ad0, nJ, ad1, ad2 int64
	var nK, awd, ad3, yP, yQ, ad4, ad5, ad6, ad7, ad8, ad9, aea, awe, aeb, aec, nL int64
	var awf, aed, aee, awg, aef, aeg, aeh, awh, aei, aej, aek, awi, awj, ael, aem, awk int64
	var aen, aeo, awl, awm, ea, yR, eb, jU, jV, aQ, g3, aR, g4, rA, aS, yS int64
	var rB, nM, nN, yT, aep, g5, aeq, g6, aer, nO, aes, nP, aet, aeu, nQ, awn int64
	var aev, yU, yV, aew, aex, aey, aez, aeA, aeB, aeC, awo, aeD, aeE, nR, awp, aeF int64
	var aeG, awq, aeH, aeI, aeJ, awr, aeK, aeL, aeM, aws, awt, aeN, aeO, awu, aeP, aeQ int64
	var awv, aww, ec, yW, ed, jW, jX, aT, g7, aU, g8, rC, aV, yX, rD, nS int64
	var nT, yY, aeR, g9, aeS, ha, aeT, nU, aeU, nV, aeV, aeW, nW, awx, aeX, yZ int64
	var y0, aeY, aeZ, ae0, ae1, ae2, ae3, ae4, awy, ae5, ae6, nX, awz, ae7, ae8, awA int64
	var ae9, afa, afb, awB, afc, afd, afe, awC, awD, aff, afg, awE, afh, afi, awF, awG int64
	var ee, y1, ef, jY, jZ, aW, hb, aX, hc, rE, aY, y2, rF, nY, nZ, y3 int64
	var afj, hd, afk, he, afl, n0, afm, n1, afn, afo, n2, awH, afp, y4, y5, afq int64
	var afr, afs, aft, afu, afv, afw, awI, afx, afy, n3, awJ, afz, afA, awK, afB, afC int64
	var afD, awL, afE, afF, afG, awM, awN, afH, afI, awO, afJ, afK, awP, awQ, eg, y6 int64
	var eh, j0, j1, aZ, hf, a0, hg, rG, a1, y7, rH, n4, n5, y8, afL, hh int64
	var afM, hi, afN, n6, afO, n7, afP, afQ, n8, awR, afR, y9, za, afS, afT, afU int64
	var afV, afW, afX, afY, awS, afZ, af0, n9, awT, af1, af2, awU, af3, af4, af5, awV int64
	var af6, af7, af8, awW, awX, af9, aga, awY, agb, agc, awZ, aw0, ei, zb, ej, j2 int64
	var j3, a2, hj, a3, hk, rI, a4, zc, rJ, oa, ob, zd, agd, hl, age, hm int64
	var agf, oc, agg, od, agh, agi, oe, aw1, agj, ze, zf, agk, agl, agm, agn, ago int64
	var agp, agq, aw2, agr, ags, of, aw3, agt, agu, aw4, agv, agw, agx, aw5, agy, agz int64
	var agA, aw6, aw7, agB, agC, aw8, agD, agE, aw9, axa, ek, zg, el, j4, j5, a5 int64
	var hn, a6, ho, rK, a7, zh, rL, og, oh, zi, agF, hp, agG, hq, agH, oi int64
	var agI, oj, agJ, agK, ok, axb, agL, zj, zk, agM, agN, agO, agP, agQ, agR, agS int64
	var axc, agT, agU, ol, axd, agV, agW, axe, agX, agY, agZ, axf, ag0, ag1, ag2, axg int64
	var axh, ag3, ag4, axi, ag5, ag6, axj, axk, em, zl, en, j6, j7, a8, hr, a9 int64
	var hs, rM, ba, zm, rN, om, on, zn, ag7, ht, ag8, hu, ag9, oo, aha, op int64
	var ahb, ahc, oq, axl, ahd, zo, zp, ahe, ahf, ahg, ahh, ahi, ahj, ahk, axm, ahl int64
	var ahm, or, axn, ahn, aho, axo, ahp, ahq, ahr, axp, ahs, aht, ahu, axq, axr, ahv int64
	var ahw, axs, ahx, ahy, axt, axu, eo, zq, ep, j8, j9, bb, hv, bc, hw, rO int64
	var bd, zr, rP, os, ot, zs, ahz, hx, ahA, hy, ahB, ou, ahC, ov, ahD, ahE int64
	var ow, axv, ahF, zt, zu, ahG, ahH, ahI, ahJ, ahK, ahL, ahM, axw, ahN, ahO, ox int64
	var axx, ahP, ahQ, axy, ahR, ahS, ahT, axz, ahU, ahV, ahW, axA, axB, ahX, ahY, axC int64
	var ahZ, ah0, axD, axE, eq, zv, er, ka, kb, be, hz, bf, hA, rQ, bg, zw int64
	var rR, oy, oz, zx, ah1, hB, ah2, hC, ah3, oA, ah4, oB, ah5, ah6, oC, axF int64
	var ah7, zy, zz, ah8, ah9, aia, aib, aic, aid, aie, axG, aif, aig, oD, axH, aih int64
	var aii, axI, aij, aik, ail, axJ, aim, ain, aio, axK, axL, aip, aiq, axM, air, ais int64
	var axN, axO, es, zA, et, kc, kd, bh, hD, bi, hE, rS, bj, zB, rT, oE int64
	var oF, zC, ait, hF, aiu, hG, aiv, oG, aiw, oH, aix, aiy, oI, axP, aiz, zD int64
	var zE, aiA, aiB, aiC, aiD, aiE, aiF, aiG, axQ, aiH, aiI, oJ, axR, aiJ, aiK, axS int64
	var aiL, aiM, aiN, axT, aiO, aiP, aiQ, axU, axV, aiR, aiS, axW, aiT, aiU, axX, axY int64
	var eu, zF, ev, ke, kf, bk, hH, bl, hI, rU, bm, zG, rV, oK, oL, zH int64
	var aiV, hJ, aiW, hK, aiX, oM, aiY, oN, aiZ, ai0, oO, axZ, ai1, zI, zJ, ai2 int64
	var ai3, ai4, ai5, ai6, ai7, ai8, ax0, ai9, aja, oP, ax1, ajb, ajc, ax2, ajd, aje int64
	var ajf, ax3, ajg, ajh, aji, ax4, ax5, ajj, ajk, ax6, ajl, ajm, ax7, ax8, ew, zK int64
	var ex, kg, kh, bn, hL, bo, hM, rW, bp, zL, rX, oQ, oR, zM, ajn, hN int64
	var ajo, hO, ajp, oS, ajq, oT, ajr, ajs, oU, ax9, ajt, zN, zO, aju, ajv, ajw int64
	var ajx, ajy, ajz, ajA, aya, ajB, ajC, oV, ayb, ajD, ajE, ayc, ajF, ajG, ajH, ayd int64
	var ajI, ajJ, ajK, aye, ayf, ajL, ajM, ayg, ajN, ajO, ayh, ayi, ey, zP, ez, ki int64
	var kj, bq, hP, br, hQ, rY, bs, zQ, rZ, oW, oX, zR, ajP, hR, ajQ, hS int64
	var ajR, oY, ajS, oZ, ajT, ajU, o0, ayj, ajV, zS, zT, ajW, ajX, ajY, ajZ, aj0 int64
	var aj1, aj2, ayk, aj3, aj4, o1, ayl, aj5, aj6, aym, aj7, aj8, aj9, ayn, aka, akb int64
	var akc, ayo, ayp, akd, ake, ayq, akf, akg, ayr, ays, eA, zU, eB, kk, kl, bt int64
	var hT, bu, hU, r0, bv, zV, r1, o2, o3, zW, akh, hV, aki, hW, akj, o4 int64
	var akk, o5, akl, akm, o6, ayt, akn, zX, zY, ako, akp, akq, akr, aks, akt, aku int64
	var ayu, akv, akw, o7, ayv, akx, aky, ayw, akz, akA, akB, ayx, akC, akD, akE, ayy int64
	var ayz, akF, akG, ayA, akH, akI, ayB, ayC, eC, zZ, eD, km, kn, bw, hX, bx int64
	var hY, r2, by, z0, r3, o8, o9, z1, akJ, hZ, akK, h0, akL, pa, akM, pb int64
	var akN, akO, pc, ayD, akP, z2, z3, akQ, akR, akS, akT, akU, akV, akW, ayE, akX int64
	var akY, pd, ayF, akZ, ak0, ayG, ak1, ak2, ak3, ayH, ak4, ak5, ak6, ayI, ayJ, ak7 int64
	var ak8, ayK, ak9, ala, ayL, ayM, eE, z4, eF, ko, kp, bz, h1, bA, h2, r4 int64
	var bB, z5, r5, pe, pf, z6, alb, h3, alc, h4, ald, pg, ale, ph, alf, alg int64
	var pi, ayN, alh, z7, z8, ali, alj, alk, all, alm, aln, alo, ayO, alp, alq, pj int64
	var ayP, alr, als, ayQ, alt, alu, alv, ayR, alw, alx, aly, ayS, ayT, alz, alA, ayU int64
	var alB, alC, ayV, ayW, eG, z9, eH, kq, kr, bC, h5, bD, h6, r6, bE, Aa int64
	var r7, pk, pl, Ab, alD, h7, alE, h8, alF, pm, alG, pn, alH, alI, po, ayX int64
	var alJ, Ac, Ad, alK, alL, alM, alN, alO, alP, alQ, ayY, alR, alS, pp, ayZ, alT int64
	var alU, ay0, alV, alW, alX, ay1, alY, alZ, al0, ay2, ay3, al1, al2, ay4, al3, al4 int64
	var ay5, ay6, eI, Ae, eJ, ks, kt, bF, h9, bG, ia, r8, bH, Af, r9, pq int64
	var pr, Ag, al5, ib, al6, ic, al7, ps, al8, pt, al9, ama, pu, ay7, amb, Ah int64
	var Ai, amc, amd, ame, amf, amg, amh, ami, ay8, amj, amk, pv, ay9, aml, amm, aza int64
	var amn, amo, amp, azb, amq, amr, ams, azc, azd, amt, amu, aze, amv, amw, azf, azg int64
	var eK, Aj, eL, ku, kv, bI, id, bJ, ie, sa, bK, Ak, sb, pw, px, Al int64
	var amx, ig, amy, ih, amz, py, amA, pz, amB, amC, pA, azh, amD, Am, An, amE int64
	var amF, amG, amH, amI, amJ, amK, azi, amL, amM, pB, azj, amN, amO, azk, amP, amQ int64
	var amR, azl, amS, amT, amU, azm, azn, amV, amW, azo, amX, amY, azp, azq, eM, Ao int64
	var eN, kw, kx, bL, ii, bM, ij, sc, bN, Ap, sd, pC, pD, Aq, amZ, ik int64
	var am0, il, am1, pE, am2, pF, am3, am4, pG, azr, am5, Ar, As, am6, am7, am8 int64
	var am9, ana, anb, anc, azs, and, ane, pH, azt, anf, ang, azu, anh, ani, anj, azv int64
	var ank, anl, anm, azw, azx, ann, ano, azy, anp, anq, azz, azA, eO, At, eP, ky int64
	var kz, bO, im, bP, in, se, bQ, Au, sf, pI, pJ, Av, anr, io, ans, ip int64
	var ant, pK, anu, pL, anv, anw, pM, azB, anx, Aw, Ax, anz, anA, anB, anC, anD int64
	var anE, anF, azC, anG, anH, pN, azD, anI, anJ, azE, anK, anL, anM, azF, anN, anO int64
	var anP, azG, azH, anQ, anR, azI, anS, anT, azJ, azK, eQ, Ay, eR, kA, kB, bR int64
	var iq, bS, ir, sg, bT, Az, sh, pO, pP, AA, anU, is, anV, it, anW, pQ int64
	var anX, pR, anY, anZ, pS, azL, an0, AB, AC, an1, an2, an3, an4, an5, an6, an7 int64
	var azM, an8, an9, pT, azN, aoa, aob, azO, aoc, aod, aoe, azP, aof, aog, aoh, azQ int64
	var azR, aoi, aoj, azS, aok, aol, azT, azU, eS, AD, eT, kC, kD, bU, iu, bV int64
	var iv, si, bW, AE, sj, pU, pV, AF, aom, iw, aon, ix, aoo, pW, aop, pX int64
	var aoq, aor, pY, azV, aos, AG, AH, aot, aou, aov, aow, aox, aoy, aoz, azW, aoA int64
	var aoB, pZ, azX, aoC, aoD, azY, aoE, aoF, aoG, azZ, aoH, aoI, aoJ, az0, az1, aoK int64
	var aoL, az2, aoM, aoN, az3, az4, eU, AI, eV, kE, kF, bX, iy, bY, iz, sk int64
	var bZ, AJ, sl, p0, p1, AK, aoO, iA, aoP, iB, aoQ, p2, aoR, p3, aoS, aoT int64
	var p4, az5, aoU, AL, AM, aoV, aoW, aoX, aoY, aoZ, ao0, ao1, az6, ao2, ao3, p5 int64
	var az7, ao4, ao5, az8, ao6, ao7, ao8, az9, ao9, apa, apb, aAa, aAb, apc, apd, aAc int64
	var ape, apf, aAd, aAe, eW, AN, eX, kG, kH, b0, iC, b1, iD, sm, b2, AO int64
	var sn, p6, p7, AP, apg, iE, aph, iF, api, p8, apj, p9, apk, apl, qa, aAf int64
	var apm, AQ, AR, apn, apo, app, apq, apr, aps, apt, aAg, apu, apv, qb, aAh, apw int64
	var apx, aAi, apy, apz, apA, aAj, apB, apC, apD, aAk, aAl, apE, apF, aAm, apG, apH int64
	var aAn, aAo, eY, AS, eZ, kI, kJ, b3, iG, b4, iH, so, b5, AT, sp, qc int64
	var qd, AU, apI, iI, apJ, iJ, apK, qe, apL, qf, apM, apN, qg, aAp, apO, AV int64
	var AW, apP, apQ, apR, apS, apT, apU, apV, aAq, apW, apX, qh, aAr, apY, apZ, aAs int64
	var ap0, ap1, ap2, aAt, ap3, ap4, ap5, aAu, aAv, ap6, ap7, aAw, ap8, ap9, aAx, aAy int64
	var e0, AX, e1, kK, kL, b6, iK, b7, iL, sq, b8, AY, sr, qi, qj, AZ int64
	var aqa, iM, aqb, iN, aqc, qk, aqd, ql, aqe, aqf, qm, aAz, aqg, A0, A1, aqh int64
	var aqi, aqj, aqk, aql, aqm, aqn, aAA, aqo, aqp, qn, aAB, aqq, aqr, aAC, aqs, aqt int64
	var aqu, aAD, aqv, aqw, aqx, aAE, aAF, aqy, aqz, aAG, aqA, aqB, aAH, aAI, e2, A2 int64
	var e3, kM, kN, b9, iO, ca, iP, ss, cb, A3, st, qo, qp, A4, aqC, iQ int64
	var aqD, iR, aqE, qq, aqF, qr, aqG, aqH, qs, aAJ, aqI, A5, A6, aqJ, aqK, aqL int64
	var aqM, aqN, aqO, aqP, aAK, aqQ, aqR, qt, aAL, aqS, aqT, aAM, aqU, aqV, aqW, aAN int64
	var aqX, aqY, aqZ, aAO, aAP, aq0, aq1, aAQ, aq2, aq3, aAR, aAS, e4, A7, e5, kO int64
	var kP, cc, iS, cd, iT, su, ce, A8, sv, qu, qv, A9, aq4, iU, aq5, iV int64
	var aq6, qw, aq7, qx, aq8, aq9, qy, aAT, ara, Ba, Bb, arb, arc, ard, are, arf int64
	var arg, arh, aAU, ari, arj, qz, aAV, ark, arl, aAW, arm, arn, aro, aAX, arp, arq int64
	var arr, aAY, aAZ, ars, art, aA0, aru, arv, aA1, aA2 int64
	arw = m.G0
	b = arw - 192
	m.G0 = b
	Bc = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	cf = 1
	dc = base.I64_extend_i32_s(Bc << (uint(cf) % 32))
	wr = base.I64_extend_i32_s(Bc)
	Bd = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	dd = base.I64_extend_i32_s(Bd)
	Be = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	iW = base.I64_extend_i32_s(Be << (uint(cf) % 32))
	sw = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	iX = base.I64_extend_i32_s(sw << (uint(cf) % 32))
	Bf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = base.I64_extend_i32_s(Bf << (uint(cf) % 32))
	sx = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	e6 = base.I64_extend_i32_s(sx)
	Bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = base.I64_extend_i32_s(Bg << (uint(cf) % 32))
	Bh = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	Bi = 19
	e7 = base.I64_extend_i32_s(Bh * Bi)
	qC = base.I64_extend_i32_s(Bh)
	Bj = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	sy = 38
	e = base.I64_extend_i32_s(Bj * sy)
	sz = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ws = base.I64_extend_i32_s(sz << (uint(cf) % 32))
	qD = base.I64_extend_i32_s(sw)
	kQ = base.I64_extend_i32_s(Be)
	kR = base.I64_extend_i32_s(sz * sy)
	wt = base.I64_extend_i32_s(sz)
	QR = c*dc + kQ*kQ + d*dd + kR*wt + e7*base.I64_extend_i32_s(sx<<(uint(cf)%32)) + e*iX
	e8 = 33554432
	QS = QR + e8
	e9 = 26
	QT = c*dd + iW*wr + qD*d + e7*ws + e*e6 + QS>>(uint(e9)%64)
	kS = 16777216
	QU = QT + kS
	kT = 25
	QV = dc*wr + dd*iW + iX*c + e6*d + e7*qC + e*ws + QU>>(uint(kT)%64)
	QW = QV + e8
	kU = 4227858432
	arx = QV - QW&kU
	*(*uint32)(unsafe.Add(a, uint32(b+168))) = uint32(arx)
	QX = base.I64_extend_i32_s(Bf)
	wu = base.I64_extend_i32_s(sx * Bi)
	wv = base.I64_extend_i32_s(Bd << (uint(cf) % 32))
	QY = base.I64_extend_i32_s(Bg)
	QZ = base.I64_extend_i32_s(sw*sy)*qD + QY*QY + wu*wv + dc*kR + e7*iW + c*e
	Q0 = QZ + e8
	Q1 = iX*wu + d*QX + dd*kR + e7*dc + e*kQ + Q0>>(uint(e9)%64)
	Q2 = Q1 + kS
	Q3 = d*kQ + c*QX + wu*e6 + iX*kR + e7*wv + e*dc + Q2>>(uint(kT)%64)
	Q4 = Q3 + e8
	ary = Q3 - Q4&kU
	*(*uint32)(unsafe.Add(a, uint32(b+152))) = uint32(ary)
	Q5 = iW*qD + dd*dc + c*e6 + d*wt + e*qC + QW>>(uint(e9)%64)
	Q6 = Q5 + kS
	kV = 4261412864
	arz = Q5 - Q6&kV
	*(*uint32)(unsafe.Add(a, uint32(b+172))) = uint32(arz)
	Q7 = d*wr + c*kQ + e6*kR + e7*iX + e*dd + Q4>>(uint(e9)%64)
	Q8 = Q7 + kS
	arA = Q7 - Q8&kV
	*(*uint32)(unsafe.Add(a, uint32(b+156))) = uint32(arA)
	Q9 = base.I64_extend_i32_s(Bj)
	Ra = e6*iW + dd*dd + dc*iX + c*ws + d*qC + e*Q9 + Q6>>(uint(kT)%64)
	Rb = Ra + e8
	arB = Ra - Rb&kU
	*(*uint32)(unsafe.Add(a, uint32(b+176))) = uint32(arB)
	Rc = -67108864
	Rd = QR - QS&Rc + Q8>>(uint(kT)%64)
	Re = Rd + e8
	arC = QT - QU&kV + int64(uint64(Re)>>(uint(e9)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+164))) = uint32(arC)
	arD = Rd - Re&kU
	*(*uint32)(unsafe.Add(a, uint32(b+160))) = uint32(arD)
	Rf = dc*e6 + qD*wv + iW*wt + c*qC + d*Q9 + Rb>>(uint(e9)%64)
	Rg = Rf + kS
	arE = Rf - Rg&kV
	*(*uint32)(unsafe.Add(a, uint32(b+180))) = uint32(arE)
	Rh = QZ - Q0&Rc + Rg>>(uint(kT)%64)*19
	Ri = Rh + e8
	arF = Q1 - Q2&kV + int64(uint64(Ri)>>(uint(e9)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+148))) = uint32(arF)
	arG = Rh - Ri&kU
	*(*uint32)(unsafe.Add(a, uint32(b+144))) = uint32(arG)
	Bk = *(*int32)(unsafe.Add(a, uint32(b+156)))
	cg = 1
	de = base.I64_extend_i32_s(Bk << (uint(cg) % 32))
	ww = base.I64_extend_i32_s(Bk)
	Bl = *(*int32)(unsafe.Add(a, uint32(b+160)))
	df = base.I64_extend_i32_s(Bl)
	Bm = *(*int32)(unsafe.Add(a, uint32(b+152)))
	iY = base.I64_extend_i32_s(Bm << (uint(cg) % 32))
	sA = *(*int32)(unsafe.Add(a, uint32(b+164)))
	iZ = base.I64_extend_i32_s(sA << (uint(cg) % 32))
	Bn = *(*int32)(unsafe.Add(a, uint32(b+148)))
	f = base.I64_extend_i32_s(Bn << (uint(cg) % 32))
	sB = *(*int32)(unsafe.Add(a, uint32(b+168)))
	fa = base.I64_extend_i32_s(sB)
	Bo = *(*int32)(unsafe.Add(a, uint32(b+144)))
	g = base.I64_extend_i32_s(Bo << (uint(cg) % 32))
	Bp = *(*int32)(unsafe.Add(a, uint32(b+176)))
	Bq = 19
	fb = base.I64_extend_i32_s(Bp * Bq)
	qE = base.I64_extend_i32_s(Bp)
	Br = *(*int32)(unsafe.Add(a, uint32(b+180)))
	sC = 38
	h = base.I64_extend_i32_s(Br * sC)
	sD = *(*int32)(unsafe.Add(a, uint32(b+172)))
	wx = base.I64_extend_i32_s(sD << (uint(cg) % 32))
	qF = base.I64_extend_i32_s(sA)
	kW = base.I64_extend_i32_s(Bm)
	kX = base.I64_extend_i32_s(sD * sC)
	wy = base.I64_extend_i32_s(sD)
	Rj = f*de + kW*kW + g*df + kX*wy + fb*base.I64_extend_i32_s(sB<<(uint(cg)%32)) + h*iZ
	fc = 33554432
	Rk = Rj + fc
	fd = 26
	Rl = f*df + iY*ww + qF*g + fb*wx + h*fa + Rk>>(uint(fd)%64)
	kY = 16777216
	Rm = Rl + kY
	kZ = 25
	Rn = de*ww + df*iY + iZ*f + fa*g + fb*qE + h*wx + Rm>>(uint(kZ)%64)
	Ro = Rn + fc
	k0 = 4227858432
	arH = Rn - Ro&k0
	*(*uint32)(unsafe.Add(a, uint32(b+120))) = uint32(arH)
	Rp = base.I64_extend_i32_s(Bn)
	wz = base.I64_extend_i32_s(sB * Bq)
	wA = base.I64_extend_i32_s(Bl << (uint(cg) % 32))
	Rq = base.I64_extend_i32_s(Bo)
	Rr = base.I64_extend_i32_s(sA*sC)*qF + Rq*Rq + wz*wA + de*kX + fb*iY + f*h
	Rs = Rr + fc
	Rt = iZ*wz + g*Rp + df*kX + fb*de + h*kW + Rs>>(uint(fd)%64)
	Ru = Rt + kY
	Rv = g*kW + f*Rp + wz*fa + iZ*kX + fb*wA + h*de + Ru>>(uint(kZ)%64)
	Rw = Rv + fc
	arI = Rv - Rw&k0
	*(*uint32)(unsafe.Add(a, uint32(b+104))) = uint32(arI)
	Rx = iY*qF + df*de + f*fa + g*wy + h*qE + Ro>>(uint(fd)%64)
	Ry = Rx + kY
	k1 = 4261412864
	arJ = Rx - Ry&k1
	*(*uint32)(unsafe.Add(a, uint32(b+124))) = uint32(arJ)
	Rz = g*ww + f*kW + fa*kX + fb*iZ + h*df + Rw>>(uint(fd)%64)
	RA = Rz + kY
	arK = Rz - RA&k1
	*(*uint32)(unsafe.Add(a, uint32(b+108))) = uint32(arK)
	RB = base.I64_extend_i32_s(Br)
	RC = fa*iY + df*df + de*iZ + f*wx + g*qE + h*RB + Ry>>(uint(kZ)%64)
	RD = RC + fc
	arL = RC - RD&k0
	*(*uint32)(unsafe.Add(a, uint32(b+128))) = uint32(arL)
	RE = -67108864
	RF = Rj - Rk&RE + RA>>(uint(kZ)%64)
	RG = RF + fc
	arM = Rl - Rm&k1 + int64(uint64(RG)>>(uint(fd)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+116))) = uint32(arM)
	arN = RF - RG&k0
	*(*uint32)(unsafe.Add(a, uint32(b+112))) = uint32(arN)
	RH = de*fa + qF*wA + iY*wy + f*qE + g*RB + RD>>(uint(fd)%64)
	RI = RH + kY
	arO = RH - RI&k1
	*(*uint32)(unsafe.Add(a, uint32(b+132))) = uint32(arO)
	RJ = Rr - Rs&RE + RI>>(uint(kZ)%64)*19
	RK = RJ + fc
	arP = Rt - Ru&k1 + int64(uint64(RK)>>(uint(fd)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+100))) = uint32(arP)
	arQ = RJ - RK&k0
	*(*uint32)(unsafe.Add(a, uint32(b+96))) = uint32(arQ)
	Bs = b + 96
	Bt = b + 120
	Bu = b + 108
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	ch = 1
	dg = base.I64_extend_i32_s(Bv << (uint(ch) % 32))
	wB = base.I64_extend_i32_s(Bv)
	Bw = b + 112
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw)))
	dh = base.I64_extend_i32_s(Bx)
	By = b + 104
	Bz = *(*int32)(unsafe.Add(a, uint32(By)))
	i0 = base.I64_extend_i32_s(Bz << (uint(ch) % 32))
	BA = b + 116
	sE = *(*int32)(unsafe.Add(a, uint32(BA)))
	i1 = base.I64_extend_i32_s(sE << (uint(ch) % 32))
	BB = b + 100
	BC = *(*int32)(unsafe.Add(a, uint32(BB)))
	i = base.I64_extend_i32_s(BC << (uint(ch) % 32))
	sF = *(*int32)(unsafe.Add(a, uint32(Bt)))
	fe = base.I64_extend_i32_s(sF)
	BD = *(*int32)(unsafe.Add(a, uint32(Bs)))
	j = base.I64_extend_i32_s(BD << (uint(ch) % 32))
	BE = b + 128
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	BG = 19
	ff = base.I64_extend_i32_s(BF * BG)
	qG = base.I64_extend_i32_s(BF)
	BH = b + 132
	BI = *(*int32)(unsafe.Add(a, uint32(BH)))
	sG = 38
	k = base.I64_extend_i32_s(BI * sG)
	BJ = b + 124
	sH = *(*int32)(unsafe.Add(a, uint32(BJ)))
	wC = base.I64_extend_i32_s(sH << (uint(ch) % 32))
	qH = base.I64_extend_i32_s(sE)
	k2 = base.I64_extend_i32_s(Bz)
	k3 = base.I64_extend_i32_s(sH * sG)
	wD = base.I64_extend_i32_s(sH)
	RL = i*dg + k2*k2 + j*dh + k3*wD + ff*base.I64_extend_i32_s(sF<<(uint(ch)%32)) + k*i1
	fg = 33554432
	RM = RL + fg
	fh = 26
	RN = i*dh + i0*wB + qH*j + ff*wC + k*fe + RM>>(uint(fh)%64)
	k4 = 16777216
	RO = RN + k4
	k5 = 25
	RP = dg*wB + dh*i0 + i1*i + fe*j + ff*qG + k*wC + RO>>(uint(k5)%64)
	RQ = RP + fg
	k6 = 4227858432
	arR = RP - RQ&k6
	*(*uint32)(unsafe.Add(a, uint32(Bt))) = uint32(arR)
	RR = base.I64_extend_i32_s(BC)
	wE = base.I64_extend_i32_s(sF * BG)
	wF = base.I64_extend_i32_s(Bx << (uint(ch) % 32))
	RS = base.I64_extend_i32_s(BD)
	RT = base.I64_extend_i32_s(sE*sG)*qH + RS*RS + wE*wF + dg*k3 + ff*i0 + i*k
	RU = RT + fg
	RV = i1*wE + j*RR + dh*k3 + ff*dg + k*k2 + RU>>(uint(fh)%64)
	RW = RV + k4
	RX = j*k2 + i*RR + wE*fe + i1*k3 + ff*wF + k*dg + RW>>(uint(k5)%64)
	RY = RX + fg
	arS = RX - RY&k6
	*(*uint32)(unsafe.Add(a, uint32(By))) = uint32(arS)
	RZ = i0*qH + dh*dg + i*fe + j*wD + k*qG + RQ>>(uint(fh)%64)
	R0 = RZ + k4
	k7 = 4261412864
	arT = RZ - R0&k7
	*(*uint32)(unsafe.Add(a, uint32(BJ))) = uint32(arT)
	R1 = j*wB + i*k2 + fe*k3 + ff*i1 + k*dh + RY>>(uint(fh)%64)
	R2 = R1 + k4
	arU = R1 - R2&k7
	*(*uint32)(unsafe.Add(a, uint32(Bu))) = uint32(arU)
	R3 = base.I64_extend_i32_s(BI)
	R4 = fe*i0 + dh*dh + dg*i1 + i*wC + j*qG + k*R3 + R0>>(uint(k5)%64)
	R5 = R4 + fg
	arV = R4 - R5&k6
	*(*uint32)(unsafe.Add(a, uint32(BE))) = uint32(arV)
	R6 = -67108864
	R7 = RL - RM&R6 + R2>>(uint(k5)%64)
	R8 = R7 + fg
	arW = RN - RO&k7 + int64(uint64(R8)>>(uint(fh)%64))
	*(*uint32)(unsafe.Add(a, uint32(BA))) = uint32(arW)
	arX = R7 - R8&k6
	*(*uint32)(unsafe.Add(a, uint32(Bw))) = uint32(arX)
	R9 = dg*fe + qH*wF + i0*wD + i*qG + j*R3 + R5>>(uint(fh)%64)
	Sa = R9 + k4
	arY = R9 - Sa&k7
	*(*uint32)(unsafe.Add(a, uint32(BH))) = uint32(arY)
	Sb = RT - RU&R6 + Sa>>(uint(k5)%64)*19
	Sc = Sb + fg
	arZ = RV - RW&k7 + int64(uint64(Sc)>>(uint(fh)%64))
	*(*uint32)(unsafe.Add(a, uint32(BB))) = uint32(arZ)
	ar0 = Sb - Sc&k6
	*(*uint32)(unsafe.Add(a, uint32(Bs))) = uint32(ar0)
	sI = b + 96
	Fn27416(m, sI, l1, sI)
	a = m.M
	sJ = b + 144
	Fn27416(m, sJ, sJ, sI)
	a = m.M
	BK = *(*int32)(unsafe.Add(a, uint32(b+156)))
	ci = 1
	di = base.I64_extend_i32_s(BK << (uint(ci) % 32))
	wG = base.I64_extend_i32_s(BK)
	BL = *(*int32)(unsafe.Add(a, uint32(b+160)))
	dj = base.I64_extend_i32_s(BL)
	BM = *(*int32)(unsafe.Add(a, uint32(b+152)))
	i2 = base.I64_extend_i32_s(BM << (uint(ci) % 32))
	sK = *(*int32)(unsafe.Add(a, uint32(b+164)))
	i3 = base.I64_extend_i32_s(sK << (uint(ci) % 32))
	BN = *(*int32)(unsafe.Add(a, uint32(b+148)))
	l = base.I64_extend_i32_s(BN << (uint(ci) % 32))
	sL = *(*int32)(unsafe.Add(a, uint32(b+168)))
	fi = base.I64_extend_i32_s(sL)
	BO = *(*int32)(unsafe.Add(a, uint32(sJ)))
	n = base.I64_extend_i32_s(BO << (uint(ci) % 32))
	BP = *(*int32)(unsafe.Add(a, uint32(b+176)))
	BQ = 19
	fj = base.I64_extend_i32_s(BP * BQ)
	qI = base.I64_extend_i32_s(BP)
	BR = *(*int32)(unsafe.Add(a, uint32(b+180)))
	sM = 38
	o = base.I64_extend_i32_s(BR * sM)
	sN = *(*int32)(unsafe.Add(a, uint32(b+172)))
	wH = base.I64_extend_i32_s(sN << (uint(ci) % 32))
	qJ = base.I64_extend_i32_s(sK)
	k8 = base.I64_extend_i32_s(BM)
	k9 = base.I64_extend_i32_s(sN * sM)
	wI = base.I64_extend_i32_s(sN)
	Sd = l*di + k8*k8 + n*dj + k9*wI + fj*base.I64_extend_i32_s(sL<<(uint(ci)%32)) + o*i3
	fk = 33554432
	Se = Sd + fk
	fl = 26
	Sf = l*dj + i2*wG + qJ*n + fj*wH + o*fi + Se>>(uint(fl)%64)
	la = 16777216
	Sg = Sf + la
	lb = 25
	Sh = di*wG + dj*i2 + i3*l + fi*n + fj*qI + o*wH + Sg>>(uint(lb)%64)
	Si = Sh + fk
	lc = 4227858432
	ar1 = Sh - Si&lc
	*(*uint32)(unsafe.Add(a, uint32(b+72))) = uint32(ar1)
	Sj = base.I64_extend_i32_s(BN)
	wJ = base.I64_extend_i32_s(sL * BQ)
	wK = base.I64_extend_i32_s(BL << (uint(ci) % 32))
	Sk = base.I64_extend_i32_s(BO)
	Sl = base.I64_extend_i32_s(sK*sM)*qJ + Sk*Sk + wJ*wK + di*k9 + fj*i2 + l*o
	Sm = Sl + fk
	Sn = i3*wJ + n*Sj + dj*k9 + fj*di + o*k8 + Sm>>(uint(fl)%64)
	So = Sn + la
	Sp = n*k8 + l*Sj + wJ*fi + i3*k9 + fj*wK + o*di + So>>(uint(lb)%64)
	Sq = Sp + fk
	ar2 = Sp - Sq&lc
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(ar2)
	Sr = i2*qJ + dj*di + l*fi + n*wI + o*qI + Si>>(uint(fl)%64)
	Ss = Sr + la
	ld = 4261412864
	ar3 = Sr - Ss&ld
	*(*uint32)(unsafe.Add(a, uint32(b+76))) = uint32(ar3)
	St = n*wG + l*k8 + fi*k9 + fj*i3 + o*dj + Sq>>(uint(fl)%64)
	Su = St + la
	ar4 = St - Su&ld
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(ar4)
	Sv = base.I64_extend_i32_s(BR)
	Sw = fi*i2 + dj*dj + di*i3 + l*wH + n*qI + o*Sv + Ss>>(uint(lb)%64)
	Sx = Sw + fk
	ar5 = Sw - Sx&lc
	*(*uint32)(unsafe.Add(a, uint32(b+80))) = uint32(ar5)
	Sy = -67108864
	Sz = Sd - Se&Sy + Su>>(uint(lb)%64)
	SA = Sz + fk
	ar6 = Sf - Sg&ld + int64(uint64(SA)>>(uint(fl)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+68))) = uint32(ar6)
	ar7 = Sz - SA&lc
	*(*uint32)(unsafe.Add(a, uint32(b+64))) = uint32(ar7)
	SB = di*fi + qJ*wK + i2*wI + l*qI + n*Sv + Sx>>(uint(fl)%64)
	SC = SB + la
	ar8 = SB - SC&ld
	*(*uint32)(unsafe.Add(a, uint32(b+84))) = uint32(ar8)
	SD = Sl - Sm&Sy + SC>>(uint(lb)%64)*19
	SE = SD + fk
	ar9 = Sn - So&ld + int64(uint64(SE)>>(uint(fl)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+52))) = uint32(ar9)
	asa = SD - SE&lc
	*(*uint32)(unsafe.Add(a, uint32(b+48))) = uint32(asa)
	sO = b + 96
	BS = b + 48
	Fn27416(m, sO, sO, BS)
	a = m.M
	BT = *(*int32)(unsafe.Add(a, uint32(b+108)))
	cj = 1
	dk = base.I64_extend_i32_s(BT << (uint(cj) % 32))
	wL = base.I64_extend_i32_s(BT)
	BU = *(*int32)(unsafe.Add(a, uint32(b+112)))
	dl = base.I64_extend_i32_s(BU)
	BV = *(*int32)(unsafe.Add(a, uint32(b+104)))
	i4 = base.I64_extend_i32_s(BV << (uint(cj) % 32))
	sP = *(*int32)(unsafe.Add(a, uint32(b+116)))
	i5 = base.I64_extend_i32_s(sP << (uint(cj) % 32))
	BW = *(*int32)(unsafe.Add(a, uint32(b+100)))
	p = base.I64_extend_i32_s(BW << (uint(cj) % 32))
	sQ = *(*int32)(unsafe.Add(a, uint32(b+120)))
	fm = base.I64_extend_i32_s(sQ)
	BX = *(*int32)(unsafe.Add(a, uint32(sO)))
	q = base.I64_extend_i32_s(BX << (uint(cj) % 32))
	BY = *(*int32)(unsafe.Add(a, uint32(b+128)))
	BZ = 19
	fn = base.I64_extend_i32_s(BY * BZ)
	qK = base.I64_extend_i32_s(BY)
	B0 = *(*int32)(unsafe.Add(a, uint32(b+132)))
	sR = 38
	r = base.I64_extend_i32_s(B0 * sR)
	sS = *(*int32)(unsafe.Add(a, uint32(b+124)))
	wM = base.I64_extend_i32_s(sS << (uint(cj) % 32))
	qL = base.I64_extend_i32_s(sP)
	le = base.I64_extend_i32_s(BV)
	lf = base.I64_extend_i32_s(sS * sR)
	wN = base.I64_extend_i32_s(sS)
	SF = p*dk + le*le + q*dl + lf*wN + fn*base.I64_extend_i32_s(sQ<<(uint(cj)%32)) + r*i5
	fo = 33554432
	SG = SF + fo
	fp = 26
	SH = p*dl + i4*wL + qL*q + fn*wM + r*fm + SG>>(uint(fp)%64)
	lg = 16777216
	SI = SH + lg
	lh = 25
	SJ = dk*wL + dl*i4 + i5*p + fm*q + fn*qK + r*wM + SI>>(uint(lh)%64)
	SK = SJ + fo
	li = 4227858432
	asb = SJ - SK&li
	*(*uint32)(unsafe.Add(a, uint32(b+72))) = uint32(asb)
	SL = base.I64_extend_i32_s(BW)
	wO = base.I64_extend_i32_s(sQ * BZ)
	wP = base.I64_extend_i32_s(BU << (uint(cj) % 32))
	SM = base.I64_extend_i32_s(BX)
	SN = base.I64_extend_i32_s(sP*sR)*qL + SM*SM + wO*wP + dk*lf + fn*i4 + p*r
	SO = SN + fo
	SP = i5*wO + q*SL + dl*lf + fn*dk + r*le + SO>>(uint(fp)%64)
	SQ = SP + lg
	SR = q*le + p*SL + wO*fm + i5*lf + fn*wP + r*dk + SQ>>(uint(lh)%64)
	SS = SR + fo
	asc = SR - SS&li
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(asc)
	ST = i4*qL + dl*dk + p*fm + q*wN + r*qK + SK>>(uint(fp)%64)
	SU = ST + lg
	lj = 4261412864
	asd = ST - SU&lj
	*(*uint32)(unsafe.Add(a, uint32(b+76))) = uint32(asd)
	SV = q*wL + p*le + fm*lf + fn*i5 + r*dl + SS>>(uint(fp)%64)
	SW = SV + lg
	ase = SV - SW&lj
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(ase)
	SX = base.I64_extend_i32_s(B0)
	SY = fm*i4 + dl*dl + dk*i5 + p*wM + q*qK + r*SX + SU>>(uint(lh)%64)
	SZ = SY + fo
	asf = SY - SZ&li
	*(*uint32)(unsafe.Add(a, uint32(b+80))) = uint32(asf)
	S0 = -67108864
	S1 = SF - SG&S0 + SW>>(uint(lh)%64)
	S2 = S1 + fo
	asg = SH - SI&lj + int64(uint64(S2)>>(uint(fp)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+68))) = uint32(asg)
	ash = S1 - S2&li
	*(*uint32)(unsafe.Add(a, uint32(b+64))) = uint32(ash)
	S3 = dk*fm + qL*wP + i4*wN + p*qK + q*SX + SZ>>(uint(fp)%64)
	S4 = S3 + lg
	asi = S3 - S4&lj
	*(*uint32)(unsafe.Add(a, uint32(b+84))) = uint32(asi)
	S5 = SN - SO&S0 + S4>>(uint(lh)%64)*19
	S6 = S5 + fo
	asj = SP - SQ&lj + int64(uint64(S6)>>(uint(fp)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+52))) = uint32(asj)
	ask = S5 - S6&li
	*(*uint32)(unsafe.Add(a, uint32(BS))) = uint32(ask)
	B1 = b + 48
	B2 = b + 72
	B3 = b + 60
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)))
	ck = 1
	dm = base.I64_extend_i32_s(B4 << (uint(ck) % 32))
	wQ = base.I64_extend_i32_s(B4)
	B5 = b + 64
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	dn = base.I64_extend_i32_s(B6)
	B7 = b + 56
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	i6 = base.I64_extend_i32_s(B8 << (uint(ck) % 32))
	B9 = b + 68
	sT = *(*int32)(unsafe.Add(a, uint32(B9)))
	i7 = base.I64_extend_i32_s(sT << (uint(ck) % 32))
	Ca = b + 52
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	s = base.I64_extend_i32_s(Cb << (uint(ck) % 32))
	sU = *(*int32)(unsafe.Add(a, uint32(B2)))
	fq = base.I64_extend_i32_s(sU)
	Cc = *(*int32)(unsafe.Add(a, uint32(B1)))
	t = base.I64_extend_i32_s(Cc << (uint(ck) % 32))
	Cd = b + 80
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	Cf = 19
	fr = base.I64_extend_i32_s(Ce * Cf)
	qM = base.I64_extend_i32_s(Ce)
	Cg = b + 84
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	sV = 38
	u = base.I64_extend_i32_s(Ch * sV)
	Ci = b + 76
	sW = *(*int32)(unsafe.Add(a, uint32(Ci)))
	wR = base.I64_extend_i32_s(sW << (uint(ck) % 32))
	qN = base.I64_extend_i32_s(sT)
	lk = base.I64_extend_i32_s(B8)
	ll = base.I64_extend_i32_s(sW * sV)
	wS = base.I64_extend_i32_s(sW)
	S7 = s*dm + lk*lk + t*dn + ll*wS + fr*base.I64_extend_i32_s(sU<<(uint(ck)%32)) + u*i7
	fs = 33554432
	S8 = S7 + fs
	ft = 26
	S9 = s*dn + i6*wQ + qN*t + fr*wR + u*fq + S8>>(uint(ft)%64)
	lm = 16777216
	Ta = S9 + lm
	ln = 25
	Tb = dm*wQ + dn*i6 + i7*s + fq*t + fr*qM + u*wR + Ta>>(uint(ln)%64)
	Tc = Tb + fs
	lo = 4227858432
	asl = Tb - Tc&lo
	*(*uint32)(unsafe.Add(a, uint32(B2))) = uint32(asl)
	Td = base.I64_extend_i32_s(Cb)
	wT = base.I64_extend_i32_s(sU * Cf)
	wU = base.I64_extend_i32_s(B6 << (uint(ck) % 32))
	Te = base.I64_extend_i32_s(Cc)
	Tf = base.I64_extend_i32_s(sT*sV)*qN + Te*Te + wT*wU + dm*ll + fr*i6 + s*u
	Tg = Tf + fs
	Th = i7*wT + t*Td + dn*ll + fr*dm + u*lk + Tg>>(uint(ft)%64)
	Ti = Th + lm
	Tj = t*lk + s*Td + wT*fq + i7*ll + fr*wU + u*dm + Ti>>(uint(ln)%64)
	Tk = Tj + fs
	asm = Tj - Tk&lo
	*(*uint32)(unsafe.Add(a, uint32(B7))) = uint32(asm)
	Tl = i6*qN + dn*dm + s*fq + t*wS + u*qM + Tc>>(uint(ft)%64)
	Tm = Tl + lm
	lp = 4261412864
	asn = Tl - Tm&lp
	*(*uint32)(unsafe.Add(a, uint32(Ci))) = uint32(asn)
	Tn = t*wQ + s*lk + fq*ll + fr*i7 + u*dn + Tk>>(uint(ft)%64)
	To = Tn + lm
	aso = Tn - To&lp
	*(*uint32)(unsafe.Add(a, uint32(B3))) = uint32(aso)
	Tp = base.I64_extend_i32_s(Ch)
	Tq = fq*i6 + dn*dn + dm*i7 + s*wR + t*qM + u*Tp + Tm>>(uint(ln)%64)
	Tr = Tq + fs
	asp = Tq - Tr&lo
	*(*uint32)(unsafe.Add(a, uint32(Cd))) = uint32(asp)
	Ts = -67108864
	Tt = S7 - S8&Ts + To>>(uint(ln)%64)
	Tu = Tt + fs
	asq = S9 - Ta&lp + int64(uint64(Tu)>>(uint(ft)%64))
	*(*uint32)(unsafe.Add(a, uint32(B9))) = uint32(asq)
	asr = Tt - Tu&lo
	*(*uint32)(unsafe.Add(a, uint32(B5))) = uint32(asr)
	Tv = dm*fq + qN*wU + i6*wS + s*qM + t*Tp + Tr>>(uint(ft)%64)
	Tw = Tv + lm
	ass = Tv - Tw&lp
	*(*uint32)(unsafe.Add(a, uint32(Cg))) = uint32(ass)
	Tx = Tf - Tg&Ts + Tw>>(uint(ln)%64)*19
	Ty = Tx + fs
	ast = Th - Ti&lp + int64(uint64(Ty)>>(uint(ft)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ca))) = uint32(ast)
	asu = Tx - Ty&lo
	*(*uint32)(unsafe.Add(a, uint32(B1))) = uint32(asu)
	Cj = b + 48
	Ck = b + 72
	Cl = b + 60
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	cl = 1
	do = base.I64_extend_i32_s(Cm << (uint(cl) % 32))
	wV = base.I64_extend_i32_s(Cm)
	Cn = b + 64
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	dp = base.I64_extend_i32_s(Co)
	Cp = b + 56
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	i8 = base.I64_extend_i32_s(Cq << (uint(cl) % 32))
	Cr = b + 68
	sX = *(*int32)(unsafe.Add(a, uint32(Cr)))
	i9 = base.I64_extend_i32_s(sX << (uint(cl) % 32))
	Cs = b + 52
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)))
	v = base.I64_extend_i32_s(Ct << (uint(cl) % 32))
	sY = *(*int32)(unsafe.Add(a, uint32(Ck)))
	fu = base.I64_extend_i32_s(sY)
	Cu = *(*int32)(unsafe.Add(a, uint32(Cj)))
	w = base.I64_extend_i32_s(Cu << (uint(cl) % 32))
	Cv = b + 80
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	Cx = 19
	fv = base.I64_extend_i32_s(Cw * Cx)
	qO = base.I64_extend_i32_s(Cw)
	Cy = b + 84
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	sZ = 38
	x = base.I64_extend_i32_s(Cz * sZ)
	CA = b + 76
	s0 = *(*int32)(unsafe.Add(a, uint32(CA)))
	wW = base.I64_extend_i32_s(s0 << (uint(cl) % 32))
	qP = base.I64_extend_i32_s(sX)
	lq = base.I64_extend_i32_s(Cq)
	lr = base.I64_extend_i32_s(s0 * sZ)
	wX = base.I64_extend_i32_s(s0)
	Tz = v*do + lq*lq + w*dp + lr*wX + fv*base.I64_extend_i32_s(sY<<(uint(cl)%32)) + x*i9
	fw = 33554432
	TA = Tz + fw
	fx = 26
	TB = v*dp + i8*wV + qP*w + fv*wW + x*fu + TA>>(uint(fx)%64)
	ls = 16777216
	TC = TB + ls
	lt = 25
	TD = do*wV + dp*i8 + i9*v + fu*w + fv*qO + x*wW + TC>>(uint(lt)%64)
	TE = TD + fw
	lu = 4227858432
	asv = TD - TE&lu
	*(*uint32)(unsafe.Add(a, uint32(Ck))) = uint32(asv)
	TF = base.I64_extend_i32_s(Ct)
	wY = base.I64_extend_i32_s(sY * Cx)
	wZ = base.I64_extend_i32_s(Co << (uint(cl) % 32))
	TG = base.I64_extend_i32_s(Cu)
	TH = base.I64_extend_i32_s(sX*sZ)*qP + TG*TG + wY*wZ + do*lr + fv*i8 + v*x
	TI = TH + fw
	TJ = i9*wY + w*TF + dp*lr + fv*do + x*lq + TI>>(uint(fx)%64)
	TK = TJ + ls
	TL = w*lq + v*TF + wY*fu + i9*lr + fv*wZ + x*do + TK>>(uint(lt)%64)
	TM = TL + fw
	asw = TL - TM&lu
	*(*uint32)(unsafe.Add(a, uint32(Cp))) = uint32(asw)
	TN = i8*qP + dp*do + v*fu + w*wX + x*qO + TE>>(uint(fx)%64)
	TO = TN + ls
	lv = 4261412864
	asx = TN - TO&lv
	*(*uint32)(unsafe.Add(a, uint32(CA))) = uint32(asx)
	TP = w*wV + v*lq + fu*lr + fv*i9 + x*dp + TM>>(uint(fx)%64)
	TQ = TP + ls
	asy = TP - TQ&lv
	*(*uint32)(unsafe.Add(a, uint32(Cl))) = uint32(asy)
	TR = base.I64_extend_i32_s(Cz)
	TS = fu*i8 + dp*dp + do*i9 + v*wW + w*qO + x*TR + TO>>(uint(lt)%64)
	TT = TS + fw
	asz = TS - TT&lu
	*(*uint32)(unsafe.Add(a, uint32(Cv))) = uint32(asz)
	TU = -67108864
	TV = Tz - TA&TU + TQ>>(uint(lt)%64)
	TW = TV + fw
	asA = TB - TC&lv + int64(uint64(TW)>>(uint(fx)%64))
	*(*uint32)(unsafe.Add(a, uint32(Cr))) = uint32(asA)
	asB = TV - TW&lu
	*(*uint32)(unsafe.Add(a, uint32(Cn))) = uint32(asB)
	TX = do*fu + qP*wZ + i8*wX + v*qO + w*TR + TT>>(uint(fx)%64)
	TY = TX + ls
	asC = TX - TY&lv
	*(*uint32)(unsafe.Add(a, uint32(Cy))) = uint32(asC)
	TZ = TH - TI&TU + TY>>(uint(lt)%64)*19
	T0 = TZ + fw
	asD = TJ - TK&lv + int64(uint64(T0)>>(uint(fx)%64))
	*(*uint32)(unsafe.Add(a, uint32(Cs))) = uint32(asD)
	asE = TZ - T0&lu
	*(*uint32)(unsafe.Add(a, uint32(Cj))) = uint32(asE)
	CB = b + 48
	CC = b + 72
	CD = b + 60
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	cm = 1
	dq = base.I64_extend_i32_s(CE << (uint(cm) % 32))
	w0 = base.I64_extend_i32_s(CE)
	CF = b + 64
	CG = *(*int32)(unsafe.Add(a, uint32(CF)))
	dr = base.I64_extend_i32_s(CG)
	CH = b + 56
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	ja = base.I64_extend_i32_s(CI << (uint(cm) % 32))
	CJ = b + 68
	s1 = *(*int32)(unsafe.Add(a, uint32(CJ)))
	jb = base.I64_extend_i32_s(s1 << (uint(cm) % 32))
	CK = b + 52
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	y = base.I64_extend_i32_s(CL << (uint(cm) % 32))
	s2 = *(*int32)(unsafe.Add(a, uint32(CC)))
	fy = base.I64_extend_i32_s(s2)
	CM = *(*int32)(unsafe.Add(a, uint32(CB)))
	z = base.I64_extend_i32_s(CM << (uint(cm) % 32))
	CN = b + 80
	CO = *(*int32)(unsafe.Add(a, uint32(CN)))
	CP = 19
	fz = base.I64_extend_i32_s(CO * CP)
	qQ = base.I64_extend_i32_s(CO)
	CQ = b + 84
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)))
	s3 = 38
	A = base.I64_extend_i32_s(CR * s3)
	CS = b + 76
	s4 = *(*int32)(unsafe.Add(a, uint32(CS)))
	w1 = base.I64_extend_i32_s(s4 << (uint(cm) % 32))
	qR = base.I64_extend_i32_s(s1)
	lw = base.I64_extend_i32_s(CI)
	lx = base.I64_extend_i32_s(s4 * s3)
	w2 = base.I64_extend_i32_s(s4)
	T1 = y*dq + lw*lw + z*dr + lx*w2 + fz*base.I64_extend_i32_s(s2<<(uint(cm)%32)) + A*jb
	fA = 33554432
	T2 = T1 + fA
	fB = 26
	T3 = y*dr + ja*w0 + qR*z + fz*w1 + A*fy + T2>>(uint(fB)%64)
	ly = 16777216
	T4 = T3 + ly
	lz = 25
	T5 = dq*w0 + dr*ja + jb*y + fy*z + fz*qQ + A*w1 + T4>>(uint(lz)%64)
	T6 = T5 + fA
	lA = 4227858432
	asF = T5 - T6&lA
	*(*uint32)(unsafe.Add(a, uint32(CC))) = uint32(asF)
	T7 = base.I64_extend_i32_s(CL)
	w3 = base.I64_extend_i32_s(s2 * CP)
	w4 = base.I64_extend_i32_s(CG << (uint(cm) % 32))
	T8 = base.I64_extend_i32_s(CM)
	T9 = base.I64_extend_i32_s(s1*s3)*qR + T8*T8 + w3*w4 + dq*lx + fz*ja + y*A
	Ua = T9 + fA
	Ub = jb*w3 + z*T7 + dr*lx + fz*dq + A*lw + Ua>>(uint(fB)%64)
	Uc = Ub + ly
	Ud = z*lw + y*T7 + w3*fy + jb*lx + fz*w4 + A*dq + Uc>>(uint(lz)%64)
	Ue = Ud + fA
	asG = Ud - Ue&lA
	*(*uint32)(unsafe.Add(a, uint32(CH))) = uint32(asG)
	Uf = ja*qR + dr*dq + y*fy + z*w2 + A*qQ + T6>>(uint(fB)%64)
	Ug = Uf + ly
	lB = 4261412864
	asH = Uf - Ug&lB
	*(*uint32)(unsafe.Add(a, uint32(CS))) = uint32(asH)
	Uh = z*w0 + y*lw + fy*lx + fz*jb + A*dr + Ue>>(uint(fB)%64)
	Ui = Uh + ly
	asI = Uh - Ui&lB
	*(*uint32)(unsafe.Add(a, uint32(CD))) = uint32(asI)
	Uj = base.I64_extend_i32_s(CR)
	Uk = fy*ja + dr*dr + dq*jb + y*w1 + z*qQ + A*Uj + Ug>>(uint(lz)%64)
	Ul = Uk + fA
	asJ = Uk - Ul&lA
	*(*uint32)(unsafe.Add(a, uint32(CN))) = uint32(asJ)
	Um = -67108864
	Un = T1 - T2&Um + Ui>>(uint(lz)%64)
	Uo = Un + fA
	asK = T3 - T4&lB + int64(uint64(Uo)>>(uint(fB)%64))
	*(*uint32)(unsafe.Add(a, uint32(CJ))) = uint32(asK)
	asL = Un - Uo&lA
	*(*uint32)(unsafe.Add(a, uint32(CF))) = uint32(asL)
	Up = dq*fy + qR*w4 + ja*w2 + y*qQ + z*Uj + Ul>>(uint(fB)%64)
	Uq = Up + ly
	asM = Up - Uq&lB
	*(*uint32)(unsafe.Add(a, uint32(CQ))) = uint32(asM)
	Ur = T9 - Ua&Um + Uq>>(uint(lz)%64)*19
	Us = Ur + fA
	asN = Ub - Uc&lB + int64(uint64(Us)>>(uint(fB)%64))
	*(*uint32)(unsafe.Add(a, uint32(CK))) = uint32(asN)
	asO = Ur - Us&lA
	*(*uint32)(unsafe.Add(a, uint32(CB))) = uint32(asO)
	CT = b + 48
	CU = b + 72
	CV = b + 60
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	cn = 1
	ds = base.I64_extend_i32_s(CW << (uint(cn) % 32))
	w5 = base.I64_extend_i32_s(CW)
	CX = b + 64
	CY = *(*int32)(unsafe.Add(a, uint32(CX)))
	dt = base.I64_extend_i32_s(CY)
	CZ = b + 56
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	jc = base.I64_extend_i32_s(C0 << (uint(cn) % 32))
	C1 = b + 68
	s5 = *(*int32)(unsafe.Add(a, uint32(C1)))
	jd = base.I64_extend_i32_s(s5 << (uint(cn) % 32))
	C2 = b + 52
	C3 = *(*int32)(unsafe.Add(a, uint32(C2)))
	B = base.I64_extend_i32_s(C3 << (uint(cn) % 32))
	s6 = *(*int32)(unsafe.Add(a, uint32(CU)))
	fC = base.I64_extend_i32_s(s6)
	C4 = *(*int32)(unsafe.Add(a, uint32(CT)))
	C = base.I64_extend_i32_s(C4 << (uint(cn) % 32))
	C5 = b + 80
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	C7 = 19
	fD = base.I64_extend_i32_s(C6 * C7)
	qS = base.I64_extend_i32_s(C6)
	C8 = b + 84
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	s7 = 38
	D = base.I64_extend_i32_s(C9 * s7)
	Da = b + 76
	s8 = *(*int32)(unsafe.Add(a, uint32(Da)))
	w6 = base.I64_extend_i32_s(s8 << (uint(cn) % 32))
	qT = base.I64_extend_i32_s(s5)
	lC = base.I64_extend_i32_s(C0)
	lD = base.I64_extend_i32_s(s8 * s7)
	w7 = base.I64_extend_i32_s(s8)
	Ut = B*ds + lC*lC + C*dt + lD*w7 + fD*base.I64_extend_i32_s(s6<<(uint(cn)%32)) + D*jd
	fE = 33554432
	Uu = Ut + fE
	fF = 26
	Uv = B*dt + jc*w5 + qT*C + fD*w6 + D*fC + Uu>>(uint(fF)%64)
	lE = 16777216
	Uw = Uv + lE
	lF = 25
	Ux = ds*w5 + dt*jc + jd*B + fC*C + fD*qS + D*w6 + Uw>>(uint(lF)%64)
	Uy = Ux + fE
	lG = 4227858432
	asP = Ux - Uy&lG
	*(*uint32)(unsafe.Add(a, uint32(CU))) = uint32(asP)
	Uz = base.I64_extend_i32_s(C3)
	w8 = base.I64_extend_i32_s(s6 * C7)
	w9 = base.I64_extend_i32_s(CY << (uint(cn) % 32))
	UA = base.I64_extend_i32_s(C4)
	UB = base.I64_extend_i32_s(s5*s7)*qT + UA*UA + w8*w9 + ds*lD + fD*jc + B*D
	UC = UB + fE
	UD = jd*w8 + C*Uz + dt*lD + fD*ds + D*lC + UC>>(uint(fF)%64)
	UE = UD + lE
	UF = C*lC + B*Uz + w8*fC + jd*lD + fD*w9 + D*ds + UE>>(uint(lF)%64)
	UG = UF + fE
	asQ = UF - UG&lG
	*(*uint32)(unsafe.Add(a, uint32(CZ))) = uint32(asQ)
	UH = jc*qT + dt*ds + B*fC + C*w7 + D*qS + Uy>>(uint(fF)%64)
	UI = UH + lE
	lH = 4261412864
	asR = UH - UI&lH
	*(*uint32)(unsafe.Add(a, uint32(Da))) = uint32(asR)
	UJ = C*w5 + B*lC + fC*lD + fD*jd + D*dt + UG>>(uint(fF)%64)
	UK = UJ + lE
	asS = UJ - UK&lH
	*(*uint32)(unsafe.Add(a, uint32(CV))) = uint32(asS)
	UL = base.I64_extend_i32_s(C9)
	UM = fC*jc + dt*dt + ds*jd + B*w6 + C*qS + D*UL + UI>>(uint(lF)%64)
	UN = UM + fE
	asT = UM - UN&lG
	*(*uint32)(unsafe.Add(a, uint32(C5))) = uint32(asT)
	UO = -67108864
	UP = Ut - Uu&UO + UK>>(uint(lF)%64)
	UQ = UP + fE
	asU = Uv - Uw&lH + int64(uint64(UQ)>>(uint(fF)%64))
	*(*uint32)(unsafe.Add(a, uint32(C1))) = uint32(asU)
	asV = UP - UQ&lG
	*(*uint32)(unsafe.Add(a, uint32(CX))) = uint32(asV)
	UR = ds*fC + qT*w9 + jc*w7 + B*qS + C*UL + UN>>(uint(fF)%64)
	US = UR + lE
	asW = UR - US&lH
	*(*uint32)(unsafe.Add(a, uint32(C8))) = uint32(asW)
	UT = UB - UC&UO + US>>(uint(lF)%64)*19
	UU = UT + fE
	asX = UD - UE&lH + int64(uint64(UU)>>(uint(fF)%64))
	*(*uint32)(unsafe.Add(a, uint32(C2))) = uint32(asX)
	asY = UT - UU&lG
	*(*uint32)(unsafe.Add(a, uint32(CT))) = uint32(asY)
	s9 = b + 96
	Db = b + 48
	Fn27416(m, s9, Db, s9)
	a = m.M
	Dc = *(*int32)(unsafe.Add(a, uint32(b+108)))
	co = 1
	du = base.I64_extend_i32_s(Dc << (uint(co) % 32))
	xa = base.I64_extend_i32_s(Dc)
	Dd = *(*int32)(unsafe.Add(a, uint32(b+112)))
	dv = base.I64_extend_i32_s(Dd)
	De = *(*int32)(unsafe.Add(a, uint32(b+104)))
	je = base.I64_extend_i32_s(De << (uint(co) % 32))
	ta = *(*int32)(unsafe.Add(a, uint32(b+116)))
	jf = base.I64_extend_i32_s(ta << (uint(co) % 32))
	Df = *(*int32)(unsafe.Add(a, uint32(b+100)))
	E = base.I64_extend_i32_s(Df << (uint(co) % 32))
	tb = *(*int32)(unsafe.Add(a, uint32(b+120)))
	fG = base.I64_extend_i32_s(tb)
	Dg = *(*int32)(unsafe.Add(a, uint32(s9)))
	F = base.I64_extend_i32_s(Dg << (uint(co) % 32))
	Dh = *(*int32)(unsafe.Add(a, uint32(b+128)))
	Di = 19
	fH = base.I64_extend_i32_s(Dh * Di)
	qU = base.I64_extend_i32_s(Dh)
	Dj = *(*int32)(unsafe.Add(a, uint32(b+132)))
	tc = 38
	G = base.I64_extend_i32_s(Dj * tc)
	td = *(*int32)(unsafe.Add(a, uint32(b+124)))
	xb = base.I64_extend_i32_s(td << (uint(co) % 32))
	qV = base.I64_extend_i32_s(ta)
	lI = base.I64_extend_i32_s(De)
	lJ = base.I64_extend_i32_s(td * tc)
	xc = base.I64_extend_i32_s(td)
	UV = E*du + lI*lI + F*dv + lJ*xc + fH*base.I64_extend_i32_s(tb<<(uint(co)%32)) + G*jf
	fI = 33554432
	UW = UV + fI
	fJ = 26
	UX = E*dv + je*xa + qV*F + fH*xb + G*fG + UW>>(uint(fJ)%64)
	lK = 16777216
	UY = UX + lK
	lL = 25
	UZ = du*xa + dv*je + jf*E + fG*F + fH*qU + G*xb + UY>>(uint(lL)%64)
	U0 = UZ + fI
	lM = 4227858432
	asZ = UZ - U0&lM
	*(*uint32)(unsafe.Add(a, uint32(b+72))) = uint32(asZ)
	U1 = base.I64_extend_i32_s(Df)
	xd = base.I64_extend_i32_s(tb * Di)
	xe = base.I64_extend_i32_s(Dd << (uint(co) % 32))
	U2 = base.I64_extend_i32_s(Dg)
	U3 = base.I64_extend_i32_s(ta*tc)*qV + U2*U2 + xd*xe + du*lJ + fH*je + E*G
	U4 = U3 + fI
	U5 = jf*xd + F*U1 + dv*lJ + fH*du + G*lI + U4>>(uint(fJ)%64)
	U6 = U5 + lK
	U7 = F*lI + E*U1 + xd*fG + jf*lJ + fH*xe + G*du + U6>>(uint(lL)%64)
	U8 = U7 + fI
	as0 = U7 - U8&lM
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(as0)
	U9 = je*qV + dv*du + E*fG + F*xc + G*qU + U0>>(uint(fJ)%64)
	Va = U9 + lK
	lN = 4261412864
	as1 = U9 - Va&lN
	*(*uint32)(unsafe.Add(a, uint32(b+76))) = uint32(as1)
	Vb = F*xa + E*lI + fG*lJ + fH*jf + G*dv + U8>>(uint(fJ)%64)
	Vc = Vb + lK
	as2 = Vb - Vc&lN
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(as2)
	Vd = base.I64_extend_i32_s(Dj)
	Ve = fG*je + dv*dv + du*jf + E*xb + F*qU + G*Vd + Va>>(uint(lL)%64)
	Vf = Ve + fI
	as3 = Ve - Vf&lM
	*(*uint32)(unsafe.Add(a, uint32(b+80))) = uint32(as3)
	Vg = -67108864
	Vh = UV - UW&Vg + Vc>>(uint(lL)%64)
	Vi = Vh + fI
	as4 = UX - UY&lN + int64(uint64(Vi)>>(uint(fJ)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+68))) = uint32(as4)
	as5 = Vh - Vi&lM
	*(*uint32)(unsafe.Add(a, uint32(b+64))) = uint32(as5)
	Vj = du*fG + qV*xe + je*xc + E*qU + F*Vd + Vf>>(uint(fJ)%64)
	Vk = Vj + lK
	as6 = Vj - Vk&lN
	*(*uint32)(unsafe.Add(a, uint32(b+84))) = uint32(as6)
	Vl = U3 - U4&Vg + Vk>>(uint(lL)%64)*19
	Vm = Vl + fI
	as7 = U5 - U6&lN + int64(uint64(Vm)>>(uint(fJ)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+52))) = uint32(as7)
	as8 = Vl - Vm&lM
	*(*uint32)(unsafe.Add(a, uint32(Db))) = uint32(as8)
	Dk = b + 48
	Dl = b + 72
	Dm = b + 60
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	cp = 1
	dw = base.I64_extend_i32_s(Dn << (uint(cp) % 32))
	xf = base.I64_extend_i32_s(Dn)
	Do = b + 64
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)))
	dx = base.I64_extend_i32_s(Dp)
	Dq = b + 56
	Dr = *(*int32)(unsafe.Add(a, uint32(Dq)))
	jg = base.I64_extend_i32_s(Dr << (uint(cp) % 32))
	Ds = b + 68
	te = *(*int32)(unsafe.Add(a, uint32(Ds)))
	jh = base.I64_extend_i32_s(te << (uint(cp) % 32))
	Dt = b + 52
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	H = base.I64_extend_i32_s(Du << (uint(cp) % 32))
	tf = *(*int32)(unsafe.Add(a, uint32(Dl)))
	fK = base.I64_extend_i32_s(tf)
	Dv = *(*int32)(unsafe.Add(a, uint32(Dk)))
	I = base.I64_extend_i32_s(Dv << (uint(cp) % 32))
	Dw = b + 80
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)))
	Dy = 19
	fL = base.I64_extend_i32_s(Dx * Dy)
	qW = base.I64_extend_i32_s(Dx)
	Dz = b + 84
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)))
	tg = 38
	J = base.I64_extend_i32_s(DA * tg)
	DB = b + 76
	th = *(*int32)(unsafe.Add(a, uint32(DB)))
	xg = base.I64_extend_i32_s(th << (uint(cp) % 32))
	qX = base.I64_extend_i32_s(te)
	lO = base.I64_extend_i32_s(Dr)
	lP = base.I64_extend_i32_s(th * tg)
	xh = base.I64_extend_i32_s(th)
	Vn = H*dw + lO*lO + I*dx + lP*xh + fL*base.I64_extend_i32_s(tf<<(uint(cp)%32)) + J*jh
	fM = 33554432
	Vo = Vn + fM
	fN = 26
	Vp = H*dx + jg*xf + qX*I + fL*xg + J*fK + Vo>>(uint(fN)%64)
	lQ = 16777216
	Vq = Vp + lQ
	lR = 25
	Vr = dw*xf + dx*jg + jh*H + fK*I + fL*qW + J*xg + Vq>>(uint(lR)%64)
	Vs = Vr + fM
	lS = 4227858432
	as9 = Vr - Vs&lS
	*(*uint32)(unsafe.Add(a, uint32(Dl))) = uint32(as9)
	Vt = base.I64_extend_i32_s(Du)
	xi = base.I64_extend_i32_s(tf * Dy)
	xj = base.I64_extend_i32_s(Dp << (uint(cp) % 32))
	Vu = base.I64_extend_i32_s(Dv)
	Vv = base.I64_extend_i32_s(te*tg)*qX + Vu*Vu + xi*xj + dw*lP + fL*jg + H*J
	Vw = Vv + fM
	Vx = jh*xi + I*Vt + dx*lP + fL*dw + J*lO + Vw>>(uint(fN)%64)
	Vy = Vx + lQ
	Vz = I*lO + H*Vt + xi*fK + jh*lP + fL*xj + J*dw + Vy>>(uint(lR)%64)
	VA = Vz + fM
	ata = Vz - VA&lS
	*(*uint32)(unsafe.Add(a, uint32(Dq))) = uint32(ata)
	VB = jg*qX + dx*dw + H*fK + I*xh + J*qW + Vs>>(uint(fN)%64)
	VC = VB + lQ
	lT = 4261412864
	atb = VB - VC&lT
	*(*uint32)(unsafe.Add(a, uint32(DB))) = uint32(atb)
	VD = I*xf + H*lO + fK*lP + fL*jh + J*dx + VA>>(uint(fN)%64)
	VE = VD + lQ
	atc = VD - VE&lT
	*(*uint32)(unsafe.Add(a, uint32(Dm))) = uint32(atc)
	VF = base.I64_extend_i32_s(DA)
	VG = fK*jg + dx*dx + dw*jh + H*xg + I*qW + J*VF + VC>>(uint(lR)%64)
	VH = VG + fM
	atd = VG - VH&lS
	*(*uint32)(unsafe.Add(a, uint32(Dw))) = uint32(atd)
	VI = -67108864
	VJ = Vn - Vo&VI + VE>>(uint(lR)%64)
	VK = VJ + fM
	ate = Vp - Vq&lT + int64(uint64(VK)>>(uint(fN)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ds))) = uint32(ate)
	atf = VJ - VK&lS
	*(*uint32)(unsafe.Add(a, uint32(Do))) = uint32(atf)
	VL = dw*fK + qX*xj + jg*xh + H*qW + I*VF + VH>>(uint(fN)%64)
	VM = VL + lQ
	atg = VL - VM&lT
	*(*uint32)(unsafe.Add(a, uint32(Dz))) = uint32(atg)
	VN = Vv - Vw&VI + VM>>(uint(lR)%64)*19
	VO = VN + fM
	ath = Vx - Vy&lT + int64(uint64(VO)>>(uint(fN)%64))
	*(*uint32)(unsafe.Add(a, uint32(Dt))) = uint32(ath)
	ati = VN - VO&lS
	*(*uint32)(unsafe.Add(a, uint32(Dk))) = uint32(ati)
	DC = b + 48
	DD = b + 72
	DE = b + 60
	DF = *(*int32)(unsafe.Add(a, uint32(DE)))
	cq = 1
	dy = base.I64_extend_i32_s(DF << (uint(cq) % 32))
	xk = base.I64_extend_i32_s(DF)
	DG = b + 64
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	dz = base.I64_extend_i32_s(DH)
	DI = b + 56
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	ji = base.I64_extend_i32_s(DJ << (uint(cq) % 32))
	DK = b + 68
	ti = *(*int32)(unsafe.Add(a, uint32(DK)))
	jj = base.I64_extend_i32_s(ti << (uint(cq) % 32))
	DL = b + 52
	DM = *(*int32)(unsafe.Add(a, uint32(DL)))
	K = base.I64_extend_i32_s(DM << (uint(cq) % 32))
	tj = *(*int32)(unsafe.Add(a, uint32(DD)))
	fO = base.I64_extend_i32_s(tj)
	DN = *(*int32)(unsafe.Add(a, uint32(DC)))
	L = base.I64_extend_i32_s(DN << (uint(cq) % 32))
	DO = b + 80
	DP = *(*int32)(unsafe.Add(a, uint32(DO)))
	DQ = 19
	fP = base.I64_extend_i32_s(DP * DQ)
	qY = base.I64_extend_i32_s(DP)
	DR = b + 84
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	tk = 38
	N = base.I64_extend_i32_s(DS * tk)
	DT = b + 76
	tl = *(*int32)(unsafe.Add(a, uint32(DT)))
	xl = base.I64_extend_i32_s(tl << (uint(cq) % 32))
	qZ = base.I64_extend_i32_s(ti)
	lU = base.I64_extend_i32_s(DJ)
	lV = base.I64_extend_i32_s(tl * tk)
	xm = base.I64_extend_i32_s(tl)
	VP = K*dy + lU*lU + L*dz + lV*xm + fP*base.I64_extend_i32_s(tj<<(uint(cq)%32)) + N*jj
	fQ = 33554432
	VQ = VP + fQ
	fR = 26
	VR = K*dz + ji*xk + qZ*L + fP*xl + N*fO + VQ>>(uint(fR)%64)
	lW = 16777216
	VS = VR + lW
	lX = 25
	VT = dy*xk + dz*ji + jj*K + fO*L + fP*qY + N*xl + VS>>(uint(lX)%64)
	VU = VT + fQ
	lY = 4227858432
	atj = VT - VU&lY
	*(*uint32)(unsafe.Add(a, uint32(DD))) = uint32(atj)
	VV = base.I64_extend_i32_s(DM)
	xn = base.I64_extend_i32_s(tj * DQ)
	xo = base.I64_extend_i32_s(DH << (uint(cq) % 32))
	VW = base.I64_extend_i32_s(DN)
	VX = base.I64_extend_i32_s(ti*tk)*qZ + VW*VW + xn*xo + dy*lV + fP*ji + K*N
	VY = VX + fQ
	VZ = jj*xn + L*VV + dz*lV + fP*dy + N*lU + VY>>(uint(fR)%64)
	V0 = VZ + lW
	V1 = L*lU + K*VV + xn*fO + jj*lV + fP*xo + N*dy + V0>>(uint(lX)%64)
	V2 = V1 + fQ
	atk = V1 - V2&lY
	*(*uint32)(unsafe.Add(a, uint32(DI))) = uint32(atk)
	V3 = ji*qZ + dz*dy + K*fO + L*xm + N*qY + VU>>(uint(fR)%64)
	V4 = V3 + lW
	lZ = 4261412864
	atl = V3 - V4&lZ
	*(*uint32)(unsafe.Add(a, uint32(DT))) = uint32(atl)
	V5 = L*xk + K*lU + fO*lV + fP*jj + N*dz + V2>>(uint(fR)%64)
	V6 = V5 + lW
	atm = V5 - V6&lZ
	*(*uint32)(unsafe.Add(a, uint32(DE))) = uint32(atm)
	V7 = base.I64_extend_i32_s(DS)
	V8 = fO*ji + dz*dz + dy*jj + K*xl + L*qY + N*V7 + V4>>(uint(lX)%64)
	V9 = V8 + fQ
	atn = V8 - V9&lY
	*(*uint32)(unsafe.Add(a, uint32(DO))) = uint32(atn)
	Wa = -67108864
	Wb = VP - VQ&Wa + V6>>(uint(lX)%64)
	Wc = Wb + fQ
	ato = VR - VS&lZ + int64(uint64(Wc)>>(uint(fR)%64))
	*(*uint32)(unsafe.Add(a, uint32(DK))) = uint32(ato)
	atp = Wb - Wc&lY
	*(*uint32)(unsafe.Add(a, uint32(DG))) = uint32(atp)
	Wd = dy*fO + qZ*xo + ji*xm + K*qY + L*V7 + V9>>(uint(fR)%64)
	We = Wd + lW
	atq = Wd - We&lZ
	*(*uint32)(unsafe.Add(a, uint32(DR))) = uint32(atq)
	Wf = VX - VY&Wa + We>>(uint(lX)%64)*19
	Wg = Wf + fQ
	atr = VZ - V0&lZ + int64(uint64(Wg)>>(uint(fR)%64))
	*(*uint32)(unsafe.Add(a, uint32(DL))) = uint32(atr)
	ats = Wf - Wg&lY
	*(*uint32)(unsafe.Add(a, uint32(DC))) = uint32(ats)
	DU = b + 48
	DV = b + 72
	DW = b + 60
	DX = *(*int32)(unsafe.Add(a, uint32(DW)))
	cr = 1
	dA = base.I64_extend_i32_s(DX << (uint(cr) % 32))
	xp = base.I64_extend_i32_s(DX)
	DY = b + 64
	DZ = *(*int32)(unsafe.Add(a, uint32(DY)))
	dB = base.I64_extend_i32_s(DZ)
	D0 = b + 56
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	jk = base.I64_extend_i32_s(D1 << (uint(cr) % 32))
	D2 = b + 68
	tm = *(*int32)(unsafe.Add(a, uint32(D2)))
	jl = base.I64_extend_i32_s(tm << (uint(cr) % 32))
	D3 = b + 52
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	O = base.I64_extend_i32_s(D4 << (uint(cr) % 32))
	tn = *(*int32)(unsafe.Add(a, uint32(DV)))
	fS = base.I64_extend_i32_s(tn)
	D5 = *(*int32)(unsafe.Add(a, uint32(DU)))
	P = base.I64_extend_i32_s(D5 << (uint(cr) % 32))
	D6 = b + 80
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)))
	D8 = 19
	fT = base.I64_extend_i32_s(D7 * D8)
	q0 = base.I64_extend_i32_s(D7)
	D9 = b + 84
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)))
	to = 38
	Q = base.I64_extend_i32_s(Ea * to)
	Eb = b + 76
	tp = *(*int32)(unsafe.Add(a, uint32(Eb)))
	xq = base.I64_extend_i32_s(tp << (uint(cr) % 32))
	q1 = base.I64_extend_i32_s(tm)
	l2 = base.I64_extend_i32_s(D1)
	l3 = base.I64_extend_i32_s(tp * to)
	xr = base.I64_extend_i32_s(tp)
	Wh = O*dA + l2*l2 + P*dB + l3*xr + fT*base.I64_extend_i32_s(tn<<(uint(cr)%32)) + Q*jl
	fU = 33554432
	Wi = Wh + fU
	fV = 26
	Wj = O*dB + jk*xp + q1*P + fT*xq + Q*fS + Wi>>(uint(fV)%64)
	l4 = 16777216
	Wk = Wj + l4
	l5 = 25
	Wl = dA*xp + dB*jk + jl*O + fS*P + fT*q0 + Q*xq + Wk>>(uint(l5)%64)
	Wm = Wl + fU
	l6 = 4227858432
	att = Wl - Wm&l6
	*(*uint32)(unsafe.Add(a, uint32(DV))) = uint32(att)
	Wn = base.I64_extend_i32_s(D4)
	xs = base.I64_extend_i32_s(tn * D8)
	xt = base.I64_extend_i32_s(DZ << (uint(cr) % 32))
	Wo = base.I64_extend_i32_s(D5)
	Wp = base.I64_extend_i32_s(tm*to)*q1 + Wo*Wo + xs*xt + dA*l3 + fT*jk + O*Q
	Wq = Wp + fU
	Wr = jl*xs + P*Wn + dB*l3 + fT*dA + Q*l2 + Wq>>(uint(fV)%64)
	Ws = Wr + l4
	Wt = P*l2 + O*Wn + xs*fS + jl*l3 + fT*xt + Q*dA + Ws>>(uint(l5)%64)
	Wu = Wt + fU
	atu = Wt - Wu&l6
	*(*uint32)(unsafe.Add(a, uint32(D0))) = uint32(atu)
	Wv = jk*q1 + dB*dA + O*fS + P*xr + Q*q0 + Wm>>(uint(fV)%64)
	Ww = Wv + l4
	l7 = 4261412864
	atv = Wv - Ww&l7
	*(*uint32)(unsafe.Add(a, uint32(Eb))) = uint32(atv)
	Wx = P*xp + O*l2 + fS*l3 + fT*jl + Q*dB + Wu>>(uint(fV)%64)
	Wy = Wx + l4
	atw = Wx - Wy&l7
	*(*uint32)(unsafe.Add(a, uint32(DW))) = uint32(atw)
	Wz = base.I64_extend_i32_s(Ea)
	WA = fS*jk + dB*dB + dA*jl + O*xq + P*q0 + Q*Wz + Ww>>(uint(l5)%64)
	WB = WA + fU
	atx = WA - WB&l6
	*(*uint32)(unsafe.Add(a, uint32(D6))) = uint32(atx)
	WC = -67108864
	WD = Wh - Wi&WC + Wy>>(uint(l5)%64)
	WE = WD + fU
	aty = Wj - Wk&l7 + int64(uint64(WE)>>(uint(fV)%64))
	*(*uint32)(unsafe.Add(a, uint32(D2))) = uint32(aty)
	atz = WD - WE&l6
	*(*uint32)(unsafe.Add(a, uint32(DY))) = uint32(atz)
	WF = dA*fS + q1*xt + jk*xr + O*q0 + P*Wz + WB>>(uint(fV)%64)
	WG = WF + l4
	atA = WF - WG&l7
	*(*uint32)(unsafe.Add(a, uint32(D9))) = uint32(atA)
	WH = Wp - Wq&WC + WG>>(uint(l5)%64)*19
	WI = WH + fU
	atB = Wr - Ws&l7 + int64(uint64(WI)>>(uint(fV)%64))
	*(*uint32)(unsafe.Add(a, uint32(D3))) = uint32(atB)
	atC = WH - WI&l6
	*(*uint32)(unsafe.Add(a, uint32(DU))) = uint32(atC)
	Ec = b + 48
	Ed = b + 72
	Ee = b + 60
	Ef = *(*int32)(unsafe.Add(a, uint32(Ee)))
	cs = 1
	dC = base.I64_extend_i32_s(Ef << (uint(cs) % 32))
	xu = base.I64_extend_i32_s(Ef)
	Eg = b + 64
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)))
	dD = base.I64_extend_i32_s(Eh)
	Ei = b + 56
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)))
	jm = base.I64_extend_i32_s(Ej << (uint(cs) % 32))
	Ek = b + 68
	tq = *(*int32)(unsafe.Add(a, uint32(Ek)))
	jn = base.I64_extend_i32_s(tq << (uint(cs) % 32))
	El = b + 52
	Em = *(*int32)(unsafe.Add(a, uint32(El)))
	R = base.I64_extend_i32_s(Em << (uint(cs) % 32))
	tr = *(*int32)(unsafe.Add(a, uint32(Ed)))
	fW = base.I64_extend_i32_s(tr)
	En = *(*int32)(unsafe.Add(a, uint32(Ec)))
	S = base.I64_extend_i32_s(En << (uint(cs) % 32))
	Eo = b + 80
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)))
	Eq = 19
	fX = base.I64_extend_i32_s(Ep * Eq)
	q2 = base.I64_extend_i32_s(Ep)
	Er = b + 84
	Es = *(*int32)(unsafe.Add(a, uint32(Er)))
	ts = 38
	T = base.I64_extend_i32_s(Es * ts)
	Et = b + 76
	tt = *(*int32)(unsafe.Add(a, uint32(Et)))
	xv = base.I64_extend_i32_s(tt << (uint(cs) % 32))
	q3 = base.I64_extend_i32_s(tq)
	l8 = base.I64_extend_i32_s(Ej)
	l9 = base.I64_extend_i32_s(tt * ts)
	xw = base.I64_extend_i32_s(tt)
	WJ = R*dC + l8*l8 + S*dD + l9*xw + fX*base.I64_extend_i32_s(tr<<(uint(cs)%32)) + T*jn
	fY = 33554432
	WK = WJ + fY
	fZ = 26
	WL = R*dD + jm*xu + q3*S + fX*xv + T*fW + WK>>(uint(fZ)%64)
	ma = 16777216
	WM = WL + ma
	mb = 25
	WN = dC*xu + dD*jm + jn*R + fW*S + fX*q2 + T*xv + WM>>(uint(mb)%64)
	WO = WN + fY
	mc = 4227858432
	atD = WN - WO&mc
	*(*uint32)(unsafe.Add(a, uint32(Ed))) = uint32(atD)
	WP = base.I64_extend_i32_s(Em)
	xx = base.I64_extend_i32_s(tr * Eq)
	xy = base.I64_extend_i32_s(Eh << (uint(cs) % 32))
	WQ = base.I64_extend_i32_s(En)
	WR = base.I64_extend_i32_s(tq*ts)*q3 + WQ*WQ + xx*xy + dC*l9 + fX*jm + R*T
	WS = WR + fY
	WT = jn*xx + S*WP + dD*l9 + fX*dC + T*l8 + WS>>(uint(fZ)%64)
	WU = WT + ma
	WV = S*l8 + R*WP + xx*fW + jn*l9 + fX*xy + T*dC + WU>>(uint(mb)%64)
	WW = WV + fY
	atE = WV - WW&mc
	*(*uint32)(unsafe.Add(a, uint32(Ei))) = uint32(atE)
	WX = jm*q3 + dD*dC + R*fW + S*xw + T*q2 + WO>>(uint(fZ)%64)
	WY = WX + ma
	md = 4261412864
	atF = WX - WY&md
	*(*uint32)(unsafe.Add(a, uint32(Et))) = uint32(atF)
	WZ = S*xu + R*l8 + fW*l9 + fX*jn + T*dD + WW>>(uint(fZ)%64)
	W0 = WZ + ma
	atG = WZ - W0&md
	*(*uint32)(unsafe.Add(a, uint32(Ee))) = uint32(atG)
	W1 = base.I64_extend_i32_s(Es)
	W2 = fW*jm + dD*dD + dC*jn + R*xv + S*q2 + T*W1 + WY>>(uint(mb)%64)
	W3 = W2 + fY
	atH = W2 - W3&mc
	*(*uint32)(unsafe.Add(a, uint32(Eo))) = uint32(atH)
	W4 = -67108864
	W5 = WJ - WK&W4 + W0>>(uint(mb)%64)
	W6 = W5 + fY
	atI = WL - WM&md + int64(uint64(W6)>>(uint(fZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ek))) = uint32(atI)
	atJ = W5 - W6&mc
	*(*uint32)(unsafe.Add(a, uint32(Eg))) = uint32(atJ)
	W7 = dC*fW + q3*xy + jm*xw + R*q2 + S*W1 + W3>>(uint(fZ)%64)
	W8 = W7 + ma
	atK = W7 - W8&md
	*(*uint32)(unsafe.Add(a, uint32(Er))) = uint32(atK)
	W9 = WR - WS&W4 + W8>>(uint(mb)%64)*19
	Xa = W9 + fY
	atL = WT - WU&md + int64(uint64(Xa)>>(uint(fZ)%64))
	*(*uint32)(unsafe.Add(a, uint32(El))) = uint32(atL)
	atM = W9 - Xa&mc
	*(*uint32)(unsafe.Add(a, uint32(Ec))) = uint32(atM)
	Eu = b + 48
	Ev = b + 72
	Ew = b + 60
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)))
	ct = 1
	dE = base.I64_extend_i32_s(Ex << (uint(ct) % 32))
	xz = base.I64_extend_i32_s(Ex)
	Ey = b + 64
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	dF = base.I64_extend_i32_s(Ez)
	EA = b + 56
	EB = *(*int32)(unsafe.Add(a, uint32(EA)))
	jo = base.I64_extend_i32_s(EB << (uint(ct) % 32))
	EC = b + 68
	tu = *(*int32)(unsafe.Add(a, uint32(EC)))
	jp = base.I64_extend_i32_s(tu << (uint(ct) % 32))
	ED = b + 52
	EE = *(*int32)(unsafe.Add(a, uint32(ED)))
	U = base.I64_extend_i32_s(EE << (uint(ct) % 32))
	tv = *(*int32)(unsafe.Add(a, uint32(Ev)))
	f0 = base.I64_extend_i32_s(tv)
	EF = *(*int32)(unsafe.Add(a, uint32(Eu)))
	V = base.I64_extend_i32_s(EF << (uint(ct) % 32))
	EG = b + 80
	EH = *(*int32)(unsafe.Add(a, uint32(EG)))
	EI = 19
	f1 = base.I64_extend_i32_s(EH * EI)
	q4 = base.I64_extend_i32_s(EH)
	EJ = b + 84
	EK = *(*int32)(unsafe.Add(a, uint32(EJ)))
	tw = 38
	W = base.I64_extend_i32_s(EK * tw)
	EL = b + 76
	tx = *(*int32)(unsafe.Add(a, uint32(EL)))
	xA = base.I64_extend_i32_s(tx << (uint(ct) % 32))
	q5 = base.I64_extend_i32_s(tu)
	me = base.I64_extend_i32_s(EB)
	mf = base.I64_extend_i32_s(tx * tw)
	xB = base.I64_extend_i32_s(tx)
	Xb = U*dE + me*me + V*dF + mf*xB + f1*base.I64_extend_i32_s(tv<<(uint(ct)%32)) + W*jp
	f2 = 33554432
	Xc = Xb + f2
	f3 = 26
	Xd = U*dF + jo*xz + q5*V + f1*xA + W*f0 + Xc>>(uint(f3)%64)
	mg = 16777216
	Xe = Xd + mg
	mh = 25
	Xf = dE*xz + dF*jo + jp*U + f0*V + f1*q4 + W*xA + Xe>>(uint(mh)%64)
	Xg = Xf + f2
	mi = 4227858432
	atN = Xf - Xg&mi
	*(*uint32)(unsafe.Add(a, uint32(Ev))) = uint32(atN)
	Xh = base.I64_extend_i32_s(EE)
	xC = base.I64_extend_i32_s(tv * EI)
	xD = base.I64_extend_i32_s(Ez << (uint(ct) % 32))
	Xi = base.I64_extend_i32_s(EF)
	Xj = base.I64_extend_i32_s(tu*tw)*q5 + Xi*Xi + xC*xD + dE*mf + f1*jo + U*W
	Xk = Xj + f2
	Xl = jp*xC + V*Xh + dF*mf + f1*dE + W*me + Xk>>(uint(f3)%64)
	Xm = Xl + mg
	Xn = V*me + U*Xh + xC*f0 + jp*mf + f1*xD + W*dE + Xm>>(uint(mh)%64)
	Xo = Xn + f2
	atO = Xn - Xo&mi
	*(*uint32)(unsafe.Add(a, uint32(EA))) = uint32(atO)
	Xp = jo*q5 + dF*dE + U*f0 + V*xB + W*q4 + Xg>>(uint(f3)%64)
	Xq = Xp + mg
	mj = 4261412864
	atP = Xp - Xq&mj
	*(*uint32)(unsafe.Add(a, uint32(EL))) = uint32(atP)
	Xr = V*xz + U*me + f0*mf + f1*jp + W*dF + Xo>>(uint(f3)%64)
	Xs = Xr + mg
	atQ = Xr - Xs&mj
	*(*uint32)(unsafe.Add(a, uint32(Ew))) = uint32(atQ)
	Xt = base.I64_extend_i32_s(EK)
	Xu = f0*jo + dF*dF + dE*jp + U*xA + V*q4 + W*Xt + Xq>>(uint(mh)%64)
	Xv = Xu + f2
	atR = Xu - Xv&mi
	*(*uint32)(unsafe.Add(a, uint32(EG))) = uint32(atR)
	Xw = -67108864
	Xx = Xb - Xc&Xw + Xs>>(uint(mh)%64)
	Xy = Xx + f2
	atS = Xd - Xe&mj + int64(uint64(Xy)>>(uint(f3)%64))
	*(*uint32)(unsafe.Add(a, uint32(EC))) = uint32(atS)
	atT = Xx - Xy&mi
	*(*uint32)(unsafe.Add(a, uint32(Ey))) = uint32(atT)
	Xz = dE*f0 + q5*xD + jo*xB + U*q4 + V*Xt + Xv>>(uint(f3)%64)
	XA = Xz + mg
	atU = Xz - XA&mj
	*(*uint32)(unsafe.Add(a, uint32(EJ))) = uint32(atU)
	XB = Xj - Xk&Xw + XA>>(uint(mh)%64)*19
	XC = XB + f2
	atV = Xl - Xm&mj + int64(uint64(XC)>>(uint(f3)%64))
	*(*uint32)(unsafe.Add(a, uint32(ED))) = uint32(atV)
	atW = XB - XC&mi
	*(*uint32)(unsafe.Add(a, uint32(Eu))) = uint32(atW)
	EM = b + 48
	EN = b + 72
	EO = b + 60
	EP = *(*int32)(unsafe.Add(a, uint32(EO)))
	cu = 1
	dG = base.I64_extend_i32_s(EP << (uint(cu) % 32))
	xE = base.I64_extend_i32_s(EP)
	EQ = b + 64
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)))
	dH = base.I64_extend_i32_s(ER)
	ES = b + 56
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	jq = base.I64_extend_i32_s(ET << (uint(cu) % 32))
	EU = b + 68
	ty = *(*int32)(unsafe.Add(a, uint32(EU)))
	jr = base.I64_extend_i32_s(ty << (uint(cu) % 32))
	EV = b + 52
	EW = *(*int32)(unsafe.Add(a, uint32(EV)))
	X = base.I64_extend_i32_s(EW << (uint(cu) % 32))
	tz = *(*int32)(unsafe.Add(a, uint32(EN)))
	f4 = base.I64_extend_i32_s(tz)
	EX = *(*int32)(unsafe.Add(a, uint32(EM)))
	Y = base.I64_extend_i32_s(EX << (uint(cu) % 32))
	EY = b + 80
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)))
	E0 = 19
	f5 = base.I64_extend_i32_s(EZ * E0)
	q6 = base.I64_extend_i32_s(EZ)
	E1 = b + 84
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)))
	tA = 38
	Z = base.I64_extend_i32_s(E2 * tA)
	E3 = b + 76
	tB = *(*int32)(unsafe.Add(a, uint32(E3)))
	xF = base.I64_extend_i32_s(tB << (uint(cu) % 32))
	q7 = base.I64_extend_i32_s(ty)
	mk = base.I64_extend_i32_s(ET)
	ml = base.I64_extend_i32_s(tB * tA)
	xG = base.I64_extend_i32_s(tB)
	XD = X*dG + mk*mk + Y*dH + ml*xG + f5*base.I64_extend_i32_s(tz<<(uint(cu)%32)) + Z*jr
	f6 = 33554432
	XE = XD + f6
	f7 = 26
	XF = X*dH + jq*xE + q7*Y + f5*xF + Z*f4 + XE>>(uint(f7)%64)
	mm = 16777216
	XG = XF + mm
	mn = 25
	XH = dG*xE + dH*jq + jr*X + f4*Y + f5*q6 + Z*xF + XG>>(uint(mn)%64)
	XI = XH + f6
	mo = 4227858432
	atX = XH - XI&mo
	*(*uint32)(unsafe.Add(a, uint32(EN))) = uint32(atX)
	XJ = base.I64_extend_i32_s(EW)
	xH = base.I64_extend_i32_s(tz * E0)
	xI = base.I64_extend_i32_s(ER << (uint(cu) % 32))
	XK = base.I64_extend_i32_s(EX)
	XL = base.I64_extend_i32_s(ty*tA)*q7 + XK*XK + xH*xI + dG*ml + f5*jq + X*Z
	XM = XL + f6
	XN = jr*xH + Y*XJ + dH*ml + f5*dG + Z*mk + XM>>(uint(f7)%64)
	XO = XN + mm
	XP = Y*mk + X*XJ + xH*f4 + jr*ml + f5*xI + Z*dG + XO>>(uint(mn)%64)
	XQ = XP + f6
	atY = XP - XQ&mo
	*(*uint32)(unsafe.Add(a, uint32(ES))) = uint32(atY)
	XR = jq*q7 + dH*dG + X*f4 + Y*xG + Z*q6 + XI>>(uint(f7)%64)
	XS = XR + mm
	mp = 4261412864
	atZ = XR - XS&mp
	*(*uint32)(unsafe.Add(a, uint32(E3))) = uint32(atZ)
	XT = Y*xE + X*mk + f4*ml + f5*jr + Z*dH + XQ>>(uint(f7)%64)
	XU = XT + mm
	at0 = XT - XU&mp
	*(*uint32)(unsafe.Add(a, uint32(EO))) = uint32(at0)
	XV = base.I64_extend_i32_s(E2)
	XW = f4*jq + dH*dH + dG*jr + X*xF + Y*q6 + Z*XV + XS>>(uint(mn)%64)
	XX = XW + f6
	at1 = XW - XX&mo
	*(*uint32)(unsafe.Add(a, uint32(EY))) = uint32(at1)
	XY = -67108864
	XZ = XD - XE&XY + XU>>(uint(mn)%64)
	X0 = XZ + f6
	at2 = XF - XG&mp + int64(uint64(X0)>>(uint(f7)%64))
	*(*uint32)(unsafe.Add(a, uint32(EU))) = uint32(at2)
	at3 = XZ - X0&mo
	*(*uint32)(unsafe.Add(a, uint32(EQ))) = uint32(at3)
	X1 = dG*f4 + q7*xI + jq*xG + X*q6 + Y*XV + XX>>(uint(f7)%64)
	X2 = X1 + mm
	at4 = X1 - X2&mp
	*(*uint32)(unsafe.Add(a, uint32(E1))) = uint32(at4)
	X3 = XL - XM&XY + X2>>(uint(mn)%64)*19
	X4 = X3 + f6
	at5 = XN - XO&mp + int64(uint64(X4)>>(uint(f7)%64))
	*(*uint32)(unsafe.Add(a, uint32(EV))) = uint32(at5)
	at6 = X3 - X4&mo
	*(*uint32)(unsafe.Add(a, uint32(EM))) = uint32(at6)
	E4 = b + 48
	E5 = b + 72
	E6 = b + 60
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)))
	cv = 1
	dI = base.I64_extend_i32_s(E7 << (uint(cv) % 32))
	xJ = base.I64_extend_i32_s(E7)
	E8 = b + 64
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)))
	dJ = base.I64_extend_i32_s(E9)
	Fa = b + 56
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)))
	js = base.I64_extend_i32_s(Fb << (uint(cv) % 32))
	Fc = b + 68
	tC = *(*int32)(unsafe.Add(a, uint32(Fc)))
	jt = base.I64_extend_i32_s(tC << (uint(cv) % 32))
	Fd = b + 52
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)))
	aa = base.I64_extend_i32_s(Fe << (uint(cv) % 32))
	tD = *(*int32)(unsafe.Add(a, uint32(E5)))
	f8 = base.I64_extend_i32_s(tD)
	Ff = *(*int32)(unsafe.Add(a, uint32(E4)))
	ab = base.I64_extend_i32_s(Ff << (uint(cv) % 32))
	Fg = b + 80
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	Fi = 19
	f9 = base.I64_extend_i32_s(Fh * Fi)
	q8 = base.I64_extend_i32_s(Fh)
	Fj = b + 84
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)))
	tE = 38
	ac = base.I64_extend_i32_s(Fk * tE)
	Fl = b + 76
	tF = *(*int32)(unsafe.Add(a, uint32(Fl)))
	xK = base.I64_extend_i32_s(tF << (uint(cv) % 32))
	q9 = base.I64_extend_i32_s(tC)
	mq = base.I64_extend_i32_s(Fb)
	mr = base.I64_extend_i32_s(tF * tE)
	xL = base.I64_extend_i32_s(tF)
	X5 = aa*dI + mq*mq + ab*dJ + mr*xL + f9*base.I64_extend_i32_s(tD<<(uint(cv)%32)) + ac*jt
	ga = 33554432
	X6 = X5 + ga
	gb = 26
	X7 = aa*dJ + js*xJ + q9*ab + f9*xK + ac*f8 + X6>>(uint(gb)%64)
	ms = 16777216
	X8 = X7 + ms
	mt = 25
	X9 = dI*xJ + dJ*js + jt*aa + f8*ab + f9*q8 + ac*xK + X8>>(uint(mt)%64)
	Ya = X9 + ga
	mu = 4227858432
	at7 = X9 - Ya&mu
	*(*uint32)(unsafe.Add(a, uint32(E5))) = uint32(at7)
	Yb = base.I64_extend_i32_s(Fe)
	xM = base.I64_extend_i32_s(tD * Fi)
	xN = base.I64_extend_i32_s(E9 << (uint(cv) % 32))
	Yc = base.I64_extend_i32_s(Ff)
	Yd = base.I64_extend_i32_s(tC*tE)*q9 + Yc*Yc + xM*xN + dI*mr + f9*js + aa*ac
	Ye = Yd + ga
	Yf = jt*xM + ab*Yb + dJ*mr + f9*dI + ac*mq + Ye>>(uint(gb)%64)
	Yg = Yf + ms
	Yh = ab*mq + aa*Yb + xM*f8 + jt*mr + f9*xN + ac*dI + Yg>>(uint(mt)%64)
	Yi = Yh + ga
	at8 = Yh - Yi&mu
	*(*uint32)(unsafe.Add(a, uint32(Fa))) = uint32(at8)
	Yj = js*q9 + dJ*dI + aa*f8 + ab*xL + ac*q8 + Ya>>(uint(gb)%64)
	Yk = Yj + ms
	mv = 4261412864
	at9 = Yj - Yk&mv
	*(*uint32)(unsafe.Add(a, uint32(Fl))) = uint32(at9)
	Yl = ab*xJ + aa*mq + f8*mr + f9*jt + ac*dJ + Yi>>(uint(gb)%64)
	Ym = Yl + ms
	aua = Yl - Ym&mv
	*(*uint32)(unsafe.Add(a, uint32(E6))) = uint32(aua)
	Yn = base.I64_extend_i32_s(Fk)
	Yo = f8*js + dJ*dJ + dI*jt + aa*xK + ab*q8 + ac*Yn + Yk>>(uint(mt)%64)
	Yp = Yo + ga
	aub = Yo - Yp&mu
	*(*uint32)(unsafe.Add(a, uint32(Fg))) = uint32(aub)
	Yq = -67108864
	Yr = X5 - X6&Yq + Ym>>(uint(mt)%64)
	Ys = Yr + ga
	auc = X7 - X8&mv + int64(uint64(Ys)>>(uint(gb)%64))
	*(*uint32)(unsafe.Add(a, uint32(Fc))) = uint32(auc)
	aud = Yr - Ys&mu
	*(*uint32)(unsafe.Add(a, uint32(E8))) = uint32(aud)
	Yt = dI*f8 + q9*xN + js*xL + aa*q8 + ab*Yn + Yp>>(uint(gb)%64)
	Yu = Yt + ms
	aue = Yt - Yu&mv
	*(*uint32)(unsafe.Add(a, uint32(Fj))) = uint32(aue)
	Yv = Yd - Ye&Yq + Yu>>(uint(mt)%64)*19
	Yw = Yv + ga
	auf = Yf - Yg&mv + int64(uint64(Yw)>>(uint(gb)%64))
	*(*uint32)(unsafe.Add(a, uint32(Fd))) = uint32(auf)
	aug = Yv - Yw&mu
	*(*uint32)(unsafe.Add(a, uint32(E4))) = uint32(aug)
	Fm = b + 48
	Fn = b + 72
	Fo = b + 60
	Fp = *(*int32)(unsafe.Add(a, uint32(Fo)))
	cw = 1
	dK = base.I64_extend_i32_s(Fp << (uint(cw) % 32))
	xO = base.I64_extend_i32_s(Fp)
	Fq = b + 64
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)))
	dL = base.I64_extend_i32_s(Fr)
	Fs = b + 56
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)))
	ju = base.I64_extend_i32_s(Ft << (uint(cw) % 32))
	Fu = b + 68
	tG = *(*int32)(unsafe.Add(a, uint32(Fu)))
	jv = base.I64_extend_i32_s(tG << (uint(cw) % 32))
	Fv = b + 52
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)))
	ad = base.I64_extend_i32_s(Fw << (uint(cw) % 32))
	tH = *(*int32)(unsafe.Add(a, uint32(Fn)))
	gc = base.I64_extend_i32_s(tH)
	Fx = *(*int32)(unsafe.Add(a, uint32(Fm)))
	ae = base.I64_extend_i32_s(Fx << (uint(cw) % 32))
	Fy = b + 80
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)))
	FA = 19
	gd = base.I64_extend_i32_s(Fz * FA)
	ra = base.I64_extend_i32_s(Fz)
	FB = b + 84
	FC = *(*int32)(unsafe.Add(a, uint32(FB)))
	tI = 38
	af = base.I64_extend_i32_s(FC * tI)
	FD = b + 76
	tJ = *(*int32)(unsafe.Add(a, uint32(FD)))
	xP = base.I64_extend_i32_s(tJ << (uint(cw) % 32))
	rb = base.I64_extend_i32_s(tG)
	mw = base.I64_extend_i32_s(Ft)
	mx = base.I64_extend_i32_s(tJ * tI)
	xQ = base.I64_extend_i32_s(tJ)
	Yx = ad*dK + mw*mw + ae*dL + mx*xQ + gd*base.I64_extend_i32_s(tH<<(uint(cw)%32)) + af*jv
	ge = 33554432
	Yy = Yx + ge
	gf = 26
	Yz = ad*dL + ju*xO + rb*ae + gd*xP + af*gc + Yy>>(uint(gf)%64)
	my = 16777216
	YA = Yz + my
	mz = 25
	YB = dK*xO + dL*ju + jv*ad + gc*ae + gd*ra + af*xP + YA>>(uint(mz)%64)
	YC = YB + ge
	mA = 4227858432
	auh = YB - YC&mA
	*(*uint32)(unsafe.Add(a, uint32(Fn))) = uint32(auh)
	YD = base.I64_extend_i32_s(Fw)
	xR = base.I64_extend_i32_s(tH * FA)
	xS = base.I64_extend_i32_s(Fr << (uint(cw) % 32))
	YE = base.I64_extend_i32_s(Fx)
	YF = base.I64_extend_i32_s(tG*tI)*rb + YE*YE + xR*xS + dK*mx + gd*ju + ad*af
	YG = YF + ge
	YH = jv*xR + ae*YD + dL*mx + gd*dK + af*mw + YG>>(uint(gf)%64)
	YI = YH + my
	YJ = ae*mw + ad*YD + xR*gc + jv*mx + gd*xS + af*dK + YI>>(uint(mz)%64)
	YK = YJ + ge
	aui = YJ - YK&mA
	*(*uint32)(unsafe.Add(a, uint32(Fs))) = uint32(aui)
	YL = ju*rb + dL*dK + ad*gc + ae*xQ + af*ra + YC>>(uint(gf)%64)
	YM = YL + my
	mB = 4261412864
	auj = YL - YM&mB
	*(*uint32)(unsafe.Add(a, uint32(FD))) = uint32(auj)
	YN = ae*xO + ad*mw + gc*mx + gd*jv + af*dL + YK>>(uint(gf)%64)
	YO = YN + my
	auk = YN - YO&mB
	*(*uint32)(unsafe.Add(a, uint32(Fo))) = uint32(auk)
	YP = base.I64_extend_i32_s(FC)
	YQ = gc*ju + dL*dL + dK*jv + ad*xP + ae*ra + af*YP + YM>>(uint(mz)%64)
	YR = YQ + ge
	aul = YQ - YR&mA
	*(*uint32)(unsafe.Add(a, uint32(Fy))) = uint32(aul)
	YS = -67108864
	YT = Yx - Yy&YS + YO>>(uint(mz)%64)
	YU = YT + ge
	aum = Yz - YA&mB + int64(uint64(YU)>>(uint(gf)%64))
	*(*uint32)(unsafe.Add(a, uint32(Fu))) = uint32(aum)
	aun = YT - YU&mA
	*(*uint32)(unsafe.Add(a, uint32(Fq))) = uint32(aun)
	YV = dK*gc + rb*xS + ju*xQ + ad*ra + ae*YP + YR>>(uint(gf)%64)
	YW = YV + my
	auo = YV - YW&mB
	*(*uint32)(unsafe.Add(a, uint32(FB))) = uint32(auo)
	YX = YF - YG&YS + YW>>(uint(mz)%64)*19
	YY = YX + ge
	aup = YH - YI&mB + int64(uint64(YY)>>(uint(gf)%64))
	*(*uint32)(unsafe.Add(a, uint32(Fv))) = uint32(aup)
	auq = YX - YY&mA
	*(*uint32)(unsafe.Add(a, uint32(Fm))) = uint32(auq)
	FE = b + 48
	FF = b + 72
	FG = b + 60
	FH = *(*int32)(unsafe.Add(a, uint32(FG)))
	cx = 1
	dM = base.I64_extend_i32_s(FH << (uint(cx) % 32))
	xT = base.I64_extend_i32_s(FH)
	FI = b + 64
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)))
	dN = base.I64_extend_i32_s(FJ)
	FK = b + 56
	FL = *(*int32)(unsafe.Add(a, uint32(FK)))
	jw = base.I64_extend_i32_s(FL << (uint(cx) % 32))
	FM = b + 68
	tK = *(*int32)(unsafe.Add(a, uint32(FM)))
	jx = base.I64_extend_i32_s(tK << (uint(cx) % 32))
	FN = b + 52
	FO = *(*int32)(unsafe.Add(a, uint32(FN)))
	ag = base.I64_extend_i32_s(FO << (uint(cx) % 32))
	tL = *(*int32)(unsafe.Add(a, uint32(FF)))
	gg = base.I64_extend_i32_s(tL)
	FP = *(*int32)(unsafe.Add(a, uint32(FE)))
	ah = base.I64_extend_i32_s(FP << (uint(cx) % 32))
	FQ = b + 80
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	FS = 19
	gh = base.I64_extend_i32_s(FR * FS)
	rc = base.I64_extend_i32_s(FR)
	FT = b + 84
	FU = *(*int32)(unsafe.Add(a, uint32(FT)))
	tM = 38
	ai = base.I64_extend_i32_s(FU * tM)
	FV = b + 76
	tN = *(*int32)(unsafe.Add(a, uint32(FV)))
	xU = base.I64_extend_i32_s(tN << (uint(cx) % 32))
	rd = base.I64_extend_i32_s(tK)
	mC = base.I64_extend_i32_s(FL)
	mD = base.I64_extend_i32_s(tN * tM)
	xV = base.I64_extend_i32_s(tN)
	YZ = ag*dM + mC*mC + ah*dN + mD*xV + gh*base.I64_extend_i32_s(tL<<(uint(cx)%32)) + ai*jx
	gi = 33554432
	Y0 = YZ + gi
	gj = 26
	Y1 = ag*dN + jw*xT + rd*ah + gh*xU + ai*gg + Y0>>(uint(gj)%64)
	mE = 16777216
	Y2 = Y1 + mE
	mF = 25
	Y3 = dM*xT + dN*jw + jx*ag + gg*ah + gh*rc + ai*xU + Y2>>(uint(mF)%64)
	Y4 = Y3 + gi
	mG = 4227858432
	aur = Y3 - Y4&mG
	*(*uint32)(unsafe.Add(a, uint32(FF))) = uint32(aur)
	Y5 = base.I64_extend_i32_s(FO)
	xW = base.I64_extend_i32_s(tL * FS)
	xX = base.I64_extend_i32_s(FJ << (uint(cx) % 32))
	Y6 = base.I64_extend_i32_s(FP)
	Y7 = base.I64_extend_i32_s(tK*tM)*rd + Y6*Y6 + xW*xX + dM*mD + gh*jw + ag*ai
	Y8 = Y7 + gi
	Y9 = jx*xW + ah*Y5 + dN*mD + gh*dM + ai*mC + Y8>>(uint(gj)%64)
	Za = Y9 + mE
	Zb = ah*mC + ag*Y5 + xW*gg + jx*mD + gh*xX + ai*dM + Za>>(uint(mF)%64)
	Zc = Zb + gi
	aus = Zb - Zc&mG
	*(*uint32)(unsafe.Add(a, uint32(FK))) = uint32(aus)
	Zd = jw*rd + dN*dM + ag*gg + ah*xV + ai*rc + Y4>>(uint(gj)%64)
	Ze = Zd + mE
	mH = 4261412864
	aut = Zd - Ze&mH
	*(*uint32)(unsafe.Add(a, uint32(FV))) = uint32(aut)
	Zf = ah*xT + ag*mC + gg*mD + gh*jx + ai*dN + Zc>>(uint(gj)%64)
	Zg = Zf + mE
	auu = Zf - Zg&mH
	*(*uint32)(unsafe.Add(a, uint32(FG))) = uint32(auu)
	Zh = base.I64_extend_i32_s(FU)
	Zi = gg*jw + dN*dN + dM*jx + ag*xU + ah*rc + ai*Zh + Ze>>(uint(mF)%64)
	Zj = Zi + gi
	auv = Zi - Zj&mG
	*(*uint32)(unsafe.Add(a, uint32(FQ))) = uint32(auv)
	Zk = -67108864
	Zl = YZ - Y0&Zk + Zg>>(uint(mF)%64)
	Zm = Zl + gi
	auw = Y1 - Y2&mH + int64(uint64(Zm)>>(uint(gj)%64))
	*(*uint32)(unsafe.Add(a, uint32(FM))) = uint32(auw)
	aux = Zl - Zm&mG
	*(*uint32)(unsafe.Add(a, uint32(FI))) = uint32(aux)
	Zn = dM*gg + rd*xX + jw*xV + ag*rc + ah*Zh + Zj>>(uint(gj)%64)
	Zo = Zn + mE
	auy = Zn - Zo&mH
	*(*uint32)(unsafe.Add(a, uint32(FT))) = uint32(auy)
	Zp = Y7 - Y8&Zk + Zo>>(uint(mF)%64)*19
	Zq = Zp + gi
	auz = Y9 - Za&mH + int64(uint64(Zq)>>(uint(gj)%64))
	*(*uint32)(unsafe.Add(a, uint32(FN))) = uint32(auz)
	auA = Zp - Zq&mG
	*(*uint32)(unsafe.Add(a, uint32(FE))) = uint32(auA)
	tO = b + 48
	Fn27416(m, tO, tO, b+96)
	a = m.M
	FW = *(*int32)(unsafe.Add(a, uint32(b+60)))
	cy = 1
	dO = base.I64_extend_i32_s(FW << (uint(cy) % 32))
	xY = base.I64_extend_i32_s(FW)
	FX = *(*int32)(unsafe.Add(a, uint32(b+64)))
	dP = base.I64_extend_i32_s(FX)
	FY = *(*int32)(unsafe.Add(a, uint32(b+56)))
	jy = base.I64_extend_i32_s(FY << (uint(cy) % 32))
	tP = *(*int32)(unsafe.Add(a, uint32(b+68)))
	jz = base.I64_extend_i32_s(tP << (uint(cy) % 32))
	FZ = *(*int32)(unsafe.Add(a, uint32(b+52)))
	aj = base.I64_extend_i32_s(FZ << (uint(cy) % 32))
	tQ = *(*int32)(unsafe.Add(a, uint32(b+72)))
	gk = base.I64_extend_i32_s(tQ)
	F0 = *(*int32)(unsafe.Add(a, uint32(tO)))
	ak = base.I64_extend_i32_s(F0 << (uint(cy) % 32))
	F1 = *(*int32)(unsafe.Add(a, uint32(b+80)))
	F2 = 19
	gl = base.I64_extend_i32_s(F1 * F2)
	re = base.I64_extend_i32_s(F1)
	F3 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	tR = 38
	al = base.I64_extend_i32_s(F3 * tR)
	tS = *(*int32)(unsafe.Add(a, uint32(b+76)))
	xZ = base.I64_extend_i32_s(tS << (uint(cy) % 32))
	rf = base.I64_extend_i32_s(tP)
	mI = base.I64_extend_i32_s(FY)
	mJ = base.I64_extend_i32_s(tS * tR)
	x0 = base.I64_extend_i32_s(tS)
	Zr = aj*dO + mI*mI + ak*dP + mJ*x0 + gl*base.I64_extend_i32_s(tQ<<(uint(cy)%32)) + al*jz
	gm = 33554432
	Zs = Zr + gm
	gn = 26
	Zt = aj*dP + jy*xY + rf*ak + gl*xZ + al*gk + Zs>>(uint(gn)%64)
	mK = 16777216
	Zu = Zt + mK
	mL = 25
	Zv = dO*xY + dP*jy + jz*aj + gk*ak + gl*re + al*xZ + Zu>>(uint(mL)%64)
	Zw = Zv + gm
	mM = 4227858432
	auB = Zv - Zw&mM
	*(*uint32)(unsafe.Add(a, uint32(b+24))) = uint32(auB)
	Zx = base.I64_extend_i32_s(FZ)
	x1 = base.I64_extend_i32_s(tQ * F2)
	x2 = base.I64_extend_i32_s(FX << (uint(cy) % 32))
	Zy = base.I64_extend_i32_s(F0)
	Zz = base.I64_extend_i32_s(tP*tR)*rf + Zy*Zy + x1*x2 + dO*mJ + gl*jy + aj*al
	ZA = Zz + gm
	ZB = jz*x1 + ak*Zx + dP*mJ + gl*dO + al*mI + ZA>>(uint(gn)%64)
	ZC = ZB + mK
	ZD = ak*mI + aj*Zx + x1*gk + jz*mJ + gl*x2 + al*dO + ZC>>(uint(mL)%64)
	ZE = ZD + gm
	auC = ZD - ZE&mM
	*(*uint32)(unsafe.Add(a, uint32(b+8))) = uint32(auC)
	ZF = jy*rf + dP*dO + aj*gk + ak*x0 + al*re + Zw>>(uint(gn)%64)
	ZG = ZF + mK
	mN = 4261412864
	auD = ZF - ZG&mN
	*(*uint32)(unsafe.Add(a, uint32(b+28))) = uint32(auD)
	ZH = ak*xY + aj*mI + gk*mJ + gl*jz + al*dP + ZE>>(uint(gn)%64)
	ZI = ZH + mK
	auE = ZH - ZI&mN
	*(*uint32)(unsafe.Add(a, uint32(b+12))) = uint32(auE)
	ZJ = base.I64_extend_i32_s(F3)
	ZK = gk*jy + dP*dP + dO*jz + aj*xZ + ak*re + al*ZJ + ZG>>(uint(mL)%64)
	ZL = ZK + gm
	auF = ZK - ZL&mM
	*(*uint32)(unsafe.Add(a, uint32(b+32))) = uint32(auF)
	ZM = -67108864
	ZN = Zr - Zs&ZM + ZI>>(uint(mL)%64)
	ZO = ZN + gm
	auG = Zt - Zu&mN + int64(uint64(ZO)>>(uint(gn)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+20))) = uint32(auG)
	auH = ZN - ZO&mM
	*(*uint32)(unsafe.Add(a, uint32(b+16))) = uint32(auH)
	ZP = dO*gk + rf*x2 + jy*x0 + aj*re + ak*ZJ + ZL>>(uint(gn)%64)
	ZQ = ZP + mK
	auI = ZP - ZQ&mN
	*(*uint32)(unsafe.Add(a, uint32(b+36))) = uint32(auI)
	ZR = Zz - ZA&ZM + ZQ>>(uint(mL)%64)*19
	ZS = ZR + gm
	auJ = ZB - ZC&mN + int64(uint64(ZS)>>(uint(gn)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+4))) = uint32(auJ)
	auK = ZR - ZS&mM
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(auK)
	F4 = b + 24
	F5 = b + 12
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	cz = 1
	dQ = base.I64_extend_i32_s(F6 << (uint(cz) % 32))
	x3 = base.I64_extend_i32_s(F6)
	F7 = b + 16
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)))
	dR = base.I64_extend_i32_s(F8)
	F9 = b + 8
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)))
	jA = base.I64_extend_i32_s(Ga << (uint(cz) % 32))
	Gb = b + 20
	tT = *(*int32)(unsafe.Add(a, uint32(Gb)))
	jB = base.I64_extend_i32_s(tT << (uint(cz) % 32))
	Gc = b + 4
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	am = base.I64_extend_i32_s(Gd << (uint(cz) % 32))
	tU = *(*int32)(unsafe.Add(a, uint32(F4)))
	gp = base.I64_extend_i32_s(tU)
	Ge = *(*int32)(unsafe.Add(a, uint32(b)))
	an = base.I64_extend_i32_s(Ge << (uint(cz) % 32))
	Gf = b + 32
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)))
	Gh = 19
	gq = base.I64_extend_i32_s(Gg * Gh)
	rg = base.I64_extend_i32_s(Gg)
	Gi = b + 36
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	tV = 38
	ao = base.I64_extend_i32_s(Gj * tV)
	Gk = b + 28
	tW = *(*int32)(unsafe.Add(a, uint32(Gk)))
	x4 = base.I64_extend_i32_s(tW << (uint(cz) % 32))
	rh = base.I64_extend_i32_s(tT)
	mO = base.I64_extend_i32_s(Ga)
	mP = base.I64_extend_i32_s(tW * tV)
	x5 = base.I64_extend_i32_s(tW)
	ZT = am*dQ + mO*mO + an*dR + mP*x5 + gq*base.I64_extend_i32_s(tU<<(uint(cz)%32)) + ao*jB
	gr = 33554432
	ZU = ZT + gr
	gs = 26
	ZV = am*dR + jA*x3 + rh*an + gq*x4 + ao*gp + ZU>>(uint(gs)%64)
	mQ = 16777216
	ZW = ZV + mQ
	mR = 25
	ZX = dQ*x3 + dR*jA + jB*am + gp*an + gq*rg + ao*x4 + ZW>>(uint(mR)%64)
	ZY = ZX + gr
	mS = 4227858432
	auL = ZX - ZY&mS
	*(*uint32)(unsafe.Add(a, uint32(F4))) = uint32(auL)
	ZZ = base.I64_extend_i32_s(Gd)
	x6 = base.I64_extend_i32_s(tU * Gh)
	x7 = base.I64_extend_i32_s(F8 << (uint(cz) % 32))
	Z0 = base.I64_extend_i32_s(Ge)
	Z1 = base.I64_extend_i32_s(tT*tV)*rh + Z0*Z0 + x6*x7 + dQ*mP + gq*jA + am*ao
	Z2 = Z1 + gr
	Z3 = jB*x6 + an*ZZ + dR*mP + gq*dQ + ao*mO + Z2>>(uint(gs)%64)
	Z4 = Z3 + mQ
	Z5 = an*mO + am*ZZ + x6*gp + jB*mP + gq*x7 + ao*dQ + Z4>>(uint(mR)%64)
	Z6 = Z5 + gr
	auM = Z5 - Z6&mS
	*(*uint32)(unsafe.Add(a, uint32(F9))) = uint32(auM)
	Z7 = jA*rh + dR*dQ + am*gp + an*x5 + ao*rg + ZY>>(uint(gs)%64)
	Z8 = Z7 + mQ
	mT = 4261412864
	auN = Z7 - Z8&mT
	*(*uint32)(unsafe.Add(a, uint32(Gk))) = uint32(auN)
	Z9 = an*x3 + am*mO + gp*mP + gq*jB + ao*dR + Z6>>(uint(gs)%64)
	aaa = Z9 + mQ
	auO = Z9 - aaa&mT
	*(*uint32)(unsafe.Add(a, uint32(F5))) = uint32(auO)
	aab = base.I64_extend_i32_s(Gj)
	aac = gp*jA + dR*dR + dQ*jB + am*x4 + an*rg + ao*aab + Z8>>(uint(mR)%64)
	aad = aac + gr
	auP = aac - aad&mS
	*(*uint32)(unsafe.Add(a, uint32(Gf))) = uint32(auP)
	aae = -67108864
	aaf = ZT - ZU&aae + aaa>>(uint(mR)%64)
	aag = aaf + gr
	auQ = ZV - ZW&mT + int64(uint64(aag)>>(uint(gs)%64))
	*(*uint32)(unsafe.Add(a, uint32(Gb))) = uint32(auQ)
	auR = aaf - aag&mS
	*(*uint32)(unsafe.Add(a, uint32(F7))) = uint32(auR)
	aah = dQ*gp + rh*x7 + jA*x5 + am*rg + an*aab + aad>>(uint(gs)%64)
	aai = aah + mQ
	auS = aah - aai&mT
	*(*uint32)(unsafe.Add(a, uint32(Gi))) = uint32(auS)
	aaj = Z1 - Z2&aae + aai>>(uint(mR)%64)*19
	aak = aaj + gr
	auT = Z3 - Z4&mT + int64(uint64(aak)>>(uint(gs)%64))
	*(*uint32)(unsafe.Add(a, uint32(Gc))) = uint32(auT)
	auU = aaj - aak&mS
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(auU)
	Gl = b + 24
	Gm = b + 12
	Gn = *(*int32)(unsafe.Add(a, uint32(Gm)))
	cA = 1
	dS = base.I64_extend_i32_s(Gn << (uint(cA) % 32))
	x8 = base.I64_extend_i32_s(Gn)
	Go = b + 16
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)))
	dT = base.I64_extend_i32_s(Gp)
	Gq = b + 8
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	jC = base.I64_extend_i32_s(Gr << (uint(cA) % 32))
	Gs = b + 20
	tX = *(*int32)(unsafe.Add(a, uint32(Gs)))
	jD = base.I64_extend_i32_s(tX << (uint(cA) % 32))
	Gt = b + 4
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	ap = base.I64_extend_i32_s(Gu << (uint(cA) % 32))
	tY = *(*int32)(unsafe.Add(a, uint32(Gl)))
	gt = base.I64_extend_i32_s(tY)
	Gv = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = base.I64_extend_i32_s(Gv << (uint(cA) % 32))
	Gw = b + 32
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)))
	Gy = 19
	gu = base.I64_extend_i32_s(Gx * Gy)
	ri = base.I64_extend_i32_s(Gx)
	Gz = b + 36
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)))
	tZ = 38
	ar = base.I64_extend_i32_s(GA * tZ)
	GB = b + 28
	t0 = *(*int32)(unsafe.Add(a, uint32(GB)))
	x9 = base.I64_extend_i32_s(t0 << (uint(cA) % 32))
	rj = base.I64_extend_i32_s(tX)
	mU = base.I64_extend_i32_s(Gr)
	mV = base.I64_extend_i32_s(t0 * tZ)
	ya = base.I64_extend_i32_s(t0)
	aal = ap*dS + mU*mU + aq*dT + mV*ya + gu*base.I64_extend_i32_s(tY<<(uint(cA)%32)) + ar*jD
	gv = 33554432
	aam = aal + gv
	gw = 26
	aan = ap*dT + jC*x8 + rj*aq + gu*x9 + ar*gt + aam>>(uint(gw)%64)
	mW = 16777216
	aao = aan + mW
	mX = 25
	aap = dS*x8 + dT*jC + jD*ap + gt*aq + gu*ri + ar*x9 + aao>>(uint(mX)%64)
	aaq = aap + gv
	mY = 4227858432
	auV = aap - aaq&mY
	*(*uint32)(unsafe.Add(a, uint32(Gl))) = uint32(auV)
	aar = base.I64_extend_i32_s(Gu)
	yb = base.I64_extend_i32_s(tY * Gy)
	yc = base.I64_extend_i32_s(Gp << (uint(cA) % 32))
	aas = base.I64_extend_i32_s(Gv)
	aat = base.I64_extend_i32_s(tX*tZ)*rj + aas*aas + yb*yc + dS*mV + gu*jC + ap*ar
	aau = aat + gv
	aav = jD*yb + aq*aar + dT*mV + gu*dS + ar*mU + aau>>(uint(gw)%64)
	aaw = aav + mW
	aax = aq*mU + ap*aar + yb*gt + jD*mV + gu*yc + ar*dS + aaw>>(uint(mX)%64)
	aay = aax + gv
	auW = aax - aay&mY
	*(*uint32)(unsafe.Add(a, uint32(Gq))) = uint32(auW)
	aaz = jC*rj + dT*dS + ap*gt + aq*ya + ar*ri + aaq>>(uint(gw)%64)
	aaA = aaz + mW
	mZ = 4261412864
	auX = aaz - aaA&mZ
	*(*uint32)(unsafe.Add(a, uint32(GB))) = uint32(auX)
	aaB = aq*x8 + ap*mU + gt*mV + gu*jD + ar*dT + aay>>(uint(gw)%64)
	aaC = aaB + mW
	auY = aaB - aaC&mZ
	*(*uint32)(unsafe.Add(a, uint32(Gm))) = uint32(auY)
	aaD = base.I64_extend_i32_s(GA)
	aaE = gt*jC + dT*dT + dS*jD + ap*x9 + aq*ri + ar*aaD + aaA>>(uint(mX)%64)
	aaF = aaE + gv
	auZ = aaE - aaF&mY
	*(*uint32)(unsafe.Add(a, uint32(Gw))) = uint32(auZ)
	aaG = -67108864
	aaH = aal - aam&aaG + aaC>>(uint(mX)%64)
	aaI = aaH + gv
	au0 = aan - aao&mZ + int64(uint64(aaI)>>(uint(gw)%64))
	*(*uint32)(unsafe.Add(a, uint32(Gs))) = uint32(au0)
	au1 = aaH - aaI&mY
	*(*uint32)(unsafe.Add(a, uint32(Go))) = uint32(au1)
	aaJ = dS*gt + rj*yc + jC*ya + ap*ri + aq*aaD + aaF>>(uint(gw)%64)
	aaK = aaJ + mW
	au2 = aaJ - aaK&mZ
	*(*uint32)(unsafe.Add(a, uint32(Gz))) = uint32(au2)
	aaL = aat - aau&aaG + aaK>>(uint(mX)%64)*19
	aaM = aaL + gv
	au3 = aav - aaw&mZ + int64(uint64(aaM)>>(uint(gw)%64))
	*(*uint32)(unsafe.Add(a, uint32(Gt))) = uint32(au3)
	au4 = aaL - aaM&mY
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(au4)
	GC = b + 24
	GD = b + 12
	GE = *(*int32)(unsafe.Add(a, uint32(GD)))
	cB = 1
	dU = base.I64_extend_i32_s(GE << (uint(cB) % 32))
	yd = base.I64_extend_i32_s(GE)
	GF = b + 16
	GG = *(*int32)(unsafe.Add(a, uint32(GF)))
	dV = base.I64_extend_i32_s(GG)
	GH = b + 8
	GI = *(*int32)(unsafe.Add(a, uint32(GH)))
	jE = base.I64_extend_i32_s(GI << (uint(cB) % 32))
	GJ = b + 20
	t1 = *(*int32)(unsafe.Add(a, uint32(GJ)))
	jF = base.I64_extend_i32_s(t1 << (uint(cB) % 32))
	GK = b + 4
	GL = *(*int32)(unsafe.Add(a, uint32(GK)))
	as = base.I64_extend_i32_s(GL << (uint(cB) % 32))
	t2 = *(*int32)(unsafe.Add(a, uint32(GC)))
	gx = base.I64_extend_i32_s(t2)
	GM = *(*int32)(unsafe.Add(a, uint32(b)))
	at = base.I64_extend_i32_s(GM << (uint(cB) % 32))
	GN = b + 32
	GO = *(*int32)(unsafe.Add(a, uint32(GN)))
	GP = 19
	gy = base.I64_extend_i32_s(GO * GP)
	rk = base.I64_extend_i32_s(GO)
	GQ = b + 36
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)))
	t3 = 38
	au = base.I64_extend_i32_s(GR * t3)
	GS = b + 28
	t4 = *(*int32)(unsafe.Add(a, uint32(GS)))
	ye = base.I64_extend_i32_s(t4 << (uint(cB) % 32))
	rl = base.I64_extend_i32_s(t1)
	m0 = base.I64_extend_i32_s(GI)
	m1 = base.I64_extend_i32_s(t4 * t3)
	yf = base.I64_extend_i32_s(t4)
	aaN = as*dU + m0*m0 + at*dV + m1*yf + gy*base.I64_extend_i32_s(t2<<(uint(cB)%32)) + au*jF
	gz = 33554432
	aaO = aaN + gz
	gA = 26
	aaP = as*dV + jE*yd + rl*at + gy*ye + au*gx + aaO>>(uint(gA)%64)
	m2 = 16777216
	aaQ = aaP + m2
	m3 = 25
	aaR = dU*yd + dV*jE + jF*as + gx*at + gy*rk + au*ye + aaQ>>(uint(m3)%64)
	aaS = aaR + gz
	m4 = 4227858432
	au5 = aaR - aaS&m4
	*(*uint32)(unsafe.Add(a, uint32(GC))) = uint32(au5)
	aaT = base.I64_extend_i32_s(GL)
	yg = base.I64_extend_i32_s(t2 * GP)
	yh = base.I64_extend_i32_s(GG << (uint(cB) % 32))
	aaU = base.I64_extend_i32_s(GM)
	aaV = base.I64_extend_i32_s(t1*t3)*rl + aaU*aaU + yg*yh + dU*m1 + gy*jE + as*au
	aaW = aaV + gz
	aaX = jF*yg + at*aaT + dV*m1 + gy*dU + au*m0 + aaW>>(uint(gA)%64)
	aaY = aaX + m2
	aaZ = at*m0 + as*aaT + yg*gx + jF*m1 + gy*yh + au*dU + aaY>>(uint(m3)%64)
	aa0 = aaZ + gz
	au6 = aaZ - aa0&m4
	*(*uint32)(unsafe.Add(a, uint32(GH))) = uint32(au6)
	aa1 = jE*rl + dV*dU + as*gx + at*yf + au*rk + aaS>>(uint(gA)%64)
	aa2 = aa1 + m2
	m5 = 4261412864
	au7 = aa1 - aa2&m5
	*(*uint32)(unsafe.Add(a, uint32(GS))) = uint32(au7)
	aa3 = at*yd + as*m0 + gx*m1 + gy*jF + au*dV + aa0>>(uint(gA)%64)
	aa4 = aa3 + m2
	au8 = aa3 - aa4&m5
	*(*uint32)(unsafe.Add(a, uint32(GD))) = uint32(au8)
	aa5 = base.I64_extend_i32_s(GR)
	aa6 = gx*jE + dV*dV + dU*jF + as*ye + at*rk + au*aa5 + aa2>>(uint(m3)%64)
	aa7 = aa6 + gz
	au9 = aa6 - aa7&m4
	*(*uint32)(unsafe.Add(a, uint32(GN))) = uint32(au9)
	aa8 = -67108864
	aa9 = aaN - aaO&aa8 + aa4>>(uint(m3)%64)
	aba = aa9 + gz
	ava = aaP - aaQ&m5 + int64(uint64(aba)>>(uint(gA)%64))
	*(*uint32)(unsafe.Add(a, uint32(GJ))) = uint32(ava)
	avb = aa9 - aba&m4
	*(*uint32)(unsafe.Add(a, uint32(GF))) = uint32(avb)
	abb = dU*gx + rl*yh + jE*yf + as*rk + at*aa5 + aa7>>(uint(gA)%64)
	abc = abb + m2
	avc = abb - abc&m5
	*(*uint32)(unsafe.Add(a, uint32(GQ))) = uint32(avc)
	abd = aaV - aaW&aa8 + abc>>(uint(m3)%64)*19
	abe = abd + gz
	avd = aaX - aaY&m5 + int64(uint64(abe)>>(uint(gA)%64))
	*(*uint32)(unsafe.Add(a, uint32(GK))) = uint32(avd)
	ave = abd - abe&m4
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(ave)
	GT = b + 24
	GU = b + 12
	GV = *(*int32)(unsafe.Add(a, uint32(GU)))
	cC = 1
	dW = base.I64_extend_i32_s(GV << (uint(cC) % 32))
	yi = base.I64_extend_i32_s(GV)
	GW = b + 16
	GX = *(*int32)(unsafe.Add(a, uint32(GW)))
	dX = base.I64_extend_i32_s(GX)
	GY = b + 8
	GZ = *(*int32)(unsafe.Add(a, uint32(GY)))
	jG = base.I64_extend_i32_s(GZ << (uint(cC) % 32))
	G1 = b + 20
	t5 = *(*int32)(unsafe.Add(a, uint32(G1)))
	jH = base.I64_extend_i32_s(t5 << (uint(cC) % 32))
	G2 = b + 4
	G3 = *(*int32)(unsafe.Add(a, uint32(G2)))
	av = base.I64_extend_i32_s(G3 << (uint(cC) % 32))
	t6 = *(*int32)(unsafe.Add(a, uint32(GT)))
	gB = base.I64_extend_i32_s(t6)
	G4 = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = base.I64_extend_i32_s(G4 << (uint(cC) % 32))
	G5 = b + 32
	G6 = *(*int32)(unsafe.Add(a, uint32(G5)))
	G7 = 19
	gC = base.I64_extend_i32_s(G6 * G7)
	rm = base.I64_extend_i32_s(G6)
	G8 = b + 36
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)))
	t7 = 38
	ax = base.I64_extend_i32_s(G9 * t7)
	Ha = b + 28
	t8 = *(*int32)(unsafe.Add(a, uint32(Ha)))
	yj = base.I64_extend_i32_s(t8 << (uint(cC) % 32))
	rn = base.I64_extend_i32_s(t5)
	m6 = base.I64_extend_i32_s(GZ)
	m7 = base.I64_extend_i32_s(t8 * t7)
	yk = base.I64_extend_i32_s(t8)
	abf = av*dW + m6*m6 + aw*dX + m7*yk + gC*base.I64_extend_i32_s(t6<<(uint(cC)%32)) + ax*jH
	gD = 33554432
	abg = abf + gD
	gE = 26
	abh = av*dX + jG*yi + rn*aw + gC*yj + ax*gB + abg>>(uint(gE)%64)
	m8 = 16777216
	abi = abh + m8
	m9 = 25
	abj = dW*yi + dX*jG + jH*av + gB*aw + gC*rm + ax*yj + abi>>(uint(m9)%64)
	abk = abj + gD
	na = 4227858432
	avf = abj - abk&na
	*(*uint32)(unsafe.Add(a, uint32(GT))) = uint32(avf)
	abl = base.I64_extend_i32_s(G3)
	yl = base.I64_extend_i32_s(t6 * G7)
	ym = base.I64_extend_i32_s(GX << (uint(cC) % 32))
	abm = base.I64_extend_i32_s(G4)
	abn = base.I64_extend_i32_s(t5*t7)*rn + abm*abm + yl*ym + dW*m7 + gC*jG + av*ax
	abo = abn + gD
	abp = jH*yl + aw*abl + dX*m7 + gC*dW + ax*m6 + abo>>(uint(gE)%64)
	abq = abp + m8
	abr = aw*m6 + av*abl + yl*gB + jH*m7 + gC*ym + ax*dW + abq>>(uint(m9)%64)
	abs = abr + gD
	avg = abr - abs&na
	*(*uint32)(unsafe.Add(a, uint32(GY))) = uint32(avg)
	abt = jG*rn + dX*dW + av*gB + aw*yk + ax*rm + abk>>(uint(gE)%64)
	abu = abt + m8
	nb = 4261412864
	avh = abt - abu&nb
	*(*uint32)(unsafe.Add(a, uint32(Ha))) = uint32(avh)
	abv = aw*yi + av*m6 + gB*m7 + gC*jH + ax*dX + abs>>(uint(gE)%64)
	abw = abv + m8
	avi = abv - abw&nb
	*(*uint32)(unsafe.Add(a, uint32(GU))) = uint32(avi)
	abx = base.I64_extend_i32_s(G9)
	aby = gB*jG + dX*dX + dW*jH + av*yj + aw*rm + ax*abx + abu>>(uint(m9)%64)
	abz = aby + gD
	avj = aby - abz&na
	*(*uint32)(unsafe.Add(a, uint32(G5))) = uint32(avj)
	abA = -67108864
	abB = abf - abg&abA + abw>>(uint(m9)%64)
	abC = abB + gD
	avk = abh - abi&nb + int64(uint64(abC)>>(uint(gE)%64))
	*(*uint32)(unsafe.Add(a, uint32(G1))) = uint32(avk)
	avl = abB - abC&na
	*(*uint32)(unsafe.Add(a, uint32(GW))) = uint32(avl)
	abD = dW*gB + rn*ym + jG*yk + av*rm + aw*abx + abz>>(uint(gE)%64)
	abE = abD + m8
	avm = abD - abE&nb
	*(*uint32)(unsafe.Add(a, uint32(G8))) = uint32(avm)
	abF = abn - abo&abA + abE>>(uint(m9)%64)*19
	abG = abF + gD
	avn = abp - abq&nb + int64(uint64(abG)>>(uint(gE)%64))
	*(*uint32)(unsafe.Add(a, uint32(G2))) = uint32(avn)
	avo = abF - abG&na
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(avo)
	Hb = b + 24
	Hc = b + 12
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)))
	cD = 1
	dY = base.I64_extend_i32_s(Hd << (uint(cD) % 32))
	yn = base.I64_extend_i32_s(Hd)
	He = b + 16
	Hf = *(*int32)(unsafe.Add(a, uint32(He)))
	dZ = base.I64_extend_i32_s(Hf)
	Hg = b + 8
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)))
	jI = base.I64_extend_i32_s(Hh << (uint(cD) % 32))
	Hi = b + 20
	t9 = *(*int32)(unsafe.Add(a, uint32(Hi)))
	jJ = base.I64_extend_i32_s(t9 << (uint(cD) % 32))
	Hj = b + 4
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)))
	ay = base.I64_extend_i32_s(Hk << (uint(cD) % 32))
	ua = *(*int32)(unsafe.Add(a, uint32(Hb)))
	gF = base.I64_extend_i32_s(ua)
	Hl = *(*int32)(unsafe.Add(a, uint32(b)))
	az = base.I64_extend_i32_s(Hl << (uint(cD) % 32))
	Hm = b + 32
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)))
	Ho = 19
	gG = base.I64_extend_i32_s(Hn * Ho)
	ro = base.I64_extend_i32_s(Hn)
	Hp = b + 36
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)))
	ub = 38
	aA = base.I64_extend_i32_s(Hq * ub)
	Hr = b + 28
	uc = *(*int32)(unsafe.Add(a, uint32(Hr)))
	yo = base.I64_extend_i32_s(uc << (uint(cD) % 32))
	rp = base.I64_extend_i32_s(t9)
	nc = base.I64_extend_i32_s(Hh)
	nd = base.I64_extend_i32_s(uc * ub)
	yp = base.I64_extend_i32_s(uc)
	abH = ay*dY + nc*nc + az*dZ + nd*yp + gG*base.I64_extend_i32_s(ua<<(uint(cD)%32)) + aA*jJ
	gH = 33554432
	abI = abH + gH
	gI = 26
	abJ = ay*dZ + jI*yn + rp*az + gG*yo + aA*gF + abI>>(uint(gI)%64)
	ne = 16777216
	abK = abJ + ne
	nf = 25
	abL = dY*yn + dZ*jI + jJ*ay + gF*az + gG*ro + aA*yo + abK>>(uint(nf)%64)
	abM = abL + gH
	ng = 4227858432
	avp = abL - abM&ng
	*(*uint32)(unsafe.Add(a, uint32(Hb))) = uint32(avp)
	abN = base.I64_extend_i32_s(Hk)
	yq = base.I64_extend_i32_s(ua * Ho)
	yr = base.I64_extend_i32_s(Hf << (uint(cD) % 32))
	abO = base.I64_extend_i32_s(Hl)
	abP = base.I64_extend_i32_s(t9*ub)*rp + abO*abO + yq*yr + dY*nd + gG*jI + ay*aA
	abQ = abP + gH
	abR = jJ*yq + az*abN + dZ*nd + gG*dY + aA*nc + abQ>>(uint(gI)%64)
	abS = abR + ne
	abT = az*nc + ay*abN + yq*gF + jJ*nd + gG*yr + aA*dY + abS>>(uint(nf)%64)
	abU = abT + gH
	avq = abT - abU&ng
	*(*uint32)(unsafe.Add(a, uint32(Hg))) = uint32(avq)
	abV = jI*rp + dZ*dY + ay*gF + az*yp + aA*ro + abM>>(uint(gI)%64)
	abW = abV + ne
	nh = 4261412864
	avr = abV - abW&nh
	*(*uint32)(unsafe.Add(a, uint32(Hr))) = uint32(avr)
	abX = az*yn + ay*nc + gF*nd + gG*jJ + aA*dZ + abU>>(uint(gI)%64)
	abY = abX + ne
	avs = abX - abY&nh
	*(*uint32)(unsafe.Add(a, uint32(Hc))) = uint32(avs)
	abZ = base.I64_extend_i32_s(Hq)
	ab0 = gF*jI + dZ*dZ + dY*jJ + ay*yo + az*ro + aA*abZ + abW>>(uint(nf)%64)
	ab1 = ab0 + gH
	avt = ab0 - ab1&ng
	*(*uint32)(unsafe.Add(a, uint32(Hm))) = uint32(avt)
	ab2 = -67108864
	ab3 = abH - abI&ab2 + abY>>(uint(nf)%64)
	ab4 = ab3 + gH
	avu = abJ - abK&nh + int64(uint64(ab4)>>(uint(gI)%64))
	*(*uint32)(unsafe.Add(a, uint32(Hi))) = uint32(avu)
	avv = ab3 - ab4&ng
	*(*uint32)(unsafe.Add(a, uint32(He))) = uint32(avv)
	ab5 = dY*gF + rp*yr + jI*yp + ay*ro + az*abZ + ab1>>(uint(gI)%64)
	ab6 = ab5 + ne
	avw = ab5 - ab6&nh
	*(*uint32)(unsafe.Add(a, uint32(Hp))) = uint32(avw)
	ab7 = abP - abQ&ab2 + ab6>>(uint(nf)%64)*19
	ab8 = ab7 + gH
	avx = abR - abS&nh + int64(uint64(ab8)>>(uint(gI)%64))
	*(*uint32)(unsafe.Add(a, uint32(Hj))) = uint32(avx)
	avy = ab7 - ab8&ng
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(avy)
	Hs = b + 24
	Ht = b + 12
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)))
	cE = 1
	d0 = base.I64_extend_i32_s(Hu << (uint(cE) % 32))
	ys = base.I64_extend_i32_s(Hu)
	Hv = b + 16
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	d1 = base.I64_extend_i32_s(Hw)
	Hx = b + 8
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	jK = base.I64_extend_i32_s(Hy << (uint(cE) % 32))
	Hz = b + 20
	ud = *(*int32)(unsafe.Add(a, uint32(Hz)))
	jL = base.I64_extend_i32_s(ud << (uint(cE) % 32))
	HA = b + 4
	HB = *(*int32)(unsafe.Add(a, uint32(HA)))
	aB = base.I64_extend_i32_s(HB << (uint(cE) % 32))
	ue = *(*int32)(unsafe.Add(a, uint32(Hs)))
	gJ = base.I64_extend_i32_s(ue)
	HC = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = base.I64_extend_i32_s(HC << (uint(cE) % 32))
	HD = b + 32
	HE = *(*int32)(unsafe.Add(a, uint32(HD)))
	HF = 19
	gK = base.I64_extend_i32_s(HE * HF)
	rq = base.I64_extend_i32_s(HE)
	HG = b + 36
	HH = *(*int32)(unsafe.Add(a, uint32(HG)))
	uf = 38
	aD = base.I64_extend_i32_s(HH * uf)
	HI = b + 28
	ug = *(*int32)(unsafe.Add(a, uint32(HI)))
	yt = base.I64_extend_i32_s(ug << (uint(cE) % 32))
	rr = base.I64_extend_i32_s(ud)
	ni = base.I64_extend_i32_s(Hy)
	nj = base.I64_extend_i32_s(ug * uf)
	yu = base.I64_extend_i32_s(ug)
	ab9 = aB*d0 + ni*ni + aC*d1 + nj*yu + gK*base.I64_extend_i32_s(ue<<(uint(cE)%32)) + aD*jL
	gL = 33554432
	aca = ab9 + gL
	gM = 26
	acb = aB*d1 + jK*ys + rr*aC + gK*yt + aD*gJ + aca>>(uint(gM)%64)
	nk = 16777216
	acc = acb + nk
	nl = 25
	acd = d0*ys + d1*jK + jL*aB + gJ*aC + gK*rq + aD*yt + acc>>(uint(nl)%64)
	ace = acd + gL
	nm = 4227858432
	avz = acd - ace&nm
	*(*uint32)(unsafe.Add(a, uint32(Hs))) = uint32(avz)
	acf = base.I64_extend_i32_s(HB)
	yv = base.I64_extend_i32_s(ue * HF)
	yw = base.I64_extend_i32_s(Hw << (uint(cE) % 32))
	acg = base.I64_extend_i32_s(HC)
	ach = base.I64_extend_i32_s(ud*uf)*rr + acg*acg + yv*yw + d0*nj + gK*jK + aB*aD
	aci = ach + gL
	acj = jL*yv + aC*acf + d1*nj + gK*d0 + aD*ni + aci>>(uint(gM)%64)
	ack = acj + nk
	acl = aC*ni + aB*acf + yv*gJ + jL*nj + gK*yw + aD*d0 + ack>>(uint(nl)%64)
	acm = acl + gL
	avA = acl - acm&nm
	*(*uint32)(unsafe.Add(a, uint32(Hx))) = uint32(avA)
	acn = jK*rr + d1*d0 + aB*gJ + aC*yu + aD*rq + ace>>(uint(gM)%64)
	aco = acn + nk
	nn = 4261412864
	avB = acn - aco&nn
	*(*uint32)(unsafe.Add(a, uint32(HI))) = uint32(avB)
	acp = aC*ys + aB*ni + gJ*nj + gK*jL + aD*d1 + acm>>(uint(gM)%64)
	acq = acp + nk
	avC = acp - acq&nn
	*(*uint32)(unsafe.Add(a, uint32(Ht))) = uint32(avC)
	acr = base.I64_extend_i32_s(HH)
	acs = gJ*jK + d1*d1 + d0*jL + aB*yt + aC*rq + aD*acr + aco>>(uint(nl)%64)
	act = acs + gL
	avD = acs - act&nm
	*(*uint32)(unsafe.Add(a, uint32(HD))) = uint32(avD)
	acu = -67108864
	acv = ab9 - aca&acu + acq>>(uint(nl)%64)
	acw = acv + gL
	avE = acb - acc&nn + int64(uint64(acw)>>(uint(gM)%64))
	*(*uint32)(unsafe.Add(a, uint32(Hz))) = uint32(avE)
	avF = acv - acw&nm
	*(*uint32)(unsafe.Add(a, uint32(Hv))) = uint32(avF)
	acx = d0*gJ + rr*yw + jK*yu + aB*rq + aC*acr + act>>(uint(gM)%64)
	acy = acx + nk
	avG = acx - acy&nn
	*(*uint32)(unsafe.Add(a, uint32(HG))) = uint32(avG)
	acz = ach - aci&acu + acy>>(uint(nl)%64)*19
	acA = acz + gL
	avH = acj - ack&nn + int64(uint64(acA)>>(uint(gM)%64))
	*(*uint32)(unsafe.Add(a, uint32(HA))) = uint32(avH)
	avI = acz - acA&nm
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(avI)
	HJ = b + 24
	HK = b + 12
	HL = *(*int32)(unsafe.Add(a, uint32(HK)))
	cF = 1
	d2 = base.I64_extend_i32_s(HL << (uint(cF) % 32))
	yx = base.I64_extend_i32_s(HL)
	HM = b + 16
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	d3 = base.I64_extend_i32_s(HN)
	HO = b + 8
	HP = *(*int32)(unsafe.Add(a, uint32(HO)))
	jM = base.I64_extend_i32_s(HP << (uint(cF) % 32))
	HQ = b + 20
	uh = *(*int32)(unsafe.Add(a, uint32(HQ)))
	jN = base.I64_extend_i32_s(uh << (uint(cF) % 32))
	HR = b + 4
	HS = *(*int32)(unsafe.Add(a, uint32(HR)))
	aE = base.I64_extend_i32_s(HS << (uint(cF) % 32))
	ui = *(*int32)(unsafe.Add(a, uint32(HJ)))
	gN = base.I64_extend_i32_s(ui)
	HT = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = base.I64_extend_i32_s(HT << (uint(cF) % 32))
	HU = b + 32
	HV = *(*int32)(unsafe.Add(a, uint32(HU)))
	HW = 19
	gO = base.I64_extend_i32_s(HV * HW)
	rs = base.I64_extend_i32_s(HV)
	HX = b + 36
	HY = *(*int32)(unsafe.Add(a, uint32(HX)))
	uj = 38
	aG = base.I64_extend_i32_s(HY * uj)
	HZ = b + 28
	uk = *(*int32)(unsafe.Add(a, uint32(HZ)))
	yy = base.I64_extend_i32_s(uk << (uint(cF) % 32))
	rt = base.I64_extend_i32_s(uh)
	no = base.I64_extend_i32_s(HP)
	np = base.I64_extend_i32_s(uk * uj)
	yz = base.I64_extend_i32_s(uk)
	acB = aE*d2 + no*no + aF*d3 + np*yz + gO*base.I64_extend_i32_s(ui<<(uint(cF)%32)) + aG*jN
	gP = 33554432
	acC = acB + gP
	gQ = 26
	acD = aE*d3 + jM*yx + rt*aF + gO*yy + aG*gN + acC>>(uint(gQ)%64)
	nq = 16777216
	acE = acD + nq
	nr = 25
	acF = d2*yx + d3*jM + jN*aE + gN*aF + gO*rs + aG*yy + acE>>(uint(nr)%64)
	acG = acF + gP
	ns = 4227858432
	avJ = acF - acG&ns
	*(*uint32)(unsafe.Add(a, uint32(HJ))) = uint32(avJ)
	acH = base.I64_extend_i32_s(HS)
	yA = base.I64_extend_i32_s(ui * HW)
	yB = base.I64_extend_i32_s(HN << (uint(cF) % 32))
	acI = base.I64_extend_i32_s(HT)
	acJ = base.I64_extend_i32_s(uh*uj)*rt + acI*acI + yA*yB + d2*np + gO*jM + aE*aG
	acK = acJ + gP
	acL = jN*yA + aF*acH + d3*np + gO*d2 + aG*no + acK>>(uint(gQ)%64)
	acM = acL + nq
	acN = aF*no + aE*acH + yA*gN + jN*np + gO*yB + aG*d2 + acM>>(uint(nr)%64)
	acO = acN + gP
	avK = acN - acO&ns
	*(*uint32)(unsafe.Add(a, uint32(HO))) = uint32(avK)
	acP = jM*rt + d3*d2 + aE*gN + aF*yz + aG*rs + acG>>(uint(gQ)%64)
	acQ = acP + nq
	nt = 4261412864
	avL = acP - acQ&nt
	*(*uint32)(unsafe.Add(a, uint32(HZ))) = uint32(avL)
	acR = aF*yx + aE*no + gN*np + gO*jN + aG*d3 + acO>>(uint(gQ)%64)
	acS = acR + nq
	avM = acR - acS&nt
	*(*uint32)(unsafe.Add(a, uint32(HK))) = uint32(avM)
	acT = base.I64_extend_i32_s(HY)
	acU = gN*jM + d3*d3 + d2*jN + aE*yy + aF*rs + aG*acT + acQ>>(uint(nr)%64)
	acV = acU + gP
	avN = acU - acV&ns
	*(*uint32)(unsafe.Add(a, uint32(HU))) = uint32(avN)
	acW = -67108864
	acX = acB - acC&acW + acS>>(uint(nr)%64)
	acY = acX + gP
	avO = acD - acE&nt + int64(uint64(acY)>>(uint(gQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(HQ))) = uint32(avO)
	avP = acX - acY&ns
	*(*uint32)(unsafe.Add(a, uint32(HM))) = uint32(avP)
	acZ = d2*gN + rt*yB + jM*yz + aE*rs + aF*acT + acV>>(uint(gQ)%64)
	ac0 = acZ + nq
	avQ = acZ - ac0&nt
	*(*uint32)(unsafe.Add(a, uint32(HX))) = uint32(avQ)
	ac1 = acJ - acK&acW + ac0>>(uint(nr)%64)*19
	ac2 = ac1 + gP
	avR = acL - acM&nt + int64(uint64(ac2)>>(uint(gQ)%64))
	*(*uint32)(unsafe.Add(a, uint32(HR))) = uint32(avR)
	avS = ac1 - ac2&ns
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(avS)
	H0 = b + 24
	H1 = b + 12
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)))
	cG = 1
	d4 = base.I64_extend_i32_s(H2 << (uint(cG) % 32))
	yC = base.I64_extend_i32_s(H2)
	H3 = b + 16
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)))
	d5 = base.I64_extend_i32_s(H4)
	H5 = b + 8
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)))
	jO = base.I64_extend_i32_s(H6 << (uint(cG) % 32))
	H7 = b + 20
	ul = *(*int32)(unsafe.Add(a, uint32(H7)))
	jP = base.I64_extend_i32_s(ul << (uint(cG) % 32))
	H8 = b + 4
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	aH = base.I64_extend_i32_s(H9 << (uint(cG) % 32))
	um = *(*int32)(unsafe.Add(a, uint32(H0)))
	gR = base.I64_extend_i32_s(um)
	Ia = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = base.I64_extend_i32_s(Ia << (uint(cG) % 32))
	Ib = b + 32
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)))
	Id = 19
	gS = base.I64_extend_i32_s(Ic * Id)
	ru = base.I64_extend_i32_s(Ic)
	Ie = b + 36
	If = *(*int32)(unsafe.Add(a, uint32(Ie)))
	un = 38
	aJ = base.I64_extend_i32_s(If * un)
	Ig = b + 28
	uo = *(*int32)(unsafe.Add(a, uint32(Ig)))
	yD = base.I64_extend_i32_s(uo << (uint(cG) % 32))
	rv = base.I64_extend_i32_s(ul)
	nu = base.I64_extend_i32_s(H6)
	nv = base.I64_extend_i32_s(uo * un)
	yE = base.I64_extend_i32_s(uo)
	ac3 = aH*d4 + nu*nu + aI*d5 + nv*yE + gS*base.I64_extend_i32_s(um<<(uint(cG)%32)) + aJ*jP
	gT = 33554432
	ac4 = ac3 + gT
	gU = 26
	ac5 = aH*d5 + jO*yC + rv*aI + gS*yD + aJ*gR + ac4>>(uint(gU)%64)
	nw = 16777216
	ac6 = ac5 + nw
	nx = 25
	ac7 = d4*yC + d5*jO + jP*aH + gR*aI + gS*ru + aJ*yD + ac6>>(uint(nx)%64)
	ac8 = ac7 + gT
	ny = 4227858432
	avT = ac7 - ac8&ny
	*(*uint32)(unsafe.Add(a, uint32(H0))) = uint32(avT)
	ac9 = base.I64_extend_i32_s(H9)
	yF = base.I64_extend_i32_s(um * Id)
	yG = base.I64_extend_i32_s(H4 << (uint(cG) % 32))
	ada = base.I64_extend_i32_s(Ia)
	adb = base.I64_extend_i32_s(ul*un)*rv + ada*ada + yF*yG + d4*nv + gS*jO + aH*aJ
	adc = adb + gT
	add = jP*yF + aI*ac9 + d5*nv + gS*d4 + aJ*nu + adc>>(uint(gU)%64)
	ade = add + nw
	adf = aI*nu + aH*ac9 + yF*gR + jP*nv + gS*yG + aJ*d4 + ade>>(uint(nx)%64)
	adg = adf + gT
	avU = adf - adg&ny
	*(*uint32)(unsafe.Add(a, uint32(H5))) = uint32(avU)
	adh = jO*rv + d5*d4 + aH*gR + aI*yE + aJ*ru + ac8>>(uint(gU)%64)
	adi = adh + nw
	nz = 4261412864
	avV = adh - adi&nz
	*(*uint32)(unsafe.Add(a, uint32(Ig))) = uint32(avV)
	adj = aI*yC + aH*nu + gR*nv + gS*jP + aJ*d5 + adg>>(uint(gU)%64)
	adk = adj + nw
	avW = adj - adk&nz
	*(*uint32)(unsafe.Add(a, uint32(H1))) = uint32(avW)
	adl = base.I64_extend_i32_s(If)
	adm = gR*jO + d5*d5 + d4*jP + aH*yD + aI*ru + aJ*adl + adi>>(uint(nx)%64)
	adn = adm + gT
	avX = adm - adn&ny
	*(*uint32)(unsafe.Add(a, uint32(Ib))) = uint32(avX)
	ado = -67108864
	adp = ac3 - ac4&ado + adk>>(uint(nx)%64)
	adq = adp + gT
	avY = ac5 - ac6&nz + int64(uint64(adq)>>(uint(gU)%64))
	*(*uint32)(unsafe.Add(a, uint32(H7))) = uint32(avY)
	avZ = adp - adq&ny
	*(*uint32)(unsafe.Add(a, uint32(H3))) = uint32(avZ)
	adr = d4*gR + rv*yG + jO*yE + aH*ru + aI*adl + adn>>(uint(gU)%64)
	ads = adr + nw
	av0 = adr - ads&nz
	*(*uint32)(unsafe.Add(a, uint32(Ie))) = uint32(av0)
	adt = adb - adc&ado + ads>>(uint(nx)%64)*19
	adu = adt + gT
	av1 = add - ade&nz + int64(uint64(adu)>>(uint(gU)%64))
	*(*uint32)(unsafe.Add(a, uint32(H8))) = uint32(av1)
	av2 = adt - adu&ny
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(av2)
	Ih = b + 24
	Ii = b + 12
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)))
	cH = 1
	d6 = base.I64_extend_i32_s(Ij << (uint(cH) % 32))
	yH = base.I64_extend_i32_s(Ij)
	Ik = b + 16
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)))
	d7 = base.I64_extend_i32_s(Il)
	Im = b + 8
	In = *(*int32)(unsafe.Add(a, uint32(Im)))
	jQ = base.I64_extend_i32_s(In << (uint(cH) % 32))
	Io = b + 20
	up = *(*int32)(unsafe.Add(a, uint32(Io)))
	jR = base.I64_extend_i32_s(up << (uint(cH) % 32))
	Ip = b + 4
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)))
	aK = base.I64_extend_i32_s(Iq << (uint(cH) % 32))
	uq = *(*int32)(unsafe.Add(a, uint32(Ih)))
	gV = base.I64_extend_i32_s(uq)
	Ir = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = base.I64_extend_i32_s(Ir << (uint(cH) % 32))
	Is = b + 32
	It = *(*int32)(unsafe.Add(a, uint32(Is)))
	Iu = 19
	gW = base.I64_extend_i32_s(It * Iu)
	rw = base.I64_extend_i32_s(It)
	Iv = b + 36
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)))
	ur = 38
	aM = base.I64_extend_i32_s(Iw * ur)
	Ix = b + 28
	us = *(*int32)(unsafe.Add(a, uint32(Ix)))
	yI = base.I64_extend_i32_s(us << (uint(cH) % 32))
	rx = base.I64_extend_i32_s(up)
	nA = base.I64_extend_i32_s(In)
	nB = base.I64_extend_i32_s(us * ur)
	yJ = base.I64_extend_i32_s(us)
	adv = aK*d6 + nA*nA + aL*d7 + nB*yJ + gW*base.I64_extend_i32_s(uq<<(uint(cH)%32)) + aM*jR
	gX = 33554432
	adw = adv + gX
	gY = 26
	adx = aK*d7 + jQ*yH + rx*aL + gW*yI + aM*gV + adw>>(uint(gY)%64)
	nC = 16777216
	ady = adx + nC
	nD = 25
	adz = d6*yH + d7*jQ + jR*aK + gV*aL + gW*rw + aM*yI + ady>>(uint(nD)%64)
	adA = adz + gX
	nE = 4227858432
	av3 = adz - adA&nE
	*(*uint32)(unsafe.Add(a, uint32(Ih))) = uint32(av3)
	adB = base.I64_extend_i32_s(Iq)
	yK = base.I64_extend_i32_s(uq * Iu)
	yL = base.I64_extend_i32_s(Il << (uint(cH) % 32))
	adC = base.I64_extend_i32_s(Ir)
	adD = base.I64_extend_i32_s(up*ur)*rx + adC*adC + yK*yL + d6*nB + gW*jQ + aK*aM
	adE = adD + gX
	adF = jR*yK + aL*adB + d7*nB + gW*d6 + aM*nA + adE>>(uint(gY)%64)
	adG = adF + nC
	adH = aL*nA + aK*adB + yK*gV + jR*nB + gW*yL + aM*d6 + adG>>(uint(nD)%64)
	adI = adH + gX
	av4 = adH - adI&nE
	*(*uint32)(unsafe.Add(a, uint32(Im))) = uint32(av4)
	adJ = jQ*rx + d7*d6 + aK*gV + aL*yJ + aM*rw + adA>>(uint(gY)%64)
	adK = adJ + nC
	nF = 4261412864
	av5 = adJ - adK&nF
	*(*uint32)(unsafe.Add(a, uint32(Ix))) = uint32(av5)
	adL = aL*yH + aK*nA + gV*nB + gW*jR + aM*d7 + adI>>(uint(gY)%64)
	adM = adL + nC
	av6 = adL - adM&nF
	*(*uint32)(unsafe.Add(a, uint32(Ii))) = uint32(av6)
	adN = base.I64_extend_i32_s(Iw)
	adO = gV*jQ + d7*d7 + d6*jR + aK*yI + aL*rw + aM*adN + adK>>(uint(nD)%64)
	adP = adO + gX
	av7 = adO - adP&nE
	*(*uint32)(unsafe.Add(a, uint32(Is))) = uint32(av7)
	adQ = -67108864
	adR = adv - adw&adQ + adM>>(uint(nD)%64)
	adS = adR + gX
	av8 = adx - ady&nF + int64(uint64(adS)>>(uint(gY)%64))
	*(*uint32)(unsafe.Add(a, uint32(Io))) = uint32(av8)
	av9 = adR - adS&nE
	*(*uint32)(unsafe.Add(a, uint32(Ik))) = uint32(av9)
	adT = d6*gV + rx*yL + jQ*yJ + aK*rw + aL*adN + adP>>(uint(gY)%64)
	adU = adT + nC
	awa = adT - adU&nF
	*(*uint32)(unsafe.Add(a, uint32(Iv))) = uint32(awa)
	adV = adD - adE&adQ + adU>>(uint(nD)%64)*19
	adW = adV + gX
	awb = adF - adG&nF + int64(uint64(adW)>>(uint(gY)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ip))) = uint32(awb)
	awc = adV - adW&nE
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(awc)
	Iy = b + 24
	Iz = b + 12
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	cI = 1
	d8 = base.I64_extend_i32_s(IA << (uint(cI) % 32))
	yM = base.I64_extend_i32_s(IA)
	IB = b + 16
	IC = *(*int32)(unsafe.Add(a, uint32(IB)))
	d9 = base.I64_extend_i32_s(IC)
	ID = b + 8
	IE = *(*int32)(unsafe.Add(a, uint32(ID)))
	jS = base.I64_extend_i32_s(IE << (uint(cI) % 32))
	IF = b + 20
	ut = *(*int32)(unsafe.Add(a, uint32(IF)))
	jT = base.I64_extend_i32_s(ut << (uint(cI) % 32))
	IG = b + 4
	IH = *(*int32)(unsafe.Add(a, uint32(IG)))
	aN = base.I64_extend_i32_s(IH << (uint(cI) % 32))
	uu = *(*int32)(unsafe.Add(a, uint32(Iy)))
	gZ = base.I64_extend_i32_s(uu)
	II = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = base.I64_extend_i32_s(II << (uint(cI) % 32))
	IJ = b + 32
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)))
	IL = 19
	g0 = base.I64_extend_i32_s(IK * IL)
	ry = base.I64_extend_i32_s(IK)
	IM = b + 36
	IN = *(*int32)(unsafe.Add(a, uint32(IM)))
	uv = 38
	aP = base.I64_extend_i32_s(IN * uv)
	IO = b + 28
	uw = *(*int32)(unsafe.Add(a, uint32(IO)))
	yN = base.I64_extend_i32_s(uw << (uint(cI) % 32))
	rz = base.I64_extend_i32_s(ut)
	nG = base.I64_extend_i32_s(IE)
	nH = base.I64_extend_i32_s(uw * uv)
	yO = base.I64_extend_i32_s(uw)
	adX = aN*d8 + nG*nG + aO*d9 + nH*yO + g0*base.I64_extend_i32_s(uu<<(uint(cI)%32)) + aP*jT
	g1 = 33554432
	adY = adX + g1
	g2 = 26
	adZ = aN*d9 + jS*yM + rz*aO + g0*yN + aP*gZ + adY>>(uint(g2)%64)
	nI = 16777216
	ad0 = adZ + nI
	nJ = 25
	ad1 = d8*yM + d9*jS + jT*aN + gZ*aO + g0*ry + aP*yN + ad0>>(uint(nJ)%64)
	ad2 = ad1 + g1
	nK = 4227858432
	awd = ad1 - ad2&nK
	*(*uint32)(unsafe.Add(a, uint32(Iy))) = uint32(awd)
	ad3 = base.I64_extend_i32_s(IH)
	yP = base.I64_extend_i32_s(uu * IL)
	yQ = base.I64_extend_i32_s(IC << (uint(cI) % 32))
	ad4 = base.I64_extend_i32_s(II)
	ad5 = base.I64_extend_i32_s(ut*uv)*rz + ad4*ad4 + yP*yQ + d8*nH + g0*jS + aN*aP
	ad6 = ad5 + g1
	ad7 = jT*yP + aO*ad3 + d9*nH + g0*d8 + aP*nG + ad6>>(uint(g2)%64)
	ad8 = ad7 + nI
	ad9 = aO*nG + aN*ad3 + yP*gZ + jT*nH + g0*yQ + aP*d8 + ad8>>(uint(nJ)%64)
	aea = ad9 + g1
	awe = ad9 - aea&nK
	*(*uint32)(unsafe.Add(a, uint32(ID))) = uint32(awe)
	aeb = jS*rz + d9*d8 + aN*gZ + aO*yO + aP*ry + ad2>>(uint(g2)%64)
	aec = aeb + nI
	nL = 4261412864
	awf = aeb - aec&nL
	*(*uint32)(unsafe.Add(a, uint32(IO))) = uint32(awf)
	aed = aO*yM + aN*nG + gZ*nH + g0*jT + aP*d9 + aea>>(uint(g2)%64)
	aee = aed + nI
	awg = aed - aee&nL
	*(*uint32)(unsafe.Add(a, uint32(Iz))) = uint32(awg)
	aef = base.I64_extend_i32_s(IN)
	aeg = gZ*jS + d9*d9 + d8*jT + aN*yN + aO*ry + aP*aef + aec>>(uint(nJ)%64)
	aeh = aeg + g1
	awh = aeg - aeh&nK
	*(*uint32)(unsafe.Add(a, uint32(IJ))) = uint32(awh)
	aei = -67108864
	aej = adX - adY&aei + aee>>(uint(nJ)%64)
	aek = aej + g1
	awi = adZ - ad0&nL + int64(uint64(aek)>>(uint(g2)%64))
	*(*uint32)(unsafe.Add(a, uint32(IF))) = uint32(awi)
	awj = aej - aek&nK
	*(*uint32)(unsafe.Add(a, uint32(IB))) = uint32(awj)
	ael = d8*gZ + rz*yQ + jS*yO + aN*ry + aO*aef + aeh>>(uint(g2)%64)
	aem = ael + nI
	awk = ael - aem&nL
	*(*uint32)(unsafe.Add(a, uint32(IM))) = uint32(awk)
	aen = ad5 - ad6&aei + aem>>(uint(nJ)%64)*19
	aeo = aen + g1
	awl = ad7 - ad8&nL + int64(uint64(aeo)>>(uint(g2)%64))
	*(*uint32)(unsafe.Add(a, uint32(IG))) = uint32(awl)
	awm = aen - aeo&nK
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(awm)
	IP = b + 24
	IQ = b + 12
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)))
	cJ = 1
	ea = base.I64_extend_i32_s(IR << (uint(cJ) % 32))
	yR = base.I64_extend_i32_s(IR)
	IS = b + 16
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	eb = base.I64_extend_i32_s(IT)
	IU = b + 8
	IV = *(*int32)(unsafe.Add(a, uint32(IU)))
	jU = base.I64_extend_i32_s(IV << (uint(cJ) % 32))
	IW = b + 20
	ux = *(*int32)(unsafe.Add(a, uint32(IW)))
	jV = base.I64_extend_i32_s(ux << (uint(cJ) % 32))
	IX = b + 4
	IY = *(*int32)(unsafe.Add(a, uint32(IX)))
	aQ = base.I64_extend_i32_s(IY << (uint(cJ) % 32))
	uy = *(*int32)(unsafe.Add(a, uint32(IP)))
	g3 = base.I64_extend_i32_s(uy)
	IZ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = base.I64_extend_i32_s(IZ << (uint(cJ) % 32))
	I0 = b + 32
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)))
	I2 = 19
	g4 = base.I64_extend_i32_s(I1 * I2)
	rA = base.I64_extend_i32_s(I1)
	I3 = b + 36
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)))
	uz = 38
	aS = base.I64_extend_i32_s(I4 * uz)
	I5 = b + 28
	uA = *(*int32)(unsafe.Add(a, uint32(I5)))
	yS = base.I64_extend_i32_s(uA << (uint(cJ) % 32))
	rB = base.I64_extend_i32_s(ux)
	nM = base.I64_extend_i32_s(IV)
	nN = base.I64_extend_i32_s(uA * uz)
	yT = base.I64_extend_i32_s(uA)
	aep = aQ*ea + nM*nM + aR*eb + nN*yT + g4*base.I64_extend_i32_s(uy<<(uint(cJ)%32)) + aS*jV
	g5 = 33554432
	aeq = aep + g5
	g6 = 26
	aer = aQ*eb + jU*yR + rB*aR + g4*yS + aS*g3 + aeq>>(uint(g6)%64)
	nO = 16777216
	aes = aer + nO
	nP = 25
	aet = ea*yR + eb*jU + jV*aQ + g3*aR + g4*rA + aS*yS + aes>>(uint(nP)%64)
	aeu = aet + g5
	nQ = 4227858432
	awn = aet - aeu&nQ
	*(*uint32)(unsafe.Add(a, uint32(IP))) = uint32(awn)
	aev = base.I64_extend_i32_s(IY)
	yU = base.I64_extend_i32_s(uy * I2)
	yV = base.I64_extend_i32_s(IT << (uint(cJ) % 32))
	aew = base.I64_extend_i32_s(IZ)
	aex = base.I64_extend_i32_s(ux*uz)*rB + aew*aew + yU*yV + ea*nN + g4*jU + aQ*aS
	aey = aex + g5
	aez = jV*yU + aR*aev + eb*nN + g4*ea + aS*nM + aey>>(uint(g6)%64)
	aeA = aez + nO
	aeB = aR*nM + aQ*aev + yU*g3 + jV*nN + g4*yV + aS*ea + aeA>>(uint(nP)%64)
	aeC = aeB + g5
	awo = aeB - aeC&nQ
	*(*uint32)(unsafe.Add(a, uint32(IU))) = uint32(awo)
	aeD = jU*rB + eb*ea + aQ*g3 + aR*yT + aS*rA + aeu>>(uint(g6)%64)
	aeE = aeD + nO
	nR = 4261412864
	awp = aeD - aeE&nR
	*(*uint32)(unsafe.Add(a, uint32(I5))) = uint32(awp)
	aeF = aR*yR + aQ*nM + g3*nN + g4*jV + aS*eb + aeC>>(uint(g6)%64)
	aeG = aeF + nO
	awq = aeF - aeG&nR
	*(*uint32)(unsafe.Add(a, uint32(IQ))) = uint32(awq)
	aeH = base.I64_extend_i32_s(I4)
	aeI = g3*jU + eb*eb + ea*jV + aQ*yS + aR*rA + aS*aeH + aeE>>(uint(nP)%64)
	aeJ = aeI + g5
	awr = aeI - aeJ&nQ
	*(*uint32)(unsafe.Add(a, uint32(I0))) = uint32(awr)
	aeK = -67108864
	aeL = aep - aeq&aeK + aeG>>(uint(nP)%64)
	aeM = aeL + g5
	aws = aer - aes&nR + int64(uint64(aeM)>>(uint(g6)%64))
	*(*uint32)(unsafe.Add(a, uint32(IW))) = uint32(aws)
	awt = aeL - aeM&nQ
	*(*uint32)(unsafe.Add(a, uint32(IS))) = uint32(awt)
	aeN = ea*g3 + rB*yV + jU*yT + aQ*rA + aR*aeH + aeJ>>(uint(g6)%64)
	aeO = aeN + nO
	awu = aeN - aeO&nR
	*(*uint32)(unsafe.Add(a, uint32(I3))) = uint32(awu)
	aeP = aex - aey&aeK + aeO>>(uint(nP)%64)*19
	aeQ = aeP + g5
	awv = aez - aeA&nR + int64(uint64(aeQ)>>(uint(g6)%64))
	*(*uint32)(unsafe.Add(a, uint32(IX))) = uint32(awv)
	aww = aeP - aeQ&nQ
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aww)
	I6 = b + 24
	I7 = b + 12
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)))
	cK = 1
	ec = base.I64_extend_i32_s(I8 << (uint(cK) % 32))
	yW = base.I64_extend_i32_s(I8)
	I9 = b + 16
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)))
	ed = base.I64_extend_i32_s(Ja)
	Jb = b + 8
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	jW = base.I64_extend_i32_s(Jc << (uint(cK) % 32))
	Jd = b + 20
	uB = *(*int32)(unsafe.Add(a, uint32(Jd)))
	jX = base.I64_extend_i32_s(uB << (uint(cK) % 32))
	Je = b + 4
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)))
	aT = base.I64_extend_i32_s(Jf << (uint(cK) % 32))
	uC = *(*int32)(unsafe.Add(a, uint32(I6)))
	g7 = base.I64_extend_i32_s(uC)
	Jg = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = base.I64_extend_i32_s(Jg << (uint(cK) % 32))
	Jh = b + 32
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)))
	Jj = 19
	g8 = base.I64_extend_i32_s(Ji * Jj)
	rC = base.I64_extend_i32_s(Ji)
	Jk = b + 36
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)))
	uD = 38
	aV = base.I64_extend_i32_s(Jl * uD)
	Jm = b + 28
	uE = *(*int32)(unsafe.Add(a, uint32(Jm)))
	yX = base.I64_extend_i32_s(uE << (uint(cK) % 32))
	rD = base.I64_extend_i32_s(uB)
	nS = base.I64_extend_i32_s(Jc)
	nT = base.I64_extend_i32_s(uE * uD)
	yY = base.I64_extend_i32_s(uE)
	aeR = aT*ec + nS*nS + aU*ed + nT*yY + g8*base.I64_extend_i32_s(uC<<(uint(cK)%32)) + aV*jX
	g9 = 33554432
	aeS = aeR + g9
	ha = 26
	aeT = aT*ed + jW*yW + rD*aU + g8*yX + aV*g7 + aeS>>(uint(ha)%64)
	nU = 16777216
	aeU = aeT + nU
	nV = 25
	aeV = ec*yW + ed*jW + jX*aT + g7*aU + g8*rC + aV*yX + aeU>>(uint(nV)%64)
	aeW = aeV + g9
	nW = 4227858432
	awx = aeV - aeW&nW
	*(*uint32)(unsafe.Add(a, uint32(I6))) = uint32(awx)
	aeX = base.I64_extend_i32_s(Jf)
	yZ = base.I64_extend_i32_s(uC * Jj)
	y0 = base.I64_extend_i32_s(Ja << (uint(cK) % 32))
	aeY = base.I64_extend_i32_s(Jg)
	aeZ = base.I64_extend_i32_s(uB*uD)*rD + aeY*aeY + yZ*y0 + ec*nT + g8*jW + aT*aV
	ae0 = aeZ + g9
	ae1 = jX*yZ + aU*aeX + ed*nT + g8*ec + aV*nS + ae0>>(uint(ha)%64)
	ae2 = ae1 + nU
	ae3 = aU*nS + aT*aeX + yZ*g7 + jX*nT + g8*y0 + aV*ec + ae2>>(uint(nV)%64)
	ae4 = ae3 + g9
	awy = ae3 - ae4&nW
	*(*uint32)(unsafe.Add(a, uint32(Jb))) = uint32(awy)
	ae5 = jW*rD + ed*ec + aT*g7 + aU*yY + aV*rC + aeW>>(uint(ha)%64)
	ae6 = ae5 + nU
	nX = 4261412864
	awz = ae5 - ae6&nX
	*(*uint32)(unsafe.Add(a, uint32(Jm))) = uint32(awz)
	ae7 = aU*yW + aT*nS + g7*nT + g8*jX + aV*ed + ae4>>(uint(ha)%64)
	ae8 = ae7 + nU
	awA = ae7 - ae8&nX
	*(*uint32)(unsafe.Add(a, uint32(I7))) = uint32(awA)
	ae9 = base.I64_extend_i32_s(Jl)
	afa = g7*jW + ed*ed + ec*jX + aT*yX + aU*rC + aV*ae9 + ae6>>(uint(nV)%64)
	afb = afa + g9
	awB = afa - afb&nW
	*(*uint32)(unsafe.Add(a, uint32(Jh))) = uint32(awB)
	afc = -67108864
	afd = aeR - aeS&afc + ae8>>(uint(nV)%64)
	afe = afd + g9
	awC = aeT - aeU&nX + int64(uint64(afe)>>(uint(ha)%64))
	*(*uint32)(unsafe.Add(a, uint32(Jd))) = uint32(awC)
	awD = afd - afe&nW
	*(*uint32)(unsafe.Add(a, uint32(I9))) = uint32(awD)
	aff = ec*g7 + rD*y0 + jW*yY + aT*rC + aU*ae9 + afb>>(uint(ha)%64)
	afg = aff + nU
	awE = aff - afg&nX
	*(*uint32)(unsafe.Add(a, uint32(Jk))) = uint32(awE)
	afh = aeZ - ae0&afc + afg>>(uint(nV)%64)*19
	afi = afh + g9
	awF = ae1 - ae2&nX + int64(uint64(afi)>>(uint(ha)%64))
	*(*uint32)(unsafe.Add(a, uint32(Je))) = uint32(awF)
	awG = afh - afi&nW
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(awG)
	Jn = b + 24
	Jo = b + 12
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)))
	cL = 1
	ee = base.I64_extend_i32_s(Jp << (uint(cL) % 32))
	y1 = base.I64_extend_i32_s(Jp)
	Jq = b + 16
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)))
	ef = base.I64_extend_i32_s(Jr)
	Js = b + 8
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)))
	jY = base.I64_extend_i32_s(Jt << (uint(cL) % 32))
	Ju = b + 20
	uF = *(*int32)(unsafe.Add(a, uint32(Ju)))
	jZ = base.I64_extend_i32_s(uF << (uint(cL) % 32))
	Jv = b + 4
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)))
	aW = base.I64_extend_i32_s(Jw << (uint(cL) % 32))
	uG = *(*int32)(unsafe.Add(a, uint32(Jn)))
	hb = base.I64_extend_i32_s(uG)
	Jx = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = base.I64_extend_i32_s(Jx << (uint(cL) % 32))
	Jy = b + 32
	Jz = *(*int32)(unsafe.Add(a, uint32(Jy)))
	JA = 19
	hc = base.I64_extend_i32_s(Jz * JA)
	rE = base.I64_extend_i32_s(Jz)
	JB = b + 36
	JC = *(*int32)(unsafe.Add(a, uint32(JB)))
	uH = 38
	aY = base.I64_extend_i32_s(JC * uH)
	JD = b + 28
	uI = *(*int32)(unsafe.Add(a, uint32(JD)))
	y2 = base.I64_extend_i32_s(uI << (uint(cL) % 32))
	rF = base.I64_extend_i32_s(uF)
	nY = base.I64_extend_i32_s(Jt)
	nZ = base.I64_extend_i32_s(uI * uH)
	y3 = base.I64_extend_i32_s(uI)
	afj = aW*ee + nY*nY + aX*ef + nZ*y3 + hc*base.I64_extend_i32_s(uG<<(uint(cL)%32)) + aY*jZ
	hd = 33554432
	afk = afj + hd
	he = 26
	afl = aW*ef + jY*y1 + rF*aX + hc*y2 + aY*hb + afk>>(uint(he)%64)
	n0 = 16777216
	afm = afl + n0
	n1 = 25
	afn = ee*y1 + ef*jY + jZ*aW + hb*aX + hc*rE + aY*y2 + afm>>(uint(n1)%64)
	afo = afn + hd
	n2 = 4227858432
	awH = afn - afo&n2
	*(*uint32)(unsafe.Add(a, uint32(Jn))) = uint32(awH)
	afp = base.I64_extend_i32_s(Jw)
	y4 = base.I64_extend_i32_s(uG * JA)
	y5 = base.I64_extend_i32_s(Jr << (uint(cL) % 32))
	afq = base.I64_extend_i32_s(Jx)
	afr = base.I64_extend_i32_s(uF*uH)*rF + afq*afq + y4*y5 + ee*nZ + hc*jY + aW*aY
	afs = afr + hd
	aft = jZ*y4 + aX*afp + ef*nZ + hc*ee + aY*nY + afs>>(uint(he)%64)
	afu = aft + n0
	afv = aX*nY + aW*afp + y4*hb + jZ*nZ + hc*y5 + aY*ee + afu>>(uint(n1)%64)
	afw = afv + hd
	awI = afv - afw&n2
	*(*uint32)(unsafe.Add(a, uint32(Js))) = uint32(awI)
	afx = jY*rF + ef*ee + aW*hb + aX*y3 + aY*rE + afo>>(uint(he)%64)
	afy = afx + n0
	n3 = 4261412864
	awJ = afx - afy&n3
	*(*uint32)(unsafe.Add(a, uint32(JD))) = uint32(awJ)
	afz = aX*y1 + aW*nY + hb*nZ + hc*jZ + aY*ef + afw>>(uint(he)%64)
	afA = afz + n0
	awK = afz - afA&n3
	*(*uint32)(unsafe.Add(a, uint32(Jo))) = uint32(awK)
	afB = base.I64_extend_i32_s(JC)
	afC = hb*jY + ef*ef + ee*jZ + aW*y2 + aX*rE + aY*afB + afy>>(uint(n1)%64)
	afD = afC + hd
	awL = afC - afD&n2
	*(*uint32)(unsafe.Add(a, uint32(Jy))) = uint32(awL)
	afE = -67108864
	afF = afj - afk&afE + afA>>(uint(n1)%64)
	afG = afF + hd
	awM = afl - afm&n3 + int64(uint64(afG)>>(uint(he)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ju))) = uint32(awM)
	awN = afF - afG&n2
	*(*uint32)(unsafe.Add(a, uint32(Jq))) = uint32(awN)
	afH = ee*hb + rF*y5 + jY*y3 + aW*rE + aX*afB + afD>>(uint(he)%64)
	afI = afH + n0
	awO = afH - afI&n3
	*(*uint32)(unsafe.Add(a, uint32(JB))) = uint32(awO)
	afJ = afr - afs&afE + afI>>(uint(n1)%64)*19
	afK = afJ + hd
	awP = aft - afu&n3 + int64(uint64(afK)>>(uint(he)%64))
	*(*uint32)(unsafe.Add(a, uint32(Jv))) = uint32(awP)
	awQ = afJ - afK&n2
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(awQ)
	JE = b + 24
	JF = b + 12
	JG = *(*int32)(unsafe.Add(a, uint32(JF)))
	cM = 1
	eg = base.I64_extend_i32_s(JG << (uint(cM) % 32))
	y6 = base.I64_extend_i32_s(JG)
	JH = b + 16
	JI = *(*int32)(unsafe.Add(a, uint32(JH)))
	eh = base.I64_extend_i32_s(JI)
	JJ = b + 8
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)))
	j0 = base.I64_extend_i32_s(JK << (uint(cM) % 32))
	JL = b + 20
	uJ = *(*int32)(unsafe.Add(a, uint32(JL)))
	j1 = base.I64_extend_i32_s(uJ << (uint(cM) % 32))
	JM = b + 4
	JN = *(*int32)(unsafe.Add(a, uint32(JM)))
	aZ = base.I64_extend_i32_s(JN << (uint(cM) % 32))
	uK = *(*int32)(unsafe.Add(a, uint32(JE)))
	hf = base.I64_extend_i32_s(uK)
	JO = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = base.I64_extend_i32_s(JO << (uint(cM) % 32))
	JP = b + 32
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)))
	JR = 19
	hg = base.I64_extend_i32_s(JQ * JR)
	rG = base.I64_extend_i32_s(JQ)
	JS = b + 36
	JT = *(*int32)(unsafe.Add(a, uint32(JS)))
	uL = 38
	a1 = base.I64_extend_i32_s(JT * uL)
	JU = b + 28
	uM = *(*int32)(unsafe.Add(a, uint32(JU)))
	y7 = base.I64_extend_i32_s(uM << (uint(cM) % 32))
	rH = base.I64_extend_i32_s(uJ)
	n4 = base.I64_extend_i32_s(JK)
	n5 = base.I64_extend_i32_s(uM * uL)
	y8 = base.I64_extend_i32_s(uM)
	afL = aZ*eg + n4*n4 + a0*eh + n5*y8 + hg*base.I64_extend_i32_s(uK<<(uint(cM)%32)) + a1*j1
	hh = 33554432
	afM = afL + hh
	hi = 26
	afN = aZ*eh + j0*y6 + rH*a0 + hg*y7 + a1*hf + afM>>(uint(hi)%64)
	n6 = 16777216
	afO = afN + n6
	n7 = 25
	afP = eg*y6 + eh*j0 + j1*aZ + hf*a0 + hg*rG + a1*y7 + afO>>(uint(n7)%64)
	afQ = afP + hh
	n8 = 4227858432
	awR = afP - afQ&n8
	*(*uint32)(unsafe.Add(a, uint32(JE))) = uint32(awR)
	afR = base.I64_extend_i32_s(JN)
	y9 = base.I64_extend_i32_s(uK * JR)
	za = base.I64_extend_i32_s(JI << (uint(cM) % 32))
	afS = base.I64_extend_i32_s(JO)
	afT = base.I64_extend_i32_s(uJ*uL)*rH + afS*afS + y9*za + eg*n5 + hg*j0 + aZ*a1
	afU = afT + hh
	afV = j1*y9 + a0*afR + eh*n5 + hg*eg + a1*n4 + afU>>(uint(hi)%64)
	afW = afV + n6
	afX = a0*n4 + aZ*afR + y9*hf + j1*n5 + hg*za + a1*eg + afW>>(uint(n7)%64)
	afY = afX + hh
	awS = afX - afY&n8
	*(*uint32)(unsafe.Add(a, uint32(JJ))) = uint32(awS)
	afZ = j0*rH + eh*eg + aZ*hf + a0*y8 + a1*rG + afQ>>(uint(hi)%64)
	af0 = afZ + n6
	n9 = 4261412864
	awT = afZ - af0&n9
	*(*uint32)(unsafe.Add(a, uint32(JU))) = uint32(awT)
	af1 = a0*y6 + aZ*n4 + hf*n5 + hg*j1 + a1*eh + afY>>(uint(hi)%64)
	af2 = af1 + n6
	awU = af1 - af2&n9
	*(*uint32)(unsafe.Add(a, uint32(JF))) = uint32(awU)
	af3 = base.I64_extend_i32_s(JT)
	af4 = hf*j0 + eh*eh + eg*j1 + aZ*y7 + a0*rG + a1*af3 + af0>>(uint(n7)%64)
	af5 = af4 + hh
	awV = af4 - af5&n8
	*(*uint32)(unsafe.Add(a, uint32(JP))) = uint32(awV)
	af6 = -67108864
	af7 = afL - afM&af6 + af2>>(uint(n7)%64)
	af8 = af7 + hh
	awW = afN - afO&n9 + int64(uint64(af8)>>(uint(hi)%64))
	*(*uint32)(unsafe.Add(a, uint32(JL))) = uint32(awW)
	awX = af7 - af8&n8
	*(*uint32)(unsafe.Add(a, uint32(JH))) = uint32(awX)
	af9 = eg*hf + rH*za + j0*y8 + aZ*rG + a0*af3 + af5>>(uint(hi)%64)
	aga = af9 + n6
	awY = af9 - aga&n9
	*(*uint32)(unsafe.Add(a, uint32(JS))) = uint32(awY)
	agb = afT - afU&af6 + aga>>(uint(n7)%64)*19
	agc = agb + hh
	awZ = afV - afW&n9 + int64(uint64(agc)>>(uint(hi)%64))
	*(*uint32)(unsafe.Add(a, uint32(JM))) = uint32(awZ)
	aw0 = agb - agc&n8
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(aw0)
	JV = b + 24
	JW = b + 12
	JX = *(*int32)(unsafe.Add(a, uint32(JW)))
	cN = 1
	ei = base.I64_extend_i32_s(JX << (uint(cN) % 32))
	zb = base.I64_extend_i32_s(JX)
	JY = b + 16
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)))
	ej = base.I64_extend_i32_s(JZ)
	J0 = b + 8
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)))
	j2 = base.I64_extend_i32_s(J1 << (uint(cN) % 32))
	J2 = b + 20
	uN = *(*int32)(unsafe.Add(a, uint32(J2)))
	j3 = base.I64_extend_i32_s(uN << (uint(cN) % 32))
	J3 = b + 4
	J4 = *(*int32)(unsafe.Add(a, uint32(J3)))
	a2 = base.I64_extend_i32_s(J4 << (uint(cN) % 32))
	uO = *(*int32)(unsafe.Add(a, uint32(JV)))
	hj = base.I64_extend_i32_s(uO)
	J5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = base.I64_extend_i32_s(J5 << (uint(cN) % 32))
	J6 = b + 32
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)))
	J8 = 19
	hk = base.I64_extend_i32_s(J7 * J8)
	rI = base.I64_extend_i32_s(J7)
	J9 = b + 36
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)))
	uP = 38
	a4 = base.I64_extend_i32_s(Ka * uP)
	Kb = b + 28
	uQ = *(*int32)(unsafe.Add(a, uint32(Kb)))
	zc = base.I64_extend_i32_s(uQ << (uint(cN) % 32))
	rJ = base.I64_extend_i32_s(uN)
	oa = base.I64_extend_i32_s(J1)
	ob = base.I64_extend_i32_s(uQ * uP)
	zd = base.I64_extend_i32_s(uQ)
	agd = a2*ei + oa*oa + a3*ej + ob*zd + hk*base.I64_extend_i32_s(uO<<(uint(cN)%32)) + a4*j3
	hl = 33554432
	age = agd + hl
	hm = 26
	agf = a2*ej + j2*zb + rJ*a3 + hk*zc + a4*hj + age>>(uint(hm)%64)
	oc = 16777216
	agg = agf + oc
	od = 25
	agh = ei*zb + ej*j2 + j3*a2 + hj*a3 + hk*rI + a4*zc + agg>>(uint(od)%64)
	agi = agh + hl
	oe = 4227858432
	aw1 = agh - agi&oe
	*(*uint32)(unsafe.Add(a, uint32(JV))) = uint32(aw1)
	agj = base.I64_extend_i32_s(J4)
	ze = base.I64_extend_i32_s(uO * J8)
	zf = base.I64_extend_i32_s(JZ << (uint(cN) % 32))
	agk = base.I64_extend_i32_s(J5)
	agl = base.I64_extend_i32_s(uN*uP)*rJ + agk*agk + ze*zf + ei*ob + hk*j2 + a2*a4
	agm = agl + hl
	agn = j3*ze + a3*agj + ej*ob + hk*ei + a4*oa + agm>>(uint(hm)%64)
	ago = agn + oc
	agp = a3*oa + a2*agj + ze*hj + j3*ob + hk*zf + a4*ei + ago>>(uint(od)%64)
	agq = agp + hl
	aw2 = agp - agq&oe
	*(*uint32)(unsafe.Add(a, uint32(J0))) = uint32(aw2)
	agr = j2*rJ + ej*ei + a2*hj + a3*zd + a4*rI + agi>>(uint(hm)%64)
	ags = agr + oc
	of = 4261412864
	aw3 = agr - ags&of
	*(*uint32)(unsafe.Add(a, uint32(Kb))) = uint32(aw3)
	agt = a3*zb + a2*oa + hj*ob + hk*j3 + a4*ej + agq>>(uint(hm)%64)
	agu = agt + oc
	aw4 = agt - agu&of
	*(*uint32)(unsafe.Add(a, uint32(JW))) = uint32(aw4)
	agv = base.I64_extend_i32_s(Ka)
	agw = hj*j2 + ej*ej + ei*j3 + a2*zc + a3*rI + a4*agv + ags>>(uint(od)%64)
	agx = agw + hl
	aw5 = agw - agx&oe
	*(*uint32)(unsafe.Add(a, uint32(J6))) = uint32(aw5)
	agy = -67108864
	agz = agd - age&agy + agu>>(uint(od)%64)
	agA = agz + hl
	aw6 = agf - agg&of + int64(uint64(agA)>>(uint(hm)%64))
	*(*uint32)(unsafe.Add(a, uint32(J2))) = uint32(aw6)
	aw7 = agz - agA&oe
	*(*uint32)(unsafe.Add(a, uint32(JY))) = uint32(aw7)
	agB = ei*hj + rJ*zf + j2*zd + a2*rI + a3*agv + agx>>(uint(hm)%64)
	agC = agB + oc
	aw8 = agB - agC&of
	*(*uint32)(unsafe.Add(a, uint32(J9))) = uint32(aw8)
	agD = agl - agm&agy + agC>>(uint(od)%64)*19
	agE = agD + hl
	aw9 = agn - ago&of + int64(uint64(agE)>>(uint(hm)%64))
	*(*uint32)(unsafe.Add(a, uint32(J3))) = uint32(aw9)
	axa = agD - agE&oe
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(axa)
	Kc = b + 24
	Kd = b + 12
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	cO = 1
	ek = base.I64_extend_i32_s(Ke << (uint(cO) % 32))
	zg = base.I64_extend_i32_s(Ke)
	Kf = b + 16
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)))
	el = base.I64_extend_i32_s(Kg)
	Kh = b + 8
	Ki = *(*int32)(unsafe.Add(a, uint32(Kh)))
	j4 = base.I64_extend_i32_s(Ki << (uint(cO) % 32))
	Kj = b + 20
	uR = *(*int32)(unsafe.Add(a, uint32(Kj)))
	j5 = base.I64_extend_i32_s(uR << (uint(cO) % 32))
	Kk = b + 4
	Kl = *(*int32)(unsafe.Add(a, uint32(Kk)))
	a5 = base.I64_extend_i32_s(Kl << (uint(cO) % 32))
	uS = *(*int32)(unsafe.Add(a, uint32(Kc)))
	hn = base.I64_extend_i32_s(uS)
	Km = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = base.I64_extend_i32_s(Km << (uint(cO) % 32))
	Kn = b + 32
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	Kp = 19
	ho = base.I64_extend_i32_s(Ko * Kp)
	rK = base.I64_extend_i32_s(Ko)
	Kq = b + 36
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)))
	uT = 38
	a7 = base.I64_extend_i32_s(Kr * uT)
	Ks = b + 28
	uU = *(*int32)(unsafe.Add(a, uint32(Ks)))
	zh = base.I64_extend_i32_s(uU << (uint(cO) % 32))
	rL = base.I64_extend_i32_s(uR)
	og = base.I64_extend_i32_s(Ki)
	oh = base.I64_extend_i32_s(uU * uT)
	zi = base.I64_extend_i32_s(uU)
	agF = a5*ek + og*og + a6*el + oh*zi + ho*base.I64_extend_i32_s(uS<<(uint(cO)%32)) + a7*j5
	hp = 33554432
	agG = agF + hp
	hq = 26
	agH = a5*el + j4*zg + rL*a6 + ho*zh + a7*hn + agG>>(uint(hq)%64)
	oi = 16777216
	agI = agH + oi
	oj = 25
	agJ = ek*zg + el*j4 + j5*a5 + hn*a6 + ho*rK + a7*zh + agI>>(uint(oj)%64)
	agK = agJ + hp
	ok = 4227858432
	axb = agJ - agK&ok
	*(*uint32)(unsafe.Add(a, uint32(Kc))) = uint32(axb)
	agL = base.I64_extend_i32_s(Kl)
	zj = base.I64_extend_i32_s(uS * Kp)
	zk = base.I64_extend_i32_s(Kg << (uint(cO) % 32))
	agM = base.I64_extend_i32_s(Km)
	agN = base.I64_extend_i32_s(uR*uT)*rL + agM*agM + zj*zk + ek*oh + ho*j4 + a5*a7
	agO = agN + hp
	agP = j5*zj + a6*agL + el*oh + ho*ek + a7*og + agO>>(uint(hq)%64)
	agQ = agP + oi
	agR = a6*og + a5*agL + zj*hn + j5*oh + ho*zk + a7*ek + agQ>>(uint(oj)%64)
	agS = agR + hp
	axc = agR - agS&ok
	*(*uint32)(unsafe.Add(a, uint32(Kh))) = uint32(axc)
	agT = j4*rL + el*ek + a5*hn + a6*zi + a7*rK + agK>>(uint(hq)%64)
	agU = agT + oi
	ol = 4261412864
	axd = agT - agU&ol
	*(*uint32)(unsafe.Add(a, uint32(Ks))) = uint32(axd)
	agV = a6*zg + a5*og + hn*oh + ho*j5 + a7*el + agS>>(uint(hq)%64)
	agW = agV + oi
	axe = agV - agW&ol
	*(*uint32)(unsafe.Add(a, uint32(Kd))) = uint32(axe)
	agX = base.I64_extend_i32_s(Kr)
	agY = hn*j4 + el*el + ek*j5 + a5*zh + a6*rK + a7*agX + agU>>(uint(oj)%64)
	agZ = agY + hp
	axf = agY - agZ&ok
	*(*uint32)(unsafe.Add(a, uint32(Kn))) = uint32(axf)
	ag0 = -67108864
	ag1 = agF - agG&ag0 + agW>>(uint(oj)%64)
	ag2 = ag1 + hp
	axg = agH - agI&ol + int64(uint64(ag2)>>(uint(hq)%64))
	*(*uint32)(unsafe.Add(a, uint32(Kj))) = uint32(axg)
	axh = ag1 - ag2&ok
	*(*uint32)(unsafe.Add(a, uint32(Kf))) = uint32(axh)
	ag3 = ek*hn + rL*zk + j4*zi + a5*rK + a6*agX + agZ>>(uint(hq)%64)
	ag4 = ag3 + oi
	axi = ag3 - ag4&ol
	*(*uint32)(unsafe.Add(a, uint32(Kq))) = uint32(axi)
	ag5 = agN - agO&ag0 + ag4>>(uint(oj)%64)*19
	ag6 = ag5 + hp
	axj = agP - agQ&ol + int64(uint64(ag6)>>(uint(hq)%64))
	*(*uint32)(unsafe.Add(a, uint32(Kk))) = uint32(axj)
	axk = ag5 - ag6&ok
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(axk)
	Kt = b + 24
	Ku = b + 12
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	cP = 1
	em = base.I64_extend_i32_s(Kv << (uint(cP) % 32))
	zl = base.I64_extend_i32_s(Kv)
	Kw = b + 16
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)))
	en = base.I64_extend_i32_s(Kx)
	Ky = b + 8
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	j6 = base.I64_extend_i32_s(Kz << (uint(cP) % 32))
	KA = b + 20
	uV = *(*int32)(unsafe.Add(a, uint32(KA)))
	j7 = base.I64_extend_i32_s(uV << (uint(cP) % 32))
	KB = b + 4
	KC = *(*int32)(unsafe.Add(a, uint32(KB)))
	a8 = base.I64_extend_i32_s(KC << (uint(cP) % 32))
	uW = *(*int32)(unsafe.Add(a, uint32(Kt)))
	hr = base.I64_extend_i32_s(uW)
	KD = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = base.I64_extend_i32_s(KD << (uint(cP) % 32))
	KE = b + 32
	KF = *(*int32)(unsafe.Add(a, uint32(KE)))
	KG = 19
	hs = base.I64_extend_i32_s(KF * KG)
	rM = base.I64_extend_i32_s(KF)
	KH = b + 36
	KI = *(*int32)(unsafe.Add(a, uint32(KH)))
	uX = 38
	ba = base.I64_extend_i32_s(KI * uX)
	KJ = b + 28
	uY = *(*int32)(unsafe.Add(a, uint32(KJ)))
	zm = base.I64_extend_i32_s(uY << (uint(cP) % 32))
	rN = base.I64_extend_i32_s(uV)
	om = base.I64_extend_i32_s(Kz)
	on = base.I64_extend_i32_s(uY * uX)
	zn = base.I64_extend_i32_s(uY)
	ag7 = a8*em + om*om + a9*en + on*zn + hs*base.I64_extend_i32_s(uW<<(uint(cP)%32)) + ba*j7
	ht = 33554432
	ag8 = ag7 + ht
	hu = 26
	ag9 = a8*en + j6*zl + rN*a9 + hs*zm + ba*hr + ag8>>(uint(hu)%64)
	oo = 16777216
	aha = ag9 + oo
	op = 25
	ahb = em*zl + en*j6 + j7*a8 + hr*a9 + hs*rM + ba*zm + aha>>(uint(op)%64)
	ahc = ahb + ht
	oq = 4227858432
	axl = ahb - ahc&oq
	*(*uint32)(unsafe.Add(a, uint32(Kt))) = uint32(axl)
	ahd = base.I64_extend_i32_s(KC)
	zo = base.I64_extend_i32_s(uW * KG)
	zp = base.I64_extend_i32_s(Kx << (uint(cP) % 32))
	ahe = base.I64_extend_i32_s(KD)
	ahf = base.I64_extend_i32_s(uV*uX)*rN + ahe*ahe + zo*zp + em*on + hs*j6 + a8*ba
	ahg = ahf + ht
	ahh = j7*zo + a9*ahd + en*on + hs*em + ba*om + ahg>>(uint(hu)%64)
	ahi = ahh + oo
	ahj = a9*om + a8*ahd + zo*hr + j7*on + hs*zp + ba*em + ahi>>(uint(op)%64)
	ahk = ahj + ht
	axm = ahj - ahk&oq
	*(*uint32)(unsafe.Add(a, uint32(Ky))) = uint32(axm)
	ahl = j6*rN + en*em + a8*hr + a9*zn + ba*rM + ahc>>(uint(hu)%64)
	ahm = ahl + oo
	or = 4261412864
	axn = ahl - ahm&or
	*(*uint32)(unsafe.Add(a, uint32(KJ))) = uint32(axn)
	ahn = a9*zl + a8*om + hr*on + hs*j7 + ba*en + ahk>>(uint(hu)%64)
	aho = ahn + oo
	axo = ahn - aho&or
	*(*uint32)(unsafe.Add(a, uint32(Ku))) = uint32(axo)
	ahp = base.I64_extend_i32_s(KI)
	ahq = hr*j6 + en*en + em*j7 + a8*zm + a9*rM + ba*ahp + ahm>>(uint(op)%64)
	ahr = ahq + ht
	axp = ahq - ahr&oq
	*(*uint32)(unsafe.Add(a, uint32(KE))) = uint32(axp)
	ahs = -67108864
	aht = ag7 - ag8&ahs + aho>>(uint(op)%64)
	ahu = aht + ht
	axq = ag9 - aha&or + int64(uint64(ahu)>>(uint(hu)%64))
	*(*uint32)(unsafe.Add(a, uint32(KA))) = uint32(axq)
	axr = aht - ahu&oq
	*(*uint32)(unsafe.Add(a, uint32(Kw))) = uint32(axr)
	ahv = em*hr + rN*zp + j6*zn + a8*rM + a9*ahp + ahr>>(uint(hu)%64)
	ahw = ahv + oo
	axs = ahv - ahw&or
	*(*uint32)(unsafe.Add(a, uint32(KH))) = uint32(axs)
	ahx = ahf - ahg&ahs + ahw>>(uint(op)%64)*19
	ahy = ahx + ht
	axt = ahh - ahi&or + int64(uint64(ahy)>>(uint(hu)%64))
	*(*uint32)(unsafe.Add(a, uint32(KB))) = uint32(axt)
	axu = ahx - ahy&oq
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(axu)
	KK = b + 24
	KL = b + 12
	KM = *(*int32)(unsafe.Add(a, uint32(KL)))
	cQ = 1
	eo = base.I64_extend_i32_s(KM << (uint(cQ) % 32))
	zq = base.I64_extend_i32_s(KM)
	KN = b + 16
	KO = *(*int32)(unsafe.Add(a, uint32(KN)))
	ep = base.I64_extend_i32_s(KO)
	KP = b + 8
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)))
	j8 = base.I64_extend_i32_s(KQ << (uint(cQ) % 32))
	KR = b + 20
	uZ = *(*int32)(unsafe.Add(a, uint32(KR)))
	j9 = base.I64_extend_i32_s(uZ << (uint(cQ) % 32))
	KS = b + 4
	KT = *(*int32)(unsafe.Add(a, uint32(KS)))
	bb = base.I64_extend_i32_s(KT << (uint(cQ) % 32))
	u0 = *(*int32)(unsafe.Add(a, uint32(KK)))
	hv = base.I64_extend_i32_s(u0)
	KU = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = base.I64_extend_i32_s(KU << (uint(cQ) % 32))
	KV = b + 32
	KW = *(*int32)(unsafe.Add(a, uint32(KV)))
	KX = 19
	hw = base.I64_extend_i32_s(KW * KX)
	rO = base.I64_extend_i32_s(KW)
	KY = b + 36
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)))
	u1 = 38
	bd = base.I64_extend_i32_s(KZ * u1)
	K0 = b + 28
	u2 = *(*int32)(unsafe.Add(a, uint32(K0)))
	zr = base.I64_extend_i32_s(u2 << (uint(cQ) % 32))
	rP = base.I64_extend_i32_s(uZ)
	os = base.I64_extend_i32_s(KQ)
	ot = base.I64_extend_i32_s(u2 * u1)
	zs = base.I64_extend_i32_s(u2)
	ahz = bb*eo + os*os + bc*ep + ot*zs + hw*base.I64_extend_i32_s(u0<<(uint(cQ)%32)) + bd*j9
	hx = 33554432
	ahA = ahz + hx
	hy = 26
	ahB = bb*ep + j8*zq + rP*bc + hw*zr + bd*hv + ahA>>(uint(hy)%64)
	ou = 16777216
	ahC = ahB + ou
	ov = 25
	ahD = eo*zq + ep*j8 + j9*bb + hv*bc + hw*rO + bd*zr + ahC>>(uint(ov)%64)
	ahE = ahD + hx
	ow = 4227858432
	axv = ahD - ahE&ow
	*(*uint32)(unsafe.Add(a, uint32(KK))) = uint32(axv)
	ahF = base.I64_extend_i32_s(KT)
	zt = base.I64_extend_i32_s(u0 * KX)
	zu = base.I64_extend_i32_s(KO << (uint(cQ) % 32))
	ahG = base.I64_extend_i32_s(KU)
	ahH = base.I64_extend_i32_s(uZ*u1)*rP + ahG*ahG + zt*zu + eo*ot + hw*j8 + bb*bd
	ahI = ahH + hx
	ahJ = j9*zt + bc*ahF + ep*ot + hw*eo + bd*os + ahI>>(uint(hy)%64)
	ahK = ahJ + ou
	ahL = bc*os + bb*ahF + zt*hv + j9*ot + hw*zu + bd*eo + ahK>>(uint(ov)%64)
	ahM = ahL + hx
	axw = ahL - ahM&ow
	*(*uint32)(unsafe.Add(a, uint32(KP))) = uint32(axw)
	ahN = j8*rP + ep*eo + bb*hv + bc*zs + bd*rO + ahE>>(uint(hy)%64)
	ahO = ahN + ou
	ox = 4261412864
	axx = ahN - ahO&ox
	*(*uint32)(unsafe.Add(a, uint32(K0))) = uint32(axx)
	ahP = bc*zq + bb*os + hv*ot + hw*j9 + bd*ep + ahM>>(uint(hy)%64)
	ahQ = ahP + ou
	axy = ahP - ahQ&ox
	*(*uint32)(unsafe.Add(a, uint32(KL))) = uint32(axy)
	ahR = base.I64_extend_i32_s(KZ)
	ahS = hv*j8 + ep*ep + eo*j9 + bb*zr + bc*rO + bd*ahR + ahO>>(uint(ov)%64)
	ahT = ahS + hx
	axz = ahS - ahT&ow
	*(*uint32)(unsafe.Add(a, uint32(KV))) = uint32(axz)
	ahU = -67108864
	ahV = ahz - ahA&ahU + ahQ>>(uint(ov)%64)
	ahW = ahV + hx
	axA = ahB - ahC&ox + int64(uint64(ahW)>>(uint(hy)%64))
	*(*uint32)(unsafe.Add(a, uint32(KR))) = uint32(axA)
	axB = ahV - ahW&ow
	*(*uint32)(unsafe.Add(a, uint32(KN))) = uint32(axB)
	ahX = eo*hv + rP*zu + j8*zs + bb*rO + bc*ahR + ahT>>(uint(hy)%64)
	ahY = ahX + ou
	axC = ahX - ahY&ox
	*(*uint32)(unsafe.Add(a, uint32(KY))) = uint32(axC)
	ahZ = ahH - ahI&ahU + ahY>>(uint(ov)%64)*19
	ah0 = ahZ + hx
	axD = ahJ - ahK&ox + int64(uint64(ah0)>>(uint(hy)%64))
	*(*uint32)(unsafe.Add(a, uint32(KS))) = uint32(axD)
	axE = ahZ - ah0&ow
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(axE)
	K1 = b + 24
	K2 = b + 12
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)))
	cR = 1
	eq = base.I64_extend_i32_s(K3 << (uint(cR) % 32))
	zv = base.I64_extend_i32_s(K3)
	K4 = b + 16
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)))
	er = base.I64_extend_i32_s(K5)
	K6 = b + 8
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)))
	ka = base.I64_extend_i32_s(K7 << (uint(cR) % 32))
	K8 = b + 20
	u3 = *(*int32)(unsafe.Add(a, uint32(K8)))
	kb = base.I64_extend_i32_s(u3 << (uint(cR) % 32))
	K9 = b + 4
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	be = base.I64_extend_i32_s(La << (uint(cR) % 32))
	u4 = *(*int32)(unsafe.Add(a, uint32(K1)))
	hz = base.I64_extend_i32_s(u4)
	Lb = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = base.I64_extend_i32_s(Lb << (uint(cR) % 32))
	Lc = b + 32
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)))
	Le = 19
	hA = base.I64_extend_i32_s(Ld * Le)
	rQ = base.I64_extend_i32_s(Ld)
	Lf = b + 36
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)))
	u5 = 38
	bg = base.I64_extend_i32_s(Lg * u5)
	Lh = b + 28
	u6 = *(*int32)(unsafe.Add(a, uint32(Lh)))
	zw = base.I64_extend_i32_s(u6 << (uint(cR) % 32))
	rR = base.I64_extend_i32_s(u3)
	oy = base.I64_extend_i32_s(K7)
	oz = base.I64_extend_i32_s(u6 * u5)
	zx = base.I64_extend_i32_s(u6)
	ah1 = be*eq + oy*oy + bf*er + oz*zx + hA*base.I64_extend_i32_s(u4<<(uint(cR)%32)) + bg*kb
	hB = 33554432
	ah2 = ah1 + hB
	hC = 26
	ah3 = be*er + ka*zv + rR*bf + hA*zw + bg*hz + ah2>>(uint(hC)%64)
	oA = 16777216
	ah4 = ah3 + oA
	oB = 25
	ah5 = eq*zv + er*ka + kb*be + hz*bf + hA*rQ + bg*zw + ah4>>(uint(oB)%64)
	ah6 = ah5 + hB
	oC = 4227858432
	axF = ah5 - ah6&oC
	*(*uint32)(unsafe.Add(a, uint32(K1))) = uint32(axF)
	ah7 = base.I64_extend_i32_s(La)
	zy = base.I64_extend_i32_s(u4 * Le)
	zz = base.I64_extend_i32_s(K5 << (uint(cR) % 32))
	ah8 = base.I64_extend_i32_s(Lb)
	ah9 = base.I64_extend_i32_s(u3*u5)*rR + ah8*ah8 + zy*zz + eq*oz + hA*ka + be*bg
	aia = ah9 + hB
	aib = kb*zy + bf*ah7 + er*oz + hA*eq + bg*oy + aia>>(uint(hC)%64)
	aic = aib + oA
	aid = bf*oy + be*ah7 + zy*hz + kb*oz + hA*zz + bg*eq + aic>>(uint(oB)%64)
	aie = aid + hB
	axG = aid - aie&oC
	*(*uint32)(unsafe.Add(a, uint32(K6))) = uint32(axG)
	aif = ka*rR + er*eq + be*hz + bf*zx + bg*rQ + ah6>>(uint(hC)%64)
	aig = aif + oA
	oD = 4261412864
	axH = aif - aig&oD
	*(*uint32)(unsafe.Add(a, uint32(Lh))) = uint32(axH)
	aih = bf*zv + be*oy + hz*oz + hA*kb + bg*er + aie>>(uint(hC)%64)
	aii = aih + oA
	axI = aih - aii&oD
	*(*uint32)(unsafe.Add(a, uint32(K2))) = uint32(axI)
	aij = base.I64_extend_i32_s(Lg)
	aik = hz*ka + er*er + eq*kb + be*zw + bf*rQ + bg*aij + aig>>(uint(oB)%64)
	ail = aik + hB
	axJ = aik - ail&oC
	*(*uint32)(unsafe.Add(a, uint32(Lc))) = uint32(axJ)
	aim = -67108864
	ain = ah1 - ah2&aim + aii>>(uint(oB)%64)
	aio = ain + hB
	axK = ah3 - ah4&oD + int64(uint64(aio)>>(uint(hC)%64))
	*(*uint32)(unsafe.Add(a, uint32(K8))) = uint32(axK)
	axL = ain - aio&oC
	*(*uint32)(unsafe.Add(a, uint32(K4))) = uint32(axL)
	aip = eq*hz + rR*zz + ka*zx + be*rQ + bf*aij + ail>>(uint(hC)%64)
	aiq = aip + oA
	axM = aip - aiq&oD
	*(*uint32)(unsafe.Add(a, uint32(Lf))) = uint32(axM)
	air = ah9 - aia&aim + aiq>>(uint(oB)%64)*19
	ais = air + hB
	axN = aib - aic&oD + int64(uint64(ais)>>(uint(hC)%64))
	*(*uint32)(unsafe.Add(a, uint32(K9))) = uint32(axN)
	axO = air - ais&oC
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(axO)
	qA = b + 48
	Fn27416(m, qA, b, qA)
	a = m.M
	Li = b + 72
	Lj = b + 60
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)))
	cS = 1
	es = base.I64_extend_i32_s(Lk << (uint(cS) % 32))
	zA = base.I64_extend_i32_s(Lk)
	Ll = b + 64
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)))
	et = base.I64_extend_i32_s(Lm)
	Ln = b + 56
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)))
	kc = base.I64_extend_i32_s(Lo << (uint(cS) % 32))
	Lp = b + 68
	u7 = *(*int32)(unsafe.Add(a, uint32(Lp)))
	kd = base.I64_extend_i32_s(u7 << (uint(cS) % 32))
	Lq = b + 52
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	bh = base.I64_extend_i32_s(Lr << (uint(cS) % 32))
	u8 = *(*int32)(unsafe.Add(a, uint32(Li)))
	hD = base.I64_extend_i32_s(u8)
	Ls = *(*int32)(unsafe.Add(a, uint32(qA)))
	bi = base.I64_extend_i32_s(Ls << (uint(cS) % 32))
	Lt = b + 80
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)))
	Lv = 19
	hE = base.I64_extend_i32_s(Lu * Lv)
	rS = base.I64_extend_i32_s(Lu)
	Lw = b + 84
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)))
	u9 = 38
	bj = base.I64_extend_i32_s(Lx * u9)
	Ly = b + 76
	va = *(*int32)(unsafe.Add(a, uint32(Ly)))
	zB = base.I64_extend_i32_s(va << (uint(cS) % 32))
	rT = base.I64_extend_i32_s(u7)
	oE = base.I64_extend_i32_s(Lo)
	oF = base.I64_extend_i32_s(va * u9)
	zC = base.I64_extend_i32_s(va)
	ait = bh*es + oE*oE + bi*et + oF*zC + hE*base.I64_extend_i32_s(u8<<(uint(cS)%32)) + bj*kd
	hF = 33554432
	aiu = ait + hF
	hG = 26
	aiv = bh*et + kc*zA + rT*bi + hE*zB + bj*hD + aiu>>(uint(hG)%64)
	oG = 16777216
	aiw = aiv + oG
	oH = 25
	aix = es*zA + et*kc + kd*bh + hD*bi + hE*rS + bj*zB + aiw>>(uint(oH)%64)
	aiy = aix + hF
	oI = 4227858432
	axP = aix - aiy&oI
	*(*uint32)(unsafe.Add(a, uint32(Li))) = uint32(axP)
	aiz = base.I64_extend_i32_s(Lr)
	zD = base.I64_extend_i32_s(u8 * Lv)
	zE = base.I64_extend_i32_s(Lm << (uint(cS) % 32))
	aiA = base.I64_extend_i32_s(Ls)
	aiB = base.I64_extend_i32_s(u7*u9)*rT + aiA*aiA + zD*zE + es*oF + hE*kc + bh*bj
	aiC = aiB + hF
	aiD = kd*zD + bi*aiz + et*oF + hE*es + bj*oE + aiC>>(uint(hG)%64)
	aiE = aiD + oG
	aiF = bi*oE + bh*aiz + zD*hD + kd*oF + hE*zE + bj*es + aiE>>(uint(oH)%64)
	aiG = aiF + hF
	axQ = aiF - aiG&oI
	*(*uint32)(unsafe.Add(a, uint32(Ln))) = uint32(axQ)
	aiH = kc*rT + et*es + bh*hD + bi*zC + bj*rS + aiy>>(uint(hG)%64)
	aiI = aiH + oG
	oJ = 4261412864
	axR = aiH - aiI&oJ
	*(*uint32)(unsafe.Add(a, uint32(Ly))) = uint32(axR)
	aiJ = bi*zA + bh*oE + hD*oF + hE*kd + bj*et + aiG>>(uint(hG)%64)
	aiK = aiJ + oG
	axS = aiJ - aiK&oJ
	*(*uint32)(unsafe.Add(a, uint32(Lj))) = uint32(axS)
	aiL = base.I64_extend_i32_s(Lx)
	aiM = hD*kc + et*et + es*kd + bh*zB + bi*rS + bj*aiL + aiI>>(uint(oH)%64)
	aiN = aiM + hF
	axT = aiM - aiN&oI
	*(*uint32)(unsafe.Add(a, uint32(Lt))) = uint32(axT)
	aiO = -67108864
	aiP = ait - aiu&aiO + aiK>>(uint(oH)%64)
	aiQ = aiP + hF
	axU = aiv - aiw&oJ + int64(uint64(aiQ)>>(uint(hG)%64))
	*(*uint32)(unsafe.Add(a, uint32(Lp))) = uint32(axU)
	axV = aiP - aiQ&oI
	*(*uint32)(unsafe.Add(a, uint32(Ll))) = uint32(axV)
	aiR = es*hD + rT*zE + kc*zC + bh*rS + bi*aiL + aiN>>(uint(hG)%64)
	aiS = aiR + oG
	axW = aiR - aiS&oJ
	*(*uint32)(unsafe.Add(a, uint32(Lw))) = uint32(axW)
	aiT = aiB - aiC&aiO + aiS>>(uint(oH)%64)*19
	aiU = aiT + hF
	axX = aiD - aiE&oJ + int64(uint64(aiU)>>(uint(hG)%64))
	*(*uint32)(unsafe.Add(a, uint32(Lq))) = uint32(axX)
	axY = aiT - aiU&oI
	*(*uint32)(unsafe.Add(a, uint32(qA))) = uint32(axY)
	Lz = b + 48
	LA = b + 72
	LB = b + 60
	LC = *(*int32)(unsafe.Add(a, uint32(LB)))
	cT = 1
	eu = base.I64_extend_i32_s(LC << (uint(cT) % 32))
	zF = base.I64_extend_i32_s(LC)
	LD = b + 64
	LE = *(*int32)(unsafe.Add(a, uint32(LD)))
	ev = base.I64_extend_i32_s(LE)
	LF = b + 56
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	ke = base.I64_extend_i32_s(LG << (uint(cT) % 32))
	LH = b + 68
	vb = *(*int32)(unsafe.Add(a, uint32(LH)))
	kf = base.I64_extend_i32_s(vb << (uint(cT) % 32))
	LI = b + 52
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)))
	bk = base.I64_extend_i32_s(LJ << (uint(cT) % 32))
	vc = *(*int32)(unsafe.Add(a, uint32(LA)))
	hH = base.I64_extend_i32_s(vc)
	LK = *(*int32)(unsafe.Add(a, uint32(Lz)))
	bl = base.I64_extend_i32_s(LK << (uint(cT) % 32))
	LL = b + 80
	LM = *(*int32)(unsafe.Add(a, uint32(LL)))
	LN = 19
	hI = base.I64_extend_i32_s(LM * LN)
	rU = base.I64_extend_i32_s(LM)
	LO = b + 84
	LP = *(*int32)(unsafe.Add(a, uint32(LO)))
	vd = 38
	bm = base.I64_extend_i32_s(LP * vd)
	LQ = b + 76
	ve = *(*int32)(unsafe.Add(a, uint32(LQ)))
	zG = base.I64_extend_i32_s(ve << (uint(cT) % 32))
	rV = base.I64_extend_i32_s(vb)
	oK = base.I64_extend_i32_s(LG)
	oL = base.I64_extend_i32_s(ve * vd)
	zH = base.I64_extend_i32_s(ve)
	aiV = bk*eu + oK*oK + bl*ev + oL*zH + hI*base.I64_extend_i32_s(vc<<(uint(cT)%32)) + bm*kf
	hJ = 33554432
	aiW = aiV + hJ
	hK = 26
	aiX = bk*ev + ke*zF + rV*bl + hI*zG + bm*hH + aiW>>(uint(hK)%64)
	oM = 16777216
	aiY = aiX + oM
	oN = 25
	aiZ = eu*zF + ev*ke + kf*bk + hH*bl + hI*rU + bm*zG + aiY>>(uint(oN)%64)
	ai0 = aiZ + hJ
	oO = 4227858432
	axZ = aiZ - ai0&oO
	*(*uint32)(unsafe.Add(a, uint32(LA))) = uint32(axZ)
	ai1 = base.I64_extend_i32_s(LJ)
	zI = base.I64_extend_i32_s(vc * LN)
	zJ = base.I64_extend_i32_s(LE << (uint(cT) % 32))
	ai2 = base.I64_extend_i32_s(LK)
	ai3 = base.I64_extend_i32_s(vb*vd)*rV + ai2*ai2 + zI*zJ + eu*oL + hI*ke + bk*bm
	ai4 = ai3 + hJ
	ai5 = kf*zI + bl*ai1 + ev*oL + hI*eu + bm*oK + ai4>>(uint(hK)%64)
	ai6 = ai5 + oM
	ai7 = bl*oK + bk*ai1 + zI*hH + kf*oL + hI*zJ + bm*eu + ai6>>(uint(oN)%64)
	ai8 = ai7 + hJ
	ax0 = ai7 - ai8&oO
	*(*uint32)(unsafe.Add(a, uint32(LF))) = uint32(ax0)
	ai9 = ke*rV + ev*eu + bk*hH + bl*zH + bm*rU + ai0>>(uint(hK)%64)
	aja = ai9 + oM
	oP = 4261412864
	ax1 = ai9 - aja&oP
	*(*uint32)(unsafe.Add(a, uint32(LQ))) = uint32(ax1)
	ajb = bl*zF + bk*oK + hH*oL + hI*kf + bm*ev + ai8>>(uint(hK)%64)
	ajc = ajb + oM
	ax2 = ajb - ajc&oP
	*(*uint32)(unsafe.Add(a, uint32(LB))) = uint32(ax2)
	ajd = base.I64_extend_i32_s(LP)
	aje = hH*ke + ev*ev + eu*kf + bk*zG + bl*rU + bm*ajd + aja>>(uint(oN)%64)
	ajf = aje + hJ
	ax3 = aje - ajf&oO
	*(*uint32)(unsafe.Add(a, uint32(LL))) = uint32(ax3)
	ajg = -67108864
	ajh = aiV - aiW&ajg + ajc>>(uint(oN)%64)
	aji = ajh + hJ
	ax4 = aiX - aiY&oP + int64(uint64(aji)>>(uint(hK)%64))
	*(*uint32)(unsafe.Add(a, uint32(LH))) = uint32(ax4)
	ax5 = ajh - aji&oO
	*(*uint32)(unsafe.Add(a, uint32(LD))) = uint32(ax5)
	ajj = eu*hH + rV*zJ + ke*zH + bk*rU + bl*ajd + ajf>>(uint(hK)%64)
	ajk = ajj + oM
	ax6 = ajj - ajk&oP
	*(*uint32)(unsafe.Add(a, uint32(LO))) = uint32(ax6)
	ajl = ai3 - ai4&ajg + ajk>>(uint(oN)%64)*19
	ajm = ajl + hJ
	ax7 = ai5 - ai6&oP + int64(uint64(ajm)>>(uint(hK)%64))
	*(*uint32)(unsafe.Add(a, uint32(LI))) = uint32(ax7)
	ax8 = ajl - ajm&oO
	*(*uint32)(unsafe.Add(a, uint32(Lz))) = uint32(ax8)
	LR = b + 48
	LS = b + 72
	LT = b + 60
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	cU = 1
	ew = base.I64_extend_i32_s(LU << (uint(cU) % 32))
	zK = base.I64_extend_i32_s(LU)
	LV = b + 64
	LW = *(*int32)(unsafe.Add(a, uint32(LV)))
	ex = base.I64_extend_i32_s(LW)
	LX = b + 56
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	kg = base.I64_extend_i32_s(LY << (uint(cU) % 32))
	LZ = b + 68
	vf = *(*int32)(unsafe.Add(a, uint32(LZ)))
	kh = base.I64_extend_i32_s(vf << (uint(cU) % 32))
	L0 = b + 52
	L1 = *(*int32)(unsafe.Add(a, uint32(L0)))
	bn = base.I64_extend_i32_s(L1 << (uint(cU) % 32))
	vg = *(*int32)(unsafe.Add(a, uint32(LS)))
	hL = base.I64_extend_i32_s(vg)
	L2 = *(*int32)(unsafe.Add(a, uint32(LR)))
	bo = base.I64_extend_i32_s(L2 << (uint(cU) % 32))
	L3 = b + 80
	L4 = *(*int32)(unsafe.Add(a, uint32(L3)))
	L5 = 19
	hM = base.I64_extend_i32_s(L4 * L5)
	rW = base.I64_extend_i32_s(L4)
	L6 = b + 84
	L7 = *(*int32)(unsafe.Add(a, uint32(L6)))
	vh = 38
	bp = base.I64_extend_i32_s(L7 * vh)
	L8 = b + 76
	vi = *(*int32)(unsafe.Add(a, uint32(L8)))
	zL = base.I64_extend_i32_s(vi << (uint(cU) % 32))
	rX = base.I64_extend_i32_s(vf)
	oQ = base.I64_extend_i32_s(LY)
	oR = base.I64_extend_i32_s(vi * vh)
	zM = base.I64_extend_i32_s(vi)
	ajn = bn*ew + oQ*oQ + bo*ex + oR*zM + hM*base.I64_extend_i32_s(vg<<(uint(cU)%32)) + bp*kh
	hN = 33554432
	ajo = ajn + hN
	hO = 26
	ajp = bn*ex + kg*zK + rX*bo + hM*zL + bp*hL + ajo>>(uint(hO)%64)
	oS = 16777216
	ajq = ajp + oS
	oT = 25
	ajr = ew*zK + ex*kg + kh*bn + hL*bo + hM*rW + bp*zL + ajq>>(uint(oT)%64)
	ajs = ajr + hN
	oU = 4227858432
	ax9 = ajr - ajs&oU
	*(*uint32)(unsafe.Add(a, uint32(LS))) = uint32(ax9)
	ajt = base.I64_extend_i32_s(L1)
	zN = base.I64_extend_i32_s(vg * L5)
	zO = base.I64_extend_i32_s(LW << (uint(cU) % 32))
	aju = base.I64_extend_i32_s(L2)
	ajv = base.I64_extend_i32_s(vf*vh)*rX + aju*aju + zN*zO + ew*oR + hM*kg + bn*bp
	ajw = ajv + hN
	ajx = kh*zN + bo*ajt + ex*oR + hM*ew + bp*oQ + ajw>>(uint(hO)%64)
	ajy = ajx + oS
	ajz = bo*oQ + bn*ajt + zN*hL + kh*oR + hM*zO + bp*ew + ajy>>(uint(oT)%64)
	ajA = ajz + hN
	aya = ajz - ajA&oU
	*(*uint32)(unsafe.Add(a, uint32(LX))) = uint32(aya)
	ajB = kg*rX + ex*ew + bn*hL + bo*zM + bp*rW + ajs>>(uint(hO)%64)
	ajC = ajB + oS
	oV = 4261412864
	ayb = ajB - ajC&oV
	*(*uint32)(unsafe.Add(a, uint32(L8))) = uint32(ayb)
	ajD = bo*zK + bn*oQ + hL*oR + hM*kh + bp*ex + ajA>>(uint(hO)%64)
	ajE = ajD + oS
	ayc = ajD - ajE&oV
	*(*uint32)(unsafe.Add(a, uint32(LT))) = uint32(ayc)
	ajF = base.I64_extend_i32_s(L7)
	ajG = hL*kg + ex*ex + ew*kh + bn*zL + bo*rW + bp*ajF + ajC>>(uint(oT)%64)
	ajH = ajG + hN
	ayd = ajG - ajH&oU
	*(*uint32)(unsafe.Add(a, uint32(L3))) = uint32(ayd)
	ajI = -67108864
	ajJ = ajn - ajo&ajI + ajE>>(uint(oT)%64)
	ajK = ajJ + hN
	aye = ajp - ajq&oV + int64(uint64(ajK)>>(uint(hO)%64))
	*(*uint32)(unsafe.Add(a, uint32(LZ))) = uint32(aye)
	ayf = ajJ - ajK&oU
	*(*uint32)(unsafe.Add(a, uint32(LV))) = uint32(ayf)
	ajL = ew*hL + rX*zO + kg*zM + bn*rW + bo*ajF + ajH>>(uint(hO)%64)
	ajM = ajL + oS
	ayg = ajL - ajM&oV
	*(*uint32)(unsafe.Add(a, uint32(L6))) = uint32(ayg)
	ajN = ajv - ajw&ajI + ajM>>(uint(oT)%64)*19
	ajO = ajN + hN
	ayh = ajx - ajy&oV + int64(uint64(ajO)>>(uint(hO)%64))
	*(*uint32)(unsafe.Add(a, uint32(L0))) = uint32(ayh)
	ayi = ajN - ajO&oU
	*(*uint32)(unsafe.Add(a, uint32(LR))) = uint32(ayi)
	L9 = b + 48
	Ma = b + 72
	Mb = b + 60
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb)))
	cV = 1
	ey = base.I64_extend_i32_s(Mc << (uint(cV) % 32))
	zP = base.I64_extend_i32_s(Mc)
	Md = b + 64
	Me = *(*int32)(unsafe.Add(a, uint32(Md)))
	ez = base.I64_extend_i32_s(Me)
	Mf = b + 56
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)))
	ki = base.I64_extend_i32_s(Mg << (uint(cV) % 32))
	Mh = b + 68
	vj = *(*int32)(unsafe.Add(a, uint32(Mh)))
	kj = base.I64_extend_i32_s(vj << (uint(cV) % 32))
	Mi = b + 52
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)))
	bq = base.I64_extend_i32_s(Mj << (uint(cV) % 32))
	vk = *(*int32)(unsafe.Add(a, uint32(Ma)))
	hP = base.I64_extend_i32_s(vk)
	Mk = *(*int32)(unsafe.Add(a, uint32(L9)))
	br = base.I64_extend_i32_s(Mk << (uint(cV) % 32))
	Ml = b + 80
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)))
	Mn = 19
	hQ = base.I64_extend_i32_s(Mm * Mn)
	rY = base.I64_extend_i32_s(Mm)
	Mo = b + 84
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)))
	vl = 38
	bs = base.I64_extend_i32_s(Mp * vl)
	Mq = b + 76
	vm = *(*int32)(unsafe.Add(a, uint32(Mq)))
	zQ = base.I64_extend_i32_s(vm << (uint(cV) % 32))
	rZ = base.I64_extend_i32_s(vj)
	oW = base.I64_extend_i32_s(Mg)
	oX = base.I64_extend_i32_s(vm * vl)
	zR = base.I64_extend_i32_s(vm)
	ajP = bq*ey + oW*oW + br*ez + oX*zR + hQ*base.I64_extend_i32_s(vk<<(uint(cV)%32)) + bs*kj
	hR = 33554432
	ajQ = ajP + hR
	hS = 26
	ajR = bq*ez + ki*zP + rZ*br + hQ*zQ + bs*hP + ajQ>>(uint(hS)%64)
	oY = 16777216
	ajS = ajR + oY
	oZ = 25
	ajT = ey*zP + ez*ki + kj*bq + hP*br + hQ*rY + bs*zQ + ajS>>(uint(oZ)%64)
	ajU = ajT + hR
	o0 = 4227858432
	ayj = ajT - ajU&o0
	*(*uint32)(unsafe.Add(a, uint32(Ma))) = uint32(ayj)
	ajV = base.I64_extend_i32_s(Mj)
	zS = base.I64_extend_i32_s(vk * Mn)
	zT = base.I64_extend_i32_s(Me << (uint(cV) % 32))
	ajW = base.I64_extend_i32_s(Mk)
	ajX = base.I64_extend_i32_s(vj*vl)*rZ + ajW*ajW + zS*zT + ey*oX + hQ*ki + bq*bs
	ajY = ajX + hR
	ajZ = kj*zS + br*ajV + ez*oX + hQ*ey + bs*oW + ajY>>(uint(hS)%64)
	aj0 = ajZ + oY
	aj1 = br*oW + bq*ajV + zS*hP + kj*oX + hQ*zT + bs*ey + aj0>>(uint(oZ)%64)
	aj2 = aj1 + hR
	ayk = aj1 - aj2&o0
	*(*uint32)(unsafe.Add(a, uint32(Mf))) = uint32(ayk)
	aj3 = ki*rZ + ez*ey + bq*hP + br*zR + bs*rY + ajU>>(uint(hS)%64)
	aj4 = aj3 + oY
	o1 = 4261412864
	ayl = aj3 - aj4&o1
	*(*uint32)(unsafe.Add(a, uint32(Mq))) = uint32(ayl)
	aj5 = br*zP + bq*oW + hP*oX + hQ*kj + bs*ez + aj2>>(uint(hS)%64)
	aj6 = aj5 + oY
	aym = aj5 - aj6&o1
	*(*uint32)(unsafe.Add(a, uint32(Mb))) = uint32(aym)
	aj7 = base.I64_extend_i32_s(Mp)
	aj8 = hP*ki + ez*ez + ey*kj + bq*zQ + br*rY + bs*aj7 + aj4>>(uint(oZ)%64)
	aj9 = aj8 + hR
	ayn = aj8 - aj9&o0
	*(*uint32)(unsafe.Add(a, uint32(Ml))) = uint32(ayn)
	aka = -67108864
	akb = ajP - ajQ&aka + aj6>>(uint(oZ)%64)
	akc = akb + hR
	ayo = ajR - ajS&o1 + int64(uint64(akc)>>(uint(hS)%64))
	*(*uint32)(unsafe.Add(a, uint32(Mh))) = uint32(ayo)
	ayp = akb - akc&o0
	*(*uint32)(unsafe.Add(a, uint32(Md))) = uint32(ayp)
	akd = ey*hP + rZ*zT + ki*zR + bq*rY + br*aj7 + aj9>>(uint(hS)%64)
	ake = akd + oY
	ayq = akd - ake&o1
	*(*uint32)(unsafe.Add(a, uint32(Mo))) = uint32(ayq)
	akf = ajX - ajY&aka + ake>>(uint(oZ)%64)*19
	akg = akf + hR
	ayr = ajZ - aj0&o1 + int64(uint64(akg)>>(uint(hS)%64))
	*(*uint32)(unsafe.Add(a, uint32(Mi))) = uint32(ayr)
	ays = akf - akg&o0
	*(*uint32)(unsafe.Add(a, uint32(L9))) = uint32(ays)
	Mr = b + 48
	Ms = b + 72
	Mt = b + 60
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	cW = 1
	eA = base.I64_extend_i32_s(Mu << (uint(cW) % 32))
	zU = base.I64_extend_i32_s(Mu)
	Mv = b + 64
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	eB = base.I64_extend_i32_s(Mw)
	Mx = b + 56
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	kk = base.I64_extend_i32_s(My << (uint(cW) % 32))
	Mz = b + 68
	vn = *(*int32)(unsafe.Add(a, uint32(Mz)))
	kl = base.I64_extend_i32_s(vn << (uint(cW) % 32))
	MA = b + 52
	MB = *(*int32)(unsafe.Add(a, uint32(MA)))
	bt = base.I64_extend_i32_s(MB << (uint(cW) % 32))
	vo = *(*int32)(unsafe.Add(a, uint32(Ms)))
	hT = base.I64_extend_i32_s(vo)
	MC = *(*int32)(unsafe.Add(a, uint32(Mr)))
	bu = base.I64_extend_i32_s(MC << (uint(cW) % 32))
	MD = b + 80
	ME = *(*int32)(unsafe.Add(a, uint32(MD)))
	MF = 19
	hU = base.I64_extend_i32_s(ME * MF)
	r0 = base.I64_extend_i32_s(ME)
	MG = b + 84
	MH = *(*int32)(unsafe.Add(a, uint32(MG)))
	vp = 38
	bv = base.I64_extend_i32_s(MH * vp)
	MI = b + 76
	vq = *(*int32)(unsafe.Add(a, uint32(MI)))
	zV = base.I64_extend_i32_s(vq << (uint(cW) % 32))
	r1 = base.I64_extend_i32_s(vn)
	o2 = base.I64_extend_i32_s(My)
	o3 = base.I64_extend_i32_s(vq * vp)
	zW = base.I64_extend_i32_s(vq)
	akh = bt*eA + o2*o2 + bu*eB + o3*zW + hU*base.I64_extend_i32_s(vo<<(uint(cW)%32)) + bv*kl
	hV = 33554432
	aki = akh + hV
	hW = 26
	akj = bt*eB + kk*zU + r1*bu + hU*zV + bv*hT + aki>>(uint(hW)%64)
	o4 = 16777216
	akk = akj + o4
	o5 = 25
	akl = eA*zU + eB*kk + kl*bt + hT*bu + hU*r0 + bv*zV + akk>>(uint(o5)%64)
	akm = akl + hV
	o6 = 4227858432
	ayt = akl - akm&o6
	*(*uint32)(unsafe.Add(a, uint32(Ms))) = uint32(ayt)
	akn = base.I64_extend_i32_s(MB)
	zX = base.I64_extend_i32_s(vo * MF)
	zY = base.I64_extend_i32_s(Mw << (uint(cW) % 32))
	ako = base.I64_extend_i32_s(MC)
	akp = base.I64_extend_i32_s(vn*vp)*r1 + ako*ako + zX*zY + eA*o3 + hU*kk + bt*bv
	akq = akp + hV
	akr = kl*zX + bu*akn + eB*o3 + hU*eA + bv*o2 + akq>>(uint(hW)%64)
	aks = akr + o4
	akt = bu*o2 + bt*akn + zX*hT + kl*o3 + hU*zY + bv*eA + aks>>(uint(o5)%64)
	aku = akt + hV
	ayu = akt - aku&o6
	*(*uint32)(unsafe.Add(a, uint32(Mx))) = uint32(ayu)
	akv = kk*r1 + eB*eA + bt*hT + bu*zW + bv*r0 + akm>>(uint(hW)%64)
	akw = akv + o4
	o7 = 4261412864
	ayv = akv - akw&o7
	*(*uint32)(unsafe.Add(a, uint32(MI))) = uint32(ayv)
	akx = bu*zU + bt*o2 + hT*o3 + hU*kl + bv*eB + aku>>(uint(hW)%64)
	aky = akx + o4
	ayw = akx - aky&o7
	*(*uint32)(unsafe.Add(a, uint32(Mt))) = uint32(ayw)
	akz = base.I64_extend_i32_s(MH)
	akA = hT*kk + eB*eB + eA*kl + bt*zV + bu*r0 + bv*akz + akw>>(uint(o5)%64)
	akB = akA + hV
	ayx = akA - akB&o6
	*(*uint32)(unsafe.Add(a, uint32(MD))) = uint32(ayx)
	akC = -67108864
	akD = akh - aki&akC + aky>>(uint(o5)%64)
	akE = akD + hV
	ayy = akj - akk&o7 + int64(uint64(akE)>>(uint(hW)%64))
	*(*uint32)(unsafe.Add(a, uint32(Mz))) = uint32(ayy)
	ayz = akD - akE&o6
	*(*uint32)(unsafe.Add(a, uint32(Mv))) = uint32(ayz)
	akF = eA*hT + r1*zY + kk*zW + bt*r0 + bu*akz + akB>>(uint(hW)%64)
	akG = akF + o4
	ayA = akF - akG&o7
	*(*uint32)(unsafe.Add(a, uint32(MG))) = uint32(ayA)
	akH = akp - akq&akC + akG>>(uint(o5)%64)*19
	akI = akH + hV
	ayB = akr - aks&o7 + int64(uint64(akI)>>(uint(hW)%64))
	*(*uint32)(unsafe.Add(a, uint32(MA))) = uint32(ayB)
	ayC = akH - akI&o6
	*(*uint32)(unsafe.Add(a, uint32(Mr))) = uint32(ayC)
	MJ = b + 48
	MK = b + 72
	ML = b + 60
	MM = *(*int32)(unsafe.Add(a, uint32(ML)))
	cX = 1
	eC = base.I64_extend_i32_s(MM << (uint(cX) % 32))
	zZ = base.I64_extend_i32_s(MM)
	MN = b + 64
	MO = *(*int32)(unsafe.Add(a, uint32(MN)))
	eD = base.I64_extend_i32_s(MO)
	MP = b + 56
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)))
	km = base.I64_extend_i32_s(MQ << (uint(cX) % 32))
	MR = b + 68
	vr = *(*int32)(unsafe.Add(a, uint32(MR)))
	kn = base.I64_extend_i32_s(vr << (uint(cX) % 32))
	MS = b + 52
	MT = *(*int32)(unsafe.Add(a, uint32(MS)))
	bw = base.I64_extend_i32_s(MT << (uint(cX) % 32))
	vs = *(*int32)(unsafe.Add(a, uint32(MK)))
	hX = base.I64_extend_i32_s(vs)
	MU = *(*int32)(unsafe.Add(a, uint32(MJ)))
	bx = base.I64_extend_i32_s(MU << (uint(cX) % 32))
	MV = b + 80
	MW = *(*int32)(unsafe.Add(a, uint32(MV)))
	MX = 19
	hY = base.I64_extend_i32_s(MW * MX)
	r2 = base.I64_extend_i32_s(MW)
	MY = b + 84
	MZ = *(*int32)(unsafe.Add(a, uint32(MY)))
	vt = 38
	by = base.I64_extend_i32_s(MZ * vt)
	M0 = b + 76
	vu = *(*int32)(unsafe.Add(a, uint32(M0)))
	z0 = base.I64_extend_i32_s(vu << (uint(cX) % 32))
	r3 = base.I64_extend_i32_s(vr)
	o8 = base.I64_extend_i32_s(MQ)
	o9 = base.I64_extend_i32_s(vu * vt)
	z1 = base.I64_extend_i32_s(vu)
	akJ = bw*eC + o8*o8 + bx*eD + o9*z1 + hY*base.I64_extend_i32_s(vs<<(uint(cX)%32)) + by*kn
	hZ = 33554432
	akK = akJ + hZ
	h0 = 26
	akL = bw*eD + km*zZ + r3*bx + hY*z0 + by*hX + akK>>(uint(h0)%64)
	pa = 16777216
	akM = akL + pa
	pb = 25
	akN = eC*zZ + eD*km + kn*bw + hX*bx + hY*r2 + by*z0 + akM>>(uint(pb)%64)
	akO = akN + hZ
	pc = 4227858432
	ayD = akN - akO&pc
	*(*uint32)(unsafe.Add(a, uint32(MK))) = uint32(ayD)
	akP = base.I64_extend_i32_s(MT)
	z2 = base.I64_extend_i32_s(vs * MX)
	z3 = base.I64_extend_i32_s(MO << (uint(cX) % 32))
	akQ = base.I64_extend_i32_s(MU)
	akR = base.I64_extend_i32_s(vr*vt)*r3 + akQ*akQ + z2*z3 + eC*o9 + hY*km + bw*by
	akS = akR + hZ
	akT = kn*z2 + bx*akP + eD*o9 + hY*eC + by*o8 + akS>>(uint(h0)%64)
	akU = akT + pa
	akV = bx*o8 + bw*akP + z2*hX + kn*o9 + hY*z3 + by*eC + akU>>(uint(pb)%64)
	akW = akV + hZ
	ayE = akV - akW&pc
	*(*uint32)(unsafe.Add(a, uint32(MP))) = uint32(ayE)
	akX = km*r3 + eD*eC + bw*hX + bx*z1 + by*r2 + akO>>(uint(h0)%64)
	akY = akX + pa
	pd = 4261412864
	ayF = akX - akY&pd
	*(*uint32)(unsafe.Add(a, uint32(M0))) = uint32(ayF)
	akZ = bx*zZ + bw*o8 + hX*o9 + hY*kn + by*eD + akW>>(uint(h0)%64)
	ak0 = akZ + pa
	ayG = akZ - ak0&pd
	*(*uint32)(unsafe.Add(a, uint32(ML))) = uint32(ayG)
	ak1 = base.I64_extend_i32_s(MZ)
	ak2 = hX*km + eD*eD + eC*kn + bw*z0 + bx*r2 + by*ak1 + akY>>(uint(pb)%64)
	ak3 = ak2 + hZ
	ayH = ak2 - ak3&pc
	*(*uint32)(unsafe.Add(a, uint32(MV))) = uint32(ayH)
	ak4 = -67108864
	ak5 = akJ - akK&ak4 + ak0>>(uint(pb)%64)
	ak6 = ak5 + hZ
	ayI = akL - akM&pd + int64(uint64(ak6)>>(uint(h0)%64))
	*(*uint32)(unsafe.Add(a, uint32(MR))) = uint32(ayI)
	ayJ = ak5 - ak6&pc
	*(*uint32)(unsafe.Add(a, uint32(MN))) = uint32(ayJ)
	ak7 = eC*hX + r3*z3 + km*z1 + bw*r2 + bx*ak1 + ak3>>(uint(h0)%64)
	ak8 = ak7 + pa
	ayK = ak7 - ak8&pd
	*(*uint32)(unsafe.Add(a, uint32(MY))) = uint32(ayK)
	ak9 = akR - akS&ak4 + ak8>>(uint(pb)%64)*19
	ala = ak9 + hZ
	ayL = akT - akU&pd + int64(uint64(ala)>>(uint(h0)%64))
	*(*uint32)(unsafe.Add(a, uint32(MS))) = uint32(ayL)
	ayM = ak9 - ala&pc
	*(*uint32)(unsafe.Add(a, uint32(MJ))) = uint32(ayM)
	M1 = b + 48
	M2 = b + 72
	M3 = b + 60
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)))
	cY = 1
	eE = base.I64_extend_i32_s(M4 << (uint(cY) % 32))
	z4 = base.I64_extend_i32_s(M4)
	M5 = b + 64
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)))
	eF = base.I64_extend_i32_s(M6)
	M7 = b + 56
	M8 = *(*int32)(unsafe.Add(a, uint32(M7)))
	ko = base.I64_extend_i32_s(M8 << (uint(cY) % 32))
	M9 = b + 68
	vv = *(*int32)(unsafe.Add(a, uint32(M9)))
	kp = base.I64_extend_i32_s(vv << (uint(cY) % 32))
	Na = b + 52
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)))
	bz = base.I64_extend_i32_s(Nb << (uint(cY) % 32))
	vw = *(*int32)(unsafe.Add(a, uint32(M2)))
	h1 = base.I64_extend_i32_s(vw)
	Nc = *(*int32)(unsafe.Add(a, uint32(M1)))
	bA = base.I64_extend_i32_s(Nc << (uint(cY) % 32))
	Nd = b + 80
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)))
	Nf = 19
	h2 = base.I64_extend_i32_s(Ne * Nf)
	r4 = base.I64_extend_i32_s(Ne)
	Ng = b + 84
	Nh = *(*int32)(unsafe.Add(a, uint32(Ng)))
	vx = 38
	bB = base.I64_extend_i32_s(Nh * vx)
	Ni = b + 76
	vy = *(*int32)(unsafe.Add(a, uint32(Ni)))
	z5 = base.I64_extend_i32_s(vy << (uint(cY) % 32))
	r5 = base.I64_extend_i32_s(vv)
	pe = base.I64_extend_i32_s(M8)
	pf = base.I64_extend_i32_s(vy * vx)
	z6 = base.I64_extend_i32_s(vy)
	alb = bz*eE + pe*pe + bA*eF + pf*z6 + h2*base.I64_extend_i32_s(vw<<(uint(cY)%32)) + bB*kp
	h3 = 33554432
	alc = alb + h3
	h4 = 26
	ald = bz*eF + ko*z4 + r5*bA + h2*z5 + bB*h1 + alc>>(uint(h4)%64)
	pg = 16777216
	ale = ald + pg
	ph = 25
	alf = eE*z4 + eF*ko + kp*bz + h1*bA + h2*r4 + bB*z5 + ale>>(uint(ph)%64)
	alg = alf + h3
	pi = 4227858432
	ayN = alf - alg&pi
	*(*uint32)(unsafe.Add(a, uint32(M2))) = uint32(ayN)
	alh = base.I64_extend_i32_s(Nb)
	z7 = base.I64_extend_i32_s(vw * Nf)
	z8 = base.I64_extend_i32_s(M6 << (uint(cY) % 32))
	ali = base.I64_extend_i32_s(Nc)
	alj = base.I64_extend_i32_s(vv*vx)*r5 + ali*ali + z7*z8 + eE*pf + h2*ko + bz*bB
	alk = alj + h3
	all = kp*z7 + bA*alh + eF*pf + h2*eE + bB*pe + alk>>(uint(h4)%64)
	alm = all + pg
	aln = bA*pe + bz*alh + z7*h1 + kp*pf + h2*z8 + bB*eE + alm>>(uint(ph)%64)
	alo = aln + h3
	ayO = aln - alo&pi
	*(*uint32)(unsafe.Add(a, uint32(M7))) = uint32(ayO)
	alp = ko*r5 + eF*eE + bz*h1 + bA*z6 + bB*r4 + alg>>(uint(h4)%64)
	alq = alp + pg
	pj = 4261412864
	ayP = alp - alq&pj
	*(*uint32)(unsafe.Add(a, uint32(Ni))) = uint32(ayP)
	alr = bA*z4 + bz*pe + h1*pf + h2*kp + bB*eF + alo>>(uint(h4)%64)
	als = alr + pg
	ayQ = alr - als&pj
	*(*uint32)(unsafe.Add(a, uint32(M3))) = uint32(ayQ)
	alt = base.I64_extend_i32_s(Nh)
	alu = h1*ko + eF*eF + eE*kp + bz*z5 + bA*r4 + bB*alt + alq>>(uint(ph)%64)
	alv = alu + h3
	ayR = alu - alv&pi
	*(*uint32)(unsafe.Add(a, uint32(Nd))) = uint32(ayR)
	alw = -67108864
	alx = alb - alc&alw + als>>(uint(ph)%64)
	aly = alx + h3
	ayS = ald - ale&pj + int64(uint64(aly)>>(uint(h4)%64))
	*(*uint32)(unsafe.Add(a, uint32(M9))) = uint32(ayS)
	ayT = alx - aly&pi
	*(*uint32)(unsafe.Add(a, uint32(M5))) = uint32(ayT)
	alz = eE*h1 + r5*z8 + ko*z6 + bz*r4 + bA*alt + alv>>(uint(h4)%64)
	alA = alz + pg
	ayU = alz - alA&pj
	*(*uint32)(unsafe.Add(a, uint32(Ng))) = uint32(ayU)
	alB = alj - alk&alw + alA>>(uint(ph)%64)*19
	alC = alB + h3
	ayV = all - alm&pj + int64(uint64(alC)>>(uint(h4)%64))
	*(*uint32)(unsafe.Add(a, uint32(Na))) = uint32(ayV)
	ayW = alB - alC&pi
	*(*uint32)(unsafe.Add(a, uint32(M1))) = uint32(ayW)
	Nj = b + 48
	Nk = b + 72
	Nl = b + 60
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)))
	cZ = 1
	eG = base.I64_extend_i32_s(Nm << (uint(cZ) % 32))
	z9 = base.I64_extend_i32_s(Nm)
	Nn = b + 64
	No = *(*int32)(unsafe.Add(a, uint32(Nn)))
	eH = base.I64_extend_i32_s(No)
	Np = b + 56
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)))
	kq = base.I64_extend_i32_s(Nq << (uint(cZ) % 32))
	Nr = b + 68
	vz = *(*int32)(unsafe.Add(a, uint32(Nr)))
	kr = base.I64_extend_i32_s(vz << (uint(cZ) % 32))
	Ns = b + 52
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)))
	bC = base.I64_extend_i32_s(Nt << (uint(cZ) % 32))
	vA = *(*int32)(unsafe.Add(a, uint32(Nk)))
	h5 = base.I64_extend_i32_s(vA)
	Nu = *(*int32)(unsafe.Add(a, uint32(Nj)))
	bD = base.I64_extend_i32_s(Nu << (uint(cZ) % 32))
	Nv = b + 80
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)))
	Nx = 19
	h6 = base.I64_extend_i32_s(Nw * Nx)
	r6 = base.I64_extend_i32_s(Nw)
	Ny = b + 84
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	vB = 38
	bE = base.I64_extend_i32_s(Nz * vB)
	NA = b + 76
	vC = *(*int32)(unsafe.Add(a, uint32(NA)))
	Aa = base.I64_extend_i32_s(vC << (uint(cZ) % 32))
	r7 = base.I64_extend_i32_s(vz)
	pk = base.I64_extend_i32_s(Nq)
	pl = base.I64_extend_i32_s(vC * vB)
	Ab = base.I64_extend_i32_s(vC)
	alD = bC*eG + pk*pk + bD*eH + pl*Ab + h6*base.I64_extend_i32_s(vA<<(uint(cZ)%32)) + bE*kr
	h7 = 33554432
	alE = alD + h7
	h8 = 26
	alF = bC*eH + kq*z9 + r7*bD + h6*Aa + bE*h5 + alE>>(uint(h8)%64)
	pm = 16777216
	alG = alF + pm
	pn = 25
	alH = eG*z9 + eH*kq + kr*bC + h5*bD + h6*r6 + bE*Aa + alG>>(uint(pn)%64)
	alI = alH + h7
	po = 4227858432
	ayX = alH - alI&po
	*(*uint32)(unsafe.Add(a, uint32(Nk))) = uint32(ayX)
	alJ = base.I64_extend_i32_s(Nt)
	Ac = base.I64_extend_i32_s(vA * Nx)
	Ad = base.I64_extend_i32_s(No << (uint(cZ) % 32))
	alK = base.I64_extend_i32_s(Nu)
	alL = base.I64_extend_i32_s(vz*vB)*r7 + alK*alK + Ac*Ad + eG*pl + h6*kq + bC*bE
	alM = alL + h7
	alN = kr*Ac + bD*alJ + eH*pl + h6*eG + bE*pk + alM>>(uint(h8)%64)
	alO = alN + pm
	alP = bD*pk + bC*alJ + Ac*h5 + kr*pl + h6*Ad + bE*eG + alO>>(uint(pn)%64)
	alQ = alP + h7
	ayY = alP - alQ&po
	*(*uint32)(unsafe.Add(a, uint32(Np))) = uint32(ayY)
	alR = kq*r7 + eH*eG + bC*h5 + bD*Ab + bE*r6 + alI>>(uint(h8)%64)
	alS = alR + pm
	pp = 4261412864
	ayZ = alR - alS&pp
	*(*uint32)(unsafe.Add(a, uint32(NA))) = uint32(ayZ)
	alT = bD*z9 + bC*pk + h5*pl + h6*kr + bE*eH + alQ>>(uint(h8)%64)
	alU = alT + pm
	ay0 = alT - alU&pp
	*(*uint32)(unsafe.Add(a, uint32(Nl))) = uint32(ay0)
	alV = base.I64_extend_i32_s(Nz)
	alW = h5*kq + eH*eH + eG*kr + bC*Aa + bD*r6 + bE*alV + alS>>(uint(pn)%64)
	alX = alW + h7
	ay1 = alW - alX&po
	*(*uint32)(unsafe.Add(a, uint32(Nv))) = uint32(ay1)
	alY = -67108864
	alZ = alD - alE&alY + alU>>(uint(pn)%64)
	al0 = alZ + h7
	ay2 = alF - alG&pp + int64(uint64(al0)>>(uint(h8)%64))
	*(*uint32)(unsafe.Add(a, uint32(Nr))) = uint32(ay2)
	ay3 = alZ - al0&po
	*(*uint32)(unsafe.Add(a, uint32(Nn))) = uint32(ay3)
	al1 = eG*h5 + r7*Ad + kq*Ab + bC*r6 + bD*alV + alX>>(uint(h8)%64)
	al2 = al1 + pm
	ay4 = al1 - al2&pp
	*(*uint32)(unsafe.Add(a, uint32(Ny))) = uint32(ay4)
	al3 = alL - alM&alY + al2>>(uint(pn)%64)*19
	al4 = al3 + h7
	ay5 = alN - alO&pp + int64(uint64(al4)>>(uint(h8)%64))
	*(*uint32)(unsafe.Add(a, uint32(Ns))) = uint32(ay5)
	ay6 = al3 - al4&po
	*(*uint32)(unsafe.Add(a, uint32(Nj))) = uint32(ay6)
	NB = b + 48
	NC = b + 72
	ND = b + 60
	NE = *(*int32)(unsafe.Add(a, uint32(ND)))
	c0 = 1
	eI = base.I64_extend_i32_s(NE << (uint(c0) % 32))
	Ae = base.I64_extend_i32_s(NE)
	NF = b + 64
	NG = *(*int32)(unsafe.Add(a, uint32(NF)))
	eJ = base.I64_extend_i32_s(NG)
	NH = b + 56
	NI = *(*int32)(unsafe.Add(a, uint32(NH)))
	ks = base.I64_extend_i32_s(NI << (uint(c0) % 32))
	NJ = b + 68
	vD = *(*int32)(unsafe.Add(a, uint32(NJ)))
	kt = base.I64_extend_i32_s(vD << (uint(c0) % 32))
	NK = b + 52
	NL = *(*int32)(unsafe.Add(a, uint32(NK)))
	bF = base.I64_extend_i32_s(NL << (uint(c0) % 32))
	vE = *(*int32)(unsafe.Add(a, uint32(NC)))
	h9 = base.I64_extend_i32_s(vE)
	NM = *(*int32)(unsafe.Add(a, uint32(NB)))
	bG = base.I64_extend_i32_s(NM << (uint(c0) % 32))
	NN = b + 80
	NO = *(*int32)(unsafe.Add(a, uint32(NN)))
	NP = 19
	ia = base.I64_extend_i32_s(NO * NP)
	r8 = base.I64_extend_i32_s(NO)
	NQ = b + 84
	NR = *(*int32)(unsafe.Add(a, uint32(NQ)))
	vF = 38
	bH = base.I64_extend_i32_s(NR * vF)
	NS = b + 76
	vG = *(*int32)(unsafe.Add(a, uint32(NS)))
	Af = base.I64_extend_i32_s(vG << (uint(c0) % 32))
	r9 = base.I64_extend_i32_s(vD)
	pq = base.I64_extend_i32_s(NI)
	pr = base.I64_extend_i32_s(vG * vF)
	Ag = base.I64_extend_i32_s(vG)
	al5 = bF*eI + pq*pq + bG*eJ + pr*Ag + ia*base.I64_extend_i32_s(vE<<(uint(c0)%32)) + bH*kt
	ib = 33554432
	al6 = al5 + ib
	ic = 26
	al7 = bF*eJ + ks*Ae + r9*bG + ia*Af + bH*h9 + al6>>(uint(ic)%64)
	ps = 16777216
	al8 = al7 + ps
	pt = 25
	al9 = eI*Ae + eJ*ks + kt*bF + h9*bG + ia*r8 + bH*Af + al8>>(uint(pt)%64)
	ama = al9 + ib
	pu = 4227858432
	ay7 = al9 - ama&pu
	*(*uint32)(unsafe.Add(a, uint32(NC))) = uint32(ay7)
	amb = base.I64_extend_i32_s(NL)
	Ah = base.I64_extend_i32_s(vE * NP)
	Ai = base.I64_extend_i32_s(NG << (uint(c0) % 32))
	amc = base.I64_extend_i32_s(NM)
	amd = base.I64_extend_i32_s(vD*vF)*r9 + amc*amc + Ah*Ai + eI*pr + ia*ks + bF*bH
	ame = amd + ib
	amf = kt*Ah + bG*amb + eJ*pr + ia*eI + bH*pq + ame>>(uint(ic)%64)
	amg = amf + ps
	amh = bG*pq + bF*amb + Ah*h9 + kt*pr + ia*Ai + bH*eI + amg>>(uint(pt)%64)
	ami = amh + ib
	ay8 = amh - ami&pu
	*(*uint32)(unsafe.Add(a, uint32(NH))) = uint32(ay8)
	amj = ks*r9 + eJ*eI + bF*h9 + bG*Ag + bH*r8 + ama>>(uint(ic)%64)
	amk = amj + ps
	pv = 4261412864
	ay9 = amj - amk&pv
	*(*uint32)(unsafe.Add(a, uint32(NS))) = uint32(ay9)
	aml = bG*Ae + bF*pq + h9*pr + ia*kt + bH*eJ + ami>>(uint(ic)%64)
	amm = aml + ps
	aza = aml - amm&pv
	*(*uint32)(unsafe.Add(a, uint32(ND))) = uint32(aza)
	amn = base.I64_extend_i32_s(NR)
	amo = h9*ks + eJ*eJ + eI*kt + bF*Af + bG*r8 + bH*amn + amk>>(uint(pt)%64)
	amp = amo + ib
	azb = amo - amp&pu
	*(*uint32)(unsafe.Add(a, uint32(NN))) = uint32(azb)
	amq = -67108864
	amr = al5 - al6&amq + amm>>(uint(pt)%64)
	ams = amr + ib
	azc = al7 - al8&pv + int64(uint64(ams)>>(uint(ic)%64))
	*(*uint32)(unsafe.Add(a, uint32(NJ))) = uint32(azc)
	azd = amr - ams&pu
	*(*uint32)(unsafe.Add(a, uint32(NF))) = uint32(azd)
	amt = eI*h9 + r9*Ai + ks*Ag + bF*r8 + bG*amn + amp>>(uint(ic)%64)
	amu = amt + ps
	aze = amt - amu&pv
	*(*uint32)(unsafe.Add(a, uint32(NQ))) = uint32(aze)
	amv = amd - ame&amq + amu>>(uint(pt)%64)*19
	amw = amv + ib
	azf = amf - amg&pv + int64(uint64(amw)>>(uint(ic)%64))
	*(*uint32)(unsafe.Add(a, uint32(NK))) = uint32(azf)
	azg = amv - amw&pu
	*(*uint32)(unsafe.Add(a, uint32(NB))) = uint32(azg)
	NT = b + 48
	NU = b + 72
	NV = b + 60
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	c1 = 1
	eK = base.I64_extend_i32_s(NW << (uint(c1) % 32))
	Aj = base.I64_extend_i32_s(NW)
	NX = b + 64
	NY = *(*int32)(unsafe.Add(a, uint32(NX)))
	eL = base.I64_extend_i32_s(NY)
	NZ = b + 56
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)))
	ku = base.I64_extend_i32_s(N0 << (uint(c1) % 32))
	N1 = b + 68
	vH = *(*int32)(unsafe.Add(a, uint32(N1)))
	kv = base.I64_extend_i32_s(vH << (uint(c1) % 32))
	N2 = b + 52
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)))
	bI = base.I64_extend_i32_s(N3 << (uint(c1) % 32))
	vI = *(*int32)(unsafe.Add(a, uint32(NU)))
	id = base.I64_extend_i32_s(vI)
	N4 = *(*int32)(unsafe.Add(a, uint32(NT)))
	bJ = base.I64_extend_i32_s(N4 << (uint(c1) % 32))
	N5 = b + 80
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)))
	N7 = 19
	ie = base.I64_extend_i32_s(N6 * N7)
	sa = base.I64_extend_i32_s(N6)
	N8 = b + 84
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)))
	vJ = 38
	bK = base.I64_extend_i32_s(N9 * vJ)
	Oa = b + 76
	vK = *(*int32)(unsafe.Add(a, uint32(Oa)))
	Ak = base.I64_extend_i32_s(vK << (uint(c1) % 32))
	sb = base.I64_extend_i32_s(vH)
	pw = base.I64_extend_i32_s(N0)
	px = base.I64_extend_i32_s(vK * vJ)
	Al = base.I64_extend_i32_s(vK)
	amx = bI*eK + pw*pw + bJ*eL + px*Al + ie*base.I64_extend_i32_s(vI<<(uint(c1)%32)) + bK*kv
	ig = 33554432
	amy = amx + ig
	ih = 26
	amz = bI*eL + ku*Aj + sb*bJ + ie*Ak + bK*id + amy>>(uint(ih)%64)
	py = 16777216
	amA = amz + py
	pz = 25
	amB = eK*Aj + eL*ku + kv*bI + id*bJ + ie*sa + bK*Ak + amA>>(uint(pz)%64)
	amC = amB + ig
	pA = 4227858432
	azh = amB - amC&pA
	*(*uint32)(unsafe.Add(a, uint32(NU))) = uint32(azh)
	amD = base.I64_extend_i32_s(N3)
	Am = base.I64_extend_i32_s(vI * N7)
	An = base.I64_extend_i32_s(NY << (uint(c1) % 32))
	amE = base.I64_extend_i32_s(N4)
	amF = base.I64_extend_i32_s(vH*vJ)*sb + amE*amE + Am*An + eK*px + ie*ku + bI*bK
	amG = amF + ig
	amH = kv*Am + bJ*amD + eL*px + ie*eK + bK*pw + amG>>(uint(ih)%64)
	amI = amH + py
	amJ = bJ*pw + bI*amD + Am*id + kv*px + ie*An + bK*eK + amI>>(uint(pz)%64)
	amK = amJ + ig
	azi = amJ - amK&pA
	*(*uint32)(unsafe.Add(a, uint32(NZ))) = uint32(azi)
	amL = ku*sb + eL*eK + bI*id + bJ*Al + bK*sa + amC>>(uint(ih)%64)
	amM = amL + py
	pB = 4261412864
	azj = amL - amM&pB
	*(*uint32)(unsafe.Add(a, uint32(Oa))) = uint32(azj)
	amN = bJ*Aj + bI*pw + id*px + ie*kv + bK*eL + amK>>(uint(ih)%64)
	amO = amN + py
	azk = amN - amO&pB
	*(*uint32)(unsafe.Add(a, uint32(NV))) = uint32(azk)
	amP = base.I64_extend_i32_s(N9)
	amQ = id*ku + eL*eL + eK*kv + bI*Ak + bJ*sa + bK*amP + amM>>(uint(pz)%64)
	amR = amQ + ig
	azl = amQ - amR&pA
	*(*uint32)(unsafe.Add(a, uint32(N5))) = uint32(azl)
	amS = -67108864
	amT = amx - amy&amS + amO>>(uint(pz)%64)
	amU = amT + ig
	azm = amz - amA&pB + int64(uint64(amU)>>(uint(ih)%64))
	*(*uint32)(unsafe.Add(a, uint32(N1))) = uint32(azm)
	azn = amT - amU&pA
	*(*uint32)(unsafe.Add(a, uint32(NX))) = uint32(azn)
	amV = eK*id + sb*An + ku*Al + bI*sa + bJ*amP + amR>>(uint(ih)%64)
	amW = amV + py
	azo = amV - amW&pB
	*(*uint32)(unsafe.Add(a, uint32(N8))) = uint32(azo)
	amX = amF - amG&amS + amW>>(uint(pz)%64)*19
	amY = amX + ig
	azp = amH - amI&pB + int64(uint64(amY)>>(uint(ih)%64))
	*(*uint32)(unsafe.Add(a, uint32(N2))) = uint32(azp)
	azq = amX - amY&pA
	*(*uint32)(unsafe.Add(a, uint32(NT))) = uint32(azq)
	vL = b + 96
	Ob = b + 48
	Fn27416(m, vL, Ob, vL)
	a = m.M
	Oc = *(*int32)(unsafe.Add(a, uint32(b+108)))
	c2 = 1
	eM = base.I64_extend_i32_s(Oc << (uint(c2) % 32))
	Ao = base.I64_extend_i32_s(Oc)
	Od = *(*int32)(unsafe.Add(a, uint32(b+112)))
	eN = base.I64_extend_i32_s(Od)
	Oe = *(*int32)(unsafe.Add(a, uint32(b+104)))
	kw = base.I64_extend_i32_s(Oe << (uint(c2) % 32))
	vM = *(*int32)(unsafe.Add(a, uint32(b+116)))
	kx = base.I64_extend_i32_s(vM << (uint(c2) % 32))
	Of = *(*int32)(unsafe.Add(a, uint32(b+100)))
	bL = base.I64_extend_i32_s(Of << (uint(c2) % 32))
	vN = *(*int32)(unsafe.Add(a, uint32(b+120)))
	ii = base.I64_extend_i32_s(vN)
	Og = *(*int32)(unsafe.Add(a, uint32(vL)))
	bM = base.I64_extend_i32_s(Og << (uint(c2) % 32))
	Oh = *(*int32)(unsafe.Add(a, uint32(b+128)))
	Oi = 19
	ij = base.I64_extend_i32_s(Oh * Oi)
	sc = base.I64_extend_i32_s(Oh)
	Oj = *(*int32)(unsafe.Add(a, uint32(b+132)))
	vO = 38
	bN = base.I64_extend_i32_s(Oj * vO)
	vP = *(*int32)(unsafe.Add(a, uint32(b+124)))
	Ap = base.I64_extend_i32_s(vP << (uint(c2) % 32))
	sd = base.I64_extend_i32_s(vM)
	pC = base.I64_extend_i32_s(Oe)
	pD = base.I64_extend_i32_s(vP * vO)
	Aq = base.I64_extend_i32_s(vP)
	amZ = bL*eM + pC*pC + bM*eN + pD*Aq + ij*base.I64_extend_i32_s(vN<<(uint(c2)%32)) + bN*kx
	ik = 33554432
	am0 = amZ + ik
	il = 26
	am1 = bL*eN + kw*Ao + sd*bM + ij*Ap + bN*ii + am0>>(uint(il)%64)
	pE = 16777216
	am2 = am1 + pE
	pF = 25
	am3 = eM*Ao + eN*kw + kx*bL + ii*bM + ij*sc + bN*Ap + am2>>(uint(pF)%64)
	am4 = am3 + ik
	pG = 4227858432
	azr = am3 - am4&pG
	*(*uint32)(unsafe.Add(a, uint32(b+72))) = uint32(azr)
	am5 = base.I64_extend_i32_s(Of)
	Ar = base.I64_extend_i32_s(vN * Oi)
	As = base.I64_extend_i32_s(Od << (uint(c2) % 32))
	am6 = base.I64_extend_i32_s(Og)
	am7 = base.I64_extend_i32_s(vM*vO)*sd + am6*am6 + Ar*As + eM*pD + ij*kw + bL*bN
	am8 = am7 + ik
	am9 = kx*Ar + bM*am5 + eN*pD + ij*eM + bN*pC + am8>>(uint(il)%64)
	ana = am9 + pE
	anb = bM*pC + bL*am5 + Ar*ii + kx*pD + ij*As + bN*eM + ana>>(uint(pF)%64)
	anc = anb + ik
	azs = anb - anc&pG
	*(*uint32)(unsafe.Add(a, uint32(b+56))) = uint32(azs)
	and = kw*sd + eN*eM + bL*ii + bM*Aq + bN*sc + am4>>(uint(il)%64)
	ane = and + pE
	pH = 4261412864
	azt = and - ane&pH
	*(*uint32)(unsafe.Add(a, uint32(b+76))) = uint32(azt)
	anf = bM*Ao + bL*pC + ii*pD + ij*kx + bN*eN + anc>>(uint(il)%64)
	ang = anf + pE
	azu = anf - ang&pH
	*(*uint32)(unsafe.Add(a, uint32(b+60))) = uint32(azu)
	anh = base.I64_extend_i32_s(Oj)
	ani = ii*kw + eN*eN + eM*kx + bL*Ap + bM*sc + bN*anh + ane>>(uint(pF)%64)
	anj = ani + ik
	azv = ani - anj&pG
	*(*uint32)(unsafe.Add(a, uint32(b+80))) = uint32(azv)
	ank = -67108864
	anl = amZ - am0&ank + ang>>(uint(pF)%64)
	anm = anl + ik
	azw = am1 - am2&pH + int64(uint64(anm)>>(uint(il)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+68))) = uint32(azw)
	azx = anl - anm&pG
	*(*uint32)(unsafe.Add(a, uint32(b+64))) = uint32(azx)
	ann = eM*ii + sd*As + kw*Aq + bL*sc + bM*anh + anj>>(uint(il)%64)
	ano = ann + pE
	azy = ann - ano&pH
	*(*uint32)(unsafe.Add(a, uint32(b+84))) = uint32(azy)
	anp = am7 - am8&ank + ano>>(uint(pF)%64)*19
	anq = anp + ik
	azz = am9 - ana&pH + int64(uint64(anq)>>(uint(il)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+52))) = uint32(azz)
	azA = anp - anq&pG
	*(*uint32)(unsafe.Add(a, uint32(Ob))) = uint32(azA)
	Ok = 49
	for {
		Ol = b + 48
		Om = b + 72
		On = b + 60
		Oo = *(*int32)(unsafe.Add(a, uint32(On)))
		c3 = 1
		eO = base.I64_extend_i32_s(Oo << (uint(c3) % 32))
		At = base.I64_extend_i32_s(Oo)
		Op = b + 64
		Oq = *(*int32)(unsafe.Add(a, uint32(Op)))
		eP = base.I64_extend_i32_s(Oq)
		Or = b + 56
		Os = *(*int32)(unsafe.Add(a, uint32(Or)))
		ky = base.I64_extend_i32_s(Os << (uint(c3) % 32))
		Ot = b + 68
		vQ = *(*int32)(unsafe.Add(a, uint32(Ot)))
		kz = base.I64_extend_i32_s(vQ << (uint(c3) % 32))
		Ou = b + 52
		Ov = *(*int32)(unsafe.Add(a, uint32(Ou)))
		bO = base.I64_extend_i32_s(Ov << (uint(c3) % 32))
		vR = *(*int32)(unsafe.Add(a, uint32(Om)))
		im = base.I64_extend_i32_s(vR)
		Ow = *(*int32)(unsafe.Add(a, uint32(Ol)))
		bP = base.I64_extend_i32_s(Ow << (uint(c3) % 32))
		Ox = b + 80
		Oy = *(*int32)(unsafe.Add(a, uint32(Ox)))
		Oz = 19
		in = base.I64_extend_i32_s(Oy * Oz)
		se = base.I64_extend_i32_s(Oy)
		OA = b + 84
		OB = *(*int32)(unsafe.Add(a, uint32(OA)))
		vS = 38
		bQ = base.I64_extend_i32_s(OB * vS)
		OC = b + 76
		vT = *(*int32)(unsafe.Add(a, uint32(OC)))
		Au = base.I64_extend_i32_s(vT << (uint(c3) % 32))
		sf = base.I64_extend_i32_s(vQ)
		pI = base.I64_extend_i32_s(Os)
		pJ = base.I64_extend_i32_s(vT * vS)
		Av = base.I64_extend_i32_s(vT)
		anr = bO*eO + pI*pI + bP*eP + pJ*Av + in*base.I64_extend_i32_s(vR<<(uint(c3)%32)) + bQ*kz
		io = 33554432
		ans = anr + io
		ip = 26
		ant = bO*eP + ky*At + sf*bP + in*Au + bQ*im + ans>>(uint(ip)%64)
		pK = 16777216
		anu = ant + pK
		pL = 25
		anv = eO*At + eP*ky + kz*bO + im*bP + in*se + bQ*Au + anu>>(uint(pL)%64)
		anw = anv + io
		pM = 4227858432
		azB = anv - anw&pM
		*(*uint32)(unsafe.Add(a, uint32(Om))) = uint32(azB)
		anx = base.I64_extend_i32_s(Ov)
		Aw = base.I64_extend_i32_s(vR * Oz)
		Ax = base.I64_extend_i32_s(Oq << (uint(c3) % 32))
		anz = base.I64_extend_i32_s(Ow)
		anA = base.I64_extend_i32_s(vQ*vS)*sf + anz*anz + Aw*Ax + eO*pJ + in*ky + bO*bQ
		anB = anA + io
		anC = kz*Aw + bP*anx + eP*pJ + in*eO + bQ*pI + anB>>(uint(ip)%64)
		anD = anC + pK
		anE = bP*pI + bO*anx + Aw*im + kz*pJ + in*Ax + bQ*eO + anD>>(uint(pL)%64)
		anF = anE + io
		azC = anE - anF&pM
		*(*uint32)(unsafe.Add(a, uint32(Or))) = uint32(azC)
		anG = ky*sf + eP*eO + bO*im + bP*Av + bQ*se + anw>>(uint(ip)%64)
		anH = anG + pK
		pN = 4261412864
		azD = anG - anH&pN
		*(*uint32)(unsafe.Add(a, uint32(OC))) = uint32(azD)
		anI = bP*At + bO*pI + im*pJ + in*kz + bQ*eP + anF>>(uint(ip)%64)
		anJ = anI + pK
		azE = anI - anJ&pN
		*(*uint32)(unsafe.Add(a, uint32(On))) = uint32(azE)
		anK = base.I64_extend_i32_s(OB)
		anL = im*ky + eP*eP + eO*kz + bO*Au + bP*se + bQ*anK + anH>>(uint(pL)%64)
		anM = anL + io
		azF = anL - anM&pM
		*(*uint32)(unsafe.Add(a, uint32(Ox))) = uint32(azF)
		anN = -67108864
		anO = anr - ans&anN + anJ>>(uint(pL)%64)
		anP = anO + io
		azG = ant - anu&pN + int64(uint64(anP)>>(uint(ip)%64))
		*(*uint32)(unsafe.Add(a, uint32(Ot))) = uint32(azG)
		azH = anO - anP&pM
		*(*uint32)(unsafe.Add(a, uint32(Op))) = uint32(azH)
		anQ = eO*im + sf*Ax + ky*Av + bO*se + bP*anK + anM>>(uint(ip)%64)
		anR = anQ + pK
		azI = anQ - anR&pN
		*(*uint32)(unsafe.Add(a, uint32(OA))) = uint32(azI)
		anS = anA - anB&anN + anR>>(uint(pL)%64)*19
		anT = anS + io
		azJ = anC - anD&pN + int64(uint64(anT)>>(uint(ip)%64))
		*(*uint32)(unsafe.Add(a, uint32(Ou))) = uint32(azJ)
		azK = anS - anT&pM
		*(*uint32)(unsafe.Add(a, uint32(Ol))) = uint32(azK)
		OD = Ok - 1
		if OD != 0 {
			Ok = OD
			continue
		}
		break
		break
	}
	vU = b + 48
	Fn27416(m, vU, vU, b+96)
	a = m.M
	OE = *(*int32)(unsafe.Add(a, uint32(b+60)))
	c4 = 1
	eQ = base.I64_extend_i32_s(OE << (uint(c4) % 32))
	Ay = base.I64_extend_i32_s(OE)
	OF = *(*int32)(unsafe.Add(a, uint32(b+64)))
	eR = base.I64_extend_i32_s(OF)
	OG = *(*int32)(unsafe.Add(a, uint32(b+56)))
	kA = base.I64_extend_i32_s(OG << (uint(c4) % 32))
	vV = *(*int32)(unsafe.Add(a, uint32(b+68)))
	kB = base.I64_extend_i32_s(vV << (uint(c4) % 32))
	OH = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bR = base.I64_extend_i32_s(OH << (uint(c4) % 32))
	vW = *(*int32)(unsafe.Add(a, uint32(b+72)))
	iq = base.I64_extend_i32_s(vW)
	OI = *(*int32)(unsafe.Add(a, uint32(vU)))
	bS = base.I64_extend_i32_s(OI << (uint(c4) % 32))
	OJ = *(*int32)(unsafe.Add(a, uint32(b+80)))
	OK = 19
	ir = base.I64_extend_i32_s(OJ * OK)
	sg = base.I64_extend_i32_s(OJ)
	OL = *(*int32)(unsafe.Add(a, uint32(b+84)))
	vX = 38
	bT = base.I64_extend_i32_s(OL * vX)
	vY = *(*int32)(unsafe.Add(a, uint32(b+76)))
	Az = base.I64_extend_i32_s(vY << (uint(c4) % 32))
	sh = base.I64_extend_i32_s(vV)
	pO = base.I64_extend_i32_s(OG)
	pP = base.I64_extend_i32_s(vY * vX)
	AA = base.I64_extend_i32_s(vY)
	anU = bR*eQ + pO*pO + bS*eR + pP*AA + ir*base.I64_extend_i32_s(vW<<(uint(c4)%32)) + bT*kB
	is = 33554432
	anV = anU + is
	it = 26
	anW = bR*eR + kA*Ay + sh*bS + ir*Az + bT*iq + anV>>(uint(it)%64)
	pQ = 16777216
	anX = anW + pQ
	pR = 25
	anY = eQ*Ay + eR*kA + kB*bR + iq*bS + ir*sg + bT*Az + anX>>(uint(pR)%64)
	anZ = anY + is
	pS = 4227858432
	azL = anY - anZ&pS
	*(*uint32)(unsafe.Add(a, uint32(b+24))) = uint32(azL)
	an0 = base.I64_extend_i32_s(OH)
	AB = base.I64_extend_i32_s(vW * OK)
	AC = base.I64_extend_i32_s(OF << (uint(c4) % 32))
	an1 = base.I64_extend_i32_s(OI)
	an2 = base.I64_extend_i32_s(vV*vX)*sh + an1*an1 + AB*AC + eQ*pP + ir*kA + bR*bT
	an3 = an2 + is
	an4 = kB*AB + bS*an0 + eR*pP + ir*eQ + bT*pO + an3>>(uint(it)%64)
	an5 = an4 + pQ
	an6 = bS*pO + bR*an0 + AB*iq + kB*pP + ir*AC + bT*eQ + an5>>(uint(pR)%64)
	an7 = an6 + is
	azM = an6 - an7&pS
	*(*uint32)(unsafe.Add(a, uint32(b+8))) = uint32(azM)
	an8 = kA*sh + eR*eQ + bR*iq + bS*AA + bT*sg + anZ>>(uint(it)%64)
	an9 = an8 + pQ
	pT = 4261412864
	azN = an8 - an9&pT
	*(*uint32)(unsafe.Add(a, uint32(b+28))) = uint32(azN)
	aoa = bS*Ay + bR*pO + iq*pP + ir*kB + bT*eR + an7>>(uint(it)%64)
	aob = aoa + pQ
	azO = aoa - aob&pT
	*(*uint32)(unsafe.Add(a, uint32(b+12))) = uint32(azO)
	aoc = base.I64_extend_i32_s(OL)
	aod = iq*kA + eR*eR + eQ*kB + bR*Az + bS*sg + bT*aoc + an9>>(uint(pR)%64)
	aoe = aod + is
	azP = aod - aoe&pS
	*(*uint32)(unsafe.Add(a, uint32(b+32))) = uint32(azP)
	aof = -67108864
	aog = anU - anV&aof + aob>>(uint(pR)%64)
	aoh = aog + is
	azQ = anW - anX&pT + int64(uint64(aoh)>>(uint(it)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+20))) = uint32(azQ)
	azR = aog - aoh&pS
	*(*uint32)(unsafe.Add(a, uint32(b+16))) = uint32(azR)
	aoi = eQ*iq + sh*AC + kA*AA + bR*sg + bS*aoc + aoe>>(uint(it)%64)
	aoj = aoi + pQ
	azS = aoi - aoj&pT
	*(*uint32)(unsafe.Add(a, uint32(b+36))) = uint32(azS)
	aok = an2 - an3&aof + aoj>>(uint(pR)%64)*19
	aol = aok + is
	azT = an4 - an5&pT + int64(uint64(aol)>>(uint(it)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+4))) = uint32(azT)
	azU = aok - aol&pS
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(azU)
	OM = 99
	for {
		ON = b + 24
		OO = b + 12
		OP = *(*int32)(unsafe.Add(a, uint32(OO)))
		c5 = 1
		eS = base.I64_extend_i32_s(OP << (uint(c5) % 32))
		AD = base.I64_extend_i32_s(OP)
		OQ = b + 16
		OR = *(*int32)(unsafe.Add(a, uint32(OQ)))
		eT = base.I64_extend_i32_s(OR)
		OS = b + 8
		OT = *(*int32)(unsafe.Add(a, uint32(OS)))
		kC = base.I64_extend_i32_s(OT << (uint(c5) % 32))
		OU = b + 20
		vZ = *(*int32)(unsafe.Add(a, uint32(OU)))
		kD = base.I64_extend_i32_s(vZ << (uint(c5) % 32))
		OV = b + 4
		OW = *(*int32)(unsafe.Add(a, uint32(OV)))
		bU = base.I64_extend_i32_s(OW << (uint(c5) % 32))
		v0 = *(*int32)(unsafe.Add(a, uint32(ON)))
		iu = base.I64_extend_i32_s(v0)
		OX = *(*int32)(unsafe.Add(a, uint32(b)))
		bV = base.I64_extend_i32_s(OX << (uint(c5) % 32))
		OY = b + 32
		OZ = *(*int32)(unsafe.Add(a, uint32(OY)))
		O0 = 19
		iv = base.I64_extend_i32_s(OZ * O0)
		si = base.I64_extend_i32_s(OZ)
		O1 = b + 36
		O2 = *(*int32)(unsafe.Add(a, uint32(O1)))
		v1 = 38
		bW = base.I64_extend_i32_s(O2 * v1)
		O3 = b + 28
		v2 = *(*int32)(unsafe.Add(a, uint32(O3)))
		AE = base.I64_extend_i32_s(v2 << (uint(c5) % 32))
		sj = base.I64_extend_i32_s(vZ)
		pU = base.I64_extend_i32_s(OT)
		pV = base.I64_extend_i32_s(v2 * v1)
		AF = base.I64_extend_i32_s(v2)
		aom = bU*eS + pU*pU + bV*eT + pV*AF + iv*base.I64_extend_i32_s(v0<<(uint(c5)%32)) + bW*kD
		iw = 33554432
		aon = aom + iw
		ix = 26
		aoo = bU*eT + kC*AD + sj*bV + iv*AE + bW*iu + aon>>(uint(ix)%64)
		pW = 16777216
		aop = aoo + pW
		pX = 25
		aoq = eS*AD + eT*kC + kD*bU + iu*bV + iv*si + bW*AE + aop>>(uint(pX)%64)
		aor = aoq + iw
		pY = 4227858432
		azV = aoq - aor&pY
		*(*uint32)(unsafe.Add(a, uint32(ON))) = uint32(azV)
		aos = base.I64_extend_i32_s(OW)
		AG = base.I64_extend_i32_s(v0 * O0)
		AH = base.I64_extend_i32_s(OR << (uint(c5) % 32))
		aot = base.I64_extend_i32_s(OX)
		aou = base.I64_extend_i32_s(vZ*v1)*sj + aot*aot + AG*AH + eS*pV + iv*kC + bU*bW
		aov = aou + iw
		aow = kD*AG + bV*aos + eT*pV + iv*eS + bW*pU + aov>>(uint(ix)%64)
		aox = aow + pW
		aoy = bV*pU + bU*aos + AG*iu + kD*pV + iv*AH + bW*eS + aox>>(uint(pX)%64)
		aoz = aoy + iw
		azW = aoy - aoz&pY
		*(*uint32)(unsafe.Add(a, uint32(OS))) = uint32(azW)
		aoA = kC*sj + eT*eS + bU*iu + bV*AF + bW*si + aor>>(uint(ix)%64)
		aoB = aoA + pW
		pZ = 4261412864
		azX = aoA - aoB&pZ
		*(*uint32)(unsafe.Add(a, uint32(O3))) = uint32(azX)
		aoC = bV*AD + bU*pU + iu*pV + iv*kD + bW*eT + aoz>>(uint(ix)%64)
		aoD = aoC + pW
		azY = aoC - aoD&pZ
		*(*uint32)(unsafe.Add(a, uint32(OO))) = uint32(azY)
		aoE = base.I64_extend_i32_s(O2)
		aoF = iu*kC + eT*eT + eS*kD + bU*AE + bV*si + bW*aoE + aoB>>(uint(pX)%64)
		aoG = aoF + iw
		azZ = aoF - aoG&pY
		*(*uint32)(unsafe.Add(a, uint32(OY))) = uint32(azZ)
		aoH = -67108864
		aoI = aom - aon&aoH + aoD>>(uint(pX)%64)
		aoJ = aoI + iw
		az0 = aoo - aop&pZ + int64(uint64(aoJ)>>(uint(ix)%64))
		*(*uint32)(unsafe.Add(a, uint32(OU))) = uint32(az0)
		az1 = aoI - aoJ&pY
		*(*uint32)(unsafe.Add(a, uint32(OQ))) = uint32(az1)
		aoK = eS*iu + sj*AH + kC*AF + bU*si + bV*aoE + aoG>>(uint(ix)%64)
		aoL = aoK + pW
		az2 = aoK - aoL&pZ
		*(*uint32)(unsafe.Add(a, uint32(O1))) = uint32(az2)
		aoM = aou - aov&aoH + aoL>>(uint(pX)%64)*19
		aoN = aoM + iw
		az3 = aow - aox&pZ + int64(uint64(aoN)>>(uint(ix)%64))
		*(*uint32)(unsafe.Add(a, uint32(OV))) = uint32(az3)
		az4 = aoM - aoN&pY
		*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(az4)
		O4 = OM - 1
		if O4 != 0 {
			OM = O4
			continue
		}
		break
		break
	}
	O5 = b + 48
	Fn27416(m, O5, b, O5)
	a = m.M
	O6 = 50
	for {
		O7 = b + 48
		O8 = b + 72
		O9 = b + 60
		Pa = *(*int32)(unsafe.Add(a, uint32(O9)))
		c6 = 1
		eU = base.I64_extend_i32_s(Pa << (uint(c6) % 32))
		AI = base.I64_extend_i32_s(Pa)
		Pb = b + 64
		Pc = *(*int32)(unsafe.Add(a, uint32(Pb)))
		eV = base.I64_extend_i32_s(Pc)
		Pd = b + 56
		Pe = *(*int32)(unsafe.Add(a, uint32(Pd)))
		kE = base.I64_extend_i32_s(Pe << (uint(c6) % 32))
		Pf = b + 68
		v3 = *(*int32)(unsafe.Add(a, uint32(Pf)))
		kF = base.I64_extend_i32_s(v3 << (uint(c6) % 32))
		Pg = b + 52
		Ph = *(*int32)(unsafe.Add(a, uint32(Pg)))
		bX = base.I64_extend_i32_s(Ph << (uint(c6) % 32))
		v4 = *(*int32)(unsafe.Add(a, uint32(O8)))
		iy = base.I64_extend_i32_s(v4)
		Pi = *(*int32)(unsafe.Add(a, uint32(O7)))
		bY = base.I64_extend_i32_s(Pi << (uint(c6) % 32))
		Pj = b + 80
		Pk = *(*int32)(unsafe.Add(a, uint32(Pj)))
		Pl = 19
		iz = base.I64_extend_i32_s(Pk * Pl)
		sk = base.I64_extend_i32_s(Pk)
		Pm = b + 84
		Pn = *(*int32)(unsafe.Add(a, uint32(Pm)))
		v5 = 38
		bZ = base.I64_extend_i32_s(Pn * v5)
		Po = b + 76
		v6 = *(*int32)(unsafe.Add(a, uint32(Po)))
		AJ = base.I64_extend_i32_s(v6 << (uint(c6) % 32))
		sl = base.I64_extend_i32_s(v3)
		p0 = base.I64_extend_i32_s(Pe)
		p1 = base.I64_extend_i32_s(v6 * v5)
		AK = base.I64_extend_i32_s(v6)
		aoO = bX*eU + p0*p0 + bY*eV + p1*AK + iz*base.I64_extend_i32_s(v4<<(uint(c6)%32)) + bZ*kF
		iA = 33554432
		aoP = aoO + iA
		iB = 26
		aoQ = bX*eV + kE*AI + sl*bY + iz*AJ + bZ*iy + aoP>>(uint(iB)%64)
		p2 = 16777216
		aoR = aoQ + p2
		p3 = 25
		aoS = eU*AI + eV*kE + kF*bX + iy*bY + iz*sk + bZ*AJ + aoR>>(uint(p3)%64)
		aoT = aoS + iA
		p4 = 4227858432
		az5 = aoS - aoT&p4
		*(*uint32)(unsafe.Add(a, uint32(O8))) = uint32(az5)
		aoU = base.I64_extend_i32_s(Ph)
		AL = base.I64_extend_i32_s(v4 * Pl)
		AM = base.I64_extend_i32_s(Pc << (uint(c6) % 32))
		aoV = base.I64_extend_i32_s(Pi)
		aoW = base.I64_extend_i32_s(v3*v5)*sl + aoV*aoV + AL*AM + eU*p1 + iz*kE + bX*bZ
		aoX = aoW + iA
		aoY = kF*AL + bY*aoU + eV*p1 + iz*eU + bZ*p0 + aoX>>(uint(iB)%64)
		aoZ = aoY + p2
		ao0 = bY*p0 + bX*aoU + AL*iy + kF*p1 + iz*AM + bZ*eU + aoZ>>(uint(p3)%64)
		ao1 = ao0 + iA
		az6 = ao0 - ao1&p4
		*(*uint32)(unsafe.Add(a, uint32(Pd))) = uint32(az6)
		ao2 = kE*sl + eV*eU + bX*iy + bY*AK + bZ*sk + aoT>>(uint(iB)%64)
		ao3 = ao2 + p2
		p5 = 4261412864
		az7 = ao2 - ao3&p5
		*(*uint32)(unsafe.Add(a, uint32(Po))) = uint32(az7)
		ao4 = bY*AI + bX*p0 + iy*p1 + iz*kF + bZ*eV + ao1>>(uint(iB)%64)
		ao5 = ao4 + p2
		az8 = ao4 - ao5&p5
		*(*uint32)(unsafe.Add(a, uint32(O9))) = uint32(az8)
		ao6 = base.I64_extend_i32_s(Pn)
		ao7 = iy*kE + eV*eV + eU*kF + bX*AJ + bY*sk + bZ*ao6 + ao3>>(uint(p3)%64)
		ao8 = ao7 + iA
		az9 = ao7 - ao8&p4
		*(*uint32)(unsafe.Add(a, uint32(Pj))) = uint32(az9)
		ao9 = -67108864
		apa = aoO - aoP&ao9 + ao5>>(uint(p3)%64)
		apb = apa + iA
		aAa = aoQ - aoR&p5 + int64(uint64(apb)>>(uint(iB)%64))
		*(*uint32)(unsafe.Add(a, uint32(Pf))) = uint32(aAa)
		aAb = apa - apb&p4
		*(*uint32)(unsafe.Add(a, uint32(Pb))) = uint32(aAb)
		apc = eU*iy + sl*AM + kE*AK + bX*sk + bY*ao6 + ao8>>(uint(iB)%64)
		apd = apc + p2
		aAc = apc - apd&p5
		*(*uint32)(unsafe.Add(a, uint32(Pm))) = uint32(aAc)
		ape = aoW - aoX&ao9 + apd>>(uint(p3)%64)*19
		apf = ape + iA
		aAd = aoY - aoZ&p5 + int64(uint64(apf)>>(uint(iB)%64))
		*(*uint32)(unsafe.Add(a, uint32(Pg))) = uint32(aAd)
		aAe = ape - apf&p4
		*(*uint32)(unsafe.Add(a, uint32(O7))) = uint32(aAe)
		Pp = O6 - 1
		if Pp != 0 {
			O6 = Pp
			continue
		}
		break
		break
	}
	qB = b + 96
	Fn27416(m, qB, b+48, qB)
	a = m.M
	Pq = b + 120
	Pr = b + 108
	Ps = *(*int32)(unsafe.Add(a, uint32(Pr)))
	c7 = 1
	eW = base.I64_extend_i32_s(Ps << (uint(c7) % 32))
	AN = base.I64_extend_i32_s(Ps)
	Pt = b + 112
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)))
	eX = base.I64_extend_i32_s(Pu)
	Pv = b + 104
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)))
	kG = base.I64_extend_i32_s(Pw << (uint(c7) % 32))
	Px = b + 116
	v7 = *(*int32)(unsafe.Add(a, uint32(Px)))
	kH = base.I64_extend_i32_s(v7 << (uint(c7) % 32))
	Py = b + 100
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)))
	b0 = base.I64_extend_i32_s(Pz << (uint(c7) % 32))
	v8 = *(*int32)(unsafe.Add(a, uint32(Pq)))
	iC = base.I64_extend_i32_s(v8)
	PA = *(*int32)(unsafe.Add(a, uint32(qB)))
	b1 = base.I64_extend_i32_s(PA << (uint(c7) % 32))
	PB = b + 128
	PC = *(*int32)(unsafe.Add(a, uint32(PB)))
	PD = 19
	iD = base.I64_extend_i32_s(PC * PD)
	sm = base.I64_extend_i32_s(PC)
	PE = b + 132
	PF = *(*int32)(unsafe.Add(a, uint32(PE)))
	v9 = 38
	b2 = base.I64_extend_i32_s(PF * v9)
	PG = b + 124
	wa = *(*int32)(unsafe.Add(a, uint32(PG)))
	AO = base.I64_extend_i32_s(wa << (uint(c7) % 32))
	sn = base.I64_extend_i32_s(v7)
	p6 = base.I64_extend_i32_s(Pw)
	p7 = base.I64_extend_i32_s(wa * v9)
	AP = base.I64_extend_i32_s(wa)
	apg = b0*eW + p6*p6 + b1*eX + p7*AP + iD*base.I64_extend_i32_s(v8<<(uint(c7)%32)) + b2*kH
	iE = 33554432
	aph = apg + iE
	iF = 26
	api = b0*eX + kG*AN + sn*b1 + iD*AO + b2*iC + aph>>(uint(iF)%64)
	p8 = 16777216
	apj = api + p8
	p9 = 25
	apk = eW*AN + eX*kG + kH*b0 + iC*b1 + iD*sm + b2*AO + apj>>(uint(p9)%64)
	apl = apk + iE
	qa = 4227858432
	aAf = apk - apl&qa
	*(*uint32)(unsafe.Add(a, uint32(Pq))) = uint32(aAf)
	apm = base.I64_extend_i32_s(Pz)
	AQ = base.I64_extend_i32_s(v8 * PD)
	AR = base.I64_extend_i32_s(Pu << (uint(c7) % 32))
	apn = base.I64_extend_i32_s(PA)
	apo = base.I64_extend_i32_s(v7*v9)*sn + apn*apn + AQ*AR + eW*p7 + iD*kG + b0*b2
	app = apo + iE
	apq = kH*AQ + b1*apm + eX*p7 + iD*eW + b2*p6 + app>>(uint(iF)%64)
	apr = apq + p8
	aps = b1*p6 + b0*apm + AQ*iC + kH*p7 + iD*AR + b2*eW + apr>>(uint(p9)%64)
	apt = aps + iE
	aAg = aps - apt&qa
	*(*uint32)(unsafe.Add(a, uint32(Pv))) = uint32(aAg)
	apu = kG*sn + eX*eW + b0*iC + b1*AP + b2*sm + apl>>(uint(iF)%64)
	apv = apu + p8
	qb = 4261412864
	aAh = apu - apv&qb
	*(*uint32)(unsafe.Add(a, uint32(PG))) = uint32(aAh)
	apw = b1*AN + b0*p6 + iC*p7 + iD*kH + b2*eX + apt>>(uint(iF)%64)
	apx = apw + p8
	aAi = apw - apx&qb
	*(*uint32)(unsafe.Add(a, uint32(Pr))) = uint32(aAi)
	apy = base.I64_extend_i32_s(PF)
	apz = iC*kG + eX*eX + eW*kH + b0*AO + b1*sm + b2*apy + apv>>(uint(p9)%64)
	apA = apz + iE
	aAj = apz - apA&qa
	*(*uint32)(unsafe.Add(a, uint32(PB))) = uint32(aAj)
	apB = -67108864
	apC = apg - aph&apB + apx>>(uint(p9)%64)
	apD = apC + iE
	aAk = api - apj&qb + int64(uint64(apD)>>(uint(iF)%64))
	*(*uint32)(unsafe.Add(a, uint32(Px))) = uint32(aAk)
	aAl = apC - apD&qa
	*(*uint32)(unsafe.Add(a, uint32(Pt))) = uint32(aAl)
	apE = eW*iC + sn*AR + kG*AP + b0*sm + b1*apy + apA>>(uint(iF)%64)
	apF = apE + p8
	aAm = apE - apF&qb
	*(*uint32)(unsafe.Add(a, uint32(PE))) = uint32(aAm)
	apG = apo - app&apB + apF>>(uint(p9)%64)*19
	apH = apG + iE
	aAn = apq - apr&qb + int64(uint64(apH)>>(uint(iF)%64))
	*(*uint32)(unsafe.Add(a, uint32(Py))) = uint32(aAn)
	aAo = apG - apH&qa
	*(*uint32)(unsafe.Add(a, uint32(qB))) = uint32(aAo)
	PH = b + 96
	PI = b + 120
	PJ = b + 108
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	c8 = 1
	eY = base.I64_extend_i32_s(PK << (uint(c8) % 32))
	AS = base.I64_extend_i32_s(PK)
	PL = b + 112
	PM = *(*int32)(unsafe.Add(a, uint32(PL)))
	eZ = base.I64_extend_i32_s(PM)
	PN = b + 104
	PO = *(*int32)(unsafe.Add(a, uint32(PN)))
	kI = base.I64_extend_i32_s(PO << (uint(c8) % 32))
	PP = b + 116
	wb = *(*int32)(unsafe.Add(a, uint32(PP)))
	kJ = base.I64_extend_i32_s(wb << (uint(c8) % 32))
	PQ = b + 100
	PR = *(*int32)(unsafe.Add(a, uint32(PQ)))
	b3 = base.I64_extend_i32_s(PR << (uint(c8) % 32))
	wc = *(*int32)(unsafe.Add(a, uint32(PI)))
	iG = base.I64_extend_i32_s(wc)
	PS = *(*int32)(unsafe.Add(a, uint32(PH)))
	b4 = base.I64_extend_i32_s(PS << (uint(c8) % 32))
	PT = b + 128
	PU = *(*int32)(unsafe.Add(a, uint32(PT)))
	PV = 19
	iH = base.I64_extend_i32_s(PU * PV)
	so = base.I64_extend_i32_s(PU)
	PW = b + 132
	PX = *(*int32)(unsafe.Add(a, uint32(PW)))
	wd = 38
	b5 = base.I64_extend_i32_s(PX * wd)
	PY = b + 124
	we = *(*int32)(unsafe.Add(a, uint32(PY)))
	AT = base.I64_extend_i32_s(we << (uint(c8) % 32))
	sp = base.I64_extend_i32_s(wb)
	qc = base.I64_extend_i32_s(PO)
	qd = base.I64_extend_i32_s(we * wd)
	AU = base.I64_extend_i32_s(we)
	apI = b3*eY + qc*qc + b4*eZ + qd*AU + iH*base.I64_extend_i32_s(wc<<(uint(c8)%32)) + b5*kJ
	iI = 33554432
	apJ = apI + iI
	iJ = 26
	apK = b3*eZ + kI*AS + sp*b4 + iH*AT + b5*iG + apJ>>(uint(iJ)%64)
	qe = 16777216
	apL = apK + qe
	qf = 25
	apM = eY*AS + eZ*kI + kJ*b3 + iG*b4 + iH*so + b5*AT + apL>>(uint(qf)%64)
	apN = apM + iI
	qg = 4227858432
	aAp = apM - apN&qg
	*(*uint32)(unsafe.Add(a, uint32(PI))) = uint32(aAp)
	apO = base.I64_extend_i32_s(PR)
	AV = base.I64_extend_i32_s(wc * PV)
	AW = base.I64_extend_i32_s(PM << (uint(c8) % 32))
	apP = base.I64_extend_i32_s(PS)
	apQ = base.I64_extend_i32_s(wb*wd)*sp + apP*apP + AV*AW + eY*qd + iH*kI + b3*b5
	apR = apQ + iI
	apS = kJ*AV + b4*apO + eZ*qd + iH*eY + b5*qc + apR>>(uint(iJ)%64)
	apT = apS + qe
	apU = b4*qc + b3*apO + AV*iG + kJ*qd + iH*AW + b5*eY + apT>>(uint(qf)%64)
	apV = apU + iI
	aAq = apU - apV&qg
	*(*uint32)(unsafe.Add(a, uint32(PN))) = uint32(aAq)
	apW = kI*sp + eZ*eY + b3*iG + b4*AU + b5*so + apN>>(uint(iJ)%64)
	apX = apW + qe
	qh = 4261412864
	aAr = apW - apX&qh
	*(*uint32)(unsafe.Add(a, uint32(PY))) = uint32(aAr)
	apY = b4*AS + b3*qc + iG*qd + iH*kJ + b5*eZ + apV>>(uint(iJ)%64)
	apZ = apY + qe
	aAs = apY - apZ&qh
	*(*uint32)(unsafe.Add(a, uint32(PJ))) = uint32(aAs)
	ap0 = base.I64_extend_i32_s(PX)
	ap1 = iG*kI + eZ*eZ + eY*kJ + b3*AT + b4*so + b5*ap0 + apX>>(uint(qf)%64)
	ap2 = ap1 + iI
	aAt = ap1 - ap2&qg
	*(*uint32)(unsafe.Add(a, uint32(PT))) = uint32(aAt)
	ap3 = -67108864
	ap4 = apI - apJ&ap3 + apZ>>(uint(qf)%64)
	ap5 = ap4 + iI
	aAu = apK - apL&qh + int64(uint64(ap5)>>(uint(iJ)%64))
	*(*uint32)(unsafe.Add(a, uint32(PP))) = uint32(aAu)
	aAv = ap4 - ap5&qg
	*(*uint32)(unsafe.Add(a, uint32(PL))) = uint32(aAv)
	ap6 = eY*iG + sp*AW + kI*AU + b3*so + b4*ap0 + ap2>>(uint(iJ)%64)
	ap7 = ap6 + qe
	aAw = ap6 - ap7&qh
	*(*uint32)(unsafe.Add(a, uint32(PW))) = uint32(aAw)
	ap8 = apQ - apR&ap3 + ap7>>(uint(qf)%64)*19
	ap9 = ap8 + iI
	aAx = apS - apT&qh + int64(uint64(ap9)>>(uint(iJ)%64))
	*(*uint32)(unsafe.Add(a, uint32(PQ))) = uint32(aAx)
	aAy = ap8 - ap9&qg
	*(*uint32)(unsafe.Add(a, uint32(PH))) = uint32(aAy)
	PZ = b + 96
	P0 = b + 120
	P1 = b + 108
	P2 = *(*int32)(unsafe.Add(a, uint32(P1)))
	c9 = 1
	e0 = base.I64_extend_i32_s(P2 << (uint(c9) % 32))
	AX = base.I64_extend_i32_s(P2)
	P3 = b + 112
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)))
	e1 = base.I64_extend_i32_s(P4)
	P5 = b + 104
	P6 = *(*int32)(unsafe.Add(a, uint32(P5)))
	kK = base.I64_extend_i32_s(P6 << (uint(c9) % 32))
	P7 = b + 116
	wf = *(*int32)(unsafe.Add(a, uint32(P7)))
	kL = base.I64_extend_i32_s(wf << (uint(c9) % 32))
	P8 = b + 100
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)))
	b6 = base.I64_extend_i32_s(P9 << (uint(c9) % 32))
	wg = *(*int32)(unsafe.Add(a, uint32(P0)))
	iK = base.I64_extend_i32_s(wg)
	Qa = *(*int32)(unsafe.Add(a, uint32(PZ)))
	b7 = base.I64_extend_i32_s(Qa << (uint(c9) % 32))
	Qb = b + 128
	Qc = *(*int32)(unsafe.Add(a, uint32(Qb)))
	Qd = 19
	iL = base.I64_extend_i32_s(Qc * Qd)
	sq = base.I64_extend_i32_s(Qc)
	Qe = b + 132
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)))
	wh = 38
	b8 = base.I64_extend_i32_s(Qf * wh)
	Qg = b + 124
	wi = *(*int32)(unsafe.Add(a, uint32(Qg)))
	AY = base.I64_extend_i32_s(wi << (uint(c9) % 32))
	sr = base.I64_extend_i32_s(wf)
	qi = base.I64_extend_i32_s(P6)
	qj = base.I64_extend_i32_s(wi * wh)
	AZ = base.I64_extend_i32_s(wi)
	aqa = b6*e0 + qi*qi + b7*e1 + qj*AZ + iL*base.I64_extend_i32_s(wg<<(uint(c9)%32)) + b8*kL
	iM = 33554432
	aqb = aqa + iM
	iN = 26
	aqc = b6*e1 + kK*AX + sr*b7 + iL*AY + b8*iK + aqb>>(uint(iN)%64)
	qk = 16777216
	aqd = aqc + qk
	ql = 25
	aqe = e0*AX + e1*kK + kL*b6 + iK*b7 + iL*sq + b8*AY + aqd>>(uint(ql)%64)
	aqf = aqe + iM
	qm = 4227858432
	aAz = aqe - aqf&qm
	*(*uint32)(unsafe.Add(a, uint32(P0))) = uint32(aAz)
	aqg = base.I64_extend_i32_s(P9)
	A0 = base.I64_extend_i32_s(wg * Qd)
	A1 = base.I64_extend_i32_s(P4 << (uint(c9) % 32))
	aqh = base.I64_extend_i32_s(Qa)
	aqi = base.I64_extend_i32_s(wf*wh)*sr + aqh*aqh + A0*A1 + e0*qj + iL*kK + b6*b8
	aqj = aqi + iM
	aqk = kL*A0 + b7*aqg + e1*qj + iL*e0 + b8*qi + aqj>>(uint(iN)%64)
	aql = aqk + qk
	aqm = b7*qi + b6*aqg + A0*iK + kL*qj + iL*A1 + b8*e0 + aql>>(uint(ql)%64)
	aqn = aqm + iM
	aAA = aqm - aqn&qm
	*(*uint32)(unsafe.Add(a, uint32(P5))) = uint32(aAA)
	aqo = kK*sr + e1*e0 + b6*iK + b7*AZ + b8*sq + aqf>>(uint(iN)%64)
	aqp = aqo + qk
	qn = 4261412864
	aAB = aqo - aqp&qn
	*(*uint32)(unsafe.Add(a, uint32(Qg))) = uint32(aAB)
	aqq = b7*AX + b6*qi + iK*qj + iL*kL + b8*e1 + aqn>>(uint(iN)%64)
	aqr = aqq + qk
	aAC = aqq - aqr&qn
	*(*uint32)(unsafe.Add(a, uint32(P1))) = uint32(aAC)
	aqs = base.I64_extend_i32_s(Qf)
	aqt = iK*kK + e1*e1 + e0*kL + b6*AY + b7*sq + b8*aqs + aqp>>(uint(ql)%64)
	aqu = aqt + iM
	aAD = aqt - aqu&qm
	*(*uint32)(unsafe.Add(a, uint32(Qb))) = uint32(aAD)
	aqv = -67108864
	aqw = aqa - aqb&aqv + aqr>>(uint(ql)%64)
	aqx = aqw + iM
	aAE = aqc - aqd&qn + int64(uint64(aqx)>>(uint(iN)%64))
	*(*uint32)(unsafe.Add(a, uint32(P7))) = uint32(aAE)
	aAF = aqw - aqx&qm
	*(*uint32)(unsafe.Add(a, uint32(P3))) = uint32(aAF)
	aqy = e0*iK + sr*A1 + kK*AZ + b6*sq + b7*aqs + aqu>>(uint(iN)%64)
	aqz = aqy + qk
	aAG = aqy - aqz&qn
	*(*uint32)(unsafe.Add(a, uint32(Qe))) = uint32(aAG)
	aqA = aqi - aqj&aqv + aqz>>(uint(ql)%64)*19
	aqB = aqA + iM
	aAH = aqk - aql&qn + int64(uint64(aqB)>>(uint(iN)%64))
	*(*uint32)(unsafe.Add(a, uint32(P8))) = uint32(aAH)
	aAI = aqA - aqB&qm
	*(*uint32)(unsafe.Add(a, uint32(PZ))) = uint32(aAI)
	Qh = b + 96
	Qi = b + 120
	Qj = b + 108
	Qk = *(*int32)(unsafe.Add(a, uint32(Qj)))
	da = 1
	e2 = base.I64_extend_i32_s(Qk << (uint(da) % 32))
	A2 = base.I64_extend_i32_s(Qk)
	Ql = b + 112
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)))
	e3 = base.I64_extend_i32_s(Qm)
	Qn = b + 104
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)))
	kM = base.I64_extend_i32_s(Qo << (uint(da) % 32))
	Qp = b + 116
	wj = *(*int32)(unsafe.Add(a, uint32(Qp)))
	kN = base.I64_extend_i32_s(wj << (uint(da) % 32))
	Qq = b + 100
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)))
	b9 = base.I64_extend_i32_s(Qr << (uint(da) % 32))
	wk = *(*int32)(unsafe.Add(a, uint32(Qi)))
	iO = base.I64_extend_i32_s(wk)
	Qs = *(*int32)(unsafe.Add(a, uint32(Qh)))
	ca = base.I64_extend_i32_s(Qs << (uint(da) % 32))
	Qt = b + 128
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)))
	Qv = 19
	iP = base.I64_extend_i32_s(Qu * Qv)
	ss = base.I64_extend_i32_s(Qu)
	Qw = b + 132
	Qx = *(*int32)(unsafe.Add(a, uint32(Qw)))
	wl = 38
	cb = base.I64_extend_i32_s(Qx * wl)
	Qy = b + 124
	wm = *(*int32)(unsafe.Add(a, uint32(Qy)))
	A3 = base.I64_extend_i32_s(wm << (uint(da) % 32))
	st = base.I64_extend_i32_s(wj)
	qo = base.I64_extend_i32_s(Qo)
	qp = base.I64_extend_i32_s(wm * wl)
	A4 = base.I64_extend_i32_s(wm)
	aqC = b9*e2 + qo*qo + ca*e3 + qp*A4 + iP*base.I64_extend_i32_s(wk<<(uint(da)%32)) + cb*kN
	iQ = 33554432
	aqD = aqC + iQ
	iR = 26
	aqE = b9*e3 + kM*A2 + st*ca + iP*A3 + cb*iO + aqD>>(uint(iR)%64)
	qq = 16777216
	aqF = aqE + qq
	qr = 25
	aqG = e2*A2 + e3*kM + kN*b9 + iO*ca + iP*ss + cb*A3 + aqF>>(uint(qr)%64)
	aqH = aqG + iQ
	qs = 4227858432
	aAJ = aqG - aqH&qs
	*(*uint32)(unsafe.Add(a, uint32(Qi))) = uint32(aAJ)
	aqI = base.I64_extend_i32_s(Qr)
	A5 = base.I64_extend_i32_s(wk * Qv)
	A6 = base.I64_extend_i32_s(Qm << (uint(da) % 32))
	aqJ = base.I64_extend_i32_s(Qs)
	aqK = base.I64_extend_i32_s(wj*wl)*st + aqJ*aqJ + A5*A6 + e2*qp + iP*kM + b9*cb
	aqL = aqK + iQ
	aqM = kN*A5 + ca*aqI + e3*qp + iP*e2 + cb*qo + aqL>>(uint(iR)%64)
	aqN = aqM + qq
	aqO = ca*qo + b9*aqI + A5*iO + kN*qp + iP*A6 + cb*e2 + aqN>>(uint(qr)%64)
	aqP = aqO + iQ
	aAK = aqO - aqP&qs
	*(*uint32)(unsafe.Add(a, uint32(Qn))) = uint32(aAK)
	aqQ = kM*st + e3*e2 + b9*iO + ca*A4 + cb*ss + aqH>>(uint(iR)%64)
	aqR = aqQ + qq
	qt = 4261412864
	aAL = aqQ - aqR&qt
	*(*uint32)(unsafe.Add(a, uint32(Qy))) = uint32(aAL)
	aqS = ca*A2 + b9*qo + iO*qp + iP*kN + cb*e3 + aqP>>(uint(iR)%64)
	aqT = aqS + qq
	aAM = aqS - aqT&qt
	*(*uint32)(unsafe.Add(a, uint32(Qj))) = uint32(aAM)
	aqU = base.I64_extend_i32_s(Qx)
	aqV = iO*kM + e3*e3 + e2*kN + b9*A3 + ca*ss + cb*aqU + aqR>>(uint(qr)%64)
	aqW = aqV + iQ
	aAN = aqV - aqW&qs
	*(*uint32)(unsafe.Add(a, uint32(Qt))) = uint32(aAN)
	aqX = -67108864
	aqY = aqC - aqD&aqX + aqT>>(uint(qr)%64)
	aqZ = aqY + iQ
	aAO = aqE - aqF&qt + int64(uint64(aqZ)>>(uint(iR)%64))
	*(*uint32)(unsafe.Add(a, uint32(Qp))) = uint32(aAO)
	aAP = aqY - aqZ&qs
	*(*uint32)(unsafe.Add(a, uint32(Ql))) = uint32(aAP)
	aq0 = e2*iO + st*A6 + kM*A4 + b9*ss + ca*aqU + aqW>>(uint(iR)%64)
	aq1 = aq0 + qq
	aAQ = aq0 - aq1&qt
	*(*uint32)(unsafe.Add(a, uint32(Qw))) = uint32(aAQ)
	aq2 = aqK - aqL&aqX + aq1>>(uint(qr)%64)*19
	aq3 = aq2 + iQ
	aAR = aqM - aqN&qt + int64(uint64(aq3)>>(uint(iR)%64))
	*(*uint32)(unsafe.Add(a, uint32(Qq))) = uint32(aAR)
	aAS = aq2 - aq3&qs
	*(*uint32)(unsafe.Add(a, uint32(Qh))) = uint32(aAS)
	Qz = b + 96
	QA = b + 120
	QB = b + 108
	QC = *(*int32)(unsafe.Add(a, uint32(QB)))
	db = 1
	e4 = base.I64_extend_i32_s(QC << (uint(db) % 32))
	A7 = base.I64_extend_i32_s(QC)
	QD = b + 112
	QE = *(*int32)(unsafe.Add(a, uint32(QD)))
	e5 = base.I64_extend_i32_s(QE)
	QF = b + 104
	QG = *(*int32)(unsafe.Add(a, uint32(QF)))
	kO = base.I64_extend_i32_s(QG << (uint(db) % 32))
	QH = b + 116
	wn = *(*int32)(unsafe.Add(a, uint32(QH)))
	kP = base.I64_extend_i32_s(wn << (uint(db) % 32))
	QI = b + 100
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)))
	cc = base.I64_extend_i32_s(QJ << (uint(db) % 32))
	wo = *(*int32)(unsafe.Add(a, uint32(QA)))
	iS = base.I64_extend_i32_s(wo)
	QK = *(*int32)(unsafe.Add(a, uint32(Qz)))
	cd = base.I64_extend_i32_s(QK << (uint(db) % 32))
	QL = b + 128
	QM = *(*int32)(unsafe.Add(a, uint32(QL)))
	QN = 19
	iT = base.I64_extend_i32_s(QM * QN)
	su = base.I64_extend_i32_s(QM)
	QO = b + 132
	QP = *(*int32)(unsafe.Add(a, uint32(QO)))
	wp = 38
	ce = base.I64_extend_i32_s(QP * wp)
	QQ = b + 124
	wq = *(*int32)(unsafe.Add(a, uint32(QQ)))
	A8 = base.I64_extend_i32_s(wq << (uint(db) % 32))
	sv = base.I64_extend_i32_s(wn)
	qu = base.I64_extend_i32_s(QG)
	qv = base.I64_extend_i32_s(wq * wp)
	A9 = base.I64_extend_i32_s(wq)
	aq4 = cc*e4 + qu*qu + cd*e5 + qv*A9 + iT*base.I64_extend_i32_s(wo<<(uint(db)%32)) + ce*kP
	iU = 33554432
	aq5 = aq4 + iU
	iV = 26
	aq6 = cc*e5 + kO*A7 + sv*cd + iT*A8 + ce*iS + aq5>>(uint(iV)%64)
	qw = 16777216
	aq7 = aq6 + qw
	qx = 25
	aq8 = e4*A7 + e5*kO + kP*cc + iS*cd + iT*su + ce*A8 + aq7>>(uint(qx)%64)
	aq9 = aq8 + iU
	qy = 4227858432
	aAT = aq8 - aq9&qy
	*(*uint32)(unsafe.Add(a, uint32(QA))) = uint32(aAT)
	ara = base.I64_extend_i32_s(QJ)
	Ba = base.I64_extend_i32_s(wo * QN)
	Bb = base.I64_extend_i32_s(QE << (uint(db) % 32))
	arb = base.I64_extend_i32_s(QK)
	arc = base.I64_extend_i32_s(wn*wp)*sv + arb*arb + Ba*Bb + e4*qv + iT*kO + cc*ce
	ard = arc + iU
	are = kP*Ba + cd*ara + e5*qv + iT*e4 + ce*qu + ard>>(uint(iV)%64)
	arf = are + qw
	arg = cd*qu + cc*ara + Ba*iS + kP*qv + iT*Bb + ce*e4 + arf>>(uint(qx)%64)
	arh = arg + iU
	aAU = arg - arh&qy
	*(*uint32)(unsafe.Add(a, uint32(QF))) = uint32(aAU)
	ari = kO*sv + e5*e4 + cc*iS + cd*A9 + ce*su + aq9>>(uint(iV)%64)
	arj = ari + qw
	qz = 4261412864
	aAV = ari - arj&qz
	*(*uint32)(unsafe.Add(a, uint32(QQ))) = uint32(aAV)
	ark = cd*A7 + cc*qu + iS*qv + iT*kP + ce*e5 + arh>>(uint(iV)%64)
	arl = ark + qw
	aAW = ark - arl&qz
	*(*uint32)(unsafe.Add(a, uint32(QB))) = uint32(aAW)
	arm = base.I64_extend_i32_s(QP)
	arn = iS*kO + e5*e5 + e4*kP + cc*A8 + cd*su + ce*arm + arj>>(uint(qx)%64)
	aro = arn + iU
	aAX = arn - aro&qy
	*(*uint32)(unsafe.Add(a, uint32(QL))) = uint32(aAX)
	arp = -67108864
	arq = aq4 - aq5&arp + arl>>(uint(qx)%64)
	arr = arq + iU
	aAY = aq6 - aq7&qz + int64(uint64(arr)>>(uint(iV)%64))
	*(*uint32)(unsafe.Add(a, uint32(QH))) = uint32(aAY)
	aAZ = arq - arr&qy
	*(*uint32)(unsafe.Add(a, uint32(QD))) = uint32(aAZ)
	ars = e4*iS + sv*Bb + kO*A9 + cc*su + cd*arm + aro>>(uint(iV)%64)
	art = ars + qw
	aA0 = ars - art&qz
	*(*uint32)(unsafe.Add(a, uint32(QO))) = uint32(aA0)
	aru = arc - ard&arp + art>>(uint(qx)%64)*19
	arv = aru + iU
	aA1 = are - arf&qz + int64(uint64(arv)>>(uint(iV)%64))
	*(*uint32)(unsafe.Add(a, uint32(QI))) = uint32(aA1)
	aA2 = aru - arv&qy
	*(*uint32)(unsafe.Add(a, uint32(Qz))) = uint32(aA2)
	Fn27416(m, l0, b+96, b+144)
	a = m.M
	m.G0 = b + 192
	return
}
func Fn27703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, aB, h, q, c, aC, d, aD, i, r, b, e, s, t, u, v int32
	var aE, R, l, S, T, U, V, W, aF, aG, w, X, x, Y, f, y int32
	var z, A, B, C, aH, Z, n, aa, ab, ac, ad, ae, aI, aJ, D, af int32
	var E, ag, g, F, G, H, I, J, aK, ah, o, ai, aj, ak, al, am int32
	var aL, aM, K, an, k, aN, p, L, ao, aO, ap, N, O, aq, ar, as int32
	var at, j, P, au, aP, av, aQ, aw, aR, ax, aS, ay, aT, aU, az, aA int32
	Q = 0
	aB = m.G0
	h = aB - 4112
	m.G0 = h
	if l0 < Q {
		goto e
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	if l3 != 0 {
		goto f
	}
	c = h + 12
g:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 != 0 {
		goto h
	}
	d = h + 12
i:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 != 0 {
		goto j
	}
	i = h + 12
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	b = h - ((aC+(aD+r))<<3+15)&-16
	m.G0 = b
	if r != 0 {
		goto l
	}
	x = q
m:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y != 0 {
		goto n
	}
	E = x
o:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag != 0 {
		goto p
	}
	k = E
q:
	aN = Fn27749(m, b, k, l4)
	a = m.M
	if 0 <= aN {
		goto r
	}
s:
	az = -1
t:
	aA = az
u:
	m.G0 = h + 4112
	return aA
e:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	aA = -1
	goto u
f:
	c = l3
	goto g
h:
	d = l2
	goto i
j:
	i = l1
	goto k
l:
	e = q
	s = Q
v:
	t = *(*int32)(unsafe.Add(a, uint32(i+4+s<<2)))
	if t < l0 {
		goto w
	}
	w = e
x:
	X = s + 1
	if X != r {
		e = w
		s = X
		goto v
	}
	x = w
	goto m
w:
	if e == 0 {
		goto y
	}
	u = b
	v = 0
z:
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if aE == t {
		l = v
		goto a
	}
	R = v + 1
	if e != R {
		u = u + 8
		v = R
		goto z
	}
	S = e
A:
	T = b + e<<3
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = t
	U = e + 1
	V = S
B:
	W = b + V<<3
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	aG = aF | 1
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(aG)
	w = U
	goto x
a:
	if e != l {
		U = e
		V = l
		goto B
	}
	S = l
	goto A
y:
	l = 0
	goto a
n:
	f = x
	y = 0
C:
	z = *(*int32)(unsafe.Add(a, uint32(d+4+y<<2)))
	if z < l0 {
		goto D
	}
	D = f
E:
	af = y + 1
	if af != Y {
		f = D
		y = af
		goto C
	}
	E = D
	goto o
D:
	A = 0
	if f == A {
		n = A
		goto b
	}
	B = b
	C = A
F:
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if aH == z {
		n = C
		goto b
	}
	Z = C + 1
	if f != Z {
		B = B + 8
		C = Z
		goto F
	}
	aa = f
G:
	ab = b + f<<3
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	ac = f + 1
	ad = aa
H:
	ae = b + ad<<3
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	aJ = aI | 2
	*(*uint16)(unsafe.Add(a, uint32(ae)+4)) = uint16(aJ)
	D = ac
	goto E
b:
	if f != n {
		ac = f
		ad = n
		goto H
	}
	aa = n
	goto G
p:
	g = E
	F = 0
I:
	G = *(*int32)(unsafe.Add(a, uint32(c+4+F<<2)))
	if G < l0 {
		goto J
	}
	K = g
K:
	an = F + 1
	if an != ag {
		g = K
		F = an
		goto I
	}
	k = K
	goto q
J:
	H = 0
	if g == H {
		o = H
		goto c
	}
	I = b
	J = H
L:
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if aK == G {
		o = J
		goto c
	}
	ah = J + 1
	if g != ah {
		I = I + 8
		J = ah
		goto L
	}
	ai = g
M:
	aj = b + g<<3
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	ak = g + 1
	al = ai
N:
	am = b + al<<3
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	aM = aL | 512
	*(*uint16)(unsafe.Add(a, uint32(am)+4)) = uint16(aM)
	K = ak
	goto K
c:
	if g != o {
		ak = g
		al = o
		goto N
	}
	ai = o
	goto M
d:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	az = ay + (aT + aU)
	goto t
O:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = h + 16
	if l3 != 0 {
		goto P
	}
	aq = O
Q:
	if l2 != 0 {
		goto R
	}
	ar = O
S:
	if l1 != 0 {
		goto T
	}
	as = O
U:
	at = k
	j = b
V:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(j+6))))
	if P&1 != 0 {
		goto W
	}
X:
	if P&2 != 0 {
		goto Y
	}
Z:
	if P&512 != 0 {
		goto aa
	}
ab:
	ax = at - 1
	if ax != 0 {
		at = ax
		j = j + 8
		goto V
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = aS
	goto d
r:
	if k == 0 {
		p = 0
		*(*int32)(unsafe.Add(a, uint32(i))) = p
		*(*int32)(unsafe.Add(a, uint32(d))) = p
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		ay = p
		goto d
	}
	L = b + 6
	ao = k
ac:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if aO&64 != 0 {
		*(*int32)(unsafe.Add(a, _consts[56])) = 8
		goto s
	}
	ap = ao - 1
	if ap != 0 {
		L = L + 8
		ao = ap
		goto ac
	}
	goto O
P:
	aq = l3 + 4
	goto Q
R:
	ar = l2 + 4
	goto S
T:
	as = l1 + 4
	goto U
W:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(as+au<<2))) = aP
	goto X
Y:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ar+av<<2))) = aQ
	goto Z
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aq+aw<<2))) = aR
	goto ab
}
