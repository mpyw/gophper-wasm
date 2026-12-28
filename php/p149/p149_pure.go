//go:build !arm64 && !amd64

package p149

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p148"
	"unsafe"
)

func Fn77(m *base.Module) {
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
	Fn27720(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 1
	bk = 25695032
	bl = m.G0
	t = bl - 16
	m.G0 = t
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn27713(m, bm, 1, t+8)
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
	Fn27734(m)
	a = m.M
	bn = m.G0
	e = bn - 16
	m.G0 = e
	u = 9117973
	v = 0
	Fn27733(m)
	a = m.M
	ao = Fn27947(m, u, 61)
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
	bp = Fn27958(m, u, P, N)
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
	at = Fn27732(m, g, d+156, 25709128, 25709132, 1)
	a = m.M
	if at == h {
		j = h
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	bu = Fn27730(m, at, bt, d+8, 0)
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
	S = Fn27955(m, R)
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
	i = Fn27977(m, ay+aB+1)
	a = m.M
	if i == 0 {
		goto C
	}
	bA = 47
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bA)
	bB = Fn27949(m, i+1, R)
	a = m.M
	if T != 0 {
		goto D
	}
E:
	if aA == 0 {
		goto F
	}
G:
	bE = 25525180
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
	bK = Fn27816(m, bI+24457136, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	bL = *(*int32)(unsafe.Add(a, _consts[13]))
	bM = Fn27900(m, bL, 9312758, e)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
e:
	x = 9117973
	aH = Fn27947(m, x, 61)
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
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = 8815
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
	*(*int32)(unsafe.Add(a, uint32(aY+4))) = 10103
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
	Fn27720(m, 71)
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
	bz = Fn27955(m, w)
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
	bD = Fn27949(m, bB+S+T, w)
	a = m.M
	goto G
H:
	Fn27978(m, bF)
	a = m.M
	goto I
J:
	aE = 25709480
	*(*int32)(unsafe.Add(a, _consts[11])) = aE
	aF = aE
	goto K
L:
	aG = aC
	goto M
a:
	return
ac:
	Fn27733(m)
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
	bP = Fn27958(m, x, l, U)
	a = m.M
	if bP != 0 {
		goto m
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+U))))
	if bQ != 61 {
		goto m
	}
	Fn27756(m, l, 0)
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
	aM = 25709212
	*(*int32)(unsafe.Add(a, _consts[15])) = aM
	aN = aM
	goto R
S:
	A = Fn27979(m, 260, 1)
	a = m.M
	if A == 0 {
		Y = aK
		goto k
	}
	bS = 25709200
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
	aU = 25709212
	*(*int32)(unsafe.Add(a, _consts[15])) = aU
	aV = aU
	goto W
X:
	B = Fn27979(m, 260, 1)
	a = m.M
	if B == 0 {
		aa = aS
		goto l
	}
	bV = 25709200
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
	Fn27761(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn27889(m)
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
	Fn27978(m, D)
	a = m.M
	Fn27978(m, b)
	a = m.M
	Fn27720(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn27978(m, D)
	a = m.M
	Fn27720(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn27720(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn27720(m, 70)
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
	D = Fn27977(m, b0)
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
	b = Fn27977(m, n)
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
	E = 9088094
	F = 0
	Fn27733(m)
	a = m.M
	a5 = Fn27947(m, E, 61)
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
	b4 = Fn27958(m, E, ad, ab)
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
	J = 9088094
	bc = Fn27947(m, J, 61)
	a = m.M
	if J != bc {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
o:
	cf = Fn11890(m, a4, b)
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
	b6 = Fn27948(m, af, 8729598)
	a = m.M
	G = 9088094
	a9 = Fn27947(m, G, 61)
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
	ca = Fn11966(m, a4, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	am = ca
	goto aw
aB:
	Fn27733(m)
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
	b8 = Fn27958(m, G, q, ag)
	a = m.M
	if b8 != 0 {
		goto p
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+ag))))
	if b9 != 61 {
		goto p
	}
	Fn27756(m, q, 0)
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
	Fn27733(m)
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
	cd = Fn27958(m, J, s, aj)
	a = m.M
	if cd != 0 {
		goto q
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(s+aj))))
	if ce != 61 {
		goto q
	}
	Fn27756(m, s, 0)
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
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, F, G, n, o, H, p, q, r, s, d, h int32
	var I, J, K, L, l, e, N, t, u, O, P, Q, R, S, c, T int32
	var f, U, V, W, X, Y, Z, g, i, aa, ab, j, ac, ad, ae, af int32
	var k, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, v, ar, w, as int32
	var x, y, z, A, at, au, av, aw int32
	_, _ = am, av
	B = m.G0
	b = B - 48
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = F
	o = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if l2 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = Fn16461(m, H)
	a = m.M
	q = 0
	if q < p {
		goto h
	}
	r = q
i:
	s = r
j:
	if 0 < s {
		goto k
	}
l:
	if l1 != 0 {
		goto m
	}
c:
	m.G0 = b + 48
	return
e:
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		n = 775
		o = C
		goto f
	}
a:
	return
g:
	s = 0
	goto j
h:
	r = p
	goto i
k:
	d = 0
n:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l2 == h {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = Fn16461(m, I)
	a = m.M
	if d < 0 {
		l = h
		goto d
	}
	if J <= d {
		l = h
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = Fn16462(m, K, d)
	a = m.M
	l = L
d:
	e = l
p:
	if e == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	t = N
r:
	u = Fn16077(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l3 != 0 {
		goto s
	}
	R = Fn16070(m, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
t:
	if e == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = T
v:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U != 12 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	i = Y
x:
	if g != -1 {
		goto y
	}
	Fn441(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v != 0 {
		goto z
	}
A:
	w = d + 1
	if l2 == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = Fn16461(m, as)
	a = m.M
	y = 0
	if y < x {
		goto C
	}
	z = y
D:
	A = z
E:
	if w < A {
		d = w
		goto n
	}
	goto l
o:
	e = 0
	goto p
q:
	t = 0
	goto r
s:
	P = Fn16069(m, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
	goto t
u:
	f = 0
	goto v
w:
	V = Fn14061(m, b+12, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = V
	i = X
	goto x
y:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = Fn27955(m, c)
	a = m.M
	j = Fn11250(m, aa, c, ab)
	a = m.M
	if j != 0 {
		goto F
	}
	ao = Fn27955(m, c)
	a = m.M
	Fn9578(m, b+32, c, ao, i, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
F:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ac - 6 {
	case 0:
	case 1:
		goto G
	default:
		goto b
	}
	ae = Fn11253(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ag&64 == 0 {
		goto H
	}
I:
	Fn9591(m, b+16, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9593(m, b+16, i, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = Fn27955(m, c)
	a = m.M
	am = Fn11292(m, ak, c, al, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
G:
	Fn9593(m, j, i, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
H:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	goto I
z:
	Fn15841(m, v, 8979395, 99)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto A
B:
	A = 0
	goto E
C:
	z = x
	goto D
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = Fn27955(m, l1)
	a = m.M
	av = Fn11292(m, at, l1, au, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	n = Fn9542(m, h, l)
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
	q = Fn9542(m, i, p)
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
	R = Fn9548(m, j, b+12, s)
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
	V = Fn9548(m, k, b+8, t)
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
	Fn9525(m, F, E, 0, D, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
e:
	Fn9524(m, 2, 5)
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
	c = Fn640(m, o, 1)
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
	Fn646(m, c, r, l1, e, l2, aa, w)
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
	Fn9533(m, 5, 8956343, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aa = Fn9548(m, g, b+12, 4)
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
	Fn657(m, l1, u, t, A, z, G, F, L, N, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
u:
	m.G0 = b + 16
	return
b:
	Fn9525(m, n, l, 0, k, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto u
d:
	Fn9524(m, 3, 5)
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
	r = Fn9542(m, c, q)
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
	x = Fn9542(m, d, w)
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
	D = Fn9542(m, e, C)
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
func Fn916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var R, h, y, n, c, o, d, p, S, T, q, z, A, B, i, j int32
	var U, V, W, C, X, D, e, Y, Z, r, aa, f, g, ab, E, ac int32
	var F, b, ad, ae, af, ag, s, ah, G, ai, aj, t, k, H, I, ak int32
	var u, al, am, an, J, ao, v, K, ap, aq, L, ar, N, w, x, O int32
	var as, at, l, P, au, av, Q int32
	_, _, _ = aj, aq, au
	R = m.G0
	h = R - 16
	m.G0 = h
	y = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if y != 0 {
		goto g
	}
	B = l1
h:
	i = B
	j = 0
c:
	U = Fn27806(m, j)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	W = Fn27806(m, V)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch C - 114 {
	case 0, 5:
		goto i
	case 1, 2, 3, 4:
		goto j
	default:
	}
	if C == 0 {
		goto b
	}
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if X != 0 {
		goto b
	}
i:
	if U-W != 0 {
		goto k
	}
	D = 17
l:
	e = l1 + D
	Y = Fn8907(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	r = Fn12129(m, e, -1, l2, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if l4 == 0 {
		goto d
	}
	if r == 0 {
		goto d
	}
	f = Fn27955(m, e)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	E = g + 16
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(ac)
o:
	L = Fn9457(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	N = 0
	w = L
	x = r
p:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	O = Fn9228(m, 9899568, w, 0, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if O != 0 {
		Q = O
		goto q
	}
	Fn12131(m, x)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = N
e:
	if l == 0 {
		goto b
	}
	P = l
r:
	au = Fn9230(m, P, 3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	Q = 0
q:
	m.G0 = h + 16
	return Q
g:
	n = 9214113
	c = l1
	o = 16
	d = y
s:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 0 {
		i = c
		j = d
		goto c
	}
	if o == 0 {
		i = c
		j = d
		goto c
	}
	if d != p {
		goto t
	}
u:
	q = 1
	z = c + q
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + q
		c = z
		o = o - q
		d = A
		goto s
	}
	B = z
	goto h
t:
	S = Fn27806(m, d)
	a = m.M
	T = Fn27806(m, p)
	a = m.M
	if S != T {
		i = c
		j = d
		goto c
	}
	goto u
k:
	D = 0
	goto l
a:
	return 0
d:
	if r != 0 {
		goto o
	}
	F = 0
	b = Fn9264(m, e, l2, l3|32, l4, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if b != 0 {
		goto v
	}
	if l4 == 0 {
		goto b
	}
w:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if am != 119 {
		l = b
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	J = 16
	ao = m.G0
	v = ao - J
	m.G0 = v
	K = Fn27732(m, an+J, v+12, 25709156, 25709160, 1)
	a = m.M
	if K == -1 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, _consts[19]))
	aq = Fn27728(m, K, ap)
	a = m.M
y:
	m.G0 = v + 16
	l = b
	goto e
m:
	base.MemoryCopy(m, E, e, f)
	goto n
v:
	ae = Fn9138(m, b, 1, h+12, 8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto z
	}
	k = F
A:
	if k != 0 {
		goto B
	}
	H = l4
C:
	if H != 0 {
		goto w
	}
	if k == 0 {
		P = b
		goto r
	}
	I = Fn9457(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = u
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	N = b
	w = I
	x = k
	goto p
z:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = Fn12034(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if s == -1 {
		t = 0
		goto f
	}
	G = Fn12130(m, s, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if G != 0 {
		t = G
		goto f
	}
	aj = Fn12021(m, s)
	a = m.M
	t = 0
f:
	k = t
	goto A
B:
	H = 0
	goto C
x:
	*(*int32)(unsafe.Add(a, _consts[10])) = 44
	goto y
}
func Fn1046(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn9525(m, 3, 1, W+16, 0, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	Fn9524(m, 1, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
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
	Fn11797(m, e+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
d:
	ad = Fn11253(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9572(m, l1, 8745247, 3, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn9572(m, l1, 8471847, 6, ah)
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
	Fn9579(m, l1, 8834677, 6, f)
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
	d = Fn21652(m, S, c+8)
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
	U = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9634(m, e, Z)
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
func Fn1143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, B, C, D, h, l, n, E, F, G, H, e, o, p int32
	var I, q, J, r, K, i, s, t, j, L, k, u, N, O, d, P int32
	var Q, v, w, R, S, T, U, V, x, f, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, y, z, A, af, ag, ah int32
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	C = Fn9560(m, B, 8495972, c+-48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = h - 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p != 0 {
		goto g
	}
	q = e
h:
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	r = Fn1550(m, o+16, c+-24, c+-28, q, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	if r != 0 {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		goto i
	}
	s = 1
	t = 0
	j = Fn12257(m, i, -1, t)
	a = m.M
	if j == t {
		k = s
		goto d
	}
	if i == j {
		k = s
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = base.B2i32(L&255 != 0)
d:
	u = k
j:
	if u == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 5
	f = e
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[X].(func(*base.Module, int32))(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[aa].(func(*base.Module, int32))(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac != 0 {
		goto l
	}
	Fn1506(m, f, l1, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn11869(m, 0, 9034556, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = I
	goto h
i:
	u = -1
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = Fn12429(m, H, 0, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v == 0 {
		f = d
		goto c
	}
	w = Fn12480(m, d, v+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if w != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = Fn1552(m, d, S+16, c+-12, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = U
o:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	f = d
	goto c
m:
	Fn1201(m, 11, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	x = w
	goto o
l:
	Fn12410(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if y != 0 {
		goto p
	}
e:
	A = 9908232
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	Fn1201(m, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z != 0 {
		A = z
		goto q
	}
	goto e
	goto e
}
func Fn1543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	A = Fn27955(m, r)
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
	Fn11869(m, ar, 9223788, ar)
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
	aG = Fn12625(m, aF, y)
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
func Fn1595(m *base.Module, l0 int32, l1 int32) {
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
	G = Fn9545(m, F, E)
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
	Fn9525(m, H, K, 0, J, I)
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
	aj = Fn27950(m, N, ai)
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
	Fn1584(m, c)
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
	at = Fn27942(m, j+16, b+16, T)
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
	Fn9524(m, x, 2)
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
	ac = Fn27955(m, f+B)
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
	z = Fn9542(m, e, y)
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
	Fn1200(m, 12, 8686424, 1)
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
	Fn1200(m, 5, 8873543, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
s:
	ao = Fn11765(m, b)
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
	Fn11307(m, c, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn1593(m, c)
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
	ax = Fn11283(m, c, b, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn1593(m, c)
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
func Fn1741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, e, f, h, u, b, v, T, p, d, w, x, y, g, i, z int32
	var j, A, U, V, B, k, C, D, q, E, F, G, H, I, J, K int32
	var L, N, O, P, r, l, n, Q, s, t, R, S, c int32
	o = 0
	if l2 != 0 {
		goto e
	}
f:
	if l1 == 0 {
		goto g
	}
	e = o
	f = o
	h = o
h:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0+e))))
	b = u & 255
	if 0 <= u {
		goto i
	}
	d = -1
	if b&64 == 0 {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))))
	if w == 241 {
		c = d
		goto a
	}
	x = b & 32
	if x == 0 {
		goto j
	}
	if b&16 == 0 {
		goto k
	}
	if b&8 == 0 {
		goto l
	}
	y = 4
	if b&y == 0 {
		g = y
		i = 3
		goto b
	}
	if b&2 != 0 {
		c = d
		goto a
	}
	g = 5
	i = 1
b:
	z = e + 1
	if uint32(l1) <= uint32(z) {
		s = f
		t = h
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z))))
	A = int32(uint32(w)>>3) & 30
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[25]))))
	if uint32(j) < uint32(U) {
		c = d
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[26]))))
	if uint32(V) < uint32(j) {
		c = d
		goto a
	}
	if 0 <= base.I32_extend8_s(j) {
		c = d
		goto a
	}
	if j&64 != 0 {
		c = d
		goto a
	}
	B = j&63 | b&i<<6
	if x != 0 {
		goto m
	}
	H = B
n:
	I = e + g
	J = 1
	if l2 == 0 {
		r = I
		l = f
		n = J
		goto d
	}
	K = H
	L = I
	N = f
	O = J
o:
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(l2+P<<2))) = K
	r = L
	l = N
	n = O
d:
	Q = r + 1
	if uint32(Q) < uint32(l1) {
		e = Q
		f = l
		h = n
		goto h
	}
	s = l
	t = n
c:
	if t != 0 {
		goto p
	}
	R = 1
q:
	if s != 0 {
		goto r
	}
	S = R
s:
	c = S
a:
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto f
g:
	return 1
i:
	v = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))))
	if T != v {
		goto t
	}
	p = f
u:
	if l2 != 0 {
		K = b
		L = e
		N = p
		O = h
		goto o
	}
	r = e
	l = p
	n = h
	goto d
t:
	p = v
	goto u
j:
	g = 1
	i = 31
	goto b
k:
	g = 2
	i = 15
	goto b
l:
	g = 3
	i = 7
	goto b
m:
	k = e + 2
	C = B
	D = g - 1
v:
	if uint32(l1) <= uint32(k) {
		s = f
		t = h
		goto c
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0+k))))
	if 0 <= q {
		c = d
		goto a
	}
	if q&64 != 0 {
		c = d
		goto a
	}
	E = q&63 | C<<6
	F = 1
	G = D - F
	if G != 0 {
		k = k + F
		C = E
		D = G
		goto v
	}
	H = E
	goto n
p:
	R = 2
	goto q
r:
	S = 0
	goto s
}
func Fn1762(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn1750(m, l0, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if N == 0 {
		goto f
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1716(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = Fn9493(m, 1, 20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1716(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = Fn9493(m, 1, 20)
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
	f = 9127235
	g = 0
	Fn27733(m)
	a = m.M
	z = Fn27947(m, f, 61)
	a = m.M
	if f == z {
		goto h
	}
	l = z - f
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[29]))))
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
	ab = Fn27958(m, f, o, l)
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
	ad = Fn1718(m, l0, 0)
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
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(O)
	b = 20729888
m:
	P = *(*int32)(unsafe.Add(a, uint32(b+20)))
	w = 2
	x = P << (uint(w) % 32)
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30]))) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31]))) = b
	R = *(*int32)(unsafe.Add(a, uint32(b+48)))
	y = R << (uint(w) % 32)
	S = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30]))) = S
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31]))) = b + 28
	T = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if T != 0 {
		b = b + 56
		goto m
	}
	goto g
c:
	h = Fn9494(m, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h != 0 {
		goto n
	}
	Fn9438(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1716(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn1716(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	Fn1744(m, l0, t, 9287134, t)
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
	G = Fn27947(m, i, F)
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
	Fn9438(m, h)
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
	H = Fn1718(m, l0, i)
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
func Fn1983(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, G, b, H, I, p, J, K, L, N, q, O, P, Q, R, S int32
	var T, r, U, V, W, X, s, c, Y, Z, f, aa, ab, t, g, h int32
	var u, i, v, ac, ad, ae, af, ag, w, x, ah, j, y, z, ai, A int32
	var k, l, n, B, aj, ak, al, C, D, am, o, E, F, an, d int32
	e = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	H = Fn2048(m, b+12, l0)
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
	S = Fn2048(m, b+8, l0)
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
	Y = Fn1981(m, l0, c, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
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
	W = Fn2106(m, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = r
	c = W
	goto e
f:
	J = Fn2048(m, b+12, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = e
		goto b
	}
	L = Fn2048(m, b+8, l0)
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
	Q = Fn2107(m, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = q
	c = Q
	goto e
c:
	Fn2108(m, c)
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
	ac = Fn2050(m, b+4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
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
	B = Fn2046(m, l0)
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
func Fn2106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, A, B, C, D, E, b, F, l, G, H, n, d, h, o int32
	var I, p, q, i, J, K, L, r, s, N, t, O, P, u, j, k int32
	var f, v, w, e int32
	var x, g, y int64
	c = 0
	z = Fn2084(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = c
		goto b
	}
	B = Fn2084(m, 4, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		e = c
		goto b
	}
	D = Fn2084(m, 1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		e = c
		goto b
	}
	b = Fn9498(m, 1, 7300)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		e = c
		goto b
	}
	l = Fn9497(m, l1<<2)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = x
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = x
	if n < l1 {
		goto d
	}
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = -1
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 412316860512
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 3
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = l1 - w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = l0 - w
	e = b
b:
	return e
a:
	return 0
c:
	Fn9438(m, b)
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
	o = Fn9498(m, l0, 1)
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
	Fn9438(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9438(m, b)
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
	Fn9438(m, K)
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
func Fn2280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, S, T, U, V, W, X, r, Y, j, Z, e, s, f, aa, k int32
	var t, l, u, v, g, ab, w, ac, x, y, z, A, B, n, b, c int32
	var d, C, ad, o, D, E, h, F, G, ae, H, af, I, J, K, L int32
	var N, i, O, P, Q, p, R int32
	q = l1 + 24
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		r = base.I32_rotl(T, int32(7)) + base.I32_rotl(U, int32(1)) + base.I32_rotl(V, int32(12)) + base.I32_rotl(W, int32(18))
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		r = X + 374761393
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = r + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e = Z & 15
	if uint32(e) < 4 {
		b = e
		c = j
		d = q
	} else {
		s = 4
		f = e - s
		if f&s == 0 {
			aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
			k = base.I32_rotl(aa*-1028477379+j, int32(17)) * 668265263
			t = f
			l = l1 + 28
		} else {
			k = j
			t = e
			l = q
		}
		if uint32(f) < 4 {
			b = f
			c = k
			d = l
		} else {
			u = t
			v = k
			g = l
			for {
				ab = *(*int32)(unsafe.Add(a, uint32(g+4)))
				w = -1028477379
				ac = *(*int32)(unsafe.Add(a, uint32(g)))
				x = 17
				y = 668265263
				z = base.I32_rotl(ab*w+base.I32_rotl(ac*w+v, x)*y, x) * y
				A = 8
				B = g + A
				n = u - A
				if 3 < uint32(n) {
					u = n
					v = z
					g = B
					continue
				}
				break
				break
			}
			b = n
			c = z
			d = B
		}
	}
	if b == 0 {
		i = c
	} else {
		if b&1 == 0 {
			o = c
			D = b
			E = d
		} else {
			C = 1
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			o = base.I32_rotl(ad*374761393+c, int32(11)) * -1640531535
			D = b - C
			E = d + C
		}
		if b == 1 {
			i = o
		} else {
			h = E
			F = o
			G = D
			for {
				ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
				H = 374761393
				af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
				I = 11
				J = -1640531535
				K = base.I32_rotl(ae*H+base.I32_rotl(af*H+F, I)*J, I) * J
				L = 2
				N = G - L
				if N != 0 {
					h = h + L
					F = K
					G = N
					continue
				}
				break
				break
			}
			i = K
		}
	}
	O = (int32(uint32(i)>>15) ^ i) * -2048144777
	P = (int32(uint32(O)>>13) ^ O) * -1028477379
	Q = 16
	p = int32(uint32(P)>>(uint(Q)%32)) ^ P
	R = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((p^base.I32_rotr(p, Q))&-16711936)>>(uint(R)%32)) ^ base.I32_rotr(p, R)
	return
}
func Fn2420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, b, q, r, s, t, i, u, v, w, e, g, x, h, y int32
	var z, A, j, B, C, D, k, E, l, F, G, H, I, J, K, n int32
	var f, L, N, O, c, P, Q, R, S, o, T, U, V, W int32
	d = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2371(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	if s == 8 {
		goto c
	}
	i = 0
d:
	u = Fn9561(m, r, i, 8556645, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	g = e - 16
	Fn2371(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = e - 8
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = e - 12
	Fn2363(m, b+36, b+32, C, D, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < l {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = 0
	f = Fn24925(m, I, J, K, n, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	c = Fn9485(m, f&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = Fn24925(m, Q, R, S, c+16, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9438(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o - 1
b:
	m.G0 = b + 48
	return
a:
	return
c:
	i = l0 + 16
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, _consts[46])) = z
	Fn2379(m, g, 8894106)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn11869(m, j, 8894106, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[46])) = l
	Fn2379(m, g, 9172834)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9438(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9438(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, z, l, A, B, C, D, E, n int64
	var b, F, G, H, I, J, K, o, L, N, O, P, Q, R, p, q int32
	var S, r, T, s, U, V, W, X, Y, h, t, i, u, d, Z, aa int32
	var ab, ac, ad, ae, j, v, w, e, f, g, x, af, ag, ah, ai, y int32
	c = base.I64_extend_i32_s(l1)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if k < c {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	H = m.T0[G].(func(*base.Module, int32, int64, int32) int32)(m, b, c, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	f = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	if f != -1 {
		goto g
	}
	y = -1
h:
	return y
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = 1
	q = R - p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(S+q<<(uint(p)%32)))))
	if r&63488 != 55296 {
		e = r
		goto c
	}
	Fn26919(m, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s <= 0 {
		goto i
	}
	h = s
j:
	t = 1
	i = h - t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(u+i<<(uint(t)%32)))))
	if d&64512 != 56320 {
		e = d
		goto c
	}
	if h <= 1 {
		goto k
	}
	j = i
	v = u
l:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v+j<<1-2))))
	if w&64512 != 55296 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j - 1
	e = d + w<<10 - 56613888
c:
	f = e
	goto d
m:
	l = c - k
	A = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	if l <= A {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	o = m.T0[K].(func(*base.Module, int32, int64) int32)(m, b, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	P = m.T0[O].(func(*base.Module, int32, int64, int32) int32)(m, b, c, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	f = -1
	goto d
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if c <= z {
		goto m
	}
	goto f
a:
	return 0
n:
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(l)
	goto b
i:
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	W = m.T0[V].(func(*base.Module, int32, int64, int32) int32)(m, b, B, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		f = -1
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = Y
	goto j
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ab = m.T0[aa].(func(*base.Module, int32, int64, int32) int32)(m, b, C, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		e = d
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = ae
	v = ad
	goto l
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	af = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if x <= af {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	E = m.T0[ah].(func(*base.Module, int32) int64)(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = E
p:
	y = base.I32_wrap_i64(n)
	goto h
o:
	D = *(*int64)(unsafe.Add(a, uint32(g)+32))
	n = D + base.I64_extend_i32_u(x)
	goto p
}
func Fn2858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, z, b, A, f, i, j, B, d, k, C, l, D, E, F, g int32
	var G, H, n, I, J, o, p, q, r, s, t, u, K, L, N, O int32
	var P, v, Q, w, h, R, c, S, x, T, y, U, V, W, X, Y int32
	var Z, aa int32
	_ = U
	e = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	Fn2371(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto f
	}
	d = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k != 6 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
d:
	if i == 1 {
		goto b
	}
	g = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto h
	}
	n = 2
	I = Fn9548(m, g, b+12, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	o = g
	p = n
	q = 0
i:
	r = 9
	s = q
	t = o
	u = p
j:
	Fn9525(m, r, u, 0, s, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = Fn2850(m, b+28, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = 0
	h = Fn26498(m, v, Q, w, w, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Fn9485(m, h&-8+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = 16
	U = Fn26498(m, v, T, c+y, h+1, b+y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W <= 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[46])) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z <= 0 {
		goto e
	}
	Fn2372(m, 0, 8825736)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
f:
	j = 1
	Fn9524(m, j, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = j
	s = 0
	t = e
	u = e
	goto j
g:
	if k == 4 {
		goto l
	}
	l = 1
	D = Fn9555(m, d, b+24, b+20, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	o = d
	p = l
	q = 28
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	goto d
h:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto c
}
func Fn3026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3067(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = Fn3066(m, l0)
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
	b = Fn2981(m, G, 12)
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
	h = Fn2981(m, L, e+1)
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
	Fn3067(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Fn3066(m, l0)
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
	Fn3017(m, l0, d)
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
	al = Fn2984(m, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ap = Fn2984(m, ao, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn3017(m, l0, f)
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
	Fn3067(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = Fn3066(m, l0)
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
	Fn3067(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = Fn3066(m, l0)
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
func Fn3512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, h, C, o, D, p, q, r, s, E, F, G, H, I, e int32
	var i, j, k, J, t, u, v, d, l, K, w, L, n, N, O, x int32
	var P, Q, R, S, T, U, y, V, z, A, W, X, c int32
	var f, Y, Z, aa, ab, ac, ad, g int64
	B = m.G0
	b = B - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if C&1 != 0 {
		goto h
	}
	switch h - 97 {
	case 0, 42:
		goto i
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40:
		goto c
	case 4:
		goto j
	case 18, 27, 41:
		goto d
	default:
	}
	switch h - 2 {
	case 0:
		goto k
	case 1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24:
		goto c
	case 2, 22, 25:
		goto d
	case 3:
		goto l
	default:
	}
	if h == 173 {
		goto d
	}
c:
	y = 0
	Fn3467(m, l0, l1, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A - 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	c = y
a:
	m.G0 = b + 48
	return c
h:
	if h != 139 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s - 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	c = 1
	goto a
o:
	Fn3467(m, l0, l1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = 1
	goto a
m:
	if h != 32 {
		goto o
	}
	o = 0
	Fn3467(m, l0, l1, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q - 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	c = o
	goto a
b:
	return 0
d:
	W = Fn3513(m, l0, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	c = W
	goto a
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(i) <= uint32(e) {
		d = e
		l = e
		goto e
	}
	j = e
	k = e
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = J - 9
	if 23 < uint32(t) {
		d = j
		l = k
		goto e
	}
	if int32(1)<<(uint(t)%32)&8388627 == 0 {
		d = j
		l = k
		goto e
	}
	u = 1
	v = j + u
	if v != i {
		j = v
		k = k + u
		goto q
	}
	d = i
	l = i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = K + (l - e)
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if d != i {
		goto r
	}
s:
	n = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n
	if n == 0 {
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Q == 0 {
		goto w
	}
x:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = 3
	c = 1
	goto a
i:
	Fn3467(m, l0, l1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	c = 1
	goto a
j:
	G = Fn3505(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = G
	goto a
l:
	Fn3467(m, l0, l1, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = 1
	goto a
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L != d {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
		goto s
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	n = 0
	goto t
g:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if T != U {
		goto c
	}
	c = 1
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == O {
		goto g
	}
	x = Fn3474(m, l0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x == 0 {
		goto g
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto x
	goto f
}
func Fn3609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, ab, n, ac, ad, q, ae, F, af, ag, c, d, f, o, G, H int32
	var r, ah, ai, p, b, aj, I, J, s, t, K, ak, L, al, N, u int32
	var O, v, w, am, x, y, P, an, Q, z, A, ao, R, B, S, T int32
	var U, C, D, E, ap, V, aq, ar, as, W, at, g, h, i, au, av int32
	var X, aw, j, e, k, Y, Z, ax, aa int32
	l = 0
	ab = m.G0
	n = ab - 16
	m.G0 = n
	ac = *(*int32)(unsafe.Add(a, _consts[47]))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = Fn9493(m, ac+ad, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F != 0 {
		goto h
	}
	Z = l
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aa = l
j:
	m.G0 = n + 16
	return aa
a:
	return 0
b:
	Fn9438(m, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aa = -1
	goto j
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = q
	d = l
	f = ag
	o = l
	G = F
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H != 6 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	p = ai
	b = 0
m:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aj != 4 {
		goto d
	}
	I = p + 16
	J = 8631711
	if I == J {
		goto n
	}
	s = I
	t = J
	K = 4
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[48]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[48]))))
	if L == N {
		goto p
	}
	v = L - N
e:
	if v != 0 {
		goto d
	}
	if o&1 != 0 {
		C = c
		D = d
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	if w == 0 {
		C = c
		D = d
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[49]))
	x = c
	y = am
	P = w
q:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	if Q == 0 {
		goto r
	}
	z = Q
	A = 25486388
s:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao == an {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if R != 0 {
		z = R
		A = A + 4
		goto s
	}
	B = 0
g:
	*(*int32)(unsafe.Add(a, uint32(x))) = B
	S = 4
	T = x + S
	U = P - 1
	if U != 0 {
		x = T
		y = y + S
		P = U
		goto q
	}
	C = T
	D = d + w
f:
	g = C
	h = D
	i = 1
u:
	if b == 0 {
		j = g
		e = h
		k = i
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if au&64 != 0 {
		j = g
		e = h
		k = i
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	X = av - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		j = g
		e = h
		k = i
		goto c
	}
	Fn9438(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = g
	e = h
	k = i
c:
	Y = G - 1
	if Y != 0 {
		c = j
		d = e
		f = f + (af<<1&8 ^ 24)
		o = k
		G = Y
		goto k
	}
	Z = e
	goto i
l:
	if H == 0 {
		j = c
		e = d
		k = o
		goto c
	}
	r = Fn11641(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if r != 0 {
		p = r
		b = r
		goto m
	}
	goto b
d:
	E = p + 16
	ap = Fn27955(m, E)
	a = m.M
	V = Fn3935(m, E, ap)
	a = m.M
	if V == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	g = c + 4
	h = d + 1
	i = o
	goto u
n:
	v = 0
	goto e
w:
	v = 0
	goto e
p:
	u = 1
	O = K - u
	if O != 0 {
		s = s + u
		t = t + u
		K = O
		goto o
	}
	goto w
r:
	B = 0
	goto g
t:
	B = z
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	Fn9533(m, l3, 9278943, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ar&64 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	W = as - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, c, f, H, g, I, J, o, p, K, q, h, L, N, r int32
	var s, O, t, i, P, Q, u, R, S, j, v, w, x, T, U, d int32
	var y, V, W, e, X, z, Y, Z, aa, A, B, k, l, n, C, D int32
	var E, F, ab int32
	b = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	p = Fn9542(m, g, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		A = g
		B = o
		goto e
	}
	q = p
j:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	s = Fn9542(m, h, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	t = s
l:
	if f == 2 {
		d = b
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto m
	}
	u = 3
	R = Fn9548(m, i, c+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	k = i
	l = u
	n = 0
g:
	C = k
	D = l
	E = n
	F = 9
n:
	Fn9525(m, F, D, 0, E, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
h:
	Fn9524(m, 2, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		C = b
		D = b
		E = 0
		F = 1
		goto n
	}
a:
	return
e:
	k = A
	l = B
	n = 4
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = N
	goto l
b:
	y = Fn3616(m, d, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn3619(m, q, t, y, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(e) <= 4294967279 {
		goto o
	}
	if e == -1 {
		goto c
	}
	switch e + 16 {
	case 0:
		goto p
	default:
	case 12:
		goto q
	}
	Fn11873(m, 8589563, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	if f != 4 {
		d = b
		goto b
	}
	j = l0 + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if v != 6 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	d = U
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	goto f
r:
	if v == 1 {
		d = b
		goto b
	}
	w = 4
	x = Fn9542(m, j, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	k = j
	l = w
	n = 5
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
p:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
q:
	z = 0
	Fn8924(m, z, 2, 8590152, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, c, f, H, g, I, J, o, p, K, q, h, L, N, r int32
	var s, O, t, i, P, Q, u, R, S, j, v, w, x, T, U, d int32
	var y, V, W, e, X, z, Y, Z, aa, A, B, k, l, n, C, D int32
	var E, F, ab int32
	b = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	p = Fn9542(m, g, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		A = g
		B = o
		goto e
	}
	q = p
j:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	s = Fn9542(m, h, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	t = s
l:
	if f == 2 {
		d = b
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto m
	}
	u = 3
	R = Fn9548(m, i, c+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	k = i
	l = u
	n = 0
g:
	C = k
	D = l
	E = n
	F = 9
n:
	Fn9525(m, F, D, 0, E, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
h:
	Fn9524(m, 2, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		C = b
		D = b
		E = 0
		F = 1
		goto n
	}
a:
	return
e:
	k = A
	l = B
	n = 4
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = N
	goto l
b:
	y = Fn3616(m, d, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn3619(m, q, t, y, W, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(e) <= 4294967279 {
		goto o
	}
	if e == -1 {
		goto c
	}
	switch e + 16 {
	case 0:
		goto p
	default:
	case 12:
		goto q
	}
	Fn11873(m, 8589563, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	if f != 4 {
		d = b
		goto b
	}
	j = l0 + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if v != 6 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	d = U
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	goto f
r:
	if v == 1 {
		d = b
		goto b
	}
	w = 4
	x = Fn9542(m, j, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	k = j
	l = w
	n = 5
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
p:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
q:
	z = 0
	Fn8924(m, z, 2, 8590152, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, c, f, H, g, I, J, o, p, K, q, h, L, N, r int32
	var s, O, t, i, P, Q, u, R, S, j, v, w, x, T, U, d int32
	var y, V, W, e, X, z, Y, Z, aa, A, B, k, l, n, C, D int32
	var E, F, ab int32
	b = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	p = Fn9542(m, g, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		A = g
		B = o
		goto e
	}
	q = p
j:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	s = Fn9542(m, h, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	t = s
l:
	if f == 2 {
		d = b
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto m
	}
	u = 3
	R = Fn9548(m, i, c+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	k = i
	l = u
	n = 0
g:
	C = k
	D = l
	E = n
	F = 9
n:
	Fn9525(m, F, D, 0, E, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
h:
	Fn9524(m, 2, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		C = b
		D = b
		E = 0
		F = 1
		goto n
	}
a:
	return
e:
	k = A
	l = B
	n = 4
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = N
	goto l
b:
	y = Fn3616(m, d, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn3622(m, 0, q, t, W, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(e) <= 4294967279 {
		goto o
	}
	if e == -1 {
		goto c
	}
	switch e + 16 {
	case 0:
		goto p
	default:
	case 12:
		goto q
	}
	Fn11873(m, 8589563, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	if f != 4 {
		d = b
		goto b
	}
	j = l0 + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if v != 6 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	d = U
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	goto f
r:
	if v == 1 {
		d = b
		goto b
	}
	w = 4
	x = Fn9542(m, j, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	k = j
	l = w
	n = 5
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
p:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
q:
	z = 0
	Fn8924(m, z, 2, 8590152, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, c, f, H, g, I, J, o, p, K, q, h, L, N, r int32
	var s, O, t, i, P, Q, u, R, S, j, v, w, x, T, U, d int32
	var y, V, W, e, X, z, Y, Z, aa, A, B, k, l, n, C, D int32
	var E, F, ab int32
	b = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	p = Fn9542(m, g, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		A = g
		B = o
		goto e
	}
	q = p
j:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	s = Fn9542(m, h, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	t = s
l:
	if f == 2 {
		d = b
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto m
	}
	u = 3
	R = Fn9548(m, i, c+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	k = i
	l = u
	n = 0
g:
	C = k
	D = l
	E = n
	F = 9
n:
	Fn9525(m, F, D, 0, E, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
h:
	Fn9524(m, 2, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		C = b
		D = b
		E = 0
		F = 1
		goto n
	}
a:
	return
e:
	k = A
	l = B
	n = 4
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = N
	goto l
b:
	y = Fn3616(m, d, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn3622(m, 1, q, t, W, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(e) <= 4294967279 {
		goto o
	}
	if e == -1 {
		goto c
	}
	switch e + 16 {
	case 0:
		goto p
	default:
	case 12:
		goto q
	}
	Fn11873(m, 8589563, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	if f != 4 {
		d = b
		goto b
	}
	j = l0 + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if v != 6 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	d = U
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	goto f
r:
	if v == 1 {
		d = b
		goto b
	}
	w = 4
	x = Fn9542(m, j, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	k = j
	l = w
	n = 5
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
p:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
q:
	z = 0
	Fn8924(m, z, 2, 8590152, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, y, z, A, B, b, d, C, D, k, l, n, E, F, G, H int32
	var o, p, I, q, J, r, K, L, N, O, e, s, P, c, t, Q int32
	var u, R, S, f, h, T, U, V, W, v, X, w, Y, x, Z, i int32
	var g, aa int32
	j = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < j {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A == 10 {
		goto j
	}
	b = l0
k:
	d = m.G0
	C = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(d) <= uint32(C) {
		goto l
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch k - 6 {
	case 0:
		goto m
	case 1, 2:
		goto n
	default:
		i = j
	}
c:
	m.G0 = d
	g = i
a:
	aa = m.G0
	m.G0 = aa + 32
	return g
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = B + 8
	goto k
d:
	i = 1
	goto c
l:
	Fn10088(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto d
	}
e:
	return 0
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if H != 0 {
		goto o
	}
	q = k
p:
	switch q&255 - 7 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if X == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Y & -33
	m.G0 = d
	g = 0
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = l << 2
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1+n))) = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + 1
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(l2+n))) = G
	m.G0 = d
	g = 0
	goto a
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Z & -33
	goto d
f:
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = P
	t = s
u:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q&4 != 0 {
		goto v
	}
	u = c + 24
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 12 {
		f = c
		h = u
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	f = S
	h = u
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if T == 0 {
		goto h
	}
	U = Fn3657(m, f, l1, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if U == 0 {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if W != 0 {
		goto t
	}
h:
	v = t - 1
	if v != 0 {
		c = h
		t = v
		goto u
	}
	goto b
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+56))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	e = N
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	e = J
	goto f
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&32 != 0 {
		i = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p | 32
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = I
	goto p
v:
	f = c
	h = c + 16
	goto g
s:
	m.G0 = d
	g = 0
	goto a
}
func Fn3994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, p, q, r, g, s, t, u, e, f, v, w, x, y int32
	var z, A, B, c, h, C, D, E, i, F, G, H, I, J, K, L int32
	var N, j, O, P, Q, R, S, k, T, U, V, W, X, l, Y, Z int32
	var aa, ab, ac, n, ad, ae, af, ag, ah int32
	d = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 84
	if q == 8 {
		goto d
	}
	g = d
e:
	s = Fn9561(m, p, g, 9287076, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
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
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, 0, F, G)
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
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11869(m, 0, 8914978, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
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
	Fn4094(m, V, aa, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4281(m *base.Module, l0 int32) {
	a := m.M
	var i, y, e, j, z, d, A, B, k, C, l, D, n, o, E, p int32
	var F, f, q, G, r, g, b, H, I, s, J, t, K, L, h, c int32
	var N, O, u, P, v, Q, w, x int32
	var R, S, T, U, V, W, X, Y, Z int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		e = y
		j = i * 24
		for {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
			if z == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(e)))
				A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
				if A&16 == 0 {
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(d)+84))
					k = Fn11325(m, 25543944, base.I32_rotl(B, int32(29)))
					a = m.M
					if k == 0 {
						l = 0
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(k)))
						l = C
					}
					R = *(*int64)(unsafe.Add(a, uint32(d)+48))
					S = *(*int64)(unsafe.Add(a, uint32(d)+12))
					D = *(*int32)(unsafe.Add(a, uint32(d)+76))
					T = *(*int64)(unsafe.Add(a, uint32(d)+4))
					base.MemoryCopy(m, d, l, int32(156))
					*(*int64)(unsafe.Add(a, uint32(d)+4)) = T
					*(*int32)(unsafe.Add(a, uint32(d)+76)) = D
					*(*int64)(unsafe.Add(a, uint32(d)+12)) = S
					*(*int64)(unsafe.Add(a, uint32(d)+48)) = R
				}
			}
			n = 24
			o = j - n
			if o != 0 {
				e = e + n
				j = o
				continue
			}
			break
			break
		}
	} else {
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if E == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		if p == 0 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			f = F
			q = p * 24
			for {
				G = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
				if G == 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(f)))
					g = *(*int32)(unsafe.Add(a, uint32(r)+36))
					if g == 0 {
					} else {
						b = *(*int32)(unsafe.Add(a, uint32(g)))
						if b == 0 {
							h = g
						} else {
							H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
							if H&16 == 0 {
								h = g
							} else {
								I = *(*int32)(unsafe.Add(a, uint32(b)+84))
								s = Fn11325(m, 25543944, base.I32_rotl(I, int32(29)))
								a = m.M
								if s == 0 {
									t = 0
								} else {
									J = *(*int32)(unsafe.Add(a, uint32(s)))
									t = J
								}
								U = *(*int64)(unsafe.Add(a, uint32(b)+48))
								V = *(*int64)(unsafe.Add(a, uint32(b)+12))
								K = *(*int32)(unsafe.Add(a, uint32(b)+76))
								W = *(*int64)(unsafe.Add(a, uint32(b)+4))
								base.MemoryCopy(m, b, t, int32(156))
								*(*int64)(unsafe.Add(a, uint32(b)+4)) = W
								*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
								*(*int64)(unsafe.Add(a, uint32(b)+12)) = V
								*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
								L = *(*int32)(unsafe.Add(a, uint32(r)+36))
								h = L
							}
						}
						c = *(*int32)(unsafe.Add(a, uint32(h)+4))
						if c == 0 {
						} else {
							N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
							if N&16 == 0 {
							} else {
								O = *(*int32)(unsafe.Add(a, uint32(c)+84))
								u = Fn11325(m, 25543944, base.I32_rotl(O, int32(29)))
								a = m.M
								if u == 0 {
									v = 0
								} else {
									P = *(*int32)(unsafe.Add(a, uint32(u)))
									v = P
								}
								X = *(*int64)(unsafe.Add(a, uint32(c)+48))
								Y = *(*int64)(unsafe.Add(a, uint32(c)+12))
								Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
								Z = *(*int64)(unsafe.Add(a, uint32(c)+4))
								base.MemoryCopy(m, c, v, int32(156))
								*(*int64)(unsafe.Add(a, uint32(c)+4)) = Z
								*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
								*(*int64)(unsafe.Add(a, uint32(c)+12)) = Y
								*(*int64)(unsafe.Add(a, uint32(c)+48)) = X
							}
						}
					}
				}
				w = 24
				x = q - w
				if x != 0 {
					f = f + w
					q = x
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn4478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn9488(m, 2, F, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 39
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = Fn27127(m, I, f+1, l1+16, J, b+44)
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
	g = Fn9485(m, c&-8+24)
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
	Fn9438(m, r)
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
	Fn11865(m, u, 9228203, b)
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
	i = Fn27132(m, w, l1+16, x, b+44)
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
	e = Fn9485(m, h+2)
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
	Fn27978(m, i)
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
	Fn11865(m, o, 9228203, b+32)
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
	Fn11865(m, 1, 9228203, b+16)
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
func Fn4509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, f, C, n, D, g, E, o, p, q, F, h, G, H, i int32
	var I, J, j, K, L, r, N, O, P, s, e, Q, k, t, u, R int32
	var v, w, S, T, U, x, b, V, y, W, z, X, Y, A, B, l int32
	d = m.G0
	c = d + -64
	m.G0 = c
	f = Fn9485(m, l1&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if l1 != 0 {
		goto f
	}
g:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+n))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	g = Fn9485(m, l3&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	o = g + 16
	if l3 != 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+o))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if F&4 == p {
		j = q
		goto d
	}
	h = Fn9469(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, h, H, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if I&64 != 0 {
		j = h
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	j = h
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 0
	Fn10032(m, j, K, L, d+-48, 2, d+-32, r, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn11796(m, d+-32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn11796(m, d+-16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch s {
	case 0:
		l = s
		goto e
	default:
	case 4:
		goto j
	}
	e = Fn10019(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	k = d + -48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if t == 10 {
		goto k
	}
	v = k
	w = t
l:
	switch w&255 - 2 {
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
	case 8, 9, 13, 15:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 14:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	default:
		x = 8710061
	}
B:
	b = x
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	Fn11871(m, 8919904, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	z = W - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	if y&128 != 0 {
		goto C
	}
	Fn9438(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
c:
	Fn11796(m, d+-48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	l = -1
e:
	m.G0 = c - -64
	return l
b:
	return 0
f:
	base.MemoryCopy(m, n, l2, l1)
	goto g
h:
	base.MemoryCopy(m, o, l4, l3)
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = 0
	l = base.B2i32(B < A) - base.B2i32(A < B)
	goto e
z:
	x = 8704188
	goto B
n:
	b = 8779819
	goto a
m:
	b = 8799752
	goto a
u:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b = 8493834
	goto a
y:
	b = 8894789
	goto a
x:
	b = 8890053
	goto a
r:
	b = 8414624
	goto a
w:
	b = 8837936
	goto a
v:
	b = 8838188
	goto a
t:
	b = 8868385
	goto a
q:
	b = 8757634
	goto a
p:
	b = 8493975
	goto a
o:
	b = 8459706
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	b = U + 16
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	w = R
	goto l
C:
	Fn27978(m, e)
	a = m.M
	goto c
}
func Fn4630(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn9525(m, 3, 1, S+16, 0, d)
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
	Fn11869(m, E, 8479551, E)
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
	z = *(*int32)(unsafe.Add(a, _consts[55]))
	A = 0
	Fn8924(m, A, 8192, 8910371, A)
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
	Fn11869(m, y, 8915501, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	Fn9524(m, 1, 2)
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
	I = Fn9548(m, h, c+12, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
	p = 0
	Fn9525(m, 9, 1, p, p, h)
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
	W = Fn9548(m, l, c+12, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto g
	}
	w = 0
	Fn9525(m, 9, 2, w, w, l)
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
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn9525(m, 9, 1, 0, 18, d)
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
func Fn4776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, x, y, z, j, A, B, f, k, C, l, D, E, d, g int32
	var F, n, o, h, G, H, p, I, q, J, K, L, r, N, e, O int32
	var i, P, s, t, Q, R, S, T, U, V, u, W, X, Y, Z, aa int32
	var v, ab, ac, ad, ae, af int32
	var w, ag, ah int64
	_, _, _, _, _, _, _ = D, J, O, Q, U, Z, ac
	c = m.G0
	b = c + -64
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -8
	y = Fn9560(m, x, 9066092, c+-16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(j)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = j - B
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	n = base.B2i32(F == 47)
	o = g - n
	if uint32(o) < 5 {
		goto c
	}
	h = d + 16 + n
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if G^1634234414|(H^114) != 0 {
		goto c
	}
	if o == 5 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if p == 92 {
		goto d
	}
	if p != 47 {
		goto c
	}
d:
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	q = 0
	J = Fn10001(m, I, q, 8396585, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
e:
	C = *(*int32)(unsafe.Add(a, _consts[56]))
	l = 0
	D = Fn10001(m, C, l, 8490495, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	r = 16
	N = m.G0
	e = N - r
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	w = 1000000000
	O = Fn27713(m, 0, w, e+8)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ah = base.I64_div_u_s(ag, w)
	m.G0 = e + 16
	i = Fn4886(m, L, d+r, g, 8993324, 2, c+-4, base.I32_wrap_i64(ah))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != W {
		goto g
	}
h:
	Fn4816(m, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = Fn4818(m, Y, c+-4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	ab = *(*int32)(unsafe.Add(a, _consts[57]))
	ac = Fn10001(m, ab, 0, 8580213, c+-32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	U = Fn10001(m, s, 0, 8908261, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Q = Fn10001(m, s, 0, 8575385, c+-48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	goto h
}
func Fn5327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, c, b, y, o, z, A, B, C, j, k, D, E, p, F, q int32
	var r, e, G, H, s, I, J, K, l, t, L, N, f, u, d, O int32
	var P, v, Q, R, w, S, T, U, V, h, x, W, X, Y, Z, i int32
	var n int64
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -8
	o = -1
	z = Fn9560(m, y, 8993381, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		i = o
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if j == 0 {
		i = o
		goto d
	}
	k = 9099561
	D = Fn27955(m, k)
	a = m.M
	switch D - 6 {
	case 0:
		goto h
	case 1, 2, 4, 6, 9:
		goto i
	case 3:
		r = 34
		goto e
	case 5:
		goto j
	case 7, 10:
		goto k
	case 8:
		goto l
	default:
	}
	e = 2
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5322(m, c+-32, G, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	Fn5440(m, c+-48, j+s+1, 9099561, 5)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn5476(m, c+-48, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t != 0 {
		goto m
	}
	if s&1 == 0 {
		goto f
	}
n:
	Fn5441(m, c+-48, 9049380, 10)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	i = 0
d:
	m.G0 = b - -64
	return i
a:
	return 0
e:
	e = r
	goto b
j:
	F = Fn27956(m, k, 9106707, 11)
	a = m.M
	if F != 0 {
		goto o
	}
	q = 31
p:
	r = q
	goto e
i:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = 16
	goto b
k:
	e = 18
	goto b
h:
	E = Fn27956(m, k, 9114367, 6)
	a = m.M
	if E != 0 {
		goto q
	}
	p = 30
r:
	e = p
	goto b
q:
	p = 66
	goto r
o:
	q = 16
	goto p
m:
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = N
	u = t
	d = g
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	switch O {
	case 0:
		h = d
		goto c
	default:
		v = f
	case 10:
		goto t
	}
u:
	Fn5482(m, c+-48, v, l1, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l4 == 0 {
		goto g
	}
	if d == 0 {
		goto g
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if d == R {
		h = d
		goto c
	}
	w = 0
	Fn8924(m, w, 2, 9286504, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = -1
	goto d
v:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if W&1 != 0 {
		goto n
	}
	goto f
c:
	x = u - 1
	if x != 0 {
		f = f + (L<<1&8 ^ 24)
		u = x
		d = h
		goto s
	}
	goto v
t:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	v = P + 8
	goto u
g:
	if l4 == 0 {
		h = d
		goto c
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	h = V
	goto c
}
func Fn5658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5349(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5929(m, l0, l1, f, R)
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
	c = Fn9459(m)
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
func Fn5680(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5370(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5371(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5684(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5350(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5929(m, l0, l1, f, R)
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
	c = Fn9459(m)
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
func Fn5693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5340(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5373(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5378(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5931(m, l0, l1, f, R)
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
	c = Fn9459(m)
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
func Fn5720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5374(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5375(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5353(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5354(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5931(m, l0, l1, f, R)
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
	c = Fn9459(m)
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
func Fn5726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5357(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5932(m, l0, l1, f, R)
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
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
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
func Fn5737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5380(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5394(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5351(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5352(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5758(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5416(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5368(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5362(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5364(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5366(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5932(m, l0, l1, f, R)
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
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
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
func Fn5779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5360(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5932(m, l0, l1, f, R)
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
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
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
func Fn5780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5310(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5332(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a5, c, a6, k, a7, a8, a9, ba, d, bb, bc, bd, be, g, b, C int32
	var s, bf, ac, h, ad, e, bg, ae, af, t, ag, D, E, bh, bi, ah int32
	var u, ai, bj, F, aj, ak, al, am, G, bk, an, bl, ao, v, ap, H int32
	var I, bm, bn, aq, w, ar, bo, J, as, at, au, av, K, bp, aw, bq int32
	var ax, ay, L, az, N, O, br, aA, x, aB, aC, P, bs, bt, Q, aD int32
	var aE, R, bu, aF, bv, f, aG, aH, bw, aI, bx, by, bz, l, n, bA int32
	var bB, bC, aJ, bD, aK, bE, aL, aM, y, bF, bG, aN, S, i, o, T int32
	var aO, bH, bI, bJ, aP, bK, aQ, bL, aR, aS, z, bM, bN, aT, U, j int32
	var bO, bP, bQ, aU, aV, bR, V, W, aW, X, bS, aX, Y, aY, Z, p int32
	var q, aa, bT, bU, aZ, a0, a1, A, B, bV, bW, bX, a2, a3, ab, bY int32
	var bZ, b0, a4, b1, r int32
	a5 = m.G0
	c = a5 - 16
	m.G0 = c
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch a6 - 4 {
	case 0, 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
c:
	a4 = 0
	Fn8924(m, a4, 2, 8414550, a4)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	r = 65535
d:
	m.G0 = c + 16
	return base.I32_extend16_s(r)
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bA&4 != 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+(bE|n)<<2)))
	if aL == -1 {
		S = n
		goto f
	}
	aM = aL
w:
	y = aM + aK
	bF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bF != n {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bG != 0 {
		goto l
	}
	i = y
m:
	if i == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = 1
	aO = 0
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bH&4 != 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+(bL|T)<<2)))
	if aR == -1 {
		U = aO
		goto g
	}
	aS = aR
y:
	z = aS + aQ
	bM = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bM != T {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bN != 0 {
		goto n
	}
	j = z
o:
	if j == 0 {
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bO != 6 {
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bP != 4 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = 16
	aV = bQ + aU
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	V = l0 + aU
	W = 0
z:
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if aW == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if X == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bS != bR {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if aY == Y {
		A = aV
		B = Y
		goto i
	}
	Z = aX + 17
	p = aV
	q = aY
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aa == 0 {
		goto B
	}
	if q == aa {
		goto p
	}
	bT = Fn27806(m, q)
	a = m.M
	bU = Fn27806(m, aa)
	a = m.M
	if bT == bU {
		goto p
	}
	A = p
	B = q
i:
	bV = Fn27806(m, B)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bX = Fn27806(m, bW)
	a = m.M
	if bV-bX == 0 {
		a3 = W
		goto C
	}
h:
	a2 = W + 1
	if a2 != 16384 {
		V = V + 4
		W = a2
		goto z
	}
	a3 = 65535
C:
	ab = base.I32_extend16_s(a3)
	if 0 <= ab {
		r = ab
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 16
	Fn8924(m, 0, 2, 8952205, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	r = ab
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 16
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = Fn5473(m, bc, c+8, c+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = 0
	if b <= C {
		h = C
		goto q
	}
	s = C
D:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g+s))))
	if bf == 123 {
		h = s
		goto q
	}
	ac = s + 1
	if b != ac {
		s = ac
		goto D
	}
E:
	if b <= 0 {
		goto F
	}
	af = 0
	if b != 1 {
		goto G
	}
	am = g
	G = af
H:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = 8
	bl = int32(*(*uint16)(unsafe.Add(a, uint32((bk^int32(uint32(G&65280)>>(uint(an)%32)))<<1)+uint32(_consts[58]))))
	f = bl ^ G<<(uint(an)%32)
a:
	aG = f & 16383
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aH&64 != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = bw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto k
	}
	if aH&128 != 0 {
		goto I
	}
	Fn9438(m, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
k:
	if bd == 0 {
		r = aG
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9438(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	r = aG
	goto d
s:
	a9 = Fn11646(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	d = a9
	goto j
t:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a7&64 != 0 {
		d = k
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a8 + 1
	d = k
	goto j
b:
	return 0
J:
	if e <= 0 {
		goto K
	}
	ax = g + h
	ay = 0
	if e != 1 {
		goto L
	}
	aE = ax
	R = ay
M:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	aF = 8
	bv = int32(*(*uint16)(unsafe.Add(a, uint32((bu^int32(uint32(R&65280)>>(uint(aF)%32)))<<1)+uint32(_consts[58]))))
	f = bv ^ R<<(uint(aF)%32)
	goto a
e:
	if b <= 0 {
		goto N
	}
	ao = 0
	if b != 1 {
		goto O
	}
	av = g
	K = ao
P:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = 8
	bq = int32(*(*uint16)(unsafe.Add(a, uint32((bp^int32(uint32(K&65280)>>(uint(aw)%32)))<<1)+uint32(_consts[58]))))
	f = bq ^ K<<(uint(aw)%32)
	goto a
Q:
	if h^-1+b == e {
		goto e
	}
	if e != 0 {
		goto J
	}
	goto e
q:
	if b == h {
		goto E
	}
	ad = h + 1
	if b <= ad {
		goto e
	}
	e = 0
R:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e+(g+ad)))))
	if bg == 125 {
		goto Q
	}
	ae = e + 1
	if h^-1+b != ae {
		e = ae
		goto R
	}
	goto e
F:
	f = 0
	goto a
G:
	t = g
	ag = b & 2147483646
	D = af
S:
	E = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t+E))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ah = 65280
	u = 8
	ai = int32(*(*uint16)(unsafe.Add(a, uint32((bi^int32(uint32(D&ah)>>(uint(u)%32)))<<(uint(E)%32))+uint32(_consts[58]))))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32((bh^int32(uint32((ai^D<<(uint(u)%32))&ah)>>(uint(u)%32)))<<(uint(E)%32))+uint32(_consts[58]))))
	F = bj ^ ai<<(uint(u)%32)
	aj = 2
	ak = t + aj
	al = ag - aj
	if al != 0 {
		t = ak
		ag = al
		D = F
		goto S
	}
	if b&1 == 0 {
		f = F
		goto a
	}
	am = ak
	G = F
	goto H
N:
	f = 0
	goto a
O:
	v = g
	ap = b & 2147483646
	H = ao
T:
	I = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v+I))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aq = 65280
	w = 8
	ar = int32(*(*uint16)(unsafe.Add(a, uint32((bn^int32(uint32(H&aq)>>(uint(w)%32)))<<(uint(I)%32))+uint32(_consts[58]))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32((bm^int32(uint32((ar^H<<(uint(w)%32))&aq)>>(uint(w)%32)))<<(uint(I)%32))+uint32(_consts[58]))))
	J = bo ^ ar<<(uint(w)%32)
	as = 2
	at = v + as
	au = ap - as
	if au != 0 {
		v = at
		ap = au
		H = J
		goto T
	}
	if b&1 == 0 {
		f = J
		goto a
	}
	av = at
	K = J
	goto P
K:
	f = 0
	goto a
L:
	L = ax
	az = e & 2147483646
	N = ay
U:
	O = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	aA = 65280
	x = 8
	aB = int32(*(*uint16)(unsafe.Add(a, uint32((br^int32(uint32(N&aA)>>(uint(x)%32)))<<(uint(O)%32))+uint32(_consts[58]))))
	aC = 2
	P = L + aC
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aB^N<<(uint(x)%32))&aA)>>(uint(x)%32))^bs)<<(uint(O)%32))+uint32(_consts[58]))))
	Q = bt ^ aB<<(uint(x)%32)
	aD = az - aC
	if aD != 0 {
		L = P
		az = aD
		N = Q
		goto U
	}
	if e&1 == 0 {
		f = Q
		goto a
	}
	aE = P
	R = Q
	goto M
I:
	Fn27978(m, d)
	a = m.M
	goto k
f:
	i = S
	goto m
v:
	bB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(n) < uint32(bB) {
		goto V
	}
W:
	i = 0
	goto m
V:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aJ = bC + 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if bD != 0 {
		S = aJ
		goto f
	}
	goto W
X:
	S = n
	goto f
l:
	aN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aN != -1 {
		aM = aN
		goto w
	}
	goto X
g:
	j = U
	goto o
x:
	bI = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(T) < uint32(bI) {
		goto Y
	}
Z:
	j = 0
	goto o
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aP = bJ + 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if bK != 0 {
		U = aP
		goto g
	}
	goto Z
aa:
	U = aO
	goto g
n:
	aT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aT != -1 {
		aS = aT
		goto y
	}
	goto aa
r:
	A = a0
	B = Y
	goto i
B:
	A = p
	B = q
	goto i
p:
	aZ = 1
	a0 = p + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a1 != 0 {
		Z = Z + aZ
		p = a0
		q = a1
		goto A
	}
	goto r
	goto r
}
func Fn5859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5383(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5391(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5420(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5426(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5887(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5408(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5888(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5400(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5928(m, l0, l1, f, R)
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
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4243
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
func Fn5889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5410(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5965(m, l0, l1, f, R)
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
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4261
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
func Fn5891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5342(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5412(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5953(m, l0, l1, f, R)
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
	c = Fn9459(m)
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
func Fn5893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5413(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5970(m, l0, l1, f, R)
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
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4262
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
func Fn5899(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5407(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5964(m, l0, l1, f, R)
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
	c = Fn9459(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4265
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
func Fn5900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5414(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5399(m, l0, p, b, b+8, b+6)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn6040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, x, y, b, z, A, B, C, c, h, D, j, d, E, F int32
	var k, l, G, H, I, i, n, e, o, J, K, p, q, L, f, N int32
	var O, r, P, Q, R, s, t, g, S, T, u int32
	_, _, _ = B, H, Q
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x-32)))
	b = *(*int32)(unsafe.Add(a, uint32(y)+192))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if z&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[59]))
	Q = Fn9569(m, l1, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(s-16))) = b
	*(*int64)(unsafe.Add(a, uint32(s-12))) = 4294967296
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = g
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if S&64 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	u = 262
f:
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = u
	return
b:
	Fn9523(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
c:
	A = *(*int32)(unsafe.Add(a, _consts[59]))
	B = Fn9569(m, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = b - 48
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(c-16))) = b
	*(*int64)(unsafe.Add(a, uint32(c-12))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(c-32))) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = k
	return
g:
	k = 6
	goto h
d:
	G = *(*int32)(unsafe.Add(a, _consts[60]))
	H = Fn9569(m, l1, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(i-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(i-16))) = b
	*(*int32)(unsafe.Add(a, uint32(i-12))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = e
	o = 6
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if J&64 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	p = 262
j:
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = f
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if N&64 != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	r = 262
l:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = r
	return
i:
	p = o
	goto j
k:
	r = o
	goto l
e:
	u = 6
	goto f
}
func Fn6251(m *base.Module, l0 int32, l1 int32) {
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
	Z = Fn9555(m, h, b+12, b+8, F)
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
	Fn9525(m, p, o, 0, q, n)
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
	aq = Fn27942(m, k+16, c+16, R)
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
	Fn9524(m, B, B)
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
	al = Fn11765(m, c)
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
	as = Fn9980(m, ar, 8879852, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, _consts[62]))
	az = Fn9569(m, l1, ay)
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
func Fn6514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, h, i, j, k, l, n, o, p, q, e, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, f, E, F, G, d, H, g int32
	var I, J, K, L, N, O, P, Q, R, S int32
	var T, U int64
	_ = P
	c = m.G0
	b = c + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	i = Fn9560(m, h, 8710251, c+-32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n <= 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e <= 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch u + 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		f = e
	}
h:
	if uint32(f) <= 8191 {
		goto i
	}
	d = Fn9469(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 545460846592
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	U = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = Fn27408(m, g, I, T, U, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+143)) = uint8(R)
	S = Fn27955(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
b:
	m.G0 = b - -64
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6476(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6476(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	Fn9533(m, 3, 9211844, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6476(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	Fn11863(m, 2, 8876846, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = D
	goto h
f:
	Fn9533(m, 1, 8541786, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6476(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	Fn9533(m, 2, 8955406, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6476(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	Fn9533(m, 3, 8955406, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn6476(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	Fn9438(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[64]))
	P = Fn9980(m, O, 8590594, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6765(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9560(m, o, 8701689, b+16)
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
	e = Fn9460(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(A)
	N = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = N
	B = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(B)
	c = e
d:
	*(*int32)(unsafe.Add(a, uint32(f-4152))) = c
	g = Fn9459(m)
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
	F = *(*int32)(unsafe.Add(a, _consts[67]))
	j = b + 20
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[68])) = F
	*(*int32)(unsafe.Add(a, _consts[69])) = 1
	G = Fn6725(m, f-4168, 0)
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
	Fn9438(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	P = *(*int64)(unsafe.Add(a, uint32(b+20)))
	*(*int64)(unsafe.Add(a, _consts[68])) = base.I64_rotl(P, int64(32))
c:
	m.G0 = b + 32
	return
a:
	return
e:
	h = 0
	Fn11869(m, h, 8872095, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
f:
	d = Fn9460(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(u)
	L = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	v = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	c = d
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	x = Fn11845(m, 0, 8951914, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto d
h:
	O = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_rotl(O, int64(32))
	goto i
j:
	I = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(f-4160))) = I
	goto k
l:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn6784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, q, r, s, t, u, g, v, h, w, i, x, y int32
	var z, j, k, A, B, C, l, n, D, o, E, F, G, H, I, f int32
	var J, K, L, p, N int32
	d = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*int8)(unsafe.Add(a, uint32(e-4059))))
	r = int32(*(*int8)(unsafe.Add(a, uint32(e-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(c+-40))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -8
	t = Fn9560(m, s, 9038542, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	g = e - 4128
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i != 0 {
		goto d
	}
	j = r
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 0 {
		goto f
	}
	l = q
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n == 0 {
		goto h
	}
	H = Fn7437(m, n, 4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
i:
	if f == -500 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = Fn7439(m, J, K, j, l, f, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	m.G0 = b - -64
	return
a:
	return
c:
	h = 0
	Fn11869(m, h, 8894106, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 1 {
		z = int32(*(*int8)(unsafe.Add(a, uint32(i))))
		j = z
		goto e
	}
	Fn9533(m, 2, 8601750, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 1 {
		C = int32(*(*int8)(unsafe.Add(a, uint32(k))))
		l = C
		goto g
	}
	Fn9533(m, 3, 8601750, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e-4052))))
	if D == 1 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(e-4056)))
	f = G
	goto i
k:
	o = 0
	Fn8924(m, o, 8192, 9254036, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[63]))
	if F != 0 {
		goto b
	}
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6890(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, j, k, l, z, A, e, n, B, C, D, h, E, o, f int32
	var F, p, g, G, H, I, J, q, i, b, c, r, K, L, s, t int32
	var u, v, N, O, w, d, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto b
	}
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l+j) {
		goto c
	}
	h = l
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = E | 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	if h == 0 {
		goto e
	}
	f = h
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 1
	g = int32(uint32(f-p) >> (uint(p) % 32))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F+g*G, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		r = f
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = q + i*g
	c = q + f*i
	if i == 32 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
i:
	if g != 0 {
		f = g
		goto f
	}
	r = 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = r
	t = L
	u = K + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	v = t & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	N = *(*int32)(unsafe.Add(a, _consts[63]))
	if N != 0 {
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = O + w*s
	if w == 32 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ab
n:
	P = m.G0
	m.G0 = P + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = A * k
	n = Fn9490(m, z, 2, e, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if e != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C << 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = D
	goto d
a:
	return
o:
	base.MemoryFill(m, n+e, int32(0), e)
	goto p
e:
	s = 0
	t = o
	u = j
	goto j
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v | 1
	goto l
m:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = Z
	goto n
}
func Fn7321(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn9545(m, C, 2)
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
	Fn9525(m, e, h, 0, g, f)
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
	Fn11869(m, Z, 8604242, Z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
f:
	ao = *(*int32)(unsafe.Add(a, _consts[73]))
	E = Fn11250(m, ao, 8465696, 17)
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
	ar = *(*int32)(unsafe.Add(a, _consts[73]))
	I = Fn11250(m, ar, 8472285, 17)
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
	au = *(*int32)(unsafe.Add(a, _consts[73]))
	N = Fn11250(m, au, 8708651, 14)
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
	ax = *(*int32)(unsafe.Add(a, _consts[73]))
	R = Fn11250(m, ax, 8876303, 17)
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
	aA = *(*int32)(unsafe.Add(a, _consts[73]))
	V = Fn11250(m, aA, 8754928, 16)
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
	aD = Fn11480(m, j, b+12)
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
	am = Fn8995(m)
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
	ak = Fn8907(m, j)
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
	ai = Fn8907(m, j)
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
	Fn9524(m, t, 2)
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
	af = Fn27955(m, d+x)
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
	v = Fn9542(m, c, u)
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
	aq = *(*int32)(unsafe.Add(a, _consts[72]))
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
	at = *(*int32)(unsafe.Add(a, _consts[72]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[72]))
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
	az = *(*int32)(unsafe.Add(a, _consts[72]))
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
	aC = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn8989(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto V
J:
	Fn8994(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn8992(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, ac, b, F, ad, h, ae, G, H, af, I, ag, i, J, K, ah int32
	var L, N, j, ai, O, P, aj, Q, ak, k, R, al, S, T, u, am int32
	var an, U, ao, ap, l, n, o, v, w, x, y, aq, ar, as, z, A int32
	var p, c, at, d, V, q, B, r, C, W, X, e, s, au, Y, D int32
	var E, av, t, Z, aw, aa, ax, f, ab int32
	g = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F&-2 != 2 {
		goto m
	}
	h = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I != 0 {
		i = I
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, 12))
	L = 0
	N = ag
o:
	j = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai != 6 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q != 0 {
		k = Q
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, 12))
	S = ak
	T = 0
q:
	if F == 2 {
		goto c
	}
	u = l0 + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if am == 4 {
		goto r
	}
	U = 3
	ao = Fn9548(m, u, b+28, U)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto c
	}
	l = u
	n = 0
	o = U
d:
	v = l
	w = n
	x = o
	y = 9
h:
	Fn9525(m, y, x, 0, w, v)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
c:
	if 4096 <= uint32(S) {
		goto s
	}
	if 4096 <= uint32(N) {
		goto t
	}
	z = 16
	A = L + z
	p = T + z
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	at = m.G0
	d = at - z
	m.G0 = d
	V = c & 8
	if c&1 != 0 {
		goto u
	}
	if V == 0 {
		goto i
	}
	t = 0
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p+t))))
	if Z != 47 {
		goto w
	}
	aw = Fn27875(m, A, -1, p, t, c)
	a = m.M
	if aw != 0 {
		goto j
	}
	f = 0
b:
	m.G0 = d + 16
	if f != 0 {
		goto x
	}
	ab = 3
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	goto e
m:
	Fn9524(m, 2, 3)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		v = g
		w = g
		x = g
		y = 1
		goto h
	}
a:
	return
f:
	J = 16
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = Fn27955(m, i+J)
	a = m.M
	if K == ah {
		L = i
		N = K
		goto o
	}
	l = h
	n = J
	o = 1
	goto d
n:
	G = 1
	H = Fn9542(m, h, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H != 0 {
		i = H
		goto f
	}
	l = h
	n = 16
	o = G
	goto d
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = Fn27955(m, k+16)
	a = m.M
	if R == al {
		S = R
		T = k
		goto q
	}
	v = j
	w = 16
	x = 2
	y = 9
	goto h
p:
	O = 2
	P = Fn9542(m, j, O)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if P == 0 {
		l = j
		n = 16
		o = O
		goto d
	}
	k = P
	goto g
r:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4096
	Fn8924(m, 0, 2, 8518236, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4096
	Fn8924(m, 0, 2, 8518176, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
u:
	q = A
	B = p
z:
	r = 0
A:
	C = B + r
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if W != 0 {
		goto B
	}
	X = 0
C:
	if X != 0 {
		goto D
	}
	e = q
E:
	s = Fn27874(m, e, -1, d+12, c)
	a = m.M
	if s == 0 {
		goto k
	}
	if s == 47 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = e + au
	goto E
B:
	X = base.B2i32(W != 47)
	goto C
D:
	r = r + 1
	goto A
F:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if s == Y {
		goto l
	}
	D = 0
	if base.B2i32(V == D)|base.B2i32(Y == D) == D {
		goto l
	}
	f = 1
	goto b
k:
	goto F
l:
	E = Fn27875(m, q, e-q, B, r, c)
	a = m.M
	if s == 0 {
		f = E
		goto b
	}
	if E != 0 {
		f = E
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = e + av
	B = C + 1
	goto z
i:
	aa = -1
	ax = Fn27875(m, A, aa, p, aa, c)
	a = m.M
	f = ax
	goto b
j:
	t = t + 1
	goto v
w:
	if Z == 0 {
		goto i
	}
	goto j
x:
	ab = 2
	goto y
}
func Fn7629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t, d, u, v, w int32
	var x, y, z, e, A, B, C, D, E, F, f, G, H, I, J, K int32
	var L, g, N, O, P, Q, R, S, h, T, U, V, W, X, Y, i int32
	var Z, aa, ab, ac, ad int32
	_, _, _, _, _, _, _ = r, x, D, J, Q, W, ac
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn11253(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if l0&1 != 0 {
		goto c
	}
d:
	if l0&2 != 0 {
		goto e
	}
f:
	if l0&4 != 0 {
		goto g
	}
h:
	if l0&8 != 0 {
		goto i
	}
j:
	if l0&16 != 0 {
		goto k
	}
l:
	if l0&32 != 0 {
		goto m
	}
n:
	if l0&64 != 0 {
		goto o
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	c = Fn9971(m, n, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11300(m, q, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	d = Fn9971(m, t, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn11300(m, w, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	z = *(*int32)(unsafe.Add(a, _consts[74]))
	e = Fn9971(m, z, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = Fn11300(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(a, _consts[74]))
	f = Fn9971(m, F, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = Fn11300(m, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[74]))
	g = Fn9971(m, L, 5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn11300(m, P, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
m:
	S = *(*int32)(unsafe.Add(a, _consts[74]))
	h = Fn9971(m, S, 6)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = Fn11300(m, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, _consts[74]))
	i = Fn9971(m, Y, 7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = Fn11300(m, ab, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, g, y, k, z, A, B, o, C, p, D, E, h, c, l int32
	var i, q, j, d, r, n, s, t, u, F, e, G, H, I, J, f int32
	var K, v, w, L int32
	x = m.G0
	b = x - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		h = l1
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if k&65280 != 0 {
		goto g
	}
	o = k
h:
	if o&255 == 6 {
		goto i
	}
	p = Fn9554(m, b, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		h = b
		c = p
		goto b
	}
	Fn9530(m, 1, 4, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	w = b
j:
	Fn11796(m, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	m.G0 = b + 16
	return
b:
	l = c + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = l + i
	if i != 0 {
		goto l
	}
	u = l
m:
	if q-u == i {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	f = F
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&64 != 0 {
		goto n
	}
	v = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	if h != b {
		goto k
	}
	w = h
	goto j
g:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	o = B
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	h = b
	c = C
	goto b
a:
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		f = c
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	f = c
	goto c
e:
	if j == 0 {
		goto d
	}
	e = Fn9485(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if d != 0 {
		goto p
	}
q:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d+16))) = uint8(H)
	f = e
	goto c
l:
	j = 0
	d = i
r:
	r = j + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 32 < uint32(n) {
		goto e
	}
	if n&59 == 9 {
		goto f
	}
	switch n {
	case 0, 10, 11, 12, 32:
		goto f
	default:
		goto e
	}
s:
	u = q
	goto m
f:
	s = 1
	t = d - s
	if t != 0 {
		j = j + s
		d = t
		goto r
	}
	goto s
p:
	base.MemoryCopy(m, e+16, r, d)
	goto q
n:
	v = 6
	goto o
}
func Fn7858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, c, j, V, r, W, X, Y, y, Z, z, A, aa, ab, k, g int32
	var ac, B, ad, ae, af, ag, l, f, d, ah, b, ai, s, C, n, t int32
	var D, E, aj, u, F, ak, G, al, o, am, H, an, I, J, ao, ap int32
	var h, i, v, K, p, w, L, N, aq, x, O, ar, P, as, q, at int32
	var Q, au, R, S, av, aw, e, ax, ay, T, az int32
	U = m.G0
	c = U - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 6 {
		k = l1
		g = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	if r&65280 != 0 {
		goto g
	}
	y = r
h:
	if y&255 == 6 {
		goto i
	}
	z = c + 16
	A = Fn9554(m, z, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		k = z
		g = A
		goto d
	}
	Fn9530(m, 1, 4, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	T = c + 16
j:
	Fn11796(m, T)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	m.G0 = c + 32
	return
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ac == 4 {
		goto l
	}
	ad = Fn9549(m, l2, c+12, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = ag
n:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = Fn9485(m, f&-8+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	b = d + 16
	if f != 0 {
		goto o
	}
p:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(ai)
	if l == 1 {
		goto q
	}
	if l <= 0 {
		goto r
	}
	i = f
	v = l - 1
s:
	K = 0
	if i == K {
		goto t
	}
	p = b + i
	w = K
u:
	L = w + (p - 1)
	if uint32(L) < uint32(b) {
		goto v
	}
	N = w - 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aq == 47 {
		w = N
		goto u
	}
	x = N
w:
	O = x + (p - 1)
	if uint32(O) < uint32(b) {
		goto x
	}
	P = x - 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if as != 47 {
		x = P
		goto w
	}
	q = P
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	if at != 47 {
		goto z
	}
	Q = q - 1
	if uint32(b) <= uint32(p+Q) {
		q = Q
		goto y
	}
	au = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(au)
	e = 1
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	if uint32(i) <= uint32(e) {
		goto e
	}
	if v != 0 {
		i = e
		v = v - 1
		goto s
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
f:
	if k != c+16 {
		goto k
	}
	T = k
	goto j
g:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	y = Y
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = c + 16
	g = Z
	goto d
a:
	return
l:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	l = B
	goto n
m:
	Fn9530(m, 2, 0, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
o:
	base.MemoryCopy(m, b, g+16, f)
	goto p
r:
	Fn9533(m, 2, 9205604, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
q:
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = 0
	if s == C {
		goto A
	}
	n = b + s
	t = C
B:
	D = t + (n - 1)
	if uint32(D) < uint32(b) {
		goto C
	}
	E = t - 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj == 47 {
		t = E
		goto B
	}
	u = E
D:
	F = u + (n - 1)
	if uint32(F) < uint32(b) {
		goto E
	}
	G = u - 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if al != 47 {
		u = G
		goto D
	}
	o = G
F:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	if am != 47 {
		goto G
	}
	H = o - 1
	if uint32(b) <= uint32(n+H) {
		o = H
		goto F
	}
	an = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(an)
	h = 1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	goto e
A:
	h = 0
	goto c
C:
	ap = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ap)
	h = 1
	goto c
E:
	ak = 46
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ak)
	h = 1
	goto c
G:
	I = s + o
	J = 1
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(I+b+J))) = uint8(ao)
	h = I + J
	goto c
t:
	e = 0
	goto b
v:
	aw = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aw)
	e = 1
	goto b
x:
	ar = 46
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ar)
	e = 1
	goto b
z:
	R = i + q
	S = 1
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(R+b+S))) = uint8(av)
	e = R + S
	goto b
}
func Fn7877(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, u, K, k, L, N, v, w, O, l, n, P, Q, x, y, R int32
	var z, A, B, C, D, E, S, g, h, T, o, p, i, U, F, c int32
	var b, d, V, G, W, e, f, X, H, Y, I, J, q, r, s, t int32
	var Z int32
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u&-2 != 2 {
		goto f
	}
	k = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto g
	}
	v = 1
	w = Fn9542(m, k, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 0 {
		I = k
		J = v
		goto d
	}
	l = w
h:
	n = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto i
	}
	x = 2
	y = Fn9542(m, n, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y == 0 {
		I = n
		J = x
		goto d
	}
	z = y
j:
	if u == 2 {
		g = 0
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if A == 3 {
		g = 1
		goto b
	}
	B = 2
	if A != B {
		goto k
	}
	g = 0
b:
	h = l + 16
	T = int32(*(*int8)(unsafe.Add(a, uint32(z)+16)))
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	p = 0
	if o == p {
		c = p
		goto e
	}
	i = o
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i+(h-1)))))
	if T&255 != U {
		goto m
	}
	c = h + i - 1
e:
	if c == 0 {
		goto n
	}
	b = c - h
	if g != 0 {
		goto o
	}
	e = o - b
	f = Fn9485(m, e&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	H = f + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(Y)
	return
c:
	Fn9525(m, t, r, 0, s, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
f:
	Fn9524(m, 2, 3)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		q = j
		r = j
		s = j
		t = 1
		goto c
	}
a:
	return
d:
	q = I
	r = J
	s = 4
	t = 9
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	l = N
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	z = Q
	goto j
r:
	g = base.B2i32(E != 0)
	goto b
k:
	C = 3
	D = l0 + 80
	E = Fn9545(m, D, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if E != 2 {
		goto r
	}
	q = D
	r = C
	s = B
	t = 9
	goto c
m:
	F = i - 1
	if F != 0 {
		i = F
		goto l
	}
	c = p
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
o:
	d = Fn9485(m, b&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = d + 16
	if b != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b+G))) = uint8(W)
	return
s:
	base.MemoryCopy(m, G, h, b)
	goto t
p:
	base.MemoryCopy(m, H, c, e)
	goto q
}
func Fn7921(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9542(m, d, t)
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
	x = Fn9542(m, f, w)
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
	Fn9533(m, 2, 8601750, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
c:
	Fn9525(m, o, q, 0, r, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
f:
	s = 1
	Fn9524(m, s, 4)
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
	I = Fn7437(m, G, 4)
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
	Fn9533(m, 3, 8601750, 0)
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
	A = Fn9542(m, h, z)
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
	C = Fn9542(m, j, B)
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
	J = Fn7441(m, 0, base.I32_extend8_s(H), base.I32_extend8_s(F), I, af, e+16)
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
	ah = Fn7442(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = ah
	goto w
}
func Fn8267(m *base.Module, l0 int32, l1 int32) {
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
	R = Fn8226(m, l0, b)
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
	b = 25489312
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
func Fn8414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, l, B, C, D, E, e, n, F, h, o, p int32
	var i, G, j, q, H, I, J, k, K, L, d, N, r, O, s, P int32
	var t, Q, R, f, S, g, T, u, U, v, V, c, w int32
	x = m.G0
	b = x - 96
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 72
	if z == 8 {
		goto e
	}
	l = 0
f:
	B = Fn9561(m, y, l, 8580222, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	e = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if e == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h == 0 {
		goto h
	}
	o = 1
	p = 0
	i = Fn12257(m, h, -1, p)
	a = m.M
	if i == p {
		j = o
		goto d
	}
	if h == i {
		j = o
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = base.B2i32(G&255 != 0)
d:
	q = j
i:
	if q != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = -1
	if e == 0 {
		c = d
		goto a
	}
	if k == 0 {
		c = d
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N == 0 {
		c = d
		goto a
	}
	r = Fn13140(m, e, J, k, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if r < 0 {
		c = d
		goto a
	}
	s = Fn13135(m, e, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if s < 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	f = R
l:
	if f == 0 {
		c = d
		goto a
	}
	if f == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = S
n:
	if g == 0 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T != 2 {
		c = d
		goto a
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	v = Fn12586(m, U, u, e+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if v < 0 {
		c = d
		goto a
	}
	c = r + s + v
a:
	if c == -1 {
		goto o
	}
	w = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
c:
	m.G0 = b + 96
	return
e:
	l = l0 + 16
	goto f
b:
	return
g:
	n = 0
	Fn11869(m, n, 8490453, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
h:
	q = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826257
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	Fn9533(m, 3, 8683396, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto c
k:
	f = 0
	goto l
m:
	g = 0
	goto n
o:
	w = 2
	goto p
}
func Fn8420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, y, b, z, A, B, k, C, D, E, F, c, l, G, g, n int32
	var o, h, H, i, p, I, J, q, f, r, s, K, L, N, O, e int32
	var P, t, Q, u, R, v, S, d, w, x int32
	j = 0
	y = m.G0
	b = y - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	B = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 72
	if A == 8 {
		goto e
	}
	k = j
f:
	C = Fn9561(m, z, k, 9286865, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = *(*int32)(unsafe.Add(a, uint32(F-8)))
	if c == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g == 0 {
		goto h
	}
	n = 1
	o = 0
	h = Fn12257(m, g, -1, o)
	a = m.M
	if h == o {
		i = n
		goto d
	}
	if g == h {
		i = n
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = base.B2i32(H&255 != 0)
d:
	p = i
i:
	if p != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto k
	}
	e = -1
	if c == 0 {
		d = e
		goto b
	}
	if f == 0 {
		d = e
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if P == 0 {
		d = e
		goto b
	}
	t = Fn13139(m, c, r, f, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t < 0 {
		d = e
		goto b
	}
	u = Fn13135(m, c, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if u == -1 {
		d = e
		goto b
	}
	v = Fn13125(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v == -1 {
		d = e
		goto b
	}
	d = t + u + v
b:
	w = d
l:
	if w == -1 {
		goto m
	}
	x = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
c:
	m.G0 = b + 96
	return
e:
	k = l0 + 16
	goto f
a:
	return
g:
	l = 0
	Fn11869(m, l, 8490453, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	p = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8825227
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	Fn9533(m, 3, 8683396, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
k:
	K = Fn13139(m, c, r, f, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto o
	}
	N = Fn13125(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = N
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	x = 2
	goto n
}
func Fn8761(m *base.Module, l0 int32, l1 int32) int32 {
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
	m.T0[A].(func(*base.Module, int32, int32, int32, int32))(m, h, 2030, 9209277, 8918484)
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
	Fn11796(m, Q+i)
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
	m.T0[N].(func(*base.Module, int32, int32, int32, int32))(m, n, 2014, 9209277, 8901909)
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
func Fn8867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	w = *(*int32)(unsafe.Add(a, uint32(l6)+556))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32))(m, l6, 2014, 9209277, v)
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if g != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[78]))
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
	r = *(*int32)(unsafe.Add(a, _consts[79]))
	s = *(*int32)(unsafe.Add(a, uint32(l6)+556))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32, int32, int32, int32))(m, l6, 2006, 9209277, r)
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
	Q = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(j)%32))+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn11863(m, j, 8951712, b)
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
func Fn8910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	F = Fn8911(m, l0, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = F
	goto e
m:
	H = *(*int32)(unsafe.Add(a, _consts[81]))
	if base.B2i32(H != 0) == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[82]))
	if t != 0 {
		c = t
		goto d
	}
	k = 0
	u = *(*int32)(unsafe.Add(a, _consts[81]))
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
	g = Fn27955(m, l1)
	a = m.M
	x = g + q
	h = Fn9485(m, x+1)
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
	A = Fn27947(m, d, z)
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
	V = Fn9111(m, b+32, 4096, 8561871, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 4096 <= V {
		goto C
	}
h:
	C = Fn8911(m, b+32, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if C == 0 {
		d = B
		goto x
	}
	Fn9438(m, i)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		r = C
		goto e
	}
a:
	return 0
b:
	Q = Fn9494(m, l1)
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
	Fn9438(m, i)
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
	Fn8924(m, 0, 8, 8955442, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn9284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, h, f, n, i, o, j, c, p, q, r, s, t, u, v int32
	var w, k, x, y, z, A, B, C, D, E, F, e, G, H, I, l int32
	var J, g int32
	var K int64
	d = m.G0
	b = d + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn9485(m, l2&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if l2 != 0 {
		goto e
	}
f:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(o)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j | 128
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	c = Fn9460(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(q)
	K = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	r = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = Fn10034(m, s, c, d+-16, 1, d+-32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	Fn11796(m, d+-32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if t == -1 {
		goto g
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = D&-129 | j&128
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	switch E {
	case 0, 2:
		g = -1
		goto b
	default:
	}
	Fn11632(m, d+-16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e <= 0 {
		g = e
		goto b
	}
	if uint32(e) <= uint32(l2) {
		g = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e - l2
	l = 0
	Fn9216(m, l0, l, 2, l, 77, 9227601, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = l2
b:
	m.G0 = b - -64
	return g
a:
	return 0
e:
	base.MemoryCopy(m, i, l1, l2)
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9289142, d+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, f, e, l, d, n, o, p, i, g, q, r, s, j, t, u int32
	var v, w, x, h, k, y, z, A, B, C, D, E, b int32
	var F, G, H, I, J int64
	c = 0
	f = m.G0
	e = f + -64
	m.G0 = e
	l = Fn27941(m, l0, c, l1)
	a = m.M
	if l != 0 {
		goto e
	}
	if uint32(l1) < 2 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p != 91 {
		goto c
	}
	i = l0 + 1
	g = Fn27941(m, i, 93, l1-2)
	a = m.M
	if g != 0 {
		goto f
	}
g:
	if l3 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	r = Fn11845(m, 0, 9274008, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	b = c
a:
	m.G0 = e - -64
	return b
e:
	d = Fn9464(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 171798691840
		*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l4))) = d
		F = *(*int64)(unsafe.Add(a, _consts[85]))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
		G = *(*int64)(unsafe.Add(a, _consts[86]))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
		H = *(*int64)(unsafe.Add(a, _consts[87]))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
		I = *(*int64)(unsafe.Add(a, _consts[88]))
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = I
		J = *(*int64)(unsafe.Add(a, _consts[89]))
		*(*int64)(unsafe.Add(a, uint32(d)+48)) = J
		b = c
		goto a
	}
b:
	return 0
c:
	if l1 == 0 {
		goto d
	}
	h = Fn27941(m, l0, 58, l1-1)
	a = m.M
	if h == 0 {
		goto d
	}
	k = Fn27940(m, h+1, 0, 10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 65536 <= uint32(k) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	B = Fn9495(m, l0, h-l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = B
	goto a
i:
	j = Fn27940(m, g+2, 0, 10)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if 65536 <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	w = Fn9495(m, i, g+(l0^-1))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
	goto a
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if q == 58 {
		goto i
	}
	goto g
j:
	if l3 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	u = Fn11845(m, 0, 9273942, f+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	b = c
	goto a
d:
	if l3 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0
	D = Fn11845(m, 0, 9273979, f+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	b = c
	goto a
h:
	if l3 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	z = Fn11845(m, 0, 9273942, f+-16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z
	b = c
	goto a
}
func Fn9420(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, t, f, g, u, v, w, h, x, y, i, j, k int32
	var z, A, B, C, D, E, F, G, l, n, H, o, I, p, q, J int32
	var r, K, L, N, s, O int32
	var P int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c != 0 {
		goto d
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O | 33554432
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = d + c*28
	b = d
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+25))))
	if t == 1 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+26))))
	if w == 1 {
		goto i
	}
j:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	switch i - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		goto k
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto a
	default:
	}
	j = i - 180
	if 16 < uint32(j) {
		goto a
	}
	if int32(1)<<(uint(j)%32)&82433 == 0 {
		goto a
	}
k:
	k = b + 27
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if z&2 == 0 {
		goto a
	}
	if uint32(e) <= uint32(b+28) {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+52))))
	switch A - 43 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))))
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o+n<<2)+2)))
	if I&128 == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32(q) <= uint32(p) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(p)
	P = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(P, int64(32))
b:
	J = *(*int32)(unsafe.Add(a, _consts[92]))
	r = 2
	K = *(*int32)(unsafe.Add(a, uint32(o+H<<(uint(r)%32))))
	L = Fn10905(m, K, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(J+L<<(uint(r)%32))))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	s = b + 28
	if uint32(s) < uint32(e) {
		b = s
		goto f
	}
	goto e
g:
	f = 4
	g = b + f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + v<<(uint(f)%32)
	goto h
i:
	h = b + 8
	x = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + y<<4
	goto j
c:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(l)
	goto a
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+53))))
	if E != 2 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+32)))
	G = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if F != G {
		goto a
	}
	l = 34
	goto c
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+53))))
	if B != 2 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+32)))
	D = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if C != D {
		goto a
	}
	l = 18
	goto c
}
func Fn9424(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, w, i, j, d, b, x, k, e, y, z, l, n, A, B, o int32
	var f, C, D, p, q, E, r, g, F, G, s, t, H, h, I, J int32
	var u, v, K int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = w + l2<<5
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l1 != j {
		goto b
	}
	h = c + l1*36
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if l2 != I {
		goto c
	}
	v = 24
d:
	K = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	return
b:
	d = j
a:
	b = c + d*36
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2 == x {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if l2 == B {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != l1 {
		d = r
		goto a
	}
	g = c + l1*36
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if l2 != F {
		goto g
	}
	t = 24
h:
	H = *(*int32)(unsafe.Add(a, uint32(g+t)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != l1 {
		d = k
		goto a
	}
	e = c + l1*36
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if l2 != y {
		goto i
	}
	n = 24
j:
	A = *(*int32)(unsafe.Add(a, uint32(e+n)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z == l2 {
		goto k
	}
	l = 32
l:
	n = l
	goto j
k:
	l = 28
	goto l
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != l1 {
		d = o
		goto a
	}
	f = c + l1*36
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if l2 != C {
		goto m
	}
	q = 24
n:
	E = *(*int32)(unsafe.Add(a, uint32(f+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	return
m:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D == l2 {
		goto o
	}
	p = 32
p:
	q = p
	goto n
o:
	p = 28
	goto p
g:
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G == l2 {
		goto q
	}
	s = 32
r:
	t = s
	goto h
q:
	s = 28
	goto r
c:
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J == l2 {
		goto s
	}
	u = 32
t:
	v = u
	goto d
s:
	u = 28
	goto t
}
func Fn10050(m *base.Module) int32 {
	a := m.M
	var j, n, c, g, C, o, p, D, q, r, h, s, E, F, i, G int32
	var H, I, J, b, t, u, K, k, l, v, w, d, x, L, f, N int32
	var O, P, Q, R, S, T, y, U, z, V, W, X, Y, A, B, e int32
	j = 0
	n = *(*int32)(unsafe.Add(a, _consts[81]))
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
	q = *(*int32)(unsafe.Add(a, _consts[93]))
	if 25636056 < uint32(q) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+60))
	i = Fn11256(m, F)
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
	Fn11264(m, i)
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
		T = Fn11766(m, d+16, S)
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
	*(*int32)(unsafe.Add(a, _consts[93])) = r
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	s = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if s == 0 {
		e = h
		goto a
	}
	Fn11269(m, h, s, 0)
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
func Fn10096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	e = Fn9460(m)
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
	d = Fn9850(m, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = Fn9852(m, r, b+28, b+24, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	Fn11871(m, 9035341, b)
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
	Fn9438(m, d)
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
	Fn27978(m, d)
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
	D = Fn9852(m, C, c+12, c+8, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	Fn11869(m, 0, 8870274, c)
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
func Fn10336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, D, d, j, k, E, l, n, F, f, G, H, g, I int32
	var J, K, L, N, O, b, o, P, Q, p, R, S, T, q, U, V int32
	var c, r, s, t, W, h, u, X, e, Y, v, w, x, Z, i, aa int32
	var y, ab, z, ac, ad, ae, af int32
	var ag int64
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + D
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 8 {
		goto j
	}
	l = d
k:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G == 6 {
		goto l
	}
	g = Fn11641(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g != 0 {
		b = g
		o = g
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if J&6 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = K
	x = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = x
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if aa == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ab - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = m.G0
	m.G0 = af + 32
	return ae + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 == 0 {
		e = c
		goto g
	}
	if r&255 == 10 {
		goto n
	}
	h = c
o:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
	e = h
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+v))) = ag
	w = v
	x = Y
	goto m
d:
	P = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	p = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, o, C, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	q = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	c = p
	goto f
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10314(m, d, l0+L, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == 0 {
		goto b
	}
	c = 25636024
	goto f
j:
	if j != 10 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if E != 8 {
		goto h
	}
	l = k + 8
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	b = 0
	o = H
	goto d
a:
	return 0
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if W == 0 {
		e = t
		goto g
	}
	h = t
	goto o
}
func Fn10432(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn10119(m, l0, o)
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
	Fn10091(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)))
		return t
	}
k:
	u = 25491588
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	h = v - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto l
	}
m:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if w == 1 {
		o = i
		goto e
	}
	e = i
	goto d
c:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
f:
	L = *(*int32)(unsafe.Add(a, _consts[63]))
	if L != 0 {
		goto n
	}
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[94]))
	n = P - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = n
	if n == 0 {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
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
	C = Fn11660(m, b)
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
	Fn11636(m, 18)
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
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, g, l, n, w, x, f, y, b, o, p, z, q, h int32
	var A, B, C, D, r, E, d, j, F, G, k, H, I, J, e, K int32
	var L, i, N, O, P, Q, R, s, S, T, t, U, V int32
	var W int64
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + v
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w == 0 {
		goto f
	}
	f = n
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + y
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o != 8 {
		goto h
	}
	q = g
i:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = B
k:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	k = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if R != 15 {
		s = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
b:
	if d == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return V + 28
f:
	Fn10097(m, l, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = 25636024
		goto g
	}
a:
	return 0
j:
	r = Fn11646(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = r
	j = r
	goto k
d:
	Fn10314(m, g, f, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
m:
	Fn10091(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
h:
	switch o {
	case 0:
		goto m
	default:
		goto d
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if z != 8 {
		goto d
	}
	q = p + 8
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	e = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, j, 2, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == e {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, _consts[63]))
	if Q == 0 {
		s = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N != 1 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(e))) = W
	Fn9481(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, I, e, J, c, b, t, K, L, N, O, P, Q, R, S, T int32
	var U, V, l, W, X, u, Y, Z, aa, v, w, f, ab, x, ac, n int32
	var o, y, z, A, g, B, h, C, ad, p, i, j, ae, D, af, ag int32
	var E, F, G, q, ah, r, ai, aj, d, H, ak, al, am, k int32
	s = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if b == s {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if N != 8 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P == Q {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if R&4 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	Fn11869(m, 0, 9251673, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = U
c:
	m.G0 = e + 16
	return k
h:
	t = 0
	Fn11869(m, t, 8583743, t)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = L
		goto c
	}
a:
	return 0
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V != 2 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l&1 != 0 {
		goto i
	}
	u = l
j:
	if u != 0 {
		goto e
	}
	Fn10109(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&16 != 0 {
		p = c
		i = s
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aa != 8 {
		goto g
	}
	v = 776
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if c == f {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ab&1 != 0 {
		goto l
	}
	A = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(g == c)
	if g == c {
		h = B
		goto d
	}
	if g != 0 {
		A = g
		goto m
	}
	h = B
d:
	C = h
n:
	if C == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = ad
	i = v
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = j + ae + 3
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if af != 1 {
		goto o
	}
	G = D
p:
	q = G << 4
	ah = *(*int32)(unsafe.Add(a, _consts[96]))
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(ah-r) < uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = r + q
	d = r
	H = i
r:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak
	k = l1 + 28
	goto c
i:
	W = *(*int32)(unsafe.Add(a, _consts[98]))
	X = *(*int32)(unsafe.Add(a, uint32(W+l)))
	u = X
	goto j
g:
	Fn10084(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = am
	goto c
k:
	p = w
	i = v
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if x == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = ac
	o = x - 1
t:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = base.B2i32(y == c)
	if y == c {
		h = z
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto t
	}
	h = z
	goto d
s:
	C = 0
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(E) < uint32(j) {
		goto u
	}
	F = j
v:
	G = ag + D - F
	goto p
u:
	F = E
	goto v
q:
	ai = Fn10053(m, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	H = i | 262144
	goto r
}
func Fn11321(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, z, e, g, b, A, p, B, C, D, j, E, F, k, q, r int32
	var G, H, c, l, f, s, I, t, J, d, n, K, L, N, u, o int32
	var v, w, O, P, x, y, h int32
	var Q int64
	i = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = Fn9462(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934572
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if 9 <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8
	C = Fn9469(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
e:
	*(*int64)(unsafe.Add(a, uint32(k))) = -1
	q = k + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		goto f
	}
	x = 0
	y = i
	h = i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h - y + x
	m.G0 = e + 16
	return b
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	E = Fn9485(m, j<<4|8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = E
	goto e
h:
	j = int32(2) << (uint(base.I32_clz(g-1)^31) % 32)
	goto b
d:
	if uint32(g) < 33554433 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	p = 0
	Fn9433(m, p, 9228268, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = p
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = H
	l = i
	f = q
	s = r
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch I {
	case 0:
		o = l
		v = f
		goto j
	default:
	case 10:
		goto k
	}
	d = c
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if K != 0 {
		goto l
	}
	u = n
m:
	Q = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	o = l + 1
	v = f + 16
j:
	w = s - 1
	if w != 0 {
		c = c + (G<<1&8 ^ 24)
		l = o
		f = v
		s = w
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = P
	y = O
	h = o
	goto g
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J != 1 {
		d = c
		goto c
	}
	d = t + 8
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	u = N
	goto m
}
func Fn11348(m *base.Module, l0 int32) {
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
	V = Fn9436(m, j)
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
	al = Fn27942(m, n+16, b+16, P)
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
	g = *(*int32)(unsafe.Add(a, _consts[99]))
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
	c = Fn9485(m, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[99])) = c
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
	ag = Fn11765(m, b)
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
func Fn11998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, p, q, r, c, j, h, i, v, b, w, k, x, y, s int32
	var l, z, d, A, n, t, f int32
	var g, u int64
	o = 33
	if l1&o == o {
		goto f
	}
	e = l1
g:
	if e&1327360 != 0 {
		goto b
	}
	p = 3
	q = e & p
	if q == p {
		goto b
	}
	if q == 0 {
		goto b
	}
	if e&16 == 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
	f = -1
a:
	return f
h:
	if l0 == 0 {
		goto i
	}
	r = l0 + 24
	if uint32(r) < uint32(l0) {
		goto j
	}
	c = Fn27977(m, r)
	a = m.M
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	j = c + 24
	if e&32 == 0 {
		goto l
	}
	if l0 == 0 {
		goto c
	}
	base.MemoryFill(m, j, int32(0), l0)
c:
	f = j
	goto a
f:
	e = l1&-4 | 2
	goto g
i:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
	f = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[10])) = 48
	f = -1
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[10])) = 48
	f = -1
	goto a
l:
	h = l0
	i = j
	g = 0
m:
	v = m.G0
	b = v - 48
	m.G0 = b
	if g < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	w = m.Wasi_snapshot_preview1.Fd_pread(m, int32(-1), b+40, int32(1), g, b+36)
	a = m.M
	k = w & 65535
	if k != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = z
d:
	m.G0 = b + 48
	if d < 0 {
		goto p
	}
	if d == 0 {
		goto c
	}
	n = h - d
	t = d + i
	u = g + base.I64_extend_i32_u(d)
q:
	if n != 0 {
		h = n
		i = t
		g = u
		goto m
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
	d = -1
	goto d
o:
	if k != 76 {
		l = k
		goto e
	}
	x = Fn27714(m, -1, b+8)
	a = m.M
	if x != 0 {
		l = 76
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&2 != 0 {
		goto r
	}
	s = 8
s:
	l = s
e:
	*(*int32)(unsafe.Add(a, _consts[10])) = l
	d = -1
	goto d
r:
	s = 70
	goto s
p:
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	if A == 27 {
		n = h
		t = i
		u = g
		goto q
	}
	Fn27978(m, c)
	a = m.M
	f = -1
	goto a
}
func Fn12005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, f, y, z, A, l, n, B, C, D, E, o, p, F, G int32
	var q, d, r, g, h, s, e, H, t, i, u, I, J, v, j, K int32
	var w, L, N, O, P, k, c int32
	x = m.G0
	b = x - 4160
	m.G0 = b
	if l0 == 0 {
		goto e
	}
	f = -1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch y - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 5
	c = f
a:
	m.G0 = b + 4160
	return c
e:
	*(*int32)(unsafe.Add(a, _consts[10])) = 21
	c = -1
	goto a
h:
	q = 2
	d = l0 + q
	r = l1 - q
	if uint32(r) <= uint32(l1) {
		goto i
	}
	g = 0
j:
	if 108 <= uint32(g) {
		goto k
	}
	h = g
l:
	s = Fn27941(m, d, 0, h)
	a = m.M
	if s != 0 {
		goto m
	}
	e = h
n:
	if e <= 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto c
	}
	t = b - -64
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if t == 0 {
		goto o
	}
	I = Fn27955(m, i)
	a = m.M
	if 4096 < uint32(I+1) {
		goto p
	}
	J = Fn27949(m, t, i)
	a = m.M
	v = J
q:
	j = v
d:
	if j == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if K == 47 {
		goto s
	}
	w = b - -64
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	L = Fn27917(m, l2, 160, 8557721, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	k = L
u:
	if uint32(k) < 160 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 37
r:
	c = -1
	goto a
g:
	if 32 <= uint32(l1) {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
	c = f
	goto a
f:
	if 16 <= uint32(l1) {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[10])) = 28
	c = f
	goto a
z:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (l<<(uint(n)%32) | int32(uint32(l)>>(uint(n)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = b - -64
	B = Fn27917(m, l2, 160, 8431132, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = B
	goto a
x:
	z = Fn27766(m, 1, l0+4, b - -64, 46)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto z
	}
	goto y
b:
	return 0
A:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (o<<(uint(p)%32) | int32(uint32(o)>>(uint(p)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	F = Fn27917(m, l2, 160, 8431156, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = F
	goto a
v:
	D = Fn27766(m, 2, l0+8, b - -64, 46)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto A
	}
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	O = Fn27917(m, l2, 160, 8558088, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	k = O
	goto u
i:
	g = r
	goto j
k:
	h = 108
	goto l
m:
	e = s - d
	goto n
o:
	u = Fn27951(m, i)
	a = m.M
	if u != 0 {
		v = u
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = 48
	j = 0
	goto d
p:
	*(*int32)(unsafe.Add(a, _consts[10])) = 68
	j = 0
	goto d
s:
	w = 9355702
	goto t
}
func Fn12503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, g, j, h, d, k, r, s, E, F, b, l, t, u, v, w int32
	var x, y, f, n, z, i, e, o, A, B, G, H, c, p, C, D int32
	q = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l0 == q {
		goto i
	}
	h = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((d-48)&255) < 10 {
		b = h
		goto a
	}
	if uint32((d&223-65)&255) < 26 {
		b = h
		goto a
	}
	if uint32(d-45) < 2 {
		b = h
		goto a
	}
	if d == 95 {
		b = h
		goto a
	}
	if d == 126 {
		b = h
		goto a
	}
	k = base.I32_extend8_s(d)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r&1 != 0 {
		goto j
	}
	if r&4 == 0 {
		goto k
	}
	if k < 33 {
		b = 1
		goto a
	}
	if k == 33 {
		b = 0
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))))
	b = F
a:
	if b&255 != 0 {
		goto c
	}
	l = j - 33
	if 31 < uint32(l) {
		goto d
	}
	if int32(1)<<(uint(l)%32)&-1778380823 != 0 {
		goto c
	}
	if l != 4 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((t-48)&255) < 10 {
		goto g
	}
	switch t&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
	}
d:
	return l3 ^ 1
c:
	v = l2 & 255
	if j == v {
		goto d
	}
	w = g
	x = j
l:
	if x == 37 {
		goto m
	}
	y = 1
n:
	f = w + y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = 0
	if l0 == z {
		goto o
	}
	i = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((e-48)&255) < 10 {
		c = i
		goto b
	}
	if uint32((e&223-65)&255) < 26 {
		c = i
		goto b
	}
	if uint32(e-45) < 2 {
		c = i
		goto b
	}
	if e == 95 {
		c = i
		goto b
	}
	if e == 126 {
		c = i
		goto b
	}
	o = base.I32_extend8_s(e)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A&1 != 0 {
		goto p
	}
	if A&4 == 0 {
		goto q
	}
	if o < 33 {
		c = 1
		goto b
	}
	if o == 33 {
		c = 0
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))))
	c = H
b:
	if c&255 != 0 {
		goto e
	}
	p = n - 33
	if 31 < uint32(p) {
		goto f
	}
	if int32(1)<<(uint(p)%32)&-1778380823 != 0 {
		goto e
	}
	if p != 4 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((C-48)&255) < 10 {
		goto h
	}
	switch C&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto h
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return 0
i:
	b = q
	goto a
j:
	s = (k - 91) & 255
	if 35 <= uint32(s) {
		b = 0
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[101]))))
	b = E
	goto a
k:
	b = 0
	goto a
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((u-48)&255) < 10 {
		goto c
	}
	switch u&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
m:
	y = 3
	goto n
e:
	if v != n {
		w = f
		x = n
		goto l
	}
	goto f
o:
	c = z
	goto b
p:
	B = (o - 91) & 255
	if 35 <= uint32(B) {
		c = 0
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[101]))))
	c = G
	goto b
q:
	c = 0
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((D-48)&255) < 10 {
		goto e
	}
	switch D&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
		goto f
	}
}
func Fn12582(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bt, b, bu, am, an, h, bv, bw, B, c, bx, by, bz, bA, ao, bB int32
	var bC, bD, i, bE, ap, j, k, l, bF, n, bG, aq, ar, as, at, C int32
	var au, av, aw, D, ax, ay, az, aA, o, E, aB, F, aC, aD, aE, G int32
	var aF, aG, H, I, J, aH, aI, K, L, N, aJ, bH, bI, bJ, d, aK int32
	var p, q, r, bK, s, bL, aL, aM, aN, aO, O, aP, aQ, aR, P, aS int32
	var aT, aU, aV, t, Q, aW, R, aX, aY, aZ, S, a0, a1, T, U, V int32
	var a2, a3, W, X, Y, a4, bM, bN, bO, e, Z, aa, bP, u, v, w int32
	var bQ, x, bR, a5, a6, a7, a8, ab, a9, ba, bb, ac, bc, bd, be, bf int32
	var y, ad, bg, ae, bh, bi, bj, af, bk, bl, ag, ah, ai, bm, bn, aj int32
	var ak, al, bo, bS, bT, bU, g, f, bV, bW, bX, bp, bq, z, bY, bZ int32
	var b0, br, bs, A, b1, b2 int32
	_, _, _ = bv, bY, b1
	bt = m.G0
	b = bt - 48
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bu != 10 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if am == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = Fn12400(m, am, b+44)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if c == 0 {
		goto l
	}
	if B == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if ap != 0 {
		goto m
	}
n:
	aK = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if aK == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = 0
	bK = m.G0
	s = bK - 16
	m.G0 = s
	if p == r {
		e = r
		goto c
	}
	if c == 0 {
		e = r
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bL == 0 {
		e = r
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aM = base.I32_rotl(aL, int32(15))
	aN = aL ^ 15104
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aO != 0 {
		goto o
	}
	aU = aM
	aV = aN
p:
	t = aV * 9
	Q = base.I32_rotl(aU+t, int32(7)) * 5
	if q == 0 {
		T = Q
		U = t
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aW == 0 {
		T = Q
		U = t
		goto h
	}
	R = q + 1
	aX = aW
	aY = Q
	aZ = t
q:
	S = (aZ + aX&255) * 9
	a0 = base.I32_rotl(S+aY, int32(7)) * 5
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a1 != 0 {
		R = R + 1
		aX = a1
		aY = a0
		aZ = S
		goto q
	}
	T = a0
	U = S
h:
	V = 0
	a2 = U * 9
	a3 = 5
	W = base.I32_rotl(T+a2, int32(7)) * a3
	X = W ^ a2 + base.I32_rotl(W, int32(14))
	Y = X ^ W + base.I32_rotl(X, int32(26))
	a4 = Y ^ X + base.I32_rotl(Y, a3)
	bM = Fn12225(m, p, c, q, V, a4^Y+base.I32_rotl(a4, int32(24)), s+12)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bN == V {
		e = V
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	e = bO
c:
	m.G0 = s + 16
	if e != 0 {
		f = e
		goto d
	}
g:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == Z {
		f = Z
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bP != 14 {
		f = Z
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = 0
	bQ = m.G0
	x = bQ - 16
	m.G0 = x
	if u == w {
		g = w
		goto e
	}
	if c == 0 {
		g = w
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bR == 0 {
		g = w
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a6 = base.I32_rotl(a5, int32(15))
	a7 = a5 ^ 15104
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 != 0 {
		goto r
	}
	be = a6
	bf = a7
s:
	y = bf * 9
	ad = base.I32_rotl(be+y, int32(7)) * 5
	if v == 0 {
		ag = ad
		ah = y
		goto i
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bg == 0 {
		ag = ad
		ah = y
		goto i
	}
	ae = v + 1
	bh = bg
	bi = ad
	bj = y
t:
	af = (bj + bh&255) * 9
	bk = base.I32_rotl(af+bi, int32(7)) * 5
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bl != 0 {
		ae = ae + 1
		bh = bl
		bi = bk
		bj = af
		goto t
	}
	ag = bk
	ah = af
i:
	ai = 0
	bm = ah * 9
	bn = 5
	aj = base.I32_rotl(ag+bm, int32(7)) * bn
	ak = aj ^ bm + base.I32_rotl(aj, int32(14))
	al = ak ^ aj + base.I32_rotl(ak, int32(26))
	bo = al ^ ak + base.I32_rotl(al, bn)
	bS = Fn12225(m, u, c, v, ai, bo^al+base.I32_rotl(bo, int32(24)), x+12)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bT == ai {
		g = ai
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	g = bU
e:
	m.G0 = x + 16
	f = g
d:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bW = *(*int32)(unsafe.Add(a, _consts[21]))
	m.T0[bW].(func(*base.Module, int32))(m, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if f == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if b0 != 1 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	b1 = Fn12533(m, l1, A, 510, 2, br, bs, A, A, 9309756, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
a:
	m.G0 = b + 48
	return
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	h = 0
	bv = Fn12533(m, l1, h, 1, 2, an, h, h, h, 9314012, b)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		goto a
	}
b:
	return
l:
	if l1 != 0 {
		goto v
	}
	i = 0
	Fn12202(m, i, i, i, 23, i)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	goto a
v:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if by&2 != 0 {
		goto w
	}
	ao = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12202(m, ao, bB, bC, 23, ao)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto a
w:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12324(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = 0
	bF = m.G0
	n = bF - 16
	m.G0 = n
	if j == l {
		d = l
		goto f
	}
	if c == 0 {
		d = l
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bG == 0 {
		d = l
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = base.I32_rotl(aq, int32(15))
	as = aq ^ 15104
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at != 0 {
		goto x
	}
	az = ar
	aA = as
y:
	o = aA * 9
	E = base.I32_rotl(az+o, int32(7)) * 5
	if k == 0 {
		H = E
		I = o
		goto j
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aB == 0 {
		H = E
		I = o
		goto j
	}
	F = k + 1
	aC = aB
	aD = E
	aE = o
z:
	G = (aE + aC&255) * 9
	aF = base.I32_rotl(G+aD, int32(7)) * 5
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aG != 0 {
		F = F + 1
		aC = aG
		aD = aF
		aE = G
		goto z
	}
	H = aF
	I = G
j:
	J = 0
	aH = I * 9
	aI = 5
	K = base.I32_rotl(H+aH, int32(7)) * aI
	L = K ^ aH + base.I32_rotl(K, int32(14))
	N = L ^ K + base.I32_rotl(L, int32(26))
	aJ = N ^ L + base.I32_rotl(N, aI)
	bH = Fn12225(m, j, c, k, J, aJ^N+base.I32_rotl(aJ, int32(24)), n+12)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bI == J {
		d = J
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	d = bJ
f:
	m.G0 = n + 16
	if d != 0 {
		f = d
		goto d
	}
	goto n
x:
	C = c + 1
	au = at
	av = ar
	aw = as
A:
	D = (aw + au&255) * 9
	ax = base.I32_rotl(D+av, int32(7)) * 5
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ay != 0 {
		C = C + 1
		au = ay
		av = ax
		aw = D
		goto A
	}
	az = ax
	aA = D
	goto y
o:
	O = c + 1
	aP = aO
	aQ = aM
	aR = aN
B:
	P = (aR + aP&255) * 9
	aS = base.I32_rotl(P+aQ, int32(7)) * 5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aT != 0 {
		O = O + 1
		aP = aT
		aQ = aS
		aR = P
		goto B
	}
	aU = aS
	aV = P
	goto p
r:
	ab = c + 1
	a9 = a8
	ba = a6
	bb = a7
C:
	ac = (bb + a9&255) * 9
	bc = base.I32_rotl(ac+ba, int32(7)) * 5
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bd != 0 {
		ab = ab + 1
		a9 = bd
		ba = bc
		bb = ac
		goto C
	}
	be = bc
	bf = ac
	goto s
u:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	bY = Fn12533(m, l1, z, 534, 2, bp, bq, z, z, 9309451, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, aW, W, r, s, X, aX, Y, b, aY, aZ, Z, aa, a0, a1, ab int32
	var t, u, ac, a2, ad, c, ae, v, w, af, a3, ag, d, a4, ah, x int32
	var y, ai, a5, aj, e, ak, z, A, al, a6, am, f, an, B, C, ao int32
	var a7, ap, g, aq, D, E, ar, a8, as, h, at, F, G, au, a9, av int32
	var i, aw, H, I, ax, ba, ay, j, bb, bc, az, aA, bd, be, aB, J int32
	var K, aC, bf, aD, k, aE, L, N, aF, bg, aG, l, aH, O, P, aI int32
	var bh, aJ, n, bi, bj, aK, o, aL, bk, Q, aM, R, S, aN, bl, aO int32
	var p, bm, T, aP, U, V, aQ, bn, aR, q, aS, bo, bp, aT, aU, bq int32
	var br int32
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if aV&67117056 != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[102]))
	if aW == 0 {
		goto a
	}
	W = 8708661
	if l1 == W {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	r = l1
	s = W
v:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if X != aX {
		goto w
	}
	Y = 1
	if X != 0 {
		r = r + Y
		s = s + Y
		goto v
	}
	b = 1
d:
	if b != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < aY {
		goto e
	}
	Fn12681(m, l0, 8708661)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	if aa == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, a0, 8708661, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
e:
	ab = 8411934
	if l1 == ab {
		goto x
	}
	if l1 == 0 {
		goto y
	}
	t = l1
	u = ab
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac != a2 {
		goto A
	}
	ad = 1
	if ac != 0 {
		t = t + ad
		u = u + ad
		goto z
	}
	c = 1
f:
	if c != 0 {
		goto a
	}
	ae = 8948223
	if l1 == ae {
		goto B
	}
	if l1 == 0 {
		goto C
	}
	v = l1
	w = ae
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if af != a3 {
		goto E
	}
	ag = 1
	if af != 0 {
		v = v + ag
		w = w + ag
		goto D
	}
	d = 1
g:
	if d != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 1 < a4 {
		goto s
	}
	ah = 8453634
	if l1 == ah {
		goto F
	}
	if l1 == 0 {
		goto G
	}
	x = l1
	y = ah
H:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ai != a5 {
		goto I
	}
	aj = 1
	if ai != 0 {
		x = x + aj
		y = y + aj
		goto H
	}
	e = 1
h:
	if e != 0 {
		goto c
	}
	ak = 8828615
	if l1 == ak {
		goto J
	}
	if l1 == 0 {
		goto K
	}
	z = l1
	A = ak
L:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if al != a6 {
		goto M
	}
	am = 1
	if al != 0 {
		z = z + am
		A = A + am
		goto L
	}
	f = 1
i:
	if f != 0 {
		goto c
	}
	an = 8994063
	if l1 == an {
		goto N
	}
	if l1 == 0 {
		goto O
	}
	B = l1
	C = an
P:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ao != a7 {
		goto Q
	}
	ap = 1
	if ao != 0 {
		B = B + ap
		C = C + ap
		goto P
	}
	g = 1
j:
	if g != 0 {
		goto c
	}
	aq = 8721464
	if l1 == aq {
		goto R
	}
	if l1 == 0 {
		goto S
	}
	D = l1
	E = aq
T:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ar != a8 {
		goto U
	}
	as = 1
	if ar != 0 {
		D = D + as
		E = E + as
		goto T
	}
	h = 1
k:
	if h != 0 {
		goto c
	}
	at = 8828907
	if l1 == at {
		goto V
	}
	if l1 == 0 {
		goto W
	}
	F = l1
	G = at
X:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if au != a9 {
		goto Y
	}
	av = 1
	if au != 0 {
		F = F + av
		G = G + av
		goto X
	}
	i = 1
l:
	if i != 0 {
		goto c
	}
	aw = 8801599
	if l1 == aw {
		goto Z
	}
	if l1 == 0 {
		goto aa
	}
	H = l1
	I = aw
ab:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ax != ba {
		goto ac
	}
	ay = 1
	if ax != 0 {
		H = H + ay
		I = I + ay
		goto ab
	}
	j = 1
m:
	if j == 0 {
		goto s
	}
c:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 2 < bb {
		goto a
	}
	Fn12681(m, l0, 8948223)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if aA == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aA].(func(*base.Module, int32, int32, int32))(m, bd, 8948223, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	return
a:
	return
t:
	b = 1
	goto d
u:
	b = 0
	goto d
w:
	b = 0
	goto d
b:
	return
x:
	c = 1
	goto f
y:
	c = 0
	goto f
A:
	c = 0
	goto f
B:
	d = 1
	goto g
C:
	d = 0
	goto g
E:
	d = 0
	goto g
s:
	aB = 8546572
	if l1 == aB {
		goto ad
	}
	if l1 == 0 {
		goto ae
	}
	J = l1
	K = aB
af:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aC != bf {
		goto ag
	}
	aD = 1
	if aC != 0 {
		J = J + aD
		K = K + aD
		goto af
	}
	k = 1
n:
	if k != 0 {
		goto a
	}
	aE = 8822255
	if l1 == aE {
		goto ah
	}
	if l1 == 0 {
		goto ai
	}
	L = l1
	N = aE
aj:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aF != bg {
		goto ak
	}
	aG = 1
	if aF != 0 {
		L = L + aG
		N = N + aG
		goto aj
	}
	l = 1
o:
	if l != 0 {
		goto a
	}
	aH = 8481060
	if l1 == aH {
		goto al
	}
	if l1 == 0 {
		goto am
	}
	O = l1
	P = aH
an:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aI != bh {
		goto ao
	}
	aJ = 1
	if aI != 0 {
		O = O + aJ
		P = P + aJ
		goto an
	}
	n = 1
p:
	if n != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 9 < bi {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < bj {
		goto ap
	}
aq:
	Fn12681(m, l0, 8411934)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if aU == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aU].(func(*base.Module, int32, int32, int32))(m, bq, 8411934, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto a
F:
	e = 1
	goto h
G:
	e = 0
	goto h
I:
	e = 0
	goto h
J:
	f = 1
	goto i
K:
	f = 0
	goto i
M:
	f = 0
	goto i
N:
	g = 1
	goto j
O:
	g = 0
	goto j
Q:
	g = 0
	goto j
R:
	h = 1
	goto k
S:
	h = 0
	goto k
U:
	h = 0
	goto k
V:
	i = 1
	goto l
W:
	i = 0
	goto l
Y:
	i = 0
	goto l
Z:
	j = 1
	goto m
aa:
	j = 0
	goto m
ac:
	j = 0
	goto m
ad:
	k = 1
	goto n
ae:
	k = 0
	goto n
ag:
	k = 0
	goto n
ah:
	l = 1
	goto o
ai:
	l = 0
	goto o
ak:
	l = 0
	goto o
al:
	n = 1
	goto p
am:
	n = 0
	goto p
ao:
	n = 0
	goto p
ap:
	aK = 0
	o = aK
	aL = aK
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Q = *(*int32)(unsafe.Add(a, uint32(bk+o)))
	aM = 8411934
	if Q == aM {
		goto as
	}
	if Q == 0 {
		goto at
	}
	R = Q
	S = aM
au:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aN != bl {
		goto av
	}
	aO = 1
	if aN != 0 {
		R = R + aO
		S = S + aO
		goto au
	}
	p = 1
q:
	if p != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	T = *(*int32)(unsafe.Add(a, uint32(bm+o)))
	aP = 8948223
	if T == aP {
		goto aw
	}
	if T == 0 {
		goto ax
	}
	U = T
	V = aP
ay:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aQ != bn {
		goto az
	}
	aR = 1
	if aQ != 0 {
		U = U + aR
		V = V + aR
		goto ay
	}
	q = 1
r:
	if q != 0 {
		goto a
	}
	aS = aL + 1
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if aS < bo {
		o = o + 4
		aL = aS
		goto ar
	}
	goto aq
as:
	p = 1
	goto q
at:
	p = 0
	goto q
av:
	p = 0
	goto q
aw:
	q = 1
	goto r
ax:
	q = 0
	goto r
az:
	q = 0
	goto r
}
func Fn13948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, h, t, u, i, j, v, w, x, y, k, z, A, B int32
	var C, D, E, l, F, G, H, I, e, J, K, L, N, O, n, P int32
	var Q, R, c, o, p, S, q, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, f, ad, b, d, ae int32
	g = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < g {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(h)+116))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+40)))
	if u&8 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 772 {
		goto c
	}
	if i == 65536 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	if j == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2628))
	B = Fn15885(m, l1, j, A, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4241, 8793245)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	Fn13931(m, l0, 80, 786691, l, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
d:
	ae = m.G0
	m.G0 = ae + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if G != 2 {
		goto i
	}
	e = 0
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	switch J {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4261, 8793245)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 80, 786691, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 0
	goto d
h:
	v = Fn15882(m, l1, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4237, 8793245)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 80, 786691, k, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = 0
		goto d
	}
a:
	return 0
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	e = I
	goto j
b:
	d = b
	goto d
e:
	c = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+116))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if S&8 != 0 {
		b = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if q < 772 {
		b = c
		goto b
	}
	if q == 65536 {
		b = c
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if T&32 != 0 {
		b = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if U != 0 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if W == 0 {
		goto o
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l0, 146)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		b = c
		goto b
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4281, 8793245)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, -1, 109, f, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = f
	goto b
k:
	Q = Fn13987(m, l0, l1, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		b = g
		goto b
	}
	goto e
l:
	K = Fn13986(m, l0, l1, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto e
	}
	d = 0
	goto d
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if V != 0 {
		b = c
		goto b
	}
	goto n
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if X&16 == 0 {
		b = c
		goto b
	}
	goto f
	goto f
}
func Fn14406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14317(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = Fn14319(m, l2)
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
	aR = Fn14344(m, f, l1)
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
	a1 = Fn14359(m, l0, 32)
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
	a8 = Fn14396(m, c, l0, b+12, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto b
	}
I:
	ba = Fn14419(m, c, c, 32)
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
	bf = Fn14348(m, c, -1)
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
	bh = Fn14329(m, c, aA, c, b+12, l2)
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
	bn = Fn14359(m, l0, bm<<1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		e = d
		goto c
	}
	bp = Fn14329(m, 0, l0, l0, f, l2)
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
	bd = Fn14430(m, c, 1)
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
func Fn14688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn14695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, I, J, K, b, i, L, N, O, y, p, P, q, r, j, z int32
	var s, Q, e, k, l, R, f, S, t, A, B, g, T, h, C, U int32
	var V, D, W, X, Y, Z, aa, ab, ac, ad, ae, n, u, af, ag, E int32
	var v, F, ah, ai, aj, ak, al, am, an, ao, ap, o, w, aq, ar, G int32
	var x, H, as, c int32
	d = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = Fn14344(m, I, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = d
		goto b
	}
	b = l0 + 44
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L <= 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	y = O & 1
f:
	if y != 0 {
		goto g
	}
h:
	C = 0
i:
	if C&-3 != 4 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = Fn14685(m, X, l2, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		c = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ac = base.I32_div_s(ab+31, int32(32))
	ad = Fn14345(m, aa, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if u < af {
		goto k
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aj = Fn14685(m, ai, l3, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		c = d
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	an = base.I32_div_s(am+31, int32(32))
	ao = Fn14345(m, al, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if w < aq {
		goto m
	}
d:
	c = 1
b:
	return c
a:
	return 0
c:
	if h < 6 {
		goto n
	}
o:
	C = h + 1
	goto i
e:
	y = 0
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p <= 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	q = 0
	r = p
	j = p << 5
q:
	z = r - 1
	s = P + z<<2
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if Q != 0 {
		goto r
	}
	g = q
s:
	if 1 < r {
		q = g
		r = z
		j = j - 32
		goto q
	}
	if g <= 0 {
		h = g
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T <= 661 {
		h = g
		goto c
	}
	goto h
p:
	h = 0
	goto c
r:
	e = q
	k = -2147483648
	l = 32
t:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R&k != 0 {
		goto u
	}
	f = e
v:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if S&int32(uint32(k)>>1) != 0 {
		goto w
	}
	t = f
x:
	A = 2
	B = l - A
	if B != 0 {
		e = t
		k = int32(uint32(k) >> (uint(A) % 32))
		l = B
		goto t
	}
	g = t
	goto s
u:
	if e < 6 {
		goto y
	}
z:
	f = e + 1
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(b+e<<2))) = j + l - 33
	goto z
w:
	if f < 6 {
		goto A
	}
B:
	t = f + 1
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(b+f<<2))) = j + l - 34
	goto B
n:
	*(*int32)(unsafe.Add(a, uint32(b+h<<2))) = -1
	goto o
j:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8981122, 110, 8774705)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 16, 131, D, D)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
k:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	E = u
	v = ag + u<<2
C:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	F = E + 1
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if F < ah {
		E = F
		v = v + 4
		goto C
	}
	goto l
m:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	G = w
	x = ar + w<<2
D:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	H = G + 1
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if H < as {
		G = H
		x = x + 4
		goto D
	}
	goto d
	goto d
}
func Fn15365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, k, e, l, n, t, Q, R, S, T, U int64
	var f, o, p, g, c, V, h, u, v, q, w, x, y, z, d, A int32
	var B, r, C, D, E, b, F, i, G, H, I, J, s, K, L, j int32
	var N, O int32
	P = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
	f = 1
	o = base.I32_div_u_s(int32(446), (l2+f)&65535)
	*(*int64)(unsafe.Add(a, uint32(l0+o<<3)+16)) = 4294967295
	p = int32(2) << (uint(l2) % 32)
	k = P
	g = o + f
	c = f
b:
	if uint32(c) <= 27 {
		goto c
	}
	e = k
d:
	if e&65535 != 0 {
		goto e
	}
	t = e
	d = g
f:
	A = c + 1
	if A != 30 {
		k = int64(uint64(t) >> 16)
		g = d
		c = A
		goto b
	}
	B = o - d
	r = B + 2
	if r == 0 {
		goto a
	}
	C = 3
	D = r & C
	E = 0
	if uint32(C) <= uint32(B+1) {
		goto g
	}
	K = E
h:
	L = 3
	j = l0 + K<<(uint(L)%32)
	N = D
i:
	U = *(*int64)(unsafe.Add(a, uint32(j+(d<<(uint(L)%32)+8))))
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	O = N - 1
	if O != 0 {
		j = j + 8
		N = O
		goto i
	}
a:
	return
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1+c<<1&-4)))
	e = k + base.I64_extend_i32_u(int32(uint32(V)>>(uint(c<<4)%32))<<16)
	goto d
e:
	h = l0 + g<<3
	l = e
	u = g
j:
	v = base.I32_wrap_i64(l)
	q = base.I32_ctz(v)
	*(*int32)(unsafe.Add(a, uint32(h))) = c<<4 - 16 + q
	w = int32(uint32(v) >> (uint(q) % 32))
	if w&p != 0 {
		goto k
	}
	x = 0
l:
	y = w&(p-f) - x
	*(*int32)(unsafe.Add(a, uint32(h+4))) = y
	z = u - 1
	n = l - base.I64_extend_i32_s(y<<(uint(q)%32))
	if n&65535 != 0 {
		h = h - 8
		l = n
		u = z
		goto j
	}
	t = n
	d = z
	goto f
k:
	x = p
	goto l
g:
	b = l0
	F = E
m:
	i = b + d<<3
	G = 8
	Q = *(*int64)(unsafe.Add(a, uint32(i+G)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	H = 16
	R = *(*int64)(unsafe.Add(a, uint32(i+H)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = R
	I = 24
	S = *(*int64)(unsafe.Add(a, uint32(i+I)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = S
	J = 32
	T = *(*int64)(unsafe.Add(a, uint32(i+J)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = T
	s = F + 4
	if r&-4 != s {
		b = b + J
		F = s
		goto m
	}
	if D == 0 {
		goto a
	}
	K = s
	goto h
}
func Fn15967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, j, k, f, l, d, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, e, A, B, C, D, E, F, G, b, g int32
	h = m.G0
	c = h - 32
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f != 49 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if l != 0 {
		goto d
	}
	b = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = 1
g:
	m.G0 = c + 32
	return g
e:
	g = 0
	goto g
f:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	Fn14960(m, 8983752, 280, 8751386)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	Fn14961(m, 15, 105, 8783261, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto e
	}
c:
	return 0
d:
	d = 1
	n = Fn27948(m, l1, 8537793)
	a = m.M
	if n == 0 {
		b = d
		goto a
	}
	o = Fn27948(m, l1, 9045347)
	a = m.M
	if o == 0 {
		b = d
		goto a
	}
	p = Fn27948(m, l1, 8779819)
	a = m.M
	if p == 0 {
		b = d
		goto a
	}
	q = Fn27948(m, l1, 9102907)
	a = m.M
	if q == 0 {
		b = d
		goto a
	}
	switch f - 78 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto b
	case 32:
		goto j
	case 33:
		goto k
	default:
	}
	if f != 48 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z == 0 {
		b = 0
		goto a
	}
b:
	e = 0
	A = Fn27948(m, l1, 8799752)
	a = m.M
	if A == e {
		b = e
		goto a
	}
	B = Fn27948(m, l1, 9106000)
	a = m.M
	if B == 0 {
		b = e
		goto a
	}
	C = Fn27948(m, l1, 8770542)
	a = m.M
	if C == 0 {
		b = e
		goto a
	}
	D = Fn27948(m, l1, 9099543)
	a = m.M
	if D == 0 {
		b = e
		goto a
	}
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	Fn14960(m, 8983752, 302, 8751386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	Fn14961(m, 15, 105, 8783261, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto e
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if x != 79 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if y != 0 {
		goto b
	}
	b = 0
	goto a
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if v != 111 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if w != 0 {
		goto b
	}
	b = 0
	goto a
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if t != 78 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if u != 0 {
		goto b
	}
	b = d
	goto a
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r != 110 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if s == 0 {
		b = d
		goto a
	}
	goto b
	goto b
}
func Fn19695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn19744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, e, b, c, j, p, q, f, Q, g, R, h, S, T, U, r int32
	var k, i, s, d, t, V, u, v, w, W, x, y, l, X, z, A int32
	var B, Y, C, D, E, n, Z, F, G, H, aa, I, o, ab, J, K int32
	var L, ac, N, O int32
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(P)
	e = l0 + 2
	b = 4
	for {
		c = l0 + b
		j = 3
		p = b + j
		*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(p)
		q = 4
		f = 2
		Q = b + f
		*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(Q)
		g = 1
		R = b + g
		*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(R)
		*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(b)
		h = b - q
		S = h + j
		*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(S)
		T = h + f
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
		U = h + g
		*(*uint8)(unsafe.Add(a, uint32(c-g))) = uint8(U)
		*(*uint8)(unsafe.Add(a, uint32(c-f))) = uint8(h)
		if p != 255 {
			b = b + 8
			continue
		}
		break
		break
	}
	r = 0
	k = r
	i = 5
	s = r
	for {
		d = l0 + i
		t = d - 3
		V = int32(*(*uint8)(unsafe.Add(a, uint32(l2+k))))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		v = V + (s + u)
		w = e + v&255
		W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(W)
		*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(u)
		x = d - 2
		y = k + 1
		if l1 != y {
			l = y
		} else {
			l = 0
		}
		X = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l))))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
		A = X + (v + z)
		B = e + A&255
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Y)
		*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(z)
		C = 1
		D = d - C
		E = l + C
		if l1 != E {
			n = E
		} else {
			n = 0
		}
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
		F = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
		G = Z + (A + F)
		H = e + G&255
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
		*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aa)
		*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(F)
		I = n + 1
		if l1 != I {
			o = I
		} else {
			o = 0
		}
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2+o))))
		J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		K = (ab + (J + G)) & 255
		L = e + K
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ac)
		*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(J)
		N = o + 1
		if l1 != N {
			O = N
		} else {
			O = 0
		}
		if uint32(i-5) < 252 {
			k = O
			i = i + 4
			s = K
			continue
		}
		break
		break
	}
	return
}
func Fn20216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, q, r, k, s, d, b, t, e, u, i, v, w, x, y, z int32
	var A, B, C, D, E, F, l, f, c, G, g, H, n, j, o, I int32
	var J int32
	var K, p, L, N int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+52))
	r = *(*int32)(unsafe.Add(a, _consts[103]))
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
	D = *(*int32)(unsafe.Add(a, _consts[104]))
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
	y = *(*int32)(unsafe.Add(a, _consts[105]))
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
func Fn20275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, s, t, u, v, i, w, x, y, d, z, A, B, C, D, e int32
	var E, F, G, f, H, I, j, J, b, k, K, l, L, n, g, N int32
	var o, p, q, r, c, O int64
	_ = F
	h = *(*int32)(unsafe.Add(a, _consts[106]))
	if h != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, _consts[107]))
	if u != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn20231(m, l1)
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
	v = *(*int32)(unsafe.Add(a, _consts[109]))
	i = m.T0[v].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(x) <= 63 {
		goto j
	}
k:
	o = *(*int64)(unsafe.Add(a, _consts[111]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(i)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[112])))
	if o-p <= q {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
c:
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	d = m.T0[y].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[114]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[112]))
	e = B + D
	*(*int32)(unsafe.Add(a, _consts[112])) = e
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(E) < uint32(e) {
		goto m
	}
n:
	F = 25702052
	G = *(*int32)(unsafe.Add(a, _consts[116]))
	f = G + 1
	*(*int32)(unsafe.Add(a, _consts[116])) = f
	H = *(*int32)(unsafe.Add(a, _consts[117]))
	if uint32(f) <= uint32(H) {
		b = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = f
	b = d
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[110])) = 64
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[113])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[118]))
	if r == 0 {
		goto c
	}
	if q < r-p {
		goto c
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[115])) = e
	goto n
h:
	g = l
	goto i
}
func Fn20859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, o, d, h, i, p, q, r, s, f, j, k, t, u, v, w int32
	var g, x, y, z, l, b, A, n, B, C, D, c, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_, _, _ = C, Q, S
	e = 0
	o = m.G0
	d = o - 32
	m.G0 = d
	if l2 == e {
		f = e
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	i = 514
	if h&i != i {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if p != 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = q
c:
	if l3 == 0 {
		g = e
		goto d
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+16)))
	k = 514
	if j&k != k {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if t != 1 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = u
d:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	z = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if y != 0 {
		goto i
	}
	l = 9355702
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	b = Fn20047(m, x, 8570938, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn19921(m, B, b, -1, n, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(E) <= uint32(b) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(F) <= uint32(b) {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(H) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
b:
	m.G0 = d + 32
	return
e:
	if h&1 != 0 {
		f = 0
		goto c
	}
	r = Fn19870(m, l2, 1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto c
	}
a:
	return
f:
	if j&1 != 0 {
		g = e
		goto d
	}
	v = Fn19870(m, l3, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto d
i:
	l = 9298503
	goto j
g:
	L = *(*int32)(unsafe.Add(a, _consts[107]))
	if L != 0 {
		goto l
	}
m:
	U = *(*int32)(unsafe.Add(a, _consts[119]))
	m.T0[U].(func(*base.Module, int32))(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if J == 0 {
		goto g
	}
	Fn19856(m, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto b
l:
	N = *(*int32)(unsafe.Add(a, _consts[114]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25702016
	R = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = R - O
	S = 25702052
	T = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = T - 1
	goto m
}
func Fn21958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, g, h, i, d, r, s, j, t, u, v, w, x, e, y int32
	var z, k, A, B, C, D, l, n, f, E, o, F, G, H, I, p int32
	var b int32
	var J, K int64
	q = m.G0
	c = q - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if g == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if J != 0 {
		goto d
	}
	h = l1 - -64
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+196)))
	i = l1 + 128
	d = Fn21959(m, l0, h, g, K, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	e = Fn21960(m, h, l0, l1+200, x, i, c+44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if l != n {
		goto g
	}
	p = 0
	base.MemoryFill(m, l1+192, p, int32(136))
	b = p
a:
	m.G0 = c + 48
	return b
c:
	b = 0
	goto a
d:
	b = 81
	goto a
b:
	return 0
e:
	if l0 == 0 {
		b = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if s&8 == 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if j != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[120]))
	if v <= 0 {
		b = d
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	Fn21461(m, l0, 8961363, c+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = d
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if t <= 0 {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	if 0 < u {
		goto i
	}
	b = d
	goto a
f:
	if l0 == 0 {
		b = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if z&8 == 0 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[120]))
	if C <= 0 {
		b = e
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	Fn21461(m, l0, 8961322, c+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = e
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A <= 0 {
		b = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[120]))
	if 0 < B {
		goto k
	}
	b = e
	goto a
g:
	f = 55
	if l0 == 0 {
		b = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		b = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[120]))
	if H <= 0 {
		b = f
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn21461(m, l0, 9225815, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = f
	goto a
l:
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if F <= 0 {
		b = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[120]))
	if 0 < G {
		goto m
	}
	b = f
	goto a
}
func Fn22232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ab = Fn22194(m, l0, b, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn22175(m, l0, 8714009)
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
	ai = Fn22194(m, l0, v, v)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	Fn22239(m, l0, l1, c, al, l0+584)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = 3
	goto b
i:
	Fn22187(m, l0, c, b)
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
	ah = Fn13275(m, ag, c, b)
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
	Y = Fn22194(m, l0, b, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn22175(m, l0, 8891348)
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
	Q = Fn22194(m, l0, b, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn22175(m, l0, 8891348)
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
	E = Fn22194(m, l0, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn22175(m, l0, 8891348)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = e
	goto b
p:
	Fn22187(m, l0, c, 2)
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
	B = Fn13275(m, A, c, 2)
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
	Fn22187(m, l0, c, 6)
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
	K = Fn13275(m, J, c, 6)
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
	U = Fn22194(m, l0, b, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn22175(m, l0, 8874738)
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
func Fn22255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, p, q, r, s, t, u, v, w, x, y, c, f, j, b, e int32
	var z, A, B, C, D, g, h, E, F, G, H, k, I, J, K, l int32
	var d, n, L, N, O, P, Q, R, S, T, o, U, V, W int32
	i = 0
	if l0 != 0 {
		goto f
	}
g:
	return
h:
	Fn22165(m, l0, 8831503)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if p&4 == 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if q != 3 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if r < s {
		goto c
	}
	Fn22169(m, l0, 8786208)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	if l1 != 0 {
		goto i
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = T | 8
	o = 0
	Fn22258(m, l0, 1229278788, o, o)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+216))
		*(*int32)(unsafe.Add(a, uint32(l0)+216)) = V | 16
		goto g
	}
a:
	return
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if u&2 == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if v&2 != 0 {
		goto d
	}
	Fn22267(m, l0, l1+100)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if 0 < x {
		goto k
	}
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if N&1 == 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if O&64 != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	Fn22263(m, l0, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	Fn22254(m, l0, l1, 8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	c = i
	f = y
	j = i
m:
	b = c + f
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < e {
		goto n
	}
	if 0 <= e {
		goto o
	}
	if e != -1 {
		d = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	J = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn22264(m, l0, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l+c))) = -3
	d = l
b:
	n = j + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if n < L {
		c = c + 28
		f = d
		j = n
		goto m
	}
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	A = *(*int32)(unsafe.Add(a, uint32(b+20)))
	B = *(*int32)(unsafe.Add(a, uint32(b+24)))
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn22266(m, l0, e, z, A, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	h = g + c
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != -1 {
		*(*int32)(unsafe.Add(a, uint32(h))) = -2
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -3
	d = g
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn22265(m, l0, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(k+c))) = -2
	d = k
	goto b
}
func Fn22396(m *base.Module, l0 int32) {
	a := m.M
	var b, D, E, F, G, H, I, i, n, o, J, K, L, p, q, N int32
	var j, O, r, P, Q, R, S, k, e, s, c, t, u, T, U, v int32
	var V, W, f, w, x, l, y, X, Y, d, z, Z, aa, A, ab, ac int32
	var B, ad, g, ae, af, ag, C, h, ah, ai int32
	b = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < b {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G != 0 {
		j = b
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if H <= 0 {
		j = b
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = I + 16
	n = b
	o = b
g:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = Fn22398(m, l0, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = K + n
	q = o + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q < N {
		i = i + 84
		n = p
		o = q
		goto g
	}
	j = base.B2i32(p != 0)
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if O == 0 {
		goto h
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ac != 0 {
		goto j
	}
	B = 201
k:
	Fn22399(m, l0, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	ai = m.G0
	m.G0 = ai + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	Fn22399(m, l0, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ae != 0 {
		h = r
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if ag != 0 {
		h = 195
		goto b
	}
	if g != 0 {
		goto m
	}
	C = 193
n:
	h = C
	goto b
h:
	r = 194
	P = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if P != 0 {
		h = r
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if R != 0 {
		g = b
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if S != 8 {
		g = b
		goto c
	}
	k = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e <= 0 {
		d = k
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e == 1 {
		goto o
	}
	c = s
	t = k
	u = e & 2147483646
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if T <= 1 {
		goto q
	}
r:
	v = 0
s:
	V = *(*int32)(unsafe.Add(a, uint32(c+104)))
	if V <= 1 {
		goto t
	}
u:
	f = 0
v:
	w = c + 168
	x = u - 2
	if x != 0 {
		c = w
		t = f
		u = x
		goto p
	}
	if e&1 == 0 {
		d = f
		goto d
	}
	l = w
	y = f
w:
	X = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if X <= 1 {
		goto x
	}
y:
	d = 0
d:
	if d&j == 0 {
		g = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 75
	Z = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[Z].(func(*base.Module, int32, int32))(m, l0, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if ab == A {
		g = A
		goto c
	}
	goto i
o:
	l = s
	y = k
	goto w
q:
	U = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if U < 2 {
		v = t
		goto s
	}
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(c+108)))
	if W < 2 {
		f = v
		goto v
	}
	goto u
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if Y < 2 {
		d = y
		goto d
	}
	goto y
j:
	B = 202
	goto k
m:
	C = 192
	goto n
}
func Fn22524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	I = 65535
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
	f = 65535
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
func Fn22657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn26516(m, l2)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23886676
	w = Fn25528(m, f+-36, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn22808(m, t, f+-48, 0, f+-52, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23886676
	z = Fn25523(m, w)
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
	Fn25951(m, G)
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
	S = Fn27704(m, e)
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
func Fn23468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, b, t, u, f, g, v, L, w, h, x, i, y, N int32
	var O, z, P, j, A, d, k, B, C, D, l, n, E, Q, F, e int32
	var G, H, o, R, S, T, p, I, J, K, q int32
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = r
	b = r
g:
	if c != 0 {
		goto h
	}
	f = 0
i:
	g = s + 16 + f<<4
	v = f
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	w = 1
	h = v + w
	switch L - w {
	case 0:
		goto c
	default:
		g = g + 16
		v = h
		goto j
	case 4:
		goto k
	}
b:
	return q
l:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = K
	q = K
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(s+c<<4)+12))
	if c < t {
		goto m
	}
	u = c
n:
	f = u
	goto i
m:
	u = t
	goto n
d:
	goto l
o:
	c = h
	b = b + 1
	goto g
c:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	i = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if i == x {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if b <= O {
		A = i
		goto q
	}
	z = Fn25406(m, i, b<<2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = b
	j = z
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = j
	A = j
q:
	d = 0
	k = A
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if d != 0 {
		goto t
	}
	l = 0
u:
	n = B + l<<4 + 16
	E = l
v:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	F = 1
	e = E + F
	switch Q - F {
	case 0:
		q = k
		goto b
	default:
		n = n + 16
		E = e
		goto v
	case 4:
		goto w
	}
k:
	if -2 < h-1 {
		goto o
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = b
	y = Fn25405(m, b<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if y != 0 {
		j = y
		goto r
	}
	goto d
a:
	return 0
t:
	C = *(*int32)(unsafe.Add(a, uint32(B+d<<4)+12))
	if d < C {
		goto x
	}
	D = d
y:
	l = D
	goto u
x:
	D = C
	goto y
w:
	if e-1 < -1 {
		q = k
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if H == G {
		p = G
		goto e
	}
	o = Fn26376(m, H, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o != 0 {
		goto z
	}
f:
	p = 0
e:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(J+I<<2))) = p
	d = e
	k = J
	goto s
z:
	S = Fn12103(m, o, 23895640, 23905748, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		p = o
		goto e
	}
	goto f
	goto f
}
func Fn24240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, h, x, y, z, e, A, B, C, D, l, n, i, E, o int32
	var F, G, p, H, q, r, f, b, s, t, g, j, I, J, K, L int32
	var N, O, k, u, v, P, Q, R, w, S, T, U int32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23927596
	d = m.G0
	c = d + -64
	m.G0 = c
	if l0 == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto f
	}
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	if l < n {
		goto b
	}
	i = l0 + 12
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto c
	}
	o = Fn25405(m, 212)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = Fn24241(m, o, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(p)+208))
	if q <= 0 {
		goto c
	}
	r = q
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = r
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto b
	}
	b = d + -56
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	t = d + -44
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	g = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if 4 <= g {
		goto j
	}
	k = g
	u = t
k:
	v = k * 12
	if v != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
n:
	Fn24097(m, d+-4, d+-56, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S == w {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn25407(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return l0
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto e
	}
a:
	return 0
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A != 0 {
		goto o
	}
p:
	Fn24872(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn25407(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	r = 7
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	goto n
j:
	j = Fn25405(m, g*12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 0 {
		goto r
	}
s:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	O = *(*int32)(unsafe.Add(a, uint32(f)+48))
	k = O
	u = j
	goto k
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
l:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, u, P, v)
	goto m
}
func Fn24417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, f, l, c, g, d, B, b, C, n, o, D, E, F, G, H int32
	var I, J, K, L, h, p, N, O, P, q, Q, R, r, S, i, e int32
	var s, t, j, u, v, T, w, U, V, W, X, Y, k, x, Z, aa int32
	var ab, ac, y, z int32
	var ad, ae, af int64
	_, _, _, _, _, _ = D, G, J, Q, W, ab
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto c
	}
	c = l
	g = f + 4
d:
	d = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if n < d {
		goto e
	}
	o = n >> 5
f:
	D = Fn26686(m, l0, c+4, d, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(F)
	G = Fn26628(m, l0, b+6, 0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(I)
	J = Fn26628(m, l0, b+8, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if L != 0 {
		goto g
	}
h:
	i = d
i:
	e = *(*int32)(unsafe.Add(a, uint32(c+80+i<<2)))
	if e == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(ad+4) <= 2 {
		goto j
	}
	Fn24214(m, e, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aa)
	ab = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	y = i + 1
	if y != 6 {
		i = y
		goto i
	}
	m.G0 = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z != 0 {
		c = z
		g = g + 4
		goto d
	}
c:
	return
e:
	o = C
	goto f
a:
	return
g:
	h = 0
	p = d
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	O = *(*int32)(unsafe.Add(a, uint32(N+h)))
	Fn24214(m, O, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(q)
	Q = Fn26628(m, l0, b+q, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = p + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(r) < uint32(S) {
		h = h + 4
		p = r
		goto k
	}
	goto h
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if s == 0 {
		goto b
	}
	t = 0
	j = t
	u = t
	v = s
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = *(*int32)(unsafe.Add(a, uint32(T+j)))
	ae = *(*int64)(unsafe.Add(a, uint32(w)))
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	if ae == af {
		goto m
	}
	k = v
n:
	x = u + 1
	if uint32(x) < uint32(k) {
		j = j + 4
		u = x
		v = k
		goto l
	}
	goto b
m:
	Fn24214(m, w, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(V)
	W = Fn26628(m, l0, b+12, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+112))
	k = Y
	goto n
}
func Fn24821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn24821(m, l0, R, l2, l3, l4+S, l5, l6)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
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
	af = Fn26701(m, b)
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
	am = Fn26647(m, b)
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
	ak = Fn26647(m, b)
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
func Fn25242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, j, C, D, f, E, F, k, l, c, G, s, H, I, J int32
	var d, g, K, L, h, N, O, i, n, P, Q, t, R, o, u, S int32
	var v, T, w, U, x, y, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var z, e, p, q, A, r, af, ag, ah, ai, aj int32
	_, _, _, _ = O, Y, aa, ai
	B = m.G0
	b = B - 144
	m.G0 = b
	j = Fn26511(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	f = Fn25405(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23945732
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = b + 76
	G = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	s = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if s == 0 {
		goto f
	}
	I = 104
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if l < k {
		goto h
	}
	A = l
	r = k
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = r
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ag + (r - af)
	Fn25407(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26647(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
a:
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D
	goto b
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = F
	goto b
f:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	goto g
h:
	d = l
	g = k
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+40))
	h = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	O = base.B2i32(uint32(h) < 65536)
	if uint32(h) < 65536 {
		goto k
	}
	i = 2
l:
	n = Fn26498(m, h, 2, f, j, b+68)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n <= 0 {
		e = g
		p = i
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < Q {
		e = g
		p = i
		goto c
	}
	if uint32(h) < 65536 {
		goto m
	}
	t = -2
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if o < 0 {
		goto o
	}
	u = o >> 5
p:
	if 4 <= uint32(u) {
		goto q
	}
r:
	v = Fn26638(m, b+4, f, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if x < w {
		goto s
	}
	y = x >> 5
t:
	V = Fn26686(m, c, v, w, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(X)
	Y = Fn26628(m, V, b+142, 0, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn26647(m, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	m.T0[ad].(func(*base.Module, int32, int32, int32, int32))(m, l1, d, d+i, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = n + 4
	e = z + (g + t)
	p = z
c:
	q = d + p
	if q < e {
		d = q
		g = e
		goto j
	}
	A = q
	r = e
	goto i
k:
	i = 1
	goto l
m:
	t = -1
	goto n
o:
	u = R
	goto p
q:
	S = o&31 | 96
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(S)
	goto r
s:
	y = U
	goto t
}
func Fn25587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, aM, aN, S, x, aO, T, c, aP, U, y, aQ, V, d, z, W int32
	var aR, A, X, Y, Z, B, aa, e, aS, ab, ac, f, g, ad, C, aT int32
	var ae, h, aU, af, D, aV, ag, i, E, ah, aW, F, ai, aj, ak, G int32
	var al, j, aX, am, an, k, l, ao, n, ap, H, aq, ar, as, o, b int32
	var at, p, aY, au, I, aZ, av, q, J, aw, a0, K, ax, ay, az, L int32
	var aA, r, a1, aB, aC, s, N, t, u, O, a2, P, aD, a3, aE, aF int32
	var a4, aG, v, w, Q, a5, R, aH, a6, aI, aJ, a7, aK int32
	_ = aM
	if l0 == 0 {
		goto g
	}
	aM = Fn26653(m, l1, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = 64
	x = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if T < x {
		goto h
	}
	c = T >> 5
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if U&2 != 0 {
		goto j
	}
	y = aP
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = base.I32_extend16_s(U)
	if V < 0 {
		goto l
	}
	d = V >> 5
m:
	if x < d {
		goto n
	}
	z = d
o:
	W = 0
	aR = m.G0
	A = aR - 16
	m.G0 = A
	*(*uint16)(unsafe.Add(a, uint32(A)+14)) = uint16(S)
	X = d - z
	if c < X {
		goto p
	}
	Y = X
q:
	Z = 0
	if Z <= c {
		goto r
	}
	B = Z
s:
	if B <= 0 {
		f = W
		goto b
	}
	aa = B << 1
	e = y + z<<1
t:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if S == aS {
		goto u
	}
	ab = 2
	ac = aa - ab
	if ac != 0 {
		aa = ac
		e = e + ab
		goto t
	}
	f = W
b:
	m.G0 = A + 16
	if f != 0 {
		goto v
	}
	g = -1
w:
	ad = 46
	C = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ae < C {
		goto x
	}
	h = ae >> 5
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if af&2 != 0 {
		goto z
	}
	D = aU
A:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = base.I32_extend16_s(af)
	if ag < 0 {
		goto B
	}
	i = ag >> 5
C:
	if C < i {
		goto D
	}
	E = i
E:
	ah = 0
	aW = m.G0
	F = aW - 16
	m.G0 = F
	*(*uint16)(unsafe.Add(a, uint32(F)+14)) = uint16(ad)
	ai = i - E
	if h < ai {
		goto F
	}
	aj = ai
G:
	ak = 0
	if ak <= h {
		goto H
	}
	G = ak
I:
	if G <= 0 {
		k = ah
		goto c
	}
	al = G << 1
	j = D + E<<1
J:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ad == aX {
		goto K
	}
	am = 2
	an = al - am
	if an != 0 {
		al = an
		j = j + am
		goto J
	}
	k = ah
c:
	m.G0 = F + 16
	if k != 0 {
		goto L
	}
	l = -1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < g {
		goto N
	}
	ap = g
O:
	if l < 0 {
		goto P
	}
	H = ap
Q:
	if 0 <= H {
		goto R
	}
	aq = n >> 5
	if n < 0 {
		goto S
	}
	ar = aq
T:
	as = aq
	o = ar
U:
	b = 0
	at = 95
	if n < b {
		goto V
	}
	p = as
W:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if au&2 != 0 {
		goto X
	}
	I = aY
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = base.I32_extend16_s(au)
	if av < 0 {
		goto Z
	}
	q = av >> 5
aa:
	if b < q {
		goto ab
	}
	J = q
ac:
	aw = 0
	a0 = m.G0
	K = a0 - 16
	m.G0 = K
	*(*uint16)(unsafe.Add(a, uint32(K)+14)) = uint16(at)
	ax = q - J
	if p < ax {
		goto ad
	}
	ay = ax
ae:
	az = 0
	if az <= p {
		goto af
	}
	L = az
ag:
	if L <= 0 {
		s = aw
		goto d
	}
	aA = L << 1
	r = I + J<<1
ah:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if at == a1 {
		goto ai
	}
	aB = 2
	aC = aA - aB
	if aC != 0 {
		aA = aC
		r = r + aB
		goto ah
	}
	s = aw
d:
	m.G0 = K + 16
	if s != 0 {
		goto aj
	}
	N = -1
ak:
	if N < 0 {
		goto al
	}
	t = N
am:
	if 0 < t {
		goto an
	}
	v = b
ao:
	if v < o {
		goto ap
	}
aq:
	return
g:
	Fn26629(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		return
	}
a:
	return
h:
	c = aO
	goto i
j:
	y = l1 + 6
	goto k
l:
	d = aQ
	goto m
n:
	z = x
	goto o
p:
	Y = c
	goto q
r:
	B = Y
	goto s
u:
	f = e
	goto b
v:
	g = (f - y) >> 1
	goto w
x:
	h = aT
	goto y
z:
	D = l1 + 6
	goto A
B:
	i = aV
	goto C
D:
	E = C
	goto E
F:
	aj = h
	goto G
H:
	G = aj
	goto I
K:
	k = j
	goto c
L:
	l = (k - D) >> 1
	goto M
N:
	ap = l
	goto O
P:
	H = g
	goto Q
R:
	as = n >> 5
	o = H
	goto U
S:
	ar = ao
	goto T
V:
	p = ao
	goto W
X:
	I = l1 + 6
	goto Y
Z:
	q = aZ
	goto aa
ab:
	J = b
	goto ac
ad:
	ay = p
	goto ae
af:
	L = ay
	goto ag
ai:
	s = r
	goto d
aj:
	N = (s - I) >> 1
	goto ak
al:
	t = o
	goto am
an:
	u = b
	O = 0
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if P < 0 {
		goto as
	}
	aD = P >> 5
at:
	if uint32(aD) <= uint32(u) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if P&2 != 0 {
		goto au
	}
	aE = a3
av:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE+O))))
	if 25 < uint32((aF-65)&65535) {
		goto e
	}
	Fn26682(m, l1, u, (aF|32)&65535)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	aG = u + 1
	if t != aG {
		u = aG
		O = O + 2
		goto ar
	}
	v = t
	goto ao
as:
	aD = a2
	goto at
au:
	aE = l1 + 6
	goto av
ap:
	w = v
	Q = v << 1
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if R < 0 {
		goto ax
	}
	aH = R >> 5
ay:
	if uint32(aH) <= uint32(w) {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if R&2 != 0 {
		goto az
	}
	aI = a6
aA:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+Q))))
	if 25 < uint32((aJ-97)&65535) {
		goto f
	}
	Fn26682(m, l1, w, (aJ-32)&65535)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	aK = w + 1
	if o != aK {
		w = aK
		Q = Q + 2
		goto aw
	}
	goto aq
ax:
	aH = a5
	goto ay
az:
	aI = l1 + 6
	goto aA
}
func Fn25689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var F, c, d, G, k, r, H, I, s, t, e, h, J, K, l, L int32
	var u, N, v, w, p, x, y, O, q, z, A, P, B, Q, C, R int32
	var D, S, n, i, b, o, T, j, f, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, E, g int32
	F = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < F {
		goto h
	}
	if uint32(l2) <= uint32(l1) {
		g = l1
		goto a
	}
	c = l1
d:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if l3 != 0 {
		goto i
	}
j:
	k = c + 2
	if d&63488 != 55296 {
		goto k
	}
	if d&1024 != 0 {
		goto b
	}
	if l2 == k {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if s&64512 != 56320 {
		goto b
	}
	t = c + 4
	e = d<<10 + s - 56613888
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if J <= e {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	if L != 0 {
		goto m
	}
	u = 2040
n:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l+e>>14<<1+u))))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l+int32(uint32(e)>>8)&62+N<<1))))
	w = v & 65535
	p = int32(uint32(e) >> 4)
	x = p & 31
	if 0 <= v {
		goto o
	}
	q = 1
	z = 2
	A = l + w&32767<<(uint(q)%32) + p&24<<(uint(q)%32) + int32(uint32(x)>>(uint(z)%32))&6
	P = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	B = p & 7 << (uint(q) % 32)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(A+B)+2)))
	C = P<<(uint(B+z)%32)&196608 | Q
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = R
	i = e
	b = t
	o = C + e&15
c:
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(T+o<<1))))
	if l3 != 0 {
		goto q
	}
	Z = Fn25688(m, l0, i, j&65535, l5, l6)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	if Z != 0 {
		goto f
	}
	return 0
h:
	return 0
a:
	return g
r:
	g = b
	goto a
i:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(d) < uint32(G) {
		g = c
		goto a
	}
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+int32(uint32(d)>>5)&2046))))
	n = r
	i = d
	b = k
	o = I + d&63
	goto c
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = D
	i = d
	b = k
	o = S - 1
	goto c
l:
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = h
	i = e
	b = t
	o = K - 2
	goto c
m:
	u = 128
	goto n
o:
	y = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l+x<<(uint(y)%32)+w<<(uint(y)%32)))))
	C = O
	goto p
f:
	if uint32(b) < uint32(l2) {
		c = b
		goto d
	}
	goto r
s:
	if j&1 == 0 {
		goto f
	}
	if l4 == 0 {
		goto t
	}
	if f == 1 {
		goto u
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(f) < uint32(ab) {
		goto g
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(ac) <= uint32(f) {
		goto g
	}
	E = base.B2i32(uint32(j&6) < 3)
v:
	if E != 0 {
		goto w
	}
	if uint32(b) < uint32(l2) {
		c = b
		goto d
	}
	g = b
	goto a
q:
	f = j & 65535
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(f) < uint32(U) {
		g = c
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(V) <= uint32(f) {
		goto x
	}
y:
	X = Fn25688(m, l0, i, f, l5, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	if X != 0 {
		goto s
	}
	return 0
x:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(f) < uint32(W) {
		g = c
		goto a
	}
	goto y
e:
	return 0
t:
	return b
u:
	return b
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad+j&65534))))
	E = base.B2i32(uint32(ae) < 512)
	goto v
w:
	return b
}
func Fn25699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, e, f, n, P, o, p, Q, q, R, S, T, r, U, s int32
	var t, V, u, v, W, w, x, c, X, Y, y, z, A, h, Z, aa int32
	var g, ab, B, ac, C, D, i, E, F, ad, j, G, H, ae, I, af int32
	var J, K, ag, L, ah, ai, aj, ak, al, d, am, an, N, ao, O, ap int32
	var aq, k int32
	l = 1
	if l1 == l2 {
		k = l
		goto c
	}
	b = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	e = b & 255
	if 0 <= b {
		d = e
		goto b
	}
	f = l1 + 1
	if f == l2 {
		goto a
	}
	if 4294967264 <= uint32(b) {
		goto d
	}
	if uint32(b) < 4294967234 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = (ag ^ -128) & 255
	if 63 < uint32(L) {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+e&31<<1))))
	d = aj + L
b:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(an+d<<1))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(N) < uint32(ao) {
		k = l
		goto c
	}
	O = N & 65535
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	k = base.B2i32(uint32(ap) <= uint32(O)) & base.B2i32(uint32(O) < uint32(aq))
c:
	return k
a:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	d = al - 1
	goto b
d:
	if uint32(b) <= 4294967279 {
		goto e
	}
	if 4294967284 < uint32(b) {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(r)>>4))+uint32(_consts[122]))))
	s = e - 240
	if int32(uint32(U)>>(uint(s)%32))&1 == 0 {
		goto a
	}
	t = l1 + 2
	if t == l2 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = V ^ -128
	if 63 < uint32(u&255) {
		goto a
	}
	v = l1 + 3
	if v == l2 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = W ^ -128
	if 63 < uint32(w&255) {
		goto a
	}
	x = r&63 | s<<6
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if uint32(X) <= uint32(x) {
		goto f
	}
	y = 255
	z = w & y
	A = x << 12
	h = u&y<<6 | z | A
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z <= h {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if ab != 0 {
		goto h
	}
	B = 2040
i:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g+A>>14<<1+B))))
	C = int32(*(*int16)(unsafe.Add(a, uint32(g+int32(uint32(h)>>8)&62+ac<<1))))
	D = C & 65535
	i = int32(uint32(h) >> 4)
	E = i & 31
	if 0 <= C {
		goto j
	}
	j = 1
	G = 2
	H = g + D&32767<<(uint(j)%32) + i&24<<(uint(j)%32) + int32(uint32(E)>>(uint(G)%32))&6
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	I = i & 7 << (uint(j) % 32)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(H+I)+2)))
	J = ae<<(uint(I+G)%32)&196608 | af
k:
	K = J + z&15
l:
	d = K
	goto b
e:
	n = e & 15
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[121]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if int32(uint32(P)>>(uint(int32(uint32(o)>>5))%32))&1 == 0 {
		goto a
	}
	p = l1 + 2
	if p == l2 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = (Q ^ -128) & 255
	if 63 < uint32(q) {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S+n<<7+o&63<<1))))
	d = T + q
	goto b
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Y - 2
	goto b
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = aa - 2
	goto l
h:
	B = 128
	goto i
j:
	F = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g+E<<(uint(F)%32)+D<<(uint(F)%32)))))
	J = ad
	goto k
}
func Fn26195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = Fn25405(m, 84)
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
	O = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	ac = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[126]))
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
	Fn25407(m, Y)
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
	e = 8622558
	i = 24286884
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
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	S = Fn26159(m, R, b+32, b, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+c))) = S
	goto i
l:
	Fn26157(m, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto m
o:
	A = Fn27955(m, e)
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
func Fn26340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, d, b, n, L, e, w, x, o, N, f, y, z, p, A, B int32
	var q, g, r, h, C, i, O, j, D, E, k, F, G, s, H, t int32
	var I, P, u, v, c, Q, R, J, K int32
	l = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = P
b:
	return u
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	c = *(*int32)(unsafe.Add(a, uint32(n+v<<3)+4))
	if c != 0 {
		goto e
	}
	K = 0
f:
	return K
d:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto g
	}
	n = d + 8
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	e = 0
h:
	w = e + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+L))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+l1))))
	if o == 0 {
		goto i
	}
	if o == x {
		e = w
		goto h
	}
i:
	if o == x {
		v = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+b<<3)))
	f = 0
j:
	y = f + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+N))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f+l1))))
	if p == 0 {
		goto k
	}
	if p == z {
		f = y
		goto j
	}
k:
	A = b - 1
	if p != z {
		goto l
	}
	if 0 < b {
		v = A
		goto a
	}
	return 0
g:
	return 0
l:
	if b < 3 {
		u = l
		goto b
	}
	B = 1
	q = B
	g = y - B
	r = A
	h = w - 1
m:
	if h < g {
		goto n
	}
	C = g
o:
	i = int32(uint32(q+r) >> 1)
	O = *(*int32)(unsafe.Add(a, uint32(n+i<<3)))
	j = C
p:
	D = j + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+O))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+l1))))
	if k == 0 {
		goto q
	}
	if k == E&255 {
		j = D
		goto p
	}
q:
	F = D - 1
	G = E & 255
	if uint32(k) < uint32(G) {
		goto r
	}
	if G == k {
		goto s
	}
	s = i + 1
	H = g
	t = r
	I = F
t:
	if s < t {
		q = s
		g = H
		r = t
		h = I
		goto m
	}
	u = l
	goto b
n:
	C = h
	goto o
r:
	s = q
	H = F
	t = i
	I = h
	goto t
s:
	v = i
	goto a
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Q == 218 {
		goto u
	}
c:
	J = c + 8
v:
	K = J
	goto f
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if R == 39 {
		J = c
		goto v
	}
	goto c
	goto c
}
func Fn26501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	V = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[128]))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+V<<1)+uint32(_consts[129]))))
	b = l0&31 + W<<2
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[129]))))
	h = X & 31
	if h == 18 {
		goto g
	}
	if 32 < uint32(h) {
		i = 8640610
		goto h
	}
	c = h
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[130])))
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
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[129]))))
	b = l0&31 + T<<2
	goto b
f:
	if uint32(l0) < 56320 {
		goto u
	}
	z = 0
v:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+z)+uint32(_consts[129]))))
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
func Fn26650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, H, b, s, t, u, v, i, j, w, I, J, k, x, K, y int32
	var l, n, L, z, N, c, f, O, A, d, P, e, g, Q, o, p int32
	var B, h, C, D, q, R, S, E, F, G, T, U, V int32
	r = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if s&1 != 0 {
		goto f
	}
	u = s
g:
	v = 29
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i <= v {
		goto h
	}
	j = i + 1
i:
	if j < -1 {
		l = u
		n = r
		goto a
	}
	w = 0
	I = Fn26635(m, l0, j, -1, 1, w, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if I == 0 {
		goto j
	}
	x = k&15 | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto k
	}
	y = K
l:
	l = x
	n = y
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l&2 != 0 {
		goto m
	}
	z = L
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn26910(m, n, z, b+12, N, i, 65533, b+8)
	a = m.M
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < -1 {
		q = c
		goto c
	}
	if c&16 == 0 {
		q = c
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = c & 2
	if A != 0 {
		goto o
	}
	d = O
p:
	if f == -1 {
		goto q
	}
	if f < d {
		goto r
	}
	B = d
s:
	h = B
t:
	if h <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	C = c | -32
v:
	D = C & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	q = D
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < R {
		goto w
	}
x:
	m.G0 = b + 16
	return
f:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(t)
	u = t
	goto g
h:
	j = v
	goto i
b:
	return
j:
	l = k
	n = r
	goto a
k:
	y = l0 + 6
	goto l
m:
	z = 29
	goto n
o:
	d = 29
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto y
	}
	e = P
z:
	if d <= 0 {
		p = e
		goto d
	}
	g = e
A:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if Q == 0 {
		p = g
		goto d
	}
	o = g + 2
	if uint32(o) < uint32(e+d<<1) {
		g = o
		goto A
	}
	p = o
d:
	h = (p - e) >> 1
	goto t
y:
	e = l0 + 6
	goto z
r:
	B = f
	goto s
u:
	C = c&31 | h<<5
	goto v
w:
	if q&4 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = S - 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F - G
	if F != G {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, T-4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
e:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto x
}
func Fn26834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = Fn26833(m, s, c+16, l1, l2, l3)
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
	n = 24325648
m:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	g = n + 4
	h = G
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	q = 1
	Fn26639(m, l1, q, c+12, h)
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
func Fn27036(m *base.Module, l0 int32) int32 {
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
	b = Fn27977(m, d+100)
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
	c = Fn27977(m, e)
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
	Fn27978(m, b)
	a = m.M
	goto c
f:
	t = Fn27046(m, h, b+68, l0, 8437229)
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
	v = Fn27046(m, i, b+72, l0, 8537992)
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
	x = Fn27046(m, j, b+76, l0, 8834836)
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
	z = Fn27046(m, k, b+80, l0, 8715129)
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
	B = Fn27046(m, l, b+84, l0, 8455711)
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
func Fn27218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = int32(*(*int8)(unsafe.Add(d, uint32(l)+uint32(_consts[131]))))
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
func Fn27382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2143(m, c)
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
	Fn27369(m, c, l2+r, K, s)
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
	Fn27374(m, c, b+96)
	a = m.M
	ak = 256
	Fn27483(m, c, ak)
	a = m.M
	m.G0 = c + ak
	L = 0
	a4 = m.G0
	d = a4 - 256
	m.G0 = d
	Fn2143(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+236)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 64
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = 309237645312
	N = base.I32_wrap_i64(int64(64))
	if N != 0 {
		goto m
	}
n:
	Fn27374(m, d, b)
	a = m.M
	as = 256
	Fn27483(m, d, as)
	a = m.M
	m.G0 = d + as
	at = b - -64
	Fn27384(m, l0, at, l2, b+32)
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
	Fn27368(m, c)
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
	Fn27369(m, d, b - -64 + t, P, u)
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
	Fn27368(m, d)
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
func Fn27543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn27565(m *base.Module, l0 int32, l1 int64) int32 {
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
	am = Fn27653(m, al, af, 0)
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
	b = Fn27517(m, aq, 4, h+12, e)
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
	aA = Fn27653(m, az, base.I64_extend_i32_u(A&65535), 1)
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
	D = Fn27589(m, W, aD, C, W, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if D == 0 {
		goto d
	}
	aF = Fn27561(m, D, C, 256, h+8, e)
	a = m.M
	Fn27978(m, D)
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
	N = Fn27625(m, L)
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
	Fn27978(m, b)
	a = m.M
	goto v
K:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, ay)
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
	Fn27978(m, aG)
	a = m.M
	Fn27978(m, f)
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
	aM = Fn27942(m, aL, aa, H)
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
	Fn27978(m, aa)
	a = m.M
	Fn27978(m, c)
	a = m.M
	ac = G
	goto Y
}
