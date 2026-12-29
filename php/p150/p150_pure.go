//go:build !arm64 && !amd64

package p150

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p149"
	"unsafe"
)

func Fn82(m *base.Module) {
	a := m.M
	var bj, bk, bl, t, bm, an, bn, e, u, v, ao, N, bo, O, ap, P int32
	var Q, bp, aq, bq, ar, f, g, br, as, bs, d, h, at, bt, bu, bv int32
	var R, S, w, bw, bx, au, av, aw, by, ax, bz, ay, az, T, aA, aB int32
	var i, bA, bB, bC, bD, bE, bF, bG, bH, j, aC, aD, aE, aF, aG, bI int32
	var bJ, bK, bL, bM, bN, x, aH, U, bO, y, aI, k, l, V, bP, bQ int32
	var z, W, aJ, aK, bR, aL, aM, aN, aO, A, bS, bT, aP, X, aQ, aR int32
	var Y, aS, bU, aT, aU, aV, aW, B, bV, bW, aX, Z, aY, aZ, aa, bX int32
	var c, bY, bZ, C, b0, D, a0, a1, a2, a3, n, b, b1, b2, a4, E int32
	var F, a5, ab, b3, ac, a6, ad, ae, b4, a7, b5, a8, o, af, b6, G int32
	var a9, ag, b7, H, ba, p, q, ah, b8, b9, I, ai, bb, ca, cb, J int32
	var bc, aj, cc, K, bd, r, s, ak, cd, ce, L, al, be, cf, cg, am int32
	var ch, ci int32
	var bf, bg, bh, cj, bi int64
	_, _, _, _, _, _ = bk, bD, bE, bM, bS, bV
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	if bj == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn27787(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 1
	bk = 25697432
	bl = m.G0
	t = bl - 16
	m.G0 = t
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn27780(m, bm, 1, t+8)
	a = m.M
	if an != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	bf = *(*int64)(unsafe.Add(a, uint32(t)+8))
	bg = 1000000000
	bh = base.I64_div_u_s(bf, bg)
	*(*int64)(unsafe.Add(a, _consts[3])) = bh
	cj = bf - bh*bg
	*(*uint32)(unsafe.Add(a, _consts[4])) = uint32(cj)
u:
	m.G0 = t + 16
	Fn27801(m)
	a = m.M
	bn = m.G0
	e = bn - 16
	m.G0 = e
	u = 9119525
	v = 0
	Fn27800(m)
	a = m.M
	ao = Fn28014(m, u, 61)
	a = m.M
	if u == ao {
		goto v
	}
	N = ao - u
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[5]))))
	if bo != 0 {
		f = v
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	if O == 0 {
		f = v
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if ap == 0 {
		f = v
		goto b
	}
	P = ap
	Q = O + 4
w:
	bp = Fn28025(m, u, P, N)
	a = m.M
	if bp == 0 {
		goto x
	}
y:
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ar != 0 {
		P = ar
		Q = Q + 4
		goto w
	}
	f = v
b:
	g = f
z:
	if g == 0 {
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if br == 0 {
		goto e
	}
	as = 0
	bs = m.G0
	d = bs - 160
	m.G0 = d
	h = -1
	at = Fn27799(m, g, d+156, 25711528, 25711532, 1)
	a = m.M
	if at == h {
		j = h
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	bu = Fn27797(m, at, bt, d+8, 0)
	a = m.M
	if bu == -1 {
		j = h
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bv&61440 != 16384 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+156))
	S = Fn28022(m, R)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bw != 46 {
		goto j
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if bx != 0 {
		goto j
	}
	au = 1
	av = S + au
	ay = av
	az = av
	T = as
	aA = au
	aB = 0
B:
	i = Fn28044(m, ay+aB+1)
	a = m.M
	if i == 0 {
		goto C
	}
	bA = 47
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bA)
	bB = Fn28016(m, i+1, R)
	a = m.M
	if T != 0 {
		goto D
	}
E:
	if aA == 0 {
		goto F
	}
G:
	bE = 25527212
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = i
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bG != 0 {
		goto H
	}
I:
	bH = 1
	*(*uint8)(unsafe.Add(a, _consts[9])) = uint8(bH)
	j = 0
c:
	m.G0 = d + 160
	if j == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	if aD == 0 {
		goto J
	}
	aF = aD
K:
	if uint32(aC) <= 76 {
		goto L
	}
	aG = 0
M:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[12]))))
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	bK = Fn27883(m, bI+24459168, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	bL = *(*int32)(unsafe.Add(a, _consts[13]))
	bM = Fn27967(m, bL, 9314376, e)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
e:
	x = 9119525
	aH = Fn28014(m, x, 61)
	a = m.M
	if x != aH {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
P:
	m.G0 = e + 16
	aK = -1
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if bR != 0 {
		Y = aK
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, _consts[15]))
	if aL == 0 {
		goto Q
	}
	aN = aL
R:
	aO = *(*int32)(unsafe.Add(a, _consts[16]))
	if aO == 32 {
		goto S
	}
	aP = aN
	X = aO
T:
	*(*int32)(unsafe.Add(a, _consts[16])) = X + 1
	aQ = aP + X<<2
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(aQ+132))) = aR
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = 8838
	Y = aR
k:
	if Y != 0 {
		goto U
	}
	aS = -1
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if bU != 0 {
		aa = aS
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, _consts[15]))
	if aT == 0 {
		goto V
	}
	aV = aT
W:
	aW = *(*int32)(unsafe.Add(a, _consts[16]))
	if aW == 32 {
		goto X
	}
	aX = aV
	Z = aW
Y:
	*(*int32)(unsafe.Add(a, _consts[16])) = Z + 1
	aY = aX + Z<<2
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(aY+132))) = aZ
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = 10126
	aa = aZ
l:
	if aa != 0 {
		goto Z
	}
	bX = m.G0
	c = bX - 16
	m.G0 = c
	bY = m.Wasi_snapshot_preview1.Args_sizes_get(m, c+8, c+12)
	a = m.M
	if bY&65535 == 0 {
		goto aa
	}
	Fn27787(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[10])) = an
	goto u
v:
	g = 0
	goto z
ab:
	f = aq + 1
	goto b
x:
	aq = P + N
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bq == 61 {
		goto ab
	}
	goto y
A:
	*(*int32)(unsafe.Add(a, _consts[10])) = 54
	j = h
	goto c
j:
	aw = S + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ax = base.B2i32(by != 0)
	bz = Fn28022(m, w)
	a = m.M
	ay = aw + ax
	az = aw
	T = ax
	aA = as
	aB = bz
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[10])) = 48
	j = h
	goto c
D:
	bC = 47
	*(*uint8)(unsafe.Add(a, uint32(i+az))) = uint8(bC)
	goto E
F:
	bD = Fn28016(m, bB+S+T, w)
	a = m.M
	goto G
H:
	Fn28045(m, bF)
	a = m.M
	goto I
J:
	aE = 25711880
	*(*int32)(unsafe.Add(a, _consts[11])) = aE
	aF = aE
	goto K
L:
	aG = aC
	goto M
a:
	return
ac:
	Fn27800(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if y == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if aI == 0 {
		goto f
	}
	k = y
	l = aI
	V = y
ad:
	bP = Fn28025(m, x, l, U)
	a = m.M
	if bP != 0 {
		goto m
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+U))))
	if bQ != 61 {
		goto m
	}
	Fn27823(m, l, 0)
	a = m.M
	z = k
ae:
	W = V + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ != 0 {
		k = z
		l = aJ
		V = W
		goto ad
	}
	if z == W {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
f:
	goto P
N:
	U = aH - x
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[5]))))
	if bO == 0 {
		goto ac
	}
	goto O
m:
	if k != V {
		goto af
	}
ag:
	z = k + 4
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	goto ag
Q:
	aM = 25711612
	*(*int32)(unsafe.Add(a, _consts[15])) = aM
	aN = aM
	goto R
S:
	A = Fn28046(m, 260, 1)
	a = m.M
	if A == 0 {
		Y = aK
		goto k
	}
	bS = 25711600
	bT = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	*(*int32)(unsafe.Add(a, _consts[15])) = A
	aP = A
	X = 0
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aU = 25711612
	*(*int32)(unsafe.Add(a, _consts[15])) = aU
	aV = aU
	goto W
X:
	B = Fn28046(m, 260, 1)
	a = m.M
	if B == 0 {
		aa = aS
		goto l
	}
	bV = 25711600
	bW = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(B))) = bW
	*(*int32)(unsafe.Add(a, _consts[15])) = B
	aX = B
	Z = 0
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn27828(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn27956(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if am != 0 {
		goto s
	}
	return
ai:
	Fn28045(m, D)
	a = m.M
	Fn28045(m, b)
	a = m.M
	Fn27787(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn28045(m, D)
	a = m.M
	Fn27787(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn27787(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn27787(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = bZ + 1
	if C == 0 {
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = Fn28044(m, b0)
	a = m.M
	if D == 0 {
		goto ak
	}
	a0 = 4
	a1 = 0
	if C == a1 {
		n = a1
		goto n
	}
	bi = base.I64_extend_i32_u(C) * base.I64_extend_i32_u(a0)
	a2 = base.I32_wrap_i64(bi)
	if uint32(C|a0) < 65536 {
		n = a2
		goto n
	}
	if base.I32_wrap_i64(int64(uint64(bi)>>32)) != 0 {
		goto am
	}
	a3 = a2
an:
	n = a3
n:
	b = Fn28044(m, n)
	a = m.M
	if b == 0 {
		goto g
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if b1&3 == 0 {
		goto g
	}
	if n == 0 {
		goto g
	}
	base.MemoryFill(m, b, int32(0), n)
g:
	if b == 0 {
		goto aj
	}
	b2 = m.Wasi_snapshot_preview1.Args_get(m, b, D)
	a = m.M
	if b2&65535 != 0 {
		goto ai
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = 9089646
	F = 0
	Fn27800(m)
	a = m.M
	a5 = Fn28014(m, E, 61)
	a = m.M
	if E == a5 {
		goto ao
	}
	ab = a5 - E
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[17]))))
	if b3 != 0 {
		o = F
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	if ac == 0 {
		o = F
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if a6 == 0 {
		o = F
		goto d
	}
	ad = a6
	ae = ac + 4
ap:
	b4 = Fn28025(m, E, ad, ab)
	a = m.M
	if b4 == 0 {
		goto aq
	}
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a8 != 0 {
		ad = a8
		ae = ae + 4
		goto ap
	}
	o = F
d:
	af = o
as:
	if af != 0 {
		goto at
	}
	J = 9089646
	bc = Fn28014(m, J, 61)
	a = m.M
	if J != bc {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
o:
	cf = Fn11899(m, a4, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	am = cf
aw:
	m.G0 = c + 16
	goto ah
am:
	a3 = -1
	goto an
ao:
	af = 0
	goto as
ax:
	o = a7 + 1
	goto d
aq:
	a7 = ad + ab
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if b5 == 61 {
		goto ax
	}
	goto ar
at:
	b6 = Fn28015(m, af, 8730519)
	a = m.M
	G = 9089646
	a9 = Fn28014(m, G, 61)
	a = m.M
	if G != a9 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
aA:
	if b6 != 0 {
		goto o
	}
	ca = Fn11975(m, a4, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	am = ca
	goto aw
aB:
	Fn27800(m)
	a = m.M
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	if H == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == 0 {
		goto h
	}
	p = H
	q = ba
	ah = H
aC:
	b8 = Fn28025(m, G, q, ag)
	a = m.M
	if b8 != 0 {
		goto p
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+ag))))
	if b9 != 61 {
		goto p
	}
	Fn27823(m, q, 0)
	a = m.M
	I = p
aD:
	ai = ah + 4
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bb != 0 {
		p = I
		q = bb
		ah = ai
		goto aC
	}
	if I == ai {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
h:
	goto aA
ay:
	ag = a9 - G
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[17]))))
	if b7 == 0 {
		goto aB
	}
	goto az
p:
	if p != ah {
		goto aE
	}
aF:
	I = p + 4
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	goto aF
aG:
	Fn27800(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	if K == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if bd == 0 {
		goto i
	}
	r = K
	s = bd
	ak = K
aH:
	cd = Fn28025(m, J, s, aj)
	a = m.M
	if cd != 0 {
		goto q
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(s+aj))))
	if ce != 61 {
		goto q
	}
	Fn27823(m, s, 0)
	a = m.M
	L = r
aI:
	al = ak + 4
	be = *(*int32)(unsafe.Add(a, uint32(al)))
	if be != 0 {
		r = L
		s = be
		ak = al
		goto aH
	}
	if L == al {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
i:
	goto o
au:
	aj = bc - J
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[17]))))
	if cc == 0 {
		goto aG
	}
	goto av
q:
	if r != ak {
		goto aJ
	}
aK:
	L = r + 4
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	goto aK
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var l, n, e, h, B, o, b, C, p, D, c, i, f, g, q, E int32
	var F, j, r, s, t, u, d, v, w, G, H, I, J, x, k, y int32
	var z int32
	var K, A int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 245 < uint32((n-58)&255) {
		goto b
	}
	e = l + 1
	h = n
f:
	switch h - 43 {
	case 0, 2:
		goto b
	case 1:
		goto c
	default:
	}
	if h != 0 {
		goto c
	}
	Fn294(m, l0, 519, 8999194)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	A = 0
g:
	return A
b:
	b = Fn9498(m, 1, l2+2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 43
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = D
	i = p
h:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch f - 43 {
	case 0:
		y = i
		goto e
	default:
	case 2:
		goto i
	}
	if uint32((f-58)&255) <= 245 {
		goto j
	}
	s = c
	t = f
k:
	u = t
	d = 1
l:
	v = s + d
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(u)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 9 < uint32((w-48)&255) {
		goto m
	}
	if uint32(d) < uint32(l2) {
		u = w
		d = d + 1
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	K = Fn28005(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn9443(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 68 {
		A = K
		goto g
	}
	Fn294(m, l0, 550, 8846189)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((o-58)&255) < 246 {
		e = e + 1
		h = o
		goto f
	}
	goto b
a:
	return 0
e:
	z = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	c = z
	i = y
	goto h
i:
	x = 43
	if i&255 == x {
		goto n
	}
	k = x
o:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	y = k
	goto e
j:
	g = c + 1
	q = f
p:
	if q == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = g + 1
	if uint32((j-58)&255) < 246 {
		g = r
		q = j
		goto p
	}
	s = r - 1
	t = j
	goto k
q:
	Fn9443(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn294(m, l0, 519, 8999194)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
n:
	k = 45
	goto o
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, r, e, s, t, g, u, v, f, h, w, i, x, j, y, c int32
	var k, z, l, n, A, o, p, d, q int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if l4 == 0 {
		c = a
		goto b
	}
	if uint32(a) < 192 {
		c = a
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	e = r & 63
	if a&32 == 0 {
		goto d
	}
	if a&16 == 0 {
		goto e
	}
	if a&8 == 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	f = 63
	h = v & f
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	i = w & f
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	j = x & f
	if a&4 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	c = y&63 | (a<<30&1073741824 | e<<24 | j<<18 | i<<12 | h<<6)
b:
	if l1 == 2 {
		goto h
	}
	n = 1
	switch c - 10 {
	case 0, 1, 2:
		d = n
		goto a
	case 3:
		goto i
	default:
	}
	if uint32(c-8232) < 2 {
		goto j
	}
	if c == 133 {
		goto k
	}
	return 0
d:
	c = a<<6&1984 | e
	goto b
e:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	c = s&63 | (a<<12&61440 | e<<6)
	goto b
f:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+3)))
	g = 63
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	c = t&g | (a<<18&1835008 | e<<12 | u&g<<6)
	goto b
g:
	c = a<<24&50331648 | e<<18 | j<<12 | i<<6 | h
	goto b
c:
	return q
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = d
	q = 1
	goto c
h:
	k = 1
	switch c - 10 {
	case 0:
		d = k
		goto a
	default:
		q = 0
		goto c
	case 3:
	}
	if uint32(l2-1) <= uint32(l0) {
		d = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if z == 10 {
		goto l
	}
	l = 1
m:
	d = l
	goto a
l:
	l = 2
	goto m
j:
	d = 3
	goto a
k:
	if l4 != 0 {
		goto n
	}
	p = 1
o:
	d = p
	goto a
i:
	if uint32(l2-1) <= uint32(l0) {
		d = n
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if A == 10 {
		goto p
	}
	o = 1
q:
	d = o
	goto a
p:
	o = 2
	goto q
n:
	p = 2
	goto o
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, G, b, f, H, h, I, J, l, n, K, o, i, L, N, p int32
	var q, O, r, g, j, P, Q, s, R, S, k, T, U, t, V, W int32
	var u, v, e, c, X, w, Y, Z, aa, ab, ac, x, y, z, A, B int32
	var C, D, E, F, ad int32
	d = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-6) <= 4294967291 {
		goto e
	}
	h = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto f
	}
	l = 1
	n = Fn9547(m, h, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		x = h
		y = l
		goto d
	}
	o = n
g:
	i = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto h
	}
	p = 2
	q = Fn9547(m, i, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == 0 {
		x = i
		y = p
		goto d
	}
	r = q
i:
	if f == 2 {
		goto j
	}
	g = l0 + 80
	if uint32(f) < 4 {
		e = g
		goto b
	}
	j = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if P == 4 {
		goto k
	}
	s = 4
	R = Fn9553(m, j, b+12, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		u = j
		v = s
		goto l
	}
m:
	if f != 5 {
		e = g
		goto b
	}
	k = l0 + 112
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if T == 4 {
		goto n
	}
	t = 5
	V = Fn9553(m, k, b+8, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		e = g
		goto b
	}
	u = k
	v = t
l:
	z = u
	A = v
	B = 0
o:
	C = z
	D = B
	E = A
	F = 9
p:
	Fn9530(m, F, E, 0, D, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
e:
	Fn9529(m, 2, 5)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		C = d
		D = 0
		E = d
		F = 1
		goto p
	}
a:
	return
d:
	z = x
	A = y
	B = 4
	goto o
f:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	o = J
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	r = N
	goto i
b:
	c = Fn645(m, o, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == -2147483648 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn651(m, c, r, l1, e, l2, aa, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac - 1
	goto c
j:
	e = d
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	e = g
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
	Fn9538(m, 5, 8957869, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, O, b, f, P, c, p, Q, q, r, R, S, s, t, u, d int32
	var v, T, w, x, U, V, y, z, A, e, B, W, C, D, X, Y int32
	var E, F, G, g, H, Z, I, aa, ab, ac, J, K, L, N, ad, h int32
	var i, j, k, l, n, ae int32
	o = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-6) <= 4294967292 {
		goto d
	}
	c = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != 6 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	s = S
f:
	t = s
	u = 0
g:
	d = l0 - -64
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if v != 6 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	y = V
i:
	z = y
	A = 0
j:
	e = l0 + 80
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B != 6 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	E = Y
l:
	F = E
	G = 0
m:
	if f == 3 {
		goto n
	}
	g = l0 + 96
	H = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Z == H {
		goto o
	}
	aa = Fn9553(m, g, b+12, 4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = ac
q:
	if f == 5 {
		goto r
	}
	K = 0
s:
	L = J
	N = K
t:
	Fn662(m, l1, u, t, A, z, G, F, L, N, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
u:
	m.G0 = b + 16
	return
b:
	Fn9530(m, n, l, 0, k, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto u
d:
	Fn9529(m, 3, 5)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		j = o
		k = 0
		l = o
		n = 1
		goto b
	}
a:
	return
c:
	j = h
	k = 26
	l = i
	n = 9
	goto b
e:
	if p == 7 {
		goto v
	}
	q = 1
	r = Fn9547(m, c, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if r != 0 {
		s = r
		goto f
	}
	h = c
	i = q
	goto c
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 0
	u = Q
	goto g
h:
	if v == 7 {
		goto w
	}
	w = 2
	x = Fn9547(m, d, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x == 0 {
		h = d
		i = w
		goto c
	}
	y = x
	goto i
w:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	z = 0
	A = T
	goto j
k:
	if B == 7 {
		goto x
	}
	C = 3
	D = Fn9547(m, e, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if D == 0 {
		h = e
		i = C
		goto c
	}
	E = D
	goto l
x:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	F = 0
	G = W
	goto m
n:
	L = -1
	N = 0
	goto t
o:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = I
	goto q
p:
	j = g
	k = 0
	l = H
	n = 9
	goto b
r:
	K = l0 + 112
	goto s
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, g, b, o, t, k, c, u, v, w, p, q, x, y, z, e int32
	var A, B, h, C, D, f, E, r, F, G, i, H, I, l, s, J int32
	var K, n int32
	var d int64
	_, _ = v, y
	j = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 435
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 436
	o = Fn13344(m, g+-56, l3, 8, l2, 9, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	l = o
f:
	if uint32(l-3) < 4294967287 {
		goto g
	}
	s = 2 - l
h:
	J = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = j
b:
	m.G0 = b - -64
	return n
a:
	return 0
e:
	k = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(l1), float64(1.015))) + 23
	c = Fn9502(m, k&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	p = c + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	q = Fn13348(m, g+-56, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn13345(m, g+-56)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if q == 1 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = q
	goto f
i:
	v = Fn13345(m, g+-56)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = j
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 1 {
		goto c
	}
	h = Fn9495(m, c, 1, e, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D & -513
	i = h
d:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i)+16)) = uint8(H)
	n = i
	goto b
c:
	f = Fn9490(m, e&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	r = e + 1
	if r != 0 {
		goto k
	}
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		i = f
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G - 1
	i = f
	goto d
k:
	base.MemoryCopy(m, f+16, p, r)
	goto l
g:
	s = 9
	goto h
}
func Fn1051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, c, x, L, g, N, h, b, O, n, i, P, y, Q, o, p int32
	var z, A, B, j, C, k, D, R, l, S, d, T, U, q, V, W int32
	var X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, E int32
	var F, s, t, f, ak, al, G, u, H, v, I, w, am, an, J, ao int32
	var ap int32
	K = m.G0
	c = K - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto f
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[19]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 8 {
		goto g
	}
	q = b
h:
	if q == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Fn9530(m, 3, 1, W+16, 0, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	Fn9529(m, 1, 2)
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
j:
	if x == 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if Y != 0 {
		goto k
	}
	Fn11806(m, e+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
d:
	ad = Fn11261(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9577(m, l1, 8746168, 3, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn9577(m, l1, 8472005, 6, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = l - 52
	E = c + 12
	if E != 0 {
		goto l
	}
	F = r + 24
m:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto n
	}
	t = 0
o:
	if t == 0 {
		goto b
	}
	f = t
p:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(ak-504)))
	if aj != al {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(am-52))) = an
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
	Fn9584(m, l1, 8835807, 6, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
		l = n
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if i == b {
		l = n
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if P&1 != 0 {
		goto r
	}
	B = i
s:
	j = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(j == b)
	if j == b {
		k = C
		goto c
	}
	if j != 0 {
		B = j
		goto s
	}
	k = C
c:
	D = k
t:
	if D == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	l = R
e:
	S = *(*int32)(unsafe.Add(a, uint32(l-56)))
	d = Fn21719(m, S, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	U = *(*int32)(unsafe.Add(a, _consts[19]))
	q = U
	goto h
r:
	y = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if y == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+288))
	o = Q
	p = y - 1
w:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = base.B2i32(z == b)
	if z == b {
		k = A
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto w
	}
	k = A
	goto c
v:
	D = 0
	goto t
i:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9640(m, e, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
l:
	F = E
	goto m
n:
	t = s + 8
	goto o
q:
	G = c + 12
	if G != 0 {
		goto x
	}
	u = r + 24
y:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H == 0 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto A
	}
	I = 0
B:
	w = I
C:
	if w != 0 {
		f = w
		goto p
	}
	goto b
x:
	u = G
	goto y
z:
	w = 0
	goto C
A:
	I = v + 8
	goto B
}
func Fn1222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, B, f, k, C, l, D, h, E, F, n, o, G, p, q, r int32
	var s, H, i, j, t, u, I, J, K, L, N, b, O, P, v, Q int32
	var R, S, T, U, V, w, c, x, y, W, X, d, e, Y, z, A int32
	var Z, aa int32
	g = 0
	B = m.G0
	f = B - 16
	m.G0 = f
	k = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != k {
		goto e
	}
	h = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto f
	}
	n = 1
	o = Fn9547(m, h, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o != 0 {
		i = o
		goto c
	}
	p = 9
	q = h
	r = n
	s = 4
g:
	Fn9530(m, p, r, 0, s, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = j - 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b = Fn1223(m, t, L, i+16, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if y == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if W != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		p = k
		q = g
		r = g
		s = 0
		goto g
	}
a:
	return
f:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	i = F
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	Fn11878(m, 0, 9036108, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	d = Fn28022(m, c)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	z = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(d+z))) = uint8(A)
	if x == A {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch P - 2 {
	case 0:
		goto n
	default:
	case 16:
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = V
p:
	c = w
	x = g
q:
	if c != 0 {
		goto k
	}
	goto j
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = U
	goto p
n:
	v = 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = Fn12489(m, Q, R, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = S
	x = v
	goto q
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	X = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto b
l:
	base.MemoryCopy(m, z, c, d)
	goto m
}
func Fn1338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, C, X, b, Y, t, j, f, u, D, Z, aa, E, ab, g, F int32
	var v, G, w, x, H, ac, I, h, ad, k, ae, af, d, ag, i, e int32
	var l, J, ah, ai, aj, K, ak, L, al, N, O, n, am, an, P, y int32
	var o, ao, ap, p, aq, c, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, Q, R, aC, z, aD, aE, aF, aG, S, aH, aI, q, aJ, aK, T int32
	var aL, A, r, U, aM, V, aN, aO, aP, aQ, W int32
	var B int64
	_ = aH
	s = 0
	if l0 == s {
		b = s
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		b = s
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	b = X
f:
	if b == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == j {
		g = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t == u {
		goto m
	}
	if u&1 != 0 {
		goto n
	}
	D = u
o:
	if D != 0 {
		g = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = Fn12692(m, Z, t)
	a = m.M
	if aa == 0 {
		g = j
		goto b
	}
	E = 1
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ab != 0 {
		g = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	g = E
b:
	F = g
p:
	if F != 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = Fn1337(m, l0, b, aK, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if T != 0 {
		A = T
		r = b
		goto c
	}
	return -1
l:
	Fn1206(m, 11, 1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		return -1
	}
a:
	return 0
g:
	return W
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = aM + 1
	if V != 0 {
		goto r
	}
s:
	Fn1560(m, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = Fn1493(m, aO, A, r, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	W = aP - 1
	goto g
m:
	F = 1
	goto p
n:
	D = 0
	goto o
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = 8791648
	if v == G {
		goto t
	}
	if v == 0 {
		goto u
	}
	w = v
	x = G
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if H != ac {
		goto w
	}
	I = 1
	if H != 0 {
		w = w + I
		x = x + I
		goto v
	}
	h = 1
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = Fn1337(m, l0, b, ad, base.B2i32(h != 0))
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k == 0 {
		W = -1
		goto g
	}
	if h == 0 {
		A = k
		r = b
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = m.G0
	i = ag - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if e == 0 {
		goto h
	}
	l = base.I32_rotl(b, int32(29))
	J = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ah&4 != 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L+(al|l)<<2)))
	if N == -1 {
		y = J
		goto e
	}
	O = N
y:
	n = O + L
	am = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if am != l {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if an != 0 {
		goto i
	}
	o = n
j:
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	q = ao
k:
	m.G0 = i + 16
	if q != 0 {
		A = k
		r = q
		goto c
	}
	Fn12477(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return -1
t:
	h = 1
	goto d
u:
	h = 0
	goto d
w:
	h = 0
	goto d
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = Fn12499(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if p == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b
	c = Fn9441(m, 24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = Fn12689(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = Fn12689(m, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn370(m, aA, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if Q == 0 {
		goto A
	}
	S = Q
B:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	aH = Fn11307(m, S, base.I32_rotl(b, int32(29)), i)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = p
	goto k
e:
	o = y
	goto j
x:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) < uint32(ai) {
		goto C
	}
D:
	o = 0
	goto j
C:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = aj + l<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ak != 0 {
		y = K
		goto e
	}
	goto D
E:
	y = J
	goto e
i:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if P != -1 {
		O = P
		goto y
	}
	goto E
z:
	q = 0
	goto k
A:
	R = Fn9467(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = R
	z = 0
	Fn11260(m, R, z, z, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Fn11272(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	S = aG
	goto B
r:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = V
	goto s
}
func Fn1529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, f, O, P, x, Q, c, y, z, R, g, A, d, o, j, S int32
	var p, q, h, B, r, C, s, D, t, E, F, G, u, T, H, v int32
	var I, J, k, U, e, V, l, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var n, af, ag, ah, ai, aj, ak, al, am, an, i int32
	var b, K, w, L float64
	N = m.G0
	f = N - 16
	m.G0 = f
	if l1 == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 10 {
		goto h
	}
	g = l1
	A = y
i:
	switch A&255 - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Fn11879(m, ai, g, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = 0
c:
	m.G0 = f + 16
	return i
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	x = 0
	Fn11878(m, x, 9035279, f)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		i = x
		goto c
	}
a:
	return 0
m:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32, int32, int32))(m, c, ak, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = l3
	goto c
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b = *(*float64)(unsafe.Add(a, uint32(g)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto n
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto o
	}
	n = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(b, base.F64_convert_i32_s(n)) != 0 {
		goto d
	}
	Fn11652(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, c, n, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = l3
	goto c
j:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, c, X, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = l3
	goto c
l:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		l = d
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto p
	}
q:
	p = d + 16
	q = f + 12
	h = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(B == 45)
	C = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		e = h
		goto b
	}
	D = j - r
	if 10 < D {
		e = h
		goto b
	}
	if base.B2i32(D == 10)&base.B2i32(51 <= s) != 0 {
		e = h
		goto b
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if B == 45 {
		goto r
	}
	E = 1
s:
	if j != E {
		goto t
	}
	k = t
u:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if U == 45 {
		goto v
	}
	if k < 0 {
		e = h
		goto b
	}
w:
	e = 1
b:
	if e != 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	l = V
e:
	Fn1451(m, c, l, 0, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = l3
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	g = z + 8
	A = R
	goto i
p:
	if o != 45 {
		l = d
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((S-58)&255) < 246 {
		l = d
		goto e
	}
	goto q
r:
	E = 2
	goto s
t:
	F = r ^ -1 + j
	G = t
	u = C + 1
x:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	H = (T - 48) & 255
	if 9 < uint32(H) {
		e = h
		goto b
	}
	v = G*10 + H
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	I = 1
	J = F - I
	if J != 0 {
		F = J
		G = v
		u = u + I
		goto x
	}
	k = v
	goto u
v:
	if k-1 < 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - k
	goto w
n:
	Fn11653(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 0
	goto f
o:
	Fn11653(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), K)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto y
	}
	L = w
z:
	n = base.I32_trunc_sat_f64_u(L)
	goto f
y:
	L = base.F64_add(base.F64_ceil(w), K)
	goto z
}
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, au, av, Q, aw, ax, u, R, ay, S, az, g, h, aA, b, aB int32
	var v, w, x, T, aC, U, i, aD, aE, y, q, j, z, V, aF, aG int32
	var W, aH, k, X, d, e, Y, r, A, Z, aa, B, f, C, l, ab int32
	var D, ac, ad, s, t, ae, af, aI, ag, ah, aJ, E, F, G, ai, aK int32
	var aj, n, H, I, ak, aL, al, o, J, aM, K, L, N, am, aN, an int32
	var p, ao, aO, ap, O, aq, P, ar, aP, as, aQ, at int32
	c = 0
	if l1 == c {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if au == 42 {
		goto p
	}
	Q = c
q:
	if l2 != 0 {
		goto r
	}
	u = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		g = c
		h = u
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if S == 0 {
		g = c
		h = u
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(S)+24)))
	g = base.B2i32(az == 2)
	h = u
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l6 < aA {
		goto b
	}
	b = l1
s:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aB != 1 {
		goto k
	}
	if Q != 0 {
		goto d
	}
	if g == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE == 13 {
		goto u
	}
v:
	d = l3
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if r == 0 {
		goto l
	}
	A = Fn28022(m, r)
	a = m.M
	if A == 0 {
		goto x
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z == 0 {
		goto y
	}
	aa = 1
	B = d + aa
	f = r
	C = A - aa
	l = Z
z:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l != ab {
		s = f
		t = l
		goto j
	}
	if ab == 0 {
		s = f
		t = l
		goto j
	}
	if C == 0 {
		s = f
		t = l
		goto j
	}
	D = 1
	ac = f + D
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ad != 0 {
		B = B + D
		f = ac
		C = C - D
		l = ad
		goto z
	}
	s = ac
	t = 0
j:
	ae = s
	af = t
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ag = af - aI
B:
	if ag != 0 {
		goto a
	}
	ah = d + A
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aJ != 58 {
		goto a
	}
	E = ah + 1
	if E == e {
		goto C
	}
	if E == 0 {
		goto D
	}
	if e == 0 {
		goto E
	}
	F = E
	G = e
F:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ai != aK {
		goto G
	}
	aj = 1
	if ai != 0 {
		F = F + aj
		G = G + aj
		goto F
	}
	n = 1
e:
	if n != 0 {
		goto d
	}
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aO != 1 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ap != 0 {
		as = ap
		goto m
	}
k:
	O = b
H:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if aq != 0 {
		as = aq
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if P == l0 {
		goto b
	}
	if P != 0 {
		O = P
		goto H
	}
	ar = 0
	Fn11878(m, ar, 9225340, ar)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto I
	}
	return 0
n:
	return at
b:
	at = 0
	goto n
p:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	Q = base.B2i32(av == 0)
	goto q
r:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aw == 42 {
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
		g = c
		h = base.B2i32(ax == 0)
		goto c
	}
	g = c
	h = c
	goto c
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aQ <= l6 {
		b = as
		goto s
	}
	goto b
d:
	if h != 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aM == 0 {
		goto J
	}
	if J == 0 {
		goto a
	}
K:
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K == l2 {
		goto L
	}
	if K == 0 {
		goto M
	}
	if l2 == 0 {
		goto N
	}
	L = K
	N = l2
O:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if am != aN {
		goto P
	}
	an = 1
	if am != 0 {
		L = L + an
		N = N + an
		goto O
	}
	p = 1
f:
	if p == 0 {
		goto a
	}
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ao == l6 {
		at = b
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ao + 1
	goto a
t:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == l3 {
		goto Q
	}
	if v == 0 {
		goto R
	}
	if l3 == 0 {
		goto S
	}
	w = v
	x = l3
T:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T != aC {
		goto U
	}
	U = 1
	if T != 0 {
		w = w + U
		x = x + U
		goto T
	}
	i = 1
g:
	if i != 0 {
		goto d
	}
	goto a
Q:
	i = 1
	goto g
R:
	i = 0
	goto g
S:
	i = 0
	goto g
U:
	i = 0
	goto g
u:
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	q = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == q {
		k = q
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if y == z {
		goto V
	}
	if z&1 != 0 {
		goto W
	}
	V = z
X:
	if V != 0 {
		k = q
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = Fn12692(m, aF, y)
	a = m.M
	if aG == 0 {
		k = q
		goto h
	}
	W = 1
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aH != 0 {
		k = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	k = W
h:
	X = k
Y:
	if X != 0 {
		d = l4 + 16
		goto w
	}
	goto v
V:
	X = 1
	goto Y
W:
	V = 0
	goto X
l:
	if e == d {
		goto Z
	}
	if e == 0 {
		goto aa
	}
	if d == 0 {
		goto ab
	}
	H = e
	I = d
ac:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ak != aL {
		goto ad
	}
	al = 1
	if ak != 0 {
		H = H + al
		I = I + al
		goto ac
	}
	o = 1
i:
	if o == 0 {
		goto a
	}
	goto d
x:
	ag = 0
	goto B
y:
	ae = r
	af = 0
	goto A
C:
	n = 1
	goto e
D:
	n = 0
	goto e
E:
	n = 0
	goto e
G:
	n = 0
	goto e
Z:
	o = 1
	goto i
aa:
	o = 0
	goto i
ab:
	o = 0
	goto i
ad:
	o = 0
	goto i
J:
	if J != 0 {
		goto K
	}
	goto o
L:
	p = 1
	goto f
M:
	p = 0
	goto f
N:
	p = 0
	goto f
P:
	p = 0
	goto f
I:
	return 0
}
func Fn1600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, X, d, n, x, Y, e, Z, y, z, aa, A, f, B, ab, ac int32
	var b, C, D, ad, o, E, F, G, ae, p, q, r, H, I, J, K int32
	var af, L, g, h, ag, ah, N, ai, aj, O, ak, P, al, am, c, an int32
	var Q, ao, ap, s, t, aq, R, u, S, i, j, ar, T, as, at, U int32
	var v, V, w, k, au, av, aw, W, ax, ay, az int32
	_, _ = ao, ax
	l = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto i
	}
	e = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z != 6 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A != 0 {
		f = A
		goto e
	}
	b = 0
k:
	C = 1
	if n == C {
		g = n
		h = C
		goto c
	}
	D = 3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	o = (ad - 1) & 255
	if uint32(o) < uint32(D) {
		goto l
	}
	E = 2
	F = l0 - -64
	G = Fn9550(m, F, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if G != 2 {
		goto m
	}
	p = F
	q = D
	r = E
f:
	H = 9
	I = p
	J = q
	K = r
n:
	Fn9530(m, H, K, 0, J, I)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ag == 0 {
		goto o
	}
	N = b + 16
	ai = *(*int32)(unsafe.Add(a, _consts[23]))
	aj = Fn28017(m, N, ai)
	a = m.M
	O = aj + N
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ak != 0 {
		goto p
	}
	P = 0
q:
	if P != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = am - 72
	Fn1589(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto s
	}
	s = Q
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(t+(aq|s)<<2)))
	if R == -1 {
		goto u
	}
	u = R + t
	S = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if S == b {
		w = u
		goto g
	}
	i = u
	j = S
v:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ar != s {
		goto d
	}
	if j == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != as {
		goto d
	}
	at = Fn28009(m, j+16, b+16, T)
	a = m.M
	if at == 0 {
		w = i
		goto g
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U == -1 {
		goto w
	}
	v = U + t
	V = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if V != b {
		i = v
		j = V
		goto v
	}
	w = v
g:
	k = w
h:
	if k != 0 {
		goto x
	}
	if (h|g)&1 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	L = 0
	g = base.B2i32(G != L)
	h = L
	goto c
l:
	g = base.B2i32(o == 2)
	h = base.B2i32(o == 0)
	goto c
i:
	x = 1
	Fn9529(m, x, 2)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		H = x
		I = l
		J = l
		K = l
		goto n
	}
a:
	return
e:
	B = 16
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = Fn28022(m, f+B)
	a = m.M
	if ab == ac {
		b = f
		goto k
	}
	p = e
	q = B
	r = 1
	goto f
j:
	y = 1
	z = Fn9547(m, e, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z != 0 {
		f = z
		goto e
	}
	p = e
	q = 16
	r = y
	goto f
o:
	Fn1205(m, 12, 8687205, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	P = O
	goto q
r:
	Fn1205(m, 5, 8874709, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
s:
	ao = Fn11774(m, b)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = ap
	goto t
u:
	k = 0
	goto h
w:
	k = 0
	goto h
x:
	if g&(h^1) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	Fn11315(m, c, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn1598(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aw&64 != 0 {
		goto z
	}
	W = 262
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	ax = Fn11291(m, c, b, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn1598(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
z:
	W = 6
	goto A
}
func Fn1767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, v, K, L, N, O, b, P, w, x, Q, R, y, S, T, U int32
	var V, c, W, X, Y, d, Z, f, g, z, l, aa, n, A, o, p int32
	var ab, B, ac, C, e, q, ad, ae, D, h, af, i, j, E, F, G int32
	var ag, k, ah, r, ai, H, aj, s, I, ak, al, am, an, ao, ap, t int32
	var aq, u int32
	_ = K
	if l0 == 0 {
		goto e
	}
	J = m.G0
	v = J - 16
	m.G0 = v
	K = Fn1755(m, l0, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if N == 0 {
		goto f
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1721(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = Fn9498(m, 1, 20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1721(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = Fn9498(m, 1, 20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d
	if l1 != 0 {
		D = l1
		goto c
	}
	f = 9128787
	g = 0
	Fn27800(m)
	a = m.M
	z = Fn28014(m, f, 61)
	a = m.M
	if f == z {
		goto h
	}
	l = z - f
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[25]))))
	if aa != 0 {
		e = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n == 0 {
		e = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A == 0 {
		e = g
		goto b
	}
	o = A
	p = n + 4
i:
	ab = Fn28025(m, f, o, l)
	a = m.M
	if ab == 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C != 0 {
		o = C
		p = p + 4
		goto i
	}
	e = g
b:
	q = e
l:
	if q != 0 {
		D = q
		goto c
	}
	ad = Fn1723(m, l0, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = ad
d:
	m.G0 = v + 16
	return u
e:
	return -1
a:
	return 0
f:
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(O)
	b = 20731504
m:
	P = *(*int32)(unsafe.Add(a, uint32(b+20)))
	w = 2
	x = P << (uint(w) % 32)
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26]))) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[27]))) = b
	R = *(*int32)(unsafe.Add(a, uint32(b+48)))
	y = R << (uint(w) % 32)
	S = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26]))) = S
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27]))) = b + 28
	T = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if T != 0 {
		b = b + 56
		goto m
	}
	goto g
c:
	h = Fn9499(m, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
	Fn9443(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1721(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1721(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	Fn1749(m, l0, t, 9288752, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	u = -1
	goto d
h:
	q = 0
	goto l
p:
	e = B + 1
	goto b
j:
	B = o + l
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ac == 61 {
		goto p
	}
	goto k
n:
	i = h
	j = -1
q:
	E = 0
	F = 58
	G = Fn28014(m, i, F)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ag == F {
		goto r
	}
	k = E
s:
	if k != 0 {
		goto t
	}
	r = E
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai != 0 {
		goto v
	}
	I = j
w:
	Fn9443(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if I == -1 {
		goto o
	}
	u = 0
	goto d
r:
	k = G
	goto s
t:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ah)
	r = k + 1
	goto u
v:
	H = Fn1723(m, l0, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if H < j {
		goto x
	}
	s = H
y:
	if r != 0 {
		i = r
		j = s
		goto q
	}
	I = s
	goto w
x:
	s = j
	goto y
}
func Fn1793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	var n, c, o, p, q, r, s, t, u, v, w, x, y, d, z, A int32
	var B, C, D, E, F, G, g, h, k, H, i, j, l, I, e, J int32
	var K, f int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n&8 != 0 {
		goto e
	}
	if b != 0 {
		goto f
	}
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if J&64 == 0 {
		goto d
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K ^ -1
d:
	f = 0
c:
	return f
e:
	if b != 0 {
		goto i
	}
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if z&64 != 0 {
		goto h
	}
	goto d
i:
	c = base.I32_wrap_i64(b)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch o&7 - 1 {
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
	case 6:
		goto q
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = p & c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto j
q:
	if c == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = base.I32_rem_u_s(x, c)
	d = y
	goto a
p:
	if c == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = base.I32_div_u_s(v, c)
	d = w
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = u * c
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = t - c
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = s + c
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = r ^ c
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = q | c
	goto a
s:
	return -1
r:
	return -1
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch A&7 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = B & base.I32_wrap_i64(b)
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto g
z:
	i = -1
	j = base.I32_wrap_i64(b)
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(j == i)&base.B2i32(l == -2147483648) != 0 {
		f = i
		goto c
	}
	if j == 0 {
		f = i
		goto c
	}
	I = base.I32_rem_s(l, j)
	e = I
	goto b
y:
	g = -1
	h = base.I32_wrap_i64(b)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(h == g)&base.B2i32(k == -2147483648) != 0 {
		f = g
		goto c
	}
	if h == 0 {
		f = g
		goto c
	}
	H = base.I32_div_s(k, h)
	e = H
	goto b
x:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = G * base.I32_wrap_i64(b)
	goto b
w:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = F - base.I32_wrap_i64(b)
	goto b
v:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = E + base.I32_wrap_i64(b)
	goto b
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = D ^ base.I32_wrap_i64(b)
	goto b
t:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = C | base.I32_wrap_i64(b)
	goto b
}
func Fn1831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, r, b, s, t, n, A, c, B, d, C, g, o, h, p int32
	var u, v, D, i, w, E, j, q, k, x, y, F, e, G, H int32
	var f int64
	l = 0
	z = m.G0
	r = 1024
	b = z - r
	m.G0 = b
	base.MemoryFill(m, b, l, r)
	f = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = s
	if l1&4096 != 0 {
		goto c
	}
d:
	if l1&8192 != 0 {
		goto e
	}
f:
	if l1&16384 != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = Fn9490(m, A&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if g == d {
		e = d
		goto a
	}
	o = c + 16
	if g != 1 {
		goto i
	}
	k = d
	x = l
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n+16+x))))
	F = *(*int32)(unsafe.Add(a, uint32(b+y<<2)))
	if F == 0 {
		e = k
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(k+o))) = uint8(y)
	e = k + 1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c)+16)) = uint8(G)
	Fn11805(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 1024
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	goto f
g:
	t = 4
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = t
	goto h
b:
	return 0
i:
	h = d
	p = l
k:
	u = p + n
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	D = *(*int32)(unsafe.Add(a, uint32(b+v<<2)))
	if D != 0 {
		goto l
	}
	i = h
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u+17))))
	E = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	if E != 0 {
		goto n
	}
	j = i
o:
	q = p + 2
	if g&-2 != q {
		h = j
		p = q
		goto k
	}
	if g&1 == 0 {
		e = j
		goto a
	}
	k = j
	x = q
	goto j
l:
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(v)
	i = h + 1
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(i+o))) = uint8(w)
	j = i + 1
	goto o
}
func Fn1988(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, G, b, H, I, p, J, K, L, N, q, O, P, Q, R, S int32
	var T, r, U, V, W, X, s, c, Y, Z, f, aa, ab, t, g, h int32
	var u, i, v, ac, ad, ae, af, ag, w, x, ah, j, y, z, ai, A int32
	var k, l, n, B, aj, ak, al, C, D, am, o, E, F, an, d int32
	e = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	H = Fn2053(m, b+12, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p&-2 == 65534 {
		goto f
	}
	S = Fn2053(m, b+8, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		r = e
		goto d
	}
	d = e
b:
	m.G0 = b + 16
	return d
a:
	return 0
e:
	if c == 0 {
		d = e
		goto b
	}
	Y = Fn1986(m, l0, c, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if aa != 0 {
		goto g
	}
	if 0 < f {
		goto h
	}
	d = c
	goto b
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = Fn2111(m, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = r
	c = W
	goto e
f:
	J = Fn2053(m, b+12, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = e
		goto b
	}
	L = Fn2053(m, b+8, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = e
		goto b
	}
	q = 1
	if p != 65534 {
		r = q
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = Fn2112(m, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = q
	c = Q
	goto e
c:
	Fn2113(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = e
	goto b
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = f
	k = ai
	l = e
i:
	if 0 < k {
		goto j
	}
	o = A
	E = k
k:
	F = l + 1
	if F < o {
		A = o
		k = E
		l = F
		goto i
	}
	d = c
	goto b
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = f
	g = ab
	h = e
m:
	if 0 < g {
		goto n
	}
	j = t
	y = g
o:
	z = h + 1
	if z < j {
		t = j
		g = y
		h = z
		goto m
	}
	d = c
	goto b
g:
	if 0 < f {
		goto l
	}
	d = c
	goto b
n:
	u = 0
	i = u
	v = u
p:
	ac = Fn2055(m, b+4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	af = *(*int32)(unsafe.Add(a, uint32(ae+h<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(af+i))) = ag
	w = v + 1
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w < x {
		i = i + 4
		v = w
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = ah
	y = x
	goto o
j:
	n = 0
q:
	B = Fn2051(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if B == -1 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+l<<2)))
	*(*uint8)(unsafe.Add(a, uint32(al+n))) = uint8(B)
	C = n + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C < D {
		n = C
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = am
	E = D
	goto k
}
func Fn2111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, A, B, C, D, E, b, F, l, G, H, n, d, h, o int32
	var I, p, q, i, J, K, L, r, s, N, t, O, P, u, j, k int32
	var f, v, w, e int32
	var x, g, y int64
	c = 0
	z = Fn2089(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = c
		goto b
	}
	B = Fn2089(m, 4, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		e = c
		goto b
	}
	D = Fn2089(m, 1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		e = c
		goto b
	}
	b = Fn9503(m, 1, 7300)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		e = c
		goto b
	}
	l = Fn9502(m, l1<<2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		goto c
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = x
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	if n < l1 {
		goto d
	}
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	base.MemoryFill(m, b+16, j, int32(3072))
	k = c
f:
	f = b + k
	g = 4294967297
	*(*int64)(unsafe.Add(a, uint32(f+3112))) = g
	*(*int64)(unsafe.Add(a, uint32(f+3104))) = g
	*(*int64)(unsafe.Add(a, uint32(f+3096))) = g
	*(*int64)(unsafe.Add(a, uint32(f+3088))) = g
	v = k + 32
	if v != 1024 {
		k = v
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 412316860512
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 3
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = l1 - w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = l0 - w
	e = b
b:
	return e
a:
	return 0
c:
	Fn9443(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
d:
	d = 0
	h = c
g:
	o = Fn9503(m, l0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(p+d))) = o
	if o == 0 {
		goto h
	}
	u = h + 1
	if l1 != u {
		d = d + 4
		h = u
		goto g
	}
	goto e
h:
	if d != 0 {
		goto i
	}
	t = p
j:
	Fn9443(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
i:
	q = h + 1
	i = d - 4
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(J+i)))
	Fn9443(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 1
	s = q - r
	if r < s {
		q = s
		i = i - 4
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	t = N
	goto j
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, c, b, t, f, u, v, w, n, x, o, y, p, z, A, B int32
	var q, C, D, E, F, h, i, r, G, s, H, I, J, K, L, N int32
	var O, P, j, k, g, Q, R, S, T, U, d, V, W, X, Y, Z int32
	var aa, ab, ac, ad, e int32
	_, _, _, _ = H, J, V, X
	l = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	Fn2376(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = l0 - 16
	Fn2376(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	q = l0 - 4
	C = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = Fn26846(m, C, l2, D, l0-12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	h = l2
	i = l
g:
	r = l0 - 12
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, _consts[41])) = G
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < s {
		goto h
	}
	if l4 != 0 {
		goto d
	}
	if s&-2 != -128 {
		goto d
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	g = c + -8
	if g == j {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q <= 0 {
		goto j
	}
k:
	d = 0
b:
	if l1 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	X = Fn11852(m, c+-4, 0, 8565899, c+-48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2384(m, f, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	e = l3
c:
	m.G0 = b - -64
	return e
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v == 0 {
		goto m
	}
	o = l0 - 4
	y = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	p = l1 + 16
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = Fn26859(m, y, p, z, l0-12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	h = 0
	i = p
	goto g
m:
	if l5 != 0 {
		goto n
	}
	n = 0
	Fn11882(m, 8391662, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = n
	goto c
n:
	Fn9543(m, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	goto c
h:
	if l1 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	J = Fn11852(m, c+-4, 0, 9263308, c+-16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2384(m, f, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	e = l3
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	H = Fn11852(m, c+-4, 0, 8955365, c+-32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
d:
	Fn2838(m, l3, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = l3
	goto c
i:
	d = 0
	goto b
j:
	if k == 0 {
		goto q
	}
	switch j {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	d = 0
	goto b
s:
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	d = U
	goto b
r:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	d = S
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	V = Fn11852(m, c+-4, 0, 8565853, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, w, d, n, x, o, y, z, A, B, g, p, C, D, E int32
	var e, F, G, b, H, I, J, K, L, h, N, O, P, Q, R, c int32
	var S, T, U, i, V, W, X, Y, Z, j, aa, ab, ac, q, ad, k int32
	var ae, af, r, s, ag, ah, f, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, l, t, as, at, au, av int32
	_, _ = al, ap
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = l1
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if n != 10 {
		goto d
	}
	Fn3072(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = Fn3071(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	return base.B2i32(A != 0)
e:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b = Fn2986(m, G, 12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h = Fn2986(m, L, e+1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h == 0 {
		goto g
	}
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(P+e))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = b
j:
	Fn3072(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Fn3071(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if i == 10 {
		goto j
	}
	if i != 28 {
		goto l
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 2106
	return 1
n:
	Fn3022(m, l0, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+51)) = uint8(p)
	C = *(*int32)(unsafe.Add(a, uint32(g)+28))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	return p
d:
	switch n - 1 {
	case 0, 4:
		goto e
	default:
		goto n
	}
a:
	return 0
f:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
g:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
h:
	base.MemoryCopy(m, h, E, e)
	goto i
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+52))
	return base.B2i32(U != 0)
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	return base.B2i32(av != 0)
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	al = Fn2989(m, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ap = Fn2989(m, ao, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn3022(m, l0, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+51)) = uint8(t)
	as = *(*int32)(unsafe.Add(a, uint32(l)+28))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = at
	return t
l:
	if i != 1 {
		f = c
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V != 1 {
		f = c
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if X|32 != 105 {
		f = c
		goto b
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Y)
	Fn3072(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = Fn3071(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if j == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if q == 10 {
		goto q
	}
	r = j
	s = q
r:
	if s != 28 {
		f = r
		goto b
	}
	goto m
p:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	return base.B2i32(ac != 0)
q:
	Fn3072(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = Fn3071(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+56))
	r = k
	s = af
	goto r
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, h, ad, ae, l, af, ag, C, f, d, s, D, E, o, F, t int32
	var G, H, i, I, p, J, K, L, N, u, v, w, b, n, ah, ai int32
	var O, P, g, e, x, Q, R, q, S, y, T, U, j, V, r, W int32
	var X, Y, Z, z, A, B, c, aj, aa, ab, k int32
	ac = m.G0
	h = ac - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	if uint32(l3) < uint32(l2+3) {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if uint32(ad|ae<<8-49088) < 4294959296 {
		goto f
	}
	l = Fn3088(m, l0, l1, l2, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto g
	}
	if l == 0 {
		goto n
	}
	if uint32(l3) <= uint32(l) {
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag != 40 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 2
	k = l + 1
d:
	m.G0 = h + 16
	return k
f:
	C = h + 8
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(d) <= 223 {
		goto o
	}
	if uint32(d) <= 239 {
		goto p
	}
	i = 2097151
	if 244 < uint32(d) {
		b = i
		goto a
	}
	I = f + 3
	if uint32(l3) <= uint32(I) {
		b = i
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	switch d - 240 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	if -65 < p {
		b = i
		goto a
	}
i:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -65 < J {
		b = i
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if -65 < K {
		b = i
		goto a
	}
	L = 6
	N = 63
	u = K
	v = 4
	w = (d<<(uint(L)%32)&448|p&N)<<12 | J&N<<(uint(L)%32)
j:
	*(*int32)(unsafe.Add(a, uint32(C))) = v + f
	b = w | u&63
a:
	if b == 2097151 {
		goto c
	}
	if uint32(b) <= 12271 {
		goto s
	}
	if uint32(b) < 12289 {
		goto e
	}
	if uint32(b) <= 64975 {
		goto t
	}
	if uint32(b) < 65008 {
		goto e
	}
	if uint32(b) < 65534 {
		goto c
	}
	if uint32(b-65536) < 1048576 {
		goto c
	}
e:
	if uint32(b-8255) < 2 {
		goto c
	}
	if 1 < uint32(b-8204) {
		goto u
	}
c:
	n = Fn3088(m, l0, l1, l2, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	if n == 0 {
		goto v
	}
	if uint32(l3) <= uint32(n) {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ai != 40 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 2
	k = n + 1
	goto d
g:
	return 0
n:
	k = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 1
	k = l
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	O = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 0 <= O {
		goto w
	}
	P = h + 12
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(e) <= 223 {
		goto x
	}
	if uint32(e) <= 239 {
		goto y
	}
	j = 2097151
	if 244 < uint32(e) {
		c = j
		goto b
	}
	V = g + 3
	if uint32(l3) <= uint32(V) {
		c = j
		goto b
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	switch e - 240 {
	case 0:
		goto z
	default:
	case 4:
		goto A
	}
	if -65 < r {
		c = j
		goto b
	}
l:
	W = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if -65 < W {
		c = j
		goto b
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if -65 < X {
		c = j
		goto b
	}
	Y = 6
	Z = 63
	z = X
	A = 4
	B = (e<<(uint(Y)%32)&448|r&Z)<<12 | W&Z<<(uint(Y)%32)
m:
	*(*int32)(unsafe.Add(a, uint32(P))) = A + g
	c = B | z&63
b:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = c
	ab = aj
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	k = ab
	goto d
o:
	s = 2097151
	if uint32(d) < 194 {
		b = s
		goto a
	}
	D = f + 1
	if uint32(l3) <= uint32(D) {
		b = s
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if -65 < E {
		b = s
		goto a
	}
	u = E
	v = 2
	w = d << 6 & 1984
	goto j
p:
	o = 2097151
	F = f + 2
	if uint32(l3) <= uint32(F) {
		b = o
		goto a
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if d == 224 {
		goto C
	}
	if -65 < t {
		b = o
		goto a
	}
D:
	G = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if -65 < G {
		b = o
		goto a
	}
	H = 6
	u = G
	v = 3
	w = (d<<(uint(H)%32)&960 | t&63) << (uint(H) % 32)
	goto j
C:
	if 224 <= uint32((t - -64)&255) {
		goto D
	}
	b = o
	goto a
r:
	if p <= -113 {
		goto i
	}
	b = i
	goto a
q:
	if 208 <= uint32((p - -64)&255) {
		goto i
	}
	b = i
	goto a
s:
	if uint32(b) <= 8191 {
		goto E
	}
	if uint32(b) < 8304 {
		goto e
	}
	if 4294964624 <= uint32(b-11264) {
		goto e
	}
	goto c
E:
	if 894 < uint32(b) {
		goto c
	}
	if 645 <= uint32(b-248) {
		goto e
	}
	goto c
t:
	if 4294960896 <= uint32(b-63744) {
		goto e
	}
	goto c
v:
	k = 0
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 1
	k = n
	goto d
w:
	aa = O
	ab = l2 + 1
	goto B
x:
	x = 2097151
	if uint32(e) < 194 {
		c = x
		goto b
	}
	Q = g + 1
	if uint32(l3) <= uint32(Q) {
		c = x
		goto b
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if -65 < R {
		c = x
		goto b
	}
	z = R
	A = 2
	B = e << 6 & 1984
	goto m
y:
	q = 2097151
	S = g + 2
	if uint32(l3) <= uint32(S) {
		c = q
		goto b
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	if e == 224 {
		goto F
	}
	if -65 < y {
		c = q
		goto b
	}
G:
	T = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if -65 < T {
		c = q
		goto b
	}
	U = 6
	z = T
	A = 3
	B = (e<<(uint(U)%32)&960 | y&63) << (uint(U) % 32)
	goto m
F:
	if 224 <= uint32((y - -64)&255) {
		goto G
	}
	c = q
	goto b
A:
	if r <= -113 {
		goto l
	}
	c = j
	goto b
z:
	if 208 <= uint32((r - -64)&255) {
		goto l
	}
	c = j
	goto b
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, c, k, l, n, f, o, p, q, g, r, s, d, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, h, b int32
	var J int32
	var e int64
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	if l1 == l2 {
		goto e
	}
	c = l1
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch k {
	case 0:
		goto g
	default:
	case 9, 10, 12, 13, 32:
		goto h
	case 47:
		goto i
	case 61:
		goto j
	case 62:
		goto k
	}
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if A&16 == 0 {
		goto m
	}
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = Fn3357(m, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2582
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	b = c
a:
	J = m.G0
	m.G0 = J + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l1
	goto a
p:
	b = l2
	goto a
c:
	goto p
h:
	h = c + 1
	if h != l2 {
		c = h
		goto f
	}
	goto c
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if w != 1 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, x, y, 16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l2
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if l&16 == 0 {
		goto q
	}
r:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if o&1 != 0 {
		goto s
	}
	g = f
t:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto u
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v
	b = c + 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2584
	b = c + 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2548
	b = c + 1
	goto a
q:
	Fn3370(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto r
	}
b:
	return 0
s:
	Fn3371(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = q
	goto t
u:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto a
m:
	Fn3370(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
}
func Fn3639(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, Q, b, t, u, R, e, S, T, v, w, U, f, g, x, y int32
	var z, V, A, B, C, D, E, F, G, W, X, d, H, Y, I, h int32
	var Z, J, aa, K, L, i, j, k, l, n, o, N, ab, ac, p, q int32
	var r, O, s, ad, P int32
	c = 0
	Q = m.G0
	b = Q - 528
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 6 {
		goto g
	}
	v = 1
	w = Fn9547(m, e, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto c
	}
	A = e
	B = v
	C = 4
h:
	D = 9
	E = A
	F = C
	G = B
i:
	Fn9530(m, D, G, 0, F, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = b + 528
	return
b:
	H = Fn3621(m, d, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 16
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if I != 0 {
		goto j
	}
	P = c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto d
l:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	d = X
	goto b
f:
	u = 1
	Fn9529(m, u, 2)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		D = u
		E = c
		F = c
		G = c
		goto i
	}
a:
	return
c:
	if t == 1 {
		d = c
		goto b
	}
	g = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 6 {
		goto l
	}
	if x == 1 {
		d = c
		goto b
	}
	y = 2
	z = Fn9547(m, g, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		d = z
		goto b
	}
	A = g
	B = y
	C = 5
	goto h
g:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	f = T
	goto c
j:
	h = c
m:
	Z = *(*int32)(unsafe.Add(a, uint32(H)+32))
	J = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+8, b+16, 128, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if J != 0 {
		goto n
	}
	s = h
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != 0 {
		h = s
		goto m
	}
	P = s
	goto k
n:
	K = J
	L = h
p:
	i = 1
	j = K - i
	k = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	if uint32(k) < 4352 {
		r = i
		goto e
	}
	l = 126
	n = 0
q:
	o = int32(uint32(l+n) >> 1)
	N = o << 3
	ab = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42])))
	if uint32(k) < uint32(ab) {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
	if uint32(k) <= uint32(ac) {
		goto s
	}
	p = l
	q = o + 1
t:
	if uint32(q) < uint32(p) {
		l = p
		n = q
		goto q
	}
	r = i
e:
	O = L + r
	if j != 0 {
		K = j
		L = O
		goto p
	}
	s = O
	goto o
r:
	p = o
	q = n
	goto t
s:
	r = 2
	goto e
}
func Fn3955(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, b, p, q, r, g, s, t, u, d, f, v, w, x, y int32
	var z, A, B, c, h, C, D, E, i, F, G, H, I, J, K, L int32
	var N, j, O, P, Q, R, S, k, T, U, V, W, X, l, Y, Z int32
	var aa, ab, ac, n, ad, ae, af, ag, ah int32
	e = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 84
	if q == 8 {
		goto d
	}
	g = e
e:
	s = Fn9566(m, p, g, 9288694, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if f == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(y) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(i)+856))
	I = *(*int32)(unsafe.Add(a, uint32(H)+208))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, 1, F, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 96
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11878(m, 0, 8916315, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if L&1 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+856))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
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
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, n)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, b, q, r, s, g, t, u, v, d, e, w, x, y, z int32
	var A, B, C, c, h, D, E, F, G, H, i, I, j, J, K, L int32
	var N, O, P, Q, k, R, S, T, U, V, l, W, X, Y, Z, aa int32
	var n, ab, ac, ad, ae, af, o, ag, ah, ai, aj, ak int32
	f = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if r == 8 {
		goto d
	}
	g = f
e:
	t = Fn9566(m, q, g, 8556841, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(j)+856))
	L = *(*int32)(unsafe.Add(a, uint32(K)+216))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, j, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11878(m, 0, 8916315, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto k
	}
	i = 2
l:
	Fn9543(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	i = 1
	goto l
j:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if P&1 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+76))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn4099(m, Y, ad, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, b, q, r, s, g, t, u, v, d, e, w, x, y, z int32
	var A, B, C, c, h, D, E, F, G, H, i, I, j, J, K, L int32
	var N, O, P, Q, k, R, S, T, U, V, l, W, X, Y, Z, aa int32
	var n, ab, ac, ad, ae, af, o, ag, ah, ai, aj, ak int32
	f = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 68
	if r == 8 {
		goto d
	}
	g = f
e:
	t = Fn9566(m, q, g, 8556841, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(j)+856))
	L = *(*int32)(unsafe.Add(a, uint32(K)+220))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, j, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11878(m, 0, 8916315, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto k
	}
	i = 2
l:
	Fn9543(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	i = 1
	goto l
j:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if P&1 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(k)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(l)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+76))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn4099(m, Y, ad, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, l, w, x, i, y, h, n, d, j, z, o, A, e, B int32
	var C, D, E, F, f, G, H, I, J, p, K, L, N, k, c, g int32
	var O, q, P, r, s, Q, t, u, R int32
	v = m.G0
	b = v - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == 3 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = Fn9493(m, 2, F, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 39
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = Fn27194(m, I, f+1, l1+16, J, b+44)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if L != 0 {
		r = f
		s = 0
		goto d
	}
	N = 39
	*(*uint16)(unsafe.Add(a, uint32(f+p+1))) = uint16(N)
	k = f
	c = p + 2
e:
	g = Fn9490(m, c&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if c != 0 {
		goto f
	}
g:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(P)
	r = k
	s = g
d:
	Fn9443(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = s
h:
	m.G0 = b + 48
	return t
i:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = -4294967295
	Fn11874(m, u, 9229755, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = Fn27199(m, w, l1+16, x, b+44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = 1
	d = h - n
	j = h + n
	switch j {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if j == -1 {
		goto i
	}
	e = Fn9490(m, h+2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 39
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	if d == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, e+1, i, d)
b:
	D = 39
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(D)
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d+2))) = uint8(E)
	Fn28045(m, i)
	a = m.M
	k = e
	c = j
	goto e
a:
	return 0
j:
	t = 0
	goto h
k:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -4294967295
	Fn11874(m, o, 9229755, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967297
	Fn11874(m, 1, 9229755, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.MemoryCopy(m, q, k, c)
	goto g
}
func Fn4635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, o, h, G, H, I, J, p, K, d, b, L, N, e, O int32
	var q, P, i, j, r, s, t, f, u, g, v, Q, k, R, S, T int32
	var l, U, V, W, X, w, Y, Z, aa, x, ab, y, ac, z, A, ad int32
	var B, C, n, ae, D, E, af int32
	F = m.G0
	c = F - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 2 {
		goto h
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[46]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto i
	}
	k = b
j:
	if k == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, S+16, 0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	E = 0
	Fn11878(m, E, 8479709, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C&3 == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	if n != 0 {
		goto n
	}
	D = 1
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
f:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	A = 0
	Fn8929(m, A, 8192, 8911708, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	B = z - 16
	goto e
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aa - 16
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if ab != 0 {
		B = x
		goto e
	}
	y = 0
	Fn11878(m, y, 8916859, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	Fn9529(m, 1, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
h:
	if o != 1 {
		goto p
	}
	h = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 4 {
		goto q
	}
	I = Fn9553(m, h, c+12, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
	p = 0
	Fn9530(m, 9, 1, p, p, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
q:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	goto f
a:
	return
c:
	l = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 4 {
		goto r
	}
	W = Fn9553(m, l, c+12, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto g
	}
	w = 0
	Fn9530(m, 9, 2, w, w, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	if b == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if e == b {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto s
	}
	t = e
t:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == b)
	if f == b {
		g = u
		goto d
	}
	if f != 0 {
		t = f
		goto t
	}
	g = u
d:
	v = g
u:
	if v != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[46]))
	k = Q
	goto j
s:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = P
	j = q - 1
w:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto w
	}
	g = s
	goto d
v:
	v = 0
	goto u
k:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
r:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	goto g
n:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+600))
	*(*int32)(unsafe.Add(a, uint32(n)+600)) = C
	D = ae
	goto o
}
func Fn4722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, c, ac, ad, ae, af, ag, ah, ai, C, aj, ak, D, o, E, p int32
	var q, al, F, am, d, G, H, I, J, r, f, s, g, t, an, ao int32
	var u, K, L, N, h, i, ap, aq, ar, O, e, as, at, v, P, au int32
	var av, aw, Q, ax, w, ay, az, b, aA, aB, aC, R, S, aD, aE, x int32
	var y, aF, T, z, U, j, k, aG, V, aH, aI, W, A, X, B, l int32
	var Y, aJ, n, aK, aL, Z, aM, aN, aa, aO, aP int32
	_ = aD
	ab = m.G0
	c = ab - 16
	m.G0 = c
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[49]))
	ae = *(*int32)(unsafe.Add(a, _consts[50]))
	if ad|ae&8 == 0 {
		goto n
	}
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ah = Fn9561(m, ag, 8632053, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aj == 47 {
		goto a
	}
	ak = Fn28030(m, C, 9215678)
	a = m.M
	if ak != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	if D != 0 {
		d = D
		goto c
	}
	o = 0
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	if E == o {
		d = o
		goto c
	}
	p = E
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if F != 0 {
		p = F
		goto p
	}
	d = o
c:
	if d == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(G) < 7 {
		goto a
	}
	H = d + 16
	I = 9215587
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if J != 0 {
		goto s
	}
	N = I
t:
	h = N
	i = 0
d:
	ap = Fn27873(m, i)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = Fn27873(m, aq)
	a = m.M
	if ap-ar != 0 {
		goto a
	}
	O = 0
	e = Fn4841(m, H, G, O, 2, O)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = 0
	P = Fn4882(m, e+16, at, v, v, v)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&64 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto f
	}
	Fn9443(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
f:
	if P == 0 {
		goto g
	}
	w = P + 36
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = Fn4839(m, ay, az, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aB == 47 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == 0 {
		goto v
	}
	x = S
w:
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(y+(aF|x)<<2)))
	if T == -1 {
		goto x
	}
	z = T + y
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if U == b {
		B = z
		goto h
	}
	j = z
	k = U
y:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aG != x {
		goto e
	}
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V != aH {
		goto e
	}
	aI = Fn28009(m, k+16, b+16, V)
	a = m.M
	if aI == 0 {
		B = j
		goto h
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if W == -1 {
		goto z
	}
	A = W + y
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X != b {
		j = A
		k = X
		goto y
	}
	B = A
h:
	l = B
i:
	if l != 0 {
		Y = l
		goto j
	}
	n = 0
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aK&64 != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aL - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto l
	}
	Fn9443(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
l:
	if n == 0 {
		goto g
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(n)+106)))
	if aN&8 != 0 {
		goto A
	}
	aa = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
m:
	m.G0 = c + 16
	return
a:
	aO = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[aO].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto m
n:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if af&8 != 0 {
		goto a
	}
	goto o
b:
	return
C:
	am = *(*int32)(unsafe.Add(a, uint32(q)+104))
	d = am
	goto c
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if al != 1 {
		goto C
	}
	goto r
s:
	r = d + 17
	f = I
	s = 6
	g = J
D:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		h = f
		i = g
		goto d
	}
	if s == 0 {
		h = f
		i = g
		goto d
	}
	if g != t {
		goto E
	}
F:
	u = 1
	K = f + u
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L != 0 {
		r = r + u
		f = K
		s = s - u
		g = L
		goto D
	}
	N = K
	goto t
E:
	an = Fn27873(m, g)
	a = m.M
	ao = Fn27873(m, t)
	a = m.M
	if an != ao {
		h = f
		i = g
		goto d
	}
	goto F
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto m
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = aJ
	goto k
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = Fn11258(m, w, b+17, aC-1)
	a = m.M
	if R != 0 {
		Y = R
		goto j
	}
	n = 0
	goto k
v:
	aD = Fn11774(m, b)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aE
	goto w
x:
	l = 0
	goto i
z:
	l = 0
	goto i
A:
	aa = 2
	goto B
}
func Fn4723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, c, ac, ad, ae, af, ag, ah, ai, C, aj, ak, D, o, E, p int32
	var q, al, F, am, d, G, H, I, J, r, f, s, g, t, an, ao int32
	var u, K, L, N, h, i, ap, aq, ar, O, e, as, at, v, P, au int32
	var av, aw, Q, ax, w, ay, az, b, aA, aB, aC, R, S, aD, aE, x int32
	var y, aF, T, z, U, j, k, aG, V, aH, aI, W, A, X, B, l int32
	var Y, aJ, n, aK, aL, Z, aM, aN, aa, aO, aP int32
	_ = aD
	ab = m.G0
	c = ab - 16
	m.G0 = c
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if ac != 1 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[49]))
	ae = *(*int32)(unsafe.Add(a, _consts[50]))
	if ad|ae&8 == 0 {
		goto n
	}
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ah = Fn9561(m, ag, 8632053, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aj == 47 {
		goto a
	}
	ak = Fn28030(m, C, 9215678)
	a = m.M
	if ak != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	if D != 0 {
		d = D
		goto c
	}
	o = 0
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	if E == o {
		d = o
		goto c
	}
	p = E
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if F != 0 {
		p = F
		goto p
	}
	d = o
c:
	if d == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(G) < 7 {
		goto a
	}
	H = d + 16
	I = 9215587
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if J != 0 {
		goto s
	}
	N = I
t:
	h = N
	i = 0
d:
	ap = Fn27873(m, i)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = Fn27873(m, aq)
	a = m.M
	if ap-ar != 0 {
		goto a
	}
	O = 0
	e = Fn4841(m, H, G, O, 2, O)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = 0
	P = Fn4882(m, e+16, at, v, v, v)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if av&64 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto f
	}
	Fn9443(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
f:
	if P == 0 {
		goto g
	}
	w = P + 36
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = Fn4839(m, ay, az, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aB == 47 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S == 0 {
		goto v
	}
	x = S
w:
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(y+(aF|x)<<2)))
	if T == -1 {
		goto x
	}
	z = T + y
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if U == b {
		B = z
		goto h
	}
	j = z
	k = U
y:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aG != x {
		goto e
	}
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V != aH {
		goto e
	}
	aI = Fn28009(m, k+16, b+16, V)
	a = m.M
	if aI == 0 {
		B = j
		goto h
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if W == -1 {
		goto z
	}
	A = W + y
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X != b {
		j = A
		k = X
		goto y
	}
	B = A
h:
	l = B
i:
	if l != 0 {
		Y = l
		goto j
	}
	n = 0
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aK&64 != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aL - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto l
	}
	Fn9443(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
l:
	if n == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if aN != 0 {
		goto A
	}
	aa = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
m:
	m.G0 = c + 16
	return
a:
	aO = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[aO].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto m
n:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if af&8 != 0 {
		goto a
	}
	goto o
b:
	return
C:
	am = *(*int32)(unsafe.Add(a, uint32(q)+104))
	d = am
	goto c
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if al != 1 {
		goto C
	}
	goto r
s:
	r = d + 17
	f = I
	s = 6
	g = J
D:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		h = f
		i = g
		goto d
	}
	if s == 0 {
		h = f
		i = g
		goto d
	}
	if g != t {
		goto E
	}
F:
	u = 1
	K = f + u
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L != 0 {
		r = r + u
		f = K
		s = s - u
		g = L
		goto D
	}
	N = K
	goto t
E:
	an = Fn27873(m, g)
	a = m.M
	ao = Fn27873(m, t)
	a = m.M
	if an != ao {
		h = f
		i = g
		goto d
	}
	goto F
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto m
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = aJ
	goto k
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = Fn11258(m, w, b+17, aC-1)
	a = m.M
	if R != 0 {
		Y = R
		goto j
	}
	n = 0
	goto k
v:
	aD = Fn11774(m, b)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aE
	goto w
x:
	l = 0
	goto i
z:
	l = 0
	goto i
A:
	aa = 3
	goto B
}
func Fn5414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, g, a, d, h, i, j, k, l, e, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, f int32
	c = 0
	g = m.G0
	a = g - 112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	d = -1
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*uint8)(unsafe.Add(b, uint32(a)+55)) = uint8(c)
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+40))) = a + 55
	*(*int32)(unsafe.Add(b, uint32(a+36))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+32))) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 80
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 84
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 88
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 76
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 92
	i = Fn9565(m, h, 8992948, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto c
	}
	f = d
d:
	m.G0 = a + 112
	return f
a:
	return 0
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+55)))
	l = *(*int32)(unsafe.Add(b, uint32(a)+56))
	if 0 < l {
		goto e
	}
	e = 5
f:
	Fn5445(m, a+96, k+e, 9078213, 10)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+92))
	p = *(*int32)(unsafe.Add(b, uint32(a)+76))
	Fn5485(m, a+96, o, p, l1, l4)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+88))
	s = *(*int32)(unsafe.Add(b, uint32(a)+72))
	Fn5446(m, a+96, r, s)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+84))
	v = *(*int32)(unsafe.Add(b, uint32(a)+68))
	Fn5446(m, a+96, u, v)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+60))
	Fn5481(m, a+96, x)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(a)+80))
	A = *(*int32)(unsafe.Add(b, uint32(a)+64))
	Fn5446(m, a+96, z, A)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+56))
	if 0 < C {
		goto g
	}
h:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a)+55)))
	if G == 1 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l5))) = -559038242
	I = *(*int32)(unsafe.Add(b, uint32(a)+100))
	*(*int32)(unsafe.Add(b, uint32(l3))) = I
	J = *(*int32)(unsafe.Add(b, uint32(a)+96))
	*(*int32)(unsafe.Add(b, uint32(l2))) = J
	f = 0
	goto d
e:
	e = 7
	goto f
g:
	Fn5446(m, a+96, 9024139, 5)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+56))
	Fn5481(m, a+96, E)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	Fn5446(m, a+96, 9121958, 6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, t, d, e, u, j, v, g, k, l, w int32
	var c, x, y, z, A, B, C, D, E, F, h, G, H, f, I, i int32
	var J, n, K, L int32
	var N int64
	_ = G
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	q = Fn9565(m, p, 8580701, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if s == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = b + 8
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	x = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	switch x - 1 {
	case 0:
		goto f
	default:
		h = 0
	case 3:
		goto g
	}
c:
	m.G0 = c + 16
	if h == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I != 10 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if n&65280 != 0 {
		goto j
	}
k:
	Fn11805(m, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = Fn9490(m, d&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(v)
	goto b
l:
	base.MemoryCopy(m, j, t, d)
	goto m
g:
	E = Fn2935(m, l, g, k, 1, 512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = base.B2i32(E == 0)
	goto c
f:
	y = Fn8017(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	A = Fn8023(m, l, c+12, g+k, c+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8018(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = A
	goto c
h:
	G = Fn9987(m, l3, 8590271, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	goto k
}
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, t, b, u, v, w, j, x, y, k, z, A, c, d, e, B int32
	var l, C, D, n, E, F, G, f, o, g, h, H, I, J, K, p int32
	var L, N, q, O, P, r, Q, s, R, S int32
	_ = I
	i = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	if v == 8 {
		goto d
	}
	j = i
e:
	x = Fn9566(m, u, j, 8990917, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if z == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
d:
	j = l0 + 16
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	d = Fn28022(m, l2)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto j
	}
k:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if D != 0 {
		goto l
	}
	n = 2
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	E = Fn11261(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < G {
		goto n
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Q - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn11804(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(A-8)))
	if c != 0 {
		goto i
	}
	goto h
j:
	base.MemoryCopy(m, l, l2, d)
	goto k
l:
	n = 3
	goto m
n:
	f = 0
	o = f
	g = f
	h = f
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = Fn10036(m, H+g, b+40, b - -64, 1, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(K+h)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn9584(m, l1, p+16, L, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = o + 1
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < O {
		o = q
		g = g + 16
		h = h + 4
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if P == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, q, r, c, s, t, e, u, g, v, w, x, y, h int32
	var z, i, A, B, C, j, D, k, E, F, G, l, H, n, I, J int32
	var K, o, L, p, N, O int32
	var P, Q, R int64
	_ = w
	f = m.G0
	b = f + -64
	m.G0 = b
	d = Fn9464(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1145323859
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	c = Fn9467(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 103079215104
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(t)
	P = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	e = Fn9490(m, l1&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if l1 != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	w = Fn10036(m, l2, f+-16, f+-32, 2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if y == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if C == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if G == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	n = H - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if K == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	m.G0 = b - -64
	return
a:
	return
f:
	base.MemoryCopy(m, g, l0, l1)
	goto g
}
func Fn6033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, l, e, f, n, x, y, o, z, p, A, q, B int32
	var C, D, E, F, g, r, G, d, H, I, h, J, K, i, L, N int32
	var O, P, c, s, Q, R, j, k, t, S, T, U int32
	var V, W int64
	_ = D
	u = m.G0
	b = u - 48
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if v&8 != 0 {
		goto e
	}
	l = 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if A != 0 {
		goto h
	}
	g = f
i:
	if p != 0 {
		goto j
	}
	r = 0
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if G&4 == 0 {
		i = g
		goto c
	}
	d = Fn9474(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, d, I, int32(156))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if J&64 != 0 {
		i = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	i = d
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10039(m, i, L, N, b+8, p, r, l, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if P != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if t&65280 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = W
d:
	m.G0 = b + 48
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = w
	goto f
g:
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	if n != 0 {
		goto m
	}
n:
	o = 0
	Fn11878(m, o, 8491231, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
m:
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[61]))
	if x == y {
		goto d
	}
	goto n
a:
	return
h:
	q = *(*int32)(unsafe.Add(a, uint32(e-32)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+84))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, b+36, b+28, b+40, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = F
	goto i
j:
	r = l0 + 48
	goto k
l:
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn9486(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, V, b, W, B, X, C, Y, h, d, D, E, F, Z, aa, n int32
	var o, p, q, ab, ac, G, c, ad, f, H, ae, af, ag, I, ah, J int32
	var ai, K, L, i, aj, ak, N, r, s, O, al, am, t, u, an, P int32
	var v, Q, j, k, ao, R, ap, aq, S, w, T, x, y, e, ar, as int32
	var at, au, z, av, aw, ax, ay, az, aA, A, aB, l, U, aC int32
	_, _, _ = al, as, az
	g = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 2 {
		goto o
	}
	C = 9
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 7 {
		goto p
	}
	h = l0 - -64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto q
	}
	if D == 4 {
		goto r
	}
	F = 2
	Z = Fn9560(m, h, b+12, b+8, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto s
	}
	n = h
	o = F
	p = C
	q = 28
e:
	Fn9530(m, p, o, 0, q, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	if e == 0 {
		goto t
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if au != 10 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if av != 1 {
		goto h
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if aw != 7 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ax == d {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
u:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto v
	}
	t = O
w:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(u+(an|t)<<2)))
	if P == -1 {
		goto x
	}
	v = P + u
	Q = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if Q == c {
		x = v
		goto i
	}
	j = v
	k = Q
y:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ao != t {
		goto c
	}
	if k == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != ap {
		goto c
	}
	aq = Fn28009(m, k+16, c+16, R)
	a = m.M
	if aq == 0 {
		x = j
		goto i
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if S == -1 {
		goto z
	}
	w = S + u
	T = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if T != c {
		j = w
		k = T
		goto y
	}
	x = w
i:
	y = x
j:
	e = y
	goto f
k:
	H = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae&4 != 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+(ai|f)<<2)))
	if K == -1 {
		r = H
		goto d
	}
	L = K
B:
	i = L + J
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aj != f {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ak != 0 {
		goto l
	}
	s = i
m:
	e = s
	goto f
n:
	if c != 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = ad
	goto k
q:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	c = G
	goto n
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = ac
	goto n
o:
	B = 2
	Fn9529(m, B, B)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		n = g
		o = g
		p = 1
		q = 0
		goto e
	}
a:
	return
p:
	n = l0 + 48
	o = 1
	p = C
	q = 6
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	f = E
	goto k
d:
	s = r
	goto m
A:
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(af) {
		goto C
	}
D:
	s = 0
	goto m
C:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = ag + f<<4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ah != 0 {
		r = I
		goto d
	}
	goto D
E:
	r = H
	goto d
l:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N != -1 {
		L = N
		goto B
	}
	goto E
v:
	al = Fn11774(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = am
	goto w
x:
	y = 0
	goto j
z:
	y = 0
	goto j
t:
	ar = *(*int32)(unsafe.Add(a, _consts[61]))
	as = Fn9987(m, ar, 8881018, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, _consts[62]))
	az = Fn9574(m, l1, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l-24))) = U
	*(*int32)(unsafe.Add(a, uint32(l-28))) = aB
	*(*int32)(unsafe.Add(a, uint32(l-32))) = A
	if U&65280 != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l-8))) = 0
	goto b
F:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	goto G
}
func Fn6726(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, F, b, G, H, r, I, J, l, K, s, n, o, p, L, k int32
	var t, u, v, w, c, h, N, x, O, y, P, f, Q, R, z, S int32
	var T, g, A, B, C, U, V, W, X, D, Y, q, i, j, Z, E int32
	var aa, d int32
	e = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G != 0 {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch H {
	case 0, 2:
		goto f
	case 1:
		goto g
	default:
		d = e
	}
a:
	m.G0 = b + 16
	return d
g:
	J = 47
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(J)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if K != 23127440 {
		goto c
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	n = b + 12
	o = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if o == s {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if p == 0 {
		goto d
	}
	if n == 0 {
		v = p
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+60))
	t = L
	u = p
i:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	v = u
h:
	w = v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto k
	}
	h = Fn9490(m, c&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	x = h + 16
	if c != 0 {
		goto l
	}
m:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(O)
	y = l0 - -64
	P = Fn28022(m, y)
	a = m.M
	g = h
	A = c
	B = y
	C = P
n:
	U = Fn11788(m, g+16, A, b+11, 1, B, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		d = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	D = X - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		d = e
		goto a
	}
	Fn9443(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	d = e
	goto a
f:
	r = 0
	Fn11878(m, r, 8895340, r)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		d = -1
		goto a
	}
b:
	return 0
e:
	i = Fn28022(m, q)
	a = m.M
	j = Fn9490(m, i&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	E = j + 16
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(aa)
	d = e
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto q
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&64 == 0 {
		goto r
	}
s:
	z = l0 - -64
	S = Fn28022(m, z)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = f
	A = T
	B = z
	C = S
	goto n
d:
	k = 0
	if n == k {
		w = k
		goto j
	}
	t = k
	u = k
	goto i
k:
	q = l0 - -64
	goto e
l:
	base.MemoryCopy(m, x, w, c)
	goto m
q:
	q = l0 - -64
	goto e
r:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	goto s
o:
	base.MemoryCopy(m, E, q, i)
	goto p
}
func Fn6770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, f, o, p, q, r, h, s, i, d, t, u, v, w, x int32
	var y, e, z, A, B, c, g, C, D, E, F, j, G, H, I, k int32
	var J, l, K int32
	var L, N, O, P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2097152
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	p = Fn9565(m, o, 8702610, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f-4128)))
	if r != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i < 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto g
	}
	e = Fn9465(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(A)
	N = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = N
	B = int32(*(*uint16)(unsafe.Add(a, _consts[64])))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(B)
	c = e
d:
	*(*int32)(unsafe.Add(a, uint32(f-4152))) = c
	g = Fn9464(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(D)
	E = 25207
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f-4116))) = g
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	j = b + 20
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[66])) = F
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	G = Fn6730(m, f-4168, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	l = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto l
	}
	Fn9443(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	P = *(*int64)(unsafe.Add(a, uint32(b+20)))
	*(*int64)(unsafe.Add(a, _consts[66])) = base.I64_rotl(P, int64(32))
c:
	m.G0 = b + 32
	return
a:
	return
e:
	h = 0
	Fn11878(m, h, 8873261, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
f:
	d = Fn9465(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(u)
	L = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	v = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	c = d
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	x = Fn11854(m, 0, 8953440, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto d
h:
	O = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_rotl(O, int64(32))
	goto i
j:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(f-4160))) = I
	goto k
l:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn7148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, b, i, aa, C, j, D, e, k, E, F, ab, l, ac, ad, f int32
	var G, n, H, I, ae, o, p, c, q, af, J, r, K, s, g, L int32
	var N, ag, t, ah, ai, O, h, u, P, Q, aj, v, w, d, ak, x int32
	var y, z, R, al, S, am, T, A, U, B, V, W, X, Y int32
	Z = m.G0
	b = Z - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto c
	}
	C = b + 31
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j < 0 {
		goto d
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ad)
	f = j
	G = C
e:
	n = G - 1
	H = 10
	I = base.I32_div_u_s(f, H)
	ae = f - I*H | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ae)
	if 9 < uint32(f) {
		f = I
		G = n
		goto e
	}
	o = n
f:
	p = o
	c = C - o
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q != 0 {
		goto h
	}
	J = b + 19
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r < 0 {
		goto i
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(ai)
	O = J
	h = r
j:
	u = O - 1
	P = 10
	Q = base.I32_div_u_s(h, P)
	aj = h - Q*P | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aj)
	if 9 < uint32(h) {
		O = u
		h = Q
		goto j
	}
	v = u
k:
	w = v
	d = J - v
l:
	if p == w {
		goto m
	}
	ak = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto n
	}
	x = d
o:
	if x == 0 {
		goto a
	}
	y = p
	z = w
	R = x
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[70]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[70]))))
	if S == T {
		goto q
	}
	B = S - T
b:
	m.G0 = b + 32
	V = 0 - B
	if V != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = base.B2i32(uint32(X) < uint32(W)) - base.B2i32(uint32(W) < uint32(X))
s:
	return Y
c:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = i + 16
	c = aa
	goto g
d:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	e = D - j
	k = b + 30
t:
	E = 10
	F = base.I32_div_u_s(e, E)
	ab = e - F*E | 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ab)
	l = k - 1
	if 9 < uint32(e) {
		e = F
		k = l
		goto t
	}
	ac = 45
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	o = l
	goto f
h:
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = q + 16
	d = af
	goto l
i:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(K)
	s = b + 18
	g = K - r
u:
	L = 10
	N = base.I32_div_u_s(g, L)
	ag = g - N*L | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ag)
	t = s - 1
	if 9 < uint32(g) {
		s = t
		g = N
		goto u
	}
	ah = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ah)
	v = t
	goto k
m:
	B = 0
	goto b
a:
	B = base.B2i32(uint32(d) < uint32(c)) - ak
	goto b
n:
	x = c
	goto o
q:
	A = 1
	U = R - A
	if U != 0 {
		y = y + A
		z = z + A
		R = U
		goto p
	}
	goto a
r:
	Y = V
	goto s
}
func Fn7326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, aa, b, s, t, ab, c, ac, u, v, ad, w, d, x, ae, af int32
	var y, j, z, A, B, C, D, ag, e, f, g, h, ah, k, ai, aj int32
	var ak, al, am, an, l, ao, E, ap, F, aq, G, n, H, ar, I, as int32
	var J, at, K, o, L, au, N, av, O, aw, P, p, Q, ax, R, ay int32
	var S, az, T, q, U, aA, V, aB, W, aC, X, r, Y, aD, aE, aF int32
	var aG, aH, Z, aI int32
	i = 0
	aa = m.G0
	b = aa - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-3) <= 4294967293 {
		goto i
	}
	c = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac != 6 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != 0 {
		d = w
		goto e
	}
	y = 0
k:
	j = y + 16
	z = 0
	if s == 1 {
		k = z
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 3 {
		goto l
	}
	B = 2
	if A == B {
		k = z
		goto c
	}
	C = l0 - -64
	D = Fn9550(m, C, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D != 2 {
		goto m
	}
	e = 9
	f = C
	g = B
	h = 2
d:
	Fn9530(m, e, h, 0, g, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
n:
	Z = 0
	Fn11878(m, Z, 8604829, Z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
f:
	ao = *(*int32)(unsafe.Add(a, _consts[71]))
	E = Fn11258(m, ao, 8465854, 17)
	a = m.M
	if E != 0 {
		goto o
	}
	n = 0
p:
	if n != 0 {
		goto q
	}
	H = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	ar = *(*int32)(unsafe.Add(a, _consts[71]))
	I = Fn11258(m, ar, 8472443, 17)
	a = m.M
	if I != 0 {
		goto s
	}
	o = 0
t:
	if o != 0 {
		goto u
	}
	L = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	au = *(*int32)(unsafe.Add(a, _consts[71]))
	N = Fn11258(m, au, 8709572, 14)
	a = m.M
	if N != 0 {
		goto w
	}
	p = 0
x:
	if p != 0 {
		goto y
	}
	Q = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	ax = *(*int32)(unsafe.Add(a, _consts[71]))
	R = Fn11258(m, ax, 8877469, 17)
	a = m.M
	if R != 0 {
		goto A
	}
	q = 0
B:
	if q != 0 {
		goto C
	}
	U = 0
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	aA = *(*int32)(unsafe.Add(a, _consts[71]))
	V = Fn11258(m, aA, 8755849, 16)
	a = m.M
	if V != 0 {
		goto E
	}
	r = 0
F:
	if r != 0 {
		goto G
	}
	Y = 0
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	aD = Fn11488(m, j, b+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto I
	}
	if l != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	am = Fn9000(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto n
	}
	l = 1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	ak = Fn8912(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto g
	}
	goto h
c:
	ai = Fn8912(m, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
	if k != 0 {
		goto g
	}
	l = 0
	goto f
m:
	k = base.B2i32(D != 0)
	goto c
i:
	t = 1
	Fn9529(m, t, 2)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		e = t
		f = i
		g = i
		h = i
		goto d
	}
a:
	return
e:
	x = 16
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = Fn28022(m, d+x)
	a = m.M
	if ae == af {
		y = d
		goto k
	}
	e = 9
	f = c
	g = x
	h = 1
	goto d
j:
	u = 1
	v = Fn9547(m, c, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if v != 0 {
		d = v
		goto e
	}
	e = 9
	f = c
	g = 16
	h = u
	goto d
o:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	aq = *(*int32)(unsafe.Add(a, _consts[21]))
	if F != 0 {
		goto K
	}
	G = aq
L:
	n = G
	goto p
K:
	G = F
	goto L
q:
	H = n + 16
	goto r
s:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(as+20)))
	at = *(*int32)(unsafe.Add(a, _consts[21]))
	if J != 0 {
		goto M
	}
	K = at
N:
	o = K
	goto t
M:
	K = J
	goto N
u:
	L = o + 16
	goto v
w:
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(av+20)))
	aw = *(*int32)(unsafe.Add(a, _consts[21]))
	if O != 0 {
		goto O
	}
	P = aw
P:
	p = P
	goto x
O:
	P = O
	goto P
y:
	Q = p + 16
	goto z
A:
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(ay+20)))
	az = *(*int32)(unsafe.Add(a, _consts[21]))
	if S != 0 {
		goto Q
	}
	T = az
R:
	q = T
	goto B
Q:
	T = S
	goto R
C:
	U = q + 16
	goto D
E:
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	aC = *(*int32)(unsafe.Add(a, _consts[21]))
	if W != 0 {
		goto S
	}
	X = aC
T:
	r = X
	goto F
S:
	X = W
	goto T
G:
	Y = r + 16
	goto H
I:
	if l != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
U:
	Fn8994(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto V
J:
	Fn8999(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn8997(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, w, b, x, y, z, A, n, B, o, g, C, h, D, p, E int32
	var F, G, d, q, H, i, e, j, I, J, k, r, K, s, L, t int32
	var c, N, u, O, P, v, Q int32
	var f int64
	l = 0
	w = m.G0
	b = w - 112
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	y = Fn9565(m, x, 9227716, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != -1 {
		goto c
	}
d:
	m.G0 = b + 112
	return
a:
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 25639048 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto b
	}
	E = Fn9493(m, p, 16, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto b
	}
	d = 4
	q = l
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = H + d
	e = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-e)))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = J + d
	r = *(*int32)(unsafe.Add(a, uint32(i+e)))
	*(*int32)(unsafe.Add(a, uint32(k+e))) = r
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k-e))) = j
	if r&65280 != 0 {
		goto l
	}
m:
	s = q + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(s) < uint32(L) {
		d = d + 16
		q = s
		goto k
	}
b:
	t = *(*int32)(unsafe.Add(a, _consts[72]))
	if t != 0 {
		goto n
	}
	c = Fn9465(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = c
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5668
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn9057(m, 5669)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[72]))
	v = P
o:
	Fn11522(m, v, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
e:
	n = Fn9474(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryCopy(m, n, o, int32(156))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	goto j
l:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto m
n:
	v = t
	goto o
}
func Fn7555(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, L, c, h, q, N, l, O, P, r, s, Q, n, g, o, R int32
	var S, t, T, U, p, u, v, w, V, W, d, x, y, z, A, B int32
	var X, i, j, k, C, D, E, F, Y, b, e, G, Z, H, aa, I int32
	var J, ab, ac, K int32
	f = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-5) <= 4294967291 {
		goto h
	}
	l = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	r = 1
	s = Fn9547(m, l, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s != 0 {
		n = s
		goto d
	}
	i = l
	j = 4
	k = r
c:
	C = 9
	D = i
	E = j
	F = k
j:
	Fn9530(m, C, F, 0, E, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	return
b:
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if G == 0 {
		goto k
	}
	H = 16
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto l
	}
	I = 0
m:
	J = Fn7553(m, n+H, G, l2, aa, I, e, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ac&64 != 0 {
		goto n
	}
	K = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	goto e
p:
	b = d
	e = base.B2i32(B != 0)
	goto b
q:
	b = d
	e = 0
	goto b
h:
	q = 1
	Fn9529(m, q, 4)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		C = q
		D = f
		E = 0
		F = f
		goto j
	}
a:
	return
d:
	g = 1
	if h == g {
		b = f
		e = g
		goto b
	}
	o = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto r
	}
	t = 2
	T = Fn9553(m, o, c+12, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto f
	}
	i = o
	j = 0
	k = t
	goto c
i:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	n = P
	goto d
f:
	if uint32(h) < 3 {
		b = f
		e = g
		goto b
	}
	p = l0 + 80
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if u != 6 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	d = W
g:
	if h != 4 {
		b = d
		e = g
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if x == 3 {
		b = d
		e = g
		goto b
	}
	y = 2
	if x == y {
		goto q
	}
	z = 4
	A = l0 + 96
	B = Fn9550(m, A, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if B != 2 {
		goto p
	}
	i = A
	j = y
	k = z
	goto c
r:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	goto f
s:
	if u == 1 {
		d = f
		goto g
	}
	v = 3
	w = Fn9547(m, p, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if w != 0 {
		d = w
		goto g
	}
	i = p
	j = 5
	k = v
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Z = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto e
l:
	I = b + H
	goto m
n:
	K = 6
	goto o
}
func Fn7561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Z, b, aa, ab, ac, k, ad, l, ae, af, h, n, y, g, z, ag int32
	var A, ah, c, B, C, D, ai, aj, ak, al, am, an, ao, ap, e, d int32
	var E, f, o, aq, p, F, ar, q, G, as, r, H, at, s, I, au int32
	var t, J, av, K, L, aw, N, O, P, ax, i, u, ay, az, v, w int32
	var Q, R, S, x, T, U, V, W, X, aA, aB, aC, Y, aD, aE, aF int32
	var j, aG int32
	var aH, aI int64
	_ = aE
	Z = m.G0
	b = Z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aa = Fn7562(m, l0, l1, l2, l3, l5, 20, 1, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn11805(m, 25554344)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[73])) = k
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, _consts[74])) = ad
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[75])) = l
	if k&65280 != 0 {
		goto k
	}
l:
	if k&255 == 0 {
		goto d
	}
	af = m.G0
	h = af - 16
	m.G0 = h
	n = -1
	y = *(*int32)(unsafe.Add(a, _consts[52]))
	if y == 0 {
		j = n
		goto b
	}
	g = y
m:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z != 0 {
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if A != 0 {
		g = A
		goto m
	}
	j = n
b:
	m.G0 = h + 16
	if j != -1 {
		goto d
	}
	Fn11805(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return aa
a:
	return 0
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	goto l
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if ah&16 == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aE = Fn11301(m, aD, 8616486, 20, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
r:
	j = 0
	goto b
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ag != 1 {
		goto p
	}
	goto o
q:
	c = 8616486
	B = 20
	C = 5381
s:
	D = 7
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c+D))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 33
	d = ai + (aj+(ak+(al+(am+(an+(ao+(ap+C*e)*e)*e)*e)*e)*e)*e)*e
	E = 8
	f = c + E
	o = B - E
	if uint32(D) < uint32(o) {
		c = f
		B = o
		C = d
		goto s
	}
	switch o - 1 {
	case 0:
		K = f
		L = d
		goto e
	case 1:
		t = f
		J = d
		goto f
	case 2:
		s = f
		I = d
		goto g
	case 3:
		r = f
		H = d
		goto h
	case 4:
		q = f
		G = d
		goto i
	case 5:
		p = f
		F = d
		goto j
	case 6:
		goto t
	default:
		N = d
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+60))
	if P != 0 {
		goto v
	}
w:
	j = n
	goto b
e:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	N = aw + L*33
	goto u
f:
	av = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	K = t + 1
	L = av + J*33
	goto e
g:
	au = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = s + 1
	J = au + I*33
	goto f
h:
	at = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	I = at + H*33
	goto g
i:
	as = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = q + 1
	H = as + G*33
	goto h
j:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	G = ar + F*33
	goto i
t:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	p = c + 9
	F = aq + d*33
	goto j
v:
	ax = *(*int32)(unsafe.Add(a, uint32(O)+80))
	i = 0
x:
	u = *(*int32)(unsafe.Add(a, uint32(i+ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ay != N|-2147483648 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if az != 20 {
		goto c
	}
	v = u + 16
	w = 8616486
	Q = 20
y:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if R == S {
		goto z
	}
	U = R - S
A:
	if U != 0 {
		goto c
	}
	V = g + i<<2
	W = V + 48
	aH = *(*int64)(unsafe.Add(a, uint32(W)))
	X = V + 56
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(h))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aB
	*(*int64)(unsafe.Add(a, uint32(W))) = aI
	Fn11805(m, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
c:
	Y = i + 4
	if P<<2 != Y {
		i = Y
		goto x
	}
	goto w
z:
	x = 1
	T = Q - x
	if T != 0 {
		v = v + x
		w = w + x
		Q = T
		goto y
	}
	U = 0
	goto A
}
func Fn7668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, U, V, q, j, r, W, s, X, Y, Z, t, d, u, aa, v int32
	var ab, ac, ad, ae, w, b, x, af, y, ag, ah, ai, aj, z, A, e int32
	var B, C, ak, k, D, al, am, E, l, F, an, G, ao, ap, aq, H int32
	var f, I, ar, J, as, at, au, av, K, c, L, aw, N, ax, ay, az int32
	var aA, O, P, g, Q, R, aB, aC, aD, aE, n, S, h, aF, aG, o int32
	var T, i, aH int32
	var aI, aJ int64
	p = 0
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < p {
		goto k
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	if q != 0 {
		goto l
	}
m:
	if l2 == 3 {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if A == 0 {
		goto i
	}
	e = l0 + 54
	B = 0
	C = A
n:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ak == l1 {
		goto o
	}
	o = C
p:
	T = B + 1
	if uint32(T) < uint32(o) {
		e = e + 3
		B = T
		C = o
		goto n
	}
i:
	i = 1
g:
	aH = m.G0
	m.G0 = aH + 32
	return i
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = p
q:
	r = l0 + 102 + j<<1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if l1 != W {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l1 != X {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y != 0 {
		goto r
	}
s:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	if t == 0 {
		goto c
	}
	d = l0 + 176
	u = t
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if s != aa {
		goto u
	}
	aI = *(*int64)(unsafe.Add(a, uint32(d-4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aI
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac == 0 {
		goto d
	}
	i = 0
	goto g
a:
	z = j + 1
	if z != q {
		j = z
		goto q
	}
	goto m
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if w == 0 {
		goto a
	}
	b = l0 + 267
	x = w
v:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b-2))))
	if s != af {
		goto w
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aj == 0 {
		goto a
	}
	i = 0
	goto g
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae != 0 {
		goto a
	}
	goto d
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z != 0 {
		goto c
	}
	goto s
u:
	v = u - 1
	if v != 0 {
		d = d + 12
		u = v
		goto t
	}
	goto c
w:
	y = x - 1
	if y != 0 {
		b = b + 3
		x = y
		goto v
	}
	goto a
o:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	D = 0
	al = m.G0
	m.G0 = al - 32
	am = m.G0
	if am < D {
		goto x
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	if E != 0 {
		goto y
	}
z:
	if l2+1 == 3 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if P == 0 {
		goto j
	}
	g = l0 + 54
	Q = 0
	R = P
A:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aB == k {
		goto B
	}
	n = R
C:
	S = Q + 1
	if uint32(S) < uint32(n) {
		g = g + 3
		Q = S
		R = n
		goto A
	}
j:
	h = 1
h:
	aF = m.G0
	m.G0 = aF + 32
	if h == 0 {
		goto D
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	o = aG
	goto p
x:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	l = D
E:
	F = l0 + 102 + l<<1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if k != an {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if k != ao {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap != 0 {
		goto F
	}
G:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	if H == 0 {
		goto e
	}
	f = l0 + 176
	I = H
H:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f-8))))
	if G != ar {
		goto I
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(f-4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if at == 0 {
		goto f
	}
	h = 0
	goto h
b:
	O = l + 1
	if O != E {
		l = O
		goto E
	}
	goto z
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	if K == 0 {
		goto b
	}
	c = l0 + 267
	L = K
J:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c-2))))
	if G != aw {
		goto K
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aA == 0 {
		goto b
	}
	h = 0
	goto h
e:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av != 0 {
		goto b
	}
	goto f
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq != 0 {
		goto e
	}
	goto G
I:
	J = I - 1
	if J != 0 {
		f = f + 12
		I = J
		goto H
	}
	goto e
K:
	N = L - 1
	if N != 0 {
		c = c + 3
		L = N
		goto J
	}
	goto b
B:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	aD = Fn7668(m, l0, aC, l2+2)
	a = m.M
	if aD != 0 {
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
		n = aE
		goto C
	}
	h = 0
	goto h
D:
	i = 0
	goto g
}
func Fn7841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, t, k, u, v, w, n, x, o, y, z, i, c, f int32
	var d, l, p, A, j, e, B, C, D, E, g, F, q, r, G int32
	s = m.G0
	b = s - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t == 6 {
		i = l1
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	if k&65280 != 0 {
		goto e
	}
	n = k
f:
	if n&255 == 6 {
		goto g
	}
	o = Fn9559(m, b, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != 0 {
		i = b
		c = o
		goto b
	}
	Fn9535(m, 1, 4, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = b
h:
	Fn11805(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto j
	}
	d = 0
k:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+(c+f+15)))))
	if 32 < uint32(l) {
		goto l
	}
	if l&59 == 9 {
		goto d
	}
	switch l {
	case 0, 10, 11, 12, 32:
		goto d
	default:
	}
l:
	if d != 0 {
		goto m
	}
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		g = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	g = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F&64 != 0 {
		goto n
	}
	q = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	if i != b {
		goto i
	}
	r = i
	goto h
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	n = w
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	i = b
	c = x
	goto b
a:
	return
m:
	j = d + f
	e = Fn9490(m, j&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if j != 0 {
		goto p
	}
q:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e+f+d+16))) = uint8(C)
	g = e
	goto c
r:
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	g = A
	goto c
d:
	p = d - 1
	if f+p != 0 {
		d = p
		goto k
	}
	goto r
p:
	base.MemoryCopy(m, e+16, c+16, j)
	goto q
n:
	q = 6
	goto o
}
func Fn7857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, L, o, N, p, g, O, P, q, r, Q, s, t, u, v, R int32
	var c, S, T, w, x, h, y, z, A, B, C, i, D, U, e, b int32
	var V, j, W, X, k, E, F, f, G, H, Y, I, d, Z, l, aa int32
	var J, K, ab, ac int32
	n = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != n {
		goto d
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto e
	}
	q = 1
	r = Fn9547(m, g, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r != 0 {
		c = r
		goto b
	}
	s = q
	t = 9
	u = g
	v = 4
f:
	Fn9530(m, t, s, 0, v, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
b:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto h
	}
	x = c + 16
	h = x
i:
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((z-123)&255) < 181 {
		i = y
		goto c
	}
	A = z - 58
	if uint32(A&255) <= 38 {
		goto j
	}
k:
	B = 1
	C = h + B
	if uint32(C) < uint32(x+w) {
		h = C
		goto i
	}
	i = B
c:
	D = i
l:
	if D == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = Fn9490(m, e&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	j = b + 16
	if e != 0 {
		goto n
	}
o:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = X
p:
	E = b + k
	F = E + 15
	f = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if f == 57 {
		goto q
	}
	if base.B2i32(f != 122)&base.B2i32(f != 90) != 0 {
		goto r
	}
	G = f - 25
s:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	H = k - 1
	if H != 0 {
		k = H
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Y + 1
	d = Fn9490(m, I&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto t
	}
u:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l+17))) = uint8(aa)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J == 48 {
		goto v
	}
	K = J
w:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(K)
	Fn9443(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return
d:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		p = 0
		s = p
		t = n
		u = 0
		v = p
		goto f
	}
a:
	return
e:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	c = P
	goto b
g:
	Fn9543(m, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
h:
	D = 1
	goto l
j:
	if base.I32_wrap_i64(int64(base.Ui64(int64(541165879423))>>(uint(base.I64_extend_i32_u(A))%64)))&1 != 0 {
		i = y
		goto c
	}
	goto k
m:
	Fn9538(m, 1, 8518490, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
n:
	base.MemoryCopy(m, j, c+16, e)
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	ac = f + 1
	*(*uint8)(unsafe.Add(a, uint32(E+15))) = uint8(ac)
	return
q:
	G = 48
	goto s
t:
	base.MemoryCopy(m, d+17, j, l)
	goto u
v:
	K = 49
	goto w
}
func Fn7896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, T, p, c, U, V, q, r, W, s, X, t, d, Y int32
	var Z, u, v, aa, e, f, ab, ac, w, x, ad, g, h, ae, af, y int32
	var z, ag, i, j, A, B, C, D, ah, k, ai, E, F, G, H, I int32
	var aj, ak, J, l, K, al, L, N, O, P, Q, R, S, am, an, ao int32
	var ap, aq int32
	n = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) <= 2 {
		goto h
	}
	if b != 3 {
		goto i
	}
	d = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto j
	}
	u = 1
	v = Fn9547(m, d, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if v == 0 {
		i = d
		j = u
		goto b
	}
	e = v
k:
	f = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 6 {
		goto l
	}
	w = 2
	x = Fn9547(m, f, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x == 0 {
		i = f
		j = w
		goto b
	}
	g = x
m:
	h = l0 + 80
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ae == 6 {
		goto n
	}
	y = 3
	z = Fn9547(m, h, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if z != 0 {
		k = z
		goto c
	}
	i = h
	j = y
b:
	A = 4
	B = i
	C = j
	D = 9
o:
	Fn9530(m, D, C, 0, A, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
p:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn7898(m, l1, l, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ao = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	return
q:
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if an != 0 {
		goto p
	}
	goto d
e:
	Fn9530(m, S, R, 0, P, Q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
f:
	P = O
	Q = L
	R = N
	S = 9
	goto e
g:
	K = l0 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al == 7 {
		goto q
	}
	L = K
	N = 2
	O = 6
	goto f
h:
	if b != 2 {
		goto r
	}
	c = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto s
	}
	q = 1
	r = Fn9547(m, c, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if r != 0 {
		l = r
		goto g
	}
	L = c
	N = q
	O = 4
	goto f
r:
	o = 2
	Fn9529(m, o, o)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		p = 0
		P = p
		Q = p
		R = n
		S = 1
		goto e
	}
a:
	return
s:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	l = V
	goto g
c:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai == 0 {
		goto d
	}
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(F) < uint32(G) {
		goto t
	}
	H = G
u:
	I = Fn7897(m, e, g+E, k+E, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	ak = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ak&64 != 0 {
		goto v
	}
	J = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	return
i:
	s = 3
	Fn9529(m, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	A = t
	B = t
	C = n
	D = 1
	goto o
j:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	e = Z
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ac
	goto m
n:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	k = af
	goto c
t:
	H = F
	goto u
v:
	J = 6
	goto w
}
func Fn7926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, s, L, d, N, O, t, u, P, e, v, f, Q, R, w int32
	var x, S, g, y, h, T, U, z, A, V, i, W, j, X, Y, B int32
	var C, Z, k, aa, ab, ac, D, E, ad, F, G, H, I, ae, af, J int32
	var ag, ah, ai, K, l, n, o, p, q, r, aj int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c-5) <= 4294967291 {
		goto f
	}
	d = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto g
	}
	t = 1
	u = Fn9547(m, d, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u == 0 {
		l = d
		n = t
		goto b
	}
	e = u
h:
	v = 34
	if c == 1 {
		goto i
	}
	f = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 6 {
		goto j
	}
	w = 2
	x = Fn9547(m, f, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x == 0 {
		l = f
		n = w
		goto b
	}
	g = x
k:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 3 <= uint32(c) {
		goto l
	}
	if y == 1 {
		D = v
		E = b
		goto e
	}
m:
	Fn9538(m, 2, 8602337, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
c:
	Fn9530(m, o, q, 0, r, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
f:
	s = 1
	Fn9529(m, s, 4)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		o = s
		p = b
		q = b
		r = 0
		goto c
	}
a:
	return
b:
	o = 9
	p = l
	q = n
	r = 4
	goto c
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	e = O
	goto h
i:
	F = v
	G = b
	H = 44
n:
	I = Fn7442(m, G, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if I != -500 {
		goto o
	}
p:
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = R
	goto k
e:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	F = D
	G = E
	H = ad
	goto n
q:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	D = ac
	E = k
	goto e
d:
	if y != 1 {
		goto m
	}
	if W == 1 {
		goto q
	}
	Fn9538(m, 3, 8602337, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
l:
	h = l0 + 80
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if T == 6 {
		goto r
	}
	z = 3
	A = Fn9547(m, h, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if A == 0 {
		l = h
		n = z
		goto b
	}
	i = A
s:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if c != 4 {
		goto t
	}
	j = l0 + 96
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if X == 6 {
		goto u
	}
	B = 4
	C = Fn9547(m, j, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if C != 0 {
		k = C
		goto d
	}
	o = 9
	p = j
	q = B
	r = 4
	goto c
r:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	i = U
	goto s
t:
	k = b
	goto d
u:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Y
	goto d
o:
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = Fn7446(m, 0, base.I32_extend8_s(H), base.I32_extend8_s(F), I, af, e+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if J == 0 {
		goto v
	}
	K = J
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto p
v:
	ah = Fn7447(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = ah
	goto w
}
func Fn8028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, W, b, X, o, Y, Z, aa, ab, A, ac, B, ad, ae, p, e int32
	var d, C, af, ag, q, r, ah, D, s, E, h, i, ai, F, aj, ak int32
	var G, t, H, u, j, al, am, an, I, v, J, w, f, g, x, ao int32
	var ap, K, L, N, k, l, aq, ar, as, at, au, O, P, y, av, aw int32
	var Q, ax, R, ay, az, n, aA, S, aB, aC, aD, aE, aF, aG, T, U int32
	var aH, V, aI, aJ, c int32
	_ = af
	z = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if X == z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = -1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn9858(m, Y, b+28, b+24, b+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == -1 {
		goto l
	}
	p = l0 + 88
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if al == 42 {
		goto n
	}
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = an + 16
	v = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J == v {
		k = I
		l = v
		goto c
	}
	w = e + 1
	f = I
	g = J
p:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x == 0 {
		goto q
	}
	if g == x {
		goto e
	}
	ao = Fn27873(m, g)
	a = m.M
	ap = Fn27873(m, x)
	a = m.M
	if ao == ap {
		goto e
	}
	k = f
	l = g
c:
	aq = Fn27873(m, l)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	as = Fn27873(m, ar)
	a = m.M
	if aq-as == 0 {
		goto f
	}
	c = 0
a:
	m.G0 = b + 32
	return c
k:
	c = z
	goto a
b:
	return 0
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ab == 0 {
		c = o
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ac - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		c = o
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9443(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	c = o
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(P)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if av&2 == 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	Fn8929(m, 0, 2, 9033037, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aG == 0 {
		goto s
	}
	T = -1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aH - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		c = T
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9443(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	c = T
	goto a
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto t
	}
	q = C
u:
	r = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = *(*int32)(unsafe.Add(a, uint32(r+(ah|q)<<2)))
	if D == -1 {
		goto v
	}
	s = D + r
	E = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if E == d {
		u = s
		goto h
	}
	h = s
	i = E
w:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ai != q {
		goto d
	}
	if i == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F != aj {
		goto d
	}
	ak = Fn28009(m, i+16, d+16, F)
	a = m.M
	if ak == 0 {
		u = h
		goto h
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == -1 {
		goto x
	}
	t = G + r
	H = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if H != d {
		h = t
		i = H
		goto w
	}
	u = t
h:
	j = u
i:
	if j != 0 {
		P = j
		goto g
	}
	c = 0
	goto a
t:
	af = Fn11774(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = ag
	goto u
v:
	j = 0
	goto i
x:
	j = 0
	goto i
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = Fn11258(m, p, at, au)
	a = m.M
	if O != 0 {
		P = O
		goto g
	}
	c = 0
	goto a
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if am == 0 {
		goto f
	}
	goto o
y:
	k = L
	l = v
	goto c
q:
	k = f
	l = g
	goto c
e:
	K = 1
	L = f + K
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if N != 0 {
		w = w + K
		f = L
		g = N
		goto p
	}
	goto y
r:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aw == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9443(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aA&64 == 0 {
		S = 1
		aB = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = aB + S
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	c = 1
	goto a
s:
	c = -1
	goto a
}
func Fn8186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, r, K, L, e, N, O, P, Q, R, S, T, U, s, b, t int32
	var u, v, V, W, X, g, w, x, h, y, z, i, f, A, Y, Z int32
	var j, B, k, C, c, aa, ab, l, D, n, d, ac, E, o, p, ad int32
	var ae, F, G, q, H, af, ag, I int32
	if l1 != 0 {
		goto e
	}
	b = l0
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u != 0 {
		goto g
	}
	if t != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	I = 0
i:
	return I
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if J == 0 {
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if U != 0 {
		goto l
	}
	s = 0
m:
	b = l0 + s
	goto f
j:
	r = l0 + 168
	Fn8258(m, l0, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if L == 0 {
		goto b
	}
	e = l0 + 84
	N = Fn8244(m, e, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		I = -1
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = Fn8262(m, e, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	Fn8272(m, e, 23096680)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		base.MemoryFill(m, e, int32(0), int32(84))
		return -1
	}
a:
	return 0
b:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(T)
	goto k
l:
	s = 84
	goto m
g:
	if t == 0 {
		goto n
	}
	z = u
	i = 1
o:
	f = z
	A = i
p:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = A + Y - Z + base.B2i32(j != 0)
	if j != 0 {
		f = j
		A = B
		goto p
	}
	k = B
	C = i
q:
	c = Fn9490(m, k&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	if C != 0 {
		goto r
	}
	l = c + 16
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		q = l
		goto c
	}
	n = l
	d = D
t:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ac - E
	if o != 0 {
		goto u
	}
v:
	p = n + o
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad == 0 {
		q = p
		goto c
	}
	ae = 47
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ae)
	F = p + 1
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G != 0 {
		n = F
		d = G
		goto t
	}
	q = F
c:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return H
n:
	if b == 0 {
		goto w
	}
	v = 1
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V != 0 {
		g = v
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W != 0 {
		g = v
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = base.B2i32(X != 0)
d:
	w = g
x:
	x = 0
	h = base.B2i32(w != x)
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if y == x {
		k = h
		C = h
		goto q
	}
	z = y
	i = h
	goto o
w:
	w = 0
	goto x
r:
	ab = 47
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ab)
	l = c + 17
	goto s
u:
	base.MemoryCopy(m, n, E, o)
	goto v
h:
	af = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	return 0
}
func Fn8272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, c, q, r, s, t, u, d, b, v, e, w, x, y, f int32
	var z, A, B, g, C, D, E, h, F, G, H, l, I, J, n, K int32
	var L, N, i, O, P, Q, R, S, T, j, U, V, W, k, X, Y int32
	var Z, aa int32
	_ = R
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto h
	}
	if l0 == 0 {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	c = 0
	if l1 == c {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		d = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t == 0 {
		d = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = base.B2i32(u != 0)
b:
	if d == 1 {
		b = l1
		goto d
	}
c:
	aa = m.G0
	m.G0 = aa + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if v == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F != h {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto u
	}
v:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if N == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if O != i {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
f:
	R = Fn8231(m, l0, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if T == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 0 {
		goto y
	}
z:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if X != k {
		goto A
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto c
j:
	b = 25491344
	goto d
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != e {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto l
B:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[x].(func(*base.Module, int32, int32))(m, b, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto C
	}
a:
	return
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != f {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto n
D:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[A].(func(*base.Module, int32, int32))(m, b, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto E
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C != g {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto p
F:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[D].(func(*base.Module, int32, int32))(m, b, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto G
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[G].(func(*base.Module, int32, int32))(m, b, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[I].(func(*base.Module, int32, int32))(m, b, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto t
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[K].(func(*base.Module, int32, int32))(m, b, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto v
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[P].(func(*base.Module, int32, int32))(m, b, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto x
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if U != j {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto z
H:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[V].(func(*base.Module, int32, int32))(m, b, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto I
A:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[Y].(func(*base.Module, int32, int32))(m, b, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn8494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, b, t, u, v, i, w, x, d, y, z, A, c, B, j int32
	var C, e, k, D, l, E, F, G, H, n, o, I, J, K, p, L int32
	var N, q, f, r, O, P, Q, R, S, g, T int32
	var U int64
	_ = G
	h = 0
	s = m.G0
	b = s - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 164
	u = Fn9565(m, t, 8702592, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if w == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = Fn8912(m, i+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = Fn8910(m, A+16, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	e = d - 32
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+14)))
	if D != 1 {
		goto c
	}
	l = 0
	Fn11878(m, l, 8917025, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
a:
	return
f:
	Fn9543(m, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	j = 0
	Fn8929(m, j, 2, 8395835, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	G = Fn8495(m, e, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if n&24 != 0 {
		f = n
		goto d
	}
	o = b + 16
	base.MemoryFill(m, o, int32(0), int32(144))
	I = Fn12073(m, c, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f = K
d:
	r = Fn27663(m, c, f, b+172)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
e:
	Fn9443(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	R = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto b
l:
	p = 0
	Fn8929(m, p, 8192, 8913098, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	q = N | 8
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	f = q
	goto d
i:
	U = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(d-24))) = c
	S = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d-20))) = S
	g = Fn9498(m, 1, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if P == 0 {
		goto m
	}
	goto e
	goto e
}
func Fn8766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, b, j, h, k, z, A, B, C, D, E, F, G, l int32
	var H, I, J, K, n, L, N, O, P, o, i, p, Q, R, q, r int32
	var s, S, T, U, V, t, f, W, X, Y, Z, c, d, u, aa, v int32
	var ab, w, ac, ad, g, ae int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto f
	}
	e = 1
	if l0 == 0 {
		c = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		c = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = *(*int32)(unsafe.Add(a, uint32(h)+556))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[F].(func(*base.Module, int32))(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+128))
	H = *(*int32)(unsafe.Add(a, uint32(l)+556))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.T0[I].(func(*base.Module, int32))(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K != 0 {
		goto h
	}
	f = 0
	if l1 == f {
		c = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l1 == W {
		c = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+136))
	m.T0[Y].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = f
b:
	g = c
c:
	ae = m.G0
	m.G0 = ae + 32
	return g
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ad)
	g = 0
	goto c
e:
	d = l1
	u = 0
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if aa != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	w = u + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(w) < uint32(ac) {
		d = d + 24
		u = w
		goto i
	}
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[A].(func(*base.Module, int32, int32, int32, int32))(m, h, 2030, 9210829, 8919842)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l1 == 0 {
		c = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+136))
	m.T0[D].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = 1
		goto c
	}
a:
	return 0
h:
	if l1 == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P == 0 {
		goto l
	}
	o = 0
	i = o
	p = o
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11805(m, Q+i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = p + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(q) < uint32(r) {
		i = i + 24
		p = q
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l1 != s {
		goto o
	}
	t = r
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	if t == 0 {
		goto d
	}
	goto e
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = *(*int32)(unsafe.Add(a, uint32(n)+556))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32, int32, int32, int32))(m, n, 2014, 9210829, 8903143)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 1
	goto c
o:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+136))
	m.T0[T].(func(*base.Module, int32, int32))(m, l0, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = V
	goto p
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ab + 1
	goto k
}
func Fn8840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, w, b, k, x, y, z, i, l, n, o, A, B, p, C, d int32
	var D, h, q, r, E, F, j, s, t, G, H, I, e, f, J, K int32
	var u, L, v, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, g int32
	_, _, _, _ = O, R, V, Z
	c = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	if l2 != 0 {
		goto c
	}
	i = c
	l = k
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n != 0 {
		goto e
	}
	o = c
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = Fn9281(m, A, B, p, 2, C, o, p, b+40, b+36)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d != 0 {
		goto g
	}
	r = 1
h:
	if r != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
k:
	V = 25638512
	W = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	X = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Z = Fn11319(m, 25638472, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = W
	ab = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Fn9443(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	g = d
b:
	m.G0 = b + 48
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	x = Fn11852(m, b+44, 0, 8632042, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = x
		l = z
		goto d
	}
a:
	return 0
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(n)
	o = b + 16
	goto f
g:
	r = q
	goto h
i:
	if h != 0 {
		goto l
	}
	j = q
m:
	s = 2002
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if j != 0 {
		goto n
	}
	t = 8753390
o:
	G = *(*int32)(unsafe.Add(a, uint32(l4)+556))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, l4, s, 9210829, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == e {
		g = e
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if J&64 != 0 {
		g = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	u = K - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		g = e
		goto b
	}
	Fn9443(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = e
	goto b
l:
	Fn9443(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = F
	goto m
n:
	t = j + 16
	goto o
j:
	v = Fn11258(m, 25638516, h, i)
	a = m.M
	if v != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
p:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	O = 25638556
	P = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = Fn11318(m, 25638516, Q, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = P
	Fn28045(m, N)
	a = m.M
	goto q
}
func Fn8872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, c, g, e, H, h, I, i, J, K, L int32
	var N, O, P, j, Q, R, S, T, U, V, W, f, X, k, Y, d int32
	var Z, aa int64
	_ = V
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	switch p - 1 {
	case 0:
		goto g
	default:
	case 5:
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[79]))
	w = *(*int32)(unsafe.Add(a, uint32(l6)+556))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32))(m, l6, 2014, 9210829, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 32
	return d
g:
	z = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[A].(func(*base.Module, int32))(m, l7)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l6)+556))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	m.T0[D].(func(*base.Module, int32))(m, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.T0[F].(func(*base.Module, int32))(m, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	if l2 == 0 {
		goto e
	}
	if l3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
e:
	c = l1 + 131
	g = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if g != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[81]))
	if e == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == H {
		goto c
	}
	h = e + c<<3
	Z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Z + 1
c:
	if l8 == 0 {
		goto d
	}
	if g == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l8)))
	if c == I {
		goto d
	}
	i = l8 + c<<3
	aa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aa + 1
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, J, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto i
	}
	f = 0
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if k == 0 {
		d = f
		goto b
	}
	m.T0[k].(func(*base.Module, int32))(m, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = f
	goto b
h:
	r = *(*int32)(unsafe.Add(a, _consts[82]))
	s = *(*int32)(unsafe.Add(a, uint32(l6)+556))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32, int32, int32, int32))(m, l6, 2006, 9210829, r)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = 1
		goto b
	}
a:
	return 0
i:
	if l4 != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l6)+520))
	if P == 2006 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	j = 2
	Q = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(j)%32))+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn11872(m, j, 8953238, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.T0[T].(func(*base.Module, int32, int32))(m, l5, 6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = m.T0[l9].(func(*base.Module, int32) int32)(m, l10)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = 1
	goto j
}
func Fn8915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, s, E, F, G, H, t, k, u, l, n, I, v, J, c int32
	var o, e, K, p, q, f, w, L, g, x, h, N, y, O, P, Q int32
	var R, i, d, S, z, A, T, j, U, B, V, W, X, C, Y, Z int32
	var aa, r int32
	D = m.G0
	b = D - 4128
	m.G0 = b
	if l2 != 0 {
		goto i
	}
j:
	if l0 != 0 {
		goto k
	}
l:
	r = 0
e:
	m.G0 = b + 4128
	return r
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto j
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s == 46 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if s == 47 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 0 {
		goto m
	}
c:
	F = Fn8916(m, l0, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = F
	goto e
m:
	H = *(*int32)(unsafe.Add(a, _consts[52]))
	if base.B2i32(H != 0) == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	if t != 0 {
		c = t
		goto d
	}
	k = 0
	u = *(*int32)(unsafe.Add(a, _consts[52]))
	if u == k {
		c = k
		goto d
	}
	l = u
n:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if v != 0 {
		l = v
		goto n
	}
	c = k
d:
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		q = o
		f = -1
		goto f
	}
	e = o
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e+(c+15)))))
	if K == 47 {
		goto r
	}
	p = e - 1
	if p != 0 {
		e = p
		goto q
	}
	q = p
	f = -1
f:
	if f == 0 {
		goto b
	}
	w = c + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if L == 91 {
		goto b
	}
	g = Fn28022(m, l1)
	a = m.M
	x = g + q
	h = Fn9490(m, x+1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g != 0 {
		goto s
	}
t:
	y = h + g
	O = 58
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(O)
	if f != 0 {
		goto u
	}
v:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(x+h))) = uint8(P)
	i = h
w:
	d = i
x:
	if d == 0 {
		goto g
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if S == 0 {
		goto g
	}
	z = 58
	A = Fn28014(m, d, z)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if T == z {
		goto y
	}
	j = 0
z:
	if j != 0 {
		goto A
	}
	B = 0
B:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	V = Fn9116(m, b+32, 4096, 8562068, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 4096 <= V {
		goto C
	}
h:
	C = Fn8916(m, b+32, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if C == 0 {
		d = B
		goto x
	}
	Fn9443(m, i)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		r = C
		goto e
	}
a:
	return 0
b:
	Q = Fn9499(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = Q
	goto w
D:
	J = *(*int32)(unsafe.Add(a, uint32(n)+104))
	c = J
	goto d
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I != 1 {
		goto D
	}
	goto p
r:
	q = e
	f = e - 1
	goto f
s:
	base.MemoryCopy(m, h, l1, g)
	goto t
u:
	base.MemoryCopy(m, y+1, w, f)
	goto v
g:
	Fn9443(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto l
y:
	j = A
	goto z
A:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(U)
	B = j + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn8929(m, 0, 8, 8956968, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn9215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, s, t, u, v, l, w, c, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, n, o, P, Q, p int32
	var R, S, T, h, U, f, V, W, q, X, Y, Z, r, aa, g, ab int32
	var ac, i, ad, ae, j, af, ag, k, ah, ai int32
	_ = y
	d = m.G0
	b = d + -64
	m.G0 = b
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	if l0 == 0 {
		goto d
	}
	n = 8702188
	o = 8604401
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = Fn28022(m, n)
	a = m.M
	p = Fn11258(m, P, n, Q)
	a = m.M
	if p == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = Fn28022(m, o)
	a = m.M
	T = Fn11258(m, R, o, S)
	a = m.M
	h = T
i:
	if h == 0 {
		goto d
	}
	Fn9212(m, d+-40, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	V = Fn9632(m, h, f, f, f, d+-20, d+-24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aa&4 == 0 {
		j = r
		goto e
	}
	g = Fn9474(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, g, ac, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ad&64 != 0 {
		j = g
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	j = g
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = 0
	Fn10039(m, j, af, ag, k, 1, d+-40, k, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	Fn11805(m, d+-40)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	m.G0 = b - -64
	return
g:
	if l3 == 0 {
		goto b
	}
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, _consts[84]))
	y = Fn9574(m, c+16, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[84]))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9656(m, A, B, 8849590, 7, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[84]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9655(m, E, F, 8867211, 4, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9212(m, c, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[84]))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9651(m, J, K, 8515749, 6, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn11805(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn10011(m, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = c + 32
	goto b
f:
	e = l1
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 16
	Fn8929(m, t, s, 8580673, d+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		e = l
		goto k
	}
	goto b
a:
	return
h:
	h = 0
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11880(m, 8579499, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9443(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, J, K, L, N, O, h, P, Q, c, R, d, S, T, U int32
	var u, V, v, W, w, x, k, X, Y, y, p, e, Z, aa, f, i int32
	var q, z, ab, ac, ad, A, ae, B, af, C, D, l, ag, ah, E, r int32
	var g, ai, aj, n, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, F, G, aA, o, aB, H, aC, aD, aE, aF, j, aG int32
	var aH, I, aI, aJ, aK, aL, aM, aN, s int32
	b = l0
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t != 10 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	b = aL + 8
	goto l
b:
	return s
n:
	aM = Fn11655(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	s = aM
	goto b
m:
	switch t - 6 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	goto n
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	if G == aA {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aJ = Fn11787(m, I+16, aI, 8842612, 10)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	return aJ
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if R != 2 {
		goto c
	}
	d = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S&4 != 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+(W|d)<<2)))
	if w == -1 {
		p = d
		goto d
	}
	x = w
t:
	k = x + v
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X != d {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if Y != 0 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = d
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z != 10 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	f = aa + 8
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	q = 1
	z = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ab&4 != 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B+(af|q)<<2)))
	if C == -1 {
		r = z
		goto e
	}
	D = C
w:
	l = D + B
	ag = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ag != q {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ah != 0 {
		goto i
	}
	g = l
j:
	if g == 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai == 10 {
		goto x
	}
	n = g
y:
	if f == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ak == 6 {
		goto z
	}
c:
	al = *(*int32)(unsafe.Add(a, _consts[86]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+208))
	return am
o:
	if l1 != 0 {
		goto A
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if P&64 != 0 {
		s = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	return h
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = Fn9849(m, K, L)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return N
	}
a:
	return 0
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch an - 6 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, _consts[86]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+208))
	return az
d:
	e = p
	goto g
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(T) {
		goto D
	}
E:
	e = 0
	goto g
D:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = U + 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if V != 0 {
		p = u
		goto d
	}
	goto E
F:
	p = d
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y != -1 {
		x = y
		goto t
	}
	goto F
u:
	f = e
	goto h
e:
	g = r
	goto j
v:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(q) < uint32(ac) {
		goto G
	}
H:
	g = 0
	goto j
G:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = ad + 16
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ae != 0 {
		r = A
		goto e
	}
	goto H
I:
	r = z
	goto e
i:
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if E != -1 {
		D = E
		goto w
	}
	goto I
x:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	n = aj + 8
	goto y
C:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = Fn9849(m, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return aw
B:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = Fn9849(m, ao, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return aq
r:
	o = F + 48
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if aB&128 == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if H == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aE = Fn9849(m, aC, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return aE
k:
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aG&64 != 0 {
		s = j
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aH + 1
	return j
}
func Fn9868(m *base.Module, l0 int32) {
	a := m.M
	var d, g, r, h, b, s, i, j, t, u, R, v, w, x, S, y int32
	var k, l, z, n, T, c, U, A, f, B, C, o, D, E, F, G int32
	var H, I, J, p, q, e, K, L, N, O, P, Q int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == d {
		goto a
	}
	r = 12
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(r) <= uint32(h) {
		goto c
	}
	b = h
d:
	if h == 0 {
		c = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 1 {
		goto e
	}
	z = s
	n = d
f:
	T = *(*int32)(unsafe.Add(a, uint32(g+n*20)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(int32(uint32(T)>>19)&192<<(uint(n<<1+2)%32)) | int64(z))
	c = b
b:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if U&64 == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+c*20)+8))
	if A&100663296 == 0 {
		goto a
	}
	if 11 < uint32(c) {
		goto a
	}
	f = int32(uint32(A)>>19) & 192
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = (0 - b) & 3
	if C != 0 {
		goto g
	}
	p = c
	q = B
h:
	if 3 <= uint32(b-9) {
		goto i
	}
	Q = q
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
a:
	return
c:
	b = r
	goto d
e:
	i = g + 28
	j = 2
	t = s
	u = d
k:
	R = *(*int32)(unsafe.Add(a, uint32(i-20)))
	v = 19
	w = 192
	x = int32(int64(int32(uint32(R)>>(uint(v)%32))&w<<(uint(j)%32)) | int64(t))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	y = 2
	k = int32(int64(int32(uint32(S)>>(uint(v)%32))&w<<(uint(j+y)%32)) | int64(x))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = u + y
	if b&14 != l {
		i = i + 40
		j = j + 4
		t = k
		u = l
		goto k
	}
	if b&1 == 0 {
		c = b
		goto b
	}
	z = k
	n = l
	goto f
g:
	o = c<<1 + 2
	D = c
	E = B
	F = C
l:
	G = 1
	H = D + G
	I = int32(int64(E) | int64(f<<(uint(o)%32)))
	J = F - G
	if J != 0 {
		o = o + 2
		D = H
		E = I
		F = J
		goto l
	}
	p = H
	q = I
	goto h
i:
	e = p<<1 + 8
	K = q
	L = p - 12
m:
	N = 4
	O = int32(int64(int32(int64(int32(int64(int32(int64(K)|int64(f<<(uint(e-6)%32))))|int64(f<<(uint(e-N)%32))))|int64(f<<(uint(e-2)%32)))) | int64(f<<(uint(e)%32)))
	P = L + N
	if P != 0 {
		e = e + 8
		K = O
		L = P
		goto m
	}
	Q = O
	goto j
}
func Fn9932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, e, f, q, r, s, t, u, v, w, c, x, y int32
	var z, A, B, C, g, D, E, F, h, G, H, I, J, K, L, d int32
	var N, i, j, O, P, Q, R, S, T, U, k, l, V, W int32
	n = m.G0
	b = n - 48
	m.G0 = b
	Fn9872(m, l1+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9872(m, l1+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if q != 64 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r != 64 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if s != 6 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if t != 6 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	c = Fn9884(m, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9879(m, l0+8, c, u)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	h = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	Fn9928(m, b+24, f, 512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(b) <= uint32(I) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn9910(m, b, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9911(m, J, b, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = Fn9866(m, l0, 181, 0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto g
	default:
	}
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if j != 1 {
		goto i
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = Fn9923(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if T == 1 {
		goto j
	}
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if U != 1 {
		goto c
	}
j:
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = l + 8
c:
	m.G0 = b + 48
	return
a:
	return
f:
	Fn9882(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	g = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
g:
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(i)
	goto h
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(j)
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	goto k
}
func Fn10057(m *base.Module) int32 {
	a := m.M
	var j, n, c, g, C, o, p, D, q, r, h, s, E, F, i, G int32
	var H, I, J, b, t, u, K, k, l, v, w, d, x, L, f, N int32
	var O, P, Q, R, S, T, y, U, z, V, W, X, Y, A, B, e int32
	j = 0
	n = *(*int32)(unsafe.Add(a, _consts[52]))
	if n == j {
		e = j
		goto a
	}
	c = n
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o != 0 {
		c = o
		goto c
	}
	e = j
a:
	return e
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p&1048576 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p | 1048576
	q = *(*int32)(unsafe.Add(a, _consts[90]))
	if 25638088 < uint32(q) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+60))
	i = Fn11264(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if I == 0 {
		e = i
		goto a
	}
	Fn11272(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	b = i
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if u == 0 {
		e = b
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+80))
	k = c + 48
	l = K
	v = u << 2
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 1
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	x = w * 24
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = x + L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O & -17
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 == 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(d)+12))
		T = Fn11775(m, d+16, S)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = (y | U) << 2
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z+V)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(X+z))) = x
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y + 1
	A = 4
	B = v - A
	if B != 0 {
		k = k + 16
		l = l + A
		v = B
		goto j
	}
	e = b
	goto a
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if C != 1 {
		goto f
	}
	goto e
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	return D
h:
	r = q - 4
	*(*int32)(unsafe.Add(a, _consts[90])) = r
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	s = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if s == 0 {
		e = h
		goto a
	}
	Fn11277(m, h, s, 0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		b = h
		goto i
	}
b:
	return 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	goto m
}
func Fn10084(m *base.Module, l0 int32) {
	a := m.M
	var e, G, n, b, f, H, I, c, o, J, p, q, K, g, r, L int32
	var j, N, s, O, P, t, u, h, Q, R, v, S, T, U, V, W int32
	var X, Y, w, x, Z, aa, ab, k, ac, y, z, ad, ae, A, af, i int32
	var ag, l, B, ah, ai, C, aj, ak, D, al, d, E, am, F, an int32
	e = 0
	G = m.G0
	n = 32
	b = G - n
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = m.G0
	c = I - n
	m.G0 = c
	o = b + 28
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if f == e {
		i = e
		goto c
	}
	p = 9
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = K
	r = q << 4
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if L == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if N != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if O != p {
		goto d
	}
	P = Fn28009(m, s+16, 8879141, p)
	a = m.M
	if P == 0 {
		h = j
		goto g
	}
d:
	t = 16
	u = r - t
	if u != 0 {
		g = g + t
		r = u
		goto f
	}
e:
	h = 0
g:
	if h == 0 {
		i = e
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Q == 0 {
		i = e
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[21]))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	S = *(*int32)(unsafe.Add(a, _consts[91]))
	T = Fn9725(m, c+16, S, h, H, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto h
	}
	A = -1
i:
	Fn11805(m, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = A
c:
	m.G0 = c + 32
	if i == -1 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ag == 1 {
		goto j
	}
	l = 512
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	Fn11872(m, l, 9032443, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	if E&128 != 0 {
		goto n
	}
	Fn9443(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
h:
	V = *(*int32)(unsafe.Add(a, _consts[91]))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+112))
	w = 0
	x = Fn9659(m, V, W, Y, w, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aa == 6 {
		goto o
	}
	k = R
p:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if ac != 0 {
		goto q
	}
	y = 9357320
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = 0
	ad = Fn11854(m, z, 9031744, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	A = z
	goto i
o:
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	k = ab
	goto p
q:
	y = 9299655
	goto r
j:
	l = 2
	goto k
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	Fn11872(m, l, 9032331, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = C
	goto m
n:
	Fn28045(m, d)
	a = m.M
	goto b
}
func Fn10104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, k, l, g, h, n, b, d, o, p, q, r, s, t, u, v int32
	var i, w, j, x, y, z, c, A, B, C, D, E, F, G, e, H int32
	var I int32
	var J, K int64
	_, _ = s, D
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l3 == 2 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	if f == 10 {
		goto a
	}
	if f == 0 {
		goto e
	}
f:
	e = Fn9465(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
a:
	return
d:
	if 3 <= uint32(f) {
		goto g
	}
	g = 1
h:
	if l2 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if h&33554431 == 0 {
		goto a
	}
	if h&128 != 0 {
		goto a
	}
	n = m.G0
	b = n - 32
	m.G0 = b
	J = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	d = Fn9856(m, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = Fn9858(m, r, b+28, b+24, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	Fn11880(m, 9036893, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto i
	}
	Fn9443(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	return
g:
	if f != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	g = base.B2i32(uint32(l) < 3)
	goto h
b:
	return
i:
	Fn28045(m, d)
	a = m.M
	goto c
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if y&2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto f
	}
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = Fn9858(m, C, c+12, c+8, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	Fn11878(m, 0, 8871440, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.G0 = c + 16
	if l0 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	return
}
func Fn10440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, g, c, r, s, t, u, v, h, i, w, b, j, x, k, l int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, d, L, N int32
	var O, P, n, Q, o, R, S, e int32
	var f, T, p float64
	_, _ = u, O
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + q
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == 3 {
		goto g
	}
	if uint32(c) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = g
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	b = G + 8
	goto i
g:
	return l1 + 28
d:
	return e
e:
	R = Fn10127(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	e = R
	goto d
h:
	if c != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)))
		return t
	}
k:
	u = 25493620
	v = *(*int32)(unsafe.Add(a, _consts[92]))
	h = v - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto l
	}
m:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if w == 1 {
		o = i
		goto e
	}
	e = i
	goto d
c:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
f:
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	if L != 0 {
		goto n
	}
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[92]))
	n = P - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = n
	if n == 0 {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if Q != 1 {
		e = d
		goto d
	}
	o = d
	goto e
a:
	d = l1 + 28
	goto f
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = K
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != 0 {
		goto a
	}
	goto b
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto q
	case 2:
		goto s
	case 3:
		goto t
	case 4:
	case 5:
		goto u
	case 6:
		goto v
	default:
		goto b
	}
	goto r
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F != 0 {
		goto a
	}
	goto b
u:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if B == 3283 {
		goto a
	}
	C = Fn11669(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C != 0 {
		goto a
	}
	goto b
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if y != 48 {
		goto a
	}
	goto b
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	p = f
x:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
w:
	Fn11645(m, 18)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	p = T
	goto x
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N
o:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, g, c, r, s, h, i, t, u, v, w, b, j, x, k, l int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, d, L, N int32
	var O, P, n, Q, o, R, S, e int32
	var f, T, p float64
	_, _ = r, O
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + q
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == 3 {
		goto g
	}
	if uint32(c) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = g
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	b = G + 8
	goto i
d:
	return e
e:
	R = Fn10127(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	e = R
	goto d
g:
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	h = s - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if t == 1 {
		o = i
		goto e
	}
	e = i
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
h:
	if c != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)))
		return w
	}
m:
	return l1 + 28
c:
	return 0
f:
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	if L != 0 {
		goto n
	}
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[92]))
	n = P - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = n
	if n == 0 {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if Q != 1 {
		e = d
		goto d
	}
	o = d
	goto e
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = K
	goto f
b:
	d = l1 + 28
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != 0 {
		goto a
	}
	goto b
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto q
	case 2:
		goto s
	case 3:
		goto t
	case 4:
	case 5:
		goto u
	case 6:
		goto v
	default:
		goto b
	}
	goto r
v:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F != 0 {
		goto a
	}
	goto b
u:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if B == 3283 {
		goto a
	}
	C = Fn11669(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C != 0 {
		goto a
	}
	goto b
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if y != 48 {
		goto a
	}
	goto b
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	p = f
x:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
w:
	Fn11645(m, 18)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	p = T
	goto x
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N
o:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, e, i, j, k, A, B, C, D, l, g, E, F, d int32
	var G, H, I, J, K, n, o, L, N, h, O, p, P, q, Q, R int32
	var S, r, T, U, V, s, t, W, u, v, X, Y, Z, w, b, aa int32
	var ab, ac, ad, ae, af, x, f int32
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + z
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i != 6 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + af
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	f = l1 + 28
c:
	m.G0 = c + 32
	return f
f:
	if i != 10 {
		g = e
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if A != 6 {
		g = k
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + D
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	f = l1 + 28
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E == 0 {
		goto g
	}
	d = g
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 0 <= H {
		goto i
	}
j:
	V = *(*int32)(unsafe.Add(a, _consts[60]))
	if V == 0 {
		goto k
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ac + 28
	goto c
g:
	Fn10099(m, l0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = 25638056
		goto h
	}
b:
	return 0
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I == 1 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if p&65280 != 0 {
		goto n
	}
o:
	q = Fn9548(m, c+16, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if q != 0 {
		goto p
	}
	Fn11805(m, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto j
m:
	Fn11872(m, 8192, 8912652, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + K
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	if L == o {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = N
	goto c
n:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	goto o
p:
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	Fn11805(m, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto e
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 10 {
		goto q
	}
	u = d
	v = s
r:
	switch v&255 - 2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8, 9, 13, 15:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 14:
		goto E
	case 16:
		goto F
	case 17:
		goto G
	default:
		w = 8710982
	}
H:
	b = w
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11880(m, 8681463, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto l
F:
	w = 8705109
	goto H
t:
	b = 8780740
	goto a
s:
	b = 8800673
	goto a
A:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b = 8493992
	goto a
E:
	b = 8896023
	goto a
D:
	b = 8891287
	goto a
x:
	b = 8414685
	goto a
C:
	b = 8839066
	goto a
B:
	b = 8839331
	goto a
z:
	b = 8869551
	goto a
w:
	b = 8758555
	goto a
v:
	b = 8494133
	goto a
u:
	b = 8459864
	goto a
y:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b = Z + 16
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = W
	goto r
}
func Fn10860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, c, t, u, v, h, w, x, y, z, A, i int32
	var j, k, B, e, l, C, d, D, E, F, G, H, I, J, K, f int32
	var n, L, g, N, O, P, Q, R, S, o, T, U, V, W, X int32
	_ = Q
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	c = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	if u != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto d
	}
	if i&255 == 10 {
		goto h
	}
	e = c
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
	d = e
d:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if G&1 == 0 {
		goto j
	}
	Fn11704(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if J == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	f = l4 + K
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if n&65280 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = S - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U&-1008 != 0 {
		goto b
	}
	Fn11215(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	Fn11805(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c != b+16 {
		goto c
	}
	Fn11805(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x&-1008 != 0 {
		goto f
	}
	Fn11215(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+A)+8)) = 1
	goto c
m:
	Fn11600(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if B == 0 {
		d = k
		goto d
	}
	e = k
	goto i
j:
	Fn11702(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
l:
	Fn11600(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, d, v, e, l, n, w, o, g, x, y, z, A, h int32
	var B, C, D, c, i, E, F, f, G, H, I, J, j, K, L, p int32
	var N, O, P, Q, q, R, S, k, T, r, U, s, V, W, X int32
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 8 {
		goto f
	}
	o = e
g:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 6 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	i = y
i:
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	f = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto j
	}
	Fn10860(m, g, i, b, l1, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if T == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return X + 28
h:
	h = Fn11650(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h != 0 {
		c = h
		i = h
		goto i
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C&6 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 0
	goto b
d:
	Fn10322(m, e, d, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
k:
	Fn10099(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
f:
	switch l {
	case 0:
		goto k
	default:
		goto d
	case 10:
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if w != 8 {
		goto d
	}
	o = n + 8
	goto g
a:
	return 0
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H == 15 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if L&33554431 != 0 {
		goto n
	}
	p = 0
o:
	Fn10434(m, f, p, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 1
	goto c
m:
	Fn10434(m, f, 0, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
n:
	p = j
	goto o
}
func Fn10872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, g, y, z, d, n, o, A, B, e, p, q, C, r int32
	var h, D, E, i, F, G, H, c, j, I, J, f, K, L, N, k int32
	var O, P, s, Q, R, S, T, t, U, V, l, W, u, X, v, Y int32
	var Z, aa int32
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y == 12 {
		goto g
	}
	d = g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if A == 0 {
		goto i
	}
	e = o
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p != 8 {
		goto k
	}
	r = d
l:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 6 {
		goto m
	}
	i = Fn11650(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i != 0 {
		c = i
		j = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if W == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return aa + 28
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	d = z
	goto h
i:
	Fn10105(m, n, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		e = 25638056
		goto j
	}
a:
	return 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	f = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	Fn10870(m, h, j, b, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	Fn10322(m, d, e, l1, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	if p != 10 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if C != 8 {
		goto f
	}
	r = q + 8
	goto l
m:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	j = E
	goto d
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L == 15 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if P&33554431 != 0 {
		goto q
	}
	s = 0
r:
	Fn10436(m, f, s, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
	goto c
p:
	Fn10436(m, f, 0, l1, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
q:
	s = k
	goto r
}
func Fn10906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, h, i, j, z, A, e, k, B, f, C, b, l, n, D int32
	var o, E, F, G, H, I, J, p, K, d, L, N, q, O, r, P int32
	var Q, s, t, R, S, T, u, v, U, w, V, W, g, c, X int32
	_, _ = P, S
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 0 {
		goto g
	}
	e = i
	k = j
h:
	if k&255 == 6 {
		goto i
	}
	f = Fn11650(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto j
	}
	b = f
	l = f
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = D & 1
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+40))
	G = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l, o, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	d = base.B2i32(G == o)
j:
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	if L != 0 {
		goto l
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 18 {
		goto m
	}
	if d == 0 {
		goto n
	}
	P = 25493620
	Q = *(*int32)(unsafe.Add(a, _consts[92]))
	s = Q - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto o
	}
p:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if R == 1 {
		w = t
		goto d
	}
	g = t
e:
	c = g
b:
	X = m.G0
	m.G0 = X + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10105(m, h, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
		e = 25638056
		k = A
		goto h
	}
a:
	return 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	l = B
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = N
	goto b
d:
	V = Fn10127(m, l0, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
	goto e
q:
	if d != 0 {
		goto r
	}
	S = 25493620
	T = *(*int32)(unsafe.Add(a, _consts[92]))
	u = T - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if u == 0 {
		goto s
	}
t:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if U != 1 {
		g = v
		goto e
	}
	w = v
	goto d
m:
	if q == 34 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto u
	}
	r = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = r
	c = l1 + 28
	goto b
u:
	r = 2
	goto v
n:
	c = l1 + 56
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
r:
	c = l1 + 56
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto t
}
func Fn11010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, S, e, T, U, V, d, W, s, X, Y, Z, t, u, v int32
	var w, aa, k, l, x, ab, y, ac, z, ad, f, A, ae, af, n, o int32
	var ag, B, p, C, g, h, ah, D, ai, aj, E, q, F, r, i, ak int32
	var G, al, am, j, an, ao, H, ap, aq, ar, as, at, au, av, I, aw int32
	var ax, ay, az, J, K, aA, L, N, aB, aC, aD, O, c, P, aE, aF int32
	var Q, aG, aH int32
	_ = ae
	R = m.G0
	b = R - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + S
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch T {
	case 0:
		goto k
	default:
	case 7:
		goto l
	case 8:
		goto m
	case 10:
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if J == 10 {
		goto o
	}
	L = e
	N = J
p:
	switch N&255 - 2 {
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
		O = 8710982
	}
F:
	c = O
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if az != 0 {
		goto G
	}
	P = 8456596
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Fn11880(m, 8678166, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 4
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 32
	return aH + 28
k:
	Fn10099(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto e
n:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ax + 8
	goto j
m:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if s == 0 {
		goto f
	}
	X = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, b+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[60]))
	if Z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
l:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	goto c
f:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, _consts[95]))
	w = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if w == t {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)+288))
	k = aa
	l = w - 1
J:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = base.B2i32(x == v)
	if x == v {
		goto K
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto J
	}
K:
	y = ab
L:
	if y == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = ac + 44
	ad = *(*int32)(unsafe.Add(a, _consts[86]))
	f = *(*int32)(unsafe.Add(a, uint32(ad)+304))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A == 0 {
		goto M
	}
	n = A
N:
	o = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(o+(ag|n)<<2)))
	if B == -1 {
		goto O
	}
	p = B + o
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == f {
		r = p
		goto g
	}
	g = p
	h = C
P:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ah != n {
		goto d
	}
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != ai {
		goto d
	}
	aj = Fn28009(m, h+16, f+16, D)
	a = m.M
	if aj == 0 {
		r = g
		goto g
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == -1 {
		goto Q
	}
	q = E + o
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != f {
		g = q
		h = F
		goto P
	}
	r = q
g:
	i = r
h:
	if i != 0 {
		goto R
	}
	G = t
S:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = 0
	Fn10039(m, G, d, am, b+8, j, j, j, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ao - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H == 0 {
		goto T
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq&-1008 != 0 {
		goto i
	}
	Fn11215(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
i:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if as == 4 {
		goto U
	}
	au = Fn11642(m, b+8, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	I = au
V:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	Fn11805(m, b+8)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto c
	}
b:
	return 0
I:
	y = 0
	goto L
M:
	ae = Fn11774(m, f)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = af
	goto N
O:
	i = 0
	goto h
Q:
	i = 0
	goto h
R:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	G = ak
	goto S
T:
	Fn11600(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto i
U:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = at
	goto V
D:
	O = 8705109
	goto F
r:
	c = 8780740
	goto a
q:
	c = 8800673
	goto a
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c = 8493992
	goto a
C:
	c = 8896023
	goto a
B:
	c = 8891287
	goto a
v:
	c = 8414685
	goto a
A:
	c = 8839066
	goto a
z:
	c = 8839331
	goto a
x:
	c = 8869551
	goto a
u:
	c = 8758555
	goto a
t:
	c = 8494133
	goto a
s:
	c = 8459864
	goto a
w:
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	c = aD + 16
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = aA
	goto p
G:
	P = 8769598
	goto H
}
func Fn11356(m *base.Module, l0 int32) {
	a := m.M
	var y, z, j, T, k, g, A, p, B, C, q, c, U, D, V, W int32
	var d, r, E, F, X, Y, Z, aa, G, H, h, ab, e, ac, ad, I int32
	var ae, b, f, af, J, K, L, ag, ah, s, t, ai, N, u, O, l int32
	var n, aj, P, ak, al, Q, v, R, w, o, x, am, an, ao, i, ap int32
	var S int32
	_ = ag
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto b
	}
	z = 2
	j = y << (uint(z) % 32)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if T == z {
		goto j
	}
	V = Fn9441(m, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	d = V
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = d
	if j != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if E == 0 {
		goto g
	}
	F = E << 2
	if F != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if Y == aa {
		goto b
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	h = H
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ab == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ac != l0 {
		goto c
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ad&528 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if ae&2 == 0 {
		i = I
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+20))
	f = e
p:
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if J == 0 {
		i = f
		goto a
	}
	K = J + 88
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == 0 {
		goto q
	}
	s = L
r:
	t = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(t+(ai|s)<<2)))
	if N == -1 {
		goto s
	}
	u = N + t
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if O == b {
		w = u
		goto h
	}
	l = u
	n = O
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aj != s {
		goto d
	}
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P != ak {
		goto d
	}
	al = Fn28009(m, n+16, b+16, P)
	a = m.M
	if al == 0 {
		w = l
		goto h
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Q == -1 {
		goto u
	}
	v = Q + t
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if R != b {
		l = v
		n = R
		goto t
	}
	w = v
h:
	o = w
i:
	if o == 0 {
		i = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(x)+32))
	an = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if am != an {
		i = f
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if ao&2 == 0 {
		f = x
		goto p
	}
	i = f
a:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d+int32(uint32(ap-32)>>2)&1073741820))) = e
c:
	S = h + 24
	if S != H+G*24 {
		h = S
		goto o
	}
b:
	return
j:
	k = (j + 4) & -8
	g = *(*int32)(unsafe.Add(a, _consts[96]))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(k) <= uint32(A-p) {
		goto v
	}
	B = k + 16
	C = A - g
	if uint32(C) < uint32(B) {
		goto w
	}
	q = C
x:
	c = Fn9490(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[96])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + q
	D = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = D + k
	d = D
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = p + k
	d = p
	goto f
w:
	q = B
	goto x
e:
	return
k:
	base.MemoryFill(m, d, int32(0), j)
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(r)+184))
	base.MemoryCopy(m, d, X, F)
	goto n
q:
	ag = Fn11774(m, b)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = ah
	goto r
s:
	o = 0
	goto i
u:
	o = 0
	goto i
}
func Fn11681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, N, d, O, l, e, f, P, n, x, o, y, p, Q, z, R int32
	var A, q, B, g, S, T, C, D, E, U, V, h, b, c, i, j int32
	var k, W, r, F, s, G, t, X, H, Y, I, u, J, v, Z, aa int32
	var K, ab, ac, ad, L, ae int32
	w = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if N == 6 {
		goto g
	}
	g = Fn11655(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if T == 6 {
		goto h
	}
	C = g
	D = g
i:
	E = Fn11655(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = C
	b = D
	c = E
	i = E
j:
	if i == h {
		v = w
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = base.B2i32(uint32(j) < uint32(k))
	if uint32(j) < uint32(k) {
		goto k
	}
	r = k
l:
	if r == 0 {
		goto b
	}
	F = 16
	s = i + F
	G = r
	t = h + F
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[70]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[70]))))
	if H == I {
		goto n
	}
	v = H - I
e:
	if b == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	K = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	if c == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	L = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	return v
h:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = g
	b = g
	c = w
	i = V
	goto j
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if O != 6 {
		C = d
		D = 0
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == d {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l)+12))
	P = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		goto p
	}
	n = f
q:
	if n == 0 {
		goto f
	}
	x = 16
	o = l + x
	y = n
	p = d + x
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[70]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[70]))))
	if z == A {
		goto s
	}
	return z - A
o:
	return 0
f:
	return base.B2i32(uint32(f) < uint32(e)) - P
p:
	n = e
	goto q
s:
	q = 1
	B = y - q
	if B != 0 {
		o = o + q
		y = B
		p = p + q
		goto r
	}
	goto f
a:
	return 0
b:
	v = base.B2i32(uint32(k) < uint32(j)) - W
	goto e
k:
	r = j
	goto l
n:
	u = 1
	J = G - u
	if J != 0 {
		s = s + u
		G = J
		t = t + u
		goto m
	}
	goto b
	goto b
}
func Fn12255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var r, F, e, s, a, c, f, d, g, G, H, t, u, v, I, J int32
	var K, w, x, y, j, k, L, l, N, O, P, z, h, i, A, n int32
	var o, p, B, q, C, D, E int32
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	if r < 2 {
		o = l1
		p = l3
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)))
	e = l1 + F
	s = l3 + r&-2
	a = l1
	c = l3
e:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	g = f | d<<8
	if uint32(g) <= 127 {
		goto f
	}
	if uint32(d) <= 7 {
		goto g
	}
	if d&248 != 216 {
		goto h
	}
	w = -2
	if d&220 != 216 {
		q = w
		goto b
	}
	if s-c < 4 {
		o = a
		p = c
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if x&252 != 220 {
		q = w
		goto b
	}
	if e-a < 4 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	j = 63
	k = 128
	L = y&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(L)
	l = y | x<<8 + g<<10 - 56613888
	N = int32(uint32(l)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(N)
	O = int32(uint32(l)>>6)&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(O)
	P = int32(uint32(l)>>12)&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(P)
	z = 4
	h = z
	i = z
c:
	A = i + a
	n = c + h
	if uint32(n) < uint32(s) {
		a = A
		c = n
		goto e
	}
	o = A
	p = n
d:
	B = o - l1
	C = B
	D = p
	E = B
i:
	*(*int32)(unsafe.Add(b, uint32(l2))) = C
	*(*int32)(unsafe.Add(b, uint32(l4))) = D - l3
	return E
b:
	C = a - l1
	D = c
	E = q
	goto i
a:
	q = -3
	goto b
f:
	if uint32(e) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(f)
	h = 2
	i = 1
	goto c
g:
	if e-a < 2 {
		goto a
	}
	G = f&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(G)
	H = int32(uint32(g)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(H)
	t = 2
	h = t
	i = t
	goto c
h:
	if e-a < 3 {
		goto a
	}
	u = 63
	v = 128
	I = f&u | v
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(I)
	J = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(J)
	K = int32(uint32(g)>>6)&u | v
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(K)
	h = 2
	i = 3
	goto c
}
func Fn12257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var r, F, e, s, a, c, f, d, g, G, H, t, u, v, I, J int32
	var K, w, x, y, j, k, L, l, N, O, P, z, h, i, A, n int32
	var o, p, B, q, C, D, E int32
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	if r < 2 {
		o = l1
		p = l3
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)))
	e = l1 + F
	s = l3 + r&-2
	a = l1
	c = l3
e:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = f | d<<8
	if uint32(g) <= 127 {
		goto f
	}
	if uint32(d) <= 7 {
		goto g
	}
	if d&248 != 216 {
		goto h
	}
	w = -2
	if d&220 != 216 {
		q = w
		goto b
	}
	if s-c < 4 {
		o = a
		p = c
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if x&252 != 220 {
		q = w
		goto b
	}
	if e-a < 4 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	j = 63
	k = 128
	L = y&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(L)
	l = y | x<<8 + g<<10 - 56613888
	N = int32(uint32(l)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(N)
	O = int32(uint32(l)>>6)&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(O)
	P = int32(uint32(l)>>12)&j | k
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(P)
	z = 4
	h = z
	i = z
c:
	A = i + a
	n = c + h
	if uint32(n) < uint32(s) {
		a = A
		c = n
		goto e
	}
	o = A
	p = n
d:
	B = o - l1
	C = B
	D = p
	E = B
i:
	*(*int32)(unsafe.Add(b, uint32(l2))) = C
	*(*int32)(unsafe.Add(b, uint32(l4))) = D - l3
	return E
b:
	C = a - l1
	D = c
	E = q
	goto i
a:
	q = -3
	goto b
f:
	if uint32(e) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(f)
	h = 2
	i = 1
	goto c
g:
	if e-a < 2 {
		goto a
	}
	G = f&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(G)
	H = int32(uint32(g)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(H)
	t = 2
	h = t
	i = t
	goto c
h:
	if e-a < 3 {
		goto a
	}
	u = 63
	v = 128
	I = f&u | v
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(I)
	J = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(J)
	K = int32(uint32(g)>>6)&u | v
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(K)
	h = 2
	i = 3
	goto c
}
func Fn12362(m *base.Module, l0 int32) {
	a := m.M
	var s, e, f, C, D, t, E, F, G, H, b, I, J, K, g, u int32
	var v, w, L, x, N, O, k, l, P, n, h, y, i, o, d, Q int32
	var p, q, z, A, r, R, B, S, c, j, T, U, V, W int32
	_, _ = G, Q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if s <= 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if I != 0 {
		goto g
	}
	Fn12358(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
d:
	if b == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if O == 0 {
		goto a
	}
	k = 0
	if l0 == k {
		c = k
		goto b
	}
	if b == 0 {
		c = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != 0 {
		goto h
	}
	r = 0
i:
	if uint32(r) < uint32(l) {
		goto j
	}
e:
	c = 0
b:
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+36))
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U + V - W
a:
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C != 60 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if D != 47 {
		goto a
	}
	t = 2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f + t
	E = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E + t
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if F != 0 {
		goto a
	}
	G = Fn12398(m, l0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return
	}
c:
	return
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Fn12366(m, l0, J+s<<4-16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if g <= 0 {
		goto d
	}
	u = 1
	v = g - u
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if g != u {
		goto k
	}
	x = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = x
	*(*int32)(unsafe.Add(a, uint32(w+v<<2))) = 0
	goto d
k:
	L = *(*int32)(unsafe.Add(a, uint32(w+g<<2-8)))
	x = L
	goto l
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	n = l
	h = 1
m:
	y = 1
	i = int32(uint32(n-h)>>(uint(y)%32)) + h
	o = i - y
	d = *(*int32)(unsafe.Add(a, uint32(P+o*20)))
	Q = base.B2i32(uint32(d) < uint32(b))
	if b == d {
		goto n
	}
	if uint32(d) < uint32(b) {
		goto o
	}
	p = h
p:
	if uint32(b) < uint32(d) {
		goto q
	}
	q = n
r:
	if uint32(p) <= uint32(q) {
		n = q
		h = p
		goto m
	}
n:
	if uint32(d) < uint32(b) {
		goto s
	}
	z = o
t:
	if i != 0 {
		goto u
	}
	A = 0
v:
	r = A
	goto i
o:
	p = i + 1
	goto p
q:
	q = o
	goto r
s:
	z = i
	goto t
u:
	A = z
	goto v
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	B = R + r*20
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if S == b {
		c = B
		goto b
	}
	goto e
	goto e
}
func Fn12383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var l, d, n, o, p, D, q, r, E, F, s, G, H, I, J, K int32
	var c, L, N, O, P, g, h, e, Q, R, t, a, S, u, i, T int32
	var U, V, v, j, w, f, x, y, z, W, A, B, X, Y, C, Z int32
	var aa, k int32
	_ = I
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if 0 < l {
		goto i
	}
j:
	G = Fn12312(m, l0, l1)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G < 0 {
		goto e
	}
	I = Fn12369(m, l0)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = m.G0
	c = K - 16
	m.G0 = c
	if l0 != 0 {
		goto k
	}
	j = 0
l:
	m.G0 = c + 16
	w = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if w <= 0 {
		k = j
		goto f
	}
	f = w
m:
	x = 1
	y = f - x
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = y
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if f != x {
		goto n
	}
	A = 0
o:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = A
	B = z + y<<2
	X = *(*int32)(unsafe.Add(b, uint32(B)))
	*(*int32)(unsafe.Add(b, uint32(B))) = 0
	Fn12410(m, X)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if 0 < C {
		f = C
		goto m
	}
	k = j
f:
	return k
e:
	Fn12410(m, l1)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	k = 0
	goto f
d:
	Fn12396(m, l0, 115, 0)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto e
i:
	d = l
p:
	n = 1
	o = d - n
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = o
	p = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d != n {
		goto q
	}
	q = 0
r:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = q
	r = p + o<<2
	E = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(r))) = 0
	Fn12410(m, E)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if 0 < s {
		d = s
		goto p
	}
	goto j
q:
	D = *(*int32)(unsafe.Add(b, uint32(p+d<<2-8)))
	q = D
	goto r
b:
	return 0
k:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if L == 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	v = Q
u:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	j = v
	goto l
g:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if R == 0 {
		goto v
	}
w:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	Fn12484(m, U)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	v = 0
	goto u
s:
	N = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	if N == 0 {
		goto x
	}
y:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+396))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+388))
	if P != 3 {
		e = 0
		goto c
	}
	h = 1
	if uint32(g-h) < 2 {
		e = h
		goto c
	}
	if uint32(g-115) < 2 {
		e = h
		goto c
	}
	e = base.B2i32(uint32(g-1500) < 100)
c:
	if e != 0 {
		goto g
	}
	goto t
x:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if O == 0 {
		goto g
	}
	goto y
v:
	switch int32(0) {
	case 0:
		goto z
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		t = 8783152
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 17:
		goto H
	case 18:
		goto I
	case 19:
		goto J
	case 20:
		goto K
	case 22:
		goto L
	case 23:
		goto M
	case 24:
		goto N
	case 31:
		goto O
	case 32:
		goto P
	case 33:
		goto Q
	case 35, 36:
		goto R
	case 37:
		goto S
	case 38:
		goto T
	case 42:
		goto U
	case 43:
		goto V
	case 45:
		goto W
	case 47:
		goto X
	case 48:
		goto Y
	case 49:
		goto Z
	case 50:
		goto aa
	case 51:
		goto ab
	case 53:
		goto ac
	case 54:
		goto ad
	case 55:
		goto ae
	case 56:
		goto af
	case 58:
		goto ag
	case 59:
		goto ah
	case 60:
		goto ai
	case 61:
		goto aj
	case 63:
		goto ak
	case 66:
		goto al
	case 68:
		goto am
	case 69:
		goto an
	case 70:
		goto ao
	case 72:
		goto ap
	case 73:
		goto aq
	case 74:
		goto ar
	case 77:
		goto as
	case 78:
		goto at
	case 79:
		goto au
	case 80:
		goto av
	case 81:
		goto aw
	case 82:
		goto ax
	case 83:
		goto ay
	case 84:
		goto az
	case 85:
		goto aA
	case 87:
		goto aB
	case 88:
		goto aC
	case 91:
		goto aD
	case 94:
		goto aE
	case 95:
		goto aF
	case 109:
		goto aG
	case 113:
		goto aH
	case 114:
		goto h
	case 115:
		goto aI
	case 116:
		goto aJ
	case 117:
		goto aK
	default:
	}
	switch int32(-1499) {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	case 6:
		goto aR
	case 7:
		goto aS
	case 8:
		goto aT
	case 9:
		goto aU
	case 10:
		goto aV
	case 11:
		goto aW
	case 12:
		goto aX
	case 13:
		goto aY
	case 14:
		goto aZ
	case 15:
		goto h
	case 16:
		goto a0
	case 17:
		goto a1
	case 18:
		goto a2
	case 19:
		goto a3
	case 20:
		goto a4
	case 21:
		goto a5
	case 22:
		goto a6
	case 23:
		goto a7
	case 24:
		goto a8
	case 25:
		goto a9
	case 26:
		goto ba
	case 27:
		goto bb
	case 28:
		goto bc
	case 29:
		goto bd
	case 30:
		goto be
	case 31:
		goto bf
	case 32:
		goto bg
	case 33:
		goto bh
	case 34:
		goto bi
	case 35:
		goto bj
	case 36:
		goto bk
	case 37:
		goto bl
	case 38:
		goto bm
	case 39:
		goto bn
	case 40:
		goto bo
	case 41:
		goto bp
	case 42:
		goto bq
	case 43:
		goto br
	case 44:
		goto bs
	case 45:
		goto bt
	case 46:
		goto bu
	case 47:
		goto bv
	case 48:
		goto bw
	case 49:
		goto bx
	case 50:
		goto by
	case 51:
		goto bz
	case 52:
		goto bA
	case 53:
		goto bB
	case 54:
		goto bC
	case 55:
		goto bD
	case 56:
		goto bE
	case 57:
		goto bF
	default:
	}
A:
	t = 8849150
D:
	a = t
a:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8590136
	*(*int32)(unsafe.Add(b, uint32(c))) = a
	if S != 0 {
		goto bG
	}
	u = 1
bH:
	i = 0
	Fn12393(m, l0, u, 1, 3, 8590136, i, i, i, 9313836, c)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto w
bF:
	a = 8705372
	goto a
bE:
	a = 8403390
	goto a
bD:
	a = 8797792
	goto a
bC:
	a = 8797866
	goto a
bB:
	a = 8720747
	goto a
bA:
	a = 8914424
	goto a
bz:
	a = 8908609
	goto a
by:
	a = 8484656
	goto a
bx:
	a = 8591578
	goto a
bw:
	a = 8711045
	goto a
bv:
	a = 8436836
	goto a
bu:
	a = 8591656
	goto a
bt:
	a = 8591383
	goto a
bs:
	a = 8589915
	goto a
br:
	a = 8392765
	goto a
bq:
	a = 8722360
	goto a
bp:
	a = 8438022
	goto a
bo:
	a = 8511833
	goto a
bn:
	a = 8723254
	goto a
bm:
	a = 8698931
	goto a
bl:
	a = 8844622
	goto a
bk:
	a = 8817127
	goto a
bj:
	a = 8899119
	goto a
bi:
	a = 8510796
	goto a
bh:
	a = 8660561
	goto a
bg:
	a = 8903238
	goto a
bf:
	a = 8391061
	goto a
be:
	a = 8396221
	goto a
bd:
	a = 8905222
	goto a
bc:
	a = 8873814
	goto a
bb:
	a = 8875556
	goto a
ba:
	a = 8839939
	goto a
a9:
	a = 8589450
	goto a
a8:
	a = 8395835
	goto a
a7:
	a = 8873838
	goto a
a6:
	a = 8698858
	goto a
a5:
	a = 8751694
	goto a
a4:
	a = 8736943
	goto a
a3:
	a = 8533830
	goto a
a2:
	a = 8547924
	goto a
a1:
	a = 8396347
	goto a
a0:
	a = 8589069
	goto a
aZ:
	a = 8712721
	goto a
aY:
	a = 8510709
	goto a
aX:
	a = 8845017
	goto a
aW:
	a = 8510917
	goto a
aV:
	a = 8501176
	goto a
aU:
	a = 8590756
	goto a
aT:
	a = 8935961
	goto a
aS:
	a = 8543838
	goto a
aR:
	a = 8929153
	goto a
aQ:
	a = 8394606
	goto a
aP:
	a = 8849449
	goto a
aO:
	a = 8583321
	goto a
aN:
	a = 8839376
	goto a
aM:
	a = 8931064
	goto a
aL:
	a = 8592838
	goto a
G:
	a = 8602389
	goto a
O:
	a = 8763428
	goto a
aJ:
	a = 8392796
	goto a
aI:
	a = 8552143
	goto a
h:
	a = 8464349
	goto a
aH:
	a = 8936248
	goto a
av:
	a = 8763089
	goto a
aG:
	a = 8751793
	goto a
aF:
	a = 8670256
	goto a
aA:
	a = 8721832
	goto a
az:
	a = 8937337
	goto a
C:
	a = 8464831
	goto a
B:
	a = 8391081
	goto a
as:
	a = 9266922
	goto a
at:
	a = 8827326
	goto a
P:
	a = 9287843
	goto a
Q:
	a = 9272893
	goto a
ar:
	a = 9270200
	goto a
aq:
	a = 8881637
	goto a
ai:
	a = 8908880
	goto a
L:
	a = 9270217
	goto a
aw:
	a = 8818044
	goto a
af:
	a = 8908325
	goto a
ae:
	a = 8918549
	goto a
ag:
	a = 8916617
	goto a
aE:
	a = 8907959
	goto a
ah:
	a = 8481290
	goto a
aK:
	a = 8481430
	goto a
ax:
	a = 8908250
	goto a
ap:
	a = 9270187
	goto a
K:
	a = 8481369
	goto a
ad:
	a = 8908404
	goto a
ac:
	a = 8908442
	goto a
am:
	a = 8908287
	goto a
ab:
	a = 8908364
	goto a
aa:
	a = 8661045
	goto a
al:
	a = 8661005
	goto a
Z:
	a = 8660963
	goto a
aD:
	a = 8896529
	goto a
ay:
	a = 8918363
	goto a
Y:
	a = 8661506
	goto a
X:
	a = 8807457
	goto a
ak:
	a = 8827872
	goto a
W:
	a = 8826295
	goto a
au:
	a = 9236958
	goto a
ao:
	a = 8753954
	goto a
an:
	a = 8754105
	goto a
aj:
	a = 8460419
	goto a
V:
	a = 8908507
	goto a
U:
	a = 8908477
	goto a
S:
	a = 8539076
	goto a
T:
	a = 8908583
	goto a
aB:
	a = 8481327
	goto a
R:
	a = 8908554
	goto a
aC:
	a = 8626875
	goto a
N:
	a = 9270242
	goto a
M:
	a = 8826919
	goto a
J:
	a = 8746451
	goto a
I:
	a = 8746413
	goto a
H:
	a = 8464776
	goto a
z:
	a = 8591181
	goto a
F:
	a = 8784159
	goto a
E:
	a = 8783187
	goto a
bG:
	u = 5
	goto bH
n:
	W = *(*int32)(unsafe.Add(b, uint32(z+f<<2-8)))
	A = W
	goto o
}
func Fn12415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, b, A, B, f, C, k, D, l, E, n, F, G, H, o int32
	var I, J, K, L, c, N, p, q, O, P, Q, d, r, R, s, t int32
	var h, S, u, T, v, w, x, y, z, U, V, i int32
	var g int64
	_ = G
	e = 0
	if l0 == e {
		i = e
		goto c
	}
	if l1 == 0 {
		i = e
		goto c
	}
	if l3&6 == 2 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[97]))
	c = m.T0[L].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	d = 0
b:
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	s = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if t != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if S == -554844497 {
		goto k
	}
d:
	T = *(*int32)(unsafe.Add(a, uint32(h)+88))
	v = 0
	w = T
l:
	x = v
	y = w
	z = 4
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	Fn12269(m, x, y, U, 1, l0+384)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
c:
	return i
n:
	i = r
	goto c
e:
	j = 0
	b = Fn12660(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		d = j
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	f = m.T0[B].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8864
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = b
	goto b
a:
	return 0
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k != 0 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto t
	}
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto v
	}
w:
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 0
	goto b
p:
	Fn12202(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto q
r:
	Fn12251(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto s
t:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = m.T0[n].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto u
v:
	Fn12202(m, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto w
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	p = 1
	q = Fn12200(m, l1, l2, int32(uint32(l3)>>(uint(p)%32))&p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	if q != 0 {
		d = c
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
h:
	r = Fn12414(m, d, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	goto i
j:
	x = t
	y = e
	z = 500
	goto m
k:
	u = *(*int32)(unsafe.Add(a, uint32(h)+124))
	if u != 0 {
		v = u
		w = e
		goto l
	}
	goto d
	goto d
}
func Fn12820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, J, b, u, K, L, f, N, v, O, h, P, i, w, o, p int32
	var x, Q, y, j, z, A, k, R, S, T, U, V, W, X, B, q int32
	var r, C, Y, D, l, E, Z, e, n, s, t, F, aa, G, g, ab int32
	var ac, ad, ae, af, ag, ah, ai, H, aj, ak, al, am, an, I, ao, ap int32
	var aq, d int32
	c = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		d = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if u == 0 {
		d = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if K != 0 {
		d = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if L != 1 {
		d = c
		goto b
	}
	f = Fn12467(m, l1, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto k
	}
	B = 8527647
	if i == B {
		goto l
	}
	if i == 0 {
		goto m
	}
	q = i
	r = B
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != Y {
		goto o
	}
	D = 1
	if C != 0 {
		q = q + D
		r = r + D
		goto n
	}
	l = 1
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = Fn12520(m, E, af, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		goto q
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(H)+8))
	al = Fn12536(m, aj, f, ak, b+4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 <= al {
		goto c
	}
	Fn12799(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[ao].(func(*base.Module, int32))(m, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = aq
b:
	m.G0 = b + 16
	return d
a:
	return 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v != 0 {
		goto r
	}
	h = 0
	Fn12269(m, h, h, h, 1, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	d = c
	goto b
r:
	Fn12391(m, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto s
k:
	w = 8527647
	if l1 == w {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	o = l1
	p = w
v:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x != Q {
		goto w
	}
	y = 1
	if x != 0 {
		o = o + y
		p = p + y
		goto v
	}
	j = 1
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j != 0 {
		goto x
	}
	V = Fn12536(m, z, l1, 0, b+4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 <= V {
		goto f
	}
	Fn12799(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
t:
	j = 1
	goto g
u:
	j = 0
	goto g
w:
	j = 0
	goto g
x:
	A = z + 48
y:
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	if k == 0 {
		d = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if R != 0 {
		A = k
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	T = Fn12819(m, l0, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	goto b
l:
	l = 1
	goto e
m:
	l = 0
	goto e
o:
	l = 0
	goto e
p:
	Z = *(*int32)(unsafe.Add(a, uint32(E)+48))
	e = Z
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		goto i
	}
	if n == f {
		goto A
	}
	if n == 0 {
		goto B
	}
	if f == 0 {
		goto C
	}
	s = n
	t = f
D:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F != aa {
		goto E
	}
	G = 1
	if F != 0 {
		s = s + G
		t = t + G
		goto D
	}
	g = 1
d:
	if g == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = Fn12819(m, l0, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	goto c
i:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ae
	goto z
A:
	g = 1
	goto d
B:
	g = 0
	goto d
C:
	g = 0
	goto d
E:
	g = 0
	goto d
q:
	Fn12799(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn13015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, G, g, H, t, j, k, l, u, v, n, i, o, I int32
	var w, J, K, L, f, x, N, O, P, Q, R, S, T, U, V, W int32
	var y, X, z, Y, p, q, Z, A, aa, ab, ac, ad, ae, af, B, ag int32
	var C, ah, r, s, ai, D, aj, ak, e, d, al, am int32
	var E, F int64
	_, _ = T, ac
	h = m.G0
	b = h + -64
	m.G0 = b
	c = Fn12523(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	g = c
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = H - 9
	if 23 < uint32(t) {
		goto d
	}
	if int32(1)<<(uint(t)%32)&8388627 == 0 {
		goto d
	}
	g = g + 1
	goto i
b:
	if d != 0 {
		goto j
	}
e:
	m.G0 = b - -64
	return e
a:
	return 0
f:
	if i == 0 {
		goto k
	}
	if i <= 0 {
		e = i
		d = c
		goto b
	}
	ac = Fn13157(m, 23)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn13006(m, h+-4, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = Fn12703(m, af, 9268104)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	C = Fn12703(m, B, 9344683)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = F
	r = 3037
	s = 0
	Fn13013(m, l0, l1, r, 2, s, s, s, C, h+-32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		e = r
		d = c
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[aj].(func(*base.Module, int32))(m, D)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = r
	d = c
	goto b
h:
	i = -1
	goto f
d:
	j = 1
	k = Fn12324(m, g, -1, j)
	a = m.M
	if k == 0 {
		n = j
		goto c
	}
	if g == k {
		n = j
		goto c
	}
	l = k
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	v = u - 9
	if 23 < uint32(v) {
		goto g
	}
	if int32(1)<<(uint(v)%32)&8388627 == 0 {
		goto g
	}
	l = l + 1
	goto l
c:
	i = n
	goto f
g:
	n = base.B2i32(u&255 != 0)
	goto c
k:
	o = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if I == 2 {
		e = o
		d = c
		goto b
	}
	w = Fn13164(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w != 0 {
		goto m
	}
	f = c
n:
	x = Fn12616(m, l1, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if x < 0 {
		goto o
	}
	if x != 0 {
		e = o
		d = f
		goto b
	}
	T = Fn13157(m, 23)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn13006(m, h+-4, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = Fn12703(m, W, 9270127)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	z = Fn12703(m, y, 9344683)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = E
	p = 3037
	q = 0
	Fn13013(m, l0, l1, p, 2, q, q, q, z, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		e = p
		d = f
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[aa].(func(*base.Module, int32))(m, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = p
	d = f
	goto b
m:
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = w
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, P, Q, R, 16, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = o
	d = f
	goto b
j:
	al = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[al].(func(*base.Module, int32))(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, t, u, v, f, w, x, j, b, y, z, A, k, l, n int32
	var B, C, D, E, F, g, G, H, I, J, K, L, h, N, O, o int32
	var c, P, Q, R, p, d, S, T, U, V, i, q, W, e int32
	if l3 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if 29 < uint32(k) {
		goto c
	}
	if int32(1)<<(uint(k)%32)&543358976 == 0 {
		goto c
	}
	l = 0
	n = Fn13165(m, l3, l2, l, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= n {
		goto i
	}
	C = Fn12689(m, 9299373)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn12703(m, C, 8783764)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = Fn12703(m, E, 9344683)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch H - 1 {
	case 0:
		goto j
	case 1:
		p = 1818
		goto d
	default:
	}
k:
	if g == 0 {
		e = -1
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[T].(func(*base.Module, int32))(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return -1
g:
	return -1
b:
	return e
h:
	s = Fn12689(m, 9299373)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn12703(m, s, 8812477)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = Fn12703(m, u, 9344683)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch x - 1 {
	case 0:
		goto l
	case 1:
		j = 1818
		goto e
	default:
	}
m:
	if f == 0 {
		e = -1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[z].(func(*base.Module, int32))(m, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return -1
	}
a:
	return 0
e:
	b = 0
	Fn12997(m, l0, 2, j, b, b, f, 8784982, b, b, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto m
l:
	j = 3069
	goto e
i:
	if n == 0 {
		e = l
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	if V&64 != 0 {
		goto n
	}
	i = 1824
o:
	q = 0
	Fn13017(m, l0, i, l1, l3, q, l2, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = i
	goto b
d:
	d = 0
	Fn12997(m, l0, 2, p, d, d, g, 8784982, d, d, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto k
j:
	p = 3069
	goto d
c:
	I = Fn12689(m, 9299373)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn12703(m, I, 9003335)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = Fn12703(m, K, 9344683)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch O - 1 {
	case 0:
		goto p
	case 1:
		o = 1818
		goto f
	default:
	}
q:
	if h == 0 {
		e = -1
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	m.T0[Q].(func(*base.Module, int32))(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return -1
f:
	c = 0
	Fn12997(m, l0, 2, o, c, c, h, 8784982, c, c, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
p:
	o = 3069
	goto f
n:
	i = 1825
	goto o
}
func Fn13181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, q, r, s, h, i, d, j, k, t, u, e, H, v, w int32
	var x, l, y, z, A, c, B, C, D, n, o, p, E, I, F, f int32
	var G int32
	b = l1
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = g - 9
	if int32(1)<<(uint(q)%32)&8388627 != 0 {
		goto f
	}
	r = 0
g:
	if r != 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s != 0 {
		goto i
	}
	D = b
	n = g
j:
	o = 0
	if n&255 == o {
		f = o
		goto a
	}
	p = D + 1
	E = n
k:
	switch E & 255 {
	case 0:
		f = o
		goto a
	default:
	case 9, 10, 13, 32:
		goto l
	}
	if l2 != 0 {
		goto m
	}
	F = -1
n:
	f = F
a:
	return f
o:
	if l2 != 0 {
		goto p
	}
	G = 1
q:
	return G
f:
	r = base.B2i32(uint32(q) <= 23)
	goto g
h:
	b = b + 1
	goto e
i:
	h = l0
	i = b
	d = s
	j = g
r:
	k = j & 255
	switch k {
	case 0:
		goto o
	default:
	case 9, 10, 13, 32:
		goto s
	}
	l = d & 255
	y = l - 9
	if 23 < uint32(y) {
		goto c
	}
	if int32(1)<<(uint(y)%32)&8388627 == 0 {
		goto c
	}
	if 33 <= uint32(j&255) {
		goto t
	}
	if l2 != 0 {
		goto u
	}
	A = 1
v:
	return A
w:
	D = c
	n = B
	goto j
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if C != 0 {
		h = h + 1
		i = c
		d = C
		j = B
		goto r
	}
	goto w
s:
	t = d&255 - 9
	if 23 < uint32(t) {
		goto d
	}
	if int32(1)<<(uint(t)%32)&8388627 == 0 {
		goto d
	}
	u = i
x:
	e = u + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	v = H - 9
	if 23 < uint32(v) {
		c = e
		goto b
	}
	if int32(1)<<(uint(v)%32)&8388627 != 0 {
		u = e
		goto x
	}
	c = e
	goto b
d:
	if uint32(d&255) <= 31 {
		goto y
	}
	if l2 != 0 {
		goto z
	}
	x = 1
A:
	return x
y:
	if l2 != 0 {
		goto B
	}
	w = -1
C:
	return w
B:
	w = 1
	goto C
z:
	x = -1
	goto A
c:
	if uint32(l) < uint32(k) {
		goto D
	}
	if l != k {
		f = 1
		goto a
	}
	c = i + 1
	goto b
t:
	if l2 != 0 {
		goto E
	}
	z = -1
F:
	return z
E:
	z = 1
	goto F
u:
	A = -1
	goto v
D:
	return -1
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	p = p + 1
	E = I
	goto k
m:
	F = 1
	goto n
p:
	G = -1
	goto q
}
func Fn13200(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, F, e, b, G, H, n, I, J, h, K, i, j, L, o, N int32
	var O, p, P, q, Q, R, r, S, s, f, T, l, U, V, d, W int32
	var X, Y, Z, aa, ab, t, u, v, w, x, y, k, z, A, ac, ad int32
	var ae, af, B, C, D, ag, E, ah, c int32
	_, _, _ = G, W, Z
	g = 0
	F = m.G0
	e = F - 32
	m.G0 = e
	if l0 == g {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	h = J
f:
	if h == 0 {
		f = g
		goto c
	}
	if h == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = K
h:
	if i == 0 {
		f = g
		goto c
	}
	j = -1
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch L {
	case 0, 3:
		f = g
		goto c
	case 1:
		goto i
	default:
		c = j
	}
a:
	m.G0 = e + 32
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 9350342
	b = 0
	G = Fn12280(m, b, b, b, b, b, 25, 1, 3, b, b, b, b, b, 8580673, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = -1
		goto a
	}
b:
	return 0
c:
	T = *(*int32)(unsafe.Add(a, _consts[97]))
	l = m.T0[T].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 68719476736
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = Fn12593(m, Y, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		goto k
	}
	D = f
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12685(m, ag, 9227306)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if E < 0 {
		goto m
	}
	c = E + D
	goto a
e:
	h = 0
	goto f
g:
	i = 0
	goto h
i:
	o = Fn13196(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if o < 0 {
		c = j
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12685(m, O, 9156401)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if p < 0 {
		c = j
		goto a
	}
	q = o + p
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q != 0 {
		goto n
	}
	s = q
o:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3
	f = s
	goto c
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn12685(m, R, 9356698)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if r < 0 {
		c = j
		goto a
	}
	s = q + r
	goto o
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9349487
	d = 0
	W = Fn12280(m, d, d, d, V, d, 25, 2, 3, d, d, d, d, d, 8580673, e+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	c = -1
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u
	w = -1
q:
	x = w + 1
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != u {
		v = y
		w = x
		goto q
	}
	k = x
r:
	if k <= 0 {
		goto s
	}
	if k != 1 {
		goto t
	}
	C = 0
u:
	D = f + C
	goto l
p:
	k = -1
	goto r
s:
	c = -1
	goto a
t:
	z = k - 1
	A = z
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = Fn12685(m, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == -1 {
		c = -1
		goto a
	}
	B = A - 1
	if B != 0 {
		A = B
		goto v
	}
	C = z
	goto u
m:
	c = -1
	goto a
}
func Fn13451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, j, b, k, c, f, d, t, u, v, h, w, l, x, i, n int32
	var o, y, p, z, q, A, B, C, D, E, F, G, r, H, I, J int32
	var K, L, g, e, N, O, P int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if j&456 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+116))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r+72, l1, l2, r+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = base.B2i32(K != 0)
	e = l2
b:
	if l1 == 0 {
		goto d
	}
	if l3 != 0 {
		goto f
	}
	Fn15911(m, l1, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if P == 0 {
		goto g
	}
h:
	return g
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	k = j & 8
	if k != 0 {
		goto i
	}
	c = l2
j:
	f = b + c + 4
	d = Fn15905(m, f, 8988994, 5310)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	l = 8
	x = c<<(uint(l)%32) | int32(uint32(c&65280)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	i = d + 2
	if k != 0 {
		goto l
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, i, l1, l2)
c:
	n = c + i
	o = 8
	y = b<<(uint(o)%32) | int32(uint32(b&65280)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(y)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	if b != 0 {
		goto m
	}
n:
	Fn15910(m, p, b, 8988994, 5325)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+708)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+116))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q+72, d, f, q+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto o
	}
	Fn15910(m, d, f, 8988994, 5335)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 1
	e = c
	goto b
i:
	c = b
	goto j
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8988994, 5312, 8483506)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 80, 524303, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = h
	e = c
	goto b
l:
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, i, int32(0), b)
	goto c
m:
	base.MemoryCopy(m, n+2, p, b)
	goto n
o:
	Fn15910(m, d, f, 8988994, 5331)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	e = c
	goto b
f:
	Fn15910(m, l1, e, 8988994, 5354)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+700)) = 0
	goto h
}
func Fn13942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, e, l, v, f, w, x, h, g, n, j, i, o, y, p, q int32
	var r, k, z, A, c, s, t, u, B, d int32
	b = l2
	e = 0
	if l5 != 0 {
		goto e
	}
	l = 1
f:
	if l == 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	f = v + 68
	w = base.B2i32(b != 18)
	if b != 18 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	if l3&128 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if x != 0 {
		d = e
		goto a
	}
c:
	h = 1
	if b <= 13171 {
		goto g
	}
	if b <= 65036 {
		goto h
	}
	if b == 65037 {
		g = h
		goto b
	}
	if b == 65281 {
		g = h
		goto b
	}
d:
	g = 0
b:
	if 65535 < uint32(b) {
		d = e
		goto a
	}
	if w&g != 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j != 0 {
		goto i
	}
j:
	r = 36
	k = Fn15907(m, n, j*r+r, 8976519, 515)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	if k == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = k + A*36
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l6
	if l0 != 0 {
		goto l
	}
	t = 4
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b)
	u = 1
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B + u
	d = u
a:
	return d
e:
	l = l4
	goto f
g:
	switch b {
	case 0, 1, 5, 10, 11, 12, 13, 14, 16, 18, 19, 20, 21, 22, 23, 27, 35, 41, 42, 43, 44, 45, 47, 49, 51:
		g = h
		goto b
	default:
		goto d
	}
h:
	if b == 13172 {
		g = h
		goto b
	}
	if b != 64768 {
		goto d
	}
	g = h
	goto b
i:
	i = n
	o = j
n:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if y == b {
		goto o
	}
p:
	q = o - 1
	if q != 0 {
		i = i + 36
		o = q
		goto n
	}
	goto j
o:
	if l1 == 2 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if l1 == p {
		d = e
		goto a
	}
	if p == 2 {
		d = e
		goto a
	}
	goto p
k:
	return 0
l:
	t = s
	goto m
}
func Fn14310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, k, v, w, x, l, y, f, n, g, z, A, B, C, h int32
	var D, E, F, o, G, H, I, e, J, i, p, q, K, L, r, s int32
	var t, j, N, c, O, d int32
	var P, Q int64
	u = m.G0
	b = u - 16
	m.G0 = b
	if l3 != 0 {
		goto d
	}
e:
	if l0 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8988591, 358, 8643086)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 32, 121, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 16
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto e
f:
	d = 0
	goto b
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto j
	}
	if f == 0 {
		goto k
	}
l:
	g = 0
	z = m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 3, l1, l2, g, g, 1, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
m:
	if h <= 0 {
		d = h
		goto b
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < e {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		goto r
	}
	if i == 0 {
		goto s
	}
t:
	q = 0
	K = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 131, l1, l2, q, q, e, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
c:
	if l3 == 0 {
		d = c
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	d = c
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v != 0 {
		goto i
	}
	goto h
a:
	return 0
k:
	if l2 < 0 {
		goto u
	}
	B = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 3, l1, l2, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = B
	goto m
j:
	if f != 0 {
		goto l
	}
	goto n
u:
	d = -1
	goto b
o:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8988591, 366, 8643086)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 32, 120, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = -1
	goto b
p:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = P + Q
	goto q
s:
	r = -1
	if l2 < 0 {
		c = r
		goto c
	}
	if 0 < e {
		goto v
	}
	t = e
w:
	j = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 131, l1, l2, 0, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j <= 0 {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = 1
	goto c
r:
	if i != 0 {
		goto t
	}
	c = e
	goto c
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s < 0 {
		c = r
		goto c
	}
	t = s
	goto w
}
func Fn14392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, c, d, E, q, F, G, H, I, f, J, r, K, s, L int32
	var t, N, u, O, v, P, w, x, Q, R, S, g, h, i, j, e int32
	var k, T, U, V, y, W, X, Y, z, Z, l, n, o, A, aa, ab int32
	var ac, ad, B, ae, af, ag, ah, ai, C, aj, D int32
	p = 0
	if l3 <= p {
		goto b
	}
	if 4 <= uint32(l3) {
		goto c
	}
	h = l0
	i = l1
	j = l2
	e = l3
	k = p
d:
	if e&1 != 0 {
		goto e
	}
	W = h
	X = i
	Y = j
	z = k
	Z = e
f:
	if e == 1 {
		D = z
		goto a
	}
	l = W
	n = X
	o = Y
	A = z
	aa = Z
g:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = ab - A
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac - ad
	B = 4
	ae = *(*int32)(unsafe.Add(a, uint32(n+B)))
	af = base.B2i32(uint32(ac) < uint32(ad)) + base.B2i32(uint32(ab) < uint32(A))
	ag = ae - af
	ah = *(*int32)(unsafe.Add(a, uint32(o+B)))
	*(*int32)(unsafe.Add(a, uint32(l+B))) = ag - ah
	ai = base.B2i32(uint32(ag) < uint32(ah)) + base.B2i32(uint32(ae) < uint32(af))
	C = 8
	aj = aa - 2
	if aj != 0 {
		l = l + C
		n = n + C
		o = o + C
		A = ai
		aa = aj
		goto g
	}
	D = ai
a:
	return D
b:
	return 0
c:
	b = l0
	c = l1
	d = l2
	E = l3
	q = p
h:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F - q
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G - H
	if uint32(F) < uint32(q) {
		goto i
	}
	I = 0
j:
	f = 4
	J = *(*int32)(unsafe.Add(a, uint32(c+f)))
	r = I - base.B2i32(uint32(G) < uint32(H)) + J
	K = *(*int32)(unsafe.Add(a, uint32(d+f)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = r - K
	s = 8
	L = *(*int32)(unsafe.Add(a, uint32(c+s)))
	t = L - base.B2i32(uint32(r) < uint32(K)) - base.B2i32(uint32(J) < uint32(r))
	N = *(*int32)(unsafe.Add(a, uint32(d+s)))
	*(*int32)(unsafe.Add(a, uint32(b+s))) = t - N
	u = 12
	O = *(*int32)(unsafe.Add(a, uint32(c+u)))
	v = O - base.B2i32(uint32(t) < uint32(N)) - base.B2i32(uint32(L) < uint32(t))
	P = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(b+u))) = v - P
	w = base.B2i32(uint32(v) < uint32(P)) + base.B2i32(uint32(O) < uint32(v))
	x = 16
	Q = b + x
	R = d + x
	S = c + x
	g = E - f
	if uint32(f) <= uint32(g) {
		b = Q
		c = S
		d = R
		E = g
		q = w
		goto h
	}
	if g == 0 {
		D = w
		goto a
	}
	h = Q
	i = S
	j = R
	e = g
	k = w
	goto d
i:
	I = -1
	goto j
e:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = T - k
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U - V
	y = 4
	W = h + y
	X = i + y
	Y = j + y
	z = base.B2i32(uint32(U) < uint32(V)) + base.B2i32(uint32(T) < uint32(k))
	Z = e - 1
	goto f
}
func Fn14473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, aN, b, aO, aP, c, aQ, f, aR, aS, aT, aU, V, k, W, aV int32
	var X, aW, l, n, o, aX, Y, aY, p, g, Z, aa, ab, q, ac, ad int32
	var r, s, ae, af, t, u, ag, v, w, ah, x, y, ai, aj, ak, al int32
	var am, an, ao, ap, aZ, z, aq, ar, A, as, B, C, at, D, E, au int32
	var F, G, av, aw, H, a0, ax, a1, a2, a3, ay, h, I, a4, a5, a6 int32
	var a7, J, az, a8, a9, ba, bb, bc, bd, be, bf, bg, aA, bh, bi, bj int32
	var bk, bl, aB, K, bm, bn, bo, bp, bq, L, N, aC, br, e, aD, bs int32
	var aE, O, bt, i, aF, j, P, Q, aG, aH, bu, bv, R, S, T, aI int32
	var bw, bx, U, by, bz, aJ, aK, aL int32
	var aM int64
	d = 0
	aN = m.G0
	b = aN - 32
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(aO == d) == 0 {
		goto j
	}
	aL = d
k:
	m.G0 = b + 32
	return aL
j:
	Fn14384(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = Fn14386(m, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if c == 0 {
		e = d
		goto c
	}
	f = l0 + 20
	aR = Fn14411(m, f, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		e = d
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aT&4 != 0 {
		goto l
	}
m:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(k))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 2
	W = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + W
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aV&W != 0 {
		goto n
	}
o:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = n - 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aX&4 != 0 {
		goto p
	}
	if n == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(aZ+o<<2)))
	aq = 0
	ar = 16
	A = int32(uint32(z) >> (uint(ar) % 32))
	if A != 0 {
		goto r
	}
	as = aq
s:
	if A != 0 {
		goto t
	}
	B = z
u:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto v
	}
	at = 0
w:
	if C != 0 {
		goto x
	}
	D = B
y:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto z
	}
	au = 0
A:
	if E != 0 {
		goto B
	}
	F = D
C:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto D
	}
	av = 0
E:
	if G != 0 {
		goto F
	}
	aw = F
G:
	H = o<<5 | base.B2i32(z != aq) | as | at | au | av + base.B2i32(1 < uint32(aw))
d:
	a0 = base.I32_div_s(H+31, int32(32))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a0 << 5
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax
	a1 = Fn14426(m, l0, 32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.B2i32(ay != h)
	I = b + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if a4 != 1 {
		J = h
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != 1 {
		J = h
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = base.B2i32(a7 == 0)
e:
	if J != 0 {
		goto H
	}
	a8 = Fn14463(m, c, l0, b+12, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto b
	}
I:
	ba = Fn14486(m, c, c, 32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bc == 0) == 0 {
		goto J
	}
	bf = Fn14415(m, c, -1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto b
	}
K:
	aA = 0
	bh = Fn14396(m, c, aA, c, b+12, l2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < bj {
		goto L
	}
	aB = aA
M:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bn = Fn14426(m, l0, bm<<1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		e = d
		goto c
	}
	bp = Fn14396(m, 0, l0, l0, f, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		e = d
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L <= N {
		goto f
	}
	aC = (L - N) << 2
	if aC == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, br+N<<2, int32(0), aC)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	e = 1
c:
	if l2 != 0 {
		goto N
	}
g:
	aL = e
	goto k
a:
	return 0
l:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aU | 4
	goto m
n:
	X = b + 12
	aW = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aW | 4
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < Y {
		goto O
	}
	ao = l
P:
	if n != 0 {
		goto Q
	}
	ap = 0
R:
	H = ap
	goto d
O:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = aY
	g = o
	Z = l
	aa = Y
	ab = l
S:
	if g != 0 {
		goto T
	}
	q = -1
U:
	ac = 0
	ad = 16
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	s = int32(uint32(r) >> (uint(ad) % 32))
	if s != 0 {
		goto V
	}
	ae = ac
W:
	af = 0
	if s != 0 {
		goto X
	}
	t = r
Y:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto Z
	}
	ag = af
aa:
	if u != 0 {
		goto ab
	}
	v = t
ac:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto ad
	}
	ah = 0
ae:
	if w != 0 {
		goto af
	}
	x = v
ag:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto ah
	}
	ai = 0
ai:
	if y != 0 {
		goto aj
	}
	aj = x
ak:
	if g != 0 {
		goto al
	}
	ak = ae | base.B2i32(r != af) | ag | ah | ai + base.B2i32(1 < uint32(aj))
am:
	al = (q^-1)&32 + Z + ak
	am = 1
	an = aa - am
	if an != 0 {
		p = p + 4
		g = g - am
		Z = al
		aa = an
		ab = q
		goto S
	}
	ao = al
	goto P
T:
	q = ab
	goto U
V:
	ae = ad
	goto W
X:
	t = s
	goto Y
Z:
	ag = 8
	goto aa
ab:
	v = u
	goto ac
ad:
	ah = 4
	goto ae
af:
	x = w
	goto ag
ah:
	ai = 2
	goto ai
aj:
	aj = y
	goto ak
al:
	ak = ac
	goto am
Q:
	ap = ao
	goto R
q:
	H = 0
	goto d
r:
	as = ar
	goto s
t:
	B = A
	goto u
v:
	at = 8
	goto w
x:
	D = C
	goto y
z:
	au = 4
	goto A
B:
	F = E
	goto C
D:
	av = 2
	goto E
F:
	aw = G
	goto G
b:
	e = d
	goto c
H:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	goto I
J:
	bd = Fn14497(m, c, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto K
	}
	goto b
L:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	aB = bl
	goto M
N:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if aD != 0 {
		goto an
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aE = bs - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aE
	O = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	i = *(*int32)(unsafe.Add(a, uint32(bt+aE<<2)))
	if uint32(O) <= uint32(i) {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = O - i
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aF - j
	P = 1
	Q = (aF - P) & 15
	if j&P == 0 {
		R = j
		S = Q
		goto i
	}
	aG = 1
	aH = j - aG
	if Q != 0 {
		R = aH
		S = Q - aG
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bv
	R = aH
	S = 15
i:
	if O == i+P {
		goto h
	}
	T = S
	aI = R
ao:
	if T == 0 {
		goto ap
	}
	U = T - 1
aq:
	if U != 0 {
		goto ar
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bz
	aJ = 15
as:
	aK = aI - 2
	if aK != 0 {
		T = aJ
		aI = aK
		goto ao
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = i
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aD - 1
	goto g
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bx
	U = 15
	goto aq
ar:
	aJ = U - 1
	goto as
}
func Fn14755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, B, b, e, h, f, i, g, j, C, k, D, l, n, o, p int32
	var c, q, r, s, t, u, v, w, x, y, z, A int32
	_ = D
	d = 0
	B = m.G0
	b = B - 32
	e = l2 & 1073741823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	h = 2
	f = l2 << (uint(h) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e ^ f
	i = 1
	g = e << (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f ^ g
	j = e ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j ^ f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	C = *(*int32)(unsafe.Add(a, uint32(b+l3&7<<(uint(h)%32))))
	k = int32(uint32(l3) >> (uint(i) % 32))
	D = base.B2i32(d <= l2)
	if d <= l2 {
		l = d
	} else {
		l = k
	}
	n = 31
	o = l2 << 1 >> (uint(n) % 32)
	p = 2
	c = 28
	q = *(*int32)(unsafe.Add(a, uint32(b+k&c)))
	r = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>4)&c)))
	s = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>7)&c)))
	t = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>10)&c)))
	u = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>13)&c)))
	v = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>16)&c)))
	w = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>19)&c)))
	x = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>22)&c)))
	y = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l3)>>25)&c)))
	z = *(*int32)(unsafe.Add(a, uint32(b|int32(uint32(l3)>>(uint(c)%32))&12)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l ^ o&int32(uint32(l3)>>(uint(p)%32)) ^ int32(uint32(q)>>29) ^ int32(uint32(r)>>26) ^ int32(uint32(s)>>23) ^ int32(uint32(t)>>20) ^ int32(uint32(u)>>17) ^ int32(uint32(v)>>14) ^ int32(uint32(w)>>11) ^ int32(uint32(x)>>8) ^ int32(uint32(y)>>5) ^ int32(uint32(z)>>(uint(p)%32))
	if d <= l2 {
		A = 0
	} else {
		A = l3 << (uint(n) % 32)
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C ^ (o&(l3<<30) ^ A) ^ q<<3 ^ r<<6 ^ s<<9 ^ t<<12 ^ u<<15 ^ v<<18 ^ w<<21 ^ x<<24 ^ y<<27 ^ z<<30
	return
}
func Fn15093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, f, x, y, g, z, A, B, C, h, D, E, F, G, i int32
	var H, I, J, K, j, L, d, k, N, e, l, n, O, o, P, Q int32
	var p, q, R, S, T, r, s, U, t, V, W, X, Y, Z, u, aa int32
	var c int32
	var v, ab, ac int64
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if A == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if E == 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if I&8 != 0 {
		goto g
	}
	d = b + 32
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8686696
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(k))) = v
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	ab = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ac
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(l != 256)&base.B2i32(l != 128) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if n == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = *(*int32)(unsafe.Add(a, uint32(O)+136))
	if o == 0 {
		goto b
	}
	P = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = P
h:
	s = 0
	if r < s {
		u = s
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = U
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = *(*int32)(unsafe.Add(a, uint32(t)+56))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, l1, b+76, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = Y
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa | 2048
	c = u
c:
	m.G0 = b + 80
	return c
d:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8976636, 348, 9100445)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 218, g, g)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = g
		goto c
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8976636, 353, 9100445)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 188, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = h
	goto c
f:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8976636, 358, 9100445)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 188, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = i
	goto c
g:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8976636, 363, 9100445)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 188, j, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = j
	goto c
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q == 0 {
		t = p
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = m.T0[q].(func(*base.Module, int32, int32) int32)(m, R, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = S
	goto h
}
func Fn15421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, B, e, C, b, D, f, E, F, g, G, H, h, I, J, i int64
	var K, L, j, N, O, k, P, Q, l, R, S, n, T, U, o, V int64
	var W, p, X, Y, q, Z, aa, r, ab, ac, s, t, ad, u, ae, v int64
	var w int64
	var x, c, d, af, y, ag, z int32
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	B = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	e = A - B
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(e)
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	b = 32
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	f = C + e>>(uint(b)%64) - D
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(f)
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	g = E + f>>(uint(b)%64) - F
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(g)
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	H = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	h = G + g>>(uint(b)%64) - H
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(h)
	I = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	i = I + h>>(uint(b)%64) - J
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(i)
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	j = K + i>>(uint(b)%64) - L
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(j)
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	k = N + j>>(uint(b)%64) - O
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(k)
	P = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	l = P + k>>(uint(b)%64) - Q
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(l)
	R = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+32)))
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+32)))
	n = R + l>>(uint(b)%64) - S
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(n)
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+36)))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
	o = T + n>>(uint(b)%64) - U
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(o)
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+40)))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+40)))
	p = V + o>>(uint(b)%64) - W
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(p)
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+44)))
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+44)))
	q = X + p>>(uint(b)%64) - Y
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(q)
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+48)))
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+48)))
	r = Z + q>>(uint(b)%64) - aa
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(r)
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+52)))
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+52)))
	s = ab + r>>(uint(b)%64) - ac
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(s)
	x = l3 + base.I32_wrap_i64(int64(uint64(s)>>(uint(b)%64)))
	c = 0
	t = 0
	for {
		d = l0 + c
		af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
		ad = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
		u = base.I64_extend_i32_u(af&x) + (t + ad)
		*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(u)
		y = d + 4
		ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
		ae = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
		v = 32
		w = base.I64_extend_i32_u(ag&x) + (ae + int64(uint64(u)>>(uint(v)%64)))
		*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(w)
		z = c + 8
		if z != 56 {
			c = z
			t = int64(uint64(w) >> (uint(v) % 64))
			continue
		}
		break
		break
	}
	return
}
func Fn15711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, o, C, D, d, p, E, q, h, i, F, G, j, r, s, k int32
	var e, t, l, H, I, J, K, c, f, u, L, N, v, O, P, Q int32
	var R, w, S, x, b, T, y, U, V, n, W, z, A, X, B int32
	g = 0
	if l4 != -1 {
		i = l4
		goto c
	}
	if l1 != 0 {
		goto l
	}
	d = l2
m:
	if d == 0 {
		goto d
	}
	p = Fn15677(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if p != 0 {
		q = d
		h = p
		goto e
	}
	k = d
	e = -1
	t = 1
n:
	if l1 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if l == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	c = I
o:
	if c == 0 {
		B = g
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(f == 0)|t != 0 {
		goto p
	}
	if e == f {
		x = e
		goto h
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8988734, 145, 8424933)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 6, 786691, v, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15528(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
g:
	return B
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if l1 == z {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	if 0 < A {
		goto j
	}
	Fn15712(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
b:
	Fn15528(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
h:
	b = Fn15906(m, 80, 8988734, 158)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		n = c
		goto b
	}
	if l3 == 0 {
		goto i
	}
	y = Fn15919(m, l3, 8988734, 166)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if y != 0 {
		goto i
	}
	Fn15908(m, b, 8988734, 168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = c
	goto b
d:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8988734, 156, 8424933)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 6, 156, w, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = g
	goto b
k:
	if j == 0 {
		goto d
	}
	k = j
	e = r
	t = s
	goto n
c:
	F = Fn16136(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = F
	r = i
	s = g
	goto k
e:
	if h != -1 {
		i = h
		goto c
	}
	j = q
	r = -1
	s = 1
	goto k
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if o != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(o)+12))
		d = D
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = l2
	h = C
	goto e
a:
	return 0
f:
	J = Fn15530(m, l0, k, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto o
p:
	if f != 0 {
		goto q
	}
	u = e
r:
	x = u
	goto h
q:
	u = f
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	B = b
	goto g
}
func Fn15981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, c, p, q, j, r, s, e, f, t, u, v, g, h, w int32
	var x, y, k, z, A, B, l, C, D, E, i, F, G, H, n, I int32
	var b int32
	d = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	if l0 == d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch s - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8978721, 695, 9193058)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 15, 129, n, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b = d
b:
	m.G0 = c + 16
	return b
c:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8978721, 631, 9193058)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 786690, j, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = d
		goto b
	}
a:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 8 {
		goto h
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8978721, 691, 9193058)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 15, 130, i, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = i
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		b = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch w - 4 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	}
	A = Fn15982(m, l0, c+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		b = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch t - 4 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	u = Fn15982(m, l0, c+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = u
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(l1)
	b = e
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	b = e
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(l1)
	b = g
	goto b
i:
	if 0 <= l1 {
		goto m
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8978721, 663, 9193058)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 15, 126, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	b = g
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(l1)
	b = 1
	goto b
}
func Fn16040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, g, A, B, k, C, D, p, E, c, F, G, H, I, J int32
	var q, K, r, L, N, s, O, t, P, u, l, Q, R, S, T, v int32
	var U, n, d, o, h, V, W, X, e, Y, Z, aa, ab, w, x, i int32
	var j, ac, ad, ae, y, af, ag, f int32
	_ = aa
	z = m.G0
	b = z - 16
	m.G0 = b
	g = -1
	if l0 == 0 {
		f = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if A != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn15829(m, E, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 15, 786691, s, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = l0 + 16
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	u = P + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	*(*int32)(unsafe.Add(a, uint32(b+12))) = u
k:
	l = 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < Q {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	T = S & 253
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	if l2 == 0 {
		i = l
		goto c
	}
	if c == 0 {
		i = l
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	n = U
n:
	if n <= 0 {
		j = l
		goto e
	}
	d = 0
o:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = 0
	if o == h {
		e = h
		goto d
	}
	if d < 0 {
		e = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V <= d {
		e = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+d<<2)))
	e = X
d:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, l0, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = 1
	x = d + w
	if n != x {
		d = x
		goto o
	}
	j = w
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ac {
		y = j
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15001(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if j&1 != 0 {
		goto g
	}
p:
	Fn16032(m, l0, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = ag
b:
	m.G0 = b + 16
	return f
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = Fn15829(m, B, 5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		goto q
	}
	p = 0
r:
	if p == 0 {
		f = g
		goto b
	}
	goto i
a:
	return 0
q:
	D = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l0 == D {
		goto s
	}
t:
	p = 1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto t
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H == 1) == 0 {
		f = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J == 1) != 0 {
		q = l0 + 16
		K = *(*int32)(unsafe.Add(a, uint32(q)))
		r = K + -1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		*(*int32)(unsafe.Add(a, uint32(b+12))) = r
		goto k
	}
	f = g
	goto b
f:
	if y&1 != 0 {
		goto g
	}
	goto p
c:
	if c == 0 {
		y = i
		goto f
	}
	j = i
	goto e
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	i = base.B2i32(l1 == 0) | (R ^ 1)
	goto c
m:
	n = -1
	goto n
}
func Fn16722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, n, o, d, p, q, r, s, t, e, u, v, w, x, y int32
	var z, A, f, B, C, g, D, E, F, G, H, I, J, K, h, L int32
	var N, i, O, P, Q, R, S, T, U, V, j, W, X, k, Y, Z int32
	var aa, ab, l int32
	_, _, _, _, _, _, _, _, _, _, _ = s, w, z, B, F, I, L, Q, T, W, aa
	c = m.G0
	b = c + -64
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	s = Fn14335(m, l2, 9299246, c+-16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = Fn14309(m, l2, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto e
	}
	z = Fn14309(m, l2, 9356698, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = l1 + 4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	B = Fn14335(m, l2, 9299281, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = Fn14309(m, l2, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto g
	}
	I = Fn14309(m, l2, 9356698, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = l1 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	L = Fn14335(m, l2, 9297058, c+-48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = Fn14309(m, l2, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S == 0 {
		goto b
	}
	T = Fn14309(m, l2, 9356698, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = l1 + 12
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	W = Fn14335(m, l2, 9299211, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = Fn14309(m, l2, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	l = 1
j:
	m.G0 = b - -64
	return l
c:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8976592, 99, 8704852)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 34, 524550, d, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		l = d
		goto j
	}
a:
	return 0
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if V == 0 {
		goto b
	}
	j = l1 + 12
	goto i
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto k
	}
	h = l1 + 8
	goto h
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 0 {
		goto l
	}
	f = l1 + 4
	goto f
}
func Fn16934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, y, b, h, n, z, d, A, B, C, D, o, p, E, F, G int32
	var H, I, q, r, J, s, K, L, t, N, c, l, O, P, u, f int32
	var i, Q, R, S, g, T, j, v, U, V, W, X, Y, w, Z, x int32
	var e int32
	k = 0
	y = m.G0
	b = y - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn16928(m, l0, 2, l1, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n < 0 {
		e = k
		goto c
	}
	d = Fn16511(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	if n == 0 {
		e = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+80))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if base.B2i32(C == 1) == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = N
j:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 8
	l = Fn16523(m, c, b+152, b+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	if c == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	u = P
l:
	if u <= l {
		goto b
	}
	f = l
m:
	i = 0
	if c == i {
		g = i
		goto d
	}
	if f < 0 {
		g = i
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= f {
		g = i
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+f<<2)))
	g = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T != 2 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = v + 1
	if base.B2i32(0 < v) == 0 {
		goto n
	}
	V = Fn16524(m, d, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto e
	}
	Fn17040(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn16527(m, d, 221)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = b + 160
	return e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10709
	goto g
h:
	Fn16515(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = 0
	goto c
b:
	e = d
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != 0 {
		goto o
	}
p:
	F = Fn17053(m, l1, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = H
	r = I
q:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	s = Fn15850(m, q, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	if s == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+152)))
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if t != 0 {
		c = t
		goto j
	}
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		q = o
		r = p
		goto q
	}
	goto p
k:
	u = -1
	goto l
e:
	w = f + 1
	if c == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	x = Z
s:
	if w < x {
		f = w
		goto m
	}
	goto b
n:
	Fn16527(m, d, 221)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 0
	goto c
r:
	x = -1
	goto s
}
func Fn17249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, f, t, j, u, U, V, W, X, Y, b, v, w, k, Z, aa int32
	var x, c, g, y, z, ab, A, ac, B, ad, ae, l, n, o, C, af int32
	var ag, D, E, p int32
	var q, F, d, r, e, G, h, H, I, i, J, K, L, N, O, P int64
	var Q, R, S, T, ah, ai, aj, ak int64
	s = 0
	q = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	F = 3
	d = q << (uint(F) % 64)
	r = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e = r << (uint(F) % 64)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if f != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if W == 0 {
		b = s
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.T0[X].(func(*base.Module, int32, int32))(m, l0 - -64, l0+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = s
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	v = l0 + 380
	w = v + b
	G = 40
	h = 65280
	H = 24
	I = int64(uint64(d) >> (uint(H) % 64))
	i = 16711680
	J = 8
	K = int64(uint64(d) >> (uint(J) % 64))
	L = 4278190080
	N = 255
	O = 11
	P = 27
	Q = 32
	R = 56
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(d)>>(uint(G)%64))&h | (I&i | K&L | (I&N|(K&h|(q<<(uint(O)%64)&i|q<<(uint(P)%64))))<<(uint(Q)%64)) | int64(uint64(d)>>(uint(R)%64))
	S = int64(uint64(e) >> (uint(H) % 64))
	T = int64(uint64(e) >> (uint(J) % 64))
	*(*int64)(unsafe.Add(a, uint32(w))) = int64(uint64(e)>>(uint(G)%64))&h | (S&i | T&L | (S&N|(T&h|(r<<(uint(O)%64)&i|r<<(uint(P)%64))))<<(uint(Q)%64)) | int64(uint64(e)>>(uint(R)%64))
	k = l0 - -64
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[Z].(func(*base.Module, int32, int32, int32, int32))(m, k, l0+96, v, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ah ^ ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aj ^ ak
	x = -1
	if l1 == 0 {
		p = x
		goto c
	}
	if 16 < uint32(l2) {
		p = x
		goto c
	}
	c = 0
	if l2 == c {
		goto e
	}
	if l2 != 1 {
		goto f
	}
	o = c
	C = c
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+o))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	D = C | (af ^ ag)
h:
	E = D
i:
	p = E
c:
	return p
d:
	t = l0 + 380
	j = (f + 15) & -16
	u = j - f
	if u != 0 {
		goto j
	}
k:
	if j != 48 {
		b = j
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[U].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, t, 48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = 0
	goto a
j:
	base.MemoryFill(m, t+f, int32(0), u)
	goto k
b:
	return 0
e:
	E = 0
	goto i
f:
	g = c
	y = c
l:
	z = k + g
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = l1 + g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	B = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z+B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	l = y | (ab ^ ac) | (ad ^ ae)
	n = g + 2
	if l2&-2 != n {
		g = n
		y = l
		goto l
	}
	if l2&1 == 0 {
		D = l
		goto h
	}
	o = n
	C = l
	goto g
}
func Fn18800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bX, bY, bZ, b0, b1, b2, V, b3, b4, au, b5, b6, b7, av, b8, b9 int32
	var ca, cb, aw, cc, cd, ax, b, ce, e, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, ay, cp, c, v, w, cq, cr, k, l, f, W, az, X int32
	var aA, p, q, aB, aC, Y, aD, aE, Z, aF, aG, aH, aI, aJ, x, cs int32
	var aK, aa, aL, ab, aM, ac, aN, aO, aP, aQ, aR, y, aS, ct, z, aT int32
	var aU, ad, ae, A, aV, aW, cu, B, aX, aY, cv, C, aZ, a0, a1, a2 int32
	var r, a3, cw, D, a4, af, ag, E, a5, a6, cx, F, a7, a8, cy, G int32
	var a9, ba, bb, h, bc, H, cz, d, bd, be, I, J, cA, cB, n, o int32
	var g, ah, bf, ai, bg, s, t, bh, bi, aj, bj, bk, ak, bl, bm, bn int32
	var bo, bp, K, cC, bq, al, br, am, bs, an, bt, bu, bv, bw, bx, L int32
	var by, cD, N, bz, bA, ao, ap, O, bB, bC, cE, P, bD, bE, cF, Q int32
	var bF, bG, bH, bI, u, bJ, cG, R, bK, aq, ar, S, bL, bM, cH, T int32
	var bN, bO, cI, U, bP, bQ, bR, i, as, bS, bT, bU, cJ, cK, cL, cM int32
	var bV, cN, cO, at, cP, bW, j, cQ int32
	_ = co
	bX = m.G0
	m.G0 = bX - 32
	bY = m.G0
	if bY < 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bZ != 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	b2 = Fn14403(m, b1)
	a = m.M
	V = base.I32_div_s(b2+7, int32(8))
	if l1 == 0 {
		goto l
	}
	if l4 != V {
		goto m
	}
	if l2 == 0 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l4) <= uint32(b9) {
		goto f
	}
	Fn15026(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15027(m, 8981710, 399, 8597103)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aw = 0
	Fn15028(m, 57, 217, aw, aw)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	j = 0
b:
	cQ = m.G0
	m.G0 = cQ + 32
	return j
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bW = -2
n:
	j = bW
	goto b
l:
	if V != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = V
		j = 1
		goto b
	}
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8981710, 377, 8597103)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	au = 0
	Fn15028(m, 57, 158, au, au)
	a = m.M
	b5 = m.ExcPending
	if b5 == 0 {
		j = 0
		goto b
	}
a:
	return 0
m:
	Fn15026(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15027(m, 8981710, 389, 8597103)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	av = 0
	Fn15028(m, 57, 142, av, av)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	j = 0
	goto b
f:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	b = Fn14407(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	e = Fn14407(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ax == 0 {
		goto e
	}
	if b == 0 {
		goto e
	}
	if e == 0 {
		goto e
	}
	cg = Fn14416(m, l3, l4, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto e
	}
	ci = Fn14411(m, e, ax)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto e
	}
	ck = Fn14497(m, e, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto o
	}
e:
	Fn14406(m, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn14406(m, e)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	j = 0
	goto b
o:
	co = 23346280
	ay = 0
	cp = m.G0
	c = cp - 16
	if b == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, _consts[100]))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cq&4 == 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	if k < l {
		goto s
	}
	f = l
t:
	if f <= 0 {
		y = ay
		goto u
	}
	W = w
	az = ay
	X = v
	aA = f
v:
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	aB = p ^ q
	aC = 31
	Y = (p - q ^ q | aB ^ p) >> (uint(aC) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	aD = -1
	aE = Y ^ aD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	Z = (q ^ (p ^ (q - p) | aB)) >> (uint(aC) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	aF = Z ^ aD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	aG = 1
	aH = aF&(Y|az&aE) | Z&aG
	aI = 4
	aJ = aA - aG
	if aJ != 0 {
		W = W + aI
		az = aH
		X = X + aI
		aA = aJ
		goto v
	}
	y = aH
u:
	if k <= l {
		r = y
		goto g
	}
	aS = k - f
	if aS&1 != 0 {
		goto w
	}
	ad = y
	ae = f
x:
	if aS == 1 {
		r = ad
		goto g
	}
	A = w + ae<<2
	aV = k - ae
	aW = ad
y:
	cu = *(*int32)(unsafe.Add(a, uint32(A)))
	if cu != 0 {
		goto z
	}
	B = -1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	aX = -1
	aY = B ^ aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	cv = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cv != 0 {
		goto B
	}
	C = aX
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	aZ = C ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	a0 = 1
	a1 = aZ&a0 | C&(aY&a0|aW&B)
	a2 = aV - 2
	if a2 != 0 {
		A = A + 8
		aV = a2
		aW = a1
		goto y
	}
	r = a1
g:
	if l <= k {
		h = r
		goto c
	}
	a3 = l - f
	if a3&1 != 0 {
		goto D
	}
	af = r
	ag = f
E:
	if a3 == 1 {
		h = af
		goto c
	}
	E = v + ag<<2
	a5 = l - ag
	a6 = af
F:
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if cx != 0 {
		goto G
	}
	F = -1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	a7 = -1
	a8 = F ^ a7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	cy = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if cy != 0 {
		goto I
	}
	G = a7
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	a9 = G ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9
	ba = a9 | G&(a8|a6&F)
	bb = a5 - 2
	if bb != 0 {
		E = E + 8
		a5 = bb
		a6 = ba
		goto F
	}
	h = ba
c:
	bc = h
K:
	if bc <= 0 {
		goto L
	}
	H = 0
	cz = m.G0
	d = cz - 16
	if e != 0 {
		goto M
	}
	bd = H
N:
	if bd == 0 {
		goto O
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cA&4 == 0 {
		goto P
	}
Q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n < o {
		goto R
	}
	g = o
S:
	if g <= 0 {
		L = H
		goto T
	}
	ah = J
	bf = H
	ai = I
	bg = g
U:
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	bh = s ^ t
	bi = 31
	aj = (s - t ^ t | bh ^ s) >> (uint(bi) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	bj = -1
	bk = aj ^ bj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bk
	ak = (t ^ (s ^ (t - s) | bh)) >> (uint(bi) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	bl = ak ^ bj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	bm = 1
	bn = bl&(aj|bf&bk) | ak&bm
	bo = 4
	bp = bg - bm
	if bp != 0 {
		ah = ah + bo
		bf = bn
		ai = ai + bo
		bg = bp
		goto U
	}
	L = bn
T:
	if n <= o {
		u = L
		goto h
	}
	by = n - g
	if by&1 != 0 {
		goto V
	}
	ao = L
	ap = g
W:
	if by == 1 {
		u = ao
		goto h
	}
	O = J + ap<<2
	bB = n - ap
	bC = ao
X:
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if cE != 0 {
		goto Y
	}
	P = -1
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	bD = -1
	bE = P ^ bD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bE
	cF = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cF != 0 {
		goto aa
	}
	Q = bD
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	bF = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bF
	bG = 1
	bH = bF&bG | Q&(bE&bG|bC&P)
	bI = bB - 2
	if bI != 0 {
		O = O + 8
		bB = bI
		bC = bH
		goto X
	}
	u = bH
h:
	if o <= n {
		i = u
		goto d
	}
	bJ = o - g
	if bJ&1 != 0 {
		goto ac
	}
	aq = u
	ar = g
ad:
	if bJ == 1 {
		i = aq
		goto d
	}
	S = I + ar<<2
	bL = o - ar
	bM = aq
ae:
	cH = *(*int32)(unsafe.Add(a, uint32(S)))
	if cH != 0 {
		goto af
	}
	T = -1
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	bN = -1
	bO = T ^ bN
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bO
	cI = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if cI != 0 {
		goto ah
	}
	U = bN
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	bP = U ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bP
	bQ = bP | U&(bO|bM&T)
	bR = bL - 2
	if bR != 0 {
		S = S + 8
		bL = bR
		bM = bQ
		goto ae
	}
	i = bQ
d:
	as = i
aj:
	if 0 <= as {
		goto ak
	}
	bS = H
al:
	bT = bS
	bU = int32(uint32(as) >> 31)
am:
	Fn14406(m, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn14406(m, e)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if bU == 0 {
		goto an
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = Fn16440(m, l4, l3, l1, cO, 3)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if l2 == 0 {
		goto i
	}
	if at <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = at
i:
	bW = base.B2i32(0 < at)
	goto n
p:
	bc = 0 - base.B2i32(b == 0)
	goto K
ao:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cs = *(*int32)(unsafe.Add(a, _consts[101]))
	aK = x - cs
	if aK != 0 {
		h = aK
		goto c
	}
	aa = 0
	if x <= aa {
		h = aa
		goto c
	}
	aL = x<<2 - 4
	ab = aL + v
	aM = x + 1
	ac = w + aL
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aN == aO {
		goto aq
	}
	if uint32(aO) < uint32(aN) {
		goto ar
	}
	aR = -1
as:
	h = aR
	goto c
q:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if cr&4 == 0 {
		goto ao
	}
	goto r
s:
	f = k
	goto t
aq:
	aP = 4
	aQ = aM - 1
	if 2 <= aQ {
		ab = ab - aP
		aM = aQ
		ac = ac - aP
		goto ap
	}
	h = aa
	goto c
ar:
	aR = 1
	goto as
w:
	ct = *(*int32)(unsafe.Add(a, uint32(w+f<<2)))
	if ct != 0 {
		goto at
	}
	z = -1
au:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	aT = z ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	aU = 1
	ad = aT&aU | z&y
	ae = f + aU
	goto x
at:
	z = 0
	goto au
z:
	B = 0
	goto A
B:
	C = 0
	goto C
D:
	cw = *(*int32)(unsafe.Add(a, uint32(v+f<<2)))
	if cw != 0 {
		goto av
	}
	D = -1
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	a4 = D ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4
	af = a4 | D&r
	ag = f + 1
	goto E
av:
	D = 0
	goto aw
G:
	F = 0
	goto H
I:
	G = 0
	goto J
L:
	bT = 111
	bU = 0
	goto am
M:
	bd = b
	goto N
O:
	be = 0
	as = base.B2i32(e == be) - base.B2i32(b == be)
	goto aj
ax:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bq = K - cC
	if bq != 0 {
		i = bq
		goto d
	}
	al = 0
	if K <= al {
		i = al
		goto d
	}
	br = K<<2 - 4
	am = br + I
	bs = K + 1
	an = J + br
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if bt == bu {
		goto az
	}
	if uint32(bu) < uint32(bt) {
		goto aA
	}
	bx = -1
aB:
	i = bx
	goto d
P:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if cB&4 == 0 {
		goto ax
	}
	goto Q
R:
	g = n
	goto S
az:
	bv = 4
	bw = bs - 1
	if 2 <= bw {
		am = am - bv
		bs = bw
		an = an - bv
		goto ay
	}
	i = al
	goto d
aA:
	bx = 1
	goto aB
V:
	cD = *(*int32)(unsafe.Add(a, uint32(J+g<<2)))
	if cD != 0 {
		goto aC
	}
	N = -1
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	bz = N ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bz
	bA = 1
	ao = bz&bA | N&L
	ap = g + bA
	goto W
aC:
	N = 0
	goto aD
Y:
	P = 0
	goto Z
aa:
	Q = 0
	goto ab
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(I+g<<2)))
	if cG != 0 {
		goto aE
	}
	R = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	bK = R ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bK
	aq = bK | R&u
	ar = g + 1
	goto ad
aE:
	R = 0
	goto aF
af:
	T = 0
	goto ag
ah:
	U = 0
	goto ai
ak:
	bS = 132
	goto al
an:
	Fn15026(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15027(m, 8981710, 435, 8597103)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bV = 0
	Fn15028(m, 4, bT, bV, bV)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	j = 0
	goto b
}
func Fn19279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, A, s, v, d, b, h, i, j, k, l, n, B, C, D, E int32
	var w, x, F, t, G, u, H, I, J, o, p, q, e, f, g, y int32
	var z, K, L, N, O, P, Q, R, r int32
	c = 0
	A = m.G0
	s = A - 16
	m.G0 = s
	if l0 == c {
		r = c
		goto b
	}
	if l1 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto d
	}
	d = l1
	b = v
	h = c
	i = c
	j = c
	k = c
	l = c
	n = c
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch B - 109 {
	case 0:
		goto j
	default:
		o = h
		p = i
		q = j
		e = k
		f = l
		g = n
	case 6:
		goto k
	}
c:
	y = d + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		d = y
		b = z
		h = o
		i = p
		j = q
		k = e
		l = f
		n = g
		goto i
	}
	if f == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = Fn15976(m, f, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto g
	}
	r = 0
b:
	m.G0 = s + 16
	return r
d:
	r = 1
	goto b
e:
	o = h
	p = i
	q = j
	e = k
	f = l
	g = n
	goto c
f:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8968469, u, 8614097)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	goto b
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if D != 116 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch E - 97 {
	case 0:
		goto l
	default:
		o = h
		p = i
		q = j
		e = k
		f = l
		g = n
		goto c
	case 17:
		goto m
	}
j:
	C = Fn28015(m, 8443834, b+1)
	a = m.M
	if C != 0 {
		goto e
	}
	if h == 0 {
		o = d
		p = i
		q = j
		e = d
		f = l
		g = n
		goto c
	}
	u = 46
	goto f
m:
	G = Fn28015(m, 8738237, b+3)
	a = m.M
	if G != 0 {
		goto e
	}
	if i == 0 {
		o = h
		p = d
		q = j
		e = k
		f = l
		g = d
		goto c
	}
	u = 76
	goto f
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if w != 116 {
		goto n
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x != 101 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	t = F
h:
	if t != 0 {
		goto e
	}
	if j == 0 {
		o = h
		p = i
		q = d
		e = k
		f = d
		g = n
		goto c
	}
	u = 65
	goto f
n:
	t = 116 - w
	goto h
o:
	t = 101 - x
	goto h
a:
	return 0
g:
	if g == 0 {
		goto p
	}
	O = Fn15981(m, g, 1024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		r = 0
		goto b
	}
p:
	if e == 0 {
		goto d
	}
	Q = Fn15981(m, e, 128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto d
	}
	r = 0
	goto b
}
func Fn19698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dz, x, b, do, dp, c7, di, dj, dq, dA, dr, dk, dB, dC, ds, dl int32
	var dD, dt, dm, dE, du, dv, dw, c8, c, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, ax, y, n, dV, z, dW, A int32
	var dX, B, C, dY, dZ, d0, ay, d1, d2, d3, d4, az, d5, d6, d7, d8 int32
	var aA, d9, ea, eb, ec, aB, ed, ee, ef, eg, aC, eh, ei, ej, ek, aD int32
	var el, em, en, eo, aE, ep, eq, er, es, aF, et, eu, ev, ew, aG, ex int32
	var ey, ez, eA, aH, eB, eC, eD, eE, aI, eF, eG, eH, eI, aJ, eJ, eK int32
	var eL, eM, aK, eN, eO, eP, eQ, aL, eR, eS, eT, eU, aM, eV, eW, eX int32
	var eY, eZ, e0, c9, d, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, aN, D, o, fh, E, fi, F, fj, G, H, fk int32
	var fl, fm, aO, fn, fo, fp, fq, aP, fr, fs, ft, fu, aQ, fv, fw, fx int32
	var fy, aR, fz, fA, fB, fC, aS, fD, fE, fF, fG, aT, fH, fI, fJ, fK int32
	var aU, fL, fM, fN, fO, aV, fP, fQ, fR, fS, aW, fT, fU, fV, fW, aX int32
	var fX, fY, fZ, f0, aY, f1, f2, f3, f4, aZ, f5, f6, f7, f8, a0, f9 int32
	var ga, gb, gc, a1, gd, ge, gf, gg, a2, gh, gi, gj, gk, gl, gm, da int32
	var e, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, a3, I, p, gE, J, gF, K, gG, L, N, gH, gI, gJ, a4, gK int32
	var gL, gM, gN, a5, gO, gP, gQ, gR, a6, gS, gT, gU, gV, a7, gW, gX int32
	var gY, gZ, a8, g0, g1, g2, g3, a9, g4, g5, g6, g7, ba, g8, g9, ha int32
	var hb, bb, hc, hd, he, hf, bc, hg, hh, hi, hj, bd, hk, hl, hm, hn int32
	var be, ho, hp, hq, hr, bf, hs, ht, hu, hv, bg, hw, hx, hy, hz, bh int32
	var hA, hB, hC, hD, bi, hE, hF, hG, hH, hI, hJ, db, f, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, bj, O, q int32
	var h0, P, h1, Q, h2, R, S, h3, h4, h5, bk, h6, h7, h8, h9, bl int32
	var ia, ib, ic, id, bm, ie, ig, ih, ii, bn, ij, ik, il, im, bo, in int32
	var io, ip, iq, bp, ir, is, it, iu, bq, iv, iw, ix, iy, br, iz, iA int32
	var iB, iC, bs, iD, iE, iF, iG, bt, iH, iI, iJ, iK, bu, iL, iM, iN int32
	var iO, bv, iP, iQ, iR, iS, bw, iT, iU, iV, iW, bx, iX, iY, iZ, i0 int32
	var by, i1, i2, i3, i4, i5, i6, dc, g, i7, i8, i9, ja, jb, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, bz, T, r, jn, U, jo, V int32
	var jp, W, X, jq, jr, js, bA, jt, ju, jv, jw, bB, jx, jy, jz, jA int32
	var bC, jB, jC, jD, jE, bD, jF, jG, jH, jI, bE, jJ, jK, jL, jM, bF int32
	var jN, jO, jP, jQ, bG, jR, jS, jT, jU, bH, jV, jW, jX, jY, bI, jZ int32
	var j0, j1, j2, bJ, j3, j4, j5, j6, bK, j7, j8, j9, ka, bL, kb, kc int32
	var kd, ke, bM, kf, kg, kh, ki, bN, kj, kk, kl, km, bO, kn, ko, kp int32
	var kq, kr, ks, dd, h, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, kI, bP, Y, s, kJ, Z, kK, aa, kL, ab, ac, kM int32
	var kN, kO, bQ, kP, kQ, kR, kS, bR, kT, kU, kV, kW, bS, kX, kY, kZ int32
	var k0, bT, k1, k2, k3, k4, bU, k5, k6, k7, k8, bV, k9, la, lb, lc int32
	var bW, ld, le, lf, lg, bX, lh, li, lj, lk, bY, ll, lm, ln, lo, bZ int32
	var lp, lq, lr, ls, b0, lt, lu, lv, lw, b1, lx, ly, lz, lA, b2, lB int32
	var lC, lD, lE, b3, lF, lG, lH, lI, b4, lJ, lK, lL, lM, lN, lO, de int32
	var i, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4, l5, l6 int32
	var l7, b5, ad, t, l8, ae, l9, af, ma, ag, ah, mb, mc, md, b6, me int32
	var mf, mg, mh, b7, mi, mj, mk, ml, b8, mm, mn, mo, mp, b9, mq, mr int32
	var ms, mt, ca, mu, mv, mw, mx, cb, my, mz, mA, mB, cc, mC, mD, mE int32
	var mF, cd, mG, mH, mI, mJ, ce, mK, mL, mM, mN, cf, mO, mP, mQ, mR int32
	var cg, mS, mT, mU, mV, ch, mW, mX, mY, mZ, ci, m0, m1, m2, m3, cj int32
	var m4, m5, m6, m7, ck, m8, m9, na, nb, nc, nd, df, j, ne, nf, ng int32
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, cl, ai, u int32
	var nu, aj, nv, ak, nw, al, am, nx, ny, nz, cm, nA, nB, nC, nD, cn int32
	var nE, nF, nG, nH, co, nI, nJ, nK, nL, cp, nM, nN, nO, nP, cq, nQ int32
	var nR, nS, nT, cr, nU, nV, nW, nX, cs, nY, nZ, n0, n1, ct, n2, n3 int32
	var n4, n5, cu, n6, n7, n8, n9, cv, oa, ob, oc, od, cw, oe, of, og int32
	var oh, cx, oi, oj, ok, ol, cy, om, on, oo, op, cz, oq, or, os, ot int32
	var cA, ou, ov, ow, ox, oy, oz, dg, k, oA, oB, oC, oD, oE, oF, oG int32
	var oH, oI, oJ, oK, oL, oM, oN, oO, oP, cB, an, v, oQ, ao, oR, ap int32
	var oS, aq, ar, oT, oU, oV, cC, oW, oX, oY, oZ, cD, o0, o1, o2, o3 int32
	var cE, o4, o5, o6, o7, cF, o8, o9, pa, pb, cG, pc, pd, pe, pf, cH int32
	var pg, ph, pi, pj, cI, pk, pl, pm, pn, cJ, po, pp, pq, pr, cK, ps int32
	var pt, pu, pv, cL, pw, px, py, pz, cM, pA, pB, pC, pD, cN, pE, pF int32
	var pG, pH, cO, pI, pJ, pK, pL, cP, pM, pN, pO, pP, cQ, pQ, pR, pS int32
	var pT, pU, pV, dn, dx, dh, l, pW, pX, pY, pZ, p0, p1, p2, p3, p4 int32
	var p5, p6, p7, p8, p9, qa, qb, cR, as, w, qc, at, qd, au, qe, av int32
	var aw, qf, qg, qh, cS, qi, qj, qk, ql, cT, qm, qn, qo, qp, cU, qq int32
	var qr, qs, qt, cV, qu, qv, qw, qx, cW, qy, qz, qA, qB, cX, qC, qD int32
	var qE, qF, cY, qG, qH, qI, qJ, cZ, qK, qL, qM, qN, c0, qO, qP, qQ int32
	var qR, c1, qS, qT, qU, qV, c2, qW, qX, qY, qZ, c3, q0, q1, q2, q3 int32
	var c4, q4, q5, q6, q7, c5, q8, q9, ra, rb, c6, rc, rd, re, rf, rg int32
	var rh, dy int32
	var ri, rj, rk, rl, rm, rn, ro, rp, rq, rr int64
	dz = m.G0
	x = dz - 16
	m.G0 = x
	b = l0 + 128
	base.MemoryCopy(m, b, int32(23722808), int32(4168))
	do = 72
	if do <= l2 {
		dp = do
	} else {
		dp = l2
	}
	c7 = l1 + dp
	di = l1
	dj = 0
	for {
		dq = b + dj
		dA = *(*int32)(unsafe.Add(a, uint32(dq)))
		dr = di + 1
		if uint32(dr) < uint32(c7) {
			dk = dr
		} else {
			dk = l1
		}
		dB = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
		dC = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
		ds = dk + 1
		if uint32(ds) < uint32(c7) {
			dl = ds
		} else {
			dl = l1
		}
		dD = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
		dt = dl + 1
		if uint32(dt) < uint32(c7) {
			dm = dt
		} else {
			dm = l1
		}
		dE = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
		*(*int32)(unsafe.Add(a, uint32(dq))) = dA ^ ((dB<<8|dC<<16|dD)<<8 | dE)
		du = dm + 1
		if uint32(du) < uint32(c7) {
			dv = du
		} else {
			dv = l1
		}
		dw = dj + 4
		if dw != 72 {
			di = dv
			dj = dw
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	c8 = x + 8
	c = l0 + 200
	dF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(b)))
	dU = *(*int32)(unsafe.Add(a, uint32(c8)))
	ax = dT ^ dU
	y = 14
	n = 1020
	dV = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(y)%32))&n)+1024))
	z = 22
	dW = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(z)%32))&n)))
	A = 6
	dX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ax)>>(uint(A)%32))&n)+2048))
	B = 255
	C = 2
	dY = *(*int32)(unsafe.Add(a, uint32(c+ax&B<<(uint(C)%32))+3072))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	ay = dV + dW ^ dX + dY ^ (dZ ^ d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(y)%32))&n)+1024))
	d2 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(z)%32))&n)))
	d3 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(ay)>>(uint(A)%32))&n)+2048))
	d4 = *(*int32)(unsafe.Add(a, uint32(c+ay&B<<(uint(C)%32))+3072))
	az = dS ^ (d1 + d2 ^ d3 + d4) ^ ax
	d5 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(az)>>(uint(y)%32))&n)+1024))
	d6 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(az)>>(uint(z)%32))&n)))
	d7 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(az)>>(uint(A)%32))&n)+2048))
	d8 = *(*int32)(unsafe.Add(a, uint32(c+az&B<<(uint(C)%32))+3072))
	aA = dR ^ (d5 + d6 ^ d7 + d8) ^ ay
	d9 = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aA)>>(uint(y)%32))&n)+1024))
	ea = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aA)>>(uint(z)%32))&n)))
	eb = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aA)>>(uint(A)%32))&n)+2048))
	ec = *(*int32)(unsafe.Add(a, uint32(c+aA&B<<(uint(C)%32))+3072))
	aB = dQ ^ (d9 + ea ^ eb + ec) ^ az
	ed = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aB)>>(uint(y)%32))&n)+1024))
	ee = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aB)>>(uint(z)%32))&n)))
	ef = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aB)>>(uint(A)%32))&n)+2048))
	eg = *(*int32)(unsafe.Add(a, uint32(c+aB&B<<(uint(C)%32))+3072))
	aC = dP ^ (ed + ee ^ ef + eg) ^ aA
	eh = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aC)>>(uint(y)%32))&n)+1024))
	ei = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aC)>>(uint(z)%32))&n)))
	ej = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aC)>>(uint(A)%32))&n)+2048))
	ek = *(*int32)(unsafe.Add(a, uint32(c+aC&B<<(uint(C)%32))+3072))
	aD = dO ^ (eh + ei ^ ej + ek) ^ aB
	el = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aD)>>(uint(y)%32))&n)+1024))
	em = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aD)>>(uint(z)%32))&n)))
	en = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aD)>>(uint(A)%32))&n)+2048))
	eo = *(*int32)(unsafe.Add(a, uint32(c+aD&B<<(uint(C)%32))+3072))
	aE = dN ^ (el + em ^ en + eo) ^ aC
	ep = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aE)>>(uint(y)%32))&n)+1024))
	eq = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aE)>>(uint(z)%32))&n)))
	er = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aE)>>(uint(A)%32))&n)+2048))
	es = *(*int32)(unsafe.Add(a, uint32(c+aE&B<<(uint(C)%32))+3072))
	aF = dM ^ (ep + eq ^ er + es) ^ aD
	et = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aF)>>(uint(y)%32))&n)+1024))
	eu = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aF)>>(uint(z)%32))&n)))
	ev = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aF)>>(uint(A)%32))&n)+2048))
	ew = *(*int32)(unsafe.Add(a, uint32(c+aF&B<<(uint(C)%32))+3072))
	aG = dL ^ (et + eu ^ ev + ew) ^ aE
	ex = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aG)>>(uint(y)%32))&n)+1024))
	ey = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aG)>>(uint(z)%32))&n)))
	ez = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aG)>>(uint(A)%32))&n)+2048))
	eA = *(*int32)(unsafe.Add(a, uint32(c+aG&B<<(uint(C)%32))+3072))
	aH = dK ^ (ex + ey ^ ez + eA) ^ aF
	eB = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aH)>>(uint(y)%32))&n)+1024))
	eC = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aH)>>(uint(z)%32))&n)))
	eD = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aH)>>(uint(A)%32))&n)+2048))
	eE = *(*int32)(unsafe.Add(a, uint32(c+aH&B<<(uint(C)%32))+3072))
	aI = dJ ^ (eB + eC ^ eD + eE) ^ aG
	eF = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aI)>>(uint(y)%32))&n)+1024))
	eG = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aI)>>(uint(z)%32))&n)))
	eH = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aI)>>(uint(A)%32))&n)+2048))
	eI = *(*int32)(unsafe.Add(a, uint32(c+aI&B<<(uint(C)%32))+3072))
	aJ = dI ^ (eF + eG ^ eH + eI) ^ aH
	eJ = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aJ)>>(uint(y)%32))&n)+1024))
	eK = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aJ)>>(uint(z)%32))&n)))
	eL = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aJ)>>(uint(A)%32))&n)+2048))
	eM = *(*int32)(unsafe.Add(a, uint32(c+aJ&B<<(uint(C)%32))+3072))
	aK = dH ^ (eJ + eK ^ eL + eM) ^ aI
	eN = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(y)%32))&n)+1024))
	eO = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(z)%32))&n)))
	eP = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(A)%32))&n)+2048))
	eQ = *(*int32)(unsafe.Add(a, uint32(c+aK&B<<(uint(C)%32))+3072))
	aL = dG ^ (eN + eO ^ eP + eQ) ^ aJ
	eR = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aL)>>(uint(y)%32))&n)+1024))
	eS = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aL)>>(uint(z)%32))&n)))
	eT = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aL)>>(uint(A)%32))&n)+2048))
	eU = *(*int32)(unsafe.Add(a, uint32(c+aL&B<<(uint(C)%32))+3072))
	aM = dF ^ (eR + eS ^ eT + eU) ^ aK
	eV = *(*int32)(unsafe.Add(a, uint32(c+aM&B<<(uint(C)%32))+3072))
	eW = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aM)>>(uint(A)%32))&n)+2048))
	eX = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aM)>>(uint(y)%32))&n)+1024))
	eY = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(aM)>>(uint(z)%32))&n)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c8))) = e0 ^ aM
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = eZ ^ (eV + (eW ^ (eY + eX))) ^ aL
	ri = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = ri
	c9 = x + 8
	d = l0 + 200
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(b)))
	fg = *(*int32)(unsafe.Add(a, uint32(c9)))
	aN = ff ^ fg
	D = 14
	o = 1020
	fh = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(D)%32))&o)+1024))
	E = 22
	fi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(E)%32))&o)))
	F = 6
	fj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aN)>>(uint(F)%32))&o)+2048))
	G = 255
	H = 2
	fk = *(*int32)(unsafe.Add(a, uint32(d+aN&G<<(uint(H)%32))+3072))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aO = fh + fi ^ fj + fk ^ (fl ^ fm)
	fn = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(D)%32))&o)+1024))
	fo = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(E)%32))&o)))
	fp = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aO)>>(uint(F)%32))&o)+2048))
	fq = *(*int32)(unsafe.Add(a, uint32(d+aO&G<<(uint(H)%32))+3072))
	aP = fe ^ (fn + fo ^ fp + fq) ^ aN
	fr = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(D)%32))&o)+1024))
	fs = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(E)%32))&o)))
	ft = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aP)>>(uint(F)%32))&o)+2048))
	fu = *(*int32)(unsafe.Add(a, uint32(d+aP&G<<(uint(H)%32))+3072))
	aQ = fd ^ (fr + fs ^ ft + fu) ^ aO
	fv = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(D)%32))&o)+1024))
	fw = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(E)%32))&o)))
	fx = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aQ)>>(uint(F)%32))&o)+2048))
	fy = *(*int32)(unsafe.Add(a, uint32(d+aQ&G<<(uint(H)%32))+3072))
	aR = fc ^ (fv + fw ^ fx + fy) ^ aP
	fz = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(D)%32))&o)+1024))
	fA = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(E)%32))&o)))
	fB = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aR)>>(uint(F)%32))&o)+2048))
	fC = *(*int32)(unsafe.Add(a, uint32(d+aR&G<<(uint(H)%32))+3072))
	aS = fb ^ (fz + fA ^ fB + fC) ^ aQ
	fD = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(D)%32))&o)+1024))
	fE = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(E)%32))&o)))
	fF = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aS)>>(uint(F)%32))&o)+2048))
	fG = *(*int32)(unsafe.Add(a, uint32(d+aS&G<<(uint(H)%32))+3072))
	aT = fa ^ (fD + fE ^ fF + fG) ^ aR
	fH = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(D)%32))&o)+1024))
	fI = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(E)%32))&o)))
	fJ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aT)>>(uint(F)%32))&o)+2048))
	fK = *(*int32)(unsafe.Add(a, uint32(d+aT&G<<(uint(H)%32))+3072))
	aU = e9 ^ (fH + fI ^ fJ + fK) ^ aS
	fL = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(D)%32))&o)+1024))
	fM = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(E)%32))&o)))
	fN = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aU)>>(uint(F)%32))&o)+2048))
	fO = *(*int32)(unsafe.Add(a, uint32(d+aU&G<<(uint(H)%32))+3072))
	aV = e8 ^ (fL + fM ^ fN + fO) ^ aT
	fP = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(D)%32))&o)+1024))
	fQ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(E)%32))&o)))
	fR = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aV)>>(uint(F)%32))&o)+2048))
	fS = *(*int32)(unsafe.Add(a, uint32(d+aV&G<<(uint(H)%32))+3072))
	aW = e7 ^ (fP + fQ ^ fR + fS) ^ aU
	fT = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(D)%32))&o)+1024))
	fU = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(E)%32))&o)))
	fV = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aW)>>(uint(F)%32))&o)+2048))
	fW = *(*int32)(unsafe.Add(a, uint32(d+aW&G<<(uint(H)%32))+3072))
	aX = e6 ^ (fT + fU ^ fV + fW) ^ aV
	fX = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(D)%32))&o)+1024))
	fY = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(E)%32))&o)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aX)>>(uint(F)%32))&o)+2048))
	f0 = *(*int32)(unsafe.Add(a, uint32(d+aX&G<<(uint(H)%32))+3072))
	aY = e5 ^ (fX + fY ^ fZ + f0) ^ aW
	f1 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(D)%32))&o)+1024))
	f2 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(E)%32))&o)))
	f3 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aY)>>(uint(F)%32))&o)+2048))
	f4 = *(*int32)(unsafe.Add(a, uint32(d+aY&G<<(uint(H)%32))+3072))
	aZ = e4 ^ (f1 + f2 ^ f3 + f4) ^ aX
	f5 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(D)%32))&o)+1024))
	f6 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(E)%32))&o)))
	f7 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(aZ)>>(uint(F)%32))&o)+2048))
	f8 = *(*int32)(unsafe.Add(a, uint32(d+aZ&G<<(uint(H)%32))+3072))
	a0 = e3 ^ (f5 + f6 ^ f7 + f8) ^ aY
	f9 = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(D)%32))&o)+1024))
	ga = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(E)%32))&o)))
	gb = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a0)>>(uint(F)%32))&o)+2048))
	gc = *(*int32)(unsafe.Add(a, uint32(d+a0&G<<(uint(H)%32))+3072))
	a1 = e2 ^ (f9 + ga ^ gb + gc) ^ aZ
	gd = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(D)%32))&o)+1024))
	ge = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(E)%32))&o)))
	gf = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a1)>>(uint(F)%32))&o)+2048))
	gg = *(*int32)(unsafe.Add(a, uint32(d+a1&G<<(uint(H)%32))+3072))
	a2 = e1 ^ (gd + ge ^ gf + gg) ^ a0
	gh = *(*int32)(unsafe.Add(a, uint32(d+a2&G<<(uint(H)%32))+3072))
	gi = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(F)%32))&o)+2048))
	gj = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(D)%32))&o)+1024))
	gk = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(a2)>>(uint(E)%32))&o)))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c9))) = gm ^ a2
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = gl ^ (gh + (gi ^ (gk + gj))) ^ a1
	rj = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = rj
	da = x + 8
	e = l0 + 200
	gn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(b)))
	gD = *(*int32)(unsafe.Add(a, uint32(da)))
	a3 = gC ^ gD
	I = 14
	p = 1020
	gE = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(I)%32))&p)+1024))
	J = 22
	gF = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(J)%32))&p)))
	K = 6
	gG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a3)>>(uint(K)%32))&p)+2048))
	L = 255
	N = 2
	gH = *(*int32)(unsafe.Add(a, uint32(e+a3&L<<(uint(N)%32))+3072))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(da)+4))
	a4 = gE + gF ^ gG + gH ^ (gI ^ gJ)
	gK = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(I)%32))&p)+1024))
	gL = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(J)%32))&p)))
	gM = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a4)>>(uint(K)%32))&p)+2048))
	gN = *(*int32)(unsafe.Add(a, uint32(e+a4&L<<(uint(N)%32))+3072))
	a5 = gB ^ (gK + gL ^ gM + gN) ^ a3
	gO = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(I)%32))&p)+1024))
	gP = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(J)%32))&p)))
	gQ = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a5)>>(uint(K)%32))&p)+2048))
	gR = *(*int32)(unsafe.Add(a, uint32(e+a5&L<<(uint(N)%32))+3072))
	a6 = gA ^ (gO + gP ^ gQ + gR) ^ a4
	gS = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(I)%32))&p)+1024))
	gT = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(J)%32))&p)))
	gU = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a6)>>(uint(K)%32))&p)+2048))
	gV = *(*int32)(unsafe.Add(a, uint32(e+a6&L<<(uint(N)%32))+3072))
	a7 = gz ^ (gS + gT ^ gU + gV) ^ a5
	gW = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(I)%32))&p)+1024))
	gX = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(J)%32))&p)))
	gY = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a7)>>(uint(K)%32))&p)+2048))
	gZ = *(*int32)(unsafe.Add(a, uint32(e+a7&L<<(uint(N)%32))+3072))
	a8 = gy ^ (gW + gX ^ gY + gZ) ^ a6
	g0 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(I)%32))&p)+1024))
	g1 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(J)%32))&p)))
	g2 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a8)>>(uint(K)%32))&p)+2048))
	g3 = *(*int32)(unsafe.Add(a, uint32(e+a8&L<<(uint(N)%32))+3072))
	a9 = gx ^ (g0 + g1 ^ g2 + g3) ^ a7
	g4 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(I)%32))&p)+1024))
	g5 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(J)%32))&p)))
	g6 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(a9)>>(uint(K)%32))&p)+2048))
	g7 = *(*int32)(unsafe.Add(a, uint32(e+a9&L<<(uint(N)%32))+3072))
	ba = gw ^ (g4 + g5 ^ g6 + g7) ^ a8
	g8 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(I)%32))&p)+1024))
	g9 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(J)%32))&p)))
	ha = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ba)>>(uint(K)%32))&p)+2048))
	hb = *(*int32)(unsafe.Add(a, uint32(e+ba&L<<(uint(N)%32))+3072))
	bb = gv ^ (g8 + g9 ^ ha + hb) ^ a9
	hc = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(I)%32))&p)+1024))
	hd = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(J)%32))&p)))
	he = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bb)>>(uint(K)%32))&p)+2048))
	hf = *(*int32)(unsafe.Add(a, uint32(e+bb&L<<(uint(N)%32))+3072))
	bc = gu ^ (hc + hd ^ he + hf) ^ ba
	hg = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(I)%32))&p)+1024))
	hh = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(J)%32))&p)))
	hi = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bc)>>(uint(K)%32))&p)+2048))
	hj = *(*int32)(unsafe.Add(a, uint32(e+bc&L<<(uint(N)%32))+3072))
	bd = gt ^ (hg + hh ^ hi + hj) ^ bb
	hk = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(I)%32))&p)+1024))
	hl = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(J)%32))&p)))
	hm = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bd)>>(uint(K)%32))&p)+2048))
	hn = *(*int32)(unsafe.Add(a, uint32(e+bd&L<<(uint(N)%32))+3072))
	be = gs ^ (hk + hl ^ hm + hn) ^ bc
	ho = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(I)%32))&p)+1024))
	hp = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(J)%32))&p)))
	hq = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(be)>>(uint(K)%32))&p)+2048))
	hr = *(*int32)(unsafe.Add(a, uint32(e+be&L<<(uint(N)%32))+3072))
	bf = gr ^ (ho + hp ^ hq + hr) ^ bd
	hs = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(I)%32))&p)+1024))
	ht = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(J)%32))&p)))
	hu = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bf)>>(uint(K)%32))&p)+2048))
	hv = *(*int32)(unsafe.Add(a, uint32(e+bf&L<<(uint(N)%32))+3072))
	bg = gq ^ (hs + ht ^ hu + hv) ^ be
	hw = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(I)%32))&p)+1024))
	hx = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(J)%32))&p)))
	hy = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bg)>>(uint(K)%32))&p)+2048))
	hz = *(*int32)(unsafe.Add(a, uint32(e+bg&L<<(uint(N)%32))+3072))
	bh = gp ^ (hw + hx ^ hy + hz) ^ bf
	hA = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(I)%32))&p)+1024))
	hB = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(J)%32))&p)))
	hC = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bh)>>(uint(K)%32))&p)+2048))
	hD = *(*int32)(unsafe.Add(a, uint32(e+bh&L<<(uint(N)%32))+3072))
	bi = gn ^ (hA + hB ^ hC + hD) ^ bg
	hE = *(*int32)(unsafe.Add(a, uint32(e+bi&L<<(uint(N)%32))+3072))
	hF = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(K)%32))&p)+2048))
	hG = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(I)%32))&p)+1024))
	hH = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(bi)>>(uint(J)%32))&p)))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(da))) = hJ ^ bi
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = hI ^ (hE + (hF ^ (hH + hG))) ^ bh
	rk = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rk
	db = x + 8
	f = l0 + 200
	hK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	hZ = *(*int32)(unsafe.Add(a, uint32(db)))
	bj = hY ^ hZ
	O = 14
	q = 1020
	h0 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bj)>>(uint(O)%32))&q)+1024))
	P = 22
	h1 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bj)>>(uint(P)%32))&q)))
	Q = 6
	h2 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bj)>>(uint(Q)%32))&q)+2048))
	R = 255
	S = 2
	h3 = *(*int32)(unsafe.Add(a, uint32(f+bj&R<<(uint(S)%32))+3072))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	bk = h0 + h1 ^ h2 + h3 ^ (h4 ^ h5)
	h6 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bk)>>(uint(O)%32))&q)+1024))
	h7 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bk)>>(uint(P)%32))&q)))
	h8 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bk)>>(uint(Q)%32))&q)+2048))
	h9 = *(*int32)(unsafe.Add(a, uint32(f+bk&R<<(uint(S)%32))+3072))
	bl = hX ^ (h6 + h7 ^ h8 + h9) ^ bj
	ia = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bl)>>(uint(O)%32))&q)+1024))
	ib = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bl)>>(uint(P)%32))&q)))
	ic = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bl)>>(uint(Q)%32))&q)+2048))
	id = *(*int32)(unsafe.Add(a, uint32(f+bl&R<<(uint(S)%32))+3072))
	bm = hW ^ (ia + ib ^ ic + id) ^ bk
	ie = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bm)>>(uint(O)%32))&q)+1024))
	ig = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bm)>>(uint(P)%32))&q)))
	ih = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bm)>>(uint(Q)%32))&q)+2048))
	ii = *(*int32)(unsafe.Add(a, uint32(f+bm&R<<(uint(S)%32))+3072))
	bn = hV ^ (ie + ig ^ ih + ii) ^ bl
	ij = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bn)>>(uint(O)%32))&q)+1024))
	ik = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bn)>>(uint(P)%32))&q)))
	il = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bn)>>(uint(Q)%32))&q)+2048))
	im = *(*int32)(unsafe.Add(a, uint32(f+bn&R<<(uint(S)%32))+3072))
	bo = hU ^ (ij + ik ^ il + im) ^ bm
	in = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bo)>>(uint(O)%32))&q)+1024))
	io = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bo)>>(uint(P)%32))&q)))
	ip = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bo)>>(uint(Q)%32))&q)+2048))
	iq = *(*int32)(unsafe.Add(a, uint32(f+bo&R<<(uint(S)%32))+3072))
	bp = hT ^ (in + io ^ ip + iq) ^ bn
	ir = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bp)>>(uint(O)%32))&q)+1024))
	is = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bp)>>(uint(P)%32))&q)))
	it = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bp)>>(uint(Q)%32))&q)+2048))
	iu = *(*int32)(unsafe.Add(a, uint32(f+bp&R<<(uint(S)%32))+3072))
	bq = hS ^ (ir + is ^ it + iu) ^ bo
	iv = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bq)>>(uint(O)%32))&q)+1024))
	iw = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bq)>>(uint(P)%32))&q)))
	ix = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bq)>>(uint(Q)%32))&q)+2048))
	iy = *(*int32)(unsafe.Add(a, uint32(f+bq&R<<(uint(S)%32))+3072))
	br = hR ^ (iv + iw ^ ix + iy) ^ bp
	iz = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(br)>>(uint(O)%32))&q)+1024))
	iA = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(br)>>(uint(P)%32))&q)))
	iB = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(br)>>(uint(Q)%32))&q)+2048))
	iC = *(*int32)(unsafe.Add(a, uint32(f+br&R<<(uint(S)%32))+3072))
	bs = hQ ^ (iz + iA ^ iB + iC) ^ bq
	iD = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bs)>>(uint(O)%32))&q)+1024))
	iE = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bs)>>(uint(P)%32))&q)))
	iF = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bs)>>(uint(Q)%32))&q)+2048))
	iG = *(*int32)(unsafe.Add(a, uint32(f+bs&R<<(uint(S)%32))+3072))
	bt = hP ^ (iD + iE ^ iF + iG) ^ br
	iH = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bt)>>(uint(O)%32))&q)+1024))
	iI = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bt)>>(uint(P)%32))&q)))
	iJ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bt)>>(uint(Q)%32))&q)+2048))
	iK = *(*int32)(unsafe.Add(a, uint32(f+bt&R<<(uint(S)%32))+3072))
	bu = hO ^ (iH + iI ^ iJ + iK) ^ bs
	iL = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bu)>>(uint(O)%32))&q)+1024))
	iM = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bu)>>(uint(P)%32))&q)))
	iN = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bu)>>(uint(Q)%32))&q)+2048))
	iO = *(*int32)(unsafe.Add(a, uint32(f+bu&R<<(uint(S)%32))+3072))
	bv = hN ^ (iL + iM ^ iN + iO) ^ bt
	iP = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bv)>>(uint(O)%32))&q)+1024))
	iQ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bv)>>(uint(P)%32))&q)))
	iR = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bv)>>(uint(Q)%32))&q)+2048))
	iS = *(*int32)(unsafe.Add(a, uint32(f+bv&R<<(uint(S)%32))+3072))
	bw = hM ^ (iP + iQ ^ iR + iS) ^ bu
	iT = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bw)>>(uint(O)%32))&q)+1024))
	iU = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bw)>>(uint(P)%32))&q)))
	iV = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bw)>>(uint(Q)%32))&q)+2048))
	iW = *(*int32)(unsafe.Add(a, uint32(f+bw&R<<(uint(S)%32))+3072))
	bx = hL ^ (iT + iU ^ iV + iW) ^ bv
	iX = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bx)>>(uint(O)%32))&q)+1024))
	iY = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bx)>>(uint(P)%32))&q)))
	iZ = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(bx)>>(uint(Q)%32))&q)+2048))
	i0 = *(*int32)(unsafe.Add(a, uint32(f+bx&R<<(uint(S)%32))+3072))
	by = hK ^ (iX + iY ^ iZ + i0) ^ bw
	i1 = *(*int32)(unsafe.Add(a, uint32(f+by&R<<(uint(S)%32))+3072))
	i2 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(by)>>(uint(Q)%32))&q)+2048))
	i3 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(by)>>(uint(O)%32))&q)+1024))
	i4 = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(by)>>(uint(P)%32))&q)))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(db))) = i6 ^ by
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = i5 ^ (i1 + (i2 ^ (i4 + i3))) ^ bx
	rl = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rl
	dc = x + 8
	g = l0 + 200
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	je = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	jm = *(*int32)(unsafe.Add(a, uint32(dc)))
	bz = jl ^ jm
	T = 14
	r = 1020
	jn = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bz)>>(uint(T)%32))&r)+1024))
	U = 22
	jo = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bz)>>(uint(U)%32))&r)))
	V = 6
	jp = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bz)>>(uint(V)%32))&r)+2048))
	W = 255
	X = 2
	jq = *(*int32)(unsafe.Add(a, uint32(g+bz&W<<(uint(X)%32))+3072))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	js = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	bA = jn + jo ^ jp + jq ^ (jr ^ js)
	jt = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bA)>>(uint(T)%32))&r)+1024))
	ju = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bA)>>(uint(U)%32))&r)))
	jv = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bA)>>(uint(V)%32))&r)+2048))
	jw = *(*int32)(unsafe.Add(a, uint32(g+bA&W<<(uint(X)%32))+3072))
	bB = jk ^ (jt + ju ^ jv + jw) ^ bz
	jx = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bB)>>(uint(T)%32))&r)+1024))
	jy = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bB)>>(uint(U)%32))&r)))
	jz = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bB)>>(uint(V)%32))&r)+2048))
	jA = *(*int32)(unsafe.Add(a, uint32(g+bB&W<<(uint(X)%32))+3072))
	bC = jj ^ (jx + jy ^ jz + jA) ^ bA
	jB = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bC)>>(uint(T)%32))&r)+1024))
	jC = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bC)>>(uint(U)%32))&r)))
	jD = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bC)>>(uint(V)%32))&r)+2048))
	jE = *(*int32)(unsafe.Add(a, uint32(g+bC&W<<(uint(X)%32))+3072))
	bD = ji ^ (jB + jC ^ jD + jE) ^ bB
	jF = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bD)>>(uint(T)%32))&r)+1024))
	jG = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bD)>>(uint(U)%32))&r)))
	jH = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bD)>>(uint(V)%32))&r)+2048))
	jI = *(*int32)(unsafe.Add(a, uint32(g+bD&W<<(uint(X)%32))+3072))
	bE = jh ^ (jF + jG ^ jH + jI) ^ bC
	jJ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bE)>>(uint(T)%32))&r)+1024))
	jK = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bE)>>(uint(U)%32))&r)))
	jL = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bE)>>(uint(V)%32))&r)+2048))
	jM = *(*int32)(unsafe.Add(a, uint32(g+bE&W<<(uint(X)%32))+3072))
	bF = jg ^ (jJ + jK ^ jL + jM) ^ bD
	jN = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bF)>>(uint(T)%32))&r)+1024))
	jO = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bF)>>(uint(U)%32))&r)))
	jP = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bF)>>(uint(V)%32))&r)+2048))
	jQ = *(*int32)(unsafe.Add(a, uint32(g+bF&W<<(uint(X)%32))+3072))
	bG = jf ^ (jN + jO ^ jP + jQ) ^ bE
	jR = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bG)>>(uint(T)%32))&r)+1024))
	jS = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bG)>>(uint(U)%32))&r)))
	jT = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bG)>>(uint(V)%32))&r)+2048))
	jU = *(*int32)(unsafe.Add(a, uint32(g+bG&W<<(uint(X)%32))+3072))
	bH = je ^ (jR + jS ^ jT + jU) ^ bF
	jV = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bH)>>(uint(T)%32))&r)+1024))
	jW = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bH)>>(uint(U)%32))&r)))
	jX = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bH)>>(uint(V)%32))&r)+2048))
	jY = *(*int32)(unsafe.Add(a, uint32(g+bH&W<<(uint(X)%32))+3072))
	bI = jd ^ (jV + jW ^ jX + jY) ^ bG
	jZ = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bI)>>(uint(T)%32))&r)+1024))
	j0 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bI)>>(uint(U)%32))&r)))
	j1 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bI)>>(uint(V)%32))&r)+2048))
	j2 = *(*int32)(unsafe.Add(a, uint32(g+bI&W<<(uint(X)%32))+3072))
	bJ = jc ^ (jZ + j0 ^ j1 + j2) ^ bH
	j3 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bJ)>>(uint(T)%32))&r)+1024))
	j4 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bJ)>>(uint(U)%32))&r)))
	j5 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bJ)>>(uint(V)%32))&r)+2048))
	j6 = *(*int32)(unsafe.Add(a, uint32(g+bJ&W<<(uint(X)%32))+3072))
	bK = jb ^ (j3 + j4 ^ j5 + j6) ^ bI
	j7 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bK)>>(uint(T)%32))&r)+1024))
	j8 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bK)>>(uint(U)%32))&r)))
	j9 = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bK)>>(uint(V)%32))&r)+2048))
	ka = *(*int32)(unsafe.Add(a, uint32(g+bK&W<<(uint(X)%32))+3072))
	bL = ja ^ (j7 + j8 ^ j9 + ka) ^ bJ
	kb = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bL)>>(uint(T)%32))&r)+1024))
	kc = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bL)>>(uint(U)%32))&r)))
	kd = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bL)>>(uint(V)%32))&r)+2048))
	ke = *(*int32)(unsafe.Add(a, uint32(g+bL&W<<(uint(X)%32))+3072))
	bM = i9 ^ (kb + kc ^ kd + ke) ^ bK
	kf = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bM)>>(uint(T)%32))&r)+1024))
	kg = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bM)>>(uint(U)%32))&r)))
	kh = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bM)>>(uint(V)%32))&r)+2048))
	ki = *(*int32)(unsafe.Add(a, uint32(g+bM&W<<(uint(X)%32))+3072))
	bN = i8 ^ (kf + kg ^ kh + ki) ^ bL
	kj = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bN)>>(uint(T)%32))&r)+1024))
	kk = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bN)>>(uint(U)%32))&r)))
	kl = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bN)>>(uint(V)%32))&r)+2048))
	km = *(*int32)(unsafe.Add(a, uint32(g+bN&W<<(uint(X)%32))+3072))
	bO = i7 ^ (kj + kk ^ kl + km) ^ bM
	kn = *(*int32)(unsafe.Add(a, uint32(g+bO&W<<(uint(X)%32))+3072))
	ko = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bO)>>(uint(V)%32))&r)+2048))
	kp = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bO)>>(uint(T)%32))&r)+1024))
	kq = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(bO)>>(uint(U)%32))&r)))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ks ^ bO
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = kr ^ (kn + (ko ^ (kq + kp))) ^ bN
	rm = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = rm
	dd = x + 8
	h = l0 + 200
	kt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(b)))
	kI = *(*int32)(unsafe.Add(a, uint32(dd)))
	bP = kH ^ kI
	Y = 14
	s = 1020
	kJ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bP)>>(uint(Y)%32))&s)+1024))
	Z = 22
	kK = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bP)>>(uint(Z)%32))&s)))
	aa = 6
	kL = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bP)>>(uint(aa)%32))&s)+2048))
	ab = 255
	ac = 2
	kM = *(*int32)(unsafe.Add(a, uint32(h+bP&ab<<(uint(ac)%32))+3072))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	bQ = kJ + kK ^ kL + kM ^ (kN ^ kO)
	kP = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bQ)>>(uint(Y)%32))&s)+1024))
	kQ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bQ)>>(uint(Z)%32))&s)))
	kR = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bQ)>>(uint(aa)%32))&s)+2048))
	kS = *(*int32)(unsafe.Add(a, uint32(h+bQ&ab<<(uint(ac)%32))+3072))
	bR = kG ^ (kP + kQ ^ kR + kS) ^ bP
	kT = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bR)>>(uint(Y)%32))&s)+1024))
	kU = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bR)>>(uint(Z)%32))&s)))
	kV = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bR)>>(uint(aa)%32))&s)+2048))
	kW = *(*int32)(unsafe.Add(a, uint32(h+bR&ab<<(uint(ac)%32))+3072))
	bS = kF ^ (kT + kU ^ kV + kW) ^ bQ
	kX = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bS)>>(uint(Y)%32))&s)+1024))
	kY = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bS)>>(uint(Z)%32))&s)))
	kZ = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bS)>>(uint(aa)%32))&s)+2048))
	k0 = *(*int32)(unsafe.Add(a, uint32(h+bS&ab<<(uint(ac)%32))+3072))
	bT = kE ^ (kX + kY ^ kZ + k0) ^ bR
	k1 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bT)>>(uint(Y)%32))&s)+1024))
	k2 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bT)>>(uint(Z)%32))&s)))
	k3 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bT)>>(uint(aa)%32))&s)+2048))
	k4 = *(*int32)(unsafe.Add(a, uint32(h+bT&ab<<(uint(ac)%32))+3072))
	bU = kD ^ (k1 + k2 ^ k3 + k4) ^ bS
	k5 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bU)>>(uint(Y)%32))&s)+1024))
	k6 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bU)>>(uint(Z)%32))&s)))
	k7 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bU)>>(uint(aa)%32))&s)+2048))
	k8 = *(*int32)(unsafe.Add(a, uint32(h+bU&ab<<(uint(ac)%32))+3072))
	bV = kC ^ (k5 + k6 ^ k7 + k8) ^ bT
	k9 = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bV)>>(uint(Y)%32))&s)+1024))
	la = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bV)>>(uint(Z)%32))&s)))
	lb = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bV)>>(uint(aa)%32))&s)+2048))
	lc = *(*int32)(unsafe.Add(a, uint32(h+bV&ab<<(uint(ac)%32))+3072))
	bW = kB ^ (k9 + la ^ lb + lc) ^ bU
	ld = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bW)>>(uint(Y)%32))&s)+1024))
	le = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bW)>>(uint(Z)%32))&s)))
	lf = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bW)>>(uint(aa)%32))&s)+2048))
	lg = *(*int32)(unsafe.Add(a, uint32(h+bW&ab<<(uint(ac)%32))+3072))
	bX = kA ^ (ld + le ^ lf + lg) ^ bV
	lh = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bX)>>(uint(Y)%32))&s)+1024))
	li = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bX)>>(uint(Z)%32))&s)))
	lj = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bX)>>(uint(aa)%32))&s)+2048))
	lk = *(*int32)(unsafe.Add(a, uint32(h+bX&ab<<(uint(ac)%32))+3072))
	bY = kz ^ (lh + li ^ lj + lk) ^ bW
	ll = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bY)>>(uint(Y)%32))&s)+1024))
	lm = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bY)>>(uint(Z)%32))&s)))
	ln = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bY)>>(uint(aa)%32))&s)+2048))
	lo = *(*int32)(unsafe.Add(a, uint32(h+bY&ab<<(uint(ac)%32))+3072))
	bZ = ky ^ (ll + lm ^ ln + lo) ^ bX
	lp = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bZ)>>(uint(Y)%32))&s)+1024))
	lq = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bZ)>>(uint(Z)%32))&s)))
	lr = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(bZ)>>(uint(aa)%32))&s)+2048))
	ls = *(*int32)(unsafe.Add(a, uint32(h+bZ&ab<<(uint(ac)%32))+3072))
	b0 = kx ^ (lp + lq ^ lr + ls) ^ bY
	lt = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b0)>>(uint(Y)%32))&s)+1024))
	lu = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b0)>>(uint(Z)%32))&s)))
	lv = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b0)>>(uint(aa)%32))&s)+2048))
	lw = *(*int32)(unsafe.Add(a, uint32(h+b0&ab<<(uint(ac)%32))+3072))
	b1 = kw ^ (lt + lu ^ lv + lw) ^ bZ
	lx = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b1)>>(uint(Y)%32))&s)+1024))
	ly = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b1)>>(uint(Z)%32))&s)))
	lz = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b1)>>(uint(aa)%32))&s)+2048))
	lA = *(*int32)(unsafe.Add(a, uint32(h+b1&ab<<(uint(ac)%32))+3072))
	b2 = kv ^ (lx + ly ^ lz + lA) ^ b0
	lB = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b2)>>(uint(Y)%32))&s)+1024))
	lC = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b2)>>(uint(Z)%32))&s)))
	lD = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b2)>>(uint(aa)%32))&s)+2048))
	lE = *(*int32)(unsafe.Add(a, uint32(h+b2&ab<<(uint(ac)%32))+3072))
	b3 = ku ^ (lB + lC ^ lD + lE) ^ b1
	lF = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b3)>>(uint(Y)%32))&s)+1024))
	lG = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b3)>>(uint(Z)%32))&s)))
	lH = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b3)>>(uint(aa)%32))&s)+2048))
	lI = *(*int32)(unsafe.Add(a, uint32(h+b3&ab<<(uint(ac)%32))+3072))
	b4 = kt ^ (lF + lG ^ lH + lI) ^ b2
	lJ = *(*int32)(unsafe.Add(a, uint32(h+b4&ab<<(uint(ac)%32))+3072))
	lK = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b4)>>(uint(aa)%32))&s)+2048))
	lL = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b4)>>(uint(Y)%32))&s)+1024))
	lM = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(b4)>>(uint(Z)%32))&s)))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dd))) = lO ^ b4
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = lN ^ (lJ + (lK ^ (lM + lL))) ^ b3
	rn = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rn
	de = x + 8
	i = l0 + 200
	lP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)))
	l7 = *(*int32)(unsafe.Add(a, uint32(de)))
	b5 = l6 ^ l7
	ad = 14
	t = 1020
	l8 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b5)>>(uint(ad)%32))&t)+1024))
	ae = 22
	l9 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b5)>>(uint(ae)%32))&t)))
	af = 6
	ma = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b5)>>(uint(af)%32))&t)+2048))
	ag = 255
	ah = 2
	mb = *(*int32)(unsafe.Add(a, uint32(i+b5&ag<<(uint(ah)%32))+3072))
	mc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	md = *(*int32)(unsafe.Add(a, uint32(de)+4))
	b6 = l8 + l9 ^ ma + mb ^ (mc ^ md)
	me = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b6)>>(uint(ad)%32))&t)+1024))
	mf = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b6)>>(uint(ae)%32))&t)))
	mg = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b6)>>(uint(af)%32))&t)+2048))
	mh = *(*int32)(unsafe.Add(a, uint32(i+b6&ag<<(uint(ah)%32))+3072))
	b7 = l5 ^ (me + mf ^ mg + mh) ^ b5
	mi = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b7)>>(uint(ad)%32))&t)+1024))
	mj = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b7)>>(uint(ae)%32))&t)))
	mk = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b7)>>(uint(af)%32))&t)+2048))
	ml = *(*int32)(unsafe.Add(a, uint32(i+b7&ag<<(uint(ah)%32))+3072))
	b8 = l4 ^ (mi + mj ^ mk + ml) ^ b6
	mm = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b8)>>(uint(ad)%32))&t)+1024))
	mn = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b8)>>(uint(ae)%32))&t)))
	mo = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b8)>>(uint(af)%32))&t)+2048))
	mp = *(*int32)(unsafe.Add(a, uint32(i+b8&ag<<(uint(ah)%32))+3072))
	b9 = l3 ^ (mm + mn ^ mo + mp) ^ b7
	mq = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b9)>>(uint(ad)%32))&t)+1024))
	mr = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b9)>>(uint(ae)%32))&t)))
	ms = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(b9)>>(uint(af)%32))&t)+2048))
	mt = *(*int32)(unsafe.Add(a, uint32(i+b9&ag<<(uint(ah)%32))+3072))
	ca = lZ ^ (mq + mr ^ ms + mt) ^ b8
	mu = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ca)>>(uint(ad)%32))&t)+1024))
	mv = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ca)>>(uint(ae)%32))&t)))
	mw = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ca)>>(uint(af)%32))&t)+2048))
	mx = *(*int32)(unsafe.Add(a, uint32(i+ca&ag<<(uint(ah)%32))+3072))
	cb = lY ^ (mu + mv ^ mw + mx) ^ b9
	my = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cb)>>(uint(ad)%32))&t)+1024))
	mz = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cb)>>(uint(ae)%32))&t)))
	mA = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cb)>>(uint(af)%32))&t)+2048))
	mB = *(*int32)(unsafe.Add(a, uint32(i+cb&ag<<(uint(ah)%32))+3072))
	cc = lX ^ (my + mz ^ mA + mB) ^ ca
	mC = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cc)>>(uint(ad)%32))&t)+1024))
	mD = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cc)>>(uint(ae)%32))&t)))
	mE = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cc)>>(uint(af)%32))&t)+2048))
	mF = *(*int32)(unsafe.Add(a, uint32(i+cc&ag<<(uint(ah)%32))+3072))
	cd = lW ^ (mC + mD ^ mE + mF) ^ cb
	mG = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cd)>>(uint(ad)%32))&t)+1024))
	mH = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cd)>>(uint(ae)%32))&t)))
	mI = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cd)>>(uint(af)%32))&t)+2048))
	mJ = *(*int32)(unsafe.Add(a, uint32(i+cd&ag<<(uint(ah)%32))+3072))
	ce = lV ^ (mG + mH ^ mI + mJ) ^ cc
	mK = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ce)>>(uint(ad)%32))&t)+1024))
	mL = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ce)>>(uint(ae)%32))&t)))
	mM = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ce)>>(uint(af)%32))&t)+2048))
	mN = *(*int32)(unsafe.Add(a, uint32(i+ce&ag<<(uint(ah)%32))+3072))
	cf = lU ^ (mK + mL ^ mM + mN) ^ cd
	mO = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cf)>>(uint(ad)%32))&t)+1024))
	mP = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cf)>>(uint(ae)%32))&t)))
	mQ = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cf)>>(uint(af)%32))&t)+2048))
	mR = *(*int32)(unsafe.Add(a, uint32(i+cf&ag<<(uint(ah)%32))+3072))
	cg = lT ^ (mO + mP ^ mQ + mR) ^ ce
	mS = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cg)>>(uint(ad)%32))&t)+1024))
	mT = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cg)>>(uint(ae)%32))&t)))
	mU = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cg)>>(uint(af)%32))&t)+2048))
	mV = *(*int32)(unsafe.Add(a, uint32(i+cg&ag<<(uint(ah)%32))+3072))
	ch = lS ^ (mS + mT ^ mU + mV) ^ cf
	mW = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ch)>>(uint(ad)%32))&t)+1024))
	mX = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ch)>>(uint(ae)%32))&t)))
	mY = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ch)>>(uint(af)%32))&t)+2048))
	mZ = *(*int32)(unsafe.Add(a, uint32(i+ch&ag<<(uint(ah)%32))+3072))
	ci = lR ^ (mW + mX ^ mY + mZ) ^ cg
	m0 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ci)>>(uint(ad)%32))&t)+1024))
	m1 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ci)>>(uint(ae)%32))&t)))
	m2 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ci)>>(uint(af)%32))&t)+2048))
	m3 = *(*int32)(unsafe.Add(a, uint32(i+ci&ag<<(uint(ah)%32))+3072))
	cj = lQ ^ (m0 + m1 ^ m2 + m3) ^ ch
	m4 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cj)>>(uint(ad)%32))&t)+1024))
	m5 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cj)>>(uint(ae)%32))&t)))
	m6 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(cj)>>(uint(af)%32))&t)+2048))
	m7 = *(*int32)(unsafe.Add(a, uint32(i+cj&ag<<(uint(ah)%32))+3072))
	ck = lP ^ (m4 + m5 ^ m6 + m7) ^ ci
	m8 = *(*int32)(unsafe.Add(a, uint32(i+ck&ag<<(uint(ah)%32))+3072))
	m9 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ck)>>(uint(af)%32))&t)+2048))
	na = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ck)>>(uint(ad)%32))&t)+1024))
	nb = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(ck)>>(uint(ae)%32))&t)))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(de))) = nd ^ ck
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = nc ^ (m8 + (m9 ^ (nb + na))) ^ cj
	ro = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ro
	df = x + 8
	j = l0 + 200
	ne = *(*int32)(unsafe.Add(a, uint32(b)+60))
	nf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+52))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	no = *(*int32)(unsafe.Add(a, uint32(b)+20))
	np = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ns = *(*int32)(unsafe.Add(a, uint32(b)))
	nt = *(*int32)(unsafe.Add(a, uint32(df)))
	cl = ns ^ nt
	ai = 14
	u = 1020
	nu = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cl)>>(uint(ai)%32))&u)+1024))
	aj = 22
	nv = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cl)>>(uint(aj)%32))&u)))
	ak = 6
	nw = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cl)>>(uint(ak)%32))&u)+2048))
	al = 255
	am = 2
	nx = *(*int32)(unsafe.Add(a, uint32(j+cl&al<<(uint(am)%32))+3072))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(df)+4))
	cm = nu + nv ^ nw + nx ^ (ny ^ nz)
	nA = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cm)>>(uint(ai)%32))&u)+1024))
	nB = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cm)>>(uint(aj)%32))&u)))
	nC = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cm)>>(uint(ak)%32))&u)+2048))
	nD = *(*int32)(unsafe.Add(a, uint32(j+cm&al<<(uint(am)%32))+3072))
	cn = nr ^ (nA + nB ^ nC + nD) ^ cl
	nE = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cn)>>(uint(ai)%32))&u)+1024))
	nF = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cn)>>(uint(aj)%32))&u)))
	nG = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cn)>>(uint(ak)%32))&u)+2048))
	nH = *(*int32)(unsafe.Add(a, uint32(j+cn&al<<(uint(am)%32))+3072))
	co = nq ^ (nE + nF ^ nG + nH) ^ cm
	nI = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(co)>>(uint(ai)%32))&u)+1024))
	nJ = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(co)>>(uint(aj)%32))&u)))
	nK = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(co)>>(uint(ak)%32))&u)+2048))
	nL = *(*int32)(unsafe.Add(a, uint32(j+co&al<<(uint(am)%32))+3072))
	cp = np ^ (nI + nJ ^ nK + nL) ^ cn
	nM = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cp)>>(uint(ai)%32))&u)+1024))
	nN = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cp)>>(uint(aj)%32))&u)))
	nO = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cp)>>(uint(ak)%32))&u)+2048))
	nP = *(*int32)(unsafe.Add(a, uint32(j+cp&al<<(uint(am)%32))+3072))
	cq = no ^ (nM + nN ^ nO + nP) ^ co
	nQ = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cq)>>(uint(ai)%32))&u)+1024))
	nR = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cq)>>(uint(aj)%32))&u)))
	nS = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cq)>>(uint(ak)%32))&u)+2048))
	nT = *(*int32)(unsafe.Add(a, uint32(j+cq&al<<(uint(am)%32))+3072))
	cr = nn ^ (nQ + nR ^ nS + nT) ^ cp
	nU = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cr)>>(uint(ai)%32))&u)+1024))
	nV = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cr)>>(uint(aj)%32))&u)))
	nW = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cr)>>(uint(ak)%32))&u)+2048))
	nX = *(*int32)(unsafe.Add(a, uint32(j+cr&al<<(uint(am)%32))+3072))
	cs = nm ^ (nU + nV ^ nW + nX) ^ cq
	nY = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cs)>>(uint(ai)%32))&u)+1024))
	nZ = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cs)>>(uint(aj)%32))&u)))
	n0 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cs)>>(uint(ak)%32))&u)+2048))
	n1 = *(*int32)(unsafe.Add(a, uint32(j+cs&al<<(uint(am)%32))+3072))
	ct = nl ^ (nY + nZ ^ n0 + n1) ^ cr
	n2 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(ct)>>(uint(ai)%32))&u)+1024))
	n3 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(ct)>>(uint(aj)%32))&u)))
	n4 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(ct)>>(uint(ak)%32))&u)+2048))
	n5 = *(*int32)(unsafe.Add(a, uint32(j+ct&al<<(uint(am)%32))+3072))
	cu = nk ^ (n2 + n3 ^ n4 + n5) ^ cs
	n6 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cu)>>(uint(ai)%32))&u)+1024))
	n7 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cu)>>(uint(aj)%32))&u)))
	n8 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cu)>>(uint(ak)%32))&u)+2048))
	n9 = *(*int32)(unsafe.Add(a, uint32(j+cu&al<<(uint(am)%32))+3072))
	cv = nj ^ (n6 + n7 ^ n8 + n9) ^ ct
	oa = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cv)>>(uint(ai)%32))&u)+1024))
	ob = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cv)>>(uint(aj)%32))&u)))
	oc = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cv)>>(uint(ak)%32))&u)+2048))
	od = *(*int32)(unsafe.Add(a, uint32(j+cv&al<<(uint(am)%32))+3072))
	cw = ni ^ (oa + ob ^ oc + od) ^ cu
	oe = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cw)>>(uint(ai)%32))&u)+1024))
	of = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cw)>>(uint(aj)%32))&u)))
	og = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cw)>>(uint(ak)%32))&u)+2048))
	oh = *(*int32)(unsafe.Add(a, uint32(j+cw&al<<(uint(am)%32))+3072))
	cx = nh ^ (oe + of ^ og + oh) ^ cv
	oi = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cx)>>(uint(ai)%32))&u)+1024))
	oj = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cx)>>(uint(aj)%32))&u)))
	ok = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cx)>>(uint(ak)%32))&u)+2048))
	ol = *(*int32)(unsafe.Add(a, uint32(j+cx&al<<(uint(am)%32))+3072))
	cy = ng ^ (oi + oj ^ ok + ol) ^ cw
	om = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cy)>>(uint(ai)%32))&u)+1024))
	on = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cy)>>(uint(aj)%32))&u)))
	oo = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cy)>>(uint(ak)%32))&u)+2048))
	op = *(*int32)(unsafe.Add(a, uint32(j+cy&al<<(uint(am)%32))+3072))
	cz = nf ^ (om + on ^ oo + op) ^ cx
	oq = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cz)>>(uint(ai)%32))&u)+1024))
	or = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cz)>>(uint(aj)%32))&u)))
	os = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cz)>>(uint(ak)%32))&u)+2048))
	ot = *(*int32)(unsafe.Add(a, uint32(j+cz&al<<(uint(am)%32))+3072))
	cA = ne ^ (oq + or ^ os + ot) ^ cy
	ou = *(*int32)(unsafe.Add(a, uint32(j+cA&al<<(uint(am)%32))+3072))
	ov = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cA)>>(uint(ak)%32))&u)+2048))
	ow = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cA)>>(uint(ai)%32))&u)+1024))
	ox = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(cA)>>(uint(aj)%32))&u)))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(df))) = oz ^ cA
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = oy ^ (ou + (ov ^ (ox + ow))) ^ cz
	rp = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rp
	dg = x + 8
	k = l0 + 200
	oA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	oN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(b)))
	oP = *(*int32)(unsafe.Add(a, uint32(dg)))
	cB = oO ^ oP
	an = 14
	v = 1020
	oQ = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cB)>>(uint(an)%32))&v)+1024))
	ao = 22
	oR = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cB)>>(uint(ao)%32))&v)))
	ap = 6
	oS = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cB)>>(uint(ap)%32))&v)+2048))
	aq = 255
	ar = 2
	oT = *(*int32)(unsafe.Add(a, uint32(k+cB&aq<<(uint(ar)%32))+3072))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	cC = oQ + oR ^ oS + oT ^ (oU ^ oV)
	oW = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cC)>>(uint(an)%32))&v)+1024))
	oX = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cC)>>(uint(ao)%32))&v)))
	oY = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cC)>>(uint(ap)%32))&v)+2048))
	oZ = *(*int32)(unsafe.Add(a, uint32(k+cC&aq<<(uint(ar)%32))+3072))
	cD = oN ^ (oW + oX ^ oY + oZ) ^ cB
	o0 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cD)>>(uint(an)%32))&v)+1024))
	o1 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cD)>>(uint(ao)%32))&v)))
	o2 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cD)>>(uint(ap)%32))&v)+2048))
	o3 = *(*int32)(unsafe.Add(a, uint32(k+cD&aq<<(uint(ar)%32))+3072))
	cE = oM ^ (o0 + o1 ^ o2 + o3) ^ cC
	o4 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cE)>>(uint(an)%32))&v)+1024))
	o5 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cE)>>(uint(ao)%32))&v)))
	o6 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cE)>>(uint(ap)%32))&v)+2048))
	o7 = *(*int32)(unsafe.Add(a, uint32(k+cE&aq<<(uint(ar)%32))+3072))
	cF = oL ^ (o4 + o5 ^ o6 + o7) ^ cD
	o8 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cF)>>(uint(an)%32))&v)+1024))
	o9 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cF)>>(uint(ao)%32))&v)))
	pa = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cF)>>(uint(ap)%32))&v)+2048))
	pb = *(*int32)(unsafe.Add(a, uint32(k+cF&aq<<(uint(ar)%32))+3072))
	cG = oK ^ (o8 + o9 ^ pa + pb) ^ cE
	pc = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cG)>>(uint(an)%32))&v)+1024))
	pd = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cG)>>(uint(ao)%32))&v)))
	pe = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cG)>>(uint(ap)%32))&v)+2048))
	pf = *(*int32)(unsafe.Add(a, uint32(k+cG&aq<<(uint(ar)%32))+3072))
	cH = oJ ^ (pc + pd ^ pe + pf) ^ cF
	pg = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cH)>>(uint(an)%32))&v)+1024))
	ph = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cH)>>(uint(ao)%32))&v)))
	pi = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cH)>>(uint(ap)%32))&v)+2048))
	pj = *(*int32)(unsafe.Add(a, uint32(k+cH&aq<<(uint(ar)%32))+3072))
	cI = oI ^ (pg + ph ^ pi + pj) ^ cG
	pk = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cI)>>(uint(an)%32))&v)+1024))
	pl = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cI)>>(uint(ao)%32))&v)))
	pm = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cI)>>(uint(ap)%32))&v)+2048))
	pn = *(*int32)(unsafe.Add(a, uint32(k+cI&aq<<(uint(ar)%32))+3072))
	cJ = oH ^ (pk + pl ^ pm + pn) ^ cH
	po = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cJ)>>(uint(an)%32))&v)+1024))
	pp = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cJ)>>(uint(ao)%32))&v)))
	pq = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cJ)>>(uint(ap)%32))&v)+2048))
	pr = *(*int32)(unsafe.Add(a, uint32(k+cJ&aq<<(uint(ar)%32))+3072))
	cK = oG ^ (po + pp ^ pq + pr) ^ cI
	ps = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cK)>>(uint(an)%32))&v)+1024))
	pt = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cK)>>(uint(ao)%32))&v)))
	pu = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cK)>>(uint(ap)%32))&v)+2048))
	pv = *(*int32)(unsafe.Add(a, uint32(k+cK&aq<<(uint(ar)%32))+3072))
	cL = oF ^ (ps + pt ^ pu + pv) ^ cJ
	pw = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cL)>>(uint(an)%32))&v)+1024))
	px = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cL)>>(uint(ao)%32))&v)))
	py = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cL)>>(uint(ap)%32))&v)+2048))
	pz = *(*int32)(unsafe.Add(a, uint32(k+cL&aq<<(uint(ar)%32))+3072))
	cM = oE ^ (pw + px ^ py + pz) ^ cK
	pA = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cM)>>(uint(an)%32))&v)+1024))
	pB = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cM)>>(uint(ao)%32))&v)))
	pC = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cM)>>(uint(ap)%32))&v)+2048))
	pD = *(*int32)(unsafe.Add(a, uint32(k+cM&aq<<(uint(ar)%32))+3072))
	cN = oD ^ (pA + pB ^ pC + pD) ^ cL
	pE = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cN)>>(uint(an)%32))&v)+1024))
	pF = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cN)>>(uint(ao)%32))&v)))
	pG = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cN)>>(uint(ap)%32))&v)+2048))
	pH = *(*int32)(unsafe.Add(a, uint32(k+cN&aq<<(uint(ar)%32))+3072))
	cO = oC ^ (pE + pF ^ pG + pH) ^ cM
	pI = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cO)>>(uint(an)%32))&v)+1024))
	pJ = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cO)>>(uint(ao)%32))&v)))
	pK = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cO)>>(uint(ap)%32))&v)+2048))
	pL = *(*int32)(unsafe.Add(a, uint32(k+cO&aq<<(uint(ar)%32))+3072))
	cP = oB ^ (pI + pJ ^ pK + pL) ^ cN
	pM = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cP)>>(uint(an)%32))&v)+1024))
	pN = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cP)>>(uint(ao)%32))&v)))
	pO = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cP)>>(uint(ap)%32))&v)+2048))
	pP = *(*int32)(unsafe.Add(a, uint32(k+cP&aq<<(uint(ar)%32))+3072))
	cQ = oA ^ (pM + pN ^ pO + pP) ^ cO
	pQ = *(*int32)(unsafe.Add(a, uint32(k+cQ&aq<<(uint(ar)%32))+3072))
	pR = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cQ)>>(uint(ap)%32))&v)+2048))
	pS = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cQ)>>(uint(an)%32))&v)+1024))
	pT = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cQ)>>(uint(ao)%32))&v)))
	pU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dg))) = pV ^ cQ
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = pU ^ (pQ + (pR ^ (pT + pS))) ^ cP
	rq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rq
	dn = l0 + 204
	dx = -2
	for {
		dh = x + 8
		l = l0 + 200
		pW = *(*int32)(unsafe.Add(a, uint32(b)+60))
		pX = *(*int32)(unsafe.Add(a, uint32(b)+56))
		pY = *(*int32)(unsafe.Add(a, uint32(b)+52))
		pZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
		p0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
		p1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
		p2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
		p3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
		p4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		p5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
		p6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
		p7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
		p8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		p9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		qa = *(*int32)(unsafe.Add(a, uint32(b)))
		qb = *(*int32)(unsafe.Add(a, uint32(dh)))
		cR = qa ^ qb
		as = 14
		w = 1020
		qc = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cR)>>(uint(as)%32))&w)+1024))
		at = 22
		qd = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cR)>>(uint(at)%32))&w)))
		au = 6
		qe = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cR)>>(uint(au)%32))&w)+2048))
		av = 255
		aw = 2
		qf = *(*int32)(unsafe.Add(a, uint32(l+cR&av<<(uint(aw)%32))+3072))
		qg = *(*int32)(unsafe.Add(a, uint32(b)+4))
		qh = *(*int32)(unsafe.Add(a, uint32(dh)+4))
		cS = qc + qd ^ qe + qf ^ (qg ^ qh)
		qi = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cS)>>(uint(as)%32))&w)+1024))
		qj = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cS)>>(uint(at)%32))&w)))
		qk = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cS)>>(uint(au)%32))&w)+2048))
		ql = *(*int32)(unsafe.Add(a, uint32(l+cS&av<<(uint(aw)%32))+3072))
		cT = p9 ^ (qi + qj ^ qk + ql) ^ cR
		qm = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cT)>>(uint(as)%32))&w)+1024))
		qn = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cT)>>(uint(at)%32))&w)))
		qo = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cT)>>(uint(au)%32))&w)+2048))
		qp = *(*int32)(unsafe.Add(a, uint32(l+cT&av<<(uint(aw)%32))+3072))
		cU = p8 ^ (qm + qn ^ qo + qp) ^ cS
		qq = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cU)>>(uint(as)%32))&w)+1024))
		qr = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cU)>>(uint(at)%32))&w)))
		qs = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cU)>>(uint(au)%32))&w)+2048))
		qt = *(*int32)(unsafe.Add(a, uint32(l+cU&av<<(uint(aw)%32))+3072))
		cV = p7 ^ (qq + qr ^ qs + qt) ^ cT
		qu = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cV)>>(uint(as)%32))&w)+1024))
		qv = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cV)>>(uint(at)%32))&w)))
		qw = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cV)>>(uint(au)%32))&w)+2048))
		qx = *(*int32)(unsafe.Add(a, uint32(l+cV&av<<(uint(aw)%32))+3072))
		cW = p6 ^ (qu + qv ^ qw + qx) ^ cU
		qy = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cW)>>(uint(as)%32))&w)+1024))
		qz = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cW)>>(uint(at)%32))&w)))
		qA = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cW)>>(uint(au)%32))&w)+2048))
		qB = *(*int32)(unsafe.Add(a, uint32(l+cW&av<<(uint(aw)%32))+3072))
		cX = p5 ^ (qy + qz ^ qA + qB) ^ cV
		qC = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cX)>>(uint(as)%32))&w)+1024))
		qD = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cX)>>(uint(at)%32))&w)))
		qE = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cX)>>(uint(au)%32))&w)+2048))
		qF = *(*int32)(unsafe.Add(a, uint32(l+cX&av<<(uint(aw)%32))+3072))
		cY = p4 ^ (qC + qD ^ qE + qF) ^ cW
		qG = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cY)>>(uint(as)%32))&w)+1024))
		qH = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cY)>>(uint(at)%32))&w)))
		qI = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cY)>>(uint(au)%32))&w)+2048))
		qJ = *(*int32)(unsafe.Add(a, uint32(l+cY&av<<(uint(aw)%32))+3072))
		cZ = p3 ^ (qG + qH ^ qI + qJ) ^ cX
		qK = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cZ)>>(uint(as)%32))&w)+1024))
		qL = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cZ)>>(uint(at)%32))&w)))
		qM = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(cZ)>>(uint(au)%32))&w)+2048))
		qN = *(*int32)(unsafe.Add(a, uint32(l+cZ&av<<(uint(aw)%32))+3072))
		c0 = p2 ^ (qK + qL ^ qM + qN) ^ cY
		qO = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c0)>>(uint(as)%32))&w)+1024))
		qP = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c0)>>(uint(at)%32))&w)))
		qQ = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c0)>>(uint(au)%32))&w)+2048))
		qR = *(*int32)(unsafe.Add(a, uint32(l+c0&av<<(uint(aw)%32))+3072))
		c1 = p1 ^ (qO + qP ^ qQ + qR) ^ cZ
		qS = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c1)>>(uint(as)%32))&w)+1024))
		qT = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c1)>>(uint(at)%32))&w)))
		qU = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c1)>>(uint(au)%32))&w)+2048))
		qV = *(*int32)(unsafe.Add(a, uint32(l+c1&av<<(uint(aw)%32))+3072))
		c2 = p0 ^ (qS + qT ^ qU + qV) ^ c0
		qW = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c2)>>(uint(as)%32))&w)+1024))
		qX = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c2)>>(uint(at)%32))&w)))
		qY = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c2)>>(uint(au)%32))&w)+2048))
		qZ = *(*int32)(unsafe.Add(a, uint32(l+c2&av<<(uint(aw)%32))+3072))
		c3 = pZ ^ (qW + qX ^ qY + qZ) ^ c1
		q0 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c3)>>(uint(as)%32))&w)+1024))
		q1 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c3)>>(uint(at)%32))&w)))
		q2 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c3)>>(uint(au)%32))&w)+2048))
		q3 = *(*int32)(unsafe.Add(a, uint32(l+c3&av<<(uint(aw)%32))+3072))
		c4 = pY ^ (q0 + q1 ^ q2 + q3) ^ c2
		q4 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c4)>>(uint(as)%32))&w)+1024))
		q5 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c4)>>(uint(at)%32))&w)))
		q6 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c4)>>(uint(au)%32))&w)+2048))
		q7 = *(*int32)(unsafe.Add(a, uint32(l+c4&av<<(uint(aw)%32))+3072))
		c5 = pX ^ (q4 + q5 ^ q6 + q7) ^ c3
		q8 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c5)>>(uint(as)%32))&w)+1024))
		q9 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c5)>>(uint(at)%32))&w)))
		ra = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c5)>>(uint(au)%32))&w)+2048))
		rb = *(*int32)(unsafe.Add(a, uint32(l+c5&av<<(uint(aw)%32))+3072))
		c6 = pW ^ (q8 + q9 ^ ra + rb) ^ c4
		rc = *(*int32)(unsafe.Add(a, uint32(l+c6&av<<(uint(aw)%32))+3072))
		rd = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c6)>>(uint(au)%32))&w)+2048))
		re = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c6)>>(uint(as)%32))&w)+1024))
		rf = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(c6)>>(uint(at)%32))&w)))
		rg = *(*int32)(unsafe.Add(a, uint32(b)+64))
		rh = *(*int32)(unsafe.Add(a, uint32(b)+68))
		*(*int32)(unsafe.Add(a, uint32(dh))) = rh ^ c6
		*(*int32)(unsafe.Add(a, uint32(dh)+4)) = rg ^ (rc + (rd ^ (rf + re))) ^ c5
		rr = *(*int64)(unsafe.Add(a, uint32(x)+8))
		*(*int64)(unsafe.Add(a, uint32(dn-4))) = rr
		dy = dx + 2
		if uint32(dy) < 1022 {
			dn = dn + 8
			dx = dy
			continue
		}
		break
		break
	}
	m.G0 = x + 16
	return 1
}
func Fn19762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dK, b, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, t, u, aU, aV, aW, e, v, aX, aY, aZ, a0, a1, w, a2, a3 int32
	var x, dL, a4, dM, a5, a6, y, a7, a8, z, a9, ba, bb, A, bc, bd int32
	var B, be, bf, C, bg, bh, f, bi, bj, bk, D, bl, bm, E, dN, bn int32
	var dO, bo, bp, F, bq, br, G, bs, bt, bu, H, bv, bw, I, bx, by int32
	var J, bz, bA, g, bB, bC, bD, K, bE, bF, L, dP, bG, dQ, bH, bI int32
	var N, bJ, bK, O, bL, bM, bN, P, bO, bP, Q, bQ, bR, R, bS, bT int32
	var h, bU, bV, bW, S, bX, bY, T, dR, bZ, dS, b0, b1, U, b2, b3 int32
	var V, b4, b5, b6, W, b7, b8, X, b9, ca, Y, cb, cc, i, cd, ce int32
	var cf, Z, cg, ch, aa, dT, ci, dU, cj, ck, ab, cl, cm, ac, cn, co int32
	var cp, ad, cq, cr, ae, cs, ct, af, cu, cv, j, cw, cx, cy, ag, cz int32
	var cA, ah, dV, cB, dW, cC, cD, ai, cE, cF, aj, cG, cH, cI, ak, cJ int32
	var cK, al, cL, cM, am, cN, cO, k, cP, cQ, cR, an, cS, cT, ao, dX int32
	var cU, dY, cV, cW, ap, cX, cY, aq, cZ, c0, c1, ar, c2, c3, as, c4 int32
	var c5, at, c6, c7, l, c8, c9, da, au, db, dc, av, dZ, dd, d0, de int32
	var df, aw, dg, dh, ax, di, dj, dk, ay, dl, dm, az, dn, do, aA, dp int32
	var dq, n, dr, ds, dt, aB, du, dv, dw, d1, d2, dx, dy, aC, dz, dA int32
	var dB, dC, dD, o, dE, dF, p, q, c, d, aD, d3, d4, d5, r, aE int32
	var dG, dH, d6, dI, d7, dJ, d8, d9, ea, eb, s int32
	dK = m.G0
	b = dK - 16
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aF < 0 {
		s = -1
	} else {
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aG)
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aH)
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aI)
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aJ)
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aK)
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aL)
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aM)
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aN)
		aO = 16
		aP = 24
		aQ = 8
		aR = aG | (aI<<(uint(aO)%32) | aJ<<(uint(aP)%32) | aH<<(uint(aQ)%32))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
		aS = aK | (aM<<(uint(aO)%32) | aN<<(uint(aP)%32) | aL<<(uint(aQ)%32))
		*(*int32)(unsafe.Add(a, uint32(b))) = aS
		aT = aF & 7
		if l2 == 0 {
			s = aT
		} else {
			t = l0
			u = l1
			aU = l2
			aV = aR
			aW = aS
			e = aT
			v = 0
			for {
				if e == 0 {
					aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
					aY = 16
					aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
					a0 = *(*int32)(unsafe.Add(a, uint32(b)))
					a1 = int32(uint32(a0) >> (uint(aY) % 32))
					w = aZ * a1
					if w != 0 {
						a2 = 16
						a3 = w&65535 - int32(uint32(w)>>(uint(a2)%32))
						x = a3 - int32(uint32(a3)>>(uint(a2)%32))
					} else {
						x = 1 - (a1 + aZ)
					}
					dL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
					a4 = dL + int32(uint32(aX)>>(uint(aY)%32))
					dM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
					a5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
					a6 = aX & 65535
					y = a5 * a6
					if y != 0 {
						a7 = 16
						a8 = y&65535 - int32(uint32(y)>>(uint(a7)%32))
						z = a8 - int32(uint32(a8)>>(uint(a7)%32))
					} else {
						z = 1 - (a5 + a6)
					}
					a9 = dM + a0
					ba = *(*int32)(unsafe.Add(a, uint32(l3)+16))
					bb = (x ^ a4) & 65535
					A = ba * bb
					if A != 0 {
						bc = 16
						bd = A&65535 - int32(uint32(A)>>(uint(bc)%32))
						B = bd - int32(uint32(bd)>>(uint(bc)%32))
					} else {
						B = 1 - (ba + bb)
					}
					be = (z ^ a9 + B) & 65535
					bf = *(*int32)(unsafe.Add(a, uint32(l3)+20))
					C = be * bf
					if C != 0 {
						bg = 16
						bh = C&65535 - int32(uint32(C)>>(uint(bg)%32))
						f = bh - int32(uint32(bh)>>(uint(bg)%32))
					} else {
						f = 1 - (be + bf)
					}
					bi = f + B
					bj = (f ^ x) & 65535
					bk = *(*int32)(unsafe.Add(a, uint32(l3)+24))
					D = bj * bk
					if D != 0 {
						bl = 16
						bm = D&65535 - int32(uint32(D)>>(uint(bl)%32))
						E = bm - int32(uint32(bm)>>(uint(bl)%32))
					} else {
						E = 1 - (bj + bk)
					}
					dN = *(*int32)(unsafe.Add(a, uint32(l3)+32))
					bn = dN + (bi ^ a9)
					dO = *(*int32)(unsafe.Add(a, uint32(l3)+28))
					bo = *(*int32)(unsafe.Add(a, uint32(l3)+36))
					bp = (bi ^ z) & 65535
					F = bo * bp
					if F != 0 {
						bq = 16
						br = F&65535 - int32(uint32(F)>>(uint(bq)%32))
						G = br - int32(uint32(br)>>(uint(bq)%32))
					} else {
						G = 1 - (bo + bp)
					}
					bs = f ^ a4 + dO
					bt = *(*int32)(unsafe.Add(a, uint32(l3)+40))
					bu = (E ^ bn) & 65535
					H = bt * bu
					if H != 0 {
						bv = 16
						bw = H&65535 - int32(uint32(H)>>(uint(bv)%32))
						I = bw - int32(uint32(bw)>>(uint(bv)%32))
					} else {
						I = 1 - (bt + bu)
					}
					bx = (G ^ bs + I) & 65535
					by = *(*int32)(unsafe.Add(a, uint32(l3)+44))
					J = bx * by
					if J != 0 {
						bz = 16
						bA = J&65535 - int32(uint32(J)>>(uint(bz)%32))
						g = bA - int32(uint32(bA)>>(uint(bz)%32))
					} else {
						g = 1 - (bx + by)
					}
					bB = g + I
					bC = (g ^ E) & 65535
					bD = *(*int32)(unsafe.Add(a, uint32(l3)+48))
					K = bC * bD
					if K != 0 {
						bE = 16
						bF = K&65535 - int32(uint32(K)>>(uint(bE)%32))
						L = bF - int32(uint32(bF)>>(uint(bE)%32))
					} else {
						L = 1 - (bC + bD)
					}
					dP = *(*int32)(unsafe.Add(a, uint32(l3)+56))
					bG = dP + (bB ^ bs)
					dQ = *(*int32)(unsafe.Add(a, uint32(l3)+52))
					bH = *(*int32)(unsafe.Add(a, uint32(l3)+60))
					bI = (bB ^ G) & 65535
					N = bH * bI
					if N != 0 {
						bJ = 16
						bK = N&65535 - int32(uint32(N)>>(uint(bJ)%32))
						O = bK - int32(uint32(bK)>>(uint(bJ)%32))
					} else {
						O = 1 - (bH + bI)
					}
					bL = g ^ bn + dQ
					bM = *(*int32)(unsafe.Add(a, uint32(l3)+64))
					bN = (L ^ bG) & 65535
					P = bM * bN
					if P != 0 {
						bO = 16
						bP = P&65535 - int32(uint32(P)>>(uint(bO)%32))
						Q = bP - int32(uint32(bP)>>(uint(bO)%32))
					} else {
						Q = 1 - (bM + bN)
					}
					bQ = (O ^ bL + Q) & 65535
					bR = *(*int32)(unsafe.Add(a, uint32(l3)+68))
					R = bQ * bR
					if R != 0 {
						bS = 16
						bT = R&65535 - int32(uint32(R)>>(uint(bS)%32))
						h = bT - int32(uint32(bT)>>(uint(bS)%32))
					} else {
						h = 1 - (bQ + bR)
					}
					bU = h + Q
					bV = (h ^ L) & 65535
					bW = *(*int32)(unsafe.Add(a, uint32(l3)+72))
					S = bV * bW
					if S != 0 {
						bX = 16
						bY = S&65535 - int32(uint32(S)>>(uint(bX)%32))
						T = bY - int32(uint32(bY)>>(uint(bX)%32))
					} else {
						T = 1 - (bV + bW)
					}
					dR = *(*int32)(unsafe.Add(a, uint32(l3)+80))
					bZ = dR + (bU ^ bL)
					dS = *(*int32)(unsafe.Add(a, uint32(l3)+76))
					b0 = *(*int32)(unsafe.Add(a, uint32(l3)+84))
					b1 = (bU ^ O) & 65535
					U = b0 * b1
					if U != 0 {
						b2 = 16
						b3 = U&65535 - int32(uint32(U)>>(uint(b2)%32))
						V = b3 - int32(uint32(b3)>>(uint(b2)%32))
					} else {
						V = 1 - (b0 + b1)
					}
					b4 = h ^ bG + dS
					b5 = *(*int32)(unsafe.Add(a, uint32(l3)+88))
					b6 = (T ^ bZ) & 65535
					W = b5 * b6
					if W != 0 {
						b7 = 16
						b8 = W&65535 - int32(uint32(W)>>(uint(b7)%32))
						X = b8 - int32(uint32(b8)>>(uint(b7)%32))
					} else {
						X = 1 - (b5 + b6)
					}
					b9 = (V ^ b4 + X) & 65535
					ca = *(*int32)(unsafe.Add(a, uint32(l3)+92))
					Y = b9 * ca
					if Y != 0 {
						cb = 16
						cc = Y&65535 - int32(uint32(Y)>>(uint(cb)%32))
						i = cc - int32(uint32(cc)>>(uint(cb)%32))
					} else {
						i = 1 - (b9 + ca)
					}
					cd = i + X
					ce = (i ^ T) & 65535
					cf = *(*int32)(unsafe.Add(a, uint32(l3)+96))
					Z = ce * cf
					if Z != 0 {
						cg = 16
						ch = Z&65535 - int32(uint32(Z)>>(uint(cg)%32))
						aa = ch - int32(uint32(ch)>>(uint(cg)%32))
					} else {
						aa = 1 - (ce + cf)
					}
					dT = *(*int32)(unsafe.Add(a, uint32(l3)+104))
					ci = dT + (cd ^ b4)
					dU = *(*int32)(unsafe.Add(a, uint32(l3)+100))
					cj = *(*int32)(unsafe.Add(a, uint32(l3)+108))
					ck = (cd ^ V) & 65535
					ab = cj * ck
					if ab != 0 {
						cl = 16
						cm = ab&65535 - int32(uint32(ab)>>(uint(cl)%32))
						ac = cm - int32(uint32(cm)>>(uint(cl)%32))
					} else {
						ac = 1 - (cj + ck)
					}
					cn = i ^ bZ + dU
					co = *(*int32)(unsafe.Add(a, uint32(l3)+112))
					cp = (aa ^ ci) & 65535
					ad = co * cp
					if ad != 0 {
						cq = 16
						cr = ad&65535 - int32(uint32(ad)>>(uint(cq)%32))
						ae = cr - int32(uint32(cr)>>(uint(cq)%32))
					} else {
						ae = 1 - (co + cp)
					}
					cs = (ac ^ cn + ae) & 65535
					ct = *(*int32)(unsafe.Add(a, uint32(l3)+116))
					af = cs * ct
					if af != 0 {
						cu = 16
						cv = af&65535 - int32(uint32(af)>>(uint(cu)%32))
						j = cv - int32(uint32(cv)>>(uint(cu)%32))
					} else {
						j = 1 - (cs + ct)
					}
					cw = j + ae
					cx = (j ^ aa) & 65535
					cy = *(*int32)(unsafe.Add(a, uint32(l3)+120))
					ag = cx * cy
					if ag != 0 {
						cz = 16
						cA = ag&65535 - int32(uint32(ag)>>(uint(cz)%32))
						ah = cA - int32(uint32(cA)>>(uint(cz)%32))
					} else {
						ah = 1 - (cx + cy)
					}
					dV = *(*int32)(unsafe.Add(a, uint32(l3)+128))
					cB = dV + (cw ^ cn)
					dW = *(*int32)(unsafe.Add(a, uint32(l3)+124))
					cC = *(*int32)(unsafe.Add(a, uint32(l3)+132))
					cD = (cw ^ ac) & 65535
					ai = cC * cD
					if ai != 0 {
						cE = 16
						cF = ai&65535 - int32(uint32(ai)>>(uint(cE)%32))
						aj = cF - int32(uint32(cF)>>(uint(cE)%32))
					} else {
						aj = 1 - (cC + cD)
					}
					cG = j ^ ci + dW
					cH = *(*int32)(unsafe.Add(a, uint32(l3)+136))
					cI = (ah ^ cB) & 65535
					ak = cH * cI
					if ak != 0 {
						cJ = 16
						cK = ak&65535 - int32(uint32(ak)>>(uint(cJ)%32))
						al = cK - int32(uint32(cK)>>(uint(cJ)%32))
					} else {
						al = 1 - (cH + cI)
					}
					cL = (aj ^ cG + al) & 65535
					cM = *(*int32)(unsafe.Add(a, uint32(l3)+140))
					am = cL * cM
					if am != 0 {
						cN = 16
						cO = am&65535 - int32(uint32(am)>>(uint(cN)%32))
						k = cO - int32(uint32(cO)>>(uint(cN)%32))
					} else {
						k = 1 - (cL + cM)
					}
					cP = k + al
					cQ = (k ^ ah) & 65535
					cR = *(*int32)(unsafe.Add(a, uint32(l3)+144))
					an = cQ * cR
					if an != 0 {
						cS = 16
						cT = an&65535 - int32(uint32(an)>>(uint(cS)%32))
						ao = cT - int32(uint32(cT)>>(uint(cS)%32))
					} else {
						ao = 1 - (cQ + cR)
					}
					dX = *(*int32)(unsafe.Add(a, uint32(l3)+152))
					cU = dX + (cP ^ cG)
					dY = *(*int32)(unsafe.Add(a, uint32(l3)+148))
					cV = *(*int32)(unsafe.Add(a, uint32(l3)+156))
					cW = (cP ^ aj) & 65535
					ap = cV * cW
					if ap != 0 {
						cX = 16
						cY = ap&65535 - int32(uint32(ap)>>(uint(cX)%32))
						aq = cY - int32(uint32(cY)>>(uint(cX)%32))
					} else {
						aq = 1 - (cV + cW)
					}
					cZ = k ^ cB + dY
					c0 = *(*int32)(unsafe.Add(a, uint32(l3)+160))
					c1 = (ao ^ cU) & 65535
					ar = c0 * c1
					if ar != 0 {
						c2 = 16
						c3 = ar&65535 - int32(uint32(ar)>>(uint(c2)%32))
						as = c3 - int32(uint32(c3)>>(uint(c2)%32))
					} else {
						as = 1 - (c0 + c1)
					}
					c4 = (aq ^ cZ + as) & 65535
					c5 = *(*int32)(unsafe.Add(a, uint32(l3)+164))
					at = c4 * c5
					if at != 0 {
						c6 = 16
						c7 = at&65535 - int32(uint32(at)>>(uint(c6)%32))
						l = c7 - int32(uint32(c7)>>(uint(c6)%32))
					} else {
						l = 1 - (c4 + c5)
					}
					c8 = l + as
					c9 = (l ^ ao) & 65535
					da = *(*int32)(unsafe.Add(a, uint32(l3)+168))
					au = c9 * da
					if au != 0 {
						db = 16
						dc = au&65535 - int32(uint32(au)>>(uint(db)%32))
						av = dc - int32(uint32(dc)>>(uint(db)%32))
					} else {
						av = 1 - (c9 + da)
					}
					dZ = *(*int32)(unsafe.Add(a, uint32(l3)+176))
					dd = dZ + (c8 ^ cZ)
					d0 = *(*int32)(unsafe.Add(a, uint32(l3)+172))
					de = *(*int32)(unsafe.Add(a, uint32(l3)+180))
					df = (c8 ^ aq) & 65535
					aw = de * df
					if aw != 0 {
						dg = 16
						dh = aw&65535 - int32(uint32(aw)>>(uint(dg)%32))
						ax = dh - int32(uint32(dh)>>(uint(dg)%32))
					} else {
						ax = 1 - (de + df)
					}
					di = l ^ cU + d0
					dj = *(*int32)(unsafe.Add(a, uint32(l3)+184))
					dk = (av ^ dd) & 65535
					ay = dj * dk
					if ay != 0 {
						dl = 16
						dm = ay&65535 - int32(uint32(ay)>>(uint(dl)%32))
						az = dm - int32(uint32(dm)>>(uint(dl)%32))
					} else {
						az = 1 - (dj + dk)
					}
					dn = (ax ^ di + az) & 65535
					do = *(*int32)(unsafe.Add(a, uint32(l3)+188))
					aA = dn * do
					if aA != 0 {
						dp = 16
						dq = aA&65535 - int32(uint32(aA)>>(uint(dp)%32))
						n = dq - int32(uint32(dq)>>(uint(dp)%32))
					} else {
						n = 1 - (dn + do)
					}
					dr = n + az
					ds = (n ^ av) & 65535
					dt = *(*int32)(unsafe.Add(a, uint32(l3)+192))
					aB = ds * dt
					if aB != 0 {
						du = 16
						dv = aB&65535 - int32(uint32(aB)>>(uint(du)%32))
						dw = dv - int32(uint32(dv)>>(uint(du)%32))
					} else {
						dw = 1 - (ds + dt)
					}
					d1 = *(*int32)(unsafe.Add(a, uint32(l3)+200))
					d2 = *(*int32)(unsafe.Add(a, uint32(l3)+196))
					dx = *(*int32)(unsafe.Add(a, uint32(l3)+204))
					dy = (dr ^ ax) & 65535
					aC = dx * dy
					if aC != 0 {
						dz = 16
						dA = aC&65535 - int32(uint32(aC)>>(uint(dz)%32))
						dB = dA - int32(uint32(dA)>>(uint(dz)%32))
					} else {
						dB = 1 - (dy + dx)
					}
					dC = 65535
					dD = 16
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB&dC | (d1+(n^dd))<<(uint(dD)%32)
					*(*int32)(unsafe.Add(a, uint32(b))) = (d2+(dr^di))&dC | dw<<(uint(dD)%32)
					o = *(*int32)(unsafe.Add(a, uint32(b)))
					dE = 16
					dF = -16711936
					p = 8
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32((o^base.I32_rotr(o, dE))&dF)>>(uint(p)%32)) ^ base.I32_rotr(o, p)
					q = *(*int32)(unsafe.Add(a, uint32(b)+4))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((q^base.I32_rotr(q, dE))&dF)>>(uint(p)%32)) ^ base.I32_rotr(q, p)
					c = q
					d = o
					aD = v + 1
				} else {
					c = aV
					d = aW
					aD = v
				}
				d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+e))))
				d4 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
				d5 = d3 ^ d4
				*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(d5)
				r = 1
				aE = (e + r) & 7
				dG = aU - r
				if dG != 0 {
					t = t + r
					u = u + r
					aU = dG
					aV = c
					aW = d
					e = aE
					v = aD
					continue
				}
				break
				break
			}
			if aD == 0 {
				s = aE
			} else {
				*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(c)
				*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(d)
				dH = 8
				d6 = int32(uint32(c) >> (uint(dH) % 32))
				*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(d6)
				dI = 16
				d7 = int32(uint32(c) >> (uint(dI) % 32))
				*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(d7)
				dJ = 24
				d8 = int32(uint32(c) >> (uint(dJ) % 32))
				*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(d8)
				d9 = int32(uint32(d) >> (uint(dH) % 32))
				*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(d9)
				ea = int32(uint32(d) >> (uint(dI) % 32))
				*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(ea)
				eb = int32(uint32(d) >> (uint(dJ) % 32))
				*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(eb)
				s = aE
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	m.G0 = b + 16
	return
}
func Fn19763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, bl, q, b, bm, bn, bo, g, ah, bp, bq, ai, br, aj, bs, ak int32
	var bt, al, bu, am, bv, an, bw, ao, bx, ap, by, aq, bz, ar, bA, as int32
	var bB, at, bC, au, bD, av, r, y, z, A, B, C, D, E, d, j int32
	var k, l, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, e, c, bE int32
	var aH, bF, bG, aI, bH, aJ, bI, aK, bJ, aL, bK, aM, bL, aN, bM, aO int32
	var bN, aP, bO, aQ, bP, aR, bQ, aS, bR, aT, bS, aU, bT, aV, s, F int32
	var G, H, I, J, K, L, f, n, o, p, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, h, i, N, a7, O, a8, t, P, Q, R, S int32
	var T, a9, U, ba, V, bb, bU, u, bc, W, v, bV, bd, bW, X, be int32
	var w, Y, Z, aa, ab, ac, bf, ad, bg, ae, bh, bX, x, bi, af, bY int32
	var bZ, bj, b0 int32
	var b1, bk, b2 int64
	ag = 0
	bl = m.G0
	q = bl - 224
	m.G0 = q
	b = l0 + 128
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bm&2 == ag {
		goto c
	}
d:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = 8
	ah = bo << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah | bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ai = bq << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aj = ai | br
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = bs << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	al = ak | bt
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	am = bu << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	an = am | bv
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	ao = bw << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ap = ao | bx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aq = by << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	ar = aq | bz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	as = bA << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	at = as | bB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	au = bC << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	av = au | bD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	r = -160
	y = al
	z = an
	A = aj
	B = ap
	C = ar
	D = at
	E = av
e:
	d = b + r
	j = 9
	k = 7
	l = 65535
	aw = (D<<(uint(j)%32) | int32(uint32(E)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+212))) = aw
	ax = (C<<(uint(j)%32) | int32(uint32(D)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+208))) = ax
	ay = (B<<(uint(j)%32) | int32(uint32(C)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+204))) = ay
	az = (z<<(uint(j)%32) | int32(uint32(B)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+200))) = az
	aA = (y<<(uint(j)%32) | int32(uint32(z)>>(uint(k)%32))) & l
	*(*int32)(unsafe.Add(a, uint32(d+196))) = aA
	*(*int32)(unsafe.Add(a, uint32(d+192))) = (A<<(uint(j)%32) | int32(uint32(y)>>(uint(k)%32))) & l
	if r != 0 {
		goto f
	}
g:
	m.G0 = q + 224
	return 1
h:
	e = 8
	c = q + e
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aH = bE << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH | bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aI = bG << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aJ = aI | bH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aK = bI << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	aL = aK | bJ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aM = bK << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	aN = aM | bL
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aO = bM << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aO
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	aP = aO | bN
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	aQ = bO << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aQ
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aR = aQ | bP
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aR
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aS = bQ << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aS
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	aT = aS | bR
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aT
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aU = bS << (uint(e) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aU
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	aV = aU | bT
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	s = -160
	F = aL
	G = aN
	H = aJ
	I = aP
	J = aR
	K = aT
	L = aV
i:
	f = c + s
	n = 9
	o = 7
	p = 65535
	aW = (K<<(uint(n)%32) | int32(uint32(L)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+212))) = aW
	aX = (J<<(uint(n)%32) | int32(uint32(K)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+208))) = aX
	aY = (I<<(uint(n)%32) | int32(uint32(J)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+204))) = aY
	aZ = (G<<(uint(n)%32) | int32(uint32(I)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+200))) = aZ
	a0 = (F<<(uint(n)%32) | int32(uint32(G)>>(uint(o)%32))) & p
	*(*int32)(unsafe.Add(a, uint32(f+196))) = a0
	*(*int32)(unsafe.Add(a, uint32(f+192))) = (H<<(uint(n)%32) | int32(uint32(F)>>(uint(o)%32))) & p
	if s != 0 {
		goto j
	}
	h = q + 200
	i = b
	N = ag
k:
	a7 = 0
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O == a7 {
		W = a7
		goto a
	}
	a8 = base.I32_rem_s(int32(65537), O)
	if a8 == 0 {
		W = 1
		goto a
	}
	P = O
	R = 1
	T = a8
	U = 0
	V = 65537
	t = P
	Q = R
	S = T
	a9 = U
	ba = V
l:
	bb = base.I32_rem_s(t, S)
	bU = base.I32_div_s(ba, t)
	u = a9 - Q*bU
	if bb != 0 {
		P = S
		R = u
		T = bb
		U = Q
		V = t
		t = P
		Q = R
		S = T
		a9 = U
		ba = V
		goto l
	}
	if u < 0 {
		goto m
	}
	bc = u
n:
	W = bc
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	v = 0
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = 65535
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = (v - bV) & bd
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = (v - bW) & bd
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X == v {
		af = v
		goto b
	}
	be = base.I32_rem_s(int32(65537), X)
	if be == 0 {
		af = 1
		goto b
	}
	Y = X
	aa = 1
	ac = be
	ad = 0
	ae = 65537
	w = Y
	Z = aa
	ab = ac
	bf = ad
	bg = ae
o:
	bh = base.I32_rem_s(w, ab)
	bX = base.I32_div_s(bg, w)
	x = bf - Z*bX
	if bh != 0 {
		Y = ab
		aa = x
		ac = bh
		ad = Z
		ae = w
		w = Y
		Z = aa
		ab = ac
		bf = ad
		bg = ae
		goto o
	}
	if x < 0 {
		goto p
	}
	bi = x
q:
	af = bi
b:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	if N != 8 {
		goto r
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+4))
	bk = 32
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(b1, bk)
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = base.I64_rotl(b2, bk)
	Fn15911(m, q+8, 216)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto s
	}
	goto g
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if 1 < uint32(bn-3) {
		goto h
	}
	goto d
f:
	aB = *(*int32)(unsafe.Add(a, uint32(d+160)))
	aC = 9
	aD = 7
	aE = 65535
	aF = (aB<<(uint(aC)%32) | int32(uint32(A)>>(uint(aD)%32))) & aE
	*(*int32)(unsafe.Add(a, uint32(d+220))) = aF
	aG = (E<<(uint(aC)%32) | int32(uint32(aB)>>(uint(aD)%32))) & aE
	*(*int32)(unsafe.Add(a, uint32(d+216))) = aG
	r = r + 32
	y = az
	z = ay
	A = aA
	B = ax
	C = aw
	D = aG
	E = aF
	goto e
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(f+160)))
	a2 = 9
	a3 = 7
	a4 = 65535
	a5 = (a1<<(uint(a2)%32) | int32(uint32(H)>>(uint(a3)%32))) & a4
	*(*int32)(unsafe.Add(a, uint32(f+220))) = a5
	a6 = (L<<(uint(a2)%32) | int32(uint32(a1)>>(uint(a3)%32))) & a4
	*(*int32)(unsafe.Add(a, uint32(f+216))) = a6
	s = s + 32
	F = aZ
	G = aY
	H = a0
	I = aX
	J = aW
	K = a6
	L = a5
	goto i
m:
	bc = u + 65537
	goto n
p:
	bi = x + 65537
	goto q
r:
	bY = *(*int32)(unsafe.Add(a, uint32(h-8)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(h-4)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bZ
	bj = 24
	h = h - bj
	i = i + bj
	N = N + 1
	goto k
s:
	return 0
}
func Fn19941(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var k, l, d, n, o, p, q, e, r, s, N, t, u, v, w, x int32
	var y int32
	var O, P, z, A, Q, f, B, c, g, b, C, D, h, E, F, G int64
	var H, I, i, J, j, K, L int64
	if l0 < 0 {
		goto b
	}
	if uint32(l0) <= 26 {
		goto c
	}
	p = 27
	q = base.I32_div_u_s(l0, p)
	e = q + 13
	z = *(*int64)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[103])))
	r = l0 - q*p
	if r != 0 {
		u = r
		f = z
		v = e
		goto a
	}
	A = z
	s = e
d:
	N = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	return A
a:
	B = *(*int64)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[104])))
	c = 4294967295
	g = B & c
	b = 32
	C = int64(uint64(f) >> (uint(b) % 64))
	D = g * C
	h = int64(uint64(B) >> (uint(b) % 64))
	E = f & c
	F = h * E
	G = E * g
	H = int64(*(*uint32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[105]))))
	I = h * H
	i = D&c + F&c + int64(uint64(G)>>(uint(b)%64)) + int64(uint64(I)>>(uint(b)%64)) + int64(uint64(G&c+I&c+int64(uint64(g*H)>>(uint(b)%64)))>>(uint(b)%64))
	w = base.I32_wrap_i64(i)
	J = h * C
	j = J&c + int64(uint64(D)>>(uint(b)%64)) + int64(uint64(F)>>(uint(b)%64)) + J&-4294967296 + int64(uint64(i)>>(uint(b)%64))
	if 0 <= j {
		goto e
	}
	L = j
	y = w
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	return L
g:
	t = 12 - d
	Q = *(*int64)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[103])))
	u = 27 - n
	f = Q
	v = t
	goto a
b:
	if l0 == -1 {
		goto h
	}
	k = 0 - l0
	l = 27
	d = base.I32_div_u_s(k, l)
	n = k - d*l
	if n != 0 {
		goto g
	}
	o = 13 - d
	O = *(*int64)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[103])))
	A = O
	s = o
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -858993460
	return -3689348814741910324
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	P = *(*int64)(unsafe.Add(a, uint32(l0<<3)+uint32(_consts[104])))
	return P
e:
	K = 1
	x = 1
	L = int64(uint64(i)>>31)&K | j<<(uint(K)%64)
	y = w<<(uint(x)%32) | x
	goto f
}
func Fn20034(m *base.Module, l0 int32) {
	a := m.M
	var h, b, y, z, A, B, i, C, D, j, e, E, k, F, l, c int32
	var d, G, n, H, I, J, K, L, N, O, P, Q, R, S, f, T int32
	var o, g, U, V, p, q, r, s, W, X, t, u, Y, Z, aa, v int32
	var w, x, ab, ac, ad int32
	var ae int64
	_, _ = N, P
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(h)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if y == h {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if 2 <= A {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		goto f
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l0 == U {
		goto h
	}
	p = 2
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q != p {
		t = q
		goto i
	}
	r = p
	s = 65407
j:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	X = W & s
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(X)
	t = r
i:
	u = t - 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	if u != 0 {
		goto c
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(Y)
c:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aa != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	Fn19977(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+228))
	ae = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	if ae != 0 {
		goto a
	}
	Fn20041(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B != l0 {
		goto d
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	D = C & 65343
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(D)
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == i {
		goto d
	}
	e = j
k:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(E)
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k != 0 {
		e = k
		goto k
	}
d:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(F)
	return
f:
	c = l
	d = b + 76
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 != G {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H == 1 {
		o = d
		g = n
		goto n
	}
	I = *(*int32)(unsafe.Add(a, _consts[106]))
	if I != 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[R].(func(*base.Module, int32))(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = d
q:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	o = f
	g = T
n:
	if g != 0 {
		c = g
		d = o
		goto l
	}
	goto g
m:
	f = c + 12
	goto q
o:
	J = *(*int32)(unsafe.Add(a, _consts[108]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 25704416
		O = *(*int32)(unsafe.Add(a, _consts[109]))
		*(*int32)(unsafe.Add(a, _consts[109])) = O - K
		P = 25704452
		Q = *(*int32)(unsafe.Add(a, _consts[110]))
		*(*int32)(unsafe.Add(a, _consts[110])) = Q - 1
		goto p
	}
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = V
	s = 65343
	goto j
}
func Fn20220(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, o, e, c, d, h, p, i, q, f, r, s, t, u int32
	var v, w, x, y, z, A, B, j, k, C, g, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	_, _, _, _, _, _ = w, y, H, J, S, U
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[111]))
	if e <= 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[112]))
	d = c
	h = e
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if b != p {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q != 1 {
		goto a
	}
	f = e - 1
	*(*int32)(unsafe.Add(a, _consts[111])) = f
	r = *(*int32)(unsafe.Add(a, uint32(c+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if f != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[106]))
	if s != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j - k
	if j <= k {
		goto i
	}
j:
	Y = m.G0
	m.G0 = Y + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = h - 1
	if i != 0 {
		d = d + 4
		h = i
		goto e
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, _consts[108]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 25704416
		x = *(*int32)(unsafe.Add(a, _consts[109]))
		*(*int32)(unsafe.Add(a, _consts[109])) = x - u
		y = 25704452
		z = *(*int32)(unsafe.Add(a, _consts[110]))
		*(*int32)(unsafe.Add(a, _consts[110])) = z - 1
		goto h
	}
b:
	return 0
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if C&1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[106]))
	if D != 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[L].(func(*base.Module, int32))(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	O = *(*int32)(unsafe.Add(a, _consts[106]))
	if O != 0 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[W].(func(*base.Module, int32))(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto j
k:
	E = *(*int32)(unsafe.Add(a, _consts[108]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = 25704416
	I = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = I - F
	J = 25704452
	K = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = K - 1
	goto l
m:
	P = *(*int32)(unsafe.Add(a, _consts[108]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = 25704416
	T = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = T - Q
	U = 25704452
	V = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = V - 1
	goto n
}
func Fn20283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, q, r, k, s, d, b, t, e, u, i, v, w, x, y, z int32
	var A, B, C, D, E, F, l, f, c, G, g, H, n, j, o, I int32
	var J int32
	var K, p, L, N int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+52))
	r = *(*int32)(unsafe.Add(a, _consts[113]))
	k = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, q, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(h)+52))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	m.T0[D].(func(*base.Module, int32, int32, int32, int32))(m, A, B, C, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l1
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	l = 10
	if F&l == l {
		goto i
	}
j:
	return
a:
	return
g:
	K = *(*int64)(unsafe.Add(a, uint32(h)+16))
	p = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = K + p
	d = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = L + p
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if t&2 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+44))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == u {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = e
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
b:
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N - 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, w, x, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = i
	goto b
n:
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto n
	}
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l0 == G {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = f
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	o = g
r:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = l0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if I == 0 {
		goto e
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(J)
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	if j == n {
		goto f
	}
	o = j
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(H)
	goto f
}
func Fn20342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, s, t, u, v, i, w, x, y, d, z, A, B, C, D, e int32
	var E, F, G, f, H, I, j, J, b, k, K, l, L, n, g, N int32
	var o, p, q, r, c, O int64
	_ = F
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	if h != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, _consts[106]))
	if u != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[117]))
	j = m.T0[I].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	b = j
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = K + 9
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n = base.I32_div_s(L, int32(2))
	if n < l {
		goto h
	}
	g = n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	O = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = O + base.I64_extend_i32_s(g)
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	Fn20298(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 7
e:
	s = m.T0[h].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	goto f
a:
	return 0
g:
	v = *(*int32)(unsafe.Add(a, _consts[118]))
	i = m.T0[v].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(x) <= 63 {
		goto j
	}
k:
	o = *(*int64)(unsafe.Add(a, _consts[120]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(i)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	if o-p <= q {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
c:
	y = *(*int32)(unsafe.Add(a, _consts[117]))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[108]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[109]))
	e = B + D
	*(*int32)(unsafe.Add(a, _consts[109])) = e
	E = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(E) < uint32(e) {
		goto m
	}
n:
	F = 25704452
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	f = G + 1
	*(*int32)(unsafe.Add(a, _consts[110])) = f
	H = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(f) <= uint32(H) {
		b = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = f
	b = d
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[119])) = 64
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[124]))
	if r == 0 {
		goto c
	}
	if q < r-p {
		goto c
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[122])) = e
	goto n
h:
	g = l
	goto i
}
func Fn20373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, p, b, j, q, r, s, t, u, v, w, x, c, k, l, y int32
	var z, A, B, C, d, e, n, o, D, E, F, G, g, h, H, I int32
	var J, K, L, N, O, i, P, Q, R, S int32
	var T, U, V, W int64
	f = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if r&32 == f {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if v&32 == 0 {
		goto j
	}
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	l = 514
	if k&l != l {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if y != c&255 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = c
	e = z
c:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	o = 514
	if n&o != o {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if D != d&255 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = E
l:
	if e == 0 {
		goto e
	}
	if g != 0 {
		goto m
	}
e:
	h = 0
	if l3 == h {
		i = h
		goto f
	}
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(H)
	i = h
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 0 {
		goto p
	}
g:
	m.G0 = b + 80
	return i
h:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	t = s&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(t)
	goto i
j:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	x = w&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(x)
	goto k
b:
	if k&1 != 0 {
		d = c
		e = 0
		goto c
	}
	A = Fn19937(m, b+40, c&255)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
		d = C
		e = A
		goto c
	}
a:
	return 0
m:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, I, J, e, K, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
	goto f
d:
	if n&1 != 0 {
		goto e
	}
	F = Fn19937(m, b, d&255)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto l
n:
	Fn20049(m, b+40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	Fn20049(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn20399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, f, aB, aC, k, G, H, I, b, c, t, J, u, K, L, i int32
	var N, l, O, v, P, Q, w, n, R, S, T, U, V, aD, W, X int32
	var g, o, Y, Z, aa, d, e, x, ab, y, ac, ad, j, ae, p, af int32
	var z, ag, ah, A, q, ai, aj, ak, al, am, aE, an, ao, h, aF, ap int32
	var aq, ar, B, C, D, as, at, au, E, av, r, s, aG, aw, aH, aI int32
	var aJ, aK, aL, aM, ax, F int32
	var ay, az int64
	aA = m.G0
	f = aA - 16
	m.G0 = f
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*int8)(unsafe.Add(a, uint32(l2)+1)))
	if 0 <= k {
		g = k
		goto c
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(l2)+2)))
	H = G & 255
	if 0 <= G {
		goto g
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(l2)+3)))
	if 0 <= I {
		goto h
	}
	b = l2 + 1
	c = f + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	J = base.I32_extend8_s(t)
	if 0 <= J {
		goto i
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= u {
		goto j
	}
	K = u & 255
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	i = (L&127 | t<<14) & 2080895
	if 0 <= L {
		goto k
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	l = (N&127 | K<<14) & 2080895
	if 0 <= N {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	v = O | i<<14
	P = base.I32_extend8_s(O)
	if 0 <= P {
		goto m
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	w = Q&255 | l<<14
	n = l | i<<7
	if 0 <= Q {
		goto n
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	S = R&255 | v<<14
	if 0 <= R {
		goto o
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	U = T&255 | w<<14
	V = S & 2080895
	if 0 <= T {
		goto p
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	W = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(U<<8&532709120|(aD|V<<(uint(W)%32))) | base.I64_extend_i32_u(int32(uint32(P)>>3)&W|n<<4)<<32
a:
	ay = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if 4294967296 <= uint64(ay) {
		goto q
	}
	X = base.I32_wrap_i64(ay)
r:
	g = X
c:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l4)+1)))
	if 0 <= o {
		h = o
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(l4)+2)))
	Z = Y & 255
	if 0 <= Y {
		goto s
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l4)+3)))
	if 0 <= aa {
		goto t
	}
	d = l4 + 1
	e = f + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.I32_extend8_s(x)
	if 0 <= ab {
		goto u
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 0 <= y {
		goto v
	}
	ac = y & 255
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	j = (ad&127 | x<<14) & 2080895
	if 0 <= ad {
		goto w
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	p = (ae&127 | ac<<14) & 2080895
	if 0 <= ae {
		goto x
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = af | j<<14
	ag = base.I32_extend8_s(af)
	if 0 <= ag {
		goto y
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	A = ah&255 | p<<14
	q = p | j<<7
	if 0 <= ah {
		goto z
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	aj = ai&255 | z<<14
	if 0 <= ai {
		goto A
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	al = ak&255 | A<<14
	am = aj & 2080895
	if 0 <= ak {
		goto B
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	an = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(al<<8&532709120|(aE|am<<(uint(an)%32))) | base.I64_extend_i32_u(int32(uint32(ag)>>3)&an|q<<4)<<32
b:
	az = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if 4294967296 <= uint64(az) {
		goto C
	}
	ao = base.I32_wrap_i64(az)
D:
	h = ao
d:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if g < h {
		goto E
	}
	aq = h
F:
	ar = base.I32_div_s(aq-13, int32(2))
	B = 0
	if ar == B {
		r = B
		goto e
	}
	C = l2 + aC
	D = l4 + aB
	as = ar
G:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if at == au {
		goto H
	}
	r = at - au
e:
	if r != 0 {
		goto I
	}
	s = g - h
J:
	if s == 0 {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aM != 0 {
		goto L
	}
	ax = s
M:
	F = ax
f:
	m.G0 = f + 16
	return F
g:
	g = k&127<<7 | H
	goto c
h:
	g = H<<7&16256 | k&127<<14 | I
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(t)
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(u)&255 | base.I64_extend_i32_u(J)&127<<7
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(i | K<<7&16256)
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(l | i<<7)
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(v|l<<7) | base.I64_extend_i32_u(int32(uint32(i)>>18))<<32
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(w|v<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(S&-266354561|w<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(U&-266354561|V<<7) | base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
	goto a
q:
	X = -1
	goto r
s:
	h = o&127<<7 | Z
	goto d
t:
	h = Z<<7&16256 | o&127<<14 | aa
	goto d
u:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(x)
	goto b
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(y)&255 | base.I64_extend_i32_u(ab)&127<<7
	goto b
w:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(j | ac<<7&16256)
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(p | j<<7)
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(z|p<<7) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(A|z<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj&-266354561|A<<7&266354560) | base.I64_extend_i32_u(int32(uint32(q)>>11))<<32
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(al&-266354561|am<<7) | base.I64_extend_i32_u(int32(uint32(q)>>4))<<32
	goto b
C:
	ao = -1
	goto D
E:
	aq = g
	goto F
H:
	E = 1
	av = as - E
	if av != 0 {
		C = C + E
		D = D + E
		as = av
		goto G
	}
	r = B
	goto e
I:
	s = r
	goto J
K:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+6)))
	if uint32(aG) < 2 {
		F = 0
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aH == 0 {
		goto N
	}
O:
	aJ = Fn20332(m, l3, l2, aw, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto P
	}
	F = aJ
	goto f
N:
	Fn20346(m, l5, l4, aw)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		goto O
	}
P:
	return 0
L:
	ax = 0 - s
	goto M
}
func Fn20405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, n, o, p, C, D, E, q, F, G, r, i, c, H, j int32
	var I, J, k, K, s, L, t, d, u, e, v, N, O, P, w, Q int32
	var h int32
	var f, l, x, R, y, z, S, A, g, T int64
	B = m.G0
	b = B - 16
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = base.I64_extend_i32_s(o)
	x = base.I64_rem_s(f, l)
	if x == 0 {
		goto e
	}
	r = o
f:
	i = base.I32_wrap_i64(x)
	c = r - i
	if l1 <= c {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 <= j {
		goto h
	}
	if j < 64 {
		goto i
	}
	A = base.I64_extend_i32_s(j) << 1
j:
	g = A
k:
	if g < base.I64_extend_i32_s(l1) {
		g = g << 1
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = Fn19932(m, J, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(g)
	s = k
m:
	if c != 0 {
		goto n
	}
o:
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T + base.I64_extend_i32_s(c)
	t = l1 - c
	if 0 < t {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
c:
	h = 0
b:
	m.G0 = b + 16
	return h
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = f + base.I64_extend_i32_s(l1)
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + base.I32_wrap_i64(f)
	goto c
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	y = R - f
	if y < l {
		goto r
	}
	z = l
s:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	q = m.T0[E].(func(*base.Module, int32, int32, int32, int64) int32)(m, p, C, base.I32_wrap_i64(z), f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = G
	goto f
r:
	z = y
	goto s
a:
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + i
	S = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S + base.I64_extend_i32_s(l1)
	goto c
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = I
	goto m
i:
	A = 128
	goto j
l:
	h = 7
	goto b
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryCopy(m, s, L+i, c)
	goto o
p:
	d = t
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d < u {
		goto u
	}
	e = u
v:
	v = Fn20405(m, l0, e, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v != 0 {
		h = v
		goto b
	}
	if e != 0 {
		goto w
	}
x:
	w = d - e
	if 0 < w {
		d = w
		goto t
	}
	goto q
u:
	e = d
	goto v
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, O+(l1-d), P, e)
	goto x
}
func Fn20432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, u, h, v, w, x, y, z, i, A, B, C, c, D, E, F int32
	var G, H, d, I, J, K, e, L, N, O, P, f, j, b, k, Q int32
	var R, l, S, g, T, n, U int32
	var o, p, q, r, s int64
	_, _ = J, Q
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto e
	}
	h = Fn20147(m, l0, 9247297)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	if l0 != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[106]))
	if y != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, _consts[117]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
i:
	if f != 0 {
		b = f
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	j = 7
j:
	n = j
k:
	U = m.G0
	m.G0 = U + 32
	return n
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	Q = Fn20151(m, l0, 2, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if S == 98 {
		goto l
	}
	g = 1
m:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(g)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l+g)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(base.B2i32(T == 116))
	n = 0
	goto k
a:
	return 0
f:
	j = h
	goto j
g:
	w = Fn19943(m, l0, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto i
h:
	z = *(*int32)(unsafe.Add(a, _consts[118]))
	i = m.T0[z].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(B) <= 19 {
		goto n
	}
o:
	o = *(*int64)(unsafe.Add(a, _consts[120]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(i)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	if o-p <= q {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
c:
	C = *(*int32)(unsafe.Add(a, _consts[117]))
	c = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[108]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[109]))
	d = F + H
	*(*int32)(unsafe.Add(a, _consts[109])) = d
	I = *(*int32)(unsafe.Add(a, _consts[122]))
	if uint32(I) < uint32(d) {
		goto q
	}
r:
	J = 25704452
	K = *(*int32)(unsafe.Add(a, _consts[110]))
	e = K + 1
	*(*int32)(unsafe.Add(a, _consts[110])) = e
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(e) <= uint32(L) {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = e
	b = c
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[119])) = 20
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[124]))
	if r == 0 {
		goto c
	}
	if q < r-p {
		goto c
	}
	goto d
q:
	*(*int32)(unsafe.Add(a, _consts[122])) = d
	goto r
l:
	g = 2
	goto m
}
func Fn21117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, z, A, B, o, b, C, p, q, d, r, s, e, h, i, f int32
	var j, D, t, g, u, v, k, l, E, c, w, x, F, G, H, I int32
	var J, K, L, N, O, P, Q, R int32
	var y int64
	_, _ = L, O
	n = 0
	z = Fn28022(m, l1)
	a = m.M
	A = Fn19928(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	y = base.I64_extend_i32_u(z) + 1
	b = Fn19930(m, y)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	return 0
e:
	q = base.I32_wrap_i64(y)
	if q != 0 {
		goto g
	}
h:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch d - 34 {
	case 0, 5:
		goto b
	case 1, 2, 3, 4:
		goto i
	default:
	}
	switch d - 91 {
	case 0, 5:
		goto b
	default:
	}
i:
	c = 0
j:
	w = c + l1
	x = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if 0 <= x {
		goto k
	}
l:
	c = c + 1
	goto j
a:
	return 0
d:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	goto f
g:
	base.MemoryCopy(m, b, l1, q)
	goto h
b:
	r = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s == 0 {
		k = r
		l = n
		goto c
	}
	if d == 91 {
		goto m
	}
	e = d
n:
	h = r
	i = s
	f = n
o:
	j = h + 1
	if e != i&255 {
		goto p
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	if e != D {
		goto q
	}
	t = e
	g = h + 2
r:
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(t)
	u = f + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	if v != 0 {
		h = g
		i = v
		f = u
		goto o
	}
	k = g
	l = u
c:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	return k + l1
m:
	e = 93
	goto n
p:
	t = i
	g = j
	goto r
q:
	k = j
	l = f
	goto c
s:
	if c != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, _consts[106]))
	if H != 0 {
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[Q].(func(*base.Module, int32))(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[125]))))
	if F == 0 {
		goto s
	}
	goto l
t:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	return w
u:
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25704416
	N = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = N - J
	O = 25704452
	P = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = P - 1
	goto v
}
func Fn21611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, w, b, c, f, l, n, o, x, y, p, s, t, u, z, A int32
	var v, g, h, i, j, B, C, D, E, F, G, k, e, d, q int32
	r = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	if l1 == r {
		goto h
	}
	c = l0
	f = l1
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
	if uint32(f) < 3 {
		goto b
	}
	if l&255 != 37 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((n-48)&255) < 10 {
		goto e
	}
	switch n - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
	}
b:
	v = 1
	g = f - v
	h = l
	i = c + v
j:
	if uint32((h-48)&255) < 10 {
		goto a
	}
	if uint32((h&-33-65)&255) < 26 {
		goto a
	}
	j = h & 255
	switch j - 43 {
	case 0:
		goto k
	case 1:
		goto f
	case 2, 3:
		goto a
	default:
	}
	if j == 126 {
		goto a
	}
	if j != 95 {
		goto f
	}
a:
	B = Fn22169(m, l2, b+15, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	k = i
	e = g
	d = B
d:
	if e == 0 {
		q = d
		goto g
	}
	if d == 0 {
		c = k
		f = e
		goto i
	}
	q = d
g:
	m.G0 = b + 16
	return q
h:
	q = r
	goto g
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((o-48)&255) < 10 {
		goto l
	}
	switch o - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto b
	}
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[126]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[126]))))
	p = x&15 | y<<4
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
	s = 3
	t = f - s
	u = c + s
	if p&255 != 43 {
		g = t
		h = p
		i = u
		goto j
	}
	z = Fn22169(m, l2, 9132639, 3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		k = u
		e = t
		d = z
		goto d
	}
c:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	F = Fn22171(m, l2, 9016330, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	k = i
	e = g
	d = F
	goto d
k:
	D = Fn22170(m, l2, 9209894)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	k = i
	e = g
	d = D
	goto d
}
func Fn21772(m *base.Module, l0 int32, l1 int64) {
	b := m.M
	var j, a, f, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, g, B int32
	var d, h, c, i, e, C, D int64
	_, _, _, _, _, _, _ = l, o, q, s, u, x, z
	j = m.G0
	a = j - 128
	m.G0 = a
	if l1 <= 0 {
		goto c
	}
	d = base.I64_div_u_s(l1, int64(3600))
	if uint64(l1) <= 359999 {
		goto d
	}
	e = base.I64_div_u_s(l1, int64(86400))
	if uint64(l1) <= 8639999 {
		goto e
	}
	if uint64(l1) <= 86399999 {
		goto f
	}
	if uint64(l1) <= 2591999999 {
		goto g
	}
	if uint64(l1) <= 3153599999999 {
		goto h
	}
	g = 7
	base.MemoryCopy(m, l0, int32(8415633), g)
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+g))) = uint8(B)
a:
	m.G0 = a + 128
	return
c:
	f = 7
	base.MemoryCopy(m, l0, int32(9300047), f)
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+f))) = uint8(k)
	goto a
d:
	h = d*-3600 + l1
	c = base.I64_div_s(h, int64(60))
	if uint64(l1) <= 35999 {
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	q = Fn21683(m, l0, 8, 8699690, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
i:
	i = c*-60 + h
	if 3600 <= uint64(l1) {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	o = Fn21683(m, l0, 8, 8886681, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
j:
	*(*int64)(unsafe.Add(b, uint32(a+32))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	l = Fn21683(m, l0, 8, 8886662, a+16)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
e:
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	C = base.I64_div_s(e*-86400+l1, int64(3600))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = C
	s = Fn21683(m, l0, 8, 8741715, a - -64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	u = Fn21683(m, l0, 8, 8937438, a+80)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
g:
	w = base.I32_div_u_s(base.I32_wrap_i64(l1), int32(2592000))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = base.I64_extend_i32_u(w)
	x = Fn21683(m, l0, 8, 8699683, a+96)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
h:
	D = base.I64_div_u_s(l1, int64(31536000))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	z = Fn21683(m, l0, 8, 8412003, a+112)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn21877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, d, b, j, n, c, e, k, y, o, p, q, r, f, z, s int32
	var l, h, A, B, C, D, t, E, F, G, u, H, I, J, K, L int32
	var N, O, P, v, Q, R, S, T, w, U, x, V, W, g int32
	i = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l6))) = i
	j = d + -8
	n = 16389
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(i)
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if e == 0 {
		goto g
	}
	k = e << 1
h:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(k+(c+84)))))
	if n == y {
		goto c
	}
	o = k - 2
	if o != 0 {
		k = o
		goto h
	}
	if 14 < uint32(e) {
		goto c
	}
	p = e
i:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(c+p<<(uint(q)%32))+86)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	r = e + q
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(r)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(r)
c:
	f = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, 1, l5, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	s = d + -8
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if l == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if h == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A != 764702 {
		goto d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h)+84)))
	if uint32(B) < uint32(l) {
		goto d
	}
	C = l - 1
	*(*uint16)(unsafe.Add(a, uint32(h)+84)) = uint16(C)
d:
	if l0 == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if D&8 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[127]))
	if G <= 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	if l3 == 3 {
		goto l
	}
	u = 8411944
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	Fn21524(m, l0, 8428335, d+-32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	if f != -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	Fn21514(m, l0, 8540110, d+-48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 23
e:
	m.G0 = b - -64
	return g
g:
	p = i
	goto i
a:
	return 0
j:
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if E <= 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	if 0 < F {
		goto k
	}
	goto b
l:
	u = 8617450
	goto m
o:
	if f != l5 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = l5
	g = 0
	goto e
n:
	if f != 268435457 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+24)))
	if K&16 != 0 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	O = N | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+204)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if P&8 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, _consts[127]))
	if S <= 0 {
		goto f
	}
s:
	Fn21524(m, l0, 8469616, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	w = Fn21969(m, l0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w != 0 {
		goto t
	}
	x = 81
u:
	g = x
	goto e
q:
	Fn21514(m, l0, 8901819, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 23
	goto e
r:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if Q <= 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[127]))
	if 0 < R {
		goto s
	}
	goto f
t:
	x = w
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	Fn21514(m, l0, 8428272, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 23
	goto e
}
func Fn21946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, F, d, v, G, w, e, x, i, f, n, H, I, h, b, o int32
	var J, y, K, g, p, L, z, A, c, j, k, N, B, O, P, Q int32
	var q, r int32
	var R, S, s, T, U, t, C, D, E, u int64
	l = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	v = -1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == l {
		goto f
	}
	w = l0 + 8
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(w)))
	s = R - S
	if 9223372036853 < s {
		goto g
	}
	if s < -9223372036853 {
		goto h
	}
	T = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	U = int64(*(*int32)(unsafe.Add(a, uint32(w)+8)))
	t = T + s*1000000 - U
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto i
	}
	A = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	q = l
	r = v
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	m.G0 = d + 16
	return q
f:
	q = l
	r = v
	goto d
g:
	t = 9223372036854775807
	goto c
h:
	t = int64(-9223372036854775807 - 1)
	goto c
a:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	B = k
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	P = O & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = 1
	r = Q
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if C != int64(-9223372036854775807-1) {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = e
	j = K
	goto a
b:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	if u <= t {
		c = g
		j = z
		goto a
	}
	A = g
	goto j
m:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		goto n
	}
	i = e
	f = x
	n = d + 8
o:
	D = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if D == int64(-9223372036854775807-1) {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I != 0 {
		h = f
		goto e
	}
	g = f
	p = n
	u = D
	goto b
n:
	g = e
	p = d + 8
	u = C
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	c = b
	j = y
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if E != int64(-9223372036854775807-1) {
		goto r
	}
	goto q
p:
	h = i
	goto e
r:
	if o == 0 {
		g = b
		p = h
		u = E
		goto b
	}
	i = b
	f = o
	n = h
	goto o
k:
	B = j
	goto l
}
func Fn21961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, c, b, f, o, p, q, r, s, t, u, v, h, w, x int32
	var y, g, i, j, z, A, B, k, C, D, E, F, l, G, H, I int32
	var J, K, L, N, O, d int32
	var P, Q, R, S int64
	e = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if f&65536 != 0 {
		goto h
	}
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if q&8 == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+176)))
	if P != 0-Q {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if r&1 == 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u&-1073741821 != 0 {
		goto e
	}
d:
	if f&8 == 0 {
		d = e
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+176)))
	if R != 0-S {
		d = e
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if v&8 == 0 {
		g = f
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if h != 0 {
		goto l
	}
m:
	Fn21517(m, l0, 8489540, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	g = y
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = g & -9
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2074)))
	j = i + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2074)) = uint8(j)
	if 5 <= uint32(i) {
		goto n
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if B&8 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j & 255
	Fn21517(m, l0, 9244431, c+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	F = *(*int32)(unsafe.Add(a, _consts[128]))
	l = m.T0[F].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if l == 0 {
		goto q
	}
	if b == 0 {
		goto b
	}
	switch int32(1) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = L | 256
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	O = N&65407 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(O)
	d = 0
a:
	m.G0 = c + 32
	return d
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p&-1073479677 == 0 {
		d = e
		goto a
	}
	goto i
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if s&2 == 0 {
		goto e
	}
	goto k
l:
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w <= 0 {
		g = f
		goto f
	}
	goto m
c:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	Fn21514(m, l0, 8625600, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2074)) = uint8(A)
	d = 55
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if C <= 0 {
		goto g
	}
	goto p
q:
	d = 27
	goto a
t:
	J = Fn21384(m, b)
	a = m.M
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = K | 4
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = I | 4
	goto b
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = H & -5
	goto b
}
func Fn21981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, aO, N, k, l, O, P, aP, aQ, f, Q, n, aR, aS, R, S int32
	var T, aT, o, U, aU, p, aV, q, aW, V, aX, r, aY, W, aZ, s int32
	var X, t, u, v, Y, Z, a0, w, aa, ab, g, x, ac, b, d, ad int32
	var ae, af, a1, a2, a3, ag, a4, a5, a6, ah, a7, a8, ai, a9, ba, bb int32
	var aj, bc, bd, be, y, z, A, ak, B, al, am, bf, C, an, ao, ap int32
	var aq, i, ar, bg, bh, bi, bj, bk, as, at, bl, bm, D, au, av, bn int32
	var E, aw, ax, h, F, ay, c, e, az, aA, aB, bo, bp, bq, aC, br int32
	var bs, bt, aD, bu, bv, aE, bw, bx, by, aF, bz, bA, bB, G, H, I int32
	var aG, J, aH, aI, bC, K, aJ, aK, aL, aM, j, aN, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM int32
	L = 0
	if l2 == L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[129]))))
	O = l & l1
	P = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	if P == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = O
	Q = P
	n = L
f:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f+aQ))))
	if uint32(aR) < uint32(n&255) {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+aP))))
	if aS == l1 {
		goto g
	}
	R = 1
	S = (f + R) & l
	T = *(*int32)(unsafe.Add(a, uint32(N+S<<2)))
	if T != 0 {
		f = S
		Q = T
		n = n + R
		goto f
	}
b:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	if uint32(aT) <= uint32(l) {
		goto c
	}
	if 7 < uint32(k) {
		goto d
	}
	o = 1
	U = k + o
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(U&255)+uint32(_consts[129]))))
	p = aU + o
	aV = *(*int32)(unsafe.Add(a, _consts[130]))
	q = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, o, p*6)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(V)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(U)
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = q + p<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + W
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[129]))))
	s = V
	X = 0
h:
	t = *(*int32)(unsafe.Add(a, uint32(r+s<<2)))
	if t != 0 {
		goto i
	}
j:
	as = X + 1
	at = as & 255
	if uint32(at) <= uint32(aZ) {
		s = at
		X = as
		goto h
	}
	if r == l0+12 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, _consts[131]))
	m.T0[bl].(func(*base.Module, int32))(m, r)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	D = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[129]))))
	E = bn & l1
	aw = au + E<<2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == D {
		goto k
	}
	h = l1
	F = l2
	ay = au
	c = E
	e = D
	az = av
	aA = aw
	aB = ax
l:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+c))))
	if uint32(bp) < uint32(e&255) {
		goto m
	}
	G = h
	H = F
	I = ay
	aG = e
	J = az
n:
	aH = 1
	aI = aG + aH
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[129]))))
	K = bC & (c + aH)
	aJ = I + K<<2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != 0 {
		h = G
		F = H
		ay = I
		c = K
		e = aI
		az = J
		aA = aJ
		aB = aK
		goto l
	}
	aL = G
	aM = H
	j = K
	aN = aI
o:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bD+j))) = uint8(aL)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE+j<<2))) = aM
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bF+j))) = uint8(aN)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	bH = bG + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(bH)
	return 0
e:
	Fn21982(m, l0, l1, 0)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		return 0
	}
a:
	return 0
d:
	bL = *(*int32)(unsafe.Add(a, _consts[131]))
	m.T0[bL].(func(*base.Module, int32))(m, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return 27
g:
	bI = *(*int32)(unsafe.Add(a, _consts[131]))
	m.T0[bI].(func(*base.Module, int32))(m, Q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK+f&255<<2))) = l2
	return 0
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s+aY))))
	v = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[129]))))
	w = a0 & u
	aa = Y + w<<2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == v {
		goto p
	}
	g = u
	x = t
	ac = Y
	b = w
	d = v
	ad = Z
	ae = aa
	af = ab
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+b))))
	if uint32(a2) < uint32(d&255) {
		goto r
	}
	y = g
	z = x
	A = ac
	ak = d
	B = ad
s:
	al = 1
	am = ak + al
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[129]))))
	C = bf & (b + al)
	an = A + C<<2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao != 0 {
		g = y
		x = z
		ac = A
		b = C
		d = am
		ad = B
		ae = an
		af = ao
		goto q
	}
	ap = y
	aq = z
	i = C
	ar = am
t:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(bg+i))) = uint8(ap)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bh+i<<2))) = aq
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bi+i))) = uint8(ar)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	bk = bj + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(bk)
	goto j
p:
	ap = u
	aq = t
	i = w
	ar = v
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(ae))) = x
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = a3 + b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a5 = a4 ^ d
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = a6 + b
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(d)
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = a8 + b
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ba = a9 ^ g
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = bb + b
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(g)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	y = g ^ bc
	z = af
	A = bd
	ak = d ^ a7
	B = be
	goto s
k:
	aL = l1
	aM = l2
	j = E
	aN = D
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(aA))) = F
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = bq + c
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bs = br ^ e
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = bt + c
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(e)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = bv + c
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bx = bw ^ h
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = by + c
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(h)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	G = h ^ bz
	H = aB
	I = bA
	aG = e ^ bu
	J = bB
	goto n
}
func Fn22128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, F, f, d, G, H, s, I, j, J, e, K, g, t, k, h int32
	var u, l, n, v, L, N, O, w, x, y, z, P, o, A, B, Q int32
	var R, i, S, T, U, V, p, q, W, C, X, Y, Z, aa, ab, D int32
	var ac, E, ad, ae, af, ag, r, ah, ai, aj, ak, b int32
	c = 0
	F = m.G0
	f = F - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 - 12 {
	case 0, 1:
		goto g
	default:
	case 3:
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, l1, l2, l3, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	b = aj
a:
	m.G0 = f + 16
	return b
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	if l1 == 0 {
		b = c
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ac&8 == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if E != 0 {
		goto k
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af <= 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	Fn21519(m, l1, l0, 9265174, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = c
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	s = 10
	if H&s == s {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[132]))
	if j != 23810788 {
		p = j
		q = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[133]))
	if J == 0 {
		p = j
		q = d
		goto d
	}
	e = Fn21744(m, 9120993)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[133]))
	if e == 0 {
		i = g
		goto c
	}
	if g == 0 {
		i = g
		goto c
	}
	t = g
	k = 25521172
m:
	h = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if e == 0 {
		goto e
	}
	if h == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if u != 0 {
		goto n
	}
	z = h
o:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	o = base.B2i32(P == 0)
f:
	if o == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	i = Q
c:
	*(*int32)(unsafe.Add(a, _consts[132])) = i
	S = *(*int32)(unsafe.Add(a, _consts[131]))
	m.T0[S].(func(*base.Module, int32))(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[132]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = U
	q = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = W
	if l2 == 12 {
		goto q
	}
	C = 4194347
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+52))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, q, C)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Z
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(ab)+36)) = I
		b = c
		goto a
	}
b:
	return 0
s:
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	i = R
	goto c
e:
	o = base.B2i32(e|h == 0)
	goto f
n:
	l = e + 1
	n = h
	v = u
t:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[134]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[134]))))
	if L != O {
		goto u
	}
	w = 1
	x = n + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		l = l + w
		n = x
		v = y
		goto t
	}
	z = x
	goto o
u:
	o = 0
	goto f
p:
	A = k + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		t = B
		k = A
		goto m
	}
	goto s
q:
	C = 4194349
	goto r
k:
	ad = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ad <= 0 {
		b = c
		goto a
	}
	goto l
j:
	b = 48
	goto a
}
func Fn22299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, w, c, x, y, g, h, z, i, A, B, C, j, k, D int32
	var E, F, G, H, l, n, I, o, J, K, L, p, f, N, q, O int32
	var r, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, s, t, af, u, ag, ah, v, ai, aj, ak, al, am, d int32
	_, _, _, _, _ = E, Q, U, Y, ab
	b = l2
	e = 0
	w = m.G0
	c = w - 256
	m.G0 = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	switch x {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 3:
		goto g
	}
	ab = Fn22261(m, l0, b, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn22242(m, l0, 8714930)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 256
	return d
c:
	v = 0
	ai = Fn22261(m, l0, v, v)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	Fn22306(m, l0, l1, c, al, l0+584)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = 3
	goto b
i:
	Fn22254(m, l0, c, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	t = 768
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if af&32 != 0 {
		goto j
	}
	u = base.B2i32(s&2048 == 0)
k:
	if u == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ah = Fn13342(m, ag, c, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ah
d:
	*(*uint16)(unsafe.Add(a, uint32(l0)+432)) = uint16(b)
	goto c
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if T&2 == 0 {
		goto l
	}
	if uint32(b) <= 256 {
		goto m
	}
n:
	Y = Fn22261(m, l0, b, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn22242(m, l0, 8892582)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = e
	goto b
f:
	if b == 6 {
		goto o
	}
	Q = Fn22261(m, l0, b, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn22242(m, l0, 8892582)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = e
	goto b
e:
	if b == 2 {
		goto p
	}
	E = Fn22261(m, l0, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn22242(m, l0, 8892582)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = e
	goto b
p:
	Fn22254(m, l0, c, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if z&32 != 0 {
		goto q
	}
	i = base.B2i32(g&2048 == 0)
r:
	if i == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	B = Fn13342(m, A, c, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = B
s:
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+432)) = uint16(C)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	k = 8
	D = j<<(uint(k)%32) | int32(uint32(j)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+592)) = uint16(D)
	goto c
a:
	return 0
q:
	i = base.B2i32(g&h != h)
	goto r
o:
	Fn22254(m, l0, c, 6)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	n = 768
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if I&32 != 0 {
		goto t
	}
	o = base.B2i32(l&2048 == 0)
u:
	if o == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	K = Fn13342(m, J, c, 6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = K
v:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+432)) = uint16(L)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	f = 8
	N = p<<(uint(f)%32) | int32(uint32(p)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+586)) = uint16(N)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	O = q<<(uint(f)%32) | int32(uint32(q)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(O)
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	P = r<<(uint(f)%32) | int32(uint32(r)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+590)) = uint16(P)
	goto c
t:
	o = base.B2i32(l&n != n)
	goto u
l:
	U = Fn22261(m, l0, b, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn22242(m, l0, 8875904)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = e
	goto b
m:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if uint32(b-1) < uint32(X) {
		goto i
	}
	goto n
j:
	u = base.B2i32(s&t != t)
	goto k
h:
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+432)) = uint16(ak)
	d = e
	goto b
}
func Fn22566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, k, x, f, l int32
	var y, n, z, o, p, A, q, B, C, r, d, D, s, I, E, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	I = 4095
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	c = u
	b = v
	w = j
g:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	x = 6
	f = 4095
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(f)
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(k)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(k)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(p)
	A = b + 32
	q = w + l
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, x, k, l, y int32
	var f, n, z, o, p, A, q, B, C, r, d, D, E, s, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	E = 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	I = 65535
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	c = u
	b = v
	w = j
g:
	x = 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(k)
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(k)
	y = 6
	f = 65535
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(k)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(f)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(p)
	A = b + 32
	q = w + l
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, x, k, l, y int32
	var f, n, z, o, p, A, q, B, C, r, d, D, s, E, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	I = 65535
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	c = u
	b = v
	w = j
g:
	x = 6
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(k)
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(k)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(k)
	f = 65535
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(f)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(f)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(f)
	A = b + 32
	q = w + l
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, k, l, x, y int32
	var f, n, z, o, p, A, q, B, C, r, d, D, s, E, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(s)
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	I = 65535
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	c = u
	b = v
	w = j
g:
	k = 4
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+k))) = uint16(l)
	x = 6
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(l)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(l)
	f = 65535
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(f)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+k))))
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(f)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(f)
	A = b + 32
	q = w + k
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, t, d, Y, e, u, v, w, f, p, x, y, z, q, g, A int32
	var h, i, j, B, Z, aa, C, D, c, ab, ac, ad, ae, r, E, F int32
	var G, H, I, J, K, af, ag, ah, L, N, k, l, n, O, ai, aj int32
	var P, b, ak, al, am, an, s, Q, R, S, T, U, V, W, ao, ap int32
	var X, aq int32
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if t <= o {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = 1
	u = d & e
	v = d & -2
	w = d - e
	f = o
	p = o
b:
	x = 2
	y = Y + p<<(uint(x)%32)
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	q = l2 + f<<(uint(x)%32)
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if w == 0 {
		goto c
	}
	h = z
	i = A
	j = g
	B = v
d:
	Z = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	C = 3
	D = 1
	c = 2
	ab = int32(uint32(Z+aa*C+D) >> (uint(c) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ab)
	ac = int32(*(*int16)(unsafe.Add(a, uint32(i+c))))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(j+c))))
	ae = int32(uint32(ac+ad*C+D) >> (uint(c) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h+c))) = uint16(ae)
	r = 4
	E = h + r
	F = i + r
	G = j + r
	H = B - c
	if H != 0 {
		h = E
		i = F
		j = G
		B = H
		goto d
	}
	if u == 0 {
		goto e
	}
	I = E
	J = F
	K = G
f:
	af = int32(*(*int16)(unsafe.Add(a, uint32(J))))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(K))))
	ah = int32(uint32(af+ag*3+1) >> 2)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ah)
e:
	L = *(*int32)(unsafe.Add(a, uint32(q+4)))
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if w != 0 {
		goto g
	}
	U = g
	V = L
	W = N
h:
	ao = int32(*(*int16)(unsafe.Add(a, uint32(V))))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(U))))
	X = 2
	aq = int32(uint32(ao+ap*3+X) >> (uint(X) % 32))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(aq)
i:
	if f != int32(uint32(t-e)>>(uint(e)%32)) {
		f = f + 1
		p = p + 2
		goto b
	}
a:
	return
c:
	I = z
	J = A
	K = g
	goto f
g:
	k = g
	l = L
	n = N
	O = v
j:
	ai = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(k))))
	P = 3
	b = 2
	ak = int32(uint32(ai+aj*P+b) >> (uint(b) % 32))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ak)
	al = int32(*(*int16)(unsafe.Add(a, uint32(l+b))))
	am = int32(*(*int16)(unsafe.Add(a, uint32(k+b))))
	an = int32(uint32(al+am*P+b) >> (uint(b) % 32))
	*(*uint16)(unsafe.Add(a, uint32(n+b))) = uint16(an)
	s = 4
	Q = n + s
	R = l + s
	S = k + s
	T = O - b
	if T != 0 {
		k = S
		l = R
		n = Q
		O = T
		goto j
	}
	if u == 0 {
		goto i
	}
	U = S
	V = R
	W = Q
	goto h
}
func Fn22730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, t, d, Y, e, u, v, w, f, p, x, y, z, q, g, A int32
	var h, i, j, B, Z, aa, C, D, c, ab, ac, ad, ae, r, E, F int32
	var G, H, I, J, K, af, ag, ah, L, N, k, l, n, O, ai, aj int32
	var P, b, ak, al, am, an, s, Q, R, S, T, U, V, W, ao, ap int32
	var X, aq int32
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if t <= o {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = 1
	u = d & e
	v = d & -2
	w = d - e
	f = o
	p = o
b:
	x = 2
	y = Y + p<<(uint(x)%32)
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	q = l2 + f<<(uint(x)%32)
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	A = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if w == 0 {
		goto c
	}
	h = z
	i = A
	j = g
	B = v
d:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	C = 3
	D = 1
	c = 2
	ab = int32(uint32(Z+aa*C+D) >> (uint(c) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(i+c))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(j+c))))
	ae = int32(uint32(ac+ad*C+D) >> (uint(c) % 32))
	*(*uint16)(unsafe.Add(a, uint32(h+c))) = uint16(ae)
	r = 4
	E = h + r
	F = i + r
	G = j + r
	H = B - c
	if H != 0 {
		h = E
		i = F
		j = G
		B = H
		goto d
	}
	if u == 0 {
		goto e
	}
	I = E
	J = F
	K = G
f:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	ah = int32(uint32(af+ag*3+1) >> 2)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ah)
e:
	L = *(*int32)(unsafe.Add(a, uint32(q+4)))
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if w != 0 {
		goto g
	}
	U = g
	V = L
	W = N
h:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	X = 2
	aq = int32(uint32(ao+ap*3+X) >> (uint(X) % 32))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(aq)
i:
	if f != int32(uint32(t-e)>>(uint(e)%32)) {
		f = f + 1
		p = p + 2
		goto b
	}
a:
	return
c:
	I = z
	J = A
	K = g
	goto f
g:
	k = g
	l = L
	n = N
	O = v
j:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	P = 3
	b = 2
	ak = int32(uint32(ai+aj*P+b) >> (uint(b) % 32))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ak)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l+b))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(k+b))))
	an = int32(uint32(al+am*P+b) >> (uint(b) % 32))
	*(*uint16)(unsafe.Add(a, uint32(n+b))) = uint16(an)
	s = 4
	Q = n + s
	R = l + s
	S = k + s
	T = O - b
	if T != 0 {
		k = S
		l = R
		n = Q
		O = T
		goto j
	}
	if u == 0 {
		goto i
	}
	U = S
	V = R
	W = Q
	goto h
}
func Fn22874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, t, u, v, k, w, x, y, z, A, B, C, l, D, E int32
	var b, F, G, H, I, J, K, h, L, N, O, P, Q, R, n, e int32
	var S, T, o, p, U, i, V, W, d int32
	var X, Y, q, Z int64
	var g, r, s, j float64
	_, _ = z, S
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	t = Fn26583(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < v {
		goto c
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23888708
	w = Fn25595(m, f+-36, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn22875(m, t, f+-48, 0, f+-52, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23888708
	z = Fn25590(m, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b = m.T0[E].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn26018(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	if l0 != 0 {
		goto f
	}
g:
	d = 0
b:
	m.G0 = c - -64
	return d
a:
	return 0
e:
	if l0 != 0 {
		goto h
	}
i:
	R = m.G0
	n = 16
	e = R - n
	m.G0 = e
	S = Fn27771(m, e)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + n
	q = 1000
	Z = base.I64_div_s(Y, q)
	g = base.F64_convert_i64_s(X*q + Z)
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < T {
		d = b
		goto b
	}
	r = float64(1.838821689216e+17)
	if base.F64_gt(g, r) != 0 {
		goto j
	}
	s = float64(-1.84303902528e+17)
	if base.F64_lt(g, s) != 0 {
		goto k
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	i = U
	j = g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	V = i&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(V)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(W)
	d = b
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if h != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	Q = P & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(Q)
	goto i
m:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32))(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = b
	goto b
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if o&16 != 0 {
		i = o
		j = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = b
	goto b
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if p&16 != 0 {
		i = p
		j = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = b
	goto b
}
func Fn23117(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, d, f, h, j, l, o, q, s, u, w, y, A, C, E, G
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I, K, N, P, R, T, V, X, Z, ab, ad, af, ah, aj, al, an
	*(*int32)(unsafe.Add(a, uint32(l0)+1852)) = 23912400
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23912544
	b = Fn26714(m, l0+2048)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26714(m, l0+1984)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn26714(m, l0+1920)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26714(m, l0+1856)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1588)) = 23912400
	j = Fn26714(m, l0+1784)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26714(m, l0+1720)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26714(m, l0+1656)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26714(m, l0+1592)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1324)) = 23912400
	s = Fn26714(m, l0+1520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26714(m, l0+1456)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26714(m, l0+1392)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26714(m, l0+1328)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1060)) = 23912400
	A = Fn26714(m, l0+1256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26714(m, l0+1192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26714(m, l0+1128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26714(m, l0+1064)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+796)) = 23912400
	I = Fn26714(m, l0+992)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26714(m, l0+928)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26714(m, l0+864)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26714(m, l0+800)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = 23912400
	R = Fn26714(m, l0+728)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26714(m, l0+664)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26714(m, l0+600)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26714(m, l0+536)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 23912400
	Z = Fn26714(m, l0+464)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26714(m, l0+400)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26714(m, l0+336)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26714(m, l0+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23912400
	ah = Fn26714(m, l0+200)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26714(m, l0+136)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26714(m, l0+72)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn26714(m, l0+8)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		return l0
	}
a:
	return 0
}
func Fn23528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, E, c, q, F, r, G, s, d, e, t, u, v, j, k, w int32
	var H, x, f, I, J, y, z, K, A, L, g, N, b, B, l, O int32
	var P, Q, n, h, C, o, R, S, T, p, U, V, W, D int32
	i = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	if l1 == i {
		goto b
	}
	if l2 < 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if q != 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if r != 0 {
		goto g
	}
h:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if l2 == s {
		b = i
		goto c
	}
	d = 0
	e = i
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if d != 0 {
		goto j
	}
	j = 0
k:
	k = t + j<<4 + 16
	w = j
l:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	x = 1
	f = w + x
	switch H - x {
	case 0:
		b = e
		goto c
	default:
		k = k + 16
		w = f
		goto l
	case 4:
		goto m
	}
b:
	m.G0 = c + 16
	return
e:
	Fn26453(m, q)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto f
	}
a:
	return
g:
	Fn26453(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
c:
	if l2 <= b {
		goto b
	}
	B = l2 - b
	if B&1 != 0 {
		goto n
	}
	n = b
o:
	if B == 1 {
		goto b
	}
	h = l1 + n<<2
	C = l2 - n
p:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if p != 0 {
		goto s
	}
d:
	D = C - 2
	if D != 0 {
		h = h + 8
		C = D
		goto p
	}
	goto b
t:
	b = g
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(t+d<<4)+12))
	if d < u {
		goto u
	}
	v = d
v:
	j = v
	goto k
u:
	v = u
	goto v
m:
	if f-1 <= -2 {
		b = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+e<<2)))
	Fn23525(m, l0, f, I, c+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if y == 0 {
		goto w
	}
	A = y
x:
	Fn26450(m, A, f, 1, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = e + 1
	if l2 <= g {
		b = g
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N <= 0 {
		d = f
		e = g
		goto i
	}
	goto t
w:
	z = Fn26433(m, 15621, 15622, 0, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = z
	A = z
	goto x
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1+b<<2)))
	if l != 0 {
		goto y
	}
z:
	n = b + 1
	goto o
y:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.T0[P].(func(*base.Module, int32))(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto z
q:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.T0[S].(func(*base.Module, int32))(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32))(m, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, R, c, k, S, l, n, T, U, e, V, o, W, b, X, Y int32
	var x, Z, p, aa, y, h, i, z, ab, q, j, r, A, B, C, f int32
	var ac, D, ad, s, t, E, F, u, G, v, H, I, J, K, L, g int32
	var ae, d, af, w, ag, ah, ai, aj, ak, N, al, am, an, ao, ap, aq int32
	var ar, as, at, au, O, av, aw, ax, ay, az, aA, aB, aC, aD, aE, P int32
	var aF int32
	var aG int64
	_, _, _, _, _, _, _ = am, ar, at, av, ax, az, aD
	Q = 0
	R = m.G0
	c = R - 864
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+2116)) = uint8(Q)
	k = Fn23125(m, c+128, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = l0 + 4
	n = 0
e:
	T = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[135])))
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 24309316
	e = Fn26773(m, c, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = c - -64
	W = m.G0
	b = W - 96
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	x = Fn26443(m, Y, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if x != 0 {
		O = x
		goto c
	}
	p = 0
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if y < p {
		goto f
	}
	h = y >> 5
g:
	i = 5
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if z&1 != 0 {
		g = 255
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = base.I32_extend16_s(z)
	if q < 0 {
		goto h
	}
	j = q >> 5
i:
	if p < j {
		goto j
	}
	r = j
k:
	A = j - r
	if h < A {
		goto l
	}
	B = A
m:
	C = 0
	if C <= h {
		goto n
	}
	f = C
o:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = 23893892
	ad = base.B2i32(f < i)
	s = base.B2i32(i < f) - ad
	if f < i {
		goto p
	}
	t = i
q:
	if t <= 0 {
		g = s
		goto b
	}
	if q&2 != 0 {
		goto r
	}
	E = ac
s:
	F = r<<1 + E
	if F == D {
		g = s
		goto b
	}
	u = F
	G = t + 1
	v = D
t:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if H == I {
		goto u
	}
	g = int32(uint32(H-I)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23893892
	if base.I32_extend8_s(g) != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 23893904
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24309316
	aG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	Fn26754(m, b+24, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26722(m, o, b+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn26714(m, b+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
x:
	m.G0 = b + 96
	ax = Fn26720(m, c - -64, o)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26714(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn23870(m, c - -64, k, 0, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn23751(m, l, k, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn26714(m, c - -64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = n + 1
	if P != 8 {
		l = l + 264
		n = P
		goto e
	}
	Fn23116(m, k)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		m.G0 = c + 864
		return
	}
a:
	return
c:
	av = Fn26720(m, o, O)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
f:
	h = aa
	goto g
h:
	j = ab
	goto i
j:
	r = p
	goto k
l:
	B = h
	goto m
n:
	f = B
	goto o
p:
	t = f
	goto q
r:
	E = e + 6
	goto s
u:
	J = 2
	K = 1
	L = G - K
	if K < L {
		u = u + J
		G = L
		v = v + J
		goto t
	}
	g = s
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23893892
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = b + 24
	af = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	w = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if w == 0 {
		goto y
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(w+10))))
	if ah != 0 {
		goto z
	}
	aj = 168
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 6
d:
	ak = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = Fn26443(m, ak, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26714(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	if N != 0 {
		O = N
		goto c
	}
	goto w
y:
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ag)
	goto d
z:
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto d
}
func Fn24532(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, N, e, t, C, O, P, Q, p, R, S, q, u, v, w, T int32
	var U, V, f, D, x, y, W, X, Y, b, E, Z, aa, ab, c, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, F, am, z, G, H, g, I int32
	var A, an, ao, ap, h, d, aq, ar, j, k, as, at, au, av, aw, ax int32
	var l int32
	var B, n, J, K, L, o, i, r float64
	s = 0
	N = m.G0
	e = N - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == s {
		l = s
		goto b
	}
	C = 0
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if O <= C {
		p = C
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+0)))
	p = Q
i:
	B = *(*float64)(unsafe.Add(a, uint32(p)))
	if l2 == 0 {
		goto d
	}
	if base.F64_ne(l1, B) != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	j = R
	r = B
	k = S
e:
	as = *(*int32)(unsafe.Add(a, uint32(k)+68))
	at = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if as != at {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+72))
	av = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if au != av {
		goto f
	}
	aw = Fn24532(m, l0, r, 0, l3, l4, l5)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	l = aw
b:
	m.G0 = e + 16
	return l
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	*(*float64)(unsafe.Add(a, uint32(l3))) = r
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	l = 1
	goto b
d:
	if base.F64_gt(l1, B) == 0 {
		l = s
		goto b
	}
	q = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = v - 1
	if w < q {
		f = q
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if T <= w {
		f = q
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U+w<<2)))
	f = V
g:
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_eq(n, l1) != 0 {
		goto j
	}
	D = q
k:
	if D != 0 {
		d = f
		i = n
		goto a
	}
	if base.F64_gt(l1, n) != 0 {
		goto l
	}
	if v < 2 {
		d = f
		i = n
		goto a
	}
	g = v - 2
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	A = 0
	if g < A {
		h = A
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if an <= g {
		h = A
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+g<<2)))
	h = ap
h:
	o = *(*float64)(unsafe.Add(a, uint32(h)))
	if g <= 0 {
		d = h
		i = o
		goto a
	}
	if base.F64_gt(l1, o) != 0 {
		d = h
		i = o
		goto a
	}
	if base.B2i32(l2 != 0)&base.F64_eq(l1, o) == 0 {
		g = g - 1
		goto m
	}
	d = h
	i = o
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = aq
	r = i
	k = ar
	goto e
j:
	D = l2
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if x == 0 {
		d = f
		i = n
		goto a
	}
	y = 0
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if W <= y {
		b = y
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+0)))
	b = Y
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if Z <= 1 {
		c = 0
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	c = ab
o:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	ag = m.T0[af].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, b, l1, ac, ad, l2, e+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	F = m.T0[al].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, c, l1, ai, aj, l2, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if ag|F == 0 {
		l = y
		goto b
	}
	J = *(*float64)(unsafe.Add(a, uint32(e)+8))
	K = *(*float64)(unsafe.Add(a, uint32(e)))
	z = base.B2i32(F == 0) | base.F64_gt(J, K)
	if z != 0 {
		goto p
	}
	G = c
q:
	if z != 0 {
		goto r
	}
	L = K
s:
	if z != 0 {
		goto t
	}
	H = b
u:
	j = G
	r = L
	k = H
	goto e
c:
	return 0
p:
	G = b
	goto q
r:
	L = J
	goto s
t:
	H = c
	goto u
}
func Fn24888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var q, r, b, T, U, V, W, X, Y, Z, aa, ab, g, h, ac, i int32
	var s, c, t, u, v, d, e, ad, ae, w, x, y, af, ag, ah, j int32
	var k, ai, z, A, l, B, C, D, E, aj, F, f, G, H, ak, al int32
	var I, J, am, an, ao, n, K, ap, L, aq, o, N, ar, O, p, P int32
	var Q, R, S, as int32
	_, _, _ = af, ak, am
	q = 0
	r = m.G0
	b = r + -64
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	if q < T {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U != 0 {
		goto f
	}
g:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aa != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if n < 0 {
		goto i
	}
	K = n >> 5
j:
	if uint32(l4) < uint32(K) {
		goto k
	}
	o = 65535
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	if N == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = N
m:
	p = ar + O&65535*12
	P = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if o == P {
		goto n
	}
	if uint32(o) < uint32(P) {
		goto a
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	if Q != 0 {
		O = Q
		goto m
	}
a:
	m.G0 = b - -64
	return
f:
	V = *(*int32)(unsafe.Add(a, uint32(l5)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, l4-l3, l1, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < Z {
		goto a
	}
	goto g
c:
	return
d:
	Fn24888(m, l0, R, l2, l3, l4+S, l5, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if g < 0 {
		goto o
	}
	h = g >> 5
p:
	if uint32(h) <= uint32(l4) {
		d = 65535
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if g&2 != 0 {
		goto q
	}
	i = ac
r:
	s = i + l4<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if c&63488 != 55296 {
		d = c
		goto b
	}
	if c&1024 == 0 {
		goto s
	}
	if l4 <= 0 {
		d = c
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(s-2))))
	if v&64512 != 55296 {
		d = c
		goto b
	}
	d = c + v<<10 - 56613888
b:
	e = d
t:
	ad = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	if uint32(e) <= 65535 {
		goto u
	}
	if 1114111 < uint32(e) {
		goto v
	}
	ae = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(ae)
	w = e&1023 | -9216
	x = 8
	y = 66
w:
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(y)
v:
	af = Fn26768(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if j < 0 {
		goto x
	}
	k = j >> 5
y:
	if 0 < k {
		goto z
	}
	I = l1
A:
	if uint32(e) < 65536 {
		goto B
	}
	J = 2
C:
	am = Fn26714(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	R = I
	S = J
	goto d
o:
	h = ab
	goto p
q:
	i = l2 + 6
	goto r
s:
	t = l4 + 1
	if t == h {
		d = c
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(i+t<<1))))
	if u&64512 != 56320 {
		d = c
		goto b
	}
	e = c<<10 + u - 56613888
	goto t
u:
	w = e
	x = 6
	y = 34
	goto w
x:
	k = ah
	goto y
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j&2 != 0 {
		goto D
	}
	z = ai
E:
	A = l1
	l = q
F:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	if B == 0 {
		goto e
	}
	C = 1
	D = l + C
	E = int32(*(*uint16)(unsafe.Add(a, uint32(z+l<<(uint(C)%32)))))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = B
G:
	f = aj + F&65535*12
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if E == G {
		goto H
	}
	if uint32(E) < uint32(G) {
		goto e
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if H != 0 {
		F = H
		goto G
	}
e:
	ak = Fn26714(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	goto a
D:
	z = r + -58
	goto E
I:
	I = f
	goto A
H:
	if D != k {
		A = f
		l = D
		goto F
	}
	goto I
B:
	J = 1
	goto C
i:
	K = ao
	goto j
k:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if n&2 != 0 {
		goto J
	}
	L = ap
K:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l4<<1+L))))
	o = aq
	goto l
J:
	L = l2 + 6
	goto K
n:
	R = p
	S = 1
	goto d
}
func Fn26219(m *base.Module) int32 {
	a := m.M
	var J, d, K, L, o, N, O, P, Q, R, p, q, r, s, t, u int32
	var S, v, e, k, T, w, f, l, g, b, U, V, W, X, Y, Z int32
	var x, aa, y, ab, ac, h, z, A, B, C, D, ad, E, i, n, ae int32
	var F, j, G, af, H, ag, ah, ai, aj, I, ak, c, al int32
	J = m.G0
	d = J - 16
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, _consts[136]))
	if K != 0 {
		goto f
	}
g:
	Q = *(*int32)(unsafe.Add(a, _consts[137]))
	if Q != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	H = *(*int32)(unsafe.Add(a, _consts[137]))
	if H == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn26438(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 0
b:
	aj = 0
	*(*uint16)(unsafe.Add(a, _consts[138])) = uint16(aj)
	I = *(*int32)(unsafe.Add(a, _consts[139]))
	if I != 0 {
		goto j
	}
k:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(c)
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[144])) = c
	al = *(*int32)(unsafe.Add(a, _consts[137]))
	return base.B2i32(al == c)
f:
	Fn26561(m, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[136]))
	if o == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 0
	O = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27846(m, O)
	a = m.M
	Fn26195(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
m:
	goto g
a:
	return 0
l:
	N = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27846(m, N)
	a = m.M
	goto m
h:
	Fn26561(m, 25709448)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 1
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	q = *(*int32)(unsafe.Add(a, _consts[137]))
	r = d + 12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = s + 1
	u = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if u <= t {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	v = 12
	e = S + s*v + v
	k = t
p:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= T {
		goto q
	}
	w = k + 1
	if w < u {
		e = e + 12
		k = w
		goto p
	}
	f = 0
c:
	if f == 0 {
		goto r
	}
	l = f
	g = 0
s:
	b = *(*int32)(unsafe.Add(a, uint32(l)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == 0 {
		goto t
	}
	h = g + 1
d:
	z = *(*int32)(unsafe.Add(a, _consts[137]))
	A = d + 12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = B + 1
	D = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if D <= C {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	E = 12
	i = ad + B*E + E
	n = C
v:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= ae {
		goto w
	}
	F = n + 1
	if F < D {
		i = i + 12
		n = F
		goto v
	}
	j = 0
e:
	if j != 0 {
		l = j
		g = h
		goto s
	}
	G = 0
	if p&base.B2i32(G < h) != 0 {
		p = G
		goto n
	}
r:
	af = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn27846(m, af)
	a = m.M
	goto i
o:
	f = 0
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	f = e
	goto c
t:
	V = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn26454(m, V, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y != 0 {
		h = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if x != 0 {
		goto x
	}
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto z
	}
A:
	Fn25474(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = g
	goto d
x:
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto y
z:
	Fn26423(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto A
u:
	j = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	j = i
	goto e
j:
	Fn25474(m, I)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = 0
	goto k
}
func Fn26262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, u, L, b, c, N, O, P, l, g, Q, R, S, T, v, U int32
	var V, w, n, x, W, y, X, Y, Z, o, h, p, e, i, z, A int32
	var B, C, q, d, r, f, D, s, E, F, j, k, G, H, aa, I int32
	var ab, J, t int32
	var ac, ad, ae int64
	K = l3
	u = 0
	L = m.G0
	b = L - 256
	m.G0 = b
	c = Fn25472(m, 84)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
a:
	m.G0 = b + 256
	return
b:
	return
f:
	O = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	ac = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	base.MemoryFill(m, c, int32(0), int32(84))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(P)
	l = u
	g = u
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto d
	}
	if int32(1)<<(uint(l)%32)&63104 == 0 {
		goto h
	}
i:
	v = l + 1
	if v != 20 {
		l = v
		g = g + 4
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < U {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 0 {
		goto j
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto a
	}
	n = 0
k:
	x = *(*int32)(unsafe.Add(a, uint32(w+n)))
	if x != 0 {
		goto l
	}
m:
	y = n + 4
	if y != 80 {
		n = y
		goto k
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(K)
	o = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h == o {
		t = o
		goto e
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if p == 0 {
		t = o
		goto e
	}
	e = 8623145
	i = 24288916
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p&255 == z {
		goto o
	}
	if p < base.I32_extend8_s(z) {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if J != 0 {
		e = J
		i = i + 8
		goto n
	}
p:
	t = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(t)
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	S = Fn26226(m, R, b+32, b, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+c))) = S
	goto i
l:
	Fn26224(m, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto m
o:
	A = Fn28022(m, e)
	a = m.M
	if A == 0 {
		goto r
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B == 0 {
		goto s
	}
	C = 1
	q = e + C
	d = h
	r = A - C
	f = B
t:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != D {
		j = d
		k = f
		goto c
	}
	if D == 0 {
		j = d
		k = f
		goto c
	}
	if r == 0 {
		j = d
		k = f
		goto c
	}
	s = 1
	E = d + s
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if F != 0 {
		q = q + s
		d = E
		r = r - s
		f = F
		goto t
	}
	j = E
	k = 0
c:
	G = j
	H = k
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = H - aa
v:
	if I != 0 {
		goto q
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(c)+81)) = uint8(ab)
	goto a
r:
	I = 0
	goto v
s:
	G = h
	H = 0
	goto u
}
func Fn26568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, T, z, U, V, W, b, X, h, A, c, Y, i, Z, B int32
	var j, k, C, d, l, n, D, E, o, p, F, G, H, e, q, I int32
	var aa, J, r, s, K, L, t, N, O, P, f, u, g, Q, v, R int32
	var w, S, ab int32
	if l0 < 64976 {
		goto c
	}
	x = 30
	if uint32(l0) < 65008 {
		c = x
		goto a
	}
	if 1114111 < uint32(l0) {
		goto c
	}
	y = 65534
	if l0&y == y {
		c = x
		goto a
	}
c:
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l0) {
		b = 4756
		goto b
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[152]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+V<<1)+uint32(_consts[153]))))
	b = l0&31 + W<<2
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[153]))))
	h = X & 31
	if h == 18 {
		goto g
	}
	if 32 < uint32(h) {
		i = 8641315
		goto h
	}
	c = h
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[154])))
	i = Y
h:
	if l2 != 0 {
		goto i
	}
	j = l1
	k = 0
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if C != 0 {
		goto k
	}
	e = j
	q = k
	I = 3
l:
	if q&65535 != 0 {
		goto m
	}
	r = e
	s = 0
n:
	if l0 != 0 {
		goto o
	}
	f = 4
p:
	if s&65535 == 0 {
		goto d
	}
	u = l0
	g = f
	Q = s
q:
	v = u & 15
	if uint32(v) < 10 {
		goto r
	}
	R = v + 55
s:
	*(*uint8)(unsafe.Add(a, uint32(g+(r-1)))) = uint8(R)
	w = Q - 1
	S = u >> 4
	if base.B2i32(S == 0)&base.B2i32(g < 2) != 0 {
		goto t
	}
	if w&65535 != 0 {
		u = S
		g = g - 1
		Q = w
		goto q
	}
t:
	if w&65535 == 0 {
		goto d
	}
	ab = 62
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(ab)
d:
	return (f + I) & 65535
e:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[153]))))
	b = l0&31 + T<<2
	goto b
f:
	if uint32(l0) < 56320 {
		goto u
	}
	z = 0
v:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+z)+uint32(_consts[153]))))
	b = l0&31 + U<<2
	goto b
u:
	z = 640
	goto v
g:
	if l0&-1024 == 55296 {
		goto w
	}
	A = 32
x:
	c = A
	goto a
w:
	A = 31
	goto x
i:
	Z = 60
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(Z)
	B = 1
	j = l1 + B
	k = l2 - B
	goto j
k:
	d = j
	l = k
	n = 1
	D = C
y:
	if l&65535 != 0 {
		goto z
	}
	o = d
	p = 0
A:
	F = 1
	G = n + F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+G&65535-F))))
	if H != 0 {
		d = o
		l = p
		n = G
		D = H
		goto y
	}
	e = o
	q = p
	I = n + 3
	goto l
z:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	E = 1
	o = d + E
	p = l - E
	goto A
m:
	aa = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aa)
	J = 1
	r = e + J
	s = q - J
	goto n
o:
	K = 0
	L = l0
B:
	t = K + 1
	N = L >> 4
	if N != 0 {
		K = t
		L = N
		goto B
	}
	O = 4
	if uint32(t) <= uint32(O) {
		goto C
	}
	P = t
D:
	f = P
	goto p
C:
	P = O
	goto D
r:
	R = v | 48
	goto s
}
func Fn26775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, y, c, q, z, b, d, A, g, B, C, i, D, E, F, G int32
	var H, I, r, J, j, K, L, N, k, O, P, Q, R, S, T, e int32
	var l, U, V, W, f, X, Y, s, t, u, v, n, Z, w, o, x int32
	var aa, ab, ac, ad, p, ae, af, ag int32
	_, _, _, _, _, _, _ = B, D, H, L, O, S, ac
	h = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	q = c + 12
	z = m.G0
	b = z - 48
	m.G0 = b
	d = c + 8
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if h < A {
		goto j
	}
	g = l3 & 224
	if g == 0 {
		goto e
	}
	if l1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	f = 0
b:
	m.G0 = b + 48
	if f == 0 {
		goto k
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch Y {
	case 0:
		o = 9357320
		goto c
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = 0
	goto b
e:
	if l1 != 0 {
		f = l1
		goto b
	}
	if g != 64 {
		goto n
	}
	if l2 != 0 {
		goto o
	}
	k = 0
	O = Fn25594(m, b+12, 9357320, k, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
p:
	Q = Fn25406(m, b+12, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn25590(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = Q
d:
	l = *(*int32)(unsafe.Add(a, uint32(q)))
	if l != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	f = e
	goto b
f:
	e = 0
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto f
n:
	if g != 32 {
		goto t
	}
	r = Fn25472(m, 116)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto f
t:
	if g != 0 {
		goto s
	}
	if l2 != 0 {
		goto v
	}
	i = 0
	D = Fn25594(m, b+12, 9357320, i, i, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
w:
	F = Fn25401(m, b+12, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn25590(m, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = F
	goto d
v:
	B = Fn25595(m, b+12, l2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto w
	}
a:
	return
u:
	j = Fn25407(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 24328796
	e = j
	goto d
o:
	L = Fn25595(m, b+12, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[V].(func(*base.Module, int32))(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto r
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto x
	}
h:
	m.G0 = c + 16
	return
k:
	Fn26696(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
i:
	aa = Fn26941(m, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26767(m, l0, aa, l3, f, 18133)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
c:
	x = o
	goto i
l:
	o = l2 + 19
	goto c
m:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t != 0 {
		o = t
		goto c
	}
	u = 9357320
	v = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if v != 0 {
		goto y
	}
	n = u
z:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z == 64 {
		goto A
	}
	w = n
B:
	x = w
	goto i
y:
	n = v
	goto z
A:
	w = u
	goto B
x:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m.T0[af].(func(*base.Module, int32))(m, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn26901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, r, c, d, s, t, u, v, w, x, y, i, k, o, z, A int32
	var b, f, l, p, B, C, D, E, F, n, G, g, h, q, H, I int32
	var e int32
	j = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d&-2 == 8 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		e = j
		goto a
	}
	if l1 == 0 {
		goto f
	}
	if 0 <= l2 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = j
a:
	m.G0 = c + 32
	return e
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, c+16, l0, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = Fn26900(m, s, c+16, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = w
		goto a
	}
c:
	return 0
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&-268435456 == 1610612736 {
		goto j
	}
	if 268435455 < uint32(d) {
		goto k
	}
	if d != 0 {
		goto l
	}
	n = 24327680
m:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	g = n + 4
	h = G
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	q = 1
	Fn26706(m, l1, q, c+12, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	e = q
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	e = 1
	goto a
g:
	if l2 != 0 {
		goto i
	}
	goto d
f:
	if l2 != 0 {
		goto h
	}
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	e = j
	goto a
j:
	k = d & 268435455
	o = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if k < o {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b = A + (k-o)<<1
o:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if f&64512 != 56320 {
		goto p
	}
	if uint32(f) <= 57326 {
		goto q
	}
	if uint32(f) <= 57342 {
		goto r
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	g = b + 6
	h = D | E<<16
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b = z + k<<1
	goto o
p:
	l = 0
s:
	p = l + 2
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b+l))))
	if B != 0 {
		l = p
		goto s
	}
	g = b
	h = (p - 2) >> 1
	goto b
q:
	g = b + 2
	h = f & 1023
	goto b
r:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	g = b + 4
	h = C | f<<16 + 537985024
	goto b
l:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	n = F + d<<2
	goto m
}
func Fn27103(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, e, c, s, b, h, t, u, i, v, w, j, x, y, k int32
	var z, A, l, B, C, f, n, o, D, g, p int32
	var q, E, F, G, H, I, J, K, L int64
	if l0 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if r == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if d == 0 {
		goto e
	}
	b = Fn28044(m, d+100)
	a = m.M
	if b == 0 {
		goto c
	}
	q = -1
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	E = *(*int64)(unsafe.Add(a, uint32(l0)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if j != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 773247492
	f = *(*int32)(unsafe.Add(a, uint32(l0)+568))
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(n)%32)) ^ base.I32_rotr(f, n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if o != 0 {
		goto p
	}
q:
	g = d + 12
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(p)%32)) ^ base.I32_rotr(g, p)
	return b
c:
	return 0
e:
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(96)))
	c = Fn28044(m, e)
	a = m.M
	if c == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if s&3 == 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), e)
d:
	return c
a:
	Fn28045(m, b)
	a = m.M
	goto c
f:
	t = Fn27113(m, h, b+68, l0, 8437337)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	goto g
b:
	return 0
h:
	v = Fn27113(m, i, b+72, l0, 8538188)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto a
	}
	goto i
j:
	x = Fn27113(m, j, b+76, l0, 8835966)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	goto k
l:
	z = Fn27113(m, k, b+80, l0, 8716050)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto a
	}
	goto m
n:
	B = Fn27113(m, l, b+84, l0, 8455869)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto a
	}
	goto o
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	base.MemoryCopy(m, b+100, D, o)
	goto q
}
func Fn27128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, D, c, Y, d, e, Z, aa, ab, ac, ad, ae, af, n int32
	var E, ag, ah, o, F, G, H, I, J, ai, f, g, p, q, K, r int32
	var L, N, s, h, i, j, t, u, v, k, l, O, P, w, Q, R int32
	var S, x, y, aj, ak, T, al, am, an, z, U, V, A, B, ao, C int32
	var ap, aq, ar, as int32
	_ = ak
	W = m.G0
	b = W - 304
	m.G0 = b
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+400)))
	if X == 3 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	z = am + an*20
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if U == 1 {
		goto l
	}
	V = 4
m:
	A = *(*int32)(unsafe.Add(a, uint32(z+V)))
	B = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if B != 0 {
		goto n
	}
o:
	C = 9193371
p:
	if U == 1 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ap == 0 {
		goto c
	}
	aq = Fn28015(m, A, l1)
	a = m.M
	if aq == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	Fn27259(m, l0+724, 9298529, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	m.G0 = b + 304
	return
k:
	D = 48
	c = b + D
	Y = m.G0
	d = Y - D
	m.G0 = d
	e = l0 + 400
	if e == 0 {
		goto e
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if Z != 3 {
		goto e
	}
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if aa != 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if ab == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 403
	ac = Fn27381(m, c, 255, 8560018, d+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = ac
q:
	if n < 0 {
		goto g
	}
	if n < 255 {
		goto b
	}
g:
	if c != 0 {
		goto r
	}
b:
	T = 48
	m.G0 = d + T
	*(*int32)(unsafe.Add(a, uint32(b))) = b + T
	Fn27259(m, l0+724, 9298771, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
e:
	E = 0
	ag = Fn12037(m, e, E, E, c, 255, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto g
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 402
	ae = Fn27381(m, c, 255, 8580673, d)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		n = ae
		goto q
	}
a:
	return
r:
	o = 9139163
	F = 254
	if (c^o)&3 != 0 {
		goto s
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	if G == 0 {
		goto t
	}
	H = b + 49
	I = 253
	J = 9139164
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if ai == 0 {
		h = H
		i = J
		j = I
		goto h
	}
	f = H
	g = J
	p = I
u:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	K = -2139062144
	if (16843008-q|q)&K != K {
		t = f
		u = g
		v = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	r = 4
	L = f + r
	N = g + r
	s = p - r
	if 3 < uint32(s) {
		f = L
		g = N
		p = s
		goto u
	}
	h = L
	i = N
	j = s
h:
	if j == 0 {
		x = h
		y = i
		goto j
	}
	t = h
	u = i
	v = j
i:
	k = t
	l = u
	O = v
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(P)
	if P == 0 {
		x = k
		y = l
		goto j
	}
	w = 1
	Q = k + w
	R = l + w
	S = O - w
	if S != 0 {
		k = Q
		l = R
		O = S
		goto v
	}
	x = Q
	y = R
j:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aj)
	ak = Fn28022(m, y)
	a = m.M
	goto b
s:
	h = c
	i = o
	j = F
	goto h
t:
	t = c
	u = o
	v = F
	goto i
l:
	V = 8
	goto m
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ao != 0 {
		C = B
		goto p
	}
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn27259(m, l0+724, 9298581, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn27241(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, h, F, G, H, p, I, J, i, K, L, N, O, q, P int32
	var r, k, s, l, f, g, t, u, v, Q, w, R, x, d, S, y int32
	var T, z, e, U, A, n, o, V, W, X, Y, Z, aa, ab, ac, B int32
	var C, ad, ae, af, ag, ah, ai, j, aj, ak, al, D, c int32
	E = m.G0
	b = E - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = h
	F = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if h < F {
		goto j
	}
	p = -1
k:
	if p != 0 {
		goto c
	}
l:
	I = Fn27219(m, b+8, 4, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i <= 3 {
		goto m
	}
	q = i - 4
	P = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if P-r < q {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	switch X - 65 {
	case 0:
		goto o
	default:
	case 13:
		goto p
	case 18:
		goto q
	case 34:
		goto r
	case 35:
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = h + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+h))))
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(H)
	p = 0
	goto k
a:
	return 0
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(b)+15)))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	Fn27228(m, l0, 8958154, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn27148(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27109(m, l0, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	c = -2
	goto b
n:
	k = 0
	s = q + r
	l = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if uint32(s) <= uint32(l) {
		n = k
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	g = s - f
	t = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if f < t {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
u:
	if uint32(g) <= uint32(l) {
		n = k
		goto d
	}
	x = l
v:
	d = x << 1
	if 0 < d {
		goto w
	}
x:
	if uint32(d) < uint32(g) {
		goto e
	}
	if d <= 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	y = Fn28047(m, S, d)
	a = m.M
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = y
	o = 0
h:
	if o == 0 {
		c = k
		goto b
	}
	Fn27148(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27109(m, l0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	c = -2
	goto b
d:
	o = n
	goto h
s:
	if f <= 0 {
		goto u
	}
	u = t - f
	if u != 0 {
		goto y
	}
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = Q - w
	R = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = R - w
	goto t
y:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, v, f+v, u)
	goto z
w:
	if uint32(d) < uint32(g) {
		x = d
		goto v
	}
	goto x
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	z = T
A:
	e = z - -8192
	if 0 < e {
		goto B
	}
C:
	if uint32(e) < uint32(g) {
		goto f
	}
	if e <= 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	A = Fn28047(m, U, e)
	a = m.M
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = A
	o = 0
	goto h
B:
	if uint32(e) < uint32(g) {
		z = e
		goto A
	}
	goto C
f:
	Fn27260(m, l0+724, 9315895)
	a = m.M
	n = -1
	goto d
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if af != 1 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if ag != 1 {
		goto i
	}
	c = -2
	goto b
p:
	C = 0
	ad = Fn27237(m, l0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		c = C
		goto b
	}
	goto g
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if ac == 6 {
		goto D
	}
	B = 1
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = B
	c = -1
	goto b
q:
	aa = Fn27238(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto g
	}
	goto c
o:
	Y = Fn27236(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto g
	}
	goto c
D:
	B = 4
	goto E
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27222(m, l0, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = j
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if j < aj {
		goto F
	}
	D = -1
G:
	if D == 0 {
		goto l
	}
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = j + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+j))))
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(al)
	D = 0
	goto G
}
func Fn27285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var j, C, q, e, f, a, g, b, c, k, D, E, F, r, G, H int32
	var l, s, t, u, v, I, w, n, x, o, y, J, K, h, L, p int32
	var U, N, O, V, i, P, Q, z, A, B, R, S, T int32
	j = 0
	if j < l1 {
		goto f
	}
	T = l2
g:
	return T - l2
a:
	if l3 != 0 {
		goto h
	}
i:
	return -1
f:
	C = l0 + l1
	q = 1 - l2
	e = l0
	f = j
	a = l2
	g = j
	b = j
j:
	c = e + 1
	k = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if k != 61 {
		goto k
	}
	E = 0
	if g != 0 {
		w = f
		n = g
		x = b
		o = c
		y = E
		goto b
	}
	switch f - 2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		goto a
	}
n:
	if A != 0 {
		goto a
	}
	T = B
	goto g
d:
	if uint32(z) < uint32(C) {
		e = z
		f = A
		a = B
		g = R
		b = S
		goto j
	}
	goto n
e:
	if l3 < a+q {
		goto a
	}
	U = int32(uint32(p) >> 16)
	*(*uint8)(unsafe.Add(d, uint32(a))) = uint8(U)
	N = a + 1
	if uint32(h) < 2 {
		goto o
	}
	O = 0
p:
	if O == 0 {
		goto q
	}
	i = N
r:
	if h != 0 {
		goto s
	}
	if l3 < i+q {
		goto a
	}
	*(*uint8)(unsafe.Add(d, uint32(i))) = uint8(p)
	P = i + 1
	Q = 0
t:
	z = L
	A = 0
	B = P
	R = Q
	S = 0
	goto d
m:
	h = 2
	L = c
	p = b << 6
	goto e
b:
	J = y + x<<6
	K = w + 1
	if K == 4 {
		h = n
		L = o
		p = J
		goto e
	}
	z = o
	A = K
	B = a
	R = n
	S = J
	goto d
u:
	w = 3
	n = 1
	x = F
	o = e + 2
	y = E
	goto b
c:
	if 125 < uint32((l-1)&255) {
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(d, uint32(l)+uint32(_consts[157]))))
	if I < 0 {
		goto a
	}
	w = s
	n = t
	x = u
	o = v
	y = I
	goto b
k:
	D = k - 9
	if 23 < uint32(D) {
		l = k
		s = f
		t = g
		u = b
		v = c
		goto c
	}
	if int32(1)<<(uint(D)%32)&8388627 == 0 {
		l = k
		s = f
		t = g
		u = b
		v = c
		goto c
	}
	goto a
l:
	if uint32(C) <= uint32(c) {
		goto a
	}
	F = b << 6
	r = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	if r == 61 {
		goto u
	}
	G = r - 9
	if int32(1)<<(uint(G)%32)&8388627 != 0 {
		goto v
	}
	H = 0
w:
	if H != 0 {
		goto a
	}
	l = r
	s = 3
	t = 1
	u = F
	v = e + 2
	goto c
v:
	H = base.B2i32(uint32(G) <= 23)
	goto w
o:
	O = h
	goto p
q:
	if l3 < N+q {
		goto a
	}
	V = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(d, uint32(a)+1)) = uint8(V)
	i = a + 2
	goto r
s:
	P = i
	Q = h
	goto t
h:
	base.MemoryFill(m, l2, int32(0), l3)
	goto i
}
func Fn27380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, q, r, z, A, l, s, t, B, C, D, E, g, F int32
	var h, c, i, n, G, d, u, v, H, I, o, w, x, J, K, L int32
	var N, j, k, y, O, p int32
	e = l1
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 == 0 {
		c = e
		i = f
		goto d
	}
	if f <= 0 {
		c = e
		i = f
		goto d
	}
	if e == 0 {
		y = f
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		g = b
		goto f
	}
	if uint32(b) < uint32(q) {
		g = b
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if r == 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	if A != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b == l {
		goto b
	}
	s = b - l
	t = Fn27978(m, l, 1, s, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = t + C
	if s == t {
		goto b
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+20)) = uint8(D)
b:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	g = E
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
k:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = F - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if 0 < h {
		y = h
		goto e
	}
	c = 0
	i = h
d:
	n = base.B2i32(c != 0)
	if n < i {
		goto l
	}
m:
	if c == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u == 0 {
		j = d
		goto h
	}
	if uint32(d) < uint32(u) {
		j = d
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if v == 0 {
		goto n
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	if I != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d == o {
		goto c
	}
	w = d - o
	x = Fn27978(m, o, 1, w, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = x + K
	if x == w {
		goto c
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+20)) = uint8(L)
c:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j = N
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c)
o:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		goto p
	}
	if 0 <= k {
		goto g
	}
	p = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
g:
	return
e:
	Fn27379(m, l0, y, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = z + 1
	goto k
a:
	return
l:
	Fn27379(m, 32, i-n, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = H + 1
	goto o
p:
	p = k - 1
	goto i
}
func Fn27416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, b, g, n, o, p, q, B, k, C, h, r, s, D, l, t int32
	var E, e, c, F, i, G, H, I, u, J, f, d, K, j, L, N int32
	var O, v, w, P int32
	var Q, x, R, y, z, S, T, U, V, W, X, Y, Z, aa int64
	A = m.G0
	b = A + -64
	m.G0 = b
	if 191 < uint32((l2-65)&255) {
		Q = *(*int64)(unsafe.Add(a, uint32(l0+80)))
		if Q == 0 {
			g = l0 + 352
			n = *(*int32)(unsafe.Add(a, uint32(g)))
			if 129 <= uint32(n) {
				o = l0 - -64
				x = *(*int64)(unsafe.Add(a, uint32(o)))
				*(*int64)(unsafe.Add(a, uint32(o))) = x + 128
				p = l0 + 72
				R = *(*int64)(unsafe.Add(a, uint32(p)))
				*(*int64)(unsafe.Add(a, uint32(p))) = R + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(x)))
				q = l0 + 96
				Fn27415(m, l0, q)
				a = m.M
				B = *(*int32)(unsafe.Add(a, uint32(g)))
				k = B - 128
				*(*int32)(unsafe.Add(a, uint32(g))) = k
				if k != 0 {
					base.MemoryCopy(m, q, l0+224, k)
				} else {
				}
				C = *(*int32)(unsafe.Add(a, uint32(g)))
				h = C
			} else {
				h = n
			}
			r = l0 - -64
			y = *(*int64)(unsafe.Add(a, uint32(r)))
			z = y + base.I64_extend_i32_u(h)
			*(*int64)(unsafe.Add(a, uint32(r))) = z
			s = l0 + 72
			S = *(*int64)(unsafe.Add(a, uint32(s)))
			*(*int64)(unsafe.Add(a, uint32(s))) = S + base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y)))
			D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+356))))
			if D != 0 {
				*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
			} else {
			}
			*(*int64)(unsafe.Add(a, uint32(l0+80))) = -1
			l = l0 + 96
			t = 256 - h
			if t != 0 {
				base.MemoryFill(m, h+l, int32(0), t)
			} else {
			}
			Fn27415(m, l0, l)
			a = m.M
			T = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b))) = T
			U = *(*int64)(unsafe.Add(a, uint32(l0+8)))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
			V = *(*int64)(unsafe.Add(a, uint32(l0+16)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
			W = *(*int64)(unsafe.Add(a, uint32(l0+24)))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
			X = *(*int64)(unsafe.Add(a, uint32(l0+32)))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
			Y = *(*int64)(unsafe.Add(a, uint32(l0+40)))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
			Z = *(*int64)(unsafe.Add(a, uint32(l0+48)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
			aa = *(*int64)(unsafe.Add(a, uint32(l0+56)))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
			if l2 != 0 {
				base.MemoryCopy(m, l1, b, l2)
			} else {
			}
			E = m.G0
			e = E - 16
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
			c = 0
			for {
				F = *(*int32)(unsafe.Add(a, uint32(e)+12))
				i = 0
				*(*uint8)(unsafe.Add(a, uint32(F+c))) = uint8(i)
				G = *(*int32)(unsafe.Add(a, uint32(e)+12))
				*(*uint8)(unsafe.Add(a, uint32(G+c+1))) = uint8(i)
				H = *(*int32)(unsafe.Add(a, uint32(e)+12))
				*(*uint8)(unsafe.Add(a, uint32(H+c+2))) = uint8(i)
				I = *(*int32)(unsafe.Add(a, uint32(e)+12))
				*(*uint8)(unsafe.Add(a, uint32(I+c+3))) = uint8(i)
				u = c + 4
				if 64 != u {
					c = u
					continue
				}
				break
				break
			}
			J = m.G0
			f = J - 16
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
			d = 0
			for {
				K = *(*int32)(unsafe.Add(a, uint32(f)+12))
				j = 0
				*(*uint8)(unsafe.Add(a, uint32(K+d))) = uint8(j)
				L = *(*int32)(unsafe.Add(a, uint32(f)+12))
				*(*uint8)(unsafe.Add(a, uint32(L+d+1))) = uint8(j)
				N = *(*int32)(unsafe.Add(a, uint32(f)+12))
				*(*uint8)(unsafe.Add(a, uint32(N+d+2))) = uint8(j)
				O = *(*int32)(unsafe.Add(a, uint32(f)+12))
				*(*uint8)(unsafe.Add(a, uint32(O+d+3))) = uint8(j)
				v = d + 4
				if 256 != v {
					d = v
					continue
				}
				break
				break
			}
			w = 0
		} else {
			w = -1
		}
		m.G0 = b - -64
		return w
	}
	Fn27549(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aw, b, i, x, R, ax, S, ay, az, T, aA, y, aB, aC, U int32
	var l, z, A, V, aD, W, aE, aF, aG, B, aH, aI, X, n, C, D int32
	var Y, aJ, aK, aL, aM, E, aN, aO, Z, F, f, o, aP, aQ, aR, aS int32
	var aa, G, p, aT, aU, aV, aW, ab, H, q, aX, aY, aZ, a0, ac, I int32
	var a1, c, J, r, ad, ae, a2, af, K, ag, ah, s, a3, ai, aj, ak int32
	var L, a4, d, N, O, t, al, am, a5, an, P, ao, ap, u, a6, aq int32
	var ar, as, at, a7, j, g, a8, v, a9, ba, bb, au, bc, k, h, bd int32
	var w, be, bf, bg, av, e int32
	var bh, bi, bj, bk, bl, bm, bn, bo int64
	Q = 0
	aw = m.G0
	b = aw - 1664
	m.G0 = b
	i = l2
	x = Q
b:
	R = b + 128 + x
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	S = i + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	az = ax | ay<<8&3840
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(az)
	T = 2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i+T))))
	y = 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aC = aA<<(uint(y)%32) | int32(uint32(aB)>>(uint(y)%32))
	*(*uint16)(unsafe.Add(a, uint32(R+T))) = uint16(aC)
	U = x + y
	if U != 512 {
		i = i + 3
		x = U
		goto b
	}
	l = b + 642
	z = 0
c:
	A = l2 + z
	V = A + 385
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = 384
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(A+W))))
	aF = aD<<8&3840 | aE
	*(*uint16)(unsafe.Add(a, uint32(l-2))) = uint16(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A+386))))
	B = 4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aI = aG<<(uint(B)%32) | int32(uint32(aH)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aI)
	X = z + 3
	if X != W {
		l = l + B
		z = X
		goto c
	}
	n = b + 1154
	C = 0
d:
	D = l2 + C
	Y = D + 769
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D+768))))
	aL = aJ<<8&3840 | aK
	*(*uint16)(unsafe.Add(a, uint32(n-2))) = uint16(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(D+770))))
	E = 4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aO = aM<<(uint(E)%32) | int32(uint32(aN)>>(uint(E)%32))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aO)
	Z = C + 3
	if Z != 384 {
		n = n + E
		C = Z
		goto d
	}
	F = Q
e:
	f = -1
	o = b + 128 + F
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if 3328 < uint32(aP) {
		e = f
		goto a
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if 3328 < uint32(aQ) {
		e = f
		goto a
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	if 3328 < uint32(aR) {
		e = f
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(o+6))))
	if 3328 < uint32(aS) {
		e = f
		goto a
	}
	aa = F + 8
	if aa != 512 {
		F = aa
		goto e
	}
	G = 0
f:
	p = b + 128 + G
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(p+512))))
	if 3328 < uint32(aT) {
		e = f
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(p+514))))
	if 3328 < uint32(aU) {
		e = f
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(p+516))))
	if 3328 < uint32(aV) {
		e = f
		goto a
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(p+518))))
	if 3328 < uint32(aW) {
		e = f
		goto a
	}
	ab = G + 8
	if ab != 512 {
		G = ab
		goto f
	}
	H = 0
g:
	q = b + 128 + H
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(q+1024))))
	if 3328 < uint32(aX) {
		e = f
		goto a
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(q+1026))))
	if 3328 < uint32(aY) {
		e = f
		goto a
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(q+1028))))
	if 3328 < uint32(aZ) {
		e = f
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(q+1030))))
	if 3328 < uint32(a0) {
		e = f
		goto a
	}
	ac = H + 8
	if ac != 512 {
		H = ac
		goto g
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	I = 0
	a1 = m.G0
	c = a1 - 256
	m.G0 = c
	Fn2148(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 32
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 584115552256
	J = I
	r = I
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if ad == J {
		goto i
	}
	af = ad
	K = J
j:
	ag = af - K
	ah = 1184 - r
	if uint32(ag) < uint32(ah) {
		goto k
	}
	s = ah
l:
	Fn27436(m, c, l2+r, K, s)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	ai = a3 + s
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ai
	aj = s + r
	if uint32(aj) < 1184 {
		J = ai
		r = aj
		goto h
	}
	Fn27441(m, c, b+96)
	a = m.M
	ak = 256
	Fn27550(m, c, ak)
	a = m.M
	m.G0 = c + ak
	L = 0
	a4 = m.G0
	d = a4 - 256
	m.G0 = d
	Fn2148(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+236)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 64
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = 309237645312
	N = base.I32_wrap_i64(int64(64))
	if N != 0 {
		goto m
	}
n:
	Fn27441(m, d, b)
	a = m.M
	as = 256
	Fn27550(m, d, as)
	a = m.M
	m.G0 = d + as
	at = b - -64
	Fn27451(m, l0, at, l2, b+32)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bo
	a7 = m.G0
	j = a7 - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = at
	g = 0
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+g))) = uint8(v)
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(a9+g+1))) = uint8(v)
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ba+g+2))) = uint8(v)
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(bb+g+3))) = uint8(v)
	au = g + 4
	if 64 != au {
		g = au
		goto o
	}
	bc = m.G0
	k = bc - 16
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	h = 0
p:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+h))) = uint8(w)
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(be+h+1))) = uint8(w)
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(bf+h+2))) = uint8(w)
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(bg+h+3))) = uint8(w)
	av = h + 4
	if 64 != av {
		h = av
		goto p
	}
	e = 0
a:
	m.G0 = b + 1664
	return e
i:
	Fn27435(m, c)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ae
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	af = a2
	K = ae
	goto j
k:
	s = ag
	goto l
m:
	O = L
	t = L
q:
	al = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if al == O {
		goto r
	}
	an = al
	P = O
s:
	ao = an - P
	ap = N - t
	if uint32(ao) < uint32(ap) {
		goto t
	}
	u = ap
u:
	Fn27436(m, d, b - -64 + t, P, u)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+224))
	aq = a6 + u
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = aq
	ar = u + t
	if uint32(ar) < uint32(N) {
		O = aq
		t = ar
		goto q
	}
	goto n
r:
	Fn27435(m, d)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = am
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+228))
	an = a5
	P = am
	goto s
t:
	u = ao
	goto u
}
func Fn27610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, F, n, G, o, H, e, p, I, q, c, J, r, K, f, d int32
	var s, L, g, t, h, u, N, v, w, O, P, Q, b, x, y, i int32
	var R, z, A, B, S, T, j, C, D int32
	var k, U, V, E int64
	_ = L
	l = 0
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	if k&16 == 0 {
		e = l
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	o = F & (n ^ G) & 2110
	if o == 0 {
		e = l
		goto c
	}
	H = n ^ o
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(H)
	e = 1
c:
	if k&2 == 0 {
		c = e
		goto d
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	q = p&65534 | base.B2i32(I != 0)
	if p == q {
		c = e
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(q)
	c = 1
d:
	if k&8 == 0 {
		f = c
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J&16 != 0 {
		f = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == K {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = r
	f = 1
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 14 {
		goto f
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	if uint32((s-257)&65535) < 3 {
		goto g
	}
	L = base.B2i32(d == 12)
	if d == 12 {
		goto h
	}
	g = 45
i:
	if l2 != 0 {
		b = g
		goto a
	}
	if d == 12 {
		b = g
		goto a
	}
	t = 45
	U = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if 4294967294 < uint64(U) {
		b = t
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if 4294967294 < uint64(V) {
		b = t
		goto a
	}
	h = 20
	if d == 8 {
		b = h
		goto a
	}
	if s == 1 {
		b = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u != 0 {
		goto j
	}
	v = 0
k:
	w = v & 65535
	if w != 0 {
		goto l
	}
m:
	b = 10
a:
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	if E&4 != 0 {
		goto n
	}
	i = b
o:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if i != R {
		goto p
	}
	z = f
q:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	B = A & 65280
	if E&1 == 0 {
		j = B
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S&16 != 0 {
		j = B
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	j = T << 8
e:
	C = j | 63
	if base.I32_extend16_s(C) != A {
		goto r
	}
	D = z
s:
	return D
f:
	b = 63
	goto a
g:
	b = 51
	goto a
h:
	g = 46
	goto i
j:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	v = N
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+w-1))))
	if Q == 47 {
		b = h
		goto a
	}
	goto m
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if uint32(x) < uint32(b) {
		goto t
	}
	y = x
u:
	i = y
	goto o
t:
	y = b
	goto u
p:
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(i)
	z = 1
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(C)
	D = 1
	goto s
}
func Fn27632(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var K, ai, h, w, aj, i, x, ak, y, z, al, am, an, j, L, N int32
	var ao, ap, O, aq, e, b, ar, as, P, Q, R, at, A, au, S, T int32
	var U, av, B, C, aw, V, ax, ay, az, aA, aB, aC, W, aD, D, aE int32
	var aF, p, X, f, k, q, r, l, aG, E, n, s, o, aH, t, F int32
	var Y, c, G, Z, aI, g, aJ, H, aK, aa, aL, aM, ab, aN, aO, ac int32
	var ad, aP, ae, aQ, u, v, aR, aS, aT, d int32
	var aU, aV, af, I, ag, aW, J, ah, aX, aY, aZ int64
	K = 0
	ai = m.G0
	h = ai - 16
	m.G0 = h
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(aU) <= uint64(l1) {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = aj + base.I32_wrap_i64(l1)<<4
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x == 0 {
		d = K
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ak != 0 {
		d = K
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(x)+72))
	af = aV + 26
	if af < 0 {
		goto o
	}
	z = -1
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = Fn27720(m, al, af, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am < 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l0 + 8
	b = Fn27584(m, aq, 4, h+12, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if b == 0 {
		d = z
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as != 1 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(I) {
		goto f
	}
	ag = I + 2
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ag) <= uint64(aW) {
		goto q
	}
f:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	A = P
g:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au != 1 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(J) {
		goto h
	}
	ah = J + 2
	aX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ah) <= uint64(aX) {
		goto r
	}
h:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	B = S
i:
	C = B & 65535
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw == 1 {
		goto s
	}
	V = 0
t:
	if b != 0 {
		goto u
	}
v:
	if V == 0 {
		goto w
	}
	if C == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = Fn27720(m, az, base.I64_extend_i32_u(A&65535), 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA < 0 {
		goto x
	}
	W = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = Fn27656(m, W, aD, C, W, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if D == 0 {
		goto d
	}
	aF = Fn27628(m, D, C, 256, h+8, e)
	a = m.M
	Fn28045(m, D)
	a = m.M
	if aF == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if p == 0 {
		goto j
	}
	X = 0
	if p == X {
		goto y
	}
	f = p
	k = p
	q = X
z:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if uint32(l) <= 28788 {
		goto A
	}
	if l == 39169 {
		goto c
	}
	if l == 28789 {
		goto c
	}
	n = k
	s = f
e:
	if r != 0 {
		f = r
		k = n
		q = s
		goto z
	}
	o = n
B:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	if t != 0 {
		goto C
	}
	ad = o
D:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aP)+52)) = ad
j:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(aQ)
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v == u {
		d = u
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aR != 0 {
		d = u
		goto a
	}
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = aT
	d = u
a:
	m.G0 = h + 16
	return d
n:
	w = l0 + 8
	if w != 0 {
		goto E
	}
F:
	d = -1
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = 18
	goto F
o:
	y = l0 + 8
	if y != 0 {
		goto G
	}
H:
	d = -1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(y))) = 4
	goto H
b:
	return 0
p:
	j = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto I
	}
	N = Fn27692(m, L)
	a = m.M
	if j == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = ap
J:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
k:
	d = z
	goto a
I:
	if j == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 18
	O = 0
	goto J
q:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R == Q {
		A = Q
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	at = int32(*(*uint16)(unsafe.Add(a, uint32(R+base.I32_wrap_i64(I)))))
	A = at
	goto g
r:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U == T {
		B = T
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	av = int32(*(*uint16)(unsafe.Add(a, uint32(U+base.I32_wrap_i64(J)))))
	B = av
	goto i
s:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = base.B2i32(aY == aZ)
	goto t
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ax == 1 {
		goto K
	}
L:
	Fn28045(m, b)
	a = m.M
	goto v
K:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, ay)
	a = m.M
	goto L
w:
	if e != 0 {
		goto M
	}
N:
	d = z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 20
	goto N
d:
	d = -1
	goto a
x:
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	if e != 0 {
		goto O
	}
P:
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto P
y:
	o = 0
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn28045(m, aG)
	a = m.M
	Fn28045(m, f)
	a = m.M
	if f == k {
		goto Q
	}
	E = k
R:
	if q == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	n = E
	s = q
	goto e
A:
	if l == 1 {
		goto c
	}
	if l == 25461 {
		goto c
	}
	n = k
	s = f
	goto e
Q:
	E = r
	goto R
S:
	n = E
	s = 0
	goto e
C:
	F = t
T:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if Y != 0 {
		F = Y
		goto T
	}
	if o != 0 {
		goto U
	}
V:
	ad = t
	goto D
U:
	c = o
	G = F
W:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	g = t
X:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if aJ != aI {
		goto l
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if H != aK {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = Fn28009(m, aL, aa, H)
	a = m.M
	if aM == 0 {
		goto m
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab != 0 {
		g = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	ac = c
Y:
	if Z != 0 {
		c = Z
		G = ac
		goto W
	}
	goto V
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aN | aO&768
	Fn28045(m, aa)
	a = m.M
	Fn28045(m, c)
	a = m.M
	ac = G
	goto Y
}
