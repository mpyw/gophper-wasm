//go:build !arm64 && !amd64

package p108

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p107"
	"unsafe"
)

func Fn175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v = 9749860
j:
	c = Fn293(m, l1, l2, b+92, v)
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
	Fn334(m, e)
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
	Fn348(m, d, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	Fn325(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn343(m, aA, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn346(m, aC)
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
	Fn11878(m, aq, 8583756, b)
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
	Fn11878(m, t, 8583862, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = s
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	Fn11878(m, t, 8583985, b+32)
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
	Fn334(m, w)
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
	Fn8929(m, 0, 2, 8578247, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	Fn325(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = 0
	goto c
z:
	g = Fn10026(m)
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
	ag = Fn10008(m, af, 0, 8578241, b - -64)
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
	Fn9443(m, g)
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
func Fn319(m *base.Module, l0 int32) int32 {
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
	b = Fn9498(m, G, 20)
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
	Fn9443(m, b)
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
func Fn346(m *base.Module, l0 int32) {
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
			A = Fn314(m, y, c, g+8)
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
func Fn450(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn9547(m, d, 1)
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
	Fn9530(m, 5, 1, ay+16, 0, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = b + 4128
	return
k:
	Fn9529(m, 2, 3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = 0
	Fn9530(m, 1, i, i, i, i)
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
	r = Fn521(m, n, h, 1)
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
	aL = Fn28022(m, W)
	a = m.M
	if aL != A {
		goto u
	}
	aM = Fn8910(m, W, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto v
	}
	X = 2
	Y = 8739154
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn448(m, 2, X, 8580673, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	if h == 0 {
		goto b
	}
	Fn17095(m, r)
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
	Fn9530(m, 9, 1, 0, 34, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = Fn28022(m, p+16)
	a = m.M
	if Q == aE {
		R = p
		A = Q
		goto q
	}
	Fn9530(m, 9, 2, 0, 16, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
p:
	O = Fn9547(m, o, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if O != 0 {
		p = O
		goto i
	}
	Fn9530(m, 9, 2, 0, 16, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
r:
	T = l0 + 80
	U = Fn9550(m, T, 3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if U != 2 {
		q = base.B2i32(U != 0)
		goto e
	}
	Fn9530(m, 9, 3, 0, 2, T)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
s:
	V = 0
	Fn8929(m, V, 2, 8898850, V)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
j:
	s = Fn14348(m, b+32, 8425811)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s != 0 {
		goto D
	}
	ae = Fn15016(m)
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
	Fn8929(m, 0, 2, 8568305, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
g:
	a9 = Fn14297(m, s)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto d
	}
	aj = Fn15016(m)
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
	an = Fn15016(m)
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
	aP = Fn8912(m, b+32)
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
	Y = 8540610
	goto w
D:
	if q == 0 {
		goto L
	}
M:
	aU = Fn16219(m, s, r)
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
	Z = Fn15016(m)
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
	ad = Fn15016(m)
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
	aS = Fn16596(m, s, r)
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
	ab = Fn9519(m, 1, 72)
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
	ai = Fn15016(m)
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
	ag = Fn9519(m, 1, 72)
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
	al = Fn9519(m, 1, 72)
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
func Fn1367(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ad = Fn12692(m, ac, v)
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
	F = Fn1366(m, b, t)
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
	Fn1206(m, 11, 1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		return -1
	}
a:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	return 0
j:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = Fn9464(m)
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
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = av
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(aw)
	return W
n:
	e = Fn9466(m)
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
	aB = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	at = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(e)+32)) = uint16(at)
	return V
l:
	i = Fn9465(m)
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
	aA = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aA
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(ar)
	return U
k:
	s = Fn9465(m)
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
	h = Fn9465(m)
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
	ay = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(h)+22)) = az
	return S
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = Fn28022(m, P)
	a = m.M
	r = Fn9490(m, q&-8+24)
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
	o = Fn28022(m, y)
	a = m.M
	p = Fn9490(m, o&-8+24)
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
	x = Fn28022(m, w)
	a = m.M
	c = Fn9493(m, 1, x, 24)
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
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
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
	l = Fn28022(m, J)
	a = m.M
	n = Fn9490(m, l&-8+24)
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
func Fn1947(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[19]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 8 {
		goto p
	}
	r = c
q:
	if r != 0 {
		goto r
	}
	Fn9530(m, 9, 1, 0, 18, g)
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
	Fn9529(m, E, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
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
	aM = Fn9553(m, w, b+8, 4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto g
	}
	Y = 0
	Fn9530(m, 9, 4, Y, Y, w)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
r:
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9530(m, 3, 1, aI+16, 0, g)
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
	aF = Fn9553(m, v, b+12, 3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto f
	}
	X = 0
	Fn9530(m, 9, 3, X, X, v)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn9530(m, 3, 2, aB+16, 0, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
h:
	Fn9530(m, 9, U, 0, W, V)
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
	L = *(*int32)(unsafe.Add(a, _consts[19]))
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
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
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
	aR = Fn9553(m, x, b+28, 5)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto j
	}
	Z = 0
	Fn9530(m, 9, 5, Z, Z, x)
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
	aW = Fn9553(m, y, b+24, 6)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto k
	}
	aa = 0
	Fn9530(m, 9, 6, aa, aa, y)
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
	a1 = Fn9553(m, z, b+4, 7)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto l
	}
	ab = 0
	Fn9530(m, 9, 7, ab, ab, z)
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
	a6 = Fn9553(m, A, b, 8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto m
	}
	ac = 0
	Fn9530(m, 9, 8, ac, ac, A)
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
	bb = Fn9553(m, B, b+20, 9)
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
	Fn9530(m, ad, ad, ae, ae, B)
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
	bf = Fn9553(m, C, b+16, 10)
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
	Fn2139(m, bo, bq, br, bs, bt, bu, ah, ai, aj, D)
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
	Fn9530(m, 9, 10, ag, ag, C)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
Q:
	Fn9538(m, 7, 9213396, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
R:
	Fn9538(m, 8, 9213396, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
S:
	Fn9538(m, 9, 9213396, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
T:
	Fn9538(m, 10, 9213396, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if Z == 0 {
		goto l
	}
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = u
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
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if b < ab {
		i = o
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if ac < b {
		i = o
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if c < ad {
		i = o
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if ae < c {
		i = o
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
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
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if b < an {
		j = p
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if ao < b {
		j = p
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if f < ap {
		j = p
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if aq <= f-1 {
		j = p
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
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
	Fn2120(m, l0, f, b, l4)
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
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if b <= az {
		g = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if aA < q {
		g = r
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if l < aB {
		g = r
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if aC < l {
		g = r
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if s < aL {
		h = t
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if aM <= b {
		h = t
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if n < aN {
		h = t
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if aO < n {
		h = t
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21]))) = aa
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
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+b<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+v)))
	i = ai
	goto a
x:
	Fn2120(m, l0, c, b, l4)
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
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	at = *(*int32)(unsafe.Add(a, uint32(as+b<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(at+A)))
	j = au
	goto b
D:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+q<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+D)))
	g = aG
	goto c
E:
	if S != 0 {
		E = 1
		goto i
	}
	Fn2133(m, l0, l, q, l3, l4)
	a = m.M
	E = 0
	goto i
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+s<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+G)))
	h = aS
	goto d
H:
	if V != 0 {
		H = 1
		goto j
	}
	Fn2133(m, l0, n, s, l3, l4)
	a = m.M
	H = 0
	goto j
}
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn3538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	av = Fn3535(m, l3, F)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if av != 0 {
		f = av
		goto b
	}
	bl = Fn3537(m, l3)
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
	bC = Fn3552(m, C, bh-C, l6, bi)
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
	p = Fn3534(m, F)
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
	aS = Fn3535(m, b, V)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if aS != 0 {
		k = aS
		goto d
	}
	br = Fn3537(m, b)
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
	a1 = Fn3535(m, c, ad)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if a1 != 0 {
		n = a1
		goto e
	}
	bw = Fn3537(m, c)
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
	y = Fn3534(m, V)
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
	B = Fn3534(m, ad)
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
	bE = Fn3537(m, D)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3635(m *base.Module, l0 int32, l1 int32) {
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
	ad = Fn9547(m, E, ac)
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
	af = Fn9547(m, F, ae)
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
	q = Fn3621(m, A, 3)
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
	B = Fn3936(m, f+16, bp, q, 22731904, an, ao, d+ao)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = 4
	w = Fn3936(m, e+16, br, q, 22731904, 0, ap, d+ap)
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
	Fn9443(m, B)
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
	Fn9443(m, w)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
l:
	Fn9543(m, 2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	return
m:
	Fn9530(m, a2, a1, 0, a0, aZ)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto e
q:
	Fn9529(m, 2, 3)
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
	ai = Fn9547(m, G, ah)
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
	Fn9543(m, 2)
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
	H = Fn3936(m, f+16, bi, q, 22731904, aj, 4, d+12)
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
	I = Fn3936(m, e+16, bm, q, 22731904, al, 4, d+8)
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
	Fn28045(m, B)
	a = m.M
	goto k
z:
	Fn28045(m, w)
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
	Fn9443(m, g)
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
	Fn9443(m, c)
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
	by = Fn28008(m, h, bx, x-h)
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
	y = Fn28008(m, K, bz, J+ay-K)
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
	Fn28045(m, g)
	a = m.M
	goto h
Q:
	Fn28045(m, c)
	a = m.M
	goto i
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, Y, b, h, o, Z, aa, i, ab, p, ac, q, r, s, e, j int32
	var ad, ae, af, g, t, u, v, ag, w, x, ah, ai, y, z, aj, A int32
	var ak, B, al, am, C, an, ao, ap, aq, c, d, D, ar, E, F, G int32
	var as, at, H, I, au, J, av, aw, K, ax, L, ay, N, O, az, aA int32
	var P, aB, aC, aD, aE, Q, aF, aG, n, aH, aI, aJ, aK, aL, R, S int32
	var aM, T, aN, k, aO, aP, U, aQ, V, aR, aS, aT, W, X, l int32
	_, _, _, _ = ao, aI, aO, aS
	f = 0
	Y = m.G0
	b = Y - 32
	m.G0 = b
	if l0 == f {
		l = f
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h&32 != 0 {
		goto j
	}
	if h&64 == 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = Fn11264(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X&64 != 0 {
		l = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X & -97
	l = i
d:
	m.G0 = b + 32
	return l
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h & -33
	o = 0
	Fn8929(m, o, 2, 8539440, o)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		l = f
		goto d
	}
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h | 32
	goto l
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = base.B2i32(l3 != 1)
	r = f
	s = p
	e = ac
	j = f
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ad&4 != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = ae
	t = j
	u = af
	v = e + 24
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ag == 0 {
		goto b
	}
	if g == 0 {
		goto r
	}
	w = g + 16
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q == 0 {
		goto s
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = 1
	z = Fn3641(m, b+28, b+24, y, l2, l3, ai, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if z != 0 {
		B = z
		goto f
	}
	A = 0
	Fn8929(m, A, 2, 8763053, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	W = s - 1
	if W != 0 {
		r = g
		s = W
		e = v
		j = t
		goto o
	}
	goto n
p:
	g = r
	t = j + 1
	u = j
	v = e + 16
	goto q
g:
	d = e
t:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D == 10 {
		goto u
	}
	switch D - 1 {
	case 0, 1, 2, 3, 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
	}
	if c == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L&64 != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	N = ay - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto e
	}
	if L&128 != 0 {
		goto y
	}
	Fn9443(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	P = 0
	Fn8929(m, P, 2, 8900670, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
r:
	c = 0
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	al = *(*int32)(unsafe.Add(a, _consts[28]))
	am = *(*int32)(unsafe.Add(a, _consts[29]))
	C = Fn3936(m, w, x, B, l1, al, am, b+28)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25540280
	ap = *(*int32)(unsafe.Add(a, _consts[30]))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[30])) = ap + aq
	if C == 0 {
		goto b
	}
	c = C
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = ah
	goto f
u:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ar + 8
	goto t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if c != 0 {
		goto z
	}
	aS = Fn11304(m, i, u, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
h:
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S&64 != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto b
	}
	if S&128 != 0 {
		goto A
	}
	Fn9443(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aF = *(*int32)(unsafe.Add(a, _consts[28]))
	aG = *(*int32)(unsafe.Add(a, _consts[29]))
	n = Fn3936(m, F, G, Q, l1, aF, aG, b+28)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 25540280
	aJ = *(*int32)(unsafe.Add(a, _consts[30]))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, _consts[30])) = aJ + aK
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aL&64 != 0 {
		goto B
	}
	R = 262
C:
	k = R
	goto c
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = aE
	goto c
x:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	K = Fn3642(m, aw, l1, l2, l3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if K != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23161624
	k = 7
	goto c
w:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E + 16
	G = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if q == 0 {
		goto E
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	H = 1
	I = Fn3641(m, b+28, b+24, H, l2, l3, at, H)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if I != 0 {
		Q = I
		goto i
	}
	J = 0
	Fn8929(m, J, 2, 8763053, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto h
E:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = as
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	k = 775
	goto c
y:
	Fn28045(m, c)
	a = m.M
	O = 0
	Fn8929(m, O, 2, 8900670, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
B:
	R = 6
	goto C
A:
	Fn28045(m, c)
	a = m.M
	goto b
z:
	aO = Fn11291(m, i, c, b+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&64 != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	if U&128 != 0 {
		goto F
	}
	Fn9443(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
F:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, j, k, L, N, O, P, Q, R, s, au, av, S, T, t, u int32
	var v, U, d, i, b, aw, ax, ay, V, az, aA, W, w, X, Y, e int32
	var f, x, aB, c, Z, y, z, A, aa, ab, B, C, D, E, F, ac int32
	var ad, G, H, aC, I, l, n, ae, af, ag, ah, ai, aj, J, aD, aE int32
	var ak, al, am, an, ao, ap, aq, o, ar, as, aF, K, at, g, h, p int32
	var q int32
	r = l1 << 1
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(j-k) < uint32(r) {
		goto j
	}
	t = k
	u = j
k:
	if l1 == 0 {
		p = t
		q = u
		goto d
	}
	v = l0
	U = l1
	d = t
	i = u
l:
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b) <= 1119 {
		goto m
	}
	if uint32(b+-8192) <= 4351 {
		goto n
	}
	if uint32(b-19968) <= 20991 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(b) < uint32(V) {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(az) <= uint32(b) {
		goto f
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32((b-V)<<1)+uint32(_consts[33]))))
	e = 0
	f = aA
b:
	x = U - 1
	if b <= 65292 {
		goto p
	}
	switch b - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if b != 65293 {
		goto t
	}
	c = 8541
a:
	if e|base.B2i32(uint32(c) < 32896) != 0 {
		goto u
	}
	Z = 0
v:
	if Z == 0 {
		goto w
	}
	if 255 < uint32(c) {
		o = c
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	g = d + 1
	h = i
c:
	if x != 0 {
		v = v + 4
		U = x
		d = g
		i = h
		goto l
	}
	p = g
	q = h
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	return
j:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	N = 1
	O = j - L - 16
	P = int32(uint32(O) >> (uint(N) % 32))
	if uint32(r) < uint32(P) {
		goto x
	}
	Q = r
y:
	R = Q + O
	s = Fn9507(m, L, N, R, 17)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	if s == 0 {
		p = k
		q = j
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = s
	S = 16
	T = s + S
	t = T + (k - av) - S
	u = R + T
	goto k
x:
	Q = P
	goto y
e:
	return
m:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[34]))))
	e = 0
	f = aw
	goto b
n:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[35]))))
	e = 0
	f = ax
	goto b
o:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[36]))))
	e = 0
	f = ay
	goto b
f:
	W = 0
	w = b - 57344
	if 1879 < uint32(w) {
		e = W
		f = W
		goto b
	}
	X = 94
	Y = base.I32_div_u_s(w&65535, X)
	e = 1
	f = Y<<8 | (w - Y*X) + 32545
	goto b
g:
	ar = int32(uint32(o)>>8) & 255
	if uint32(ar) < 95 {
		goto z
	}
	as = 177
A:
	aF = int32(uint32(ar+511)>>1) + as
	K = o & 255
	if o&256 != 0 {
		goto B
	}
	at = K + 126
C:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aF)
	g = d + 2
	h = i
	goto c
h:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an)+2)))
	ap = 94
	aq = base.I32_div_u_s(ao, ap)
	o = aq<<8 + (ao-aq*ap+am)&65535
	goto g
D:
	c = 8514
	goto a
i:
	c = f & 65535
	goto a
E:
	if b == 8741 {
		goto D
	}
	goto i
F:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aB)
	g = d + 1
	h = i
	goto c
p:
	if b == 0 {
		goto F
	}
	if b != 165 {
		goto E
	}
	c = 8559
	goto a
s:
	c = 8780
	goto a
r:
	c = 8562
	goto a
q:
	c = 8561
	goto a
t:
	if b != 65340 {
		goto i
	}
	c = 8512
	goto a
u:
	Z = c
	goto v
w:
	y = 84
	z = 0
G:
	A = (y + z) >> 1
	aa = A << 2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+uint32(_consts[37]))))
	if uint32(b) < uint32(ab) {
		goto H
	}
	if uint32(b) <= uint32(ab) {
		goto I
	}
	B = y
	C = A + 1
J:
	if C < B {
		y = B
		z = C
		goto G
	}
	D = 388
	E = 0
K:
	F = (D + E) >> 1
	ac = F << 2
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+uint32(_consts[38]))))
	if uint32(b) < uint32(ad) {
		goto L
	}
	if uint32(b) <= uint32(ad) {
		goto M
	}
	G = D
	H = F + 1
N:
	if H < G {
		D = G
		E = H
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3937(m, b, 2754, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	I = x << 1
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(I) <= uint32(l-n) {
		g = n
		h = l
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	af = 1
	ag = l - ae - 16
	ah = int32(uint32(ag) >> (uint(af) % 32))
	if uint32(I) < uint32(ah) {
		goto O
	}
	ai = I
P:
	aj = ai + ag
	J = Fn9507(m, ae, af, aj, 17)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	if J == 0 {
		p = n
		q = l
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	ak = 16
	al = J + ak
	g = al + (n - aE) - ak
	h = aj + al
	goto c
H:
	B = A
	C = z
	goto J
I:
	am = 11553
	an = aa + 22140400
	goto h
L:
	G = F
	H = E
	goto N
M:
	am = 37665
	an = ac + 22142272
	goto h
O:
	ai = ah
	goto P
z:
	as = 113
	goto A
B:
	at = K - base.B2i32(uint32(K) < 96) + 32
	goto C
}
func Fn3779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, h, n, o, b, A, B, C, D, E, F, G, H, i, I int32
	var J, K, L, p, N, f, q, r, j, O, P, Q, R, s, S, T int32
	var U, V, t, W, X, Y, Z, k, aa, ab, ac, ad, ae, af, ag, ah int32
	var u, g, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, l, au int32
	var av, aw, ax, ay, az, aA, aB, aC, v, d, aD, aE, aF, aG, w, aH int32
	var aI, aJ, x, aK, aL, aM, c, e, aN int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto m
	}
	h = l0 - 66
	n = l0 & -3
	o = l0 + -64
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch b&15 - 1 {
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
	default:
	}
	switch l0 - 14 {
	case 0:
		d = 32
		goto c
	case 1:
		goto s
	default:
	case 13:
		goto t
	}
	if l0 != 92 {
		goto i
	}
	if b != 16 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, 165, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		goto d
	}
	e = -1
e:
	aN = m.G0
	m.G0 = aN + 32
	return e
m:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = c
	goto e
d:
	c = 0
	goto b
g:
	if uint32(l0) <= 127 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto v
	}
	x = -1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aL = m.T0[w].(func(*base.Module, int32, int32) int32)(m, x, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 0 {
		c = x
		goto b
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto d
w:
	if n == 64 {
		goto x
	}
	v = 144
y:
	d = v
	goto c
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))))
	d = aC
	goto c
s:
	d = 0
	goto c
r:
	if base.B2i32(uint32(h) < 9)&int32(base.Ui32(int32(449))>>(uint(h)%32)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	l = -1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l, au)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		c = l
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, 40, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 0 <= aA {
		goto f
	}
	c = l
	goto b
q:
	if int32(1)<<(uint(o)%32)&21 != 0 {
		goto A
	}
	u = 1
B:
	if u == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	g = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		c = g
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, 36, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao < 0 {
		c = g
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
	if 0 <= as {
		goto f
	}
	c = g
	goto b
p:
	if n == 64 {
		goto C
	}
	if base.B2i32(l0 != 40) == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	k = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, k, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		c = k
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 36, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 <= ag {
		goto f
	}
	c = k
	goto b
o:
	switch l0 - 36 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	t = -1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, t, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 <= Y {
		goto f
	}
	c = t
	goto b
n:
	p = b & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	if uint32(l0-33) <= 93 {
		goto G
	}
	s = -1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, s, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 0 <= U {
		goto d
	}
	c = s
	goto b
t:
	d = b + 2
	goto c
i:
	if l0 != 126 {
		goto j
	}
	if b != 16 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, 8254, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 <= G {
		goto d
	}
	e = -1
	goto e
a:
	return 0
j:
	i = l0 - 33
	if 62 < uint32(i) {
		goto k
	}
	if b != 32 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0+65344, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 <= K {
		goto d
	}
	e = -1
	goto e
k:
	if b != 128 {
		goto H
	}
	if 93 < uint32(i) {
		goto g
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = b + 1
	goto c
H:
	if 93 < uint32(i) {
		goto g
	}
	if b == 144 {
		goto I
	}
	goto g
G:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + N*94 - 3135
	if p == 128 {
		goto J
	}
	if 7210 < uint32(f) {
		goto h
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[40]))))
	if r != 0 {
		j = r
		goto l
	}
h:
	j = -1
l:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, j, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 <= Q {
		goto d
	}
	e = -1
	goto e
J:
	if 7807 < uint32(f) {
		goto h
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[41]))))
	if q == 0 {
		goto h
	}
	j = q
	goto l
F:
	d = b + 3
	goto c
E:
	d = b + 1
	goto c
C:
	d = 128
	goto c
D:
	d = b + 1
	goto c
A:
	u = base.B2i32(4 < uint32(o))
	goto B
x:
	v = 128
	goto y
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, l0, aD)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 <= aF {
		goto d
	}
	e = -1
	goto e
v:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0+65216, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 <= aI {
		goto d
	}
	e = -1
	goto e
}
func Fn5917(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if l != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = 0
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[44]))) = uint8(af)
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = uint16(af)
	n = -1
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	ag = 1
	bp = Fn5448(m, bo, ag, ag)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp == -1 {
		c = n
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = Fn9246(m, br)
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
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	bf = l0 + 81998
	bS = Fn5449(m, bR, bf, 1024, b+16)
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
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[43]))) = bk
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if p != 0 {
		goto w
	}
x:
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = uint16(bi)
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
	Fn9443(m, l)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = 0
	goto q
y:
	Fn28045(m, l)
	a = m.M
	goto g
b:
	return 0
r:
	bu = *(*int32)(unsafe.Add(a, uint32(D)+168))
	*(*int32)(unsafe.Add(a, uint32(D)+168)) = bu + 1
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	bw = Fn9249(m, bv, b+16, 4096, b+12)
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
	ao = Fn28014(m, H, an)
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
	bE = Fn28022(m, e)
	a = m.M
	I = Fn28010(m, e, 58, bE+ap)
	a = m.M
	if I == 0 {
		c = n
		goto a
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = am
	u = l0 + 83044
	J = 254
	if (u^e)&3 != 0 {
		goto D
	}
	if e&3 == 0 {
		goto E
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = uint8(aq)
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
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint8(at)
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
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = uint8(aw)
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
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = uint8(az)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = aJ + (e ^ -1)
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
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = uint16(aX)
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
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = uint16(bb)
	c = 1
	goto a
e:
	bL = Fn28022(m, b+16)
	a = m.M
	k = bL - 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if o != 0 {
		goto ac
	}
ad:
	if k <= 0 {
		goto ae
	}
	t = Fn9490(m, k&2147483640+24)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = t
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
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[45]))) = uint16(bQ)
	c = C
	goto a
z:
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))) = bZ + 1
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
	Fn9443(m, o)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = 0
	goto ad
aj:
	Fn28045(m, o)
	a = m.M
	goto h
ae:
	c = 0
	goto a
af:
	base.MemoryCopy(m, be, b+16, k)
	goto ag
u:
	bV = Fn28007(m, bf, 0, 10)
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
	Fn9443(m, p)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42]))) = 0
	goto x
ak:
	Fn28045(m, p)
	a = m.M
	goto i
}
func Fn6629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, cF, c, S, cG, cH, ag, aX, cI, cJ, cK, aY, aZ, a0, a1, cL int32
	var ah, a2, a3, a4, a5, a6, cM, a7, a8, a9, T, U, V, W, cN, cO int32
	var D, ba, cP, X, cQ, bb, ai, cR, cS, cT, aj, cU, cV, cW, cX, bc int32
	var cY, bd, d, cZ, e, be, bf, c0, c1, c2, c3, c4, ak, bg, c5, j int32
	var bh, c6, g, bi, c7, c8, c9, da, db, dc, dd, de, al, am, df, dg int32
	var dh, di, dj, dk, an, ao, bj, dl, bk, dm, dn, do, dp, dq, dr, bl int32
	var bm, r, ds, dt, bn, du, bo, ap, dv, aq, dw, ar, dx, dy, dz, dA int32
	var dB, q, dC, dD, dE, dF, dG, b, dH, dI, bp, as, at, au, av, aw int32
	var dJ, dK, bq, dL, br, bs, dM, bt, dN, bu, ax, ay, bv, bw, dO, bx int32
	var Y, by, dP, bz, bA, bB, bC, h, dQ, dR, dS, dT, bD, dU, bE, bF int32
	var dV, E, F, dW, bG, Z, bH, bI, dX, dY, bJ, dZ, d0, d1, bK, d2 int32
	var d3, aa, bL, az, d4, d5, bM, d6, d7, d8, aA, aB, bN, d9, f, i int32
	var G, ea, bO, s, bP, aC, t, o, bQ, bR, eb, ec, bS, ed, ee, ef int32
	var bT, eg, aD, aE, bU, bV, bW, H, aF, bX, bY, eh, ei, aG, bZ, b0 int32
	var b1, b2, aH, u, I, ej, aI, b3, b4, J, ek, aJ, b5, b6, aK, b7 int32
	var aL, b8, p, b9, K, L, k, v, ca, cb, el, em, cc, en, eo, ep int32
	var cd, eq, l, ab, N, aM, ce, cf, aN, er, cg, O, es, et, eu, ac int32
	var w, ev, ch, ew, ex, ci, ey, cj, n, aO, ez, aP, ck, cl, aQ, ad int32
	var P, x, eA, aR, cm, cn, Q, eB, aS, co, cp, aT, cq, cr, ae, y int32
	var cs, ct, cu, aU, cv, aV, cw, R, af, eC, cx, z, aW, cy, cz, eD int32
	var eE, eF, cA, A, eG, cB, eH, eI, cC, eJ, cD int32
	var B, cE, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	_ = cR
	C = 0
	cF = m.G0
	c = cF - 80
	m.G0 = c
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if 4 <= uint32(S) {
		goto z
	}
	if S == 0 {
		X = C
		goto f
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cH == 1 {
		goto A
	}
	aX = l0 + 48
	cI = Fn9633(m, aX, c+32, c+8, c+4)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto B
	}
C:
	Fn9628(m, c+8)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if S == 1 {
		X = C
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aY == 3 {
		ah = 1
		goto k
	}
	aZ = 2
	if aY != aZ {
		goto D
	}
	ah = 0
k:
	if S != 3 {
		D = 0
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a2 == 3 {
		D = 1
		goto g
	}
	a3 = 2
	if a2 == a3 {
		goto E
	}
	a4 = 3
	a5 = l0 + 80
	a6 = Fn9550(m, a5, a4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if a6 == 2 {
		goto F
	}
	D = base.B2i32(a6 != 0)
g:
	if ah != 0 {
		X = D
		goto f
	}
	ba = 0
	Fn8929(m, ba, 8, 8423508, ba)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	X = D
f:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cQ != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cE
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cE
	cX = *(*int32)(unsafe.Add(a, _consts[56]))
	bc = Fn11258(m, cX, 8938341, 12)
	a = m.M
	if bc != 0 {
		goto H
	}
	bd = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
l:
	d = c + 8
	cZ = m.G0
	e = cZ - 32
	m.G0 = e
	be = *(*int32)(unsafe.Add(a, _consts[57]))
	if be != 0 {
		goto J
	}
	bf = Fn9467(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = bf
	Fn11260(m, bf, 1, 7323, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn11272(m, c2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[57]))
	ak = c4
K:
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bg != 0 {
		goto L
	}
M:
	r = 0
d:
	if r != 0 {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if dt == 25639048 {
		goto O
	}
P:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ap != 0 {
		goto Q
	}
R:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aq != 0 {
		goto S
	}
T:
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if dx&128 != 0 {
		goto U
	}
	dA = Fn9464(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	q = dA
V:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dC
	eK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(q))) = eL
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	dD = Fn11308(m, ar, e+8)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 0 {
		goto m
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if dF&128 != 0 {
		goto W
	}
	Fn9443(m, q)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
m:
	if X == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[57]))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(dH) < 2 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = 24
	as = dI*bp - bp
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = as + at
	eM = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = eO
	if as != 0 {
		goto X
	}
Y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(av))) = eR
	aw = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dJ == aw {
		goto Z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bE = dU << 2
	bF = 0 - bE
	if bF != 0 {
		goto aa
	}
ab:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == dW {
		goto ac
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if d3 == 0 {
		goto ad
	}
	aa = 0
	bL = aw
ae:
	az = aa + E
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(az+16)))
	bM = (d4 | d5) << 2
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(bM+d6)))
	*(*int32)(unsafe.Add(a, uint32(az+12))) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d8+bM))) = aa
	aA = bL + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aB) <= uint32(aA) {
		goto af
	}
	bN = aa + 24
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(az+32))))
	if d9 != 0 {
		aa = bN
		bL = aA
		goto ae
	}
	f = aB
	i = aA
	G = bN + E
ag:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ea == 0 {
		goto ah
	}
	bW = *(*int32)(unsafe.Add(a, _consts[58]))
	if bW == 0 {
		aL = f
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[59]))
	aF = 12
	bX = bW * aF
	bY = bX - aF
	eh = base.I32_div_u_s(bY, aF)
	if eh&1 == 0 {
		goto ai
	}
	b2 = H
	aH = f
aj:
	if uint32(bY) < 12 {
		aL = aH
		goto n
	}
	u = b2
	I = aH
ak:
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	if b == ej {
		goto al
	}
	J = I
am:
	ek = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if b == ek {
		goto an
	}
	aK = J
ao:
	b7 = u + 24
	if b7 != H+bX {
		u = b7
		I = aK
		goto ak
	}
	aL = aK
n:
	b8 = i + 1
	if uint32(f) <= uint32(b8) {
		R = i
		goto h
	}
	p = G
	b9 = f
	K = b8
	L = aL
	k = i
	v = G
ap:
	ca = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if ca != 0 {
		goto aq
	}
	cu = p
	aU = b9
	cv = L
	aV = k
ar:
	cw = K + 1
	if uint32(cw) < uint32(aU) {
		p = cu
		b9 = aU
		K = cw
		L = cv
		k = aV
		v = v + 24
		goto ap
	}
	R = aV
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	af = R
as:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if eC == 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[58]))
	if cx == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[59]))
	aW = 12
	cy = cx * aW
	cz = cy - aW
	eD = base.I32_div_u_s(cz, aW)
	if eD&1 == 0 {
		goto at
	}
	cA = z
au:
	if uint32(cz) < 12 {
		goto b
	}
	A = cA
av:
	eG = *(*int32)(unsafe.Add(a, uint32(A)))
	if eG != b {
		goto o
	}
	cB = A + 4
	eH = *(*int32)(unsafe.Add(a, uint32(cB)))
	if eH != F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = af
o:
	eI = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if eI != b {
		goto p
	}
	cC = A + 16
	eJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if eJ != F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = af
p:
	cD = A + 24
	if cD != cy+z {
		A = cD
		goto av
	}
b:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
q:
	m.G0 = c + 80
	return
E:
	D = 0
	goto g
e:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn9530(m, T, W, cN, U, V)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto q
z:
	Fn9529(m, 0, 3)
	a = m.M
	cG = m.ExcPending
	if cG == 0 {
		T = 1
		U = 0
		V = C
		W = C
		goto e
	}
a:
	return
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 != 0 {
		goto aw
	}
	a8 = 9
ax:
	if a7 != 0 {
		goto ay
	}
	a9 = 13
az:
	T = a8
	U = a9
	V = aX
	W = 1
	goto e
A:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	goto C
D:
	a0 = l0 - -64
	a1 = Fn9550(m, a0, 2)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if a1 != 2 {
		ah = base.B2i32(a1 != 0)
		goto k
	}
	T = 9
	U = 2
	V = a0
	W = aZ
	goto e
F:
	T = 9
	U = a3
	V = a5
	W = a4
	goto e
aw:
	a8 = 11
	goto ax
ay:
	a9 = 0
	goto az
G:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bb == 0 {
		goto aA
	}
	aj = bb
aB:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cU != 1 {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if cV != 5141 {
		goto l
	}
	Fn9538(m, 1, 8653338, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto q
aA:
	ai = 0
	cR = Fn9632(m, c+40, ai, 2, ai, c+8, ai)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = cT
	goto aB
H:
	cY = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cY
	goto I
J:
	ak = be
	goto K
L:
	c5 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	j = c5
	bh = bg * 24
aC:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if c6 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bi == 0 {
		goto aD
	}
aE:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c8 != c9 {
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)+4))
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if da != db {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dc != dd {
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bi != de {
		goto aF
	}
	r = j
	goto d
c:
	bl = 24
	bm = bh - bl
	if bm != 0 {
		j = j + bl
		bh = bm
		goto aC
	}
	goto M
aF:
	dr = Fn9630(m, g, d)
	a = m.M
	if dr == 0 {
		goto c
	}
	r = j
	goto d
aG:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(am)+6)))
	if df&4 == 0 {
		goto r
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(al)+6)))
	if dg&4 == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dh != di {
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dj != dk {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if an == ao {
		goto aH
	}
	bj = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if bj != dl {
		goto c
	}
	bk = 16
	dm = Fn28009(m, an+bk, ao+bk, bj)
	a = m.M
	if dm != 0 {
		goto c
	}
	r = j
	goto d
aD:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if c7 == 0 {
		goto aG
	}
	goto aE
r:
	if al != am {
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dn != do {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dp != dq {
		goto c
	}
	r = j
	goto d
aH:
	r = j
	goto d
N:
	Fn9628(m, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
O:
	bn = Fn9474(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bn, bo, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	goto P
Q:
	dv = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dv + 1
	goto R
S:
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw + 1
	goto T
U:
	dy = Fn9441(m, 20)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	q = dy
	goto V
W:
	Fn28045(m, q)
	a = m.M
	goto m
X:
	base.MemoryCopy(m, at+24, at, as)
	goto Y
Z:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if dK&8 != 0 {
		goto b
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = dL << 2
	bs = bq - br
	if bs != 0 {
		goto aI
	}
aJ:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if dN == bt {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[58]))
	if bu == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[59]))
	ay = 12
	bv = bu * ay
	bw = bv - ay
	dO = base.I32_div_u_s(bw, ay)
	bx = (dO + 1) & 3
	if bx != 0 {
		goto aK
	}
	bC = ax
aL:
	if uint32(bw) < 36 {
		goto b
	}
	h = bC
aM:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == dQ {
		goto aN
	}
aO:
	dR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if b == dR {
		goto aP
	}
aQ:
	dS = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if b == dS {
		goto aR
	}
aS:
	dT = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if b == dT {
		goto aT
	}
aU:
	bD = h + 48
	if bD != bv+ax {
		h = bD
		goto aM
	}
	goto b
aI:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, dM+br, int32(255), bs)
	goto aJ
aK:
	Y = ax
	by = bx * 12
aV:
	dP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b == dP {
		goto aW
	}
aX:
	bz = 12
	bA = Y + bz
	bB = by - bz
	if bB != 0 {
		Y = bA
		by = bB
		goto aV
	}
	bC = bA
	goto aL
aW:
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = 0
	goto aX
aN:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 0
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = 0
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(h+40))) = 0
	goto aU
aa:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, dV+bE, int32(255), bF)
	goto ab
ac:
	bG = 0
	Z = bG
	bH = bG
aY:
	bI = Z + E
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bI+16)))
	bJ = (dX | dY) << 2
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(bJ+dZ)))
	*(*int32)(unsafe.Add(a, uint32(bI+12))) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d1+bJ))) = Z
	bK = bH + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bK) < uint32(d2) {
		Z = Z + 24
		bH = bK
		goto aY
	}
	goto b
af:
	af = aB
	goto as
ad:
	f = F
	i = aw
	G = E
	goto ag
ah:
	bO = i + 1
	if uint32(f) <= uint32(bO) {
		R = i
		goto h
	}
	s = G + 24
	bP = f
	aC = bO
	t = i
	o = G
aZ:
	bQ = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bQ != 0 {
		goto a0
	}
	aD = bP
	aE = t
	bU = o
a1:
	bV = aC + 1
	if uint32(bV) < uint32(aD) {
		s = s + 24
		bP = aD
		aC = bV
		t = aE
		o = bU
		goto aZ
	}
	R = aE
	goto h
a0:
	eS = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(o))) = eS
	bR = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bR
	eb = *(*int32)(unsafe.Add(a, uint32(s+20)))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = (bR | ec) << 2
	ed = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(bS+ed)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ef+bS))) = t * 24
	bT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(bT) <= uint32(t) {
		goto s
	}
	if uint32(aC) < uint32(bT) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
s:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = eg
	aE = t + 1
	bU = o + 24
	goto a1
ai:
	ei = *(*int32)(unsafe.Add(a, uint32(H)))
	if b == ei {
		goto a2
	}
	b1 = f
a3:
	b2 = H + 12
	aH = b1
	goto aj
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(aG) < uint32(f) {
		goto a4
	}
	bZ = f
a5:
	if uint32(i) < uint32(aG) {
		goto a6
	}
	b0 = f
a7:
	b1 = b0
	goto a3
a4:
	bZ = aG
	goto a5
a6:
	b0 = bZ
	goto a7
al:
	aI = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if uint32(aI) < uint32(I) {
		goto a8
	}
	b3 = I
a9:
	if uint32(i) < uint32(aI) {
		goto ba
	}
	b4 = I
bb:
	J = b4
	goto am
a8:
	b3 = aI
	goto a9
ba:
	b4 = b3
	goto bb
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if uint32(aJ) < uint32(J) {
		goto bc
	}
	b5 = J
bd:
	if uint32(i) < uint32(aJ) {
		goto be
	}
	b6 = J
bf:
	aK = b6
	goto ao
bc:
	b5 = aJ
	goto bd
be:
	b6 = b5
	goto bf
aq:
	eT = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(p))) = eT
	cb = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cb
	el = *(*int32)(unsafe.Add(a, uint32(v)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = el
	em = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = (cb | em) << 2
	en = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(cc+en)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ep+cc))) = k * 24
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(cd) <= uint32(k) {
		goto t
	}
	if uint32(K) < uint32(cd) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
t:
	if uint32(K) < uint32(L) {
		goto bg
	}
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	ab = 12
	N = l + ab
	aM = *(*int32)(unsafe.Add(a, _consts[58]))
	ce = aM * ab
	cf = l + ce
	aN = ce - ab
	er = base.I32_div_u_s(aN, ab)
	cg = er & 1
	O = L
bh:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if es == 0 {
		goto u
	}
	if aM == 0 {
		goto bi
	}
	if cg != 0 {
		ac = l
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(l)))
	if et != b {
		ac = N
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eu != O {
		ac = N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	ac = N
i:
	if uint32(aN) < 12 {
		goto u
	}
	w = ac
bj:
	ev = *(*int32)(unsafe.Add(a, uint32(w)))
	if ev != b {
		goto v
	}
	ch = w + 4
	ew = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ew != O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = k
v:
	ex = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ex != b {
		goto w
	}
	ci = w + 16
	ey = *(*int32)(unsafe.Add(a, uint32(ci)))
	if ey != O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = k
w:
	cj = w + 24
	if cj != cf {
		w = cj
		goto bj
	}
u:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aM == 0 {
		goto bk
	}
	aO = O + 1
	if cg != 0 {
		aQ = l
		ad = n
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if ez != b {
		aQ = N
		ad = n
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(aP) < uint32(n) {
		goto bl
	}
	ck = n
bm:
	if uint32(aP) < uint32(aO) {
		goto bn
	}
	cl = ck
bo:
	aQ = N
	ad = cl
x:
	if uint32(aN) < 12 {
		ae = n
		y = ad
		goto j
	}
	P = ad
	x = aQ
bp:
	eA = *(*int32)(unsafe.Add(a, uint32(x)))
	if b == eA {
		goto bq
	}
	Q = P
br:
	eB = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if b == eB {
		goto bs
	}
	aT = Q
bt:
	cq = x + 24
	if cq != cf {
		P = aT
		x = cq
		goto bp
	}
	ae = n
	y = aT
j:
	if uint32(y) <= uint32(K) {
		O = y
		goto bh
	}
	cs = ae
	ct = y
bu:
	cu = p + 24
	aU = cs
	cv = ct
	aV = k + 1
	goto ar
bg:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = eq
	ct = L
	goto bu
bi:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = cr
	y = cr
	goto j
bk:
	ae = n
	y = n
	goto j
bl:
	ck = aP
	goto bm
bn:
	cl = n
	goto bo
bq:
	aR = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(aR) < uint32(P) {
		goto bv
	}
	cm = P
bw:
	if uint32(aR) < uint32(aO) {
		goto bx
	}
	cn = cm
by:
	Q = cn
	goto br
bv:
	cm = aR
	goto bw
bx:
	cn = P
	goto by
bs:
	aS = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if uint32(aS) < uint32(Q) {
		goto bz
	}
	co = Q
bA:
	if uint32(aS) < uint32(aO) {
		goto bB
	}
	cp = co
bC:
	aT = cp
	goto bt
bz:
	co = aS
	goto bA
bB:
	cp = Q
	goto bC
at:
	eE = *(*int32)(unsafe.Add(a, uint32(z)))
	if eE != b {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eF != F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = af
y:
	cA = z + 12
	goto au
}
func Fn7091(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, aw, bc, bd, be, bf, ax, bg, bh, ay, bi, bj, bk, bl, bm int32
	var c, E, u, bn, bo, F, G, bp, az, bq, H, I, br, aA, J, i int32
	var j, bs, aB, bt, K, L, bu, aC, aD, bv, N, O, bw, aE, n, bx int32
	var P, by, bz, aF, v, aG, w, x, o, bA, aH, bB, Q, R, bC, aI int32
	var bD, S, T, bE, aJ, C, aK, p, U, y, bF, bG, aL, bH, bI, bJ int32
	var D, bK, V, aM, bL, bM, bN, W, bO, X, bP, Y, bQ, bR, bS, Z int32
	var aN, bT, bU, bV, aa, bW, ab, bX, ac, bY, bZ, b0, ad, aO, b1, b2 int32
	var aP, e, q, b3, aQ, b4, ae, af, b5, aR, b6, ag, ah, b7, aS, h int32
	var aT, b8, b9, ai, aj, ca, aU, ak, al, cb, aV, r, cc, k, l, cd int32
	var aW, ce, am, an, cf, aX, aY, cg, ao, ap, ch, aZ, s, ci, aq, cj int32
	var ck, a0, z, a1, ar, a2, as, cl, at, cm, cn, a3, co, a4, a5, a6 int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, au, av, cA, f, g int32
	var cB, cC, cD, A, cE, cF, B, cG, a7, a8, a9, ba, cH, cI, cJ, t int32
	var cK, bb int32
	_, _, _, _, _, _ = bg, bx, bQ, bY, ci, cm
	d = m.G0
	b = d + -64
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bc != 0 {
		goto s
	}
	be = Fn8040(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	ax = 2
	bg = Fn11745(m, d+-48, ax, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bj = 14968
	*(*uint16)(unsafe.Add(a, uint32(ay+bi)+16)) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = 2
	bl = *(*int32)(unsafe.Add(a, uint32(aw-40)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	Fn8035(m, d+-48, d+-32, d+-40)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = aw + -64
	E = d + -36
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bn&4 != 0 {
		goto t
	}
	if u != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j = *(*int32)(unsafe.Add(a, uint32(d+-36)))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = bs & 4
	if aB == 0 {
		goto v
	}
	aD = 3
	if uint32(i) <= uint32(j) {
		v = aD
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = j
	O = bv + j<<4 + 8
w:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bw != 0 {
		n = N
		goto h
	}
	aE = N + 1
	if i != aE {
		N = aE
		O = O + 16
		goto w
	}
	v = aD
e:
	aG = v
x:
	if aG != 3 {
		goto l
	}
y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar != 0 {
		goto z
	}
	at = ax
A:
	cm = Fn11745(m, d+-48, at, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	co = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = a3
	a5 = co
	a6 = at
B:
	cp = 14957
	*(*uint16)(unsafe.Add(a, uint32(a4+a5)+16)) = uint16(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = a6
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cs = Fn11544(m, cr)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn11286(m, cs)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	Fn8035(m, d+-48, d+-16, d+-40)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn11805(m, d+-16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8042(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if au != 0 {
		goto C
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	t = cJ
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	cK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cK&64 != 0 {
		goto D
	}
	bb = 262
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bb
m:
	m.G0 = b - -64
	return
s:
	Fn9528(m)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		goto m
	}
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(E))) = J
	goto k
n:
	J = u
	goto i
u:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = 0
	I = bq + 8
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if br != 0 {
		J = H
		goto i
	}
	aA = H + 1
	if u != aA {
		H = aA
		I = I + 24
		goto F
	}
	goto n
G:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = 0
	G = bo + 8
H:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bp != 0 {
		J = F
		goto i
	}
	az = F + 1
	if u != az {
		F = az
		G = G + 16
		goto H
	}
	goto n
t:
	if u != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto k
h:
	bx = base.B2i32(uint32(i) <= uint32(n))
	if uint32(i) <= uint32(n) {
		goto I
	}
	P = 2
J:
	if aB != 0 {
		v = P
		goto e
	}
	if uint32(i) <= uint32(n) {
		v = P
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(by+n*24)+20))
	if bz != 0 {
		goto K
	}
	aF = 2
L:
	v = aF
	goto e
v:
	if uint32(i) <= uint32(j) {
		n = j
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = j
	L = bt + j*24 + 8
M:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bu != 0 {
		n = K
		goto h
	}
	aC = K + 1
	if i != aC {
		K = aC
		L = L + 24
		goto M
	}
	aG = 3
	goto x
I:
	P = 3
	goto J
K:
	aF = 1
	goto L
l:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(d+-36)))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = bA & 4
	if aH != 0 {
		goto N
	}
	if uint32(x) <= uint32(o) {
		p = w
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = o
	T = bD + o*24 + 8
O:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bE != 0 {
		C = S
		goto o
	}
	aJ = S + 1
	if x != aJ {
		S = aJ
		T = T + 24
		goto O
	}
	p = w
b:
	U = p
P:
	if U == 0 {
		goto Q
	}
	D = *(*int32)(unsafe.Add(a, uint32(U)))
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK
	V = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if aM&65280 != 0 {
		goto R
	}
S:
	Fn8035(m, d+-48, d+-16, d+-40)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W == 0 {
		goto T
	}
	bO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = bO + 1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(X) < uint32(bP) {
		Z = X
		aN = W
		goto U
	}
	Y = X
V:
	bQ = Fn11745(m, d+-48, Y, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = Y
	aN = bS
U:
	bT = 44
	*(*uint8)(unsafe.Add(a, uint32(Z+aN+15))) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = Z
	Fn8035(m, d+-48, b, d+-40)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa == 0 {
		goto W
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = bW + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ab) < uint32(bX) {
		ad = ab
		aO = aa
		goto X
	}
	ac = ab
Y:
	bY = Fn11745(m, d+-48, ac, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = ac
	aO = b0
X:
	b1 = 59
	*(*uint8)(unsafe.Add(a, uint32(ad+aO+15))) = uint8(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = ad
	aP = d + -36
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(aP)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = b3 & 4
	if aQ != 0 {
		goto Z
	}
	if uint32(e) <= uint32(q) {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = q
	ah = b6 + q*24 + 8
aa:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if b7 != 0 {
		h = ag
		goto p
	}
	aS = ag + 1
	if e != aS {
		ag = aS
		ah = ah + 24
		goto aa
	}
c:
	Fn11805(m, b)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = *(*int32)(unsafe.Add(a, uint32(d+-36)))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = cd & 4
	if aW == 0 {
		goto ab
	}
	aY = 3
	if uint32(k) <= uint32(l) {
		z = aY
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = l
	ap = cg + l<<4 + 8
ac:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ch != 0 {
		s = ao
		goto j
	}
	aZ = ao + 1
	if k != aZ {
		ao = aZ
		ap = ap + 16
		goto ac
	}
	z = aY
g:
	a1 = z
ad:
	if a1 != 3 {
		goto l
	}
	goto y
o:
	if uint32(x) <= uint32(C) {
		p = w
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aH != 0 {
		goto ae
	}
	p = aK + C*24
	goto b
N:
	if uint32(x) <= uint32(o) {
		p = w
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = o
	R = bB + o<<4 + 8
af:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bC != 0 {
		C = Q
		goto o
	}
	aI = Q + 1
	if x != aI {
		Q = aI
		R = R + 16
		goto af
	}
	p = w
	goto b
ae:
	U = aK + C<<4
	goto P
Q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8042(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto m
ag:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bF&64 != 0 {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	aL = bG - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto q
	}
	Fn9443(m, y)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto ah
R:
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bM + 1
	goto S
T:
	Y = 1
	goto V
W:
	ac = 1
	goto Y
p:
	if uint32(e) <= uint32(h) {
		goto c
	}
	aT = e - 1
	if aQ != 0 {
		goto ai
	}
	if h == aT {
		r = e
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = b9 + h*24 + 32
	al = h + 1
aj:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cb == 0 {
		goto ak
	}
	r = al
d:
	*(*int32)(unsafe.Add(a, uint32(aP))) = r
	goto c
Z:
	if uint32(e) <= uint32(q) {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = q
	af = b4 + q<<4 + 8
al:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if b5 != 0 {
		h = ae
		goto p
	}
	aR = ae + 1
	if e != aR {
		ae = aR
		af = af + 16
		goto al
	}
	goto c
am:
	ai = b8 + h<<4 + 24
	aj = h + 1
an:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if ca == 0 {
		goto ao
	}
	r = aj
	goto d
ai:
	if h == aT {
		r = e
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto am
ao:
	aU = aj + 1
	if aU != e {
		ai = ai + 16
		aj = aU
		goto an
	}
	r = e
	goto d
ak:
	aV = al + 1
	if aV != e {
		ak = ak + 24
		al = aV
		goto aj
	}
	r = e
	goto d
j:
	ci = base.B2i32(uint32(k) <= uint32(s))
	if uint32(k) <= uint32(s) {
		goto ap
	}
	aq = 2
aq:
	if aW != 0 {
		z = aq
		goto g
	}
	if uint32(k) <= uint32(s) {
		z = aq
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+s*24)+20))
	if ck != 0 {
		goto ar
	}
	a0 = 2
as:
	z = a0
	goto g
ab:
	if uint32(k) <= uint32(l) {
		s = l
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = l
	an = ce + l*24 + 8
at:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cf != 0 {
		s = am
		goto j
	}
	aX = am + 1
	if k != aX {
		am = aX
		an = an + 24
		goto at
	}
	a1 = 3
	goto ad
ap:
	aq = 3
	goto aq
ar:
	a0 = 1
	goto as
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = a2 + 2
	cl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(as) < uint32(cl) {
		a4 = ar
		a5 = a2
		a6 = as
		goto B
	}
	at = as
	goto A
C:
	av = 0
	cA = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*uint8)(unsafe.Add(a, uint32(au+cA)+16)) = uint8(av)
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f == av {
		t = av
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cB) <= uint32(g) {
		goto au
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cC&64 != 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD != 1 {
		goto r
	}
	A = Fn9495(m, f, 1, g, 24)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	cF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cF & -513
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	t = A
	goto f
au:
	t = f
	goto f
r:
	B = Fn9490(m, g&-8+24)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(g) < uint32(a7) {
		goto av
	}
	a8 = a7
aw:
	a9 = a8 + 1
	if a9 != 0 {
		goto ax
	}
ay:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cH&64 == 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	t = B
	goto f
av:
	a8 = g
	goto aw
ax:
	ba = 16
	base.MemoryCopy(m, B+ba, f+ba, a9)
	goto ay
az:
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cI - 1
	goto aA
D:
	bb = 6
	goto E
}
func Fn8313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, c, O, P, Q, R, b, S, T, u, v, l, U, V, w, W int32
	var n, X, Y, x, Z, e, f, aa, y, ab, g, ac, z, A, ad, o int32
	var ae, af, r, ag, ah, s, ai, aj, t, ak, al, B, am, C, an, ao int32
	var ap, aq, ar, D, as, at, p, au, av, E, aw, h, i, ax, F, ay int32
	var d, az, q, aA, j, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, G, aS, aT, aU, aV, H, aW, I, J, K int32
	var k, aX, aY, L, aZ, a0 int32
	_ = aO
	N = m.G0
	c = N - 32
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	if O != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[61]))
	if P != 0 {
		goto c
	}
	Q = Fn28022(m, l1)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn8311(m, l1, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if T == 1 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if W == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	n = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if n == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(x) <= uint32(n) {
		goto p
	}
	e = x - n
	f = Fn9490(m, e&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	y = f + 16
	if e != 0 {
		goto q
	}
r:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e+y))) = uint8(ab)
	g = f
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac&64 != 0 {
		goto s
	}
	z = 262
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A)+6)))
	if ad&4 == 0 {
		s = A
		goto h
	}
	o = Fn9474(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	base.MemoryCopy(m, o, af, int32(156))
	r = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ag&64 != 0 {
		s = o
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
	s = o
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = 0
	Fn10039(m, s, ai, aj, t, 2, c, t, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if al == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	C = am - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9443(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if ap == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, _consts[60]))
	if aq != 0 {
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if ar == 1 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if p == 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(E) <= uint32(p) {
		goto w
	}
	h = E - p
	i = Fn9490(m, h&-8+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	F = i + 16
	if h != 0 {
		goto x
	}
y:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(h+F))) = uint8(ay)
	d = i
f:
	Fn8312(m, l0, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if aA == 7 {
		goto z
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(aT)
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aU&64 != 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	H = aV - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto j
	}
	Fn9443(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if 255 < J {
		goto g
	}
	K = I + J<<2 - 4
	k = *(*int32)(unsafe.Add(a, uint32(K)))
	if k == 0 {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aX&64 != 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	L = aY - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto k
	}
	Fn9443(m, k)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = a0 - 1
c:
	m.G0 = c + 32
	return
a:
	return
m:
	u = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v != 0 {
		goto A
	}
B:
	goto n
A:
	l = u
C:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[62]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(V)
	w = l + 1
	if uint32(w) < uint32(u+v) {
		l = w
		goto C
	}
	goto B
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 != 0 {
		g = b
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
	g = b
	goto e
p:
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	g = Z
	goto e
q:
	base.MemoryCopy(m, y, b+n+16, e)
	goto r
s:
	z = 6
	goto t
u:
	D = Fn8314(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	Fn9582(m, D, 8815075, 4, 8788330)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
v:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if au&64 != 0 {
		d = b
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	d = b
	goto f
w:
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	d = aw
	goto f
x:
	base.MemoryCopy(m, F, b+p+16, h)
	goto y
z:
	j = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aB) < 2 {
		goto l
	}
	aC = Fn11286(m, j)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aC
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aE&64 != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aF - 1
l:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aH = Fn11261(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	Fn9581(m, c, 8767714, 3, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn9582(m, c, 8815075, 4, 8799028)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn9577(m, c, 8714586, 5, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aO = Fn11308(m, aN, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, ar, b, F, as, G, at, H, au, I, J, K, L, av, i, c int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, N, aH, e, O, P int32
	var n, aI, aJ, aK, d, Q, R, S, aL, s, T, U, k, V, t, aM int32
	var aN, aO, u, W, aP, v, aQ, w, X, o, aR, aS, aT, aU, aV, aW int32
	var Y, l, f, aX, Z, aY, aZ, a0, a1, a2, a3, aa, a4, a5, a6, a7 int32
	var ab, a8, a9, g, ba, ac, bb, bc, bd, be, bf, ad, bg, bh, bi, bj int32
	var bk, bl, x, ae, af, p, bm, y, z, j, ag, A, ah, B, ai, C int32
	var aj, ak, al, D, bn, am, E, an, ao, q, bo, h, bp, bq, br, bs int32
	var bt, bu, ap, bv, bw, aq, bx int32
	_, _, _, _, _ = aV, bd, bg, bq, bs
	r = 0
	ar = m.G0
	b = ar - 48
	m.G0 = b
	F = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as != F {
		goto m
	}
	H = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == 8 {
		goto n
	}
	I = H
	J = 9
	K = 18
	L = 1
o:
	Fn9530(m, J, L, 0, K, I)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
n:
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	c = Fn11596(m, b+24, 5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	if ay != 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if c != az {
		goto f
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA&32 != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = Fn11351(m, c, base.B2i32(aB != 23223184))
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
h:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bv&64 != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto c
	}
	Fn11322(m, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
m:
	G = 1
	Fn9529(m, G, G)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		I = r
		J = F
		K = r
		L = 0
		goto o
	}
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto c
f:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = Fn11264(m, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = aH
	O = 0
	P = N
	n = r
q:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aI&4 != 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = aJ
	Q = aK
	R = n
	S = e + 24
s:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aL == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 12 {
		goto t
	}
	k = e
	V = s
	t = base.B2i32(s != 13)
u:
	if d != 0 {
		goto v
	}
	u = V
w:
	if u&255 == 10 {
		goto x
	}
	w = k
	X = u
y:
	if X&255 != 13 {
		g = w
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(w)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if aR&2 != 0 {
		goto z
	}
A:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = Fn9858(m, aU, b+44, b+40, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = Fn28022(m, Y)
	a = m.M
	f = Fn9490(m, l&-8+24)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	Z = f + 16
	if l != 0 {
		goto B
	}
C:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l+Z))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a0 = Fn9659(m, aZ, i, f, 1, b+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a2&64 != 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto j
	}
	Fn9443(m, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a5 == 0 {
		g = a0
		goto i
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a6&64 != 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto k
	}
	Fn11322(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
k:
	Fn11805(m, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto c
r:
	d = O
	Q = n
	R = n + 1
	S = e + 16
	goto s
d:
	ap = P - 1
	if ap != 0 {
		e = S
		O = d
		P = ap
		n = R
		goto q
	}
	goto h
t:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if U != 0 {
		k = T
		V = U
		t = 0
		goto u
	}
	goto d
v:
	aM = Fn11553(m, i, d, t)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	u = aO
	goto w
i:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ba != 0 {
		goto D
	}
E:
	if d == 0 {
		goto F
	}
	if t != 0 {
		goto G
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ad != 0 {
		x = ad
		goto l
	}
	bg = Fn9858(m, d, b+40, b+44, b+4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11299(m, bi, bj, bk, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
g:
	Fn11805(m, b+8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto d
x:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if aP == 1 {
		goto H
	}
	v = k
I:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	w = v
	X = aQ
	goto y
H:
	v = W + 8
	goto I
z:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto d
	}
	goto A
B:
	base.MemoryCopy(m, Z, Y, l)
	goto C
D:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bb + 1
	goto E
F:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = Fn11304(m, bc, Q, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto g
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = base.I32_extend8_s(x)
	if 57 < af {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af <= 47 {
		goto J
	}
K:
	y = d + 16
	z = b + 44
	j = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = base.B2i32(ag == 45)
	ah = y + A
	B = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		h = j
		goto b
	}
	ai = p - A
	if 10 < ai {
		h = j
		goto b
	}
	if base.B2i32(ai == 10)&base.B2i32(51 <= B) != 0 {
		h = j
		goto b
	}
	C = B - 48
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	if ag == 45 {
		goto L
	}
	aj = 1
M:
	if p != aj {
		goto N
	}
	q = C
O:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bo == 45 {
		goto P
	}
	if q < 0 {
		h = j
		goto b
	}
Q:
	h = 1
b:
	if h == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = Fn11307(m, ae, bp, g)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto g
G:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	x = bf
	goto l
e:
	bs = Fn11292(m, ae, d, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
J:
	if x&255 != 45 {
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((bm-58)&255) < 246 {
		goto e
	}
	goto K
L:
	aj = 2
	goto M
N:
	ak = A ^ -1 + p
	al = C
	D = ah + 1
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	am = (bn - 48) & 255
	if 9 < uint32(am) {
		h = j
		goto b
	}
	E = al*10 + am
	*(*int32)(unsafe.Add(a, uint32(z))) = E
	an = 1
	ao = ak - an
	if ao != 0 {
		ak = ao
		al = E
		D = D + an
		goto R
	}
	q = E
	goto O
P:
	if q-1 < 0 {
		h = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0 - q
	goto Q
}
func Fn9940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, d, B, ag, o, C, ah, D, ai, E, p, e, q, r, aj int32
	var ak, al, F, am, an, ao, ap, aq, ar, G, as, f, k, at, s, au int32
	var av, H, aw, I, c, J, K, L, N, ax, O, g, h, t, P, Q int32
	var R, u, ay, S, az, aA, aB, T, U, aC, aD, l, aE, aF, aG, v int32
	var w, V, W, i, j, x, X, Y, Z, y, aH, aa, aI, aJ, aK, ab int32
	var ac, aL, aM, n, aN, aO, aP, z, A, ad, ae, aQ, aR int32
	var aS, aT int64
	_, _ = aq, aQ
	af = m.G0
	b = af - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	B = *(*int32)(unsafe.Add(a, _consts[63]))
	if B != 0 {
		goto g
	}
	D = -1
h:
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
	if d == 0 {
		goto i
	}
	E = 0
	p = E
	e = b
	q = E
	r = l1 + 12
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(p) < uint32(aj) {
		goto k
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aq = Fn9666(m, e+8, ap+q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
l:
	G = p + 1
	if d != G {
		p = G
		e = e + 24
		q = q + 20
		r = r + 4
		goto j
	}
i:
	f = *(*int32)(unsafe.Add(a, _consts[65]))
	k = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = k + 1
	at = d - 52
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(k) < uint32(s) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = s << 2
	av = *(*int32)(unsafe.Add(a, uint32(f)+68))
	H = Fn9491(m, av, s*112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = H
	I = H
n:
	c = I + k*28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+25)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(at)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	if l0 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	if d == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(O)
	if O == 1 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = aA
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	if d == 1 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(W)
	if W == 1 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = aJ
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	if uint32(d) < 3 {
		goto b
	}
	ae = 0
	aQ = Fn9866(m, ae, 137, b+48, ae)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return k
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = 0
u:
	C = o + 4
	ah = *(*int32)(unsafe.Add(a, uint32(o+B)))
	if ah != ag {
		o = C
		goto u
	}
	D = (C - 4) >> 2
	goto h
v:
	Fn9882(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto v
k:
	ak = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(b) <= uint32(ak) {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, _consts[68]))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn9910(m, e, F)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn9911(m, al, e, F)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto l
	}
a:
	return 0
m:
	au = *(*int32)(unsafe.Add(a, uint32(f)+68))
	I = au
	goto n
o:
	K = *(*int32)(unsafe.Add(a, _consts[65]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+44))
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = L + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(N)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	goto p
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aC != 6 {
		v = U
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[69]))
	l = m.T0[aD].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aF&64 == 0 {
		v = l
		goto d
	}
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aG)
	v = l
d:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+12))
	w = T + h<<4
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	V = h
	goto r
x:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+124))
	T = aB
	goto c
q:
	g = *(*int32)(unsafe.Add(a, _consts[65]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+116))
	*(*int32)(unsafe.Add(a, uint32(g)+116)) = h + 1
	t = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(h) < uint32(t) {
		goto x
	}
	P = t
	Q = t << 4
y:
	R = Q + 256
	u = P + 16
	if uint32(u) <= uint32(h) {
		P = u
		Q = R
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = u
	ay = *(*int32)(unsafe.Add(a, uint32(g)+124))
	S = Fn9491(m, ay, R)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = S
	T = S
	goto c
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aL != 6 {
		z = ac
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, _consts[69]))
	n = m.T0[aM].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aO&64 == 0 {
		z = n
		goto f
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(aP)
	z = n
f:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+36))
	A = ab + j<<4
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	ad = j
	goto t
z:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+124))
	ab = aK
	goto e
s:
	i = *(*int32)(unsafe.Add(a, _consts[65]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+116))
	*(*int32)(unsafe.Add(a, uint32(i)+116)) = j + 1
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(j) < uint32(x) {
		goto z
	}
	X = x
	Y = x << 4
A:
	Z = Y + 256
	y = X + 16
	if uint32(y) <= uint32(j) {
		X = y
		Y = Z
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = y
	aH = *(*int32)(unsafe.Add(a, uint32(i)+124))
	aa = Fn9491(m, aH, Z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = aa
	ab = aa
	goto e
}
func Fn10043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, an, ao, ap, aq, r, ar, I, g, s, t, as, J, i, at, K int32
	var L, au, u, v, w, av, aw, N, O, ax, ay, az, b, P, Q, aA int32
	var aB, x, y, aC, R, z, S, l, n, aD, T, aE, aF, U, A, V int32
	var B, o, f, aG, aH, W, aI, C, D, X, Y, aJ, E, aK, aL, Z int32
	var aM, aN, aO, aP, F, aQ, aR, aa, aS, e, aT, aU, aV, ab, aW, aX int32
	var ac, G, H, ad, aY, ae, af, ag, ah, aZ, a0, ai, a1, a2, a3, a4 int32
	var a5, a6, a7, j, k, a8, aj, a9, ba, bb, h, bc, bd, p, be, bf int32
	var bg, ak, bh, bi, bj, bk, bl, al, bm, bn, bo, bp, am, bq, c, d int32
	var br int32
	var bs int64
	_, _, _ = aA, bc, bi
	q = 0
	an = m.G0
	m.G0 = an - 32
	ao = m.G0
	if ao < q {
		goto o
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap&32 == 0 {
		g = q
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, _consts[71]))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aq) <= uint32(int32(uint32(r-1)>>2)) {
		g = q
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, _consts[72]))
	I = *(*int32)(unsafe.Add(a, uint32(ar+r)))
	if I != 0 {
		c = I
		goto a
	}
	g = r
g:
	if l1 != 0 {
		b = l1
		goto h
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == s {
		c = s
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if as == 92 {
		goto p
	}
	ay = Fn11712(m, l0, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	b = ay
h:
	P = *(*int32)(unsafe.Add(a, _consts[73]))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto q
	}
	x = Q
r:
	y = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y+(aC|x)<<2)))
	if R == -1 {
		goto s
	}
	z = R + y
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S == b {
		B = z
		goto i
	}
	l = z
	n = S
t:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aD != x {
		goto d
	}
	if n == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != aE {
		goto d
	}
	aF = Fn28009(m, n+16, b+16, T)
	a = m.M
	if aF == 0 {
		B = l
		goto i
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U == -1 {
		goto u
	}
	A = U + y
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V != b {
		l = A
		n = V
		goto t
	}
	B = A
i:
	o = B
j:
	if o != 0 {
		goto v
	}
	if l2&128 == 0 {
		goto w
	}
x:
	F = 0
	if l1 != 0 {
		c = F
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aQ&64 != 0 {
		c = F
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = aR - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		c = F
		goto a
	}
	Fn9443(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	d = 0
c:
	br = m.G0
	m.G0 = br + 32
	return d
o:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = c
	goto c
p:
	if t == 1 {
		c = s
		goto a
	}
	J = t - 1
	i = Fn9490(m, J&-8+24)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	K = i + 16
	L = l0 + 17
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = au - 1
	if u != 0 {
		goto y
	}
z:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(K+u))) = uint8(ax)
	b = i
	goto h
b:
	return 0
y:
	v = L
	w = K
A:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aw)
	N = 1
	O = v + N
	if uint32(O) < uint32(L+u) {
		v = O
		w = w + N
		goto A
	}
	goto z
q:
	aA = Fn11774(m, b)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aB
	goto r
s:
	o = 0
	goto j
u:
	o = 0
	goto j
v:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 != 0 {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aG&64 != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	W = aH - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if C&8 == 0 {
		goto B
	}
	if g == 0 {
		goto C
	}
	if C&128 != 0 {
		goto k
	}
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aN&1 == 0 {
		goto k
	}
	d = f
	goto c
B:
	if l2&1024 == 0 {
		goto D
	}
E:
	X = *(*int32)(unsafe.Add(a, _consts[76]))
	if X != 0 {
		goto F
	}
	Y = Fn9467(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = Y
	E = 0
	Fn11260(m, Y, E, E, E)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[76]))
	Z = aL
G:
	Fn11303(m, Z, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	d = f
	goto c
D:
	D = 0
	if l2&2048 == D {
		c = D
		goto a
	}
	if C&1048576 == 0 {
		c = D
		goto a
	}
	goto E
F:
	Z = X
	goto G
C:
	d = f
	goto c
k:
	aO = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(aO+g))) = f
	d = f
	goto c
H:
	e = 0
	aT = *(*int32)(unsafe.Add(a, _consts[77]))
	if aT == e {
		goto I
	}
	if l1 == 0 {
		goto J
	}
	a2 = Fn11305(m, 25638416, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 != 0 {
		goto l
	}
	d = 0
	goto c
w:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aP == 0 {
		goto H
	}
	goto x
I:
	if l1 != 0 {
		c = e
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aU&64 != 0 {
		c = e
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = aV - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		c = e
		goto a
	}
	Fn9443(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	d = 0
	goto c
K:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bo&64 != 0 {
		c = e
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	am = bp - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		c = e
		goto a
	}
	Fn9443(m, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	d = 0
	goto c
l:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a6 == 92 {
		goto L
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ba&64 == 0 {
		goto M
	}
N:
	h = l0
O:
	bc = 25639324
	bs = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, _consts[78])) = -4294967296
	bd = *(*int32)(unsafe.Add(a, _consts[77]))
	p = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, h, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = bs
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bf&64 != 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = bg - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto m
	}
	Fn9443(m, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
m:
	bi = Fn11316(m, 25638416, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if l1 != 0 {
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bk&64 != 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	al = bl - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
f:
	if p == 0 {
		goto P
	}
	if g == 0 {
		c = p
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(bn+g))) = p
	c = p
	goto a
n:
	a4 = Fn11305(m, 25638416, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 == 0 {
		goto K
	}
	goto l
J:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aX&32 != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ac == 0 {
		goto Q
	}
	G = l0 + 16
	H = ac - 1
R:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>3)&28)+uint32(_consts[79])))
	ae = int32(1) << (uint(ad) % 32) & aY
	af = 0
	if ae == af {
		goto S
	}
	ag = 1
	if H != 0 {
		G = G + ag
		H = H - ag
		goto R
	}
S:
	ah = base.B2i32(ae != af)
T:
	if ah != 0 {
		goto n
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aZ&64 != 0 {
		c = e
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		c = e
		goto a
	}
	Fn9443(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	d = 0
	goto c
Q:
	ah = 1
	goto T
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = a7 - 1
	k = Fn9490(m, j&-8+24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aj = k + 16
	if j != 0 {
		goto U
	}
V:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+aj))) = uint8(a9)
	h = k
	goto O
U:
	base.MemoryCopy(m, aj, l0+17, j)
	goto V
M:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb + 1
	goto N
P:
	d = 0
	goto c
}
func Fn10109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = Fn10073(m, af, c, ah)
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
	al = Fn10064(m, w, r, l2, 0)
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
	aT = *(*int32)(unsafe.Add(a, _consts[60]))
	if aT != 0 {
		goto f
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	n = Fn9856(m, b+32)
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
		T = 8710982
	}
F:
	e = T
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = Fn9858(m, a0, b+44, b+40, 0)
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
	Fn11880(m, 9036616, b)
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
	Fn9443(m, n)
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
	aq = Fn10065(m, ap, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto J
	}
	Fn11805(m, c+16)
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
	ac = Fn10073(m, Z, c+8, ab)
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
	k = Fn9856(m, h+-16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ba
	l = Fn9856(m, h+-24)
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
		J = 8710982
	}
ad:
	d = J
c:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aB = Fn9858(m, aA, h+-4, h+-8, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = Fn9858(m, aG, h+-4, h+-8, 0)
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
	Fn11880(m, 9036770, g)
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
	Fn9443(m, k)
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
	Fn9443(m, l)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	m.G0 = g - -64
	Fn11805(m, c+16)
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
	J = 8705109
	goto ad
X:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	d = 8493992
	goto c
ab:
	d = 8896023
	goto c
aa:
	d = 8891287
	goto c
U:
	d = 8414685
	goto c
Z:
	d = 8839066
	goto c
Y:
	d = 8839331
	goto c
W:
	d = 8869551
	goto c
T:
	d = 8758555
	goto c
S:
	d = 8494133
	goto c
R:
	d = 8459864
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
	Fn28045(m, k)
	a = m.M
	goto h
af:
	Fn28045(m, l)
	a = m.M
	goto i
p:
	Fn10074(m, l0, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto k
s:
	T = 8705109
	goto F
z:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	e = 8493992
	goto b
D:
	e = 8896023
	goto b
C:
	e = 8891287
	goto b
w:
	e = 8414685
	goto b
B:
	e = 8839066
	goto b
A:
	e = 8839331
	goto b
y:
	e = 8869551
	goto b
v:
	e = 8758555
	goto b
u:
	e = 8494133
	goto b
t:
	e = 8459864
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
	Fn28045(m, n)
	a = m.M
	goto f
}
func Fn10119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, q, g, e, k, R, S, T, f, U, V, W, X, Y int32
	var Z, b, r, l, s, t, u, h, i, v, w, aa, x, y, z, A int32
	var B, C, D, c, d, E, F, ab, G, H, ac, I, J, ad, K, L int32
	var ae, N, O, P, j, af, ag int32
	var Q, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	_, _ = S, W
	n = *(*int32)(unsafe.Add(a, _consts[80]))
	o = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	p = o - l0 + l2<<4
	q = p & -16
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(g-16) <= uint32(q) {
		goto f
	}
	e = g
g:
	if e == 16384 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, _consts[85]))
	if f == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U-f != e {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, _consts[85])) = V
	W = 25639496
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = X - 1
	b = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[80])) = b
	r = b + e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, _consts[84])) = r
	*(*int32)(unsafe.Add(a, _consts[81])) = q + l
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = base.I32_wrap_i64(Q) | 262144
	if l1 == 0 {
		goto c
	}
	s = b - -64
	t = l0 + 48
	u = l1 & 3
	if u == 0 {
		goto i
	}
	h = s
	i = t
	v = u
j:
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	w = 8
	aa = *(*int32)(unsafe.Add(a, uint32(i+w)))
	*(*int32)(unsafe.Add(a, uint32(h+w))) = aa
	*(*int64)(unsafe.Add(a, uint32(h))) = am
	x = 16
	y = h + x
	z = i + x
	A = v - 1
	if A != 0 {
		h = y
		i = z
		v = A
		goto j
	}
	B = y
	C = z
	D = l1 & -4
k:
	if uint32(l1) < 4 {
		goto c
	}
	c = B
	d = C
	E = D
l:
	an = *(*int64)(unsafe.Add(a, uint32(d)))
	F = 8
	ab = *(*int32)(unsafe.Add(a, uint32(d+F)))
	*(*int32)(unsafe.Add(a, uint32(c+F))) = ab
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	G = 16
	ao = *(*int64)(unsafe.Add(a, uint32(d+G)))
	H = 24
	ac = *(*int32)(unsafe.Add(a, uint32(d+H)))
	*(*int32)(unsafe.Add(a, uint32(c+H))) = ac
	*(*int64)(unsafe.Add(a, uint32(c+G))) = ao
	I = 32
	ap = *(*int64)(unsafe.Add(a, uint32(d+I)))
	J = 40
	ad = *(*int32)(unsafe.Add(a, uint32(d+J)))
	*(*int32)(unsafe.Add(a, uint32(c+J))) = ad
	*(*int64)(unsafe.Add(a, uint32(c+I))) = ap
	K = 48
	aq = *(*int64)(unsafe.Add(a, uint32(d+K)))
	L = 56
	ae = *(*int32)(unsafe.Add(a, uint32(d+L)))
	*(*int32)(unsafe.Add(a, uint32(c+L))) = ae
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aq
	N = -64
	O = E - 4
	if O != 0 {
		c = c - N
		d = d - N
		E = O
		goto l
	}
c:
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = l0
	if j+16 == l0 {
		goto m
	}
d:
	return l
f:
	e = (p | 15 + g) & (0 - g)
	goto g
a:
	Y = Fn9490(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	b = Y
	goto b
h:
	k = *(*int32)(unsafe.Add(a, _consts[83]))
	if k == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, _consts[83])) = R
	S = 25639504
	T = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = T - 1
	b = k
	goto b
e:
	return 0
i:
	B = s
	C = t
	D = l1
	goto k
m:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = af
	Fn9443(m, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn10342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, f, ap, aq, n, O, P, ar, Q, b, c, R, as, at, o, au int32
	var p, av, aw, h, ax, v, ay, az, d, w, aA, aB, aC, aD, i, S int32
	var aE, T, aF, x, y, U, aG, V, z, W, q, r, aH, X, aI, aJ int32
	var Y, A, Z, B, s, aa, aK, aL, aM, aN, aO, aP, C, aQ, aR, D int32
	var ab, aS, E, aT, ac, aU, aV, aW, F, ad, G, aX, aY, aZ, g, a0 int32
	var a1, H, a2, a3, a4, a5, a6, ae, a7, I, a8, l, a9, t, ba, J int32
	var bb, bc, K, af, bd, j, be, bf, bg, bh, bi, bj, bk, bl, e, bm int32
	var ag, ah, ai, bn, L, aj, bo, u, bp, ak, bq, br, N, bs, al, bt int32
	var am, bu, bv, k, bw, an, bx, by, bz, bA int32
	var bB, bC int64
	_, _ = aC, aN
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aq
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if O != 8 {
		goto o
	}
	Q = n
p:
	b = l0 + ap
	c = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = as + at
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if R != au {
		j = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 16 <= p {
		goto q
	}
	if p < 0 {
		goto r
	}
	if p&4 == 0 {
		j = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aT&33554431 != 0 {
		goto s
	}
	ac = 0
t:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ac
	ad = aU
u:
	G = c + ad
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aX == 0 {
		j = c
		goto c
	}
	if F == 0 {
		g = G
		goto g
	}
	aY = Fn10323(m, F, G, b, f+12, 0, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = aY
e:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bm == 0 {
		goto h
	}
	if e == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag&65280 == 0 {
		u = e
		goto i
	}
	if ag&255 == 10 {
		goto v
	}
	L = e
w:
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
	u = L
i:
	bC = *(*int64)(unsafe.Add(a, uint32(u)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = l0 + bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(ak))) = bC
h:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	N = l0 + br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bs == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bt - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11804(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bw - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an == 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if by&-1008 != 0 {
		goto d
	}
	Fn11215(m, k)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bA + 56
c:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bf, b, bg+bh)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = bk
	goto e
g:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a0 == 0 {
		l = g
		goto j
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a1 == 10 {
		goto y
	}
	I = g
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a8
	l = I
j:
	bB = *(*int64)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(l))) = bB
	t = l
A:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ba == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + bc
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if af&65280 == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bd + 1
	goto b
k:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, n, aV, l1, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = 25638056
	goto e
o:
	if O != 10 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if ar != 8 {
		goto k
	}
	Q = P + 8
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	F = av
	ad = p
	goto u
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(ax) {
		goto B
	}
	d = c
	w = R
C:
	aA = *(*int32)(unsafe.Add(a, uint32(w)+204))
	if aA != 0 {
		goto l
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if aB&128 == 0 {
		goto l
	}
	aC = Fn11542(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto D
	}
E:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)+204))
	if aK != 0 {
		j = d
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aL&128 == 0 {
		j = d
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = Fn11292(m, aM, h, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aR
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if ab&65280 == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aS + 1
	goto b
B:
	v = Fn11500(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if v == 0 {
		e = 25638056
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = az
	goto C
a:
	return 0
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(S) {
		goto F
	}
	x = i
G:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	V = *(*int32)(unsafe.Add(a, uint32(y+(U|aG)<<2)))
	if V == -1 {
		goto H
	}
	z = V + y
	W = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if W == h {
		B = z
		goto m
	}
	q = z
	r = W
I:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aH != U {
		goto f
	}
	if r == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X != aI {
		goto f
	}
	aJ = Fn28009(m, r+16, h+16, X)
	a = m.M
	if aJ == 0 {
		B = q
		goto m
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if Y == -1 {
		goto J
	}
	A = Y + y
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z != h {
		q = A
		r = Z
		goto I
	}
	B = A
m:
	s = B
n:
	if s != 0 {
		g = s
		goto g
	}
	goto E
F:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aE&64 == 0 {
		goto K
	}
L:
	T = Fn11286(m, i)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = T
	x = T
	goto G
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = S - 1
	goto L
H:
	s = 0
	goto n
J:
	s = 0
	goto n
s:
	ac = E
	goto t
y:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a2 != 0 {
		goto M
	}
	ae = H + 8
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a7 == 0 {
		l = ae
		goto j
	}
	I = ae
	goto z
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a5 = Fn10107(m, g, b, 2, int32(uint32(a4)>>31), f+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = a5
	goto A
v:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = ah + 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if bn == 0 {
		u = ai
		goto i
	}
	L = ai
	goto w
x:
	Fn11804(m, k)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10534(m *base.Module, l0 int32, l1 int32) int32 {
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
	a8 = Fn11310(m, a7, ad, b)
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
	Fn11804(m, bd)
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
	o = Fn9465(m)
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
	Fn11804(m, at)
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
	Fn9486(m, h)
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
	Fn10548(m, i)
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
	Fn11804(m, a4)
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
	Fn11872(m, 2, 9243495, d)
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
	Fn11652(m, c)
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
	aS = Fn11293(m, aR, q, b)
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
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	aK = *(*int32)(unsafe.Add(a, _consts[60]))
	if aK != 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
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
	Fn11804(m, aM)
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
	Fn11653(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	k = 0
	goto h
G:
	Fn11653(m, c)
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
func Fn11363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bX = *(*int32)(unsafe.Add(a, _consts[88]))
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
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[74]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[74]))))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[88]))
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
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[74]))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[74]))))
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
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[74]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[74]))))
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
	Fn11391(m, aI, q)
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
	bK = *(*int32)(unsafe.Add(a, _consts[88]))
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
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[74]))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[74]))))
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
	aI = Fn11361(m, l0, q, 0)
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
	bP = *(*int32)(unsafe.Add(a, _consts[88]))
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
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[74]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[74]))))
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
	bV = Fn11363(m, l0, b+16, l2, b+8)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[88]))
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
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[74]))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[74]))))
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
	cc = *(*int32)(unsafe.Add(a, _consts[88]))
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
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[74]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[74]))))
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
	ai = Fn11361(m, l0, j, 0)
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
	cn = Fn11362(m, ai, s)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		w = bf
		goto i
	}
	Fn11391(m, ai, j)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn11391(m, s, g)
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
	ck = Fn11361(m, l2, g, 0)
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
func Fn12043(m *base.Module, l0 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[90]))
	if af <= l0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[91]))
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 8
c:
	*(*int32)(unsafe.Add(a, _consts[89])) = 8
	return -1
h:
	j = Fn12042(m, 8484166, 67108864, 0)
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
	ah = Fn27766(m, f, 1, F)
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
	r = *(*int32)(unsafe.Add(a, _consts[90]))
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
	I = *(*int32)(unsafe.Add(a, _consts[91]))
	l = Fn28047(m, I, d*20)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[90]))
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
	*(*int32)(unsafe.Add(a, _consts[90])) = d
	*(*int32)(unsafe.Add(a, _consts[91])) = l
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
	aj = Fn27779(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[89])) = 48
	aa = -1
x:
	ab = aa
	goto k
l:
	G = *(*int32)(unsafe.Add(a, _consts[91]))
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
	p = Fn28047(m, t, e*20)
	a = m.M
	if p == 0 {
		goto w
	}
	k = *(*int32)(unsafe.Add(a, _consts[90]))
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
	*(*int32)(unsafe.Add(a, _consts[90])) = e
	*(*int32)(unsafe.Add(a, _consts[91])) = p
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
func Fn12317(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, ak, i, c, d, al, am, an, P, ao, ap, aq, ar, as, j, at int32
	var au, av, aw, ax, ay, p, Q, R, az, f, q, y, S, aA, z, aB int32
	var aC, aD, aE, aF, u, k, aG, e, v, A, aH, B, T, aI, U, aJ int32
	var aK, aL, aM, aN, l, aO, aP, aQ, aR, aS, aT, r, V, C, aU, n int32
	var W, D, X, E, aV, aW, aX, aY, aZ, w, x, a0, Y, Z, aa, F int32
	var a1, G, H, a2, I, a3, ab, ac, a4, s, J, K, ad, a5, ae, af int32
	var a6, a7, a8, a9, ag, ba, ah, bb, bc, g, t, ai, bd, aj, be, b int32
	var L, bf, h, N, bg, o int32
	_, _, _, _, _, _, _ = aq, aw, aD, aL, aR, aX, a8
	O = 0
	ak = m.G0
	i = ak - 32
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if al != 38 {
		goto i
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if am == 35 {
		goto n
	}
	ae = 1
	af = d + ae
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a6 + ae
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a7 != 0 {
		goto i
	}
	a8 = Fn12398(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
i:
	ag = 0
	Fn12396(m, l0, 8, ag)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	h = ag
d:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	N = 0
	Fn12393(m, l0, 1, 9, 3, N, N, N, h, 9326649, i+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	o = h
b:
	m.G0 = i + 32
	return o
f:
	if 1114112 <= b {
		goto o
	}
	if b <= 255 {
		goto p
	}
	if uint32(b-65536) < 4294957056 {
		o = b
		goto b
	}
	if uint32(b-57344) < 8190 {
		o = b
		goto b
	}
	h = b
	goto d
e:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bd != 59 {
		b = t
		goto f
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ai + aj
	be = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = be + aj
	b = t
	goto f
c:
	ah = 0
	Fn12396(m, l0, 6, ah)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = bc
	t = ah
	goto e
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if an == 120 {
		goto q
	}
	U = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + U
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aJ + U
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aK == 0 {
		goto r
	}
	l = c
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+52)))
	if aO&64 != 0 {
		r = l
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 249 < aP-aQ {
		r = l
		goto j
	}
	aR = Fn12398(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = aT
j:
	V = 0
	C = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aU == 59 {
		s = r
		J = V
		K = C
		goto k
	}
	n = r
	W = V
	D = O
	X = C
t:
	if D < 21 {
		goto u
	}
	E = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+52)))
	if aV&64 != 0 {
		w = n
		x = E
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if 249 < aW-X {
		w = n
		x = E
		goto g
	}
	aX = Fn12398(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = aZ
	x = E
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32((Y-48)&255) <= 9 {
		goto v
	}
	I = 0
	Fn12396(m, l0, 7, I)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a4 != 59 {
		h = I
		goto d
	}
	s = ab
	J = I
	K = ac
k:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = K + ad
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = a5 + ad
	b = J
	goto f
q:
	P = 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + P
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao + P
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ap == 0 {
		goto w
	}
	j = c
x:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+52)))
	if at&64 != 0 {
		p = j
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+20))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 249 < au-av {
		p = j
		goto l
	}
	aw = Fn12398(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = ay
l:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(p)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if az == 59 {
		g = p
		t = Q
		goto e
	}
	f = p
	q = Q
	y = O
	S = R
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < aA {
		g = f
		t = q
		goto e
	}
	if y < 21 {
		goto z
	}
	z = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if aB&64 != 0 {
		u = f
		k = z
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if 249 < aC-S {
		u = f
		k = z
		goto h
	}
	aD = Fn12398(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = aF
	k = z
h:
	aG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if uint32((e-48)&255) <= 9 {
		goto A
	}
	if 97 <= uint32(e) {
		goto B
	}
	if uint32(e) < 65 {
		goto c
	}
	if 70 < uint32(e) {
		goto c
	}
	if 19 < k {
		goto c
	}
	v = q<<4 + e - 55
m:
	if 1114112 <= v {
		goto C
	}
	A = v
D:
	Fn12401(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aI != 59 {
		f = B
		q = A
		y = k + 1
		S = T
		goto y
	}
	g = B
	t = A
	goto e
w:
	aq = Fn12398(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		as = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		j = as
		goto x
	}
a:
	return 0
z:
	u = f
	k = y + 1
	goto h
A:
	v = e + q<<4 - 48
	goto m
B:
	if 102 < uint32(e) {
		goto c
	}
	if 19 < k {
		goto c
	}
	v = q<<4 + e - 87
	goto m
C:
	A = 1114112
	goto D
r:
	aL = Fn12398(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = aN
	goto s
u:
	w = n
	x = D + 1
	goto g
v:
	Z = 1114112
	aa = W*10 + Y - 48
	if Z <= aa {
		goto E
	}
	F = aa
F:
	Fn12401(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a2 != 59 {
		n = G
		W = F
		D = x + 1
		X = H
		goto t
	}
	s = G
	J = F
	K = H
	goto k
E:
	F = Z
	goto F
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	L = 0
	Fn12393(m, l0, 1, 9, 3, L, L, L, b, 9309356, i)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = 65533
	goto b
p:
	if 31 < b {
		o = b
		goto b
	}
	if 13 < uint32(b) {
		h = b
		goto d
	}
	if int32(1)<<(uint(b)%32)&9728 == 0 {
		h = b
		goto d
	}
	o = b
	goto b
}
func Fn12510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, af, ag, ah, E, ai, F, b, aj, c, ak, al, am, an, ao, ap int32
	var aq, o, p, ar, as, at, q, G, r, h, H, s, I, J, au, av int32
	var aw, ax, K, ay, L, az, d, N, O, P, j, Q, k, aA, R, S int32
	var t, T, aB, u, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, v, w int32
	var aL, aM, aN, aO, U, aP, V, aQ, f, W, X, Y, l, Z, n, aR int32
	var aa, ab, x, ac, aS, y, aT, aU, g, aV, aW, aX, aY, aZ, a0, a1 int32
	var z, A, a2, i, a3, a4, a5, a6, B, C, a7, a8, a9, ad, ae int32
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == 2 {
		goto u
	}
	if l5 == 0 {
		goto c
	}
	if D != 3 {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if av != 3 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw != ax {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if K != 0 {
		goto v
	}
w:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != 0 {
		goto x
	}
y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if w != 0 {
		goto z
	}
A:
	if v != 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	Fn12477(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return l3
k:
	return ae
b:
	ae = l1
	goto k
u:
	if l3 == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if af != 2 {
		return 0
	}
D:
	if l4 == 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if ag != 2 {
		return 0
	}
E:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if E != 0 {
		goto F
	}
	F = 0
G:
	b = Fn12511(m, l2, ah, F, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != 0 {
		goto H
	}
I:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if p != 0 {
		goto J
	}
K:
	if o != 0 {
		goto L
	}
M:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l0 != ar {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	if l3 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = l1
l:
	if l4 != 0 {
		goto Q
	}
R:
	if b == 0 {
		goto b
	}
	if l1 == b {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if b == G {
		goto S
	}
	h = G
T:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if H != b {
		h = H
		goto T
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = s
	if s == 0 {
		goto m
	}
	I = h
	J = s
U:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = I
m:
	Fn12481(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
F:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = ai
	goto G
a:
	return 0
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ak == 2 {
		goto V
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 == an {
		goto W
	}
X:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap != l1 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto I
V:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if al != l1 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = am
	goto e
W:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	goto X
J:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = o
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	goto M
N:
	as = Fn12505(m, l1, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 0 {
		ae = 0
		goto k
	}
	goto O
P:
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = l1
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = l1
	goto R
S:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = r
	if r != 0 {
		I = 0
		J = r
		goto U
	}
	goto m
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l1 == a3 {
		goto Y
	}
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a5 != l1 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a6
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C != 0 {
		goto aa
	}
ab:
	if B != 0 {
		goto ac
	}
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a7 == l0 {
		goto o
	}
	a8 = Fn12505(m, l1, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if 0 <= a8 {
		goto o
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	return ad
d:
	if l4 == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aM != 3 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aN != aO {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if U != 0 {
		goto ae
	}
af:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		goto ag
	}
ah:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if A != 0 {
		goto ai
	}
aj:
	if z != 0 {
		goto ak
	}
al:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	Fn12477(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return l4
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	L = Fn12702(m, ay, K, -1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if L == 0 {
		goto am
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if d == 0 {
		goto f
	}
	if d == l3+44 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if N == 0 {
		u = d
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+80))
	if O == 0 {
		u = d
		goto p
	}
	P = -1
	if d == 0 {
		t = P
		goto q
	}
	j = O
an:
	if j == 0 {
		t = P
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if Q != 0 {
		goto ao
	}
ap:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if S != 0 {
		j = S
		goto an
	}
	t = 0
q:
	T = t
aq:
	if T != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	u = aB
p:
	aC = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aC].(func(*base.Module, int32))(m, u)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = L
	goto w
am:
	return 0
ao:
	k = Q
ar:
	if uint32(d) < uint32(k+20) {
		goto as
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(aA) < uint32(d)) {
		T = 1
		goto aq
	}
as:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R != 0 {
		k = R
		goto ar
	}
	goto ap
x:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aE == 2 {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l1 == aH {
		goto au
	}
av:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aJ != l1 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aK
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto y
at:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aF != l1 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aG
	goto g
au:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI
	goto av
z:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = v
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = w
	goto C
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	V = Fn12702(m, U, aP, -1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if V == 0 {
		goto aw
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	if f == 0 {
		goto h
	}
	if f == l4+44 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if W == 0 {
		y = f
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+80))
	if X == 0 {
		y = f
		goto r
	}
	Y = -1
	if f == 0 {
		x = Y
		goto s
	}
	l = X
ax:
	if l == 0 {
		x = Y
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Z != 0 {
		goto ay
	}
az:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ab != 0 {
		l = ab
		goto ax
	}
	x = 0
s:
	ac = x
aA:
	if ac != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	y = aS
r:
	aT = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aT].(func(*base.Module, int32))(m, y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = V
	goto af
aw:
	return 0
ay:
	n = Z
aB:
	if uint32(f) < uint32(n+20) {
		goto aC
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(uint32(aR) < uint32(f)) {
		ac = 1
		goto aA
	}
aC:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa != 0 {
		n = aa
		goto aB
	}
	goto az
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aV == 2 {
		goto aD
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l1 == aY {
		goto aE
	}
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if a0 != l1 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a1
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto ah
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if aW != l1 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aX
	goto i
aE:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aZ
	goto aF
ai:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = z
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = A
	goto al
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a4
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = B
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = C
	goto ad
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	if l3 == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = l1
	if l4 == 0 {
		goto j
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = l1
	goto b
j:
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
	goto b
aG:
	if l2 != 0 {
		goto aH
	}
	if l4 != 0 {
		goto t
	}
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l1
	if l4 != 0 {
		goto t
	}
	goto j
	goto j
}
func Fn13980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	P = Fn15949(m, l1, 44, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	R = Fn15938(m, l1, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn15938(m, l1, 2)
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
	W = Fn15935(m, l1, 4214, c+-20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	Y = Fn15949(m, l1, 1, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	aa = Fn15949(m, l1, 772, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	bI = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	ac = Fn15949(m, l1, bI, 2)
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
	ak = Fn15949(m, l1, base.I64_extend_i32_u(base.B2i32(aj == 0)), 1)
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
	an = Fn27780(m, 0, H, j+8)
	a = m.M
	bJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bK = base.I64_div_u_s(bJ, H)
	m.G0 = j + 16
	ao = Fn15949(m, l1, bK, 8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn15938(m, l1, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn15935(m, l1, 64, c+-4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto j
	}
b:
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2117, 8843197)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 80, 786691, o, o)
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
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2098, 8843197)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 80, 287, n, n)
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
	ax = Fn13426(m, l0, i)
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
	aA = Fn13597(m, l0, az, 64, c+-44)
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
	aD = Fn15934(m, l1, aC, c+-8)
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
	aH = Fn15939(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto e
	}
	aJ = Fn15938(m, l1, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto e
	}
	aL = Fn15935(m, l1, 4096, c+-12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto k
	}
e:
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2137, 8843197)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 80, 786691, u, u)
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
	aY = Fn15934(m, l1, aX, c+-16)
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
	a2 = Fn15939(m, l1)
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
	a5 = Fn15935(m, l1, 32, c+-24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto o
	}
f:
	Fn15026(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2154, 8843197)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 80, 786691, y, y)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = i
	goto c
l:
	Fn15026(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2145, 8843197)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	v = 0
	Fn13998(m, l0, 80, 400, v, v)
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
	l = Fn15082(m)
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
	q = Fn15667(m, bg, bh, bi+452, 32)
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
	bm = Fn15542(m, l, D, 9173235, bk, bl, q, D)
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
	br = Fn15550(m, l, bo, c+-48, bp, bq)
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
	bu = Fn15934(m, l1, E, c+-28)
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
	bz = Fn15939(m, l1)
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
	bB = Fn15939(m, l1)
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
	Fn15026(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn15027(m, 8979220, d, 8843197)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	r = 0
	Fn13998(m, l0, 80, e, r, r)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	G = r
r:
	Fn15083(m, l)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15665(m, q)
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
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2161, 8843197)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 80, 786691, p, p)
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
func Fn14041(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8988631, 329, 8404305)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = 0
	Fn13998(m, l0, 80, 786691, F, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = i
	e = 0
b:
	Fn15908(m, d, 8988631, 425)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aq = e
	ar = 0
i:
	Fn15083(m, aq)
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
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8988631, 335, 8404305)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 80, 786691, t, t)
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
	c = Fn15082(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	aG = Fn14042(m, l0, b+96, b+268, b+276)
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
	aL = Fn15949(m, l1, bM, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8988631, 352, 8404305)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	v = 0
	Fn13998(m, l0, 80, 786691, v, v)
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
	I = Fn13497(m, s, ay)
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
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8988631, 341, 8404305)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 80, 524294, u, u)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = 8669470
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
	aY = Fn15542(m, c, b+280, R, aW, aX, G, b+32)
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
	a5 = Fn16462(m, a4, 6)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 < a5 {
		goto z
	}
A:
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8988631, 379, 8404305)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	z = 0
	Fn13998(m, l0, 80, 524294, z, z)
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
	w = Fn15176(m, N)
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
	aR = Fn28022(m, w)
	a = m.M
	P = aR
B:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8445663
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aS
	bN = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(n))) = bO
	o = b + 72
	goto v
w:
	aU = Fn15176(m, Q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = aU
	goto x
y:
	Fn15026(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15027(m, 8988631, 370, 8404305)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 80, 524294, y, y)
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
	be = Fn15550(m, c, S, b+272, bd, T)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+272))
	f = Fn15905(m, bj, 8988631, 392)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if f != 0 {
		goto D
	}
E:
	Fn15026(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15027(m, 8988631, 395, 8404305)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	V = 0
	Fn13998(m, l0, 80, 524294, V, V)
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
	a8 = Fn16467(m, a7, -1)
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
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8988631, 389, 8404305)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	U = 0
	Fn13998(m, l0, 80, 524294, U, U)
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
	bC = Fn15952(m, l1, f, bB, 2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto I
	}
	bH = Fn13426(m, l0, 0)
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
	Fn15908(m, f, 8988631, 421)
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
	bm = Fn15550(m, c, f, b+272, bl, T)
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
	Fn15026(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15027(m, 8988631, 411, 8404305)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ap = 0
	Fn13998(m, l0, 80, 786691, ap, ap)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = f
	e = c
	goto b
}
func Fn14904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn15027(m, 8982367, 455, 8766134)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bR = 0
	Fn15028(m, 16, 124, bR, bR)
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
	b = Fn14379(m, eF)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	Fn14384(m, b)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	l = Fn14386(m, b)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	C = Fn14386(m, b)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	N = Fn14386(m, b)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aD = Fn14386(m, b)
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
	Fn15026(m)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	Fn15027(m, 8982367, 486, 8766134)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	a4 = 0
	Fn15028(m, 16, 156, a4, a4)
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
	Fn14383(m, b)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	Fn14854(m, g)
	a = m.M
	gy = m.ExcPending
	if gy == 0 {
		return h
	}
a:
	return 0
r:
	Fn15026(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	Fn15027(m, 8982367, 460, 8766134)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bU = 0
	Fn15028(m, 16, 159, bU, bU)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	return -1
s:
	Fn15026(m)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn15027(m, 8982367, 466, 8766134)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bV = 0
	Fn15028(m, 16, 524291, bV, bV)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	return -1
t:
	Fn15026(m)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn15027(m, 8982367, 475, 8766134)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aE = 0
	Fn15028(m, 16, 524291, aE, aE)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	g = aE
	h = -1
	goto b
u:
	Fn15026(m)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	Fn15027(m, 8982367, 481, 8766134)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	aF = 0
	Fn15028(m, 16, 524304, aF, aF)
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
	fr = Fn14881(m, r, C, fq, b)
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
	fA = Fn14416(m, l0, br, N)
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
	fF = Fn14488(m, N, N, 8-y&7)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF != 0 {
		goto m
	}
	Fn15026(m)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn15027(m, 8982367, 508, 8766134)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	bt = 0
	Fn15028(m, 16, 524291, bt, bt)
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
	Fn15026(m)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	Fn15027(m, 8982367, 492, 8766134)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	a5 = 0
	Fn15028(m, 16, 524291, a5, a5)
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
	Fn15026(m)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	Fn15027(m, 8982367, 503, 8766134)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	bs = 0
	Fn15028(m, 16, 524291, bs, bs)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	g = bs
	h = -1
	goto b
m:
	fK = Fn14458(m, l, N, C, c, b)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if fK == 0 {
		goto bw
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l2)))
	fQ = Fn14458(m, C, fP, C, c, b)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto bx
	}
	p = Fn14857(m, r)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if p == 0 {
		goto by
	}
	fZ = Fn14879(m, r, p, l, bQ, C, b)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ == 0 {
		goto bz
	}
	f4 = Fn14874(m, r, p, aD, 0, b)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		goto bA
	}
	f9 = Fn14451(m, l, aD, c, b)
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
	Fn15026(m)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	Fn15027(m, 8982367, 513, 8766134)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	bu = 0
	Fn15028(m, 16, 524291, bu, bu)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	g = bu
	h = -1
	goto b
bx:
	Fn15026(m)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	Fn15027(m, 8982367, 518, 8766134)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	bv = 0
	Fn15028(m, 16, 524291, bv, bv)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	g = bv
	h = -1
	goto b
by:
	Fn15026(m)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	Fn15027(m, 8982367, 523, 8766134)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	bw = 0
	Fn15028(m, 16, 524304, bw, bw)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	g = bw
	h = -1
	goto b
bz:
	Fn15026(m)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	Fn15027(m, 8982367, 527, 8766134)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	dH = 0
	Fn15028(m, 16, 524304, dH, dH)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	g = p
	h = -1
	goto b
bA:
	Fn15026(m)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	Fn15027(m, 8982367, 532, 8766134)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	dI = 0
	Fn15028(m, 16, 524304, dI, dI)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	g = p
	h = -1
	goto b
bB:
	Fn15026(m)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	Fn15027(m, 8982367, 537, 8766134)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dJ = 0
	Fn15028(m, 16, 524291, dJ, dJ)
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
func Fn15047(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15714(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = Fn15030(m)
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
	ae = Fn15033(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8979728, 67, 8474146)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 786691, l, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = l
b:
	Fn15714(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15528(m, bf)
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
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8979728, 43, 8474146)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 6, 150, x, x)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		w = -2
		goto e
	}
a:
	return 0
j:
	Z = Fn15033(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8979728, 57, 8474146)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 154, k, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = k
	goto b
d:
	n = Fn15524(m, j, 13)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if n != 0 {
		goto k
	}
	a9 = Fn15033(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8979728, 75, 8474146)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 6, 134, v, v)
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
	Fn15908(m, ak, 8979728, 454)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn16042(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15908(m, e, 8979728, 457)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn15528(m, ap)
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
	E = Fn15149(m, D, 13, n, av, 9787, 9788, 9789)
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
	aN = Fn15031(m)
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
	t = 9357320
t:
	if l1 != 1024 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P != 0 {
		Q = P
		goto h
	}
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8979728, 177, 8474146)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1
	Fn15028(m, 6, 235, 8560763, c+16)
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
	q = Fn15525(m, F, az, aA)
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
	G = Fn15659(m, aC, aD, c+28, aE)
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
	Fn15528(m, q)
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
	o = Fn15147(m, ar, 13, n, as, 9787, 9788, 9789)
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
	Fn15908(m, aI, 8979728, 454)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn16042(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15908(m, b, 8979728, 457)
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
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8979728, 160, 8474146)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 6, 134, s, s)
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
	Fn15528(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = 1
	goto e
A:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8979728, 185, 8474146)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 6, 134, u, u)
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
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8979728, 168, 8474146)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	Fn15028(m, 6, 235, 8560744, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = -2
	goto b
}
func Fn15216(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn15203(m, l0)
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
	af = Fn14984(m, l0, k)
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
	B = Fn15203(m, l0)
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
	b = Fn15906(m, 16, 8988370, 240)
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
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8988370, 331, 8610934)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 59, 786690, z, z)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = f
	goto c
x:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8988370, 336, 8610934)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 59, 786689, A, A)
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
	I = Fn16327(m, n, g, 8803188)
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
	h = Fn16511(m)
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
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8988370, 303, 8439487)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 59, 524303, K, K)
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
	Fn15202(m, P)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn15908(m, b, 8988370, 292)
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
	D = Fn15203(m, l0)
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
	aL = Fn16327(m, n, g, 8436732)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	F = Fn16328(m, g, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if F != 0 {
		goto D
	}
	Fn15026(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15027(m, 8988370, 262, 8425120)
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
	Fn15028(m, 60, 524558, 9235238, d+16)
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
	Fn15202(m, s)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn15908(m, b, 8988370, 292)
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
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8983933, 490, 8549152)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 59, 786690, E, E)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = 0
	goto O
P:
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8988370, 252, 8425120)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	Fn15028(m, 60, 524558, 8565412, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto S
Q:
	Fn15026(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15027(m, 8983933, 479, 8549230)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 59, 786690, G, G)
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
	a5 = Fn16328(m, g, I)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	goto F
f:
	bb = Fn16524(m, L, b)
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
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 9841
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
func Fn16479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn14379(m, cA)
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
	Fn14384(m, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e = Fn14386(m, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	k = Fn14386(m, b)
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
	c = Fn15905(m, d, 8982345, 344)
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
	Fn15026(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn15027(m, 8982345, 359, 8451668)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bm = 0
	Fn15028(m, 4, 118, bm, bm)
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
	Fn14383(m, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn15910(m, g, f, 8982345, 438)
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
	c0 = Fn14416(m, c, d, e)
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
	aH = Fn16480(m, l3, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if aH == 0 {
		goto aN
	}
	do = Fn16435(m, e, aH, b)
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
	cQ = Fn16475(m, c, d, l1, l0)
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
	Fn15026(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn15027(m, 8990411, 56, 9204516)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bi = 0
	Fn15028(m, 4, 110, bi, bi)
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
	Fn15026(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn15027(m, 8990324, 38, 9202573)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bn = 0
	Fn15028(m, 4, 110, bn, bn)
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
	Fn15026(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn15027(m, 8982345, 370, 8451668)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	b7 = 0
	Fn15028(m, 4, 132, b7, b7)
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
	dh = Fn14475(m, l3+92, df, dg, b)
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
	d0 = Fn14419(m, co, l2, d, 0, 1)
	a = m.M
	cp = d0
bj:
	f = d
	g = c
	h = cp
	goto b
d:
	n = Fn14407(m)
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
	Fn14406(m, n)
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
	Fn15026(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn15027(m, 8982345, 382, 8451668)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	b9 = 0
	Fn15028(m, 4, 786691, b9, b9)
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
	Fn15026(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn15027(m, 8982345, 396, 8451668)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	cb = 0
	Fn15028(m, 4, 524291, cb, cb)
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
	Fn15026(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn15027(m, 8982345, 400, 8451668)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	cc = 0
	Fn15028(m, 4, 179, cc, cc)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn14406(m, n)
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
	dS = Fn16481(m, aI, k, b)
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
	dV = Fn14450(m, e, dU, k)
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
func Fn17421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	fq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	aK = V ^ fq
	aL = 14
	J = 1020
	fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aL)%32))&J)+uint32(_consts[94])))
	aM = 22
	fs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aM)%32))&J)+uint32(_consts[95])))
	aN = 6
	ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aN)%32))&J)+uint32(_consts[96])))
	aO = 255
	fu = *(*int32)(unsafe.Add(a, uint32(aK&aO<<(uint(aF)%32))+uint32(_consts[97])))
	cs = fr ^ fs ^ ft ^ fu
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	cu = fv<<(uint(aA)%32) | ct<<(uint(aJ)%32)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	W = cu | (bF | fw<<(uint(ah)%32))
	fx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	aP = W ^ fx
	fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aL)%32))&J)+uint32(_consts[94])))
	fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&J)+uint32(_consts[95])))
	fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aN)%32))&J)+uint32(_consts[96])))
	fB = *(*int32)(unsafe.Add(a, uint32(aP&aO<<(uint(aF)%32))+uint32(_consts[97])))
	cv = fy ^ fz ^ fA ^ fB
	cw = cs ^ cv
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cy = fC<<(uint(aA)%32) | cx<<(uint(aJ)%32)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	X = cy | (bG | fD<<(uint(ah)%32))
	fE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	aQ = X ^ fE
	fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aL)%32))&J)+uint32(_consts[94])))
	fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aM)%32))&J)+uint32(_consts[95])))
	fH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aN)%32))&J)+uint32(_consts[96])))
	fI = *(*int32)(unsafe.Add(a, uint32(aQ&aO<<(uint(aF)%32))+uint32(_consts[97])))
	cz = fF ^ fG ^ fH ^ fI
	cA = cw ^ cz
	cB = -16711936
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	cD = fJ<<(uint(aA)%32) | cC<<(uint(aJ)%32)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	Y = cD | (bH | fK<<(uint(ah)%32))
	fL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[100])))
	aR = Y ^ fL
	fM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aL)%32))&J)+uint32(_consts[94])))
	fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&J)+uint32(_consts[95])))
	fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aN)%32))&J)+uint32(_consts[96])))
	fP = *(*int32)(unsafe.Add(a, uint32(aR&aO<<(uint(aF)%32))+uint32(_consts[97])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[101])))
	aU = fR ^ h
	ai = 14
	c = 1020
	fS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(ai)%32))&c)+uint32(_consts[97])))
	aj = 22
	fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aj)%32))&c)+uint32(_consts[96])))
	ak = 6
	fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(ak)%32))&c)+uint32(_consts[95])))
	al = 255
	am = 2
	fV = *(*int32)(unsafe.Add(a, uint32(aU&al<<(uint(am)%32))+uint32(_consts[94])))
	cQ = fS ^ fT ^ fU ^ fV
	fW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[102])))
	aV = fW ^ g
	fX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(ai)%32))&c)+uint32(_consts[97])))
	fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(aj)%32))&c)+uint32(_consts[96])))
	fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aV)>>(uint(ak)%32))&c)+uint32(_consts[95])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aV&al<<(uint(am)%32))+uint32(_consts[94])))
	cR = fX ^ fY ^ fZ ^ f0
	cS = cQ ^ cR
	f1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	aW = f1 ^ r
	f2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(ai)%32))&c)+uint32(_consts[97])))
	f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aj)%32))&c)+uint32(_consts[96])))
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(ak)%32))&c)+uint32(_consts[95])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aW&al<<(uint(am)%32))+uint32(_consts[94])))
	cT = f2 ^ f3 ^ f4 ^ f5
	bT = cS ^ cT
	aX = 16
	aY = -16711936
	an = 8
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	aZ = f6 ^ s
	f7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(ai)%32))&c)+uint32(_consts[97])))
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(aj)%32))&c)+uint32(_consts[96])))
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aZ)>>(uint(ak)%32))&c)+uint32(_consts[95])))
	ga = *(*int32)(unsafe.Add(a, uint32(aZ&al<<(uint(am)%32))+uint32(_consts[94])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	a0 = C ^ gb
	gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(ai)%32))&c)+uint32(_consts[94])))
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aj)%32))&c)+uint32(_consts[95])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(ak)%32))&c)+uint32(_consts[96])))
	gf = *(*int32)(unsafe.Add(a, uint32(a0&al<<(uint(am)%32))+uint32(_consts[97])))
	c4 = gc ^ gd ^ ge ^ gf
	gg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	a1 = D ^ gg
	gh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(ai)%32))&c)+uint32(_consts[94])))
	gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(aj)%32))&c)+uint32(_consts[95])))
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a1)>>(uint(ak)%32))&c)+uint32(_consts[96])))
	gk = *(*int32)(unsafe.Add(a, uint32(a1&al<<(uint(am)%32))+uint32(_consts[97])))
	c5 = gh ^ gi ^ gj ^ gk
	c6 = c4 ^ c5
	gl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[107])))
	a2 = A ^ gl
	gm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(ai)%32))&c)+uint32(_consts[94])))
	gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(aj)%32))&c)+uint32(_consts[95])))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(ak)%32))&c)+uint32(_consts[96])))
	gq = *(*int32)(unsafe.Add(a, uint32(a2&al<<(uint(am)%32))+uint32(_consts[97])))
	c7 = gm ^ gn ^ gp ^ gq
	c8 = c6 ^ c7
	gr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
	a3 = B ^ gr
	gs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(ai)%32))&c)+uint32(_consts[94])))
	gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(aj)%32))&c)+uint32(_consts[95])))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a3)>>(uint(ak)%32))&c)+uint32(_consts[96])))
	gv = *(*int32)(unsafe.Add(a, uint32(a3&al<<(uint(am)%32))+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 11134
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
	gz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93])))
	ba = Z ^ gz
	bb = 14
	Q = 1020
	gA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bb)%32))&Q)+uint32(_consts[94])))
	bc = 22
	gB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bc)%32))&Q)+uint32(_consts[95])))
	bd = 6
	gC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(bd)%32))&Q)+uint32(_consts[96])))
	be = 255
	gD = *(*int32)(unsafe.Add(a, uint32(ba&be<<(uint(aG)%32))+uint32(_consts[97])))
	dj = gA ^ gB ^ gC ^ gD
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	dl = gE<<(uint(aC)%32) | dk<<(uint(a9)%32)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aa = dl | (bX | gF<<(uint(aq)%32))
	gG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[98])))
	bf = aa ^ gG
	gH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bb)%32))&Q)+uint32(_consts[94])))
	gI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bc)%32))&Q)+uint32(_consts[95])))
	gJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bf)>>(uint(bd)%32))&Q)+uint32(_consts[96])))
	gK = *(*int32)(unsafe.Add(a, uint32(bf&be<<(uint(aG)%32))+uint32(_consts[97])))
	dm = gH ^ gI ^ gJ ^ gK
	dn = dj ^ dm
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dp = gL<<(uint(aC)%32) | do<<(uint(a9)%32)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ab = dp | (bY | gM<<(uint(aq)%32))
	gN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	bg = ab ^ gN
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bb)%32))&Q)+uint32(_consts[94])))
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bc)%32))&Q)+uint32(_consts[95])))
	gQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bd)%32))&Q)+uint32(_consts[96])))
	gR = *(*int32)(unsafe.Add(a, uint32(bg&be<<(uint(aG)%32))+uint32(_consts[97])))
	dq = gO ^ gP ^ gQ ^ gR
	dr = dn ^ dq
	ds = -16711936
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	du = gS<<(uint(aC)%32) | dt<<(uint(a9)%32)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ac = du | (bZ | gT<<(uint(aq)%32))
	gU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	bh = ac ^ gU
	gV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bb)%32))&Q)+uint32(_consts[94])))
	gW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bc)%32))&Q)+uint32(_consts[95])))
	gX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(bd)%32))&Q)+uint32(_consts[96])))
	gY = *(*int32)(unsafe.Add(a, uint32(bh&be<<(uint(aG)%32))+uint32(_consts[97])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[101])))
	bk = g0 ^ j
	ar = 14
	d = 1020
	g1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(ar)%32))&d)+uint32(_consts[97])))
	as = 22
	g2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(as)%32))&d)+uint32(_consts[96])))
	at = 6
	g3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(at)%32))&d)+uint32(_consts[95])))
	au = 255
	av = 2
	g4 = *(*int32)(unsafe.Add(a, uint32(bk&au<<(uint(av)%32))+uint32(_consts[94])))
	dH = g1 ^ g2 ^ g3 ^ g4
	g5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102])))
	bl = g5 ^ i
	g6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(ar)%32))&d)+uint32(_consts[97])))
	g7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(as)%32))&d)+uint32(_consts[96])))
	g8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(at)%32))&d)+uint32(_consts[95])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bl&au<<(uint(av)%32))+uint32(_consts[94])))
	dI = g6 ^ g7 ^ g8 ^ g9
	dJ = dH ^ dI
	ha = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103])))
	bm = ha ^ y
	hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(ar)%32))&d)+uint32(_consts[97])))
	hc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(as)%32))&d)+uint32(_consts[96])))
	hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(at)%32))&d)+uint32(_consts[95])))
	he = *(*int32)(unsafe.Add(a, uint32(bm&au<<(uint(av)%32))+uint32(_consts[94])))
	dK = hb ^ hc ^ hd ^ he
	cb = dJ ^ dK
	bn = 16
	bo = -16711936
	aw = 8
	hf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[104])))
	bp = hf ^ z
	hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(ar)%32))&d)+uint32(_consts[97])))
	hh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(as)%32))&d)+uint32(_consts[96])))
	hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(at)%32))&d)+uint32(_consts[95])))
	hj = *(*int32)(unsafe.Add(a, uint32(bp&au<<(uint(av)%32))+uint32(_consts[94])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[105])))
	bq = G ^ hk
	hl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(ar)%32))&d)+uint32(_consts[94])))
	hm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(as)%32))&d)+uint32(_consts[95])))
	hn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(at)%32))&d)+uint32(_consts[96])))
	ho = *(*int32)(unsafe.Add(a, uint32(bq&au<<(uint(av)%32))+uint32(_consts[97])))
	dV = hl ^ hm ^ hn ^ ho
	hp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	br = H ^ hp
	hq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(ar)%32))&d)+uint32(_consts[94])))
	hr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(as)%32))&d)+uint32(_consts[95])))
	hs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(at)%32))&d)+uint32(_consts[96])))
	ht = *(*int32)(unsafe.Add(a, uint32(br&au<<(uint(av)%32))+uint32(_consts[97])))
	dW = hq ^ hr ^ hs ^ ht
	dX = dV ^ dW
	hu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[107])))
	bs = E ^ hu
	hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(ar)%32))&d)+uint32(_consts[94])))
	hw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(as)%32))&d)+uint32(_consts[95])))
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(at)%32))&d)+uint32(_consts[96])))
	hy = *(*int32)(unsafe.Add(a, uint32(bs&au<<(uint(av)%32))+uint32(_consts[97])))
	dY = hv ^ hw ^ hx ^ hy
	dZ = dX ^ dY
	hz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[108])))
	bt = F ^ hz
	hA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(ar)%32))&d)+uint32(_consts[94])))
	hB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(as)%32))&d)+uint32(_consts[95])))
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(at)%32))&d)+uint32(_consts[96])))
	hD = *(*int32)(unsafe.Add(a, uint32(bt&au<<(uint(av)%32))+uint32(_consts[97])))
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
	Fn15026(m)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto g
	}
	Fn15027(m, 8975135, 25, 8405476)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto g
	}
	fk = 0
	Fn15028(m, 57, 101, fk, fk)
	a = m.M
	hG = m.ExcPending
	if hG == 0 {
		return 0
	}
g:
	return 0
}
func Fn17640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15027(m, 8981818, 491, 8717385)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 57, 119, Q, Q)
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
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8981818, 593, 8607623)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 57, 126, y, y)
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
	aA = Fn16360(m, az, l0+53, P, 0)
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
	Fn15911(m, U, k)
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
func Fn19501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	L = Fn14403(m, K)
	a = m.M
	N = base.I32_div_s(L+7, int32(8))
	if N != l6 {
		goto l
	}
	b = Fn15905(m, l6, 8981076, 358)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	h = Fn16441(m, l6, l5, b, l7, 1)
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
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8981076, 410, 8404746)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 4, 104, o, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = o
	e = c
b:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn15910(m, aw, d, 8981076, 455)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15910(m, b, l6, 8981076, 456)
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
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8981076, 353, 8404746)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 4, 119, y, y)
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
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8981076, 390, 8404746)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 4, 104, l, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = l
	e = c
	goto b
s:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8981076, 376, 8404746)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 4, 104, j, j)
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
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8981076, 385, 8404746)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 4, 131, k, k)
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
	aq = Fn19500(m, g+8, g+12, l0, r, i)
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
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8981076, 441, 8404746)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 4, 104, H, H)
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
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8981076, 405, 8404746)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 4, 131, n, n)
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
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8981076, 429, 8404746)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 4, 143, q, q)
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
func Fn20461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[109]))))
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
func Fn20692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	y = Fn20122(m, f, 9197637, x)
	a = m.M
	if y != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8493841
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9197637
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	Fn20562(m, l0, 9233579, l+-32)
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
	A = Fn20122(m, f, 9178714, Z)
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
	Fn20704(m, l0, l1, q, 1, 9178714)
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
	C = Fn20122(m, f, 9185246, al)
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
	Fn20704(m, l0, l1, s, 1, 9185246)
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
	w = Fn20115(m, l0)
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
	Fn20704(m, l0, l1, e, 1, 9197637)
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
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 9197637
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	Fn20562(m, l0, 9064120, l+-16)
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
	U = Fn20127(m, b, 147, e, l1, z)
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
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9178714
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	Fn20562(m, l0, 9064120, l+-48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
o:
	ai = Fn20127(m, b, 147, q, l1, 0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9185246
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	Fn20562(m, l0, 9064120, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
q:
	au = Fn20127(m, b, 147, s, l1, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
r:
	ay = Fn20116(m, b, 116, l2, h, l1, 3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn20984(m *base.Module, l0 int32, l1 int32) {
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b&63)+uint32(_consts[110]))))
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
	al = Fn20439(m, l1, p+-56)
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
	ar = Fn19988(m, aq, 8539515, -1, x, -1)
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
	aw = *(*int32)(unsafe.Add(a, _consts[111]))
	if aw != 0 {
		goto t
	}
u:
	aE = *(*int32)(unsafe.Add(a, _consts[112]))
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
	aP = Fn19936(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = aP
e:
	*(*float64)(unsafe.Add(a, uint32(c))) = n
	Fn20467(m, 100, l0, 8768407, c)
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
	Fn20444(m, l0, 8710982, 4)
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
	L = Fn19937(m, l1, 1)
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
	S = Fn20054(m, l1, 1)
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
	Fn20444(m, l0, k, f)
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
	Y = Fn19937(m, l1, 1)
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
	ae = Fn20054(m, l1, 1)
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
	Fn20473(m, l0, i, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
v:
	Fn20444(m, l0, i, d)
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
	an = Fn20468(m, p+-56, 0, l0)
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
	ax = *(*int32)(unsafe.Add(a, _consts[113]))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 25704416
	aB = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aB - ay
	aC = 25704452
	aD = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aD - 1
	goto u
}
func Fn21032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	ae = Fn20109(m, ab, i+8, ac, ad)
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
	aA = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, av, aw, ax, ay, b+44, 14178)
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
	aD = Fn28022(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	I = Fn19948(m, 8557740, b+16)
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
	w = Fn19948(m, 8557740, b)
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
	aM = *(*int32)(unsafe.Add(a, _consts[111]))
	if aM != 0 {
		goto y
	}
z:
	aU = *(*int32)(unsafe.Add(a, _consts[112]))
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
		h = 9088135
		goto c
	}
	S = 8590136
	y = e & 255
	if 28 < uint32(y) {
		h = S
		goto c
	}
	if int32(1)<<(uint(y)%32)&21037060 != 0 {
		h = S
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[116])))
	h = aY
c:
	Fn20062(m, l2, h, -1, 1, 0)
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
	X = Fn19988(m, W, 9252922, -1, B, -1)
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
	ah = Fn19937(m, k, 1)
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
	al = Fn19937(m, l, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = al
	goto f
r:
	Fn20062(m, l2, 9357320, -1, 1, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
s:
	ar = Fn21247(m, l0, l1, s, b+68)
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
	Fn20062(m, l2, Q, R, 1, R)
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
	aH = Fn28022(m, N)
	a = m.M
	P = aH
	goto x
y:
	aN = *(*int32)(unsafe.Add(a, _consts[113]))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 25704416
	aR = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aR - aO
	aS = 25704452
	aT = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aT - 1
	goto z
B:
	h = 8839872
	goto c
A:
	h = 8839561
	goto c
}
func Fn21168(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn21151(m, l0, l1)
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
	Fn21151(m, l0, l1)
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
	dj = Fn19928(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto e
	}
	if dj != 0 {
		goto o
	}
	ax = Fn19932(m, di, F)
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
	cV = Fn21152(m, J, I+8)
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
	Fn21170(m, l0, l1, bS)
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
	dc = Fn20347(m, b+db, base.I64_extend_i32_u(t))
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
	do = *(*int32)(unsafe.Add(a, _consts[111]))
	if do != 0 {
		goto aW
	}
aX:
	dw = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[dw].(func(*base.Module, int32))(m, ay)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto e
	}
	goto at
aW:
	dp = *(*int32)(unsafe.Add(a, _consts[113]))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto e
	}
	ds = 25704416
	dt = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = dt - dq
	du = 25704452
	dv = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = dv - 1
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
	dI = Fn21152(m, V, U+8)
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
func Fn21813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[117]))
	if A <= 0 {
		goto d
	}
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	Fn21526(m, l0, 9254056, b+128)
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
	Fn21514(m, l0, 8936648, 0)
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
	z = *(*int32)(unsafe.Add(a, _consts[117]))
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
	p = Fn21784(m, l0, l1, 8569414, b+16)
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
	al = *(*int32)(unsafe.Add(a, _consts[117]))
	if al <= 0 {
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9054066
	am = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	Fn21526(m, l0, 9006936, b)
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
	Fn21962(m, l0)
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
	Fn21517(m, l0, 8936858, 0)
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
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	if S <= 0 {
		goto e
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9065370
	T = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	Fn21526(m, l0, 9006936, b+80)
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
	Fn21517(m, l0, 8886888, b - -64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	l = Fn21784(m, l0, l1, 8887145, b+48)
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
	ac = *(*int32)(unsafe.Add(a, _consts[117]))
	if ac <= 0 {
		goto f
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9021219
	ad = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn21526(m, l0, 9006936, b+32)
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
	Fn21517(m, l0, 9102783, 0)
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
	Fn21514(m, l0, 9240264, b+96)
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
	Fn21514(m, l0, 9240264, b+112)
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
	R = *(*int32)(unsafe.Add(a, _consts[117]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[117]))
	if 0 < ab {
		goto B
	}
	goto f
n:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aj <= 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[117]))
	if 0 < ak {
		goto o
	}
	goto c
	goto c
}
func Fn22055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[119]))
	if au <= 0 {
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	Fn21525(m, l0, 8543756, g)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	p = n + 8
	aw = *(*int32)(unsafe.Add(a, _consts[120]))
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
	Fn21426(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ag = 0
	ah = l1
r:
	a3 = *(*int32)(unsafe.Add(a, _consts[121]))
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
	Fn21426(m, ai)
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
	Fn21426(m, aj)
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
	at = *(*int32)(unsafe.Add(a, _consts[119]))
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
	aD = *(*int32)(unsafe.Add(a, _consts[120]))
	h = m.T0[aD].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if h != 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[121]))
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
	aF = Fn21834(m, l0, h, p)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto y
	}
z:
	aX = *(*int32)(unsafe.Add(a, _consts[121]))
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
func Fn22345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22397(m *base.Module, l0 int32) {
	a := m.M
	var t, aa, ab, ac, u, v, w, ad, o, x, g, y, z, ae, af, ag int32
	var ah, j, ai, A, B, aj, ak, C, al, D, h, p, k, am, l, an int32
	var E, ao, ap, F, G, H, aq, ar, I, as, J, i, n, at, K, au int32
	var L, N, O, av, aw, P, Q, R, ax, ay, S, az, T, b, q, r int32
	var c, aA, U, s, aB, V, aC, aD, W, aE, aF, aG, aH, X, Y, aI int32
	var aJ, Z, aK, aL int32
	var d, e, f float64
	t = 0
	aa = m.G0
	m.G0 = aa - 32
	ab = m.G0
	if ab < t {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < ac {
		goto d
	}
e:
	aL = m.G0
	m.G0 = aL + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = l0 + 72
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	w = v + 24
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = ad
	x = t
f:
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(g) <= 3 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 52
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.T0[af].(func(*base.Module, int32))(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u+g<<2)))
	j = ah
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	switch ai {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = 48
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.T0[aI].(func(*base.Module, int32))(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	Z = x + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Z < aK {
		o = o + 84
		x = Z
		goto f
	}
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(u+g<<2)))
	if y != 0 {
		j = y
		goto i
	}
	goto h
a:
	return
l:
	Q = v + 56 + g<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		goto m
	}
	T = R
n:
	b = T
	q = 0
	r = 23813264
o:
	d = float64(1)
	e = *(*float64)(unsafe.Add(a, uint32(r)))
	c = q + j
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	f = float64(8)
	*(*float32)(unsafe.Add(a, uint32(b))) = base.F32_demote_f64(base.F64_div(d, base.F64_mul(base.F64_mul(e, base.F64_convert_i32_u(aA)), f)))
	U = 16
	s = 8
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(c+s))))
	*(*float32)(unsafe.Add(a, uint32(b+U))) = base.F32_demote_f64(base.F64_div(d, base.F64_mul(base.F64_mul(e, base.F64_convert_i32_u(aB)), f)))
	V = 4
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	*(*float32)(unsafe.Add(a, uint32(b+V))) = base.F32_demote_f64(base.F64_div(d, base.F64_mul(base.F64_mul(base.F64_mul(e, base.F64_convert_i32_u(aC)), float64(1.387039845)), f)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+V))))
	*(*float32)(unsafe.Add(a, uint32(b+s))) = base.F32_demote_f64(base.F64_div(d, base.F64_mul(base.F64_mul(base.F64_mul(e, base.F64_convert_i32_u(aD)), float64(1.306562965)), f)))
	W = 12
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	*(*float32)(unsafe.Add(a, uint32(b+W))) = base.F32_demote_f64(base.F64_div(d, base.F64_mul(base.F64_mul(base.F64_mul(e, base.F64_convert_i32_u(aE)), float64(1.175875602)), f)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+10))))
	*(*float32)(unsafe.Add(a, uint32(b+20))) = base.F32_demote_f64(base.F64_div(d, base.F64_mul(base.F64_mul(base.F64_mul(e, base.F64_convert_i32_u(aF)), float64(0.785694958)), f)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c+W))))
	*(*float32)(unsafe.Add(a, uint32(b+24))) = base.F32_demote_f64(base.F64_div(d, base.F64_mul(base.F64_mul(base.F64_mul(e, base.F64_convert_i32_u(aG)), float64(0.5411961)), f)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+14))))
	*(*float32)(unsafe.Add(a, uint32(b+28))) = base.F32_demote_f64(base.F64_div(d, base.F64_mul(base.F64_mul(base.F64_mul(e, base.F64_convert_i32_u(aH)), float64(0.275899379)), f)))
	X = q + U
	if X != 128 {
		b = b + 32
		q = X
		r = r + s
		goto o
	}
	goto b
k:
	G = w + g<<2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto p
	}
	J = H
q:
	i = 0
	n = J
r:
	at = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))))
	K = i + j
	au = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	L = 1024
	N = 11
	*(*int32)(unsafe.Add(a, uint32(n))) = (at*au + L) >> (uint(N) % 32)
	O = 4
	av = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[123]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(K+2))))
	*(*int32)(unsafe.Add(a, uint32(n+O))) = (av*aw + L) >> (uint(N) % 32)
	P = i + O
	if P != 128 {
		i = P
		n = n + 8
		goto r
	}
	goto b
j:
	A = w + g<<2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto s
	}
	D = B
t:
	h = D
	p = -128
u:
	k = p + j
	am = int32(*(*uint16)(unsafe.Add(a, uint32(k+128))))
	l = 3
	*(*int32)(unsafe.Add(a, uint32(h))) = am << (uint(l) % 32)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(k+130))))
	*(*int32)(unsafe.Add(a, uint32(h+4))) = an << (uint(l) % 32)
	E = 8
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(k+132))))
	*(*int32)(unsafe.Add(a, uint32(h+E))) = ao << (uint(l) % 32)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(k+134))))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ap << (uint(l) % 32)
	F = p + E
	if F != 0 {
		h = h + 16
		p = F
		goto u
	}
	goto b
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	C = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	D = C
	goto t
p:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	I = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	J = I
	goto q
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	S = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 256)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	T = S
	goto n
}
func Fn22409(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22413(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22531(m *base.Module, l0 int32) int32 {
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
	Fn22530(m, l0, c, p, i)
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
func Fn22548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	an = Fn22621(m, c+12, am, al, ah, ak)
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
	aV = Fn22620(m, c+12, I, p, 0)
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
	a0 = Fn22620(m, c+12, n, h, e)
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
func Fn22646(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, av, aw, c, ax, ay, L, h, l, N, az, aA, aB, n, v, w int32
	var d, e, i, aC, aD, b, o, O, P, j, Q, p, q, R, r, s int32
	var S, x, T, y, U, z, V, A, B, C, D, W, X, E, Y, Z int32
	var F, aa, t, ab, ac, f, ad, ae, af, aE, ag, ah, aF, u, aG, aH int32
	var G, H, ai, aj, ak, aI, aJ, al, k, am, g, an, ao, I, ap, aq int32
	var J, ar, as, at, au, aK, aL, aM int32
	K = 0
	av = m.G0
	m.G0 = av - 32
	aw = m.G0
	if aw < K {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	switch l1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = 4
	aK = *(*int32)(unsafe.Add(a, uint32(au)))
	m.T0[aK].(func(*base.Module, int32))(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto g
	}
a:
	aM = m.G0
	m.G0 = aM + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 15338
	goto a
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if ay != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 15337
i:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 15336
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < L {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	l = 2
	N = h - l
	az = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	n = aB
	v = K
l:
	w = v << 2
	d = *(*int32)(unsafe.Add(a, uint32(c+16+w)))
	e = *(*int32)(unsafe.Add(a, uint32(w+az)))
	i = *(*int32)(unsafe.Add(a, uint32(w+aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = base.I32_div_s(aC*aD, h)
	o = b * (h + l)
	if o <= 0 {
		goto b
	}
	O = o & 3
	P = 0
	if 4 <= uint32(o) {
		goto m
	}
	V = P
n:
	A = V << 2
	B = d + A
	C = A + e
	D = A + i
	W = O
o:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	E = 4
	Y = W - 1
	if Y != 0 {
		B = B + E
		C = C + E
		D = D + E
		W = Y
		goto o
	}
b:
	if b <= 0 {
		goto c
	}
	Z = 0
	F = 1
	aa = b << (uint(F) % 32)
	if aa <= F {
		goto p
	}
	t = aa
q:
	if t != 1 {
		goto r
	}
	H = Z
s:
	ai = 2
	aj = (H + b*N) << (uint(ai) % 32)
	ak = (H + b*h) << (uint(ai) % 32)
	aI = *(*int32)(unsafe.Add(a, uint32(d+ak)))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aj+d)))
	*(*int32)(unsafe.Add(a, uint32(ak+e))) = aJ
t:
	al = b & 3
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	am = 0
	if 4 <= uint32(b) {
		goto u
	}
	ap = am
v:
	aq = 2
	J = i + (ap<<(uint(aq)%32) - b<<(uint(aq)%32))
	ar = al
w:
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	as = ar - 1
	if as != 0 {
		J = J + 4
		ar = as
		goto w
	}
c:
	at = v + 1
	if at != L {
		n = n + 84
		v = at
		goto l
	}
	goto k
m:
	j = 0
	Q = P
x:
	p = j + e
	q = j + d
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	r = j + i
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	s = 4
	S = *(*int32)(unsafe.Add(a, uint32(q+s)))
	*(*int32)(unsafe.Add(a, uint32(p+s))) = S
	*(*int32)(unsafe.Add(a, uint32(r+s))) = S
	x = 8
	T = *(*int32)(unsafe.Add(a, uint32(q+x)))
	*(*int32)(unsafe.Add(a, uint32(p+x))) = T
	*(*int32)(unsafe.Add(a, uint32(r+x))) = T
	y = 12
	U = *(*int32)(unsafe.Add(a, uint32(q+y)))
	*(*int32)(unsafe.Add(a, uint32(p+y))) = U
	*(*int32)(unsafe.Add(a, uint32(r+y))) = U
	z = Q + s
	if o&2147483644 != z {
		j = j + 16
		Q = z
		goto x
	}
	if O == 0 {
		goto b
	}
	V = z
	goto n
p:
	t = F
	goto q
r:
	ab = b * (N << (uint(l) % 32))
	ac = b * (h << (uint(l) % 32))
	f = 0
	ad = Z
y:
	ae = f + (e + ab)
	af = f + (d + ac)
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE
	ag = f + (ac + e)
	ah = f + (ab + d)
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF
	u = 4
	aG = *(*int32)(unsafe.Add(a, uint32(af+u)))
	*(*int32)(unsafe.Add(a, uint32(ae+u))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(ah+u)))
	*(*int32)(unsafe.Add(a, uint32(ag+u))) = aH
	G = ad + 2
	if t&2147483646 != G {
		f = f + 8
		ad = G
		goto y
	}
	if t&1 == 0 {
		goto t
	}
	H = G
	goto s
u:
	g = i - b<<2
	an = am
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g+12))) = k
	*(*int32)(unsafe.Add(a, uint32(g+8))) = k
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(g+ao))) = k
	I = an + ao
	if b&2147483644 != I {
		g = g + 16
		an = I
		goto z
	}
	if al == 0 {
		goto c
	}
	ap = I
	goto v
g:
	return
}
func Fn22650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, av, aw, c, ax, ay, L, h, l, N, az, aA, aB, n, v, w int32
	var d, e, i, aC, aD, b, o, O, P, j, Q, p, q, R, r, s int32
	var S, x, T, y, U, z, V, A, B, C, D, W, X, E, Y, Z int32
	var F, aa, t, ab, ac, f, ad, ae, af, aE, ag, ah, aF, u, aG, aH int32
	var G, H, ai, aj, ak, aI, aJ, al, k, am, g, an, ao, I, ap, aq int32
	var J, ar, as, at, au, aK, aL, aM int32
	K = 0
	av = m.G0
	m.G0 = av - 32
	aw = m.G0
	if aw < K {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	switch l1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = 4
	aK = *(*int32)(unsafe.Add(a, uint32(au)))
	m.T0[aK].(func(*base.Module, int32))(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto g
	}
a:
	aM = m.G0
	m.G0 = aM + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15342
	goto a
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if ay != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15341
i:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15340
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < L {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	l = 2
	N = h - l
	az = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	n = aB
	v = K
l:
	w = v << 2
	d = *(*int32)(unsafe.Add(a, uint32(c+16+w)))
	e = *(*int32)(unsafe.Add(a, uint32(w+az)))
	i = *(*int32)(unsafe.Add(a, uint32(w+aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = base.I32_div_s(aC*aD, h)
	o = b * (h + l)
	if o <= 0 {
		goto b
	}
	O = o & 3
	P = 0
	if 4 <= uint32(o) {
		goto m
	}
	V = P
n:
	A = V << 2
	B = d + A
	C = A + e
	D = A + i
	W = O
o:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	E = 4
	Y = W - 1
	if Y != 0 {
		B = B + E
		C = C + E
		D = D + E
		W = Y
		goto o
	}
b:
	if b <= 0 {
		goto c
	}
	Z = 0
	F = 1
	aa = b << (uint(F) % 32)
	if aa <= F {
		goto p
	}
	t = aa
q:
	if t != 1 {
		goto r
	}
	H = Z
s:
	ai = 2
	aj = (H + b*N) << (uint(ai) % 32)
	ak = (H + b*h) << (uint(ai) % 32)
	aI = *(*int32)(unsafe.Add(a, uint32(d+ak)))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aj+d)))
	*(*int32)(unsafe.Add(a, uint32(ak+e))) = aJ
t:
	al = b & 3
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	am = 0
	if 4 <= uint32(b) {
		goto u
	}
	ap = am
v:
	aq = 2
	J = i + (ap<<(uint(aq)%32) - b<<(uint(aq)%32))
	ar = al
w:
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	as = ar - 1
	if as != 0 {
		J = J + 4
		ar = as
		goto w
	}
c:
	at = v + 1
	if at != L {
		n = n + 84
		v = at
		goto l
	}
	goto k
m:
	j = 0
	Q = P
x:
	p = j + e
	q = j + d
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	r = j + i
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	s = 4
	S = *(*int32)(unsafe.Add(a, uint32(q+s)))
	*(*int32)(unsafe.Add(a, uint32(p+s))) = S
	*(*int32)(unsafe.Add(a, uint32(r+s))) = S
	x = 8
	T = *(*int32)(unsafe.Add(a, uint32(q+x)))
	*(*int32)(unsafe.Add(a, uint32(p+x))) = T
	*(*int32)(unsafe.Add(a, uint32(r+x))) = T
	y = 12
	U = *(*int32)(unsafe.Add(a, uint32(q+y)))
	*(*int32)(unsafe.Add(a, uint32(p+y))) = U
	*(*int32)(unsafe.Add(a, uint32(r+y))) = U
	z = Q + s
	if o&2147483644 != z {
		j = j + 16
		Q = z
		goto x
	}
	if O == 0 {
		goto b
	}
	V = z
	goto n
p:
	t = F
	goto q
r:
	ab = b * (N << (uint(l) % 32))
	ac = b * (h << (uint(l) % 32))
	f = 0
	ad = Z
y:
	ae = f + (e + ab)
	af = f + (d + ac)
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE
	ag = f + (ac + e)
	ah = f + (ab + d)
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF
	u = 4
	aG = *(*int32)(unsafe.Add(a, uint32(af+u)))
	*(*int32)(unsafe.Add(a, uint32(ae+u))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(ah+u)))
	*(*int32)(unsafe.Add(a, uint32(ag+u))) = aH
	G = ad + 2
	if t&2147483646 != G {
		f = f + 8
		ad = G
		goto y
	}
	if t&1 == 0 {
		goto t
	}
	H = G
	goto s
u:
	g = i - b<<2
	an = am
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g+12))) = k
	*(*int32)(unsafe.Add(a, uint32(g+8))) = k
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(g+ao))) = k
	I = an + ao
	if b&2147483644 != I {
		g = g + 16
		an = I
		goto z
	}
	if al == 0 {
		goto c
	}
	ap = I
	goto v
g:
	return
}
func Fn22654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, av, aw, c, ax, ay, L, h, l, N, az, aA, aB, n, v, w int32
	var d, e, i, aC, aD, b, o, O, P, j, Q, p, q, R, r, s int32
	var S, x, T, y, U, z, V, A, B, C, D, W, X, E, Y, Z int32
	var F, aa, t, ab, ac, f, ad, ae, af, aE, ag, ah, aF, u, aG, aH int32
	var G, H, ai, aj, ak, aI, aJ, al, k, am, g, an, ao, I, ap, aq int32
	var J, ar, as, at, au, aK, aL, aM int32
	K = 0
	av = m.G0
	m.G0 = av - 32
	aw = m.G0
	if aw < K {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	switch l1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = 4
	aK = *(*int32)(unsafe.Add(a, uint32(au)))
	m.T0[aK].(func(*base.Module, int32))(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto g
	}
a:
	aM = m.G0
	m.G0 = aM + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15346
	goto a
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if ay != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15345
i:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15344
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < L {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	l = 2
	N = h - l
	az = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	n = aB
	v = K
l:
	w = v << 2
	d = *(*int32)(unsafe.Add(a, uint32(c+16+w)))
	e = *(*int32)(unsafe.Add(a, uint32(w+az)))
	i = *(*int32)(unsafe.Add(a, uint32(w+aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = base.I32_div_s(aC*aD, h)
	o = b * (h + l)
	if o <= 0 {
		goto b
	}
	O = o & 3
	P = 0
	if 4 <= uint32(o) {
		goto m
	}
	V = P
n:
	A = V << 2
	B = d + A
	C = A + e
	D = A + i
	W = O
o:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(D))) = X
	E = 4
	Y = W - 1
	if Y != 0 {
		B = B + E
		C = C + E
		D = D + E
		W = Y
		goto o
	}
b:
	if b <= 0 {
		goto c
	}
	Z = 0
	F = 1
	aa = b << (uint(F) % 32)
	if aa <= F {
		goto p
	}
	t = aa
q:
	if t != 1 {
		goto r
	}
	H = Z
s:
	ai = 2
	aj = (H + b*N) << (uint(ai) % 32)
	ak = (H + b*h) << (uint(ai) % 32)
	aI = *(*int32)(unsafe.Add(a, uint32(d+ak)))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aj+d)))
	*(*int32)(unsafe.Add(a, uint32(ak+e))) = aJ
t:
	al = b & 3
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	am = 0
	if 4 <= uint32(b) {
		goto u
	}
	ap = am
v:
	aq = 2
	J = i + (ap<<(uint(aq)%32) - b<<(uint(aq)%32))
	ar = al
w:
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	as = ar - 1
	if as != 0 {
		J = J + 4
		ar = as
		goto w
	}
c:
	at = v + 1
	if at != L {
		n = n + 84
		v = at
		goto l
	}
	goto k
m:
	j = 0
	Q = P
x:
	p = j + e
	q = j + d
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	r = j + i
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	s = 4
	S = *(*int32)(unsafe.Add(a, uint32(q+s)))
	*(*int32)(unsafe.Add(a, uint32(p+s))) = S
	*(*int32)(unsafe.Add(a, uint32(r+s))) = S
	x = 8
	T = *(*int32)(unsafe.Add(a, uint32(q+x)))
	*(*int32)(unsafe.Add(a, uint32(p+x))) = T
	*(*int32)(unsafe.Add(a, uint32(r+x))) = T
	y = 12
	U = *(*int32)(unsafe.Add(a, uint32(q+y)))
	*(*int32)(unsafe.Add(a, uint32(p+y))) = U
	*(*int32)(unsafe.Add(a, uint32(r+y))) = U
	z = Q + s
	if o&2147483644 != z {
		j = j + 16
		Q = z
		goto x
	}
	if O == 0 {
		goto b
	}
	V = z
	goto n
p:
	t = F
	goto q
r:
	ab = b * (N << (uint(l) % 32))
	ac = b * (h << (uint(l) % 32))
	f = 0
	ad = Z
y:
	ae = f + (e + ab)
	af = f + (d + ac)
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE
	ag = f + (ac + e)
	ah = f + (ab + d)
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF
	u = 4
	aG = *(*int32)(unsafe.Add(a, uint32(af+u)))
	*(*int32)(unsafe.Add(a, uint32(ae+u))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(ah+u)))
	*(*int32)(unsafe.Add(a, uint32(ag+u))) = aH
	G = ad + 2
	if t&2147483646 != G {
		f = f + 8
		ad = G
		goto y
	}
	if t&1 == 0 {
		goto t
	}
	H = G
	goto s
u:
	g = i - b<<2
	an = am
z:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g+12))) = k
	*(*int32)(unsafe.Add(a, uint32(g+8))) = k
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(g+ao))) = k
	I = an + ao
	if b&2147483644 != I {
		g = g + 16
		an = I
		goto z
	}
	if al == 0 {
		goto c
	}
	ap = I
	goto v
g:
	return
}
func Fn23619(m *base.Module, l0 int32, l1 int32) float64 {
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
	au = Fn23620(m, l0)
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
func Fn23644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cw = Fn26726(m, A, aG, B)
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
	cB = Fn26726(m, D, aN, E)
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
	cI = Fn26726(m, G, aX, H)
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
	cN = Fn26726(m, J, a4, K)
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
	cS = Fn26726(m, N, bb, O)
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
	dd = Fn26726(m, Q, bo, R)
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
	di = Fn26726(m, T, bv, U)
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
	dn = Fn26726(m, W, bC, X)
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
	ds = Fn26726(m, Z, bJ, aa)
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
	bV = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[124])))
	x = bV + ao
l:
	bW = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[125])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[124])))
	y = bX + av
m:
	bY = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[125])))
	aw = bY
bs:
	bZ = Fn28015(m, ap, aw)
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
	al = 9357320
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
	as = 9357320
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
func Fn23655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	T = Fn25472(m, 464)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if T == 0 {
		goto k
	}
	U = Fn23696(m, T, l0, l4)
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
	bJ = Fn26703(m, c+12, 0, i+12, bI)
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
	bO = Fn26703(m, c+76, 0, j+12, O)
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
	bR = Fn26753(m, l3, c+76, ay, aA)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn26714(m, c+76)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn26714(m, c+12)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
E:
	Fn23273(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23910780
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 24309316
	Fn26696(m, b+36)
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
	*(*int32)(unsafe.Add(a, uint32(Y))) = 23914528
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 23913264
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(a4)
	Z = 23911688
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Z
	f = b + 248
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(r)
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(f))) = 23912744
	a6 = Fn23775(m, b+332)
	a = m.M
	s = b + 344
	a7 = 17
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(a7)
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(s))) = 23905156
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
	a8 = Fn23697(m, b, l0, t, l4)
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
	bk = Fn23650(m, b)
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
	br = Fn26703(m, c+12, 0, g+12, bq)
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
	bv = Fn26703(m, c+76, 0, h+12, G)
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
	by = Fn26753(m, l3, c+76, an, ap)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn26714(m, c+76)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn26714(m, c+12)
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
func Fn23718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn26873(m, d, 8544628, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn26859(m, d, 9000279, d, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn26859(m, d, 8525779, d, l0)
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
	Fn26834(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn26834(m, d)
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
		U = 9357320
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
	aP = Fn26859(m, d, V, c, b+228)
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
	aT = Fn26859(m, c, 8463379, c, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn26859(m, c, l2, c, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn26859(m, c, l3, c, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 24309316
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = Fn26849(m, c, X, b+100, l0)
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
	Fn26696(m, b+164)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
n:
	a6 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Z = Fn26849(m, c, 1, b+36, l0)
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
	Fn26696(m, b+100)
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
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23912284
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(be)
	aa = 8
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 24309316
	bO = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO
	Fn26754(m, b+36, b+aa)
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
	bn = Fn26714(m, b+36)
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
	br = Fn25470(m, l0+8, b+164, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 23912284
	bt = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 24309316
	bP = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	Fn26754(m, b+36, b)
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
	bC = Fn26714(m, b+36)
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
	bG = Fn25470(m, l0 - -64, b+100, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
f:
	bI = Fn26714(m, b+100)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn26714(m, b+164)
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
	aR = Fn26859(m, d, 8454427, c, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn26706(m, b+164, 1, b+36, a2)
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
	Fn26706(m, b+100, 1, b+456, a9)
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
	bl = Fn26959(m, B+ag)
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
	bA = Fn26959(m, O+aw)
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
func Fn24145(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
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
	Z = Fn26563(m, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	Fn24144(m, l0, b+140)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = x
	Fn26564(m, w)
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
	Fn24984(m, l3, ah)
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
	Fn24984(m, l3, aw)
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
	Fn24984(m, l3, U)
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
	K = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	Fn24945(m, h, b+76)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn24945(m, i, b+12)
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
	aL = Fn28009(m, S, R, s<<1)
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
	a4 = Fn26714(m, b+12)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn26714(m, b+76)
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
	Fn24987(m, l3, aW)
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
	Fn24988(m, l3, a1)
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
func Fn24675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = Fn25472(m, 92)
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
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = s
	H = 65533
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(H)
	Fn26696(m, g+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	o = Fn23951(m, l1, l2+2426, 0, l3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 23914328
	e = b + 504
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23910404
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 23910404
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 24309316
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
	Fn26754(m, b+36, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn23867(m, b+36, b+376, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn26714(m, b+36)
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
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 23914328
	as = Fn23597(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn23597(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn26714(m, t)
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
	W = int32(*(*uint16)(unsafe.Add(a, _consts[126])))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(W)
	z = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(z)
	Fn23705(m, b+364, b+376, l1)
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
	c = Fn23834(m, b+36)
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
	C = Fn23035(m, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn23837(m, c, ac, C, 1, 0, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn23502(m, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = Fn25472(m, 20)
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
	aq = Fn23856(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3
	*(*int32)(unsafe.Add(a, uint32(k))) = 23912688
	ai = Fn23839(m, c, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ai
	ak = Fn23839(m, c, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	am = Fn23839(m, c, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	ao = Fn23839(m, c, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	goto l
}
func Fn27033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aD = Fn26695(m, l0, b+6, 0, 1)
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
	aG = Fn26753(m, l0, l4, W, Y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(aI)
	aJ = Fn26695(m, l0, b+8, 0, 1)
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
	aQ = Fn26695(m, l0, b+10, 0, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aS)
	aT = Fn26695(m, aQ, b+12, 0, 1)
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
	Fn27029(m, l0, l1)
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
	ba = Fn26725(m, l4, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if l1 != 39 {
		goto b
	}
	bc = Fn26725(m, l4, 39)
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
	am = Fn26695(m, l0, b+2, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ao)
	ap = Fn26695(m, am, b+4, 0, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	k = 0
	ar = Fn26711(m, l4, k, 2, k, k, k)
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
	aY = Fn26725(m, l0, 32)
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
	a1 = Fn26725(m, l0, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
K:
	be = Fn26725(m, l0, l1)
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
	a5 = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn26725(m, l0, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
I:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[128]))))
	ag = int32(uint32(a9)>>2) & 1
	goto J
}
func Fn27388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bj, b, bk, bl, bm, bn, bo, bp, bq, br, a5, a6, a7, a8, n, o int32
	var p, bs, q, r, c, bt, s, t, bu, u, v, bv, w, x, y, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, a9 int32
	var ba, z, A, B, bM, C, D, d, bN, E, F, bO, G, H, bP, I int32
	var J, K, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, k, l, L, N, O, b6, P, Q, e, b7, R, S, b8, T int32
	var U, b9, V, W, X, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, bb, bc, Y, Z, aa, cq, ab, ac, f, cr, ad int32
	var ae, cs, af, ag, ct, ah, ai, aj, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, bd, be, ak, al, am, cK, an, ao int32
	var g, cL, ap, aq, cM, ar, as, cN, at, au, av, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, bf, bg, aw, ax, ay int32
	var c4, az, aA, h, c5, aB, aC, c6, aD, aE, c7, aF, aG, aH, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, aI, aJ int32
	var aK, do, aL, aM, i, dp, aN, aO, dq, aP, aQ, dr, aR, aS, aT, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, aU int32
	var aV, dI, aW, aX, j, dJ, aY, aZ, dK, a0, a1, dL, a2, a3, a4, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, bh, d7, d8, bi, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, eX int64
	bj = m.G0
	b = bj - 288
	m.G0 = b
	bk = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = l1 + 120
	ea = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ea
	a6 = l1 + 112
	eb = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eb
	a7 = l1 + 96
	ec = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ec
	a8 = l1 + 104
	ed = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ef
	n = b + 256
	o = b + 240
	p = b + 224
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	r = 22
	c = 1020
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(r)%32))&c)+uint32(_consts[129])))
	s = *(*int32)(unsafe.Add(a, uint32(o)+8))
	t = 14
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(t)%32))&c)+uint32(_consts[130])))
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = 6
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(v)%32))&c)+uint32(_consts[131])))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = 255
	y = 2
	bw = *(*int32)(unsafe.Add(a, uint32(w&x<<(uint(y)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(n))) = bs ^ (bt ^ (bu ^ (bv ^ bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(r)%32))&c)+uint32(_consts[129])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(t)%32))&c)+uint32(_consts[130])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(v)%32))&c)+uint32(_consts[131])))
	bB = *(*int32)(unsafe.Add(a, uint32(u&x<<(uint(y)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bx ^ (by ^ (bz ^ (bA ^ bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(r)%32))&c)+uint32(_consts[129])))
	bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(t)%32))&c)+uint32(_consts[130])))
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(v)%32))&c)+uint32(_consts[131])))
	bG = *(*int32)(unsafe.Add(a, uint32(s&x<<(uint(y)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bC ^ (bD ^ (bE ^ (bF ^ bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(r)%32))&c)+uint32(_consts[129])))
	bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(t)%32))&c)+uint32(_consts[130])))
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(v)%32))&c)+uint32(_consts[131])))
	bL = *(*int32)(unsafe.Add(a, uint32(q&x<<(uint(y)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bH ^ (bI ^ (bJ ^ (bK ^ bL)))
	eg = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(a5))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(a6))) = eh
	a9 = l1 + 80
	ei = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ei
	ba = l1 + 88
	ej = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = el
	z = b + 256
	A = b + 208
	B = b + 192
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(A)+12))
	D = 22
	d = 1020
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(D)%32))&d)+uint32(_consts[129])))
	E = *(*int32)(unsafe.Add(a, uint32(A)+8))
	F = 14
	bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(F)%32))&d)+uint32(_consts[130])))
	G = *(*int32)(unsafe.Add(a, uint32(A)+4))
	H = 6
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(H)%32))&d)+uint32(_consts[131])))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	J = 255
	K = 2
	bQ = *(*int32)(unsafe.Add(a, uint32(I&J<<(uint(K)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(z))) = bM ^ (bN ^ (bO ^ (bP ^ bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(D)%32))&d)+uint32(_consts[129])))
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(F)%32))&d)+uint32(_consts[130])))
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(H)%32))&d)+uint32(_consts[131])))
	bV = *(*int32)(unsafe.Add(a, uint32(G&J<<(uint(K)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bR ^ (bS ^ (bT ^ (bU ^ bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(D)%32))&d)+uint32(_consts[129])))
	bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(F)%32))&d)+uint32(_consts[130])))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(H)%32))&d)+uint32(_consts[131])))
	b0 = *(*int32)(unsafe.Add(a, uint32(E&J<<(uint(K)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bW ^ (bX ^ (bY ^ (bZ ^ b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(D)%32))&d)+uint32(_consts[129])))
	b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(F)%32))&d)+uint32(_consts[130])))
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(H)%32))&d)+uint32(_consts[131])))
	b5 = *(*int32)(unsafe.Add(a, uint32(C&J<<(uint(K)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b1 ^ (b2 ^ (b3 ^ (b4 ^ b5)))
	em = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(a8))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(a7))) = en
	k = l1 - -64
	eo = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eo
	l = l1 + 72
	ep = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = er
	L = b + 256
	N = b + 176
	O = b + 160
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Q = 22
	e = 1020
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Q)%32))&e)+uint32(_consts[129])))
	R = *(*int32)(unsafe.Add(a, uint32(N)+8))
	S = 14
	b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(S)%32))&e)+uint32(_consts[130])))
	T = *(*int32)(unsafe.Add(a, uint32(N)+4))
	U = 6
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(U)%32))&e)+uint32(_consts[131])))
	V = *(*int32)(unsafe.Add(a, uint32(N)))
	W = 255
	X = 2
	ca = *(*int32)(unsafe.Add(a, uint32(V&W<<(uint(X)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(L))) = b6 ^ (b7 ^ (b8 ^ (b9 ^ ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Q)%32))&e)+uint32(_consts[129])))
	cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(S)%32))&e)+uint32(_consts[130])))
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(U)%32))&e)+uint32(_consts[131])))
	cf = *(*int32)(unsafe.Add(a, uint32(T&W<<(uint(X)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cb ^ (cc ^ (cd ^ (ce ^ cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(Q)%32))&e)+uint32(_consts[129])))
	ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(S)%32))&e)+uint32(_consts[130])))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(U)%32))&e)+uint32(_consts[131])))
	ck = *(*int32)(unsafe.Add(a, uint32(R&W<<(uint(X)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cg ^ (ch ^ (ci ^ (cj ^ ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(Q)%32))&e)+uint32(_consts[129])))
	cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(S)%32))&e)+uint32(_consts[130])))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(U)%32))&e)+uint32(_consts[131])))
	cp = *(*int32)(unsafe.Add(a, uint32(P&W<<(uint(X)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cl ^ (cm ^ (cn ^ (co ^ cp)))
	es = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(ba))) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(a9))) = et
	bb = l1 + 48
	eu = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eu
	bc = l1 + 56
	ev = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ex
	Y = b + 256
	Z = b + 144
	aa = b + 128
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ac = 22
	f = 1020
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ac)%32))&f)+uint32(_consts[129])))
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ae = 14
	cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ae)%32))&f)+uint32(_consts[130])))
	af = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ag = 6
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ag)%32))&f)+uint32(_consts[131])))
	ah = *(*int32)(unsafe.Add(a, uint32(Z)))
	ai = 255
	aj = 2
	cu = *(*int32)(unsafe.Add(a, uint32(ah&ai<<(uint(aj)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq ^ (cr ^ (cs ^ (ct ^ cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ac)%32))&f)+uint32(_consts[129])))
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ae)%32))&f)+uint32(_consts[130])))
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ag)%32))&f)+uint32(_consts[131])))
	cz = *(*int32)(unsafe.Add(a, uint32(af&ai<<(uint(aj)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cv ^ (cw ^ (cx ^ (cy ^ cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ac)%32))&f)+uint32(_consts[129])))
	cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ae)%32))&f)+uint32(_consts[130])))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(ag)%32))&f)+uint32(_consts[131])))
	cE = *(*int32)(unsafe.Add(a, uint32(ad&ai<<(uint(aj)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cA ^ (cB ^ (cC ^ (cD ^ cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(ac)%32))&f)+uint32(_consts[129])))
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(ae)%32))&f)+uint32(_consts[130])))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ag)%32))&f)+uint32(_consts[131])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ab&ai<<(uint(aj)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cF ^ (cG ^ (cH ^ (cI ^ cJ)))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(k))) = ez
	bd = l1 + 32
	eA = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eA
	be = l1 + 40
	eB = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eD
	ak = b + 256
	al = b + 112
	am = b + 96
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ao = 22
	g = 1020
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ao)%32))&g)+uint32(_consts[129])))
	ap = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aq = 14
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(aq)%32))&g)+uint32(_consts[130])))
	ar = *(*int32)(unsafe.Add(a, uint32(al)+4))
	as = 6
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(as)%32))&g)+uint32(_consts[131])))
	at = *(*int32)(unsafe.Add(a, uint32(al)))
	au = 255
	av = 2
	cO = *(*int32)(unsafe.Add(a, uint32(at&au<<(uint(av)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK ^ (cL ^ (cM ^ (cN ^ cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ao)%32))&g)+uint32(_consts[129])))
	cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(aq)%32))&g)+uint32(_consts[130])))
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(as)%32))&g)+uint32(_consts[131])))
	cT = *(*int32)(unsafe.Add(a, uint32(ar&au<<(uint(av)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cP ^ (cQ ^ (cR ^ (cS ^ cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(ao)%32))&g)+uint32(_consts[129])))
	cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aq)%32))&g)+uint32(_consts[130])))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(as)%32))&g)+uint32(_consts[131])))
	cY = *(*int32)(unsafe.Add(a, uint32(ap&au<<(uint(av)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cU ^ (cV ^ (cW ^ (cX ^ cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(ao)%32))&g)+uint32(_consts[129])))
	c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(aq)%32))&g)+uint32(_consts[130])))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(as)%32))&g)+uint32(_consts[131])))
	c3 = *(*int32)(unsafe.Add(a, uint32(an&au<<(uint(av)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cZ ^ (c0 ^ (c1 ^ (c2 ^ c3)))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(bc))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(bb))) = eF
	bf = l1 + 16
	eG = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	bg = l1 + 24
	eH = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eJ
	aw = b + 256
	ax = b + 80
	ay = b - -64
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	aA = 22
	h = 1020
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aA)%32))&h)+uint32(_consts[129])))
	aB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aC = 14
	c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aC)%32))&h)+uint32(_consts[130])))
	aD = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	aE = 6
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aE)%32))&h)+uint32(_consts[131])))
	aF = *(*int32)(unsafe.Add(a, uint32(ax)))
	aG = 255
	aH = 2
	c8 = *(*int32)(unsafe.Add(a, uint32(aF&aG<<(uint(aH)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aw))) = c4 ^ (c5 ^ (c6 ^ (c7 ^ c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aA)%32))&h)+uint32(_consts[129])))
	db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aC)%32))&h)+uint32(_consts[130])))
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aE)%32))&h)+uint32(_consts[131])))
	dd = *(*int32)(unsafe.Add(a, uint32(aD&aG<<(uint(aH)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = c9 ^ (da ^ (db ^ (dc ^ dd)))
	de = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aA)%32))&h)+uint32(_consts[129])))
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aC)%32))&h)+uint32(_consts[130])))
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aE)%32))&h)+uint32(_consts[131])))
	di = *(*int32)(unsafe.Add(a, uint32(aB&aG<<(uint(aH)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = de ^ (df ^ (dg ^ (dh ^ di)))
	dj = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>(uint(aA)%32))&h)+uint32(_consts[129])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aD)>>(uint(aC)%32))&h)+uint32(_consts[130])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>(uint(aE)%32))&h)+uint32(_consts[131])))
	dn = *(*int32)(unsafe.Add(a, uint32(az&aG<<(uint(aH)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = dj ^ (dk ^ (dl ^ (dm ^ dn)))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(be))) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(bd))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eP
	aI = b + 256
	aJ = b + 48
	aK = b + 32
	do = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aM = 22
	i = 1020
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aM)%32))&i)+uint32(_consts[129])))
	aN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aO = 14
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aO)%32))&i)+uint32(_consts[130])))
	aP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aQ = 6
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aQ)%32))&i)+uint32(_consts[131])))
	aR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aS = 255
	aT = 2
	ds = *(*int32)(unsafe.Add(a, uint32(aR&aS<<(uint(aT)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aI))) = do ^ (dp ^ (dq ^ (dr ^ ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aM)%32))&i)+uint32(_consts[129])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aO)%32))&i)+uint32(_consts[130])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aQ)%32))&i)+uint32(_consts[131])))
	dx = *(*int32)(unsafe.Add(a, uint32(aP&aS<<(uint(aT)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = dt ^ (du ^ (dv ^ (dw ^ dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aM)%32))&i)+uint32(_consts[129])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aO)%32))&i)+uint32(_consts[130])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aL)>>(uint(aQ)%32))&i)+uint32(_consts[131])))
	dC = *(*int32)(unsafe.Add(a, uint32(aN&aS<<(uint(aT)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dy ^ (dz ^ (dA ^ (dB ^ dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(aM)%32))&i)+uint32(_consts[129])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(aO)%32))&i)+uint32(_consts[130])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(aQ)%32))&i)+uint32(_consts[131])))
	dH = *(*int32)(unsafe.Add(a, uint32(aL&aS<<(uint(aT)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dD ^ (dE ^ (dF ^ (dG ^ dH)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(bg))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(bf))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	aU = b + 256
	aV = b + 16
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = 22
	j = 1020
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aX)%32))&j)+uint32(_consts[129])))
	aY = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aZ = 14
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aZ)%32))&j)+uint32(_consts[130])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	a1 = 6
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(a1)%32))&j)+uint32(_consts[131])))
	a2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	a3 = 255
	a4 = 2
	dM = *(*int32)(unsafe.Add(a, uint32(a2&a3<<(uint(a4)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dI ^ (dJ ^ (dK ^ (dL ^ dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(aX)%32))&j)+uint32(_consts[129])))
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aZ)%32))&j)+uint32(_consts[130])))
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(a1)%32))&j)+uint32(_consts[131])))
	dR = *(*int32)(unsafe.Add(a, uint32(a0&a3<<(uint(a4)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = dN ^ (dO ^ (dP ^ (dQ ^ dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aX)%32))&j)+uint32(_consts[129])))
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(aZ)%32))&j)+uint32(_consts[130])))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(a1)%32))&j)+uint32(_consts[131])))
	dW = *(*int32)(unsafe.Add(a, uint32(aY&a3<<(uint(a4)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = dS ^ (dT ^ (dU ^ (dV ^ dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aX)%32))&j)+uint32(_consts[129])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aZ)%32))&j)+uint32(_consts[130])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a1)%32))&j)+uint32(_consts[131])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aW&a3<<(uint(a4)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dX ^ (dY ^ (dZ ^ (d0 ^ d1)))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l1))) = eX
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bq ^ d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bp ^ d3
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bo ^ d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = br ^ d5
	d6 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bn ^ d6
	bh = l1 + 68
	d7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bm ^ d7
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bl ^ d8
	bi = l1 + 76
	d9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk ^ d9
	m.G0 = b + 288
	return
}
func Fn27426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b0, b, by, b1, c, b2, bz, bA, r, bv, s, b3, bw, t, bB, bx int32
	var b4, b5, bC, b6, b7, bD, b8, bE, bF, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, u, v, w, cx, x, y, d, cy, z, A, cz, B, C, cA, D int32
	var E, F, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, G, H, I, cR, J, K, e, cS, L, N, cT, O, P, cU int32
	var Q, R, S, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, T, U, V, db, W, X, f, dc, Y, Z, dd, aa, ab int32
	var de, ac, ad, ae, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, af, ag, ah, dv, ai, aj, g, dw, ak, al, dx, am int32
	var an, dy, ao, ap, aq, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, ar, as, at, dP, au, av, h, dQ, aw, ax, dR int32
	var ay, az, dS, aA, aB, aC, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, aD, aE, aF, d9, aG, aH, i, ea, aI, aJ int32
	var eb, aK, aL, ec, aM, aN, aO, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, aP, aQ, aR, et, aS, aT, j, eu, aU int32
	var aV, ev, aW, aX, ew, aY, aZ, a0, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, a1, a2, a3, eN, a4, a5, k, eO int32
	var a6, a7, eP, a8, a9, eQ, ba, bb, bc, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, bd, be, bf, e7, bg, bh, l int32
	var e8, bi, bj, e9, bk, bl, fa, bm, bn, bo, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, bp, o, bq, fr, br, p int32
	var n, fs, bs, ft, bt, fu, bu, q, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, bG, bH, f4, f5, bI, bJ, f6, f7, bK, bL, f8, f9, bM int64
	var bN, ga, gb, bO, bP, gc, gd, bQ, bR, ge, gf, bS, bT, gg, gh, bU int64
	var bV, gi, gj, bW, bX, gk, gl, bY, bZ int64
	b0 = m.G0
	b = b0 - 528
	m.G0 = b
	by = b + 320
	b1 = m.G0
	c = b1 - 176
	m.G0 = c
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	bz = 4
	fL = *(*int64)(unsafe.Add(a, uint32(l2+bz)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fL
	bA = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	r = c
	bv = bA
	s = bz
	for {
		if s&3 != 0 {
			bD = bv
		} else {
			b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>2))+uint32(_consts[133]))))
			bw = 24
			t = base.I32_rotl(bv, bw)
			bB = 8
			bx = 255
			b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(bB)%32))&bx)+uint32(_consts[134]))))
			b5 = int32(*(*uint8)(unsafe.Add(a, uint32(t&bx)+uint32(_consts[134]))))
			bC = 16
			b6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(bC)%32))&bx)+uint32(_consts[134]))))
			b7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(bw)%32)))+uint32(_consts[134]))))
			bD = b3 ^ (b4<<(uint(bB)%32) | b5 | b6<<(uint(bC)%32) | b7<<(uint(bw)%32))
		}
		b8 = *(*int32)(unsafe.Add(a, uint32(r)))
		bE = bD ^ b8
		*(*int32)(unsafe.Add(a, uint32(r+16))) = bE
		bF = s + 1
		if bF != 44 {
			r = r + 4
			bv = bE
			s = bF
			continue
		}
		break
		break
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(by))) = b9
	fM = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(b+324))) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b+332))) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b+340))) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b+348))) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b+356))) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b+364))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b+372))) = fS
	ca = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b+380))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(by - -64))) = cb
	fT = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b+388))) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(b+396))) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b+404))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(b+412))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(b+420))) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(b+428))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(b+436))) = fZ
	cc = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(b+444))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b+448))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(b+452))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(b+456))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b+460))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b+464))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(b+468))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b+472))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b+476))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(b+480))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(b+484))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(b+488))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(b+492))) = co
	m.G0 = c + 176
	cp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	cq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cp ^ cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+320))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cr ^ cs
	ct = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cu = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = ct ^ cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+328))
	cw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cv ^ cw
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f3
	u = b + 496
	v = b + 304
	w = b + 288
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(v)+12))
	y = 22
	d = 1020
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(y)%32))&d)+uint32(_consts[129])))
	z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	A = 14
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(A)%32))&d)+uint32(_consts[130])))
	B = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = 6
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(C)%32))&d)+uint32(_consts[131])))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	E = 255
	F = 2
	cB = *(*int32)(unsafe.Add(a, uint32(D&E<<(uint(F)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(u))) = cx ^ (cy ^ (cz ^ (cA ^ cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(y)%32))&d)+uint32(_consts[129])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(A)%32))&d)+uint32(_consts[130])))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(C)%32))&d)+uint32(_consts[131])))
	cG = *(*int32)(unsafe.Add(a, uint32(B&E<<(uint(F)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cC ^ (cD ^ (cE ^ (cF ^ cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(y)%32))&d)+uint32(_consts[129])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(A)%32))&d)+uint32(_consts[130])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(C)%32))&d)+uint32(_consts[131])))
	cL = *(*int32)(unsafe.Add(a, uint32(z&E<<(uint(F)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cH ^ (cI ^ (cJ ^ (cK ^ cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(y)%32))&d)+uint32(_consts[129])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(A)%32))&d)+uint32(_consts[130])))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(C)%32))&d)+uint32(_consts[131])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x&E<<(uint(F)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cM ^ (cN ^ (cO ^ (cP ^ cQ)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bG
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f5
	G = b + 496
	H = b + 272
	I = b + 256
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(H)+12))
	K = 22
	e = 1020
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(K)%32))&e)+uint32(_consts[129])))
	L = *(*int32)(unsafe.Add(a, uint32(H)+8))
	N = 14
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(N)%32))&e)+uint32(_consts[130])))
	O = *(*int32)(unsafe.Add(a, uint32(H)+4))
	P = 6
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(P)%32))&e)+uint32(_consts[131])))
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	R = 255
	S = 2
	cV = *(*int32)(unsafe.Add(a, uint32(Q&R<<(uint(S)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(G))) = cR ^ (cS ^ (cT ^ (cU ^ cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(K)%32))&e)+uint32(_consts[129])))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(N)%32))&e)+uint32(_consts[130])))
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(P)%32))&e)+uint32(_consts[131])))
	c0 = *(*int32)(unsafe.Add(a, uint32(O&R<<(uint(S)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cW ^ (cX ^ (cY ^ (cZ ^ c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(K)%32))&e)+uint32(_consts[129])))
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(N)%32))&e)+uint32(_consts[130])))
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(P)%32))&e)+uint32(_consts[131])))
	c5 = *(*int32)(unsafe.Add(a, uint32(L&R<<(uint(S)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = c1 ^ (c2 ^ (c3 ^ (c4 ^ c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&e)+uint32(_consts[129])))
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&e)+uint32(_consts[130])))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(P)%32))&e)+uint32(_consts[131])))
	da = *(*int32)(unsafe.Add(a, uint32(J&R<<(uint(S)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c6 ^ (c7 ^ (c8 ^ (c9 ^ da)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bI
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f7
	T = b + 496
	U = b + 240
	V = b + 224
	db = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(U)+12))
	X = 22
	f = 1020
	dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(X)%32))&f)+uint32(_consts[129])))
	Y = *(*int32)(unsafe.Add(a, uint32(U)+8))
	Z = 14
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&f)+uint32(_consts[130])))
	aa = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ab = 6
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ab)%32))&f)+uint32(_consts[131])))
	ac = *(*int32)(unsafe.Add(a, uint32(U)))
	ad = 255
	ae = 2
	df = *(*int32)(unsafe.Add(a, uint32(ac&ad<<(uint(ae)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(T))) = db ^ (dc ^ (dd ^ (de ^ df)))
	dg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(X)%32))&f)+uint32(_consts[129])))
	di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(Z)%32))&f)+uint32(_consts[130])))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ab)%32))&f)+uint32(_consts[131])))
	dk = *(*int32)(unsafe.Add(a, uint32(aa&ad<<(uint(ae)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dg ^ (dh ^ (di ^ (dj ^ dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(X)%32))&f)+uint32(_consts[129])))
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(Z)%32))&f)+uint32(_consts[130])))
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(ab)%32))&f)+uint32(_consts[131])))
	dp = *(*int32)(unsafe.Add(a, uint32(Y&ad<<(uint(ae)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = dl ^ (dm ^ (dn ^ (do ^ dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(X)%32))&f)+uint32(_consts[129])))
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&f)+uint32(_consts[130])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ab)%32))&f)+uint32(_consts[131])))
	du = *(*int32)(unsafe.Add(a, uint32(W&ad<<(uint(ae)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = dq ^ (dr ^ (ds ^ (dt ^ du)))
	bK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bK
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f9
	af = b + 496
	ag = b + 208
	ah = b + 192
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aj = 22
	g = 1020
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(aj)%32))&g)+uint32(_consts[129])))
	ak = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	al = 14
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&g)+uint32(_consts[130])))
	am = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	an = 6
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(an)%32))&g)+uint32(_consts[131])))
	ao = *(*int32)(unsafe.Add(a, uint32(ag)))
	ap = 255
	aq = 2
	dz = *(*int32)(unsafe.Add(a, uint32(ao&ap<<(uint(aq)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(af))) = dv ^ (dw ^ (dx ^ (dy ^ dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(aj)%32))&g)+uint32(_consts[129])))
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(al)%32))&g)+uint32(_consts[130])))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(an)%32))&g)+uint32(_consts[131])))
	dE = *(*int32)(unsafe.Add(a, uint32(am&ap<<(uint(aq)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = dA ^ (dB ^ (dC ^ (dD ^ dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(aj)%32))&g)+uint32(_consts[129])))
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(al)%32))&g)+uint32(_consts[130])))
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(an)%32))&g)+uint32(_consts[131])))
	dJ = *(*int32)(unsafe.Add(a, uint32(ak&ap<<(uint(aq)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = dF ^ (dG ^ (dH ^ (dI ^ dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(aj)%32))&g)+uint32(_consts[129])))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&g)+uint32(_consts[130])))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(an)%32))&g)+uint32(_consts[131])))
	dO = *(*int32)(unsafe.Add(a, uint32(ai&ap<<(uint(aq)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dK ^ (dL ^ (dM ^ (dN ^ dO)))
	bM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bM
	ga = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gb
	ar = b + 496
	as = b + 176
	at = b + 160
	dP = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(as)+12))
	av = 22
	h = 1020
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(av)%32))&h)+uint32(_consts[129])))
	aw = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ax = 14
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&h)+uint32(_consts[130])))
	ay = *(*int32)(unsafe.Add(a, uint32(as)+4))
	az = 6
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(az)%32))&h)+uint32(_consts[131])))
	aA = *(*int32)(unsafe.Add(a, uint32(as)))
	aB = 255
	aC = 2
	dT = *(*int32)(unsafe.Add(a, uint32(aA&aB<<(uint(aC)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP ^ (dQ ^ (dR ^ (dS ^ dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(av)%32))&h)+uint32(_consts[129])))
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ax)%32))&h)+uint32(_consts[130])))
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(az)%32))&h)+uint32(_consts[131])))
	dY = *(*int32)(unsafe.Add(a, uint32(ay&aB<<(uint(aC)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = dU ^ (dV ^ (dW ^ (dX ^ dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(av)%32))&h)+uint32(_consts[129])))
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(ax)%32))&h)+uint32(_consts[130])))
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(az)%32))&h)+uint32(_consts[131])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aw&aB<<(uint(aC)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = dZ ^ (d0 ^ (d1 ^ (d2 ^ d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&h)+uint32(_consts[129])))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ax)%32))&h)+uint32(_consts[130])))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(az)%32))&h)+uint32(_consts[131])))
	d8 = *(*int32)(unsafe.Add(a, uint32(au&aB<<(uint(aC)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = d4 ^ (d5 ^ (d6 ^ (d7 ^ d8)))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	gc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gd
	aD = b + 496
	aE = b + 144
	aF = b + 128
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aH = 22
	i = 1020
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&i)+uint32(_consts[129])))
	aI = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aJ = 14
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&i)+uint32(_consts[130])))
	aK = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aL = 6
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aL)%32))&i)+uint32(_consts[131])))
	aM = *(*int32)(unsafe.Add(a, uint32(aE)))
	aN = 255
	aO = 2
	ed = *(*int32)(unsafe.Add(a, uint32(aM&aN<<(uint(aO)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aD))) = d9 ^ (ea ^ (eb ^ (ec ^ ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aH)%32))&i)+uint32(_consts[129])))
	eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aJ)%32))&i)+uint32(_consts[130])))
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aL)%32))&i)+uint32(_consts[131])))
	ei = *(*int32)(unsafe.Add(a, uint32(aK&aN<<(uint(aO)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ee ^ (ef ^ (eg ^ (eh ^ ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aH)%32))&i)+uint32(_consts[129])))
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aJ)%32))&i)+uint32(_consts[130])))
	em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aL)%32))&i)+uint32(_consts[131])))
	en = *(*int32)(unsafe.Add(a, uint32(aI&aN<<(uint(aO)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = ej ^ (ek ^ (el ^ (em ^ en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&i)+uint32(_consts[129])))
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&i)+uint32(_consts[130])))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aL)%32))&i)+uint32(_consts[131])))
	es = *(*int32)(unsafe.Add(a, uint32(aG&aN<<(uint(aO)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = eo ^ (ep ^ (eq ^ (er ^ es)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bQ
	ge = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gf
	aP = b + 496
	aQ = b + 112
	aR = b + 96
	et = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aT = 22
	j = 1020
	eu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aT)%32))&j)+uint32(_consts[129])))
	aU = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aV = 14
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aV)%32))&j)+uint32(_consts[130])))
	aW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aX = 6
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aX)%32))&j)+uint32(_consts[131])))
	aY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aZ = 255
	a0 = 2
	ex = *(*int32)(unsafe.Add(a, uint32(aY&aZ<<(uint(a0)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aP))) = et ^ (eu ^ (ev ^ (ew ^ ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aT)%32))&j)+uint32(_consts[129])))
	eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aV)%32))&j)+uint32(_consts[130])))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aX)%32))&j)+uint32(_consts[131])))
	eC = *(*int32)(unsafe.Add(a, uint32(aW&aZ<<(uint(a0)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ey ^ (ez ^ (eA ^ (eB ^ eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aT)%32))&j)+uint32(_consts[129])))
	eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aV)%32))&j)+uint32(_consts[130])))
	eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aX)%32))&j)+uint32(_consts[131])))
	eH = *(*int32)(unsafe.Add(a, uint32(aU&aZ<<(uint(a0)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = eD ^ (eE ^ (eF ^ (eG ^ eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aT)%32))&j)+uint32(_consts[129])))
	eK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aV)%32))&j)+uint32(_consts[130])))
	eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aX)%32))&j)+uint32(_consts[131])))
	eM = *(*int32)(unsafe.Add(a, uint32(aS&aZ<<(uint(a0)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = eI ^ (eJ ^ (eK ^ (eL ^ eM)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bS
	gg = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gh
	a1 = b + 496
	a2 = b + 80
	a3 = b - -64
	eN = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a5 = 22
	k = 1020
	eO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a5)%32))&k)+uint32(_consts[129])))
	a6 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a7 = 14
	eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a7)%32))&k)+uint32(_consts[130])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a9 = 6
	eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a9)%32))&k)+uint32(_consts[131])))
	ba = *(*int32)(unsafe.Add(a, uint32(a2)))
	bb = 255
	bc = 2
	eR = *(*int32)(unsafe.Add(a, uint32(ba&bb<<(uint(bc)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(a1))) = eN ^ (eO ^ (eP ^ (eQ ^ eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a5)%32))&k)+uint32(_consts[129])))
	eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a7)%32))&k)+uint32(_consts[130])))
	eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a9)%32))&k)+uint32(_consts[131])))
	eW = *(*int32)(unsafe.Add(a, uint32(a8&bb<<(uint(bc)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = eS ^ (eT ^ (eU ^ (eV ^ eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a5)%32))&k)+uint32(_consts[129])))
	eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a7)%32))&k)+uint32(_consts[130])))
	e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a9)%32))&k)+uint32(_consts[131])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a6&bb<<(uint(bc)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = eX ^ (eY ^ (eZ ^ (e0 ^ e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a5)%32))&k)+uint32(_consts[129])))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(a7)%32))&k)+uint32(_consts[130])))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ba)>>(uint(a9)%32))&k)+uint32(_consts[131])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a4&bb<<(uint(bc)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = e2 ^ (e3 ^ (e4 ^ (e5 ^ e6)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	gi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gj
	bd = b + 496
	be = b + 48
	bf = b + 32
	e7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bh = 22
	l = 1020
	e8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bh)%32))&l)+uint32(_consts[129])))
	bi = *(*int32)(unsafe.Add(a, uint32(be)+8))
	bj = 14
	e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bj)%32))&l)+uint32(_consts[130])))
	bk = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bl = 6
	fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bl)%32))&l)+uint32(_consts[131])))
	bm = *(*int32)(unsafe.Add(a, uint32(be)))
	bn = 255
	bo = 2
	fb = *(*int32)(unsafe.Add(a, uint32(bm&bn<<(uint(bo)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(bd))) = e7 ^ (e8 ^ (e9 ^ (fa ^ fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bh)%32))&l)+uint32(_consts[129])))
	fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bj)%32))&l)+uint32(_consts[130])))
	ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bl)%32))&l)+uint32(_consts[131])))
	fg = *(*int32)(unsafe.Add(a, uint32(bk&bn<<(uint(bo)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = fc ^ (fd ^ (fe ^ (ff ^ fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bh)%32))&l)+uint32(_consts[129])))
	fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bj)%32))&l)+uint32(_consts[130])))
	fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bl)%32))&l)+uint32(_consts[131])))
	fl = *(*int32)(unsafe.Add(a, uint32(bi&bn<<(uint(bo)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = fh ^ (fi ^ (fj ^ (fk ^ fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bh)%32))&l)+uint32(_consts[129])))
	fo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(bj)%32))&l)+uint32(_consts[130])))
	fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(bl)%32))&l)+uint32(_consts[131])))
	fq = *(*int32)(unsafe.Add(a, uint32(bg&bn<<(uint(bo)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = fm ^ (fn ^ (fo ^ (fp ^ fq)))
	bW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	gk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gl
	bp = b + 496
	o = 16
	bq = b + o
	fr = *(*int32)(unsafe.Add(a, uint32(b)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	p = 8
	n = 255
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(p)%32))&n)+uint32(_consts[134]))))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bs&n)+uint32(_consts[134]))))
	bt = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&n)+uint32(_consts[134]))))
	bu = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	q = 24
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(q)%32)))+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(bp))) = fr ^ (fs<<(uint(p)%32) | ft | fu<<(uint(o)%32) | fv<<(uint(q)%32))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(br&n)+uint32(_consts[134]))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(p)%32))&n)+uint32(_consts[134]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&n)+uint32(_consts[134]))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(q)%32)))+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = fw ^ (fx | fy<<(uint(p)%32) | fz<<(uint(o)%32) | fA<<(uint(q)%32))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bt&n)+uint32(_consts[134]))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(p)%32))&n)+uint32(_consts[134]))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&n)+uint32(_consts[134]))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(q)%32)))+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = fB ^ (fC | fD<<(uint(p)%32) | fE<<(uint(o)%32) | fF<<(uint(q)%32))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bu&n)+uint32(_consts[134]))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(p)%32))&n)+uint32(_consts[134]))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&n)+uint32(_consts[134]))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(q)%32)))+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = fG ^ (fH | fI<<(uint(p)%32) | fJ<<(uint(o)%32) | fK<<(uint(q)%32))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bZ
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = bY
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	m.G0 = b + 528
	return
}
func Fn27431(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bB, b, bC, bD, bE, bF, bG, bH, bI, bJ, q, r, s, bK, t, u int32
	var c, bL, v, w, bM, x, y, bN, z, A, B, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, C, D, E, b4, F int32
	var G, d, b5, H, I, b6, J, K, b7, L, N, O, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, P, Q, R, co int32
	var S, T, e, cp, U, V, cq, W, X, cr, Y, Z, aa, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, ab, ac, ad int32
	var cI, ae, af, f, cJ, ag, ah, cK, ai, aj, cL, ak, al, am, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, an, ao int32
	var ap, c2, aq, ar, g, c3, as, at, c4, au, av, c5, aw, ax, ay, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, az int32
	var aA, aB, dm, aC, aD, h, dn, aE, aF, do, aG, aH, dp, aI, aJ, aK int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var br, aL, aM, aN, dG, aO, aP, i, dH, aQ, aR, dI, aS, aT, dJ, aU int32
	var aV, aW, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, aX, aY, aZ, d0, a0, a1, j, d1, a2, a3, d2, a4, a5, d3 int32
	var a6, a7, a8, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, a9, ba, bb, ek, bc, bd, k, el, be, bf, em, bg, bh int32
	var en, bi, bj, bk, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, bl, n, bm, eE, bn, o, l, eF, bo, eG, bp, eH int32
	var bq, p, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX int32
	var eY, eZ, e0, e1, e2, bs, e3, e4, e5, e6, bt, e7, e8, e9, fa, bu int64
	var fb, fc, fd, fe, bv, ff, fg, fh, fi, bw, fj, fk, fl, fm, bx, fn int64
	var fo, fp, fq, by, fr, fs, ft, fu, bz, fv, fw, fx, fy, bA, fz, fA int64
	var fB, fC, fD int64
	bB = m.G0
	b = bB - 336
	m.G0 = b
	bC = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bC ^ bD
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bE ^ bF
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bG ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bI ^ bJ
	eY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e1
	q = b + 320
	r = b + 304
	s = b + 288
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(r)+12))
	u = 22
	c = 1020
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(u)%32))&c)+uint32(_consts[129])))
	v = *(*int32)(unsafe.Add(a, uint32(r)+8))
	w = 14
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(w)%32))&c)+uint32(_consts[130])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	y = 6
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(y)%32))&c)+uint32(_consts[131])))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	A = 255
	B = 2
	bO = *(*int32)(unsafe.Add(a, uint32(z&A<<(uint(B)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(q))) = bK ^ (bL ^ (bM ^ (bN ^ bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(u)%32))&c)+uint32(_consts[129])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(w)%32))&c)+uint32(_consts[130])))
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(y)%32))&c)+uint32(_consts[131])))
	bT = *(*int32)(unsafe.Add(a, uint32(x&A<<(uint(B)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bP ^ (bQ ^ (bR ^ (bS ^ bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(u)%32))&c)+uint32(_consts[129])))
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(w)%32))&c)+uint32(_consts[130])))
	bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(y)%32))&c)+uint32(_consts[131])))
	bY = *(*int32)(unsafe.Add(a, uint32(v&A<<(uint(B)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bU ^ (bV ^ (bW ^ (bX ^ bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(u)%32))&c)+uint32(_consts[129])))
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(w)%32))&c)+uint32(_consts[130])))
	b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(y)%32))&c)+uint32(_consts[131])))
	b3 = *(*int32)(unsafe.Add(a, uint32(t&A<<(uint(B)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bZ ^ (b0 ^ (b1 ^ (b2 ^ b3)))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e2
	bs = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bs
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	C = b + 320
	D = b + 272
	E = b + 256
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(D)+12))
	G = 22
	d = 1020
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(G)%32))&d)+uint32(_consts[129])))
	H = *(*int32)(unsafe.Add(a, uint32(D)+8))
	I = 14
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(I)%32))&d)+uint32(_consts[130])))
	J = *(*int32)(unsafe.Add(a, uint32(D)+4))
	K = 6
	b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(K)%32))&d)+uint32(_consts[131])))
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	N = 255
	O = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(L&N<<(uint(O)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(C))) = b4 ^ (b5 ^ (b6 ^ (b7 ^ b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(G)%32))&d)+uint32(_consts[129])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(I)%32))&d)+uint32(_consts[130])))
	cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(K)%32))&d)+uint32(_consts[131])))
	cd = *(*int32)(unsafe.Add(a, uint32(J&N<<(uint(O)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b9 ^ (ca ^ (cb ^ (cc ^ cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(G)%32))&d)+uint32(_consts[129])))
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(I)%32))&d)+uint32(_consts[130])))
	ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(K)%32))&d)+uint32(_consts[131])))
	ci = *(*int32)(unsafe.Add(a, uint32(H&N<<(uint(O)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ce ^ (cf ^ (cg ^ (ch ^ ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(G)%32))&d)+uint32(_consts[129])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(I)%32))&d)+uint32(_consts[130])))
	cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(K)%32))&d)+uint32(_consts[131])))
	cn = *(*int32)(unsafe.Add(a, uint32(F&N<<(uint(O)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cj ^ (ck ^ (cl ^ (cm ^ cn)))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	bt = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bt
	e7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2+56)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e9
	P = b + 320
	Q = b + 240
	R = b + 224
	co = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	T = 22
	e = 1020
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(T)%32))&e)+uint32(_consts[129])))
	U = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	V = 14
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&e)+uint32(_consts[130])))
	W = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	X = 6
	cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(X)%32))&e)+uint32(_consts[131])))
	Y = *(*int32)(unsafe.Add(a, uint32(Q)))
	Z = 255
	aa = 2
	cs = *(*int32)(unsafe.Add(a, uint32(Y&Z<<(uint(aa)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(P))) = co ^ (cp ^ (cq ^ (cr ^ cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(T)%32))&e)+uint32(_consts[129])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(V)%32))&e)+uint32(_consts[130])))
	cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(X)%32))&e)+uint32(_consts[131])))
	cx = *(*int32)(unsafe.Add(a, uint32(W&Z<<(uint(aa)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ct ^ (cu ^ (cv ^ (cw ^ cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(T)%32))&e)+uint32(_consts[129])))
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(V)%32))&e)+uint32(_consts[130])))
	cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(X)%32))&e)+uint32(_consts[131])))
	cC = *(*int32)(unsafe.Add(a, uint32(U&Z<<(uint(aa)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cy ^ (cz ^ (cA ^ (cB ^ cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(T)%32))&e)+uint32(_consts[129])))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(V)%32))&e)+uint32(_consts[130])))
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(X)%32))&e)+uint32(_consts[131])))
	cH = *(*int32)(unsafe.Add(a, uint32(S&Z<<(uint(aa)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cD ^ (cE ^ (cF ^ (cG ^ cH)))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	bu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bu
	fb = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2 - -64)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2+72)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fd
	ab = b + 320
	ac = b + 208
	ad = b + 192
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	af = 22
	f = 1020
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(af)%32))&f)+uint32(_consts[129])))
	ag = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ah = 14
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(ah)%32))&f)+uint32(_consts[130])))
	ai = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aj = 6
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(aj)%32))&f)+uint32(_consts[131])))
	ak = *(*int32)(unsafe.Add(a, uint32(ac)))
	al = 255
	am = 2
	cM = *(*int32)(unsafe.Add(a, uint32(ak&al<<(uint(am)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI ^ (cJ ^ (cK ^ (cL ^ cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(af)%32))&f)+uint32(_consts[129])))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ah)%32))&f)+uint32(_consts[130])))
	cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(aj)%32))&f)+uint32(_consts[131])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai&al<<(uint(am)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cN ^ (cO ^ (cP ^ (cQ ^ cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(af)%32))&f)+uint32(_consts[129])))
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ah)%32))&f)+uint32(_consts[130])))
	cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(aj)%32))&f)+uint32(_consts[131])))
	cW = *(*int32)(unsafe.Add(a, uint32(ag&al<<(uint(am)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cS ^ (cT ^ (cU ^ (cV ^ cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(af)%32))&f)+uint32(_consts[129])))
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ah)%32))&f)+uint32(_consts[130])))
	c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(aj)%32))&f)+uint32(_consts[131])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ae&al<<(uint(am)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cX ^ (cY ^ (cZ ^ (c0 ^ c1)))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	bv = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bv
	ff = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2+88)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fh
	an = b + 320
	ao = b + 176
	ap = b + 160
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ar = 22
	g = 1020
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ar)%32))&g)+uint32(_consts[129])))
	as = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	at = 14
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(at)%32))&g)+uint32(_consts[130])))
	au = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	av = 6
	c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(av)%32))&g)+uint32(_consts[131])))
	aw = *(*int32)(unsafe.Add(a, uint32(ao)))
	ax = 255
	ay = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(aw&ax<<(uint(ay)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(an))) = c2 ^ (c3 ^ (c4 ^ (c5 ^ c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ar)%32))&g)+uint32(_consts[129])))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(at)%32))&g)+uint32(_consts[130])))
	da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(av)%32))&g)+uint32(_consts[131])))
	db = *(*int32)(unsafe.Add(a, uint32(au&ax<<(uint(ay)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = c7 ^ (c8 ^ (c9 ^ (da ^ db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(ar)%32))&g)+uint32(_consts[129])))
	de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(at)%32))&g)+uint32(_consts[130])))
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(av)%32))&g)+uint32(_consts[131])))
	dg = *(*int32)(unsafe.Add(a, uint32(as&ax<<(uint(ay)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = dc ^ (dd ^ (de ^ (df ^ dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(ar)%32))&g)+uint32(_consts[129])))
	dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(at)%32))&g)+uint32(_consts[130])))
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(av)%32))&g)+uint32(_consts[131])))
	dl = *(*int32)(unsafe.Add(a, uint32(aq&ax<<(uint(ay)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = dh ^ (di ^ (dj ^ (dk ^ dl)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	bw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bw
	fj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2+104)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fl
	az = b + 320
	aA = b + 144
	aB = b + 128
	dm = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aD = 22
	h = 1020
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(aD)%32))&h)+uint32(_consts[129])))
	aE = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aF = 14
	do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	aG = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aH = 6
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	aI = *(*int32)(unsafe.Add(a, uint32(aA)))
	aJ = 255
	aK = 2
	dq = *(*int32)(unsafe.Add(a, uint32(aI&aJ<<(uint(aK)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(az))) = dm ^ (dn ^ (do ^ (dp ^ dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aD)%32))&h)+uint32(_consts[129])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	dv = *(*int32)(unsafe.Add(a, uint32(aG&aJ<<(uint(aK)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dr ^ (ds ^ (dt ^ (du ^ dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aD)%32))&h)+uint32(_consts[129])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	dA = *(*int32)(unsafe.Add(a, uint32(aE&aJ<<(uint(aK)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = dw ^ (dx ^ (dy ^ (dz ^ dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aD)%32))&h)+uint32(_consts[129])))
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[130])))
	dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[131])))
	dF = *(*int32)(unsafe.Add(a, uint32(aC&aJ<<(uint(aK)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = dB ^ (dC ^ (dD ^ (dE ^ dF)))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	bx = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bx
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fn
	br = 112
	fo = *(*int64)(unsafe.Add(a, uint32(l2+br)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2+120)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fp
	aL = b + 320
	aM = b + br
	aN = b + 96
	dG = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aP = 22
	i = 1020
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aP)%32))&i)+uint32(_consts[129])))
	aQ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aR = 14
	dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aR)%32))&i)+uint32(_consts[130])))
	aS = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aT = 6
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aT)%32))&i)+uint32(_consts[131])))
	aU = *(*int32)(unsafe.Add(a, uint32(aM)))
	aV = 255
	aW = 2
	dK = *(*int32)(unsafe.Add(a, uint32(aU&aV<<(uint(aW)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aL))) = dG ^ (dH ^ (dI ^ (dJ ^ dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aP)%32))&i)+uint32(_consts[129])))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aR)%32))&i)+uint32(_consts[130])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aT)%32))&i)+uint32(_consts[131])))
	dP = *(*int32)(unsafe.Add(a, uint32(aS&aV<<(uint(aW)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = dL ^ (dM ^ (dN ^ (dO ^ dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aP)%32))&i)+uint32(_consts[129])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aR)%32))&i)+uint32(_consts[130])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aT)%32))&i)+uint32(_consts[131])))
	dU = *(*int32)(unsafe.Add(a, uint32(aQ&aV<<(uint(aW)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = dQ ^ (dR ^ (dS ^ (dT ^ dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(aP)%32))&i)+uint32(_consts[129])))
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(aR)%32))&i)+uint32(_consts[130])))
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aT)%32))&i)+uint32(_consts[131])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aO&aV<<(uint(aW)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = dV ^ (dW ^ (dX ^ (dY ^ dZ)))
	fq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fq
	by = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	fr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2+136)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ft
	aX = b + 320
	aY = b + 80
	aZ = b - -64
	d0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a1 = 22
	j = 1020
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(a1)%32))&j)+uint32(_consts[129])))
	a2 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	a3 = 14
	d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a3)%32))&j)+uint32(_consts[130])))
	a4 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a5 = 6
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a5)%32))&j)+uint32(_consts[131])))
	a6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	a7 = 255
	a8 = 2
	d4 = *(*int32)(unsafe.Add(a, uint32(a6&a7<<(uint(a8)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aX))) = d0 ^ (d1 ^ (d2 ^ (d3 ^ d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a1)%32))&j)+uint32(_consts[129])))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(a3)%32))&j)+uint32(_consts[130])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a5)%32))&j)+uint32(_consts[131])))
	d9 = *(*int32)(unsafe.Add(a, uint32(a4&a7<<(uint(a8)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = d5 ^ (d6 ^ (d7 ^ (d8 ^ d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a1)%32))&j)+uint32(_consts[129])))
	ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a3)%32))&j)+uint32(_consts[130])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(a5)%32))&j)+uint32(_consts[131])))
	ee = *(*int32)(unsafe.Add(a, uint32(a2&a7<<(uint(a8)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ea ^ (eb ^ (ec ^ (ed ^ ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a2)>>(uint(a1)%32))&j)+uint32(_consts[129])))
	eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(a3)%32))&j)+uint32(_consts[130])))
	ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(a5)%32))&j)+uint32(_consts[131])))
	ej = *(*int32)(unsafe.Add(a, uint32(a0&a7<<(uint(a8)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = ef ^ (eg ^ (eh ^ (ei ^ ej)))
	fu = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fu
	bz = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bz
	fv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2+152)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fx
	a9 = b + 320
	ba = b + 48
	bb = b + 32
	ek = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	bd = 22
	k = 1020
	el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bd)%32))&k)+uint32(_consts[129])))
	be = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	bf = 14
	em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bf)%32))&k)+uint32(_consts[130])))
	bg = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bh = 6
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bh)%32))&k)+uint32(_consts[131])))
	bi = *(*int32)(unsafe.Add(a, uint32(ba)))
	bj = 255
	bk = 2
	eo = *(*int32)(unsafe.Add(a, uint32(bi&bj<<(uint(bk)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ek ^ (el ^ (em ^ (en ^ eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bd)%32))&k)+uint32(_consts[129])))
	er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bf)%32))&k)+uint32(_consts[130])))
	es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bh)%32))&k)+uint32(_consts[131])))
	et = *(*int32)(unsafe.Add(a, uint32(bg&bj<<(uint(bk)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ep ^ (eq ^ (er ^ (es ^ et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bd)%32))&k)+uint32(_consts[129])))
	ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bf)%32))&k)+uint32(_consts[130])))
	ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bc)>>(uint(bh)%32))&k)+uint32(_consts[131])))
	ey = *(*int32)(unsafe.Add(a, uint32(be&bj<<(uint(bk)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = eu ^ (ev ^ (ew ^ (ex ^ ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(bd)%32))&k)+uint32(_consts[129])))
	eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(bf)%32))&k)+uint32(_consts[130])))
	eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(bh)%32))&k)+uint32(_consts[131])))
	eD = *(*int32)(unsafe.Add(a, uint32(bc&bj<<(uint(bk)%32))+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ez ^ (eA ^ (eB ^ (eC ^ eD)))
	fy = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
	bA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	fz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2+160)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2+168)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fB
	bl = b + 320
	n = 16
	bm = b + n
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	o = 8
	l = 255
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&l)+uint32(_consts[134]))))
	bo = *(*int32)(unsafe.Add(a, uint32(bm)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bo&l)+uint32(_consts[134]))))
	bp = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&l)+uint32(_consts[134]))))
	bq = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	p = 24
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(p)%32)))+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(bl))) = eE ^ (eF<<(uint(o)%32) | eG | eH<<(uint(n)%32) | eI<<(uint(p)%32))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bn&l)+uint32(_consts[134]))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&l)+uint32(_consts[134]))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&l)+uint32(_consts[134]))))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(p)%32)))+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = eJ ^ (eK | eL<<(uint(o)%32) | eM<<(uint(n)%32) | eN<<(uint(p)%32))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bp&l)+uint32(_consts[134]))))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&l)+uint32(_consts[134]))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&l)+uint32(_consts[134]))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(p)%32)))+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = eO ^ (eP | eQ<<(uint(o)%32) | eR<<(uint(n)%32) | eS<<(uint(p)%32))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bq&l)+uint32(_consts[134]))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&l)+uint32(_consts[134]))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&l)+uint32(_consts[134]))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(p)%32)))+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = eT ^ (eU | eV<<(uint(o)%32) | eW<<(uint(n)%32) | eX<<(uint(p)%32))
	fC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	m.G0 = b + 336
	return
}
func Fn27770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aN = Fn27816(m, b, k, l4)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 28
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
		*(*int32)(unsafe.Add(a, _consts[89])) = 8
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
