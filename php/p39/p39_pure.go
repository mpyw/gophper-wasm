//go:build !arm64 && !amd64

package p39

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p38"
	"math"
	"unsafe"
)

func Fn4219(m *base.Module, l0 int32) {
	a := m.M
	var az, aA, aB, q, C, aC, aD, D, aE, r, c, aF, aG, E, aH, aI int32
	var d, aJ, k, aK, aL, F, aM, aN, aO, aP, aQ, G, s, aR, H, aS int32
	var I, aT, J, aU, K, L, aV, aW, N, aX, t, aY, aZ, a0, O, u int32
	var P, a1, v, Q, R, S, a2, T, U, e, a3, a4, a5, a6, V, w int32
	var a7, a8, a9, ba, bb, W, bc, X, bd, Y, be, bf, f, bg, l, Z int32
	var bh, n, aa, bi, bj, ab, ac, i, ad, bk, b, o, ae, bl, bm, af int32
	var bn, x, g, bo, bp, ag, bq, br, h, bs, p, bt, bu, ah, bv, bw int32
	var bx, by, bz, j, bA, ai, bB, aj, bC, ak, bD, al, am, bE, an, ao int32
	var bF, bG, ap, bH, bI, aq, bJ, y, bK, bL, bM, ar, z, as, bN, A int32
	var at, au, av, bO, aw, ax, B, bP, bQ, bR, bS, bT, bU, ay, bV, bW int32
	var bX int32
	_, _, _ = a8, ba, bR
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < 0 {
		goto p
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aB - 6 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 5:
		goto s
	}
b:
	bX = m.G0
	m.G0 = bX + 32
	return
p:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = Fn11333(m, 25545976, base.I32_rotl(bI, int32(29)))
	a = m.M
	if aq == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	y = bJ
u:
	if y != 0 {
		goto v
	}
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+264)))
	if bM == 0 {
		goto w
	}
x:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = Fn4231(m, B, 8)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP
	bR = Fn4223(m, B+8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bV | 64
	Fn9443(m, B)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
r:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = Fn11333(m, 25545976, base.I32_rotl(aW, int32(29)))
	a = m.M
	if N == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	t = aX
z:
	if t != 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+264)))
	if a0 == 0 {
		goto B
	}
C:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if a3 == 0 {
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 1024 <= uint32(a6) {
		goto E
	}
	Y = e
F:
	be = Fn4229(m, Y, 44)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = be
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	Fn4217(m, f)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bh&4 != 0 {
		goto H
	}
	if l == 0 {
		goto d
	}
	i = Z
	ad = l * 24
I:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if bk != 0 {
		goto J
	}
K:
	an = 24
	ao = ad - an
	if ao != 0 {
		i = i + an
		ad = ao
		goto I
	}
d:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bH | 64
	goto b
q:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if uint32(aC) <= uint32(q) {
		goto L
	}
M:
	D = Fn11333(m, 25545976, base.I32_rotl(q, int32(29)))
	a = m.M
	if D == 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	r = aE
O:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn4231(m, c, aI+17)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aK&64 != 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	F = aL - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto g
	}
	Fn9443(m, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN != 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = Fn11775(m, d+16, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = aQ
R:
	*(*int32)(unsafe.Add(a, uint32(G))) = 2
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	H = aR & 512
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if aS == 0 {
		goto S
	}
T:
	J = 86
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = aU
	L = H | J
U:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
h:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(aV)
	goto b
L:
	aD = *(*int32)(unsafe.Add(a, uint32(C)+132))
	if uint32(q) < uint32(aD) {
		goto h
	}
	goto M
N:
	r = 0
	goto O
P:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aF&64 != 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto h
a:
	return
Q:
	G = d
	goto R
j:
	K = s
	L = H | 342
	goto U
S:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if I == 0 {
		goto j
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+264)))
	if aT != 1 {
		goto j
	}
	goto T
y:
	t = 0
	goto z
A:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto b
B:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if P <= 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	v = a1
	Q = P
V:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if uint32(O) < uint32(S) {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(S+a2) <= uint32(O) {
		goto k
	}
	U = 1
W:
	if U != 0 {
		goto b
	}
	goto C
e:
	U = 0
	goto W
k:
	T = Q - 1
	if T != 0 {
		v = v + 4
		Q = T
		goto V
	}
	goto e
D:
	a4 = Fn4231(m, e, 44)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	f = a4
	goto G
E:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V & 1023
	w = int32(uint32(V)>>10) & 1048575
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	if 524288 <= uint32(a7) {
		goto X
	}
	a8 = 25641976
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = w
	ba = 25641992
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	W = 1
	*(*int32)(unsafe.Add(a, _consts[6])) = bb - W
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	X = 2
	*(*int32)(unsafe.Add(a, uint32(bc+w<<(uint(X)%32)))) = a9<<(uint(X)%32) | W
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = bd
	goto F
X:
	Fn11218(m, e, w)
	a = m.M
	goto Y
H:
	if l == 0 {
		goto d
	}
	n = Z
	aa = l << 4
Z:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if bi != 0 {
		goto aa
	}
ab:
	ab = 16
	ac = aa - ab
	if ac != 0 {
		n = n + ab
		aa = ac
		goto Z
	}
	goto d
aa:
	Fn4219(m, n)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto ab
J:
	b = i + 20
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if uint32(bl) <= uint32(o) {
		goto ac
	}
ad:
	af = Fn11333(m, 25545976, base.I32_rotl(o, int32(29)))
	a = m.M
	if af == 0 {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	x = bn
af:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 0 {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = Fn4231(m, g, br+17)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bt&64 != 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = bu - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto l
	}
	Fn9443(m, p)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	bw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bw == 0 {
		goto ah
	}
	j = h
ai:
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = bA & 512
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bB == 0 {
		goto aj
	}
ak:
	ak = 86
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	al = bD
	am = ai | ak
al:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = am
f:
	Fn4219(m, i)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto K
ac:
	bm = *(*int32)(unsafe.Add(a, uint32(ae)+132))
	if uint32(o) < uint32(bm) {
		goto f
	}
	goto ad
ae:
	x = 0
	goto af
ag:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bo&64 != 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = bp - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto m
	}
	Fn9443(m, g)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto f
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	by = Fn11775(m, h+16, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	j = bz
	goto ai
n:
	al = j
	am = ai | 342
	goto al
aj:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if aj == 0 {
		goto n
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+264)))
	if bC != 1 {
		goto n
	}
	goto ak
t:
	y = 0
	goto u
v:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	goto b
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if z == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if as <= 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	A = bN
	at = as
am:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if uint32(ar) < uint32(av) {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if uint32(av+bO) <= uint32(ar) {
		goto o
	}
	ax = 1
an:
	if ax != 0 {
		goto b
	}
	goto x
c:
	ax = 0
	goto an
o:
	aw = at - 1
	if aw != 0 {
		A = A + 4
		at = aw
		goto am
	}
	goto c
	goto c
}
func Fn4220(m *base.Module, l0 int32) int32 {
	a := m.M
	var aG, aH, x, G, aI, y, H, I, J, aJ, K, L, N, aK, z, aL int32
	var O, P, d, aM, Q, aN, b, aO, A, R, aP, aQ, S, aR, B, e int32
	var aS, aT, T, aU, aV, f, aW, r, aX, aY, U, aZ, a0, a1, a2, a3 int32
	var n, a4, V, a5, W, a6, X, a7, Y, Z, C, aa, a8, a9, ab, ba int32
	var D, g, bb, bc, ac, bd, be, h, bf, s, bg, bh, ad, bi, bj, bk int32
	var bl, bm, o, bn, ae, bo, af, bp, ag, bq, ah, ai, t, aj, br, bs int32
	var ak, bt, E, i, bu, bv, al, bw, bx, j, by, u, bz, bA, am, bB int32
	var bC, bD, bE, bF, p, bG, an, bH, ao, bI, ap, bJ, aq, ar, bK, c int32
	var as, v, at, bL, bM, au, bN, F, k, bO, bP, av, bQ, bR, l, bS int32
	var w, bT, bU, aw, bV, bW, bX, bY, bZ, q, b0, ax, b1, ay, b2, az int32
	var b3, aA, aB, b4, aC, b5, aD, aE, b6, aF int32
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+264)))
	if aH != 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if x == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if G <= 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aI
	H = G
v:
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uint32(l0) < uint32(J) {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if uint32(J+aJ) <= uint32(l0) {
		goto e
	}
	L = 1
w:
	if L != 0 {
		return l0
	}
u:
	N = Fn11333(m, 25545976, base.I32_rotl(l0, int32(29)))
	a = m.M
	if N == 0 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	z = aK
y:
	if z == 0 {
		goto z
	}
	aF = z
A:
	return aF
b:
	L = 0
	goto w
e:
	K = H - 1
	if K != 0 {
		y = y + 4
		H = K
		goto v
	}
	goto b
x:
	z = 0
	goto y
z:
	Fn4217(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if O != 0 {
		goto B
	}
C:
	aE = Fn4229(m, l0, 44)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		*(*int64)(unsafe.Add(a, uint32(aE))) = 373662154754
		aF = aE
		goto A
	}
a:
	return 0
B:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = P
D:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aM != 0 {
		goto E
	}
F:
	aD = d + 16
	if aD != P+O<<4 {
		d = aD
		goto D
	}
	goto C
E:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	b = Fn4229(m, Q, aN*24+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*int32)(unsafe.Add(a, uint32(R)+128))
	if uint32(aP) <= uint32(A) {
		goto G
	}
H:
	S = Fn11333(m, 25545976, base.I32_rotl(A, int32(29)))
	a = m.M
	if S == 0 {
		goto I
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	B = aR
J:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 0 {
		goto K
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = Fn4231(m, e, aV+17)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aX&64 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	U = aY - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		goto f
	}
	Fn9443(m, r)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a0 == 0 {
		goto L
	}
	n = f
M:
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = a4 & 512
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if a5 == 0 {
		goto N
	}
O:
	X = 86
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = X
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = a7
	Z = V | X
P:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = Z
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if uint32(a8) <= uint32(C) {
		goto Q
	}
R:
	ab = Fn11333(m, 25545976, base.I32_rotl(C, int32(29)))
	a = m.M
	if ab == 0 {
		goto S
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	D = ba
T:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D != 0 {
		goto U
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = Fn4231(m, g, be+17)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bg&64 != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = bh - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto h
	}
	Fn9443(m, s)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bj == 0 {
		goto V
	}
	o = h
W:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ae = bn & 512
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bo == 0 {
		goto X
	}
Y:
	ag = 86
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ag
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = bq
	ai = ae | ag
Z:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ai
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	br = *(*int32)(unsafe.Add(a, uint32(aj)+128))
	if uint32(br) <= uint32(t) {
		goto aa
	}
ab:
	ak = Fn11333(m, 25545976, base.I32_rotl(t, int32(29)))
	a = m.M
	if ak == 0 {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	E = bt
ad:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 0 {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = Fn4231(m, i, bx+17)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bz&64 != 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	am = bA - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto j
	}
	Fn9443(m, u)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bC == 0 {
		goto af
	}
	p = j
ag:
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = bG & 512
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bH == 0 {
		goto ah
	}
ai:
	ap = 86
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ap
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = bJ
	ar = an | ap
aj:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ar
c:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bK != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	goto F
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+132))
	if uint32(A) < uint32(aQ) {
		goto g
	}
	goto H
I:
	B = 0
	goto J
K:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aS&64 != 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	T = aT - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto k
	}
	Fn9443(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	goto g
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = Fn11775(m, f+16, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	n = a3
	goto M
l:
	Y = n
	Z = V | 342
	goto P
N:
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if W == 0 {
		goto l
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+264)))
	if a6 != 1 {
		goto l
	}
	goto O
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+132))
	if uint32(C) < uint32(a9) {
		goto i
	}
	goto R
S:
	D = 0
	goto T
U:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bb&64 != 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = bc - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto m
	}
	Fn9443(m, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	goto i
V:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = Fn11775(m, h+16, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = bm
	goto W
n:
	ah = o
	ai = ae | 342
	goto Z
X:
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if af == 0 {
		goto n
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(af)+264)))
	if bp != 1 {
		goto n
	}
	goto Y
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+132))
	if uint32(t) < uint32(bs) {
		goto c
	}
	goto ab
ac:
	E = 0
	goto ad
ae:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bu&64 != 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	al = bv - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto o
	}
	Fn9443(m, i)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	goto c
af:
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = Fn11775(m, j+16, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = bF
	goto ag
p:
	aq = p
	ar = an | 342
	goto aj
ah:
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if ao == 0 {
		goto p
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+264)))
	if bI != 1 {
		goto p
	}
	goto ai
ak:
	c = b + 32
	as = 0
am:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if uint32(bL) <= uint32(v) {
		goto an
	}
ao:
	au = Fn11333(m, 25545976, base.I32_rotl(v, int32(29)))
	a = m.M
	if au == 0 {
		goto ap
	}
	bN = *(*int32)(unsafe.Add(a, uint32(au)))
	F = bN
aq:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto ar
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = Fn4231(m, k, bR+17)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bT&64 != 0 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = bU - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto q
	}
	Fn9443(m, w)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	bW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bW == 0 {
		goto as
	}
	q = l
at:
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ax = b0 & 512
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if b1 == 0 {
		goto au
	}
r:
	az = 86
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = az
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = b3
	aB = ax | az
av:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aB
d:
	Fn4219(m, c+8)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aC = as + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(aC) < uint32(b5) {
		c = c + 24
		as = aC
		goto am
	}
	goto al
an:
	bM = *(*int32)(unsafe.Add(a, uint32(at)+132))
	if uint32(v) < uint32(bM) {
		goto d
	}
	goto ao
ap:
	F = 0
	goto aq
ar:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bO&64 != 0 {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	av = bP - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto s
	}
	Fn9443(m, k)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	goto d
as:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = Fn11775(m, l+16, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	q = bZ
	goto at
t:
	aA = q
	aB = ax | 342
	goto av
au:
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if ay == 0 {
		goto t
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+264)))
	if b2 != 1 {
		goto t
	}
	goto r
	goto r
}
func Fn4222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c4, d, N, c5, aE, c6, c7, c8, aF, c9, da, l, aG, db, dc, aH int32
	var dd, O, e, n, de, df, aI, dg, dh, o, di, P, dj, dk, aJ, dl int32
	var dm, dn, do, dp, C, dq, aK, dr, aL, ds, aM, dt, aN, aO, du, aP int32
	var aQ, dv, aR, dw, aS, aT, dx, ac, aU, aV, dy, ad, dz, aW, dA, ae int32
	var aX, aY, dB, aZ, a0, a1, dC, a2, a3, a4, dD, a5, a6, dE, a7, dF int32
	var a8, dG, a9, ba, dH, bb, bc, dI, bd, dJ, be, bf, bg, dK, bh, bi int32
	var bj, dL, bk, bl, bm, dM, bn, bo, bp, dN, bq, br, dO, dP, af, ag int32
	var bs, dQ, ah, bt, bu, bv, dR, bw, bx, dS, dT, ai, by, dU, D, bz int32
	var dV, i, aj, bA, dW, dX, bB, dY, ak, p, dZ, d0, bC, d1, d2, q int32
	var d3, Q, d4, d5, bD, d6, d7, d8, d9, ea, E, eb, bE, ec, bF, ed int32
	var bG, ee, bH, bI, ef, bJ, bK, eg, bL, al, eh, R, ei, am, ej, bM int32
	var an, ek, bN, S, el, em, F, en, bO, b, eo, bP, ep, eq, bQ, ao int32
	var er, bR, es, bS, et, eu, bT, G, ev, bU, ap, bV, ew, ex, ey, aq int32
	var ez, eA, eB, eC, bW, eD, eE, bX, eF, eG, bY, eH, eI, eJ, eK, bZ int32
	var b0, eL, ar, r, eM, eN, b1, eO, eP, s, eQ, T, eR, eS, b2, eT int32
	var eU, eV, eW, eX, H, eY, b3, eZ, b4, e0, b5, e1, b6, b7, b8, as int32
	var e2, at, b9, e3, c, ca, U, cb, e4, e5, cc, e6, au, t, e7, e8 int32
	var cd, e9, fa, u, fb, V, fc, fd, ce, fe, ff, fg, fh, fi, I, fj int32
	var cf, fk, cg, fl, ch, fm, ci, cj, fn, j, W, ck, fo, fp, cl, fq int32
	var av, v, fr, fs, cm, ft, fu, w, fv, X, fw, fx, cn, fy, fz, fA int32
	var fB, fC, J, fD, co, fE, cp, fF, cq, fG, cr, cs, ct, fH, cu, fI int32
	var fJ, fK, h, fL, cv, fM, fN, cw, fO, aw, x, fP, fQ, cx, fR, fS int32
	var y, fT, Y, fU, fV, cy, fW, fX, fY, fZ, f0, K, f1, cz, f2, cA int32
	var f3, cB, f4, f5, f6, cC, f7, cD, f8, f9, cE, ga, gb, gc, cF, gd int32
	var ge, gf, gg, cG, f, cH, gh, ax, cI, gi, gj, cJ, gk, ay, az, z int32
	var gl, gm, cK, gn, gp, aA, gq, A, gr, aB, Z, gs, gt, cL, gu, gv int32
	var aC, gw, gx, gy, gz, gA, L, gB, cM, gC, cN, gD, cO, gE, gF, cP int32
	var cQ, cR, gG, cS, gH, cT, gI, gJ, cU, aa, cV, cW, cX, cY, gK, aD int32
	var g, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, ab, cZ, c0, gV, c1 int32
	var gW, c2, k, gX, gY, gZ, c3 int32
	var B int64
	_ = c7
	c4 = m.G0
	d = c4 - 48
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if N == 0 {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	aE = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	if aE != 0 {
		goto l
	}
	Fn9443(m, N)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	if l1 != 0 {
		goto V
	}
W:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	db = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if uint32(db) <= uint32(l) {
		goto X
	}
Y:
	aH = Fn11333(m, 25545976, base.I32_rotl(l, int32(29)))
	a = m.M
	if aH == 0 {
		goto Z
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = dd
aa:
	e = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if O != 0 {
		goto ab
	}
	dh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = Fn4231(m, n, dh+17)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if dj&64 != 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = dk - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ
	if aJ != 0 {
		goto m
	}
	Fn9443(m, P)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	dm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dm == 0 {
		goto ac
	}
	C = o
ad:
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	dq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aK = dq & 512
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if dr == 0 {
		goto ae
	}
af:
	aM = 86
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aM
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = dt
	aO = aK | aM
ag:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aO
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = du
ah:
	if aP == l {
		goto d
	}
	aQ = Fn11333(m, 25545976, base.I32_rotl(e, int32(29)))
	a = m.M
	if aQ == 0 {
		goto ai
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = dv
aj:
	if aR != 0 {
		goto d
	}
	Fn4236(m, e, l)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aS != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	if ag == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bs <= 0 {
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = dQ
	bt = bs
al:
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if uint32(af) < uint32(bv) {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if uint32(bv+dR) <= uint32(af) {
		goto o
	}
	bx = 1
am:
	if bx != 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn4217(m, dS)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if by != 0 {
		goto an
	}
	bL = ai
ao:
	al = Fn4229(m, bL, 44)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(al))) = 2
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 87
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if R == 0 {
		goto ap
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	am = Fn4229(m, R, ei<<4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = am
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bM == 0 {
		S = R
		goto p
	}
	an = am
aq:
	Fn4219(m, an)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bN = an + 16
	if uint32(bN) < uint32(am+bM<<4) {
		an = bN
		goto aq
	}
	S = R
p:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = Fn4231(m, el, em*28)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bO != 0 {
		goto ar
	}
as:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn9443(m, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = F
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bZ == 0 {
		goto q
	}
	b0 = Fn11333(m, 25545976, base.I32_rotl(bZ, int32(29)))
	a = m.M
	if b0 == 0 {
		goto at
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b0)))
	ar = eL
au:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ar != 0 {
		goto av
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = Fn4231(m, r, eP+17)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if eR&64 != 0 {
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	b2 = eS - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto r
	}
	Fn9443(m, T)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	eU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eU == 0 {
		goto aw
	}
	H = s
ax:
	*(*int32)(unsafe.Add(a, uint32(H))) = 2
	eY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b3 = eY & 512
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if eZ == 0 {
		goto ay
	}
az:
	b5 = 86
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b5
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b6 = e1
	b7 = b3 | b5
aA:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b7
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b8 != 0 {
		goto aB
	}
aC:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if cu != 0 {
		goto aD
	}
aE:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto b
	}
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if fL == 1 {
		goto aF
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if f5&64 != 0 {
		goto s
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	cC = f6 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto s
	}
	Fn9443(m, h)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
b:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cD != 0 {
		goto aG
	}
aH:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if cE != 0 {
		goto aI
	}
aJ:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cF == 0 {
		goto t
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ge = Fn4229(m, cF, gd<<2)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ge
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if gg <= 0 {
		goto t
	}
	cG = 0
	f = cG
	cH = cG
aK:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ax = *(*int32)(unsafe.Add(a, uint32(gh+f)))
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	gi = *(*int32)(unsafe.Add(a, uint32(cI)+128))
	if uint32(gi) <= uint32(ax) {
		goto aL
	}
aM:
	cJ = Fn11333(m, 25545976, base.I32_rotl(ax, int32(29)))
	a = m.M
	if cJ == 0 {
		goto aN
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ay = gk
aO:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	z = *(*int32)(unsafe.Add(a, uint32(az+f)))
	if ay != 0 {
		goto aP
	}
	gq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = Fn4231(m, z, gq+17)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(aB+f)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if gs&64 != 0 {
		aC = aB
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(Z)))
	cL = gt - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL
	if cL != 0 {
		aC = aB
		goto u
	}
	Fn9443(m, Z)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aC = gv
u:
	*(*int32)(unsafe.Add(a, uint32(f+aC))) = A
	gw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if gw == 0 {
		goto aQ
	}
	L = A
aR:
	*(*int32)(unsafe.Add(a, uint32(L))) = 2
	gB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cM = gB & 512
	gC = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if gC == 0 {
		goto aS
	}
aT:
	cO = 86
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cO
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+f)))
	cP = gF
	cQ = cM | cO
aU:
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = cQ
v:
	cR = cH + 1
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if cR < gG {
		f = f + 4
		cH = cR
		goto aK
	}
t:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cS == 0 {
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	cT = Fn4229(m, gH, cS<<2)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = cT
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if gJ == 0 {
		goto e
	}
	cU = 0
	aa = cU
	cV = cT
	cW = cU
aV:
	cX = *(*int32)(unsafe.Add(a, uint32(aa+cV)))
	cY = Fn11333(m, 25545976, base.I32_rotl(cX, int32(29)))
	a = m.M
	if cY == 0 {
		goto aW
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cY)))
	aD = gK
aX:
	if aD != 0 {
		ab = aD
		goto i
	}
	g = Fn4231(m, cX, 156)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	Fn4222(m, g, 0)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+264)))
	if gO != 0 {
		ab = g
		goto i
	}
	gP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gP | 128
	gQ = Fn11886(m)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = gQ
	gS = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if gS == 0 {
		ab = g
		goto i
	}
	gT = Fn11886(m)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = gT
	ab = g
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(cZ+aa))) = ab
	c0 = cW + 1
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(c0) < uint32(gV) {
		aa = aa + 4
		cV = cZ
		cW = c0
		goto aV
	}
e:
	c1 = *(*int32)(unsafe.Add(a, _consts[9]))
	gW = m.G0
	c2 = 16
	k = gW - c2
	m.G0 = k
	gX = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if gX&c2 != 0 {
		goto aY
	}
	c3 = 0
aZ:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, _consts[9])) = c1 + (c3+7)&-8
a0:
	m.G0 = d + 48
	return
a:
	return
V:
	c7 = 25638376
	c8 = *(*int32)(unsafe.Add(a, _consts[11]))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, _consts[11])) = d
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	aF = Fn9960(m, 9006436, 24)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if aF != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, _consts[11])) = c8
	goto W
a1:
	da = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = da
	goto a2
X:
	dc = *(*int32)(unsafe.Add(a, uint32(aG)+132))
	if uint32(l) < uint32(dc) {
		goto d
	}
	goto Y
Z:
	O = 0
	goto aa
ab:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if de&64 != 0 {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = df - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto w
	}
	Fn9443(m, n)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	aP = O
	goto ah
ac:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	do = Fn11775(m, o+16, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	C = dp
	goto ad
x:
	aN = C
	aO = aK | 342
	goto ag
ae:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	if aL == 0 {
		goto x
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+264)))
	if ds != 1 {
		goto x
	}
	goto af
ai:
	aR = 0
	goto aj
a3:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if br == 0 {
		goto g
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if dO&64 != 0 {
		goto g
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(br)+18)))
	if dP&64 != 0 {
		goto a0
	}
	goto g
ak:
	aT = Fn11333(m, 25545976, base.I32_rotl(aS, int32(29)))
	a = m.M
	if aT == 0 {
		goto a4
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aT)))
	ac = dx
a5:
	if ac != 0 {
		goto a6
	}
a7:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU == 0 {
		goto y
	}
	aV = Fn11333(m, 25545976, base.I32_rotl(aU, int32(29)))
	a = m.M
	if aV == 0 {
		goto a8
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aV)))
	ad = dy
a9:
	if ad == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad
y:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aW = Fn11333(m, 25545976, base.I32_rotl(dz, int32(29)))
	a = m.M
	if aW == 0 {
		goto ba
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aW)))
	ae = dA
bb:
	if ae == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ae
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aX != 0 {
		goto bc
	}
bd:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if a0 != 0 {
		goto be
	}
bf:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if a3 != 0 {
		goto bg
	}
bh:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a6 != 0 {
		goto bi
	}
bj:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if a9 != 0 {
		goto bk
	}
bl:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bc == 0 {
		goto z
	}
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if dI == 1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
z:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bf != 0 {
		goto bn
	}
bo:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bi != 0 {
		goto bp
	}
bq:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bl != 0 {
		goto br
	}
bs:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if bo == 0 {
		goto e
	}
	bp = Fn11333(m, 25545976, base.I32_rotl(bo, int32(29)))
	a = m.M
	if bp == 0 {
		goto bt
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dN
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bq
	goto e
a4:
	ac = 0
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	goto a7
a8:
	ad = 0
	goto a9
ba:
	ae = 0
	goto bb
bc:
	aY = Fn11333(m, 25545976, base.I32_rotl(aX, int32(29)))
	a = m.M
	if aY == 0 {
		goto bv
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = dB
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aZ
	goto bd
bv:
	aZ = 0
	goto bw
be:
	a1 = Fn11333(m, 25545976, base.I32_rotl(a0, int32(29)))
	a = m.M
	if a1 == 0 {
		goto bx
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = dC
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = a2
	goto bf
bx:
	a2 = 0
	goto by
bg:
	a4 = Fn11333(m, 25545976, base.I32_rotl(a3, int32(29)))
	a = m.M
	if a4 == 0 {
		goto bz
	}
	dD = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = dD
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = a5
	goto bh
bz:
	a5 = 0
	goto bA
bi:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = Fn11333(m, 25545976, base.I32_rotl(a6+dE<<18>>31&-20, int32(29)))
	a = m.M
	if a7 == 0 {
		goto bB
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = dF
bC:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8 + dG<<18>>31&20
	goto bj
bB:
	a8 = 0
	goto bC
bk:
	ba = Fn11333(m, 25545976, base.I32_rotl(a9, int32(29)))
	a = m.M
	if ba == 0 {
		goto bD
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = dH
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bb
	goto bl
bD:
	bb = 0
	goto bE
bm:
	bd = Fn11333(m, 25545976, base.I32_rotl(bc, int32(29)))
	a = m.M
	if bd == 0 {
		goto bF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = dJ
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = be
	goto z
bF:
	be = 0
	goto bG
bn:
	bg = Fn11333(m, 25545976, base.I32_rotl(bf, int32(29)))
	a = m.M
	if bg == 0 {
		goto bH
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = dK
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bh
	goto bo
bH:
	bh = 0
	goto bI
bp:
	bj = Fn11333(m, 25545976, base.I32_rotl(bi, int32(29)))
	a = m.M
	if bj == 0 {
		goto bJ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dL
bK:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bk
	goto bq
bJ:
	bk = 0
	goto bK
br:
	bm = Fn11333(m, 25545976, base.I32_rotl(bl, int32(29)))
	a = m.M
	if bm == 0 {
		goto bL
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = dM
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bn
	goto bs
bL:
	bn = 0
	goto bM
bt:
	bq = 0
	goto bu
h:
	bx = 0
	goto am
o:
	bw = bt - 1
	if bw != 0 {
		ah = ah + 4
		bt = bw
		goto al
	}
	goto h
an:
	dU = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	D = dU
	bz = by * 24
bN:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if dV != 0 {
		goto bO
	}
bP:
	bJ = 24
	bK = bz - bJ
	if bK != 0 {
		D = D + bJ
		bz = bK
		goto bN
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bL = eg
	goto ao
bO:
	i = D + 20
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if uint32(dW) <= uint32(aj) {
		goto bQ
	}
bR:
	bB = Fn11333(m, 25545976, base.I32_rotl(aj, int32(29)))
	a = m.M
	if bB == 0 {
		goto bS
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bB)))
	ak = dY
bT:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak != 0 {
		goto bU
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = Fn4231(m, p, d2+17)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if d4&64 != 0 {
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bD = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto A
	}
	Fn9443(m, Q)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if d7 == 0 {
		goto bV
	}
	E = q
bW:
	*(*int32)(unsafe.Add(a, uint32(E))) = 2
	eb = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bE = eb & 512
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if ec == 0 {
		goto bX
	}
bY:
	bG = 86
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bG
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = ee
	bI = bE | bG
bZ:
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bI
B:
	Fn4219(m, D)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto bP
bQ:
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+132))
	if uint32(aj) < uint32(dX) {
		goto B
	}
	goto bR
bS:
	ak = 0
	goto bT
bU:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if dZ&64 != 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(p)))
	bC = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto C
	}
	Fn9443(m, p)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	goto B
bV:
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d9 = Fn11775(m, q+16, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(i)))
	E = ea
	goto bW
D:
	bH = E
	bI = bE | 342
	goto bZ
bX:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	if bF == 0 {
		goto D
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+264)))
	if ed != 1 {
		goto D
	}
	goto bY
ap:
	S = 0
	goto p
ar:
	b = F - 4
b0:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b+29))))
	if eo != 1 {
		goto E
	}
	bP = b + 8
	ep = *(*int32)(unsafe.Add(a, uint32(bP)))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bQ = ep + (eq - S)
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+28))))
	if ao == 31 {
		goto F
	}
	if ao == 116 {
		goto F
	}
	if ao != 65 {
		goto E
	}
F:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+8)))
	bR = 0
	Fn11179(m, b+4, int32(1)<<(uint(er)%32), bR, bR)
	a = m.M
E:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b+30))))
	if es == 1 {
		goto b1
	}
b2:
	bT = b + 28
	G = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ev&2 == 0 {
		goto f
	}
	bU = 4
	switch G - 42 {
	case 0:
		ap = bU
		goto G
	case 1, 2, 4, 5, 35:
		goto H
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64:
		goto f
	case 65:
		goto b3
	default:
	}
	switch G - 151 {
	case 0, 1, 18, 47, 52, 57:
		goto H
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 48, 49, 50, 51, 53, 54, 55, 56:
		goto f
	case 11:
		ap = bU
		goto G
	default:
	}
	if G != 125 {
		goto f
	}
H:
	ap = 8
G:
	bV = b + ap + 4
	ew = *(*int32)(unsafe.Add(a, uint32(bV)))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(bV))) = F + (ew - ex)
f:
	if G == 137 {
		goto b4
	}
	bW = G
b5:
	if bW&255 != 212 {
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+264)))
	if eE != 0 {
		goto c
	}
	bX = b + 20
	eF = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = eF | 2
c:
	if uint32(b+32) < uint32(F+bO*28) {
		b = bT
		goto b0
	}
	goto as
b1:
	bS = b + 12
	et = *(*int32)(unsafe.Add(a, uint32(bS)))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(bS))) = et + (eu - S)
	goto b2
b3:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if eG&1 != 0 {
		goto c
	}
	bY = b + 12
	eH = *(*int32)(unsafe.Add(a, uint32(bY)))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(bY))) = F + (eH - eI)
	goto c
b4:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ey != 210 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ez = *(*int32)(unsafe.Add(a, uint32(aq)))
	eA = Fn4220(m, ez)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(aq))) = eA
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b+28))))
	bW = eC
	goto b5
at:
	ar = 0
	goto au
av:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if eM&64 != 0 {
		goto I
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = eN - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto I
	}
	Fn9443(m, r)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ar
	goto q
aw:
	eV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eW = Fn11775(m, s+16, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	H = eX
	goto ax
J:
	b6 = H
	b7 = b3 | 342
	goto aA
ay:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b4 == 0 {
		goto J
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+264)))
	if e0 != 1 {
		goto J
	}
	goto az
aB:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = e2 + int32(uint32(as&8192)>>13) + int32(uint32(as)>>14)&1
	b9 = Fn4229(m, b8+as<<18>>31&-20, at*20)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if at != 0 {
		goto b6
	}
b7:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b9 + fH<<18>>31&20
	goto aC
b6:
	c = b9
	ca = at
b8:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, _consts[1]))
	e4 = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if uint32(e4) <= uint32(U) {
		goto b9
	}
ca:
	cc = Fn11333(m, 25545976, base.I32_rotl(U, int32(29)))
	a = m.M
	if cc == 0 {
		goto cb
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	au = e6
cc:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if au != 0 {
		goto cd
	}
	fa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = Fn4231(m, t, fa+17)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if fc&64 != 0 {
		goto K
	}
	fd = *(*int32)(unsafe.Add(a, uint32(V)))
	ce = fd - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto K
	}
	Fn9443(m, V)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	ff = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ff == 0 {
		goto ce
	}
	I = u
cf:
	*(*int32)(unsafe.Add(a, uint32(I))) = 2
	fj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cf = fj & 512
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if fk == 0 {
		goto cg
	}
ch:
	ch = 86
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ch
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = fm
	cj = cf | ch
ci:
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = cj
j:
	Fn4221(m, c+4)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	j = c + 16
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W == 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	fo = *(*int32)(unsafe.Add(a, uint32(ck)+128))
	if uint32(fo) <= uint32(W) {
		goto cj
	}
ck:
	cl = Fn11333(m, 25545976, base.I32_rotl(W, int32(29)))
	a = m.M
	if cl == 0 {
		goto cl
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cl)))
	av = fq
cm:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if av != 0 {
		goto cn
	}
	fu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = Fn4231(m, v, fu+17)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if fw&64 != 0 {
		goto L
	}
	fx = *(*int32)(unsafe.Add(a, uint32(X)))
	cn = fx - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto L
	}
	Fn9443(m, X)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
L:
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	fz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if fz == 0 {
		goto co
	}
	J = w
cp:
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	fD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	co = fD & 512
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if fE == 0 {
		goto cq
	}
cr:
	cq = 86
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cq
	fG = *(*int32)(unsafe.Add(a, uint32(j)))
	cr = fG
	cs = co | cq
cs:
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cs
k:
	ct = ca - 1
	if ct != 0 {
		c = c + 20
		ca = ct
		goto b8
	}
	goto b7
b9:
	e5 = *(*int32)(unsafe.Add(a, uint32(cb)+132))
	if uint32(U) < uint32(e5) {
		goto j
	}
	goto ca
cb:
	au = 0
	goto cc
cd:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if e7&64 != 0 {
		goto M
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	cd = e8 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto M
	}
	Fn9443(m, t)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	goto j
ce:
	fg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fh = Fn11775(m, u+16, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	I = fi
	goto cf
N:
	ci = I
	cj = cf | 342
	goto ci
cg:
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	if cg == 0 {
		goto N
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+264)))
	if fl != 1 {
		goto N
	}
	goto ch
cj:
	fp = *(*int32)(unsafe.Add(a, uint32(ck)+132))
	if uint32(W) < uint32(fp) {
		goto k
	}
	goto ck
cl:
	av = 0
	goto cm
cn:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if fr&64 != 0 {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(v)))
	cm = fs - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto O
	}
	Fn9443(m, v)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
O:
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	goto k
co:
	fA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fB = Fn11775(m, w+16, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(j)))
	J = fC
	goto cp
P:
	cr = J
	cs = co | 342
	goto cs
cq:
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	if cp == 0 {
		goto P
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+264)))
	if fF != 1 {
		goto P
	}
	goto cr
aD:
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fJ = Fn4229(m, cu, fI*12)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = fJ
	goto aE
aF:
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	fM = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if uint32(fM) <= uint32(h) {
		goto ct
	}
cu:
	cw = Fn11333(m, 25545976, base.I32_rotl(h, int32(29)))
	a = m.M
	if cw == 0 {
		goto cv
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cw)))
	aw = fO
cw:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aw != 0 {
		goto cx
	}
	fS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = Fn4231(m, x, fS+17)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if fU&64 != 0 {
		goto Q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	cy = fV - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cy
	if cy != 0 {
		goto Q
	}
	Fn9443(m, Y)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	fX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if fX == 0 {
		goto cy
	}
	K = y
cz:
	*(*int32)(unsafe.Add(a, uint32(K))) = 2
	f1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cz = f1 & 512
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if f2 == 0 {
		goto cA
	}
cB:
	cB = 86
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cB
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = cz | cB
	goto b
ct:
	fN = *(*int32)(unsafe.Add(a, uint32(cv)+132))
	if uint32(h) < uint32(fN) {
		goto b
	}
	goto cu
cv:
	aw = 0
	goto cw
cx:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if fP&64 != 0 {
		goto R
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(x)))
	cx = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cx
	if cx != 0 {
		goto R
	}
	Fn9443(m, x)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aw
	goto b
cy:
	fY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fZ = Fn11775(m, y+16, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = f0
	goto cz
S:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cz | 342
	goto b
cA:
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	if cA == 0 {
		goto S
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+264)))
	if f3 != 1 {
		goto S
	}
	goto cB
aG:
	f8 = Fn4220(m, cD)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f8
	goto aH
aI:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gb = Fn4229(m, cE, ga<<4)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = gb
	goto aJ
aL:
	gj = *(*int32)(unsafe.Add(a, uint32(cI)+132))
	if uint32(ax) < uint32(gj) {
		goto v
	}
	goto aM
aN:
	ay = 0
	goto aO
aP:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if gl&64 != 0 {
		aA = az
		goto T
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	cK = gm - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		aA = az
		goto T
	}
	Fn9443(m, z)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aA = gp
T:
	*(*int32)(unsafe.Add(a, uint32(f+aA))) = ay
	goto v
aQ:
	gx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gy = Fn11775(m, A+16, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+f)))
	L = gA
	goto aR
U:
	cP = L
	cQ = cM | 342
	goto aU
aS:
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	if cN == 0 {
		goto U
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+264)))
	if gD != 1 {
		goto U
	}
	goto aT
aW:
	aD = 0
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l0
	Fn11528(m, 25641804, 8448, k+4)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c3 = gZ
	goto aZ
}
func Fn4223(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, am, an, h, E, ao, p, ap, aq, F, G, ar, i, H, q, I int32
	var J, K, as, at, au, w, L, av, j, N, O, aw, x, c, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, r, P, aH, b, aI, aJ, aK, aL int32
	var aM, aN, s, Q, aO, aP, R, aQ, y, d, aR, aS, S, aT, aU, e int32
	var aV, t, aW, aX, T, aY, aZ, a0, a1, a2, k, a3, U, a4, V, a5 int32
	var W, a6, X, Y, u, Z, a7, a8, aa, a9, z, f, ba, bb, ab, bc int32
	var bd, g, be, v, bf, bg, ac, bh, bi, bj, bk, bl, l, bm, ad, bn int32
	var ae, bo, af, bp, bq, br, bs, ag, ah, A, ai, bt, n, B, aj, ak int32
	var bu, bv, al, o, C, bw int32
	_, _, _, _, _ = ao, ar, av, aH, bt
	D = 0
	am = m.G0
	m.G0 = am - 32
	an = m.G0
	if an < D {
		goto m
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h&65534 == 64 {
		goto n
	}
	if h&128 != 0 {
		goto o
	}
	if h != 3 {
		goto p
	}
	P = 24
	aH = 25546036
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = b + P
	base.MemoryCopy(m, b, l0, P)
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+264)))
	if aJ == 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	if uint32(aO) <= uint32(s) {
		goto s
	}
t:
	R = Fn11333(m, 25545976, base.I32_rotl(s, int32(29)))
	a = m.M
	if R == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	y = aQ
v:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = Fn4231(m, d, aU+17)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aW&64 != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	T = aX - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		goto f
	}
	Fn9443(m, t)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aZ == 0 {
		goto x
	}
	k = e
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	U = a3 & 512
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if a4 == 0 {
		goto z
	}
A:
	W = 86
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = a6
	Y = U | W
B:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Y
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+128))
	if uint32(a7) <= uint32(u) {
		goto C
	}
D:
	aa = Fn11333(m, 25545976, base.I32_rotl(u, int32(29)))
	a = m.M
	if aa == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = a9
F:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z != 0 {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = Fn4231(m, f, bd+17)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if bf&64 != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	ac = bg - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		goto g
	}
	Fn9443(m, v)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bi == 0 {
		goto H
	}
	l = g
I:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	bm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = bm & 512
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if bn == 0 {
		goto J
	}
K:
	af = 86
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = af
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ad | af
b:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = Fn4223(m, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	o = b
c:
	C = o
h:
	bw = m.G0
	m.G0 = bw + 32
	return C
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	E = 24
	ao = 25546036
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = p + E
	base.MemoryCopy(m, p, l0, E)
	Fn4219(m, p+8)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		C = p
		goto h
	}
a:
	return 0
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = aq << 2
	G = F + 12
	ar = 25546036
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = i + (F+19)&-8
	if G != 0 {
		goto L
	}
M:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		o = i
		goto c
	}
	q = i + 12
	I = D
	J = H
N:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if K != 0 {
		goto O
	}
	w = J
P:
	L = I + 1
	if uint32(L) < uint32(w) {
		q = q + 4
		I = L
		J = w
		goto N
	}
	o = i
	goto c
L:
	base.MemoryCopy(m, i, l0, G)
	goto M
O:
	as = Fn4223(m, K)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = au
	goto P
Q:
	ag = 8
	ah = int32(uint32(h) >> (uint(ag) % 32))
	A = ah << 2
	ai = A + ag
	bt = 25546036
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = n + (A+15)&-8
	if ai != 0 {
		goto R
	}
S:
	if ah == 0 {
		o = n
		goto c
	}
	B = 0
T:
	aj = B + n + 8
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		goto U
	}
V:
	al = B + 4
	if A != al {
		B = al
		goto T
	}
	o = n
	goto c
p:
	if h != 66 {
		goto Q
	}
	av = 25546036
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = j + 16
	base.MemoryCopy(m, j, l0, int32(12))
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = Fn11333(m, 25545976, base.I32_rotl(N, int32(29)))
	a = m.M
	if O == 0 {
		goto W
	}
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	x = aw
X:
	if x != 0 {
		r = x
		goto e
	}
	c = Fn4231(m, N, 156)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn4222(m, c, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+264)))
	if aA != 0 {
		r = c
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB | 128
	aC = Fn11886(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aE == 0 {
		r = c
		goto e
	}
	aF = Fn11886(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aF
	r = c
e:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	C = j
	goto h
W:
	x = 0
	goto X
q:
	aK = Fn11886(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	aN = aM | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(aN)
	goto r
s:
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+132))
	if uint32(s) < uint32(aP) {
		goto d
	}
	goto t
u:
	y = 0
	goto v
w:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aR&64 != 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto i
	}
	Fn9443(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	goto d
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = Fn11775(m, e+16, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = a2
	goto y
j:
	X = k
	Y = U | 342
	goto B
z:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if V == 0 {
		goto j
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+264)))
	if a5 != 1 {
		goto j
	}
	goto A
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+132))
	if uint32(u) < uint32(a8) {
		goto b
	}
	goto D
E:
	z = 0
	goto F
G:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ba&64 != 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = bb - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	Fn9443(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	goto b
H:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bk = Fn11775(m, g+16, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = bl
	goto I
l:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad | 342
	goto b
J:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if ae == 0 {
		goto l
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+264)))
	if bo != 1 {
		goto l
	}
	goto K
R:
	base.MemoryCopy(m, n, l0, ai)
	goto S
U:
	bu = Fn4223(m, ak)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu
	goto V
}
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var fW, b, fX, fY, fZ, f0, bN, ac, bO, o, f1, bP, bQ, s, f2, f3 int32
	var e, bR, f4, f5, c, f6, bS, bT, f7, f8, ad, ae, f9, bU, af, bV int32
	var V, W, ga, bW, gb, gc, bX, ag, bY, ah, t, gd, ge, g, bZ, gf int32
	var gg, k, b0, gh, gi, l, b1, gj, gk, b2, b3, gl, gm, b4, b5, gn int32
	var b6, b7, gp, gq, gr, b8, h, gs, gt, gu, d, f, ai, u, gv, b9 int32
	var aj, ak, al, ca, cb, cc, am, cd, an, ao, gw, ce, ap, aq, ar, cf int32
	var cg, ch, as, ci, at, gx, G, gy, cj, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, w, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var ck, gV, au, gW, gX, p, gY, gZ, g0, g1, g2, cl, g3, g4, g5, x int32
	var g6, g7, g8, g9, ha, cm, hb, hc, hd, he, hf, y, hg, hh, hi, hj int32
	var hk, v, hl, X, hm, hn, ho, hp, hq, hr, z, hs, ht, hu, hv, Y int32
	var hw, cn, hx, hy, hz, hA, hB, hC, hD, hE, hF, co, hG, cp, hH, cq int32
	var hI, hJ, hK, cr, H, I, hL, cs, hM, hN, hO, hP, ct, hQ, cu, hR int32
	var cv, hS, hT, hU, hV, hW, av, aw, ax, cw, cx, hX, hY, hZ, cy, h0 int32
	var ay, cz, cA, cB, cC, h1, az, cD, cE, cF, h2, cG, cH, h3, h4, h5 int32
	var cI, i, h6, h7, aA, h8, cJ, cK, aB, aC, cL, h9, cM, ia, cN, aD int32
	var cO, aE, ib, cP, ic, id, ie, cQ, cR, cS, ig, ih, ii, ij, J, ik int32
	var cT, il, im, in, io, ip, aF, aG, aH, cU, cV, iq, ir, is, cW, it int32
	var aI, cX, cY, cZ, c0, iu, aJ, c1, iv, iw, c2, ix, iy, iz, iA, c3 int32
	var c4, c5, iB, iC, iD, iE, K, iF, c6, iG, iH, iI, iJ, iK, aK, aL int32
	var aM, c7, c8, iL, iM, iN, c9, iO, aN, da, db, dc, dd, iP, aO, de int32
	var iQ, iR, iS, iT, iU, df, dg, dh, iV, di, aP, iW, iX, L, r, iY int32
	var aQ, iZ, dj, dk, i0, dl, i1, i2, dm, i3, i4, dn, i5, i6, do, i7 int32
	var i8, dp, i9, dq, ja, dr, jb, ds, jc, jd, je, jf, jg, jh, ji, jj int32
	var aR, aS, aT, dt, du, jk, jl, jm, dv, jn, aU, dw, dx, dy, dz, jo int32
	var aV, dA, jp, jq, dB, jr, js, jt, ju, dC, dD, dE, jv, jw, jx, jy int32
	var N, jz, dF, jA, jB, jC, jD, jE, aW, aX, aY, dG, dH, jF, jG, jH int32
	var dI, jI, aZ, dJ, dK, dL, dM, jJ, a0, dN, jK, jL, A, jM, jN, jO int32
	var jP, jQ, jR, B, jS, jT, jU, jV, jW, jX, jY, a1, a2, a3, dO, dP int32
	var jZ, j0, j1, dQ, j2, a4, dR, dS, dT, dU, j3, a5, dV, j4, j5, a6 int32
	var a7, a8, dW, dX, j6, j7, j8, dY, j9, a9, dZ, d0, d1, d2, ka, ba int32
	var d3, kb, kc, kd, ke, kf, Z, kg, kh, ki, kj, kk, kl, km, kn, d4 int32
	var ko, kp, kq, kr, d5, C, D, ks, d6, kt, ku, kv, kw, d7, kx, d8 int32
	var d9, ky, ea, eb, kz, kA, kB, kC, bb, bc, bd, ec, ed, kD, kE, kF int32
	var ee, kG, be, ef, eg, eh, ei, kH, bf, ej, kI, kJ, ek, kK, kL, kM int32
	var kN, el, kO, kP, kQ, em, en, eo, kR, kS, kT, ep, E, F, kU, eq int32
	var kV, kW, kX, O, kY, er, kZ, es, et, k0, k1, k2, k3, bg, bh, bi int32
	var eu, ev, k4, k5, k6, ew, k7, bj, ex, ey, ez, eA, k8, bk, eB, k9 int32
	var la, lb, lc, eC, ld, eD, le, eE, P, lf, lg, lh, eF, n, li, eG int32
	var eH, eI, lj, eJ, lk, ll, eK, eL, eM, lm, ln, eN, lo, lp, eO, lq int32
	var lr, eP, ls, lt, eQ, lu, lv, eR, lw, eS, lx, eT, ly, lz, lA, lB int32
	var lC, lD, lE, eU, lF, lG, lH, lI, bl, bm, bn, eV, eW, lJ, lK, lL int32
	var eX, lM, bo, eY, eZ, e0, e1, lN, bp, e2, lO, lP, e3, lQ, lR, lS int32
	var lT, lU, lV, lW, lX, e4, e5, e6, lY, lZ, l5, l6, Q, l7, e7, l8 int32
	var l9, ma, mb, mc, bq, br, bs, e8, e9, md, me, mf, fa, mg, bt, fb int32
	var fc, fd, fe, mh, bu, ff, fg, fh, mi, fi, fj, mj, mk, ml, fk, j int32
	var mm, mn, bv, bw, bx, fl, fm, mo, mp, mq, fn, mr, by, fo, fp, fq int32
	var fr, ms, bz, fs, mt, mu, mv, ft, mw, mx, my, mz, fu, fv, fw, mA int32
	var mB, mC, mD, R, mE, fx, mF, mG, mH, mI, mJ, bA, bB, bC, fy, fz int32
	var mK, mL, mM, fA, mN, bD, fB, fC, fD, fE, mO, bE, fF, mP, mQ, mR int32
	var fG, mS, mT, mU, mV, fH, fI, fJ, mW, mX, mY, mZ, S, m0, fK, m1 int32
	var m2, m3, m4, m5, bF, bG, bH, fL, fM, m6, m7, m8, fN, m9, bI, fO int32
	var fP, fQ, fR, na, bJ, fS, nb, nc, nd, ne, T, U, bK, nf, bL, ng int32
	var aa, nh, bM, ni, fT, fU, nj, nk, nl, ab, nm, nn, no, np, nq, nr int32
	var ns, nt, fV, q, nu int32
	var nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ int64
	var nR, nS, nT, nU, nV float64
	_, _ = f7, nk
	fW = m.G0
	b = fW - 528
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	fX = Fn11261(m)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fX
	fZ = Fn4670(m, l0, l1, b+512, 0)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ == -1 {
		q = -1
		goto i
	}
	bN = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bO == bN {
		q = bN
		goto i
	}
	o = l4 & 2
	f1 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bP = 0
	bQ = bO
	s = f1
aL:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if f2&4 != 0 {
		goto aM
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	e = f3
	bR = s + 24
aN:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch f4 {
	case 0:
		goto d
	default:
		c = s
	case 10:
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 1
	if e == 0 {
		goto aQ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+512))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bT == 0 {
		goto aR
	}
	ad = bT
aS:
	ae = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ae+(f9|ad)<<2)))
	if bU == -1 {
		goto aT
	}
	af = bU + ae
	bV = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if bV == e {
		ah = af
		goto E
	}
	V = af
	W = bV
aU:
	ga = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if ga != ad {
		goto x
	}
	if W == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bW != gb {
		goto x
	}
	gc = Fn28009(m, W+16, e+16, bW)
	a = m.M
	if gc == 0 {
		ah = V
		goto E
	}
x:
	bX = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bX == -1 {
		goto aV
	}
	ag = bX + ae
	bY = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if bY != e {
		V = ag
		W = bY
		goto aU
	}
	ah = ag
E:
	t = ah
F:
	if t == 0 {
		goto aW
	}
	ge = *(*int32)(unsafe.Add(a, uint32(t)))
	g = Fn11258(m, ge, 8815075, 4)
	a = m.M
	if g == 0 {
		goto aX
	}
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	k = Fn11258(m, gg, 8710547, 8)
	a = m.M
	if k == 0 {
		goto aY
	}
	gi = *(*int32)(unsafe.Add(a, uint32(t)))
	l = Fn11258(m, gi, 8472596, 11)
	a = m.M
	if l == 0 {
		goto aZ
	}
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = Fn11258(m, gk, 8691291, 7)
	a = m.M
	if b2 == 0 {
		goto a0
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32((gm-7)&255) <= 2 {
		goto a1
	}
	gt = Fn11668(m, b2)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if d == ai {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if u == gv {
		goto a2
	}
a3:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if d == ao {
		goto t
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if gw == u {
		goto a4
	}
a5:
	switch u - 3 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	case 4:
		goto ba
	case 5:
		goto bb
	case 6:
		goto bc
	default:
	case 8:
		goto bd
	case 13:
		goto be
	case 16:
		goto bf
	case 21:
		goto bg
	case 24:
		goto bh
	}
c:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch lb - 1 {
	case 0:
		goto bi
	default:
	case 3:
		goto bj
	case 4:
		goto bk
	case 5:
		goto bl
	}
u:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if lG != 0 {
		goto bm
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	if bm == bl {
		bp = bl
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if eV == 1 {
		e1 = bn
		goto H
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bm)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+24)))
	if lJ&252 == 204 {
		goto bn
	}
	bo = bn
	eY = eV
bo:
	switch eY - 1 {
	case 0:
		e1 = bo
		goto H
	case 1:
		goto bp
	default:
		bp = bl
	}
G:
	e2 = bp
bq:
	lO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e2
	Fn11880(m, 8683910, b+32)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
e:
	Fn11805(m, b+496)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	q = -1
i:
	Fn11805(m, b+512)
	a = m.M
	nu = m.ExcPending
	if nu == 0 {
		m.G0 = b + 528
		return q
	}
a:
	return 0
br:
	q = 0
	goto i
aM:
	e = bP
	bR = s + 16
	goto aN
d:
	fV = bQ - 1
	if fV != 0 {
		bP = e
		bQ = fV
		s = bR
		goto aL
	}
	goto br
aO:
	f5 = *(*int32)(unsafe.Add(a, uint32(s)))
	c = f5 + 8
	goto aP
aQ:
	Fn11882(m, 8496680, 0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	q = -1
	goto i
aR:
	f7 = Fn11774(m, e)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = f8
	goto aS
aT:
	t = 0
	goto F
aV:
	t = 0
	goto F
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn8929(m, 0, 8, 8539197, b)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	q = -1
	goto i
aX:
	bZ = 0
	Fn8929(m, bZ, 8, 9268036, bZ)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	q = -1
	goto i
aY:
	b0 = 0
	Fn8929(m, b0, 8, 9267385, b0)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	q = -1
	goto i
aZ:
	b1 = 0
	Fn8929(m, b1, 8, 9260842, b1)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	q = -1
	goto i
a0:
	b3 = 0
	Fn8929(m, b3, 8, 9267340, b3)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	q = -1
	goto i
a1:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b4 == 10 {
		goto bs
	}
	b6 = c
	b7 = b4
bt:
	switch b7&255 - 2 {
	case 0:
		goto bu
	case 1:
		goto bv
	case 2:
		goto bw
	case 3:
		goto bx
	case 4:
		goto by
	case 5:
		goto bz
	case 6:
		goto bA
	case 7:
		goto bB
	case 8, 9, 13, 15:
		goto bC
	case 10:
		goto bD
	case 11:
		goto bE
	case 12:
		goto bF
	case 14:
		goto bG
	case 16:
		goto bH
	case 17:
		goto bI
	default:
		b8 = 8710982
	}
bJ:
	h = b8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn11880(m, 8681006, b+16)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	q = -1
	goto i
bH:
	b8 = 8705109
	goto bJ
bv:
	h = 8780740
	goto f
bu:
	h = 8800673
	goto f
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	h = 8493992
	goto f
bG:
	h = 8896023
	goto f
bF:
	h = 8891287
	goto f
bz:
	h = 8414685
	goto f
bE:
	h = 8839066
	goto f
bD:
	h = 8839331
	goto f
bB:
	h = 8869551
	goto f
by:
	h = 8758555
	goto f
bx:
	h = 8494133
	goto f
bw:
	h = 8459864
	goto f
bA:
	gp = *(*int32)(unsafe.Add(a, uint32(b6)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	h = gr + 16
	goto f
bs:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+16)))
	b6 = b5 + 8
	b7 = gn
	goto bt
bK:
	Fn11805(m, b+496)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto d
bL:
	Fn11805(m, b+496)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	goto d
bM:
	Fn11805(m, b+496)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto d
bN:
	Fn11805(m, b+496)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto d
b:
	U = e + 16
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(bK) < 3 {
		goto p
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if nf != 34 {
		goto p
	}
	bL = bK - 1
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(U+bL))))
	if ng != 34 {
		goto p
	}
	aa = 1
bO:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(U+aa))))
	if nh == 34 {
		goto bP
	}
	fT = aa
bQ:
	fU = fT + 1
	if uint32(fU) < uint32(bL) {
		aa = fU
		goto bO
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l3)))
	nk = Fn11293(m, nj, e, b+496)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = T
	goto b
j:
	T = 262
	goto q
bR:
	Fn11805(m, b+496)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	goto d
bS:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch mR - 1 {
	case 0:
		goto I
	default:
	case 5:
		goto bT
	}
J:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[11]))
	if bG == bF {
		bJ = bF
		goto K
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if fL == 1 {
		fR = bH
		goto L
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bG)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+24)))
	if m6&252 == 204 {
		goto bU
	}
	bI = bH
	fO = fL
bV:
	switch fO - 1 {
	case 0:
		fR = bI
		goto L
	case 1:
		goto bW
	default:
		bJ = bF
	}
K:
	fS = bJ
bX:
	nb = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nb
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fS
	Fn11880(m, 8683910, b+240)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto e
bY:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch mv - 1 {
	case 0:
		goto M
	default:
	case 5:
		goto bZ
	}
N:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	if bB == bA {
		bE = bA
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if fy == 1 {
		fE = bC
		goto P
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bB)))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+24)))
	if mK&252 == 204 {
		goto b0
	}
	bD = bC
	fB = fy
b1:
	switch fB - 1 {
	case 0:
		fE = bD
		goto P
	case 1:
		goto b2
	default:
		bE = bA
	}
O:
	fF = bE
b3:
	mP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = mP
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fF
	Fn11880(m, 8683910, b+208)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto e
b4:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[11]))
	if bw == bv {
		bz = bv
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if fl == 1 {
		fr = bx
		goto R
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bw)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+24)))
	if mo&252 == 204 {
		goto b5
	}
	by = bx
	fo = fl
b6:
	switch fo - 1 {
	case 0:
		fr = by
		goto R
	case 1:
		goto b7
	default:
		bz = bv
	}
Q:
	fs = bz
b8:
	mt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fs
	Fn11882(m, 8684692, b+304)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto e
b9:
	Fn11805(m, b+496)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto d
S:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[11]))
	if br == bq {
		bu = bq
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if e8 == 1 {
		fe = bs
		goto U
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(br)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+24)))
	if md&252 == 204 {
		goto ca
	}
	bt = bs
	fb = e8
cb:
	switch fb - 1 {
	case 0:
		fe = bt
		goto U
	case 1:
		goto cc
	default:
		bu = bq
	}
T:
	ff = bu
cd:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fg == 10 {
		goto ce
	}
	fi = c
	fj = fg
cf:
	switch fj&255 - 2 {
	case 0:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	case 4:
		goto ck
	case 5:
		goto cl
	case 6:
		goto cm
	case 7:
		goto cn
	case 8, 9, 13, 15:
		goto co
	case 10:
		goto cp
	case 11:
		goto cq
	case 12:
		goto cr
	case 14:
		goto cs
	case 16:
		goto ct
	case 17:
		goto cu
	default:
		fk = 8710982
	}
cv:
	j = fk
g:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ff
	Fn11880(m, 8566887, b+272)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = Q
	l7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if l7&64 != 0 {
		goto cw
	}
	e7 = 262
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = e7
	l8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if l8 != 4 {
		goto b
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l9 != 1280070990 {
		goto b
	}
	if o == 0 {
		goto cy
	}
cz:
	if 7 < uint32(l4) {
		goto b
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if mb != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	Fn8929(m, 0, 8, 9270042, b+288)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto S
W:
	l6 = *(*int32)(unsafe.Add(a, uint32(f)+168))
	Q = l6
	goto V
cA:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	lQ = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	if lQ == 0 {
		goto W
	}
	lR = *(*int32)(unsafe.Add(a, _consts[13]))
	lS = Fn4673(m, e3, lR)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if lS == -1 {
		goto cB
	}
cC:
	e4 = 9273729
	e5 = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	lY = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	lZ = Fn11788(m, e4, e5, e6+16, lY, e4, e5)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	Q = lZ
	goto V
y:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	if bh == bg {
		bk = bg
		goto X
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if eu == 1 {
		eA = bi
		goto Y
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bh)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+24)))
	if k4&252 == 204 {
		goto cD
	}
	bj = bi
	ex = eu
cE:
	switch ex - 1 {
	case 0:
		eA = bj
		goto Y
	case 1:
		goto cF
	default:
		bk = bg
	}
X:
	eB = bk
cG:
	k9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eB
	Fn11880(m, 8683799, b+176)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	goto e
Z:
	if es != 4 {
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(et)+16))
	if k0 != 1280070990 {
		goto b
	}
	if o == 0 {
		goto cH
	}
cI:
	if 7 < uint32(l4) {
		goto b
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if k2 != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	Fn8929(m, 0, 8, 9270042, b+192)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto y
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = O
	kY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kY&64 != 0 {
		goto cJ
	}
	er = 262
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = er
	kZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	es = kZ
	et = O
	goto Z
ab:
	kX = *(*int32)(unsafe.Add(a, uint32(f)+168))
	O = kX
	goto aa
cL:
	nU = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nU
	T = 5
	goto q
cM:
	kW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kW
	T = 4
	goto q
cN:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	kK = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	if kK == 0 {
		goto ab
	}
	kL = *(*int32)(unsafe.Add(a, _consts[14]))
	kM = Fn4673(m, ek, kL)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if kM == -1 {
		goto cO
	}
	ep = el + 16
	E = Fn28022(m, ep)
	a = m.M
	F = Fn9490(m, E&-8+24)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	eq = F + 16
	if E != 0 {
		goto cP
	}
cQ:
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(E+eq))) = uint8(kV)
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = F
	es = E
	et = F
	goto Z
k:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch kn - 1 {
	case 0:
		goto ac
	default:
	case 3:
		goto cR
	case 4:
		goto cS
	case 5:
		goto cT
	}
ad:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	if bc == bb {
		bf = bb
		goto ae
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ec == 1 {
		ei = bd
		goto af
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bc)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+24)))
	if kD&252 == 204 {
		goto cU
	}
	be = bd
	ef = ec
cV:
	switch ef - 1 {
	case 0:
		ei = be
		goto af
	case 1:
		goto cW
	default:
		bf = bb
	}
ae:
	ej = bf
cX:
	kI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ej
	Fn11880(m, 8683856, b+144)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	goto e
cY:
	kh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kh == 1954047348 {
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ki == 1702125924 {
		goto bY
	}
	kj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kj == 1701669236 {
		goto bS
	}
	kk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kk != 1919183203 {
		goto cZ
	}
c0:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch km - 1 {
	case 0:
		goto W
	default:
		goto S
	case 5:
		goto cA
	}
v:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch kg - 1 {
	case 0:
		goto ab
	default:
		goto y
	case 3:
		goto cM
	case 4:
		goto cL
	case 5:
		goto cN
	}
z:
	Z = 8494133
	goto v
c1:
	kd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kd == 880045673 {
		goto k
	}
	ke = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ke == 947154537 {
		goto k
	}
	kf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kf != 1818322290 {
		goto cY
	}
	goto z
A:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a7 == a6 {
		ba = a6
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if dW == 1 {
		d2 = a8
		goto ah
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a7)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+24)))
	if j6&252 == 204 {
		goto c2
	}
	a9 = a8
	dZ = dW
c3:
	switch dZ - 1 {
	case 0:
		d2 = a9
		goto ah
	case 1:
		goto c4
	default:
		ba = a6
	}
ag:
	d3 = ba
c5:
	kb = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3
	Fn11880(m, 8683733, b+96)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto e
n:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[11]))
	if a2 == a1 {
		a5 = a1
		goto ai
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if dO == 1 {
		dU = a3
		goto aj
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a2)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+24)))
	if jZ&252 == 204 {
		goto c6
	}
	a4 = a3
	dR = dO
c7:
	switch dR - 1 {
	case 0:
		dU = a4
		goto aj
	case 1:
		goto c8
	default:
		a5 = a1
	}
ai:
	dV = a5
c9:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dV
	Fn11882(m, 8684397, b+112)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto A
da:
	Fn11805(m, b+496)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto d
db:
	Fn11805(m, b+496)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto d
dc:
	Fn11805(m, b+496)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto d
dd:
	B = Fn9464(m)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	jT = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+21)) = uint8(jT)
	jU = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = jU
	jV = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(jV)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = B
	goto j
de:
	Fn11805(m, b+496)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto d
df:
	Fn11805(m, b+496)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto d
dg:
	A = Fn9464(m)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	jN = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+19)) = uint8(jN)
	jO = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(A)+16)) = uint16(jO)
	jP = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(A)+18)) = uint8(jP)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = A
	goto j
B:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	if aX == aW {
		a0 = aW
		goto ak
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dG == 1 {
		dM = aY
		goto al
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aX)))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+24)))
	if jF&252 == 204 {
		goto dh
	}
	aZ = aY
	dJ = dG
di:
	switch dJ - 1 {
	case 0:
		dM = aZ
		goto al
	case 1:
		goto dj
	default:
		a0 = aW
	}
ak:
	dN = a0
dk:
	jK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dN
	Fn11880(m, 8683910, b+384)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = N
	jz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if jz&64 != 0 {
		goto dl
	}
	dF = 262
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dF
	jA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if jA != 4 {
		goto b
	}
	jB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if jB != 1280070990 {
		goto b
	}
	if o == 0 {
		goto dn
	}
do:
	if 7 < uint32(l4) {
		goto b
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if jD != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	Fn8929(m, 0, 8, 9270042, b+400)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto B
an:
	jy = *(*int32)(unsafe.Add(a, uint32(f)+168))
	N = jy
	goto am
dp:
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	jr = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if jr == 0 {
		goto an
	}
	js = *(*int32)(unsafe.Add(a, _consts[19]))
	jt = Fn4673(m, dB, js)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if jt == -1 {
		goto B
	}
	dC = 9273729
	dD = 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	jv = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	jw = Fn11788(m, dC, dD, dE+16, jv, dC, dD)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	N = jw
	goto am
dq:
	iS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if iS^1702132066|(iT^97) != 0 {
		goto c
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch iU - 1 {
	case 0:
		goto dr
	default:
	case 3:
		goto ds
	case 4:
		goto dt
	case 5:
		goto du
	}
ao:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	if aS == aR {
		aV = aR
		goto ap
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if dt == 1 {
		dz = aT
		goto aq
	}
	du = *(*int32)(unsafe.Add(a, uint32(aS)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(du)+24)))
	if jk&252 == 204 {
		goto dv
	}
	aU = aT
	dw = dt
dw:
	switch dw - 1 {
	case 0:
		dz = aU
		goto aq
	case 1:
		goto dx
	default:
		aV = aR
	}
ap:
	dA = aV
dy:
	jp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = jp
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dA
	Fn11880(m, 8683910, b+448)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto e
C:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	if aL == aK {
		aO = aK
		goto ar
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if c7 == 1 {
		dd = aM
		goto as
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+24)))
	if iL&252 == 204 {
		goto dz
	}
	aN = aM
	da = c7
dA:
	switch da - 1 {
	case 0:
		dd = aN
		goto as
	case 1:
		goto dB
	default:
		aO = aK
	}
ar:
	de = aO
dC:
	iQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = de
	Fn11880(m, 8683910, b+320)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = K
	iF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if iF&64 != 0 {
		goto dD
	}
	c6 = 262
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c6
	iG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if iG != 4 {
		goto b
	}
	iH = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if iH != 1280070990 {
		goto b
	}
	if o == 0 {
		goto dF
	}
dG:
	if 7 < uint32(l4) {
		goto b
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if iJ != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
	Fn8929(m, 0, 8, 9270042, b+336)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto C
au:
	iE = *(*int32)(unsafe.Add(a, uint32(f)+168))
	K = iE
	goto at
dH:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ix = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if ix == 0 {
		goto au
	}
	iy = *(*int32)(unsafe.Add(a, _consts[20]))
	iz = Fn4673(m, c2, iy)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz == -1 {
		goto C
	}
	c3 = 9273729
	c4 = 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	iB = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	iC = Fn11788(m, c3, c4, c5+16, iB, c3, c4)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	K = iC
	goto at
o:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch h7 - 1 {
	case 0:
		goto av
	default:
	case 5:
		goto dI
	}
aw:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[11]))
	if aG == aF {
		aJ = aF
		goto ax
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cU == 1 {
		c0 = aH
		goto ay
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+24)))
	if iq&252 == 204 {
		goto dJ
	}
	aI = aH
	cX = cU
dK:
	switch cX - 1 {
	case 0:
		c0 = aI
		goto ay
	case 1:
		goto dL
	default:
		aJ = aF
	}
ax:
	c1 = aJ
dM:
	iv = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c1
	Fn11880(m, 8683910, b+416)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto e
bf:
	nO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nP = *(*int64)(unsafe.Add(a, uint32(d+24)))
	nQ = *(*int64)(unsafe.Add(a, uint32(d+27)))
	if nO^8388366761978587508|(nP^8800145192477007976)|(nQ^7308901815589105001) != 0 {
		goto c
	}
	goto o
D:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch hF - 1 {
	case 0:
		goto dN
	default:
	case 3:
		goto dO
	case 4:
		goto dP
	case 5:
		goto dQ
	}
az:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	if aw == av {
		az = av
		goto aA
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cw == 1 {
		cC = ax
		goto aB
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aw)))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+24)))
	if hX&252 == 204 {
		goto dR
	}
	ay = ax
	cz = cw
dS:
	switch cz - 1 {
	case 0:
		cC = ay
		goto aB
	case 1:
		goto dT
	default:
		az = av
	}
aA:
	cD = az
dU:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cE == 10 {
		goto dV
	}
	cG = c
	cH = cE
dW:
	switch cH&255 - 2 {
	case 0:
		goto dX
	case 1:
		goto dY
	case 2:
		goto dZ
	case 3:
		goto d0
	case 4:
		goto d1
	case 5:
		goto d2
	case 6:
		goto d3
	case 7:
		goto d4
	case 8, 9, 13, 15:
		goto d5
	case 10:
		goto d6
	case 11:
		goto d7
	case 12:
		goto d8
	case 14:
		goto d9
	case 16:
		goto ea
	case 17:
		goto eb
	default:
		cI = 8710982
	}
ec:
	i = cI
h:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cD
	Fn11880(m, 8680899, b+352)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto e
a6:
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(d+18))))
	if hD^26991|(hE^100) == 0 {
		goto k
	}
	goto c
a7:
	hC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if hC != 846491241 {
		goto c1
	}
	goto k
t:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch gX - 1 {
	case 0:
		goto aC
	case 1:
		goto ed
	case 2:
		goto dg
	case 3:
		goto ee
	default:
		goto A
	case 5:
		goto ef
	}
a2:
	b9 = 16
	aj = 0
	if u == aj {
		an = aj
		goto aD
	}
	ak = d + b9
	al = ai + b9
	ca = u
eg:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cb == cc {
		goto eh
	}
	an = cb - cc
aD:
	if an == 0 {
		goto t
	}
	goto a3
eh:
	am = 1
	cd = ca - am
	if cd != 0 {
		ak = ak + am
		al = al + am
		ca = cd
		goto eg
	}
	an = aj
	goto aD
a4:
	ce = 16
	ap = 0
	if u == ap {
		at = ap
		goto aE
	}
	aq = d + ce
	ar = ao + ce
	cf = u
ei:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cg == ch {
		goto ej
	}
	at = cg - ch
aE:
	if at == 0 {
		goto t
	}
	goto a5
ej:
	as = 1
	ci = cf - as
	if ci != 0 {
		aq = aq + as
		ar = ar + as
		cf = ci
		goto ei
	}
	at = ap
	goto aE
bb:
	nM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if nM == 8389759070233521523 {
		goto k
	}
	nN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if nN != 7809653462537629289 {
		goto c
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch gW - 1 {
	case 0:
		goto au
	default:
		goto C
	case 5:
		goto dH
	}
bd:
	nK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nL = *(*int64)(unsafe.Add(a, uint32(d+19)))
	if nK^7881708861846808948|(nL^8823801185014412133) != 0 {
		goto c
	}
	goto o
bg:
	nH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nI = *(*int64)(unsafe.Add(a, uint32(d+24)))
	nJ = *(*int64)(unsafe.Add(a, uint32(d+32)))
	if nH^7881708861846808948|(nI^8367802956849291376)|(nJ^7308901815589105001) != 0 {
		goto c
	}
	goto o
bh:
	nD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nE = *(*int64)(unsafe.Add(a, uint32(d+24)))
	nF = *(*int64)(unsafe.Add(a, uint32(d+32)))
	nG = *(*int64)(unsafe.Add(a, uint32(d+35)))
	if nD^7881708861846808948|(nE^8462097074047361136)|(nF^8800145192477007988|(nG^7308901815589105001)) != 0 {
		goto c
	}
	goto o
bc:
	nx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	au = d + 24
	ny = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	if nx^7310577365311121507|(ny^114) == 0 {
		goto c
	}
	nz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nA = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	if nz^7022926449001523572|(nA^108) == 0 {
		goto D
	}
	nB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nC = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	if nB^7881708861846808948|(nC^112) != 0 {
		goto c
	}
	goto o
a8:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = d + 20
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if gU^1701736301|(gV^121) != 0 {
		goto dq
	}
	Z = 8405283
	goto v
ba:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = d + 19
	gI = *(*int32)(unsafe.Add(a, uint32(w)))
	if gH^1702129257|(gI^1919248229) == 0 {
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(w)))
	if gJ^1701672302|(gK^1667854949) == 0 {
		goto z
	}
	gL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(w)))
	if gL^1668440438|(gM^1918986339) == 0 {
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(w)))
	if gN^1953718881|(gO^1701669236) == 0 {
		goto D
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if gP^1953260914|(gQ^1701669236) == 0 {
		goto D
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(w)))
	if gR^1633902957|(gS^1919181921) != 0 {
		goto c
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch gT - 1 {
	case 0:
		goto an
	default:
		goto B
	case 5:
		goto dp
	}
be:
	nv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nw = *(*int64)(unsafe.Add(a, uint32(d+24)))
	if nv^8079569247685406564|(nw^7957695010997233010) == 0 {
		goto z
	}
	goto c
a9:
	gx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = d + 20
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gx^1768384866|(gy^29806) == 0 {
		goto k
	}
	cj = 8494133
	gz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gz^1634692198|(gA^13428) == 0 {
		Z = cj
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gB^1634692198|(gC^14452) == 0 {
		Z = cj
		goto v
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gD^1751347298|(gE^29281) == 0 {
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gF^1701669236|(gG^31348) != 0 {
		goto c
	}
	goto o
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = Y
	hw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if hw&64 != 0 {
		goto ek
	}
	cn = 262
el:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cn
	hx = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if hx != 4 {
		goto b
	}
	hy = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if hy != 1280070990 {
		goto b
	}
	if o == 0 {
		goto em
	}
en:
	if 7 < uint32(l4) {
		goto b
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if hA != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	Fn8929(m, 0, 8, 9270042, b+128)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto A
ed:
	z = Fn9464(m)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	ht = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+19)) = uint8(ht)
	hu = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(hu)
	hv = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(hv)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = z
	goto j
ee:
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Fn9464(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	X = v + 16
	if hk != 0 {
		goto eo
	}
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(hp)
	hq = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(hq)
	hr = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(hr)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = v
	goto j
ef:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	gY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	switch gY {
	case 0:
		goto aC
	case 1:
		goto ep
	case 2:
		goto eq
	case 3:
		goto er
	case 4:
		goto es
	case 5:
		goto et
	default:
		goto n
	}
r:
	y = Fn9464(m)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+19)) = uint8(hh)
	hi = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(hi)
	hj = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(y)+18)) = uint8(hj)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = y
	goto j
eq:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if he == 28526 {
		goto r
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if hf != 28494 {
		goto n
	}
	goto r
et:
	ha = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cm = p + 20
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ha^1936482662|(hb^101) == 0 {
		goto r
	}
	hc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if hc^1936482630|(hd^101) == 0 {
		goto r
	}
	goto n
s:
	x = Fn9464(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+19)) = uint8(g7)
	g8 = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(g8)
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(x)+18)) = uint8(g9)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = x
	goto j
er:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	cl = p + 18
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if g2^25977|(g3^115) == 0 {
		goto s
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if g4^25945|(g5^115) != 0 {
		goto n
	}
	goto s
es:
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if g0 == 1702195828 {
		goto s
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if g1 == 1702195796 {
		goto s
	}
	goto n
ep:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	switch gZ - 48 {
	case 0, 22, 30, 54, 62:
		goto r
	case 1, 36, 41, 68, 73:
		goto s
	default:
		goto n
	}
eo:
	hm = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(hn)
	ho = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(ho)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = v
	goto j
ek:
	cn = 6
	goto el
em:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if hz == 3 {
		goto df
	}
	goto en
w:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if hR != 6 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+496))
	hS = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if hS != 4 {
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	if hT != 1280070990 {
		goto b
	}
	if o == 0 {
		goto eu
	}
ev:
	if 7 < uint32(l4) {
		goto b
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if hV != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	Fn8929(m, 0, 8, 9270042, b+368)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto az
dN:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ct
	hQ = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if hQ&64 != 0 {
		goto ew
	}
	cu = 262
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cu
	goto w
dO:
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hP
	T = 4
	goto q
dP:
	nR = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nR
	Fn11641(m, b+496)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto w
dQ:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	hG = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if hG == 0 {
		goto ey
	}
	hI = *(*int32)(unsafe.Add(a, _consts[23]))
	hJ = Fn4673(m, co, hI)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if hJ == -1 {
		goto az
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	I = Fn9490(m, H&-8+24)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	cs = I + 16
	if H != 0 {
		goto ez
	}
eA:
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(cs+H))) = uint8(hM)
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = I
	Fn11641(m, b+496)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto w
ey:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cp
	hH = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if hH&64 != 0 {
		goto eB
	}
	cq = 262
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cq
	goto w
eB:
	cq = 6
	goto eC
ez:
	base.MemoryCopy(m, cs, cr+16, H)
	goto eA
ew:
	cu = 6
	goto ex
eu:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if hU == 3 {
		goto de
	}
	goto ev
aB:
	h1 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	az = h1 + 16
	goto aA
dT:
	cA = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if cA != 0 {
		goto eD
	}
	cB = 8676233
eE:
	cD = cB
	goto dU
dR:
	hY = *(*int32)(unsafe.Add(a, _consts[24]))
	hZ = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(hY+hZ<<2)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	ay = cy
	cz = h0
	goto dS
eD:
	cB = cA + 16
	goto eE
ea:
	cI = 8705109
	goto ec
dY:
	i = 8780740
	goto h
dX:
	i = 8800673
	goto h
d5:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	i = 8493992
	goto h
d9:
	i = 8896023
	goto h
d8:
	i = 8891287
	goto h
d2:
	i = 8414685
	goto h
d7:
	i = 8839066
	goto h
d6:
	i = 8839331
	goto h
d4:
	i = 8869551
	goto h
d1:
	i = 8758555
	goto h
d0:
	i = 8494133
	goto h
dZ:
	i = 8459864
	goto h
d3:
	h3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	i = h5 + 16
	goto h
dV:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+16)))
	cG = cF + 8
	cH = h2
	goto dW
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = J
	ik = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ik&64 != 0 {
		goto eF
	}
	cT = 262
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cT
	il = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if il != 4 {
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if im != 1280070990 {
		goto b
	}
	if o == 0 {
		goto eH
	}
eI:
	if 7 < uint32(l4) {
		goto b
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if io != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e
	Fn8929(m, 0, 8, 9270042, b+432)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto aw
av:
	ij = *(*int32)(unsafe.Add(a, uint32(f)+168))
	J = ij
	goto aF
dI:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	switch h8 {
	case 0:
		goto av
	default:
		cP = aA
	case 5:
		goto eJ
	}
eK:
	ic = *(*int32)(unsafe.Add(a, _consts[25]))
	id = Fn4673(m, cP, ic)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if id == -1 {
		goto aw
	}
	cQ = 9273729
	cR = 1
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	ig = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	ih = Fn11788(m, cQ, cR, cS+16, ig, cQ, cR)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	J = ih
	goto aF
eJ:
	cJ = aA + 16
	cK = 9252466
	if cJ == cK {
		goto eL
	}
	aB = cJ
	aC = cK
	cL = 5
eM:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[26]))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[26]))))
	if cM == cN {
		goto eN
	}
	aE = cM - cN
aG:
	if aE == 0 {
		goto dd
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	cP = ib
	goto eK
eL:
	aE = 0
	goto aG
eO:
	aE = 0
	goto aG
eN:
	aD = 1
	cO = cL - aD
	if cO != 0 {
		aB = aB + aD
		aC = aC + aD
		cL = cO
		goto eM
	}
	goto eO
eF:
	cT = 6
	goto eG
eH:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if in == 3 {
		goto dc
	}
	goto eI
ay:
	iu = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	aJ = iu + 16
	goto ax
dL:
	cY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if cY != 0 {
		goto eP
	}
	cZ = 8676233
eQ:
	c1 = cZ
	goto dM
dJ:
	ir = *(*int32)(unsafe.Add(a, _consts[24]))
	is = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(ir+is<<2)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	aI = cW
	cX = it
	goto dK
eP:
	cZ = cY + 16
	goto eQ
dD:
	c6 = 6
	goto dE
dF:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if iI == 3 {
		goto db
	}
	goto dG
as:
	iP = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	aO = iP + 16
	goto ar
dB:
	db = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if db != 0 {
		goto eR
	}
	dc = 8676233
eS:
	de = dc
	goto dC
dz:
	iM = *(*int32)(unsafe.Add(a, _consts[24]))
	iN = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(iM+iN<<2)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	aN = c9
	da = iO
	goto dA
eR:
	dc = db + 16
	goto eS
eT:
	ji = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ji
	Fn8929(m, 0, 8, 9245541, b+480)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	goto ao
l:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if jb != 6 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+496))
	jc = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if jc != 4 {
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	if jd != 1280070990 {
		goto b
	}
	if o == 0 {
		goto eU
	}
eV:
	if 7 < uint32(l4) {
		goto b
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if jf != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e
	Fn8929(m, 0, 8, 9270042, b+464)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto ao
dr:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dq
	ja = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if ja&64 != 0 {
		goto eW
	}
	dr = 262
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dr
	goto l
dt:
	nS = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nS
	Fn11647(m, b+496)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto l
ds:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	do = Fn11648(m, i6)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = do
	i8 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if i8&64 != 0 {
		goto eY
	}
	dp = 262
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dp
	goto l
du:
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if dg == 0 {
		goto e0
	}
	aP = Fn27199(m, l0, df+16, dg, b+488)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if aP == 0 {
		goto eT
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+488))
	L = iX - 1
	r = Fn9490(m, L&-8+24)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aQ = r + 16
	if L != 0 {
		goto e1
	}
e2:
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(L+aQ))) = uint8(iZ)
	Fn28045(m, aP)
	a = m.M
	dj = 9273729
	dk = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dl = Fn11788(m, dj, dk, aQ, i0, dj, dk)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dl
	i2 = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if i2&64 != 0 {
		goto e3
	}
	dm = 262
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dm
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if i3&64 != 0 {
		goto l
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(r)))
	dn = i4 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		goto l
	}
	Fn9443(m, r)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto l
e0:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dh
	iV = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if iV&64 != 0 {
		goto e5
	}
	di = 262
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = di
	goto l
e5:
	di = 6
	goto e6
e1:
	base.MemoryCopy(m, aQ, aP, L)
	goto e2
e3:
	dm = 6
	goto e4
eY:
	dp = 6
	goto eZ
eW:
	dr = 6
	goto eX
e7:
	Fn11805(m, b+496)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto d
eU:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if je == 3 {
		goto e7
	}
	goto eV
aq:
	jo = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	aV = jo + 16
	goto ap
dx:
	dx = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if dx != 0 {
		goto e8
	}
	dy = 8676233
e9:
	dA = dy
	goto dy
dv:
	jl = *(*int32)(unsafe.Add(a, _consts[24]))
	jm = *(*int32)(unsafe.Add(a, uint32(du)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(jl+jm<<2)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	aU = dv
	dw = jn
	goto dw
e8:
	dy = dx + 16
	goto e9
dl:
	dF = 6
	goto dm
dn:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if jC == 3 {
		goto da
	}
	goto do
al:
	jJ = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	a0 = jJ + 16
	goto ak
dj:
	dK = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if dK != 0 {
		goto fa
	}
	dL = 8676233
fb:
	dN = dL
	goto dk
dh:
	jG = *(*int32)(unsafe.Add(a, _consts[24]))
	jH = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(jG+jH<<2)))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	aZ = dI
	dJ = jI
	goto di
fa:
	dL = dK + 16
	goto fb
aj:
	j3 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	a5 = j3 + 16
	goto ai
c8:
	dS = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if dS != 0 {
		goto fc
	}
	dT = 8676233
fd:
	dV = dT
	goto c9
c6:
	j0 = *(*int32)(unsafe.Add(a, _consts[24]))
	j1 = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(j0+j1<<2)))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	a4 = dQ
	dR = j2
	goto c7
fc:
	dT = dS + 16
	goto fd
ah:
	ka = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	ba = ka + 16
	goto ag
c4:
	d0 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if d0 != 0 {
		goto fe
	}
	d1 = 8676233
ff:
	d3 = d1
	goto c5
c2:
	j7 = *(*int32)(unsafe.Add(a, _consts[24]))
	j8 = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(j7+j8<<2)))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	a9 = dY
	dZ = j9
	goto c3
fe:
	d1 = d0 + 16
	goto ff
cZ:
	kl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kl != 1952804457 {
		goto c
	}
	goto c0
aH:
	if eb != 4 {
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ea)+16))
	if kz != 1280070990 {
		goto b
	}
	if o == 0 {
		goto fg
	}
fh:
	if 7 < uint32(l4) {
		goto b
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if kB != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	Fn8929(m, 0, 8, 9270042, b+160)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto ad
aI:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	ky = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	ea = d9
	eb = ky
	goto aH
ac:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = d7
	kx = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	if kx&64 != 0 {
		goto fi
	}
	d8 = 262
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = d8
	goto aI
cS:
	nT = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nT
	Fn11641(m, b+496)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if kw == 6 {
		goto aI
	}
	goto b
cR:
	ku = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ku
	T = 4
	goto q
cT:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ko = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if ko == 0 {
		goto ac
	}
	kp = *(*int32)(unsafe.Add(a, _consts[27]))
	kq = Fn4673(m, d4, kp)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if kq == -1 {
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	D = Fn9490(m, C&-8+24)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	d6 = D + 16
	if C != 0 {
		goto fk
	}
fl:
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(C+d6))) = uint8(kt)
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = D
	ea = D
	eb = C
	goto aH
fk:
	base.MemoryCopy(m, d6, d5+16, C)
	goto fl
fi:
	d8 = 6
	goto fj
fg:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if kA == 3 {
		goto bN
	}
	goto fh
af:
	kH = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	bf = kH + 16
	goto ae
cW:
	eg = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if eg != 0 {
		goto fm
	}
	eh = 8676233
fn:
	ej = eh
	goto cX
cU:
	kE = *(*int32)(unsafe.Add(a, _consts[24]))
	kF = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(kE+kF<<2)))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	be = ee
	ef = kG
	goto cV
fm:
	eh = eg + 16
	goto fn
cO:
	kO = *(*int32)(unsafe.Add(a, _consts[28]))
	kP = Fn4673(m, el, kO)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if kP == -1 {
		goto y
	}
	em = 9273729
	en = 1
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	kR = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	kS = Fn11788(m, em, en, eo+16, kR, em, en)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	O = kS
	goto aa
cP:
	base.MemoryCopy(m, eq, ep, E)
	goto cQ
cJ:
	er = 6
	goto cK
cH:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if k1 == 3 {
		goto bM
	}
	goto cI
Y:
	k8 = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	bk = k8 + 16
	goto X
cF:
	ey = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if ey != 0 {
		goto fo
	}
	ez = 8676233
fp:
	eB = ez
	goto cG
cD:
	k5 = *(*int32)(unsafe.Add(a, _consts[24]))
	k6 = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(k5+k6<<2)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	bj = ew
	ex = k7
	goto cE
fo:
	ez = ey + 16
	goto fp
fq:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if lD&64 != 0 {
		goto u
	}
	lE = *(*int32)(unsafe.Add(a, uint32(n)))
	eU = lE - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eU
	if eU != 0 {
		goto u
	}
	Fn9443(m, n)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto u
m:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if lx != 6 {
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+496))
	ly = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	if ly != 4 {
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(eT)+16))
	if lz != 1280070990 {
		goto b
	}
	if o == 0 {
		goto fr
	}
fs:
	if 7 < uint32(l4) {
		goto b
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if lB != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	Fn8929(m, 0, 8, 9270042, b+80)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto u
bi:
	lv = *(*int32)(unsafe.Add(a, _consts[12]))
	eR = *(*int32)(unsafe.Add(a, uint32(lv)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eR
	lw = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if lw&64 != 0 {
		goto ft
	}
	eS = 262
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eS
	goto m
bk:
	nV = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nV
	Fn11647(m, b+496)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	goto m
bj:
	lr = *(*int32)(unsafe.Add(a, uint32(c)))
	eP = Fn11648(m, lr)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eP
	lt = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if lt&64 != 0 {
		goto fv
	}
	eQ = 262
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eQ
	goto m
bl:
	lc = *(*int32)(unsafe.Add(a, uint32(c)))
	eC = *(*int32)(unsafe.Add(a, uint32(lc)+12))
	if eC == 0 {
		goto fx
	}
	eF = eC << 1
	n = Fn9490(m, eF&-8+24)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	eG = 16
	eH = n + eG
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	lj = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	eJ = Fn27194(m, l0, eH, eI+eG, lj, b+492)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eJ
	ll = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ll != 0 {
		goto fq
	}
	eK = 9273729
	eL = 1
	eM = Fn11788(m, eK, eL, eH, eJ, eK, eL)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eM
	ln = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	if ln&64 != 0 {
		goto fy
	}
	eN = 262
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eN
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if lo&64 != 0 {
		goto m
	}
	lp = *(*int32)(unsafe.Add(a, uint32(n)))
	eO = lp - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eO
	if eO != 0 {
		goto m
	}
	Fn9443(m, n)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	goto m
fx:
	if l4&4 != 0 {
		goto fA
	}
	P = Fn9464(m)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+18)) = uint8(lg)
	lh = 10023
	*(*uint16)(unsafe.Add(a, uint32(P)+16)) = uint16(lh)
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(P))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = P
	goto j
fA:
	ld = *(*int32)(unsafe.Add(a, _consts[12]))
	eD = *(*int32)(unsafe.Add(a, uint32(ld)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eD
	le = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if le&64 != 0 {
		goto fB
	}
	eE = 262
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eE
	goto m
fB:
	eE = 6
	goto fC
fy:
	eN = 6
	goto fz
fv:
	eQ = 6
	goto fw
ft:
	eS = 6
	goto fu
fr:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if lA == 3 {
		goto bL
	}
	goto fs
bm:
	lH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lH
	Fn8929(m, 0, 8, 9245607, b+48)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto e
H:
	lN = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	bp = lN + 16
	goto G
bp:
	eZ = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if eZ != 0 {
		goto fD
	}
	e0 = 8676233
fE:
	e2 = e0
	goto bq
bn:
	lK = *(*int32)(unsafe.Add(a, _consts[24]))
	lL = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(lK+lL<<2)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	bo = eX
	eY = lM
	goto bo
fD:
	e0 = eZ + 16
	goto fE
cB:
	lU = *(*int32)(unsafe.Add(a, uint32(c)))
	lV = *(*int32)(unsafe.Add(a, _consts[29]))
	lW = Fn4673(m, lU, lV)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if lW == -1 {
		goto b4
	}
	goto cC
cw:
	e7 = 6
	goto cx
cy:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ma == 3 {
		goto b9
	}
	goto cz
U:
	mh = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	bu = mh + 16
	goto T
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if fc != 0 {
		goto fF
	}
	fd = 8676233
fG:
	ff = fd
	goto cd
ca:
	me = *(*int32)(unsafe.Add(a, _consts[24]))
	mf = *(*int32)(unsafe.Add(a, uint32(e9)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(me+mf<<2)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	bt = fa
	fb = mg
	goto cb
fF:
	fd = fc + 16
	goto fG
ct:
	fk = 8705109
	goto cv
ch:
	j = 8780740
	goto g
cg:
	j = 8800673
	goto g
co:
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	j = 8493992
	goto g
cs:
	j = 8896023
	goto g
cr:
	j = 8891287
	goto g
cl:
	j = 8414685
	goto g
cq:
	j = 8839066
	goto g
cp:
	j = 8839331
	goto g
cn:
	j = 8869551
	goto g
ck:
	j = 8758555
	goto g
cj:
	j = 8494133
	goto g
ci:
	j = 8459864
	goto g
cm:
	mj = *(*int32)(unsafe.Add(a, uint32(fi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+16))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	j = ml + 16
	goto g
ce:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+16)))
	fi = fh + 8
	fj = mi
	goto cf
R:
	ms = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	bz = ms + 16
	goto Q
b7:
	fp = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if fp != 0 {
		goto fH
	}
	fq = 8676233
fI:
	fs = fq
	goto b8
b5:
	mp = *(*int32)(unsafe.Add(a, _consts[24]))
	mq = *(*int32)(unsafe.Add(a, uint32(fm)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(mp+mq<<2)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	by = fn
	fo = mr
	goto b6
fH:
	fq = fp + 16
	goto fI
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = R
	mE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if mE&64 != 0 {
		goto fJ
	}
	fx = 262
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fx
	mF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if mF != 4 {
		goto b
	}
	mG = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if mG != 1280070990 {
		goto b
	}
	if o == 0 {
		goto fL
	}
fM:
	if 7 < uint32(l4) {
		goto b
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if mI != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	Fn8929(m, 0, 8, 9270042, b+224)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto N
M:
	mD = *(*int32)(unsafe.Add(a, uint32(f)+168))
	R = mD
	goto aJ
bZ:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	mw = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	if mw == 0 {
		goto M
	}
	mx = *(*int32)(unsafe.Add(a, _consts[30]))
	my = Fn4673(m, ft, mx)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my == -1 {
		goto N
	}
	fu = 9273729
	fv = 1
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	mA = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	mB = Fn11788(m, fu, fv, fw+16, mA, fu, fv)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	R = mB
	goto aJ
fJ:
	fx = 6
	goto fK
fL:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if mH == 3 {
		goto bR
	}
	goto fM
P:
	mO = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	bE = mO + 16
	goto O
b2:
	fC = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if fC != 0 {
		goto fN
	}
	fD = 8676233
fO:
	fF = fD
	goto b3
b0:
	mL = *(*int32)(unsafe.Add(a, _consts[24]))
	mM = *(*int32)(unsafe.Add(a, uint32(fz)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(mL+mM<<2)))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	bD = fA
	fB = mN
	goto b1
fN:
	fD = fC + 16
	goto fO
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = S
	m0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if m0&64 != 0 {
		goto fP
	}
	fK = 262
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fK
	m1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if m1 != 4 {
		goto b
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if m2 != 1280070990 {
		goto b
	}
	if o == 0 {
		goto fR
	}
fS:
	if 7 < uint32(l4) {
		goto b
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if m4 != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	Fn8929(m, 0, 8, 9270042, b+256)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto J
I:
	mZ = *(*int32)(unsafe.Add(a, uint32(f)+168))
	S = mZ
	goto aK
bT:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	mS = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	if mS == 0 {
		goto I
	}
	mT = *(*int32)(unsafe.Add(a, _consts[31]))
	mU = Fn4673(m, fG, mT)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if mU == -1 {
		goto J
	}
	fH = 9273729
	fI = 1
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	mW = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	mX = Fn11788(m, fH, fI, fJ+16, mW, fH, fI)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	S = mX
	goto aK
fP:
	fK = 6
	goto fQ
fR:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if m3 == 3 {
		goto bK
	}
	goto fS
L:
	na = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	bJ = na + 16
	goto K
bW:
	fP = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if fP != 0 {
		goto fT
	}
	fQ = 8676233
fU:
	fS = fQ
	goto bX
bU:
	m7 = *(*int32)(unsafe.Add(a, _consts[24]))
	m8 = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(m7+m8<<2)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	bI = fN
	fO = m9
	goto bV
fT:
	fQ = fP + 16
	goto fU
p:
	ab = Fn27198(m, l0, U, bK)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if ab == 0 {
		goto fV
	}
	no = Fn28022(m, ab)
	a = m.M
	Fn9584(m, l3, ab, no, b+496)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	Fn28045(m, ab)
	a = m.M
	goto d
bP:
	bM = aa + 1
	if bM == bL {
		goto p
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(U+bM))))
	if ni != 34 {
		goto p
	}
	fT = bM
	goto bQ
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Fn8929(m, 0, 8, 8928437, b - -64)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn9420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, gK, b, C, gL, cg, ch, au, gM, q, gN, U, gO, ci, aY, av int32
	var V, cj, aZ, ck, cl, a0, D, gP, cm, a1, cn, a2, aw, W, co, a3 int32
	var cp, cq, a4, E, gQ, cr, a5, gR, gS, gT, gU, a6, cs, gV, r, ct int32
	var gW, cu, u, gX, cv, cw, gY, gZ, g0, cx, g1, g2, cy, g3, g4, cz int32
	var g5, g6, g7, cA, cB, g8, cC, g9, ax, ha, a7, a8, cD, hb, X, hc int32
	var F, hd, Y, he, a9, ay, hf, hg, cE, Z, g, j, h, cF, cG, hh int32
	var aa, cH, hi, cI, cJ, cK, ba, ab, cL, bb, cM, cN, bc, G, hj, cO int32
	var f, cP, hk, hl, hm, hn, ho, hp, hq, bd, hr, hs, ht, hu, ac, cQ int32
	var be, cR, cS, bf, v, hv, k, hw, hx, hy, hz, cT, hA, hB, hC, cU int32
	var hD, l, n, cV, cW, hE, cX, hF, cY, hG, bg, az, hH, hI, cZ, ad int32
	var c0, c1, aA, hJ, bh, c2, hK, bi, ae, hL, bj, hM, hN, bk, hO, c3 int32
	var bl, c4, c5, c6, aB, c7, hP, hQ, c8, bm, c9, aC, hR, da, hS, hT int32
	var db, hU, bn, dc, hV, hW, dd, aD, de, hX, bo, hY, H, df, dg, hZ int32
	var af, h0, aE, h1, dh, bp, aF, ag, di, bq, dj, dk, br, I, h2, dl int32
	var p, dm, ah, i, h3, h4, dn, h5, h6, aG, do, dp, aH, dq, h7, dr int32
	var h8, bs, ds, dt, h9, du, bt, ia, ib, bu, ic, id, dv, aI, ie, ai int32
	var dw, dx, ig, ih, dy, dz, dA, ii, ij, dB, dC, ik, dD, aJ, bv, dE int32
	var il, dF, aK, im, in, bw, io, ip, iq, bx, dG, by, ir, is, it, dH int32
	var bz, dI, dJ, bA, iu, dK, bB, iv, iw, ix, iy, J, dL, dM, dN, bC int32
	var dO, iz, iA, dP, iB, dQ, dR, aj, dS, aL, dT, iC, iD, iE, iF, iG int32
	var dU, iH, dV, dW, ak, dX, aM, dY, iI, iJ, iK, iL, iM, dZ, iN, d0 int32
	var d1, al, d2, aN, d3, iO, iP, iQ, iR, iS, d4, iT, d5, d6, am, iU int32
	var bD, iV, iW, d7, d8, aO, aP, an, iX, bE, iY, d9, iZ, i0, ea, eb int32
	var ec, ed, ee, bF, i1, ef, c, i2, s, i3, eg, bG, eh, bH, i4, d int32
	var i5, i6, aQ, ei, ej, i7, i8, i9, ek, ja, ao, bI, jb, w, K, jc int32
	var jd, bJ, el, bK, em, en, eo, ep, bL, eq, er, es, et, eu, ev, ew int32
	var ex, ey, bM, L, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var ap, bN, eL, eM, je, eN, jf, eO, eP, bO, eQ, N, bP, eR, jg, eS int32
	var bQ, eT, jh, eU, bR, eV, O, eW, eX, ji, eY, eZ, e0, e1, jj, x int32
	var e2, e3, e4, jk, jl, jm, jn, aq, bS, jo, y, P, jp, jq, bT, e5 int32
	var bU, e6, e7, e8, e9, bV, fa, fb, fc, fd, fe, ff, fg, fh, fi, bW int32
	var Q, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, ar, bX, fv int32
	var fw, jr, fx, js, fy, fz, bY, fA, R, bZ, fB, jt, fC, b0, fD, ju int32
	var fE, b1, fF, S, fG, fH, jv, fI, fJ, fK, fL, jw, z, fM, b2, jx int32
	var jy, jz, jA, fN, fO, fP, jB, jC, fQ, fR, fS, jD, t, jE, fT, fU int32
	var jF, jG, jH, fV, jI, jJ, fW, fX, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var fY, fZ, jS, jT, f0, f1, f2, e, jU, f3, f4, jV, jW, jX, f5, jY int32
	var jZ, f6, f7, f8, j0, j1, j2, j3, j4, j5, j6, j7, f9, ga, j8, j9 int32
	var gb, ka, gc, as, gd, ge, gf, gg, aR, T, gh, kb, aS, aT, gi, kc int32
	var kd, ke, b3, gj, b4, gk, kf, gl, gm, gn, aU, kg, b5, gp, kh, at int32
	var gq, ki, o, gr, kj, gs, A, gt, kk, kl, b6, b7, km, gu, b8, gv int32
	var aV, aW, kn, gw, ko, kp, gx, b9, gy, ca, aX, kq, cb, kr, ks, kt int32
	var ku, gz, gA, gB, gC, cc, gD, gE, gF, kv, kw, cd, gG, kx, gH, ky int32
	var kz, ce, gI, kA int32
	var gJ, cf, kB int64
	_, _ = gO, kk
	B = 0
	gK = m.G0
	b = gK - 32
	m.G0 = b
	C = Fn9482(m, 65536)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = C + 65536
	*(*int32)(unsafe.Add(a, uint32(C))) = C + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	ch = 96
	if l1&ch == ch {
		goto J
	}
	Fn9418(m, l0, 7286, b+12)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if l1&2048 == 0 {
		goto e
	}
	Fn9418(m, l0, 7287, b+12)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
e:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if gm != 0 {
		goto K
	}
L:
	gC = *(*int32)(unsafe.Add(a, _consts[32]))
	if 0 < gC {
		goto M
	}
N:
	if l1&64 == 0 {
		goto q
	}
	if l2&131072 == 0 {
		goto q
	}
	Fn9418(m, l0, 7289, 0)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
q:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gH != 0 {
		goto O
	}
r:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ce = kz
P:
	gI = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	Fn9443(m, ce)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if gI != 0 {
		ce = gI
		goto P
	}
	m.G0 = b + 32
	return
a:
	return
Q:
	if by == 0 {
		goto e
	}
	it = *(*int32)(unsafe.Add(a, _consts[33]))
	dH = 0
	bz = dH
	dI = dH
	dJ = by
	bA = it
R:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(iu+bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(dK+bA<<2+132)))
	if bB != 0 {
		goto S
	}
	J = dJ
	dL = bA
T:
	dM = dI + 1
	if uint32(dM) < uint32(J) {
		bz = bz + 4
		dI = dM
		dJ = J
		bA = dL
		goto R
	}
	if l2&64 == 0 {
		aj = J
		goto s
	}
	if J == 0 {
		aj = J
		goto s
	}
	dN = 0
	bC = dN
	dO = dN
U:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+bC)))
	dP = 0
	Fn9375(m, iA, dP, 9167706, dP)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	dQ = dO + 1
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dQ) < uint32(dR) {
		bC = bC + 4
		dO = dQ
		goto U
	}
	aj = dR
s:
	if l1&256 == 0 {
		ak = aj
		goto t
	}
	if aj == 0 {
		ak = aj
		goto t
	}
	dS = 0
	aL = dS
	dT = dS
V:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+aL)))
	Fn9336(m, iD, b+12)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if l2&256 != 0 {
		goto W
	}
X:
	dV = dT + 1
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dV) < uint32(dW) {
		aL = aL + 4
		dT = dV
		goto V
	}
	ak = dW
t:
	if l1&1024 == 0 {
		al = ak
		goto u
	}
	if ak == 0 {
		al = ak
		goto u
	}
	dX = 0
	aM = dX
	dY = dX
Y:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+aM)))
	Fn9322(m, iJ, b+12)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if l2&1024 != 0 {
		goto Z
	}
aa:
	d0 = dY + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d0) < uint32(d1) {
		aM = aM + 4
		dY = d0
		goto Y
	}
	al = d1
u:
	if l1&4096 == 0 {
		am = al
		goto v
	}
	if al == 0 {
		am = al
		goto v
	}
	d2 = 0
	aN = d2
	d3 = d2
ab:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(iO+aN)))
	Fn9324(m, iP)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if l2&4096 != 0 {
		goto ac
	}
ad:
	d5 = d3 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d5) < uint32(d6) {
		aN = aN + 4
		d3 = d5
		goto ab
	}
	am = d6
v:
	if l1&2048 != 0 {
		goto ae
	}
	if am == 0 {
		goto e
	}
af:
	bF = B
ag:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = 2
	c = *(*int32)(unsafe.Add(a, uint32(i1+bF<<(uint(ef)%32))))
	i2 = *(*int32)(unsafe.Add(a, _consts[33]))
	s = *(*int32)(unsafe.Add(a, uint32(c+i2<<(uint(ef)%32)+132)))
	if s == 0 {
		goto w
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if i3 == 0 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eg != 0 {
		goto ah
	}
ai:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jS | 33554432
	jT = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if jT == 0 {
		goto x
	}
	gb = 7288
aj:
	Fn11627(m, c, gb)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
x:
	gc = bF + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(gc) < uint32(as) {
		bF = gc
		goto ag
	}
	if as == 0 {
		goto e
	}
	gd = as & 3
	ge = *(*int32)(unsafe.Add(a, _consts[33]))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gg = 0
	if 4 <= uint32(as) {
		goto ak
	}
	gj = gg
al:
	b4 = gf + gj<<2
	gk = gd
am:
	kf = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(kf+ge<<2+132))) = 0
	gl = gk - 1
	if gl != 0 {
		b4 = b4 + 4
		gk = gl
		goto am
	}
	goto e
J:
	au = b + 12
	gM = m.G0
	q = gM - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn9418(m, l0, 7280, b)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	gO = base.B2i32(uint32(U) < 1073741824)
	if uint32(U) < 1073741824 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	Fn11874(m, 1, 9229884, q)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	gU = *(*int32)(unsafe.Add(a, uint32(b)))
	if gU != 0 {
		goto ap
	}
aq:
	ax = b + 12
	ha = *(*int32)(unsafe.Add(a, uint32(b)))
	if ha != 0 {
		goto ar
	}
as:
	cY = m.G0
	hG = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = hG + 31
	az = int32(uint32(bg)>>3) & 536870908
	if 262176 <= uint32(bg) {
		goto at
	}
	cZ = cY - (az+15)&1073741808
	m.G0 = cZ
	ad = cZ
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c0 != 0 {
		goto av
	}
aw:
	if 262175 < uint32(bg) {
		goto ax
	}
ay:
	m.G0 = cY
	hW = *(*int32)(unsafe.Add(a, uint32(b)))
	if hW == 0 {
		goto e
	}
	dd = 0
	aD = dd
	de = dd
az:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(hX+aD)))
	hY = *(*int32)(unsafe.Add(a, _consts[33]))
	H = *(*int32)(unsafe.Add(a, uint32(bo+hY<<2+132)))
	if H == 0 {
		goto y
	}
	df = b + 12
	dg = 0
	hZ = m.G0
	af = hZ - 16
	m.G0 = af
	h0 = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if h0 == dg {
		bt = dg
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	h1 = base.B2i32(uint32(aE) < 1073741824)
	if h1 == 0 {
		goto aA
	}
	if uint32(aE) < 1073741824 {
		goto aB
	}
	dh = 1073741824
aC:
	bp = dh << 2
	aF = (bp + 4) & -8
	ag = *(*int32)(unsafe.Add(a, uint32(df)))
	di = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(aF) <= uint32(di-bq) {
		goto aD
	}
	dj = aF + 16
	dk = di - ag
	if uint32(dk) < uint32(dj) {
		goto aE
	}
	br = dk
aF:
	I = Fn9490(m, br)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(df))) = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = br + I
	dl = I + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = dl + aF
	p = dl
aG:
	if bp != 0 {
		goto aH
	}
aI:
	dm = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if dm == 0 {
		bt = p
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	i = dm
aJ:
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h4 = base.I32_div_s(h3-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h4))) = i
	dn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dn != 0 {
		goto aK
	}
aL:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if h6 != 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if aG == 0 {
		goto k
	}
	do = 0
	if aG != 1 {
		goto aM
	}
	ds = do
aN:
	dt = *(*int32)(unsafe.Add(a, uint32(i+36+ds<<2)))
	if dt == 0 {
		goto k
	}
	h9 = base.I32_div_s(dt-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h9))) = i
k:
	du = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if du != 0 {
		i = du
		goto aJ
	}
	bt = p
z:
	m.G0 = af + 16
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = bt
	ib = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(ib+aD)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+5)))
	if ic&32 == 0 {
		goto y
	}
	id = m.G0
	dv = 16
	aI = id - dv
	m.G0 = aI
	ie = *(*int32)(unsafe.Add(a, uint32(bu)+28))
	kB = *(*int64)(unsafe.Add(a, uint32(ie-dv)))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = kB
	ai = H + 68
	dw = H + 88
	dx = Fn9383(m, l0, aI+8, dw)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if ih&16781312 == 4096 {
		goto aO
	}
	dz = 2
	dA = dx
aP:
	*(*int32)(unsafe.Add(a, uint32(ai))) = dA
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	ij = ii&252 | dz
	*(*uint8)(unsafe.Add(a, uint32(ai)+4)) = uint8(ij)
	m.G0 = aI + 16
y:
	dB = de + 1
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dB) < uint32(dC) {
		aD = aD + 4
		de = dB
		goto az
	}
	if dC == 0 {
		goto e
	}
	ik = *(*int32)(unsafe.Add(a, _consts[33]))
	dD = 0
	aJ = dD
	bv = ik
	dE = dD
aQ:
	il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(il+aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(dF+bv<<2+132)))
	if aK == 0 {
		bx = bv
		goto A
	}
	im = Fn9326(m, dF, b+12, aK+8)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	if im == 0 {
		goto aR
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ip+aJ)))
	*(*int32)(unsafe.Add(a, uint32(iq+bw<<2+132))) = 0
	bx = bw
A:
	dG = dE + 1
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dG) < uint32(by) {
		aJ = aJ + 4
		bv = bx
		dE = dG
		goto aQ
	}
	goto Q
aS:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 92
	Fn11874(m, 1, 9229884, q+16)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if uint32(U) < 1073741824 {
		goto aT
	}
	ci = 1073741824
aU:
	aY = ci << 2
	av = (aY + 4) & -8
	V = *(*int32)(unsafe.Add(a, uint32(au)))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(av) <= uint32(cj-aZ) {
		goto aV
	}
	ck = av + 16
	cl = cj - V
	if uint32(cl) < uint32(ck) {
		goto aW
	}
	a0 = cl
aX:
	D = Fn9490(m, a0)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(au))) = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a0 + D
	cm = D + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = cm + av
	a1 = cm
aY:
	if aY != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	gJ = base.I64_extend_i32_u(cn) * 92
	if base.I32_wrap_i64(int64(uint64(gJ)>>32)) != 0 {
		goto aS
	}
	a2 = base.I32_wrap_i64(gJ)
	aw = (a2 + 4) & -8
	W = *(*int32)(unsafe.Add(a, uint32(au)))
	co = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(aw) <= uint32(co-a3) {
		goto a1
	}
	cp = aw + 16
	cq = co - W
	if uint32(cq) < uint32(cp) {
		goto a2
	}
	a4 = cq
a3:
	E = Fn9490(m, a4)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(au))) = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a4 + E
	cr = E + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = cr + aw
	a5 = cr
a4:
	if a2 != 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9418(m, l0, 7281, b)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m.G0 = q + 32
	goto ao
aT:
	ci = U
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ + av
	a1 = aZ
	goto aY
aW:
	a0 = ck
	goto aX
aZ:
	base.MemoryFill(m, a1, int32(0), aY)
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + aw
	a5 = a3
	goto a4
a2:
	a4 = cp
	goto a3
a5:
	base.MemoryFill(m, a5, int32(0), a2)
	goto a6
ap:
	a6 = B
a7:
	cs = a6 << 2
	gV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(cs+gV)))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if ct == 0 {
		goto a8
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+68))
	u = cu
a9:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(u+25))))
	if gX == 1 {
		goto ba
	}
bb:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+26))))
	if g0 == 1 {
		goto bc
	}
bd:
	cy = u + 27
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	g4 = g3 & 15
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(g4)
	cz = u + 28
	if uint32(cz) < uint32(cu+ct*28) {
		u = cz
		goto a9
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+cs)))
	cA = g5
	cB = g7
be:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cA & -33554433
	Fn9421(m, cB, b+12)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	cC = a6 + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(cC) < uint32(g9) {
		a6 = cC
		goto a7
	}
	goto aq
a8:
	gW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = gW
	cB = r
	goto be
ba:
	cv = 4
	cw = u + cv
	gY = *(*int32)(unsafe.Add(a, uint32(cw)))
	gZ = *(*int32)(unsafe.Add(a, uint32(r)+124))
	*(*int32)(unsafe.Add(a, uint32(cw))) = (gY - gZ) >> (uint(cv) % 32)
	goto bb
bc:
	cx = u + 8
	g1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+124))
	*(*int32)(unsafe.Add(a, uint32(cx))) = (g1 - g2) >> 4
	goto bd
ar:
	a7 = B
	a8 = B
	cD = B
bf:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(hb+a7)))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = hc + a8
	hd = m.G0
	Y = hd - 16
	m.G0 = Y
	he = *(*int32)(unsafe.Add(a, uint32(X)+68))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+64))
	ay = a9 << 2
	if 32769 <= uint32(ay) {
		goto bg
	}
	cE = Y - (ay+15)&-16
	m.G0 = cE
	Z = cE
bh:
	if a9 == 0 {
		goto B
	}
	g = 0
	j = he
	h = 0
	cF = a9 * 28
bi:
	cG = j + 24
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	switch hh - 50 {
	case 0, 15, 16, 17, 56, 66, 67, 70, 135, 163:
		goto bj
	default:
		l = g
		n = h
	case 9, 18, 19, 68, 78:
		goto bk
	case 10, 79, 80, 81, 152, 162:
		goto bl
	case 11, 62, 63, 159:
		goto bm
	case 69, 115:
		goto bn
	case 154, 155, 156, 157:
		goto bo
	}
b:
	cV = 28
	cW = cF - cV
	if cW != 0 {
		g = l
		j = j + cV
		h = n
		cF = cW
		goto bi
	}
	if uint32(ay) < 32769 {
		goto B
	}
	Fn9443(m, Z)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
B:
	m.G0 = Y + 16
	cX = cD + 1
	hF = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(cX) < uint32(hF) {
		a7 = a7 + 4
		a8 = a8 + 92
		cD = cX
		goto bf
	}
	goto as
bg:
	hf = Fn9490(m, ay)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	Z = hf
	goto bh
bn:
	if g == 0 {
		goto bp
	}
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(hD)
	l = g
	n = h
	goto b
bj:
	if g == 0 {
		goto bq
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(j+26))))
	if hB == 1 {
		goto br
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(g+(cU-base.B2i32(cU != 0))<<2)+36)) = j
	l = g
	n = h
	goto b
bl:
	hz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = hz | 2
	if g != 0 {
		goto bs
	}
bt:
	cT = h - 1
	hA = *(*int32)(unsafe.Add(a, uint32(Z+cT<<2)))
	l = hA
	n = cT
	goto b
bo:
	hs = *(*int32)(unsafe.Add(a, _consts[24]))
	ht = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hu = *(*int32)(unsafe.Add(a, uint32(hs+ht<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 40 <= uint32(cQ-be) {
		goto bu
	}
	cR = 56
	cS = cQ - ac
	if uint32(cS) <= uint32(cR) {
		goto bv
	}
	bf = cS
bw:
	v = Fn9490(m, bf)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ax))) = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = v + bf
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 56
	k = v + 16
bx:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cf
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hu
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(hw)
	hx = *(*int32)(unsafe.Add(a, uint32(F)+60))
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = hx
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = hy - 204
	l = g
	n = h
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(Z+h<<2))) = g
	l = 0
	n = h + 1
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(Z+h<<2))) = g
	aa = Fn9417(m, l0, X, j, Y+15)
	a = m.M
	if aa == 0 {
		goto by
	}
	cH = j + 16
	hi = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = hi << 2
	cJ = cI + 36
	cK = cI & -8
	ba = cK + 40
	ab = *(*int32)(unsafe.Add(a, uint32(ax)))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ba) <= uint32(cL-bb) {
		goto bz
	}
	cM = cK + 56
	cN = cL - ab
	if uint32(cN) < uint32(cM) {
		goto bA
	}
	bc = cN
bB:
	G = Fn9490(m, bc)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ax))) = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bc + G
	cO = G + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = cO + ba
	f = cO
bC:
	if cJ != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(cP)
	hk = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(F)+60))
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = hl
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+15)))
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if hn == 1 {
		goto m
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aa)+104))
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ho != hp {
		goto m
	}
	hq = *(*int32)(unsafe.Add(a, _consts[33]))
	bd = *(*int32)(unsafe.Add(a, uint32(aa+hq<<2+132)))
	if bd == 0 {
		goto m
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hr
	*(*int32)(unsafe.Add(a, uint32(bd)+56)) = f
	l = f
	n = h + 1
	goto b
by:
	l = 0
	n = h + 1
	goto b
bz:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + ba
	f = bb
	goto bC
bA:
	bc = cM
	goto bB
bD:
	base.MemoryFill(m, f, int32(0), cJ)
	goto bE
m:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	l = f
	n = h + 1
	goto b
bu:
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 40
	k = be
	goto bx
bv:
	bf = cR
	goto bw
bs:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	goto bt
bq:
	l = 0
	n = h
	goto b
br:
	hC = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+26)) = uint8(hC)
	l = g
	n = h
	goto b
bp:
	l = 0
	n = h
	goto b
at:
	hH = Fn9490(m, az)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	ad = hH
	goto au
av:
	c1 = c0
	aA = 0
bF:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = hJ + aA*92
	c2 = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if c2 != 0 {
		goto bG
	}
	bn = c1
bH:
	dc = aA + 1
	if uint32(dc) < uint32(bn) {
		c1 = bn
		aA = dc
		goto bF
	}
	goto aw
bG:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(hK+aA<<2)))
	ae = c2
bI:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+27)))
	if hL != 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bi == bj {
		goto bJ
	}
	if az != 0 {
		goto bK
	}
bL:
	hM = m.G0
	m.G0 = hM - 32
	hN = m.G0
	if hN < 0 {
		goto bM
	}
	if bi == bj {
		aC = 1
		goto n
	}
	bk = 0
	hO = *(*int32)(unsafe.Add(a, _consts[33]))
	c3 = *(*int32)(unsafe.Add(a, uint32(bj+hO<<2+132)))
	bl = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = ad + int32(uint32(bl)>>3)&536870908
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if int32(uint32(c5)>>(uint(bl)%32))&1 != 0 {
		aC = bk
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = int32(int64(int32(1)<<(uint(bl)%32)) | int64(c5))
	c6 = *(*int32)(unsafe.Add(a, uint32(c3)+56))
	if c6 == 0 {
		aC = bk
		goto n
	}
	aB = c6
	c7 = bk
bN:
	hP = *(*int32)(unsafe.Add(a, uint32(aB)))
	hQ = Fn9362(m, bi, hP, ad)
	a = m.M
	if hQ != 0 {
		goto bO
	}
	bm = c7
bP:
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if c9 != 0 {
		aB = c9
		c7 = bm
		goto bN
	}
	aC = bm
n:
	hR = m.G0
	m.G0 = hR + 32
	if aC == 0 {
		goto C
	}
	da = 640
bQ:
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+24)) = uint8(hS)
	hT = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = hT | da
C:
	db = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if db != 0 {
		ae = db
		goto bI
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = hU
	goto bH
bJ:
	da = 384
	goto bQ
bK:
	base.MemoryFill(m, ad, int32(0), az)
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+24)) = uint8(c8)
	bm = c8
	goto bP
ax:
	Fn9443(m, ad)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(af))) = aE
	Fn11874(m, 1, 9229884, af)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dh = aE
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + aF
	p = bq
	goto aG
aE:
	br = dj
	goto aF
aH:
	base.MemoryFill(m, p, int32(0), bp)
	goto aI
aK:
	h5 = base.I32_div_s(dn-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h5))) = i
	goto aL
aM:
	dp = do
	aH = i + 40
bR:
	dq = *(*int32)(unsafe.Add(a, uint32(aH-4)))
	if dq != 0 {
		goto bS
	}
bT:
	dr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dr != 0 {
		goto bU
	}
bV:
	bs = dp + 2
	if aG&-2 != bs {
		dp = bs
		aH = aH + 8
		goto bR
	}
	if aG&1 == 0 {
		goto k
	}
	ds = bs
	goto aN
bS:
	h7 = base.I32_div_s(dq-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h7))) = i
	goto bT
bU:
	h8 = base.I32_div_s(dr-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h8))) = i
	goto bV
aO:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy
	dz = dy
	dA = dx | 1024
	goto aP
aR:
	io = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = io
	bx = bw
	goto A
S:
	iv = *(*int32)(unsafe.Add(a, uint32(bB)+64))
	Fn9327(m, dK, b+12, bB+8, iv)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, _consts[33]))
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	J = iy
	dL = ix
	goto T
W:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(iF+aL)))
	dU = 0
	Fn9375(m, iG, dU, 9161164, dU)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto X
Z:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL+aM)))
	dZ = 0
	Fn9375(m, iM, dZ, 9205339, dZ)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto aa
ac:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(iR+aN)))
	d4 = 0
	Fn9375(m, iS, d4, 9188710, d4)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto ad
ae:
	if am == 0 {
		goto e
	}
	iU = *(*int32)(unsafe.Add(a, _consts[33]))
	bD = B
bW:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(iV+bD<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(iW+iU<<2+132)))
	if d7 == 0 {
		goto D
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+60))
	if d8 == 0 {
		goto D
	}
	aO = d8
bX:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if an == 0 {
		goto o
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+24)))
	if iX != 61 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(an)+44))
	d9 = bE + iY + 3
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if iZ != 1 {
		goto bY
	}
	ec = d9
bZ:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ec << 4
o:
	ed = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if ed != 0 {
		aO = ed
		goto bX
	}
D:
	ee = bD + 1
	if ee != am {
		bD = ee
		goto bW
	}
	goto af
bY:
	i0 = *(*int32)(unsafe.Add(a, uint32(an)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if uint32(ea) < uint32(bE) {
		goto b0
	}
	eb = bE
b1:
	ec = i0 + d9 - eb
	goto bZ
b0:
	eb = ea
	goto b1
w:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if f0 != 0 {
		goto b2
	}
b3:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j8 | 33554432
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if j9 == 0 {
		goto x
	}
	gb = 0
	goto aj
ah:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eh = bG + eg*28
	bH = 0
b4:
	i4 = *(*int32)(unsafe.Add(a, uint32(s)+44))
	d = bH + bG
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	i6 = base.I32_div_s(d-i5, int32(28))
	aQ = i4 + i6*36
	ei = d + 25
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	switch ej {
	case 0:
		e2 = ej
		goto b5
	case 1:
		goto b6
	default:
	}
	eZ = -486539265
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if e0 == 0 {
		x = eZ
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if e1 < 0 {
		x = eZ
		goto g
	}
	jj = *(*int32)(unsafe.Add(a, uint32(e0+e1*24)))
	x = jj
g:
	e2 = x & 552599551
b5:
	e3 = d + 26
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	switch e4 {
	case 0:
		fM = e4
		goto b7
	case 1:
		goto b8
	default:
	}
	fJ = -486539265
	fK = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if fK == 0 {
		z = fJ
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if fL < 0 {
		z = fJ
		goto h
	}
	jw = *(*int32)(unsafe.Add(a, uint32(fK+fL*24)))
	z = jw
h:
	fM = z & 552599551
b7:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	if uint32((b2-34)&255) <= 3 {
		goto b9
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(d+27))))
	if jC == 0 {
		goto ca
	}
	fQ = 552599551
	fR = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if fR == 0 {
		t = fQ
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if fS < 0 {
		t = fQ
		goto f
	}
	jD = *(*int32)(unsafe.Add(a, uint32(fR+fS*24)))
	t = jD & 552599551
f:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if jE == 1 {
		goto cb
	}
cc:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if jH == 1 {
		goto cd
	}
ce:
	switch b2 - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		goto cf
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto c
	default:
	}
	fW = b2 - 180
	if 16 < uint32(fW) {
		goto c
	}
	if int32(1)<<(uint(fW)%32)&82433 == 0 {
		goto c
	}
cf:
	fX = d + 27
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if jK&2 == 0 {
		goto c
	}
	if uint32(eh) <= uint32(d+28) {
		goto c
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(d+52))))
	switch jL - 43 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
c:
	Fn11179(m, d, e2, fM, t)
	a = m.M
	fZ = bH + 28
	if uint32(bG+fZ) < uint32(eh) {
		bH = fZ
		goto b4
	}
	goto ai
b6:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if i7&2 != 0 {
		goto ci
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ek = 4
	ja = *(*int32)(unsafe.Add(a, uint32(d+ek)))
	ao = i9 + ja<<(uint(ek)%32)
cj:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	switch bI - 7 {
	case 0:
		goto ck
	default:
	case 4:
		x = -521143298
		goto g
	}
	eX = int32(1) << (uint(bI) % 32)
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if ji != 0 {
		x = eX
		goto g
	}
	if bI == 6 {
		goto cl
	}
	eY = eX
cm:
	x = eY
	goto g
ck:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if jb != 0 {
		goto cn
	}
	w = -2147483520
co:
	K = *(*int32)(unsafe.Add(a, uint32(ao)))
	jc = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if jc == 0 {
		goto cp
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if jd&4 != 0 {
		goto cq
	}
	eK = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if eK == 0 {
		O = w
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bN = 24
	eL = eK * bN
	eM = eL - bN
	je = base.I32_div_u_s(eM, bN)
	if je&1 != 0 {
		goto cr
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if eN != 0 {
		goto cs
	}
	eP = w
ct:
	bO = eP
	eQ = ap + 24
cu:
	if uint32(eM) < 24 {
		O = bO
		goto i
	}
	N = eQ
	bP = bO
cv:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(N+8))))
	if eR != 0 {
		goto cw
	}
	bQ = bP
cx:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(N+32))))
	if eT != 0 {
		goto cy
	}
	bR = bQ
cz:
	eV = N + 48
	if eV != ap+eL {
		N = eV
		bP = bR
		goto cv
	}
	O = bR
i:
	eW = O
cA:
	x = eW
	goto g
ci:
	i8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ao = i8
	goto cj
cn:
	w = -1073741696
	goto co
cp:
	eW = w | 536870912
	goto cA
cq:
	bJ = w | 2097152
	el = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if el == 0 {
		O = bJ
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)+16))
	em = 4
	en = el << (uint(em) % 32)
	eo = en - 16
	ep = (int32(uint32(eo)>>(uint(em)%32)) + 1) & 3
	if ep == 0 {
		goto cB
	}
	bL = bK
	eq = ep << 4
	er = bJ
cC:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bL+8))))
	if es != 0 {
		goto cD
	}
	et = 0
cE:
	eu = et | er
	ev = 16
	ew = bL + ev
	ex = eq - ev
	if ex != 0 {
		bL = ew
		eq = ex
		er = eu
		goto cC
	}
	ey = ew
	bM = eu
cF:
	if uint32(eo) < 48 {
		O = bM
		goto i
	}
	L = ey
	ez = bM
cG:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(L+56))))
	if eA != 0 {
		goto cH
	}
	eB = 0
cI:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(L+40))))
	if eC != 0 {
		goto cJ
	}
	eD = 0
cK:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(L+24))))
	if eE != 0 {
		goto cL
	}
	eF = 0
cM:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if eG != 0 {
		goto cN
	}
	eH = 0
cO:
	eI = eB | (eD | (eF | (eH | ez)))
	eJ = L - -64
	if eJ != bK+en {
		L = eJ
		ez = eI
		goto cG
	}
	O = eI
	goto i
cB:
	ey = bK
	bM = bJ
	goto cF
cD:
	et = int32(1024) << (uint(es) % 32)
	goto cE
cH:
	eB = int32(1024) << (uint(eA) % 32)
	goto cI
cJ:
	eD = int32(1024) << (uint(eC) % 32)
	goto cK
cL:
	eF = int32(1024) << (uint(eE) % 32)
	goto cM
cN:
	eH = int32(1024) << (uint(eG) % 32)
	goto cO
cr:
	bO = w
	eQ = ap
	goto cu
cs:
	jf = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if jf != 0 {
		goto cP
	}
	eO = 4194304
cQ:
	eP = int32(int64(int32(1024)<<(uint(eN)%32))|int64(eO)) | w
	goto ct
cP:
	eO = 8388608
	goto cQ
cw:
	jg = *(*int32)(unsafe.Add(a, uint32(N+20)))
	if jg != 0 {
		goto cR
	}
	eS = 4194304
cS:
	bQ = int32(int64(int32(1024)<<(uint(eR)%32))|int64(eS)) | bP
	goto cx
cR:
	eS = 8388608
	goto cS
cy:
	jh = *(*int32)(unsafe.Add(a, uint32(N+44)))
	if jh != 0 {
		goto cT
	}
	eU = 4194304
cU:
	bR = int32(int64(int32(1024)<<(uint(eT)%32))|int64(eU)) | bQ
	goto cz
cT:
	eU = 8388608
	goto cU
cl:
	eY = -2147483584
	goto cm
b8:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if jk&2 != 0 {
		goto cV
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jn = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aq = jm + jn<<4
cW:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	switch bS - 7 {
	case 0:
		goto cX
	default:
	case 4:
		z = -521143298
		goto h
	}
	fH = int32(1) << (uint(bS) % 32)
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if jv != 0 {
		z = fH
		goto h
	}
	if bS == 6 {
		goto cY
	}
	fI = fH
cZ:
	z = fI
	goto h
cX:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if jo != 0 {
		goto c0
	}
	y = -2147483520
c1:
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	jp = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if jp == 0 {
		goto c2
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if jq&4 != 0 {
		goto c3
	}
	fu = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if fu == 0 {
		S = y
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bX = 24
	fv = fu * bX
	fw = fv - bX
	jr = base.I32_div_u_s(fw, bX)
	if jr&1 != 0 {
		goto c4
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if fx != 0 {
		goto c5
	}
	fz = y
c6:
	bY = fz
	fA = ar + 24
c7:
	if uint32(fw) < 24 {
		S = bY
		goto j
	}
	R = fA
	bZ = bY
c8:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if fB != 0 {
		goto c9
	}
	b0 = bZ
da:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(R+32))))
	if fD != 0 {
		goto db
	}
	b1 = b0
dc:
	fF = R + 48
	if fF != ar+fv {
		R = fF
		bZ = b1
		goto c8
	}
	S = b1
j:
	fG = S
dd:
	z = fG
	goto h
cV:
	jl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aq = jl
	goto cW
c0:
	y = -1073741696
	goto c1
c2:
	fG = y | 536870912
	goto dd
c3:
	bT = y | 2097152
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if e5 == 0 {
		S = bT
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)+16))
	e6 = 4
	e7 = e5 << (uint(e6) % 32)
	e8 = e7 - 16
	e9 = (int32(uint32(e8)>>(uint(e6)%32)) + 1) & 3
	if e9 == 0 {
		goto de
	}
	bV = bU
	fa = e9 << 4
	fb = bT
df:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bV+8))))
	if fc != 0 {
		goto dg
	}
	fd = 0
dh:
	fe = fd | fb
	ff = 16
	fg = bV + ff
	fh = fa - ff
	if fh != 0 {
		bV = fg
		fa = fh
		fb = fe
		goto df
	}
	fi = fg
	bW = fe
di:
	if uint32(e8) < 48 {
		S = bW
		goto j
	}
	Q = fi
	fj = bW
dj:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(Q+56))))
	if fk != 0 {
		goto dk
	}
	fl = 0
dl:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(Q+40))))
	if fm != 0 {
		goto dm
	}
	fn = 0
dn:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(Q+24))))
	if fo != 0 {
		goto do
	}
	fp = 0
dp:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if fq != 0 {
		goto dq
	}
	fr = 0
dr:
	fs = fl | (fn | (fp | (fr | fj)))
	ft = Q - -64
	if ft != bU+e7 {
		Q = ft
		fj = fs
		goto dj
	}
	S = fs
	goto j
de:
	fi = bU
	bW = bT
	goto di
dg:
	fd = int32(1024) << (uint(fc) % 32)
	goto dh
dk:
	fl = int32(1024) << (uint(fk) % 32)
	goto dl
dm:
	fn = int32(1024) << (uint(fm) % 32)
	goto dn
do:
	fp = int32(1024) << (uint(fo) % 32)
	goto dp
dq:
	fr = int32(1024) << (uint(fq) % 32)
	goto dr
c4:
	bY = y
	fA = ar
	goto c7
c5:
	js = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if js != 0 {
		goto ds
	}
	fy = 4194304
dt:
	fz = int32(int64(int32(1024)<<(uint(fx)%32))|int64(fy)) | y
	goto c6
ds:
	fy = 8388608
	goto dt
c9:
	jt = *(*int32)(unsafe.Add(a, uint32(R+20)))
	if jt != 0 {
		goto du
	}
	fC = 4194304
dv:
	b0 = int32(int64(int32(1024)<<(uint(fB)%32))|int64(fC)) | bZ
	goto da
du:
	fC = 8388608
	goto dv
db:
	ju = *(*int32)(unsafe.Add(a, uint32(R+44)))
	if ju != 0 {
		goto dw
	}
	fE = 4194304
dx:
	b1 = int32(int64(int32(1024)<<(uint(fD)%32))|int64(fE)) | b0
	goto dc
dw:
	fE = 8388608
	goto dx
cY:
	fI = -2147483584
	goto cZ
b9:
	jx = *(*int32)(unsafe.Add(a, uint32(s)+44))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+68))
	jz = base.I32_div_s(d-jy, int32(28))
	jA = *(*int32)(unsafe.Add(a, uint32(jx+jz*36)+12))
	if jA < 0 {
		goto dy
	}
	fN = 552599551
	fO = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if fO == 0 {
		t = fN
		goto f
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if fP < 0 {
		t = fN
		goto f
	}
	jB = *(*int32)(unsafe.Add(a, uint32(fO+fP*24)))
	t = jB & 552599551
	goto f
dy:
	t = 1022
	goto f
ca:
	t = 0
	goto f
cb:
	fT = 4
	fU = d + fT
	jF = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jG = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = jF + jG<<(uint(fT)%32)
	goto cc
cd:
	fV = d + 8
	jI = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jJ = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = jI + jJ<<4
	goto ce
E:
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(fY)
	goto c
ch:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(d+53))))
	if jP != 2 {
		goto c
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(d+32)))
	jR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if jQ != jR {
		goto c
	}
	fY = 34
	goto E
cg:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(d+53))))
	if jM != 2 {
		goto c
	}
	jN = *(*int32)(unsafe.Add(a, uint32(d+32)))
	jO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if jN != jO {
		goto c
	}
	fY = 18
	goto E
b2:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	f2 = f1 + f0*28
	e = f1
dz:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e+25))))
	if jU == 1 {
		goto dA
	}
dB:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(e+26))))
	if jX == 1 {
		goto dC
	}
dD:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	switch f6 - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		goto dE
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto d
	default:
	}
	f7 = f6 - 180
	if 16 < uint32(f7) {
		goto d
	}
	if int32(1)<<(uint(f7)%32)&82433 == 0 {
		goto d
	}
dE:
	f8 = e + 27
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	if j0&2 == 0 {
		goto d
	}
	if uint32(f2) <= uint32(e+28) {
		goto d
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+52))))
	switch j1 - 43 {
	case 0:
		goto dF
	case 1:
		goto dG
	default:
	}
d:
	Fn11178(m, e)
	a = m.M
	ga = e + 28
	if uint32(ga) < uint32(f2) {
		e = ga
		goto dz
	}
	goto b3
dA:
	f3 = 4
	f4 = e + f3
	jV = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jW = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = jV + jW<<(uint(f3)%32)
	goto dB
dC:
	f5 = e + 8
	jY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jZ = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = jY + jZ<<4
	goto dD
F:
	*(*uint8)(unsafe.Add(a, uint32(f8))) = uint8(f9)
	goto d
dG:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+53))))
	if j5 != 2 {
		goto d
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	j7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if j6 != j7 {
		goto d
	}
	f9 = 34
	goto F
dF:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+53))))
	if j2 != 2 {
		goto d
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	j4 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if j3 != j4 {
		goto d
	}
	f9 = 18
	goto F
ak:
	aR = ge << 2
	T = gf
	gh = gg
dH:
	kb = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = 132
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(kb+aR+aS))) = aT
	gi = 4
	kc = *(*int32)(unsafe.Add(a, uint32(T+gi)))
	*(*int32)(unsafe.Add(a, uint32(kc+aR+aS))) = aT
	kd = *(*int32)(unsafe.Add(a, uint32(T+8)))
	*(*int32)(unsafe.Add(a, uint32(kd+aR+aS))) = aT
	ke = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*int32)(unsafe.Add(a, uint32(ke+aR+aS))) = aT
	b3 = gh + gi
	if as&-4 != b3 {
		T = T + 16
		gh = b3
		goto dH
	}
	if gd == 0 {
		goto e
	}
	gj = b3
	goto al
K:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	aU = gn
dI:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	switch kg {
	case 0, 14:
		goto G
	default:
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	gp = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if gp == 0 {
		goto G
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b5)+60))
	at = kh
	gq = gp * 24
dJ:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	if ki == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	gr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gr == b5 {
		goto l
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if kj != 2 {
		goto l
	}
	gs = gr + 44
	A = *(*int32)(unsafe.Add(a, uint32(at+20)))
	gt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if gt == 0 {
		goto dK
	}
	b6 = gt
dL:
	b7 = *(*int32)(unsafe.Add(a, uint32(gs)+16))
	km = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(b7+(km|b6)<<2)))
	if gu == -1 {
		goto dM
	}
	b8 = gu + b7
	gv = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if gv == A {
		ca = b8
		goto H
	}
	aV = b8
	aW = gv
dN:
	kn = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if kn != b6 {
		goto p
	}
	if aW == 0 {
		goto p
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gw != ko {
		goto p
	}
	kp = Fn28009(m, aW+16, A+16, gw)
	a = m.M
	if kp == 0 {
		ca = aV
		goto H
	}
p:
	gx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if gx == -1 {
		goto dO
	}
	b9 = gx + b7
	gy = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if gy != A {
		aV = b9
		aW = gy
		goto dN
	}
	ca = b9
H:
	aX = ca
I:
	if aX != 0 {
		goto dP
	}
	cb = 0
dQ:
	if cb == o {
		goto l
	}
	kr = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ks = *(*int32)(unsafe.Add(a, uint32(o)+76))
	kt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(o)+48))
	base.MemoryCopy(m, o, cb, int32(156))
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ku
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = kt
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = ks
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = kr
l:
	gz = 24
	gA = gq - gz
	if gA != 0 {
		at = at + gz
		gq = gA
		goto dJ
	}
G:
	gB = aU + 24
	if gB != gn+gm*24 {
		aU = gB
		goto dI
	}
	goto L
dK:
	kk = Fn11774(m, A)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b6 = kl
	goto dL
dM:
	aX = 0
	goto I
dO:
	aX = 0
	goto I
dP:
	kq = *(*int32)(unsafe.Add(a, uint32(aX)))
	cb = kq
	goto dQ
M:
	cc = 25637112
	gD = 0
	gE = gC
dR:
	gF = *(*int32)(unsafe.Add(a, uint32(cc)))
	if gF != 0 {
		goto dS
	}
	cd = gE
dT:
	gG = gD + 1
	if gG < cd {
		cc = cc + 4
		gD = gG
		gE = cd
		goto dR
	}
	goto N
dS:
	m.T0[gF].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, _consts[32]))
	cd = kw
	goto dT
O:
	Fn11320(m, gH)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn11789(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, mP, b, ag, a9, fX, fY, fZ, H, b5, u, f0, b6, c8, b7, q int32
	var f1, b8, b9, c9, ah, ba, bb, f2, y, bc, da, db, dc, mQ, f3, f4 int32
	var ca, f5, dd, de, f6, f7, df, bd, dg, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, dh, ai, aj, gp, be, R, S int32
	var bf, di, dj, gq, dk, ak, dl, gr, dm, dn, cb, do, cc, gs, gt, gu int32
	var dp, dq, dr, gv, gw, gx, gy, cd, ce, cf, gz, ds, dt, du, gA, gB int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var al, cg, dv, z, T, ch, A, j, dw, ci, bg, am, cj, dx, gS, gT int32
	var mR, dy, ck, gU, gV, dz, gW, bh, dA, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, dB, dC, g8, g9, ha, dD, hb, dE, hc, U, bi, v int32
	var hd, he, hf, hg, dF, B, hh, hi, Y, hj, cl, cm, dG, hk, hl, hm int32
	var hn, ho, dH, hp, hq, dI, bj, hr, hs, dJ, dK, ht, hu, mS, hv, V int32
	var hw, hx, l, s, dL, hy, bk, hz, i, hA, hB, hC, mT, mU, D, cn int32
	var W, hD, hE, hF, dM, co, mV, cp, mW, mX, mY, dN, dO, hG, hH, hI int32
	var dP, hJ, hK, mZ, hL, hM, hN, bl, Z, hO, dQ, hP, hQ, hR, m0, hS int32
	var dR, hT, hU, hV, hW, dS, hX, an, hY, hZ, m1, m2, m3, m4, cq, h0 int32
	var h1, h2, ao, cr, cs, m5, dT, h3, h4, h5, h6, h7, ap, aq, ar, as int32
	var at, h8, dU, m6, h9, ia, ib, ct, ic, cu, id, bm, I, cv, au, ie int32
	var dV, ig, ih, m7, ii, m8, ij, ik, il, im, dW, dX, in, E, dY, io int32
	var ip, m9, iq, na, ir, is, r, bn, nb, cw, it, cx, bo, iu, dZ, nc int32
	var cy, bp, nd, iv, av, ne, d0, nf, d1, bq, cz, aw, ax, ng, iw, ix int32
	var iy, iz, cA, br, iA, d2, bs, cB, bt, d3, d4, d5, d6, iB, cC, iC int32
	var d7, nh, iD, ni, iE, iF, nj, cD, cE, nk, nl, k, iG, nm, nn, d8 int32
	var iH, no, np, h, nq, nr, e, d, ns, n, d9, iI, iJ, bu, iK, iL int32
	var iM, iN, J, iO, iP, iQ, iR, ea, iS, nt, nu, iT, iU, iV, nv, nw int32
	var eb, iW, ec, iX, ed, ee, K, nx, ef, ay, ny, eg, az, nz, eh, aA int32
	var nA, ei, ej, iY, aa, iZ, nB, i0, i1, nC, cF, ek, el, i2, nD, i3 int32
	var em, en, i4, eo, i5, ep, eq, L, nE, er, aB, nF, es, aC, nG, et int32
	var aD, nH, eu, ev, i6, ab, i7, nI, i8, i9, nJ, cG, ew, ex, ja, nK int32
	var jb, ey, ez, nL, nM, nN, eA, jc, nO, nP, jd, aE, je, jf, jg, jh int32
	var ji, eB, jj, jk, ac, nQ, aF, cH, nR, ad, nS, eC, jl, bv, jm, jn int32
	var jo, ae, eD, eE, jp, eF, N, jq, jr, nT, js, jt, nU, ju, jv, nV int32
	var jw, jx, nW, f, o, p, jy, jz, nX, jA, jB, nY, jC, jD, nZ, jE int32
	var jF, n0, jG, jH, n1, eG, jI, eH, cI, jJ, eI, n2, n3, n4, jK, n5 int32
	var jL, jM, eJ, eK, n6, n7, n8, cJ, jN, cK, jO, cL, bw, bx, n9, eL int32
	var aG, oa, ob, oc, od, cM, aH, eM, jP, oe, by, of, eN, aI, og, eO int32
	var aJ, oh, eP, aK, oi, eQ, eR, jQ, jR, eS, jS, jT, jU, oj, ok, t int32
	var ol, om, g, jV, cN, jW, bz, jX, jY, eT, jZ, eU, eV, on, j0, cO int32
	var j1, cP, eW, j2, j3, oo, op, eX, eY, oq, j4, j5, bA, bB, aL, j6 int32
	var bC, j7, j8, j9, cQ, eZ, ka, kb, kc, kd, or, e0, e1, os, ke, kf int32
	var e2, aM, C, ot, kg, cR, kh, bD, ki, kj, e3, kk, e4, e5, ou, kl int32
	var cS, km, cT, e6, kn, ko, ov, ow, e7, e8, ox, kp, kq, bE, bF, aN int32
	var kr, bG, ks, kt, ku, cU, e9, kv, kw, kx, ky, oy, fa, fb, oz, kz int32
	var kA, fc, bH, fd, fe, aO, kB, cV, oA, kC, oB, oC, w, oD, kD, cW int32
	var kE, bI, kF, kG, ff, kH, fg, fh, oE, kI, cX, kJ, cY, fi, kK, kL int32
	var oF, oG, fj, fk, oH, kM, kN, bJ, bK, aP, kO, bL, kP, kQ, kR, cZ int32
	var fl, kS, kT, kU, kV, oI, fm, fn, oJ, kW, kX, fo, aQ, kY, fp, fq int32
	var fr, aR, kZ, fs, ft, oK, k0, oL, oM, x, oN, k1, c0, k2, bM, k3 int32
	var k4, fu, k5, fv, fw, oO, k6, c1, k7, c2, fx, k8, k9, oP, oQ, fy int32
	var fz, oR, la, lb, bN, bO, aS, lc, bP, ld, le, lf, c3, fA, lg, lh int32
	var li, lj, oS, fB, fC, oT, lk, ll, fD, aT, lm, aU, ln, oU, oV, c4 int32
	var c5, X, aV, lo, lp, oW, bQ, lq, lr, oX, oY, ls, O, c6, oZ, lt int32
	var o0, o1, o2, o3, lu, fE, lv, af, lw, lx, ly, lz, aW, aX, aY, aZ int32
	var a0, bR, bS, bT, bU, bV, bW, bX, a1, a2, a3, a4, a5, bY, bZ, lA int32
	var lB, o4, lC, lD, o5, lE, lF, o6, lG, lH, o7, lI, lJ, o8, b0, b1 int32
	var b2, b3, P, F, G, Q int32
	var fF, o9, fG, a6, pa, pb, pc, pd, a7, pe, lK, fH, fI, pf, fJ, fK float64
	var pg, ph, lL, pi, lM, lN, fL, pj, b4, pk, lO, a8, fM, pl, fN, pm float64
	var lP, lQ, lR, lS, lT, lU, pn, po, fO, pp, fP, lV, pq, pr, lW, ps float64
	var pt, fQ, lX, pu, pv, lY, pw, px, lZ, l2, fR, py, l3, l4, fS, fT float64
	var pz, fU, fV, pA, c7, pB, pC, l5, l6 float64
	var l7, l8, l9, ma, mb, mc, md, pD, me, mf, fW, mg, mh, mi, mj, mk int64
	var ml, pE, pF, mm, mn, mo, mp, pG, pH, mq, mr, ms, mt, pI, pJ, mu int64
	var mv, mw, mx, pK, pL, my, mz, mA, mB, pM, pN, mC, mD, mE, mF, pO int64
	var pP, mG, mH, mI, mJ, pQ, pR, mK, mL, mM, mN, pS, pT, mO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mU, nb, ng, nx, ny, nz, nA, nE, nF, nG, nH, of, og, oh, oi
	c = 0
	mP = m.G0
	b = mP - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	ag = l0
aR:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32(a9-9) < 5 {
		goto C
	}
	switch a9 - 32 {
	case 0:
		goto C
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12:
		H = a9
		b5 = ag
		u = c
		goto D
	case 11:
		goto aS
	case 13:
		goto aT
	default:
	}
	if a9 == 0 {
		goto o
	}
	H = a9
	b5 = ag
	u = c
D:
	if H != 48 {
		goto aU
	}
	f0 = b5
aV:
	b6 = f0 + 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if c8 == 48 {
		f0 = b6
		goto aV
	}
	if c8 != 0 {
		b7 = c8
		q = b6
		goto E
	}
	P = b6
	F = l1
	G = b
	Q = u
c:
	if F != 0 {
		goto aW
	}
aX:
	l5 = *(*float64)(unsafe.Add(a, uint32(G)+8))
	m.G0 = G + 48
	if Q != 0 {
		goto aY
	}
	l6 = l5
aZ:
	return l6
o:
	P = l0
	F = l1
	G = b
	Q = 0
	goto c
C:
	ag = ag + 1
	goto aR
F:
	fY = ag + 1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if fZ != 0 {
		H = fZ
		b5 = fY
		u = fX
		goto D
	}
	goto o
aT:
	fX = 1
	goto F
aS:
	fX = 0
	goto F
E:
	f1 = base.I32_extend8_s(b7)
	if uint32((b7-48)&255) <= 9 {
		goto a0
	}
	if b7 != 46 {
		goto a1
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if f5 != 48 {
		goto a2
	}
	dd = c
a3:
	de = dd + 1
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(dd+q+2))))
	if f6 == 48 {
		dd = de
		goto a3
	}
	f7 = f6
	df = de
	bd = q + de + 1
a4:
	dg = base.I32_extend8_s(f7)
	if 8 < uint32(dg-49) {
		goto a5
	}
	f8 = 1
	f9 = q - bd
	gb = c
	gc = c
	gd = dg
	ge = bd
	gf = c
	gg = bd
	gh = c
	gi = df
	gj = c
	gk = f9
	gl = f8
	gm = f9 + f8
	gn = 1
a6:
	dh = gn
	ai = gb
	aj = gc
	gp = gd
	be = ge
	R = c
	S = gh
	bf = gi
	di = gj
G:
	if dh == 0 {
		goto a7
	}
	gq = R + 1
	dk = gp - 48
	if dk == 0 {
		goto a8
	}
	if R <= 0 {
		goto a9
	}
	if R == 1 {
		goto ba
	}
	ak = S
	dl = ai
	gr = R & 2147483646
	dm = aj
bb:
	if ak < 9 {
		goto bc
	}
	dn = dl
bd:
	if ak < 8 {
		goto be
	}
	cb = dn
bf:
	if uint32(ak-17) < 4294967288 {
		goto bg
	}
	do = dm * 10
bh:
	if uint32(ak-16) < 4294967288 {
		goto bi
	}
	cc = do * 10
bj:
	gs = 2
	gt = ak + gs
	gu = gr - gs
	if gu != 0 {
		ak = gt
		dl = cb
		gr = gu
		dm = cc
		goto bb
	}
	if R&1 == 0 {
		gx = cb
		gy = cc
		goto bk
	}
	dp = gt
	dq = cb
	dr = cc
bl:
	if dp < 9 {
		goto bm
	}
	gv = dq
bn:
	if uint32(dp-17) < 4294967288 {
		goto bo
	}
	gw = dr * 10
bp:
	gx = gv
	gy = gw
bk:
	cd = gx
	ce = gy
	cf = R + S
bq:
	if cf <= 8 {
		goto br
	}
	gz = 0
	if 16 < uint32(cf) {
		ds = cd
		dt = ce
		du = gz
		goto H
	}
	ds = cd
	dt = ce*10 + dk
	du = gz
H:
	gC = ds
	gD = dt
	gE = be + 1
	gF = du
	gG = cf + 1
	gH = gq + bf
	gI = 0
bs:
	dh = 0
	ai = gC
	aj = gD
	be = gE
	R = gF
	S = gG
	bf = gH
	di = gI
	goto G
aU:
	b7 = H
	q = b5
	goto E
p:
	if dv&-33 != 69 {
		goto bt
	}
	if H == 48 {
		goto I
	}
	if j != 0 {
		goto I
	}
	if T == 0 {
		goto o
	}
I:
	dx = 1
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	switch gS - 43 {
	case 0:
		gT = dx
		goto J
	default:
		dy = z + dx
		ck = gS
		gU = dx
	case 2:
		goto bu
	}
bv:
	if 9 < uint32((ck-48)&255) {
		goto bw
	}
	if ck&255 == 48 {
		goto bx
	}
	bh = dy
	dA = ck
by:
	if 8 < uint32((dA-49)&255) {
		goto bz
	}
	gX = bh + 1
	gY = 48
	gZ = 255
	g0 = (dA - gY) & gZ
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	if uint32((g1-gY)&gZ) <= 9 {
		goto bA
	}
	dD = gX
	hb = g0
bB:
	if 8 < dD-bh {
		goto bC
	}
	dE = hb
bD:
	if gU != 0 {
		goto bE
	}
	hc = 0 - dE
bF:
	U = z
	bi = hc
	v = dD
q:
	if j == 0 {
		goto bG
	}
	fF = base.F64_convert_i32_u(al)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = fF
	hg = 17
	if hg <= j {
		goto bH
	}
	dF = j
bI:
	B = bi - cj
	if 10 <= j {
		goto bJ
	}
	a6 = fF
bK:
	if B == 0 {
		b0 = l1
		b1 = b
		b2 = v
		b3 = u
		goto g
	}
	if 0 < B {
		goto bL
	}
	if uint32(B) < 4294967274 {
		a7 = a6
		goto r
	}
	pd = *(*float64)(unsafe.Add(a, uint32(23225072-B<<3)))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_div(a6, pd)
	P = v
	F = l1
	G = b
	Q = u
	goto c
K:
	al = gJ
	cg = gK
	dv = gL
	z = gM
	T = c
	ch = gN
	A = q
	j = gO
	dw = gP
	ci = gQ
	bg = c
	am = gR
	cj = 0
	goto p
bM:
	ga = ah + 2
	gb = ba
	gc = bb
	gd = bc
	ge = ga + q
	gf = y
	gg = q
	gh = y
	gi = c
	gj = ca
	gk = y
	gl = 1
	gm = ga
	gn = 0
	goto a6
a0:
	b8 = c
	b9 = c
	c9 = f1
	ah = c
bN:
	if uint32(ah) <= 8 {
		goto bO
	}
	if 16 < uint32(ah) {
		ba = b8
		bb = b9
		goto L
	}
	ba = b8
	bb = b9*10 + c9 - 48
L:
	f2 = 1
	y = ah + f2
	bc = int32(*(*int8)(unsafe.Add(a, uint32(ah+q+f2))))
	if uint32((bc-48)&255) < 10 {
		b8 = ba
		b9 = bb
		c9 = bc
		ah = y
		goto bN
	}
	da = y + q
	if uint32(da) <= uint32(q) {
		ca = c
		goto M
	}
	db = da - 1
	dc = c
bP:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if mQ != 48 {
		ca = dc
		goto M
	}
	f3 = 1
	f4 = dc + f3
	if y != f4 {
		db = db - f3
		dc = f4
		goto bP
	}
	ca = y
M:
	if bc == 46 {
		goto bM
	}
	gJ = ba
	gK = bb
	gL = bc
	gM = da
	gN = y
	gO = y
	gP = ca
	gQ = y
	gR = y
	goto K
bO:
	ba = b8*10 + c9 - 48
	bb = b9
	goto L
a1:
	gJ = c
	gK = c
	gL = f1
	gM = q
	gN = c
	gO = c
	gP = c
	gQ = c
	gR = c
	goto K
a2:
	f7 = f5
	df = c
	bd = q + 1
	goto a4
a5:
	al = c
	cg = c
	dv = dg
	z = bd
	T = df
	ch = c
	A = q
	j = c
	dw = c
	ci = c
	bg = 1
	am = 1
	cj = 0
	goto p
bQ:
	if S < 0 {
		goto bR
	}
	gA = S
bS:
	if bf < 0 {
		goto bT
	}
	gB = bf
bU:
	al = ai
	cg = aj
	dv = dj
	z = be
	T = R
	ch = gf
	A = gg
	j = gA
	dw = di
	ci = gk
	bg = gl
	am = gm
	cj = gB
	goto p
a7:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	if 9 < uint32(dj-48) {
		goto bQ
	}
	dh = 1
	gp = dj
	goto G
a8:
	gC = ai
	gD = aj
	gE = be + 1
	gF = gq
	gG = S
	gH = bf
	gI = di
	goto bs
a9:
	cd = ai
	ce = aj
	cf = S
	goto bq
ba:
	dp = S
	dq = ai
	dr = aj
	goto bl
bc:
	dn = dl * 10
	goto bd
be:
	cb = dn * 10
	goto bf
bg:
	do = dm
	goto bh
bi:
	cc = do
	goto bj
bm:
	gv = dq * 10
	goto bn
bo:
	gw = dr
	goto bp
br:
	ds = cd*10 + dk
	dt = ce
	du = 0
	goto H
bR:
	gA = 17
	goto bS
bT:
	gB = 17
	goto bU
bt:
	U = l0
	bi = c
	v = z
	goto q
J:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	dy = z + 2
	ck = mR
	gU = gT
	goto bv
bu:
	gT = 0
	goto J
bw:
	U = z
	bi = c
	v = z
	goto q
bx:
	gV = dy
bV:
	dz = gV + 1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if gW == 48 {
		gV = dz
		goto bV
	}
	bh = dz
	dA = gW
	goto by
bz:
	U = z
	bi = c
	v = bh
	goto q
bA:
	g2 = g0
	g3 = g1
	g4 = gX
bW:
	g5 = 10
	g6 = 255
	g7 = 48
	dB = g2*g5 + g3&g6 - g7
	dC = g4 + 1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if uint32((g8-g7)&g6) < uint32(g5) {
		g2 = dB
		g3 = g8
		g4 = dC
		goto bW
	}
	g9 = 19999
	if g9 <= dB {
		goto bX
	}
	ha = dB
bY:
	dD = dC
	hb = ha
	goto bB
bX:
	ha = g9
	goto bY
bC:
	dE = 19999
	goto bD
bE:
	hc = dE
	goto bF
bG:
	hd = base.B2i32(H == 48) | base.B2i32(T != 0)
	if hd != 0 {
		goto bZ
	}
	he = U
b0:
	if hd != 0 {
		goto b1
	}
	hf = 0
b2:
	P = he
	F = l1
	G = b
	Q = hf
	goto c
bZ:
	he = v
	goto b0
b1:
	hf = u
	goto b2
bH:
	dF = hg
	goto bI
g:
	P = b2
	F = b0
	G = b1
	Q = b3
	goto c
r:
	Y = B + (j - dF)
	if 0 < Y {
		goto b3
	}
	dI = 0
	if dI <= Y {
		l = dI
		goto s
	}
	bj = 0 - Y
	hr = bj & 15
	if hr != 0 {
		goto b4
	}
	lN = a7
b5:
	hs = int32(uint32(bj) >> 4)
	if hs == 0 {
		l = dI
		goto s
	}
	if 511 < uint32(bj) {
		lz = cg
		goto N
	}
	dJ = hs
	dK = 23225312
	fL = lN
b6:
	if dJ&1 != 0 {
		goto b7
	}
	b4 = fL
b8:
	ht = dK + 8
	hu = int32(uint32(dJ) >> 1)
	if hu != 0 {
		dJ = hu
		dK = ht
		fL = b4
		goto b6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = b4
	mS = base.B2i32(uint32(bj) < 256)
	if mS == 0 {
		goto b9
	}
	hw = ht
	lO = b4
ca:
	if base.F64_eq(lO, float64(0)) != 0 {
		aW = 0
		aX = hw
		aY = H
		aZ = U
		a0 = T
		goto d
	}
	if uint32(bj) < 256 {
		goto cb
	}
	hx = 106
cc:
	l = hx
s:
	if ch != 0 {
		goto cd
	}
	s = j
ce:
	if j < 41 {
		ao = j
		cr = s
		cs = B
		goto O
	}
	dL = 18
	if dL <= s {
		goto cf
	}
	hy = bg + dL
cg:
	bk = hy
	hz = 19
ch:
	i = hz - 1
	if bk < ci {
		goto ci
	}
	hA = ci
cj:
	if am < bk {
		goto ck
	}
	hB = hA
cl:
	hC = hB - 1
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(A+hC))))
	if mT == 48 {
		bk = hC
		hz = i
		goto ch
	}
	mU = base.B2i32(s < i)
	if s < i {
		goto cm
	}
	D = i
cn:
	cn = bi + j - cj - i
	if 8 < i {
		ao = i
		cr = D
		cs = cn
		goto O
	}
	W = 0
	if D <= W {
		bl = W
		Z = W
		goto P
	}
	hD = 0
	if 4 <= uint32(D) {
		goto co
	}
	hG = W
	hH = hD
cp:
	if s < i {
		goto cq
	}
	hI = i
cr:
	dP = hH + A
	hJ = hG
	hK = hI & 3
cs:
	mZ = int32(*(*int8)(unsafe.Add(a, uint32(dP))))
	hL = mZ + hJ*10 - 48
	hM = 1
	hN = hK - hM
	if hN != 0 {
		dP = dP + hM
		hJ = hL
		hK = hN
		goto cs
	}
	bl = hL
	Z = D
P:
	if i <= Z {
		ap = bl
		aq = i
		ar = D
		as = W
		at = cn
		goto i
	}
	hO = (i - Z) & 3
	if hO == 0 {
		goto ct
	}
	dQ = am
	hP = bl
	hQ = hO
	hR = Z
cu:
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(dQ+A))))
	hS = m0 + hP*10 - 48
	dR = 1
	hT = hR + dR
	hU = dQ + dR
	hV = hQ - dR
	if hV != 0 {
		dQ = hU
		hP = hS
		hQ = hV
		hR = hT
		goto cu
	}
	hW = hU
	dS = hS
	hX = hT
cv:
	if 4294967292 < uint32(Z-i) {
		ap = dS
		aq = i
		ar = D
		as = W
		at = cn
		goto i
	}
	an = hW + A
	hY = dS
	hZ = hX
cw:
	m1 = int32(*(*int8)(unsafe.Add(a, uint32(an+3))))
	m2 = int32(*(*int8)(unsafe.Add(a, uint32(an+2))))
	m3 = int32(*(*int8)(unsafe.Add(a, uint32(an+1))))
	m4 = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	cq = 10
	h0 = m1 + (m2+(m3+(m4+hY*cq)*cq)*cq)*cq - 53328
	h1 = 4
	h2 = hZ + h1
	if h2 < i {
		an = an + h1
		hY = h0
		hZ = h2
		goto cw
	}
	ap = h0
	aq = i
	ar = D
	as = W
	at = cn
i:
	h8 = as << 2
	dU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[34])))
	if dU == 0 {
		h9 = ap
		ia = aq
		ib = ar
		ct = as
		ic = at
		goto Q
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[34]))) = m6
	id = ap
	bm = dU
	I = aq
	cv = ar
	au = at
cx:
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = id
	*(*int64)(unsafe.Add(a, uint32(bm)+12)) = 4294967296
	if 10 <= cv {
		goto cy
	}
	im = 9
	dW = bm
	dX = im
	in = A + bg + im
cz:
	E = j - dw
	if dX < I {
		goto cA
	}
	r = dW
cB:
	bn = 0
	nb = base.B2i32(bn <= au)
	if bn <= au {
		goto cC
	}
	cw = bn - au
cD:
	it = 0
	if bn <= au {
		goto cE
	}
	cx = it
t:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 7 < bo {
		goto R
	}
	iu = bo << 2
	dZ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[34])))
	if dZ == 0 {
		goto R
	}
	nc = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[34]))) = nc
	bp = dZ
cF:
	*(*int64)(unsafe.Add(a, uint32(bp)+12)) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	iv = nd<<2 + 8
	if iv != 0 {
		goto cG
	}
cH:
	av = Fn11791(m, b+8, b+36, b+32)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if d0 != 0 {
		goto cI
	}
	d1 = Fn28044(m, 28)
	a = m.M
	if d1 == 0 {
		goto cJ
	}
	*(*int64)(unsafe.Add(a, uint32(d1)+4)) = 8589934593
	bq = d1
cK:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = cz
	*(*int64)(unsafe.Add(a, uint32(bq)+12)) = 4294967296
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ng = base.B2i32(aw <= ax)
	if aw <= ax {
		goto cL
	}
	iw = ax
cM:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+32))
	iy = 54 - ix
	if aw <= ax {
		goto cN
	}
	iz = 0
cO:
	cA = iz + cw
	br = ax - l + ix
	if -1022 < br {
		bs = iy
		cB = cz
		bt = aw
		goto u
	}
	iA = -1021 - br
	d2 = iy - iA
	if 4294966244 <= uint32(br) {
		goto cP
	}
	if uint32(br) < 4294966224 {
		bs = d2
		cB = cz
		bt = 2146435072
		goto u
	}
	bs = d2
	cB = cz
	bt = int32(1) << (uint(-1053-br) % 32)
u:
	d3 = cA + bs
	d4 = cx + l - iw + bs
	if d3 < d4 {
		goto cQ
	}
	d5 = d4
cR:
	if d5 < cA {
		goto cS
	}
	d6 = cA
cT:
	iB = 0
	if iB < d6 {
		goto cU
	}
	cC = iB
cV:
	iC = d3 - cC
	if cw == 0 {
		goto cW
	}
	d7 = Fn11792(m, bq, cw)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	iD = Fn11793(m, d7, av)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if 8 <= iE {
		goto cX
	}
	iF = iE << 2
	nj = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(av))) = nj
	*(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[34]))) = av
	cD = d7
	cE = iD
S:
	if 0 < iC {
		goto cY
	}
	k = cE
cZ:
	iG = d4 - cC
	if 0 < cx {
		goto c0
	}
	d8 = bp
c1:
	iH = cA - cC
	if 0 < iG {
		goto c2
	}
	h = d8
c3:
	if 0 < iH {
		goto c4
	}
	e = cD
c5:
	d = Fn11795(m, k, h)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iJ = d9 - iI
	if iJ != 0 {
		eb = iJ
		goto T
	}
	bu = iI<<2 + 16
c6:
	iK = *(*int32)(unsafe.Add(a, uint32(bu+d)))
	iL = *(*int32)(unsafe.Add(a, uint32(bu+e)))
	if iK != iL {
		goto c7
	}
	iN = 4
	if 24 < bu+iN {
		bu = bu - iN
		goto c6
	}
	if I < E {
		goto U
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iO = J & 1048575
	if n != 0 {
		goto c8
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if iO|nt == 0 {
		ae = d
		eD = J
		goto v
	}
V:
	if bt != 0 {
		goto c9
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if nu&cB == 0 {
		eF = d
		goto w
	}
da:
	a8 = base.F64_reinterpret_i64(base.I64_extend_i32_u(J&2146435072-54525952) << 32)
	if n != 0 {
		goto db
	}
	if l == 0 {
		fN = a8
		goto W
	}
	iU = int32(uint32(J)>>20) & 2047
	if 106 < uint32(iU) {
		fN = a8
		goto W
	}
	fN = base.F64_mul(a8, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-iU<<20)<<32))
W:
	pm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	lP = base.F64_sub(pm, fN)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lP
	if base.F64_eq(lP, float64(0)) != 0 {
		aW = r
		aX = e
		aY = d
		aZ = k
		a0 = h
		goto d
	}
dc:
	iV = 1
	f = d
	o = iV - n
	p = iV
b:
	jy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 8 <= jy {
		goto dd
	}
	jz = jy << 2
	nX = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(k))) = nX
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[34]))) = k
de:
	if h == 0 {
		goto X
	}
	jA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 8 <= jA {
		goto df
	}
	jB = jA << 2
	nY = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(h))) = nY
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[34]))) = h
X:
	if e == 0 {
		goto Y
	}
	jC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 8 <= jC {
		goto dg
	}
	jD = jC << 2
	nZ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(e))) = nZ
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[34]))) = e
Y:
	if r == 0 {
		goto Z
	}
	jE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 8 <= jE {
		goto dh
	}
	jF = jE << 2
	n0 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(r))) = n0
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[34]))) = r
Z:
	jG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 8 <= jG {
		goto di
	}
	jH = jG << 2
	n1 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(f))) = n1
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[34]))) = f
dj:
	if p != 0 {
		goto aa
	}
	l3 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_eq(l3, float64(0)) != 0 {
		goto dk
	}
	n2 = Fn11791(m, b+8, b+40, b+44)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jK = 53 - n4
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jL = n5 - l
	jM = jL + 1074
	if jK < jM {
		goto dl
	}
	eJ = jM
dm:
	eK = Fn11794(m, n2, eJ+1)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(eK)+20))
	*(*int32)(unsafe.Add(a, uint32(eK)+20)) = n7 | 1
	n8 = *(*int32)(unsafe.Add(a, _consts[35]))
	cJ = eK
	jN = eJ ^ -1
	cK = n8
	jO = jL
	cL = base.B2i32(o == 0)
dn:
	bw = j + B
	bx = jO - bw + jN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	if cK != 0 {
		goto do
	}
	eL = Fn28044(m, 28)
	a = m.M
	if eL == 0 {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(eL)+4)) = 8589934593
	aG = eL
dq:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = 4294967296
	if 2 <= bw {
		goto dr
	}
	if bw == 1 {
		cM = cJ
		aH = aG
		goto ab
	}
	oc = Fn11792(m, cJ, 1-bw)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	cM = oc
	aH = aG
ab:
	eM = bx & (bx >> 31)
	jP = 16
	oe = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	by = *(*int32)(unsafe.Add(a, uint32(aH+jP+oe<<2)))
	of = base.B2i32(uint32(by) < 65536)
	if uint32(by) < 65536 {
		goto ds
	}
	eN = 0
dt:
	if uint32(by) < 65536 {
		goto du
	}
	aI = by
dv:
	og = base.B2i32(uint32(aI) < 16777216)
	if uint32(aI) < 16777216 {
		goto dw
	}
	eO = eN
dx:
	if uint32(aI) < 16777216 {
		goto dy
	}
	aJ = aI
dz:
	oh = base.B2i32(uint32(aJ) < 268435456)
	if uint32(aJ) < 268435456 {
		goto dA
	}
	eP = eO
dB:
	if uint32(aJ) < 268435456 {
		goto dC
	}
	aK = aJ
dD:
	oi = base.B2i32(uint32(aK) < 1073741824)
	if uint32(aK) < 1073741824 {
		goto dE
	}
	eQ = eP
dF:
	if uint32(aK) < 1073741824 {
		goto dG
	}
	eR = aK
dH:
	if uint32(eR) < 1073741824 {
		goto dI
	}
	jQ = eQ + 1
dJ:
	if eR < 0 {
		goto dK
	}
	jR = jQ
dL:
	eS = (eM + jR + 28) & 31
	jS = 0
	if jS < bx {
		goto dM
	}
	jT = jS
dN:
	jU = eS + jT
	if jU != 0 {
		goto dO
	}
	t = cM
dP:
	if eS != eM {
		goto dQ
	}
	g = aH
dR:
	mj = 0
	jV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if jV < cN {
		aM = 0
		goto j
	}
	jW = 1
	bz = cN - jW
	jX = bz << 2
	jY = t + jX
	eT = 20
	jZ = *(*int32)(unsafe.Add(a, uint32(jY+eT)))
	eU = g + eT
	eV = eU + jX
	on = *(*int32)(unsafe.Add(a, uint32(eV)))
	j0 = on + jW
	cO = base.I32_div_u_s(jZ, j0)
	j1 = t + eT
	if uint32(jZ) < uint32(j0) {
		bB = jV
		aL = bz
		goto ac
	}
	cP = j1
	eW = eU
	mk = mj
	ml = mj
dS:
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(cP))))
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(eW))))
	mm = pF*base.I64_extend_i32_u(cO) + ml
	mn = pE - (mk + mm&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(cP))) = uint32(mn)
	j2 = 4
	mo = 32
	j3 = eW + j2
	if uint32(j3) <= uint32(eV) {
		cP = cP + j2
		eW = j3
		mk = int64(uint64(mn)>>(uint(mo)%64)) & 1
		ml = int64(uint64(mm) >> (uint(mo) % 64))
		goto dS
	}
	oo = *(*int32)(unsafe.Add(a, uint32(jY+20)))
	if oo != 0 {
		goto dT
	}
	if cN < 3 {
		goto dU
	}
	eX = bz
	eY = cN<<2 + 16
dV:
	oq = *(*int32)(unsafe.Add(a, uint32(t+eY-4)))
	if oq != 0 {
		bA = eX
		goto ad
	}
	j4 = eX - 1
	j5 = eY - 4
	if 24 < j5 {
		eX = j4
		eY = j5
		goto dV
	}
	bA = j4
ad:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bA
	bB = bA
	aL = bA
ac:
	j6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if j6 == bB {
		goto dW
	}
	if bB < j6 {
		aM = cO
		goto j
	}
ae:
	cQ = j1
	mp = 0
	eZ = eU
dX:
	pG = int64(*(*uint32)(unsafe.Add(a, uint32(cQ))))
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(eZ))))
	mq = pG - (mp + pH)
	*(*uint32)(unsafe.Add(a, uint32(cQ))) = uint32(mq)
	ka = 4
	kb = eZ + ka
	if uint32(kb) <= uint32(eV) {
		cQ = cQ + ka
		mp = int64(uint64(mq)>>32) & 1
		eZ = kb
		goto dX
	}
	kc = cO + 1
	kd = aL << 2
	or = *(*int32)(unsafe.Add(a, uint32(t+kd+20)))
	if or != 0 {
		aM = kc
		goto j
	}
	if aL < 2 {
		e2 = aL
		goto af
	}
	e0 = kd + 20
	e1 = aL
dY:
	os = *(*int32)(unsafe.Add(a, uint32(t+e0-4)))
	if os != 0 {
		e2 = e1
		goto af
	}
	ke = e1 - 1
	kf = e0 - 4
	if 24 < kf {
		e0 = kf
		e1 = ke
		goto dY
	}
	e2 = ke
af:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = e2
	aM = kc
j:
	if aM == 0 {
		goto dZ
	}
	fd = t
	fe = aM
d0:
	if s <= 0 {
		goto d1
	}
	aO = fd
	kB = fe
	cV = 0
d2:
	oA = int32(*(*int8)(unsafe.Add(a, uint32(cV+A))))
	kC = oA - kB - 48
	if kC != 0 {
		c4 = aO
		c5 = kC
		goto x
	}
	oB = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if oB != 0 {
		goto ag
	}
	oC = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if oC != 1 {
		goto ag
	}
	X = aO
	aV = base.B2i32(cV+1 < E)
k:
	lo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if 8 <= lo {
		goto d3
	}
	lp = lo << 2
	oW = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(X))) = oW
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[34]))) = X
	bQ = aV
ah:
	lq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 8 <= lq {
		goto d4
	}
	lr = lq << 2
	oX = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(g))) = oX
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[34]))) = g
d5:
	l4 = float64(0)
	if base.F64_eq(l3, l4) != 0 {
		goto d6
	}
	if bQ < 0 {
		goto d7
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bQ != 0 {
		goto d8
	}
	c6 = int32(uint32(O)>>20)&2047 - l
	if c6 <= 0 {
		goto d9
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o0&1 == 0 {
		af = O
		goto e
	}
ai:
	if cL != 0 {
		fE = O
		goto aj
	}
ea:
	fS = base.F64_reinterpret_i64(base.I64_extend_i32_u(O&2146435072-54525952) << 32)
	if l == 0 {
		fT = fS
		goto ak
	}
	lu = int32(uint32(O)>>20) & 2047
	if 106 < uint32(lu) {
		fT = fS
		goto ak
	}
	fT = base.F64_mul(fS, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-lu<<20)<<32))
ak:
	pz = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c7 = base.F64_add(fT, pz)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = c7
	af = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c7)) >> 32))
e:
	lw = 0
	lx = 2146435072
	ly = af & lx
	if ly == lx {
		bR = lw
		bS = e
		bT = f
		bU = k
		bV = h
		goto h
	}
	if ly != 0 {
		goto aa
	}
	pB = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_eq(pB, float64(0)) != 0 {
		aW = lw
		aX = e
		aY = f
		aZ = k
		a0 = h
		goto d
	}
aa:
	if l == 0 {
		b0 = l1
		b1 = b
		b2 = v
		b3 = u
		goto g
	}
	pC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_mul(pC, float64(1.232595164407831e-32))
	b0 = l1
	b1 = b
	b2 = v
	b3 = u
	goto g
bJ:
	o9 = *(*float64)(unsafe.Add(a, uint32(dF<<3)+uint32(_consts[36])))
	fG = base.F64_add(base.F64_mul(o9, fF), base.F64_convert_i32_u(cg))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = fG
	if 15 < uint32(j) {
		a7 = fG
		goto r
	}
	a6 = fG
	goto bK
bL:
	if uint32(B) <= 22 {
		goto eb
	}
	if 37-j < B {
		a7 = a6
		goto r
	}
	hh = 15 - j
	hi = 3
	pb = *(*float64)(unsafe.Add(a, uint32(hh<<(uint(hi)%32))+uint32(_consts[37])))
	pc = *(*float64)(unsafe.Add(a, uint32((B-hh)<<(uint(hi)%32))+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_mul(base.F64_mul(pb, a6), pc)
	P = v
	F = l1
	G = b
	Q = u
	goto c
eb:
	pa = *(*float64)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_mul(pa, a6)
	P = v
	F = l1
	G = b
	Q = u
	goto c
am:
	if a1 == 0 {
		b0 = bW
		b1 = bX
		b2 = bY
		b3 = bZ
		goto g
	}
	if a4 == 0 {
		goto an
	}
	lA = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if 8 <= lA {
		goto ec
	}
	lB = lA << 2
	o4 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a4))) = o4
	*(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[34]))) = a4
an:
	if a5 == 0 {
		goto ao
	}
	lC = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if 8 <= lC {
		goto ed
	}
	lD = lC << 2
	o5 = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a5))) = o5
	*(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[34]))) = a5
ao:
	if a2 == 0 {
		goto ap
	}
	lE = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if 8 <= lE {
		goto ee
	}
	lF = lE << 2
	o6 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a2))) = o6
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[34]))) = a2
ap:
	lG = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if 8 <= lG {
		goto ef
	}
	lH = lG << 2
	o7 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a1))) = o7
	*(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[34]))) = a1
eg:
	if a3 == 0 {
		b0 = bW
		b1 = bX
		b2 = bY
		b3 = bZ
		goto g
	}
	lI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if 8 <= lI {
		goto eh
	}
	lJ = lI << 2
	o8 = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(a3))) = o8
	*(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[34]))) = a3
	P = bY
	F = bW
	G = bX
	Q = bZ
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9218868437227405312
	bW = l1
	bX = b
	a1 = bR
	a2 = bS
	a3 = bT
	a4 = bU
	a5 = bV
	bY = v
	bZ = u
	goto am
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	bW = l1
	bX = b
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = aZ
	a5 = a0
	bY = v
	bZ = u
	goto am
N:
	aW = 0
	aX = lz
	aY = H
	aZ = U
	a0 = T
	goto d
y:
	l = 0
	goto s
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hp + 55574528
	goto y
b3:
	hj = Y & 15
	if hj != 0 {
		goto ej
	}
	fH = a7
ek:
	cl = Y & 2147483632
	if cl == 0 {
		goto y
	}
	if 309 <= uint32(cl) {
		goto el
	}
	if uint32(Y) < 32 {
		goto em
	}
	cm = int32(uint32(Y) >> 4)
	dG = 23225264
	fI = fH
	hk = 0
en:
	if cm&1 != 0 {
		goto eo
	}
	fJ = fI
ep:
	hl = dG + 8
	hm = 1
	hn = hk + hm
	if 3 < uint32(cm) {
		cm = int32(uint32(cm) >> (uint(hm) % 32))
		dG = hl
		fI = fJ
		hk = hn
		goto en
	}
	ho = hl
	fK = fJ
	dH = hn
eq:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = fK
	l7 = 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(fK))>>(uint(l7)%64))) - 55574528
	pg = *(*float64)(unsafe.Add(a, uint32(dH<<3)+uint32(_consts[38])))
	ph = *(*float64)(unsafe.Add(a, uint32(b)+8))
	lL = base.F64_mul(pg, ph)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lL
	hp = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(lL)) >> (uint(l7) % 64)))
	hq = hp & 2146435072
	if 2090860544 < uint32(hq) {
		bR = 0
		bS = ho
		bT = dH
		bU = U
		bV = T
		goto h
	}
	if uint32(hq) < 2089811969 {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9218868437227405311
	goto y
ej:
	pe = *(*float64)(unsafe.Add(a, uint32(hj<<3)+uint32(_consts[37])))
	lK = base.F64_mul(pe, a7)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lK
	fH = lK
	goto ek
el:
	bR = 0
	bS = cl
	bT = H
	bU = U
	bV = T
	goto h
em:
	ho = cl
	fK = fH
	dH = 0
	goto eq
eo:
	pf = *(*float64)(unsafe.Add(a, uint32(dG)))
	fJ = base.F64_mul(pf, fI)
	goto ep
b4:
	pi = *(*float64)(unsafe.Add(a, uint32(hr<<3)+uint32(_consts[37])))
	lM = base.F64_div(a7, pi)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lM
	lN = lM
	goto b5
b7:
	pj = *(*float64)(unsafe.Add(a, uint32(dK)))
	b4 = base.F64_mul(pj, fL)
	goto b8
b9:
	l8 = base.I64_reinterpret_f64(b4)
	hv = base.I32_wrap_i64(int64(uint64(l8) >> 32))
	V = int32(uint32(hv)>>20) & 2047
	if 106 < uint32(V) {
		goto z
	}
	if uint32(V) <= 75 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_wrap_i64(l8) & (int32(-1) << (uint(107-V) % 32))
z:
	pk = *(*float64)(unsafe.Add(a, uint32(b)+8))
	hw = V
	lO = pk
	goto ca
er:
	if uint32(V) < 53 {
		lz = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if !(uint32(V) <= 54) {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(-1) << (uint(75-V) % 32) & hv
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57671680
	goto z
cb:
	hx = 0
	goto cc
cd:
	s = ch
	goto ce
aj:
	fU = base.F64_reinterpret_i64(base.I64_extend_i32_u(fE&2146435072-54525952) << 32)
	if l == 0 {
		fV = fU
		goto aq
	}
	lv = int32(uint32(fE)>>20) & 2047
	if 106 < uint32(lv) {
		fV = fU
		goto aq
	}
	fV = base.F64_mul(fU, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-lv<<20)<<32))
aq:
	pA = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c7 = base.F64_sub(pA, fV)
	goto al
es:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cu = Fn28044(m, int32(int64(int32(4)<<(uint(ct)%32))+int64(int32(20))))
	a = m.M
	if cu == 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = int32(1) << (uint(ct) % 32)
	id = h9
	bm = cu
	I = ia
	cv = ib
	au = ic
	goto cx
O:
	m5 = base.I32_div_s(ao+8, int32(9))
	if ao < 10 {
		ap = al
		aq = ao
		ar = cr
		as = 0
		at = cs
		goto i
	}
	dT = -1
	h3 = 1
et:
	h4 = 1
	h5 = dT + h4
	h6 = h3 << (uint(h4) % 32)
	if h6 < m5 {
		dT = h5
		h3 = h6
		goto et
	}
	h7 = dT + 2
	if 6 < uint32(h5) {
		h9 = al
		ia = ao
		ib = cr
		ct = h7
		ic = cs
		goto Q
	}
	ap = al
	aq = ao
	ar = cr
	as = h7
	at = cs
	goto i
cf:
	hy = dL
	goto cg
ci:
	hA = bk
	goto cj
ck:
	hB = bk
	goto cl
cm:
	D = s
	goto cn
co:
	if s < i {
		goto eu
	}
	hE = i
ev:
	hF = W
	dM = hD
ew:
	co = dM + A
	mV = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	cp = 10
	mW = int32(*(*int8)(unsafe.Add(a, uint32(co+1))))
	mX = int32(*(*int8)(unsafe.Add(a, uint32(co+2))))
	mY = int32(*(*int8)(unsafe.Add(a, uint32(co+3))))
	dN = (((mV+hF*cp)*cp+mW)*cp+mX)*cp + mY - 53328
	dO = dM + 4
	if hE&2147483644 != dO {
		hF = dN
		dM = dO
		goto ew
	}
	if D&3 == 0 {
		bl = dN
		Z = D
		goto P
	}
	hG = dN
	hH = dO
	goto cp
eu:
	hE = s
	goto ev
cq:
	hI = s
	goto cr
ct:
	hW = am
	dS = bl
	hX = Z
	goto cv
cy:
	ie = 9
	dV = A + ie
	ig = cv - ie
	ih = bm
ex:
	m7 = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	ii = Fn11790(m, ih, 10, m7-48)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	ij = 1
	ik = dV + ij
	il = ig - ij
	if il != 0 {
		dV = ik
		ig = il
		ih = ii
		goto ex
	}
	dW = ii
	dX = cv
	in = ik + bg
	goto cz
a:
	return float64(0)
cA:
	dY = in
	io = I - dX
	ip = dW
ey:
	m9 = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	iq = Fn11790(m, ip, 10, m9-48)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	ir = 1
	is = io - ir
	if is != 0 {
		dY = dY + ir
		io = is
		ip = iq
		goto ey
	}
	r = iq
	goto cB
cC:
	cw = bn
	goto cD
cE:
	cx = au
	goto t
f:
	jq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 8 <= jq {
		goto ez
	}
	jr = jq << 2
	nT = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(k))) = nT
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[34]))) = k
eA:
	if h == 0 {
		goto ar
	}
	js = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 8 <= js {
		goto eB
	}
	jt = js << 2
	nU = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(h))) = nU
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[34]))) = h
ar:
	if e == 0 {
		goto as
	}
	ju = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 8 <= ju {
		goto eC
	}
	jv = ju << 2
	nV = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(e))) = nV
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[34]))) = e
as:
	jw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if 8 <= jw {
		goto eD
	}
	jx = jw << 2
	nW = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(N))) = nW
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[34]))) = N
	goto t
w:
	f = eF
	o = n
	p = 1
	goto b
v:
	eE = eD & 2146435072
	if l == 0 {
		goto at
	}
	if 112197632 < uint32(eE) {
		goto at
	}
	jp = 1
	if I < E {
		goto eE
	}
	if uint32(eE) <= 57671680 {
		aW = r
		aX = e
		aY = ae
		aZ = k
		a0 = h
		goto d
	}
	f = ae
	o = n
	p = jp
	goto b
au:
	ac = 1
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n|nQ != 0 {
		goto eF
	}
	aF = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cH&1048575 != 0 {
		f = d
		o = aF
		p = ac
		goto b
	}
	if uint32(cH&2146435072) < 112197633 {
		f = d
		o = aF
		p = ac
		goto b
	}
	if d9 <= 1 {
		goto eG
	}
eH:
	ad = Fn11794(m, d, 1)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	jl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if eC == jl {
		goto eI
	}
	if eC <= jl {
		f = ad
		o = aF
		p = ac
		goto b
	}
	ae = ad
	eD = cH
	goto v
av:
	f = d
	o = n
	p = 0
	goto b
eJ:
	iW = 0
	ec = d + 20
	iX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ed = ec + iX<<2
	ee = ed - 4
	K = *(*int32)(unsafe.Add(a, uint32(ee)))
	nx = base.B2i32(uint32(K) < 65536)
	if uint32(K) < 65536 {
		goto eK
	}
	ef = iW
eL:
	if uint32(K) < 65536 {
		goto eM
	}
	ay = K
eN:
	ny = base.B2i32(uint32(ay) < 16777216)
	if uint32(ay) < 16777216 {
		goto eO
	}
	eg = ef
eP:
	if uint32(ay) < 16777216 {
		goto eQ
	}
	az = ay
eR:
	nz = base.B2i32(uint32(az) < 268435456)
	if uint32(az) < 268435456 {
		goto eS
	}
	eh = eg
eT:
	if uint32(az) < 268435456 {
		goto eU
	}
	aA = az
eV:
	nA = base.B2i32(uint32(aA) < 1073741824)
	if uint32(aA) < 1073741824 {
		goto eW
	}
	ei = eh
eX:
	if uint32(aA) < 1073741824 {
		goto eY
	}
	ej = aA
eZ:
	if uint32(ej) < 1073741824 {
		goto e0
	}
	iY = ei + 1
e1:
	if ej < 0 {
		goto e2
	}
	aa = iY
e3:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 32 - aa
	if uint32(aa) <= 10 {
		goto e4
	}
	if 2 <= iX {
		goto e5
	}
	cF = iW
	ek = ee
e6:
	el = aa - 11
	if el == 0 {
		goto e7
	}
	i2 = 43 - aa
	if uint32(ec) < uint32(ek) {
		goto e8
	}
	i3 = 0
e9:
	em = int32(int64(cF<<(uint(el)%32)) | int64(int32(uint32(i3)>>(uint(i2)%32))))
	en = int32(int64(K<<(uint(el)%32)) | int64(int32(uint32(cF)>>(uint(i2)%32))))
aw:
	lQ = base.F64_reinterpret_i64(base.I64_extend_i32_u(em) | base.I64_extend_i32_u(en|1072693248)<<32)
	i4 = 0
	eo = e + 20
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ep = eo + i5<<2
	eq = ep - 4
	L = *(*int32)(unsafe.Add(a, uint32(eq)))
	nE = base.B2i32(uint32(L) < 65536)
	if uint32(L) < 65536 {
		goto fa
	}
	er = i4
fb:
	if uint32(L) < 65536 {
		goto fc
	}
	aB = L
fd:
	nF = base.B2i32(uint32(aB) < 16777216)
	if uint32(aB) < 16777216 {
		goto fe
	}
	es = er
ff:
	if uint32(aB) < 16777216 {
		goto fg
	}
	aC = aB
fh:
	nG = base.B2i32(uint32(aC) < 268435456)
	if uint32(aC) < 268435456 {
		goto fi
	}
	et = es
fj:
	if uint32(aC) < 268435456 {
		goto fk
	}
	aD = aC
fl:
	nH = base.B2i32(uint32(aD) < 1073741824)
	if uint32(aD) < 1073741824 {
		goto fm
	}
	eu = et
fn:
	if uint32(aD) < 1073741824 {
		goto fo
	}
	ev = aD
fp:
	if uint32(ev) < 1073741824 {
		goto fq
	}
	i6 = eu + 1
fr:
	if ev < 0 {
		goto fs
	}
	ab = i6
ft:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 32 - ab
	if uint32(ab) <= 10 {
		goto fu
	}
	if 2 <= i5 {
		goto fv
	}
	cG = i4
	ew = eq
fw:
	ex = ab - 11
	if ex == 0 {
		goto fx
	}
	ja = 43 - ab
	if uint32(eo) < uint32(ew) {
		goto fy
	}
	jb = 0
fz:
	ey = int32(int64(cG<<(uint(ex)%32)) | int64(int32(uint32(jb)>>(uint(ja)%32))))
	ez = int32(int64(L<<(uint(ex)%32)) | int64(int32(uint32(cG)>>(uint(ja)%32))))
ax:
	lR = base.F64_reinterpret_i64(base.I64_extend_i32_u(ey) | base.I64_extend_i32_u(ez|1072693248)<<32)
	nL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eA = nL - nM + (d9-nN)<<5
	if 0 < eA {
		goto fA
	}
	mb = base.I64_reinterpret_f64(lR)
	mc = 32
	lS = lQ
	lT = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(mb)>>(uint(mc)%64)))-eA<<20)<<(uint(mc)%64) | mb&4294967295)
fB:
	lU = base.F64_div(lS, lT)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = lU
	if base.F64_le(lU, float64(2)) != 0 {
		goto fC
	}
	pp = *(*float64)(unsafe.Add(a, uint32(b)+24))
	fP = base.F64_mul(pp, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = fP
	if n != 0 {
		goto fD
	}
	lV = base.F64_neg(fP)
fE:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = lV
A:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = jd & 2146435072
	if aE == 2145386496 {
		goto fF
	}
	if l == 0 {
		goto ay
	}
	if 111149056 < uint32(aE) {
		goto ay
	}
	ps = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_le(ps, float64(2.147483647e+09)) != 0 {
		goto fG
	}
fH:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fW = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(mf)>>(uint(fW)%64)))-aE+112197632)<<(uint(fW)%64) | mf&4294967295
	pu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	pv = *(*float64)(unsafe.Add(a, uint32(b)+16))
	lY = base.F64_add(pu, base.F64_mul(pv, base.F64_reinterpret_i64(base.I64_extend_i32_u(aE-54525952)<<(uint(fW)%64))))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lY
	if base.F64_eq(lY, float64(0)) != 0 {
		goto av
	}
	N = d
	goto f
U:
	if n == 0 {
		goto au
	}
	goto av
T:
	if base.B2i32(I < E)&base.B2i32(eb <= 0) != 0 {
		goto U
	}
	if 0 <= eb {
		goto eJ
	}
	goto au
cJ:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cy = Fn28044(m, int32(int64(int32(4)<<(uint(bo)%32))+int64(int32(20))))
	a = m.M
	if cy == 0 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = int32(1) << (uint(bo) % 32)
	bp = cy
	goto cF
cG:
	base.MemoryCopy(m, bp+12, r+12, iv)
	goto cH
cI:
	nf = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, _consts[35])) = nf
	bq = d0
	goto cK
cL:
	iw = aw
	goto cM
cN:
	iz = ax
	goto cO
cP:
	bs = d2
	cB = int32(1) << (uint(iA) % 32)
	bt = aw
	goto u
cQ:
	d5 = d3
	goto cR
cS:
	d6 = d5
	goto cT
cU:
	cC = d6
	goto cV
cW:
	cD = bq
	cE = av
	goto S
cX:
	Fn28045(m, av)
	a = m.M
	cD = d7
	cE = iD
	goto S
cY:
	nk = Fn11794(m, cE, iC)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	k = nk
	goto cZ
c0:
	nm = Fn11792(m, bp, cx)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	d8 = nm
	goto c1
c2:
	no = Fn11794(m, d8, iG)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	h = no
	goto c3
c4:
	nq = Fn11794(m, cD, iH)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	e = nq
	goto c5
c7:
	if uint32(iK) < uint32(iL) {
		goto fJ
	}
	iM = 1
fK:
	eb = iM
	goto T
fJ:
	iM = -1
	goto fK
c8:
	if iO != 1048575 {
		goto V
	}
	iP = -1
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		ea = iP
		goto az
	}
	iR = J & 2146435072
	if 111149056 < uint32(iR) {
		ea = iP
		goto az
	}
	ea = int32(-1) << (uint(107-int32(uint32(iR)>>20)) % 32)
az:
	if iQ != ea {
		goto V
	}
	if base.B2i32(J == 2146435071)&base.B2i32(iQ == -1) != 0 {
		bR = r
		bS = e
		bT = d
		bU = k
		bV = h
		goto h
	}
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J&2146435072 - -1048576
	f = d
	o = iS
	p = 1
	goto b
c9:
	if bt&J == 0 {
		eF = d
		goto w
	}
	goto da
db:
	if l == 0 {
		fM = a8
		goto aA
	}
	iT = int32(uint32(J)>>20) & 2047
	if 106 < uint32(iT) {
		fM = a8
		goto aA
	}
	fM = base.F64_mul(a8, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-iT<<20)<<32))
aA:
	pl = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fM, pl)
	goto dc
eK:
	ef = 16
	goto eL
eM:
	ay = K << 16
	goto eN
eO:
	eg = ef | 8
	goto eP
eQ:
	az = ay << 8
	goto eR
eS:
	eh = eg | 4
	goto eT
eU:
	aA = az << 4
	goto eV
eW:
	ei = eh | 2
	goto eX
eY:
	ej = aA << 2
	goto eZ
e0:
	iY = 32
	goto e1
e2:
	aa = ei
	goto e3
e4:
	iZ = 11 - aa
	if uint32(ec) < uint32(ee) {
		goto fL
	}
	i0 = 0
fM:
	em = int32(int64(K<<(uint(aa+21)%32)) | int64(int32(uint32(i0)>>(uint(iZ)%32))))
	en = int32(uint32(K) >> (uint(iZ) % 32))
	goto aw
fL:
	nB = *(*int32)(unsafe.Add(a, uint32(ed-8)))
	i0 = nB
	goto fM
e5:
	i1 = ed - 8
	nC = *(*int32)(unsafe.Add(a, uint32(i1)))
	cF = nC
	ek = i1
	goto e6
e7:
	em = cF
	en = K
	goto aw
e8:
	nD = *(*int32)(unsafe.Add(a, uint32(ek-4)))
	i3 = nD
	goto e9
fa:
	er = 16
	goto fb
fc:
	aB = L << 16
	goto fd
fe:
	es = er | 8
	goto ff
fg:
	aC = aB << 8
	goto fh
fi:
	et = es | 4
	goto fj
fk:
	aD = aC << 4
	goto fl
fm:
	eu = et | 2
	goto fn
fo:
	ev = aD << 2
	goto fp
fq:
	i6 = 32
	goto fr
fs:
	ab = eu
	goto ft
fu:
	i7 = 11 - ab
	if uint32(eo) < uint32(eq) {
		goto fN
	}
	i8 = 0
fO:
	ey = int32(int64(L<<(uint(ab+21)%32)) | int64(int32(uint32(i8)>>(uint(i7)%32))))
	ez = int32(uint32(L) >> (uint(i7) % 32))
	goto ax
fN:
	nI = *(*int32)(unsafe.Add(a, uint32(ep-8)))
	i8 = nI
	goto fO
fv:
	i9 = ep - 8
	nJ = *(*int32)(unsafe.Add(a, uint32(i9)))
	cG = nJ
	ew = i9
	goto fw
fx:
	ey = cG
	ez = L
	goto ax
fy:
	nK = *(*int32)(unsafe.Add(a, uint32(ew-4)))
	jb = nK
	goto fz
fA:
	l9 = base.I64_reinterpret_f64(lQ)
	ma = 32
	lS = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(l9)>>(uint(ma)%64)))+eA<<20)<<(uint(ma)%64) | l9&4294967295)
	lT = lR
	goto fB
aB:
	f = d
	o = 0
	p = 1
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4616189618054758400
	goto A
fC:
	if n != 0 {
		goto fP
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jc == 0 {
		goto fQ
	}
	if jc != 1 {
		goto B
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nP != 0 {
		goto B
	}
	if E <= I {
		aW = r
		aX = e
		aY = d
		aZ = k
		a0 = h
		goto d
	}
	goto aB
fP:
	md = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = md
	goto A
fR:
	pn = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_lt(pn, float64(1)) != 0 {
		goto fS
	}
	po = *(*float64)(unsafe.Add(a, uint32(b)+24))
	fO = base.F64_mul(po, float64(0.5))
fT:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = fO
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_neg(fO)
	goto A
fQ:
	nO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nO&1048575 == 0 {
		goto fR
	}
	goto B
fS:
	fO = float64(0.5)
	goto fT
fD:
	lV = fP
	goto fE
aC:
	if base.B2i32(I != E)|base.B2i32(l != it)|base.B2i32(aE != eB&2146435072) != 0 {
		N = d
		goto f
	}
	l2 = *(*float64)(unsafe.Add(a, uint32(b)+24))
	fR = base.F64_sub(l2, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = fR
	jj = 0
	if base.B2i32(eB&1048575|n == jj)&base.B2i32(mi&4294967295 == 0) == jj {
		goto fU
	}
	if base.F64_lt(fR, float64(0.24999995)) != 0 {
		goto aB
	}
	N = d
	goto f
fF:
	pD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jd - 55574528
	pq = *(*float64)(unsafe.Add(a, uint32(b)+8))
	pr = *(*float64)(unsafe.Add(a, uint32(b)+16))
	lW = base.F64_add(pq, base.F64_mul(pr, float64(2.2158278651204453e+276)))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lW
	me = base.I64_reinterpret_f64(lW)
	je = base.I32_wrap_i64(int64(uint64(me) >> 32))
	if !(2090860544 <= uint32(je&2145386496)) {
		jf = je + 55574528
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = jf
		eB = jf
		mi = me
		goto aC
	}
	if pD == 9218868437227405311 {
		bR = r
		bS = e
		bT = d
		bU = k
		bV = h
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9218868437227405311
	N = d
	goto f
ay:
	pw = *(*float64)(unsafe.Add(a, uint32(b)+8))
	px = *(*float64)(unsafe.Add(a, uint32(b)+16))
	mg = 32
	lZ = base.F64_add(pw, base.F64_mul(px, base.F64_reinterpret_i64(base.I64_extend_i32_u(aE-54525952)<<(uint(mg)%64))))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lZ
	mh = base.I64_reinterpret_f64(lZ)
	eB = base.I32_wrap_i64(int64(uint64(mh) >> (uint(mg) % 64)))
	mi = mh
	goto aC
fG:
	jg = 1
	pt = *(*float64)(unsafe.Add(a, uint32(b)+24))
	jh = base.I32_trunc_sat_f64_u(pt)
	if uint32(jh) <= uint32(jg) {
		goto fV
	}
	ji = jh
fW:
	fQ = base.F64_convert_i32_u(ji)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = fQ
	if n != 0 {
		goto fX
	}
	lX = base.F64_neg(fQ)
fY:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = lX
	goto fH
fV:
	ji = jg
	goto fW
fX:
	lX = fQ
	goto fY
fZ:
	py = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_gt(py, float64(0.5000001)) != 0 {
		f = d
		o = n
		p = jk
		goto b
	}
	N = d
	goto f
fU:
	jk = 1
	if base.F64_lt(fR, float64(0.4999999)) == 0 {
		goto fZ
	}
	f = d
	o = n
	p = jk
	goto b
eF:
	f = d
	o = n
	p = ac
	goto b
eG:
	nR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if nR == 0 {
		f = d
		o = aF
		p = ac
		goto b
	}
	goto eH
eI:
	bv = eC<<2 + 16
f0:
	jm = *(*int32)(unsafe.Add(a, uint32(bv+ad)))
	jn = *(*int32)(unsafe.Add(a, uint32(bv+e)))
	if jm != jn {
		goto f1
	}
	jo = 4
	if 24 < bv+jo {
		bv = bv - jo
		goto f0
	}
	f = ad
	o = aF
	p = ac
	goto b
f1:
	if uint32(jn) <= uint32(jm) {
		ae = ad
		eD = cH
		goto v
	}
	f = ad
	o = aF
	p = ac
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eE - 1
	if I < E {
		N = ae
		goto f
	}
	eF = ae
	goto w
eE:
	f = ae
	o = n
	p = jp
	goto b
ez:
	Fn28045(m, k)
	a = m.M
	goto eA
eB:
	Fn28045(m, h)
	a = m.M
	goto ar
eC:
	Fn28045(m, e)
	a = m.M
	goto as
eD:
	Fn28045(m, N)
	a = m.M
	goto t
dd:
	Fn28045(m, k)
	a = m.M
	goto de
df:
	Fn28045(m, h)
	a = m.M
	goto X
dg:
	Fn28045(m, e)
	a = m.M
	goto Y
dh:
	Fn28045(m, r)
	a = m.M
	goto Z
di:
	Fn28045(m, f)
	a = m.M
	goto dj
dp:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	eG = *(*int32)(unsafe.Add(a, _consts[35]))
	if eG != 0 {
		goto f3
	}
	eH = Fn28044(m, 28)
	a = m.M
	if eH == 0 {
		goto f2
	}
	*(*int64)(unsafe.Add(a, uint32(eH)+4)) = 8589934593
	cI = eH
	jJ = 0
f4:
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(cI)+20)) = eI
	*(*int64)(unsafe.Add(a, uint32(cI)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57671680
	cJ = cI
	jN = 0
	cK = jJ
	jO = -1075
	cL = eI
	goto dn
f3:
	jI = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, _consts[35])) = jI
	cI = eG
	jJ = jI
	goto f4
dl:
	eJ = jK
	goto dm
do:
	n9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, _consts[35])) = n9
	aG = cK
	goto dq
dr:
	oa = Fn11792(m, aG, bw-1)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	cM = cJ
	aH = oa
	goto ab
ds:
	eN = jP
	goto dt
du:
	aI = by << 16
	goto dv
dw:
	eO = eN | 8
	goto dx
dy:
	aJ = aI << 8
	goto dz
dA:
	eP = eO | 4
	goto dB
dC:
	aK = aJ << 4
	goto dD
dE:
	eQ = eP | 2
	goto dF
dG:
	eR = aK << 2
	goto dH
dI:
	jQ = 1073741824
	goto dJ
dK:
	jR = eQ
	goto dL
dM:
	jT = bx
	goto dN
dO:
	oj = Fn11794(m, cM, jU)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	t = oj
	goto dP
dQ:
	ol = Fn11794(m, aH, eS-eM)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	g = ol
	goto dR
dT:
	op = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bB = op
	aL = bz
	goto ac
dU:
	bA = bz
	goto ad
dW:
	bC = bB<<2 + 16
f5:
	j7 = *(*int32)(unsafe.Add(a, uint32(t+bC)))
	j8 = *(*int32)(unsafe.Add(a, uint32(g+bC)))
	if j7 != j8 {
		goto f6
	}
	j9 = 4
	if 24 < bC+j9 {
		bC = bC - j9
		goto f5
	}
	goto ae
f6:
	if uint32(j8) <= uint32(j7) {
		goto ae
	}
	aM = cO
	goto j
dZ:
	C = Fn11790(m, t, 10, 0)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	mr = 0
	kg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if kg < cR {
		bH = 0
		goto l
	}
	kh = 1
	bD = cR - kh
	ki = bD << 2
	kj = C + ki
	e3 = 20
	kk = *(*int32)(unsafe.Add(a, uint32(kj+e3)))
	e4 = g + e3
	e5 = e4 + ki
	ou = *(*int32)(unsafe.Add(a, uint32(e5)))
	kl = ou + kh
	cS = base.I32_div_u_s(kk, kl)
	km = C + e3
	if uint32(kk) < uint32(kl) {
		bF = kg
		aN = bD
		goto aD
	}
	cT = km
	e6 = e4
	ms = mr
	mt = mr
f7:
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(cT))))
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(e6))))
	mu = pJ*base.I64_extend_i32_u(cS) + mt
	mv = pI - (ms + mu&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(cT))) = uint32(mv)
	kn = 4
	mw = 32
	ko = e6 + kn
	if uint32(ko) <= uint32(e5) {
		cT = cT + kn
		e6 = ko
		ms = int64(uint64(mv)>>(uint(mw)%64)) & 1
		mt = int64(uint64(mu) >> (uint(mw) % 64))
		goto f7
	}
	ov = *(*int32)(unsafe.Add(a, uint32(kj+20)))
	if ov != 0 {
		goto f8
	}
	if cR < 3 {
		goto f9
	}
	e7 = bD
	e8 = cR<<2 + 16
ga:
	ox = *(*int32)(unsafe.Add(a, uint32(C+e8-4)))
	if ox != 0 {
		bE = e7
		goto aE
	}
	kp = e7 - 1
	kq = e8 - 4
	if 24 < kq {
		e7 = kp
		e8 = kq
		goto ga
	}
	bE = kp
aE:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bE
	bF = bE
	aN = bE
aD:
	kr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if kr == bF {
		goto gb
	}
	if bF < kr {
		bH = cS
		goto l
	}
aF:
	cU = km
	mx = 0
	e9 = e4
gc:
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(cU))))
	pL = int64(*(*uint32)(unsafe.Add(a, uint32(e9))))
	my = pK - (mx + pL)
	*(*uint32)(unsafe.Add(a, uint32(cU))) = uint32(my)
	kv = 4
	kw = e9 + kv
	if uint32(kw) <= uint32(e5) {
		cU = cU + kv
		mx = int64(uint64(my)>>32) & 1
		e9 = kw
		goto gc
	}
	kx = cS + 1
	ky = aN << 2
	oy = *(*int32)(unsafe.Add(a, uint32(C+ky+20)))
	if oy != 0 {
		bH = kx
		goto l
	}
	if aN < 2 {
		fc = aN
		goto aG
	}
	fa = ky + 20
	fb = aN
gd:
	oz = *(*int32)(unsafe.Add(a, uint32(C+fa-4)))
	if oz != 0 {
		fc = fb
		goto aG
	}
	kz = fb - 1
	kA = fa - 4
	if 24 < kA {
		fa = kA
		fb = kz
		goto gd
	}
	fc = kz
aG:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fc
	bH = kx
l:
	fd = C
	fe = bH
	goto d0
f8:
	ow = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bF = ow
	aN = bD
	goto aD
f9:
	bE = bD
	goto aE
gb:
	bG = bF<<2 + 16
ge:
	ks = *(*int32)(unsafe.Add(a, uint32(C+bG)))
	kt = *(*int32)(unsafe.Add(a, uint32(g+bG)))
	if ks != kt {
		goto gf
	}
	ku = 4
	if 24 < bG+ku {
		bG = bG - ku
		goto ge
	}
	goto aF
gf:
	if uint32(kt) <= uint32(ks) {
		goto aF
	}
	bH = cS
	goto l
x:
	if c4 == 0 {
		bQ = c5
		goto ah
	}
	X = c4
	aV = c5
	goto k
aH:
	if fr < E {
		goto gg
	}
	aU = fp
	ln = fq
gh:
	if 0 < ln {
		c4 = aU
		c5 = -1
		goto x
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if oU == 0 {
		goto gi
	}
gj:
	X = aU
	aV = -1
	goto k
d1:
	fp = fd
	fq = fe
	fr = 0
	goto aH
gk:
	fp = w
	fq = aQ
	fr = s
	goto aH
ag:
	w = Fn11790(m, aO, 10, 0)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	mz = 0
	kD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if kD < cW {
		aQ = 0
		goto m
	}
	kE = 1
	bI = cW - kE
	kF = bI << 2
	kG = w + kF
	ff = 20
	kH = *(*int32)(unsafe.Add(a, uint32(kG+ff)))
	fg = g + ff
	fh = fg + kF
	oE = *(*int32)(unsafe.Add(a, uint32(fh)))
	kI = oE + kE
	cX = base.I32_div_u_s(kH, kI)
	kJ = w + ff
	if uint32(kH) < uint32(kI) {
		bK = kD
		aP = bI
		goto aI
	}
	cY = kJ
	fi = fg
	mA = mz
	mB = mz
gl:
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(cY))))
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(fi))))
	mC = pN*base.I64_extend_i32_u(cX) + mB
	mD = pM - (mA + mC&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(cY))) = uint32(mD)
	kK = 4
	mE = 32
	kL = fi + kK
	if uint32(kL) <= uint32(fh) {
		cY = cY + kK
		fi = kL
		mA = int64(uint64(mD)>>(uint(mE)%64)) & 1
		mB = int64(uint64(mC) >> (uint(mE) % 64))
		goto gl
	}
	oF = *(*int32)(unsafe.Add(a, uint32(kG+20)))
	if oF != 0 {
		goto gm
	}
	if cW < 3 {
		goto gn
	}
	fj = bI
	fk = cW<<2 + 16
gp:
	oH = *(*int32)(unsafe.Add(a, uint32(w+fk-4)))
	if oH != 0 {
		bJ = fj
		goto aJ
	}
	kM = fj - 1
	kN = fk - 4
	if 24 < kN {
		fj = kM
		fk = kN
		goto gp
	}
	bJ = kM
aJ:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bJ
	bK = bJ
	aP = bJ
aI:
	kO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if kO == bK {
		goto gq
	}
	if bK < kO {
		aQ = cX
		goto m
	}
aK:
	cZ = kJ
	mF = 0
	fl = fg
gr:
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(cZ))))
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(fl))))
	mG = pO - (mF + pP)
	*(*uint32)(unsafe.Add(a, uint32(cZ))) = uint32(mG)
	kS = 4
	kT = fl + kS
	if uint32(kT) <= uint32(fh) {
		cZ = cZ + kS
		mF = int64(uint64(mG)>>32) & 1
		fl = kT
		goto gr
	}
	kU = cX + 1
	kV = aP << 2
	oI = *(*int32)(unsafe.Add(a, uint32(w+kV+20)))
	if oI != 0 {
		aQ = kU
		goto m
	}
	if aP < 2 {
		fo = aP
		goto aL
	}
	fm = kV + 20
	fn = aP
gs:
	oJ = *(*int32)(unsafe.Add(a, uint32(w+fm-4)))
	if oJ != 0 {
		fo = fn
		goto aL
	}
	kW = fn - 1
	kX = fm - 4
	if 24 < kX {
		fm = kX
		fn = kW
		goto gs
	}
	fo = kW
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = fo
	aQ = kU
m:
	kY = cV + 1
	if s != kY {
		aO = w
		kB = aQ
		cV = kY
		goto d2
	}
	goto gk
gm:
	oG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bK = oG
	aP = bI
	goto aI
gn:
	bJ = bI
	goto aJ
gq:
	bL = bK<<2 + 16
gt:
	kP = *(*int32)(unsafe.Add(a, uint32(w+bL)))
	kQ = *(*int32)(unsafe.Add(a, uint32(g+bL)))
	if kP != kQ {
		goto gu
	}
	kR = 4
	if 24 < bL+kR {
		bL = bL - kR
		goto gt
	}
	goto aK
gu:
	if uint32(kQ) <= uint32(kP) {
		goto aK
	}
	aQ = cX
	goto m
gg:
	aR = fp
	kZ = fq
	fs = A + am
	ft = fr
gv:
	oK = int32(*(*int8)(unsafe.Add(a, uint32(fs))))
	k0 = oK - kZ - 48
	if k0 != 0 {
		c4 = aR
		c5 = k0
		goto x
	}
	oL = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if oL != 0 {
		goto aM
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if oM != 1 {
		goto aM
	}
	X = aR
	aV = base.B2i32(ft+1 < E)
	goto k
gw:
	aU = x
	ln = aT
	goto gh
aM:
	x = Fn11790(m, aR, 10, 0)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	mH = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if k1 < c0 {
		aT = 0
		goto n
	}
	k2 = 1
	bM = c0 - k2
	k3 = bM << 2
	k4 = x + k3
	fu = 20
	k5 = *(*int32)(unsafe.Add(a, uint32(k4+fu)))
	fv = g + fu
	fw = fv + k3
	oO = *(*int32)(unsafe.Add(a, uint32(fw)))
	k6 = oO + k2
	c1 = base.I32_div_u_s(k5, k6)
	k7 = x + fu
	if uint32(k5) < uint32(k6) {
		bO = k1
		aS = bM
		goto aN
	}
	c2 = k7
	fx = fv
	mI = mH
	mJ = mH
gx:
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(c2))))
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(fx))))
	mK = pR*base.I64_extend_i32_u(c1) + mJ
	mL = pQ - (mI + mK&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(c2))) = uint32(mL)
	k8 = 4
	mM = 32
	k9 = fx + k8
	if uint32(k9) <= uint32(fw) {
		c2 = c2 + k8
		fx = k9
		mI = int64(uint64(mL)>>(uint(mM)%64)) & 1
		mJ = int64(uint64(mK) >> (uint(mM) % 64))
		goto gx
	}
	oP = *(*int32)(unsafe.Add(a, uint32(k4+20)))
	if oP != 0 {
		goto gy
	}
	if c0 < 3 {
		goto gz
	}
	fy = bM
	fz = c0<<2 + 16
gA:
	oR = *(*int32)(unsafe.Add(a, uint32(x+fz-4)))
	if oR != 0 {
		bN = fy
		goto aO
	}
	la = fy - 1
	lb = fz - 4
	if 24 < lb {
		fy = la
		fz = lb
		goto gA
	}
	bN = la
aO:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bN
	bO = bN
	aS = bN
aN:
	lc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if lc == bO {
		goto gB
	}
	if bO < lc {
		aT = c1
		goto n
	}
aP:
	c3 = k7
	mN = 0
	fA = fv
gC:
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(c3))))
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(fA))))
	mO = pS - (mN + pT)
	*(*uint32)(unsafe.Add(a, uint32(c3))) = uint32(mO)
	lg = 4
	lh = fA + lg
	if uint32(lh) <= uint32(fw) {
		c3 = c3 + lg
		mN = int64(uint64(mO)>>32) & 1
		fA = lh
		goto gC
	}
	li = c1 + 1
	lj = aS << 2
	oS = *(*int32)(unsafe.Add(a, uint32(x+lj+20)))
	if oS != 0 {
		aT = li
		goto n
	}
	if aS < 2 {
		fD = aS
		goto aQ
	}
	fB = lj + 20
	fC = aS
gD:
	oT = *(*int32)(unsafe.Add(a, uint32(x+fB-4)))
	if oT != 0 {
		fD = fC
		goto aQ
	}
	lk = fC - 1
	ll = fB - 4
	if 24 < ll {
		fB = ll
		fC = lk
		goto gD
	}
	fD = lk
aQ:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = fD
	aT = li
n:
	lm = ft + 1
	if E != lm {
		aR = x
		kZ = aT
		fs = fs + 1
		ft = lm
		goto gv
	}
	goto gw
gy:
	oQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bO = oQ
	aS = bM
	goto aN
gz:
	bN = bM
	goto aO
gB:
	bP = bO<<2 + 16
gE:
	ld = *(*int32)(unsafe.Add(a, uint32(x+bP)))
	le = *(*int32)(unsafe.Add(a, uint32(g+bP)))
	if ld != le {
		goto gF
	}
	lf = 4
	if 24 < bP+lf {
		bP = bP - lf
		goto gE
	}
	goto aP
gF:
	if uint32(le) <= uint32(ld) {
		goto aP
	}
	aT = c1
	goto n
gi:
	oV = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if oV < 2 {
		X = aU
		aV = 0
		goto k
	}
	goto gj
d3:
	Fn28045(m, X)
	a = m.M
	bQ = aV
	goto ah
d4:
	Fn28045(m, g)
	a = m.M
	goto d5
d6:
	if bQ <= 0 {
		c7 = l4
		goto al
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = oY
	goto e
d7:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cL == 0 {
		af = ls
		goto e
	}
	fE = ls
	goto aj
d8:
	if cL != 0 {
		af = O
		goto e
	}
	goto ea
d9:
	if -30 <= c6 {
		goto gG
	}
	if int32(uint32(O)>>(uint(-31-c6)%32))&1 == 0 {
		af = O
		goto e
	}
	goto ai
gG:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lt = 1
	if int32(uint32(oZ)>>(uint(lt-c6)%32))&lt == 0 {
		af = O
		goto e
	}
	goto ai
ec:
	Fn28045(m, a4)
	a = m.M
	goto an
ed:
	Fn28045(m, a5)
	a = m.M
	goto ao
ee:
	Fn28045(m, a2)
	a = m.M
	goto ap
ef:
	Fn28045(m, a1)
	a = m.M
	goto eg
eh:
	Fn28045(m, a3)
	a = m.M
	P = bY
	F = bW
	G = bX
	Q = bZ
	goto c
aW:
	*(*int32)(unsafe.Add(a, uint32(F))) = P
	goto aX
aY:
	l6 = base.F64_neg(l5)
	goto aZ
}
func Fn13115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, hI, e, d2, am, d3, bK, d4, bL, bM, d5, hJ, d6, a9, bN, d7 int32
	var bO, bP, d8, hK, d9, ba, bQ, ea, bR, bS, eb, hL, ec, bb, hM, ed int32
	var hN, f, hO, hP, hQ, hR, hS, hT, ee, g, hU, bT, ef, bU, bV, eg int32
	var hV, eh, bc, ei, ej, hW, hX, ek, el, hY, em, hZ, h0, en, h1, h2 int32
	var h3, bW, h4, eo, h5, h6, h7, h8, h9, ia, ib, ic, aK, id, ie, ad int32
	var ig, ep, ih, bX, eq, er, ii, an, es, ij, aL, ik, et, ao, bd, eu int32
	var ev, il, ew, im, ex, ey, in, io, bY, bZ, ez, eA, ip, iq, ir, is int32
	var h, b0, it, j, ap, eB, l, eC, eD, b1, P, eE, ae, aq, eF, ar int32
	var eG, eH, eI, iu, eJ, iv, y, iw, b2, eK, eL, ix, aM, iy, iz, z int32
	var iA, b3, eM, eN, iB, d, v, b4, iC, c, iD, iE, k, b5, be, b6 int32
	var iF, eO, eP, iG, aN, iH, eQ, aO, iI, eR, b7, iJ, iK, b8, iL, iM int32
	var b9, eS, eT, iN, ca, cb, eU, iO, eV, eW, eX, iP, iQ, eY, iR, w int32
	var eZ, e0, cc, iS, cd, iT, e1, aP, iU, e2, ce, iV, iW, cf, iX, iY int32
	var iZ, as, cg, e3, e4, e5, i0, i1, e6, i2, i3, i4, e7, aQ, i5, e8 int32
	var ch, i6, i7, ci, i8, i9, ja, cj, e9, U, fa, fb, jb, fc, jc, fd int32
	var jd, ck, fe, ff, aR, cl, fg, fh, cm, cn, fi, fj, co, fk, bf, cp int32
	var je, jf, jg, cq, jh, fl, ji, jj, jk, jl, jm, fm, Q, fn, aS, jn int32
	var fo, cr, jo, jp, cs, jq, jr, js, ct, cu, fp, fq, fr, jt, cv, cw int32
	var fs, ft, ju, jv, jw, jx, bg, fu, fv, bh, o, A, bi, jy, jz, fw int32
	var cx, jA, jB, cy, jC, jD, jE, at, cz, fx, fy, fz, jF, fA, jG, jH int32
	var fB, cA, jI, jJ, cB, jK, jL, jM, cC, cD, fC, fD, fE, jN, fF, fG int32
	var cE, cF, fH, fI, jO, fJ, fK, cG, bj, jP, fL, jQ, jR, fM, fN, cH int32
	var cI, jS, jT, jU, bk, jV, fO, V, fP, aT, jW, fQ, cJ, jX, jY, cK int32
	var jZ, j0, j1, cL, cM, fR, fS, fT, j2, cN, cO, fU, fV, j3, j4, j5 int32
	var fW, af, j6, j7, fX, j8, j9, fY, fZ, f0, f1, ka, f2, f3, f4, au int32
	var av, bl, f5, kb, kc, kd, ke, B, kf, kg, f6, kh, ki, f7, kj, b int32
	var kk, f8, f9, ga, kl, gb, km, aU, kn, gc, ko, gd, bm, W, C, r int32
	var X, bn, Y, x, aV, kp, ge, i, kq, gf, ag, kr, cP, cQ, cR, ks int32
	var gg, aW, kt, gh, cS, ku, kv, cT, kw, kx, aw, gi, gj, bo, cU, cV int32
	var bp, cW, ky, kz, gk, aX, kA, gl, cX, kB, kC, cY, kD, kE, aY, gm int32
	var bq, gn, Z, br, cZ, ah, gp, gq, kF, gr, aZ, kG, gs, c0, kH, kI int32
	var c1, kJ, kK, ax, c2, gt, gu, gv, kL, gw, a0, kM, gx, c3, kN, kO int32
	var c4, kP, kQ, ay, gy, gz, bs, gA, c5, bt, c6, kR, kS, gB, a1, kT int32
	var gC, c7, kU, kV, c8, kW, kX, az, gD, gE, bu, gF, c9, da, gG, a2 int32
	var kY, gH, db, kZ, k0, dc, k1, k2, aA, gI, gJ, dd, gK, k3, de, df int32
	var gL, p, s, t, u, q, gM, gN, k4, a3, gO, gP, dg, k5, gQ, gR int32
	var aa, ai, bv, k6, gS, k7, k8, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, k9, la, dt, lb, lc, gT, ld, le, lf, aB, aj, aC, bw int32
	var lg, gU, bx, gV, ak, du, gW, gX, lh, li, gY, dv, gZ, g0, g1, g2 int32
	var g3, lj, by, bz, a4, g4, dw, lk, ll, g5, lm, ln, aD, lo, g6, dx int32
	var dy, dz, dA, g7, bA, g8, g9, lp, dB, ha, hb, lq, hc, lr, hd, ls int32
	var lt, dC, he, lu, hf, hg, hh, hi, lv, lw, hj, bB, bC, hk, lx, ly int32
	var hl, lz, lA, lB, hm, D, E, F, G, H, I, J, K, L, N, O int32
	var lC, dD, lD, lE, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, al, aE int32
	var aF, a5, aG, R, aH, aI, hn, lF, lG, lH, ho, dO, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, dP, lR, ab, aJ, ac, n, S, hp, a6, lS, dQ int32
	var hq, dR, dS, hr, lT, hs, bD, ht, lU, lV, T, lW, dT, hu, dU, dV int32
	var hv, lX, hw, bE, lY, dW, hx, dX, dY, hy, lZ, hz, bF, l4, l5, l6 int32
	var hA, bG, hB, l7, l8, hC, hD, l9, hE, ma, mb, a7, a8 int32
	var hF, dZ, d0, bH, bI, bJ, hG, hH, mc, md, me int64
	_, _, _ = hW, lU, l7
	d1 = 0
	hI = m.G0
	e = hI - 48
	m.G0 = e
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if d2 != 0 {
		goto ag
	}
ah:
	hN = *(*int32)(unsafe.Add(a, _consts[39]))
	f = m.T0[hN].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if f == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	hF = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hF
	*(*int64)(unsafe.Add(a, uint32(f))) = hF
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ee != 0 {
		goto aj
	}
ak:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ej
	hW = Fn13005(m, e+44, ej, l2)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	ek = 8827883
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = el
	Fn13013(m, l0, l2, 3036, 2, el, ek, 0, 9342479, e+16)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if em == 0 {
		ab = l0
		aJ = l1
		ac = l2
		n = e
		S = f
		goto j
	}
	hZ = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[hZ].(func(*base.Module, int32))(m, em)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	ab = l0
	aJ = l1
	ac = l2
	n = e
	S = f
j:
	hp = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if hp == 0 {
		goto I
	}
	a6 = hp
al:
	lS = *(*int32)(unsafe.Add(a, uint32(a6)+36))
	if lS == 0 {
		goto am
	}
an:
	ht = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	if ht != 0 {
		a6 = ht
		goto al
	}
I:
	T = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if T == 0 {
		a7 = n
		a8 = S
		goto l
	}
	lW = *(*int32)(unsafe.Add(a, uint32(T)+36))
	if lW == 0 {
		bG = T
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hu = 8657701
	if dT == hu {
		goto ao
	}
	if dT == 0 {
		goto ap
	}
	dU = dT
	dV = hu
aq:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if hv != lX {
		goto ar
	}
	hw = 1
	if hv != 0 {
		dU = dU + hw
		dV = dV + hw
		goto aq
	}
	bE = 1
q:
	if bE == 0 {
		bG = T
		goto p
	}
	lY = *(*int32)(unsafe.Add(a, uint32(T)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(lY)+8))
	hx = 9003429
	if dW == hx {
		goto as
	}
	if dW == 0 {
		goto at
	}
	dX = dW
	dY = hx
au:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if hy != lZ {
		goto av
	}
	hz = 1
	if hy != 0 {
		dX = dX + hz
		dY = dY + hz
		goto au
	}
	bF = 1
r:
	if bF == 0 {
		bG = T
		goto p
	}
	l4 = Fn13019(m, ab, T, 1)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	Fn13102(m, aJ, l4)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if hA == 0 {
		a7 = n
		a8 = S
		goto l
	}
	bG = hA
p:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = hB
	l7 = Fn13005(m, n+44, hB, ac)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	hC = 9248179
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n))) = hD
	Fn13013(m, ab, bG, 3033, 2, hD, hC, 0, 9341130, n)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if hE == 0 {
		a7 = n
		a8 = S
		goto l
	}
	ma = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[ma].(func(*base.Module, int32))(m, hE)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	a7 = n
	a8 = S
l:
	m.G0 = a7 + 48
	return a8
ag:
	am = d2
aw:
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if d3 == 0 {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	ea = 9003429
	if bQ == ea {
		goto ay
	}
	if bQ == 0 {
		goto az
	}
	bR = bQ
	bS = ea
aA:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if eb != hL {
		goto aB
	}
	ec = 1
	if eb != 0 {
		bR = bR + ec
		bS = bS + ec
		goto aA
	}
	bb = 1
s:
	if bb == 0 {
		goto t
	}
aC:
	Fn13020(m, l0, am)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
t:
	ed = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if ed != 0 {
		am = ed
		goto aw
	}
	goto ah
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d4 = 8894451
	if bK == d4 {
		goto aD
	}
	if bK == 0 {
		goto aE
	}
	bL = bK
	bM = d4
aF:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if d5 != hJ {
		goto aG
	}
	d6 = 1
	if d5 != 0 {
		bL = bL + d6
		bM = bM + d6
		goto aF
	}
	a9 = 1
u:
	if a9 != 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d7 = 8738564
	if bN == d7 {
		goto aH
	}
	if bN == 0 {
		goto aI
	}
	bO = bN
	bP = d7
aJ:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if d8 != hK {
		goto aK
	}
	d9 = 1
	if d8 != 0 {
		bO = bO + d9
		bP = bP + d9
		goto aJ
	}
	ba = 1
v:
	if ba == 0 {
		goto aC
	}
	goto t
aD:
	a9 = 1
	goto u
aE:
	a9 = 0
	goto u
aG:
	a9 = 0
	goto u
aH:
	ba = 1
	goto v
aI:
	ba = 0
	goto v
aK:
	ba = 0
	goto v
ay:
	bb = 1
	goto s
az:
	bb = 0
	goto s
aB:
	bb = 0
	goto s
a:
	return 0
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hP + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, hQ, hR, hS, 16, 0)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	a7 = e
	a8 = f
	goto l
aL:
	en = Fn12523(m, g)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if en == 0 {
		goto aM
	}
	bW = en
aN:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eo = Fn12225(m, h4, bW, -1)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[h6].(func(*base.Module, int32))(m, bW)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if eo == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eo
	ie = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ad = Fn12545(m, ie)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	if ad != 0 {
		goto aP
	}
	h = d1
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	it = m.G0
	j = it - 16
	m.G0 = j
	if l3 != 0 {
		goto aR
	}
	ap = 2
aS:
	eB = 0
	l = j + 12
	if l == eB {
		al = l0
		aE = l1
		aF = l2
		a5 = g
		aG = e
		R = f
		aH = h
		aI = j
		goto m
	}
	if b0 == 0 {
		goto aT
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if eC == 0 {
		goto aU
	}
	eD = 1
	b1 = ap | 512
	P = eB
	eE = eC
	ae = b0
	aq = d1
	eF = eD
aV:
	ar = 0
	eG = eE
aW:
	eH = eG & 255
	if eH != 0 {
		goto aX
	}
	eJ = 0
	iv = *(*int32)(unsafe.Add(a, _consts[39]))
	y = m.T0[iv].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if y == 0 {
		goto aY
	}
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	if h != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = h
	d = y
	v = eJ
	b4 = ar + ae
a1:
	iC = *(*int32)(unsafe.Add(a, _consts[39]))
	c = m.T0[iC].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if c == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(c))) = bH
	if P != 0 {
		goto a3
	}
	k = c
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&6 != 0 {
		goto a5
	}
	w = b5
a6:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch eZ - 9 {
	case 0, 1, 4, 23:
		goto a7
	default:
	case 37:
		goto a8
	case 38:
		goto a9
	}
	if ap&eD != 0 {
		cc = b1
		goto w
	}
	cd = eZ
ba:
	switch cd&255 - 46 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
		bf = w
		cp = cd
	}
J:
	switch cp&255 - 47 {
	case 0:
		goto bd
	default:
	case 17:
		goto be
	}
k:
	Fn12794(m, d)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jw != 0 {
		af = k
		goto g
	}
	jx = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = jx
bf:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	switch fu - 9 {
	case 0, 1, 4, 23:
		goto bg
	default:
		cH = fu
	case 38:
		goto bh
	}
K:
	if cH&255 == 0 {
		goto n
	}
c:
	fW = 1
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fW
	af = k
g:
	bI = -1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bI
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bI
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(d))) = bI
	dh = l0
	di = l1
	dj = l2
	dk = af
	dl = d
	dm = g
	dn = e
	do = f
	dp = h
	dq = v
	dr = l
	ds = j
L:
	k9 = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[k9].(func(*base.Module, int32))(m, dl)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	D = dh
	E = di
	F = dj
	G = dk
	H = dm
	I = dn
	J = do
	K = dp
	L = dq
	N = dr
	O = ds
f:
	if G != 0 {
		goto bj
	}
bk:
	dD = 0
	if L == dD {
		dE = D
		dF = E
		dG = F
		dH = dD
		dI = H
		dJ = I
		dK = J
		dL = K
		dM = N
		dN = O
		goto M
	}
	lD = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[lD].(func(*base.Module, int32))(m, L)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	dE = D
	dF = E
	dG = F
	dH = dD
	dI = H
	dJ = I
	dK = J
	dL = K
	dM = N
	dN = O
M:
	*(*int32)(unsafe.Add(a, uint32(dM))) = dH
	al = dE
	aE = dF
	aF = dG
	a5 = dI
	aG = dJ
	R = dK
	aH = dL
	aI = dN
m:
	hn = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	m.G0 = aI + 16
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = hn
	if aH != 0 {
		goto bl
	}
	ho = hn
bm:
	if ho != 0 {
		ab = al
		aJ = aE
		ac = aF
		n = aG
		S = R
		goto j
	}
	dO = 0
	lI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn13022(m, al, 3037, dO, a5, 8923983, lI, dO, dO)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	ab = al
	aJ = aE
	ac = aF
	n = aG
	S = R
	goto j
aj:
	g = ee
bn:
	hU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if hU == 0 {
		goto bo
	}
bp:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ei != 0 {
		g = ei
		goto bn
	}
	goto ak
bo:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ef = 8738564
	if bT == ef {
		goto bq
	}
	if bT == 0 {
		goto br
	}
	bU = bT
	bV = ef
bs:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if eg != hV {
		goto bt
	}
	eh = 1
	if eg != 0 {
		bU = bU + eh
		bV = bV + eh
		goto bs
	}
	bc = 1
x:
	if bc != 0 {
		goto aL
	}
	goto bp
bq:
	bc = 1
	goto x
br:
	bc = 0
	goto x
bt:
	bc = 0
	goto x
aM:
	h2 = Fn12689(m, 9357320)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	bW = h2
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h8 + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, h9, ia, ib, 16, 0)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK
	Fn13022(m, l0, 3037, aK, g, 8892660, aK, aK, aK)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ab = l0
	aJ = l1
	ac = l2
	n = e
	S = f
	goto j
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lK + 1
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, lL, lM, lN, 16, 0)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[lP].(func(*base.Module, int32))(m, ad)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	dP = 0
	Fn13013(m, l0, g, 3069, 2, dP, dP, dP, 9341390, e+32)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	ab = l0
	aJ = l1
	ac = l2
	n = e
	S = f
	goto j
aP:
	ep = 0
	ih = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ih != 0 {
		goto bv
	}
	an = ep
bw:
	es = an << 3
	ij = *(*int32)(unsafe.Add(a, _consts[39]))
	aL = m.T0[ij].(func(*base.Module, int32) int32)(m, es|4)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if aL == 0 {
		goto bu
	}
	if an == 0 {
		goto N
	}
	et = 0
	if an != 1 {
		goto bx
	}
	bZ = et
by:
	ez = aL + bZ<<3
	eA = *(*int32)(unsafe.Add(a, uint32(ad+bZ<<2)))
	ip = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = iq
N:
	*(*int32)(unsafe.Add(a, uint32(es+aL))) = 0
	ir = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[ir].(func(*base.Module, int32))(m, ad)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	h = aL
	goto aQ
bv:
	bX = ad + 4
	eq = ep
bz:
	er = eq + 1
	ii = *(*int32)(unsafe.Add(a, uint32(bX)))
	if ii != 0 {
		bX = bX + 4
		eq = er
		goto bz
	}
	an = er
	goto bw
bx:
	ao = aL
	bd = ad
	eu = et
bA:
	ev = *(*int32)(unsafe.Add(a, uint32(bd)))
	il = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = il
	ew = 4
	im = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+ew))) = im
	ex = 8
	ey = *(*int32)(unsafe.Add(a, uint32(bd+ew)))
	in = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+ex))) = in
	io = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = io
	bY = eu + 2
	if an&-2 != bY {
		ao = ao + 16
		bd = bd + ex
		eu = bY
		goto bA
	}
	if an&1 == 0 {
		goto N
	}
	bZ = bY
	goto by
aR:
	ap = 4
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	al = l0
	aE = l1
	aF = l2
	a5 = g
	aG = e
	R = f
	aH = h
	aI = j
	goto m
aU:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	al = l0
	aE = l1
	aF = l2
	a5 = g
	aG = e
	R = f
	aH = h
	aI = j
	goto m
bB:
	if aj != 0 {
		goto bC
	}
	bB = k
bD:
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+32))
	if bC != 0 {
		goto bE
	}
bF:
	hm = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if hm != 0 {
		bB = hm
		goto bD
	}
	dE = l0
	dF = l1
	dG = l2
	dH = k
	dI = g
	dJ = e
	dK = f
	dL = h
	dM = l
	dN = j
	goto M
bG:
	aM = Fn12688(m, ae, ar)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if aM == 0 {
		goto bH
	}
	iz = *(*int32)(unsafe.Add(a, _consts[39]))
	z = m.T0[iz].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if z == 0 {
		goto bI
	}
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = d0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	if h != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = h
	d = z
	v = aM
	b4 = ar + ae + 1
	goto a1
aX:
	if eH == 124 {
		goto bG
	}
	eI = 1
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ar+ae+eI))))
	ar = ar + eI
	eG = iu
	goto aW
aY:
	D = l0
	E = l1
	F = l2
	G = P
	H = g
	I = e
	J = f
	K = h
	L = eJ
	N = l
	O = j
	goto f
aZ:
	b2 = h
	eK = -1
bL:
	eL = eK + 1
	ix = *(*int32)(unsafe.Add(a, uint32(b2)))
	if ix != 0 {
		b2 = b2 + 8
		eK = eL
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = eL
	goto a0
bH:
	D = l0
	E = l1
	F = l2
	G = P
	H = g
	I = e
	J = f
	K = h
	L = 0
	N = l
	O = j
	goto f
bI:
	D = l0
	E = l1
	F = l2
	G = P
	H = g
	I = e
	J = f
	K = h
	L = aM
	N = l
	O = j
	goto f
bJ:
	b3 = h
	eM = -1
bM:
	eN = eM + 1
	iB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if iB != 0 {
		b3 = b3 + 8
		eM = eN
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = eN
	goto bK
h:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aC <= 0 {
		goto bN
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if lg != 6 {
		goto bO
	}
	if aC == 1 {
		by = 0
		goto O
	}
	gU = 1
	bx = aC - gU
	gV = 0
	if aC != 2 {
		goto bP
	}
	gZ = gV
	g0 = gU
bQ:
	g1 = 12
	g2 = bw + gZ*g1
	g3 = bw + g0*g1
	lj = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	*(*int32)(unsafe.Add(a, uint32(g2)+8)) = lj
	me = *(*int64)(unsafe.Add(a, uint32(g3)))
	*(*int64)(unsafe.Add(a, uint32(g2))) = me
	by = bx
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = by
	bz = by
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a4 <= bz {
		goto bR
	}
	aD = bz
bS:
	if aD <= 1 {
		goto bT
	}
	g6 = 1
	dx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dy = aD * 12
	dz = g6
	dA = 0
	g7 = aD - g6
bU:
	bA = dA + dx
	g8 = 4
	g9 = bA + g8
	lp = *(*int32)(unsafe.Add(a, uint32(g9)))
	dB = dy + dx
	ha = 8
	hb = dB - ha
	lq = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = lq
	hc = bA + ha
	lr = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = dB - g8
	ls = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(bA)))
	dC = 12
	he = dB - dC
	lu = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = lu
	*(*int32)(unsafe.Add(a, uint32(hb))) = lp
	*(*int32)(unsafe.Add(a, uint32(hd))) = lr
	*(*int32)(unsafe.Add(a, uint32(he))) = lt
	hf = 1
	hg = g7 - hf
	if dz < hg {
		dy = dy - dC
		dz = dz + hf
		dA = dA + dC
		g7 = hg
		goto bU
	}
	hh = dx
bV:
	hi = hh + aD*12
	*(*int64)(unsafe.Add(a, uint32(hi))) = 0
	*(*int32)(unsafe.Add(a, uint32(hi)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD + 1
	if v != 0 {
		goto bW
	}
bX:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if hj != 0 {
		P = k
		eE = hj
		ae = b4
		aq = aB
		eF = aj
		goto aV
	}
	goto bB
Q:
	if dt != 0 {
		goto bY
	}
bZ:
	gT = *(*int32)(unsafe.Add(a, uint32(b)))
	if gT != 0 {
		goto b0
	}
b1:
	le = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[le].(func(*base.Module, int32))(m, b)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	aB = au
	aj = av
	goto h
n:
	bJ = -1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d))) = bJ
	j6 = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[j6].(func(*base.Module, int32))(m, d)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if eF == 0 {
		goto b2
	}
	if aq != 512 {
		goto b3
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f2 = ka & 256
	f3 = base.B2i32(int32(uint32(f2)>>8) == 0)
	f4 = 512
	if f2 != 0 {
		aB = f4
		aj = f3
		goto h
	}
	au = f4
	av = f3
y:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bl == 0 {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f5 != 1 {
		goto o
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if kb != 2 {
		goto o
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if kc != 0 {
		goto o
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if kd != 0 {
		goto o
	}
	ke = *(*int32)(unsafe.Add(a, _consts[39]))
	B = m.T0[ke].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if B == 0 {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	hG = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = hG
	*(*int64)(unsafe.Add(a, uint32(B))) = hG
	kg = *(*int32)(unsafe.Add(a, _consts[39]))
	f6 = m.T0[kg].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f6
	if f6 == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = k
		dl = B
		dm = g
		dn = e
		do = f
		dp = h
		dq = v
		dr = l
		ds = j
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	ki = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ki | 16384
	aB = au
	aj = av
	goto h
a2:
	af = P
	goto g
a3:
	iE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = c
	k = P
	goto a4
R:
	Fn12794(m, d)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jT != 0 {
		goto c
	}
b4:
	jU = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = jU
b5:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	switch jV {
	case 0:
		goto n
	default:
		goto c
	case 9, 10, 13, 32:
		goto b6
	case 47:
		goto b7
	}
z:
	if cI == 0 {
		goto c
	}
	goto R
e:
	fW = -1
	goto bi
S:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = cu + 1
	fq = fp + cu*12
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = fr
	*(*int64)(unsafe.Add(a, uint32(fq))) = 1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	cv = ct
	cw = base.B2i32(jt == fr)
T:
	if cw == 0 {
		goto b8
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	switch ju {
	case 0:
		goto c
	default:
		goto k
	case 9, 10, 13, 32:
		goto b9
	}
U:
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if fn < aS {
		goto ca
	}
	if aS <= 0 {
		goto cb
	}
	if 178956970 < uint32(aS) {
		goto e
	}
	fo = 1
	cr = int32(uint32(aS+fo)>>(uint(fo)%32)) + aS
cc:
	jo = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	jp = *(*int32)(unsafe.Add(a, _consts[41]))
	cs = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, jo, cr*12)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	if cs == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = cr
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = cs
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	js = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	ct = jr
	cu = js
	fp = cs
	goto S
V:
	cm = fh
	cn = eY
W:
	if cm == 0 {
		goto cd
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	fk = co - 9
	if 23 < uint32(fk) {
		cI = co
		goto z
	}
	if int32(1)<<(uint(fk)%32)&8388627 == 0 {
		cI = co
		goto z
	}
	cm = 0
	goto W
X:
	aR = fe
	cl = ff
Y:
	if cl == 0 {
		goto ce
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	switch fg {
	case 0:
		goto c
	default:
		bf = aR
		cp = fg
		goto J
	case 9, 10, 13, 32:
		goto cf
	}
A:
	fe = ck
	ff = 1
	goto X
cg:
	fh = 1
	goto V
a5:
	be = b5
	b6 = b5 + 1
ch:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	switch iF - 9 {
	case 0, 1, 4, 23:
		goto ci
	default:
	case 38:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b1
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if iG != 46 {
		goto R
	}
	aN = b6
cj:
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch iH {
	case 0:
		goto ck
	default:
		goto c
	case 9, 10, 13, 32:
		goto cl
	case 47:
		goto cm
	}
ci:
	eO = 1
	eP = be + eO
	*(*int32)(unsafe.Add(a, uint32(d))) = eP
	be = eP
	b6 = b6 + eO
	goto ch
cm:
	ca = aN
cn:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	switch eU - 9 {
	case 0, 1, 4, 23:
		goto co
	default:
		cI = eU
		goto z
	case 38:
		goto cp
	}
ck:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eQ < aO {
		goto cq
	}
	if aO <= 0 {
		goto cr
	}
	if 178956970 < uint32(aO) {
		goto c
	}
	eR = 1
	b7 = int32(uint32(aO+eR)>>(uint(eR)%32)) + aO
cs:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iK = *(*int32)(unsafe.Add(a, _consts[41]))
	b8 = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, iJ, b7*12)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if b8 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b8
	iM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b9 = iM
	eS = b8
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b9 + 1
	eT = eS + b9*12
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eT))) = 2
	iN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iN != 0 {
		af = k
		goto g
	}
	goto n
cl:
	aN = aN + 1
	goto cj
cq:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b9 = eQ
	eS = iI
	goto ct
cr:
	b7 = 10
	goto cs
cp:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	eV = iO - 9
	if int32(1)<<(uint(eV)%32)&8388627 != 0 {
		goto cu
	}
	eW = 0
cv:
	if eW != 0 {
		goto c
	}
	eX = 0
	iP = Fn12792(m, d, c, 6, eX, eX)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if iP != 0 {
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if iR == 0 {
		goto cg
	}
	fh = 0
	goto V
co:
	ca = cb
	goto cn
cu:
	eW = base.B2i32(uint32(eV) <= 23)
	goto cv
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cc
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cd = iS
	goto ba
a8:
	cc = b1
	goto w
a9:
	cc = ap | 256
	goto w
a7:
	e0 = w + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e0
	w = e0
	goto a6
bb:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if i3 != 47 {
		goto k
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if i4 != 47 {
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e7 < aQ {
		goto cw
	}
	if aQ <= 0 {
		goto cx
	}
	if 178956970 < uint32(aQ) {
		goto e
	}
	e8 = 1
	ch = int32(uint32(aQ+e8)>>(uint(e8)%32)) + aQ
cy:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i7 = *(*int32)(unsafe.Add(a, _consts[41]))
	ci = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, i6, ch*12)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if ci == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ci
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = i9
	e9 = ci
	U = ja
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cj + 1
	fa = e9 + cj*12
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = fb
	*(*int64)(unsafe.Add(a, uint32(fa))) = 6
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if jb == fb {
		goto cA
	}
	fc = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fc
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if jc == 0 {
		ck = fc
		goto A
	}
	fd = U + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = fd
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if jd == 0 {
		ck = fd
		goto A
	}
	fe = U + 3
	ff = 0
	goto X
bc:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if iT != 47 {
		fm = w
		Q = c
		goto U
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e1 < aP {
		goto cB
	}
	if aP <= 0 {
		goto cC
	}
	if 178956970 < uint32(aP) {
		goto e
	}
	e2 = 1
	ce = int32(uint32(aP+e2)>>(uint(e2)%32)) + aP
cD:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iW = *(*int32)(unsafe.Add(a, _consts[41]))
	cf = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, iV, ce*12)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if cf == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = iY
	cg = iZ
	e3 = cf
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cg + 1
	e4 = e3 + cg*12
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = e5
	*(*int64)(unsafe.Add(a, uint32(e4))) = 6
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if i0 == e5 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if i1 == 0 {
		goto k
	}
	e6 = as + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = e6
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	bf = e6
	cp = i2
	goto J
cB:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = w
	cg = e1
	e3 = iU
	goto cE
cC:
	ce = 10
	goto cD
cw:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cj = e7
	e9 = i5
	U = w
	goto cz
cx:
	ch = 10
	goto cy
cA:
	ck = U
	goto A
ce:
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	cl = 1
	goto Y
cf:
	aR = aR + 1
	cl = 0
	goto Y
cd:
	fi = 1
	fj = cn + fi
	*(*int32)(unsafe.Add(a, uint32(d))) = fj
	cm = fi
	cn = fj
	goto W
bd:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fm = bf
	Q = jm
	goto U
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
	Fn12793(m, d)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jf != 0 {
		af = k
		goto g
	}
	jg = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = jg
cF:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	switch jh {
	case 0:
		goto n
	default:
	case 9, 10, 13, 32:
		goto cG
	}
	Fn12794(m, d)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jj != 0 {
		af = k
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(d)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	cH = jl
	goto K
cG:
	fl = cq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fl
	cq = fl
	goto cF
ca:
	jn = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	ct = fm
	cu = fn
	fp = jn
	goto S
cb:
	cr = 10
	goto cc
b8:
	fs = 1
	ft = cv + fs
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
	cv = ft
	cw = fs
	goto T
b9:
	cw = 0
	goto T
bh:
	bh = bg
cH:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+20))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	if jy == 47 {
		goto cI
	}
	if bi < A {
		goto cJ
	}
	if A <= 0 {
		goto cK
	}
	if 178956970 < uint32(A) {
		goto e
	}
	fB = 1
	cA = int32(uint32(A+fB)>>(uint(fB)%32)) + A
cL:
	jI = *(*int32)(unsafe.Add(a, uint32(o)+28))
	jJ = *(*int32)(unsafe.Add(a, _consts[41]))
	cB = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, jI, cA*12)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if cB == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cA
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cB
	jL = *(*int32)(unsafe.Add(a, uint32(d)))
	jM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cC = jL
	cD = jM
	fC = cB
cM:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cD + 1
	fD = fC + cD*12
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = fE
	*(*int64)(unsafe.Add(a, uint32(fD))) = 5
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if jN == fE {
		goto cN
	}
	fG = 0
cO:
	cE = cC
	cF = fG
Z:
	if cF == 0 {
		goto cP
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	switch jO {
	case 0:
		goto c
	default:
	case 9, 10, 13, 32:
		goto cQ
	}
aa:
	Fn12794(m, d)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jR != 0 {
		af = k
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if fN == 47 {
		bh = fM
		goto cH
	}
	cH = fN
	goto K
bg:
	fv = bg + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	bg = fv
	goto bf
ab:
	cG = fJ
	bj = fK
ac:
	if cG == 0 {
		goto cR
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	fL = jP - 9
	if 23 < uint32(fL) {
		goto aa
	}
	if int32(1)<<(uint(fL)%32)&8388627 == 0 {
		goto aa
	}
	cG = 0
	bj = bj + 1
	goto ac
cN:
	fG = 1
	goto cO
ad:
	fJ = 1
	fK = fF
	goto ab
cI:
	if bi < A {
		goto cS
	}
	if A <= 0 {
		goto cT
	}
	if 178956970 < uint32(A) {
		goto e
	}
	fw = 1
	cx = int32(uint32(A+fw)>>(uint(fw)%32)) + A
cU:
	jA = *(*int32)(unsafe.Add(a, uint32(o)+28))
	jB = *(*int32)(unsafe.Add(a, _consts[41]))
	cy = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, jA, cx*12)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if cy == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cx
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cy
	jD = *(*int32)(unsafe.Add(a, uint32(d)))
	jE = *(*int32)(unsafe.Add(a, uint32(o)+20))
	at = jD
	cz = jE
	fx = cy
cV:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cz + 1
	fy = fx + cz*12
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(fy)+8)) = fz
	*(*int64)(unsafe.Add(a, uint32(fy))) = 6
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if jF == fz {
		goto cW
	}
	fA = at + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fA
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if jG == 0 {
		fF = fA
		goto ad
	}
	fJ = 0
	fK = at + 2
	goto ab
cS:
	jz = *(*int32)(unsafe.Add(a, uint32(o)+28))
	at = bh
	cz = bi
	fx = jz
	goto cV
cT:
	cx = 10
	goto cU
cW:
	fF = at
	goto ad
cJ:
	jH = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cC = bh
	cD = bi
	fC = jH
	goto cM
cK:
	cA = 10
	goto cL
cP:
	fH = 1
	fI = cE + fH
	*(*int32)(unsafe.Add(a, uint32(d))) = fI
	cE = fI
	cF = fH
	goto Z
cQ:
	cF = 0
	goto Z
cR:
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	cG = 1
	goto ac
b7:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(V)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if fP < aT {
		goto cX
	}
	if aT <= 0 {
		goto cY
	}
	if 178956970 < uint32(aT) {
		goto c
	}
	fQ = 1
	cJ = int32(uint32(aT+fQ)>>(uint(fQ)%32)) + aT
cZ:
	jX = *(*int32)(unsafe.Add(a, uint32(V)+28))
	jY = *(*int32)(unsafe.Add(a, _consts[41]))
	cK = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, jX, cJ*12)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if cK == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = cK
	j0 = *(*int32)(unsafe.Add(a, uint32(d)))
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	cL = j0
	cM = j1
	fR = cK
c0:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = cM + 1
	fS = fR + cM*12
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(fS)+8)) = fT
	*(*int64)(unsafe.Add(a, uint32(fS))) = 5
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cN = cL
	cO = base.B2i32(j2 == fT)
ae:
	if cO == 0 {
		goto c1
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	switch j3 {
	case 0, 47:
		goto c
	default:
	case 9, 10, 13, 32:
		goto c2
	}
	Fn12794(m, d)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j5 == 0 {
		goto b4
	}
	goto c
b6:
	fO = bk + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fO
	bk = fO
	goto b5
cX:
	jW = *(*int32)(unsafe.Add(a, uint32(V)+28))
	cL = bk
	cM = fP
	fR = jW
	goto c0
cY:
	cJ = 10
	goto cZ
c1:
	fU = 1
	fV = cN + fU
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	cN = fV
	cO = fU
	goto ae
c2:
	cO = 0
	goto ae
b2:
	aB = aq
	aj = 0
	goto h
b3:
	if aq != 256 {
		goto c3
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fY = j9 & 512
	fZ = 0
	f0 = base.B2i32(int32(uint32(fY)>>9) == fZ)
	f1 = 256
	if fY == fZ {
		au = f1
		av = f0
		goto y
	}
	aB = f1
	aj = f0
	goto h
c3:
	fX = 1
	if aq != 0 {
		au = aq
		av = fX
		goto y
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = j8 & 768
	av = fX
	goto y
o:
	f7 = base.I32_div_s(f5, int32(2))
	kj = *(*int32)(unsafe.Add(a, _consts[39]))
	b = m.T0[kj].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if b == 0 {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	hH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hH
	*(*int64)(unsafe.Add(a, uint32(b))) = hH
	f8 = 3
	if f7 <= f8 {
		goto c4
	}
	f9 = f7
c5:
	ga = f9 + 1
	kl = *(*int32)(unsafe.Add(a, _consts[39]))
	gb = m.T0[kl].(func(*base.Module, int32) int32)(m, ga<<4)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gb
	if gb == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = k
		dl = b
		dm = g
		dn = e
		do = f
		dp = h
		dq = v
		dr = l
		ds = j
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aU != 0 {
		goto c6
	}
c7:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gc&256 != 0 {
		goto c8
	}
c9:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gd <= 0 {
		goto da
	}
	bm = 0
	W = bm
	C = bm
	r = bm
	X = -1
	bn = gd
	Y = bm
db:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aV = x + C*12
	kp = *(*int32)(unsafe.Add(a, uint32(aV)))
	switch kp - 1 {
	case 0:
		goto dc
	case 1:
		Z = C
		br = aV
		cZ = bn
		ah = Y
		goto B
	case 2:
		c5 = C
		bt = aV
		c6 = Y
		goto C
	case 3:
		cV = C
		bp = aV
		cW = Y
		goto D
	default:
		p = W
		s = C
		t = r
		u = X
		q = Y
	case 5:
		de = C
		df = Y
		goto E
	case 6:
		cP = C
		cQ = aV
		cR = Y
		goto F
	case 7:
		c9 = C
		da = Y
		goto G
	}
d:
	gM = s + 1
	gN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gM < gN {
		W = p
		C = gM
		r = t
		X = u
		bn = gN
		Y = q
		goto db
	}
	if q != 0 {
		goto dd
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = p
	gO = k4
de:
	if gO&7 != 0 {
		goto df
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gP&65536 == 0 {
		goto dg
	}
dh:
	dg = 1
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k5 <= 0 {
		aa = a3
		ai = dg
		goto i
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if gR&1 != 0 {
		aa = a3
		ai = dg
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR | 1
	aa = a3
	ai = dg
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k6 <= aa {
		dt = bv
		goto Q
	}
	gS = bv + aa<<4
	k7 = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = k7 | 2
	if ai == 0 {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	aB = au
	aj = av
	goto h
c4:
	f9 = f8
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU == 0 {
		goto dk
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = kn + 1
dk:
	goto c7
c8:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ko | 32768
	goto c9
da:
	a3 = 0
	gO = gc
	goto de
E:
	if r != 0 {
		goto af
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gL&65536 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gL | 65536
af:
	p = W
	s = de
	t = 1
	u = X
	q = df
	goto d
b:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dt = k3
	goto Q
G:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gG < a2 {
		goto dl
	}
	if a2 <= 0 {
		goto dm
	}
	if 134217727 < uint32(a2) {
		goto b
	}
	gH = 1
	db = int32(uint32(a2+gH)>>(uint(gH)%32)) + a2
dn:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k0 = *(*int32)(unsafe.Add(a, _consts[41]))
	dc = m.T0[k0].(func(*base.Module, int32, int32) int32)(m, kZ, db<<4)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if dc == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dc
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = k2
	gI = dc
do:
	gJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + gJ
	dd = gI + aA<<4
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = gJ
	*(*int64)(unsafe.Add(a, uint32(dd)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dd))) = r
	gK = 0
	if gK <= aA {
		p = aA
		s = c9
		t = gK
		u = aA
		q = da
		goto d
	}
	goto b
C:
	kR = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gB < a1 {
		goto dp
	}
	if a1 <= 0 {
		goto dq
	}
	if 134217727 < uint32(a1) {
		goto b
	}
	gC = 1
	c7 = int32(uint32(a1+gC)>>(uint(gC)%32)) + a1
dr:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kV = *(*int32)(unsafe.Add(a, _consts[41]))
	c8 = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, kU, c7<<4)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if c8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	kX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = kX
	gD = c8
ds:
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + gE
	bu = gD + az<<4
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = gE
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = kR
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = kS
	*(*int32)(unsafe.Add(a, uint32(bu))) = r
	gF = 0
	if az < gF {
		goto b
	}
	p = az
	s = c5
	t = gF
	u = az
	q = c6
	goto d
dt:
	c5 = ag
	bt = x + 24
	c6 = i
	goto C
du:
	c5 = i
	bt = x + 12
	c6 = i
	goto C
B:
	gp = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if gp|gq == 0 {
		goto dv
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gw < a0 {
		goto dw
	}
	if a0 <= 0 {
		goto dx
	}
	if 134217727 < uint32(a0) {
		goto b
	}
	gx = 1
	c3 = int32(uint32(a0+gx)>>(uint(gx)%32)) + a0
dy:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kO = *(*int32)(unsafe.Add(a, _consts[41]))
	c4 = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, kN, c3<<4)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if c4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c4
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = kQ
	gy = c4
dz:
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + gz
	bs = gy + ay<<4
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(bs))) = r
	gA = 0
	if ay < gA {
		goto b
	}
	p = ay
	s = Z
	t = gA
	u = ay
	q = ah
	goto d
dA:
	Z = ag
	br = x + 24
	cZ = gf
	ah = i
	goto B
dB:
	Z = i
	br = x + 12
	cZ = bn
	ah = i
	goto B
D:
	ky = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gk < aX {
		goto dC
	}
	if aX <= 0 {
		goto dD
	}
	if 134217727 < uint32(aX) {
		goto b
	}
	gl = 1
	cX = int32(uint32(aX+gl)>>(uint(gl)%32)) + aX
dE:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kC = *(*int32)(unsafe.Add(a, _consts[41]))
	cY = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, kB, cX<<4)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if cY == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cY
	kE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = kE
	gm = cY
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 1
	bq = gm + aY<<4
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = ky
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(bq))) = r | 8
	gn = 0
	if aY < gn {
		goto b
	}
	p = aY
	s = cV
	t = gn
	u = -1
	q = cW
	goto d
dG:
	cV = ag
	bp = x + 24
	cW = i
	goto D
dH:
	cV = i
	bp = x + 12
	cW = i
	goto D
F:
	ks = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gg < aW {
		goto dI
	}
	if aW <= 0 {
		goto dJ
	}
	if 134217727 < uint32(aW) {
		goto b
	}
	gh = 1
	cS = int32(uint32(aW+gh)>>(uint(gh)%32)) + aW
dK:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kv = *(*int32)(unsafe.Add(a, _consts[41]))
	cT = m.T0[kv].(func(*base.Module, int32, int32) int32)(m, ku, cS<<4)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cT
	kx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = kx
	gi = cT
dL:
	gj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + gj
	bo = gi + aw<<4
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = gj
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = ks
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bo))) = r
	if aw < cU {
		goto b
	}
	p = aw
	s = cP
	t = cU
	u = aw
	q = cR
	goto d
dc:
	if C != 0 {
		goto b
	}
	ge = 0
	if bn < 2 {
		aa = W
		ai = ge
		goto i
	}
	i = 1
	kq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	switch kq - i {
	case 0:
		goto b
	case 1:
		goto dB
	case 2:
		goto du
	case 3:
		goto dH
	default:
	case 5:
		de = i
		df = i
		goto E
	case 6:
		goto dM
	case 7:
		c9 = i
		da = i
		goto G
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gf < 3 {
		aa = W
		ai = ge
		goto i
	}
	ag = 2
	kr = *(*int32)(unsafe.Add(a, uint32(x)+24))
	switch kr - 1 {
	case 0:
		goto b
	case 1:
		goto dA
	case 2:
		goto dt
	case 3:
		goto dG
	default:
		p = W
		s = ag
		t = r
		u = X
		q = i
		goto d
	case 5:
		de = ag
		df = i
		goto E
	case 6:
	case 7:
		c9 = ag
		da = i
		goto G
	}
	cP = ag
	cQ = x + 24
	cR = i
	goto F
dM:
	cP = i
	cQ = x + 12
	cR = i
	goto F
dI:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = gg
	gi = kt
	goto dL
dJ:
	cS = 4
	goto dK
dC:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = gk
	gm = kA
	goto dF
dD:
	cX = 4
	goto dE
dv:
	if cZ != Z+1 {
		p = W
		s = Z
		t = r
		u = X
		q = ah
		goto d
	}
	if r == 0 {
		p = W
		s = Z
		t = r
		u = X
		q = ah
		goto d
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kF | 16384
	gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gr < aZ {
		goto dN
	}
	if aZ <= 0 {
		goto dO
	}
	if 134217727 < uint32(aZ) {
		goto b
	}
	gs = 1
	c0 = int32(uint32(aZ+gs)>>(uint(gs)%32)) + aZ
dP:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kI = *(*int32)(unsafe.Add(a, _consts[41]))
	c1 = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, kH, c0<<4)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c1
	kK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = kK
	c2 = c1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 1
	gt = c2 + ax<<4
	*(*int64)(unsafe.Add(a, uint32(gt)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(gt))) = 17
	if ax < 0 {
		goto b
	}
	gu = 0
	if X == -1 {
		goto dR
	}
	gv = c2 + X<<4
	kL = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = kL | 32
	p = ax
	s = Z
	t = gu
	u = -1
	q = ah
	goto d
dN:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = gr
	c2 = kG
	goto dQ
dO:
	c0 = 4
	goto dP
dR:
	p = ax
	s = Z
	t = gu
	u = -1
	q = ah
	goto d
dw:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = gw
	gy = kM
	goto dz
dx:
	c3 = 4
	goto dy
dp:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = gB
	gD = kT
	goto ds
dq:
	c7 = 4
	goto dr
dl:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = gG
	gI = kY
	goto do
dm:
	db = 4
	goto dn
dd:
	aa = p
	ai = 0
	goto i
df:
	aa = a3
	ai = 1
	goto i
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gP | 65536
	goto dh
di:
	k8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = k8 | 4
	goto dj
bY:
	lb = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[lb].(func(*base.Module, int32))(m, dt)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	goto bZ
b0:
	Fn12220(m, gT)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto b1
bN:
	bz = aC
	goto P
bO:
	bz = aC
	goto P
bP:
	ak = bw
	du = gV
dS:
	gW = ak + 12
	mc = *(*int64)(unsafe.Add(a, uint32(gW)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = mc
	gX = ak + 20
	lh = *(*int32)(unsafe.Add(a, uint32(gX)))
	li = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = li
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = lh
	gY = ak + 24
	md = *(*int64)(unsafe.Add(a, uint32(gY)))
	*(*int64)(unsafe.Add(a, uint32(gW))) = md
	dv = du + 2
	if bx&-2 != dv {
		ak = gY
		du = dv
		goto dS
	}
	if bx&1 == 0 {
		by = bx
		goto O
	}
	gZ = dv
	g0 = du + 3
	goto bQ
bR:
	if a4 <= 0 {
		goto dT
	}
	if 178956970 < uint32(a4) {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	g4 = 1
	dw = int32(uint32(a4+g4)>>(uint(g4)%32)) + a4
dU:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ll = *(*int32)(unsafe.Add(a, _consts[41]))
	g5 = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, lk, dw*12)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	if g5 == 0 {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g5
	ln = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = ln
	goto bS
dT:
	dw = 10
	goto dU
bT:
	lo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hh = lo
	goto bV
bW:
	lv = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[lv].(func(*base.Module, int32))(m, v)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto bX
bC:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	al = l0
	aE = l1
	aF = l2
	a5 = g
	aG = e
	R = f
	aH = h
	aI = j
	goto m
bE:
	hk = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if hk != 0 {
		goto dV
	}
dW:
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if hl != 0 {
		goto dX
	}
dY:
	lA = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[lA].(func(*base.Module, int32))(m, bC)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+32)) = 0
	goto bF
dV:
	lx = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[lx].(func(*base.Module, int32))(m, hk)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto dW
dX:
	Fn12220(m, hl)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto dY
bj:
	Fn12788(m, G)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto bk
bl:
	lF = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[lF].(func(*base.Module, int32))(m, aH)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ho = lH
	goto bm
dZ:
	lU = Fn13015(m, ab, a6)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto I
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hq = 8894451
	if dQ == hq {
		goto d0
	}
	if dQ == 0 {
		goto d1
	}
	dR = dQ
	dS = hq
d2:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if hr != lT {
		goto d3
	}
	hs = 1
	if hr != 0 {
		dR = dR + hs
		dS = dS + hs
		goto d2
	}
	bD = 1
H:
	if bD != 0 {
		goto dZ
	}
	goto an
d0:
	bD = 1
	goto H
d1:
	bD = 0
	goto H
d3:
	bD = 0
	goto H
ao:
	bE = 1
	goto q
ap:
	bE = 0
	goto q
ar:
	bE = 0
	goto q
as:
	bF = 1
	goto r
at:
	bF = 0
	goto r
av:
	bF = 0
	goto r
}
func Fn14004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var fO, r, b8, fP, w, fQ, b9, ca, fR, fS, s, fT, fU, fV, fW, cb int32
	var fX, cc, fY, fZ, cd, f0, f1, f2, f3, ce, f4, ao, f5, f6, cf, f7 int32
	var f8, cg, f9, ba, ga, gb, gc, ch, gd, ge, bb, ci, gf, gg, gh, bc int32
	var cj, gi, bd, gj, gk, gl, gm, ck, cl, gn, gp, ap, gq, gr, gs, be int32
	var cm, gt, gu, gv, gw, gx, cn, co, gy, aq, gz, ac, gA, gB, gC, gD int32
	var gE, gF, gG, cp, gH, gI, cq, gJ, gK, gL, gM, gN, gO, cr, gP, gQ int32
	var cs, ct, gR, gS, gT, gU, gV, gW, gX, gY, gZ, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, g0, g1, g2, cH, g3, g4, g5, bf int32
	var g6, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, b, e, bg, Y int32
	var c, f, ad, ae, ar, as, c9, da, db, dc, g, g7, g8, g9, ha, hb int32
	var dd, hc, hd, bh, at, de, df, dg, dh, he, hf, hg, di, hh, hi, hj int32
	var dj, dk, hk, hl, hm, dl, hn, dm, dn, ho, hp, hq, hr, hs, do, ht int32
	var hu, hv, hw, hx, hy, hz, hA, hB, dp, hC, hD, hE, dq, dr, hF, hG int32
	var hH, ds, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, bi, hR, hS, hT, af int32
	var ag, hU, dt, hV, hW, hX, bj, bk, du, dv, hY, bl, hZ, h0, bm, h1 int32
	var h2, h3, h4, h5, h6, au, dw, h7, h8, h9, ia, ib, ic, id, ie, bn int32
	var dx, dy, dz, ig, dA, dB, ih, ii, av, ij, x, y, ik, il, dC, im int32
	var dD, in, dE, io, ip, bo, aw, dF, dG, dH, dI, iq, ir, is, it, iu int32
	var iv, dJ, d, B, ax, iw, ix, i, dK, iy, iz, iA, bp, bq, br, iB int32
	var ay, ah, dL, N, dM, dN, dO, iC, iD, bs, bt, bu, iE, ai, dP, iF int32
	var dQ, iG, dR, dS, iH, iI, iJ, iK, iL, iM, iN, dT, dU, iO, iP, iQ int32
	var iR, iS, iT, iU, bv, bw, bx, iV, az, dV, p, by, bz, iW, dW, iX int32
	var iY, iZ, dX, dY, i0, i1, i2, bA, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, dZ, jm, jn, jo, jp int32
	var d0, jq, V, d1, d2, aA, d3, d4, d5, d6, bB, C, jr, js, jt, bC int32
	var ju, jv, jw, t, jx, jy, jz, jA, d7, jB, aB, bD, d8, jC, d9, jD int32
	var aj, ak, jE, ea, eb, Z, ec, ed, ee, ef, eg, jF, bE, eh, aC, ei int32
	var ej, jG, jH, jI, jJ, jK, ek, jL, jM, el, em, en, h, jN, bF, jO int32
	var jP, bG, jQ, jR, jS, jT, jU, q, jV, jW, bH, aD, eo, aE, ep, aF int32
	var eq, bI, er, al, jX, jY, jZ, j0, j1, bJ, j2, j3, j4, j5, j6, es int32
	var j7, j8, j9, ka, kb, et, kc, kd, ke, bK, kf, kg, kh, ki, kj, kk int32
	var kl, km, kn, eu, ko, kp, kq, kr, ks, kt, ku, kv, ev, kw, ew, ex int32
	var kx, ky, ey, kz, u, ez, eA, kA, kB, kC, kD, kE, aG, eB, eC, kF int32
	var kG, eD, eE, eF, kH, kI, kJ, kK, z, W, eG, kL, X, kM, kN, v int32
	var eH, bL, kO, kP, kQ, kR, eI, kS, kT, kU, kV, kW, bM, kX, kY, kZ int32
	var eJ, eK, k0, k1, k2, k3, bN, k4, k5, k6, bO, k7, k8, bP, k9, bQ int32
	var la, lb, lc, eL, eM, ld, le, lf, aa, lg, lh, li, lj, lk, ll, ab int32
	var eN, lm, eO, ln, lo, lp, lq, lr, ls, lt, lu, lv, eP, lw, lx, ly int32
	var lz, bR, lA, lB, eQ, lC, lD, bS, eR, eS, lE, eT, lF, lG, eU, lH int32
	var bT, lI, eV, eW, lJ, lK, eX, eY, lL, lM, lN, lO, lP, lQ, lR, bU int32
	var eZ, e0, aH, lS, aI, lT, lU, lV, lW, e1, e2, aJ, e3, lX, e4, lY int32
	var e5, bV, e6, lZ, l2, e7, l3, l4, bW, l5, l6, l7, e8, e9, l8, l9 int32
	var ma, mb, mc, fa, fb, md, fc, fd, me, mf, mg, mh, bX, fe, ff, mi int32
	var fg, mj, mk, fh, ml, fi, mm, mn, mo, am, fj, aK, mp, mq, bY, bZ int32
	var aL, b0, b1, mr, ms, mt, fk, fl, mu, mv, mw, mx, my, mz, fm, fn int32
	var aM, fo, fp, mA, mB, aN, b2, fq, b3, mC, mD, fr, mE, mF, mG, fs int32
	var mH, mI, mJ, mK, mL, mM, mN, ft, mO, mP, fu, mQ, mR, mS, mT, mU int32
	var fv, mV, mW, mX, mY, mZ, m0, fw, m1, m2, m3, m4, m5, an, b4, fx int32
	var m6, m7, m8, m9, fy, aO, na, b5, aP, nb, fz, fA, nc, nd, ne, nf int32
	var ng, nh, ni, fB, aQ, nj, j, k, l, n, o, D, E, F, G, H int32
	var I, J, O, P, A, K, L, Q, nk, nl, fC, nm, aR, aS int32
	var nn, fD, fE, fF, fG, fH, b6, fI, fJ, aT, aU, no, np, nq, nr, ns int64
	var nt, nu, nv, nw, nx, ny, nz, R, aV, aW, aX, aY, aZ, a0, a1, fK int64
	var S, fL, T, a2, a3, a4, a5, a6, a7, a8, fM, U, fN, a9, nA, nB int64
	var nC, nD, b7 int64
	_, _, _, _, _, _ = gD, gN, h3, lI, m7, ne
	fO = m.G0
	r = fO - 48
	m.G0 = r
	b8 = -1
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if fP == 1 {
		aR = b8
		aS = r
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15013(m)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	if ca == b9 {
		goto ar
	}
	s = ca
as:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fT + 1
	fU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fU != 0 {
		goto F
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if fV == 0 {
		goto F
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if fW != 0 {
		goto G
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if cb != 0 {
		ao = cb
		goto at
	}
F:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if fX&8 != 0 {
		goto G
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cc == 0 {
		goto au
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cc)+24))
	f2 = m.T0[f1].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	ce = f2
av:
	if ce == 0 {
		aR = b8
		aS = r
		goto t
	}
G:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ao = f4
at:
	switch ao {
	case 0:
		goto aw
	default:
	case 4:
		goto H
	}
	cu = l0 + 176
	cv = l0 + 112
	cw = l0 + 2032
	cx = l0 + 132
	cy = l0 + 108
	cz = l0 + 116
	cA = l0 + 148
	cB = l0 + 12
	cC = l0 + 172
	cD = l0 + 104
	cE = l0 + 100
	cF = l0 + 60
	cG = l0 + 4
	switch ao - 2 {
	case 0:
		goto ax
	case 1:
		cI = cE
		cJ = cy
		cK = cB
		cL = cD
		cM = cF
		cN = cw
		cO = cx
		cP = cC
		cQ = cG
		cR = cu
		cS = cv
		cT = cz
		cU = cA
		goto I
	default:
	}
	if ao == 1 {
		goto ay
	}
az:
	Fn15026(m)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	Fn15027(m, 8981463, 504, 8819317)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	cH = 0
	Fn13998(m, l0, 80, 256, cH, cH)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
aA:
	Fn15026(m)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	Fn15027(m, 8981463, 505, 8819317)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	bf = 0
	Fn15028(m, 20, 786689, bf, bf)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	D = l0
	E = l1
	F = bf
	G = r
	H = s
	I = w
e:
	J = D
	O = E
	P = F
	A = -1
	K = G
	L = H
	Q = I
f:
	nk = *(*int32)(unsafe.Add(a, uint32(J)+136))
	*(*int32)(unsafe.Add(a, uint32(J)+136)) = nk - 1
	Fn14500(m, P)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if L == 0 {
		aR = A
		aS = K
		goto t
	}
	if O != 0 {
		goto aB
	}
	fC = 4098
aC:
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, Q, fC, A)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	aR = A
	aS = K
t:
	m.G0 = aS + 48
	return aR
a:
	return 0
ar:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+176))
	s = fS
	goto as
au:
	Fn15026(m)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	Fn15027(m, 8988676, 563, 8621878)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cd = 0
	Fn15028(m, 20, 188, cd, cd)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	ce = 0
	goto av
b:
	D = j
	E = k
	F = 0
	G = l
	H = n
	I = o
	goto e
J:
	b = l0
	e = l1
	bg = c8
	Y = cV
	c = r
	f = s
	ad = cW
	ae = cX
	ar = cY
	as = cZ
	c9 = c0
	da = c1
	db = c2
	dc = c3
	g = w
	g7 = c4
	g8 = c5
	g9 = c6
	ha = c7
K:
	if bg == 0 {
		goto aD
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dD
	in = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if dE == dD {
		goto aE
	}
	bo = dE
aF:
	aw = *(*int32)(unsafe.Add(a, uint32(as)))
	if aw != 0 {
		goto aG
	}
	dF = 9362
aH:
	if aw != 0 {
		goto aI
	}
	dG = 9364
aJ:
	if aw != 0 {
		goto aK
	}
	dH = 9366
aL:
	if aw != 0 {
		goto aM
	}
	dI = 9368
aN:
	iq = *(*int32)(unsafe.Add(a, uint32(da)))
	if iq != 0 {
		goto aO
	}
l:
	ir = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch ir {
	case 0:
		goto aP
	case 1:
		goto L
	case 2:
		goto aQ
	default:
	}
	Fn15026(m)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	Fn15027(m, 8981463, 731, 8819312)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	fw = 0
	Fn13998(m, b, 80, 786691, fw, fw)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
I:
	cV = cI
	cW = cJ
	cX = cK
	cY = cL
	cZ = cM
	c0 = cN
	c1 = cO
	c2 = cP
	c3 = cQ
	c4 = cR
	c5 = cS
	c6 = cT
	c7 = cU
	c8 = 0
	goto J
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l1
	if s == 0 {
		goto M
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if f5 == 0 {
		goto m
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if f6 == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(cf)+116))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+40)))
	if f8&8 != 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg < 772 {
		goto m
	}
	if cg != 65536 {
		goto M
	}
m:
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, w, 16, 1)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
M:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+116))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+40)))
	if gc&8 != 0 {
		goto aR
	}
	if ba&-256 == 768 {
		goto u
	}
	Fn15026(m)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	Fn15027(m, 8981463, 424, 8819317)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	bc = 0
	cj = -1
	Fn13998(m, l0, cj, 786691, bc, bc)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	J = l0
	O = l1
	P = bc
	A = cj
	K = r
	L = s
	Q = w
	goto f
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto H
u:
	bd = 0
	gj = Fn13489(m, l0, 9, bd, ba, bd)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj == 0 {
		goto aS
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if gp == 0 {
		goto aT
	}
aU:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aq
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if gz == aq {
		goto aV
	}
aW:
	cr = 1
aX:
	if cr == 0 {
		goto aY
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gS != 0 {
		goto N
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if gT != 0 {
		goto N
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if gU == 0 {
		goto aZ
	}
N:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if gV == 0 {
		goto O
	}
aZ:
	gW = Fn14037(m, l0)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if gW == 0 {
		j = l0
		k = l1
		l = r
		n = s
		o = w
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if gY != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 1
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 3
	cI = l0 + 100
	cJ = l0 + 108
	cK = l0 + 12
	cL = l0 + 104
	cM = l0 + 60
	cN = l0 + 2032
	cO = l0 + 132
	cP = l0 + 172
	cQ = l0 + 4
	cR = l0 + 176
	cS = l0 + 112
	cT = l0 + 116
	cU = l0 + 148
	goto I
aR:
	ch = ba & 65280
	if ch == 65024 {
		goto u
	}
	if base.B2i32(l1 == 0)&base.B2i32(ch == 256) != 0 {
		goto u
	}
	Fn15026(m)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	Fn15027(m, 8981463, 419, 8819317)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bb = 0
	ci = -1
	Fn13998(m, l0, ci, 786691, bb, bb)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	J = l0
	O = l1
	P = bb
	A = ci
	K = r
	L = s
	Q = w
	goto f
aS:
	Fn15026(m)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	Fn15027(m, 8981463, 430, 8819317)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	ck = -1
	cl = 0
	Fn13998(m, l0, ck, 786691, cl, cl)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	J = l0
	O = l1
	P = bd
	A = ck
	K = r
	L = s
	Q = w
	goto f
aT:
	ap = Fn14499(m)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if ap == 0 {
		goto a2
	}
	gu = Fn14501(m, ap, 16384)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ap
	goto aU
a2:
	Fn15026(m)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	Fn15027(m, 8981463, 436, 8819317)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	be = 0
	cm = -1
	Fn13998(m, l0, cm, 786691, be, be)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	J = l0
	O = l1
	P = be
	A = cm
	K = r
	L = s
	Q = w
	goto f
a3:
	Fn15026(m)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn15027(m, 8981463, 440, 8819317)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	cn = -1
	co = 0
	Fn13998(m, l0, cn, 786691, co, co)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	J = l0
	O = l1
	P = ap
	A = cn
	K = r
	L = s
	Q = w
	goto f
aV:
	ac = Fn14296(m, 23331164)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if ac != 0 {
		goto a4
	}
a5:
	gD = Fn14297(m, ac)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	Fn15027(m, 8988676, 5588, 8609464)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	cp = 0
	Fn15028(m, 20, 524295, cp, cp)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	cr = 0
	goto aX
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cq = Fn14319(m, ac, gI)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cq
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+44))
	gN = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, gK, cq)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto aW
a4:
	gB = Fn14317(m, ac, 117, 1, 0)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if 0 < gB {
		goto a6
	}
	goto a5
aY:
	Fn15026(m)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	Fn15027(m, 8981463, 462, 8819317)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	cs = -1
	ct = 0
	Fn13998(m, l0, cs, 786691, ct, ct)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	J = l0
	O = l1
	P = aq
	A = cs
	K = r
	L = s
	Q = w
	goto f
a0:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if gZ != 0 {
		goto O
	}
	goto a1
ax:
	cV = cE
	cW = cy
	cX = cB
	cY = cD
	cZ = cF
	c0 = cw
	c1 = cx
	c2 = cC
	c3 = cG
	c4 = cu
	c5 = cv
	c6 = cz
	c7 = cA
	c8 = 1
	goto J
ay:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if g0 != 0 {
		goto aA
	}
	goto az
v:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 3
	bg = 0
	goto K
P:
	m5 = m.G0
	an = m5 - 16
	m.G0 = an
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(b4)+368)) = 1000000
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+360)) = b7
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+352)) = fx
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(an))) = b7
	m7 = Fn14304(m, m6, 45, fx, an)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+940))
	fy = *(*int32)(unsafe.Add(a, uint32(m9)+276))
	aO = *(*int32)(unsafe.Add(a, uint32(fy)))
	if aO != 0 {
		goto a7
	}
a8:
	if aO != 0 {
		goto a9
	}
ba:
	m.G0 = an + 16
	goto v
bb:
	m2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+116))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3)+40)))
	if m4&8 == 0 {
		goto v
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 4
	J = b
	O = e
	P = 0
	A = 1
	K = c
	L = f
	Q = g
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	bg = 1
	goto K
aD:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if dd == 0 {
		goto bc
	}
	bh = dd
bd:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto be
	}
	de = 9354
bf:
	if at != 0 {
		goto bg
	}
	df = 9356
bh:
	if at != 0 {
		goto bi
	}
	dg = 9358
bj:
	if at != 0 {
		goto bk
	}
	dh = 9360
h:
	he = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch he {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto R
	case 3:
		goto bn
	default:
	}
	x = 951
	y = 786691
d:
	Fn15026(m)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	Fn15027(m, 8981463, x, 8819292)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	dC = 0
	Fn13998(m, b, 80, y, dC, dC)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
bc:
	hc = *(*int32)(unsafe.Add(a, uint32(dc)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+176))
	bh = hd
	goto bd
be:
	de = 9353
	goto bf
bg:
	df = 9355
	goto bh
bi:
	dg = 9357
	goto bj
bk:
	dh = 9359
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = 3
	goto h
n:
	Fn15955(m, c+12)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	x = av
	y = 786691
	goto d
T:
	dz = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, b, dy)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dz
	switch dz {
	case 0:
		goto bo
	case 1:
		goto Q
	case 2:
		goto bp
	case 3:
		goto w
	case 4, 5, 6:
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	default:
		goto h
	}
R:
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	bi = *(*int32)(unsafe.Add(a, uint32(hQ)+116))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+40)))
	if hR&8 == 0 {
		au = bi
		goto U
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hS == 0 {
		au = bi
		goto U
	}
	hT = m.G0
	af = hT - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+940))
	nn = *(*int64)(unsafe.Add(a, uint32(ag)+360))
	if nn != 0 {
		goto bq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ag)+376))
	if dt != 0 {
		goto br
	}
	bj = 1000000
	bk = ag
bs:
	*(*int32)(unsafe.Add(a, uint32(bk)+368)) = bj
	du = bj
	dv = bk
bt:
	fD = Fn16118(m)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	fE = fD + base.I64_extend_i32_u(du)*1000
	if uint64(fE) < uint64(fD) {
		goto bu
	}
	fF = fE
bv:
	*(*int64)(unsafe.Add(a, uint32(dv)+360)) = fF
	bl = 0
	if b == bl {
		bm = bl
		goto V
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if hZ != 0 {
		bm = bl
		goto V
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bm = h0
V:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+940))
	fG = *(*int64)(unsafe.Add(a, uint32(h1)+360))
	fH = fG + 999
	if uint64(fH) < uint64(fG) {
		goto bw
	}
	b6 = fH
bx:
	fI = 1000000000
	fJ = base.I64_div_u_s(b6, fI)
	*(*int64)(unsafe.Add(a, uint32(af))) = fJ
	h2 = base.I32_div_u_s(base.I32_wrap_i64(b6-fJ*fI), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(h2)
	h3 = Fn14304(m, bm, 45, 0, af)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	m.G0 = af + 16
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+116))
	au = h6
U:
	dw = *(*int32)(unsafe.Add(a, uint32(g9)))
	if base.B2i32(dw != 39)&base.B2i32(dw != 18) == 0 {
		goto by
	}
	ic = *(*int32)(unsafe.Add(a, uint32(au)+52))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	bn = id
W:
	if bn <= 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(ar))) = dx
	*(*int32)(unsafe.Add(a, uint32(Y))) = 3
	dy = dx
	goto T
bm:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dl = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, b, hm)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dl
	switch dl {
	case 0:
		goto bz
	case 1:
		goto Q
	case 2:
		goto bA
	case 3:
		goto w
	case 4, 5, 6:
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	default:
	}
bB:
	hq = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, b, c+44, c+40)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if hq == 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hs == -1 {
		goto S
	}
	do = 885
	ht = *(*int32)(unsafe.Add(a, uint32(db)))
	hu = Fn15943(m, c+12, ht)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu == 0 {
		av = do
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+116))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+44))
	hA = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, b, c+12, hw)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if hA == 0 {
		av = do
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dp == 0 {
		goto bC
	}
	hC = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, b, c+12)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	switch hC {
	case 0:
		goto bD
	default:
	case 2:
		goto bE
	}
bC:
	ds = 910
	hI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+116))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+48))
	hM = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, b, c+12, hI)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM == 0 {
		av = ds
		goto n
	}
	hO = Fn15947(m, c+12)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO == 0 {
		av = ds
		goto n
	}
	goto R
bl:
	if bh != 0 {
		goto bF
	}
bG:
	hi = m.T0[de].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	switch hi {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		goto w
	default:
		goto h
	}
bn:
	hf = *(*int32)(unsafe.Add(a, uint32(ar)))
	dy = hf
	goto T
bF:
	hg = *(*int32)(unsafe.Add(a, uint32(as)))
	if hg != 0 {
		goto bJ
	}
	di = 4097
bK:
	m.T0[bh].(func(*base.Module, int32, int32, int32))(m, hb, di, 1)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto bG
bJ:
	di = 8193
	goto bK
bH:
	dj = 256
	dk = 847
	hk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hk == 0 {
		x = dk
		y = dj
		goto d
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hl == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	x = dk
	y = dj
	goto d
bI:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	goto h
bA:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 2
	goto bB
bz:
	dm = 256
	dn = 855
	ho = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ho == 0 {
		x = dn
		y = dm
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hp == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	x = dn
	y = dm
	goto d
bE:
	Fn15955(m, c+12)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto S
bD:
	Fn15955(m, c+12)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	dq = 256
	dr = 894
	hF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hF == 0 {
		x = dr
		y = dq
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hG == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	x = dr
	y = dq
	goto d
bq:
	hU = *(*int32)(unsafe.Add(a, uint32(ag)+368))
	du = hU
	dv = ag
	goto bt
br:
	hV = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, b, 0)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+940))
	bj = hV
	bk = hX
	goto bs
bu:
	fF = -1
	goto bv
bw:
	b6 = -1
	goto bx
by:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+40)))
	if h7&8 != 0 {
		goto bL
	}
	ia = Fn14035(m, b, 20)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	bn = ia
	goto W
bL:
	h8 = Fn14028(m, b, 20)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	bn = h8
	goto W
bp:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto h
bo:
	dA = 256
	dB = 931
	ih = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ih == 0 {
		x = dB
		y = dA
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ii == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	x = dB
	y = dA
	goto d
aE:
	io = *(*int32)(unsafe.Add(a, uint32(dc)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+176))
	bo = ip
	goto aF
aG:
	dF = 9361
	goto aH
aI:
	dG = 9363
	goto aJ
aK:
	dH = 9365
	goto aL
aM:
	dI = 9367
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	*(*int32)(unsafe.Add(a, uint32(c9))) = 1
	goto l
bM:
	mW = *(*int32)(unsafe.Add(a, uint32(ae)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+116))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+40)))
	if mY&8 != 0 {
		goto P
	}
	goto v
aQ:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fu = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, b, mP)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fu
	switch fu {
	case 0:
		goto bN
	case 1, 3:
		goto bM
	case 2:
		goto bO
	case 4, 5, 6:
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	default:
		goto l
	}
L:
	lx = *(*int32)(unsafe.Add(a, uint32(ae)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+116))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ly)+40)))
	if lz&8 != 0 {
		goto bP
	}
	aH = c + 40
	lS = m.G0
	aI = lS - 16
	m.G0 = aI
	lT = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if lT == 257 {
		goto bQ
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+600))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	e2 = lW - e1
	if e2 != 0 {
		goto bR
	}
bS:
	me = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mf = *(*int32)(unsafe.Add(a, uint32(me)+4))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	if mg == 20 {
		goto bT
	}
bU:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mm = *(*int32)(unsafe.Add(a, uint32(fi)+116))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm)+40)))
	if mn&8 != 0 {
		goto bV
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+604))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if fj < 772 {
		aK = am
		goto x
	}
	if fj == 65536 {
		aK = am
		goto x
	}
	if am == 4 {
		goto y
	}
	if am == 24 {
		goto y
	}
	aK = am
x:
	if aK != 2 {
		goto bW
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(bZ) < 38 {
		b0 = bY
		b1 = bZ
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	nA = *(*int64)(unsafe.Add(a, uint32(aL)+6))
	nB = *(*int64)(unsafe.Add(a, uint32(aL+14)))
	nC = *(*int64)(unsafe.Add(a, uint32(aL+22)))
	nD = *(*int64)(unsafe.Add(a, uint32(aL+30)))
	if nA^1252452481681400271|(nB^-7946490362929078850)|(nC^6813026469335376578|(nD^-7191218599241343481)) == 0 {
		goto y
	}
	b0 = bY
	b1 = bZ
X:
	mr = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ms = Fn13425(m, b, mr, b1+4)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if ms == 0 {
		goto Y
	}
y:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if fl != 0 {
		goto bX
	}
	fm = fk
bY:
	*(*int32)(unsafe.Add(a, uint32(aH))) = fm
bZ:
	aM = 1
z:
	m.G0 = aI + 16
	fo = aM
b0:
	if fo == 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(c9))) = fp
	mA = *(*int32)(unsafe.Add(a, uint32(g7)))
	mB = *(*int32)(unsafe.Add(a, uint32(db)))
	aN = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	b2 = mA - aN
	fq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b3 = b2 + fq
	if b3 < fp {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b3
	if uint32(b3) < uint32(b2) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN + b2
	mI = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, b, c+12)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	switch mI {
	case 0:
		goto b3
	case 1:
		goto bb
	case 2:
		goto b4
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto l
aP:
	is = *(*int32)(unsafe.Add(a, uint32(ae)))
	it = *(*int32)(unsafe.Add(a, uint32(is)+116))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(it)+40)))
	if iu&8 != 0 {
		goto b5
	}
	eG = c + 44
	kL = m.G0
	X = kL - 16
	m.G0 = X
	kM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	v = *(*int32)(unsafe.Add(a, uint32(kN)+4))
Z:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(eH) <= 3 {
		goto b6
	}
b7:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k7 != 0 {
		goto b8
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if k9 == 1 {
		aa = bP
		goto i
	}
	if bP&255 != 0 {
		aa = bP
		goto i
	}
	bQ = 0
	la = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if la != 0 {
		aa = bQ
		goto i
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if lb != 0 {
		aa = bQ
		goto i
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if lc != 0 {
		aa = bQ
		goto i
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if eM == eL {
		goto Z
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+36))
	le = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[eM].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, ld, 22, v, 4, kM, le)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	goto Z
aa:
	if eN == 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	if bo != 0 {
		goto b9
	}
ca:
	lo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lp = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, b, lo)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if lp == 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+600))
	ls = m.T0[dF].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if uint32(ls) < uint32(lr) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	goto L
b5:
	iv = m.G0
	dJ = 320
	d = iv - dJ
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b)+940))
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(B)+344)) = aT
	*(*int64)(unsafe.Add(a, uint32(B)+336)) = aT
	*(*int64)(unsafe.Add(a, uint32(B)+328)) = aT
	*(*int64)(unsafe.Add(a, uint32(B)+320)) = aT
	ax = B + dJ
cc:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	dK = 0
cd:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+940))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+272))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iA
	bp = d + 48
	bq = 0
	if bp == bq {
		ay = bq
		goto ab
	}
	br = *(*int32)(unsafe.Add(a, uint32(bp)))
	if br == 0 {
		ay = bq
		goto ab
	}
	iB = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(bp))) = iB
	ay = br
ab:
	if ay == 0 {
		goto o
	}
	ah = ay
ce:
	dL = 0
	N = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(N)+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+940))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+268)))
	if uint32(dO) <= uint32(dM) {
		dV = dL
		goto ac
	}
	if dO != 1 {
		goto p
	}
	if dM != 0 {
		goto p
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if iC == 0 {
		goto p
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if iD != 23 {
		goto p
	}
	bs = d + 48
	bt = 0
	if bs == bt {
		ai = bt
		goto ad
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bu == 0 {
		ai = bt
		goto ad
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(bs))) = iE
	ai = bu
ad:
	if ai == 0 {
		goto ae
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(dP)+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+940))
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(dQ)+268)))
	if iF != iG {
		goto ae
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+272))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS != 0 {
		goto cf
	}
cg:
	iI = *(*int32)(unsafe.Add(a, uint32(N)+32))
	Fn15908(m, iI, 8978793, 109)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(N)+36))
	Fn15908(m, iK, 8978793, 110)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	Fn15908(m, N, 8978793, 111)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	Fn13414(m, ah)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	p = dP
	by = ai
	bz = dL
ch:
	iW = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if iW != 0 {
		goto o
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+940))
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(dW)+268)))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	if (bz^-1)&base.B2i32(iX != iY) != 0 {
		goto o
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+272))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if dY != 0 {
		goto ci
	}
cj:
	i1 = Fn14029(m, b, p)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 == 0 {
		goto ck
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bA == 0 {
		goto af
	}
	if bA == 0 {
		goto af
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	base.MemoryCopy(m, i4+i5+12, i6, bA)
af:
	i7 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Fn15908(m, i7, 8978793, 109)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	Fn15908(m, i9, 8978793, 110)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	Fn15908(m, p, 8978793, 111)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	Fn13414(m, by)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if bz != 0 {
		goto cl
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iZ
ag:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ey
	kz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	u = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	if ey == 257 {
		goto cn
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+320)))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+324))
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(kE)
	eB = int32(uint32(aG) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(eB)
	eC = int32(uint32(aG) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eC)
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+329)))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(kF)
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+328)))
	*(*uint8)(unsafe.Add(a, uint32(u)+11)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(eB)
	*(*uint8)(unsafe.Add(a, uint32(u)+9)) = uint8(eC)
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(eD)
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(eD)
	*(*uint8)(unsafe.Add(a, uint32(u)+5)) = uint8(kG)
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(ax))) = a9
	eE = 1
	eF = *(*int32)(unsafe.Add(a, uint32(b)+940))
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+268)))
	kI = kH + eE
	*(*uint16)(unsafe.Add(a, uint32(eF)+268)) = uint16(kI)
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kK + 12
	W = eE
j:
	m.G0 = d + 320
	eN = W
	goto aa
co:
	W = 0
	goto j
c:
	if z < -1 {
		goto cc
	}
	goto co
ah:
	z = -3
	goto c
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 257
	kw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = 1
	ex = kw - ew
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ex
	kx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ky + ew
	goto ag
g:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ev
	W = ev
	goto j
ck:
	kq = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Fn15908(m, kq, 8978793, 109)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(p)+36))
	Fn15908(m, ks, 8978793, 110)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	Fn15908(m, p, 8978793, 111)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	Fn13414(m, by)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto g
q:
	kd = Fn14029(m, b, d+8)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if kd == 0 {
		goto g
	}
	if t == 0 {
		goto ai
	}
	bK = 0
	kf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	kj = m.T0[ki].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, bK, kg+bC+12, t, bK, d+4)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj <= 0 {
		goto cq
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kl == t {
		goto ai
	}
	Fn15026(m)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	Fn15027(m, 8978793, 972, 8848885)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	eu = 0
	Fn13998(m, b, 47, 271, eu, eu)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto g
cr:
	Fn15026(m)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	Fn15027(m, 8978793, 937, 8848885)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	et = 0
	Fn13998(m, b, 10, 244, et, et)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto g
o:
	je = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+72))
	jg = m.T0[jf].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, d+47, i, 12, 0, d+4)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg <= 0 {
		goto cs
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	if ji == 20 {
		goto ct
	}
	jn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jn != 12 {
		goto cu
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(V)
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	aA = 8
	d3 = d1 | d2<<(uint(aA)%32)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(d3)
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bB = 16
	C = d4 | (d5<<(uint(aA)%32) | d6<<(uint(bB)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	bC = jr | (js<<(uint(aA)%32) | jt<<(uint(bB)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bC
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	t = ju | (jv<<(uint(aA)%32) | jw<<(uint(bB)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	jx = *(*int32)(unsafe.Add(a, uint32(b)+2800))
	jy = *(*int32)(unsafe.Add(a, uint32(b+jx*40)+2824))
	if uint32(jy) < uint32(t) {
		goto cv
	}
	aB = d3 & 65535
	bD = *(*int32)(unsafe.Add(a, uint32(b)+940))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+268)))
	if aB == d8 {
		bJ = dK
		goto aj
	}
	if d8 != 1 {
		goto cw
	}
	if aB != 0 {
		goto cx
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if jC == 0 {
		goto cy
	}
	if V&255 != 1 {
		goto cz
	}
	d9 = 1
	jD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if jD == 23 {
		bJ = d9
		goto aj
	}
	aj = d9
r:
	ak = 0
	if uint32(C) < uint32(t+bC) {
		z = ak
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+319)) = uint8(d1)
	*(*uint8)(unsafe.Add(a, uint32(d)+318)) = uint8(d2)
	jE = *(*int32)(unsafe.Add(a, uint32(bD)+272))
	ea = d + 312
	eb = *(*int32)(unsafe.Add(a, uint32(jE)))
	if eb == 0 {
		goto cA
	}
	Z = eb
cB:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if ed == ec {
		ee = ec
		goto cC
	}
	no = *(*int64)(unsafe.Add(a, uint32(Z)))
	np = *(*int64)(unsafe.Add(a, uint32(ea)))
	if no != np {
		Z = ed
		goto cB
	}
	ee = Z
cC:
	nq = *(*int64)(unsafe.Add(a, uint32(Z)))
	nr = *(*int64)(unsafe.Add(a, uint32(ea)))
	if nq == nr {
		goto cD
	}
	ef = ee
cE:
	eg = ef
cF:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+940))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(jF)+268)))
	if uint32(aB) <= uint32(bE) {
		goto A
	}
	eh = base.B2i32(t == C)
	if base.B2i32(eg != 0)&eh != 0 {
		goto A
	}
	if uint32(bE+10) < uint32(aB) {
		goto A
	}
	if bE != 0 {
		goto ak
	}
	if aj&255 != 20 {
		goto ak
	}
A:
	if t == 0 {
		goto ah
	}
	aC = t
cG:
	ei = 256
	if uint32(ei) <= uint32(aC) {
		goto cH
	}
	ej = aC
cI:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	jI = m.T0[jH].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, 0, d+48, ej, 0, d+308)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI <= 0 {
		z = ak
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d)+308))
	ek = aC - jK
	if ek != 0 {
		aC = ek
		goto cG
	}
	goto ah
ac:
	p = N
	by = ah
	bz = dV
	goto ch
cJ:
	dV = 1
	goto ac
ae:
	goto cJ
p:
	dT = *(*int32)(unsafe.Add(a, uint32(dN)+272))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU != 0 {
		goto cK
	}
cL:
	iP = *(*int32)(unsafe.Add(a, uint32(N)+32))
	Fn15908(m, iP, 8978793, 109)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(N)+36))
	Fn15908(m, iR, 8978793, 110)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	Fn15908(m, N, 8978793, 111)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	Fn13414(m, ah)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	bv = d + 48
	bw = 0
	if bv == bw {
		az = bw
		goto al
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bx == 0 {
		az = bw
		goto al
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(bv))) = iV
	az = bx
al:
	if az != 0 {
		ah = az
		goto ce
	}
	goto o
cf:
	iH = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	*(*int32)(unsafe.Add(a, uint32(dR))) = iH
	goto cg
cK:
	iO = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	*(*int32)(unsafe.Add(a, uint32(dT))) = iO
	goto cL
ci:
	i0 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(dX))) = i0
	goto cj
cl:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(jd)+266)) = 0
	goto cm
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	W = 0
	goto j
ct:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if jj == 1 {
		goto cp
	}
	Fn15026(m)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	Fn15027(m, 8978793, 856, 8848885)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	dZ = 0
	Fn13998(m, b, 10, 103, dZ, dZ)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto g
cu:
	Fn15026(m)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	Fn15027(m, 8978793, 870, 8848885)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	d0 = 0
	Fn13998(m, b, 10, 244, d0, d0)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto g
cv:
	Fn15026(m)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	Fn15027(m, 8978793, 886, 8848885)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	d7 = 0
	Fn13998(m, b, 47, 271, d7, d7)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto g
aj:
	if t == 0 {
		goto am
	}
	if uint32(C) <= uint32(t) {
		goto am
	}
	j2 = Fn14030(m, b, d+8)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	z = j2
	goto c
cw:
	aj = V
	goto r
cx:
	aj = V
	goto r
cy:
	aj = V
	goto r
cz:
	aj = V
	goto r
cA:
	eg = 0
	goto cF
cD:
	ef = Z
	goto cE
ak:
	if eh == 0 {
		goto cM
	}
	el = 17740
	em = *(*int32)(unsafe.Add(a, uint32(b)+2028))
	if uint32(em) <= uint32(el) {
		goto cN
	}
	en = em
cO:
	if uint32(en) < uint32(C) {
		z = ak
		goto c
	}
	h = Fn15906(m, 40, 8978793, 76)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if h == 0 {
		z = ak
		goto c
	}
	if C == 0 {
		goto cP
	}
	bF = Fn15905(m, C, 8978793, 80)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if bF == 0 {
		goto cQ
	}
	nw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = nz
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = bG
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bF
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	jS = m.T0[jR].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, bG, bF, C, bG, d+308)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if jS <= 0 {
		goto B
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if jU != C {
		goto B
	}
cR:
	q = Fn13413(m, d+312, h)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if q == 0 {
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+940))
	bH = *(*int32)(unsafe.Add(a, uint32(jW)+272))
	aD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if aD != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = q
	al = q
s:
	if al != 0 {
		z = -3
		goto c
	}
B:
	jX = *(*int32)(unsafe.Add(a, uint32(h)+32))
	Fn15908(m, jX, 8978793, 109)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	Fn15908(m, jZ, 8978793, 110)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	Fn15908(m, h, 8978793, 111)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	z = 0
	goto c
cH:
	ej = ei
	goto cI
cM:
	jL = Fn14030(m, b, d+8)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	z = jL
	goto c
cN:
	en = el
	goto cO
cP:
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	ns = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = nv
	goto cR
cQ:
	Fn15908(m, h, 8978793, 81)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	z = ak
	goto c
cT:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = q
	al = q
	goto s
an:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = er
	if bI == 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = q
	al = q
	goto s
cV:
	aE = aD
	ep = eo
cW:
	if ep == 0 {
		goto cX
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF == 0 {
		goto cT
	}
	T = *(*int64)(unsafe.Add(a, uint32(aF)))
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	fM = T<<(uint(a2)%64) | T&a3<<(uint(a4)%64) | (T&a5<<(uint(a6)%64) | T&a7<<(uint(a8)%64)) | (int64(uint64(T)>>(uint(a8)%64))&a7 | int64(uint64(T)>>(uint(a6)%64))&a5 | (int64(uint64(T)>>(uint(a4)%64))&a3 | int64(uint64(T)>>(uint(a2)%64))))
	U = *(*int64)(unsafe.Add(a, uint32(q)))
	fN = U<<(uint(a2)%64) | U&a3<<(uint(a4)%64) | (U&a5<<(uint(a6)%64) | U&a7<<(uint(a8)%64)) | (int64(uint64(U)>>(uint(a8)%64))&a7 | int64(uint64(U)>>(uint(a6)%64))&a5 | (int64(uint64(U)>>(uint(a4)%64))&a3 | int64(uint64(U)>>(uint(a2)%64))))
	eq = base.B2i32(uint64(fN) < uint64(fM)) - base.B2i32(uint64(fM) < uint64(fN))
	if eq <= 0 {
		aE = aF
		ep = eq
		goto cW
	}
	bI = aE
	er = aF
	goto an
cS:
	R = *(*int64)(unsafe.Add(a, uint32(aD)))
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	fK = R<<(uint(aV)%64) | R&aW<<(uint(aX)%64) | (R&aY<<(uint(aZ)%64) | R&a0<<(uint(a1)%64)) | (int64(uint64(R)>>(uint(a1)%64))&a0 | int64(uint64(R)>>(uint(aZ)%64))&aY | (int64(uint64(R)>>(uint(aX)%64))&aW | int64(uint64(R)>>(uint(aV)%64))))
	S = *(*int64)(unsafe.Add(a, uint32(q)))
	fL = S<<(uint(aV)%64) | S&aW<<(uint(aX)%64) | (S&aY<<(uint(aZ)%64) | S&a0<<(uint(a1)%64)) | (int64(uint64(S)>>(uint(a1)%64))&a0 | int64(uint64(S)>>(uint(aZ)%64))&aY | (int64(uint64(S)>>(uint(aX)%64))&aW | int64(uint64(S)>>(uint(aV)%64))))
	eo = base.B2i32(uint64(fL) < uint64(fK)) - base.B2i32(uint64(fK) < uint64(fL))
	if eo <= 0 {
		goto cV
	}
	bI = 0
	er = aD
	goto an
cX:
	al = 0
	goto s
cU:
	*(*int32)(unsafe.Add(a, uint32(bH))) = q
	al = q
	goto s
am:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j4 != 0 {
		goto q
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bD)+332))
	if j5 != 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j6 == 1 {
		goto q
	}
	if V&255 != 0 {
		goto q
	}
	if d6 != 0 {
		goto C
	}
	if d5 != 0 {
		goto C
	}
	if d4 != 0 {
		goto C
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if es != 0 {
		goto cY
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dK = bJ
	goto cd
C:
	goto cr
cY:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[es].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, j7, 22, i, 12, iw, j8)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto cZ
ai:
	if bJ != 0 {
		goto c0
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto ag
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	W = bK
	goto j
c0:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(kp)+266)) = 0
	goto c1
cn:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if ez == 0 {
		goto c2
	}
	eA = 1
	kA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[ez].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, kA, 20, u, eA, kB, kC)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	W = eA
	goto j
c2:
	W = 1
	goto j
k:
	m.G0 = X + 16
	eN = ab
	goto aa
c3:
	*(*int32)(unsafe.Add(a, uint32(eG))) = aa & 255
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = lg
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	lk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ll + 4
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = lh | (li<<8 | lj<<16)
	ab = 1
	goto k
b6:
	bL = eH
c4:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	kQ = m.T0[kP].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, X+15, bL+v, 4-bL, 0, X+8)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if kQ <= 0 {
		goto c5
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(X)+15)))
	if eI != 22 {
		goto c6
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	k6 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bO = k5 + k6
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bO
	if uint32(bO) < 4 {
		bL = bO
		goto c4
	}
	goto b7
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	ab = 0
	goto k
c6:
	if eI == 20 {
		goto c7
	}
	Fn15026(m)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1588, 8616507)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	bN = 0
	Fn13998(m, b, 10, 133, bN, bN)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	ab = bN
	goto k
c7:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if kS != 0 {
		goto ao
	}
	kT = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if kT != 1 {
		goto ao
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if kU == 1 {
		goto c8
	}
ao:
	Fn15026(m)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1567, 8616507)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	bM = 0
	Fn13998(m, b, 10, 103, bM, bM)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	ab = bM
	goto k
c8:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if kY == 0 {
		goto c9
	}
da:
	eJ = 257
	*(*int32)(unsafe.Add(a, uint32(eG))) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = eJ
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k1
	ab = eK
	goto k
c9:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if kZ&8 != 0 {
		ab = 0
		goto k
	}
	goto da
i:
	goto c3
b8:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aa = k8
	goto i
b9:
	lm = *(*int32)(unsafe.Add(a, uint32(as)))
	if lm != 0 {
		goto db
	}
	eO = 4097
dc:
	m.T0[bo].(func(*base.Module, int32, int32, int32))(m, in, eO, 1)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	goto ca
db:
	eO = 8193
	goto dc
cb:
	Fn15026(m)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	Fn15027(m, 8981463, 638, 8819312)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	eP = 0
	Fn13998(m, b, 47, 152, eP, eP)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
bP:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if lA == 257 {
		bU = bR
		goto D
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eQ = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if lC != 20 {
		goto ap
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(lD)+116))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eR != 0 {
		goto dd
	}
	eS = 24
de:
	lE = *(*int32)(unsafe.Add(a, uint32(bS+eS)))
	if eR != 0 {
		goto df
	}
	eT = 28
dg:
	lF = *(*int32)(unsafe.Add(a, uint32(bS+eT)))
	lG = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	eU = m.T0[lG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, lE, lF, b+468)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = eU
	if eU != 0 {
		goto ap
	}
	e0 = 0
dh:
	fo = e0
	goto b0
aq:
	e0 = eZ
	goto dh
D:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = bU
	eZ = 1
	goto aq
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lI = base.B2i32(bT == 256)
	if bT == 256 {
		goto di
	}
	eV = 0
dj:
	if bT == 256 {
		goto dk
	}
	eW = bR + 12
dl:
	lJ = Fn13425(m, b, eQ+eV, eW)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if lJ == 0 {
		eZ = 0
		goto aq
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if eY == 0 {
		bU = eX
		goto D
	}
	lL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[eY].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, lL, 22, lN, eX+12, lO, lP)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bU = lR
	goto D
dd:
	eS = 16
	goto de
df:
	eT = 20
	goto dg
di:
	eV = 12
	goto dj
dk:
	eW = bR
	goto dl
Y:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = fn
	aM = fn
	goto z
bQ:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(aH))) = lU
	goto bZ
bR:
	aJ = e2
	e3 = e1
dm:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lY = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = 16384
	if uint32(e5) <= uint32(aJ) {
		goto dn
	}
	bV = aJ
do:
	e6 = bV + e3 + 4
	lZ = Fn14502(m, e4, e6)
	a = m.M
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	if lZ != 0 {
		goto dp
	}
dq:
	Fn15026(m)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1672, 8411537)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	bW = 0
	Fn13998(m, b, 80, 524295, bW, bW)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	aM = bW
	goto z
dr:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	e8 = l7 + e7
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	e9 = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	mb = m.T0[ma].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, e9, e8+l8, bV, e9, aI+12)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if mb <= 0 {
		goto ds
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	md = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fc = fb + md
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fc
	fd = aJ - fb
	if fd != 0 {
		aJ = fd
		e3 = fc
		goto dm
	}
	goto bS
dn:
	bV = e5
	goto do
dp:
	e7 = lX - lY
	if uint32(e7) <= uint32(e6) {
		goto dr
	}
	goto dq
ds:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	aM = fa
	goto z
bT:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(mh)+116))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fe != 0 {
		goto dt
	}
	ff = 24
du:
	mi = *(*int32)(unsafe.Add(a, uint32(bX+ff)))
	if fe != 0 {
		goto dv
	}
	fg = 28
dw:
	mj = *(*int32)(unsafe.Add(a, uint32(bX+fg)))
	mk = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	fh = m.T0[mk].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, mi, mj, b+468)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = fh
	if fh == 0 {
		goto Y
	}
	goto bU
dt:
	ff = 16
	goto du
dv:
	fg = 20
	goto dw
bV:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+604))
	aK = mo
	goto x
bW:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	b0 = mq
	b1 = mp
	goto X
bX:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[fl].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, mu, 22, mw, fk+4, lV, mx)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fm = mz
	goto bY
b1:
	Fn15026(m)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	Fn15027(m, 8981463, 670, 8819312)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	fr = 0
	Fn13998(m, b, 80, 786691, fr, fr)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
b2:
	Fn15026(m)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	Fn15027(m, 8981463, 674, 8819312)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	fs = 0
	Fn13998(m, b, 80, 786691, fs, fs)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
b4:
	*(*int32)(unsafe.Add(a, uint32(g8))) = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	goto l
b3:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if mK != 0 {
		goto dx
	}
dy:
	Fn15026(m)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	Fn15027(m, 8981463, 685, 8819312)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	ft = 0
	Fn13998(m, b, 80, 256, ft, ft)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
dx:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if mL == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	goto dy
bO:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto l
bN:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if mR != 0 {
		goto dz
	}
dA:
	Fn15026(m)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	Fn15027(m, 8981463, 709, 8819312)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	fv = 0
	Fn13998(m, b, 80, 256, fv, fv)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
dz:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if mS == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	goto dA
a7:
	na = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(fy))) = na
	goto a8
a9:
	b5 = aO
dB:
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if nb == 0 {
		goto E
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	if fz == 0 {
		goto E
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+2732))
	if fA == nc {
		goto E
	}
	nd = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	ne = m.T0[nd].(func(*base.Module, int32) int32)(m, fA)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
E:
	Fn14027(m, aP)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	Fn13414(m, b5)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(b)+940))
	fB = *(*int32)(unsafe.Add(a, uint32(ni)+276))
	aQ = *(*int32)(unsafe.Add(a, uint32(fB)))
	if aQ != 0 {
		goto dC
	}
dD:
	if aQ != 0 {
		b5 = aQ
		goto dB
	}
	goto ba
dC:
	nj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(fB))) = nj
	goto dD
aB:
	fC = 8194
	goto aC
}
func Fn22815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d4, ij, b, ik, il, u, d5, d6, d7, v, ay, d8, l, az, n, d9 int32
	var w, o, ea, x, p, im, aA, in, aB, io, aC, ip, aD, aE, iq, ir int32
	var is, y, aF, aG, q, eb, ec, ed, z, aH, ee, r, ef, eg, eh, A int32
	var aI, ei, s, ej, ek, el, aJ, aK, em, en, B, eo, Q, R, S, T int32
	var it, U, iu, ep, iv, V, aL, aM, W, iw, X, ix, C, f, iy, D int32
	var eq, iz, E, aN, iA, F, er, es, t, h, et, eu, ev, aO, iB, iC int32
	var iD, d, aP, ew, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, c, iE, cU, i, iF, cV, iG, cW, G, ex, e, cX int32
	var iH, ey, ez, eA, cY, eB, H, eC, eD, Y, eE, cZ, iI, eF, eG, eH int32
	var c0, eI, I, eJ, eK, Z, eL, c1, iJ, eM, eN, eO, c2, eP, J, eQ int32
	var eR, aa, eS, c3, iK, eT, eU, eV, c4, eW, K, eX, eY, ab, eZ, c5 int32
	var iL, e0, e1, e2, c6, e3, L, e4, e5, ac, e6, c7, iM, e7, e8, e9 int32
	var c8, fa, N, fb, fc, ad, fd, c9, iN, fe, ff, fg, da, fh, ae, fi int32
	var fj, db, fk, dc, iO, fl, fm, fn, dd, fo, fp, fq, fr, O, fs, de int32
	var iP, ft, fu, fv, df, fw, fx, fy, af, fz, dg, iQ, fA, fB, fC, dh int32
	var fD, fE, fF, ag, fG, di, iR, fH, fI, fJ, dj, fK, fL, fM, ah, fN int32
	var dk, iS, fO, fP, fQ, dl, fR, fS, fT, ai, fU, dm, iT, fV, fW, fX int32
	var dn, fY, fZ, f0, aj, f1, do, iU, f2, f3, f4, dp, f5, f6, f7, ak int32
	var f8, dq, iV, f9, ga, gb, dr, gc, gd, ge, ds, gf, dt, iW, gg, gh int32
	var gi, du, gj, gk, gl, gm, P, gn, dv, iX, gp, gq, gr, dw, gs, gt int32
	var gu, al, gv, dx, iY, gw, gx, gy, dy, gz, gA, gB, am, gC, dz, iZ int32
	var gD, gE, gF, dA, gG, gH, gI, an, gJ, dB, i0, gK, gL, gM, dC, gN int32
	var gO, gP, ao, gQ, dD, i1, gR, gS, gT, dE, gU, gV, gW, ap, gX, dF int32
	var i2, gY, gZ, g0, dG, g1, g2, g3, aq, g4, dH, i3, g5, g6, g7, dI int32
	var g8, g9, ha, dJ, hb, dK, i4, hc, hd, he, dL, hf, hg, hh, ar, hi int32
	var dM, i5, hj, hk, hl, dN, hm, hn, ho, as, hp, dO, i6, hq, hr, hs int32
	var dP, ht, hu, hv, at, hw, dQ, i7, hx, hy, hz, dR, hA, hB, hC, au int32
	var hD, dS, i8, hE, hF, hG, dT, hH, hI, hJ, av, hK, dU, i9, hL, hM int32
	var hN, dV, hO, hP, hQ, aw, hR, dW, ja, hS, hT, hU, dX, hV, hW, hX int32
	var ax, hY, dY, jb, hZ, h0, h1, dZ, h2, h3, h4, d0, h5, d1, jc, h6 int32
	var h7, h8, d2, h9, ia, ib, ic, id, ie, g, d3, jd, k, je, j, jf int32
	var jg, jh, ji, jj, jk, jl, ig, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, ih int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int32
	var ii int32
	d4 = 0
	ij = m.G0
	b = ij - 1280
	m.G0 = b
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if u <= d4 {
		goto a
	}
	d5 = 3
	d6 = l3 << (uint(d5) % 32)
	d7 = 28
	v = d6 | d7
	ay = 224
	d8 = 4
	l = d6&ay | d8
	az = 1
	n = 2
	d9 = l2 << (uint(n) % 32)
	w = d9 | 30
	o = d9&ay | n
	ea = l1 << (uint(d5) % 32)
	x = ea | d7
	p = ea&ay | d8
	im = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aA = im << (uint(n) % 32)
	in = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[43])))
	aB = *(*int32)(unsafe.Add(a, uint32(in<<(uint(n)%32))+uint32(_consts[44])))
	io = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[45])))
	aC = *(*int32)(unsafe.Add(a, uint32(io<<(uint(n)%32))+uint32(_consts[44])))
	ip = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[46])))
	aD = *(*int32)(unsafe.Add(a, uint32(ip<<(uint(n)%32))+uint32(_consts[44])))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	iq = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	is = *(*int32)(unsafe.Add(a, uint32(aE)))
	y = d4
	aF = 2147483647
	aG = b + 256
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(y+is))))
	if uint32(q) < uint32(p) {
		goto g
	}
	if uint32(x) < uint32(q) {
		goto h
	}
	if uint32(int32(uint32(x+p)>>(uint(az)%32))) < uint32(q) {
		goto i
	}
	ed = x
j:
	z = 0
	aH = ed
b:
	ee = (q - aH) * aD
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y+ir))))
	if uint32(r) < uint32(o) {
		goto k
	}
	if uint32(w) < uint32(r) {
		goto l
	}
	if uint32(int32(uint32(w+o)>>(uint(az)%32))) < uint32(r) {
		goto m
	}
	eh = w
n:
	A = z
	aI = eh
c:
	ei = (r - aI) * aC
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y+iq))))
	if uint32(s) < uint32(l) {
		goto o
	}
	if uint32(v) < uint32(s) {
		goto p
	}
	if uint32(int32(uint32(v+l)>>(uint(az)%32))) < uint32(s) {
		goto q
	}
	el = v
r:
	aJ = A
	aK = el
d:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aJ
	em = (s - aK) * aB
	en = ei*ei + ee*ee + em*em
	if en < aF {
		goto s
	}
	B = aF
t:
	eo = y + 1
	if u != eo {
		y = eo
		aF = B
		aG = aG + 4
		goto f
	}
	Q = 0
	if u != 1 {
		goto u
	}
	aM = Q
	W = Q
v:
	iw = *(*int32)(unsafe.Add(a, uint32(b+256+aM<<2)))
	if B < iw {
		X = W
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aM)
	X = W + 1
e:
	if X <= 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	C = 2
	f = ix << (uint(C) % 32)
	iy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	D = *(*int32)(unsafe.Add(a, uint32(iy<<(uint(C)%32))+uint32(_consts[44])))
	eq = 4
	iz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	E = *(*int32)(unsafe.Add(a, uint32(iz<<(uint(C)%32))+uint32(_consts[44])))
	aN = 3
	iA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	F = *(*int32)(unsafe.Add(a, uint32(iA<<(uint(C)%32))+uint32(_consts[44])))
	er = 7
	es = F * F << (uint(er) % 32)
	t = E * E << 5
	h = D * D << (uint(er) % 32)
	et = D << (uint(aN) % 32)
	eu = E << (uint(C) % 32)
	ev = F << (uint(aN) % 32)
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	iB = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(aO)))
	d = 2147483647
	aP = d
	ew = X
	aQ = b
	aR = d
	aS = d
	aT = d
	aU = d
	aV = d
	aW = d
	aX = d
	aY = d
	aZ = d
	a0 = d
	a1 = d
	a2 = d
	a3 = d
	a4 = d
	a5 = d
	a6 = d
	a7 = d
	a8 = d
	a9 = d
	ba = d
	bb = d
	bc = d
	bd = d
	be = d
	bf = d
	bg = d
	bh = d
	bi = d
	bj = d
	bk = d
	bl = d
	bm = d
	bn = d
	bo = d
	bp = d
	bq = d
	br = d
	bs = d
	bt = d
	bu = d
	bv = d
	bw = d
	bx = d
	by = d
	bz = d
	bA = d
	bB = d
	bC = d
	bD = d
	bE = d
	bF = d
	bG = d
	bH = d
	bI = d
	bJ = d
	bK = d
	bL = d
	bM = d
	bN = d
	bO = d
	bP = d
	bQ = d
	bR = d
	bS = d
	bT = d
	bU = d
	bV = d
	bW = d
	bX = d
	bY = d
	bZ = d
	b0 = d
	b1 = d
	b2 = d
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = d
	b8 = d
	b9 = d
	ca = d
	cb = d
	cc = d
	cd = d
	ce = d
	cf = d
	cg = d
	ch = d
	ci = d
	cj = d
	ck = d
	cl = d
	cm = d
	cn = d
	co = d
	cp = d
	cq = d
	cr = d
	cs = d
	ct = d
	cu = d
	cv = d
	cw = d
	cx = d
	cy = d
	cz = d
	cA = d
	cB = d
	cC = d
	cD = d
	cE = d
	cF = d
	cG = d
	cH = d
	cI = d
	cJ = d
	cK = d
	cL = d
	cM = d
	cN = d
	cO = d
	cP = d
	cQ = d
	cR = d
	cS = d
	cT = d
w:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iB+c))))
	cU = (l - iE) * D
	i = D<<(uint(eq)%32)*cU + et*et
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(c+iC))))
	cV = (o - iF) * E
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(c+iD))))
	cW = F * (p - iG)
	G = cV*cV + cW*cW + cU*cU
	if G < cn {
		goto x
	}
	ex = cn
y:
	e = h + i
	cX = i + G
	if cX < cT {
		goto z
	}
	ez = h
	eA = cT
A:
	cY = e + cX
	if cY < cm {
		goto B
	}
	eB = cm
C:
	H = cV*(E<<(uint(aN)%32)) + eu*eu
	eC = e + cY + ez
	if eC < cl {
		goto D
	}
	eD = cl
E:
	Y = H + G
	if Y < ck {
		goto F
	}
	eE = ck
G:
	cZ = i + Y
	if cZ < cS {
		goto H
	}
	eG = h
	eH = cS
I:
	c0 = e + cZ
	if c0 < cj {
		goto J
	}
	eI = cj
K:
	I = H + t
	eJ = e + c0 + eG
	if eJ < ci {
		goto L
	}
	eK = ci
M:
	Z = I + Y
	if Z < ch {
		goto N
	}
	eL = ch
O:
	c1 = i + Z
	if c1 < cR {
		goto P
	}
	eN = h
	eO = cR
Q:
	c2 = e + c1
	if c2 < cg {
		goto R
	}
	eP = cg
S:
	J = I + t
	eQ = e + c2 + eN
	if eQ < cf {
		goto T
	}
	eR = cf
U:
	aa = J + Z
	if aa < ce {
		goto V
	}
	eS = ce
W:
	c3 = i + aa
	if c3 < cQ {
		goto X
	}
	eU = h
	eV = cQ
Y:
	c4 = e + c3
	if c4 < cd {
		goto Z
	}
	eW = cd
aa:
	K = J + t
	eX = e + c4 + eU
	if eX < cc {
		goto ab
	}
	eY = cc
ac:
	ab = aa + K
	if ab < cb {
		goto ad
	}
	eZ = cb
ae:
	c5 = i + ab
	if c5 < cP {
		goto af
	}
	e1 = h
	e2 = cP
ag:
	c6 = e + c5
	if c6 < ca {
		goto ah
	}
	e3 = ca
ai:
	L = K + t
	e4 = e + c6 + e1
	if e4 < b9 {
		goto aj
	}
	e5 = b9
ak:
	ac = L + ab
	if ac < b8 {
		goto al
	}
	e6 = b8
am:
	c7 = i + ac
	if c7 < cO {
		goto an
	}
	e8 = h
	e9 = cO
ao:
	c8 = e + c7
	if c8 < b7 {
		goto ap
	}
	fa = b7
aq:
	N = L + t
	fb = e + c8 + e8
	if fb < b6 {
		goto ar
	}
	fc = b6
as:
	ad = N + ac
	if ad < b5 {
		goto at
	}
	fd = b5
au:
	c9 = ad + i
	if c9 < cN {
		goto av
	}
	ff = h
	fg = cN
aw:
	da = e + c9
	if da < b4 {
		goto ax
	}
	fh = b4
ay:
	ae = N + t
	fi = e + da + ff
	if fi < b3 {
		goto az
	}
	fj = b3
aA:
	db = ad + ae
	if db < b2 {
		goto aB
	}
	fk = b2
aC:
	dc = db + i
	if dc < cM {
		goto aD
	}
	fm = h
	fn = cM
aE:
	dd = e + dc
	if dd < b1 {
		goto aF
	}
	fo = b1
aG:
	fp = e + dd + fm
	if fp < b0 {
		goto aH
	}
	fq = b0
aI:
	fr = cW*(F<<(uint(eq)%32)) + ev*ev
	O = G + fr
	if O < bZ {
		goto aJ
	}
	fs = bZ
aK:
	de = i + O
	if de < cL {
		goto aL
	}
	fu = h
	fv = cL
aM:
	df = e + de
	if df < bY {
		goto aN
	}
	fw = bY
aO:
	fx = e + df + fu
	if fx < bX {
		goto aP
	}
	fy = bX
aQ:
	af = H + O
	if af < bW {
		goto aR
	}
	fz = bW
aS:
	dg = af + i
	if dg < cK {
		goto aT
	}
	fB = h
	fC = cK
aU:
	dh = e + dg
	if dh < bV {
		goto aV
	}
	fD = bV
aW:
	fE = e + dh + fB
	if fE < bU {
		goto aX
	}
	fF = bU
aY:
	ag = af + I
	if ag < bT {
		goto aZ
	}
	fG = bT
a0:
	di = ag + i
	if di < cJ {
		goto a1
	}
	fI = h
	fJ = cJ
a2:
	dj = e + di
	if dj < bS {
		goto a3
	}
	fK = bS
a4:
	fL = e + dj + fI
	if fL < bR {
		goto a5
	}
	fM = bR
a6:
	ah = ag + J
	if ah < bQ {
		goto a7
	}
	fN = bQ
a8:
	dk = ah + i
	if dk < cI {
		goto a9
	}
	fP = h
	fQ = cI
ba:
	dl = e + dk
	if dl < bP {
		goto bb
	}
	fR = bP
bc:
	fS = e + dl + fP
	if fS < bO {
		goto bd
	}
	fT = bO
be:
	ai = ah + K
	if ai < bN {
		goto bf
	}
	fU = bN
bg:
	dm = ai + i
	if dm < cH {
		goto bh
	}
	fW = h
	fX = cH
bi:
	dn = e + dm
	if dn < bM {
		goto bj
	}
	fY = bM
bk:
	fZ = e + dn + fW
	if fZ < bL {
		goto bl
	}
	f0 = bL
bm:
	aj = ai + L
	if aj < bK {
		goto bn
	}
	f1 = bK
bo:
	do = aj + i
	if do < cG {
		goto bp
	}
	f3 = h
	f4 = cG
bq:
	dp = e + do
	if dp < bJ {
		goto br
	}
	f5 = bJ
bs:
	f6 = e + dp + f3
	if f6 < bI {
		goto bt
	}
	f7 = bI
bu:
	ak = aj + N
	if ak < bH {
		goto bv
	}
	f8 = bH
bw:
	dq = ak + i
	if dq < cF {
		goto bx
	}
	ga = h
	gb = cF
by:
	dr = e + dq
	if dr < bG {
		goto bz
	}
	gc = bG
bA:
	gd = e + dr + ga
	if gd < bF {
		goto bB
	}
	ge = bF
bC:
	ds = ak + ae
	if ds < bE {
		goto bD
	}
	gf = bE
bE:
	dt = ds + i
	if dt < cE {
		goto bF
	}
	gh = h
	gi = cE
bG:
	du = e + dt
	if du < bD {
		goto bH
	}
	gj = bD
bI:
	gk = e + du + gh
	if gk < bC {
		goto bJ
	}
	gl = bC
bK:
	gm = fr + es
	P = gm + O
	if P < bB {
		goto bL
	}
	gn = bB
bM:
	dv = i + P
	if dv < cD {
		goto bN
	}
	gq = h
	gr = cD
bO:
	dw = e + dv
	if dw < bA {
		goto bP
	}
	gs = bA
bQ:
	gt = e + dw + gq
	if gt < bz {
		goto bR
	}
	gu = bz
bS:
	al = H + P
	if al < by {
		goto bT
	}
	gv = by
bU:
	dx = al + i
	if dx < cC {
		goto bV
	}
	gx = h
	gy = cC
bW:
	dy = e + dx
	if dy < bx {
		goto bX
	}
	gz = bx
bY:
	gA = e + dy + gx
	if gA < bw {
		goto bZ
	}
	gB = bw
b0:
	am = al + I
	if am < bv {
		goto b1
	}
	gC = bv
b2:
	dz = am + i
	if dz < cB {
		goto b3
	}
	gE = h
	gF = cB
b4:
	dA = e + dz
	if dA < bu {
		goto b5
	}
	gG = bu
b6:
	gH = e + dA + gE
	if gH < bt {
		goto b7
	}
	gI = bt
b8:
	an = am + J
	if an < bs {
		goto b9
	}
	gJ = bs
ca:
	dB = an + i
	if dB < cA {
		goto cb
	}
	gL = h
	gM = cA
cc:
	dC = e + dB
	if dC < br {
		goto cd
	}
	gN = br
ce:
	gO = e + dC + gL
	if gO < bq {
		goto cf
	}
	gP = bq
cg:
	ao = an + K
	if ao < bp {
		goto ch
	}
	gQ = bp
ci:
	dD = ao + i
	if dD < cz {
		goto cj
	}
	gS = h
	gT = cz
ck:
	dE = e + dD
	if dE < bo {
		goto cl
	}
	gU = bo
cm:
	gV = e + dE + gS
	if gV < bn {
		goto cn
	}
	gW = bn
co:
	ap = ao + L
	if ap < bm {
		goto cp
	}
	gX = bm
cq:
	dF = ap + i
	if dF < cy {
		goto cr
	}
	gZ = h
	g0 = cy
cs:
	dG = e + dF
	if dG < bl {
		goto ct
	}
	g1 = bl
cu:
	g2 = e + dG + gZ
	if g2 < bk {
		goto cv
	}
	g3 = bk
cw:
	aq = ap + N
	if aq < bj {
		goto cx
	}
	g4 = bj
cy:
	dH = aq + i
	if dH < cx {
		goto cz
	}
	g6 = h
	g7 = cx
cA:
	dI = e + dH
	if dI < bi {
		goto cB
	}
	g8 = bi
cC:
	g9 = e + dI + g6
	if g9 < bh {
		goto cD
	}
	ha = bh
cE:
	dJ = aq + ae
	if dJ < bg {
		goto cF
	}
	hb = bg
cG:
	dK = dJ + i
	if dK < cw {
		goto cH
	}
	hd = h
	he = cw
cI:
	dL = e + dK
	if dL < bf {
		goto cJ
	}
	hf = bf
cK:
	hg = e + dL + hd
	if hg < be {
		goto cL
	}
	hh = be
cM:
	ar = gm + es + P
	if ar < bd {
		goto cN
	}
	hi = bd
cO:
	dM = i + ar
	if dM < cv {
		goto cP
	}
	hk = h
	hl = cv
cQ:
	dN = e + dM
	if dN < bc {
		goto cR
	}
	hm = bc
cS:
	hn = e + dN + hk
	if hn < bb {
		goto cT
	}
	ho = bb
cU:
	as = H + ar
	if as < ba {
		goto cV
	}
	hp = ba
cW:
	dO = as + i
	if dO < cu {
		goto cX
	}
	hr = h
	hs = cu
cY:
	dP = e + dO
	if dP < a9 {
		goto cZ
	}
	ht = a9
c0:
	hu = e + dP + hr
	if hu < a8 {
		goto c1
	}
	hv = a8
c2:
	at = I + as
	if at < a7 {
		goto c3
	}
	hw = a7
c4:
	dQ = at + i
	if dQ < ct {
		goto c5
	}
	hy = h
	hz = ct
c6:
	dR = e + dQ
	if dR < a6 {
		goto c7
	}
	hA = a6
c8:
	hB = e + dR + hy
	if hB < a5 {
		goto c9
	}
	hC = a5
da:
	au = at + J
	if au < a4 {
		goto db
	}
	hD = a4
dc:
	dS = au + i
	if dS < cs {
		goto dd
	}
	hF = h
	hG = cs
de:
	dT = e + dS
	if dT < a3 {
		goto df
	}
	hH = a3
dg:
	hI = e + dT + hF
	if hI < a2 {
		goto dh
	}
	hJ = a2
di:
	av = au + K
	if av < a1 {
		goto dj
	}
	hK = a1
dk:
	dU = av + i
	if dU < cr {
		goto dl
	}
	hM = h
	hN = cr
dm:
	dV = e + dU
	if dV < a0 {
		goto dn
	}
	hO = a0
do:
	hP = e + dV + hM
	if hP < aZ {
		goto dp
	}
	hQ = aZ
dq:
	aw = av + L
	if aw < aY {
		goto dr
	}
	hR = aY
ds:
	dW = aw + i
	if dW < cq {
		goto dt
	}
	hT = h
	hU = cq
du:
	dX = e + dW
	if dX < aX {
		goto dv
	}
	hV = aX
dw:
	hW = e + dX + hT
	if hW < aW {
		goto dx
	}
	hX = aW
dy:
	ax = aw + N
	if ax < aV {
		goto dz
	}
	hY = aV
dA:
	dY = ax + i
	if dY < cp {
		goto dB
	}
	h0 = h
	h1 = cp
dC:
	dZ = e + dY
	if dZ < aU {
		goto dD
	}
	h2 = aU
dE:
	h3 = e + dZ + h0
	if h3 < aT {
		goto dF
	}
	h4 = aT
dG:
	d0 = ax + ae
	if d0 < aS {
		goto dH
	}
	h5 = aS
dI:
	d1 = d0 + i
	if d1 < co {
		goto dJ
	}
	h7 = h
	h8 = co
dK:
	d2 = e + d1
	if d2 < aR {
		goto dL
	}
	h9 = aR
dM:
	ia = e + d2 + h7
	if ia < aP {
		goto dN
	}
	ib = aP
dO:
	ic = 1
	id = ew - ic
	if id != 0 {
		aP = ib
		ew = id
		aQ = aQ + ic
		aR = h9
		aS = h5
		aT = h4
		aU = h2
		aV = hY
		aW = hX
		aX = hV
		aY = hR
		aZ = hQ
		a0 = hO
		a1 = hK
		a2 = hJ
		a3 = hH
		a4 = hD
		a5 = hC
		a6 = hA
		a7 = hw
		a8 = hv
		a9 = ht
		ba = hp
		bb = ho
		bc = hm
		bd = hi
		be = hh
		bf = hf
		bg = hb
		bh = ha
		bi = g8
		bj = g4
		bk = g3
		bl = g1
		bm = gX
		bn = gW
		bo = gU
		bp = gQ
		bq = gP
		br = gN
		bs = gJ
		bt = gI
		bu = gG
		bv = gC
		bw = gB
		bx = gz
		by = gv
		bz = gu
		bA = gs
		bB = gn
		bC = gl
		bD = gj
		bE = gf
		bF = ge
		bG = gc
		bH = f8
		bI = f7
		bJ = f5
		bK = f1
		bL = f0
		bM = fY
		bN = fU
		bO = fT
		bP = fR
		bQ = fN
		bR = fM
		bS = fK
		bT = fG
		bU = fF
		bV = fD
		bW = fz
		bX = fy
		bY = fw
		bZ = fs
		b0 = fq
		b1 = fo
		b2 = fk
		b3 = fj
		b4 = fh
		b5 = fd
		b6 = fc
		b7 = fa
		b8 = e6
		b9 = e5
		ca = e3
		cb = eZ
		cc = eY
		cd = eW
		ce = eS
		cf = eR
		cg = eP
		ch = eL
		ci = eK
		cj = eI
		ck = eE
		cl = eD
		cm = eB
		cn = ex
		co = h8
		cp = h1
		cq = hU
		cr = hN
		cs = hG
		ct = hz
		cu = hs
		cv = hl
		cw = he
		cx = g7
		cy = g0
		cz = gT
		cA = gM
		cB = gF
		cC = gy
		cD = gr
		cE = gi
		cF = gb
		cG = f4
		cH = fX
		cI = fQ
		cJ = fJ
		cK = fC
		cL = fv
		cM = fn
		cN = fg
		cO = e9
		cP = e2
		cQ = eV
		cR = eO
		cS = eH
		cT = eA
		goto w
	}
a:
	ie = 28
	g = b + 256
	d3 = 0
dP:
	jd = *(*int32)(unsafe.Add(a, uint32(il+l1&ie<<2+d3)))
	k = jd + l2&56<<6 + l3&ie<<1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = 1
	jf = je + j
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(jf)
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(g+j))))
	jh = jg + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(jh)
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	jj = ji + j
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(jj)
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	jl = jk + j
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(jl)
	ig = 4
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(g+ig))))
	jn = jm + j
	*(*uint16)(unsafe.Add(a, uint32(k)+64)) = uint16(jn)
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	jp = jo + j
	*(*uint16)(unsafe.Add(a, uint32(k)+66)) = uint16(jp)
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	jr = jq + j
	*(*uint16)(unsafe.Add(a, uint32(k)+68)) = uint16(jr)
	js = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	jt = js + j
	*(*uint16)(unsafe.Add(a, uint32(k)+70)) = uint16(jt)
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	jv = ju + j
	*(*uint16)(unsafe.Add(a, uint32(k)+128)) = uint16(jv)
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	jx = jw + j
	*(*uint16)(unsafe.Add(a, uint32(k)+130)) = uint16(jx)
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(g+10))))
	jz = jy + j
	*(*uint16)(unsafe.Add(a, uint32(k)+132)) = uint16(jz)
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(g+11))))
	jB = jA + j
	*(*uint16)(unsafe.Add(a, uint32(k)+134)) = uint16(jB)
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	jD = jC + j
	*(*uint16)(unsafe.Add(a, uint32(k)+192)) = uint16(jD)
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(g+13))))
	jF = jE + j
	*(*uint16)(unsafe.Add(a, uint32(k)+194)) = uint16(jF)
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(g+14))))
	jH = jG + j
	*(*uint16)(unsafe.Add(a, uint32(k)+196)) = uint16(jH)
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(g+15))))
	jJ = jI + j
	*(*uint16)(unsafe.Add(a, uint32(k)+198)) = uint16(jJ)
	ih = 16
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(g+ih))))
	jL = jK + j
	*(*uint16)(unsafe.Add(a, uint32(k)+256)) = uint16(jL)
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(g+17))))
	jN = jM + j
	*(*uint16)(unsafe.Add(a, uint32(k)+258)) = uint16(jN)
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(g+18))))
	jP = jO + j
	*(*uint16)(unsafe.Add(a, uint32(k)+260)) = uint16(jP)
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+19))))
	jR = jQ + j
	*(*uint16)(unsafe.Add(a, uint32(k)+262)) = uint16(jR)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(g+20))))
	jT = jS + j
	*(*uint16)(unsafe.Add(a, uint32(k)+320)) = uint16(jT)
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(g+21))))
	jV = jU + j
	*(*uint16)(unsafe.Add(a, uint32(k)+322)) = uint16(jV)
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(g+22))))
	jX = jW + j
	*(*uint16)(unsafe.Add(a, uint32(k)+324)) = uint16(jX)
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(g+23))))
	jZ = jY + j
	*(*uint16)(unsafe.Add(a, uint32(k)+326)) = uint16(jZ)
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+24))))
	j1 = j0 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+384)) = uint16(j1)
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+25))))
	j3 = j2 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+386)) = uint16(j3)
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+26))))
	j5 = j4 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+388)) = uint16(j5)
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+27))))
	j7 = j6 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+390)) = uint16(j7)
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+28))))
	j9 = j8 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+448)) = uint16(j9)
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(g+29))))
	kb = ka + j
	*(*uint16)(unsafe.Add(a, uint32(k)+450)) = uint16(kb)
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(g+30))))
	kd = kc + j
	*(*uint16)(unsafe.Add(a, uint32(k)+452)) = uint16(kd)
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(g+31))))
	kf = ke + j
	*(*uint16)(unsafe.Add(a, uint32(k)+454)) = uint16(kf)
	ii = d3 + ig
	if ii != ih {
		g = g + 32
		d3 = ii
		goto dP
	}
	m.G0 = b + 1280
	return
g:
	eb = aD * (q - p)
	z = eb * eb
	aH = x
	goto b
h:
	ec = aD * (q - x)
	z = ec * ec
	aH = p
	goto b
i:
	ed = p
	goto j
k:
	ef = aC * (r - o)
	A = ef*ef + z
	aI = w
	goto c
l:
	eg = aC * (r - w)
	A = eg*eg + z
	aI = o
	goto c
m:
	eh = o
	goto n
o:
	ej = aB * (s - l)
	aJ = ej*ej + A
	aK = v
	goto d
p:
	ek = aB * (s - v)
	aJ = ek*ek + A
	aK = l
	goto d
q:
	el = l
	goto r
s:
	B = en
	goto t
u:
	R = b + 256
	S = Q
	T = Q
dQ:
	it = *(*int32)(unsafe.Add(a, uint32(R)))
	if it <= B {
		goto dR
	}
	U = T
dS:
	iu = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if iu <= B {
		goto dT
	}
	V = U
dU:
	aL = S + 2
	if u&2147483646 != aL {
		R = R + 8
		S = aL
		T = V
		goto dQ
	}
	if u&1 == 0 {
		X = V
		goto e
	}
	aM = aL
	W = V
	goto v
dR:
	*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(S)
	U = T + 1
	goto dS
dT:
	ep = 1
	iv = S + ep
	*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(iv)
	V = U + ep
	goto dU
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(c)
	ex = G
	goto y
z:
	*(*uint8)(unsafe.Add(a, uint32(b)+257)) = uint8(c)
	iH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	ey = *(*int32)(unsafe.Add(a, uint32(iH<<2)+uint32(_consts[44])))
	ez = ey * ey << 7
	eA = cX
	goto A
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(c)
	eB = cY
	goto C
D:
	*(*uint8)(unsafe.Add(a, uint32(b)+259)) = uint8(c)
	eD = eC
	goto E
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(c)
	eE = Y
	goto G
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+261)) = uint8(c)
	iI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	eF = *(*int32)(unsafe.Add(a, uint32(iI<<2)+uint32(_consts[44])))
	eG = eF * eF << 7
	eH = cZ
	goto I
J:
	*(*uint8)(unsafe.Add(a, uint32(b)+262)) = uint8(c)
	eI = c0
	goto K
L:
	*(*uint8)(unsafe.Add(a, uint32(b)+263)) = uint8(c)
	eK = eJ
	goto M
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(c)
	eL = Z
	goto O
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(c)
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	eM = *(*int32)(unsafe.Add(a, uint32(iJ<<2)+uint32(_consts[44])))
	eN = eM * eM << 7
	eO = c1
	goto Q
R:
	*(*uint8)(unsafe.Add(a, uint32(b)+266)) = uint8(c)
	eP = c2
	goto S
T:
	*(*uint8)(unsafe.Add(a, uint32(b)+267)) = uint8(c)
	eR = eQ
	goto U
V:
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(c)
	eS = aa
	goto W
X:
	*(*uint8)(unsafe.Add(a, uint32(b)+269)) = uint8(c)
	iK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	eT = *(*int32)(unsafe.Add(a, uint32(iK<<2)+uint32(_consts[44])))
	eU = eT * eT << 7
	eV = c3
	goto Y
Z:
	*(*uint8)(unsafe.Add(a, uint32(b)+270)) = uint8(c)
	eW = c4
	goto aa
ab:
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(c)
	eY = eX
	goto ac
ad:
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(c)
	eZ = ab
	goto ae
af:
	*(*uint8)(unsafe.Add(a, uint32(b)+273)) = uint8(c)
	iL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	e0 = *(*int32)(unsafe.Add(a, uint32(iL<<2)+uint32(_consts[44])))
	e1 = e0 * e0 << 7
	e2 = c5
	goto ag
ah:
	*(*uint8)(unsafe.Add(a, uint32(b)+274)) = uint8(c)
	e3 = c6
	goto ai
aj:
	*(*uint8)(unsafe.Add(a, uint32(b)+275)) = uint8(c)
	e5 = e4
	goto ak
al:
	*(*uint8)(unsafe.Add(a, uint32(b)+276)) = uint8(c)
	e6 = ac
	goto am
an:
	*(*uint8)(unsafe.Add(a, uint32(b)+277)) = uint8(c)
	iM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	e7 = *(*int32)(unsafe.Add(a, uint32(iM<<2)+uint32(_consts[44])))
	e8 = e7 * e7 << 7
	e9 = c7
	goto ao
ap:
	*(*uint8)(unsafe.Add(a, uint32(b)+278)) = uint8(c)
	fa = c8
	goto aq
ar:
	*(*uint8)(unsafe.Add(a, uint32(b)+279)) = uint8(c)
	fc = fb
	goto as
at:
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(c)
	fd = ad
	goto au
av:
	*(*uint8)(unsafe.Add(a, uint32(b)+281)) = uint8(c)
	iN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	fe = *(*int32)(unsafe.Add(a, uint32(iN<<2)+uint32(_consts[44])))
	ff = fe * fe << 7
	fg = c9
	goto aw
ax:
	*(*uint8)(unsafe.Add(a, uint32(b)+282)) = uint8(c)
	fh = da
	goto ay
az:
	*(*uint8)(unsafe.Add(a, uint32(b)+283)) = uint8(c)
	fj = fi
	goto aA
aB:
	*(*uint8)(unsafe.Add(a, uint32(b)+284)) = uint8(c)
	fk = db
	goto aC
aD:
	*(*uint8)(unsafe.Add(a, uint32(b)+285)) = uint8(c)
	iO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	fl = *(*int32)(unsafe.Add(a, uint32(iO<<2)+uint32(_consts[44])))
	fm = fl * fl << 7
	fn = dc
	goto aE
aF:
	*(*uint8)(unsafe.Add(a, uint32(b)+286)) = uint8(c)
	fo = dd
	goto aG
aH:
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(c)
	fq = fp
	goto aI
aJ:
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(c)
	fs = O
	goto aK
aL:
	*(*uint8)(unsafe.Add(a, uint32(b)+289)) = uint8(c)
	iP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	ft = *(*int32)(unsafe.Add(a, uint32(iP<<2)+uint32(_consts[44])))
	fu = ft * ft << 7
	fv = de
	goto aM
aN:
	*(*uint8)(unsafe.Add(a, uint32(b)+290)) = uint8(c)
	fw = df
	goto aO
aP:
	*(*uint8)(unsafe.Add(a, uint32(b)+291)) = uint8(c)
	fy = fx
	goto aQ
aR:
	*(*uint8)(unsafe.Add(a, uint32(b)+292)) = uint8(c)
	fz = af
	goto aS
aT:
	*(*uint8)(unsafe.Add(a, uint32(b)+293)) = uint8(c)
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	fA = *(*int32)(unsafe.Add(a, uint32(iQ<<2)+uint32(_consts[44])))
	fB = fA * fA << 7
	fC = dg
	goto aU
aV:
	*(*uint8)(unsafe.Add(a, uint32(b)+294)) = uint8(c)
	fD = dh
	goto aW
aX:
	*(*uint8)(unsafe.Add(a, uint32(b)+295)) = uint8(c)
	fF = fE
	goto aY
aZ:
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(c)
	fG = ag
	goto a0
a1:
	*(*uint8)(unsafe.Add(a, uint32(b)+297)) = uint8(c)
	iR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	fH = *(*int32)(unsafe.Add(a, uint32(iR<<2)+uint32(_consts[44])))
	fI = fH * fH << 7
	fJ = di
	goto a2
a3:
	*(*uint8)(unsafe.Add(a, uint32(b)+298)) = uint8(c)
	fK = dj
	goto a4
a5:
	*(*uint8)(unsafe.Add(a, uint32(b)+299)) = uint8(c)
	fM = fL
	goto a6
a7:
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(c)
	fN = ah
	goto a8
a9:
	*(*uint8)(unsafe.Add(a, uint32(b)+301)) = uint8(c)
	iS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	fO = *(*int32)(unsafe.Add(a, uint32(iS<<2)+uint32(_consts[44])))
	fP = fO * fO << 7
	fQ = dk
	goto ba
bb:
	*(*uint8)(unsafe.Add(a, uint32(b)+302)) = uint8(c)
	fR = dl
	goto bc
bd:
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(c)
	fT = fS
	goto be
bf:
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(c)
	fU = ai
	goto bg
bh:
	*(*uint8)(unsafe.Add(a, uint32(b)+305)) = uint8(c)
	iT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	fV = *(*int32)(unsafe.Add(a, uint32(iT<<2)+uint32(_consts[44])))
	fW = fV * fV << 7
	fX = dm
	goto bi
bj:
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(c)
	fY = dn
	goto bk
bl:
	*(*uint8)(unsafe.Add(a, uint32(b)+307)) = uint8(c)
	f0 = fZ
	goto bm
bn:
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(c)
	f1 = aj
	goto bo
bp:
	*(*uint8)(unsafe.Add(a, uint32(b)+309)) = uint8(c)
	iU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	f2 = *(*int32)(unsafe.Add(a, uint32(iU<<2)+uint32(_consts[44])))
	f3 = f2 * f2 << 7
	f4 = do
	goto bq
br:
	*(*uint8)(unsafe.Add(a, uint32(b)+310)) = uint8(c)
	f5 = dp
	goto bs
bt:
	*(*uint8)(unsafe.Add(a, uint32(b)+311)) = uint8(c)
	f7 = f6
	goto bu
bv:
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(c)
	f8 = ak
	goto bw
bx:
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(c)
	iV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	f9 = *(*int32)(unsafe.Add(a, uint32(iV<<2)+uint32(_consts[44])))
	ga = f9 * f9 << 7
	gb = dq
	goto by
bz:
	*(*uint8)(unsafe.Add(a, uint32(b)+314)) = uint8(c)
	gc = dr
	goto bA
bB:
	*(*uint8)(unsafe.Add(a, uint32(b)+315)) = uint8(c)
	ge = gd
	goto bC
bD:
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(c)
	gf = ds
	goto bE
bF:
	*(*uint8)(unsafe.Add(a, uint32(b)+317)) = uint8(c)
	iW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	gg = *(*int32)(unsafe.Add(a, uint32(iW<<2)+uint32(_consts[44])))
	gh = gg * gg << 7
	gi = dt
	goto bG
bH:
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(c)
	gj = du
	goto bI
bJ:
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(c)
	gl = gk
	goto bK
bL:
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(c)
	gn = P
	goto bM
bN:
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(c)
	iX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	gp = *(*int32)(unsafe.Add(a, uint32(iX<<2)+uint32(_consts[44])))
	gq = gp * gp << 7
	gr = dv
	goto bO
bP:
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(c)
	gs = dw
	goto bQ
bR:
	*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(c)
	gu = gt
	goto bS
bT:
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(c)
	gv = al
	goto bU
bV:
	*(*uint8)(unsafe.Add(a, uint32(b)+325)) = uint8(c)
	iY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	gw = *(*int32)(unsafe.Add(a, uint32(iY<<2)+uint32(_consts[44])))
	gx = gw * gw << 7
	gy = dx
	goto bW
bX:
	*(*uint8)(unsafe.Add(a, uint32(b)+326)) = uint8(c)
	gz = dy
	goto bY
bZ:
	*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(c)
	gB = gA
	goto b0
b1:
	*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(c)
	gC = am
	goto b2
b3:
	*(*uint8)(unsafe.Add(a, uint32(b)+329)) = uint8(c)
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	gD = *(*int32)(unsafe.Add(a, uint32(iZ<<2)+uint32(_consts[44])))
	gE = gD * gD << 7
	gF = dz
	goto b4
b5:
	*(*uint8)(unsafe.Add(a, uint32(b)+330)) = uint8(c)
	gG = dA
	goto b6
b7:
	*(*uint8)(unsafe.Add(a, uint32(b)+331)) = uint8(c)
	gI = gH
	goto b8
b9:
	*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(c)
	gJ = an
	goto ca
cb:
	*(*uint8)(unsafe.Add(a, uint32(b)+333)) = uint8(c)
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	gK = *(*int32)(unsafe.Add(a, uint32(i0<<2)+uint32(_consts[44])))
	gL = gK * gK << 7
	gM = dB
	goto cc
cd:
	*(*uint8)(unsafe.Add(a, uint32(b)+334)) = uint8(c)
	gN = dC
	goto ce
cf:
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(c)
	gP = gO
	goto cg
ch:
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(c)
	gQ = ao
	goto ci
cj:
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(c)
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	gR = *(*int32)(unsafe.Add(a, uint32(i1<<2)+uint32(_consts[44])))
	gS = gR * gR << 7
	gT = dD
	goto ck
cl:
	*(*uint8)(unsafe.Add(a, uint32(b)+338)) = uint8(c)
	gU = dE
	goto cm
cn:
	*(*uint8)(unsafe.Add(a, uint32(b)+339)) = uint8(c)
	gW = gV
	goto co
cp:
	*(*uint8)(unsafe.Add(a, uint32(b)+340)) = uint8(c)
	gX = ap
	goto cq
cr:
	*(*uint8)(unsafe.Add(a, uint32(b)+341)) = uint8(c)
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	gY = *(*int32)(unsafe.Add(a, uint32(i2<<2)+uint32(_consts[44])))
	gZ = gY * gY << 7
	g0 = dF
	goto cs
ct:
	*(*uint8)(unsafe.Add(a, uint32(b)+342)) = uint8(c)
	g1 = dG
	goto cu
cv:
	*(*uint8)(unsafe.Add(a, uint32(b)+343)) = uint8(c)
	g3 = g2
	goto cw
cx:
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(c)
	g4 = aq
	goto cy
cz:
	*(*uint8)(unsafe.Add(a, uint32(b)+345)) = uint8(c)
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	g5 = *(*int32)(unsafe.Add(a, uint32(i3<<2)+uint32(_consts[44])))
	g6 = g5 * g5 << 7
	g7 = dH
	goto cA
cB:
	*(*uint8)(unsafe.Add(a, uint32(b)+346)) = uint8(c)
	g8 = dI
	goto cC
cD:
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(c)
	ha = g9
	goto cE
cF:
	*(*uint8)(unsafe.Add(a, uint32(b)+348)) = uint8(c)
	hb = dJ
	goto cG
cH:
	*(*uint8)(unsafe.Add(a, uint32(b)+349)) = uint8(c)
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	hc = *(*int32)(unsafe.Add(a, uint32(i4<<2)+uint32(_consts[44])))
	hd = hc * hc << 7
	he = dK
	goto cI
cJ:
	*(*uint8)(unsafe.Add(a, uint32(b)+350)) = uint8(c)
	hf = dL
	goto cK
cL:
	*(*uint8)(unsafe.Add(a, uint32(b)+351)) = uint8(c)
	hh = hg
	goto cM
cN:
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(c)
	hi = ar
	goto cO
cP:
	*(*uint8)(unsafe.Add(a, uint32(b)+353)) = uint8(c)
	i5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	hj = *(*int32)(unsafe.Add(a, uint32(i5<<2)+uint32(_consts[44])))
	hk = hj * hj << 7
	hl = dM
	goto cQ
cR:
	*(*uint8)(unsafe.Add(a, uint32(b)+354)) = uint8(c)
	hm = dN
	goto cS
cT:
	*(*uint8)(unsafe.Add(a, uint32(b)+355)) = uint8(c)
	ho = hn
	goto cU
cV:
	*(*uint8)(unsafe.Add(a, uint32(b)+356)) = uint8(c)
	hp = as
	goto cW
cX:
	*(*uint8)(unsafe.Add(a, uint32(b)+357)) = uint8(c)
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	hq = *(*int32)(unsafe.Add(a, uint32(i6<<2)+uint32(_consts[44])))
	hr = hq * hq << 7
	hs = dO
	goto cY
cZ:
	*(*uint8)(unsafe.Add(a, uint32(b)+358)) = uint8(c)
	ht = dP
	goto c0
c1:
	*(*uint8)(unsafe.Add(a, uint32(b)+359)) = uint8(c)
	hv = hu
	goto c2
c3:
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(c)
	hw = at
	goto c4
c5:
	*(*uint8)(unsafe.Add(a, uint32(b)+361)) = uint8(c)
	i7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	hx = *(*int32)(unsafe.Add(a, uint32(i7<<2)+uint32(_consts[44])))
	hy = hx * hx << 7
	hz = dQ
	goto c6
c7:
	*(*uint8)(unsafe.Add(a, uint32(b)+362)) = uint8(c)
	hA = dR
	goto c8
c9:
	*(*uint8)(unsafe.Add(a, uint32(b)+363)) = uint8(c)
	hC = hB
	goto da
db:
	*(*uint8)(unsafe.Add(a, uint32(b)+364)) = uint8(c)
	hD = au
	goto dc
dd:
	*(*uint8)(unsafe.Add(a, uint32(b)+365)) = uint8(c)
	i8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	hE = *(*int32)(unsafe.Add(a, uint32(i8<<2)+uint32(_consts[44])))
	hF = hE * hE << 7
	hG = dS
	goto de
df:
	*(*uint8)(unsafe.Add(a, uint32(b)+366)) = uint8(c)
	hH = dT
	goto dg
dh:
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(c)
	hJ = hI
	goto di
dj:
	*(*uint8)(unsafe.Add(a, uint32(b)+368)) = uint8(c)
	hK = av
	goto dk
dl:
	*(*uint8)(unsafe.Add(a, uint32(b)+369)) = uint8(c)
	i9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	hL = *(*int32)(unsafe.Add(a, uint32(i9<<2)+uint32(_consts[44])))
	hM = hL * hL << 7
	hN = dU
	goto dm
dn:
	*(*uint8)(unsafe.Add(a, uint32(b)+370)) = uint8(c)
	hO = dV
	goto do
dp:
	*(*uint8)(unsafe.Add(a, uint32(b)+371)) = uint8(c)
	hQ = hP
	goto dq
dr:
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(c)
	hR = aw
	goto ds
dt:
	*(*uint8)(unsafe.Add(a, uint32(b)+373)) = uint8(c)
	ja = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	hS = *(*int32)(unsafe.Add(a, uint32(ja<<2)+uint32(_consts[44])))
	hT = hS * hS << 7
	hU = dW
	goto du
dv:
	*(*uint8)(unsafe.Add(a, uint32(b)+374)) = uint8(c)
	hV = dX
	goto dw
dx:
	*(*uint8)(unsafe.Add(a, uint32(b)+375)) = uint8(c)
	hX = hW
	goto dy
dz:
	*(*uint8)(unsafe.Add(a, uint32(b)+376)) = uint8(c)
	hY = ax
	goto dA
dB:
	*(*uint8)(unsafe.Add(a, uint32(b)+377)) = uint8(c)
	jb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	hZ = *(*int32)(unsafe.Add(a, uint32(jb<<2)+uint32(_consts[44])))
	h0 = hZ * hZ << 7
	h1 = dY
	goto dC
dD:
	*(*uint8)(unsafe.Add(a, uint32(b)+378)) = uint8(c)
	h2 = dZ
	goto dE
dF:
	*(*uint8)(unsafe.Add(a, uint32(b)+379)) = uint8(c)
	h4 = h3
	goto dG
dH:
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(c)
	h5 = d0
	goto dI
dJ:
	*(*uint8)(unsafe.Add(a, uint32(b)+381)) = uint8(c)
	jc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	h6 = *(*int32)(unsafe.Add(a, uint32(jc<<2)+uint32(_consts[44])))
	h7 = h6 * h6 << 7
	h8 = d1
	goto dK
dL:
	*(*uint8)(unsafe.Add(a, uint32(b)+382)) = uint8(c)
	h9 = d2
	goto dM
dN:
	*(*uint8)(unsafe.Add(a, uint32(b)+383)) = uint8(c)
	ib = ia
	goto dO
}
func Fn23590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var av, hR, c, b, n, o, aR, Y, eT, by, eU, q, aS, Z, eV, eW int32
	var eX, eY, dq, ca, dr, cb, ds, w, aT, aa, eZ, P, r, e0, p, dt int32
	var du, hS, e1, e2, Q, cc, dv, e3, dw, hT, x, aU, ab, e4, dx, y int32
	var aV, ac, e5, dy, e6, hU, hV, e7, dz, dA, hW, e8, e9, R, cd, dB int32
	var fa, dC, hX, z, aW, ad, fb, dD, A, aX, ae, fc, dE, aY, fd, fe int32
	var af, d, dF, ff, fg, ce, bz, hY, ag, dG, dH, aZ, fh, hZ, k, bA int32
	var bB, cf, h0, fi, fj, cg, ch, S, bC, bD, ci, h1, fk, fl, cj, aw int32
	var fm, dI, ck, a0, cl, fn, bE, cm, h2, fo, fp, cn, co, B, cp, bF int32
	var cq, h3, fq, fr, cr, a1, a2, fs, ax, cs, ft, fu, fv, a3, ct, h4 int32
	var fw, dJ, dK, h5, dL, bG, dM, fx, bH, a4, fy, fz, dN, fA, cu, bI int32
	var h6, a5, a6, h7, a7, cv, fB, dO, a8, cw, h8, fC, fD, cx, ay, fE int32
	var a9, dP, C, ba, ah, dQ, dR, f, fF, dS, fG, bb, dT, h9, fH, cy int32
	var ia, g, dU, fI, dV, az, cz, fJ, fK, fL, bJ, cA, ib, dW, dX, fM int32
	var fN, h, i, s, ai, cB, dY, dZ, t, cC, ic, cD, id, ie, ig, fO int32
	var fP, d0, D, bc, aj, cE, ih, cF, ak, d1, fQ, d2, fR, fS, fT, bK int32
	var fU, fV, cG, d3, cH, d4, d5, fW, aA, cI, ii, fX, fY, bd, aB, fZ int32
	var f0, f1, d6, f2, ij, d7, cJ, d8, d9, f3, E, cK, ik, il, im, f4 int32
	var f5, aC, aD, ea, F, be, al, cL, cM, f6, f7, bf, aE, f8, bg, f9 int32
	var ga, gb, aF, cN, gc, gd, ge, bL, bM, in, eb, gf, cO, gg, gh, ec int32
	var gi, gj, cP, gk, ed, bN, aG, cQ, io, gl, gm, bO, bP, gn, bQ, gp int32
	var cR, gq, gr, gs, bh, ee, ef, gt, cS, eg, bR, cT, cU, ip, iq, ir int32
	var bi, G, bj, am, gu, cV, H, bk, an, gv, bS, eh, ao, ei, gw, gx int32
	var cW, bT, is, ej, gy, bU, it, ek, cX, el, gz, bl, gA, em, cY, cZ int32
	var en, eo, gB, ep, aH, bV, bW, iu, bX, T, gC, eq, iv, gD, bm, aI int32
	var er, c0, gE, gF, aJ, aK, ap, bY, bZ, bn, es, bo, gG, b0, gH, gI int32
	var gJ, et, gK, eu, ev, iw, gL, c1, ix, b1, ew, ex, gM, ey, gN, b2 int32
	var gO, gP, gQ, ez, gR, eA, eB, iy, gS, c2, iz, b3, iA, gT, gU, gV int32
	var c3, c4, c5, b4, eC, c6, eD, c7, eE, eF, eG, c8, b5, c9, U, gW int32
	var eH, iB, gX, bp, aL, gY, eI, gZ, g0, g1, g2, V, g3, aM, u, b6 int32
	var iC, da, g4, g5, g6, eJ, g7, db, g8, g9, dc, dd, ha, hb, hc, b7 int32
	var hd, he, eK, hf, aN, hg, hh, I, bq, aq, hi, eL, J, br, ar, hj int32
	var W, K, bs, as, hk, de, L, bt, at, hl, df, bu, bv, hm, iD, dg int32
	var dh, eM, hn, ho, aO, bw, iE, hp, N, aP, di, b8, iF, dj, hq, iG int32
	var j, iH, iI, hr, hs, iJ, ht int32
	var iK, iL, iM, iN, iO, iP, iQ, hu, iR, iS, hv, hw, iT, hx, dk, hy float64
	var eN, hz, b9, iU, iV, hA, iW, iX, iY, iZ, i0, i1, i2, i3, i4, bx float64
	var hB, hC, v, hD, hE, i5, e float64
	var O, eO, X, dl, dm, hF, aQ, hG, au, hH, eP, hI, dn, hJ, eQ, eR int64
	var hK, eS, hL, hM, hN, do, i6, dp, l, hO, hP, hQ, i7 int64
	_ = iI
	av = 0
	hR = m.G0
	c = hR - 848
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = l1
	*(*int32)(unsafe.Add(a, uint32(l3))) = av
	b = l2 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+840)) = b
	if l2 == av {
		goto bw
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&24 != 0 {
		goto bx
	}
	dq = n
	ca = l1
by:
	switch dq&255 - 43 {
	case 0, 2:
		goto bz
	default:
		P = ca
		r = av
	}
bA:
	e0 = o & 64
	p = o & 4
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dt != 0 {
		goto bB
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e6 == 0 {
		goto bC
	}
	if e0 != 0 {
		goto aF
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	dz = e6
	dA = hV
bD:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if hW != dA&255 {
		aY = dA
		goto N
	}
	e8 = 1
	e9 = P + e8
	R = e9
	cd = e9
	dB = dz + e8
bE:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if fa == 0 {
		goto bF
	}
	if R != b {
		goto bG
	}
bH:
	iR = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iR
a:
	m.G0 = c + 848
	return e
bw:
	iK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = iK
	goto a
bx:
	if 128 <= n {
		goto bI
	}
	if uint32(n) < 33 {
		goto bJ
	}
O:
	Y = 0
d:
	if Y&1 != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = l1
	eX = n
	eY = l1
bL:
	dq = eX
	ca = eY
	goto by
bJ:
	Y = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(n)) % 64)))
	goto d
bI:
	aR = 1
	if n <= 8191 {
		goto bM
	}
	switch n + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		Y = aR
		goto d
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto O
	default:
	}
	if n == 12288 {
		Y = aR
		goto d
	}
	if n != 65279 {
		goto O
	}
	Y = aR
	goto d
bM:
	if n == 160 {
		Y = aR
		goto d
	}
	if n == 5760 {
		Y = aR
		goto d
	}
	if n != 6158 {
		goto O
	}
	Y = aR
	goto d
bK:
	if l2 != 1 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	iL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = iL
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = by
	if o&8 != 0 {
		eX = q
		eY = by
		goto bL
	}
	iM = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iM
	goto a
bN:
	eT = 1
	by = l1 + eT
	eU = l2 - eT
bQ:
	q = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	if 128 <= q {
		goto bR
	}
	if uint32(q) < 33 {
		goto bS
	}
P:
	Z = 0
e:
	if Z&1 == 0 {
		goto bP
	}
	eV = 1
	eW = eU - eV
	if eW != 0 {
		by = by + eV
		eU = eW
		goto bQ
	}
	goto bO
bS:
	Z = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(q)) % 64)))
	goto e
bR:
	aS = 1
	if q <= 8191 {
		goto bT
	}
	switch q + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		Z = aS
		goto e
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto P
	default:
	}
	if q == 12288 {
		Z = aS
		goto e
	}
	if q != 65279 {
		goto P
	}
	Z = aS
	goto e
bT:
	if q == 160 {
		Z = aS
		goto e
	}
	if q == 5760 {
		Z = aS
		goto e
	}
	if q != 6158 {
		goto P
	}
	Z = aS
	goto e
bz:
	dr = ca + 1
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = dr
	if dr != b {
		goto bU
	}
bV:
	iN = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iN
	goto a
bW:
	if o&32 != 0 {
		goto aG
	}
	if cb == 0 {
		goto aG
	}
	iO = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iO
	goto a
bU:
	cb = 0
bX:
	ds = cb + dr
	w = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	if 128 <= w {
		goto bY
	}
	if uint32(w) < 33 {
		goto bZ
	}
Q:
	aa = 0
f:
	if aa&1 == 0 {
		goto bW
	}
	eZ = cb + 1
	if l2+l1+(ca^-1) != eZ {
		cb = eZ
		goto bX
	}
	goto bV
bZ:
	aa = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(w)) % 64)))
	goto f
bY:
	aT = 1
	if w <= 8191 {
		goto b0
	}
	switch w + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aa = aT
		goto f
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto Q
	default:
	}
	if w == 12288 {
		aa = aT
		goto f
	}
	if w != 65279 {
		goto Q
	}
	aa = aT
	goto f
b0:
	if w == 160 {
		aa = aT
		goto f
	}
	if w == 5760 {
		aa = aT
		goto f
	}
	if w != 6158 {
		goto Q
	}
	aa = aT
	goto f
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = ds
	P = ds
	r = base.B2i32(dq == 45)
	goto bA
aH:
	i5 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = i5
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ht - l1
	if r != 0 {
		goto b1
	}
	hE = float64(0)
b2:
	e = hE
	goto a
g:
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48+N))) = uint8(di)
	if N <= di {
		dj = di
		goto aJ
	}
	b8 = N
b3:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b8+(c+47)))))
	if iF == 48 {
		goto b4
	}
	dj = b8
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 48
	i6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i6
	hq = N - dj + aP
	iG = m.G0
	j = iG - 80
	m.G0 = j
	dp = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = dp
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = dp
	iH = Fn23588(m, j+32, hq, j+72)
	a = m.M
	bx = *(*float64)(unsafe.Add(a, uint32(j)+72))
	if iH != 0 {
		v = bx
		goto c
	}
	l = base.I64_reinterpret_f64(bx)
	iI = base.B2i32(l&9218868437227405312 == 0)
	if l&9218868437227405312 == 0 {
		goto b5
	}
	hr = base.I32_wrap_i64(int64(uint64(l)>>52))&2047 - 1076
b6:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = hr
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = dp
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dp
	hO = 1
	if l&9218868437227405312 == 0 {
		goto b7
	}
	hP = 9007199254740993
b8:
	hQ = l<<(uint(hO)%64)&9007199254740990 | hP
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = hQ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = hQ
	i7 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = i7
	hs = Fn23589(m, j+24, hq, j+8)
	a = m.M
	if hs < 0 {
		v = bx
		goto c
	}
	if hs != 0 {
		goto b9
	}
	if l&1 == 0 {
		v = bx
		goto c
	}
	if l < 0 {
		goto ca
	}
	v = base.F64_reinterpret_i64(l + 1)
c:
	m.G0 = j + 80
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+844))
	*(*int32)(unsafe.Add(a, uint32(l3))) = iJ - l1
	if r != 0 {
		goto cb
	}
	hD = v
cc:
	e = hD
	goto a
u:
	iE = 49
	*(*uint8)(unsafe.Add(a, uint32(c+48+aO))) = uint8(iE)
	hp = 1
	N = aO + hp
	aP = bw - hp
	goto g
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = hn
	ho = c8 + ap
	if c9&1 == 0 {
		N = b5
		aP = ho
		goto g
	}
	aO = b5
	bw = ho
	goto u
aL:
	if bY&1 != 0 {
		aO = aK
		bw = ap
		goto u
	}
	N = aK
	aP = ap
	goto g
v:
	i4 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = i4
	goto a
N:
	fd = o & 16
	fe = 0
	if aY&255 != 48 {
		goto cd
	}
	af = P + 1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	if d == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = af
	if af == b {
		goto cf
	}
	dF = P + 2
	if dF == b {
		bz = af
		goto A
	}
	ff = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if ff != d {
		ag = af
		dG = ff
		goto aM
	}
	fg = int32(*(*int8)(unsafe.Add(a, uint32(dF))))
	if 57 < uint32(fg) {
		bz = af
		goto A
	}
	if 9 < uint32(fg-48) {
		bz = af
		goto A
	}
	ce = dF
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = ce
	if ce != b {
		bz = ce
		goto A
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	if r != 0 {
		goto ch
	}
	hw = float64(0)
ci:
	e = hw
	goto a
aF:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e7 != 0 {
		dz = e7
		dA = du
		goto bD
	}
	aY = du
	goto N
bB:
	if e0 != 0 {
		goto aF
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if du != hS {
		goto cj
	}
	e1 = 1
	e2 = P + e1
	Q = e2
	cc = e2
	dv = dt + e1
ck:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if e3 == 0 {
		goto cl
	}
	if Q != b {
		goto cm
	}
cn:
	iP = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iP
	goto a
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = Q
	if o&20 != 0 {
		goto aN
	}
	if Q == b {
		goto aN
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iQ
	goto a
cm:
	dw = 1
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if e3 == hT {
		Q = Q + dw
		cc = cc + dw
		dv = dv + dw
		goto ck
	}
	goto cn
aN:
	if p != 0 {
		dy = cc
		goto aO
	}
	if Q == b {
		dy = cc
		goto aO
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if 128 <= x {
		goto co
	}
	if uint32(x) < 33 {
		goto cp
	}
R:
	ab = 0
h:
	if ab&1 == 0 {
		goto v
	}
	e4 = Q + 1
	if b != e4 {
		goto cq
	}
cr:
	dy = l2 + l1
aO:
	*(*int32)(unsafe.Add(a, uint32(l3))) = dy - l1
	if r != 0 {
		goto cs
	}
	hu = math.Float64frombits(uint64(0x7ff0000000000000))
ct:
	e = hu
	goto a
cp:
	ab = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(x)) % 64)))
	goto h
co:
	aU = 1
	if x <= 8191 {
		goto cu
	}
	switch x + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ab = aU
		goto h
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto R
	default:
	}
	if x == 12288 {
		ab = aU
		goto h
	}
	if x != 65279 {
		goto R
	}
	ab = aU
	goto h
cu:
	if x == 160 {
		ab = aU
		goto h
	}
	if x == 5760 {
		ab = aU
		goto h
	}
	if x != 6158 {
		goto R
	}
	ab = aU
	goto h
cq:
	dx = e4
cv:
	y = int32(*(*int8)(unsafe.Add(a, uint32(dx))))
	if 128 <= y {
		goto cw
	}
	if uint32(y) < 33 {
		goto cx
	}
S:
	ac = 0
i:
	if ac&1 == 0 {
		goto v
	}
	e5 = dx + 1
	if e5 != b {
		dx = e5
		goto cv
	}
	goto cr
cx:
	ac = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(y)) % 64)))
	goto i
cw:
	aV = 1
	if y <= 8191 {
		goto cy
	}
	switch y + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ac = aV
		goto i
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto S
	default:
	}
	if y == 12288 {
		ac = aV
		goto i
	}
	if y != 65279 {
		goto S
	}
	ac = aV
	goto i
cy:
	if y == 160 {
		ac = aV
		goto i
	}
	if y == 5760 {
		ac = aV
		goto i
	}
	if y != 6158 {
		goto S
	}
	ac = aV
	goto i
cs:
	hu = math.Float64frombits(uint64(0xfff0000000000000))
	goto ct
bC:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aY = hU
	goto N
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = R
	if o&20 != 0 {
		goto aP
	}
	if R == b {
		goto aP
	}
	iS = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iS
	goto a
bG:
	dC = 1
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if fa == hX {
		R = R + dC
		cd = cd + dC
		dB = dB + dC
		goto bE
	}
	goto bH
aP:
	if p != 0 {
		dE = cd
		goto aQ
	}
	if R == b {
		dE = cd
		goto aQ
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if 128 <= z {
		goto cz
	}
	if uint32(z) < 33 {
		goto cA
	}
T:
	ad = 0
j:
	if ad&1 == 0 {
		goto v
	}
	fb = R + 1
	if b != fb {
		goto cB
	}
cC:
	dE = l2 + l1
aQ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = dE - l1
	if r != 0 {
		goto cD
	}
	hv = math.Float64frombits(uint64(0x7ff8000000000000))
cE:
	e = hv
	goto a
cA:
	ad = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(z)) % 64)))
	goto j
cz:
	aW = 1
	if z <= 8191 {
		goto cF
	}
	switch z + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ad = aW
		goto j
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto T
	default:
	}
	if z == 12288 {
		ad = aW
		goto j
	}
	if z != 65279 {
		goto T
	}
	ad = aW
	goto j
cF:
	if z == 160 {
		ad = aW
		goto j
	}
	if z == 5760 {
		ad = aW
		goto j
	}
	if z != 6158 {
		goto T
	}
	ad = aW
	goto j
cB:
	dD = fb
cG:
	A = int32(*(*int8)(unsafe.Add(a, uint32(dD))))
	if 128 <= A {
		goto cH
	}
	if uint32(A) < 33 {
		goto cI
	}
U:
	ae = 0
k:
	if ae&1 == 0 {
		goto v
	}
	fc = dD + 1
	if fc != b {
		dD = fc
		goto cG
	}
	goto cC
cI:
	ae = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(A)) % 64)))
	goto k
cH:
	aX = 1
	if A <= 8191 {
		goto cJ
	}
	switch A + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ae = aX
		goto k
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto U
	default:
	}
	if A == 12288 {
		ae = aX
		goto k
	}
	if A != 65279 {
		goto U
	}
	ae = aX
	goto k
cJ:
	if A == 160 {
		ae = aX
		goto k
	}
	if A == 5760 {
		ae = aX
		goto k
	}
	if A != 6158 {
		goto U
	}
	ae = aX
	goto k
cD:
	hv = math.Float64frombits(uint64(0xfff8000000000000))
	goto cE
aR:
	if 9 < uint32((cX-48)&255) {
		goto cK
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	bl = ek
	gA = el
	em = cX
	cY = 0
	cZ = fe
	en = av
	eo = av
cL:
	if cY <= 771 {
		goto cM
	}
	ep = cY
	aH = cZ
	bV = en + 1
	bW = eo | base.B2i32(em&255 != 48)
cN:
	if gA&1 != 0 {
		goto cO
	}
	bX = 0
cP:
	if gz == 0 {
		goto cQ
	}
	T = bl + 1
	gC = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	if 57 < uint32(gC) {
		goto cR
	}
	if 9 < uint32(gC-48) {
		goto cS
	}
	if b == T {
		goto cT
	}
	eq = bl + 2
	if b == eq {
		aI = T
		goto B
	}
	iv = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if gz != iv {
		aI = T
		goto B
	}
	gD = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	if 57 < uint32(gD) {
		aI = T
		goto B
	}
	if 9 < uint32(gD-48) {
		aI = T
		goto B
	}
	bm = eq
V:
	if bm == b {
		goto cU
	}
	aI = bm
B:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32((er-48)&255) < 10 {
		bl = aI
		gA = bX
		em = er
		cY = ep
		cZ = aH
		en = bV
		eo = bW
		goto cL
	}
	c0 = aI
	gE = bX
	gF = er
	aJ = ep
	aK = aH
	ap = bV
	bY = bW
cV:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = c0
	bZ = 0
	bn = base.B2i32(aJ != bZ) & gE
	if gF&255 == 46 {
		goto cW
	}
	V = c0
	g3 = aJ
	aM = bZ
	u = aK
	b6 = bY
cX:
	if aY&255 == 48 {
		goto W
	}
	if aM != 0 {
		goto W
	}
	if g3 != 0 {
		goto W
	}
	iW = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iW
	goto a
cd:
	ek = P
	cX = aY
	el = 0
	goto aR
aM:
	if o&129 != 0 {
		goto cY
	}
	if dG&255 != 48 {
		bU = ag
		goto aS
	}
cZ:
	eh = ag
c0:
	ao = eh + 1
	if d == 0 {
		goto c1
	}
	if ao == b {
		goto c2
	}
	ei = eh + 2
	if b == ei {
		goto c3
	}
	gw = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if d != gw {
		goto c4
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(ei))))
	if 57 < uint32(gx) {
		goto c5
	}
	if 9 < uint32(gx-48) {
		bT = ao
		goto X
	}
	cW = ei
c6:
	if cW == b {
		ht = cW
		goto aI
	}
	bT = cW
X:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	ej = bT
	gy = is
c7:
	if gy&255 == 48 {
		eh = ej
		goto c0
	}
	bU = ej
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = bU
	it = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	ek = bU
	cX = it
	el = int32(uint32(o&2) >> 1)
	goto aR
A:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	ag = bz
	dG = hY
	goto aM
ce:
	ce = af
	goto cg
ch:
	hw = math.Float64frombits(uint64(0x8000000000000000))
	goto ci
cY:
	dH = dG & 255
	if dH == 48 {
		goto cZ
	}
	if base.B2i32(dH != 120)&base.B2i32(dH != 88) != 0 {
		bU = ag
		goto aS
	}
	aZ = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = aZ
	if aZ == b {
		goto c8
	}
	if o&128 != 0 {
		goto c9
	}
da:
	fF = 0
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if base.B2i32(uint32(dS) < 64)&base.B2i32(uint32(base.I32_extend8_s(dS)-48) < 10) != 0 {
		bb = fF
		goto aT
	}
	fG = dS - 65
	if 38 <= uint32(fG&255) {
		goto aH
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(270582939711))>>(uint(base.I64_extend_i32_u(fG))%64)))&1 == 0 {
		goto aH
	}
	bb = fF
aT:
	dT = 0
	h9 = base.B2i32(p != dT)
	hx = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	fH = 48
	cy = c + fH
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(ia)
	g = c + 844
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if fI == fH {
		goto db
	}
	fM = dU
	fN = fI
dc:
	h = fM
	i = fN
	s = 0
	ai = dT
	O = 0
w:
	cB = base.I32_extend8_s(i)
	dY = cB - 48
	if 63 < cB {
		goto aU
	}
	if 9 < uint32(dY) {
		goto aU
	}
	eO = base.I64_extend8_s(base.I64_extend_i32_u(i)) - 48
aV:
	if ai&1 != 0 {
		goto dd
	}
	ak = s
de:
	X = eO + O<<4
	d1 = base.I32_wrap_i64(X >> 53)
	if d1 != 0 {
		goto df
	}
	if d == 0 {
		goto dg
	}
	E = h + 1
	if uint32((i-65)&255) < 6 {
		goto Y
	}
	if 96 < cB {
		goto Y
	}
	if base.B2i32(uint32(i&255) < 64)&base.B2i32(uint32(dY) < 10) != 0 {
		goto Y
	}
	aC = E
Z:
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != b {
		bR = aC
		cT = ak
		cU = ai
		do = X
		goto C
	}
	bf = aC
	aE = ak
	aQ = X
y:
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(f8)
	if bb == f8 {
		cR = aE
		au = aQ
		goto dh
	}
	bg = bf
	f9 = aE
	hG = aQ
di:
	if d == 0 {
		goto dj
	}
	ga = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	gb = ga & 255
	if base.B2i32(uint32(gb) < 64)&base.B2i32(uint32(ga-48) < 10) != 0 {
		goto aW
	}
	switch gb - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aW
	default:
	}
	bL = bg + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	bM = bL
ab:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	eb = bM
	gf = in
dk:
	cO = 0
	switch gf&255 - 43 {
	case 0:
		gg = cO
		goto aX
	default:
		ec = eb
		gi = cO
	case 2:
		goto dl
	}
dm:
	gj = int32(*(*int8)(unsafe.Add(a, uint32(ec))))
	if 9 < uint32(gj-48) {
		bQ = cO
		goto ac
	}
	cP = cO
	gk = gj
	ed = ec
dn:
	if uint32(cP+97200) < 194401 {
		goto do
	}
	bN = cP
dp:
	aG = ed + 1
	if d == 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG == b {
		bQ = bN
		goto ac
	}
	cQ = ed + 2
	if b == cQ {
		goto dr
	}
	io = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if io != d {
		goto ds
	}
	gl = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	gm = gl & 255
	if base.B2i32(uint32(gm) < 64)&base.B2i32(uint32(gl-48) < 10) != 0 {
		bO = cQ
		goto ad
	}
	switch gm - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bO = cQ
		goto ad
	default:
		bP = aG
	}
ae:
	gn = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	if uint32(gn-48) < 10 {
		cP = bN
		gk = gn
		ed = bP
		goto dn
	}
	bQ = bN
ac:
	if gi != 0 {
		goto dt
	}
	gp = bQ
du:
	cR = gp + f9
	au = hG
dh:
	if au != 0 {
		goto dv
	}
	gq = 0
dw:
	if gq == 0 {
		goto dx
	}
	if 9007199254740992 <= uint64(au) {
		goto dy
	}
	bh = cR
	dn = au
dz:
	if 971 < bh {
		dk = math.Float64frombits(uint64(0x7ff0000000000000))
		goto aY
	}
	if bh < -1074 {
		dk = float64(0)
		goto aY
	}
	hJ = dn & 4503599627370496
	if bh == -1074 {
		goto aZ
	}
	if hJ != 0 {
		goto aZ
	}
	ee = bh
	eQ = dn
dA:
	ef = ee - 1
	eR = eQ << 1
	hK = eQ & 2251799813685248
	gt = base.B2i32(hK == 0)
	if ee < -1072 {
		cS = ef
		eg = gt
		eS = eR
		goto a0
	}
	if hK == 0 {
		ee = ef
		eQ = eR
		goto dA
	}
	cS = ef
	eg = gt
	eS = eR
a0:
	hL = base.I64_extend_i32_u(cS+1075) << 52
	if eg&1 != 0 {
		goto dB
	}
	hM = hL
dC:
	if cS == -1074 {
		goto dD
	}
	hN = hL
dE:
	dk = base.F64_reinterpret_i64(eS&4503599627370495 | hN)
aY:
	if r != 0 {
		goto dF
	}
	hy = dk
dG:
	eN = hy
a1:
	b9 = eN
af:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ir != 0 {
		e = b9
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+844))
	if fd == 0 {
		bS = bi
		goto D
	}
	if bi == b {
		bS = bi
		goto D
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	if 128 <= G {
		goto dH
	}
	if uint32(G) < 33 {
		goto dI
	}
ag:
	am = 0
l:
	if am&1 == 0 {
		bS = bi
		goto D
	}
	gu = bi + 1
	if b != gu {
		goto dJ
	}
dK:
	bS = b
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bS - l1
	e = b9
	goto a
c8:
	iT = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iT
	goto a
c9:
	fh = 0
	hZ = m.G0
	k = hZ - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aZ
	bA = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if base.B2i32(uint32(bA&255) <= 63)&base.B2i32(uint32(bA-48) < 10) != 0 {
		goto a2
	}
	if uint32((bA-97)&255) < 6 {
		goto a2
	}
	if uint32((bA-65)&255) <= 5 {
		goto dL
	}
	aw = aZ
	fm = bA
	dI = fh
dM:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aw
	if fm&255 == 46 {
		goto dN
	}
	if dI != 0 {
		a1 = aw
		goto ah
	}
	f = 0
b:
	m.G0 = k + 16
	if f != 0 {
		bb = 1
		goto aT
	}
	goto da
E:
	S = ch
F:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32(bC) <= 63 {
		goto dO
	}
dP:
	if uint32((bC-97)&255) < 6 {
		goto a3
	}
	if uint32((bC-65)&255) < 6 {
		goto a3
	}
	aw = S
	fm = bC
	dI = 1
	goto dM
ai:
	if cg != b {
		ch = cg
		goto E
	}
	f = 0
	goto b
a4:
	bB = ag + 2
	if b == bB {
		goto dQ
	}
	cf = ag + 3
	if cf == b {
		ch = bB
		goto E
	}
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	if h0 != d {
		ch = bB
		goto E
	}
	fi = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	fj = fi & 255
	if base.B2i32(uint32(fj) < 64)&base.B2i32(uint32(fi-48) < 10) != 0 {
		cg = cf
		goto ai
	}
	switch fj - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cg = cf
		goto ai
	default:
		ch = bB
		goto E
	}
a5:
	cg = ag + 2
	goto ai
dL:
	if d != 0 {
		goto a4
	}
	goto a5
a2:
	if d == 0 {
		goto a5
	}
	goto a4
dQ:
	f = 0
	goto b
dR:
	f = 0
	goto b
aj:
	if cj != b {
		S = cj
		goto F
	}
	goto dR
a6:
	cj = S + 1
	goto aj
a7:
	bD = S + 1
	if b == bD {
		goto dS
	}
	ci = S + 2
	if b == ci {
		S = bD
		goto F
	}
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	if h1 != d {
		S = bD
		goto F
	}
	fk = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	fl = fk & 255
	if base.B2i32(uint32(fl) < 64)&base.B2i32(uint32(fk-48) < 10) != 0 {
		cj = ci
		goto aj
	}
	switch fl - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cj = ci
		goto aj
	default:
		S = bD
		goto F
	}
dT:
	if d == 0 {
		goto a6
	}
	goto a7
dO:
	if uint32(base.I32_extend8_s(bC)-48) < 10 {
		goto dT
	}
	goto dP
a3:
	if d != 0 {
		goto a7
	}
	goto a6
dS:
	f = 0
	goto b
ah:
	a2 = 0
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if fs|32 != 112 {
		f = a2
		goto b
	}
	if d == 0 {
		goto dU
	}
	ax = a1 + 1
	if 5 < uint32((fs-97)&255) {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ax
	if ax == b {
		f = a2
		goto b
	}
	cs = a1 + 2
	if cs == b {
		ct = ax
		goto a8
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if ft != d {
		fw = ax
		dJ = ft
		goto dW
	}
	fu = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	fv = fu & 255
	if base.B2i32(uint32(fv) < 64)&base.B2i32(uint32(fu-48) < 10) != 0 {
		a3 = cs
		goto G
	}
	switch fv - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		a3 = cs
		goto G
	default:
		ct = ax
	}
a8:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	fw = ct
	dJ = h4
dW:
	switch dJ&255 - 43 {
	case 0, 2:
		goto dX
	default:
		dL = dJ
	}
dY:
	if 57 < uint32(dL&255) {
		f = a2
		goto b
	}
	if 9 < uint32(base.I32_extend8_s(dL)-48) {
		f = a2
		goto b
	}
	bG = 1
	dM = k + 8
	fx = k + 12
	bH = *(*int32)(unsafe.Add(a, uint32(dM)))
	if d == 0 {
		goto dZ
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	fy = 64
	if base.B2i32(uint32(a4-48) <= 9)&base.B2i32(uint32(a4) < uint32(fy)) != 0 {
		goto ak
	}
	if a4 < 97 {
		goto d0
	}
	if uint32(a4) < 103 {
		goto ak
	}
d0:
	if a4 < 65 {
		goto d1
	}
	if uint32(a4) < 71 {
		goto ak
	}
d1:
	a6 = bH + 1
H:
	*(*int32)(unsafe.Add(a, uint32(dM))) = a6
	h7 = *(*int32)(unsafe.Add(a, uint32(fx)))
	a7 = base.B2i32(a6 == h7)
z:
	if a7 != 0 {
		f = bG
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fB = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	if 57 < uint32(fB) {
		goto d2
	}
	if 9 < uint32(fB-48) {
		goto d3
	}
	dO = cv
d4:
	a8 = dO + 1
	if d == 0 {
		goto d5
	}
	if a8 == b {
		f = bG
		goto b
	}
	cw = dO + 2
	if cw == b {
		ay = a8
		goto al
	}
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if h8 != d {
		ay = a8
		goto al
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	fD = fC & 255
	if base.B2i32(uint32(fD) < 64)&base.B2i32(uint32(fC-48) < 10) != 0 {
		cx = cw
		goto am
	}
	switch fD - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cx = cw
		goto am
	default:
		ay = a8
	}
al:
	fE = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if 57 < uint32(fE) {
		a9 = ay
		goto an
	}
	if uint32(fE-48) < 10 {
		dO = ay
		goto d4
	}
	a9 = ay
an:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	if p != fh {
		f = bG
		goto b
	}
	if a9 == b {
		f = bG
		goto b
	}
	dP = a9
d6:
	C = int32(*(*int8)(unsafe.Add(a, uint32(dP))))
	if 128 <= C {
		goto d7
	}
	if uint32(C) < 33 {
		goto d8
	}
ao:
	ah = 0
m:
	dQ = ah & 1
	if dQ == 0 {
		f = dQ
		goto b
	}
	dR = dP + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dR
	if dR != b {
		dP = dR
		goto d6
	}
	f = dQ
	goto b
I:
	B = co
J:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 63 < uint32(cp) {
		goto a9
	}
	if 10 <= uint32(base.I32_extend8_s(cp)-48) {
		goto a9
	}
	if d == 0 {
		goto ba
	}
d9:
	bF = B + 1
	if bF == b {
		f = a0
		goto b
	}
	cq = B + 2
	if cq == b {
		B = bF
		goto J
	}
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	if h3 != d {
		B = bF
		goto J
	}
	fq = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	fr = fq & 255
	if base.B2i32(uint32(fr) < 64)&base.B2i32(uint32(fq-48) < 10) != 0 {
		cr = cq
		goto ap
	}
	switch fr - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cr = cq
		goto ap
	default:
		B = bF
		goto J
	}
aq:
	if b == cn {
		f = a0
		goto b
	}
	co = cn
	goto I
bb:
	cn = aw + 2
	goto aq
dN:
	ck = aw + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ck
	a0 = 0
	if ck == b {
		f = a0
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	fn = base.I32_extend8_s(cl)
	if base.B2i32(uint32(fn-48) < 10)&base.B2i32(uint32(cl) <= 63) != 0 {
		goto bc
	}
	if uint32((cl-97)&255) < 6 {
		goto bc
	}
	if fn < 65 {
		goto bd
	}
	if 70 < uint32(cl) {
		goto bd
	}
	if d != 0 {
		goto be
	}
	goto bb
bd:
	if dI != 0 {
		a1 = ck
		goto ah
	}
	f = a0
	goto b
be:
	bE = aw + 2
	if bE == b {
		f = a0
		goto b
	}
	cm = aw + 3
	if cm == b {
		co = bE
		goto I
	}
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	if h2 != d {
		co = bE
		goto I
	}
	fo = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	fp = fo & 255
	if base.B2i32(uint32(fp) < 64)&base.B2i32(uint32(fo-48) < 10) != 0 {
		cn = cm
		goto aq
	}
	switch fp - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cn = cm
		goto aq
	default:
		co = bE
		goto I
	}
bc:
	if d == 0 {
		goto bb
	}
	goto be
ea:
	f = a0
	goto b
ap:
	if b != cr {
		B = cr
		goto J
	}
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	a1 = B
	goto ah
ba:
	cr = B + 1
	goto ap
a9:
	if 6 <= uint32((cp-97)&255) {
		goto ec
	}
ed:
	if d != 0 {
		goto d9
	}
	goto ba
ec:
	if 6 <= uint32((cp-65)&255) {
		goto eb
	}
	goto ed
G:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a3
	if a3 == b {
		f = a2
		goto b
	}
	ct = a3
	goto a8
dU:
	a3 = a1 + 1
	goto G
dV:
	a3 = ax
	goto G
dX:
	dK = fw + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dK
	if dK == b {
		f = a2
		goto b
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	dL = h5
	goto dY
dZ:
	a6 = bH + 1
	goto H
ak:
	fz = 1
	dN = bH + fz
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	fA = *(*int32)(unsafe.Add(a, uint32(fx)))
	if dN == fA {
		a7 = fz
		goto z
	}
	cu = 0
	bI = bH + 2
	if bI == fA {
		a7 = cu
		goto z
	}
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(dN))))
	if h6 != d {
		a7 = cu
		goto z
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	if base.B2i32(uint32(a5-48) <= 9)&base.B2i32(uint32(a5) < uint32(fy)) != 0 {
		a6 = bI
		goto H
	}
	if a5 < 97 {
		goto ee
	}
	if uint32(a5) < 103 {
		a6 = bI
		goto H
	}
ee:
	if a5 < 65 {
		a7 = cu
		goto z
	}
	if 71 <= uint32(a5) {
		a7 = cu
		goto z
	}
	a6 = bI
	goto H
d2:
	a9 = cv
	goto an
d3:
	a9 = cv
	goto an
am:
	if b != cx {
		ay = cx
		goto al
	}
	f = bG
	goto b
d5:
	cx = a8
	goto am
d8:
	ah = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(C)) % 64)))
	goto m
d7:
	ba = 1
	if C <= 8191 {
		goto ef
	}
	switch C + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ah = ba
		goto m
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ao
	default:
	}
	if C == 12288 {
		ah = ba
		goto m
	}
	if C != 65279 {
		goto ao
	}
	ah = ba
	goto m
ef:
	if C == 160 {
		ah = ba
		goto m
	}
	if C == 5760 {
		ah = ba
		goto m
	}
	if C != 6158 {
		goto ao
	}
	ah = ba
	goto m
bf:
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(iq)
	if r != 0 {
		goto eg
	}
	hz = float64(0)
eh:
	b9 = hz
	goto af
db:
	dV = dU
ei:
	az = dV + 1
	if d == 0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az == b {
		goto bf
	}
	cz = dV + 2
	if b == cz {
		goto ek
	}
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	if d != fJ {
		goto el
	}
	fK = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	fL = fK & 255
	if base.B2i32(uint32(fL) < 64)&base.B2i32(uint32(fK-48) < 10) != 0 {
		bJ = cz
		goto ar
	}
	switch fL - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bJ = cz
		goto ar
	default:
		cA = az
	}
bg:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	dW = cA
	dX = ib
em:
	if dX&255 == 48 {
		dV = dW
		goto ei
	}
	fM = dW
	fN = dX
	goto dc
ar:
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ == b {
		goto bf
	}
	cA = bJ
	goto bg
ej:
	bJ = az
	goto ar
ek:
	cA = az
	goto bg
el:
	dW = az
	dX = fJ
	goto em
C:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	h = bR
	i = ip
	s = cT
	ai = cU
	O = do
	goto w
aU:
	if 97 <= cB {
		goto en
	}
	if !(5 < uint32((i-65)&255)) {
		eO = base.I64_extend_i32_u(i)&255 - 55
		goto aV
	}
eo:
	if bb != 0 {
		goto ep
	}
eq:
	if h9 == 0 {
		goto er
	}
	bf = h
	aE = s
	aQ = O
	goto y
en:
	if 102 < uint32(i&255) {
		goto eo
	}
	eO = base.I64_extend_i32_u(i)&255 - 87
	goto aV
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	bR = cF
	cT = s
	cU = 1
	do = O
	goto C
bh:
	cF = t
	goto as
bi:
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(ih)
	bg = h
	f9 = s
	hG = O
	goto di
er:
	if h == b {
		goto es
	}
	d0 = h
et:
	D = int32(*(*int8)(unsafe.Add(a, uint32(d0))))
	if 128 <= D {
		goto eu
	}
	if uint32(D) < 33 {
		goto ev
	}
at:
	aj = 0
n:
	if aj&1 == 0 {
		eN = hx
		goto a1
	}
	cE = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	if cE != b {
		d0 = cE
		goto et
	}
	bf = cE
	aE = s
	aQ = O
	goto y
ew:
	t = h + 1
	if d == 0 {
		goto bh
	}
	if 9 < uint32(dY) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	cC = 1
	if t == b {
		goto ex
	}
	cD = h + 2
	if b == cD {
		goto ey
	}
	ie = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if ie != d {
		goto ez
	}
	fO = int32(*(*int8)(unsafe.Add(a, uint32(cD))))
	fP = fO & 255
	if base.B2i32(uint32(fP) < 64)&base.B2i32(uint32(fO-48) < 10) != 0 {
		cF = cD
		goto as
	}
	switch fP - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cF = cD
		goto as
	default:
		bR = t
		cT = s
		cU = cC
		do = O
		goto C
	}
ep:
	dZ = i & 255
	if dZ == 46 {
		goto ew
	}
	if dZ == 80 {
		goto bi
	}
	if dZ == 112 {
		goto bi
	}
	goto eq
ex:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	h = t
	i = ic
	ai = cC
	goto w
ey:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	h = t
	i = id
	ai = cC
	goto w
ez:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	h = t
	i = ig
	ai = cC
	goto w
es:
	bf = h
	aE = s
	aQ = O
	goto y
ev:
	aj = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(D)) % 64)))
	goto n
eu:
	bc = 1
	if D <= 8191 {
		goto eA
	}
	switch D + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aj = bc
		goto n
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto at
	default:
	}
	if D == 12288 {
		aj = bc
		goto n
	}
	if D != 65279 {
		goto at
	}
	aj = bc
	goto n
eA:
	if D == 160 {
		aj = bc
		goto n
	}
	if D == 5760 {
		aj = bc
		goto n
	}
	if D != 6158 {
		goto at
	}
	aj = bc
	goto n
dd:
	ak = s - 4
	goto de
au:
	if p != dT {
		goto eB
	}
	if aD == b {
		goto eC
	}
	if bb != 0 {
		goto eD
	}
	ea = aD
eE:
	F = int32(*(*int8)(unsafe.Add(a, uint32(ea))))
	if 128 <= F {
		goto eF
	}
	if uint32(F) < 33 {
		goto eG
	}
av:
	al = 0
o:
	if al&1 == 0 {
		eN = hx
		goto a1
	}
	cL = ea + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != b {
		ea = cL
		goto eE
	}
	cM = cL
aw:
	f6 = 1
	f7 = f6 << (uint(bK-f6) % 32)
	if f7 < fV {
		goto eH
	}
	if f7 != fV {
		dm = dl
		goto bj
	}
	dm = dl + base.I64_extend_i32_u(base.I32_wrap_i64(dl)|(d4^-1))&1
bj:
	hF = int64(uint64(dm) >> 53)
	bf = cM
	aE = cH + base.I32_wrap_i64(hF)&1
	aQ = dm >> (uint(hF&1) % 64)
	goto y
df:
	fQ = 1
	if 2 <= d1 {
		goto eI
	}
	bK = fQ
eJ:
	dl = X >> (uint(base.I64_extend_i32_u(bK)) % 64)
	fU = -1
	fV = base.I32_wrap_i64(X) & int32(int64(fU<<(uint(bK)%32))^int64(fU))
	cG = h
	d3 = i
	cH = ak + bK
	d4 = 1
	d5 = ai
eK:
	if d == 0 {
		goto eL
	}
	fW = d3 & 255
	if base.B2i32(uint32(fW) < 64)&base.B2i32(uint32(base.I32_extend8_s(d3)-48) < 10) != 0 {
		goto bk
	}
	switch fW - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto bk
	default:
	}
eL:
	bd = cG + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd == b {
		aD = bd
		goto au
	}
	aB = bd
ax:
	if bb == 0 {
		goto eM
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if fZ != 46 {
		goto eN
	}
	f0 = 1
	f1 = aB + f0
	*(*int32)(unsafe.Add(a, uint32(g))) = f1
	d6 = f1
	f2 = f0
eO:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	d7 = d6
	cJ = ij
	d8 = f2
eP:
	d9 = cJ & 255
	if base.B2i32(uint32(d9) < 64)&base.B2i32(uint32(base.I32_extend8_s(cJ)-48) < 10) != 0 {
		goto bm
	}
	switch d9 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto bm
	default:
		aD = d7
		goto au
	}
eI:
	d2 = d1
	fR = fQ
eQ:
	fS = 1
	fT = fR + fS
	if 3 < uint32(d2) {
		d2 = int32(uint32(d2) >> (uint(fS) % 32))
		fR = fT
		goto eQ
	}
	bK = fT
	goto eJ
bk:
	aA = cG + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA == b {
		goto eR
	}
	cI = cG + 2
	if cI == b {
		aB = aA
		goto ax
	}
	ii = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if d != ii {
		aB = aA
		goto ax
	}
	fX = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	fY = fX & 255
	if base.B2i32(uint32(fY) < 64)&base.B2i32(uint32(fX-48) < 10) != 0 {
		bd = cI
		goto bl
	}
	switch fY - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bd = cI
		goto bl
	default:
		aB = aA
		goto ax
	}
eR:
	aD = aA
	goto au
eM:
	d6 = aB
	f2 = d5
	goto eO
eN:
	d7 = aB
	cJ = fZ
	d8 = d5
	goto eP
bm:
	if d8&1 != 0 {
		goto eS
	}
	f3 = cH + 4
eT:
	cG = d7
	d3 = cJ
	cH = f3
	d4 = d4 & base.B2i32(d9 == 48)
	d5 = d8
	goto eK
eS:
	f3 = cH
	goto eT
dg:
	aC = h + 1
	goto Z
Y:
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if b == E {
		goto eU
	}
	cK = h + 2
	if b == cK {
		goto eV
	}
	il = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if il != d {
		goto eW
	}
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	f5 = f4 & 255
	if base.B2i32(uint32(f5) < 64)&base.B2i32(uint32(f4-48) < 10) != 0 {
		aC = cK
		goto Z
	}
	switch f5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		aC = cK
		goto Z
	default:
		bR = E
		cT = ak
		cU = ai
		do = X
		goto C
	}
eU:
	bf = E
	aE = ak
	aQ = X
	goto y
eV:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	h = E
	i = ik
	s = ak
	O = X
	goto w
eW:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	h = E
	i = im
	s = ak
	O = X
	goto w
eB:
	cM = aD
	goto aw
eC:
	cM = aD
	goto aw
eD:
	cM = aD
	goto aw
eG:
	al = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(F)) % 64)))
	goto o
eF:
	be = 1
	if F <= 8191 {
		goto eX
	}
	switch F + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		al = be
		goto o
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto av
	default:
	}
	if F == 12288 {
		al = be
		goto o
	}
	if F != 65279 {
		goto av
	}
	al = be
	goto o
eX:
	if F == 160 {
		al = be
		goto o
	}
	if F == 5760 {
		al = be
		goto o
	}
	if F != 6158 {
		goto av
	}
	al = be
	goto o
eH:
	dm = dl + 1
	goto bj
dj:
	bL = bg + 1
	goto aa
aW:
	aF = bg + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF == b {
		bM = aF
		goto ab
	}
	cN = bg + 2
	if cN == b {
		bM = aF
		goto ab
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if d != gc {
		eb = aF
		gf = gc
		goto dk
	}
	gd = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	ge = gd & 255
	if base.B2i32(uint32(ge) < 64)&base.B2i32(uint32(gd-48) < 10) != 0 {
		bL = cN
		goto aa
	}
	switch ge - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bL = cN
		goto aa
	default:
		bM = aF
		goto ab
	}
aX:
	gh = eb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gh
	ec = gh
	gi = gg
	goto dm
dl:
	gg = 1
	goto aX
do:
	bN = cP*10 + gk - 48
	goto dp
ad:
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO == b {
		bQ = bN
		goto ac
	}
	bP = bO
	goto ae
dq:
	bO = aG
	goto ad
dr:
	bP = aG
	goto ae
ds:
	bP = aG
	goto ae
dt:
	gp = 0 - bQ
	goto du
dv:
	gq = cR
	goto dw
dx:
	if r != 0 {
		goto eY
	}
	hH = au
eZ:
	b9 = base.F64_convert_i64_s(hH)
	goto af
eY:
	if au == 0 {
		b9 = math.Float64frombits(uint64(0x8000000000000000))
		goto af
	}
	hH = 0 - au
	goto eZ
dy:
	gr = cR
	eP = au
e0:
	gs = gr + 1
	hI = int64(uint64(eP) >> 1)
	if 18014398509481983 < uint64(eP) {
		gr = gs
		eP = hI
		goto e0
	}
	bh = gs
	dn = hI
	goto dz
aZ:
	cS = bh
	eg = base.B2i32(hJ == 0)
	eS = dn
	goto a0
dB:
	hM = 0
	goto dC
dD:
	hN = hM
	goto dE
dF:
	hy = base.F64_neg(dk)
	goto dG
eg:
	hz = math.Float64frombits(uint64(0x8000000000000000))
	goto eh
dI:
	am = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(G)) % 64)))
	goto l
dH:
	bj = 1
	if G <= 8191 {
		goto e1
	}
	switch G + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		am = bj
		goto l
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ag
	default:
	}
	if G == 12288 {
		am = bj
		goto l
	}
	if G != 65279 {
		goto ag
	}
	am = bj
	goto l
e1:
	if G == 160 {
		am = bj
		goto l
	}
	if G == 5760 {
		am = bj
		goto l
	}
	if G != 6158 {
		goto ag
	}
	am = bj
	goto l
dJ:
	cV = gu
e2:
	H = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	if 128 <= H {
		goto e3
	}
	if uint32(H) < 33 {
		goto e4
	}
ay:
	an = 0
p:
	if an&1 == 0 {
		bS = cV
		goto D
	}
	gv = cV + 1
	if gv != b {
		cV = gv
		goto e2
	}
	goto dK
e4:
	an = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(H)) % 64)))
	goto p
e3:
	bk = 1
	if H <= 8191 {
		goto e5
	}
	switch H + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		an = bk
		goto p
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ay
	default:
	}
	if H == 12288 {
		an = bk
		goto p
	}
	if H != 65279 {
		goto ay
	}
	an = bk
	goto p
e5:
	if H == 160 {
		an = bk
		goto p
	}
	if H == 5760 {
		an = bk
		goto p
	}
	if H != 6158 {
		goto ay
	}
	an = bk
	goto p
c1:
	cW = ao
	goto c6
c2:
	ht = ao
	goto aI
c3:
	bT = ao
	goto X
c4:
	ej = ao
	gy = gw
	goto c7
c5:
	bT = ao
	goto X
az:
	if eM&1 == 0 {
		N = dg
		aP = dh
		goto g
	}
	aO = dg
	bw = dh
	goto u
bn:
	dg = u
	dh = hg + ap
	eM = b6
	goto az
x:
	hm = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hm
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	i2 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	i3 = Fn23593(m, c+40, hm+bv, r, iD, base.B2i32(p != 0), i2, c+47)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = bu - l1
	e = i3
	goto a
cU:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = bm
	if bX == 0 {
		dg = aH
		dh = bV
		eM = bW
		goto az
	}
	bu = b
	bv = aH
	goto x
cK:
	c0 = ek
	gE = el
	gF = cX
	aJ = 0
	aK = fe
	ap = av
	bY = av
	goto cV
cM:
	*(*uint8)(unsafe.Add(a, uint32(c+48+cZ))) = uint8(em)
	gB = 1
	ep = cY + gB
	aH = cZ + gB
	bV = en
	bW = eo
	goto cN
cO:
	iu = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	bX = base.B2i32(iu < 56)
	goto cP
cQ:
	bm = bl + 1
	goto V
cR:
	bm = T
	goto V
cS:
	bm = T
	goto V
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = T
	if bX != 0 {
		bu = b
		bv = aH
		goto x
	}
	dg = aH
	dh = bV
	eM = bW
	goto az
cW:
	if bn == 0 {
		goto e6
	}
	if p == 0 {
		iU = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		e = iU
		goto a
	}
e6:
	if bn != 0 {
		goto e7
	}
	es = c + 844
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	gG = c + 840
	b0 = *(*int32)(unsafe.Add(a, uint32(es)))
	if bo == 0 {
		goto e8
	}
	gH = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	gI = 58
	if base.B2i32(uint32(gH-48) <= 9)&base.B2i32(uint32(gH) < uint32(gI)) != 0 {
		goto e9
	}
	c1 = b0 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(es))) = c1
	ix = *(*int32)(unsafe.Add(a, uint32(gG)))
	b1 = base.B2i32(c1 == ix)
K:
	if b1 != 0 {
		goto fa
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+844))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if aJ != 0 {
		c3 = ew
		c4 = ex
		c5 = bZ
		goto bp
	}
	if ex&255 != 48 {
		c3 = ew
		c4 = ex
		c5 = bZ
		goto bp
	}
	gM = bZ
fb:
	ey = c + 844
	gN = c + 840
	b2 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if bo == 0 {
		goto fc
	}
	gO = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	gP = 58
	if base.B2i32(uint32(gO-48) <= 9)&base.B2i32(uint32(gO) < uint32(gP)) != 0 {
		goto fd
	}
	c2 = b2 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(ey))) = c2
	iz = *(*int32)(unsafe.Add(a, uint32(gN)))
	b3 = base.B2i32(c2 == iz)
L:
	if b3 != 0 {
		goto fe
	}
	gT = gM - 1
	gU = *(*int32)(unsafe.Add(a, uint32(c)+844))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	if gV == 48 {
		gM = gT
		goto fb
	}
	c3 = gU
	c4 = gV
	c5 = gT
bp:
	if uint32((c4-48)&255) <= 9 {
		goto ff
	}
	eI = c3
	gZ = aJ
	g0 = c5
	g1 = aK
	g2 = bY
fg:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = eI
	V = eI
	g3 = gZ
	aM = g0
	u = g1
	b6 = g2
	goto cX
e7:
	bu = c0
	bv = aK
	goto x
e8:
	c1 = b0 + 1
	goto bo
e9:
	gJ = 1
	et = b0 + gJ
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	gK = *(*int32)(unsafe.Add(a, uint32(gG)))
	if et == gK {
		b1 = gJ
		goto K
	}
	eu = 0
	ev = b0 + 2
	if ev == gK {
		b1 = eu
		goto K
	}
	iw = int32(*(*int8)(unsafe.Add(a, uint32(et))))
	if iw != bo {
		b1 = eu
		goto K
	}
	gL = int32(*(*int8)(unsafe.Add(a, uint32(ev))))
	if base.B2i32(uint32(gL-48) <= 9)&base.B2i32(uint32(gL) < uint32(gI)) != 0 {
		c1 = ev
		goto bo
	}
	b1 = eu
	goto K
fa:
	if aY&255 == 48 {
		goto aL
	}
	if aJ != 0 {
		goto aL
	}
	iV = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = iV
	goto a
fc:
	c2 = b2 + 1
	goto bq
fd:
	gQ = 1
	ez = b2 + gQ
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	gR = *(*int32)(unsafe.Add(a, uint32(gN)))
	if ez == gR {
		b3 = gQ
		goto L
	}
	eA = 0
	eB = b2 + 2
	if eB == gR {
		b3 = eA
		goto L
	}
	iy = int32(*(*int8)(unsafe.Add(a, uint32(ez))))
	if iy != bo {
		b3 = eA
		goto L
	}
	gS = int32(*(*int8)(unsafe.Add(a, uint32(eB))))
	if base.B2i32(uint32(gS-48) <= 9)&base.B2i32(uint32(gS) < uint32(gP)) != 0 {
		c2 = eB
		goto bq
	}
	b3 = eA
	goto L
fe:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+844))
	*(*int32)(unsafe.Add(a, uint32(l3))) = iA - l1
	if r != 0 {
		goto fh
	}
	hA = float64(0)
fi:
	e = hA
	goto a
fh:
	hA = math.Float64frombits(uint64(0x8000000000000000))
	goto fi
ff:
	b4 = c3
	eC = c4
	c6 = aJ
	eD = c5
	c7 = aK
	eE = bY
fj:
	if c6 <= 771 {
		goto fk
	}
	eG = c6
	c8 = eD
	b5 = c7
	c9 = eE | base.B2i32(eC&255 != 48)
fl:
	if bo == 0 {
		goto fm
	}
	U = b4 + 1
	gW = int32(*(*int8)(unsafe.Add(a, uint32(b4))))
	if 57 < uint32(gW) {
		goto fn
	}
	if 9 < uint32(gW-48) {
		goto fo
	}
	if U == b {
		goto fp
	}
	eH = b4 + 2
	if b == eH {
		goto fq
	}
	iB = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if bo != iB {
		goto fr
	}
	gX = int32(*(*int8)(unsafe.Add(a, uint32(eH))))
	if 57 < uint32(gX) {
		goto fs
	}
	if 9 < uint32(gX-48) {
		aL = U
		goto M
	}
	bp = eH
aA:
	if bp == b {
		hn = bp
		goto aK
	}
	aL = bp
M:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32((gY-48)&255) < 10 {
		b4 = aL
		eC = gY
		c6 = eG
		eD = c8
		c7 = b5
		eE = c9
		goto fj
	}
	eI = aL
	gZ = eG
	g0 = c8
	g1 = b5
	g2 = c9
	goto fg
fk:
	*(*uint8)(unsafe.Add(a, uint32(c+48+c7))) = uint8(eC)
	eF = 1
	eG = c6 + eF
	c8 = eD - eF
	b5 = c7 + eF
	c9 = eE
	goto fl
fm:
	bp = b4 + 1
	goto aA
fn:
	bp = U
	goto aA
fo:
	bp = U
	goto aA
fp:
	hn = U
	goto aK
fq:
	aL = U
	goto M
fr:
	aL = U
	goto M
fs:
	aL = U
	goto M
W:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if iC|32 == 101 {
		goto ft
	}
	aN = V
	hg = aM
fu:
	if o&20 != 0 {
		goto fv
	}
	if aN != b {
		i0 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		e = i0
		goto a
	}
fv:
	if p != 0 {
		W = aN
		goto br
	}
	if aN == b {
		W = aN
		goto br
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if 128 <= I {
		goto fw
	}
	if uint32(I) < 33 {
		goto fx
	}
aB:
	aq = 0
q:
	if aq&1 == 0 {
		goto v
	}
	hi = aN + 1
	if b != hi {
		goto fy
	}
fz:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = b
	W = b
br:
	if fd == 0 {
		goto bs
	}
	if W == b {
		goto bs
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 128 <= K {
		goto fA
	}
	if uint32(K) < 33 {
		goto fB
	}
aC:
	as = 0
r:
	if as&1 == 0 {
		df = W
		goto bt
	}
	hk = W + 1
	if b != hk {
		goto fC
	}
fD:
	df = W + (b - W)
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = df
	if bn == 0 {
		goto bn
	}
	bu = df
	bv = u
	goto x
bu:
	if p != 0 {
		goto fE
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = i1
	goto a
ft:
	if bn == 0 {
		goto fF
	}
	if p == 0 {
		iX = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		e = iX
		goto a
	}
fF:
	if bn != 0 {
		goto fG
	}
	da = V + 1
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = da
	if da == b {
		goto fH
	}
	g5 = 43
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	switch g6 - g5 {
	case 0, 2:
		goto fI
	default:
		db = da
		g8 = g5
	}
fJ:
	if db == b {
		goto bu
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if uint32((g9-58)&255) < 246 {
		goto bu
	}
	dc = db + 1
	dd = 0
	ha = g9
fK:
	hb = ha & 255
	if 107374182 <= dd {
		goto fL
	}
fM:
	b7 = dd*10 + hb - 48
bv:
	if dc == b {
		eK = l2 + l1
		goto fN
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	he = dc + 1
	if uint32((hd-48)&255) < 10 {
		dc = he
		dd = b7
		ha = hd
		goto fK
	}
	eK = he - 1
fN:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = eK
	if g8 == 45 {
		goto fO
	}
	hf = b7
fP:
	aN = eK
	hg = hf + aM
	goto fu
fG:
	bu = V
	bv = u
	goto x
fH:
	if p == 0 {
		iY = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		e = iY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = V
	g4 = aM + ap
	if b6&1 != 0 {
		aO = u
		bw = g4
		goto u
	}
	N = u
	aP = g4
	goto g
fI:
	eJ = V + 2
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = eJ
	if eJ != b {
		db = eJ
		g8 = g6
		goto fJ
	}
	if p == 0 {
		iZ = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		e = iZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = V
	g7 = aM + ap
	if b6&1 != 0 {
		aO = u
		bw = g7
		goto u
	}
	N = u
	aP = g7
	goto g
fL:
	hc = 1073741823
	if dd != 107374182 {
		b7 = hc
		goto bv
	}
	if 51 < uint32(hb) {
		b7 = hc
		goto bv
	}
	goto fM
fO:
	hf = 0 - b7
	goto fP
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = V
	hh = aM + ap
	if b6&1 != 0 {
		aO = u
		bw = hh
		goto u
	}
	N = u
	aP = hh
	goto g
fx:
	aq = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(I)) % 64)))
	goto q
fw:
	bq = 1
	if I <= 8191 {
		goto fQ
	}
	switch I + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aq = bq
		goto q
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aB
	default:
	}
	if I == 12288 {
		aq = bq
		goto q
	}
	if I != 65279 {
		goto aB
	}
	aq = bq
	goto q
fQ:
	if I == 160 {
		aq = bq
		goto q
	}
	if I == 5760 {
		aq = bq
		goto q
	}
	if I != 6158 {
		goto aB
	}
	aq = bq
	goto q
fy:
	eL = hi
fR:
	J = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	if 128 <= J {
		goto fS
	}
	if uint32(J) < 33 {
		goto fT
	}
aD:
	ar = 0
s:
	if ar&1 == 0 {
		goto v
	}
	hj = eL + 1
	if hj != b {
		eL = hj
		goto fR
	}
	goto fz
fT:
	ar = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(J)) % 64)))
	goto s
fS:
	br = 1
	if J <= 8191 {
		goto fU
	}
	switch J + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ar = br
		goto s
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aD
	default:
	}
	if J == 12288 {
		ar = br
		goto s
	}
	if J != 65279 {
		goto aD
	}
	ar = br
	goto s
fU:
	if J == 160 {
		ar = br
		goto s
	}
	if J == 5760 {
		ar = br
		goto s
	}
	if J != 6158 {
		goto aD
	}
	ar = br
	goto s
bs:
	if bn == 0 {
		goto bn
	}
	bu = W
	bv = u
	goto x
fB:
	as = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(K)) % 64)))
	goto r
fA:
	bs = 1
	if K <= 8191 {
		goto fV
	}
	switch K + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		as = bs
		goto r
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aC
	default:
	}
	if K == 12288 {
		as = bs
		goto r
	}
	if K != 65279 {
		goto aC
	}
	as = bs
	goto r
fV:
	if K == 160 {
		as = bs
		goto r
	}
	if K == 5760 {
		as = bs
		goto r
	}
	if K != 6158 {
		goto aC
	}
	as = bs
	goto r
fC:
	de = hk
fW:
	L = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	if 128 <= L {
		goto fX
	}
	if uint32(L) < 33 {
		goto fY
	}
aE:
	at = 0
t:
	if at&1 == 0 {
		df = de
		goto bt
	}
	hl = de + 1
	if hl != b {
		de = hl
		goto fW
	}
	goto fD
fY:
	at = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(L)) % 64)))
	goto t
fX:
	bt = 1
	if L <= 8191 {
		goto fZ
	}
	switch L + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		at = bt
		goto t
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aE
	default:
	}
	if L == 12288 {
		at = bt
		goto t
	}
	if L != 65279 {
		goto aE
	}
	at = bt
	goto t
fZ:
	if L == 160 {
		at = bt
		goto t
	}
	if L == 5760 {
		at = bt
		goto t
	}
	if L != 6158 {
		goto aE
	}
	at = bt
	goto t
b4:
	if base.B2i32(b8 < 2) == 0 {
		b8 = b8 - 1
		goto b3
	}
	dj = di
	goto aJ
b5:
	hr = -1075
	goto b6
b7:
	hP = hO
	goto b8
b9:
	if l == 9218868437227405312 {
		v = math.Float64frombits(uint64(0x7ff0000000000000))
		goto c
	}
	if !(l < 0) {
		v = base.F64_reinterpret_i64(l + 1)
		goto c
	}
	hB = float64(0)
	if base.F64_eq(bx, hB) != 0 {
		v = hB
		goto c
	}
	v = base.F64_reinterpret_i64(l - 1)
	goto c
ca:
	hC = float64(0)
	if base.F64_eq(bx, hC) != 0 {
		v = hC
		goto c
	}
	v = base.F64_reinterpret_i64(l - 1)
	goto c
cb:
	hD = base.F64_neg(v)
	goto cc
b1:
	hE = math.Float64frombits(uint64(0x8000000000000000))
	goto b2
}
func Fn27438(m *base.Module, l0 int32) {
	c := m.M
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, b, B, fM, d int64
	var aK, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, C, aL, a, fY int64
	var fZ, f0, f1, f2, f3, D, e, aM, f4, E, f, aN, g, aO, aP, f5 int64
	var F, h, aQ, i, aR, j, aS, f6, k, aT, l, aU, n, aV, f7, o int64
	var aW, p, aX, q, aY, f8, f9, r, aZ, s, a0, ga, t, a1, u, a2 int64
	var gb, v, a3, w, a4, gc, x, a5, y, a6, gd, z, a7, A, a8, ge int64
	var gf, G, gg, a9, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, H int64
	var ba, gt, gu, gv, gw, gx, gy, I, bb, gz, bc, J, bd, K, be, gA int64
	var bf, bg, bh, gB, bi, bj, bk, gC, bl, bm, bn, gD, gE, bo, bp, gF int64
	var bq, br, gG, bs, bt, gH, bu, bv, gI, bw, bx, gJ, gK, L, gL, by int64
	var gM, gN, gO, gP, gQ, gR, N, gS, bz, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, O, bA, g3, bB, P, bC, Q, bD, g4, bE, bF, bG, g5 int64
	var bH, bI, bJ, g6, bK, bL, bM, g7, g8, bN, bO, g9, bP, bQ, ha, bR int64
	var bS, hb, bT, bU, hc, bV, bW, hd, he, R, hf, bX, hg, hh, hi, hj int64
	var hk, hl, hm, hn, ho, hp, hq, S, bY, hr, hs, ht, hu, hv, hw, T int64
	var bZ, hx, b0, U, b1, V, b2, hy, b3, b4, b5, hz, b6, b7, b8, hA int64
	var b9, ca, cb, hB, hC, cc, cd, hD, ce, cf, hE, cg, ch, hF, ci, cj int64
	var hG, ck, cl, hH, hI, W, hJ, cm, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var hS, hT, hU, X, cn, hV, hW, hX, hY, hZ, h0, Y, co, h1, Z, cp int64
	var cq, aa, cr, h2, cs, ct, cu, h3, cv, cw, cx, h4, cy, cz, cA, h5 int64
	var h6, cB, cC, h7, cD, cE, h8, cF, cG, h9, cH, cI, ia, cJ, cK, ib int64
	var ic, ab, id, cL, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, ac int64
	var cM, iq, ir, is, it, iu, iv, ad, cN, iw, cO, ae, cP, af, cQ, ix int64
	var cR, cS, cT, iy, cU, cV, cW, iz, cX, cY, cZ, iA, iB, c0, c1, iC int64
	var c2, c3, iD, c4, c5, iE, c6, c7, iF, c8, c9, iG, iH, ag, iI, da int64
	var iJ, iK, iL, iM, iN, iO, ah, iP, db, iQ, iR, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, ai, dc, i0, dd, aj, de, ak, df, i1, dg, dh, di, i2 int64
	var dj, dk, dl, i3, dm, dn, do, i4, i5, dp, dq, i6, dr, ds, i7, dt int64
	var du, i8, dv, dw, i9, dx, dy, ja, jb, al, jc, dz, jd, je, jf, jg int64
	var jh, ji, jj, jk, jl, jm, jn, am, dA, jo, jp, jq, jr, js, jt, an int64
	var dB, ju, dC, ao, dD, ap, dE, jv, dF, dG, dH, jw, dI, dJ, dK, jx int64
	var dL, dM, dN, jy, jz, dO, dP, jA, dQ, dR, jB, dS, dT, jC, dU, dV int64
	var jD, dW, dX, jE, jF, aq, jG, dY, jH, jI, jJ, jK, jL, jM, jN, jO int64
	var jP, jQ, jR, ar, dZ, jS, jT, jU, jV, jW, jX, as, d0, jY, at, d1 int64
	var d2, au, d3, jZ, d4, d5, d6, j0, d7, d8, d9, j1, ea, eb, ec, j2 int64
	var j3, ed, ee, j4, ef, eg, j5, eh, ei, j6, ej, ek, j7, el, em, j8 int64
	var j9, av, ka, en, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, aw int64
	var eo, km, kn, ko, kp, kq, kr, ax, ep, ks, eq, ay, er, az, es, kt int64
	var et, eu, ev, ku, ew, ex, ey, kv, ez, eA, eB, kw, kx, eC, eD, ky int64
	var eE, eF, kz, eG, eH, kA, eI, eJ, kB, eK, eL, kC, kD, aA, kE, eM int64
	var kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, aB, eN, kQ, kR, kS int64
	var kT, kU, kV, aC, eO, kW, aD, eP, eQ, aE, eR, kX, eS, eT, eU, kY int64
	var eV, eW, eX, kZ, eY, eZ, e0, k0, k1, e1, e2, k2, e3, e4, k3, e5 int64
	var e6, k4, e7, e8, k5, e9, fa, k6, k7, aF, k8, fb, k9, la, lb, lc int64
	var ld, le, lf, lg, lh, li, lj, aG, fc, lk, ll, lm, ln, lo, lp, aH int64
	var fd, aI, fe, aJ, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	fA = *(*int64)(unsafe.Add(c, uint32(l0)+168))
	fB = *(*int64)(unsafe.Add(c, uint32(l0)+128))
	fC = *(*int64)(unsafe.Add(c, uint32(l0)+88))
	fD = *(*int64)(unsafe.Add(c, uint32(l0)+48))
	fE = *(*int64)(unsafe.Add(c, uint32(l0)+8))
	fF = fA ^ (fB ^ (fC ^ (fD ^ fE)))
	fG = *(*int64)(unsafe.Add(c, uint32(l0)+184))
	fH = *(*int64)(unsafe.Add(c, uint32(l0)+144))
	fI = *(*int64)(unsafe.Add(c, uint32(l0)+104))
	fJ = *(*int64)(unsafe.Add(c, uint32(l0)+64))
	fK = *(*int64)(unsafe.Add(c, uint32(l0)+24))
	fL = fG ^ (fH ^ (fI ^ (fJ ^ fK)))
	b = 1
	B = fF ^ base.I64_rotl(fL, b)
	fM = *(*int64)(unsafe.Add(c, uint32(l0)+56))
	d = 6
	aK = base.I64_rotl(B^fM, d)
	fN = *(*int64)(unsafe.Add(c, uint32(l0)+160))
	fO = *(*int64)(unsafe.Add(c, uint32(l0)+120))
	fP = *(*int64)(unsafe.Add(c, uint32(l0)+80))
	fQ = *(*int64)(unsafe.Add(c, uint32(l0)+40))
	fR = *(*int64)(unsafe.Add(c, uint32(l0)))
	fS = fN ^ (fO ^ (fP ^ (fQ ^ fR)))
	fT = *(*int64)(unsafe.Add(c, uint32(l0)+176))
	fU = *(*int64)(unsafe.Add(c, uint32(l0)+136))
	fV = *(*int64)(unsafe.Add(c, uint32(l0)+96))
	fW = *(*int64)(unsafe.Add(c, uint32(l0)+16))
	fX = fT ^ (fU ^ (fV ^ (fM ^ fW)))
	C = fS ^ base.I64_rotl(fX, b)
	aL = base.I64_rotl(C^fE, b)
	a = -1
	fY = *(*int64)(unsafe.Add(c, uint32(l0)+192))
	fZ = *(*int64)(unsafe.Add(c, uint32(l0)+152))
	f0 = *(*int64)(unsafe.Add(c, uint32(l0)+112))
	f1 = *(*int64)(unsafe.Add(c, uint32(l0)+72))
	f2 = *(*int64)(unsafe.Add(c, uint32(l0)+32))
	f3 = fY ^ (fZ ^ (f0 ^ (f1 ^ f2)))
	D = f3 ^ base.I64_rotl(fF, b)
	e = 18
	aM = base.I64_rotl(D^fN, e)
	f4 = aK&(aL^a) ^ aM
	E = fL ^ base.I64_rotl(fS, b)
	f = 14
	aN = base.I64_rotl(E^fY, f)
	g = 44
	aO = base.I64_rotl(fD^C, g)
	aP = D ^ fR
	f5 = aN ^ aO&(aP^a)
	F = base.I64_rotl(f3, b) ^ fX
	h = 56
	aQ = base.I64_rotl(F^fG, h)
	i = 36
	aR = base.I64_rotl(D^fQ, i)
	j = 27
	aS = base.I64_rotl(E^f2, j)
	f6 = aQ ^ aR&(aS^a)
	k = 61
	aT = base.I64_rotl(B^fT, k)
	l = 20
	aU = base.I64_rotl(E^f1, l)
	n = 28
	aV = base.I64_rotl(F^fK, n)
	f7 = aT ^ aU&(aV^a)
	o = 2
	aW = base.I64_rotl(C^fA, o)
	p = 55
	aX = base.I64_rotl(F^fJ, p)
	q = 62
	aY = base.I64_rotl(B^fW, q)
	f8 = aW ^ aX&(aY^a)
	f9 = f4 ^ f5 ^ f6 ^ f7 ^ f8
	r = 25
	aZ = base.I64_rotl(F^fI, r)
	s = 8
	a0 = base.I64_rotl(E^fZ, s)
	ga = aZ ^ aM&(a0^a)
	t = 3
	a1 = base.I64_rotl(D^fP, t)
	u = 45
	a2 = base.I64_rotl(C^fB, u)
	gb = a1 ^ aT&(a2^a)
	v = 39
	a3 = base.I64_rotl(E^f0, v)
	w = 41
	a4 = base.I64_rotl(D^fO, w)
	gc = a3 ^ aW&(a4^a)
	x = 21
	a5 = base.I64_rotl(F^fH, x)
	y = 43
	a6 = base.I64_rotl(B^fV, y)
	gd = aN&(a5^a) ^ a6
	z = 10
	a7 = base.I64_rotl(C^fC, z)
	A = 15
	a8 = base.I64_rotl(B^fU, A)
	ge = a7 ^ aQ&(a8^a)
	gf = ga ^ gb ^ gc ^ gd ^ ge
	G = base.I64_rotl(f9, b) ^ gf
	gg = aS&(aQ^a) ^ a8
	a9 = base.I64_rotl(G^gg, x)
	gh = aY&(aW^a) ^ a4
	gi = aL&(aM^a) ^ a0
	gj = a5 ^ aP&(aN^a)
	gk = aV&(aT^a) ^ a2
	gl = gh ^ (gi ^ gj) ^ gk ^ gg
	gm = a0&(aZ^a) ^ aK
	gn = aX ^ a4&(a3^a)
	gp = a8&(a7^a) ^ aR
	gq = a2&(a1^a) ^ aU
	gr = a5&(a6^a) ^ aO
	gs = gm ^ (gn ^ (gp ^ gq) ^ gr)
	H = base.I64_rotl(gl, b) ^ gs
	ba = base.I64_rotl(H^ga, y)
	gt = a3&(aX^a) ^ aY
	gu = a7&(aR^a) ^ aS
	gv = aP ^ a6&(aO^a) ^ 2147516555
	gw = aV ^ a1&(aU^a)
	gx = aZ&(aK^a) ^ aL
	gy = gt ^ (gu ^ (gv ^ gw) ^ gx)
	I = gy ^ base.I64_rotl(gf, b)
	bb = base.I64_rotl(I^gq, g)
	gz = a9&(ba^a) ^ bb
	bc = base.I64_rotl(I^gp, u)
	J = base.I64_rotl(gs, b) ^ f9
	bd = base.I64_rotl(J^gx, t)
	K = base.I64_rotl(gy, b) ^ gl
	be = base.I64_rotl(K^f7, l)
	gA = bc&(bd^a) ^ be
	bf = base.I64_rotl(H^gb, d)
	bg = base.I64_rotl(K^f6, s)
	bh = base.I64_rotl(G^gi, r)
	gB = bf ^ bg&(bh^a)
	bi = base.I64_rotl(J^gw, i)
	bj = base.I64_rotl(H^ge, A)
	bk = base.I64_rotl(I^gm, z)
	gC = bi ^ bj&(bk^a)
	bl = base.I64_rotl(G^gk, p)
	bm = base.I64_rotl(J^gu, w)
	bn = base.I64_rotl(K^f4, v)
	gD = bl ^ bm&(bn^a)
	gE = gz ^ gA ^ gB ^ gC ^ gD
	bo = base.I64_rotl(K^f8, f)
	bp = J ^ gv
	gF = bo ^ bb&(bp^a)
	bq = base.I64_rotl(H^gc, k)
	br = base.I64_rotl(G^gj, n)
	gG = bq ^ be&(br^a)
	bs = base.I64_rotl(J^gt, e)
	bt = base.I64_rotl(I^gr, b)
	gH = bs ^ bf&(bt^a)
	bu = base.I64_rotl(G^gh, h)
	bv = base.I64_rotl(K^f5, j)
	gI = bu ^ bi&(bv^a)
	bw = base.I64_rotl(I^gn, o)
	bx = base.I64_rotl(H^gd, q)
	gJ = bw ^ bl&(bx^a)
	gK = gF ^ gG ^ gH ^ gI ^ gJ
	L = base.I64_rotl(gE, b) ^ gK
	gL = bp ^ ba&(bb^a) ^ -9223372036854775669
	by = L ^ gL
	gM = bx&(bw^a) ^ bm
	gN = bv&(bu^a) ^ bj
	gO = bt&(bs^a) ^ bg
	gP = br&(bq^a) ^ bc
	gQ = bp&(bo^a) ^ a9
	gR = gM ^ (gN ^ (gO ^ (gP ^ gQ)))
	N = base.I64_rotl(gR, b) ^ gE
	gS = bs&(bg^a) ^ bh
	bz = base.I64_rotl(N^gS, y)
	gT = bw&(bm^a) ^ bn
	gU = bu&(bj^a) ^ bk
	gV = bo&(a9^a) ^ ba
	gW = bq&(bc^a) ^ bd
	gX = gT ^ (gU ^ (gV ^ gW ^ gS))
	gY = bh&(bf^a) ^ bt
	gZ = bd&(be^a) ^ br
	g0 = bk&(bi^a) ^ bv
	g1 = bn&(bl^a) ^ bx
	g2 = gY ^ (gL ^ gZ) ^ g0 ^ g1
	O = base.I64_rotl(gX, b) ^ g2
	bA = base.I64_rotl(O^gA, g)
	g3 = by ^ bz&(bA^a) ^ -9223372036854742903
	bB = base.I64_rotl(gY^L, t)
	P = base.I64_rotl(g2, b) ^ gR
	bC = base.I64_rotl(P^gG, l)
	Q = base.I64_rotl(gK, b) ^ gX
	bD = base.I64_rotl(Q^gQ, n)
	g4 = bB&(bC^a) ^ bD
	bE = base.I64_rotl(O^gz, b)
	bF = base.I64_rotl(Q^gO, r)
	bG = base.I64_rotl(N^gW, d)
	g5 = bE ^ bF&(bG^a)
	bH = base.I64_rotl(P^gF, j)
	bI = base.I64_rotl(O^gB, z)
	bJ = base.I64_rotl(L^gZ, i)
	g6 = bH ^ bI&(bJ^a)
	bK = base.I64_rotl(N^gV, q)
	bL = base.I64_rotl(P^gH, v)
	bM = base.I64_rotl(Q^gP, p)
	g7 = bK ^ bL&(bM^a)
	g8 = g3 ^ g4 ^ g5 ^ g6 ^ g7
	bN = base.I64_rotl(Q^gN, x)
	bO = base.I64_rotl(P^gJ, f)
	g9 = bN ^ by&(bO^a)
	bP = base.I64_rotl(O^gC, u)
	bQ = base.I64_rotl(N^gT, k)
	ha = bP ^ bD&(bQ^a)
	bR = base.I64_rotl(P^gI, s)
	bS = base.I64_rotl(L^g1, e)
	hb = bR ^ bE&(bS^a)
	bT = base.I64_rotl(N^gU, A)
	bU = base.I64_rotl(Q^gM, h)
	hc = bT ^ bH&(bU^a)
	bV = base.I64_rotl(O^gD, o)
	bW = base.I64_rotl(L^g0, w)
	hd = bK&(bV^a) ^ bW
	he = g9 ^ ha ^ hb ^ hc ^ hd
	R = base.I64_rotl(g8, b) ^ he
	hf = bM&(bK^a) ^ bV
	bX = base.I64_rotl(R^hf, f)
	hg = bG&(bE^a) ^ bS
	hh = bA&(by^a) ^ bO
	hi = bC&(bD^a) ^ bQ
	hj = bJ&(bH^a) ^ bU
	hk = hg ^ (hh ^ hi) ^ hj ^ hf
	hl = bS&(bR^a) ^ bF
	hm = bO&(bN^a) ^ bz
	hn = bQ&(bP^a) ^ bB
	ho = bU&(bT^a) ^ bI
	hp = bV&(bW^a) ^ bL
	hq = hl ^ (hm ^ hn) ^ ho ^ hp
	S = base.I64_rotl(hk, b) ^ hq
	bY = base.I64_rotl(S^hc, x)
	hr = bW&(bL^a) ^ bM
	hs = bN&(bz^a) ^ bA
	ht = bP&(bB^a) ^ bC
	hu = bR&(bF^a) ^ bG
	hv = bT&(bI^a) ^ bJ
	hw = hr ^ (hs ^ ht ^ hu ^ hv)
	T = hw ^ base.I64_rotl(he, b)
	bZ = base.I64_rotl(T^hl, y)
	hx = bX&(bY^a) ^ bZ
	b0 = base.I64_rotl(hp^T, k)
	U = base.I64_rotl(hq, b) ^ g8
	b1 = base.I64_rotl(U^hv, u)
	V = base.I64_rotl(hw, b) ^ hk
	b2 = base.I64_rotl(V^g5, t)
	hy = b0&(b1^a) ^ b2
	b3 = base.I64_rotl(S^hb, r)
	b4 = base.I64_rotl(V^g7, e)
	b5 = base.I64_rotl(R^hj, s)
	hz = b3 ^ b4&(b5^a)
	b6 = base.I64_rotl(U^hu, z)
	b7 = base.I64_rotl(S^hd, h)
	b8 = base.I64_rotl(T^ho, A)
	hA = b6 ^ b7&(b8^a)
	b9 = base.I64_rotl(R^hg, v)
	ca = base.I64_rotl(U^hr, o)
	cb = base.I64_rotl(V^g6, w)
	hB = b9 ^ ca&(cb^a)
	hC = hx ^ hy ^ hz ^ hA ^ hB
	cc = V ^ g3
	cd = base.I64_rotl(U^ht, g)
	hD = cc ^ bZ&(cd^a) ^ -9223372036854743037
	ce = base.I64_rotl(S^g9, n)
	cf = base.I64_rotl(R^hi, l)
	hE = ce ^ b2&(cf^a)
	cg = base.I64_rotl(U^hs, b)
	ch = base.I64_rotl(T^hn, d)
	hF = cg ^ b3&(ch^a)
	ci = base.I64_rotl(R^hh, j)
	cj = base.I64_rotl(V^g4, i)
	hG = ci ^ b6&(cj^a)
	ck = base.I64_rotl(T^hm, q)
	cl = base.I64_rotl(S^ha, p)
	hH = ck ^ b9&(cl^a)
	hI = hD ^ hE ^ hF ^ hG ^ hH
	W = base.I64_rotl(hC, b) ^ hI
	hJ = b1&(b2^a) ^ cf
	cm = base.I64_rotl(W^hJ, g)
	hK = cb&(b9^a) ^ cl
	hL = b8&(b6^a) ^ cj
	hM = bY&(bZ^a) ^ cd
	hN = b5&(b3^a) ^ ch
	hO = hK ^ (hL ^ (hM ^ hJ ^ hN))
	hP = ch&(cg^a) ^ b4
	hQ = cd&(cc^a) ^ bX
	hR = cf&(ce^a) ^ b0
	hS = cj&(ci^a) ^ b7
	hT = cl&(ck^a) ^ ca
	hU = hP ^ (hQ ^ hR) ^ hS ^ hT
	X = base.I64_rotl(hO, b) ^ hU
	cn = X ^ hD
	hV = ck&(ca^a) ^ cb
	hW = ci&(b7^a) ^ b8
	hX = cg&(b4^a) ^ b5
	hY = cc&(bX^a) ^ bY
	hZ = ce&(b0^a) ^ b1
	h0 = hV ^ (hW ^ (hX ^ (hY ^ hZ)))
	Y = h0 ^ base.I64_rotl(hI, b)
	co = base.I64_rotl(Y^hT, f)
	h1 = cm&(cn^a) ^ co
	Z = base.I64_rotl(h0, b) ^ hO
	cp = base.I64_rotl(Z^hB, k)
	cq = base.I64_rotl(Y^hR, l)
	aa = base.I64_rotl(hU, b) ^ hC
	cr = base.I64_rotl(aa^hY, n)
	h2 = cp ^ cq&(cr^a)
	cs = base.I64_rotl(X^hH, e)
	ct = base.I64_rotl(Z^hy, d)
	cu = base.I64_rotl(W^hM, b)
	h3 = cs ^ ct&(cu^a)
	cv = base.I64_rotl(aa^hV, h)
	cw = base.I64_rotl(X^hE, i)
	cx = base.I64_rotl(Y^hQ, j)
	h4 = cv ^ cw&(cx^a)
	cy = base.I64_rotl(W^hK, o)
	cz = base.I64_rotl(aa^hZ, p)
	cA = base.I64_rotl(Z^hx, q)
	h5 = cy ^ cz&(cA^a)
	h6 = h1 ^ h2 ^ h3 ^ h4 ^ h5
	cB = base.I64_rotl(Z^hz, y)
	cC = base.I64_rotl(aa^hW, x)
	h7 = cB ^ co&(cC^a)
	cD = base.I64_rotl(X^hF, t)
	cE = base.I64_rotl(W^hL, u)
	h8 = cD ^ cp&(cE^a)
	cF = base.I64_rotl(aa^hX, r)
	cG = base.I64_rotl(Y^hS, s)
	h9 = cF ^ cs&(cG^a)
	cH = base.I64_rotl(W^hN, z)
	cI = base.I64_rotl(Z^hA, A)
	ia = cH ^ cv&(cI^a)
	cJ = base.I64_rotl(Y^hP, v)
	cK = base.I64_rotl(X^hG, w)
	ib = cJ ^ cy&(cK^a)
	ic = h7 ^ h8 ^ h9 ^ ia ^ ib
	ab = base.I64_rotl(h6, b) ^ ic
	id = cx&(cv^a) ^ cI
	cL = base.I64_rotl(ab^id, x)
	ie = cu&(cs^a) ^ cG
	ig = cn&(co^a) ^ cC
	ih = cr&(cp^a) ^ cE
	ii = cA&(cy^a) ^ cK
	ij = ie ^ (ig ^ ih) ^ id ^ ii
	ik = cK&(cJ^a) ^ cz
	il = cI&(cH^a) ^ cw
	im = cC&(cB^a) ^ cm
	in = cE&(cD^a) ^ cq
	io = cG&(cF^a) ^ ct
	ip = ik ^ (il ^ (im ^ in ^ io))
	ac = base.I64_rotl(ij, b) ^ ip
	cM = base.I64_rotl(ac^h9, y)
	iq = cH&(cw^a) ^ cx
	ir = cn ^ cB&(cm^a) ^ -9223372036854743038
	is = cD&(cq^a) ^ cr
	it = cF&(ct^a) ^ cu
	iu = cJ&(cz^a) ^ cA
	iv = iq ^ (ir ^ is ^ it) ^ iu
	ad = iv ^ base.I64_rotl(ic, b)
	cN = base.I64_rotl(ad^in, g)
	iw = cL&(cM^a) ^ cN
	cO = base.I64_rotl(il^ad, u)
	ae = base.I64_rotl(ip, b) ^ h6
	cP = base.I64_rotl(ae^it, t)
	af = base.I64_rotl(iv, b) ^ ij
	cQ = base.I64_rotl(af^h2, l)
	ix = cO&(cP^a) ^ cQ
	cR = base.I64_rotl(ac^h8, d)
	cS = base.I64_rotl(af^h4, s)
	cT = base.I64_rotl(ab^ie, r)
	iy = cR ^ cS&(cT^a)
	cU = base.I64_rotl(ae^is, i)
	cV = base.I64_rotl(ac^ia, A)
	cW = base.I64_rotl(ad^io, z)
	iz = cU ^ cV&(cW^a)
	cX = base.I64_rotl(ab^ih, p)
	cY = base.I64_rotl(ae^iq, w)
	cZ = base.I64_rotl(af^h3, v)
	iA = cX ^ cY&(cZ^a)
	iB = iw ^ ix ^ iy ^ iz ^ iA
	c0 = ae ^ ir
	c1 = base.I64_rotl(af^h5, f)
	iC = cN&(c0^a) ^ c1
	c2 = base.I64_rotl(ac^ib, k)
	c3 = base.I64_rotl(ab^ig, n)
	iD = c2 ^ cQ&(c3^a)
	c4 = base.I64_rotl(ae^iu, e)
	c5 = base.I64_rotl(ad^im, b)
	iE = c4 ^ cR&(c5^a)
	c6 = base.I64_rotl(ab^ii, h)
	c7 = base.I64_rotl(af^h1, j)
	iF = c6 ^ cU&(c7^a)
	c8 = base.I64_rotl(ad^ik, o)
	c9 = base.I64_rotl(ac^h7, q)
	iG = c8 ^ cX&(c9^a)
	iH = iC ^ iD ^ iE ^ iF ^ iG
	ag = base.I64_rotl(iB, b) ^ iH
	iI = c0 ^ cM&(cN^a) ^ -9223372036854775680
	da = ag ^ iI
	iJ = c9&(c8^a) ^ cY
	iK = c7&(c6^a) ^ cV
	iL = c5&(c4^a) ^ cS
	iM = c0&(c1^a) ^ cL
	iN = c3&(c2^a) ^ cO
	iO = iJ ^ (iK ^ (iL ^ (iM ^ iN)))
	ah = base.I64_rotl(iO, b) ^ iB
	iP = c4&(cS^a) ^ cT
	db = base.I64_rotl(ah^iP, y)
	iQ = c6&(cV^a) ^ cW
	iR = c1&(cL^a) ^ cM
	iS = c2&(cO^a) ^ cP
	iT = c8&(cY^a) ^ cZ
	iU = iQ ^ (iR ^ iS ^ iP) ^ iT
	iV = cW&(cU^a) ^ c7
	iW = cT&(cR^a) ^ c5
	iX = cP&(cQ^a) ^ c3
	iY = cZ&(cX^a) ^ c9
	iZ = iV ^ (iW ^ (iI ^ iX)) ^ iY
	ai = base.I64_rotl(iU, b) ^ iZ
	dc = base.I64_rotl(ai^ix, g)
	i0 = da ^ db&(dc^a) ^ 32778
	dd = base.I64_rotl(iW^ag, t)
	aj = base.I64_rotl(iZ, b) ^ iO
	de = base.I64_rotl(aj^iD, l)
	ak = base.I64_rotl(iH, b) ^ iU
	df = base.I64_rotl(ak^iM, n)
	i1 = dd&(de^a) ^ df
	dg = base.I64_rotl(ai^iw, b)
	dh = base.I64_rotl(ak^iL, r)
	di = base.I64_rotl(ah^iS, d)
	i2 = dg ^ dh&(di^a)
	dj = base.I64_rotl(aj^iC, j)
	dk = base.I64_rotl(ai^iy, z)
	dl = base.I64_rotl(ag^iX, i)
	i3 = dj ^ dk&(dl^a)
	dm = base.I64_rotl(ah^iR, q)
	dn = base.I64_rotl(aj^iE, v)
	do = base.I64_rotl(ak^iN, p)
	i4 = dm ^ dn&(do^a)
	i5 = i0 ^ i1 ^ i2 ^ i3 ^ i4
	dp = base.I64_rotl(ak^iK, x)
	dq = base.I64_rotl(aj^iG, f)
	i6 = dp ^ da&(dq^a)
	dr = base.I64_rotl(ah^iT, k)
	ds = base.I64_rotl(ai^iz, u)
	i7 = df&(dr^a) ^ ds
	dt = base.I64_rotl(aj^iF, s)
	du = base.I64_rotl(ag^iY, e)
	i8 = dt ^ dg&(du^a)
	dv = base.I64_rotl(ah^iQ, A)
	dw = base.I64_rotl(ak^iJ, h)
	i9 = dv ^ dj&(dw^a)
	dx = base.I64_rotl(ai^iA, o)
	dy = base.I64_rotl(ag^iV, w)
	ja = dm&(dx^a) ^ dy
	jb = i6 ^ i7 ^ i8 ^ i9 ^ ja
	al = base.I64_rotl(i5, b) ^ jb
	jc = do&(dm^a) ^ dx
	dz = base.I64_rotl(al^jc, f)
	jd = di&(dg^a) ^ du
	je = dc&(da^a) ^ dq
	jf = de&(df^a) ^ dr
	jg = dl&(dj^a) ^ dw
	jh = jd ^ (je ^ jf) ^ jg ^ jc
	ji = du&(dt^a) ^ dh
	jj = dq&(dp^a) ^ db
	jk = dr&(ds^a) ^ dd
	jl = dw&(dv^a) ^ dk
	jm = dx&(dy^a) ^ dn
	jn = ji ^ (jj ^ jk) ^ jl ^ jm
	am = base.I64_rotl(jh, b) ^ jn
	dA = base.I64_rotl(am^i9, x)
	jo = dy&(dn^a) ^ do
	jp = dp&(db^a) ^ dc
	jq = ds&(dd^a) ^ de
	jr = dt&(dh^a) ^ di
	js = dv&(dk^a) ^ dl
	jt = jo ^ (jp ^ jq ^ jr ^ js)
	an = base.I64_rotl(jb, b) ^ jt
	dB = base.I64_rotl(an^ji, y)
	ju = dz&(dA^a) ^ dB
	dC = base.I64_rotl(jm^an, k)
	ao = base.I64_rotl(jn, b) ^ i5
	dD = base.I64_rotl(ao^js, u)
	ap = base.I64_rotl(jt, b) ^ jh
	dE = base.I64_rotl(ap^i2, t)
	jv = dC&(dD^a) ^ dE
	dF = base.I64_rotl(am^i8, r)
	dG = base.I64_rotl(ap^i4, e)
	dH = base.I64_rotl(al^jg, s)
	jw = dF ^ dG&(dH^a)
	dI = base.I64_rotl(ao^jr, z)
	dJ = base.I64_rotl(am^ja, h)
	dK = base.I64_rotl(an^jl, A)
	jx = dI ^ dJ&(dK^a)
	dL = base.I64_rotl(al^jd, v)
	dM = base.I64_rotl(ao^jo, o)
	dN = base.I64_rotl(ap^i3, w)
	jy = dL ^ dM&(dN^a)
	jz = ju ^ jv ^ jw ^ jx ^ jy
	dO = ap ^ i0
	dP = base.I64_rotl(ao^jq, g)
	jA = dO ^ dB&(dP^a) ^ -9223372034707292150
	dQ = base.I64_rotl(am^i6, n)
	dR = base.I64_rotl(al^jf, l)
	jB = dQ ^ dE&(dR^a)
	dS = base.I64_rotl(ao^jp, b)
	dT = base.I64_rotl(an^jk, d)
	jC = dS ^ dF&(dT^a)
	dU = base.I64_rotl(al^je, j)
	dV = base.I64_rotl(ap^i1, i)
	jD = dU ^ dI&(dV^a)
	dW = base.I64_rotl(an^jj, q)
	dX = base.I64_rotl(am^i7, p)
	jE = dW ^ dL&(dX^a)
	jF = jA ^ jB ^ jC ^ jD ^ jE
	aq = base.I64_rotl(jz, b) ^ jF
	jG = dD&(dE^a) ^ dR
	dY = base.I64_rotl(aq^jG, g)
	jH = dN&(dL^a) ^ dX
	jI = dK&(dI^a) ^ dV
	jJ = dA&(dB^a) ^ dP
	jK = dH&(dF^a) ^ dT
	jL = jH ^ (jI ^ (jJ ^ jG ^ jK))
	jM = dT&(dS^a) ^ dG
	jN = dP&(dO^a) ^ dz
	jO = dR&(dQ^a) ^ dC
	jP = dV&(dU^a) ^ dJ
	jQ = dX&(dW^a) ^ dM
	jR = jM ^ (jN ^ jO) ^ jP ^ jQ
	ar = base.I64_rotl(jL, b) ^ jR
	dZ = ar ^ jA
	jS = dW&(dM^a) ^ dN
	jT = dU&(dJ^a) ^ dK
	jU = dS&(dG^a) ^ dH
	jV = dO&(dz^a) ^ dA
	jW = dQ&(dC^a) ^ dD
	jX = jS ^ (jT ^ (jU ^ (jV ^ jW)))
	as = jX ^ base.I64_rotl(jF, b)
	d0 = base.I64_rotl(as^jQ, f)
	jY = dY&(dZ^a) ^ d0
	at = base.I64_rotl(jX, b) ^ jL
	d1 = base.I64_rotl(at^jy, k)
	d2 = base.I64_rotl(as^jO, l)
	au = base.I64_rotl(jR, b) ^ jz
	d3 = base.I64_rotl(au^jV, n)
	jZ = d1 ^ d2&(d3^a)
	d4 = base.I64_rotl(ar^jE, e)
	d5 = base.I64_rotl(at^jv, d)
	d6 = base.I64_rotl(aq^jJ, b)
	j0 = d4 ^ d5&(d6^a)
	d7 = base.I64_rotl(au^jS, h)
	d8 = base.I64_rotl(ar^jB, i)
	d9 = base.I64_rotl(as^jN, j)
	j1 = d7 ^ d8&(d9^a)
	ea = base.I64_rotl(aq^jH, o)
	eb = base.I64_rotl(au^jW, p)
	ec = base.I64_rotl(at^ju, q)
	j2 = ea ^ eb&(ec^a)
	j3 = jY ^ jZ ^ j0 ^ j1 ^ j2
	ed = base.I64_rotl(at^jw, y)
	ee = base.I64_rotl(au^jT, x)
	j4 = ed ^ d0&(ee^a)
	ef = base.I64_rotl(ar^jC, t)
	eg = base.I64_rotl(aq^jI, u)
	j5 = ef ^ d1&(eg^a)
	eh = base.I64_rotl(au^jU, r)
	ei = base.I64_rotl(as^jP, s)
	j6 = eh ^ d4&(ei^a)
	ej = base.I64_rotl(aq^jK, z)
	ek = base.I64_rotl(at^jx, A)
	j7 = ej ^ d7&(ek^a)
	el = base.I64_rotl(as^jM, v)
	em = base.I64_rotl(ar^jD, w)
	j8 = el ^ ea&(em^a)
	j9 = j4 ^ j5 ^ j6 ^ j7 ^ j8
	av = base.I64_rotl(j3, b) ^ j9
	ka = d9&(d7^a) ^ ek
	en = base.I64_rotl(av^ka, x)
	kb = d6&(d4^a) ^ ei
	kc = dZ&(d0^a) ^ ee
	kd = d3&(d1^a) ^ eg
	ke = ec&(ea^a) ^ em
	kf = kb ^ (kc ^ kd) ^ ka ^ ke
	kg = em&(el^a) ^ eb
	kh = ek&(ej^a) ^ d8
	ki = ee&(ed^a) ^ dY
	kj = eg&(ef^a) ^ d2
	kk = ei&(eh^a) ^ d5
	kl = kg ^ (kh ^ (ki ^ kj ^ kk))
	aw = base.I64_rotl(kf, b) ^ kl
	eo = base.I64_rotl(aw^j6, y)
	km = ej&(d8^a) ^ d9
	kn = dZ ^ ed&(dY^a) ^ -9223372034707259263
	ko = ef&(d2^a) ^ d3
	kp = eh&(d5^a) ^ d6
	kq = el&(eb^a) ^ ec
	kr = km ^ (kn ^ ko ^ kp) ^ kq
	ax = kr ^ base.I64_rotl(j9, b)
	ep = base.I64_rotl(ax^kj, g)
	ks = en&(eo^a) ^ ep
	eq = base.I64_rotl(kh^ax, u)
	ay = base.I64_rotl(kl, b) ^ j3
	er = base.I64_rotl(ay^kp, t)
	az = base.I64_rotl(kr, b) ^ kf
	es = base.I64_rotl(az^jZ, l)
	kt = eq&(er^a) ^ es
	et = base.I64_rotl(aw^j5, d)
	eu = base.I64_rotl(az^j1, s)
	ev = base.I64_rotl(av^kb, r)
	ku = et ^ eu&(ev^a)
	ew = base.I64_rotl(ay^ko, i)
	ex = base.I64_rotl(aw^j7, A)
	ey = base.I64_rotl(ax^kk, z)
	kv = ew ^ ex&(ey^a)
	ez = base.I64_rotl(av^kd, p)
	eA = base.I64_rotl(ay^km, w)
	eB = base.I64_rotl(az^j0, v)
	kw = ez ^ eA&(eB^a)
	kx = ks ^ kt ^ ku ^ kv ^ kw
	eC = ay ^ kn
	eD = base.I64_rotl(az^j2, f)
	ky = ep&(eC^a) ^ eD
	eE = base.I64_rotl(aw^j8, k)
	eF = base.I64_rotl(av^kc, n)
	kz = eE ^ es&(eF^a)
	eG = base.I64_rotl(ay^kq, e)
	eH = base.I64_rotl(ax^ki, b)
	kA = eG ^ et&(eH^a)
	eI = base.I64_rotl(av^ke, h)
	eJ = base.I64_rotl(az^jY, j)
	kB = eI ^ ew&(eJ^a)
	eK = base.I64_rotl(ax^kg, o)
	eL = base.I64_rotl(aw^j4, q)
	kC = eK ^ ez&(eL^a)
	kD = ky ^ kz ^ kA ^ kB ^ kC
	aA = base.I64_rotl(kx, b) ^ kD
	kE = eC ^ eo&(ep^a) ^ -9223372036854742912
	eM = aA ^ kE
	kF = ey&(ew^a) ^ eJ
	kG = er&(es^a) ^ eF
	kH = ev&(et^a) ^ eH
	kI = eB&(ez^a) ^ eL
	kJ = kF ^ (kE ^ kG ^ kH) ^ kI
	kK = eJ&(eI^a) ^ ex
	kL = eH&(eG^a) ^ eu
	kM = eC&(eD^a) ^ en
	kN = eF&(eE^a) ^ eq
	kO = eL&(eK^a) ^ eA
	kP = kK ^ (kL ^ (kM ^ kN)) ^ kO
	aB = base.I64_rotl(kJ, b) ^ kP
	eN = base.I64_rotl(aB^kC, f)
	kQ = eD&(en^a) ^ eo
	kR = eE&(eq^a) ^ er
	kS = eG&(eu^a) ^ ev
	kT = eI&(ex^a) ^ ey
	kU = eK&(eA^a) ^ eB
	kV = kQ ^ kR ^ kS ^ kT ^ kU
	aC = kV ^ base.I64_rotl(kD, b)
	eO = base.I64_rotl(aC^kK, x)
	kW = eM&(eN^a) ^ eO
	aD = base.I64_rotl(kV, b) ^ kJ
	eP = base.I64_rotl(aD^kv, u)
	eQ = base.I64_rotl(aC^kM, n)
	aE = base.I64_rotl(kP, b) ^ kx
	eR = base.I64_rotl(aE^kU, k)
	kX = eP ^ eQ&(eR^a)
	eS = base.I64_rotl(aB^kB, s)
	eT = base.I64_rotl(aD^ks, b)
	eU = base.I64_rotl(aA^kI, e)
	kY = eS ^ eT&(eU^a)
	eV = base.I64_rotl(aE^kT, A)
	eW = base.I64_rotl(aB^ky, j)
	eX = base.I64_rotl(aC^kO, h)
	kZ = eV ^ eW&(eX^a)
	eY = base.I64_rotl(aA^kF, w)
	eZ = base.I64_rotl(aE^kQ, q)
	e0 = base.I64_rotl(aD^kw, o)
	k0 = eY ^ eZ&(e0^a)
	k1 = kW ^ kX ^ kY ^ kZ ^ k0
	e1 = base.I64_rotl(aD^kt, g)
	e2 = base.I64_rotl(aE^kS, y)
	k2 = e1 ^ eO&(e2^a)
	e3 = base.I64_rotl(aB^kz, l)
	e4 = base.I64_rotl(aA^kH, t)
	k3 = e3 ^ eP&(e4^a)
	e5 = base.I64_rotl(aE^kR, d)
	e6 = base.I64_rotl(aC^kL, r)
	k4 = e5 ^ eS&(e6^a)
	e7 = base.I64_rotl(aA^kG, i)
	e8 = base.I64_rotl(aD^ku, z)
	k5 = e7 ^ eV&(e8^a)
	e9 = base.I64_rotl(aC^kN, p)
	fa = base.I64_rotl(aB^kA, v)
	k6 = e9 ^ eY&(fa^a)
	k7 = k2 ^ k3 ^ k4 ^ k5 ^ k6
	aF = base.I64_rotl(k1, b) ^ k7
	k8 = eN&(eO^a) ^ e2
	fb = base.I64_rotl(aF^k8, q)
	k9 = e0&(eY^a) ^ fa
	la = eR&(eP^a) ^ e4
	lb = eU&(eS^a) ^ e6
	lc = eX&(eV^a) ^ e8
	ld = k9 ^ (k8 ^ la ^ lb ^ lc)
	le = e8&(e7^a) ^ eW
	lf = e6&(e5^a) ^ eT
	lg = eM ^ e2&(e1^a) ^ 2147483649
	lh = e4&(e3^a) ^ eQ
	li = fa&(e9^a) ^ eZ
	lj = le ^ (lf ^ (lg ^ lh)) ^ li
	aG = base.I64_rotl(ld, b) ^ lj
	fc = base.I64_rotl(aG^k6, o)
	lk = e1&(eM^a) ^ eN
	ll = e3&(eQ^a) ^ eR
	lm = e5&(eT^a) ^ eU
	ln = e7&(eW^a) ^ eX
	lo = e9&(eZ^a) ^ e0
	lp = lk ^ ll ^ lm ^ ln ^ lo
	aH = lp ^ base.I64_rotl(k7, b)
	fd = base.I64_rotl(aH^le, w)
	*(*int64)(unsafe.Add(c, uint32(l0)+184)) = fb&(fc^a) ^ fd
	aI = base.I64_rotl(lj, b) ^ k1
	fe = base.I64_rotl(aI^lm, v)
	aJ = base.I64_rotl(lp, b) ^ ld
	ff = base.I64_rotl(aJ^kX, p)
	*(*int64)(unsafe.Add(c, uint32(l0)+160)) = fe&(ff^a) ^ fb
	fg = base.I64_rotl(aF^lc, A)
	fh = base.I64_rotl(aI^lk, j)
	fi = base.I64_rotl(aJ^k0, h)
	*(*int64)(unsafe.Add(c, uint32(l0)+144)) = fg ^ fh&(fi^a)
	fj = base.I64_rotl(aH^lh, i)
	fk = base.I64_rotl(aG^k4, z)
	*(*int64)(unsafe.Add(c, uint32(l0)+128)) = fj ^ fg&(fk^a)
	fl = base.I64_rotl(aH^li, e)
	fm = base.I64_rotl(aF^la, d)
	fn = base.I64_rotl(aG^k2, b)
	*(*int64)(unsafe.Add(c, uint32(l0)+112)) = fl ^ fm&(fn^a)
	fo = base.I64_rotl(aI^ln, s)
	fp = base.I64_rotl(aJ^kY, r)
	*(*int64)(unsafe.Add(c, uint32(l0)+88)) = fo&(fp^a) ^ fm
	fq = base.I64_rotl(aF^k9, k)
	fr = base.I64_rotl(aI^ll, l)
	fs = base.I64_rotl(aJ^kW, n)
	*(*int64)(unsafe.Add(c, uint32(l0)+72)) = fq ^ fr&(fs^a)
	ft = base.I64_rotl(aH^lf, t)
	fu = base.I64_rotl(aG^k5, u)
	*(*int64)(unsafe.Add(c, uint32(l0)+56)) = ft ^ fq&(fu^a)
	fv = base.I64_rotl(aI^lo, f)
	fw = base.I64_rotl(aG^k3, g)
	fx = aH ^ lg
	*(*int64)(unsafe.Add(c, uint32(l0)+32)) = fv ^ fw&(fx^a)
	fy = base.I64_rotl(aF^lb, y)
	fz = base.I64_rotl(aJ^kZ, x)
	*(*int64)(unsafe.Add(c, uint32(l0)+16)) = fy ^ fv&(fz^a)
	*(*int64)(unsafe.Add(c, uint32(l0)+192)) = ff&(fb^a) ^ fc
	*(*int64)(unsafe.Add(c, uint32(l0)+176)) = fc&(fd^a) ^ fe
	*(*int64)(unsafe.Add(c, uint32(l0)+168)) = fd&(fe^a) ^ ff
	*(*int64)(unsafe.Add(c, uint32(l0)+152)) = fj&(fh^a) ^ fi
	*(*int64)(unsafe.Add(c, uint32(l0)+136)) = fi&(fg^a) ^ fk
	*(*int64)(unsafe.Add(c, uint32(l0)+120)) = fk&(fj^a) ^ fh
	*(*int64)(unsafe.Add(c, uint32(l0)+104)) = fn&(fl^a) ^ fo
	*(*int64)(unsafe.Add(c, uint32(l0)+96)) = fl&(fo^a) ^ fp
	*(*int64)(unsafe.Add(c, uint32(l0)+80)) = fp&(fm^a) ^ fn
	*(*int64)(unsafe.Add(c, uint32(l0)+64)) = fs&(fq^a) ^ fu
	*(*int64)(unsafe.Add(c, uint32(l0)+48)) = fu&(ft^a) ^ fr
	*(*int64)(unsafe.Add(c, uint32(l0)+40)) = ft&(fr^a) ^ fs
	*(*int64)(unsafe.Add(c, uint32(l0)+24)) = fx&(fv^a) ^ fz
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = fz&(fy^a) ^ fw
	*(*int64)(unsafe.Add(c, uint32(l0))) = fx ^ fy&(fw^a) ^ -9223372034707259384
	return
}
func Fn28038(m *base.Module) {
	var a, b int32
	_ = a
	a = Fn27971(m, 9343088, 25527224)
	b = m.ExcPending
	if b != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
