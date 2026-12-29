//go:build !arm64 && !amd64

package p94

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p93"
	"unsafe"
)

func Fn870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, bk, b, Y, bl, h, Z, I, n, s, bm, aa, bn, J, K, ab int32
	var ac, ad, t, ae, u, af, bo, bp, ag, ah, ai, bq, aj, br, bs, bt int32
	var bu, ak, al, bv, am, an, bw, bx, by, ao, c, bz, bA, i, j, ap int32
	var L, o, v, bB, aq, bC, N, O, ar, as, at, w, au, x, av, bD int32
	var bE, aw, ax, ay, bF, az, bG, bH, bI, bJ, aA, aB, bK, aC, aD, bL int32
	var bM, bN, aE, d, bO, bP, k, P, aF, aG, aH, bQ, bR, bS, aI, Q int32
	var R, bT, bU, aJ, bV, bW, aK, bX, bY, bZ, b0, b1, aL, b2, S, b3 int32
	var b4, aM, b5, b6, aN, b7, b8, b9, ca, cb, aO, cc, T, cd, ce, cf int32
	var cg, ch, aP, ci, cj, ck, cl, cm, aQ, cn, co, y, U, cp, cq, aR int32
	var cr, z, aS, cs, ct, cu, cv, l, cw, cx, p, cy, V, cz, aT, A int32
	var W, cA, aU, cB, cC, aV, B, aW, cD, q, r, aX, cE, X, aY, aZ int32
	var cF, a0, cG, a1, a2, a3, C, a4, D, a5, a6, a7, a8, a9, ba, e int32
	var f, bb, bc, bd, be, bf, bg, bh, bi, cH, cI, cJ, E, F, G, H int32
	var cK int32
	var bj, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int64
	_ = cn
	g = 0
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y&-2 != 2 {
		goto r
	}
	h = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 8 {
		goto s
	}
	ag = Z
t:
	ah = ag & 255
	if ah != 6 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
v:
	i = 0
e:
	j = l0 - -64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 8 {
		goto w
	}
	aw = ap
x:
	ax = aw & 255
	if ax != 6 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
z:
	k = 0
f:
	if Y == 2 {
		goto m
	}
	P = l0 + 80
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aF != 4 {
		goto A
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	aI = bS
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
m:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if i != 0 {
		goto C
	}
	if R == 0 {
		goto D
	}
	aK = R + 16
	bX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bY = Fn910(m, b+84, aK, aK+bX, 0, b+108, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto E
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aL = b1
F:
	if 0 <= aL {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2147483647
	Fn9538(m, 1, 8959838, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
d:
	if i == 0 {
		goto G
	}
o:
	if k != 0 {
		goto h
	}
	Fn895(m, b+80)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
h:
	m.G0 = b + 112
	return
g:
	Fn9530(m, G, F, 0, H, E)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto h
r:
	Fn9529(m, 2, 3)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		E = g
		F = g
		G = 1
		H = g
		goto g
	}
a:
	return
s:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == 0 {
		i = I
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if s == n {
		i = I
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bm&1 != 0 {
		goto H
	}
	ad = s
I:
	t = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = base.B2i32(t == n)
	if t == n {
		u = ae
		goto i
	}
	if t != 0 {
		ad = t
		goto I
	}
	u = ae
i:
	af = u
J:
	if af != 0 {
		goto K
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	ag = bp
	goto t
H:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if aa == 0 {
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)+288))
	J = bn
	K = aa - 1
M:
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	ac = base.B2i32(ab == n)
	if ab == n {
		u = ac
		goto i
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto M
	}
	u = ac
	goto i
L:
	af = 0
	goto J
K:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	i = bo
	goto e
u:
	if ah == 4 {
		goto N
	}
	aj = 1
	br = Fn9560(m, h, b+104, b+100, aj)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ak == 10 {
		goto O
	}
	am = h
	an = ak
P:
	switch an&255 - 2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8, 9, 13, 15:
		goto Y
	case 10:
		goto Z
	case 11:
		goto aa
	case 12:
		goto ab
	case 14:
		goto ac
	case 16:
		goto ad
	case 17:
		goto ae
	default:
		ao = 8710982
	}
af:
	c = ao
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	Fn9537(m, 1, 8682040, b - -64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	E = h
	F = aj
	G = 1
	H = g
	goto g
N:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	i = ai
	goto e
ad:
	ao = 8705109
	goto af
R:
	c = 8780740
	goto b
Q:
	c = 8800673
	goto b
Y:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	c = 8493992
	goto b
ac:
	c = 8896023
	goto b
ab:
	c = 8891287
	goto b
V:
	c = 8414685
	goto b
aa:
	c = 8839066
	goto b
Z:
	c = 8839331
	goto b
X:
	c = 8869551
	goto b
U:
	c = 8758555
	goto b
T:
	c = 8494133
	goto b
S:
	c = 8459864
	goto b
W:
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	c = by + 16
	goto b
O:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	am = al + 8
	an = bv
	goto P
w:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o == 0 {
		k = L
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if v == o {
		k = L
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if bB&1 != 0 {
		goto ag
	}
	at = v
ah:
	w = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(w == o)
	if w == o {
		x = au
		goto j
	}
	if w != 0 {
		at = w
		goto ah
	}
	x = au
j:
	av = x
ai:
	if av != 0 {
		goto aj
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	aw = bE
	goto x
ag:
	aq = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if aq == 0 {
		goto ak
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)+288))
	N = bC
	O = aq - 1
al:
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	as = base.B2i32(ar == o)
	if ar == o {
		x = as
		goto j
	}
	if O != 0 {
		N = N + 4
		O = O - 1
		goto al
	}
	x = as
	goto j
ak:
	av = 0
	goto ai
aj:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	k = bD
	goto f
y:
	if ax == 4 {
		goto am
	}
	az = 2
	bG = Fn9560(m, j, b+96, b+92, az)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aA == 10 {
		goto an
	}
	aC = j
	aD = aA
ao:
	switch aD&255 - 2 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	case 6:
		goto av
	case 7:
		goto aw
	case 8, 9, 13, 15:
		goto ax
	case 10:
		goto ay
	case 11:
		goto az
	case 12:
		goto aA
	case 14:
		goto aB
	case 16:
		goto aC
	case 17:
		goto aD
	default:
		aE = 8710982
	}
aE:
	d = aE
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	Fn9537(m, 2, 8682040, b+48)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	E = j
	F = az
	G = 1
	H = 0
	goto g
am:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	k = ay
	goto f
aC:
	aE = 8705109
	goto aE
aq:
	d = 8780740
	goto c
ap:
	d = 8800673
	goto c
ax:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	d = 8493992
	goto c
aB:
	d = 8896023
	goto c
aA:
	d = 8891287
	goto c
au:
	d = 8414685
	goto c
az:
	d = 8839066
	goto c
ay:
	d = 8839331
	goto c
aw:
	d = 8869551
	goto c
at:
	d = 8758555
	goto c
as:
	d = 8494133
	goto c
ar:
	d = 8459864
	goto c
av:
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	d = bN + 16
	goto c
an:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	aC = aB + 8
	aD = bK
	goto ao
A:
	aG = 1
	if aF == aG {
		aI = 0
		goto B
	}
	aH = 3
	bQ = Fn9553(m, P, b+88, aH)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		E = P
		F = aH
		G = 9
		H = aG
		goto g
	}
	goto m
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if k != 0 {
		goto aF
	}
	if S == 0 {
		goto aG
	}
	aN = S + 16
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	b8 = Fn910(m, b+80, aN, aN+b7, 0, b+108, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto aH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aO = cb
aI:
	if 0 <= aO {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483647
	Fn9538(m, 2, 8959838, b+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto d
C:
	bU = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	aJ = *(*int32)(unsafe.Add(a, uint32(i-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aL = aJ
	goto F
D:
	bV = Fn892(m, bT)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	goto n
E:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto d
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T < 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(ce-8)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aP = Fn903(m, cf, cg, ch, b+76, T)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aP != 0 {
		goto aK
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if U == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = cp + cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aR+U-1))))
	if cr != 0 {
		goto k
	}
	z = U - 1
aL:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = z
	aS = z - 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR))))
	if cs != 0 {
		goto k
	}
	if z != 0 {
		z = aS
		goto aL
	}
k:
	if i == 0 {
		goto aM
	}
aN:
	if k == 0 {
		goto aO
	}
aP:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	p = Fn9490(m, (cw-int32(uint32(cx^-1)>>30)&1)<<4 - -64)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(p))) = bj
	V = p + 16
	Fn11602(m, V, l)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = aT
	A = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if A == aT {
		goto l
	}
	W = p + 48
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+19)))
	if cA&2 == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+176))
	if aU == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+aU)))
	aV = cC
aQ:
	B = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = B + A<<4
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cD != 1 {
		goto aR
	}
	a3 = A & 3
	if a3 != 0 {
		goto aS
	}
	a9 = W
	ba = B
aT:
	if uint32((A-1)&268435455) < 3 {
		goto l
	}
	e = a9
	f = ba
aU:
	cN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cO
	bb = 24
	cP = *(*int64)(unsafe.Add(a, uint32(f+bb)))
	*(*int64)(unsafe.Add(a, uint32(e+bb))) = cP
	bc = 16
	cQ = *(*int64)(unsafe.Add(a, uint32(f+bc)))
	*(*int64)(unsafe.Add(a, uint32(e+bc))) = cQ
	bd = 40
	cR = *(*int64)(unsafe.Add(a, uint32(f+bd)))
	*(*int64)(unsafe.Add(a, uint32(e+bd))) = cR
	be = 32
	cS = *(*int64)(unsafe.Add(a, uint32(f+be)))
	*(*int64)(unsafe.Add(a, uint32(e+be))) = cS
	bf = 48
	cT = *(*int64)(unsafe.Add(a, uint32(f+bf)))
	*(*int64)(unsafe.Add(a, uint32(e+bf))) = cT
	bg = 56
	cU = *(*int64)(unsafe.Add(a, uint32(f+bg)))
	*(*int64)(unsafe.Add(a, uint32(e+bg))) = cU
	bh = -64
	bi = f - bh
	if bi != aW {
		e = e - bh
		f = bi
		goto aU
	}
l:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto h
aF:
	b4 = *(*int32)(unsafe.Add(a, uint32(k-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	aM = *(*int32)(unsafe.Add(a, uint32(k-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	aO = aM
	goto aI
aG:
	b5 = Fn892(m, b3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	goto p
aH:
	Fn9538(m, 2, 8923640, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 3, 8959838, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto d
aV:
	Fn11882(m, 8450722, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
aK:
	switch aP - 2 {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	case 3:
	default:
		goto aV
	}
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = 0
	cn = Fn10008(m, cm, aQ, 8633448, aQ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto d
aY:
	Fn9538(m, 2, 8450734, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
aX:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto d
aW:
	Fn9538(m, 1, 8450734, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto d
aM:
	Fn895(m, b+84)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aN
aO:
	Fn895(m, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aP
q:
	aV = l + 32
	goto aQ
aR:
	q = W
	r = B
aZ:
	aX = 4
	cE = *(*int32)(unsafe.Add(a, uint32(r+aX)))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	aY = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(r+aY)))
	*(*int32)(unsafe.Add(a, uint32(q+aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(q+aX))) = cE
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if aZ&65280 != 0 {
		goto a0
	}
a1:
	a0 = 12
	cG = *(*int32)(unsafe.Add(a, uint32(r+a0)))
	*(*int32)(unsafe.Add(a, uint32(q+a0))) = cG
	a1 = 16
	a2 = r + a1
	if a2 != aW {
		q = q + a1
		r = a2
		goto aZ
	}
	goto l
a0:
	cF = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cF + 1
	goto a1
aS:
	C = W
	a4 = a3
	D = B
a2:
	cL = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(C))) = cM
	a5 = 16
	a6 = C + a5
	a7 = D + a5
	a8 = a4 - 1
	if a8 != 0 {
		C = a6
		a4 = a8
		D = a7
		goto a2
	}
	a9 = a6
	ba = a7
	goto aT
G:
	Fn895(m, b+84)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn2003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, a6, Z, aa, ab, z, a7, a8, b, a9, ba, bb, ac, bc, ad, p int32
	var A, ae, bd, B, C, af, D, be, bf, bg, ag, ah, ai, E, q, aj int32
	var k, ak, al, f, c, d, am, an, F, G, l, r, ao, bh, H, I int32
	var ap, bi, bj, bk, aq, bl, J, ar, n, as, at, au, g, av, bm, h int32
	var o, aw, bn, ax, K, ay, az, bo, bp, s, L, aA, bq, aB, t, N int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var br, aS, O, aT, bs, bt, bu, aU, aV, bv, P, bw, u, v, bx, Q int32
	var by, R, bz int32
	var S, w, x, T, U, aW, bA, aX, i, bB, bC, bD, e, aY, aZ, a0 float64
	var a1, y, a2, a3, a4, a5, V, W, X, Y float64
	j = 0
	if l1 != l3 {
		goto h
	}
	Fn27827(m, 8686940, 989, 8514519)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	S = *(*float64)(unsafe.Add(a, uint32(l6)+8))
	w = base.F64_div(base.F64_convert_i32_u(l3), base.F64_convert_i32_u(l1))
	Z = base.F64_lt(w, float64(1))
	if Z != 0 {
		goto i
	}
	x = S
j:
	aa = 1
	ab = base.I32_trunc_sat_f64_s(base.F64_ceil(x)) << (uint(aa) % 32)
	z = ab | aa
	a7 = Fn2089(m, z, 8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		R = j
		goto d
	}
	b = Fn9502(m, 12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if b == 0 {
		R = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	ba = Fn2089(m, l3, 12)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		Q = j
		goto e
	}
	ac = Fn9502(m, l3*12)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac == 0 {
		Q = j
		goto e
	}
	if Z != 0 {
		goto k
	}
	T = float64(1)
l:
	ad = 0
	p = ad
	A = ad
m:
	ae = Fn9502(m, z<<3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(B+A))) = ae
	if ae == 0 {
		goto n
	}
	ah = p + 1
	if l3 != ah {
		p = ah
		A = A + 12
		goto m
	}
	ai = l1 - 1
	E = B
	q = j
o:
	U = base.F64_div(base.F64_convert_i32_u(q), w)
	aj = base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_add(x, U)))
	if ai < aj {
		goto p
	}
	k = aj
q:
	ak = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_sub(U, x)))
	al = 0
	if al < ak {
		goto r
	}
	f = al
s:
	if k-f <= ab {
		c = f
		d = k
		goto f
	}
	if f < l1 {
		goto t
	}
	c = f
	d = k - 1
f:
	am = q * 12
	an = E + am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = c
	if d < c {
		g = E
		goto b
	}
	F = 0
	G = c
	aW = float64(0)
u:
	bA = m.T0[a6].(func(*base.Module, float64, float64) float64)(m, base.F64_mul(T, base.F64_sub(U, base.F64_convert_i32_u(G))), S)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(l+am)))
	aX = base.F64_mul(T, bA)
	*(*float64)(unsafe.Add(a, uint32(r+F))) = aX
	i = base.F64_add(aW, aX)
	ao = G + 1
	if d+1 != ao {
		F = F + 8
		G = ao
		aW = i
		goto u
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto v
	}
	if base.F64_gt(i, float64(0)) == 0 {
		g = l
		goto b
	}
	if (c+d)&1 == 0 {
		goto w
	}
	J = c
x:
	if c == d {
		g = l
		goto b
	}
	ar = 3
	n = r + (J<<(uint(ar)%32) - c<<(uint(ar)%32))
	as = d - J + 1
y:
	bC = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_div(bC, i)
	at = n + 8
	bD = *(*float64)(unsafe.Add(a, uint32(at)))
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_div(bD, i)
	au = as - 2
	if au != 0 {
		n = n + 16
		as = au
		goto y
	}
	g = l
b:
	av = q + 1
	if av != l3 {
		E = g
		q = av
		goto o
	}
	if l4 != 0 {
		goto z
	}
A:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br == 0 {
		goto B
	}
	aS = 0
	O = aS
	aT = aS
C:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+O)))
	Fn9443(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aU = 1
	aV = aT + aU
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aV) < uint32(bv) {
		O = O + 12
		aT = aV
		goto C
	}
	P = aU
g:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	u = P
	v = bw
c:
	Fn9443(m, v)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Q = u
e:
	Fn9443(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	R = Q
d:
	return R
i:
	x = base.F64_div(S, w)
	goto j
a:
	return 0
k:
	T = w
	goto l
n:
	C = 0
	if p == C {
		u = C
		v = B
		goto c
	}
	af = p
	D = 0
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+D)))
	Fn9443(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = af - 1
	if ag != 0 {
		af = ag
		D = D + 12
		goto D
	}
	P = C
	goto g
p:
	k = ai
	goto q
r:
	f = ak
	goto s
t:
	c = f + 1
	d = k
	goto f
v:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bh == 0 {
		goto E
	}
	H = 0
	I = H
	ap = H
F:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+I)))
	Fn9443(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aq = ap + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aq) < uint32(bl) {
		I = I + 12
		ap = aq
		goto F
	}
	P = H
	goto g
E:
	u = 0
	v = l
	goto c
w:
	bB = *(*float64)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_div(bB, i)
	J = c + 1
	goto x
z:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[3])))
	h = 0
G:
	o = 0
H:
	if l5 != 0 {
		goto I
	}
	aw = h
J:
	bn = *(*int32)(unsafe.Add(a, uint32(bm+aw<<2)))
	if l5 != 0 {
		goto K
	}
	ax = o
L:
	e = float64(0)
	K = g + o*12
	ay = *(*int32)(unsafe.Add(a, uint32(K)+4))
	az = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ay <= az {
		goto M
	}
	V = e
	W = e
	X = e
	Y = e
N:
	if base.F64_lt(Y, float64(0)) != 0 {
		goto O
	}
	aE = -1
P:
	aF = base.I32_trunc_sat_f64_s(base.F64_add(Y, float64(0.5)))
	if 255 < uint32(aF) {
		goto Q
	}
	aG = aF
R:
	if base.F64_lt(X, float64(0)) != 0 {
		goto S
	}
	aH = 127
T:
	aI = base.I32_trunc_sat_f64_s(base.F64_add(X, float64(0.5)))
	if 127 < uint32(aI) {
		goto U
	}
	aJ = aI
V:
	if base.F64_lt(W, float64(0)) != 0 {
		goto W
	}
	aK = -1
X:
	aL = base.I32_trunc_sat_f64_s(base.F64_add(W, float64(0.5)))
	if 255 < uint32(aL) {
		goto Y
	}
	aM = aL
Z:
	if base.F64_lt(V, float64(0)) != 0 {
		goto aa
	}
	aN = -1
ab:
	aO = base.I32_trunc_sat_f64_s(base.F64_add(V, float64(0.5)))
	if 255 < uint32(aO) {
		goto ac
	}
	aP = aO
ad:
	*(*int32)(unsafe.Add(a, uint32(bn+ax<<2))) = aG<<16&16711680 | aJ<<24 | aM<<8&65280 | aP&255
	aQ = o + 1
	if aQ != l3 {
		o = aQ
		goto H
	}
	aR = h + 1
	if aR != l4 {
		h = aR
		goto G
	}
	goto A
I:
	aw = o
	goto J
K:
	ax = h
	goto L
M:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	s = ay
	L = bp
	aY = e
	aZ = e
	a0 = e
	a1 = e
ae:
	y = *(*float64)(unsafe.Add(a, uint32(L)))
	if l5 != 0 {
		goto af
	}
	aA = h
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(bo+aA<<2)))
	if l5 != 0 {
		goto ah
	}
	aB = s
ai:
	t = *(*int32)(unsafe.Add(a, uint32(bq+aB<<2)))
	N = 255
	a2 = base.F64_add(aY, base.F64_mul(y, base.F64_convert_i32_u(t&N)))
	a3 = base.F64_add(a0, base.F64_mul(y, base.F64_convert_i32_u(int32(uint32(t)>>24)&127)))
	aC = 8
	a4 = base.F64_add(aZ, base.F64_mul(y, base.F64_convert_i32_u(int32(uint32(t)>>(uint(aC)%32))&N)))
	a5 = base.F64_add(a1, base.F64_mul(y, base.F64_convert_i32_u(int32(uint32(t)>>16)&N)))
	aD = s + 1
	if az+1 != aD {
		s = aD
		L = L + aC
		aY = a2
		aZ = a4
		a0 = a3
		a1 = a5
		goto ae
	}
	V = a2
	W = a4
	X = a3
	Y = a5
	goto N
af:
	aA = s
	goto ag
ah:
	aB = h
	goto ai
O:
	aE = 0
	goto P
Q:
	aG = aE
	goto R
S:
	aH = 0
	goto T
U:
	aJ = aH
	goto V
W:
	aK = 0
	goto X
Y:
	aM = aK
	goto Z
aa:
	aN = 0
	goto ab
ac:
	aP = aN
	goto ad
B:
	u = 1
	v = g
	goto c
}
func Fn2097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, g, j, k, t, G, l, aD, u, H, S, aE, T, c, n int32
	var aF, v, I, U, aG, V, e, o, w, aH, J, W, aI, X, f, p int32
	var x, aJ, K, Y, aK, Z, i, q, y, aL, L, aa, aM, ab, h, r int32
	var z, aN, N, ac, aO, ad, A, ae, af, ag, ah, ai, aj, ak, al, O int32
	var B, aP, C, D, am, P, an, ao, ap, aq, ar, as, aQ, at, au, av int32
	var aw, Q, s, ax, ay, aR, E, aS, az, aT, aU, aA, aB, F, R, aC int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G < t {
		goto b
	}
c:
	c = G
d:
	if c < t {
		goto e
	}
f:
	e = t
g:
	if j < g {
		goto h
	}
i:
	f = j
j:
	if f < g {
		goto k
	}
l:
	i = g
m:
	if b < d {
		goto n
	}
o:
	h = b
p:
	if h < d {
		goto q
	}
r:
	A = d
s:
	ae = (i - f) * 12
	af = (e - c) << 4
	ag = A - h
	ah = ag << 3
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ae*ae + af*af + ah*ah
	ai = 0
	if c <= e {
		goto t
	}
	aC = ai
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aC
	return
b:
	l = G
v:
	if j <= g {
		goto w
	}
x:
	if l != t {
		l = l + 1
		goto v
	}
	goto c
w:
	aD = *(*int32)(unsafe.Add(a, uint32(k+l<<2)))
	u = j
y:
	if b <= d {
		goto z
	}
A:
	if u != g {
		u = u + 1
		goto y
	}
	goto x
z:
	H = aD + b<<1 + u<<6
	S = d - b + 1
B:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aE != 0 {
		goto C
	}
	T = S - 1
	if T != 0 {
		H = H + 2
		S = T
		goto B
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	c = l
	goto d
e:
	n = t
D:
	if j <= g {
		goto E
	}
F:
	if c < n {
		n = n - 1
		goto D
	}
	goto f
E:
	aF = *(*int32)(unsafe.Add(a, uint32(k+n<<2)))
	v = j
G:
	if b <= d {
		goto H
	}
I:
	if v != g {
		v = v + 1
		goto G
	}
	goto F
H:
	I = aF + b<<1 + v<<6
	U = d - b + 1
J:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if aG != 0 {
		goto K
	}
	V = U - 1
	if V != 0 {
		I = I + 2
		U = V
		goto J
	}
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	e = n
	goto g
h:
	o = j
L:
	if c <= e {
		goto M
	}
N:
	if g != o {
		o = o + 1
		goto L
	}
	goto i
M:
	w = c
O:
	if b <= d {
		goto P
	}
Q:
	if w != e {
		w = w + 1
		goto O
	}
	goto N
P:
	aH = *(*int32)(unsafe.Add(a, uint32(k+w<<2)))
	J = aH + o<<6 + b<<1
	W = d - b + 1
R:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if aI != 0 {
		goto S
	}
	X = W - 1
	if X != 0 {
		J = J + 2
		W = X
		goto R
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	f = o
	goto j
k:
	p = g
T:
	if c <= e {
		goto U
	}
V:
	if f < p {
		p = p - 1
		goto T
	}
	goto l
U:
	x = c
W:
	if b <= d {
		goto X
	}
Y:
	if x != e {
		x = x + 1
		goto W
	}
	goto V
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(k+x<<2)))
	K = aJ + p<<6 + b<<1
	Y = d - b + 1
Z:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aK != 0 {
		goto aa
	}
	Z = Y - 1
	if Z != 0 {
		K = K + 2
		Y = Z
		goto Z
	}
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
	i = p
	goto m
n:
	q = b
ab:
	if c <= e {
		goto ac
	}
ad:
	if q != d {
		q = q + 1
		goto ab
	}
	goto o
ac:
	y = c
ae:
	if f <= i {
		goto af
	}
ag:
	if y != e {
		y = y + 1
		goto ae
	}
	goto ad
af:
	aL = *(*int32)(unsafe.Add(a, uint32(k+y<<2)))
	L = aL + f<<6 + q<<1
	aa = i - f + 1
ah:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aM != 0 {
		goto ai
	}
	ab = aa - 1
	if ab != 0 {
		L = L - -64
		aa = ab
		goto ah
	}
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q
	h = q
	goto p
q:
	r = d
aj:
	if c <= e {
		goto ak
	}
al:
	if h < r {
		r = r - 1
		goto aj
	}
	goto r
ak:
	z = c
am:
	if f <= i {
		goto an
	}
ao:
	if z != e {
		z = z + 1
		goto am
	}
	goto al
an:
	aN = *(*int32)(unsafe.Add(a, uint32(k+z<<2)))
	N = aN + f<<6 + r<<1
	ac = i - f + 1
ap:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if aO != 0 {
		goto aq
	}
	ad = ac - 1
	if ad != 0 {
		N = N - -64
		ac = ad
		goto ap
	}
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	A = r
	goto s
t:
	aj = A + 1
	ak = 3
	al = (aj - h) & ak
	O = ai
	B = c
ar:
	if f <= i {
		goto as
	}
	R = O
at:
	if B != e {
		O = R
		B = B + 1
		goto ar
	}
	aC = R
	goto u
as:
	aP = *(*int32)(unsafe.Add(a, uint32(k+B<<2)))
	C = f
	D = O
au:
	if A < h {
		F = D
		goto a
	}
	am = aP + h<<1 + C<<6
	if al == 0 {
		goto av
	}
	P = am
	an = h
	ao = D
	ap = al
aw:
	aq = P + 2
	ar = 1
	as = an + ar
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	at = ao + base.B2i32(aQ != 0)
	au = ap - ar
	if au != 0 {
		P = aq
		an = as
		ao = at
		ap = au
		goto aw
	}
	av = aq
	aw = as
	Q = at
ax:
	if uint32(ag) < uint32(ak) {
		F = Q
		goto a
	}
	s = av
	ax = aj - aw
	ay = Q
ay:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	E = 0
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	az = 4
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(s+az))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(s+6))))
	aA = ay + base.B2i32(aR != E) + base.B2i32(aS != E) + base.B2i32(aT != E) + base.B2i32(aU != E)
	aB = ax - az
	if aB != 0 {
		s = s + 8
		ax = aB
		ay = aA
		goto ay
	}
	F = aA
a:
	if i != C {
		C = C + 1
		D = F
		goto au
	}
	R = F
	goto at
av:
	av = am
	aw = h
	Q = D
	goto ax
}
func Fn2208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, ai, aj, ak, aA, g, O, x, d, y, al, P, z, e, A, Q int32
	var B, C, am, an, ao, ap, D, E, F, G, aq, ar, as, at, H, I int32
	var J, K, au, av, aw, L, h, i, b, j, R, k, f, l, S, n int32
	var o, p, q, r, s, t, u, v, w, N, ax, ay, aB, c, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, az, aC int32
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 3
	y = base.I32_rotl(ak+aA+(g&(O^x)^O), d)
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = 7
	z = base.I32_rotl(O+ai+(y&(g^x)^x), P)
	e = 11
	A = base.I32_rotl(x+aj+(z&(y^g)^g), e)
	Q = 19
	B = base.I32_rotl(g+ah+(A&(y^z)^y), Q)
	C = base.I32_rotl(y+al+(B&(z^A)^z), d)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	D = base.I32_rotl(z+ap+(C&(B^A)^A), P)
	E = base.I32_rotl(A+ao+(D&(B^C)^B), e)
	F = base.I32_rotl(B+an+(E&(D^C)^C), Q)
	G = base.I32_rotl(C+am+(F&(E^D)^D), d)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = base.I32_rotl(D+at+(G&(E^F)^E), P)
	I = base.I32_rotl(E+as+(H&(F^G)^F), e)
	J = base.I32_rotl(F+ar+(I&(H^G)^G), Q)
	K = base.I32_rotl(G+aq+(J&(H^I)^H), d)
	au = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	L = base.I32_rotl(H+aw+(K&(I^J)^I), P)
	h = base.I32_rotl(I+av+(L&(J^K)^J), e)
	i = base.I32_rotl(J+au+(h&(K^L)^K), Q)
	b = 1518500249
	j = base.I32_rotl(ak+K+(i&(h|L)|h&L)+b, d)
	R = 5
	k = base.I32_rotl(L+al+(j&(h|i)|h&i)+b, R)
	f = 9
	l = base.I32_rotl(h+am+(k&(i|j)|i&j)+b, f)
	S = 13
	n = base.I32_rotl(i+aq+(l&(k|j)|k&j)+b, S)
	o = base.I32_rotl(ai+j+(n&(k|l)|k&l)+b, d)
	p = base.I32_rotl(k+ap+(o&(l|n)|l&n)+b, R)
	q = base.I32_rotl(l+at+(p&(n|o)|n&o)+b, f)
	r = base.I32_rotl(n+aw+(q&(p|o)|p&o)+b, S)
	s = base.I32_rotl(aj+o+(r&(p|q)|p&q)+b, d)
	t = base.I32_rotl(p+ao+(s&(q|r)|q&r)+b, R)
	u = base.I32_rotl(q+as+(t&(r|s)|r&s)+b, f)
	v = base.I32_rotl(r+av+(u&(t|s)|t&s)+b, S)
	w = base.I32_rotl(ah+s+(v&(t|u)|t&u)+b, d)
	N = base.I32_rotl(t+an+(w&(u|v)|u&v)+b, R)
	ax = base.I32_rotl(u+ar+(N&(v|w)|v&w)+b, f)
	ay = base.I32_rotl(v+au+(ax&(N|w)|N&w)+b, S)
	aB = ay ^ ax
	c = 1859775393
	T = base.I32_rotl(ak+w+(aB^N)+c, d)
	U = base.I32_rotl(N+am+(T^aB)+c, f)
	V = base.I32_rotl(ax+al+(U^(T^ay))+c, e)
	W = 15
	X = base.I32_rotl(ay+aq+(U^T^V)+c, W)
	Y = base.I32_rotl(aj+T+(V^U^X)+c, d)
	Z = base.I32_rotl(U+as+(X^V^Y)+c, f)
	aa = base.I32_rotl(V+ao+(Z^(X^Y))+c, e)
	ab = base.I32_rotl(X+av+(Z^Y^aa)+c, W)
	ac = base.I32_rotl(ai+Y+(aa^Z^ab)+c, d)
	ad = base.I32_rotl(Z+at+(ab^aa^ac)+c, f)
	ae = base.I32_rotl(aa+ap+(ad^(ab^ac))+c, e)
	af = base.I32_rotl(ab+aw+(ad^ac^ae)+c, W)
	ag = base.I32_rotl(ah+ac+(ae^ad^af)+c, d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + aA
	az = base.I32_rotl(ad+ar+(af^ae^ag)+c, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + az
	aC = base.I32_rotl(ae+an+(af^ag^az)+c, e)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + base.I32_rotl(af+au+(az^ag^aC)+c, W)
	return
}
func Fn2232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ci, b, P, Q, R, S, T, cj, ck, j, U, g, V, k, W, l int32
	var X, n, Y, Z, aa, ab, ac, o, ad, ba, ae, bb, af, p, ag, cl int32
	var bc, cm, bd, be, bf, bg, cn, co, bh, bi, bj, bk, bl, bm, bn, q int32
	var ah, c, ai, h, aj, r, ak, s, al, t, am, u, an, bo, ao, bp int32
	var ap, aq, ar, v, as, cp, at, cq, bq, cr, br, bs, au, bt, cs, ct int32
	var cu, bu, bv, bw, bx, by, bz, bA, w, av, d, aw, x, ax, y, ay int32
	var az, aA, z, aB, aC, aD, A, aE, bB, aF, bC, aG, B, aH, cv, aI int32
	var cw, bD, bE, cx, bF, bG, bH, bI, cy, cz, cA, bJ, bK, bL, bM, bN int32
	var bO, bP, i, aJ, e, aK, C, aL, D, aM, E, aN, F, aO, G, aP int32
	var bQ, aQ, bR, aR, aS, aT, H, aU, cB, aV, cC, bS, cD, bT, bU, bV int32
	var bW, cE, cF, cG, bX, bY, bZ, b0, b1, b2, b3, I, aW, f, aX, J int32
	var aY, K, aZ, a0, a1, a2, a3, L, a4, N, a5, b4, a6, b5, a7, O int32
	var a8, cH, a9, cI, b6, cJ, b7, b8, b9, ca, cK, cL, cM, cb, cc, cd int32
	var ce, cf, cg, ch int32
	var cN, cO, cP, cQ, cR, cS, cT int64
	ci = m.G0
	b = ci + -64
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = cT
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	U = Q
	V = -16
	W = Q
	X = S
	Y = P
	aa = R
	ac = R
	ad = S
	ae = T
	af = T
	ag = P
	j = U
	g = V
	k = W
	l = X
	n = Y
	Z = aa
	ab = ac
	o = ad
	ba = ae
	bb = af
	p = ag
	for {
		cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))))
		bc = 2
		cm = *(*int32)(unsafe.Add(a, uint32(b+cl<<(uint(bc)%32))))
		bd = cm + (k ^ (Z ^ o) + bb)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))))
		bf = 32
		bg = int32(int64(bd<<(uint(be)%32))+int64(p)) + int32(uint32(bd)>>(uint(bf-be)%32))
		cn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))))
		co = *(*int32)(unsafe.Add(a, uint32(b+cn<<(uint(bc)%32))))
		bh = co + (ba + (l ^ (ab | (j ^ -1)))) + 1352829926
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))))
		bj = int32(int64(bh<<(uint(bi)%32))+int64(n)) + int32(uint32(bh)>>(uint(bf-bi)%32))
		bk = 10
		bl = base.I32_rotl(ab, bk)
		bm = base.I32_rotl(Z, bk)
		bn = g + 1
		if bn != 0 {
			U = bl
			V = bn
			W = bm
			X = bj
			Y = j
			aa = o
			ac = l
			ad = bg
			ae = n
			af = p
			ag = k
			j = U
			g = V
			k = W
			l = X
			n = Y
			Z = aa
			ab = ac
			o = ad
			ba = ae
			bb = af
			p = ag
			continue
		}
		break
		break
	}
	ah = bl
	ai = 16
	aj = bm
	ak = bj
	al = l
	am = bg
	an = k
	ao = n
	ap = p
	ar = o
	as = j
	q = ah
	c = ai
	h = aj
	r = ak
	s = al
	t = am
	u = an
	bo = ao
	bp = ap
	aq = ar
	v = as
	for {
		cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
		at = 2
		cq = *(*int32)(unsafe.Add(a, uint32(b+cp<<(uint(at)%32))))
		bq = int32(uint32(c)>>(uint(at)%32)) & 1073741820
		cr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[9])))
		br = cq + (q&(r^s) ^ s + bo) + cr
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
		au = 32
		bt = int32(int64(br<<(uint(bs)%32))+int64(v)) + int32(uint32(br)>>(uint(au-bs)%32))
		cs = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[11])))
		ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
		cu = *(*int32)(unsafe.Add(a, uint32(b+ct<<(uint(at)%32))))
		bu = cs + (cu + (h ^ t&(aq^h) + bp))
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
		bw = int32(int64(bu<<(uint(bv)%32))+int64(u)) + int32(uint32(bu)>>(uint(au-bv)%32))
		bx = 10
		by = base.I32_rotl(s, bx)
		bz = base.I32_rotl(aq, bx)
		bA = c + 1
		if bA != au {
			ah = by
			ai = bA
			aj = bz
			ak = bt
			al = r
			am = bw
			an = h
			ao = v
			ap = u
			ar = t
			as = q
			q = ah
			c = ai
			h = aj
			r = ak
			s = al
			t = am
			u = an
			bo = ao
			bp = ap
			aq = ar
			v = as
			continue
		}
		break
		break
	}
	av = by
	aw = 32
	ax = bz
	ay = bt
	aA = t
	aB = h
	aD = r
	aE = bw
	aF = v
	aG = u
	aH = q
	w = av
	d = aw
	x = ax
	y = ay
	az = aA
	z = aB
	aC = aD
	A = aE
	bB = aF
	bC = aG
	B = aH
	for {
		cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
		aI = 2
		cw = *(*int32)(unsafe.Add(a, uint32(b+cv<<(uint(aI)%32))))
		bD = -1
		bE = int32(uint32(d)>>(uint(aI)%32)) & 1073741820
		cx = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[9])))
		bF = cw + (w ^ (y | (aC ^ bD)) + bB) + cx
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
		bH = 32
		bI = int32(int64(bF<<(uint(bG)%32))+int64(B)) + int32(uint32(bF)>>(uint(bH-bG)%32))
		cy = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[11])))
		cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
		cA = *(*int32)(unsafe.Add(a, uint32(b+cz<<(uint(aI)%32))))
		bJ = cy + (cA + (x ^ (A | (az ^ bD)) + bC))
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))))
		bL = int32(int64(bJ<<(uint(bK)%32))+int64(z)) + int32(uint32(bJ)>>(uint(bH-bK)%32))
		bM = 10
		bN = base.I32_rotl(aC, bM)
		bO = base.I32_rotl(az, bM)
		bP = d + 1
		if bP != 48 {
			av = bN
			aw = bP
			ax = bO
			ay = bI
			aA = A
			aB = x
			aD = y
			aE = bL
			aF = B
			aG = z
			aH = w
			w = av
			d = aw
			x = ax
			y = ay
			az = aA
			z = aB
			aC = aD
			A = aE
			bB = aF
			bC = aG
			B = aH
			continue
		}
		break
		break
	}
	aJ = bN
	aK = 48
	aL = bO
	aM = bI
	aN = A
	aO = bL
	aP = w
	aQ = B
	aR = z
	aT = y
	aU = x
	i = aJ
	e = aK
	C = aL
	D = aM
	E = aN
	F = aO
	G = aP
	bQ = aQ
	bR = aR
	aS = aT
	H = aU
	for {
		cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))))
		aV = 2
		cC = *(*int32)(unsafe.Add(a, uint32(b+cB<<(uint(aV)%32))))
		bS = int32(uint32(e)>>(uint(aV)%32)) & 1073741820
		cD = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[9])))
		bT = cC + (i ^ D&(aS^i) + bQ) + cD
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
		bV = 32
		bW = int32(int64(bT<<(uint(bU)%32))+int64(G)) + int32(uint32(bT)>>(uint(bV-bU)%32))
		cE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[11])))
		cF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
		cG = *(*int32)(unsafe.Add(a, uint32(b+cF<<(uint(aV)%32))))
		bX = cE + (cG + (C&(F^E) ^ E + bR))
		bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
		bZ = int32(int64(bX<<(uint(bY)%32))+int64(H)) + int32(uint32(bX)>>(uint(bV-bY)%32))
		b0 = 10
		b1 = base.I32_rotl(aS, b0)
		b2 = base.I32_rotl(E, b0)
		b3 = e + 1
		if b3 != 64 {
			aJ = b1
			aK = b3
			aL = b2
			aM = bW
			aN = F
			aO = bZ
			aP = i
			aQ = G
			aR = H
			aT = D
			aU = C
			i = aJ
			e = aK
			C = aL
			D = aM
			E = aN
			F = aO
			G = aP
			bQ = aQ
			bR = aR
			aS = aT
			H = aU
			continue
		}
		break
		break
	}
	aW = b1
	aX = 64
	aY = b2
	aZ = bW
	a1 = F
	a3 = D
	a4 = i
	a5 = bZ
	a6 = G
	a7 = H
	a8 = C
	I = aW
	f = aX
	J = aY
	K = aZ
	a0 = a1
	a2 = a3
	L = a4
	N = a5
	b4 = a6
	b5 = a7
	O = a8
	for {
		cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))))
		a9 = 2
		cI = *(*int32)(unsafe.Add(a, uint32(b+cH<<(uint(a9)%32))))
		b6 = int32(uint32(f)>>(uint(a9)%32)) & 1073741820
		cJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[9])))
		b7 = cI + (I ^ (a2 ^ K) + b4) + cJ
		b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))))
		b9 = 32
		ca = int32(int64(b7<<(uint(b8)%32))+int64(L)) + int32(uint32(b7)>>(uint(b9-b8)%32))
		cK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[11])))
		cL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))))
		cM = *(*int32)(unsafe.Add(a, uint32(b+cL<<(uint(a9)%32))))
		cb = cK + (cM + (N ^ (a0 | (J ^ -1)) + b5))
		cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))))
		cd = int32(int64(cb<<(uint(cc)%32))+int64(O)) + int32(uint32(cb)>>(uint(b9-cc)%32))
		ce = 10
		cf = base.I32_rotl(a2, ce)
		cg = base.I32_rotl(a0, ce)
		ch = f + 1
		if ch != 80 {
			aW = cf
			aX = ch
			aY = cg
			aZ = ca
			a1 = N
			a3 = K
			a4 = I
			a5 = cd
			a6 = L
			a7 = O
			a8 = J
			I = aW
			f = aX
			J = aY
			K = aZ
			a0 = a1
			a2 = a3
			L = a4
			N = a5
			b4 = a6
			b5 = a7
			O = a8
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cd + T + K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P + ca
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J + Q + L
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cg + R + I
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + S + cf
	base.MemoryFill(m, b, int32(0), int32(64))
	m.G0 = b - -64
	return
}
func Fn3058(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, al, b, am, an, o, l, p, ao, H, ap, q, aq, ar, as, I int32
	var at, r, au, av, s, J, aw, ax, t, ay, az, aA, aB, K, aC, aD int32
	var u, aE, aF, aG, aH, aI, aJ, L, aK, aL, v, aM, aN, aO, aP, aQ int32
	var N, aR, aS, aT, w, aU, aV, O, aW, aX, f, aY, aZ, a0, a1, a2 int32
	var P, a3, a4, a5, a6, a7, a8, a9, n, ba, bb, bc, Q, bd, be, R int32
	var bf, bg, x, bh, bi, bj, bk, bl, S, bm, bn, bo, d, bp, g, y int32
	var bq, z, br, bs, bt, bu, bv, T, bw, bx, by, h, bz, A, bA, bB int32
	var U, B, V, bC, bD, C, bE, bF, bG, bH, bI, W, bJ, bK, bL, i int32
	var j, bM, bN, bO, X, bP, bQ, D, bR, bS, bT, Y, bU, E, bV, bW int32
	var Z, F, aa, bX, bY, ab, bZ, ac, b0, b1, b2, ad, b3, ae, b4, b5 int32
	var af, ag, k, b6, ah, ai, aj, G, b7, ak, b8, b9, e, ca, cb, cc int32
	var cd, ce, cf int32
	var cg int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn3033(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if l != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	H = o
m:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	q = Fn3071(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if I == 10 {
		goto o
	}
	s = q
	J = I
p:
	switch J - 1 {
	case 0:
		goto q
	default:
	case 11:
		goto r
	}
b:
	ak = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ak
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b8)+51)) = uint8(b9)
	e = ak
d:
	return e
a:
	return 0
k:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
l:
	p = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if p != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = b
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = ao
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = b
	goto t
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+52))
	return as
u:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	return cf
v:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+52))
	return cd
w:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+52))
	return cb
g:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b6 == 0 {
		G = k&261632 + 512 | k&-261633
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 262144 <= uint32(k) {
		goto x
	}
	ai = 512
	if ah != 1 {
		goto y
	}
	aj = k&511 | ai
z:
	G = aj
h:
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = G
A:
	Fn3072(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	return 0
e:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+56))
	switch bM - 1 {
	case 0, 4:
		goto B
	default:
		goto b
	}
i:
	if V != 12 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bC != 61 {
		goto b
	}
	Fn3072(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	C = Fn3071(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if C == 0 {
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if bH != 10 {
		i = C
		j = B
		goto e
	}
	Fn3072(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	W = Fn3071(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if W != 0 {
		i = W
		j = B
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+52))
	return bL
c:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch bp - 12 {
	case 0:
		goto D
	default:
		goto b
	case 10:
		goto g
	}
E:
	Fn3072(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	n = Fn3071(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if n == 0 {
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if Q != 1 {
		goto G
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	R = Fn3116(m, n, w, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if R != 0 {
		e = R
		goto d
	}
	Fn3072(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	x = Fn3071(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if x == 0 {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if bk != 10 {
		d = x
		goto c
	}
	Fn3072(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	S = Fn3071(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if S != 0 {
		d = S
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	return bo
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	return a8
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	w = b + 8
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	O = Fn3116(m, s, w, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if O != 0 {
		e = O
		goto d
	}
	Fn3072(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = Fn3071(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if f == 0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	switch a1 - 10 {
	case 0:
		goto K
	default:
		d = f
		goto c
	case 2:
		goto L
	}
r:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aw != 124 {
		goto b
	}
	Fn3072(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	t = Fn3071(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if t == 0 {
		goto M
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if aB != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	K = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	u = Fn2986(m, aD, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u == 0 {
		e = K
		goto d
	}
	aF = 42
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+1)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	L = Fn3116(m, t, b+8, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if L != 0 {
		e = L
		goto d
	}
	Fn3072(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	v = Fn3071(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if v == 0 {
		goto N
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if aP != 10 {
		d = v
		goto c
	}
	Fn3072(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	N = Fn3071(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if N != 0 {
		d = N
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	return aT
o:
	Fn3072(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	r = Fn3071(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if r == 0 {
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+56))
	s = r
	J = av
	goto p
M:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+52))
	return aA
N:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	return aO
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	return a0
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a6 == 124 {
		goto E
	}
	d = f
	goto c
K:
	Fn3072(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	P = Fn3071(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if P != 0 {
		d = P
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	return a5
F:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	return bc
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	U = n
	B = b + 24
	V = Q
	goto i
H:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+52))
	return bj
D:
	g = b + 24
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch y - 36 {
	case 0:
		goto O
	case 1, 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24:
		goto b
	case 6:
		goto P
	case 25:
		goto Q
	default:
	}
	switch y - 124 {
	case 0:
		goto R
	case 1:
		goto b
	case 2:
		h = 1
		goto f
	default:
	}
	if y != 94 {
		goto b
	}
	h = 3
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	Fn3072(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	A = Fn3071(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if A == 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(A)+56))
	U = A
	B = g
	V = bB
	goto i
R:
	h = 2
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	Fn3072(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	z = Fn3071(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if z == 0 {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bu != 10 {
		i = z
		j = g
		goto e
	}
	Fn3072(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	T = Fn3071(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if T != 0 {
		i = T
		j = g
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	return by
P:
	h = 5
	goto f
O:
	h = 4
	goto f
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	return bt
C:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+52))
	return bG
B:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	X = Fn3116(m, i, j+8, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if X != 0 {
		e = X
		goto d
	}
	Fn3072(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	D = Fn3071(m, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if D == 0 {
		goto T
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)+56))
	if Y == 10 {
		goto U
	}
	Z = D
	F = Y
V:
	if F == 22 {
		goto g
	}
	aa = 1
	if F != aa {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	switch bY - 105 {
	case 0:
		ab = aa
		goto j
	default:
		goto b
	case 10:
		goto W
	}
T:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+52))
	return bT
U:
	Fn3072(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	E = Fn3071(m, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if E == 0 {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)+56))
	Z = E
	F = bW
	goto V
j:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	Fn3072(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ac = Fn3071(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if ac == 0 {
		goto X
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if ad == 10 {
		goto Y
	}
	af = ad
Z:
	if af != 22 {
		goto b
	}
	goto g
W:
	ab = 2
	goto j
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	return b2
Y:
	Fn3072(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ae = Fn3071(m, l0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if ae == 0 {
		goto u
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	af = b5
	goto Z
x:
	if ah != 1 {
		goto A
	}
	G = k&-261633 | 512
	goto h
y:
	aj = ai
	goto z
}
func Fn4577(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, aX, h, aY, i, ai, J, c, j, aZ, aj, a0, K, L, ak, al int32
	var am, k, an, l, ao, a1, N, ap, aq, a2, a3, ar, as, a4, a5, a6 int32
	var at, au, a7, a8, b, av, a9, ba, bb, O, aw, bc, bd, ax, be, ay int32
	var az, bf, P, bg, aA, aB, aC, aD, bh, aE, Q, bi, R, bj, S, aF int32
	var bk, bl, bm, T, bn, bo, U, bp, V, aG, n, bq, br, bs, W, bt int32
	var X, aH, o, bu, bv, bw, p, bx, by, Y, aI, q, bz, bA, bB, r int32
	var bC, bD, Z, aJ, s, bE, bF, bG, t, bH, bI, aa, aK, u, bJ, bK int32
	var bL, v, bM, bN, ab, aL, w, bO, bP, bQ, x, bR, bS, ac, aM, y int32
	var bT, bU, bV, z, bW, bX, ad, aN, A, bY, bZ, b0, B, b1, b2, ae int32
	var aO, C, b3, b4, b5, D, b6, b7, af, aP, E, b8, b9, ca, F, cb int32
	var cc, ag, aQ, G, cd, ce, cf, H, cg, ch, ci, cj, I, ck, cl, aR int32
	var cm, aS, cn, co, cp, cq, e, cr, cs, aT, ct, cu, aU, cv, cw, cx int32
	var cy, cz, aV, d, f, g, cA, aW, cB, cC int32
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(ah) {
		goto w
	}
	if ah == 0 {
		goto d
	}
	i = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 8 {
		goto x
	}
	ar = ai
y:
	if ar&255 == 1 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[14]))
	if as == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	Fn9530(m, 4, 1, a5+16, 0, i)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return
w:
	Fn9529(m, 0, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	h = 0
	Fn9530(m, 1, h, h, h, h)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		return
	}
a:
	return
b:
	if d != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cC
	return
B:
	if b == 0 {
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aV = cz
D:
	d = aV
	goto b
E:
	ci = Fn11261(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ci
	I = Fn27164(m, b, 8615747)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if I == 0 {
		goto F
	}
	cl = *(*int32)(unsafe.Add(a, uint32(I)+28))
	aR = cl
G:
	if aR != 2 {
		goto H
	}
	aS = 0
	cn = Fn27188(m, I, aS, aS)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn9582(m, l1, 8615752, 12, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
I:
	Fn27143(m, I)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	e = Fn27164(m, b, 8476131)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if e == 0 {
		goto J
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aT = cs
K:
	if aT != 2 {
		goto L
	}
	aU = 0
	cv = Fn27188(m, e, aU, aU)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn9582(m, l1, 8476136, 3, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn27143(m, e)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	return
M:
	bk = Fn11261(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	Fn9582(m, l1, 8469652, 6, 25547200)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	T = 0
	if b == T {
		U = T
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bn == 1 {
		U = T
		goto e
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+466)))
	U = bo
e:
	Fn9577(m, l1, 8705466, 8, U)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	V = 0
	if b == V {
		W = V
		goto f
	}
	aG = b + 580
N:
	n = *(*int32)(unsafe.Add(a, uint32(aG)))
	if n == 0 {
		W = V
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = Fn28015(m, bq, 8669135)
	a = m.M
	if br != 0 {
		aG = n
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = bs
f:
	Fn9582(m, l1, 8596929, 6, W)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	X = 0
	if b == X {
		p = X
		goto g
	}
	aH = b + 580
O:
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	if o == 0 {
		p = X
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bv = Fn28015(m, bu, 8762601)
	a = m.M
	if bv != 0 {
		aH = o
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = bw
g:
	if p != 0 {
		goto P
	}
	Fn9578(m, l1, 8762601, 15)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
Q:
	Y = 0
	if b == Y {
		r = Y
		goto h
	}
	aI = b + 580
R:
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	if q == 0 {
		r = Y
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bA = Fn28015(m, bz, 8762528)
	a = m.M
	if bA != 0 {
		aI = q
		goto R
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = bB
h:
	if r != 0 {
		goto S
	}
	Fn9578(m, l1, 8762528, 15)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
T:
	Z = 0
	if b == Z {
		t = Z
		goto i
	}
	aJ = b + 580
U:
	s = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if s == 0 {
		t = Z
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bF = Fn28015(m, bE, 8602543)
	a = m.M
	if bF != 0 {
		aJ = s
		goto U
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = bG
i:
	if t != 0 {
		goto V
	}
	Fn9578(m, l1, 8602543, 12)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
W:
	aa = 0
	if b == aa {
		v = aa
		goto j
	}
	aK = b + 580
X:
	u = *(*int32)(unsafe.Add(a, uint32(aK)))
	if u == 0 {
		v = aa
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = Fn28015(m, bJ, 8656381)
	a = m.M
	if bK != 0 {
		aK = u
		goto X
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = bL
j:
	if v != 0 {
		goto Y
	}
	Fn9578(m, l1, 8656381, 21)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
Z:
	ab = 0
	if b == ab {
		x = ab
		goto k
	}
	aL = b + 580
aa:
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	if w == 0 {
		x = ab
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bP = Fn28015(m, bO, 8829776)
	a = m.M
	if bP != 0 {
		aL = w
		goto aa
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = bQ
k:
	if x != 0 {
		goto ab
	}
	Fn9578(m, l1, 8829776, 9)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
ac:
	ac = 0
	if b == ac {
		z = ac
		goto l
	}
	aM = b + 580
ad:
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	if y == 0 {
		z = ac
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bU = Fn28015(m, bT, 8829762)
	a = m.M
	if bU != 0 {
		aM = y
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = bV
l:
	if z != 0 {
		goto ae
	}
	Fn9578(m, l1, 8829762, 13)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
af:
	ad = 0
	if b == ad {
		B = ad
		goto m
	}
	aN = b + 580
ag:
	A = *(*int32)(unsafe.Add(a, uint32(aN)))
	if A == 0 {
		B = ad
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bZ = Fn28015(m, bY, 8818559)
	a = m.M
	if bZ != 0 {
		aN = A
		goto ag
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = b0
m:
	if B != 0 {
		goto ah
	}
	Fn9578(m, l1, 8818559, 8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
ai:
	ae = 0
	if b == ae {
		D = ae
		goto n
	}
	aO = b + 580
aj:
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	if C == 0 {
		D = ae
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b4 = Fn28015(m, b3, 8546381)
	a = m.M
	if b4 != 0 {
		aO = C
		goto aj
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = b5
n:
	if D != 0 {
		goto ak
	}
	Fn9578(m, l1, 8546381, 17)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
al:
	af = 0
	if b == af {
		F = af
		goto o
	}
	aP = b + 580
am:
	E = *(*int32)(unsafe.Add(a, uint32(aP)))
	if E == 0 {
		F = af
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b9 = Fn28015(m, b8, 8536049)
	a = m.M
	if b9 != 0 {
		aP = E
		goto am
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = ca
o:
	if F != 0 {
		goto an
	}
	Fn9578(m, l1, 8536049, 27)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
ao:
	ag = 0
	if b == ag {
		H = ag
		goto p
	}
	aQ = b + 580
ap:
	G = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if G == 0 {
		H = ag
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ce = Fn28015(m, cd, 8825183)
	a = m.M
	if ce != 0 {
		aQ = G
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = cf
p:
	if H != 0 {
		goto aq
	}
	Fn9578(m, l1, 8825183, 16)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	return
ar:
	if b != 0 {
		goto as
	}
	aF = 0
at:
	d = aF
	goto b
au:
	if b != 0 {
		goto av
	}
	aC = 0
aw:
	d = aC
	goto b
ax:
	if b != 0 {
		goto ay
	}
	aB = 0
az:
	d = aB
	goto b
aA:
	if b == 0 {
		goto aB
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ay = be
aC:
	d = ay
	goto b
aD:
	if b == 0 {
		goto aE
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if ba == 0 {
		goto aF
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+724))
	O = bb
q:
	aw = Fn4572(m, O)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	bd = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bd&64 != 0 {
		goto aG
	}
	ax = 262
aH:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	return
aI:
	av = 0
	Fn11878(m, av, 8479709, av)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return
r:
	switch l2 - 2 {
	case 0:
		goto aD
	case 1:
		goto aA
	case 2:
		goto ax
	case 3:
		goto au
	case 4:
		goto ar
	case 5:
		goto M
	case 6:
		goto E
	default:
		goto B
	}
d:
	at = *(*int32)(unsafe.Add(a, _consts[16]))
	au = 0
	Fn8929(m, au, 8192, 8911708, au)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if at == 0 {
		goto aI
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(at-16)))
	b = a8
	goto r
x:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, _consts[14]))
	if c == 0 {
		N = J
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if j == c {
		N = J
		goto s
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aZ&1 != 0 {
		goto aJ
	}
	am = j
aK:
	k = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(k == c)
	if k == c {
		l = an
		goto c
	}
	if k != 0 {
		am = k
		goto aK
	}
	l = an
c:
	ao = l
aL:
	if ao == 0 {
		goto aM
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	N = a1
s:
	ap = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if ap != 0 {
		b = ap
		goto r
	}
	aq = 0
	Fn11878(m, aq, 8916859, aq)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return
aM:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	ar = a3
	goto y
aJ:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if aj == 0 {
		goto aN
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+288))
	K = a0
	L = aj - 1
aO:
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	al = base.B2i32(ak == c)
	if ak == c {
		l = al
		goto c
	}
	if L != 0 {
		K = K + 4
		L = L - 1
		goto aO
	}
	l = al
	goto c
aN:
	ao = 0
	goto aL
z:
	Fn9530(m, 9, 1, 0, 19, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return
aE:
	O = 9328803
	goto q
aF:
	O = 9303208
	goto q
aG:
	ax = 6
	goto aH
aB:
	ay = 0
	goto aC
ay:
	az = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if az == 0 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+308))
	P = *(*int32)(unsafe.Add(a, uint32(az+bf*20)+12))
	if P == 0 {
		goto t
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bg != 0 {
		aA = P
		goto aP
	}
t:
	aA = 9193371
aP:
	aB = aA
	goto az
av:
	aC = 9357320
	goto aw
as:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aD == 0 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aE = aD + bh*20
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if Q != 0 {
		goto aQ
	}
aR:
	R = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if R == 0 {
		goto u
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bj != 0 {
		S = R
		goto v
	}
u:
	S = 9357320
v:
	aF = S
	goto at
aQ:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bi != 0 {
		S = Q
		goto v
	}
	goto aR
P:
	Fn9582(m, l1, 8762601, 15, p)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto Q
S:
	Fn9582(m, l1, 8762528, 15, r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto T
V:
	Fn9582(m, l1, 8602543, 12, t)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto W
Y:
	Fn9582(m, l1, 8656381, 21, v)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto Z
ab:
	Fn9582(m, l1, 8829776, 9, x)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto ac
ae:
	Fn9582(m, l1, 8829762, 13, z)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto af
ah:
	Fn9582(m, l1, 8818559, 8, B)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ai
ak:
	Fn9582(m, l1, 8546381, 17, D)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto al
an:
	Fn9582(m, l1, 8536049, 27, F)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ao
aq:
	Fn9582(m, l1, 8825183, 16, H)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	return
F:
	aR = 7
	goto G
H:
	Fn9578(m, l1, 8615752, 12)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto I
J:
	aT = 7
	goto K
L:
	Fn9578(m, l1, 8476136, 3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn27143(m, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	return
C:
	aV = 0
	goto D
A:
	f = Fn28022(m, d)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	aW = g + 16
	if f != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(f+aW))) = uint8(cB)
	return
aS:
	base.MemoryCopy(m, aW, d, f)
	goto aT
}
func Fn4683(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, at, c, l, au, n, av, o, e, aw, ax, p, ay, R, az, B int32
	var C, S, T, U, q, V, r, W, aA, D, aB, aC, aD, s, aE, X int32
	var aF, aG, Y, t, aH, aI, aJ, u, i, aK, aL, E, aM, aN, aO, aP int32
	var Z, aQ, F, aR, aS, aT, aU, aa, aV, d, aW, aX, aY, aZ, a0, a1 int32
	var a2, f, ab, a3, a4, a5, ac, a6, a7, a8, v, a9, G, ba, b, bb int32
	var bc, ad, bd, be, bf, bg, w, g, bh, bi, H, bj, ae, af, bk, bl int32
	var I, ag, J, bm, K, bn, bo, ah, bp, ai, aj, ak, al, bq, br, bs int32
	var bt, bu, bv, L, bw, N, bx, O, by, bz, bA, am, x, bB, an, ao int32
	var bC, y, bD, bE, ap, bF, bG, bH, P, bI, z, bJ, A, bK, h, j int32
	var bL, bM, aq, bN, k, bO, bP, bQ, ar, bR, as int32
	var bS, bT int64
	_, _, _ = bh, bn, by
	Q = 0
	at = m.G0
	c = at - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-6) <= 4294967291 {
		goto l
	}
	o = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw == 8 {
		goto m
	}
	D = e
n:
	if D == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9530(m, 3, 1, aC+16, 0, o)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
l:
	Fn9529(m, 2, 5)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	n = 0
	Fn9530(m, 1, n, n, n, n)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto b
	}
a:
	return
e:
	s = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE != 6 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if Y != 0 {
		t = Y
		goto j
	}
	u = 0
q:
	if l == 2 {
		d = Q
		goto c
	}
	i = l0 + 80
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aK != 7 {
		goto r
	}
	if uint32(l) < 4 {
		d = i
		goto c
	}
	E = l0 + 96
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aM == 4 {
		goto s
	}
	aO = Fn9553(m, E, c+12, 4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto k
	}
	Z = 0
	Fn9530(m, 9, 4, Z, Z, E)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
m:
	if e == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if p == e {
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ay&1 != 0 {
		goto t
	}
	U = p
u:
	q = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(q == e)
	if q == e {
		r = V
		goto f
	}
	if q != 0 {
		U = q
		goto u
	}
	r = V
f:
	W = r
v:
	if W != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	D = aA
	goto n
t:
	R = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if R == 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+288))
	B = az
	C = R - 1
x:
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	T = base.B2i32(S == e)
	if S == e {
		r = T
		goto f
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto x
	}
	r = T
	goto f
w:
	W = 0
	goto v
o:
	Fn9530(m, 9, 1, 0, 18, o)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
j:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aI = Fn28022(m, t+16)
	a = m.M
	if aH == aI {
		u = t
		goto q
	}
	Fn9530(m, 9, 2, 0, 16, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
p:
	X = Fn9547(m, s, 2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if X != 0 {
		t = X
		goto j
	}
	Fn9530(m, 9, 2, 0, 16, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
c:
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aW == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY&-7941 != 0 {
		goto z
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a0&3 == 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(a2-16)))
	if f == 0 {
		goto B
	}
	a4 = Fn4675(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto C
	}
D:
	a7 = Fn11261(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = 0
	ba = m.G0
	b = ba - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if d == G {
		goto E
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if bc == 0 {
		w = d
		g = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ad = 1
	if v&4352 != 0 {
		w = d
		g = ad
		goto g
	}
	bd = Fn11261(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	bf = Fn4672(m, f, u, d, b+16, v&14)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == -1 {
		z = -1
		goto h
	}
	w = b + 16
	g = ad
g:
	bh = Fn11745(m, b+8, 14, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 14
	ae = H + bj
	bS = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(ae)+22)) = bT
	af = -1
	bk = Fn4677(m, b+8, f, u)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		goto F
	}
	if g == 0 {
		h = af
		goto i
	}
	z = af
h:
	Fn11805(m, b+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	A = z
G:
	if v&2048 == 0 {
		h = A
		goto i
	}
	if A != 0 {
		h = A
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bK
	k = 0
d:
	m.G0 = b + 32
	if k == -1 {
		goto H
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if bP&8 == 0 {
		goto b
	}
	Fn11805(m, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bR&64 != 0 {
		goto I
	}
	as = 262
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	goto b
r:
	Fn9530(m, 9, 3, 0, 6, i)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	if l != 5 {
		d = i
		goto c
	}
	F = l0 + 112
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aR == 4 {
		goto K
	}
	aT = Fn9553(m, F, c+8, 5)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		d = i
		goto c
	}
	aa = 0
	Fn9530(m, 9, 5, aa, aa, F)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
s:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS
	d = i
	goto c
y:
	Fn9543(m, 2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
z:
	Fn9538(m, 4, 9096578, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
A:
	Fn9538(m, 5, 9090969, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
B:
	ab = 0
	Fn11878(m, ab, 8916859, ab)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
C:
	ac = 0
	Fn8929(m, ac, 8, 8654617, ac)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto D
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		k = h
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bL&64 != 0 {
		k = h
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = bM - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		k = h
		goto d
	}
	Fn9443(m, j)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	k = h
	goto d
E:
	w = 0
	g = G
	goto g
F:
	if g != 0 {
		goto L
	}
M:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == 0 {
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = bw + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(N) < uint32(bx) {
		am = L
		x = N
		goto O
	}
	O = N
P:
	by = Fn11745(m, b+8, O, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	am = bA
	x = O
O:
	bB = 59
	*(*uint8)(unsafe.Add(a, uint32(am+x+15))) = uint8(bB)
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(ao+x)+16)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = x
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = Fn27164(m, f, bC+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if y == 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ap = bE
R:
	if ap == 2 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	Fn8929(m, 0, 8, 9269906, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	P = -1
T:
	Fn27143(m, y)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if g != 0 {
		z = P
		goto h
	}
	A = P
	goto G
L:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = ag + 7
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(J) < uint32(bm) {
		ai = I
		aj = J
		ak = ag
		goto V
	}
	K = J
W:
	bn = Fn11745(m, b+8, K, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = ah
	aj = K
	ak = bp
V:
	al = ai + ak
	bq = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(al)+19)) = bq
	br = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = aj
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	bu = Fn4680(m, f, b+8, bt, 1, 9296553, 5, v)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		z = -1
		goto h
	}
	goto M
U:
	K = 7
	goto W
N:
	O = 1
	goto P
Q:
	ap = 7
	goto R
S:
	Fn4611(m, y, l1, a9)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	P = an
	goto T
H:
	Fn11805(m, l1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	as = 6
	goto J
}
func Fn5839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aE, aF, c, b, aG, aH, y, aI, e, z, A, j, B, aJ, aK, aL int32
	var C, aM, aN, D, aO, aP, aQ, aR, aS, E, o, F, aT, p, q, f int32
	var G, H, r, k, aU, I, J, K, L, N, g, O, aV, P, Q, R int32
	var S, aW, T, U, V, W, X, Y, aX, aY, Z, aa, ab, aZ, a0, a1 int32
	var a2, ac, ad, d, s, a3, a4, a5, a6, a7, a8, ae, a9, af, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, ag, bj, ah, bk, ai, bl, bm, l, bn int32
	var t, bo, aj, bp, bq, ak, u, al, br, v, w, h, am, an, x, n int32
	var bs, ao, ap, aq, ar, as, i, at, bt, au, av, aw, ax, bu, ay, az int32
	var aA, aB, aC, aD, bv int32
	var bw, bx int64
	_, _ = aO, aR
	aE = m.G0
	m.G0 = aE - 32
	aF = m.G0
	if aF < 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = c - 83312
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+120)))
	if aH != 1 {
		goto o
	}
	e = c - 17756
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 0 {
		goto p
	}
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+172)))
	a1 = Fn11261(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a1
	ac = b + 81952
	ad = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if ad != 0 {
		goto r
	}
s:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if bj == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bk - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))))
	if bn != 10 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if aj&65280 != 0 {
		goto u
	}
v:
	Fn11805(m, ac)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
c:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak != 0 {
		goto w
	}
x:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(c-17752))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c-17760)))
	h = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if h == v {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)+8))
	an = 1
	x = am<<(uint(an)%32)&8 ^ 24
	n = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h&an != 0 {
		goto y
	}
	ar = n
	as = h
z:
	if h == 1 {
		goto d
	}
	i = ar
	at = as
A:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if bt == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if au == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(av)+120)) = uint16(aw)
	*(*uint8)(unsafe.Add(a, uint32(av)+69)) = uint8(aw)
e:
	ax = 0 - am<<1&8 + i
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ax+32))))
	if bu == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	if ay == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(az)+120)) = uint16(aA)
	*(*uint8)(unsafe.Add(a, uint32(az)+69)) = uint8(aA)
f:
	aB = at - 2
	if aB != 0 {
		i = i + x + x
		at = aB
		goto A
	}
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(aC)+120)) = uint16(aD)
	*(*uint8)(unsafe.Add(a, uint32(aC)+69)) = uint8(aD)
g:
	bv = m.G0
	m.G0 = bv + 32
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	y = 0
	Fn8929(m, y, 2, 8855133, y)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto g
	}
a:
	return
p:
	A = c - 83296
	j = z
B:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(A+B<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+120)))
	if aL == 1 {
		goto C
	}
D:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ab != 0 {
		j = ab
		goto B
	}
	goto q
C:
	C = base.I32_extend16_s(B)
	aM = Fn5914(m, b, C, 9352158, 14, 42)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if 0 < bw {
		goto E
	}
	D = -1
F:
	*(*uint8)(unsafe.Add(a, uint32(C+b)+uint32(_consts[25]))) = uint8(D)
	if aM < 0 {
		goto G
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(A+aX<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(aY)))
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(Z)+120)) = uint16(aa)
	*(*uint8)(unsafe.Add(a, uint32(Z)+69)) = uint8(aa)
	goto D
E:
	D = 1
	goto F
G:
	aO = Fn5930(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[26]))
	aR = Fn9987(m, aQ, 8598515, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E != 0 {
		goto H
	}
I:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(c-17752))) = p
	q = *(*int32)(unsafe.Add(a, uint32(c-17760)))
	f = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if f == p {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	H = 1
	r = G<<(uint(H)%32)&8 ^ 24
	k = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if f&H != 0 {
		goto J
	}
	L = k
	N = f
K:
	if f == 1 {
		goto h
	}
	g = L
	O = N
L:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if aV == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+120)) = uint16(R)
	*(*uint8)(unsafe.Add(a, uint32(Q)+69)) = uint8(R)
i:
	S = 0 - G<<1&8 + g
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(S+32))))
	if aW == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(S+24)))
	if T == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(U)+120)) = uint16(V)
	*(*uint8)(unsafe.Add(a, uint32(U)+69)) = uint8(V)
j:
	W = O - 2
	if W != 0 {
		g = g + r + r
		O = W
		goto L
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(X)+120)) = uint16(Y)
	*(*uint8)(unsafe.Add(a, uint32(X)+69)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
H:
	o = E
M:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn9443(m, o)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if F != 0 {
		o = F
		goto M
	}
	goto I
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aU == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(J)+120)) = uint16(K)
	*(*uint8)(unsafe.Add(a, uint32(J)+69)) = uint8(K)
k:
	L = k + r
	N = f - 1
	goto K
r:
	d = ad
N:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(b+65564+s))))
	if 0 <= a3 {
		goto O
	}
	Fn9593(m, ac, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
P:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != 0 {
		d = ag
		goto N
	}
	goto s
O:
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uint16(s)
	a4 = *(*int32)(unsafe.Add(a, uint32(b+16+s<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a5
	a6 = Fn5917(m, b, b+83024)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 0 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*uint8)(unsafe.Add(a, uint32(bc)+172)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[bf].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, b, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(bh)+172)) = uint8(a0)
	goto P
Q:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))))
	if a8 == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	Fn11804(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
t:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto c
u:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bp + 1
	goto v
w:
	u = ak
R:
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn9443(m, u)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if al != 0 {
		u = al
		goto R
	}
	goto x
y:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bs == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if ao == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(ap)+120)) = uint16(aq)
	*(*uint8)(unsafe.Add(a, uint32(ap)+69)) = uint8(aq)
m:
	ar = n + x
	as = h - 1
	goto z
}
func Fn5929(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, aB, b, x, S, aC, T, aD, s, t, U, aE, g, aF, aG, u int32
	var aH, h, aI, aJ, aK, aL, aM, l, aN, aO, aP, e, aQ, aR, aS, n int32
	var y, V, aT, W, aU, z, aV, X, A, aW, Y, aX, B, o, Z, aa int32
	var ab, aY, aZ, ac, a0, d, a1, p, q, C, a2, ad, D, a3, E, a4 int32
	var a5, a6, a7, a8, a9, ba, F, bb, G, bc, ae, H, bd, af, be, bf int32
	var bg, i, bh, v, bi, r, I, bj, ag, J, bk, K, bl, bm, bn, bo int32
	var L, ah, bp, ai, bq, br, bs, aj, ak, bt, bu, c, N, j, w, al int32
	var O, am, an, ao, f, ap, aq, bv, ar, bw, bx, by, as, bz, bA, k int32
	var at, bB, bC, bD, bE, au int32
	var bF, bG, bH, P, bI, bJ, bK, av, aw, ax, bL, ay, bM, Q, az, aA int64
	var bN int64
	var bO, bP, bQ, bR float64
	_, _, _, _, _ = a9, bt, bw, bz, bD
	R = 0
	aB = m.G0
	b = aB - 1072
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if S == R {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	T = l0 + 16
	aD = *(*int32)(unsafe.Add(a, uint32(x)+16))
	s = R
	t = aD
	U = S
j:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aE == 0 {
		k = s
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if g == 0 {
		k = s
		goto c
	}
	aF = Fn5550(m, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		k = s
		goto c
	}
	u = 0
	aH = m.G0
	h = aH - 16
	m.G0 = h
	aI = Fn5451(m, g, 9352004, 28)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		e = u
		goto d
	}
	aK = Fn5456(m, g, h+12, h+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		e = u
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	l = Fn5912(m, g, aM, 0, bF)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l == 0 {
		e = u
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if aO != 42 {
		goto f
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l)+24))
	if bG <= 0 {
		goto f
	}
	e = l
d:
	m.G0 = h + 16
	if e == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	Fn11323(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if 0 < bH {
		goto l
	}
m:
	ar = 0
	bw = Fn5452(m, g, ar, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn5910(m, e, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	au = ar
n:
	m.G0 = b + 1072
	return au
e:
	bC = *(*int32)(unsafe.Add(a, _consts[26]))
	bD = Fn9987(m, bC, 8934582, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	au = -1
	goto n
o:
	if k == 0 {
		goto e
	}
	Fn5910(m, k, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
c:
	at = U - 1
	if at != 0 {
		s = k
		t = t + (aC<<1&8 ^ 24)
		U = at
		goto j
	}
	goto o
a:
	return 0
f:
	Fn5910(m, l, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = u
	goto d
g:
	bz = Fn5452(m, g, 0, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	k = as
	goto c
k:
	as = 0
	goto g
b:
	base.MemoryFill(m, T, int32(0), int32(65536))
	as = e
	goto g
l:
	P = 0
p:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	n = *(*int32)(unsafe.Add(a, uint32(aS+base.I32_wrap_i64(P)<<2)))
	bI = *(*int64)(unsafe.Add(a, uint32(n)+24))
	if bI < 3 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+32))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if aT != 58 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if aU != 58 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if aV != 42 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(z)+24))
	if bJ < 2 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)+32))
	A = *(*int32)(unsafe.Add(a, uint32(X)))
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if aW != 36 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aX != 58 {
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(A)+8))
	B = *(*int32)(unsafe.Add(a, uint32(W)+4))
	o = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	ab = Fn9116(m, b+16, 1024, 8953744, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	ac = Fn11258(m, aZ, b+16, ab)
	a = m.M
	if ac != 0 {
		goto q
	}
	d = Fn9467(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	q = d + 8
	*(*uint8)(unsafe.Add(a, uint32(q)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*float64)(unsafe.Add(a, uint32(C)+24))
	bP = *(*float64)(unsafe.Add(a, uint32(C)+32))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+68)))
	ad = 0
	D = Fn5549(m, Z, base.I32_wrap_i64(bK), aa, bO, bP, a2, ad, ad)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	Fn5441(m, D, a5, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = d
	a9 = Fn11300(m, a8, b+16, ab, b+1056)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(n)+24))
	if av < 4 {
		c = d
		goto h
	}
	F = 12
	aw = 3
	ax = av
r:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+32))
	G = *(*int32)(unsafe.Add(a, uint32(bb+F)))
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if bc != 42 {
		goto b
	}
	bL = *(*int64)(unsafe.Add(a, uint32(G)+24))
	if bL < 2 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+32))
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd != 36 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	be = *(*int32)(unsafe.Add(a, uint32(af)))
	if be != 58 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if ay != 0 {
		goto s
	}
	Q = ax
t:
	az = aw + 1
	if az < Q {
		F = F + 4
		aw = az
		ax = Q
		goto r
	}
	c = d
h:
	N = base.I32_extend16_s(B)
	j = base.I32_extend16_s(o)
	if N < j {
		goto i
	}
	w = (B - o + 1) & 7
	if w != 0 {
		goto u
	}
	an = j
v:
	if uint32(N-j) < 7 {
		goto i
	}
	ao = j + w + (N ^ -1)
	f = l0 + an<<2
w:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = c
	*(*int32)(unsafe.Add(a, uint32(f+40))) = c
	*(*int32)(unsafe.Add(a, uint32(f+36))) = c
	ap = f + 32
	*(*int32)(unsafe.Add(a, uint32(ap))) = c
	*(*int32)(unsafe.Add(a, uint32(f+28))) = c
	*(*int32)(unsafe.Add(a, uint32(f+24))) = c
	*(*int32)(unsafe.Add(a, uint32(f+20))) = c
	*(*int32)(unsafe.Add(a, uint32(f+16))) = c
	aq = ao + 8
	if aq != 0 {
		ao = aq
		f = ap
		goto w
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+1054)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(b)+1052)) = uint16(o)
	Fn11522(m, c+8, b+1052)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aA = P + 1
	bN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if aA < bN {
		P = aA
		goto p
	}
	goto m
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	c = a0
	goto h
s:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(H)+16))
	i = Fn9467(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+36)) = uint16(bi)
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(o)
	r = i + 8
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*float64)(unsafe.Add(a, uint32(I)+24))
	bR = *(*float64)(unsafe.Add(a, uint32(I)+32))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+68)))
	ag = 0
	J = Fn5549(m, bg, base.I32_wrap_i64(ay), bf, bQ, bR, bj, ag, ag)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+20))
	Fn5441(m, J, bm, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if L == 0 {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L)+36))
	aj = L
	ak = bs
y:
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = i
	bt = Fn11310(m, aj, ak, b+1056)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(n)+24))
	Q = bM
	goto t
x:
	ah = Fn9467(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ah
	ai = 0
	Fn11260(m, ah, ai, 4524, ai)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aj = br
	ak = 1
	goto y
u:
	al = w
	O = T + j<<2
z:
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	am = al - 1
	if am != 0 {
		al = am
		O = O + 4
		goto z
	}
	an = j + w
	goto v
}
func Fn6014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, b, aW, d, Q, k, aX, l, aY, aZ, R, a0, S, T, U, V int32
	var a1, W, n, a2, o, a3, a4, X, a5, Y, Z, aa, ab, a6, ac, a7 int32
	var a8, c, a9, g, p, ad, q, ba, r, bb, bc, ae, bd, s, af, ag int32
	var ah, ai, h, be, bf, bg, bh, aj, bi, bj, ak, bk, al, bl, am, t int32
	var bm, u, bn, v, bo, bp, bq, w, an, br, bs, bt, ao, x, ap, y int32
	var bu, z, bv, bw, aq, bx, ar, as, at, au, by, bz, bA, bB, bC, bD int32
	var bE, A, av, B, bF, C, bG, bH, aw, bI, ax, e, ay, az, bJ, bK int32
	var D, E, F, i, bL, bM, bN, aA, bO, aB, aC, aD, G, bP, bQ, bR int32
	var aE, bS, aF, aG, aH, bT, bU, f, H, bV, aI, I, aJ, J, bW, K int32
	var bX, bY, aK, bZ, aL, aM, aN, aO, b0, b1, b2, b3, L, b4, j, aP int32
	var N, aQ, O, b5, P, b6, b7, aR, b8, aS, aT, aU, b9, ca int32
	var cb, cc, cd, ce int64
	_, _, _, _, _, _, _, _, _, _, _ = aY, a3, bb, bf, bo, bv, bG, bM, bQ, bX, b6
	aV = m.G0
	b = aV - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	Fn11749(m, l0, 9295099, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l4 == 0 {
		goto h
	}
	if d == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = W + 11
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(a2) {
		Y = d
		Z = n
		aa = W
		goto j
	}
	o = n
k:
	a3 = Fn11745(m, l0, o, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = o
	aa = a5
j:
	ab = Y + aa
	a6 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(ab)+23)) = a6
	cc = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = cc
	ac = Z
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ac
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8&33554431 == 0 {
		goto c
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cd
	c = Fn9856(m, b+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto m
	}
	r = g
n:
	bb = Fn11745(m, l0, r, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	s = r
	af = ae
	ag = bd
o:
	if g != 0 {
		goto p
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = s
	h = s + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(be) <= uint32(h) {
		goto r
	}
	aj = ai
s:
	bi = 32
	*(*uint8)(unsafe.Add(a, uint32(h+aj+15))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = h
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ak&64 != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	al = bk - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto c
	}
	if ak&128 != 0 {
		goto t
	}
	Fn9443(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
c:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am&100663296 != 0 {
		goto u
	}
	ao = am
v:
	if ao&134217728 != 0 {
		goto w
	}
x:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	Fn11749(m, l0, 9033917, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if l4 != 0 {
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	if bD&8 != 0 {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bE == 1 {
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	f = bU
z:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if base.B2i32(2 <= uint32(H-63))&base.B2i32(H != 164) == 0 {
		goto A
	}
B:
	f = f + 28
	goto z
a:
	return
h:
	if d == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Q + 11
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(aX) {
		S = d
		T = k
		U = Q
		goto D
	}
	l = k
E:
	aY = Fn11745(m, l0, l, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = R
	T = l
	U = a0
D:
	V = S + U
	a1 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(V)+23)) = a1
	cb = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = cb
	ac = T
	goto l
C:
	l = 11
	goto E
i:
	o = 11
	goto k
m:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = ad + g
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(ba) {
		s = q
		af = p
		ag = ad
		goto o
	}
	r = q
	goto n
p:
	ah = 16
	base.MemoryCopy(m, af+ag+ah, c+ah, g)
	goto q
r:
	bf = Fn11745(m, l0, h, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = bh
	goto s
t:
	Fn28045(m, c)
	a = m.M
	goto c
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bm + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(bn) {
		w = u
		an = t
		goto G
	}
	v = u
H:
	bo = Fn11745(m, l0, v, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = v
	an = bq
G:
	br = 38
	*(*uint8)(unsafe.Add(a, uint32(w+an+15))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = w
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = bt
	goto v
F:
	v = 1
	goto H
w:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ap + 3
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(bu) {
		ar = x
		as = y
		at = ap
		goto J
	}
	z = y
K:
	bv = Fn11745(m, l0, z, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = aq
	as = z
	at = bx
J:
	au = ar + at
	by = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(au)+18)) = uint8(by)
	bz = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(au)+16)) = uint16(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = as
	goto x
I:
	z = 3
	goto K
e:
	b9 = 23840
	*(*uint16)(unsafe.Add(a, uint32(aS+aU)+16)) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = aT
	m.G0 = b + 32
	return
f:
	b6 = Fn11745(m, l0, P, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = b8
	aT = P
	aU = aR
	goto e
g:
	O = N + 2
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(b5) {
		aS = N
		aT = O
		aU = aQ
		goto e
	}
	P = O
	goto f
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = j
	N = j
	aQ = aP
	goto g
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = b4
	aQ = L
	goto g
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = av + 3
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(bF) {
		ax = A
		e = B
		ay = av
		goto N
	}
	C = B
O:
	bG = Fn11745(m, l0, C, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	e = C
	ay = bI
N:
	az = ax + ay
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	*(*uint8)(unsafe.Add(a, uint32(az)+18)) = uint8(bJ)
	bK = int32(*(*uint16)(unsafe.Add(a, _consts[39])))
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(bK)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if E != 0 {
		goto P
	}
	G = e + 9
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bP) <= uint32(G) {
		goto Q
	}
	aF = D
	aG = e
R:
	aH = aG + aF
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(aH)+24)) = uint8(bT)
	ce = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = ce
	j = G
	goto d
M:
	C = 3
	goto O
P:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = F + e
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bL) <= uint32(i) {
		goto S
	}
	aB = e
	aC = D
T:
	if F == 0 {
		j = i
		goto d
	}
	aD = 16
	base.MemoryCopy(m, aB+aC+aD, E+aD, F)
	j = i
	goto d
S:
	bM = Fn11745(m, l0, i, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = bO
	aC = aA
	goto T
Q:
	bQ = Fn11745(m, l0, G, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = aE
	aG = bS
	goto R
U:
	if H != 64 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = aJ + 3
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(bW) {
		aL = I
		aM = J
		aN = aJ
		goto W
	}
	K = J
X:
	bX = Fn11745(m, l0, K, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = aK
	aM = K
	aN = bZ
W:
	aO = aL + aN
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	*(*uint8)(unsafe.Add(a, uint32(aO)+18)) = uint8(b0)
	b1 = int32(*(*uint16)(unsafe.Add(a, _consts[39])))
	*(*uint16)(unsafe.Add(a, uint32(aO)+16)) = uint16(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aM
	Fn6051(m, l0, aI)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
A:
	bV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bV == l3+1 {
		goto U
	}
	goto B
V:
	K = 3
	goto X
L:
	P = 2
	goto f
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, c, x, aq, ar, as, at, au, J, y, av, K, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, i, j, L, aF, aG, aH, aI, aJ, aK, d int32
	var g, aL, N, aM, z, A, O, P, Q, n, R, o, S, T, e, aN int32
	var aO, U, aP, B, C, V, W, X, p, Y, q, Z, aQ, aR, aS, aT int32
	var aa, aU, aV, aW, aX, aY, aZ, ab, D, a0, a1, a2, ac, a3, r, a4 int32
	var a5, a6, E, a7, a8, s, a9, ba, bb, ad, bc, ae, F, bd, G, be int32
	var bf, bg, bh, af, bi, bj, bk, f, h, bl, ag, bm, H, I, ah, ai int32
	var aj, t, ak, u, al, v, k, am, bn, bo, bp, bq, br, bs, bt, bu int32
	var an, ao, bv, l, w, bw, bx, by, bz int32
	var bA, bB int64
	_, _ = at, aS
	ap = m.G0
	b = ap - 192
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = c - 48
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if aq != -1 {
		goto l
	}
	J = c - 120
	switch l3 - 1 {
	case 0:
		goto m
	case 1, 2:
		goto n
	case 3:
		goto o
	default:
	case 7, 8:
		goto p
	case 9, 10:
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 188
	bg = Fn9565(m, bf, 9069318, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != -1 {
		goto c
	}
b:
	m.G0 = b + 192
	return
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	as = *(*int32)(unsafe.Add(a, _consts[42]))
	at = Fn10008(m, as, 0, 8872639, b+112)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto b
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c-104))) = l
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c-100))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l)+256))
	by = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, l, w, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-96))) = by
	goto b
i:
	br = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = Fn6947(m, b+128, f, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == -1 {
		goto b
	}
	an = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bv = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(J))) = ao
	*(*int32)(unsafe.Add(a, uint32(x))) = 4
	*(*int32)(unsafe.Add(a, uint32(c-112))) = 776
	l = bv
	w = an
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(x))) = l3
	k = *(*int32)(unsafe.Add(a, uint32(b)+188))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bn + 1
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c-112))) = 776
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if l3 == 4 {
		l = v
		w = k
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	l = bq
	w = k
	goto e
j:
	h = *(*int32)(unsafe.Add(a, _consts[43]))
	if f == h {
		goto i
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bl&1 != 0 {
		goto r
	}
	aj = f
s:
	t = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(t == h)
	if t == h {
		u = ak
		goto f
	}
	if t != 0 {
		aj = t
		goto s
	}
	u = ak
f:
	al = u
t:
	if al != 0 {
		goto i
	}
	v = f
	goto d
c:
	v = 0
	goto d
u:
	af = c - 40
	bi = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bi | i&65535
	bj = Fn11261(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-8))) = 775
	*(*int32)(unsafe.Add(a, uint32(c-16))) = bj
	goto c
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = c - 40
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 188
	a9 = Fn9565(m, a8, 9100758, b+96)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if bb == 25639048 {
		goto v
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(c-28)))
	if F != 0 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if G == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	goto c
p:
	aa = c - 40
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+84))) = c - 36
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 180
	aV = Fn9565(m, aU, 8711428, b - -64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if 5 <= uint32(aX) {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[44]))
	ab = b + 128
	if ab != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[45])) = aZ
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	D = c - 32
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a1 = Fn647(m, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	bB = *(*int64)(unsafe.Add(a, uint32(b+128)))
	*(*int64)(unsafe.Add(a, _consts[45])) = base.I64_rotl(bB, int64(32))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if ac == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c-24))) = a3
	r = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if a4&64 == 0 {
		goto C
	}
	E = ac
D:
	*(*int32)(unsafe.Add(a, uint32(c-28))) = r
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = a7 + 1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 184
	aH = Fn9565(m, aG, 9291180, b+48)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == -1 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	g = *(*int32)(unsafe.Add(a, _consts[47]))
	if d == g {
		v = d
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aL&1 != 0 {
		goto E
	}
	Q = d
F:
	n = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(n == g)
	if n == g {
		o = R
		goto g
	}
	if n != 0 {
		Q = n
		goto F
	}
	o = R
g:
	S = o
G:
	if S != 0 {
		v = d
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T == 0 {
		goto H
	}
	e = Fn10044(m, T)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	if d != e {
		goto I
	}
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+256))
	if aQ != 0 {
		f = e
		goto j
	}
k:
	aR = *(*int32)(unsafe.Add(a, _consts[48]))
	aS = Fn9987(m, aR, 8838692, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 128
	aD = Fn9565(m, aC, 8702598, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	j = 1
	L = 2
	if uint32(int32(uint32(i)>>(uint(j)%32))&j+i&j+int32(uint32(i)>>(uint(L)%32))&j+int32(uint32(i)>>3)&j) < uint32(L) {
		goto u
	}
	Fn9538(m, 2, 9060784, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
m:
	y = c - 40
	*(*int64)(unsafe.Add(a, uint32(y))) = -4294967296
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = c - 36
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 188
	aw = Fn9565(m, av, 8709978, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == -1 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay < 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if -2 < aA {
		goto c
	}
	Fn9538(m, 3, 9207023, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
K:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
E:
	N = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if N == 0 {
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+288))
	z = aM
	A = N - 1
M:
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	P = base.B2i32(O == g)
	if O == g {
		o = P
		goto g
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto M
	}
	o = P
	goto g
L:
	S = 0
	goto G
H:
	f = d
	goto j
I:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aO&1 != 0 {
		goto N
	}
	X = d
O:
	p = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(p == e)
	if p == e {
		q = Y
		goto h
	}
	if p != 0 {
		X = p
		goto O
	}
	q = Y
h:
	Z = q
P:
	if Z == 0 {
		goto k
	}
	goto J
N:
	U = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if U == 0 {
		goto Q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+288))
	B = aP
	C = U - 1
R:
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	W = base.B2i32(V == e)
	if V == e {
		q = W
		goto h
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto R
	}
	q = W
	goto h
Q:
	Z = 0
	goto P
z:
	Fn9538(m, 3, 9118373, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
A:
	bA = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(ab))) = base.I64_rotl(bA, int64(32))
	goto B
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	E = a6
	goto D
v:
	ad = Fn9474(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, ad, ae, int32(156))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	goto w
x:
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
	goto y
r:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if ag == 0 {
		goto S
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+288))
	H = bm
	I = ag - 1
T:
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = base.B2i32(ah == h)
	if ah == h {
		u = ai
		goto f
	}
	if I != 0 {
		H = H + 4
		I = I - 1
		goto T
	}
	u = ai
	goto f
S:
	al = 0
	goto t
}
func Fn7646(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, aO, b, E, aP, q, aQ, X, r, Y, F, k, s, aR, Z, aS int32
	var G, H, aa, ab, ac, t, ad, u, ae, aT, aU, af, ag, aV, aW, aX int32
	var g, I, ah, aY, ai, aj, aZ, a0, a1, J, K, a2, a3, a4, ak, al int32
	var am, an, L, ao, ap, N, aq, a5, a6, a7, v, O, ar, a8, P, as int32
	var w, at, a9, Q, au, ba, bb, x, av, e, f, bc, y, bd, aw, ax int32
	var be, ay, bf, bg, bh, bi, bj, bk, z, A, bl, h, i, az, bm, R int32
	var c, j, l, bn, aA, B, aB, aC, aD, bo, bp, bq, br, bs, S, aE int32
	var bt, T, bu, bv, bw, bx, by, n, bz, bA, U, aF, o, V, bB, bC int32
	var bD, bE, aG, C, aH, d, bF, bG, aI, bH, bI, bJ, bK, bL, bM, aJ int32
	var W, aK, p, aL, bN, bO, bP, bQ, bR, bS, aM, bT, bU, bV int32
	var bW, aN int64
	_, _, _ = bx, bD, bL
	D = 0
	aO = m.G0
	b = aO - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(E) {
		goto p
	}
	if E == 0 {
		goto q
	}
	r = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 8 {
		goto r
	}
	af = Y
s:
	if af&255 == 1 {
		g = 0
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[49]))
	if ag == 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Fn9530(m, 4, 1, aW+16, 0, r)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
p:
	Fn9529(m, 0, 2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	q = 0
	Fn9530(m, 1, q, q, q, q)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		goto b
	}
a:
	return
g:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(P-8))))
	if a9 == 1 {
		goto u
	}
v:
	R = as
	c = 0
	j = D
h:
	l = Fn9493(m, R, 16, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aA <= c {
		n = 0
		goto e
	}
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if at != 0 {
		goto w
	}
	aB = b + 24
x:
	if c != 0 {
		goto y
	}
	aC = aB
z:
	aD = aA - c
	if aD <= 0 {
		goto i
	}
	if l == 0 {
		goto i
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if bo&1 != 0 {
		goto A
	}
i:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 3
	S = -1
B:
	if 0 <= S {
		n = S
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if aE == 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	T = bt
D:
	if c != 0 {
		goto E
	}
F:
	Fn9443(m, l)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if j != 0 {
		goto G
	}
H:
	bw = *(*int32)(unsafe.Add(a, _consts[50]))
	bx = Fn9987(m, bw, 8924406, T)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
I:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < ar {
		P = K
		as = ar
		w = am
		at = al
		goto g
	}
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
j:
	ap = -1
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		v = ap
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq == 0 {
		v = ap
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	v = a6
k:
	if v <= 0 {
		goto J
	}
	O = v
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = an
	as = O
	w = L
	at = ao
	goto g
q:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = X
	L = X - 16
	ao = 1
	goto j
d:
	if E != 2 {
		goto L
	}
	I = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah != 4 {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = 0
	aj = aY
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	J = ai
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto O
	}
P:
	ak = 0
	al = base.B2i32(g == ak)
	am = K - 16
	if J == ak {
		goto I
	}
	an = K
	L = am
	ao = al
	goto j
r:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	k = *(*int32)(unsafe.Add(a, _consts[49]))
	if k == 0 {
		g = F
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if s == k {
		g = F
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if aR&1 != 0 {
		goto Q
	}
	ac = s
R:
	t = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = base.B2i32(t == k)
	if t == k {
		u = ad
		goto f
	}
	if t != 0 {
		ac = t
		goto R
	}
	u = ad
f:
	ae = u
S:
	if ae != 0 {
		goto T
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	af = aU
	goto s
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if Z == 0 {
		goto U
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)+288))
	G = aS
	H = Z - 1
V:
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = base.B2i32(aa == k)
	if aa == k {
		u = ab
		goto f
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto V
	}
	u = ab
	goto f
U:
	ae = 0
	goto S
T:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	g = aT
	goto d
t:
	Fn9530(m, 9, 1, 0, 19, r)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
L:
	J = 1
	goto l
W:
	aZ = Fn9553(m, I, b+44, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		J = 0
		goto l
	}
	Fn9530(m, 9, 2, 0, 1, I)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
M:
	if ah != 1 {
		goto W
	}
	ai = 1
	aj = 0
	goto N
O:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	if a2 != 1 {
		bW = *(*int64)(unsafe.Add(a, uint32(g-16)))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
		a4 = *(*int32)(unsafe.Add(a, uint32(g-8)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
		goto P
	}
	Fn9538(m, 1, 8778097, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
J:
	O = 64
	goto K
X:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	x = bb
	av = au
	e = 0
	f = D
Y:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if bc == 0 {
		h = e
		i = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(y-22))))
	if bd != 0 {
		h = e
		i = f
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y-20)))
	if aw == 0 {
		h = e
		i = f
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		h = e
		i = f
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(y-52)))
	if be&65 != 1 {
		h = e
		i = f
		goto c
	}
	ay = y - 56
	bf = *(*int32)(unsafe.Add(a, uint32(ay)))
	bg = m.T0[ax].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		h = e
		i = f
		goto c
	}
	if f == 0 {
		goto Z
	}
	z = f
aa:
	*(*int32)(unsafe.Add(a, uint32(z+e<<2))) = ay
	A = e + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A == bl {
		R = A
		c = A
		j = z
		goto h
	}
	h = A
	i = z
c:
	az = av - 1
	if az != 0 {
		x = x + (ba<<1&8 ^ 24)
		av = az
		e = h
		f = i
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = bm
	c = h
	j = i
	goto h
u:
	Q = *(*int32)(unsafe.Add(a, uint32(P-12)))
	au = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if au != 0 {
		goto X
	}
	goto v
Z:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bj = Fn9493(m, bi, 4, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	z = bj
	goto aa
e:
	bz = Fn11264(m, c+n)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz
	if 0 < c {
		goto ab
	}
ac:
	if n != 0 {
		goto ad
	}
ae:
	if 0 < c {
		goto af
	}
	Fn9443(m, l)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
m:
	Fn9443(m, j)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
w:
	aB = 0
	goto x
y:
	aC = b + 8
	goto z
A:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+28))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32, int32) int32)(m, B, l, aD, aC)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	S = br
	goto B
C:
	T = 3
	goto D
E:
	if T == 7 {
		n = 0
		goto e
	}
	goto F
G:
	Fn9443(m, j)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto H
ab:
	U = j
	aF = c
ag:
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+35)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = V
	bB = *(*int32)(unsafe.Add(a, uint32(o)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = bB + V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o + 56
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = Fn11308(m, bC, b+8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aG = aF - 1
	if aG != 0 {
		U = U + 4
		aF = aG
		goto ag
	}
	goto ac
ad:
	C = l + 8
	aH = n
ah:
	d = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if d == 0 {
		goto n
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bF&32 != 0 {
		goto ai
	}
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+35)))
	if bH == 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 56
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = Fn11308(m, bK, b+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
n:
	aJ = aH - 1
	if aJ != 0 {
		C = C + 16
		aH = aJ
		goto ah
	}
	goto ae
ai:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+34)) = uint8(bG)
	goto aj
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bI | aI
	goto n
af:
	W = j
	aK = c
al:
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+35)) = uint8(aL)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bN&32 == aL {
		goto o
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+34)))
	if bO != 0 {
		goto o
	}
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+34)) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+44))
	Fn9134(m, bQ, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
o:
	aM = aK - 1
	if aM != 0 {
		W = W + 4
		aK = aM
		goto al
	}
	Fn9443(m, l)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn8574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var d, aW, b, aX, aY, aZ, a0, a1, a2, a3, Q, a4, r, s, l, R int32
	var ak, S, al, z, am, T, U, A, an, V, ao, B, ap, g, e, h int32
	var t, a5, C, D, W, X, aq, Y, ar, as, Z, u, v, w, n, o int32
	var p, E, F, at, au, aa, av, aw, ax, G, H, a6, a7, ab, ay, az int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, aA, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, aB, bq, c, br, bs, ac, bt, ad, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aC int32
	var bO, bP, bQ, bR, bS, aD, bT, bU, bV, bW, bX, I, bY, aE, bZ, b0 int32
	var aF, b1, aG, aH, ae, b2, i, b3, b4, aI, b5, J, b6, b7, b8, aJ int32
	var b9, aK, ca, x, cb, cc, j, q, cd, ce, aL, k, af, aM, K, ag int32
	var L, ah, cf, cg, aN, ch, ci, aO, aP, cj, ck, cl, aQ, ai, aj, aR int32
	var cm, cn, co, cp, aS, N, cq, cr, aT, cs, ct, cu, cv, aU, cw, cx int32
	var cy, cz, cA, y, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, O int32
	var cM, P, cN, cO, cP, cQ, cR, cS, cT, cU, aV, cV, cW, cX, cY, cZ int32
	var c0, f int32
	_, _, _, _, _, _, _ = a7, bo, bW, b7, cb, cP, cT
	d = 0
	aW = m.G0
	b = aW - 576
	m.G0 = b
	if l5 == d {
		f = d
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+68))
	m.T0[aY].(func(*base.Module, int32))(m, b+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, l1, b+12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 1 {
		f = d
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch Q - 3 {
	case 0:
		f = d
		goto b
	case 1:
		goto n
	default:
	}
	switch Q - 254 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	cT = Fn11852(m, b+8, 0, 8734270, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(aV)+556))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	m.T0[cX].(func(*base.Module, int32, int32, int32, int32))(m, aV, 2054, 9210829, cV)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	f = d
b:
	m.G0 = b + 576
	return f
a:
	return 0
n:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if bh == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5 + 1
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l1, b+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = d
	goto b
o:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l8))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l9))) = bf
	f = 1
	goto b
p:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+565)))
	if a4 != 0 {
		goto s
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)+556))
	az = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if az != 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.T0[ba].(func(*base.Module, int32))(m, ab)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = 1
	goto b
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	s = r + 513
	l = b + 565
	R = 5
	if (s^l)&3 != 0 {
		goto v
	}
	if l&3 == 0 {
		goto w
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ak)
	if ak == 0 {
		goto x
	}
	S = r + 514
	al = 4
	z = b + 566
	if z&3 == 0 {
		g = S
		e = z
		h = al
		t = 1
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(am)
	if am == 0 {
		n = S
		o = z
		p = al
		goto c
	}
	T = r + 515
	U = 3
	A = b + 567
	if A&U == 0 {
		g = T
		e = A
		h = U
		t = 1
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(an)
	if an == 0 {
		n = T
		o = A
		p = U
		goto c
	}
	V = r + 516
	ao = 2
	B = b + 568
	if B&3 == 0 {
		g = V
		e = B
		h = ao
		t = 1
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ap)
	if ap == 0 {
		n = V
		o = B
		p = ao
		goto c
	}
	g = r + 517
	e = b + 569
	h = 1
	t = 1
d:
	if t == 0 {
		G = g
		H = e
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a5 == 0 {
		u = g
		v = e
		w = h
		goto g
	}
	if uint32(h) < 4 {
		u = g
		v = e
		w = h
		goto g
	}
	C = g
	D = e
	W = h
y:
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	aq = -2139062144
	if (16843008-X|X)&aq != aq {
		n = C
		o = D
		p = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	Y = 4
	ar = C + Y
	as = D + Y
	Z = W - Y
	if 3 < uint32(Z) {
		C = ar
		D = as
		W = Z
		goto y
	}
	u = ar
	v = as
	w = Z
g:
	if w == 0 {
		G = u
		H = v
		goto f
	}
	n = u
	o = v
	p = w
c:
	E = n
	F = o
	at = p
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(au)
	if au == 0 {
		G = E
		H = F
		goto f
	}
	aa = 1
	av = E + aa
	aw = F + aa
	ax = at - aa
	if ax != 0 {
		E = av
		F = aw
		at = ax
		goto z
	}
	G = av
	H = aw
f:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a6)
	a7 = Fn28022(m, H)
	a = m.M
	goto t
v:
	u = s
	v = l
	w = R
	goto g
w:
	g = s
	e = l
	h = R
	t = 1
	goto d
x:
	n = s
	o = l
	p = R
	goto c
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.T0[a8].(func(*base.Module, int32, int32, int32, int32))(m, ab, az, 9210829, b+52)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = 1
	goto b
A:
	aB = b + 28
	bq = m.G0
	c = bq - 608
	m.G0 = c
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if ac != 0 {
		goto B
	}
C:
	ad = *(*int32)(unsafe.Add(a, _consts[51]))
	if ad != 0 {
		goto D
	}
E:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+68))
	m.T0[bw].(func(*base.Module, int32))(m, c+44)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+64))
	m.T0[bz].(func(*base.Module, int32))(m, c+24)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, l1, c+44)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l1, c+24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 42
	Fn11872(m, 2, 8953143, c+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+696))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	m.T0[bQ].(func(*base.Module, int32, int32))(m, l1+692, 6)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	I = d
j:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if aE != 0 {
		goto I
	}
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if aF == 0 {
		j = I
		goto k
	}
	m.T0[aF].(func(*base.Module, int32))(m, c+24)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	j = I
k:
	if j == 0 {
		goto K
	}
	q = l5 + 1
	if 32769 <= uint32(q) {
		goto L
	}
	aL = c - (l5+16)&-16
	m.G0 = aL
	k = aL
M:
	if l5 != 0 {
		goto N
	}
O:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+k))) = uint8(af)
	aM = 1
	if uint32(q) <= uint32(aM) {
		goto P
	}
	K = q
Q:
	if K != 1 {
		goto R
	}
	aj = af
S:
	aR = aj + k
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cn = base.I32_rem_u_s(aj, int32(20))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2+cn))))
	cp = cm ^ co
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cp)
T:
	aS = 0
	N = Fn15690(m, j)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if N <= 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N
	if uint32(N) <= uint32(l5+41) {
		goto V
	}
	cz = Fn9490(m, N)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cz
	y = Fn15715(m, j)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if y == 0 {
		goto h
	}
	cC = Fn15046(m, y)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC <= 0 {
		goto h
	}
	cE = Fn16462(m, y, 4)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE <= 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aB)))
	cH = Fn15051(m, y, cG, c+44, k, q)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if 0 < cH {
		goto W
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
W:
	Fn15712(m, y)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn15665(m, j)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	O = cL
l:
	if uint32(q) < 32769 {
		P = O
		goto i
	}
	Fn9443(m, k)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	P = O
i:
	m.G0 = c + 608
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	cN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	cP = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, l1, b+12)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9443(m, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f = d
	goto b
q:
	bi = *(*int32)(unsafe.Add(a, uint32(aA)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	bl = Fn28015(m, bk, 8484049)
	a = m.M
	if bl != 0 {
		goto A
	}
	goto r
m:
	aH = 0
	ae = Fn9269(m, aG, 8992232, 8, aH, aH)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if ae == 0 {
		P = 0
		goto i
	}
	i = Fn9257(m, ae, -1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if i == 0 {
		x = d
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = Fn14356(m, i+16, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	J = Fn16214(m, aI)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn14297(m, aI)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aJ&64 != 0 {
		x = J
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		x = J
		goto e
	}
	if aJ&128 != 0 {
		goto X
	}
	Fn9443(m, i)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	x = J
e:
	cb = Fn9235(m, ae, 3)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	j = x
	goto k
B:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bt != 0 {
		aG = ac
		goto m
	}
	goto C
D:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bu != 0 {
		aG = ad
		goto m
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 42
	Fn11872(m, 2, 8953184, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+696))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	m.T0[bI].(func(*base.Module, int32, int32))(m, l1+692, 6)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	I = d
	goto j
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aD = Fn14356(m, aC, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn16214(m, aD)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn14297(m, aD)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	I = bU
	goto j
G:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aC != 0 {
		goto Y
	}
	goto H
I:
	m.T0[aE].(func(*base.Module, int32))(m, c+44)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto J
X:
	Fn28045(m, i)
	a = m.M
	x = J
	goto e
K:
	P = 0
	goto i
L:
	cd = Fn9490(m, q)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	k = cd
	goto M
N:
	base.MemoryCopy(m, k, l4, l5)
	goto O
P:
	K = aM
	goto Q
R:
	ag = l2
	L = af
Z:
	ah = L + k
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cg = base.I32_div_u_s(L, int32(20))
	aN = ag + cg*-20
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ci = cf ^ ch
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ci)
	aO = 1
	aP = ah + aO
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aO))))
	cl = cj ^ ck
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(cl)
	aQ = 2
	ai = L + aQ
	if K&-2 != ai {
		ag = ag + aQ
		L = ai
		goto Z
	}
	if K&1 == 0 {
		goto T
	}
	aj = ai
	goto S
U:
	Fn15665(m, j)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cs = *(*int32)(unsafe.Add(a, uint32(aT)+556))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	m.T0[ct].(func(*base.Module, int32, int32, int32, int32))(m, aT, 2000, 9210829, 8774056)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	O = aS
	goto l
V:
	Fn15665(m, j)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	cw = *(*int32)(unsafe.Add(a, uint32(aU)+556))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	m.T0[cx].(func(*base.Module, int32, int32, int32, int32))(m, aU, 2000, 9210829, 8751142)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	O = aS
	goto l
}
func Fn8583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, R, s, t, u, e, S, T, U, V, v, w, j, x, y int32
	var W, X, z, k, Y, A, B, l, Z, n, C, f, aa, D, ab, E int32
	var g, h, ac, ad, ae, af, ag, c, ah, F, ai, G, o, aj, ak, H int32
	var p, I, al, am, J, K, L, q, N, O, P, an, Q, r, ao, ap int32
	var b int32
	_ = ac
	d = 2
	switch l0 - d {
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
		b = d
		goto b
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto c
	case 11:
		goto o
	case 12:
		goto p
	default:
	}
	i = 0
	if l2-l1 < 2 {
		b = i
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 88 < uint32((R+95)&255) {
		b = i
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((s+-64)&255) < 63 {
		goto q
	}
	t = s & 255
	if uint32(t) < 161 {
		b = i
		goto b
	}
	if t != 255 {
		goto r
	}
	u = 0
s:
	return u
a:
	return 0
b:
	return b
c:
	b = 4
	goto b
p:
	O = 0
	P = l2 - l1
	if P < 2 {
		b = O
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((an+1)&255) < 130 {
		b = O
		goto b
	}
	Q = 2
	r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if r < -1 {
		b = Q
		goto b
	}
	if 192 < uint32((r-127)&255) {
		b = Q
		goto b
	}
	if uint32(P) < 4 {
		goto a
	}
	if 9 < uint32((r-48)&255) {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((ao+1)&255) < 130 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if 10 <= uint32((ap-48)&255) {
		goto a
	}
	goto c
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 31 <= uint32((K+127)&255) {
		goto t
	}
	if l2-l1 < 2 {
		goto a
	}
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((q+-64)&255) < 63 {
		b = 2
		goto b
	}
	if 0 <= base.I32_extend8_s(q) {
		goto a
	}
	if uint32(q&255) < 253 {
		goto v
	}
	N = 0
w:
	return N
n:
	p = 0
	I = l1 + 2
	if uint32(l2) < uint32(I) {
		b = p
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch al&252 - 216 {
	case 0:
		goto x
	default:
	case 4:
		b = p
		goto b
	}
	return 2
m:
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(c) < 194 {
		goto a
	}
	if uint32(c) <= 223 {
		goto y
	}
	if uint32(c) <= 239 {
		goto z
	}
	if 244 < uint32(c) {
		goto a
	}
	if uint32(l2) < uint32(l1+4) {
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -65 < o {
		goto a
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if -65 < aj {
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	if -65 < ak {
		goto a
	}
	if base.B2i32(c == 240)&base.B2i32(uint32(o) < 4294967184) != 0 {
		goto a
	}
	H = 4
	if c != 244 {
		b = H
		goto b
	}
	if uint32(o) < 4294967184 {
		b = H
		goto b
	}
	goto a
l:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= g {
		goto a
	}
	h = l2 - l1
	ac = base.B2i32(h < 2)
	if h < 2 {
		goto d
	}
	if 93 < uint32((g+95)&255) {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((ad+1)&255) < 162 {
		goto a
	}
	return 2
k:
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(f) < 194 {
		goto a
	}
	if uint32(f) <= 223 {
		goto A
	}
	if 239 < uint32(f) {
		goto a
	}
	if uint32(l2) < uint32(l1+3) {
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -65 < D {
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if -65 < ab {
		goto a
	}
	E = 3
	if f != 224 {
		b = E
		goto b
	}
	if uint32(D) <= 4294967199 {
		goto a
	}
	b = E
	goto b
j:
	l = 0
	if l2-l1 < 2 {
		b = l
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 125 < uint32((Z+127)&255) {
		b = l
		goto b
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((n+-64)&255) < 63 {
		goto B
	}
	if 0 <= n {
		b = l
		goto b
	}
	if n != -1 {
		goto C
	}
	C = 0
D:
	return C
i:
	k = 0
	if l2-l1 < 2 {
		b = k
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 86 < uint32((Y+95)&255) {
		b = k
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32(A) < 161 {
		b = k
		goto b
	}
	if A != 255 {
		goto E
	}
	B = 0
F:
	return B
h:
	y = 0
	if l2-l1 < 2 {
		b = y
		goto b
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= W {
		b = y
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 162 <= uint32((X+1)&255) {
		goto G
	}
	z = 0
H:
	return z
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 31 <= uint32((v+127)&255) {
		goto I
	}
	if l2-l1 < 2 {
		goto a
	}
J:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((j+-64)&255) < 63 {
		b = 2
		goto b
	}
	if 0 <= base.I32_extend8_s(j) {
		goto a
	}
	if uint32(j&255) < 253 {
		goto K
	}
	x = 0
L:
	return x
f:
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= e {
		goto a
	}
	if 162 <= uint32((e+1)&255) {
		goto M
	}
	if e == -114 {
		goto N
	}
	if l2-l1 < 3 {
		goto a
	}
	if e != -113 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((U+1)&255) < 162 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((V+1)&255) < 162 {
		goto a
	}
	return 3
q:
	return 2
r:
	u = 2
	goto s
M:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((S+1)&255) < 162 {
		goto a
	}
	b = 2
	goto b
N:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 63 <= uint32((T+95)&255) {
		goto a
	}
	b = 2
	goto b
I:
	w = 0
	if l2-l1 < 2 {
		b = w
		goto b
	}
	if uint32((v+32)&255) < 29 {
		goto J
	}
	b = w
	goto b
K:
	x = 2
	goto L
G:
	z = 2
	goto H
E:
	B = 2
	goto F
B:
	return 2
C:
	C = 2
	goto D
A:
	if uint32(l2) < uint32(l1+2) {
		goto a
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -64 <= aa {
		goto a
	}
	b = d
	goto b
d:
	if h < 2 {
		goto e
	}
	if g != -114 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if 63 <= uint32((ae+95)&255) {
		goto a
	}
	return 2
e:
	if h < 3 {
		goto a
	}
	if g != -113 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((af+1)&255) < 162 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((ag+1)&255) < 162 {
		goto a
	}
	return 3
y:
	if uint32(l2) < uint32(l1+2) {
		goto a
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -64 <= ah {
		goto a
	}
	b = d
	goto b
z:
	if uint32(l2) < uint32(l1+3) {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if -65 < F {
		goto a
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if -65 < ai {
		goto a
	}
	G = 3
	if c != 224 {
		b = G
		goto b
	}
	if uint32(F) <= 4294967199 {
		goto a
	}
	b = G
	goto b
x:
	if uint32(l2) < uint32(l1+4) {
		b = p
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am&252 == 220 {
		goto O
	}
	J = 0
P:
	return J
O:
	J = 4
	goto P
t:
	L = 0
	if l2-l1 < 2 {
		b = L
		goto b
	}
	if uint32((K+32)&255) < 29 {
		goto u
	}
	b = L
	goto b
v:
	N = 2
	goto w
}
func Fn8919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var au, b, J, K, k, i, e, L, av, aw, ax, t, ay, az, N, u int32
	var v, O, aA, P, l, w, n, o, Q, R, S, T, x, h, y, j int32
	var U, z, V, W, p, q, X, Y, aB, Z, aC, aa, aD, A, ab, ac int32
	var aE, aF, aG, aH, aI, aJ, aK, f, aL, ad, ae, af, aM, aN, aO, aP int32
	var B, ag, ah, C, D, r, ai, aj, ak, E, aQ, aR, al, am, aS, aT int32
	var aU, aV, aW, aX, aY, an, d, s, F, aZ, a0, a1, G, ao, H, a2 int32
	var ap, a3, g, aq, a4, a5, a6, a7, a8, a9, ar, ba, as, bb, bc, I int32
	var bd, be, at, bf, bg, bh, bi, c int32
	_, _, _, _, _, _, _, _ = aE, aI, aM, aO, aS, aW, a4, a8
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[52])) = -1
	if l3 != 0 {
		goto l
	}
m:
	J = *(*int32)(unsafe.Add(a, _consts[53]))
	if J == 0 {
		goto e
	}
	if l3 == J {
		goto e
	}
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(K)
	*(*int32)(unsafe.Add(a, _consts[55])) = K
e:
	*(*int32)(unsafe.Add(a, _consts[53])) = l3
	k = -1
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l0 <= i {
		c = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+i<<2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if av == 0 {
		goto n
	}
	if L&255 != 45 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ay != 45 {
		goto f
	}
o:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if az == 0 {
		goto p
	}
	N = e + 2
	u = Fn28022(m, e)
	a = m.M
	v = Fn28008(m, N, 61, u-3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 0
	O = -2
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aA != 45 {
		goto q
	}
r:
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = A + 1
	if l5 == 0 {
		c = O
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	ac = *(*int32)(unsafe.Add(a, _consts[56]))
	aE = Fn27967(m, ac, 9298892, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+A<<2)))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(ab+aG))))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = Fn27967(m, ac, 9327448, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	c = O
a:
	m.G0 = b + 80
	return c
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto m
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2+an*12)+4))
	if aZ != 0 {
		goto s
	}
	if F < 2 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bd == 45 {
		goto t
	}
u:
	at = s + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(I+at))))
	if bf == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = at
i:
	bh = *(*int32)(unsafe.Add(a, _consts[52]))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(l2+bh*12))))
	c = bi
	goto a
w:
	ah = -1
	C = l2
x:
	D = ah + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = D
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	ai = l1 + r<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ak == 45 {
		goto y
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f+aj))))
	if aY != ak {
		ah = D
		C = C + 12
		goto x
	}
	an = D
	d = r
	s = f
	F = f + 1
	goto g
z:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(B)
	*(*int32)(unsafe.Add(a, _consts[55])) = B
	if v != 0 {
		goto A
	}
	ag = u
B:
	an = w
	d = Q
	s = B
	F = ag
	goto g
j:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	if aL != 58 {
		goto w
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
	ae = -2
	if l5 == ad {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 1
	af = *(*int32)(unsafe.Add(a, _consts[56]))
	aM = Fn27967(m, af, 9298892, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = Fn27978(m, 9308718, 11, 1, af)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	c = ae
	goto a
f:
	aK = *(*int32)(unsafe.Add(a, _consts[55]))
	f = aK
	goto j
n:
	if L&255 != 45 {
		c = k
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aw == 0 {
		c = k
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ax == 45 {
		goto o
	}
	t = 1
	*(*int32)(unsafe.Add(a, _consts[55])) = t
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(t)
	f = t
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i + 1
	c = k
	goto a
q:
	P = v - N
	if v != 0 {
		goto C
	}
	l = u - 2
D:
	w = 0
	n = l2 + 12
E:
	o = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if o == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	R = 2
	S = *(*int32)(unsafe.Add(a, uint32(l1+Q<<(uint(R)%32))))
	if l == 0 {
		goto F
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+R))))
	if T == 0 {
		goto G
	}
	x = S + 3
	h = o
	y = l - 1
	j = T
H:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j != U {
		p = h
		q = j
		goto d
	}
	if U == 0 {
		p = h
		q = j
		goto d
	}
	if y == 0 {
		p = h
		q = j
		goto d
	}
	z = 1
	V = h + z
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if W != 0 {
		x = x + z
		h = V
		y = y - z
		j = W
		goto H
	}
	p = V
	q = 0
d:
	X = p
	Y = q
I:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = Y - aB
J:
	if Z != 0 {
		goto k
	}
	aC = Fn28022(m, o)
	a = m.M
	if aC == l {
		goto z
	}
k:
	aa = w + 1
	*(*int32)(unsafe.Add(a, _consts[52])) = aa
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aD != 45 {
		w = aa
		n = n + 12
		goto E
	}
	goto r
C:
	l = P
	goto D
F:
	Z = 0
	goto J
G:
	X = o
	Y = 0
	goto I
b:
	return 0
A:
	ag = P + 3
	goto B
y:
	E = f + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj+E))))
	if aQ == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = E
L:
	al = -2
	if l5 == 0 {
		c = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	am = *(*int32)(unsafe.Add(a, _consts[56]))
	aS = Fn27967(m, am, 9298892, b - -64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(aU+f))))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = Fn27967(m, am, 9327492, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	c = al
	goto a
K:
	aR = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l4))) = r + 1
	goto L
s:
	a0 = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
	G = a1 + F
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ao != 61 {
		goto M
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + as
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + as
c:
	bb = *(*int32)(unsafe.Add(a, _consts[52]))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(l2+bb*12))))
	c = bc
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + 1
	goto c
M:
	if ao != 0 {
		goto N
	}
	H = d + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	a2 = *(*int32)(unsafe.Add(a, _consts[52]))
	ap = *(*int32)(unsafe.Add(a, uint32(l2+a2*12)+4))
	if l0 == H {
		goto O
	}
	if ap != 1 {
		goto c
	}
	ar = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + ar
	ba = *(*int32)(unsafe.Add(a, uint32(l1+H<<(uint(ar)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ba
	goto c
O:
	if ap != 1 {
		goto c
	}
	a3 = m.G0
	g = a3 - 48
	m.G0 = g
	if l5 != 0 {
		goto P
	}
Q:
	m.G0 = g + 48
	c = -2
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s + 1
	aq = *(*int32)(unsafe.Add(a, _consts[56]))
	a4 = Fn27967(m, aq, 9298892, g+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(a6+s))))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a7
	a8 = Fn27967(m, aq, 9327448, g+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto Q
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + 1
	goto i
t:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if be == 45 {
		goto h
	}
	goto u
v:
	bg = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(l4))) = d + 1
	goto i
}
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, O, e, l, P, Q, R, n, h, S, o, T, p, U, V, W int32
	var X, Y, Z, q, aa, ab, ac, ad, ae, af, ag, ah, ai, r, aj, ak int32
	var al, am, an, ao, ap, aq, s, ar, as, at, au, av, aw, ax, ay, az int32
	var t, aA, aB, aC, aD, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, v int32
	var aN, i, w, aO, x, aP, y, z, aQ, aR, aS, aT, aU, A, B, C int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, D, a8, E int32
	var a9, ba, d, bb, bc, bd, be, bf, F, bg, bh, G, bi, bj, j, H int32
	var bk, I, bl, J, K, bm, bn, L, k, f, bo, bp, N, bq, g, br int32
	var bs, bt, b int32
	var bu, bv int64
	c = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch l - 8 {
	case 0, 45, 66, 72, 75, 78, 81, 84, 87, 106:
		goto g
	default:
	case 15, 16, 18, 19, 20, 24, 42, 58, 68, 76, 77, 79, 80, 85, 88, 89, 98, 103, 116, 124, 125, 126, 127, 130, 132, 147, 148, 149, 159, 177:
		b = c
		goto b
	case 17, 21, 25, 30, 31, 32, 33, 165, 166, 167, 168, 169, 170, 171, 172:
		goto h
	case 40:
		goto i
	case 41, 62:
		goto j
	case 60:
		goto k
	case 99:
		goto l
	case 105:
		goto m
	case 109:
		goto n
	case 114:
		goto o
	case 128:
		goto p
	case 129:
		goto q
	case 173:
		goto r
	case 188:
		goto s
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	H = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = H
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	I = Fn9491(m, bk, H<<4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = I
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = j << 4
	K = I + J
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(K))) = bv
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(bn+J)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
c:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(f)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = bo + bp<<4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bq != 6 {
		b = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if br != 0 {
		b = f
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = Fn11775(m, g+16, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bt
	b = f
b:
	m.G0 = e + 16
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = L&3 | k
	goto c
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(F) {
		b = c
		goto b
	}
	if F != 6 {
		goto t
	}
	G = l
u:
	if G&255 != 8 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bi != 1 {
		goto e
	}
	bj = 53
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(bj)
	goto e
p:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a4 == 6 {
		goto v
	}
	a5 = Fn9881(m, e, 6, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto w
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if a7 == 0 {
		d = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	E = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		d = e
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11804(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = e
d:
	bb = Fn9406(m, l0, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bb
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bd != 6 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if bf != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	b = 1
	goto b
s:
	a1 = 16
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(a1)
	a2 = Fn9406(m, l0, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a2
	goto c
i:
	aY = 18
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aY)
	aZ = Fn9406(m, l0, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aZ
	goto c
n:
	aV = 65
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aV)
	aW = Fn9406(m, l0, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aW
	goto c
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if 6 < uint32(v) {
		b = c
		goto b
	}
	if v != 6 {
		goto x
	}
y:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	w = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = w
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	x = Fn9491(m, aO, w<<4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = x
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	y = i << 4
	z = x + y
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(z))) = bu
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(aR+y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aS != 1 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = B & -4
	if A != C+4 {
		L = B
		k = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = C + 8
	goto c
r:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aE != 6 {
		b = c
		goto b
	}
	Fn9408(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9406(m, l0, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aG
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aI != 1 {
		goto A
	}
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = Fn11712(m, aJ, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn9409(m, l0, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
m:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if av != 6 {
		b = c
		goto b
	}
	Fn9408(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9406(m, l0, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ax
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if az != 1 {
		goto C
	}
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = Fn11712(m, aA, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9409(m, l0, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if an != 6 {
		b = c
		goto b
	}
	Fn9408(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9406(m, l0, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ap
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = Fn11712(m, ar, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn9409(m, l0, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if af != 6 {
		b = c
		goto b
	}
	Fn9408(m, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn9406(m, l0, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = r + 4
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = Fn11712(m, aj, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9409(m, l0, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if W != 6 {
		b = c
		goto b
	}
	Fn9408(m, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9406(m, l0, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = q + 4
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q | aa&1
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = Fn11712(m, ab, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9409(m, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	h = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if S == n {
		b = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	p = T - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		b = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11804(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = h
	goto b
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1-4))))
	if P&254 == 32 {
		b = c
		goto b
	}
	Q = Fn9406(m, l0, l2)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
		goto c
	}
a:
	return 0
C:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = t + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	goto D
A:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u + 4
	goto B
x:
	Fn11647(m, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto y
z:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = aT
	k = aU
	goto f
v:
	d = l2
	goto d
w:
	d = l2
	goto d
t:
	Fn11647(m, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	G = bh
	goto u
}
func Fn9875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, i, g, e, aa, ab, q, ac, ad, E, c, b, ae, A, B, af int32
	var j, ag, F, G, r, ah, H, s, ai, I, J, K, L, N, aj, ak int32
	var O, k, al, am, an, ao, t, ap, aq, ar, as, u, at, au, av, aw int32
	var ax, h, P, Q, R, ay, az, aA, aB, aC, aD, aE, f, aF, aG, aH int32
	var aI, aJ, S, l, n, aK, T, aL, v, aM, U, aN, o, aO, aP, aQ int32
	var w, aR, V, aS, aT, x, aU, aV, y, aW, aX, W, aY, aZ, z, C int32
	var D, a0, a1, a2, a3, p, a4, X, d, Y int32
	_, _ = aI, a2
	Z = m.G0
	i = Z - 16
	m.G0 = i
	g = *(*int32)(unsafe.Add(a, _consts[57]))
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch aa - 347 {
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
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	d = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	Y = 1
x:
	m.G0 = i + 16
	return Y
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a4&64 != 0 {
		goto y
	}
	X = 262
z:
	d = X
	goto b
i:
	if V&255 != 46 {
		p = b
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aS&64 != 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT != 1 {
		goto j
	}
	x = Fn9495(m, b, 1, 4096, 24)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 17592186044416
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aV & -513
	z = x
A:
	C = z + 16
	D = *(*int32)(unsafe.Add(a, _consts[59]))
	if C == 0 {
		goto B
	}
	a1 = Fn28022(m, D)
	a = m.M
	if 4096 < uint32(a1+1) {
		goto C
	}
	a2 = Fn28016(m, C, D)
	a = m.M
e:
	a3 = Fn28022(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = a3
	p = z
	goto d
f:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	V = w
	goto i
g:
	w = 47
	goto f
a:
	d = 6
	goto b
u:
	if e == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aO&64 != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aP + 1
	d = 262
	goto b
v:
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f != 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto a
t:
	if e == 0 {
		goto l
	}
	if g == 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw != 0 {
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if ax&64 != 0 {
		goto h
	}
m:
	aE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	goto a
r:
	if g != 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	goto a
s:
	if g == 0 {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ao&2 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if ap&64 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
	d = 262
	goto b
w:
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	if k != 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	goto a
q:
	E = *(*int32)(unsafe.Add(a, _consts[62]))
	c = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b = Fn9490(m, c&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	A = b + 16
	if c != 0 {
		goto G
	}
H:
	B = b + c
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(B+16))) = uint8(af)
	if c != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	p = b
	goto d
p:
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ac&64 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	d = 262
	goto b
c:
	return 0
G:
	base.MemoryCopy(m, A, E+16, c)
	goto H
J:
	j = 0
K:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j+B+15))))
	if ag == 47 {
		goto L
	}
	G = 46
	if j+c+16 < 18 {
		w = G
		goto f
	}
	r = j
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r+B+14))))
	if ah == 47 {
		goto N
	}
	O = r - 1
	if 18 <= c+O+16 {
		r = O
		goto M
	}
	w = G
	goto f
I:
	if c <= 0 {
		goto g
	}
	goto J
L:
	F = j - 1
	if 18 <= c+F+17 {
		j = F
		goto K
	}
	goto g
N:
	H = c + 14
	s = r
O:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s+(b+H)))))
	if ai == 47 {
		goto P
	}
	K = s + c
	L = K + 14
	N = 1
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(L+b+N))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K - N
	if L != 16 {
		p = b
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	V = ak
	goto i
P:
	I = 1
	J = s - I
	if 16 < H+J+I {
		s = J
		goto O
	}
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if al&64 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
	d = 262
	goto b
n:
	ar = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar
	goto a
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if as&2 != 0 {
		Y = 0
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	at = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if at&64 != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	d = 262
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aC&64 != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	d = 262
	goto b
l:
	if e == 0 {
		goto m
	}
	goto h
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = 16
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = Fn11788(m, Q+R, ay, 9159636, 2, h+R, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA
	d = 262
	goto b
D:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aF != 0 {
		goto R
	}
	aI = Fn9858(m, f, i+12, i+8, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = Fn28022(m, S)
	a = m.M
	n = Fn9490(m, l&-8+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	T = n + 16
	if l != 0 {
		goto S
	}
T:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(T+l))) = uint8(aL)
	v = n
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aM&64 != 0 {
		goto U
	}
	U = 262
V:
	d = U
	goto b
R:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aG&64 != 0 {
		v = f
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	v = f
	goto o
S:
	base.MemoryCopy(m, T, S, l)
	goto T
U:
	U = 6
	goto V
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
	goto a
j:
	y = Fn9482(m, 4120)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = aX + 1
	if W != 0 {
		goto W
	}
X:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aY&64 == 0 {
		goto Y
	}
Z:
	z = y
	goto A
W:
	base.MemoryCopy(m, y+16, A, W)
	goto X
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ - 1
	goto Z
B:
	a0 = Fn28018(m, D)
	a = m.M
	if a0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 48
	goto e
C:
	*(*int32)(unsafe.Add(a, _consts[63])) = 68
	goto e
y:
	X = 6
	goto z
}
func Fn9941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, k, l, d, n, o, e, f, p int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 1 {
		goto b
	}
	f = -1
c:
	m.G0 = b + 32
	return f
d:
	Fn9882(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(b) <= uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[65]))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9910(m, b+8, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9911(m, j, b+8, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	n = Fn9906(m, l0, 123, b+8, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 == 18 {
		goto e
	}
	e = int32(1) << (uint(l2) % 32)
f:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	f = d
	goto c
a:
	return 0
e:
	e = 12
	goto f
}
func Fn12360(m *base.Module, l0 int32) {
	a := m.M
	var Q, at, b, s, t, au, av, aw, ax, R, S, ay, T, az, aA, U int32
	var V, aB, v, k, W, aC, aD, aE, aF, aG, X, aH, aI, aJ, aK, Y int32
	var aL, i, aM, n, Z, aN, aa, aO, aP, aQ, ab, aR, j, aS, o, ac int32
	var aT, ad, aU, aV, aW, aX, aY, ae, aZ, af, a0, w, l, C, g, D int32
	var d, E, c, F, G, H, I, J, h, a1, p, ag, a2, ah, a3, a4 int32
	var a5, K, a6, ai, a7, a8, a9, aj, ba, bb, ak, al, am, L, bc, an int32
	var bd, be, x, bf, y, ao, e, r, bg, N, O, P, u, bh, bi, bj int32
	var bk, z, A, ap, bl, aq, q, ar, bm, as, bn, bo, bp, bq, br, B int32
	var bs, f, bt, bu int32
	_, _, _ = az, aJ, bg
	Q = 0
	at = m.G0
	b = at - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au != 60 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if av != 33 {
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if aw != 91 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	R = 3
	S = t + R
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = ay + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if T != 0 {
		goto o
	}
	az = Fn12398(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	v = U
	k = V
	W = aB
p:
	if W&255 != 67 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aC != 68 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if aD != 65 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if aE != 84 {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aF != 65 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if aG != 91 {
		goto c
	}
	X = 6
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k + X
	aH = *(*int32)(unsafe.Add(a, uint32(v)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = aH + X
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	if aI == 0 {
		goto q
	}
r:
	Y = Fn12402(m, l0, b+28)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if Y == 2097152 {
		goto s
	}
	i = Y
t:
	if i <= 255 {
		goto u
	}
	if uint32(i) < 55296 {
		goto e
	}
	if uint32(i-57344) < 8190 {
		goto e
	}
	if uint32(i-65536) < 1048576 {
		goto e
	}
j:
	Fn12396(m, l0, 63, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = Q
b:
	bt = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bt].(func(*base.Module, int32))(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
o:
	v = s
	k = S
	W = T
	goto p
a:
	return
q:
	aJ = Fn12398(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto r
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aN == 10 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aP + 1
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Z + aQ
	ab = Fn12402(m, l0, b+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ab == 2097152 {
		goto x
	}
	j = ab
y:
	if j <= 255 {
		goto z
	}
	if uint32(j) < 55296 {
		goto f
	}
	if uint32(j-57344) < 8190 {
		goto f
	}
	if uint32(j-65536) < 1048576 {
		goto f
	}
k:
	Fn12396(m, l0, 63, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	f = Q
	goto b
s:
	i = 65533
	goto t
u:
	if 31 < i {
		goto e
	}
	if 13 < uint32(i) {
		goto j
	}
	if int32(1)<<(uint(i)%32)&9728 == 0 {
		goto j
	}
	goto e
v:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aa
	aO = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aO + aa
	goto w
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aT == 10 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aV + 1
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac + aW
	aX = Fn12402(m, l0, b+20)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ae = 100
	aZ = *(*int32)(unsafe.Add(a, _consts[67]))
	af = m.T0[aZ].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if af != 0 {
		goto C
	}
	Fn12391(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = 0
	goto b
x:
	j = 65533
	goto y
z:
	if 31 < j {
		goto f
	}
	if 13 < uint32(j) {
		goto k
	}
	if int32(1)<<(uint(j)%32)&9728 == 0 {
		goto k
	}
	goto f
A:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ad
	aU = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aU + ad
	goto B
g:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn12393(m, l0, 1, 63, 3, c, B, B, B, 9309526, b+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	f = c
	goto b
C:
	if ax&8 != 0 {
		goto D
	}
	w = 10000000
E:
	C = ae
	D = 0
	E = i
	F = af
	H = j
	J = aX
	l = C
	g = D
	d = E
	c = F
	G = H
	I = J
F:
	if I == 2097152 {
		goto G
	}
	h = I
H:
	if h <= 255 {
		goto I
	}
	if uint32(h) < 55296 {
		goto d
	}
	if uint32(h-57344) < 8190 {
		goto d
	}
	if 1048576 <= uint32(h-65536) {
		goto g
	}
d:
	if g+5 < l {
		goto J
	}
	if 0 < l {
		goto K
	}
	L = 1
L:
	bc = *(*int32)(unsafe.Add(a, _consts[68]))
	an = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if an != 0 {
		y = an
		ao = L
		goto l
	}
	Fn12391(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = c
	goto b
D:
	w = 1000000000
	goto E
M:
	if d != 93 {
		goto d
	}
	if G != 93 {
		goto d
	}
	if h != 62 {
		goto d
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(a1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a2 == 10 {
		goto N
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = a4 + 1
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ag + a5
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == 0 {
		f = c
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a6 != 0 {
		f = c
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(K)+100))
	if ai == 0 {
		goto m
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if a7&64 != 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[ai].(func(*base.Module, int32, int32, int32))(m, a8, c, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = c
	goto b
G:
	h = 65533
	goto H
I:
	if 31 < h {
		goto M
	}
	if 13 < uint32(h) {
		goto g
	}
	if int32(1)<<(uint(h)%32)&9728 != 0 {
		goto d
	}
	goto g
N:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ah
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = a3 + ah
	goto O
m:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if aj == 0 {
		f = c
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aj].(func(*base.Module, int32, int32, int32))(m, ba, c, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = c
	goto b
l:
	if uint32(d) <= 127 {
		goto P
	}
	e = g + y
	r = 0
	if e == r {
		z = r
		goto h
	}
	if d < 0 {
		z = r
		goto h
	}
	if 128 <= uint32(d) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	z = 1
h:
	A = z
i:
	ap = A + g
R:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bl
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bm == 10 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bo + 1
T:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aq + ar
	bp = Fn12402(m, l0, b+20)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	C = ao
	D = ap
	E = G
	F = y
	H = h
	J = bp
	l = C
	g = D
	d = E
	c = F
	G = H
	I = J
	goto F
J:
	y = c
	ao = l
	goto l
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9323763
	x = 0
	Fn12393(m, l0, 1, 63, 3, x, x, x, x, 8580673, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = c
	goto b
K:
	if uint32(w) <= uint32(l) {
		goto U
	}
	ak = 1
	al = int32(uint32(l+ak) >> (uint(ak) % 32))
	if w-al < l {
		goto V
	}
	am = al + l
W:
	L = am
	goto L
V:
	am = w
	goto W
P:
	*(*uint8)(unsafe.Add(a, uint32(g+y))) = uint8(d)
	ap = g + 1
	goto R
Q:
	bg = base.B2i32(uint32(d) < 2048)
	if uint32(d) < 2048 {
		goto X
	}
	if uint32(d) < 65536 {
		goto Y
	}
	if 1114111 < uint32(d) {
		z = r
		goto h
	}
	N = 1
	O = 240
	P = 18
	u = 12
n:
	bh = O | int32(uint32(d)>>(uint(P)%32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bh)
	bi = int32(uint32(d)>>(uint(u)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bi)
	if uint32(d) < 2048 {
		goto Z
	}
	bj = int32(uint32(d)>>(uint(u-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bj)
	if N == 0 {
		goto aa
	}
	bk = int32(uint32(d)>>(uint(u-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bk)
	A = e + 4 - e
	goto i
X:
	N = r
	O = 192
	P = 6
	u = 0
	goto n
Y:
	N = r
	O = 224
	P = 12
	u = 6
	goto n
Z:
	A = e + 2 - e
	goto i
aa:
	A = e + 3 - e
	goto i
S:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = as
	bn = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bn + as
	goto T
}
func Fn12935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var g, a, h, i, e, c, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, d, aL, f, aM, aN, aO int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l, o, q, w, y, E, G, I, K, N, P, R, T, V, Z, ab
	_, _, _, _, _, _, _, _, _, _ = ad, af, ah, aj, al, an, ap, ar, aB, aE
	g = m.G0
	a = g - 1424
	m.G0 = a
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if h&8 != 0 {
		goto d
	}
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+416)) = uint8(i)
	if l5 != 0 {
		goto e
	}
	e = 9357320
f:
	if l4 != 0 {
		goto g
	}
	c = 9357320
h:
	switch l1 {
	case 0:
		goto d
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	default:
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 15:
		goto u
	case 17:
		goto v
	case 19:
		goto w
	case 21:
		goto x
	case 22:
		goto y
	case 23:
		goto z
	case 24:
		goto A
	case 25:
		goto B
	case 26:
		goto C
	case 27:
		goto D
	case 28:
		goto E
	case 29:
		goto F
	case 30:
		goto G
	case 31:
		goto H
	case 32:
		goto I
	case 33:
		goto J
	case 34:
		goto K
	case 35:
		goto L
	case 36:
		goto M
	case 37:
		goto N
	case 38:
		goto O
	case 39:
		goto P
	}
	az = Fn12690(m, 9351012)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = az
c:
	if d == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if aL == 0 {
		goto Q
	}
R:
	if l3 != 0 {
		goto S
	}
	f = l2
T:
	Fn12936(m, l0, f, l1, d, l4, l5)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, _consts[66]))
	m.T0[aN].(func(*base.Module, int32))(m, d)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
d:
	m.G0 = a + 1424
	return
e:
	e = l5
	goto f
g:
	c = l4
	goto h
b:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(a)+416)))
	if aD == 0 {
		goto U
	}
V:
	aG = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+1415)) = uint8(aG)
	aH = Fn12690(m, a+416)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+412)) = aH
	aJ = Fn12709(m, a+412)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = aJ
	goto c
j:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	aB = Fn27984(m, a+416, 1000, 9312919, a+16)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
L:
	ax = Fn12690(m, 9305589)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = ax
	goto c
K:
	av = Fn12690(m, 9325683)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = av
	goto c
J:
	at = Fn12690(m, 9305082)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = at
	goto c
I:
	*(*int32)(unsafe.Add(b, uint32(a)+400)) = c
	ar = Fn27984(m, a+416, 1000, 9312674, a+400)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
H:
	*(*int32)(unsafe.Add(b, uint32(a)+384)) = c
	ap = Fn27984(m, a+416, 1000, 9312866, a+384)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(b, uint32(a)+368)) = c
	an = Fn27984(m, a+416, 1000, 9307427, a+368)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(b, uint32(a)+352)) = c
	al = Fn27984(m, a+416, 1000, 9307463, a+352)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(b, uint32(a)+336)) = c
	aj = Fn27984(m, a+416, 1000, 9307500, a+336)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(b, uint32(a)+320)) = c
	ah = Fn27984(m, a+416, 1000, 9327686, a+320)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(b, uint32(a)+308)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+304)) = c
	af = Fn27984(m, a+416, 1000, 9310965, a+304)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(b, uint32(a)+292)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+288)) = c
	ad = Fn27984(m, a+416, 1000, 9313777, a+288)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(b, uint32(a)+272)) = c
	ab = Fn27984(m, a+416, 1000, 9305428, a+272)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(b, uint32(a)+256)) = c
	Z = Fn27984(m, a+416, 1000, 9308828, a+256)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
z:
	X = Fn12690(m, 9304790)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto c
y:
	*(*int32)(unsafe.Add(b, uint32(a)+240)) = c
	V = Fn27984(m, a+416, 1000, 9319216, a+240)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(b, uint32(a)+224)) = c
	T = Fn27984(m, a+416, 1000, 9302521, a+224)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(b, uint32(a)+208)) = c
	R = Fn27984(m, a+416, 1000, 9311119, a+208)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(b, uint32(a)+192)) = c
	P = Fn27984(m, a+416, 1000, 9305248, a+192)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
O:
	*(*int32)(unsafe.Add(b, uint32(a)+176)) = c
	N = Fn27984(m, a+416, 1000, 9321552, a+176)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(b, uint32(a)+164)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+160)) = c
	K = Fn27984(m, a+416, 1000, 9312155, a+160)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(b, uint32(a)+144)) = c
	I = Fn27984(m, a+416, 1000, 9311158, a+144)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+128)) = c
	G = Fn27984(m, a+416, 1000, 9310766, a+128)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = c
	E = Fn27984(m, a+416, 1000, 9319989, a+112)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
r:
	C = Fn12690(m, 9320021)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto c
q:
	A = Fn12690(m, 9327724)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto c
p:
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = c
	y = Fn27984(m, a+416, 1000, 9313753, a+96)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
N:
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = c
	w = Fn27984(m, a+416, 1000, 9313908, a+80)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
o:
	u = Fn12690(m, 9321869)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto c
n:
	s = Fn12690(m, 9321236)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto c
m:
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
	q = Fn27984(m, a+416, 1000, 9312947, a - -64)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c
	o = Fn27984(m, a+416, 1000, 9325311, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c
	l = Fn27984(m, a+416, 1000, 9347000, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
i:
	j = Fn12690(m, 9303208)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto c
	}
a:
	return
U:
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	aE = Fn27984(m, a+416, 1000, 9326951, a)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto V
Q:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l1
	goto R
S:
	f = l3
	goto T
}
func Fn13182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bC, e, c, ae, af, F, k, bD, ag, bE, G, H, ah, ai, aj, I int32
	var ak, al, am, an, bF, ao, J, K, ap, aq, ar, L, as, at, au, av int32
	var bG, aw, N, O, ax, ay, az, P, aA, aB, aC, aD, bH, aE, Q, R int32
	var aF, aG, aH, S, aI, aJ, aK, aL, bI, aM, w, T, U, aN, bJ, aO int32
	var l, n, aP, bK, bL, bM, bN, bO, bP, x, aQ, aR, aS, g, o, aT int32
	var aU, y, bQ, aV, aW, bR, aX, bS, p, V, aY, aZ, a0, q, W, a1 int32
	var a2, h, r, a3, a4, z, bT, a5, a6, bU, a7, bV, s, X, a8, a9 int32
	var ba, t, Y, Z, A, bb, f, B, aa, C, D, bW, bc, bd, bX, be int32
	var bY, bf, ab, bg, bh, bZ, i, bi, bj, j, ac, d, b0, bk, b1, b2 int32
	var b3, bl, bm, b4, b5, b6, bn, b7, b8, b9, bo, u, ca, cb, E, cc int32
	var cd, bp, v, bq, ce, br, cf, cg, ad, bs, bt, ch, ci, bu, bv, bw int32
	var cj, ck, bx, cl, cm, cn, co, cp, cq, cr, by, cs, ct, bz, cu, bA int32
	var bB, b int32
	_ = co
	bC = m.G0
	e = bC - 16
	m.G0 = e
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ae - 1000 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4, 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	default:
	case 9:
		goto C
	case 10, 11:
		goto D
	}
c:
	b = 0
a:
	m.G0 = e + 16
	return b
E:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(by)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = Fn13176(m, cs, by, ct, l1, l2, l4, l3, l5)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if bz != 0 {
		goto F
	}
	bA = 0
G:
	if bz == -2 {
		goto H
	}
	bB = bA
I:
	b = bB
	goto a
z:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u == 0 {
		b = c
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1 < uint32(ca-33) {
		b = c
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cb != 1 {
		b = c
		goto a
	}
	if l4 == 0 {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(E+cc)+2)))
	if cd != 48 {
		b = c
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(13 <= uint32(bp-30))&base.B2i32(bp != 3) != 0 {
		b = c
		goto a
	}
	if ae == 1004 {
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if bx != 1 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cl+cm)+2)))
	if cn != 48 {
		goto n
	}
	co = Fn28006(m, E+1, e+12, 10)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	goto c
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if aP == 33 {
		goto p
	}
	if aP == 3 {
		goto p
	}
	b = -1
	goto a
D:
	switch l2 - 21 {
	case 0, 7:
		b = 0
		goto a
	default:
		goto o
	}
C:
	switch l2 - 21 {
	case 0, 7:
		b = 0
		goto a
	default:
		goto o
	}
B:
	if l5 != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto L
	}
M:
	b = 1840
	goto a
v:
	if l4 == 0 {
		b = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Q == 0 {
		b = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	aF = 2
	if R == aF {
		goto N
	}
	aG = 3
O:
	if R == 1 {
		goto P
	}
	aH = aG
Q:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	aI = 2
	if S == aI {
		goto R
	}
	aJ = 3
S:
	if S == 1 {
		goto T
	}
	aK = aJ
U:
	aL = Fn13176(m, R, l4, 0, aH, S, Q, 0, aK)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if aL == -2 {
		b = c
		goto a
	}
	if 2 <= uint32(aL) {
		goto V
	}
	aM = 0
W:
	b = aM
	goto a
e:
	b = -1
	goto a
w:
	if l4 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if N == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	ax = 2
	if O == ax {
		goto X
	}
	ay = 3
Y:
	if O == 1 {
		goto Z
	}
	az = ay
aa:
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	aA = 2
	if P == aA {
		goto ab
	}
	aB = 3
ac:
	if P == 1 {
		goto ad
	}
	aC = aB
ae:
	aD = Fn13176(m, O, l4, 0, az, P, N, 0, aC)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if aD == -2 {
		goto e
	}
	if aD != 1 {
		goto af
	}
	aE = 0
ag:
	b = aE
	goto a
x:
	if l4 == 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J == 0 {
		b = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = 2
	if K == ap {
		goto ah
	}
	aq = 3
ai:
	if K == 1 {
		goto aj
	}
	ar = aq
ak:
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	as = 2
	if L == as {
		goto al
	}
	at = 3
am:
	if L == 1 {
		goto an
	}
	au = at
ao:
	av = Fn13176(m, K, l4, 0, ar, L, J, 0, au)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if av == -2 {
		b = c
		goto a
	}
	if 2 <= uint32(av+1) {
		goto ap
	}
	aw = 0
aq:
	b = aw
	goto a
y:
	if l4 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = 2
	if H == ah {
		goto ar
	}
	ai = 3
as:
	if H == 1 {
		goto at
	}
	aj = ai
au:
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	ak = 2
	if I == ak {
		goto av
	}
	al = 3
aw:
	if I == 1 {
		goto ax
	}
	am = al
ay:
	an = Fn13176(m, H, l4, 0, aj, I, G, 0, am)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if an == -2 {
		goto e
	}
	if an != -1 {
		goto az
	}
	ao = 0
aA:
	b = ao
	goto a
A:
	if l3 == 0 {
		b = c
		goto a
	}
	if l4 == 0 {
		k = l3
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if af == 0 {
		k = l3
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 2 <= uint32(F-1) {
		goto aB
	}
aC:
	k = af
g:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ag = Fn12860(m, bD, k)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	switch ag {
	case 0:
		goto aD
	case 1:
		b = 0
		goto a
	default:
	}
	b = ag
	goto a
aB:
	if F == 21 {
		k = l3
		goto g
	}
	if uint32(F-28) < 4294967284 {
		k = l3
		goto g
	}
	goto aC
aD:
	b = 1839
	goto a
b:
	return 0
ar:
	ai = ah
	goto as
at:
	aj = 1
	goto au
av:
	al = ak
	goto aw
ax:
	am = 1
	goto ay
az:
	ao = 1836
	goto aA
ah:
	aq = ap
	goto ai
aj:
	ar = 1
	goto ak
al:
	at = as
	goto am
an:
	au = 1
	goto ao
ap:
	aw = 1834
	goto aq
X:
	ay = ax
	goto Y
Z:
	az = 1
	goto aa
ab:
	aB = aA
	goto ac
ad:
	aC = 1
	goto ae
af:
	aE = 1835
	goto ag
N:
	aG = aF
	goto O
P:
	aH = 1
	goto Q
R:
	aJ = aI
	goto S
T:
	aK = 1
	goto U
V:
	aM = 1833
	goto W
L:
	if w == l3 {
		goto aE
	}
	if w == 0 {
		goto aF
	}
	if l3 == 0 {
		goto aG
	}
	T = w
	U = l3
aH:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aN != bJ {
		goto aI
	}
	aO = 1
	if aN != 0 {
		T = T + aO
		U = U + aO
		goto aH
	}
	l = 1
h:
	if l != 0 {
		goto c
	}
	goto M
aE:
	l = 1
	goto h
aF:
	l = 0
	goto h
aG:
	l = 0
	goto h
aI:
	l = 0
	goto h
K:
	b = -1
	goto a
p:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bK != 1 {
		goto aJ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bL+bM)+2)))
	if bN != 48 {
		b = -1
		goto a
	}
	if l4 == 0 {
		goto aK
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch bO - 43 {
	case 0, 1:
		goto aL
	default:
	}
aK:
	x = 0
	if 29 < uint32(l2) {
		d = x
		goto d
	}
	aQ = int32(1) << (uint(l2) % 32)
	if aQ&567738368 == 0 {
		goto aM
	}
	if l3 == 0 {
		d = x
		goto d
	}
q:
	Z = 0
	if l3 == Z {
		goto aN
	}
	A = l3
aO:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch bb {
	case 0:
		goto aP
	default:
	case 9, 10, 13, 32:
		goto aQ
	}
	f = A
	B = bb
	aa = Z
aR:
	C = B & 255
	if base.I32_extend8_s(B) < 0 {
		goto aS
	}
	bf = C - 9
	if 23 < uint32(bf) {
		goto r
	}
	if int32(1)<<(uint(bf)%32)&8388627 == 0 {
		goto r
	}
	ab = f
	bg = B
aT:
	switch bg & 255 {
	case 0:
		goto aU
	default:
		i = ab
	case 9, 10, 13, 32:
		goto aV
	}
i:
	bi = aa + 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bj != 0 {
		f = i
		B = bj
		aa = bi
		goto aR
	}
	j = bi
f:
	ac = j
s:
	d = ac
d:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b0 - 1009 {
	case 0:
		goto aW
	default:
	case 2:
		goto aX
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bn != 0 {
		goto aY
	}
	bo = 0
aZ:
	if uint32(d) <= uint32(bo) {
		goto c
	}
	b = 1832
	goto a
aJ:
	b = -1
	goto a
aL:
	bP = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	d = bP
	goto d
aM:
	if aQ&6 == 0 {
		d = x
		goto d
	}
	if l5 == 0 {
		goto a0
	}
	if l3 == 0 {
		d = x
		goto d
	}
	if l5 == 3 {
		goto q
	}
	a1 = 0
	if l3 == a1 {
		goto a1
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a2 == 0 {
		goto a2
	}
	h = l3
	r = a2
	a3 = a1
a3:
	a4 = h + 1
	if 0 <= base.I32_extend8_s(r) {
		s = a4
		goto l
	}
	z = -1
	bT = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	if -65 < bT {
		t = z
		goto j
	}
	a5 = h + 2
	a6 = 224
	if r&a6 != a6 {
		s = a5
		goto l
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if -65 < bU {
		t = z
		goto j
	}
	a7 = 240
	if r&a7 == a7 {
		goto a4
	}
	s = h + 3
l:
	X = a3 + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a8 != 0 {
		h = s
		r = a8
		a3 = X
		goto a3
	}
	a9 = 0
	if a9 < X {
		goto a5
	}
	ba = a9
a6:
	t = ba
j:
	Y = t
t:
	d = Y
	goto d
a0:
	if l2 != 1 {
		goto q
	}
	aR = 0
	if l3 == aR {
		goto a7
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aS == 0 {
		goto a8
	}
	g = l3
	o = aS
	aT = aR
a9:
	aU = g + 1
	if 0 <= base.I32_extend8_s(o) {
		p = aU
		goto m
	}
	y = -1
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if -65 < bQ {
		q = y
		goto k
	}
	aV = g + 2
	aW = 224
	if o&aW != aW {
		p = aV
		goto m
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	if -65 < bR {
		q = y
		goto k
	}
	aX = 240
	if o&aX == aX {
		goto ba
	}
	p = g + 3
m:
	V = aT + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aY != 0 {
		g = p
		o = aY
		aT = V
		goto a9
	}
	aZ = 0
	if aZ < V {
		goto bb
	}
	a0 = aZ
bc:
	q = a0
k:
	W = q
u:
	d = W
	goto d
a7:
	W = -1
	goto u
a8:
	W = 0
	goto u
ba:
	if o&248 != 240 {
		q = y
		goto k
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	if -65 < bS {
		q = y
		goto k
	}
	p = g + 4
	goto m
bb:
	a0 = V
	goto bc
a1:
	Y = -1
	goto t
a2:
	Y = 0
	goto t
a4:
	if r&248 != 240 {
		t = z
		goto j
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if -65 < bV {
		t = z
		goto j
	}
	s = h + 4
	goto l
a5:
	ba = X
	goto a6
aN:
	ac = -1
	goto s
aP:
	j = Z
	goto f
aQ:
	A = A + 1
	goto aO
aU:
	ac = aa
	goto s
aS:
	D = -1
	bW = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < bW {
		j = D
		goto f
	}
	bc = f + 2
	bd = 224
	if C&bd != bd {
		goto bd
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(bc))))
	if -65 < bX {
		j = D
		goto f
	}
	be = 240
	if C&be == be {
		goto be
	}
	i = f + 3
	goto i
bd:
	i = bc
	goto i
be:
	if C&248 != 240 {
		j = D
		goto f
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < bY {
		j = D
		goto f
	}
	i = f + 4
	goto i
r:
	i = f + 1
	goto i
aV:
	bh = ab + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	ab = bh
	bg = bZ
	goto aT
aX:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bm == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	b5 = Fn28006(m, b4+1, e+12, 10)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if uint32(b5) <= uint32(d) {
		goto c
	}
	b = 1831
	goto a
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bk != 0 {
		goto bf
	}
	bl = 0
bg:
	if bl == d {
		goto c
	}
	b = 1830
	goto a
bf:
	b1 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	b2 = Fn28006(m, b1+1, e+12, 10)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	bl = b2
	goto bg
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	b8 = Fn28006(m, b7+1, e+12, 10)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	bo = b8
	goto aZ
J:
	v = l4 + 8
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bq != 1 {
		goto bh
	}
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(br+cf)+2)))
	ad = br
	bs = base.B2i32(cg != 48)
bi:
	bt = 1
	if ad == bt {
		goto bj
	}
	bu = ad
bk:
	bv = bu + bs
	if uint32(bv) <= 1 {
		goto bl
	}
	bw = bv
bm:
	cj = Fn28006(m, E+1, e+12, 10)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if uint32(bw) <= uint32(cj) {
		goto c
	}
	b = 1837
	goto a
bh:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ad = ce
	bs = bq
	goto bi
bj:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+1)))
	bu = base.B2i32(ci != 48)
	goto bk
bl:
	bw = bt
	goto bm
n:
	cq = Fn28006(m, E+1, e+12, 10)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	if uint32(bx) <= uint32(cq) {
		goto c
	}
	b = 1838
	goto a
F:
	bA = 1840
	goto G
H:
	bB = -1
	goto I
}
func Fn14079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, b, J, aq, ar, K, L, as, o, at, au, av, N, aw, ax, ay int32
	var az, p, aA, aB, aC, aD, aE, O, P, q, aF, aG, r, aH, Q, R int32
	var s, t, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, u, aT, aU int32
	var S, T, aV, aW, U, V, h, d, aX, aY, aZ, a0, a1, W, a2, a3 int32
	var a4, e, a5, a6, a7, X, a8, v, w, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, i, bi, bj, bk, Y, bl, bm, j, bn, bo, bp, bq, br, k int32
	var bs, bt, bu, bv, Z, aa, bw, ab, x, ac, ad, ae, y, bx, by, bz int32
	var bA, z, af, ag, f, bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK int32
	var bL, A, ai, aj, ak, B, bM, bN, bO, bP, C, al, g, bQ, bR, bS int32
	var l, bT, bU, bV, bW, bX, bY, bZ, b0, b1, am, b2, b3, D, b4, E int32
	var b5, b6, an, b7, n, b8, F, b9, ca, G, cb, c int32
	var cc, H, cd, I, ao, ce int64
	_, _ = bV, b0
	ap = m.G0
	b = ap - 8208
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(J)+116))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+40)))
	if ar&8 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K < 772 {
		goto e
	}
	if K == 65536 {
		goto e
	}
	o = 1
	H = 771
k:
	at = Fn15949(m, l1, H, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto q
	}
r:
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8979249, 2611, 8634610)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 80, 786691, p, p)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = p
b:
	m.G0 = b + 8208
	return c
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+40)))
	if aC&2 != 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aD != 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(aE)+584)) = 0
l:
	if o != 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	q = *(*int32)(unsafe.Add(a, uint32(P)+584))
	if uint32(q) < 33 {
		goto u
	}
v:
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15027(m, 8979249, 2646, 8634610)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	r = 0
	Fn13998(m, l0, 80, 786691, r, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = r
	goto b
e:
	L = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if as == L {
		o = L
		H = 771
		goto k
	}
	cc = int64(*(*int32)(unsafe.Add(a, uint32(l0)+36)))
	o = 0
	H = cc
	goto k
a:
	return 0
q:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if av == 1 {
		goto w
	}
	N = l0 + 228
x:
	aw = Fn15951(m, l1, N, 32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto s
	}
	goto r
w:
	N = 23328128
	goto x
f:
	aI = Fn15952(m, l1, t, s, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+96))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, aK, l1, b+8204)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto m
	}
	aP = Fn15949(m, l1, I, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto y
	}
m:
	Fn15026(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15027(m, 8979249, 2664, 8634610)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 80, 786691, u, u)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = u
	goto b
u:
	Q = P + 588
	R = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	if R == 0 {
		s = q
		t = Q
		I = 0
		goto f
	}
	cd = int64(*(*int32)(unsafe.Add(a, uint32(R))))
	s = q
	t = Q
	I = cd
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	if 32 < uint32(O) {
		goto v
	}
	s = O
	t = l0 + 1916
	I = 0
	goto f
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aU == 1 {
		h = 2048
		goto g
	}
	S = 256
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(T)+116))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+40)))
	if aW&8 != 0 {
		h = S
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U < 772 {
		h = S
		goto g
	}
	if U == 65536 {
		goto z
	}
	V = 512
A:
	h = V
g:
	d = 0
	aX = Fn13852(m, l0, l1, h, d, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		c = d
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aZ == 1 {
		goto B
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1952)))
	if bp&1 != 0 {
		k = d
		goto h
	}
	bq = Fn13426(m, l0, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		c = d
		goto b
	}
	k = d
h:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2408)))
	if bs != 65037 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+2416))
	if bt != 1 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if b+8200 == Z {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bw
	ab = 1
F:
	if ab != 1 {
		goto G
	}
	x = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac == x {
		goto H
	}
	y = ac
I:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bx&1 != 0 {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = y + bA
n:
	af = z
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	f = af - ag
	bB = int32(uint32(ag+16777212) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	bD = int32(uint32(bC+65532) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))))
	bF = bE - 4
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	ah = base.B2i32(aa == 1)
	bH = Fn13527(m, l0, f, bG, ah)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	bK = Fn13523(m, l0, ah, b, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 1 {
		goto M
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = ao
	if aa != 1 {
		goto N
	}
	A = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ai == A {
		goto O
	}
	B = ai
P:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if bM&1 != 0 {
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = B + bP
o:
	al = C
R:
	ce = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(al-8))) = ce
c:
	g = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if bQ != g {
		c = g
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+2304))
	if bR == 0 {
		c = g
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if bS == 1 {
		c = g
		goto b
	}
	l = Fn14296(m, 23331388)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if l != 0 {
		goto S
	}
	am = 2818
T:
	Fn15026(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn15027(m, 8979249, am, 8634610)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 80, 786691, D, D)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	c = D
	goto b
z:
	V = 256
	goto A
i:
	Fn15026(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15027(m, 8979249, F, 8634610)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	G = 0
	Fn13998(m, l0, 80, 786691, G, G)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	c = G
	goto b
d:
	Fn15083(m, e)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	F = n
	goto i
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13655(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = W
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2416))
	if a2 != 1 {
		goto U
	}
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+2320))
	if a4 == 0 {
		goto p
	}
	e = Fn15082(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if e == 0 {
		goto W
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = Fn13449(m, l0)
	a = m.M
	X = a7 & 255
	if uint32(X) <= 14 {
		goto X
	}
	v = 0
Y:
	if v == 0 {
		goto Z
	}
	w = 2730
	a9 = Fn15089(m, e, v)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 <= 0 {
		n = w
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+2320))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+2324))
	bd = Fn15090(m, e, bb, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd <= 0 {
		n = w
		goto d
	}
	bf = Fn15092(m, e, b, b+8200)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		n = w
		goto d
	}
	Fn15083(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	i = 0
	bi = Fn13521(m, l0, i, i)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 1 {
		goto aa
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	Y = 0
	bl = Fn14064(m, l0, b, bk, Y, Y)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		k = i
		goto h
	}
	c = i
	goto b
p:
	j = 0
	bn = Fn14064(m, l0, j, j, j, j)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		k = d
		goto h
	}
	c = d
	goto b
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if a3 != 1 {
		goto p
	}
	goto V
W:
	F = 2715
	goto i
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+X<<2)+840))
	v = a8
	goto Y
Z:
	n = 2721
	goto d
aa:
	F = 2738
	goto i
j:
	Fn15026(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn15027(m, 8979249, E, 8634610)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	an = 0
	Fn13998(m, l0, 80, 786691, an, an)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	c = k
	goto b
C:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if bu == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if bv != 1 {
		goto c
	}
	goto D
E:
	ab = 0
	goto F
G:
	E = 2778
	goto j
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad == 0 {
		z = x
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae == 0 {
		z = x
		goto n
	}
	y = ae
	goto I
J:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = y + by - bz
	goto K
L:
	E = 2787
	goto j
M:
	E = 2791
	goto j
N:
	*(*int64)(unsafe.Add(a, uint32(f)+30)) = ao
	goto c
O:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj == 0 {
		C = A
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		C = A
		goto o
	}
	B = ak
	goto P
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = B + bN - bO
	goto R
S:
	base.MemoryFill(m, b, int32(0), int32(8193))
	Fn13522(m, l, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn14306(m, l, b, 8192)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+2304))
	bY = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn14297(m, l)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if bY == 1 {
		c = g
		goto b
	}
	am = 2828
	goto T
}
func Fn14116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ao, c, A, ap, aq, B, ar, d, q, as, at, C, au, av, aw, D int32
	var ax, ay, az, E, aA, aB, aC, F, aD, h, G, n, H, k, I, J int32
	var K, L, N, x, y, O, P, Q, R, S, r, s, o, e, T, U int32
	var V, aE, aF, W, aG, aH, aI, X, aJ, f, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, Y, aU, t, p, Z, aa, ab, l, g, i, ac, aV int32
	var z, aW, aX, aY, ad, aZ, j, a0, a1, a2, a3, a4, ae, a5, a6, a7 int32
	var af, a8, ag, a9, ah, ba, bb, ai, bc, aj, bd, ak, be, bf, bg, al int32
	var bh, u, v, w, bi, am, bj, an, bk, bl, bm, b int32
	_ = bl
	ao = m.G0
	c = ao - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	if l2 != -1 {
		d = l2
		goto j
	}
	A = Fn28022(m, l1)
	a = m.M
	if uint32(A) < 2147483647 {
		d = A
		goto j
	}
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8979321, 60, 8400535)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 13, 151, B, B)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b = -1
b:
	m.G0 = c + 32
	return b
j:
	if l4 == 0 {
		goto m
	}
n:
	q = -1
	if d < 0 {
		goto o
	}
	if d == 2147483647 {
		goto p
	}
	switch l3 - 4096 {
	case 0:
		goto q
	case 1:
		f = d
		goto d
	case 2:
		goto r
	default:
	case 4:
		goto s
	}
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8979321, 109, 8400535)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = 0
	Fn15028(m, 13, 160, X, X)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		b = q
		goto b
	}
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10246
	goto n
o:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8979321, 68, 8400535)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 13, 524550, C, C)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = q
	goto b
p:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8979321, 71, 8400535)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 13, 151, D, D)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	b = q
	goto b
d:
	if l5 <= 0 {
		goto k
	}
	if l5 <= f {
		goto k
	}
	Fn15026(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15027(m, 8979321, 114, 8400535)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l5
	Fn15028(m, 13, 152, 8890284, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	b = -1
	goto b
t:
	f = int32(uint32(d) >> 1)
	goto d
q:
	if d == 0 {
		goto u
	}
	h = l1
	G = 0
	n = d
v:
	if n <= 0 {
		goto w
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	k = H & 255
	if 0 <= H {
		r = k
		s = 1
		goto h
	}
	if k&224 == 192 {
		goto x
	}
	if k&240 == 224 {
		goto y
	}
	if k&248 != 240 {
		goto z
	}
	if uint32(n) < 4 {
		goto A
	}
	y = -3
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if O&192 != 128 {
		o = y
		goto e
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if -65 < P {
		o = y
		goto e
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	if -65 < Q {
		o = y
		goto e
	}
	R = O<<12&258048 | k<<18&1835008
	if uint32(R-1114112) < 4293918720 {
		goto B
	}
	S = 63
	r = Q&S | P&S<<6 | R
	s = 4
h:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = r
	o = s
e:
	e = o
c:
	if e < 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 1114111 < uint32(T) {
		goto i
	}
	if T&2095104 == 55296 {
		goto i
	}
	U = G + 1
	V = n - e
	if V != 0 {
		h = h + e
		G = U
		n = V
		goto v
	}
	f = U
	goto d
s:
	if d&3 != 0 {
		goto C
	}
	f = int32(uint32(d) >> 2)
	goto d
r:
	if d&1 == 0 {
		goto t
	}
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8979321, 80, 8400535)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 13, 129, E, E)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = q
	goto b
C:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8979321, 88, 8400535)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 13, 133, F, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	b = q
	goto b
u:
	f = 0
	goto d
D:
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8979321, 99, 8400535)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = 0
	Fn15028(m, 13, 134, W, W)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b = -1
	goto b
i:
	goto D
w:
	e = 0
	goto c
x:
	if n == 1 {
		goto E
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if I&192 != 128 {
		goto F
	}
	J = k << 6 & 1984
	if uint32(J) < 128 {
		goto G
	}
	r = I&63 | J
	s = 2
	goto h
E:
	e = -1
	goto c
F:
	e = -3
	goto c
G:
	e = -4
	goto c
y:
	if uint32(n) < 3 {
		goto H
	}
	K = -3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if L&192 != 128 {
		o = K
		goto e
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if -65 < N {
		o = K
		goto e
	}
	x = L<<6&4032 | k<<12&61440
	if uint32(x) < 2048 {
		goto I
	}
	if x&63488 != 55296 {
		goto J
	}
	e = -2
	goto c
H:
	e = -1
	goto c
I:
	e = -4
	goto c
J:
	r = x | N&63
	s = 3
	goto h
z:
	e = -2
	goto c
A:
	e = -1
	goto c
B:
	e = -4
	goto c
k:
	if l6 <= 0 {
		goto l
	}
	if f <= l6 {
		goto l
	}
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8979321, 120, 8400535)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l6
	Fn15028(m, 13, 151, 8890272, c+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b = -1
	goto b
l:
	aQ = Fn14118(m, l1, d, l3, 9407, c+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ < 0 {
		goto K
	}
	t = 4097
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p&1 != 0 {
		l = t
		g = 18
		goto f
	}
	if p&2 != 0 {
		l = t
		g = 19
		goto f
	}
	if p&16 != 0 {
		l = t
		g = 22
		goto f
	}
	if p&4 != 0 {
		l = t
		g = 20
		goto f
	}
	if p&2048 != 0 {
		goto L
	}
	Z = p & 256
	if Z != 0 {
		goto M
	}
	aa = 4096
N:
	if Z != 0 {
		goto O
	}
	ab = 12
P:
	l = aa
	g = ab
f:
	if l0 == 0 {
		b = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto Q
	}
	z = Fn14153(m, g)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if z == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	j = z
S:
	if l3 == l {
		goto T
	}
	switch l - 4097 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	be = Fn14118(m, l1, d, l3, 9410, c+28)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 <= be {
		goto Y
	}
	al = -1
	if i != 0 {
		b = al
		goto b
	}
	Fn14151(m, j)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = al
	goto b
K:
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8979321, 127, 8400535)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 13, 124, Y, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	b = -1
	goto b
L:
	l = 4098
	g = 30
	goto f
M:
	aa = 4100
	goto N
O:
	ab = 28
	goto P
Q:
	ac = 0
	Fn14152(m, i, ac, ac)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	j = i
	goto S
R:
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8979321, 165, 8400535)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 13, 524301, ad, ad)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b = -1
	goto b
T:
	a0 = Fn14148(m, j, l1, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		b = g
		goto b
	}
	if i == 0 {
		goto Z
	}
aa:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8979321, 177, 8400535)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 13, 524301, ae, ae)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = -1
	goto b
Z:
	Fn14151(m, j)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto aa
g:
	w = Fn15905(m, u+1, 8979321, 229)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	if w == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(an+w))) = uint8(bk)
	bl = Fn14118(m, l1, d, l3, v, c+20)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = g
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	u = f
	v = 9412
	goto g
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if 536870912 <= f {
		goto ac
	}
	ak = f << 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ak
	u = ak
	v = 9409
	goto g
V:
	if !(1073741824 <= f) {
		ah = f << 1
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
		u = ah
		v = 9408
		goto g
	}
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8979321, 192, 8400535)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 13, 151, af, af)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ag = -1
	if i != 0 {
		b = ag
		goto b
	}
	Fn14151(m, j)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = ag
	goto b
ac:
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8979321, 205, 8400535)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 13, 151, ai, ai)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aj = -1
	if i != 0 {
		b = aj
		goto b
	}
	Fn14151(m, j)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = aj
	goto b
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = bg
	v = 9411
	goto g
ab:
	am = -1
	if i != 0 {
		b = am
		goto b
	}
	Fn14151(m, j)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	b = am
	goto b
}
func Fn16147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, aq, J, ar, as, at, au, av, aw, ax, K, ay, q, az, L, aA int32
	var aB, aC, N, aD, aE, aF, aG, aH, O, aI, aJ, d, e, aK, b, aL int32
	var aM, u, c, aN, f, aO, aP, aQ, aR, P, aS, aT, Q, aU, aV, R int32
	var aW, aX, aY, aZ, a0, a1, S, a2, a3, h, a4, T, a5, a6, r, i int32
	var a7, U, a8, a9, s, j, ba, V, bb, bc, v, bd, W, be, bf, g int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, o, X, bq, k, w, br int32
	var bs, bt, x, y, z, Y, Z, aa, A, ab, B, C, ac, D, ad, ae int32
	var bu, E, af, F, ag, ah, bv, l, ai, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, t, bG, bH, bI, bJ, aj, bK, G, ak, al, bL, bM, bN int32
	var am, an, bO, bP, H, bQ, I, n, bR, bS, bT, bU, bV, bW, bX, bY int32
	var p, bZ int32
	var ao int64
	_, _, _, _, _, _, _ = aM, aX, bh, bm, bx, bC, bM
	if l0 != 0 {
		goto e
	}
	if l1 != 0 {
		goto e
	}
	if l2 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8978134, 707, 8792519)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 8, 524550, J, J)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return 0
e:
	if l1 != 0 {
		goto t
	}
u:
	if l2 == 0 {
		goto h
	}
	au = Fn16140(m, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto h
	}
v:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8978134, 714, 8792519)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 8, 102, K, K)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		return 0
	}
a:
	return 0
h:
	if l0 != 0 {
		goto w
	}
	L = Fn14114(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if L != 0 {
		d = L
		goto i
	}
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8978134, 727, 8792519)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 8, 524301, N, N)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 0
t:
	as = Fn16139(m, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto v
	}
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	aK = m.G0
	b = aK - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL != 0 {
		p = e
		goto d
	}
	aM = 25510416
	u = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = u + 1
	if u < 1502 {
		p = e
		goto d
	}
	c = Fn16151(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if c == 0 {
		p = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	f = Fn15905(m, 8, 8978134, 796)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if f == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if aR == 0 {
		goto j
	}
	P = Fn15905(m, 8, 8978134, 799)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P == 0 {
		n = e
		goto b
	}
j:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT != 0 {
		goto x
	}
y:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aV != 0 {
		goto z
	}
A:
	aX = Fn15883(m, 64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn16111(m, 25701664, 10226)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[71]))
	if a1 == 0 {
		goto f
	}
	S = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[72]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if base.B2i32(a3 == 1) == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		r = S
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[73]))
	T = Fn15805(m, a4, h)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if T == 0 {
		r = S
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r = a6
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		s = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	a7 = *(*int32)(unsafe.Add(a, _consts[73]))
	U = Fn15805(m, a7, i)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if U == 0 {
		s = r
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = a9
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		v = s
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	ba = *(*int32)(unsafe.Add(a, _consts[73]))
	V = Fn15805(m, ba, j)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if V == 0 {
		v = s
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	v = bc
m:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	bd = *(*int32)(unsafe.Add(a, _consts[73]))
	W = Fn15805(m, bd, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if W != 0 {
		goto B
	}
	g = v
C:
	if g == 0 {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if X != bq {
		I = 0
		goto n
	}
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w != br {
		l = k
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	x = 0
	if w == x {
		B = x
		goto o
	}
	y = bs
	z = bt
	Y = w
E:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Z == aa {
		goto F
	}
	B = Z - aa
o:
	if B != 0 {
		l = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = 0
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(C == ac) == base.B2i32(D != ac) {
		l = k
		goto c
	}
	if C != 0 {
		goto G
	}
	ad = 9357320
H:
	if D != 0 {
		goto I
	}
	ae = 9357320
J:
	bu = Fn28015(m, ad, ae)
	a = m.M
	if bu != 0 {
		l = k
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(E == af) == base.B2i32(F != af) {
		l = k
		goto c
	}
	if E != 0 {
		goto K
	}
	ag = 9357320
L:
	if F != 0 {
		goto M
	}
	ah = 9357320
N:
	bv = Fn28015(m, ag, ah)
	a = m.M
	l = base.B2i32(bv == 0)
c:
	if l != 0 {
		goto O
	}
	ai = k
P:
	I = ai
n:
	n = I
b:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, bR, 8978134, 858)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, bT, 8978134, 858)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, bV, 8978134, 858)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15908(m, f, 8978134, 858)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14113(m, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	p = n
d:
	m.G0 = b + 32
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	Fn14113(m, d)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	return p
Q:
	aE = Fn16144(m, q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		d = q
		goto i
	}
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8978134, 735, 8792519)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 8, 102, O, O)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14113(m, q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return 0
w:
	q = Fn16138(m, l0, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if q != 0 {
		goto Q
	}
	return 0
x:
	Q = Fn15905(m, 8, 8978134, 801)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if Q == 0 {
		n = e
		goto b
	}
	goto y
z:
	R = Fn15905(m, 8, 8978134, 803)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	if R == 0 {
		n = e
		goto b
	}
	goto A
p:
	Fn15026(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15027(m, 8978134, 845, 8490099)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 8, 524303, H, H)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	I = H
	goto n
R:
	G = t<<2 | b - 4
	ak = t + 1
S:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if al != 0 {
		goto T
	}
q:
	am = 1
	an = ak - am
	if uint32(am) < uint32(an) {
		G = G - 4
		ak = an
		goto S
	}
	goto p
f:
	Fn15026(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15027(m, 8978134, 807, 8490099)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 8, 786704, aj, aj)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	n = e
	goto b
U:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG & -14
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = bH
	goto d
g:
	goto R
B:
	bf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g = bf
	goto C
r:
	if j == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, _consts[73]))
	bx = Fn15803(m, bw, j)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[73]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+56))
	if bA == 0 {
		goto s
	}
	t = 2
	goto g
D:
	if h != 0 {
		goto V
	}
W:
	if i == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, _consts[73]))
	bm = Fn15803(m, bl, i)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[73]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+56))
	if bp == 0 {
		goto r
	}
	t = 1
	goto g
V:
	bg = *(*int32)(unsafe.Add(a, _consts[73]))
	bh = Fn15803(m, bg, h)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[73]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+56))
	if bk != 0 {
		goto p
	}
	goto W
F:
	A = 1
	ab = Y - A
	if ab != 0 {
		y = y + A
		z = z + A
		Y = ab
		goto E
	}
	B = x
	goto o
G:
	ad = C
	goto H
I:
	ae = D
	goto J
K:
	ag = E
	goto L
M:
	ah = F
	goto N
O:
	ai = X
	goto P
s:
	bB = *(*int32)(unsafe.Add(a, _consts[73]))
	bC = Fn15803(m, bB, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, _consts[73]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	if bF == 0 {
		goto U
	}
	t = 3
	goto g
T:
	bL = *(*int32)(unsafe.Add(a, _consts[73]))
	bM = Fn15804(m, bL, al)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn17248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, a0, s, t, a1, a2, a3, a4, af, k, I, ag, J, K, L, N int32
	var O, ah, a5, a6, l, ai, aj, P, ak, Q, a7, a8, n, o, b, c int32
	var al, R, am, an, S, T, U, u, V, ao, a9, v, ap, aq, ar, ba int32
	var bb, as, bc, bd, W, w, at, be, bf, e, p, x, au, av, bg, bh int32
	var aw, y, bi, f, ax, z, A, bj, B, bk, ay, bl, bm, bn, bo, az int32
	var bp, bq, g, X, C, Y, Z, D, aA, br, bs, h, i, aB, aC, bt int32
	var q, E, F, bu, bv, aD, bw, bx, by, bz, aE, bA, bB, aF, aG, aa int32
	var ab, ac, aH, r, aI, bC, aJ, ad, aK, aL, j, aM, aN, aO, aP, aQ int32
	var bD, bE, aR, aS, bF, bG, G, aT, H, ae, aU, bH, bI, d, aV, aW int32
	var bJ int32
	var bK, aX, bL, bM, aY int64
	aZ = m.G0
	m.G0 = aZ - 32
	a0 = m.G0
	if a0 < 0 {
		goto d
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aX = bK + base.I64_extend_i32_u(l3)
	if uint64(aX) <= 68719476704 {
		goto e
	}
	aV = -1
f:
	aW = aV
g:
	bJ = m.G0
	m.G0 = bJ + 32
	return aW
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aX
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if a1 == 0 {
		goto h
	}
	if l3 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+388)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+380)) = bM
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aY
	k = 16
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = k & 15
	if ag == 0 {
		goto k
	}
	if l3 == 0 {
		d = k
		goto b
	}
	J = l1
	K = l2
	L = l3
	N = ag
	O = k
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(O+(l0+380)))) = uint8(ah)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(N+(l0+16)))))
	a6 = ah ^ a5
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(a6)
	l = 1
	ai = L - l
	aj = K + l
	P = O + l
	ak = J + l
	Q = (N + l) & 15
	if Q == 0 {
		goto m
	}
	if L != 1 {
		J = ak
		K = aj
		L = ai
		N = Q
		O = P
		goto l
	}
m:
	if Q != 0 {
		d = P
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[a7].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, P)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = ak
	o = aj
	b = 0
	c = ai
n:
	al = 8
	R = int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(al)%32)) ^ base.I32_rotr(I, al)
	if (n|o)&3 != 0 {
		goto o
	}
	if b == 0 {
		e = b
		goto c
	}
	if uint32(c) < 16 {
		e = b
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[be].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, l0+380, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = 0
c:
	if 3072 <= uint32(c) {
		goto p
	}
	C = n
	Y = o
	Z = R
	D = c
q:
	aA = D & 4080
	if aA != 0 {
		goto r
	}
	ab = C
	ac = Y
	aH = Z
	r = D
s:
	if r == 0 {
		d = e
		goto b
	}
	aI = l0 + 16
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, l0, aI, s)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aJ = 1
	ad = aH + aJ
	aK = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((ad^base.I32_rotr(ad, int32(16)))&-16711936)>>(uint(aK)%32)) ^ base.I32_rotr(ad, aK)
	aL = 0
	if r != aJ {
		goto t
	}
	H = aL
	ae = e
u:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ab+H))))
	*(*uint8)(unsafe.Add(a, uint32(l0+380+ae))) = uint8(aU)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(H+aI))))
	bI = aU ^ bH
	*(*uint8)(unsafe.Add(a, uint32(ac+H))) = uint8(bI)
	d = ae + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = d
	aV = 0
	goto f
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	k = a2
	goto j
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.T0[a3].(func(*base.Module, int32, int32))(m, l0 - -64, l0+96)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		af = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+368)) = af
		aW = af
		goto g
	}
a:
	return 0
k:
	n = l1
	o = l2
	b = k
	c = l3
	goto n
o:
	if c == 0 {
		d = b
		goto b
	}
	am = l0 + 380
	an = l0 + 16
	S = n
	T = o
	U = R
	u = 0
	V = b
	ao = c
v:
	if u == 0 {
		goto w
	}
	aq = U
x:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(V+am))) = uint8(ar)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(u+an))))
	bb = ar ^ ba
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bb)
	as = V + 1
	if as == 48 {
		goto y
	}
	W = as
z:
	w = 1
	at = ao - w
	if at != 0 {
		S = S + w
		T = T + w
		U = aq
		u = (u + w) & 15
		V = W
		ao = at
		goto v
	}
	d = W
	goto b
w:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, l0, an, s)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	v = U + 1
	ap = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(ap)%32)) ^ base.I32_rotr(v, ap)
	aq = v
	goto x
y:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[bc].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, am, 48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	W = 0
	goto z
p:
	p = n
	x = o
	au = R
	av = c
A:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[bg].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, p, 3072)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aw = au
	y = 0
B:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, s)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = aw + 1
	ax = 16
	z = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((f^base.I32_rotr(f, ax))&-16711936)>>(uint(z)%32)) ^ base.I32_rotr(f, z)
	A = y + x
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = y + p
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bj ^ bk
	ay = 4
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(B+ay)))
	*(*int32)(unsafe.Add(a, uint32(A+ay))) = bl ^ bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(A+z))) = bn ^ bo
	az = 12
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(B+az)))
	*(*int32)(unsafe.Add(a, uint32(A+az))) = bp ^ bq
	g = y + ax
	if g != 3072 {
		aw = f
		y = g
		goto B
	}
	X = av - 3072
	if 3071 < uint32(X) {
		p = g + p
		x = g + x
		au = f
		av = X
		goto A
	}
	C = g + p
	Y = g + x
	Z = f
	D = X
	goto q
r:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.T0[br].(func(*base.Module, int32, int32, int32, int32))(m, l0 - -64, l0+96, C, aA)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	h = C
	i = Y
	aB = Z
	aC = D
C:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, l0, l0+16, s)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = aB + 1
	E = 16
	F = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((q^base.I32_rotr(q, E))&-16711936)>>(uint(F)%32)) ^ base.I32_rotr(q, F)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bu ^ bv
	aD = 4
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(h+aD)))
	*(*int32)(unsafe.Add(a, uint32(i+aD))) = bw ^ bx
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(h+F)))
	*(*int32)(unsafe.Add(a, uint32(i+F))) = by ^ bz
	aE = 12
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(h+aE)))
	*(*int32)(unsafe.Add(a, uint32(i+aE))) = bA ^ bB
	aF = h + E
	aG = i + E
	aa = aC - E
	if 15 < uint32(aa) {
		h = aF
		i = aG
		aB = q
		aC = aa
		goto C
	}
	ab = aF
	ac = aG
	aH = q
	r = aa
	goto s
t:
	j = aL
D:
	aM = j + (l0 + e)
	aN = ab + j
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM+380))) = uint8(aO)
	aP = ac + j
	aQ = l0 + j
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	bE = aO ^ bD
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bE)
	aR = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aR))))
	*(*uint8)(unsafe.Add(a, uint32(aM+381))) = uint8(aS)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+17))))
	bG = aS ^ bF
	*(*uint8)(unsafe.Add(a, uint32(aP+aR))) = uint8(bG)
	G = j + 2
	if r&-2 != G {
		j = G
		goto D
	}
	aT = G + e
	if r&1 == 0 {
		d = aT
		goto b
	}
	H = G
	ae = aT
	goto u
}
func Fn19231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, ac, I, Q, R, H, G, b, c, d, e, f, g, h, i, j int32
	var k, l, n, o, p, q, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, S, aF, aG, aH, T, U, aI, O, aJ, aK, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, V, W, aL, aM, aN int32
	var X, Y, aO, Z, aP, aQ, aR, aa, P, ab, aS, aT, aU, aV, aW, aX int32
	var N, aY, K, aZ, a0, a1, L int32
	J = 0
	ac = m.G0
	I = ac - 80
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = J
	if l0 == J {
		L = J
		goto d
	}
	Q = 0
	base.MemoryFill(m, I+12, Q, int32(68))
	if l1 == Q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		goto f
	}
	H = l1
	G = R
	b = J
	c = J
	d = J
	e = J
	f = J
	g = J
	h = J
	i = J
	j = J
	k = J
	l = J
	n = J
	o = J
	p = J
	q = J
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch ad - 99 {
	case 0:
		goto k
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
	case 10:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	case 18:
		goto o
	}
a:
	V = H + 20
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		H = V
		G = W
		b = r
		c = s
		d = t
		e = u
		f = v
		g = w
		h = x
		i = y
		j = z
		k = A
		l = B
		n = C
		o = D
		p = E
		q = F
		goto j
	}
f:
	aL = Fn19212(m, l0, I+12, l1, I+8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	if aL == 0 {
		L = J
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aN != 0 {
		L = 1
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Y != 0 {
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(I)+72))
	if Z == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(X)+24))
	aQ = Fn15976(m, Z, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ != 0 {
		goto g
	}
	N = 0
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY == 0 {
		L = N
		goto d
	}
	L = N
d:
	m.G0 = I + 80
	return L
b:
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	Fn15027(m, 8966553, K, 8613445)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	Fn15028(m, 57, 252, 8909657, I)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	L = J
	goto d
o:
	aK = Fn28015(m, 8652136, G+1)
	a = m.M
	if aK != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if q != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = H
	goto a
n:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if aG != 116 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	switch aH - 97 {
	case 0:
		goto s
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 17:
		goto t
	}
m:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if at != 101 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if au != 115 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if av != 101 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aw != 101 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if ax != 100 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if ay != 95 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(G)+7)))
	switch az - 99 {
	case 0:
		goto u
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 15:
		goto v
	case 17:
		goto w
	}
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	switch af - 97 {
	case 0:
		goto x
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 8:
		goto y
	}
k:
	ae = Fn28015(m, 8608071, G+1)
	a = m.M
	if ae != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+68)) = H
		r = H
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 76
	goto b
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if ao != 110 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if ap != 95 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	switch aq - 101 {
	case 0:
		goto z
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 9:
		goto A
	}
x:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if ag != 120 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if ah != 95 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	switch ai - 97 {
	case 0:
		goto B
	default:
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	case 4:
		goto C
	case 13:
		goto D
	case 15:
		goto E
	case 17:
	}
	an = Fn28015(m, 8444930, G+5)
	a = m.M
	if an != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if g != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = H
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
E:
	am = Fn28015(m, 8686572, G+5)
	a = m.M
	if am != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if f != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = H
	r = b
	s = c
	t = d
	u = e
	v = H
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
D:
	al = Fn28015(m, 8686738, G+5)
	a = m.M
	if al != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if e != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = H
	r = b
	s = c
	t = d
	u = H
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
C:
	ak = Fn28015(m, 8686204, G+5)
	a = m.M
	if ak != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if d != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = H
	r = b
	s = c
	t = H
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
B:
	aj = Fn28015(m, 8686631, G+5)
	a = m.M
	if aj != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+44)) = H
		r = b
		s = H
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 116
	goto b
I:
	K = 127
	goto b
H:
	K = 138
	goto b
G:
	K = 149
	goto b
F:
	K = 160
	goto b
A:
	as = Fn28015(m, 8686738, G+5)
	a = m.M
	if as != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if i != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = H
	z = j
	A = k
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
z:
	ar = Fn28015(m, 8686204, G+5)
	a = m.M
	if ar != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+24)) = H
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = H
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 186
	goto b
J:
	K = 197
	goto b
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aC != 105 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if aD != 109 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+10)))
	if aE != 101 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(G)+11)))
	if S != 0 {
		goto K
	}
	if n != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = H
	D = o
	E = p
	F = q
	goto a
v:
	aB = Fn28015(m, 8501345, G+8)
	a = m.M
	if aB != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if k != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = H
	B = l
	C = n
	D = o
	E = p
	F = q
	goto a
u:
	aA = Fn28015(m, 8599124, G+8)
	a = m.M
	if aA != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+48)) = H
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = H
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 240
	goto b
M:
	K = 251
	goto b
K:
	if S != 95 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	aF = Fn28015(m, 8716105, G+12)
	a = m.M
	if aF != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+60)) = H
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = H
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	K = 278
	goto b
L:
	K = 287
	goto b
t:
	aJ = Fn28015(m, 8738237, G+3)
	a = m.M
	if aJ != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if p != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = o
	E = H
	F = q
	goto a
s:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if T != 116 {
		goto O
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if U != 101 {
		goto P
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	O = aI
h:
	if O != 0 {
		r = b
		s = c
		t = d
		u = e
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		B = l
		C = n
		D = o
		E = p
		F = q
		goto a
	}
	if o != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	r = b
	s = c
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	z = j
	A = k
	B = l
	C = n
	D = H
	E = p
	F = q
	goto a
O:
	O = 116 - T
	goto h
P:
	O = 101 - U
	goto h
Q:
	K = 316
	goto b
N:
	K = 327
	goto b
r:
	K = 340
	goto b
c:
	return 0
p:
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if base.B2i32(aO == 1) == 0 {
		L = 0
		goto d
	}
	goto q
g:
	aa = *(*int32)(unsafe.Add(a, uint32(I)+68))
	if aa != 0 {
		goto R
	}
i:
	aW = Fn19211(m, l0, I+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	N = aW
	goto e
R:
	P = 0
	ab = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ab == P {
		N = P
		goto e
	}
	aS = Fn15175(m, ab)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	aU = Fn15994(m, aa, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if aU == 0 {
		N = P
		goto e
	}
	goto i
	goto i
}
func Fn20119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, aM, s, aN, aO, d, e, aP, aQ, aR, aS, x, aT, K, L, N int32
	var O, C, y, aU, aV, P, aW, D, Q, R, S, aX, T, U, f, V int32
	var aY, aZ, W, a0, X, a1, a2, Y, E, a3, Z, t, a4, a5, aa, F int32
	var ab, G, ac, H, ad, I, a6, a7, ae, af, u, ag, ah, ai, aj, ak int32
	var al, b, am, z, A, an, ao, ap, aq, v, ar, as, at, au, av, aw int32
	var c, ax, g, ay, az, a8, aA, a9, ba int32
	var o, h, aB, k, i, aC, l, j, aD, w, n, aE, aF, aG, aH, p int64
	var aI, q, aJ, r, aK, B, aL int64
	_, _, _, _ = aZ, a0, a2, a3
	J = 0
	aM = m.G0
	s = aM - 16
	m.G0 = s
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aN
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = J
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aO
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+216)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn20132(m, l0, s+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	K = 0
	L = x + aS
	N = -8
	O = (aR*20 + 4) & N
	C = L + base.B2i32(x == K)&base.B2i32(K < L)
	y = O + aQ
	o = base.I64_extend_i32_s((aP - O) & N)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if aU != 0 {
		goto j
	}
	P = J
k:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	D = P | aW&-33
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(D)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+219)))
	if Q != 0 {
		goto l
	}
	f = C
	V = D
m:
	aY = V & 65532
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(aY)
	h = base.I64_extend_i32_u(f * 40)
	aB = o - h
	aZ = base.B2i32(o < h)
	if o < h {
		goto n
	}
	W = y + base.I32_wrap_i64(aB)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = W
	if o < h {
		goto p
	}
	k = aB
q:
	i = base.I64_extend_i32_u(e * 40)
	aC = k - i
	a0 = base.B2i32(k < i)
	if k < i {
		goto r
	}
	X = y + base.I32_wrap_i64(aC)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = X
	if k < i {
		goto t
	}
	l = aC
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = (base.I64_extend_i32_u(a1<<2) + 4) & 8589934584
	aD = l - j
	a2 = base.B2i32(l < j)
	if l < j {
		goto v
	}
	Y = y + base.I32_wrap_i64(aD)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = Y
	if l < j {
		goto x
	}
	w = aD
y:
	E = x << 2
	n = (base.I64_extend_i32_u(E) + 4) & 8589934584
	a3 = base.B2i32(w < n)
	if w < n {
		goto z
	}
	Z = y + base.I32_wrap_i64(w-n)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = Z
	if k < i {
		goto B
	}
	aE = 0
C:
	if o < h {
		goto D
	}
	aF = 0
E:
	if l < j {
		goto F
	}
	aG = 0
G:
	if w < n {
		goto H
	}
	aH = 0
I:
	p = aE + aF + aG + aH
	if p != 0 {
		goto J
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a6 == 0 {
		goto b
	}
K:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(a7)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
c:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+151)) = uint8(a9)
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aL
	ba = 65282
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(ba)
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA
	m.G0 = s + 16
	return
a:
	return
j:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+27)))
	P = aV << 4 & 32
	goto k
l:
	R = 12
	S = Q << 2 & R
	aX = S ^ R
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(aX)
	T = 10
	if C <= T {
		goto L
	}
	U = C
M:
	f = U
	V = D&-13 | S
	goto m
L:
	U = T
	goto M
n:
	W = 0
	goto o
p:
	k = o
	goto q
r:
	X = 0
	goto s
t:
	l = k
	goto u
v:
	Y = 0
	goto w
x:
	w = l
	goto y
z:
	Z = 0
	goto A
b:
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	if e <= 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e&3 == 0 {
		goto N
	}
	af = e & 3
	u = ae
	ag = af
O:
	*(*int32)(unsafe.Add(a, uint32(u+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+20))) = d
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(u+16))) = uint16(ah)
	ai = u + 40
	aj = ag - ah
	if aj != 0 {
		u = ai
		ag = aj
		goto O
	}
	ak = ai
	al = e - af
P:
	if uint32(e) < 4 {
		goto d
	}
	b = ak
	am = al + 4
Q:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b+144))) = z
	*(*int32)(unsafe.Add(a, uint32(b+140))) = d
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(b+136))) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b+104))) = z
	*(*int32)(unsafe.Add(a, uint32(b+100))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+96))) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = z
	*(*int32)(unsafe.Add(a, uint32(b+60))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+56))) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b+24))) = z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(A)
	an = 4
	ao = am - an
	if an < ao {
		b = b + 160
		am = ao
		goto Q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f <= 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aq = f & 3
	if aq == 0 {
		goto R
	}
	v = ap
	ar = aq
S:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(v+24))) = as
	*(*int32)(unsafe.Add(a, uint32(v+20))) = d
	*(*uint16)(unsafe.Add(a, uint32(v+16))) = uint16(as)
	at = v + 40
	au = ar - 1
	if au != 0 {
		v = at
		ar = au
		goto S
	}
	av = at
	aw = f & -4
T:
	if uint32(f) < 4 {
		goto e
	}
	c = av
	ax = aw + 4
U:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c+144))) = g
	*(*int32)(unsafe.Add(a, uint32(c+140))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+136))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c+104))) = g
	*(*int32)(unsafe.Add(a, uint32(c+100))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+96))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = g
	*(*int32)(unsafe.Add(a, uint32(c+60))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+56))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c+24))) = g
	*(*int32)(unsafe.Add(a, uint32(c+20))) = d
	*(*uint16)(unsafe.Add(a, uint32(c+16))) = uint16(g)
	ay = 4
	az = ax - ay
	if ay < az {
		c = c + 160
		ax = az
		goto U
	}
e:
	if E == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	base.MemoryFill(m, a8, int32(0), E)
	goto c
B:
	aE = i
	goto C
D:
	aF = h
	goto E
F:
	aG = j
	goto G
H:
	aH = n
	goto I
J:
	t = Fn19943(m, d, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = t
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a5 != 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aa != 0 {
		F = aa
		q = p
		goto f
	}
	if uint64(p) < uint64(h) {
		F = 0
		q = p
		goto f
	}
	aI = p - h
	F = t + base.I32_wrap_i64(aI)
	q = aI
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ab != 0 {
		G = ab
		r = q
		goto g
	}
	if uint64(q) < uint64(i) {
		G = 0
		r = q
		goto g
	}
	aJ = q - i
	G = t + base.I32_wrap_i64(aJ)
	r = aJ
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = G
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ac != 0 {
		H = ac
		B = r
		goto h
	}
	if r < j {
		H = 0
		B = r
		goto h
	}
	aK = r - j
	H = t + base.I32_wrap_i64(aK)
	B = aK
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = H
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ad != 0 {
		I = ad
		goto i
	}
	if B < n {
		I = 0
		goto i
	}
	I = t + base.I32_wrap_i64(B-n)
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = I
	goto b
N:
	ak = ae
	al = e
	goto P
R:
	av = ap
	aw = f
	goto T
}
func Fn20154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, f, aI, h, k, N, aJ, aK, x, O, aL, P, aM, Q, aN, R int32
	var aO, aP, aQ, aR, l, t, y, aS, S, aT, aU, i, n, u, b, aV int32
	var aW, aX, aY, j, T, aZ, a0, z, U, p, A, a1, B, C, D, E int32
	var V, a2, W, X, a3, a4, Y, a5, a6, Z, aa, a7, a8, a9, ba, ab int32
	var bb, bc, bd, be, ac, bf, bg, bh, bi, bj, F, ad, ae, bk, bl, bm int32
	var bn, bo, c, bp, af, bq, br, o, bs, bt, bu, bv, G, bw, ag, ah int32
	var bx, H, ai, aj, v, by, ak, I, J, al, am, K, an, ao, ap, aq int32
	var bz, ar, as, at, bA, au, bB, bC, q, bD, bE, bF, bG, bH, d, e int32
	var av, bI, bJ, bK, bL, aw, bM, ax, bN, ay, az, r, bO, aA, bP, w int32
	var L, s, bQ, aB, aC, aD, aE, aF, bR, aG, aH int64
	var bS float64
	_, _, _, _ = aO, bc, bg, bB
	g = l2
	f = 0
	aI = m.G0
	h = aI - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = f
	k = l1
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch N - 173 {
	case 0, 8:
		goto o
	default:
		x = N
	case 3:
		goto p
	}
q:
	O = x & 255
	if O != 174 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch t - 154 {
	case 0, 2:
		goto s
	default:
	}
t:
	bn = Fn20154(m, l0, l, g, l3, h+28)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bn != 0 {
		d = c
		e = f
		goto b
	}
	if c == 0 {
		d = c
		e = f
		goto b
	}
	Fn20353(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if af&8 != 0 {
		goto u
	}
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	if aH == int64(-9223372036854775807-1) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0 - aH
i:
	Fn20312(m, c, base.I32_extend8_s(l3), g)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = c
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	w = e
f:
	m.G0 = h + 32
	return w
p:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	x = aK
	goto q
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	k = aJ
	goto n
j:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if bI != 0 {
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bJ != 0 {
		goto c
	}
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < bL {
		goto w
	}
x:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(aw)
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = bM + 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if ax == aw {
		goto c
	}
	Fn19984(m, ax, 8397351, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = 7
	az = *(*int32)(unsafe.Add(a, uint32(ay)+168))
	if az == 0 {
		goto c
	}
	r = az
y:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 7
	bO = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = bO + 1
	aA = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if aA != 0 {
		r = aA
		goto y
	}
c:
	Fn20047(m, av)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	w = 7
	goto f
g:
	av = 0
	goto j
z:
	q = Fn19999(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if q == 0 {
		goto A
	}
	bE = 4
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+4)))
	*(*int64)(unsafe.Add(a, uint32(q))) = base.I64_extend_i32_u(base.B2i32(bG == 0))
	Fn20312(m, q, base.I32_extend8_s(l3), g)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d = q
	e = f
	goto b
B:
	G = Fn19999(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = 2
	bx = Fn28022(m, ag+ah)
	a = m.M
	H = bx & 1073741823
	ai = 1
	aj = base.I32_div_s(H-ai, ah)
	v = Fn19943(m, l0, base.I64_extend_i32_u(aj+ai))
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if v != 0 {
		goto C
	}
D:
	au = 0
	bB = Fn19988(m, G, v, base.I64_extend_i32_u(aj), au, 14054)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = G
	e = au
	goto b
E:
	o = Fn19999(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if bt&144 != 0 {
		goto F
	}
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bv)
	d = o
	e = f
	goto b
d:
	switch n&255 - 118 {
	case 0, 36, 38:
		goto G
	default:
		d = 0
		e = f
		goto b
	case 4:
		goto E
	case 37:
		goto B
	case 53:
		goto z
	}
r:
	if O != 36 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = Fn20481(m, aL, 0)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = Fn20154(m, l0, aM, g, P, l4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if R == 0 {
		w = Q
		goto f
	}
	aO = Fn20313(m, R, P, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn20312(m, aQ, base.I32_extend8_s(l3), g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	w = Q
	goto f
H:
	i = k
	n = x
	s = 1
	u = 9357320
	goto d
a:
	return 0
s:
	y = 9227324
	L = -1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if aS&8 != 0 {
		i = l
		n = t
		s = L
		u = y
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aT != 48 {
		i = l
		n = t
		s = L
		u = y
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if aU&223 == 88 {
		goto t
	}
	i = l
	n = t
	s = L
	u = y
	goto d
G:
	b = Fn19999(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if aW&8 != 0 {
		goto I
	}
	if n&255 != 156 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = h + 16
	aC = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aZ != 48 {
		goto l
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if a0|32 != 120 {
		goto l
	}
	z = 1
J:
	U = 1
	p = z + U
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+z+U))))
	if A == 48 {
		z = p
		goto J
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[74]))))
	if a1&8 == 0 {
		goto K
	}
	B = A
	C = p
	aD = aC
L:
	D = 1
	aE = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(B<<(uint(D)%32)))>>7)&9+B)&15) | aD<<4
	E = C + D
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j+C+D))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[74]))))
	if a2&8 != 0 {
		B = V
		C = E
		aD = aE
		goto L
	}
	W = E
	aF = aE
	X = j + E
M:
	*(*int64)(unsafe.Add(a, uint32(T))) = aF
	if 16 < W-p {
		Z = 2
		goto m
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aa = base.B2i32(a3 != 0)
N:
	if aa != 0 {
		goto k
	}
	bR = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aG = bR * s
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if a7&144 != 0 {
		goto O
	}
	a9 = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
e:
	if l3 == 65 {
		goto P
	}
	Fn20312(m, b, base.I32_extend8_s(l3), 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
h:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if F&44 != 0 {
		goto Q
	}
	ae = F
R:
	if g == 1 {
		d = b
		e = f
		goto b
	}
	if ae&2 == 0 {
		goto S
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if g == bk {
		d = b
		e = f
		goto b
	}
	bl = Fn20065(m, b, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	d = b
	e = bl
	goto b
T:
	be = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(be)
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	goto e
I:
	bQ = int64(*(*int32)(unsafe.Add(a, uint32(i)+8)))
	aB = s * bQ
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aX&144 == 0 {
		goto T
	}
	Fn19987(m, b, aB)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
k:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	ab = Fn20114(m, l0, 8559703, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ab == 0 {
		av = b
		goto j
	}
	bc = Fn19988(m, b, ab, -1, 1, 14054)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
m:
	aa = Z
	goto N
l:
	a4 = Fn28029(m, j, 9160106)
	a = m.M
	Y = a4 & 1073741823
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+Y))))
	a6 = Fn20109(m, j, T, Y+base.B2i32(a5 != 0), 1)
	a = m.M
	Z = a6
	goto m
K:
	W = p
	aF = aC
	X = j + p
	goto M
O:
	Fn19987(m, b, aG)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto e
P:
	ac = n & 255
	if ac == 154 {
		goto U
	}
	if ac != 156 {
		goto h
	}
	Fn20312(m, b, 67, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto h
U:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bg = Fn20188(m, bf, b)
	a = m.M
	bh = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bh)
	goto h
Q:
	ad = F & 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ad)
	ae = ad
	goto R
S:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(g)
	d = b
	e = f
	goto b
u:
	bS = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_neg(bS)
	goto i
v:
	*(*int64)(unsafe.Add(a, uint32(c))) = 4890909195324358656
	bq = af&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bq)
	goto i
F:
	Fn19989(m, o)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = o
	e = f
	goto b
C:
	ak = 0
	if 3 <= uint32(H) {
		goto V
	}
	at = ak
W:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(at+v))) = uint8(bA)
	goto D
V:
	I = ak
	J = 0
X:
	al = ag + J
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	K = 1
	an = 7
	ao = 9
	ap = 2
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(al+ap))))
	bz = (int32(uint32(base.I32_extend8_s(am<<(uint(K)%32)))>>(uint(an)%32))&ao+am)&15 | (int32(uint32(base.I32_extend8_s(aq<<(uint(K)%32)))>>(uint(an)%32))&ao+aq)<<4
	*(*uint8)(unsafe.Add(a, uint32(I+v))) = uint8(bz)
	ar = I + K
	as = J + ap
	if as < H-2 {
		I = ar
		J = as
		goto X
	}
	at = ar
	goto W
A:
	d = 0
	e = f
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto x
}
func Fn20323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, ab, c, f, ac, ad, u, ae, v, w, af, j, x, ag, ah int32
	var ai, aj, d, y, ak, z, al, A, am, B, n, o, an, C, ao, ap int32
	var aq, D, E, ar, as, F, at, G, g, H, I, au, av, aw, e, J int32
	var ax, K, ay, az, aA, L, N, aB, aC, aD, O, aE, P, Q, aF, aG int32
	var R, S, aH, p, T, q, U, aI, aJ, aK, V, W, aL, aM, k, r int32
	var X, Y, h, aN, l, aO, aP, aQ, s, t, aR, i, aS, Z, aT int32
	aa = m.G0
	b = aa - 224
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l2 == 0 {
		i = l3
		goto c
	}
	c = l2
	f = l3
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		i = f
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ad) <= uint32(c-1) {
		goto o
	}
	u = int32(1) << (uint(c&7) % 32)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = ae + int32(uint32(c)>>3)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if u&w != 0 {
		goto p
	}
	af = int32(int64(u) | int64(w))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(af)
	j = f - 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+220))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, c, b+212, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if l1 != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	if aH == 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	T = 8
	q = int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(T)%32)) ^ base.I32_rotr(p, T)
	U = Fn20275(m, S, q, b+223, b+216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	switch U {
	case 0:
		goto s
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto t
	default:
	}
	if U != 3082 {
		goto d
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aJ != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Fn20324(m, l0, 8430433, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
b:
	k = j
i:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	X = 8
	Y = int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(X)%32)) ^ base.I32_rotr(r, X)
	h = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if h == 0 {
		goto j
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if aN&32 != 0 {
		goto u
	}
	Fn19977(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	if Y != 0 {
		c = Y
		f = k
		goto n
	}
	i = k
c:
	if i == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab != aS {
		goto k
	}
	if l1 != 0 {
		goto v
	}
	Z = 8736457
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3 - i
	Fn20324(m, l0, 8432855, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	m.G0 = b + 224
	return
x:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	Fn20324(m, l0, s, b+208)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	i = t
	goto c
e:
	goto x
o:
	s = 8431751
	t = f
	goto e
p:
	s = 8432702
	t = f
	goto e
a:
	return
q:
	s = 8432680
	t = j
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn20324(m, l0, 8432779, b - -64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = f - 2
	goto i
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	z = ak << 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	A = al << 16
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = am << 24
	n = y | (z | (A | B))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if an != 0 {
		goto z
	}
	F = o
A:
	at = *(*int32)(unsafe.Add(a, uint32(F)+40))
	G = 2
	if uint32(int32(uint32(at)>>(uint(G)%32))-G) < uint32(n) {
		goto y
	}
	if 0 < n {
		goto B
	}
C:
	k = j - n
	goto i
z:
	C = Fn20275(m, o, c, b+223, b+216)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	switch C {
	case 0:
		goto D
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto E
	default:
	}
	if C != 3082 {
		goto f
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ap != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	Fn20324(m, l0, 8430433, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = as
	goto A
D:
	D = *(*int32)(unsafe.Add(a, uint32(b)+216))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if base.B2i32(D == 0)&base.B2i32(E == 2) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	Fn20324(m, l0, 9230191, b+176)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto l
B:
	g = d + 11
	H = A + B + z + y
F:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	e = I | (au<<16 | av<<24 | aw<<8)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if ax == 0 {
		goto g
	}
	K = Fn20275(m, J, e, b+223, b+216)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	switch K {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6:
		goto h
	case 7:
		goto H
	default:
	}
	if K != 3082 {
		goto h
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if az != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	Fn20324(m, l0, 8430433, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aC) <= uint32(e-1) {
		goto I
	}
	O = int32(1) << (uint(I&7) % 32)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = aE + int32(uint32(e)>>3)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if O&Q != 0 {
		goto J
	}
	aG = int32(int64(O) | int64(Q))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aG)
m:
	R = H - 1
	if R != 0 {
		g = g + 4
		H = R
		goto F
	}
	goto C
G:
	L = *(*int32)(unsafe.Add(a, uint32(b)+216))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	if base.B2i32(L == 0)&base.B2i32(N == 2) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	Fn20324(m, l0, 9230191, b+128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	Fn20324(m, l0, 8431751, b+96)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto m
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	Fn20324(m, l0, 8432702, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto m
s:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if base.B2i32(V == 4)&base.B2i32(W == c) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	Fn20324(m, l0, 9230191, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l)+128))
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = aP - 1
	goto j
v:
	Z = 8774738
	goto w
}
func Fn20329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, P, at, Q, t, au, av, R, aw, ax, B, S, T, ay int32
	var U, h, u, C, V, az, aA, aB, W, aC, aD, X, Y, aE, aF, Z int32
	var i, D, aG, aa, E, ab, ac, aH, aI, F, ad, n, aJ, v, aK, aL int32
	var aM, ae, aN, af, aO, G, g, aP, aQ, ag, ah, aR, ai, aj, ak, aS int32
	var aT, aU, aV, al, aW, aX, am, aY, H, aZ, I, a0, a1, an, j, a2 int32
	var w, o, a3, x, a4, a5, a6, p, a7, q, a8, y, a9, ba, bb, J int32
	var bc, bd, e, K, z, r, k, be, bf, ao, L, s, bg, ap, bh, bi int32
	var bj, N, bk, bl, O, aq, ar, bm, bn, l, bo, A, bp, bq, br, bs int32
	var as, bt, d int32
	_ = bk
	f = m.G0
	b = f + -64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if at != 0 {
		goto g
	}
	J = Fn20276(m, c, f+-8, f+-12, 1, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	if J != 0 {
		d = J
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = bd
h:
	if l2&1 != 0 {
		goto i
	}
	K = 10
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+56))
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if be&12 == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ao = bf - z
	if ao == 0 {
		goto c
	}
	base.MemoryFill(m, z+r, int32(0), ao)
c:
	L = 0
	s = z + r
	*(*uint8)(unsafe.Add(a, uint32(s)+7)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(s)+1)) = L
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(K)
	bg = *(*int32)(unsafe.Add(a, uint32(k)+40))
	ap = 8
	bh = int32(uint32(bg) >> (uint(ap) % 32))
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(k)+40))
	N = z + ap
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = (bj - N) & 65535
	bk = Fn20263(m, e, K)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = r + N
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(O)
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(O)
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = r + ar
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = r + bm
	bn = ar - aq
	*(*uint16)(unsafe.Add(a, uint32(e)+26)) = uint16(bn)
	l = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if l == O {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if bo&32 != 0 {
		goto k
	}
	Fn19977(m, l)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
d:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bs
	d = L
b:
	m.G0 = b - -64
	return d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 83313
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	as = 11
	Fn19918(m, as, 9006668, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	d = as
	goto b
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+56))
	B = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	S = 8
	T = int32(uint32((B^base.I32_rotr(B, int32(16)))&-16711936)>>(uint(S)%32)) ^ base.I32_rotr(B, S)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(ay) < uint32(T) {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[75]))
	h = T
e:
	u = h + 1
	if 2 <= uint32(u) {
		goto o
	}
	Y = 0
p:
	if Y == u {
		h = u
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = base.I32_div_u_s(U, aE)
	if h == aF {
		h = u
		goto e
	}
	Z = 1
	i = h + Z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	D = Fn20276(m, c, f+-24, f+-20, i, Z)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	if D != 0 {
		d = D
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h != aa-1 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	j = an
r:
	Fn20285(m, c, i, 1, 0, f+-16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if w != 0 {
		goto s
	}
	p = Fn20010(m, l0, 4, i)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	if p == 0 {
		e = j
		goto h
	}
	if j == 0 {
		d = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+72))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+28)))
	if a8&32 != 0 {
		goto t
	}
	Fn19977(m, q)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = p
	goto b
m:
	t = Q
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	av = au & 251
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(av)
	R = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if R != 0 {
		t = R
		goto u
	}
	goto n
o:
	C = 1
	V = h - C
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aA = base.I32_div_u_s(az, int32(5))
	aB = base.I32_rem_u_s(V, aA+C)
	W = V - aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aD = base.I32_div_u_s(U, aC)
	if W+C == aD {
		goto v
	}
	X = 2
w:
	Y = X + W
	goto p
v:
	X = 3
	goto w
a:
	return 0
q:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab != 0 {
		goto x
	}
	F = E
y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if aJ&32 != 0 {
		goto z
	}
	Fn19977(m, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	if F != 0 {
		d = F
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+220))
	af = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, ae, i, f+-4, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if af != 0 {
		d = af
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h != aP-1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ah = Fn20275(m, c, i, f+-25, f+-32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	aj = 1
	if uint32((ai-aj)&255) <= uint32(aj) {
		goto C
	}
	if ah != 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = Fn20278(m, c, g, ai&255, aV, aa, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn20277(m, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if al != 0 {
		d = al
		goto b
	}
	am = Fn20240(m, c, i, f+-8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if am != 0 {
		d = am
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+72))
	I = Fn20023(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	if I == 0 {
		j = H
		goto r
	}
	Fn20277(m, H)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = I
	goto b
x:
	ac = 0
	aH = Fn20035(m, ab, ac, ac)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	F = aH
	goto y
z:
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+144))
	*(*int32)(unsafe.Add(a, uint32(v)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(v)+128))
	*(*int32)(unsafe.Add(a, uint32(v)+128)) = aL - 1
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aQ
	if h != 0 {
		goto E
	}
	ag = 100
F:
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(ag)
	goto B
E:
	ag = 0
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 83361
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	ak = 11
	Fn19918(m, ak, 9006668, f+-48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn20277(m, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = ak
	goto b
D:
	Fn20277(m, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = ah
	goto b
s:
	if j == 0 {
		d = w
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+72))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if a3&32 != 0 {
		goto G
	}
	Fn19977(m, o)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = w
	goto b
G:
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+144))
	*(*int32)(unsafe.Add(a, uint32(x)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+128))
	*(*int32)(unsafe.Add(a, uint32(x)+128)) = a5 - 1
	d = w
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(y)+128))
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = ba - 1
	d = p
	goto b
i:
	K = 13
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+144))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(A)+128))
	*(*int32)(unsafe.Add(a, uint32(A)+128)) = bq - 1
	goto d
}
func Fn20848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, B, b, e, ay, az, Q, h, aA, R, aB, S, T, aC, d, C int32
	var aD, aE, aF, aG, i, U, D, aH, aI, aJ, aK, j, V, E, aL, W int32
	var o, aM, X, k, F, p, Y, Z, aN, aO, aP, G, H, aQ, aa, q int32
	var ab, I, aR, aS, aT, aU, l, ac, r, aV, aW, aX, aY, n, ad, aZ int32
	var a0, ae, J, a1, a2, a3, a4, a5, a6, af, ag, a7, a8, a9, ba, ah int32
	var c, K, s, bb, t, bc, u, ai, f, aj, bd, v, w, x, be, bf int32
	var bg, L, N, ak, al, am, O, an, bh, ao, ap, aq, y, bi, bj, z int32
	var bk, ar, P, bl, as, bm, bn, bo, A, at, au, bp, bq, br, bs, av int32
	var aw, bt, bu, ax, bv int32
	_, _, _, _, _ = aE, aI, aS, aZ, bm
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = l1
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay == 0 {
		h = e
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if az == l3 {
		h = e
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q != 0 {
		e = Q
		goto h
	}
	h = 0
d:
	if l3 == 0 {
		goto b
	}
	if l4 == g {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if aA&128 == 0 {
		goto i
	}
	W = l2 + 8
j:
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(o)+55)))
	if aM&3 != 2 {
		W = o + 20
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(o)+50)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = X + k
	F = X + 1
	if k != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV <= r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = aY + r*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n))) = 64797
	ad = r
n:
	aZ = Fn20544(m, b, 72, 11, 2, 0, 8802038, -1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ae != 0 {
		goto o
	}
	J = l0
p:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(J)+27)))
	a2 = a1 | 2
	*(*uint16)(unsafe.Add(a, uint32(J)+27)) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5 != 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = a6 + ad*20
r:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a3
b:
	ag = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a8 = Fn20689(m, B, a7, ag)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if 0 < ba {
		goto s
	}
t:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	br = Fn20580(m, B, bq, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if av != 0 {
		goto u
	}
	ax = ag
v:
	Fn20513(m, l0, a8, br, ax, 2, h)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	return
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if R == 0 {
		goto w
	}
	T = R - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(T)
	aC = *(*int32)(unsafe.Add(a, uint32(l0+T&255<<2)+136))
	d = aC
x:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD <= C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = aG + C*20
	U = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(i))) = 144
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH <= D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	j = aK + D*20
	V = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = 30
B:
	if d == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(E) {
		goto b
	}
	aL = E + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(l0+E<<2)+136)) = d
	goto b
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = aB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = S
	d = S
	goto x
y:
	aE = Fn20127(m, b, 144, l4, d, 0)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto z
	}
a:
	return
A:
	aI = Fn20127(m, b, 30, g, 0, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto B
k:
	p = 0
C:
	Y = -1
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	if Z == 0 {
		q = Y
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+p<<1))))
	G = 0
	H = aN
D:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if aQ == aP {
		goto E
	}
	aa = G + 1
	if Z != aa {
		G = aa
		H = H + 2
		goto D
	}
	q = Y
e:
	ab = p + F
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aR <= I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = aU + I*20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(l))) = 96
G:
	ac = p + 1
	if ac != k {
		p = ac
		goto C
	}
	goto l
E:
	q = G
	goto e
F:
	aS = Fn20127(m, b, 96, l4, q, ab)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto G
m:
	aW = Fn20116(m, b, 29, g, 0, F, k)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ad = aW
	goto n
o:
	J = ae
	goto p
q:
	af = 25704920
	goto r
s:
	ah = 0
	c = ah
	K = ah
H:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s+c*12)+5)))
	if bb != 69 {
		goto f
	}
	t = base.I32_extend16_s(c)
	if t < 0 {
		z = t
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if bc&32 == 0 {
		z = t
		goto c
	}
	if c&65535 == 0 {
		goto I
	}
	u = 0
	if 3 <= uint32(c-1) {
		goto J
	}
	ak = u
	al = u
K:
	am = ak
	O = s + al*12 + 10
	an = K & 3
L:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	ao = 1
	ap = int32(uint32(bh^-1)>>5)&ao + am
	aq = an - ao
	if aq != 0 {
		am = ap
		O = O + 12
		an = aq
		goto L
	}
	y = ap
g:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s+t*12)+10)))
	if bi&32 == 0 {
		goto M
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+36)))
	z = bj + (c - y)
c:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ar = bk + base.I32_extend16_s(z)
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bl <= P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = bo + P*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(A))) = 89
f:
	at = 1
	au = c + at
	bp = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if au < bp {
		c = au
		K = K + at
		goto H
	}
	goto t
I:
	y = 0
	goto g
J:
	ai = u
	f = s + 46
	aj = u
O:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(f-36))))
	v = -1
	w = 5
	x = 1
	be = int32(*(*uint16)(unsafe.Add(a, uint32(f-24))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(f-12))))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	L = int32(uint32(bd^v)>>(uint(w)%32))&x + ai + int32(uint32(be^v)>>(uint(w)%32))&x + int32(uint32(bf^v)>>(uint(w)%32))&x + int32(uint32(bg^v)>>(uint(w)%32))&x
	N = aj + 4
	if c&2147450876 != N {
		ai = L
		f = f + 48
		aj = N
		goto O
	}
	if c&3 == 0 {
		y = L
		goto g
	}
	ak = L
	al = N
	goto K
M:
	z = y
	goto c
N:
	as = 0
	bm = Fn20127(m, b, 89, ar, as, as)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto f
u:
	aw = 0
	bt = Fn20565(m, B, av, aw, aw)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ax = bt
	goto v
}
func Fn20925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, as, f, at, au, i, av, b, j, aw, ax, ay, az, aA, aB, k int32
	var N, O, P, aC, aD, aE, aF, g, Q, R, d, e, l, p, S, n int32
	var T, aG, U, q, o, r, aH, V, z, W, c, A, X, aI, B, aJ int32
	var aK, aL, aM, Y, aN, Z, C, aO, s, t, u, aa, ab, aP, ac, ad int32
	var ae, aQ, aR, aS, aT, af, ag, aU, aV, v, aW, D, E, ah, ai, aj int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, ak, al, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, F, am, G, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, w int32
	var an, H, I, bH, J, ao, ap, K, L, x, h, bI, aq, ar int64
	_, _, _, _, _, _, _ = aH, a9, bb, br, bt, bB, bD
	y = 0
	as = m.G0
	f = as - 32
	m.G0 = f
	if l3 != 0 {
		goto k
	}
	an = 0
l:
	au = Fn28022(m, l2)
	a = m.M
	i = au & 1073741823
	H = base.I64_extend_i32_u(i)
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if l3 != 0 {
		goto m
	}
	ao = 1
	ap = H<<(uint(ao)%64) | ao
	K = ap * 3
	if b != 0 {
		goto n
	}
	aE = Fn19930(m, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = aE
o:
	if g == 0 {
		goto p
	}
	Q = base.I32_wrap_i64(K)
	if Q != 0 {
		goto q
	}
r:
	R = 2
	d = g
	e = g + base.I32_wrap_i64(ap)
	l = y
	L = 0
	p = g + i<<(uint(R)%32) + R
f:
	if i != 0 {
		goto s
	}
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S != 0 {
		goto u
	}
v:
	al = -1
	Fn20062(m, l0, d, al, 1, al)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(bg) <= uint32(d) {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(bh) <= uint32(d) {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(bj) {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
b:
	F = 0
	if l == F {
		w = F
		goto c
	}
	am = F
	G = l
x:
	bx = *(*int32)(unsafe.Add(a, _consts[76]))
	if bx != 0 {
		goto y
	}
z:
	bF = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[bF].(func(*base.Module, int32))(m, G)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	w = am
c:
	m.G0 = f + 32
	return w
k:
	at = Fn28022(m, l3)
	a = m.M
	an = base.I64_extend_i32_u(at & 1073741823)
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l3
	j = Fn20114(m, b, 9299836, f+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if j == 0 {
		goto A
	}
	ax = Fn28022(m, j)
	a = m.M
	I = base.I64_extend_i32_s(ax&1073741823 - 1)
	bH = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	J = H + I*bH + 1
	if b != 0 {
		goto B
	}
	aA = Fn19930(m, J)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = aA
C:
	if k == 0 {
		goto D
	}
	N = 0
	O = base.I32_wrap_i64(J)
	if O == N {
		d = k
		e = y
		l = j
		L = I
		p = N
		goto f
	}
	P = 0
	base.MemoryFill(m, k, P, O)
	d = k
	e = y
	l = j
	L = I
	p = P
	goto f
a:
	return 0
A:
	w = 7
	goto c
B:
	ay = Fn19943(m, b, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = ay
	goto C
D:
	am = 7
	G = j
	goto x
n:
	aC = Fn19943(m, b, K)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = aC
	goto o
p:
	w = 7
	goto c
q:
	base.MemoryFill(m, g, int32(0), Q)
	goto r
s:
	base.MemoryCopy(m, d, l2, i)
	goto t
u:
	n = S
	x = H
E:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T != 0 {
		goto F
	}
	c = n
G:
	A = l1
H:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if c != X {
		A = X + 12
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l3 != 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto J
	}
K:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+aN))) = uint8(Z)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[74]))))
	if aO < Z {
		goto L
	}
M:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aS))))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if aT == 39 {
		goto N
	}
	af = 9357320
O:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	ag = Fn19949(m, i<<1, p, 8560013, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if p == 0 {
		goto P
	}
	aV = Fn28022(m, ag)
	a = m.M
	v = ag
	h = base.I64_extend_i32_u(aV & 1073741823)
d:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = aW - l2
	E = base.I32_wrap_i64(h)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.I64_extend_i32_u(ah) != h {
		goto Q
	}
	ar = x
R:
	if E != 0 {
		goto S
	}
T:
	if b == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(aY) <= uint32(c) {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(aZ) <= uint32(c) {
		goto U
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(a1) {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ak != 0 {
		n = ak
		x = ar
		goto E
	}
	goto v
F:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = n
	q = T
	o = aG
V:
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aH = base.B2i32(uint32(o) < uint32(r))
	if uint32(o) < uint32(r) {
		goto W
	}
	V = o
X:
	if uint32(o) < uint32(r) {
		goto Y
	}
	z = U
Z:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if W != 0 {
		U = z
		q = W
		o = V
		goto V
	}
	c = z
	goto G
W:
	V = r
	goto X
Y:
	z = q
	goto Z
I:
	if l4 == 0 {
		goto aa
	}
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(B+aL))))
	v = l
	h = L + base.I64_extend_i32_u(base.B2i32(aM == 34))
	goto d
aa:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[74]))))
	if aK&70 != 0 {
		v = l3
		h = an
		goto d
	}
	goto ab
J:
	base.MemoryCopy(m, e, B, Y)
	goto K
L:
	if C == 91 {
		goto ac
	}
	s = C
ad:
	t = 1
	u = e
ae:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	if s == aa {
		goto af
	}
	ac = t
	ad = aa
ag:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ad)
	ae = 1
	t = ac + ae
	u = u + ae
	goto ae
ac:
	s = 93
	goto ad
ah:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aQ)
	goto M
af:
	ab = t + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e+ab))))
	if s != aP {
		goto ah
	}
	ac = ab
	ad = s
	goto ag
N:
	af = 9300121
	goto O
P:
	v = 0
	h = 0
	goto d
Q:
	ai = D + ah
	aj = base.I32_wrap_i64(x) - ai
	if aj != 0 {
		goto ai
	}
aj:
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	aq = h - bI + x
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(aq)))) = uint8(aX)
	ar = aq
	goto R
ai:
	base.MemoryCopy(m, d+D+E, d+ai, aj)
	goto aj
S:
	base.MemoryCopy(m, d+D, v, E)
	goto T
i:
	a5 = *(*int32)(unsafe.Add(a, _consts[76]))
	if a5 != 0 {
		goto ak
	}
al:
	bd = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[bd].(func(*base.Module, int32))(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto e
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if a3 == 0 {
		goto i
	}
	Fn19923(m, b, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto e
ak:
	a6 = *(*int32)(unsafe.Add(a, _consts[78]))
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 25704416
	ba = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = ba - a7
	bb = 25704452
	bc = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = bc - 1
	goto al
g:
	bn = *(*int32)(unsafe.Add(a, _consts[76]))
	if bn != 0 {
		goto am
	}
an:
	bv = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[bv].(func(*base.Module, int32))(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
h:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if bl == 0 {
		goto g
	}
	Fn19923(m, b, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
w:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
am:
	bo = *(*int32)(unsafe.Add(a, _consts[78]))
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = 25704416
	bs = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bs - bp
	bt = 25704452
	bu = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = bu - 1
	goto an
y:
	by = *(*int32)(unsafe.Add(a, _consts[78]))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 25704416
	bC = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = bC - bz
	bD = 25704452
	bE = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = bE - 1
	goto z
}
func Fn21095(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var p, aZ, b, c, aj, a0, a1, ak, a2, a3, w, g, a4, a5, K, j int32
	var a6, al, am, an, a7, ao, ap, a8, n, aq, a9, ar, as, at, ba, bb int32
	var bc, au, bd, be, bf, bg, bh, av, bi, bj, bk, bl, bm, e, q, r int32
	var bn, bo, bp, x, bq, y, br, bs, aw, bt, bu, bv, k, bw, ax, z int32
	var bx, ay, A, az, f, L, N, aA, aB, by, bz, bA, bB, B, C, bC int32
	var bD, aC, bE, bF, bG, s, O, P, bH, aD, bI, aE, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, D, Q, bU, l, aF, R, aG, S, bV int32
	var aH, aI, T, bW, bX, U, bY, V, d, bZ, b0, b1, t, u, W, E int32
	var b2, X, Y, b3, b4, aJ, aK, o, Z, F, aL, b5, aM, aN, b6, b7 int32
	var b8, aO, G, aP, aQ, aa, ab, aR, b9, ac, aS, ad, i, ca, cb, cc int32
	var cd, ce, cf, cg, ch, aT, ae, H, I, ci, aU, aV, af, cj, ag, ah int32
	var aW, ck, cl, J, aX, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var v, h, ai, aY, cw, cx, cy, cz int64
	_, _ = cq, cs
	p = 0
	aZ = m.G0
	b = aZ - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	aj = Fn21087(m, l0, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aj != 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = Fn21088(m, a1, 0, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if ak != 0 {
		ag = p
		ah = ak
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a3 <= 0 {
		goto s
	}
	w = p
t:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+w))))
	if a5 == g {
		goto u
	}
	l = g
	aF = g
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = R + 9
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(aG) <= uint32(S) {
		goto w
	}
	if S != 0 {
		goto x
	}
	aH = 64
y:
	v = base.I64_extend_i32_s(aH)
z:
	if uint64(v) < uint64(base.I64_extend_i32_u(aG)) {
		v = v << 1
		goto z
	}
	aI = 7
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bW = Fn19928(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		H = T
		I = aI
		goto h
	}
	U = Fn19932(m, T, v)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if U == 0 {
		H = T
		I = aI
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(v)
	V = U
A:
	d = V + R
	if uint32(l) <= 127 {
		goto B
	}
	if uint32(l) <= 16383 {
		goto C
	}
	h = base.I64_extend_i32_s(l)
	if uint64(h) <= 72057594037927935 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(h)
	ad = base.I32_wrap_i64(h)
	i = 128
	ca = int32(uint32(ad)>>8) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ca)
	cb = int32(uint32(ad)>>15) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(cb)
	cc = int32(uint32(ad)>>22) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(cc)
	cd = base.I32_wrap_i64(int64(uint64(h)>>29)) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(cd)
	ce = base.I32_wrap_i64(int64(uint64(h)>>36)) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ce)
	cf = base.I32_wrap_i64(int64(uint64(h)>>43)) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cf)
	cg = base.I32_wrap_i64(int64(uint64(h)>>50)) | i
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cg)
	ch = base.I32_wrap_i64(int64(uint64(h)>>57)) | i
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ch)
	aT = 9
E:
	ae = aT
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + R
	H = V
	I = aF
h:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = ci + aU<<3
	cw = *(*int64)(unsafe.Add(a, uint32(aV)))
	cx = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = cw + cx
	af = aU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	if I != 0 {
		ag = H
		ah = I
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af < cj {
		w = af
		goto t
	}
	aW = H
F:
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cz + 1
	ck = Fn21091(m, l0, l2, b+8)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	J = aW
	aX = ck
G:
	if J != 0 {
		goto H
	}
I:
	m.G0 = b + 32
	return aX
e:
	cy = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cy + 1
	J = ag
	aX = ah
	goto G
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ag = p
	ah = aj
	goto e
s:
	aW = p
	goto F
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1+w<<2+8)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == 0 {
		goto J
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(K)+16)))
	al = 1025
	if a6&al != al {
		e = K
		q = g
		r = g
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if am == 0 {
		goto j
	}
	an = w + 1
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+144)))
	if uint32(a7) <= uint32(an) {
		goto j
	}
	n = am + an*40
K:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if aq&8192 != 0 {
		goto L
	}
M:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if as == 0 {
		goto N
	}
O:
	bb = Fn19983(m, ar, as)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	au = bb
P:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = au
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bd != 0 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if be == 0 {
		goto R
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = bg + bh + 1
	bi = Fn19994(m, bf, av)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bl = Fn20088(m, bk, av)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = n
	q = bl
	r = bi
f:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if bn == 0 {
		f = e
		L = q
		N = r
		goto g
	}
	bo = Fn21057(m, c, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		f = e
		L = q
		N = r
		goto g
	}
	x = Fn20050(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if y&2 == 0 {
		goto k
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if br != 1 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = bs
b:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if bw == 0 {
		A = 16
		goto l
	}
	ax = 20
	if k == 17 {
		Q = ax
		goto m
	}
	z = 17
S:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(z+x))))
	if bx == 0 {
		A = z
		goto l
	}
	ay = z + 1
	if ay != k {
		z = ay
		goto S
	}
	Q = ax
m:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = bU
	aF = Q
	goto v
c:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	Q = D
	goto m
n:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bH == 0 {
		goto T
	}
U:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aE != 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, bN, b+20, 4, O, P, bO, bP, 14180)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	D = bS
	goto c
g:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	aB = 514
	if aA&aB != aB {
		goto o
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if by != 1 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = bz
p:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if C&2 == 0 {
		goto q
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if bC != 1 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = bD
d:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = N
	if B != 0 {
		O = B
		P = s
		goto n
	}
	D = 0
	goto c
J:
	e = K
	q = g
	r = g
	goto f
j:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = 25
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ap
	Fn19992(m, ao, ap)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	n = 23768744
	goto K
L:
	a9 = aq&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(a9)
	goto M
N:
	at = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if ba == at {
		au = at
		goto P
	}
	goto O
Q:
	e = n
	q = g
	r = 0
	goto f
R:
	f = n
	L = g
	N = 0
	goto g
k:
	if y&16 != 0 {
		goto W
	}
	if y&1 != 0 {
		k = 0
		goto b
	}
	bu = Fn20054(m, e, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	k = bu
	goto b
W:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y&1024 == 0 {
		k = aw
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	k = bt + aw
	goto b
l:
	az = 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = x + az
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = A - az
	O = A + x + 1
	P = k + (A ^ -1)
	goto n
o:
	if aA&1 != 0 {
		B = 0
		goto p
	}
	bA = Fn19937(m, f, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	B = bA
	goto p
q:
	if C&16 != 0 {
		goto X
	}
	if C&1 != 0 {
		s = 0
		goto d
	}
	bF = Fn20054(m, f, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	s = bF
	goto d
X:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C&1024 == 0 {
		s = aC
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	s = bE + aC
	goto d
T:
	aD = Fn21089(m, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aD != 0 {
		D = aD
		goto c
	}
	goto U
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bK = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bJ, b+20, 4, O, P, 14180)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	D = bL
	goto c
w:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = bV
	goto A
x:
	aH = S
	goto y
B:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
	ae = 1
	goto i
C:
	bZ = l & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bZ)
	b0 = int32(uint32(l)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b0)
	ae = 2
	goto i
D:
	b1 = m.G0
	t = b1 - 16
	ai = h
	u = 1
	W = t + 3
	E = 0
Y:
	b2 = base.I32_wrap_i64(ai) | 128
	*(*uint8)(unsafe.Add(a, uint32(E+(t+6)))) = uint8(b2)
	X = 1
	Y = E + X
	aY = int64(uint64(ai) >> 7)
	if aY != 0 {
		ai = aY
		u = u + X
		W = W + X
		E = Y
		goto Y
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	b4 = b3 & 127
	*(*uint8)(unsafe.Add(a, uint32(t)+6)) = uint8(b4)
	aJ = u & 3
	aK = 0
	if 4 <= uint32(u) {
		goto Z
	}
	aP = E
	aQ = aK
aa:
	aa = d + aQ
	ab = t + 6 + aP
	aR = aJ
ab:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b9)
	ac = 1
	aS = aR - ac
	if aS != 0 {
		aa = aa + ac
		ab = ab - ac
		aR = aS
		goto ab
	}
ac:
	aT = Y
	goto E
Z:
	o = W
	Z = aK
ad:
	F = d + Z
	aL = 3
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aL))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b5)
	aM = 1
	aN = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aN))))
	*(*uint8)(unsafe.Add(a, uint32(F+aM))) = uint8(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aM))))
	*(*uint8)(unsafe.Add(a, uint32(F+aN))) = uint8(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(F+aL))) = uint8(b8)
	aO = 4
	G = Z + aO
	if u&-4 != G {
		o = o - aO
		Z = G
		goto ad
	}
	if aJ == 0 {
		goto ac
	}
	aP = G ^ -1 + Y
	aQ = G
	goto aa
H:
	cm = *(*int32)(unsafe.Add(a, _consts[76]))
	if cm != 0 {
		goto ae
	}
af:
	cu = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[cu].(func(*base.Module, int32))(m, J)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto I
ae:
	cn = *(*int32)(unsafe.Add(a, _consts[78]))
	co = m.T0[cn].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = 25704416
	cr = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = cr - co
	cs = 25704452
	ct = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ct - 1
	goto af
}
func Fn22753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aJ, t, aK, aL, h, u, b, j, J, aM, C, aN, v, D, aO, w int32
	var aP, x, K, L, aQ, aR, k, N, aS, aT, O, E, P, Q, aU, aV int32
	var l, aW, aX, y, R, S, T, aY, aZ, n, U, V, a0, a1, o, F int32
	var W, X, c, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var d, i, G, a2, e, p, al, z, am, an, q, ao, r, H, ap, aq int32
	var a3, ar, A, B, as, s, at, I, au, av, f, g, a4, a5, aw, ax int32
	var ay, az, aA, a6, a7, aB, aC, aD, a8, a9, aE, aF, ba, bb, aG, aH int32
	var bc, bd, be, aI int32
	aJ = m.G0
	t = aJ - 352
	m.G0 = t
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	u = 0
	for {
		b = u + t
		j = u + aL
		J = 192
		aM = *(*int32)(unsafe.Add(a, uint32(j+J)))
		C = 96
		aN = int32(*(*int16)(unsafe.Add(a, uint32(h+C))))
		v = aM * aN
		D = -64
		aO = *(*int32)(unsafe.Add(a, uint32(j-D)))
		w = 32
		aP = int32(*(*int16)(unsafe.Add(a, uint32(h+w))))
		x = aO * aP
		K = v + x
		L = 128
		aQ = *(*int32)(unsafe.Add(a, uint32(j+L)))
		aR = int32(*(*int16)(unsafe.Add(a, uint32(h-D))))
		k = aQ * aR
		N = K - k
		aS = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		aT = *(*int32)(unsafe.Add(a, uint32(j)))
		O = aS*aT<<13 | 1024
		E = N*11116 + O
		P = (k - v) * 20862
		Q = E + P + v*17333
		aU = *(*int32)(unsafe.Add(a, uint32(j+C)))
		aV = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		l = aU * aV
		aW = *(*int32)(unsafe.Add(a, uint32(j+w)))
		aX = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		y = aW * aX
		R = l + y
		S = R * 7274
		T = 160
		aY = *(*int32)(unsafe.Add(a, uint32(j+T)))
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		n = aY * aZ
		U = (n + y) * 5492
		V = 224
		a0 = *(*int32)(unsafe.Add(a, uint32(j+V)))
		a1 = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		o = a0 * a1
		F = (o + (n + R)) * 3264
		W = F + (o+y)*3000
		X = S + y*-7562 + U + W
		c = 11
		*(*int32)(unsafe.Add(a, uint32(b+320))) = (Q - X) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (X + Q) >> (uint(c) % 32)
		Y = E + (k-x)*3529
		Z = Y + k*-14924 + P
		aa = F + (l+n)*-9527
		ab = (o + l) * -14731
		ac = aa + (S + l*16984 + ab)
		*(*int32)(unsafe.Add(a, uint32(b+288))) = (Z - ac) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+w))) = (Z + ac) >> (uint(c) % 32)
		ad = U + n*-9766 + aa
		ae = E + K*-9467
		af = ae + v*-6461
		*(*int32)(unsafe.Add(a, uint32(b-D))) = (ad + af) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+256))) = (af - ad) >> (uint(c) % 32)
		ag = ab + o*17223 + W
		ah = Y + x*-12399
		*(*int32)(unsafe.Add(a, uint32(b+C))) = (ag + ah) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+V))) = (ah - ag) >> (uint(c) % 32)
		ai = n*8203 + l*-12019 + o*-13802 + F
		aj = k*15929 + x*-11395 + ae
		*(*int32)(unsafe.Add(a, uint32(b+L))) = (ai + aj) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+J))) = (aj - ai) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+T))) = (N*-11585 + O) >> (uint(c) % 32)
		ak = u + 4
		if ak != w {
			h = h + 2
			u = ak
			continue
		}
		break
		break
	}
	d = aK + 128
	i = t
	G = 0
	for {
		a2 = *(*int32)(unsafe.Add(a, uint32(l3+G)))
		e = a2 + l4
		p = *(*int32)(unsafe.Add(a, uint32(i+12)))
		al = 4
		z = *(*int32)(unsafe.Add(a, uint32(i+al)))
		am = p + z
		an = am * 7274
		q = *(*int32)(unsafe.Add(a, uint32(i+20)))
		ao = (q + z) * 5492
		r = *(*int32)(unsafe.Add(a, uint32(i+28)))
		H = (q + am + r) * 3264
		ap = H + (z+r)*3000
		aq = an + z*-7562 + ao + ap
		a3 = *(*int32)(unsafe.Add(a, uint32(i)))
		ar = a3<<13 + 131072
		A = *(*int32)(unsafe.Add(a, uint32(i+24)))
		B = *(*int32)(unsafe.Add(a, uint32(i+8)))
		as = A + B
		s = *(*int32)(unsafe.Add(a, uint32(i+16)))
		at = as - s
		I = ar + at*11116
		au = (s - A) * 20862
		av = I + au + A*17333
		f = 18
		g = 1023
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aq+av)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a4)
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(av-aq)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(a5)
		aw = H + (p+q)*-9527
		ax = (p + r) * -14731
		ay = aw + (an + p*16984 + ax)
		az = I + (s-B)*3529
		aA = az + s*-14924 + au
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(ay+aA)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a6)
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aA-ay)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(a7)
		aB = ao + q*-9766 + aw
		aC = I + as*-9467
		aD = aC + A*-6461
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aB+aD)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a8)
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aD-aB)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a9)
		aE = ax + r*17223 + ap
		aF = az + B*-12399
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aE+aF)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ba)
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aF-aE)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bb)
		aG = q*8203 + p*-12019 + r*-13802 + H
		aH = s*15929 + B*-11395 + aC
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aG+aH)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bc)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aH-aG)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bd)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(at*268423871+ar)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(be)
		aI = G + al
		if aI != 44 {
			i = i + 32
			G = aI
			continue
		}
		break
		break
	}
	m.G0 = t + 352
	return
}
func Fn22930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, a4, b, ac, a5, f, ad, a6, a7, a8, a9, ba, k, ae, af, ag int32
	var r, ah, s, ai, t, aj, u, ak, v, al, w, am, x, an, y, ao int32
	var z, ap, A, aq, B, ar, C, as, at, bb, bc, bd, l, be, au, av int32
	var D, E, aw, ax, c, n, F, G, g, ay, az, aA, H, I, J, K int32
	var aB, L, N, bf, bg, O, o, aC, d, P, aD, aE, aF, aG, aH, bh int32
	var bi, bj, bk, aI, bl, aJ, bm, bn, bo, Q, R, S, T, U, aK, V int32
	var aL, W, aM, X, aN, aO, bp, aP, aQ, aR, aS, aT, p, Y, aU, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, aV, bC, aW, bD, bE int32
	var bF, Z, bG, bH, bI, aX, bJ, bK, aY, bL, bM, bN, h int32
	var aa, aZ, e, i, ab, a0, bO, a1, a2, j, a3 float64
	q = 0
	a4 = m.G0
	b = a4 - 16
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < ac {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a5&16 == 0 {
		goto i
	}
j:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l0)+120)))
	if ae < 2 {
		goto d
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if ag < af {
		goto k
	}
	r = ag
l:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l0)+102)))
	if ah < r {
		goto m
	}
	s = ah
n:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l0)+103)))
	if ai < s {
		goto o
	}
	t = ai
p:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	if aj < t {
		goto q
	}
	u = aj
r:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if ak < u {
		goto s
	}
	v = ak
t:
	al = int32(*(*int8)(unsafe.Add(a, uint32(l0)+106)))
	if al < v {
		goto u
	}
	w = al
v:
	am = int32(*(*int8)(unsafe.Add(a, uint32(l0)+107)))
	if am < w {
		goto w
	}
	x = am
x:
	an = int32(*(*int8)(unsafe.Add(a, uint32(l0)+108)))
	if an < x {
		goto y
	}
	y = an
z:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l0)+117)))
	if ao < y {
		goto A
	}
	z = ao
B:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l0)+118)))
	if ap < z {
		goto C
	}
	A = ap
D:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if aq < A {
		goto E
	}
	B = aq
F:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(l0)+123)))
	if ar < B {
		goto G
	}
	C = ar
H:
	as = 0
	if as < C {
		goto I
	}
	at = as
J:
	if uint32(ae) < uint32(at) {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aI = bb
K:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bl {
		goto b
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+121)))
	if aJ <= 1 {
		goto L
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+109)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(l0)+110)))
	if R < Q {
		goto M
	}
	S = R
N:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0)+111)))
	if T < S {
		goto O
	}
	U = T
P:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l0)+112)))
	if aK < U {
		goto Q
	}
	V = aK
R:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l0)+113)))
	if aL < V {
		goto S
	}
	W = aL
T:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(l0)+114)))
	if aM < W {
		goto U
	}
	X = aM
V:
	aN = 0
	if aN < X {
		goto W
	}
	aO = aN
X:
	if uint32(aJ) < uint32(aO) {
		aP = Q
		aQ = R
		aR = T
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = base.F64_convert_i32_s(bp)
Y:
	i = base.F64_mul(base.F64_add(base.F64_convert_i32_s(aI), float64(-2.440588e+06)), float64(8.64e+07))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(l0)+115)))
	if bw <= 1 {
		goto Z
	}
aa:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a3 = base.F64_sub(base.F64_sub(base.F64_add(i, e), base.F64_convert_i32_s(by)), base.F64_convert_i32_s(bz))
ab:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = a3
b:
	m.G0 = b + 16
	return
i:
	f = q
	ad = ac
ac:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(l0+f+100))))
	if 2 <= a6 {
		goto ad
	}
	k = ad
ae:
	if k <= 0 {
		goto af
	}
ag:
	if 0 < k {
		goto b
	}
	goto j
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+184))
	m.T0[a8].(func(*base.Module, int32, int32, int32))(m, l0, f, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = ba
		goto ae
	}
a:
	return
af:
	if uint32(f) < 23 {
		f = f + 1
		ad = k
		goto ac
	}
	goto ag
d:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+188))
	l = m.T0[bd].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if au != -1 {
		goto ah
	}
ai:
	aH = 5
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+176))
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, l0, aH, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aI = bj
	goto K
k:
	r = af
	goto l
m:
	s = r
	goto n
o:
	t = s
	goto p
q:
	u = t
	goto r
s:
	v = u
	goto t
u:
	w = v
	goto v
w:
	x = w
	goto x
y:
	y = x
	goto z
A:
	z = y
	goto B
C:
	A = z
	goto D
E:
	B = A
	goto F
G:
	C = B
	goto H
I:
	at = C
	goto J
ah:
	av = au
	D = l + 4
	E = q
ak:
	aw = l + E*384
	ax = 0
	c = av
	n = 24
	F = D
	G = ax
	g = ax
al:
	ay = base.B2i32(31 < c) << 2
	az = *(*int32)(unsafe.Add(a, uint32(ay+(aw+G<<5))))
	if az == -1 {
		goto am
	}
	aA = az
	H = ay + F
	I = 0
an:
	J = int32(*(*int8)(unsafe.Add(a, uint32(aA+(l0+100)))))
	if J == 0 {
		d = n
		P = g
		goto f
	}
	if J < I {
		goto ao
	}
	K = J
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if aB != -1 {
		aA = aB
		H = H + 4
		I = K
		goto an
	}
	L = K
aq:
	if L <= g {
		d = n
		P = g
		goto f
	}
	if c < 32 {
		goto ar
	}
	N = c & 31
	if N == 5 {
		goto as
	}
at:
	O = N
	o = N
g:
	if O == o {
		goto au
	}
	aC = g
av:
	d = o
	P = aC
f:
	aD = G + 1
	aE = *(*int32)(unsafe.Add(a, uint32(aw+aD<<5)))
	if aE != -1 {
		c = aE
		n = d
		F = F + 32
		G = aD
		g = P
		goto al
	}
	aF = E + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l+aF*384)))
	if aG != -1 {
		goto aw
	}
ax:
	if d != 24 {
		aH = d
		goto aj
	}
	goto ai
am:
	L = 0
	goto aq
ao:
	K = I
	goto ap
ar:
	O = c
	o = c
	goto g
as:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	if bg <= bf {
		O = 5
		o = n
		goto g
	}
	goto at
au:
	aC = L
	goto av
aw:
	if d == 24 {
		av = aG
		D = D + 384
		E = aF
		goto ak
	}
	goto ax
e:
	aS = base.I32_extend8_s(aQ)
	aT = base.I32_extend8_s(aP)
	if aT < aS {
		goto ay
	}
	p = aT
az:
	Y = base.I32_extend8_s(aR)
	if Y < p {
		goto aA
	}
	aU = Y
aB:
	if aU == 0 {
		aa = float64(0)
		goto h
	}
	if p <= Y {
		goto aC
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = base.F64_add(base.F64_convert_i32_s(br), base.F64_convert_i32_u((0-bs&1)&12))
h:
	aZ = float64(60)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	e = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(aa, aZ), base.F64_convert_i32_s(bt)), aZ), base.F64_convert_i32_s(bu)), float64(1000)), base.F64_convert_i32_s(bv))
	goto Y
L:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	aP = bm
	aQ = bn
	aR = bo
	goto e
M:
	S = Q
	goto N
O:
	U = S
	goto P
Q:
	V = U
	goto R
S:
	W = V
	goto T
U:
	X = W
	goto V
W:
	aO = X
	goto X
ay:
	p = aS
	goto az
aA:
	aU = p
	goto aB
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = base.F64_convert_i32_s(bq)
	goto h
aD:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bA&16 != 0 {
		goto aE
	}
aF:
	aV = Fn22931(m, l0, i, e, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ab = base.F64_sub(base.F64_add(i, e), base.F64_convert_i32_s(aV))
	bD = *(*int32)(unsafe.Add(a, uint32(aW)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	m.T0[bE].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, aW, ab, 0, b+12, b+8, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	a0 = float64(0)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Z {
		h = Z
		j = a0
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bG+bH == aV {
		goto aG
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bI&16 == 0 {
		goto aH
	}
	bJ = Fn22908(m, l0, ab, b, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aY <= 0 {
		goto aI
	}
	a1 = float64(0)
aJ:
	if bJ != 0 {
		goto aK
	}
	a2 = float64(0)
aL:
	h = aY
	j = a2
c:
	if 0 < h {
		goto b
	}
	a3 = j
	goto ab
Z:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(l0)+116)))
	if bx < 2 {
		goto aD
	}
	goto aa
aM:
	bL = Fn22931(m, l0, i, e, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = bN
	j = base.F64_sub(base.F64_add(i, e), base.F64_convert_i32_s(bL))
	goto c
aE:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if bB&7 != 2 {
		goto aM
	}
	goto aF
aG:
	h = Z
	j = ab
	goto c
aH:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aX
	h = aX
	j = a0
	goto c
aI:
	a1 = bO
	goto aJ
aK:
	a2 = a1
	goto aL
}
func Fn23839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ai, h, d, e, aj, ak, al, o, t, am, I, an, ao, ap, u int32
	var aq, J, ar, as, at, au, K, av, p, v, aw, L, ax, ay, az, aA int32
	var aB, aC, aD, N, aE, aF, aG, aH, b, aI, O, aJ, aK, aL, aM, aN int32
	var aO, i, aP, c, aQ, aR, f, aS, aT, g, aU, aV, B, aW, aX, aY int32
	var aZ, a0, P, a1, l, a2, a3, a4, Q, q, R, w, C, a5, D, a6 int32
	var x, r, j, S, T, U, n, E, V, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, W, X, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var F, bs, bt, bu, bv, Y, bw, Z, bx, by, bz, aa, ab, s, ac, y int32
	var ad, bA, bB, bC, ae, bD, bE, bF, bG, bH, bI, bJ, af, ag, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, k, bV, ah, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, z, b4, b5 int32
	var G, H int64
	_, _, _, _, _, _, _, _, _, _, _, _ = as, aC, bc, be, bi, bk, bo, bF, bH, bL, bN, bR
	A = 0
	ai = m.G0
	h = ai - 272
	m.G0 = h
	d = h + 140
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 20
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	e = h + 8
	*(*int64)(unsafe.Add(a, uint32(e)+124)) = 20
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch al {
	case 0, 3:
		goto o
	case 1, 4:
		goto p
	case 2:
		I = 0
		goto i
	case 5, 6:
		goto q
	case 7, 8:
		goto r
	default:
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	u = l0 + 264
	Fn23887(m, ak, 1, I, an, ao, ap, 0, u)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = l0 + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	as = Fn23560(m, u, d, 0, J, ar, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch av {
	case 0, 3:
		goto t
	case 1, 4:
		goto u
	case 2:
		L = K
		goto j
	case 5, 6:
		goto v
	case 7, 8:
		goto w
	default:
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto s
e:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t+o))))
	I = am
	goto i
r:
	if 4 <= uint32(o) {
		goto c
	}
	t = 23914464
	goto e
q:
	if 4 <= uint32(o) {
		goto c
	}
	t = 23914460
	goto e
p:
	if 4 <= uint32(o) {
		goto c
	}
	t = 23914456
	goto e
o:
	if 4 <= uint32(o) {
		goto c
	}
	t = 23914452
	goto e
a:
	return 0
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	Fn23887(m, au, K, L, ax, ay, az, 0, u)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aC = Fn23560(m, u, e, 0, J, aB, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto y
	}
	k = Fn25472(m, 284)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if k == 0 {
		z = A
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 23913040
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	Fn23274(m, k+4, d)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn23274(m, k+136, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+269)) = uint8(b0)
	b3 = bY ^ 1
	*(*uint8)(unsafe.Add(a, uint32(k)+268)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(k+272))) = 0
	z = k
g:
	Fn23273(m, e)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn23273(m, d)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.G0 = h + 272
	return z
j:
	goto x
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v+p))))
	L = aw
	goto j
w:
	if 4 <= uint32(p) {
		goto d
	}
	v = 23914464
	goto f
v:
	if 4 <= uint32(p) {
		goto d
	}
	v = 23914460
	goto f
u:
	if 4 <= uint32(p) {
		goto d
	}
	v = 23914456
	goto f
t:
	if 4 <= uint32(p) {
		goto d
	}
	v = 23914452
	goto f
y:
	b = Fn25472(m, 716)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if b == 0 {
		z = A
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = aL ^ 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = m.G0
	c = aP - 304
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 23913040
	Fn23274(m, b+4, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn23274(m, b+136, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+269)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b+272))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23912944
	f = b + 284
	G = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = G
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(aS)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 336
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309032
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+440)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 24309316
	g = b + 500
	H = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 552
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309032
	aV = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+656)) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = 24309316
	B = b + 436
	aW = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if aW <= 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+124))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+84))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a0 != 0 {
		goto z
	}
	P = h + 224
A:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+(aY+P)-1))))
	if a1 != 39 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if l == 0 {
		E = -1
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a4 != 0 {
		goto B
	}
	Q = h + 144
C:
	q = a2<<1 + Q
	R = 1
	w = l - R
	C = int32(*(*uint16)(unsafe.Add(a, uint32(q+w<<(uint(R)%32)))))
	if l < 2 {
		x = C
		r = w
		goto m
	}
	if C&64512 != 56320 {
		x = C
		r = w
		goto m
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(q+l<<1-4))))
	if a5&64512 == 55296 {
		goto D
	}
	D = w
E:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(q+D<<1))))
	x = a6
	r = D
m:
	j = x & 65535
	if x&63488 != 55296 {
		n = j
		goto b
	}
	if j&1024 == 0 {
		goto F
	}
	if r <= 0 {
		n = j
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(q+r<<1-2))))
	if U&64512 != 55296 {
		n = j
		goto b
	}
	n = j + U<<10 - 56613888
b:
	E = n
l:
	V = 0
	Fn23796(m, c+152, i, V, V, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn26618(m, c+152, E)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto G
	}
	Fn26605(m, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn26696(m, B)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
H:
	bo = Fn26607(m, c+152)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
I:
	F = b + 652
	bs = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if bs <= 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+124))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+84))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bv != 0 {
		goto J
	}
	Y = h + 92
K:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bt+Y))))
	if bw != 39 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if Z != 0 {
		goto L
	}
	ad = -1
M:
	Fn23796(m, c+152, i, 0, 1, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn26618(m, c+152, ad)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto N
	}
	Fn26605(m, g)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn26696(m, F)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
O:
	bR = Fn26607(m, c+152)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
P:
	m.G0 = c + 304
	z = b
	goto g
k:
	Fn26605(m, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn26696(m, B)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto I
z:
	P = aZ
	goto A
B:
	Q = a3
	goto C
D:
	D = l - 2
	goto E
F:
	S = r + 1
	if S == l {
		n = j
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(q+S<<1))))
	if T&64512 != 56320 {
		n = j
		goto b
	}
	E = j<<10 + T - 56613888
	goto l
G:
	Fn23796(m, c, i, 1, 0, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn26603(m, f, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn26607(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn26648(m, f)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bg {
		goto Q
	}
	W = i + 2360
R:
	X = Fn26707(m, c, W)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn26722(m, B, X)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn26714(m, X)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto H
Q:
	W = i + 1860
	goto R
n:
	Fn26605(m, g)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn26696(m, F)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto P
J:
	Y = bu
	goto K
L:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+124))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bz != 0 {
		goto S
	}
	aa = h + 12
T:
	ab = bx<<1 + aa
	s = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if Z == 1 {
		y = s
		goto h
	}
	if s&64512 != 55296 {
		y = s
		goto h
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+2)))
	if ac&64512 != 56320 {
		y = s
		goto h
	}
	y = s<<10 + ac - 56613888
h:
	ad = y
	goto M
S:
	aa = by
	goto T
N:
	ae = 1
	Fn23796(m, c, i, ae, ae, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn26603(m, g, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn26607(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn26648(m, g)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bJ {
		goto U
	}
	af = i + 2168
V:
	ag = Fn26707(m, c, af)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn26722(m, F, ag)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn26714(m, ag)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto O
U:
	af = i + 1860
	goto V
}
func Fn23943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, f, u, P, v, w, Q, bd, x, R, S, T, U, V, W, b int32
	var c, X, be, Y, bf, Z, bg, aa, bh, ab, bi, ac, bj, ad, bk, ae int32
	var bl, n, af, bm, bn, bo, bp, ag, o, p, ah, ai, aj, y, ak, bq int32
	var z, al, br, bs, g, am, an, bt, ao, ap, bu, aq, ar, bv, as, at int32
	var bw, au, q, av, aw, ax, ay, az, aA, A, aB, bx, aC, B, aD, aE int32
	var aF, aG, i, C, aH, j, k, D, aI, aJ, aK, h, aL, aM, aN, E int32
	var aO, F, G, by, aP, aQ, aR, aS, aT, aU, r, d, e, aV, bz, aW int32
	var bA, aX, bB, aY, bC, aZ, bD, a0, bE, a1, bF, s, bG, a2, a3, bH int32
	var H, bI, a4, I, bJ, t, a5, a6, a7, bK, a8, bL, bM, J, K, L int32
	var a9, ba, N, bN, O, bb, bc, bO, bP, bQ int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l3 - l
	if f <= 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo + f
	bp = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bp | 2048
	ag = 1
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o <= ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	if l < 0 {
		goto b
	}
	p = ag
i:
	if f == 1 {
		i = l2
		C = p
		aH = 0
		goto j
	}
	ah = l3 + (l ^ -1)
	ai = 3
	aj = ah & ai
	if uint32(ai) <= uint32(f-2) {
		goto k
	}
	ay = l2
	az = p
l:
	aA = aj
	A = ay
	aB = az
m:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bx != 0 {
		goto n
	}
	B = aB
o:
	aD = 1
	aE = aA - aD
	if aE != 0 {
		aA = aE
		A = A + aD
		aB = B
		goto m
	}
	aF = B
p:
	aG = f - 1
	i = l2 + aG
	C = aF
	aH = aG
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = f - aH
	D = k - 1
	if D == 0 {
		goto q
	}
	a3 = D << 2
	bH = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[81])))
	H = int32(uint32(bH*int32(uint32(j)>>(uint(D)%32))) >> 17)
	bI = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[82])))
	if H*bI != j {
		goto r
	}
	a4 = C
s:
	I = int32(uint32(H*6554) >> 16)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(I*-10+H)+uint32(_consts[83]))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a4 + bJ
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	a5 = 1 - k
	if t-a5 <= 0 {
		goto a
	}
	a6 = 1
	a7 = 2
	bK = *(*int32)(unsafe.Add(a, uint32(a5<<(uint(a7)%32))+uint32(_consts[82])))
	a8 = k << (uint(a7) % 32)
	bL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[82])))
	bM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[81])))
	J = i + a6
	K = l0 + 9
	L = t - a6
	a9 = I
t:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	N = int32(uint32(int32(uint32(ba)>>(uint(k)%32))*bM) >> 17)
	bN = (ba-N*bL)*bK + a9
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bN)
	if L <= 0 {
		goto a
	}
	O = 1
	bb = K + O
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(N)
	bc = L - O
	if 0 < k+bc {
		J = J + O
		K = bb
		L = bc
		a9 = N
		goto t
	}
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bP == 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bQ | 32
d:
	return
g:
	u = l0 + 9
	if l2 != u {
		goto u
	}
v:
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bm == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bn | 2080
	return
u:
	if l3 <= 0 {
		goto e
	}
	P = l3 & 7
	if P == 0 {
		goto w
	}
	v = l2
	w = u
	Q = P
x:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bd)
	x = 1
	R = v + x
	S = w + x
	T = Q - x
	if T != 0 {
		v = R
		w = S
		Q = T
		goto x
	}
	U = R
	V = S
	W = l3 & -8
y:
	if uint32(l3) < 8 {
		goto e
	}
	b = U
	c = V
	X = W + 8
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
	Y = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+Y))))
	*(*uint8)(unsafe.Add(a, uint32(c+Y))) = uint8(bf)
	Z = 2
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+Z))))
	*(*uint8)(unsafe.Add(a, uint32(c+Z))) = uint8(bg)
	aa = 3
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+aa))))
	*(*uint8)(unsafe.Add(a, uint32(c+aa))) = uint8(bh)
	ab = 4
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+ab))))
	*(*uint8)(unsafe.Add(a, uint32(c+ab))) = uint8(bi)
	ac = 5
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+ac))))
	*(*uint8)(unsafe.Add(a, uint32(c+ac))) = uint8(bj)
	ad = 6
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b+ad))))
	*(*uint8)(unsafe.Add(a, uint32(c+ad))) = uint8(bk)
	ae = 7
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+ae))))
	*(*uint8)(unsafe.Add(a, uint32(c+ae))) = uint8(bl)
	n = 8
	af = X - n
	if n < af {
		b = b + n
		c = c + n
		X = af
		goto z
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	goto v
w:
	U = l2
	V = u
	W = l3
	goto y
k:
	g = l2
	am = p
	an = ah & -4
A:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bt != 0 {
		goto B
	}
	ap = am
C:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if bu != 0 {
		goto D
	}
	ar = ap
E:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if bv != 0 {
		goto F
	}
	at = ar
G:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if bw != 0 {
		goto H
	}
	q = at
I:
	av = 4
	aw = g + av
	ax = an - av
	if ax != 0 {
		g = aw
		am = q
		an = ax
		goto A
	}
	if aj == 0 {
		aF = q
		goto p
	}
	ay = aw
	az = q
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bs)
	return
b:
	br = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = br | 32
	goto f
J:
	if o == 1 {
		goto b
	}
	if 0 < l3 {
		goto K
	}
L:
	if o == 0 {
		goto f
	}
	goto b
h:
	if l < 0 {
		goto J
	}
	p = o
	goto i
K:
	y = l2
	ak = l3 + 1
M:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bq != 0 {
		goto N
	}
	z = 1
	al = ak - z
	if z < al {
		y = y + z
		ak = al
		goto M
	}
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
B:
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ao
	ap = ao
	goto C
D:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aq
	ar = aq
	goto E
F:
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = as
	at = as
	goto G
H:
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = au
	q = au
	goto I
n:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = aC
	B = aC
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bO)
	goto a
q:
	if 5 <= uint32(j) {
		goto O
	}
	if j == 0 {
		goto P
	}
	aK = 3
Q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
P:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aL = l0 + 9
	aM = h & 7
	if aM == 0 {
		goto R
	}
	aN = i
	E = aL
	aO = aM
S:
	F = 1
	G = aN + F
	by = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(by)
	aP = E + F
	aQ = aO - F
	if aQ != 0 {
		aN = G
		E = aP
		aO = aQ
		goto S
	}
	aR = G
	aS = aP
	aT = h & -8
T:
	if uint32(h) < 8 {
		goto a
	}
	aU = aT + 8
	r = 0
U:
	d = aS + r
	e = aR + r
	aV = 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+aV))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bz)
	aW = 2
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(e+aW))))
	*(*uint8)(unsafe.Add(a, uint32(d+aV))) = uint8(bA)
	aX = 3
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e+aX))))
	*(*uint8)(unsafe.Add(a, uint32(d+aW))) = uint8(bB)
	aY = 4
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+aY))))
	*(*uint8)(unsafe.Add(a, uint32(d+aX))) = uint8(bC)
	aZ = 5
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(d+aY))) = uint8(bD)
	a0 = 6
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e+a0))))
	*(*uint8)(unsafe.Add(a, uint32(d+aZ))) = uint8(bE)
	a1 = 7
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e+a1))))
	*(*uint8)(unsafe.Add(a, uint32(d+a0))) = uint8(bF)
	s = 8
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	*(*uint8)(unsafe.Add(a, uint32(d+a1))) = uint8(bG)
	a2 = aU - s
	if s < a2 {
		aU = a2
		r = r + s
		goto U
	}
	goto a
O:
	aI = 5
	if j != aI {
		goto V
	}
	aJ = C + aI
W:
	aK = aJ
	goto Q
V:
	aJ = 7
	goto W
R:
	aR = i
	aS = aL
	aT = h
	goto T
r:
	a4 = 1
	goto s
}
func Fn24377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, du, b, dv, dw, dx, dy, dz, dA, P, dB, dC, e, f, dD, Q int32
	var dE, A, aK, aL, R, dF, dG, dH, dI, g, dJ, aM, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, aN, dX, dY, dZ, d0, d1, d2 int32
	var S, d3, d4, aO, d5, T, d6, d7, aP, d8, c, U, d9, ea, eb, aQ int32
	var aR, aS, aT, ec, aU, aV, aW, aX, V, ed, aY, W, aZ, ee, ef, eg int32
	var eh, a0, ei, ej, ek, a1, B, el, em, en, a2, a3, a4, a5, X, Y int32
	var k, C, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, Z, bg, bh, bi int32
	var aa, ab, l, D, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ac, bt int32
	var bu, bv, ad, ae, n, E, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var af, bG, bH, bI, ag, ah, o, F, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, ai, bT, bU, bV, aj, ak, p, G, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, al, b6, b7, b8, am, an, q, H, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, ao, cj, ck, cl, ap, aq, r, I, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, ar, cw, cx, cy, as, at, s, J int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, au, cJ, cK, cL, av, aw int32
	var t, K, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, ax, cW, cX, cY int32
	var ay, az, u, L, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, aA, c9 int32
	var da, db, aB, aC, v, N, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var aD, d, eo, ep, eq, er, es, dm, et, eu, dn, h, aE, O, aF, aG int32
	var ev, ew, ex, ey, ez, eA, eB, eC, do, w, aH, aI, eD, eE, eF, eG int32
	var eH, aJ, x, eI, eJ, eK, eL, eM, dp, j, eN, eO, eP, eQ, dq, dr int32
	var ds, dt, i, eR, eS, eT, y int32
	_, _, _, _, _, _ = dG, dM, dO, dS, d1, eP
	z = 0
	du = m.G0
	b = du - 1904
	m.G0 = b
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z < dv {
		y = z
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dw == 0 {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, _consts[84]))
	if dx == 0 {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, _consts[84]))
	if dy == 2 {
		goto j
	}
	dz = Fn26563(m, 25706608)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz == 0 {
		goto j
	}
	P = Fn25472(m, 192)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if P != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[85])) = P
	Fn24990(m, 28, 16666)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn26564(m, 25706608)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
j:
	dW = *(*int32)(unsafe.Add(a, _consts[85]))
	if dW == 0 {
		goto i
	}
	aN = Fn25592(m, b+880)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, _consts[85]))
	dZ = Fn25986(m, dY, l0, -1, aN, l1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = Fn25590(m, aN)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	c = dZ
k:
	U = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U < d9 {
		y = U
		goto e
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch ea {
	case 0:
		aS = 9357320
		goto l
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 1904
	return y
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	y = z
	goto e
i:
	S = Fn25002(m, l0, l1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d4 <= 0 {
		goto G
	}
H:
	T = 0
	if S == T {
		c = T
		goto k
	}
	aP = T
I:
	Fn26018(m, S)
	a = m.M
	d8 = m.ExcPending
	if d8 == 0 {
		c = aP
		goto k
	}
a:
	return 0
C:
	dC = m.G0
	e = dC - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 23933752
	f = e + 16
	dD = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dD)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Q == 0 {
		goto J
	}
	A = Fn26959(m, Q)
	a = m.M
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if A <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	aL = aK | -32
L:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A + 1
M:
	R = Fn25984(m, P, f)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = Fn26714(m, f)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(R))) = 23933420
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	g = Fn25472(m, 136)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if g != 0 {
		goto N
	}
O:
	dQ = *(*int32)(unsafe.Add(a, uint32(R)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+36))
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, R, g, e+8)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	m.G0 = e + 80
	goto D
J:
	dE = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dE)
	goto M
K:
	aL = aK&31 | A<<5
	goto L
N:
	aM = Fn26705(m, e+16, 8711367, -1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 0
	dL = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(g))) = 24043244
	*(*int32)(unsafe.Add(a, uint32(g))) = 24043680
	dM = Fn26707(m, g+72, aM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = Fn26714(m, aM)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 23933332
	goto O
P:
	d6 = Fn24568(m, aO, S)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	aP = d6
	goto I
G:
	aO = Fn25472(m, 64)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if aO != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto H
d:
	if i <= 0 {
		goto Q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	m.T0[eS].(func(*base.Module, int32))(m, c)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	y = U
	goto e
m:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch ec {
	case 0:
		W = 9357320
		goto h
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = aS
	goto m
E:
	aS = l0 + 19
	goto l
F:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if aQ != 0 {
		goto T
	}
	aR = 9357320
U:
	aT = aR
	goto m
T:
	aR = aQ
	goto U
n:
	ee = Fn28015(m, aT, aZ)
	a = m.M
	if ee == 0 {
		goto V
	}
	eg = Fn25613(m, l0, 8399958, b+880, 1024, l1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	a0 = 1
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ei {
		goto W
	}
	if eg != 0 {
		goto o
	}
	ej = Fn25613(m, l0, 8627015, b+880, 1024, l1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a1 {
		goto X
	}
	if ej != 0 {
		goto o
	}
	if a1 == -124 {
		goto Y
	}
Z:
	B = -56
aa:
	el = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[86])))
	em = Fn25613(m, l0, el, b+880, 1024, l1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a2 {
		goto b
	}
	if a2 == -124 {
		goto b
	}
	if em != 0 {
		goto ab
	}
ac:
	dm = B + 8
	if dm != 0 {
		B = dm
		goto aa
	}
	et = Fn25613(m, l0, 8610522, b+880, 1024, l1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dn {
		goto b
	}
	if dn == -124 {
		goto b
	}
	if et != 0 {
		goto ad
	}
ae:
	eG = Fn25613(m, l0, 8426661, b+880, 1024, l1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aJ {
		goto b
	}
	if aJ == -124 {
		goto b
	}
	if eG == 0 {
		i = aJ
		goto d
	}
	x = b + 880
	eI = Fn25481(m, x, 8875622)
	a = m.M
	if eI == 0 {
		goto af
	}
	eJ = Fn25481(m, x, 8488275)
	a = m.M
	if eJ == 0 {
		goto ag
	}
	eK = Fn25481(m, x, 8705796)
	a = m.M
	if eK == 0 {
		goto ah
	}
	eL = Fn25481(m, x, 8412208)
	a = m.M
	if eL == 0 {
		goto ai
	}
	eM = Fn25481(m, x, 8476333)
	a = m.M
	if eM != 0 {
		goto aj
	}
	dp = 4100
ak:
	j = dp
f:
	if j < 0 {
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+100))
	eP = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, c, j, l1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dq <= 0 {
		i = dq
		goto d
	}
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dr
	i = dr
	goto d
h:
	aZ = W
	goto n
R:
	W = l0 + 19
	goto h
S:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if aV != 0 {
		W = aV
		goto h
	}
	aW = 9357320
	aX = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aX != 0 {
		goto al
	}
	V = aW
am:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ed == 64 {
		goto an
	}
	aY = V
ao:
	aZ = aY
	goto n
al:
	V = aX
	goto am
an:
	aY = aW
	goto ao
V:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = ef
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	i = a0
	goto d
o:
	dt = 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = dt
	i = dt
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	i = a0
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto Z
b:
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ds
	i = ds
	goto d
ab:
	a3 = b + 880
	if a3 == 0 {
		goto ap
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a5 != 0 {
		goto aq
	}
	bd = a4
ar:
	if bd&255 != 0 {
		goto as
	}
	be = 0
at:
	bf = be
au:
	Z = bf
p:
	if Z == 0 {
		d = 23933664
		goto c
	}
	bg = b + 880
	if bg == 0 {
		goto av
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if bi != 0 {
		goto aw
	}
	bq = bh
ax:
	if bq&255 != 0 {
		goto ay
	}
	br = 0
az:
	bs = br
aA:
	ac = bs
q:
	if ac == 0 {
		d = 23933672
		goto c
	}
	bt = b + 880
	if bt == 0 {
		goto aB
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if bv != 0 {
		goto aC
	}
	bD = bu
aD:
	if bD&255 != 0 {
		goto aE
	}
	bE = 0
aF:
	bF = bE
aG:
	af = bF
r:
	if af == 0 {
		d = 23933680
		goto c
	}
	bG = b + 880
	if bG == 0 {
		goto aH
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if bI != 0 {
		goto aI
	}
	bQ = bH
aJ:
	if bQ&255 != 0 {
		goto aK
	}
	bR = 0
aL:
	bS = bR
aM:
	ai = bS
s:
	if ai == 0 {
		d = 23933688
		goto c
	}
	bT = b + 880
	if bT == 0 {
		goto aN
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if bV != 0 {
		goto aO
	}
	b3 = bU
aP:
	if b3&255 != 0 {
		goto aQ
	}
	b4 = 0
aR:
	b5 = b4
aS:
	al = b5
t:
	if al == 0 {
		d = 23933696
		goto c
	}
	b6 = b + 880
	if b6 == 0 {
		goto aT
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if b8 != 0 {
		goto aU
	}
	cg = b7
aV:
	if cg&255 != 0 {
		goto aW
	}
	ch = 0
aX:
	ci = ch
aY:
	ao = ci
u:
	if ao == 0 {
		d = 23933704
		goto c
	}
	cj = b + 880
	if cj == 0 {
		goto aZ
	}
	ck = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if cl != 0 {
		goto a0
	}
	ct = ck
a1:
	if ct&255 != 0 {
		goto a2
	}
	cu = 0
a3:
	cv = cu
a4:
	ar = cv
v:
	if ar == 0 {
		d = 23933712
		goto c
	}
	cw = b + 880
	if cw == 0 {
		goto a5
	}
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if cy != 0 {
		goto a6
	}
	cG = cx
a7:
	if cG&255 != 0 {
		goto a8
	}
	cH = 0
a9:
	cI = cH
ba:
	au = cI
w:
	if au == 0 {
		d = 23933720
		goto c
	}
	cJ = b + 880
	if cJ == 0 {
		goto bb
	}
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if cL != 0 {
		goto bc
	}
	cT = cK
bd:
	if cT&255 != 0 {
		goto be
	}
	cU = 0
bf:
	cV = cU
bg:
	ax = cV
x:
	if ax == 0 {
		d = 23933728
		goto c
	}
	cW = b + 880
	if cW == 0 {
		goto bh
	}
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if cY != 0 {
		goto bi
	}
	c6 = cX
bj:
	if c6&255 != 0 {
		goto bk
	}
	c7 = 0
bl:
	c8 = c7
bm:
	aA = c8
y:
	if aA == 0 {
		d = 23933736
		goto c
	}
	c9 = b + 880
	if c9 == 0 {
		goto bn
	}
	da = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if db != 0 {
		goto bo
	}
	dj = da
bp:
	if dj&255 != 0 {
		goto bq
	}
	dk = 0
br:
	dl = dk
bs:
	aD = dl
z:
	if aD != 0 {
		goto b
	}
	d = 23933744
c:
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+92))
	m.T0[er].(func(*base.Module, int32, int32, int32, int32))(m, c, eo, ep, l1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto ac
ap:
	Z = -1
	goto p
aq:
	X = b + 881
	Y = 8400201
	k = a4
	C = a5
bt:
	if k&255 == 0 {
		goto bu
	}
	if uint32((C-65)&255) < 26 {
		goto bv
	}
	a6 = C
bw:
	a7 = 255
	if uint32((k-65)&a7) < 26 {
		goto bx
	}
	a8 = k
by:
	a9 = a6&a7 - a8&255
	if a9 != 0 {
		bf = a9
		goto au
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bc = 1
	if bb != 0 {
		X = X + bc
		Y = Y + bc
		k = ba
		C = bb
		goto bt
	}
	bd = ba
	goto ar
bu:
	Z = 1
	goto p
bv:
	a6 = C | 32
	goto bw
bx:
	a8 = k | 32
	goto by
as:
	be = -1
	goto at
av:
	ac = -1
	goto q
aw:
	aa = b + 881
	ab = 8400368
	l = bh
	D = bi
bz:
	if l&255 == 0 {
		goto bA
	}
	if uint32((D-65)&255) < 26 {
		goto bB
	}
	bj = D
bC:
	bk = 255
	if uint32((l-65)&bk) < 26 {
		goto bD
	}
	bl = l
bE:
	bm = bj&bk - bl&255
	if bm != 0 {
		bs = bm
		goto aA
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bp = 1
	if bo != 0 {
		aa = aa + bp
		ab = ab + bp
		l = bn
		D = bo
		goto bz
	}
	bq = bn
	goto ax
bA:
	ac = 1
	goto q
bB:
	bj = D | 32
	goto bC
bD:
	bl = l | 32
	goto bE
ay:
	br = -1
	goto az
aB:
	af = -1
	goto r
aC:
	ad = b + 881
	ae = 8400209
	n = bu
	E = bv
bF:
	if n&255 == 0 {
		goto bG
	}
	if uint32((E-65)&255) < 26 {
		goto bH
	}
	bw = E
bI:
	bx = 255
	if uint32((n-65)&bx) < 26 {
		goto bJ
	}
	by = n
bK:
	bz = bw&bx - by&255
	if bz != 0 {
		bF = bz
		goto aG
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bC = 1
	if bB != 0 {
		ad = ad + bC
		ae = ae + bC
		n = bA
		E = bB
		goto bF
	}
	bD = bA
	goto aD
bG:
	af = 1
	goto r
bH:
	bw = E | 32
	goto bI
bJ:
	by = n | 32
	goto bK
aE:
	bE = -1
	goto aF
aH:
	ai = -1
	goto s
aI:
	ag = b + 881
	ah = 8399948
	o = bH
	F = bI
bL:
	if o&255 == 0 {
		goto bM
	}
	if uint32((F-65)&255) < 26 {
		goto bN
	}
	bJ = F
bO:
	bK = 255
	if uint32((o-65)&bK) < 26 {
		goto bP
	}
	bL = o
bQ:
	bM = bJ&bK - bL&255
	if bM != 0 {
		bS = bM
		goto aM
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bP = 1
	if bO != 0 {
		ag = ag + bP
		ah = ah + bP
		o = bN
		F = bO
		goto bL
	}
	bQ = bN
	goto aJ
bM:
	ai = 1
	goto s
bN:
	bJ = F | 32
	goto bO
bP:
	bL = o | 32
	goto bQ
aK:
	bR = -1
	goto aL
aN:
	al = -1
	goto t
aO:
	aj = b + 881
	ak = 8719561
	p = bU
	G = bV
bR:
	if p&255 == 0 {
		goto bS
	}
	if uint32((G-65)&255) < 26 {
		goto bT
	}
	bW = G
bU:
	bX = 255
	if uint32((p-65)&bX) < 26 {
		goto bV
	}
	bY = p
bW:
	bZ = bW&bX - bY&255
	if bZ != 0 {
		b5 = bZ
		goto aS
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	b2 = 1
	if b1 != 0 {
		aj = aj + b2
		ak = ak + b2
		p = b0
		G = b1
		goto bR
	}
	b3 = b0
	goto aP
bS:
	al = 1
	goto t
bT:
	bW = G | 32
	goto bU
bV:
	bY = p | 32
	goto bW
aQ:
	b4 = -1
	goto aR
aT:
	ao = -1
	goto u
aU:
	am = b + 881
	an = 8634370
	q = b7
	H = b8
bX:
	if q&255 == 0 {
		goto bY
	}
	if uint32((H-65)&255) < 26 {
		goto bZ
	}
	b9 = H
b0:
	ca = 255
	if uint32((q-65)&ca) < 26 {
		goto b1
	}
	cb = q
b2:
	cc = b9&ca - cb&255
	if cc != 0 {
		ci = cc
		goto aY
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cf = 1
	if ce != 0 {
		am = am + cf
		an = an + cf
		q = cd
		H = ce
		goto bX
	}
	cg = cd
	goto aV
bY:
	ao = 1
	goto u
bZ:
	b9 = H | 32
	goto b0
b1:
	cb = q | 32
	goto b2
aW:
	ch = -1
	goto aX
aZ:
	ar = -1
	goto v
a0:
	ap = b + 881
	aq = 8537990
	r = ck
	I = cl
b3:
	if r&255 == 0 {
		goto b4
	}
	if uint32((I-65)&255) < 26 {
		goto b5
	}
	cm = I
b6:
	cn = 255
	if uint32((r-65)&cn) < 26 {
		goto b7
	}
	co = r
b8:
	cp = cm&cn - co&255
	if cp != 0 {
		cv = cp
		goto a4
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cs = 1
	if cr != 0 {
		ap = ap + cs
		aq = aq + cs
		r = cq
		I = cr
		goto b3
	}
	ct = cq
	goto a1
b4:
	ar = 1
	goto v
b5:
	cm = I | 32
	goto b6
b7:
	co = r | 32
	goto b8
a2:
	cu = -1
	goto a3
a5:
	au = -1
	goto w
a6:
	as = b + 881
	at = 8905889
	s = cx
	J = cy
b9:
	if s&255 == 0 {
		goto ca
	}
	if uint32((J-65)&255) < 26 {
		goto cb
	}
	cz = J
cc:
	cA = 255
	if uint32((s-65)&cA) < 26 {
		goto cd
	}
	cB = s
ce:
	cC = cz&cA - cB&255
	if cC != 0 {
		cI = cC
		goto ba
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cF = 1
	if cE != 0 {
		as = as + cF
		at = at + cF
		s = cD
		J = cE
		goto b9
	}
	cG = cD
	goto a7
ca:
	au = 1
	goto w
cb:
	cz = J | 32
	goto cc
cd:
	cB = s | 32
	goto ce
a8:
	cH = -1
	goto a9
bb:
	ax = -1
	goto x
bc:
	av = b + 881
	aw = 8838867
	t = cK
	K = cL
cf:
	if t&255 == 0 {
		goto cg
	}
	if uint32((K-65)&255) < 26 {
		goto ch
	}
	cM = K
ci:
	cN = 255
	if uint32((t-65)&cN) < 26 {
		goto cj
	}
	cO = t
ck:
	cP = cM&cN - cO&255
	if cP != 0 {
		cV = cP
		goto bg
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cS = 1
	if cR != 0 {
		av = av + cS
		aw = aw + cS
		t = cQ
		K = cR
		goto cf
	}
	cT = cQ
	goto bd
cg:
	ax = 1
	goto x
ch:
	cM = K | 32
	goto ci
cj:
	cO = t | 32
	goto ck
be:
	cU = -1
	goto bf
bh:
	aA = -1
	goto y
bi:
	ay = b + 881
	az = 8596401
	u = cX
	L = cY
cl:
	if u&255 == 0 {
		goto cm
	}
	if uint32((L-65)&255) < 26 {
		goto cn
	}
	cZ = L
co:
	c0 = 255
	if uint32((u-65)&c0) < 26 {
		goto cp
	}
	c1 = u
cq:
	c2 = cZ&c0 - c1&255
	if c2 != 0 {
		c8 = c2
		goto bm
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	c5 = 1
	if c4 != 0 {
		ay = ay + c5
		az = az + c5
		u = c3
		L = c4
		goto cl
	}
	c6 = c3
	goto bj
cm:
	aA = 1
	goto y
cn:
	cZ = L | 32
	goto co
cp:
	c1 = u | 32
	goto cq
bk:
	c7 = -1
	goto bl
bn:
	aD = -1
	goto z
bo:
	aB = b + 881
	aC = 8603025
	v = da
	N = db
cr:
	if v&255 == 0 {
		goto cs
	}
	if uint32((N-65)&255) < 26 {
		goto ct
	}
	dc = N
cu:
	dd = 255
	if uint32((v-65)&dd) < 26 {
		goto cv
	}
	de = v
cw:
	df = dc&dd - de&255
	if df != 0 {
		dl = df
		goto bs
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	di = 1
	if dh != 0 {
		aB = aB + di
		aC = aC + di
		v = dg
		N = dh
		goto cr
	}
	dj = dg
	goto bp
cs:
	aD = 1
	goto z
ct:
	dc = N | 32
	goto cu
cv:
	de = v | 32
	goto cw
bq:
	dk = -1
	goto br
ad:
	h = b + 880
	aE = z
cx:
	O = 0
cy:
	aF = O + h
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 0 {
		goto A
	}
	if aG == 45 {
		goto A
	}
	O = O + 1
	goto cy
cz:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+84))
	m.T0[eE].(func(*base.Module, int32, int32, int32, int32))(m, c, b, aI, l1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto ae
cA:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(ev)
	if O == 4 {
		goto cB
	}
	ey = Fn25481(m, h, 8875622)
	a = m.M
	if ey == 0 {
		goto cC
	}
	ez = Fn25481(m, h, 8488275)
	a = m.M
	if ez == 0 {
		goto cD
	}
	eA = Fn25481(m, h, 8705796)
	a = m.M
	if eA == 0 {
		goto cE
	}
	eB = Fn25481(m, h, 8412208)
	a = m.M
	if eB == 0 {
		goto cF
	}
	eC = Fn25481(m, h, 8476333)
	a = m.M
	if eC != 0 {
		goto cG
	}
	do = 4100
cH:
	w = do
g:
	aH = w
cI:
	if aH < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+aE<<2))) = aH
	aI = aE + 1
	if aG != 0 {
		goto cJ
	}
	goto cz
A:
	goto cA
cB:
	ew = Fn25781(m, 4106, h)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aH = ew
	goto cI
cC:
	w = 4096
	goto g
cD:
	w = 4097
	goto g
cE:
	w = 4098
	goto g
cF:
	w = 4099
	goto g
cG:
	do = -1
	goto cH
cJ:
	if aI == 218 {
		goto b
	}
	h = aF + 1
	aE = aI
	goto cx
af:
	j = 4096
	goto f
ag:
	j = 4097
	goto f
ah:
	j = 4098
	goto f
ai:
	j = 4099
	goto f
aj:
	dp = -1
	goto ak
Q:
	y = c
	goto e
}
func Fn24687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, bT, b, bU, bV, ap, aq, F, g, f, G, ar, as, bW, at, H int32
	var au, av, h, aw, I, bX, ax, J, bY, ay, j, az, aA, K, aB, bZ int32
	var L, aC, aD, aE, N, aF, k, b0, aG, aH, l, n, b1, aI, aJ, aK int32
	var o, d, b2, aL, b3, aM, p, q, O, b4, aN, P, b5, aO, r, aP int32
	var aQ, Q, aR, b6, R, aS, aT, aU, S, aV, s, b7, aW, aX, t, u int32
	var b8, b9, ca, aY, cb, cc, v, cd, aZ, a0, a1, T, a2, a3, a4, U int32
	var a5, ce, a6, a7, a8, cf, cg, a9, ch, ci, ba, cj, bb, bc, ck, cl int32
	var V, cm, W, bd, cn, be, bf, X, w, co, bg, bh, cp, bi, cq, cr int32
	var cs, x, bj, ct, cu, cv, e, Y, cw, Z, bk, cx, y, cy, aa, z int32
	var ab, bl, bm, bn, A, cz, bo, cA, cB, bp, bq, cC, br, bs, bt, cD int32
	var ac, bu, bv, bw, bx, ad, cE, by, bz, bA, bB, ae, bC, af, cF, i int32
	var cG, ag, cH, cI, cJ, B, bD, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, c, C, bE, ah, cV, cW, bF, ai, cX, cY, bG, aj, cZ, c0 int32
	var bH, ak, c1, c2, bI, c3, al, bJ, c4, bK, c5, bL, bM, bN, bO, am int32
	var D, bP, c6, c7, c8, bQ, an, c9, da, db, dc, bR, E, bS, dd, de int32
	var df, dg, dh, di, dj, dk int32
	var dl int64
	_, _, _, _, _, _, _, _, _, _, _, _ = b8, cf, ck, cr, cA, cM, cQ, cT, db, df, dh, dj
	ao = 0
	bT = m.G0
	b = bT - 352
	m.G0 = b
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bU&1 != 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bV {
		goto e
	}
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(ap)
	aq = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aq
	F = b + 48 | 8
	g = ao
	f = ao
q:
	G = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	ar = G >> 5
	as = 59
	if g < 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G < 0 {
		goto s
	}
	H = ar
t:
	if g < H {
		goto u
	}
	au = H
v:
	av = at
	h = au
w:
	if G < 0 {
		goto x
	}
	aw = ar
y:
	I = aw - h
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if ax&2 != 0 {
		goto z
	}
	J = bX
A:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ay = base.I32_extend16_s(ax)
	if ay < 0 {
		goto B
	}
	j = ay >> 5
C:
	if h < j {
		goto D
	}
	az = j
E:
	aA = 0
	if aA <= h {
		goto F
	}
	K = aA
G:
	aB = 0
	bZ = m.G0
	L = bZ - 16
	m.G0 = L
	*(*uint16)(unsafe.Add(a, uint32(L)+14)) = uint16(as)
	aC = j - K
	if I < aC {
		goto H
	}
	aD = aC
I:
	aE = 0
	if aE <= I {
		goto J
	}
	N = aE
K:
	if N <= 0 {
		l = aB
		goto f
	}
	aF = N << 1
	k = J + K<<1
L:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if as == b0 {
		goto M
	}
	aG = 2
	aH = aF - aG
	if aH != 0 {
		aF = aH
		k = k + aG
		goto L
	}
	l = aB
f:
	m.G0 = L + 16
	if l != 0 {
		goto N
	}
	n = -1
O:
	if n == -1 {
		goto P
	}
	aK = n
Q:
	o = aK - g
	d = Fn26712(m, b+160, l2, g, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aL = 61
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(b)+164)))
	if aM < 0 {
		goto R
	}
	p = aM >> 5
S:
	q = p & (p >> 31)
	O = p - q
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aN&2 != 0 {
		goto T
	}
	P = b4
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = base.I32_extend16_s(aN)
	if aO < 0 {
		goto V
	}
	r = aO >> 5
W:
	if q < r {
		goto X
	}
	aP = r
Y:
	aQ = 0
	if aQ <= q {
		goto Z
	}
	Q = aQ
aa:
	aR = 0
	b6 = m.G0
	R = b6 - 16
	m.G0 = R
	*(*uint16)(unsafe.Add(a, uint32(R)+14)) = uint16(aL)
	aS = r - Q
	if O < aS {
		goto ab
	}
	aT = aS
ac:
	aU = 0
	if aU <= O {
		goto ad
	}
	S = aU
ae:
	if S <= 0 {
		t = aR
		goto g
	}
	aV = S << 1
	s = P + Q<<1
af:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aL == b7 {
		goto ag
	}
	aW = 2
	aX = aV - aW
	if aX != 0 {
		aV = aX
		s = s + aW
		goto af
	}
	t = aR
g:
	m.G0 = R + 16
	if t != 0 {
		goto ah
	}
	u = -1
ai:
	if u == -1 {
		goto aj
	}
	aY = b + 288
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	if cb&1 != 0 {
		goto ak
	}
al:
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+164)))
	if u <= -2 {
		goto am
	}
	aZ = u + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = v >> 5
	if v < 0 {
		goto an
	}
	T = a1
ao:
	if aZ < T {
		goto ap
	}
	a2 = T
aq:
	a3 = a1
	a4 = a0
	U = a2
ar:
	a5 = 0
	ce = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+292)))
	if a6 < a5 {
		goto as
	}
	a7 = a6 >> 5
at:
	if v < 0 {
		goto au
	}
	a8 = a3
av:
	cf = Fn26751(m, b+288, a5, a7, d, U, a8-U)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a9 = b + 224
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	if ch&1 != 0 {
		goto aw
	}
ax:
	ba = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(b)+228)))
	if bb < ba {
		goto ay
	}
	bc = bb >> 5
az:
	ck = Fn26751(m, b+224, ba, bc, d, 0, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
aA:
	V = b + 288
	cm = *(*int32)(unsafe.Add(a, uint32(V)+16))
	W = int32(*(*int16)(unsafe.Add(a, uint32(V)+4)))
	if W&2 != 0 {
		goto aB
	}
	bd = cm
aC:
	cn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if W < 0 {
		goto aD
	}
	be = W >> 5
aE:
	bf = Fn26975(m, bd, be)
	a = m.M
	if uint32(bf) <= 1 {
		goto aF
	}
	X = bf
aG:
	if f != 0 {
		goto aH
	}
	bi = Fn25472(m, 12)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if bi != 0 {
		e = bi
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	cr = Fn26714(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
c:
	dh = Fn26714(m, b+224)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = Fn26714(m, b+288)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
e:
	m.G0 = b + 352
	return
i:
	df = Fn26714(m, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto c
aI:
	E = C
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Fn24683(m, E)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn24939(m, E)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if bS != 0 {
		E = bS
		goto aJ
	}
	goto c
r:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	av = bW
	h = 0
	goto w
s:
	H = at
	goto t
u:
	au = g
	goto v
x:
	aw = av
	goto y
z:
	J = l2 + 6
	goto A
B:
	j = bY
	goto C
D:
	az = h
	goto E
F:
	K = az
	goto G
H:
	aD = I
	goto I
J:
	N = aD
	goto K
M:
	l = k
	goto f
N:
	n = (l - J) >> 1
	goto O
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aI < 0 {
		goto aK
	}
	aJ = aI >> 5
aL:
	aK = aJ
	goto Q
aK:
	aJ = b1
	goto aL
a:
	return
R:
	p = b3
	goto S
T:
	P = d + 6
	goto U
V:
	r = b5
	goto W
X:
	aP = q
	goto Y
Z:
	Q = aP
	goto aa
ab:
	aT = O
	goto ac
ad:
	S = aT
	goto ae
ag:
	t = s
	goto g
ah:
	u = (t - P) >> 1
	goto ai
aj:
	b8 = Fn26708(m, b+288, d, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn26696(m, b+224)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aA
ak:
	cc = 2
	*(*uint16)(unsafe.Add(a, uint32(aY)+4)) = uint16(cc)
	goto al
am:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a3 = v >> 5
	a4 = cd
	U = 0
	goto ar
an:
	T = a0
	goto ao
ap:
	a2 = aZ
	goto aq
as:
	a7 = ce
	goto at
au:
	a8 = a4
	goto av
aw:
	ci = 2
	*(*uint16)(unsafe.Add(a, uint32(a9)+4)) = uint16(ci)
	goto ax
ay:
	bc = cj
	goto az
aB:
	bd = b + 294
	goto aC
aD:
	be = cn
	goto aE
aF:
	X = 1
	goto aG
j:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	if bE&1 != 0 {
		goto aM
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	al = base.I32_extend16_s(bE)
	if al < 0 {
		goto aN
	}
	bJ = al >> 5
aO:
	if bJ != 0 {
		goto aP
	}
	bL = 65535
aQ:
	bM = bL & 65535
	if uint32(bM) <= 127 {
		goto aR
	}
	am = 38
aS:
	if am == 38 {
		goto aT
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	bQ = c8 + am<<2
	an = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if c == an {
		goto b
	}
	if an != 0 {
		goto aU
	}
k:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c
	if c != 0 {
		da = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = da + 1
	}
b:
	db = Fn26714(m, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bR = n + 1
	if bR != 0 {
		g = bR
		f = C
		goto q
	}
	goto aI
h:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(cw)
	dl = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dl
	Z = b + 288
	bk = 92
	cx = m.G0
	y = cx - 16
	m.G0 = y
	if F == 0 {
		goto aV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(Z)+4)))
	if aa < 0 {
		goto aW
	}
	z = aa >> 5
aX:
	if Y < z {
		goto aY
	}
	ab = z
aZ:
	bl = z - ab
	if o < bl {
		goto a0
	}
	bm = bl
a1:
	bn = 0
	if bn <= o {
		goto a2
	}
	A = bn
a3:
	if A <= bk {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	cA = Fn26974(m, F, bk, A, y+12)
	a = m.M
aV:
	m.G0 = y + 16
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch cB {
	case 0:
		bp = 9357320
		goto l
	case 1:
		goto a6
	case 2:
		goto a7
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	c = cv
	C = f
	goto j
a9:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	x = f
ba:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn24683(m, x)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn24939(m, x)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if bj != 0 {
		x = bj
		goto ba
	}
	goto i
aH:
	w = f
bb:
	co = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if co == X {
		goto a8
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bg != 0 {
		w = bg
		goto bb
	}
	bh = Fn25472(m, 12)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if bh == 0 {
		goto a9
	}
	e = bh
	goto h
aW:
	z = cy
	goto aX
aY:
	ab = Y
	goto aZ
a0:
	bm = o
	goto a1
a2:
	A = bm
	goto a3
a4:
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if aa&2 != 0 {
		goto bc
	}
	bo = cz
bd:
	Fn26466(m, ab<<1+bo, F, A)
	a = m.M
	goto a5
bc:
	bo = b + 294
	goto bd
m:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch cC {
	case 0:
		br = 9357320
		goto n
	case 1:
		goto be
	case 2:
		goto bf
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = bp
	goto m
a6:
	bp = l1 + 5
	goto l
a7:
	bq = l1 + 5
	goto m
o:
	bt = 9357320
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch cD {
	case 0:
		ae = bt
		goto d
	case 1:
		goto bg
	case 2:
		goto bh
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bs = br
	goto o
be:
	br = l1 + 14
	goto n
bf:
	bs = l1 + 23
	goto o
p:
	af = Fn25594(m, b+12, bq, bs, bC, b+48)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	i = Fn24688(m, af, l4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == ag {
		goto bi
	}
	if ag != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = cI + 1
	}
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cJ {
		goto bl
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	cT = Fn25590(m, af)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	c = cS
	C = e
	goto j
d:
	bC = ae
	goto p
bg:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if bA != 0 {
		goto bm
	}
	bB = 9357320
bn:
	ae = bB
	goto d
bh:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bu == 0 {
		ae = bt
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bv != 0 {
		goto bo
	}
	bw = 9357320
	bx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if bx != 0 {
		goto bp
	}
	ad = bw
bq:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cE == 64 {
		goto br
	}
	by = ad
bs:
	bz = by
bt:
	bC = bz + bu
	goto p
bo:
	bz = bv
	goto bt
bp:
	ad = bx
	goto bq
br:
	by = bw
	goto bs
bm:
	bB = l1 + bA + 19
	goto bn
bj:
	Fn26018(m, ag)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto bk
bl:
	if f != 0 {
		goto bu
	}
bv:
	cM = Fn25590(m, af)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn24683(m, e)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn24939(m, e)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn26714(m, d)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto c
bu:
	B = f
bw:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn24683(m, B)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn24939(m, B)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if bD != 0 {
		B = bD
		goto bw
	}
	goto bv
aM:
	switch l3 {
	case 0, 2:
		goto bx
	case 1:
	default:
		goto b
	}
by:
	aj = -40
bz:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[101])))
	bH = cZ + c0<<2
	ak = *(*int32)(unsafe.Add(a, uint32(bH)))
	if c == ak {
		goto bA
	}
	if ak != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(bH))) = c
	if c != 0 {
		c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = c2 + 1
	}
bA:
	bI = aj + 4
	if bI != 0 {
		aj = bI
		goto bz
	}
	goto b
bx:
	ah = -64
bD:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[102])))
	bF = cV + cW<<2
	ai = *(*int32)(unsafe.Add(a, uint32(bF)))
	if c == ai {
		goto bE
	}
	if ai != 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(bF))) = c
	if c != 0 {
		cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = cY + 1
	}
bE:
	bG = ah + 4
	if bG != 0 {
		ah = bG
		goto bD
	}
	if l3 == 0 {
		goto b
	}
	goto by
bF:
	Fn26018(m, ai)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto bG
bB:
	Fn26018(m, ak)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto bC
aN:
	bJ = c3
	goto aO
aP:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if al&2 != 0 {
		goto bH
	}
	bK = c4
bI:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	bL = c5
	goto aQ
bH:
	bK = b + 230
	goto bI
aR:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[103]))))
	if bN == 255 {
		goto bJ
	}
	bO = bN
bK:
	am = base.I32_extend8_s(bO)
	goto aS
bJ:
	bO = 38
	goto bK
aT:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	D = C
bL:
	bP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Fn24683(m, D)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn24939(m, D)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if bP != 0 {
		D = bP
		goto bL
	}
	goto i
aU:
	Fn26018(m, an)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn24806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) int32 {
	a := m.M
	var aj, b, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, q, aG, aH, z, aI, aJ, j, aK int32
	var aL, A, aM, B, C, D, aN, aO, aP, d, c, E, F, aQ, aR, G int32
	var aS, H, f, aT, r, aU, k, I, J, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, K, L, a3, a4, N, g, O, s, a5, l, P, Q, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, R, S, be, bf, bg, bh, T, bi, U, V, bj int32
	var bk, bl, bm, bn, h, bo, bp, W, bq, br, bs, bt, bu, bv, X, bw int32
	var bx, i, Y, t, by, n, Z, aa, bz, bA, bB, bC, bD, bE, bF, ab int32
	var bG, bH, bI, bJ, bK, bL, e, bM, bN, bO, bP, o, bQ, u, bR, v int32
	var bS, ac, ad, bT, ae, af, bU, w, bV, ag, ah, bW, x, bX, y, bY int32
	var p, bZ, b0, ai int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aE, aN, aX, aZ, a3, a8, ba, be, bj, bl, bC, bM, bO
	aj = m.G0
	b = aj - 16
	m.G0 = b
	if l5 != 0 {
		goto h
	}
i:
	switch l1 {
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
	default:
	case 17:
		goto o
	case 18:
		goto p
	case 19:
		goto q
	}
c:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if 31 < uint32(bF) {
		goto d
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	m.T0[bH].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l2, l3, ab, b+8, b+4, b+12)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < bJ {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = bK + bL
	switch l1 {
	case 0, 1, 3, 5:
		goto r
	case 2, 4, 6:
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
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	case 16:
		goto C
	default:
	}
b:
	if l5 == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if b0 != 0 {
		goto D
	}
	ai = 1
E:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ai
d:
	m.G0 = b + 16
	return l4
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto i
j:
	bn = m.G0
	h = bn - 80
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 0
	Fn26561(m, 25707320)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bp == 0 {
		goto F
	}
G:
	bs = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn27846(m, bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if 0 < bt {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	X = Fn25391(m, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if X == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	i = h + 12
	Y = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24309316
	t = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	if t == 0 {
		goto J
	}
	n = Fn26959(m, t)
	a = m.M
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if n <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	aa = Z | -32
L:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n + 1
M:
	bz = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Fn24841(m, bA, i, l4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn26714(m, i)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bE
e:
	m.G0 = h + 80
	goto c
q:
	aP = m.G0
	d = aP - 400
	m.G0 = d
	c = d + 80
	E = d + 144
	F = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	if E == F {
		goto N
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 128
O:
	G = Fn25391(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if G != 0 {
		goto P
	}
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if K < 0 {
		goto R
	}
	L = K >> 5
S:
	if 0 < L {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 23941072
	N = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	g = d + 16
	O = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309316
	s = *(*int32)(unsafe.Add(a, uint32(d+O)))
	if s == 0 {
		goto U
	}
	l = Fn26959(m, s)
	a = m.M
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if l <= 1023 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	Q = P | -32
W:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l + 1
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, N, g, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn26714(m, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if R < 0 {
		goto Y
	}
	S = R >> 5
Z:
	if 0 < S {
		goto aa
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if bg&1 != 0 {
		goto ab
	}
ac:
	T = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if U < T {
		goto ad
	}
	V = U >> 5
ae:
	bj = Fn26711(m, l4, T, V, 23941104, 0, -1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	bl = Fn26714(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.G0 = d + 400
	goto d
p:
	q = 0
	aG = Fn12170(m, l2, 23940660, 23921916, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		j = q
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if z == 0 {
		j = q
		goto g
	}
	aI = Fn25399(m, z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = aI
g:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aK&1 != 0 {
		goto af
	}
ag:
	A = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if B < A {
		goto ah
	}
	C = B >> 5
ai:
	if j != 0 {
		goto aj
	}
	D = 23941016
ak:
	aN = Fn26711(m, l4, A, C, D, 0, -1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
o:
	aE = Fn26720(m, l4, l2+4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto d
n:
	Fn24807(m, l0, l2, 16, 32, l3, l4, l5)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
m:
	Fn24807(m, l0, l2, 2, 4, l3, l4, l5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn26561(m, 25707320)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if au == 0 {
		goto al
	}
am:
	ax = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn27846(m, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ay {
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn24850(m, aA, l2, 4, l3, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn26561(m, 25707320)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if al == 0 {
		goto ao
	}
ap:
	ao = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn27846(m, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ap {
		goto aq
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn24850(m, ar, l2, 2, l3, l4)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto c
	}
a:
	return 0
ao:
	am = Fn24845(m, l0+76, b+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = am
	goto ap
aq:
	Fn26696(m, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
al:
	av = Fn24845(m, l0+76, b+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = av
	goto am
an:
	Fn26696(m, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
af:
	aL = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aL)
	goto ag
ah:
	C = aM
	goto ai
aj:
	D = j
	goto ak
N:
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aQ)
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = d + 16
	aT = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	r = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if r == 0 {
		goto ar
	}
	k = Fn26959(m, r)
	a = m.M
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if k <= 1023 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	J = I | -32
at:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k + 1
au:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, H, f, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn26714(m, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a1
	goto Q
ar:
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aU)
	goto au
as:
	J = I&31 | k<<5
	goto at
R:
	L = a2
	goto S
T:
	a3 = Fn26708(m, l4, c, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
U:
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a5)
	goto X
V:
	Q = P&31 | l<<5
	goto W
Y:
	S = bd
	goto Z
aa:
	be = Fn26708(m, l4, c, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto f
ab:
	bh = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(bh)
	goto ac
ad:
	V = bi
	goto ae
F:
	W = 76
	bq = Fn24845(m, l0+W, h+W)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bq
	goto G
H:
	Fn26696(m, l4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
I:
	Fn26696(m, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
J:
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(by)
	goto M
K:
	aa = Z&31 | n<<5
	goto L
C:
	p = 0
	Fn24809(m, e, p, p, p, p, l4, b+12)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
B:
	y = 0
	Fn24809(m, e, y, 1, y, y, l4, b+12)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
y:
	x = 0
	Fn24809(m, e, 1, x, x, x, l4, b+12)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
x:
	ag = 1
	ah = 0
	Fn24809(m, e, ag, ag, ah, ah, l4, b+12)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
A:
	w = 0
	Fn24809(m, e, w, w, w, 1, l4, b+12)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
z:
	ae = 0
	af = 1
	Fn24809(m, e, ae, af, ae, af, l4, b+12)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
w:
	ac = 1
	ad = 0
	Fn24809(m, e, ac, ad, ad, ac, l4, b+12)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
v:
	v = 1
	Fn24809(m, e, v, v, 0, v, l4, b+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
u:
	u = 1
	Fn24809(m, e, u, 0, u, u, l4, b+12)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
t:
	o = 1
	Fn24809(m, e, o, o, o, o, l4, b+12)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
s:
	bO = Fn24808(m, l0, e, 1, l4, b+12)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
r:
	bM = Fn24808(m, l0, e, 0, l4, b+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
D:
	ai = 2
	goto E
}
func Fn25631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, a7, b, a8, s, ao, ap, W, a9, H, I, X, J, j, aq, Y int32
	var Z, ba, bb, bc, aa, K, bd, ar, c, ab, be, as, L, bf, bg, bh int32
	var bi, bj, bk, bl, bm, N, bn, bo, bp, bq, br, bs, bt, bu, O, bv int32
	var bw, bx, by, bz, P, bA, bB, bC, bD, t, bE, at, bF, au, av, bG int32
	var aw, ac, f, bH, bI, ax, bJ, bK, bL, bM, bN, Q, ay, az, aA, k int32
	var aB, aC, bO, ad, aD, e, aE, aF, bP, d, bQ, bR, ae, R, bS, aG int32
	var aH, aI, bT, B, bU, af, S, l, T, aJ, aK, aL, aM, aN, bV, C int32
	var bW, bX, aO, aP, D, U, ag, ah, ai, bY, aQ, aR, n, u, g, h int32
	var o, bZ, aS, aj, v, aT, b0, aU, ak, w, aV, aW, aX, b1, aY, E int32
	var x, F, y, G, al, z, aZ, b2, a0, p, am, a1, b3, a2, b4, a3 int32
	var b5, a4, b6, a5, an, V, b7, b8, b9, i, q, ca, cb, cc, a6, A int32
	_, _, _, _, _ = bi, bq, by, bJ, bY
	r = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	a8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if r < a8 {
		A = r
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 0 {
		goto n
	}
	ao = l2
o:
	if ao != 0 {
		A = r
		goto e
	}
	if l3 != 0 {
		goto p
	}
	W = 1
q:
	if l1 != 0 {
		goto r
	}
	H = 8884054
s:
	if W <= 0 {
		A = r
		goto e
	}
	I = l0 + 16
	X = 0
	J = l2 & base.B2i32(s != X)
	j = X
	aq = X
	Y = r
t:
	if l3 != 0 {
		goto u
	}
	K = aq
v:
	if K != 0 {
		goto w
	}
	c = 0
x:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ab)
	be = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ab < be {
		goto y
	}
	L = b + 72
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	if H == 0 {
		goto z
	}
	bf = Fn28022(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bf
A:
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bi = Fn25464(m, b, bg, bh, l5)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bk == 0 {
		goto f
	}
	bl = Fn25467(m, b, 95, l5)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	N = b - -64
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	if s == 0 {
		goto B
	}
	bn = Fn28022(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bn
C:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bq = Fn25464(m, bl, bo, bp, l5)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
f:
	if c == 0 {
		goto g
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bs == 0 {
		goto g
	}
	bt = Fn25467(m, b, 95, l5)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	O = b + 56
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	if c == 0 {
		goto D
	}
	bv = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bv
E:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	by = Fn25464(m, bt, bw, bx, l5)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	P = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l5)))
	if P < bA {
		i = P
		q = P
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	t = Fn26443(m, bC, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if t == 0 {
		goto F
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	bF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bF <= at {
		goto G
	}
H:
	Q = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J != 0 {
		goto I
	}
	aA = az
J:
	E = Q
	x = Q
	F = ay
	y = ay
	G = az
	al = Q
	z = aA
h:
	if E != 0 {
		goto K
	}
	p = 0
L:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x|am != 0 {
		goto M
	}
N:
	if F|y != 0 {
		goto O
	}
P:
	if z|G != 0 {
		goto Q
	}
R:
	if c|p != 0 {
		goto S
	}
	a5 = 1
T:
	if a5 == 0 {
		goto b
	}
	if al == 0 {
		i = Y
		q = 1
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	an = 1
	V = 0
	if c == V {
		i = an
		q = V
		goto c
	}
	if p == 0 {
		goto i
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if b7 == 0 {
		goto i
	}
	Fn27074(m, I, p, j)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	i = an
	q = V
c:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ca != 0 {
		goto U
	}
j:
	if q == 0 {
		A = i
		goto e
	}
	a6 = j + 1
	if W != a6 {
		j = a6
		aq = c
		Y = i
		goto t
	}
	A = 0
e:
	m.G0 = b + 80
	return A & 1
n:
	ao = 0
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ap == 0 {
		A = r
		goto e
	}
	W = ap
	goto q
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = a9
	goto s
u:
	Z = 0
	if j < Z {
		aa = Z
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ba <= j {
		aa = Z
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+j<<2)))
	aa = bc
k:
	K = aa
	goto v
w:
	bd = Fn28022(m, K)
	a = m.M
	if 4 <= uint32(bd) {
		goto V
	}
	ar = 0
W:
	c = ar
	goto x
V:
	ar = K
	goto W
y:
	as = 0
	i = as
	q = as
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	goto A
a:
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 0
	goto E
F:
	i = Y
	q = 1
	goto c
d:
	bZ = Fn28015(m, u, 8884054)
	a = m.M
	if bZ != 0 {
		goto X
	}
	aS = l0
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto Z
	}
	ak = v
aa:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J != 0 {
		goto ab
	}
	aV = w
ac:
	if h == 0 {
		E = n
		x = aj
		F = v
		y = ak
		G = w
		al = o
		z = aV
		goto h
	}
	if w != 0 {
		goto ad
	}
	aW = h
ae:
	if J != 0 {
		goto af
	}
	aX = w
ag:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b1 != 0 {
		goto ah
	}
	aY = aX
ai:
	E = n
	x = aj
	F = v
	y = ak
	G = w
	al = o
	z = aY
	goto h
aj:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aB = 95
	aC = Fn28014(m, k, aB)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bO == aB {
		goto ak
	}
	ad = 0
al:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aD)
	e = ad + 1
	aE = 95
	aF = Fn28014(m, e, aE)
	a = m.M
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bP == aE {
		goto am
	}
	d = aD
an:
	if d == 0 {
		goto ao
	}
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bR)
	ae = d - e
ap:
	R = 0
	if ae != 4 {
		goto aq
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32((bS&223-65)&255) < 26) == 0 {
		goto ar
	}
	if d == 0 {
		goto as
	}
	aH = 95
	aI = Fn28014(m, d, aH)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bT == aH {
		goto at
	}
	B = 0
au:
	if B == 0 {
		goto av
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bU)
	af = B - d
	S = d
	l = B
	T = e
aw:
	if af&-2 == 2 {
		goto ax
	}
	D = af
	U = S
	ag = T
	ah = R
	ai = l
l:
	bY = base.B2i32(3 < uint32(D))
	if 3 < uint32(D) {
		goto ay
	}
	aQ = U
az:
	if 3 < uint32(D) {
		goto aA
	}
	aR = 0
aB:
	n = aR
	u = k
	g = ag
	h = ah
	o = aQ
	goto d
G:
	au = 95
	av = Fn28014(m, t, au)
	a = m.M
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bG == au {
		goto aC
	}
	aw = 0
aD:
	if aw == 0 {
		goto aE
	}
	f = Fn25472(m, 56)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if f != 0 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bL {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
m:
	Fn27072(m, l4, f, l5)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bN <= 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto H
aC:
	aw = av
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ac = 0
	n = P
	u = t
	g = ac
	h = ac
	o = ac
	goto d
aF:
	bI = Fn28022(m, t)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 9
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(ax)
	bJ = Fn25464(m, f, t, bI, l5)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto m
I:
	aA = Q
	goto J
ak:
	ad = aC
	goto al
am:
	d = aF
	goto an
ao:
	bQ = Fn28022(m, e)
	a = m.M
	ae = bQ
	goto ap
ax:
	if l == 0 {
		goto aG
	}
	aM = 95
	aN = Fn28014(m, l, aM)
	a = m.M
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bV == aM {
		goto aH
	}
	C = 0
aI:
	if C == 0 {
		goto aJ
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bX)
	aO = C
	aP = C - l
aK:
	D = aP
	U = l
	ag = T
	ah = S
	ai = aO
	goto l
av:
	aJ = Fn28022(m, d)
	a = m.M
	if aJ&-2 != 2 {
		D = aJ
		U = d
		ag = e
		ah = R
		ai = 0
		goto l
	}
	aK = 0
	n = aK
	u = k
	g = e
	h = d
	o = aK
	goto d
aq:
	af = ae
	S = e
	l = d
	T = 0
	goto aw
ar:
	n = e
	u = k
	g = 0
	h = R
	o = d
	goto d
as:
	aG = 0
	n = aG
	u = k
	g = e
	h = R
	o = aG
	goto d
at:
	B = aI
	goto au
aG:
	aL = 0
	n = aL
	u = k
	g = T
	h = S
	o = aL
	goto d
aH:
	C = aN
	goto aI
aJ:
	bW = Fn28022(m, l)
	a = m.M
	aO = 0
	aP = bW
	goto aK
ay:
	aQ = ai
	goto az
aA:
	aR = U
	goto aB
X:
	aS = b + 72
	goto Y
Z:
	if v != 0 {
		goto aL
	}
	aT = g
aM:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b0 != 0 {
		goto aN
	}
	aU = v
aO:
	ak = aU
	goto aa
aL:
	aT = v
	goto aM
aN:
	aU = aT
	goto aO
ab:
	aV = 0
	goto ac
ad:
	aW = w
	goto ae
af:
	aX = 0
	goto ag
ah:
	aY = aW
	goto ai
K:
	if c != 0 {
		goto aP
	}
	aZ = E
aQ:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b2 != 0 {
		goto aR
	}
	a0 = 0
aS:
	p = a0
	goto L
aP:
	aZ = c
	goto aQ
aR:
	a0 = aZ
	goto aS
M:
	a1 = 0
	if base.B2i32(x == a1)^base.B2i32(am == a1) != 0 {
		goto b
	}
	b3 = Fn28015(m, am, x)
	a = m.M
	if b3 != 0 {
		goto b
	}
	goto N
O:
	a2 = 0
	if base.B2i32(y == a2)^base.B2i32(F == a2) != 0 {
		goto b
	}
	b4 = Fn28015(m, F, y)
	a = m.M
	if b4 != 0 {
		goto b
	}
	goto P
Q:
	a3 = 0
	if base.B2i32(G == a3)^base.B2i32(z == a3) != 0 {
		goto b
	}
	b5 = Fn28015(m, G, z)
	a = m.M
	if b5 != 0 {
		goto b
	}
	goto R
S:
	a4 = 0
	if base.B2i32(c == a4)^base.B2i32(p == a4) != 0 {
		goto b
	}
	b6 = Fn28015(m, c, p)
	a = m.M
	a5 = base.B2i32(b6 == 0)
	goto T
i:
	Fn27077(m, I, j)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	i = an
	q = V
	goto c
U:
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn25741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var L, ai, bq, k, br, aj, ak, l, x, bs, al, p, bt, q, y, bu int32
	var N, O, am, z, an, bv, P, ao, bw, bx, Q, R, ap, A, by, aq int32
	var bz, bA, ar, as, bB, at, S, au, av, T, aw, ax, U, V, bC, ay int32
	var az, aA, aB, W, aC, d, e, bD, aD, bE, aE, bF, aF, bG, aG, bH int32
	var aH, bI, aI, bJ, aJ, bK, aK, aL, aM, aN, r, B, aO, s, f, X int32
	var Y, bL, bM, aP, bN, Z, C, bO, aa, t, bP, aQ, aR, c, aS, bQ int32
	var n, bR, bS, bT, bU, bV, bW, bX, D, aT, aU, aV, E, aW, ab, aX int32
	var bY, aY, h, bZ, b0, aZ, a0, F, a1, u, v, a2, b, o, w, i int32
	var b1, b2, b3, b4, b5, G, b6, a3, b7, a4, a5, ac, a6, a7, b8, ad int32
	var a8, a9, b9, ba, ca, bb, cb, H, bc, bd, be, j, cc, cd, ce, cf int32
	var cg, I, ch, bf, ci, bg, bh, ae, bi, bj, cj, af, bk, bl, ck, bm int32
	var cl, bn, cm, J, ag, K, ah, cn, co, cp, bo, cq, cr, g, cs, ct int32
	var cu, cv, bp int32
	_, _ = cs, cu
	L = l5
	if l2 == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai < l2 {
		goto p
	}
	as = ai
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as - l2
	if l4 != 0 {
		goto r
	}
s:
	if uint32(L) <= 1 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 1 < uint32(l4) {
		T = S
		goto u
	}
	au = S
	av = S + 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av
	T = au
u:
	aw = l2 & 7
	if aw == 0 {
		goto w
	}
	ax = aw
	U = T
	V = l1
x:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(bC)
	ay = 2
	az = U + ay
	aA = V + ay
	aB = ax - 1
	if aB != 0 {
		ax = aB
		U = az
		V = aA
		goto x
	}
	W = az
	aC = aA
y:
	if 7 <= uint32((l2-1)&2147483647) {
		goto z
	}
	aN = W
A:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aN
k:
	bp = 1
B:
	return bp
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = br - aj
	l = ak >> 1
	if l < -1 {
		goto l
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if x&16 == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = x & 2
	if al != 0 {
		goto C
	}
	p = bs
D:
	if l == -1 {
		goto E
	}
	if l < p {
		goto F
	}
	am = p
G:
	z = am
H:
	if z <= 1023 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	an = x | -32
J:
	bv = an & 65519
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(bv)
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = l2 + l
	bw = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if bx&2 != 0 {
		goto K
	}
	Q = bw << 1
L:
	if Q < ao {
		goto M
	}
	R = Q
N:
	if R <= 256 {
		goto O
	}
	ap = R
P:
	A = Fn26718(m, P, ap)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	if A == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A + ak
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A + (bq - aj)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if bA&2 != 0 {
		goto R
	}
	ar = bz
S:
	as = ar - l
	goto q
C:
	p = 29
	goto D
E:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al != 0 {
		goto T
	}
	q = bt
U:
	if p <= 0 {
		O = q
		goto m
	}
	y = q
V:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if bu == 0 {
		O = y
		goto m
	}
	N = y + 2
	if uint32(N) < uint32(q+p<<1) {
		y = N
		goto V
	}
	O = N
m:
	z = (O - q) >> 1
	goto H
T:
	q = k + 6
	goto U
F:
	am = l
	goto G
I:
	an = x&31 | z<<5
	goto J
K:
	Q = 58
	goto L
M:
	R = ao
	goto N
O:
	ap = 256
	goto P
c:
	return 0
Q:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	return 0
R:
	ar = 29
	goto S
W:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	B = 1
	if l2 == B {
		s = B
		f = r
		goto d
	}
	if r&64512 != 55296 {
		s = B
		f = r
		goto d
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if aO&64512 != 56320 {
		s = B
		f = r
		goto d
	}
	s = 2
	f = r<<10 + aO - 56613888
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = X - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if bL&64512 != 56320 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Y) <= uint32(bM) {
		goto b
	}
	aP = X - 4
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if bN&64512 != 55296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aP
b:
	Z = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) <= uint32(bO) {
		E = Z
		goto e
	}
	aa = C - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if t&64512 != 56320 {
		c = t
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa) <= uint32(bP) {
		c = t
		goto f
	}
	aQ = C - 4
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if aR&64512 != 55296 {
		c = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aQ
	c = t + aR<<10 - 56613888
f:
	if c&-1024 == 55296 {
		E = Z
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if uint32(c) < uint32(bQ) {
		E = Z
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(c) <= 65535 {
		goto X
	}
	if uint32(c) <= 1114111 {
		goto Y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = bX - 1
g:
	aT = 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(bR+D<<(uint(aT)%32)))))
	if 64511 < uint32(aU) {
		goto Z
	}
	aV = 0
aa:
	E = aV
e:
	if uint32(l4) < uint32(E&255) {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) < 65536 {
		goto ab
	}
	ab = 2
ac:
	aX = ab << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aW + aX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = aW
ad:
	h = aY - 2
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(h+aX))) = uint16(bZ)
	if h != bY {
		aY = h
		goto ad
	}
	if 65535 < uint32(f) {
		goto ae
	}
	aZ = f
af:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aZ)
	a0 = 1
	if uint32(l4) <= uint32(a0) {
		goto ag
	}
ah:
	if l2 <= s {
		bp = a0
		goto B
	}
	F = s
ai:
	a1 = 1
	u = F + a1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1+F<<(uint(a1)%32)))))
	if v&64512 != 55296 {
		b = v
		o = u
		goto h
	}
	if l2 == u {
		b = v
		o = u
		goto h
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1+u<<1))))
	if a2&64512 != 56320 {
		b = v
		o = u
		goto h
	}
	b = v<<10 + a2 - 56613888
	o = F + 2
h:
	if l2 <= o {
		g = L
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto aj
	}
	if b&-1024 == 55296 {
		K = 1
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(b) <= 65535 {
		goto ak
	}
	if uint32(b) <= 1114111 {
		goto al
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	J = cm - 1
i:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(cc+J<<1))))
	if uint32(ag) < 64512 {
		K = ag
		goto n
	}
	g = int32(uint32(ag) >> 1)
a:
	if uint32(b) <= 65535 {
		goto am
	}
	cu = Fn25740(m, l0, b, g&255, l6)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
o:
	if o < l2 {
		F = o
		goto ai
	}
	goto k
r:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(l4) < uint32(bB) {
		goto W
	}
	goto s
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = at
	av = at + l2<<1
	goto v
w:
	W = T
	aC = l1
	goto y
z:
	d = W
	e = aC
an:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bD)
	aD = 2
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e+aD))))
	*(*uint16)(unsafe.Add(a, uint32(d+aD))) = uint16(bE)
	aE = 4
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(e+aE))))
	*(*uint16)(unsafe.Add(a, uint32(d+aE))) = uint16(bF)
	aF = 6
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e+aF))))
	*(*uint16)(unsafe.Add(a, uint32(d+aF))) = uint16(bG)
	aG = 8
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(e+aG))))
	*(*uint16)(unsafe.Add(a, uint32(d+aG))) = uint16(bH)
	aH = 10
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(e+aH))))
	*(*uint16)(unsafe.Add(a, uint32(d+aH))) = uint16(bI)
	aI = 12
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(e+aI))))
	*(*uint16)(unsafe.Add(a, uint32(d+aI))) = uint16(bJ)
	aJ = 14
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e+aJ))))
	*(*uint16)(unsafe.Add(a, uint32(d+aJ))) = uint16(bK)
	aK = 16
	aL = d + aK
	aM = e + aK
	if aM != l1+l2<<1 {
		d = aL
		e = aM
		goto an
	}
	aN = aL
	goto A
X:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS+int32(uint32(c)>>5)&134217726))))
	D = bT + c&63
	goto g
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if !(bU <= c) {
		bW = Fn26383(m, n, c)
		a = m.M
		D = bW
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = bV - 2
	goto g
Z:
	aV = int32(uint32(aU) >> (uint(aT) % 32))
	goto aa
ab:
	ab = 1
	goto ac
ae:
	b0 = f&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(h+2))) = uint16(b0)
	aZ = int32(uint32(f)>>10) - 10304
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + ab<<1
	goto ah
aj:
	i = *(*int32)(unsafe.Add(a, uint32(w)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(b) <= 65535 {
		goto ao
	}
	if uint32(b) <= 1114111 {
		goto ap
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = cb - 1
j:
	bc = 1
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b1+H<<(uint(bc)%32)))))
	if 64511 < uint32(bd) {
		goto aq
	}
	be = 0
ar:
	g = be
	goto a
ao:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+int32(uint32(b)>>5)&134217726))))
	H = b3 + b&63
	goto j
ap:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if b4 <= b {
		goto as
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+22)))
	if b6 != 0 {
		goto at
	}
	a3 = 2040
au:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(G+b>>14<<1+a3))))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(G+int32(uint32(b)>>8)&62+b7<<1))))
	a5 = a4 & 65535
	ac = int32(uint32(b) >> 4)
	a6 = ac & 31
	if 0 <= a4 {
		goto av
	}
	ad = 1
	a8 = 2
	a9 = G + a5&32767<<(uint(ad)%32) + ac&24<<(uint(ad)%32) + int32(uint32(a6)>>(uint(a8)%32))&6
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	ba = ac & 7 << (uint(ad) % 32)
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(a9+ba)+2)))
	bb = b9<<(uint(ba+a8)%32)&196608 | ca
aw:
	H = bb + b&15
	goto j
as:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = b5 - 2
	goto j
at:
	a3 = 128
	goto au
av:
	a7 = 1
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(G+a6<<(uint(a7)%32)+a5<<(uint(a7)%32)))))
	bb = b8
	goto aw
aq:
	be = int32(uint32(bd) >> (uint(bc) % 32))
	goto ar
n:
	ah = 0
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(w)+14)))
	if uint32(K) < uint32(cn) {
		g = ah
		goto a
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(w)+22)))
	if uint32(co) <= uint32(K) {
		g = ah
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)+36))
	bo = cp + K&65534
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cq&128 == 0 {
		g = ah
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bo-2))))
	g = cr
	goto a
ak:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd+int32(uint32(b)>>5)&134217726))))
	J = ce + b&63
	goto i
al:
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cf <= b {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	if ch != 0 {
		goto ay
	}
	bf = 2040
az:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(I+b>>14<<1+bf))))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(I+int32(uint32(b)>>8)&62+ci<<1))))
	bh = bg & 65535
	ae = int32(uint32(b) >> 4)
	bi = ae & 31
	if 0 <= bg {
		goto aA
	}
	af = 1
	bk = 2
	bl = I + bh&32767<<(uint(af)%32) + ae&24<<(uint(af)%32) + int32(uint32(bi)>>(uint(bk)%32))&6
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	bm = ae & 7 << (uint(af) % 32)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(bl+bm)+2)))
	bn = ck<<(uint(bm+bk)%32)&196608 | cl
aB:
	J = bn + b&15
	goto i
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	J = cg - 2
	goto i
ay:
	bf = 128
	goto az
aA:
	bj = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(I+bi<<(uint(bj)%32)+bh<<(uint(bj)%32)))))
	bn = cj
	goto aB
am:
	cs = Fn25742(m, l0, b, g&255, l6)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	goto o
	goto o
}
func Fn26085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, N, O, ad, a1, ae, af, ag, u, l, ah, n, o, ai, c, p int32
	var a2, aj, a3, a4, a5, v, a6, ak, w, al, am, a7, g, an, ao, a8 int32
	var ap, a9, aq, h, d, q, r, P, x, Q, ar, as, at, R, au, y int32
	var av, aw, S, ax, z, ay, az, A, aA, aB, T, aC, aD, U, B, aE int32
	var V, C, D, E, e, s, aF, aG, b, f, i, F, j, aH, W, aI int32
	var aJ, aK, aL, X, G, aM, aN, Y, aO, H, aP, aQ, I, aR, Z, aa int32
	var aS, aT, ab, ba, aU, bb, bc, bd, J, be, aV, K, aW, aX, bf, k int32
	var aY, aZ, bg, a0, bh, L, t int32
	ac = 0
	switch l4&10 - 1 {
	case 0, 2, 3, 4, 5, 6, 8:
		goto k
	case 1:
		goto l
	case 7:
		goto m
	case 9:
		goto n
	default:
	}
	if l3 < l1 {
		goto o
	}
	N = l0
	O = l2
	ad = l1 + 1
p:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(a1)
	ae = 2
	af = 1
	ag = ad - af
	if af < ag {
		N = N + ae
		O = O + ae
		ad = ag
		goto p
	}
	return l1
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	return l1
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	return l1
n:
	C = l0
	D = l1
	E = l3
	e = ac
r:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if s&64512 != 55296 {
		b = s
		f = 1
		goto a
	}
	aF = 1
	if D == aF {
		b = s
		f = aF
		goto a
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	if aG&64512 != 56320 {
		b = s
		f = 1
		goto a
	}
	b = s<<10 + aG - 56613888
	f = 2
a:
	i = D - f
	F = C + f<<1
	if b&-4 == 8204 {
		L = E
		t = e
		goto b
	}
	switch b - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		L = E
		t = e
		goto b
	default:
	}
	j = E - f
	if j < 0 {
		goto s
	}
	if uint32(b) <= 55295 {
		goto t
	}
	if uint32(b) <= 65535 {
		goto u
	}
	if 1114111 < uint32(b) {
		J = 3796
		goto c
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[105]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bc<<1)+uint32(_consts[106]))))
	J = b&31 + bd<<2
c:
	be = int32(*(*int16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[106]))))
	aV = be >> 13
	if aV == -4 {
		goto v
	}
	k = b + aV
f:
	if uint32(k) <= 65535 {
		goto w
	}
	aZ = l2 + e<<1
	bg = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(bg)
	a0 = 2
	bh = k&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aZ+a0))) = uint16(bh)
	L = j
	t = e + a0
b:
	if 0 < i {
		C = F
		D = i
		E = L
		e = t
		goto r
	}
	return t
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = l0 + 2
	d = l1
	q = l2
	r = l3
x:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h-2))))
	if P&65532 == 8204 {
		U = q
		B = r
		goto g
	}
	switch P&65535 - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		U = q
		B = r
		goto g
	default:
	}
	x = r - 1
	if r <= 0 {
		goto y
	}
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(P)
	U = q + 2
	B = x
g:
	aE = 1
	if aE < d {
		h = h + 2
		d = d - aE
		q = U
		r = B
		goto x
	}
	V = B
h:
	return l3 - V
l:
	if l3 < l1 {
		goto q
	}
	u = 0
	l = ac
z:
	ah = 1
	n = u + ah
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0+u<<(uint(ah)%32)))))
	if o&64512 != 55296 {
		c = o
		p = n
		goto d
	}
	if l1 == n {
		c = o
		p = n
		goto d
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0+n<<1))))
	if ai&64512 != 56320 {
		c = o
		p = n
		goto d
	}
	c = o<<10 + ai - 56613888
	p = u + 2
d:
	if uint32(c) <= 55295 {
		goto A
	}
	if uint32(c) <= 65535 {
		goto B
	}
	if 1114111 < uint32(c) {
		v = 3796
		goto e
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[105]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+a4<<1)+uint32(_consts[106]))))
	v = c&31 + a5<<2
e:
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[106]))))
	ak = a6 >> 13
	if ak == -4 {
		goto C
	}
	g = c + ak
i:
	if uint32(g) <= 65535 {
		goto D
	}
	ao = l2 + l<<1
	a8 = int32(uint32(g)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(a8)
	ap = 2
	a9 = g&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(ao+ap))) = uint16(a9)
	aq = l + ap
E:
	if p < l1 {
		u = p
		l = aq
		goto z
	}
	return l1
A:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[106]))))
	v = c&31 + a2<<2
	goto e
B:
	if uint32(c) < 56320 {
		goto F
	}
	aj = 0
G:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aj)+uint32(_consts[106]))))
	v = c&31 + a3<<2
	goto e
F:
	aj = 640
	goto G
C:
	w = -156
H:
	al = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
	am = al & 2097151
	if am == c {
		goto I
	}
	if am <= c {
		goto J
	}
K:
	g = c
	goto i
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>19)&8188)+uint32(_consts[108])))
	g = a7 & 2097151
	goto i
J:
	if w != 0 {
		w = w + 4
		goto H
	}
	goto K
D:
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(l2+l<<(uint(an)%32)))) = uint16(g)
	aq = l + an
	goto E
y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	if d < 2 {
		goto L
	}
	if d&1 != 0 {
		goto M
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	ar = 65535
	as = 65532
	at = h + 2
	R = x - base.B2i32(uint32((Q-8239)&ar) < 65531)&base.B2i32(uint32((Q-8298)&ar) < uint32(as))&base.B2i32(Q&as != 8204)
	au = d - 1
N:
	if d == 2 {
		V = R
		goto h
	}
	y = at
	av = au + 2
	aw = R
O:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	ax = 8239
	z = 65535
	ay = 65531
	az = 8298
	A = 65532
	aA = 8204
	aB = 2
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y+aB))))
	aC = aw - base.B2i32(uint32((S-ax)&z) < uint32(ay))&base.B2i32(uint32((S-az)&z) < uint32(A))&base.B2i32(S&A != aA) - base.B2i32(uint32((T-ax)&z) < uint32(ay))&base.B2i32(uint32((T-az)&z) < uint32(A))&base.B2i32(T&A != aA)
	aD = av - aB
	if 3 < aD {
		y = y + 4
		av = aD
		aw = aC
		goto O
	}
	V = aC
	goto h
L:
	return l3 - x
M:
	at = h
	R = x
	au = d
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	if i <= 0 {
		ab = j
		goto j
	}
	aH = 1
	if i&aH != 0 {
		goto P
	}
	aK = F
	aL = i
	X = j
Q:
	if f+aH == D {
		ab = X
		goto j
	}
	G = aK
	aM = aL + 2
	aN = X
R:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	aO = 8239
	H = 65535
	aP = 65531
	aQ = 8298
	I = 65532
	aR = 8204
	Z = 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(G+Z))))
	aS = aN - base.B2i32(uint32((Y-aO)&H) < uint32(aP))&base.B2i32(uint32((Y-aQ)&H) < uint32(I))&base.B2i32(Y&I != aR) - base.B2i32(uint32((aa-aO)&H) < uint32(aP))&base.B2i32(uint32((aa-aQ)&H) < uint32(I))&base.B2i32(aa&I != aR)
	aT = aM - Z
	if Z < aT {
		G = G + 4
		aM = aT
		aN = aS
		goto R
	}
	ab = aS
j:
	return l3 - ab
P:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	aI = 65535
	aJ = 65532
	aK = F + 2
	aL = i - 1
	X = j - base.B2i32(uint32((W-8239)&aI) < 65531)&base.B2i32(uint32((W-8298)&aI) < uint32(aJ))&base.B2i32(W&aJ != 8204)
	goto Q
t:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[106]))))
	J = b&31 + ba<<2
	goto c
u:
	if uint32(b) < 56320 {
		goto S
	}
	aU = 0
T:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aU)+uint32(_consts[106]))))
	J = b&31 + bb<<2
	goto c
S:
	aU = 640
	goto T
v:
	K = -156
U:
	aW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[107])))
	aX = aW & 2097151
	if aX == b {
		goto V
	}
	if aX <= b {
		goto W
	}
X:
	k = b
	goto f
V:
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>19)&8188)+uint32(_consts[108])))
	k = bf & 2097151
	goto f
W:
	if K != 0 {
		K = K + 4
		goto U
	}
	goto X
w:
	aY = 1
	*(*uint16)(unsafe.Add(a, uint32(l2+e<<(uint(aY)%32)))) = uint16(k)
	L = j
	t = e + aY
	goto b
}
func Fn26579(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, cy, o, cz, cA, cB, p, aZ, a0, cC, a1, a2, cD, i, cE, a3 int32
	var a4, j, b, a5, cF, a6, ab, ac, a7, cG, a8, a9, ba, bb, cH, bc int32
	var bd, be, ad, bf, bg, bh, ae, af, bi, cI, bj, bk, bl, E, ag, bm int32
	var ah, bn, F, ai, aj, bo, bp, ak, al, bq, cJ, br, bs, bt, G, am int32
	var an, bu, bv, bw, bx, by, ao, bz, H, cK, bA, bB, c, ap, aq, bC int32
	var bD, ar, as, bE, cL, bF, bG, bH, at, I, bI, cM, q, d, cN, J int32
	var cO, bJ, bK, K, k, bL, L, au, cP, cQ, cR, bM, av, r, aw, e int32
	var f, ax, N, s, bN, ay, az, t, bO, bP, bQ, bR, aA, aB, aC, O int32
	var aD, aE, P, Q, bS, bT, R, u, aF, bU, v, w, aG, g, bV, cS int32
	var bW, bX, cT, bY, cU, S, l, aH, bZ, cV, b0, aI, b1, b2, b3, aJ int32
	var aK, b4, cW, b5, aL, b6, b7, aM, aN, b8, cX, b9, ca, cb, x, y int32
	var T, U, V, cY, W, aO, cc, z, A, aP, h, cd, cZ, ce, cf, c0 int32
	var cg, c1, X, n, aQ, ch, c2, ci, aR, cj, ck, cl, aS, aT, cm, c3 int32
	var cn, aU, co, cp, aV, aW, cq, c4, cr, cs, ct, B, C, Y, Z, cu int32
	var D, cv, cw, cx, c5, aX, aY int32
	aa = 0
	cy = m.G0
	o = cy - 176
	m.G0 = o
	cz = *(*int32)(unsafe.Add(a, _consts[109]))
	if cz != 0 {
		aX = 1
		aY = o
		goto d
	}
	cA = Fn26566(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto c
	}
	if cA == 0 {
		aX = 0
		aY = o
		goto d
	}
	p = -18
n:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[110]))))
	a0 = int32(uint32(aZ)>>3) & 28
	cC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[111]))) = int32(int64(cC) | int64(int32(1)<<(uint(aZ)%32)))
	if p != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, _consts[112]))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = i + cE
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != 0 {
		goto p
	}
	bB = aa
	c = o
q:
	ap = bB
	aq = aa
r:
	bC = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[113])))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if bD == 0 {
		goto s
	}
	ar = 9
	as = bD
t:
	bE = int32(uint32(as)>>3) & 28
	cL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[111])))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[111]))) = int32(int64(cL) | int64(bF<<(uint(as)%32)))
	bG = ar + bF
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ar+bC-8))))
	if bH != 0 {
		ar = bG
		as = bH
		goto t
	}
	at = bG
u:
	if ap < at {
		goto v
	}
	I = ap
w:
	bI = aq + 1
	if bI != 33 {
		ap = I
		aq = bI
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	d = Fn25472(m, q)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	if d == 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	base.MemoryFill(m, d, int32(0), q)
e:
	J = *(*int32)(unsafe.Add(a, _consts[112]))
	cO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bJ = J + cO
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if bK != 0 {
		goto x
	}
	cx = I
y:
	if d != 0 {
		goto z
	}
f:
	*(*int32)(unsafe.Add(a, _consts[109])) = cx
	aX = 1
	aY = c
d:
	m.G0 = aY + 176
	return aX
c:
	return 0
o:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[114]))))
	a2 = int32(uint32(a1)>>3) & 28
	cD = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[111]))) = int32(int64(cD) | int64(int32(1)<<(uint(a1)%32)))
	p = p + 2
	goto n
p:
	j = aa
	b = a3 + 4
	a5 = a4
A:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch cF {
	case 0:
		goto B
	case 1:
		goto C
	default:
		H = j
	}
g:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	bA = a5 - 1
	if bA != 0 {
		j = H
		b = b + cK
		a5 = bA
		goto A
	}
	bB = H
	c = o
	goto q
C:
	be = b + 12
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bf = ad << 1
	bg = be + bf
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if bh == 0 {
		goto D
	}
	ae = bh
	af = 0
E:
	bi = int32(uint32(ae)>>3) & 28
	cI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[111])))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[111]))) = int32(int64(cI) | int64(bj<<(uint(ae)%32)))
	bk = af + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af+(bf+b+13)))))
	if bl != 0 {
		ae = bl
		af = bk
		goto E
	}
	E = bk
F:
	if ad != 0 {
		goto G
	}
	ao = E
H:
	if j < ao {
		goto I
	}
	bz = j
J:
	H = bz
	goto g
B:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if a6 == 0 {
		goto K
	}
	ab = 0
	ac = a6
L:
	a7 = int32(uint32(ac)>>3) & 28
	cG = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[111])))
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[111]))) = int32(int64(cG) | int64(a8<<(uint(ac)%32)))
	a9 = ab + a8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ab+(b+13)))))
	if ba != 0 {
		ab = a9
		ac = ba
		goto L
	}
	bb = a9
M:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bc = bb + cH
	if j < bc {
		goto N
	}
	bd = j
O:
	H = bd
	goto g
K:
	bb = 0
	goto M
N:
	bd = bc
	goto O
D:
	E = 0
	goto F
G:
	ag = bg + E + 1
	bm = E
	ah = 0
P:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(be+ah<<1))))
	if bn == 0 {
		goto Q
	}
	F = ag
	ai = bn
	aj = 0
R:
	bo = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bp != 0 {
		goto S
	}
	G = bo
T:
	if aj < G {
		goto U
	}
	am = aj
V:
	an = 1
	bu = G + F + an
	if an < ai {
		F = bu
		ai = ai - an
		aj = am
		goto R
	}
	bv = bu
	bw = am
W:
	bx = bm + bw
	by = ah + 1
	if by != ad {
		ag = bv
		bm = bx
		ah = by
		goto P
	}
	ao = bx
	goto H
Q:
	bv = ag
	bw = 0
	goto W
S:
	ak = bo
	al = bp
X:
	bq = int32(uint32(al)>>3) & 28
	cJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[111])))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[111]))) = int32(int64(cJ) | int64(br<<(uint(al)%32)))
	bs = ak + br
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(F+1)))))
	if bt != 0 {
		ak = bs
		al = bt
		goto X
	}
	G = bs
	goto T
U:
	am = G
	goto V
I:
	bz = ao
	goto J
s:
	at = 9
	goto u
v:
	I = at
	goto w
x:
	K = i + 18
	k = cM + i
	bL = I
	L = bJ + 2
	au = bK
Y:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	bM = 16
	av = 0
	r = av
	aw = cP + (J + cQ + cR<<(uint(bM)%32))
	e = c + 96
	f = c + bM
	ax = av
	N = av
Z:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if 12 <= uint32(ax&65535) {
		goto aa
	}
	if 191 < uint32(s&255) {
		goto ab
	}
	ay = int32(uint32(s&240) >> 4)
ac:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	az = r + ay
	t = s & 15
	if 11 < uint32(t) {
		goto ad
	}
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(az)
	bP = 4
	aA = az + t
	aB = f + bP
	aC = t
	O = N + 2
	aD = e + bP
h:
	aE = aw + 1
	if uint32(O&65535) < 32 {
		r = aA
		aw = aE
		e = aD
		f = aB
		ax = aC
		N = O
		goto Z
	}
	P = 0
	Q = bL
ae:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+96+P))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE + bS
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+16+P))))
	if bT == 0 {
		D = Q
		goto i
	}
	R = c + 12
	u = aE + (bS + bT)
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if u == aF {
		goto af
	}
	bU = k + 1
	v = aF
	w = 0
ag:
	aG = v + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if g == 59 {
		goto ah
	}
	if uint32(q) <= uint32(g) {
		goto ai
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(K+g<<1))))
	if bX != 65534 {
		goto aj
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bY = cT | g<<8
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(K+bY<<1))))
	S = bY
	l = cU
	aH = v + 2
ak:
	if l == 65535 {
		goto al
	}
	if d != 0 {
		goto am
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	if b7 == 0 {
		goto an
	}
	aM = 0
	aN = b7
ao:
	b8 = int32(uint32(aN)>>3) & 28
	cX = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[111])))
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[111]))) = int32(int64(cX) | int64(b9<<(uint(aN)%32)))
	ca = aM + b9
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aM+(l+bU)))))
	if cb != 0 {
		aM = ca
		aN = cb
		goto ao
	}
	x = ca
a:
	y = aH
	T = x + w
j:
	if u != y {
		v = y
		w = T
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	U = T
k:
	if Q < U {
		goto ap
	}
	V = Q
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == cY {
		D = V
		goto i
	}
	W = c + 12
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if u == aO {
		goto ar
	}
	cc = k + 1
	z = aO
	A = 0
as:
	aP = z + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if h == 59 {
		goto at
	}
	if uint32(q) <= uint32(h) {
		goto au
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(K+h<<1))))
	if cf != 65534 {
		goto av
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	cg = c0 | h<<8
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(K+cg<<1))))
	X = cg
	n = c1
	aQ = z + 2
aw:
	if n == 65535 {
		goto ax
	}
	if d != 0 {
		goto ay
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	if cp == 0 {
		goto az
	}
	aV = 0
	aW = cp
aA:
	cq = int32(uint32(aW)>>3) & 28
	c4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[111])))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[111]))) = int32(int64(c4) | int64(cr<<(uint(aW)%32)))
	cs = aV + cr
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aV+(n+cc)))))
	if ct != 0 {
		aV = cs
		aW = ct
		goto aA
	}
	B = cs
b:
	C = aQ
	Y = B + A
l:
	if u != C {
		z = C
		A = Y
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	Z = Y
m:
	if V < Z {
		goto aB
	}
	cu = V
aC:
	D = cu
i:
	cv = P + 2
	if cv != 64 {
		P = cv
		Q = D
		goto ae
	}
	cw = 1
	if cw < au {
		bL = D
		L = L + 6
		au = au - cw
		goto Y
	}
	cx = D
	goto y
ab:
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	bQ = s&63 + 12
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bQ)
	bR = 2
	aA = r + bQ
	aB = f + bR
	aC = 0
	O = N + 1
	aD = e + bR
	goto h
aa:
	bN = 4
	ay = ax<<(uint(bN)%32)&48 | int32(uint32(s&240)>>(uint(bN)%32)) + 12
	goto ac
ad:
	bO = 2
	aA = az
	aB = f + bO
	aC = t
	O = N + 1
	aD = e + bO
	goto h
af:
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
	U = 0
	goto k
ah:
	*(*int32)(unsafe.Add(a, uint32(R))) = aG
	U = w
	goto k
ai:
	bV = int32(uint32(g)>>3) & 28
	cS = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[111])))
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[111]))) = int32(int64(cS) | int64(bW<<(uint(g)%32)))
	y = aG
	T = w + bW
	goto j
aj:
	S = g
	l = bX
	aH = aG
	goto ak
al:
	bZ = int32(uint32(S)>>3) & 28
	cV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[111])))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[111]))) = int32(int64(cV) | int64(b0<<(uint(S)%32)))
	y = aH
	T = w + b0
	goto j
am:
	aI = d + S
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if b1 != 0 {
		x = b1
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	if b2 == 0 {
		goto aD
	}
	aJ = 0
	aK = b2
aE:
	b4 = int32(uint32(aK)>>3) & 28
	cW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[111])))
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[111]))) = int32(int64(cW) | int64(b5<<(uint(aK)%32)))
	aL = aJ + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+(l+bU)))))
	if b6 != 0 {
		aJ = aL
		aK = b6
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aL)
	x = aL
	goto a
aD:
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(b3)
	x = b3
	goto a
an:
	x = 0
	goto a
ap:
	V = U
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(W))) = aO
	Z = 0
	goto m
at:
	*(*int32)(unsafe.Add(a, uint32(W))) = aP
	Z = A
	goto m
au:
	cd = int32(uint32(h)>>3) & 28
	cZ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[111])))
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[111]))) = int32(int64(cZ) | int64(ce<<(uint(h)%32)))
	C = aP
	Y = A + ce
	goto l
av:
	X = h
	n = cf
	aQ = aP
	goto aw
ax:
	ch = int32(uint32(X)>>3) & 28
	c2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[111])))
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[111]))) = int32(int64(c2) | int64(ci<<(uint(X)%32)))
	C = aQ
	Y = A + ci
	goto l
ay:
	aR = d + X
	cj = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if cj != 0 {
		B = cj
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	if ck == 0 {
		goto aF
	}
	aS = 0
	aT = ck
aG:
	cm = int32(uint32(aT)>>3) & 28
	c3 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[111])))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[111]))) = int32(int64(c3) | int64(cn<<(uint(aT)%32)))
	aU = aS + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aS+(n+cc)))))
	if co != 0 {
		aS = aU
		aT = co
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(aU)
	B = aU
	goto b
aF:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cl)
	B = cl
	goto b
az:
	B = 0
	goto b
aB:
	cu = Z
	goto aC
z:
	Fn25474(m, d)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn27386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, b, bh, bi, bj, bk, bl, bm, s, t, u, bn, l, v, bo, n int32
	var o, k, bp, p, q, r, bq, br, bs, be, bt, bf, bu, bg, bv, bw int32
	var w, x, y, bB, z, A, c, bC, B, C, bD, D, E, bE, F, G int32
	var H, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, I, J, K, bV, L, N, d, bW, O, P, bX, Q, R, bY, S int32
	var T, U, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, V, W, X, cf, Y, Z, e, cg, aa, ab, ch, ac, ad, ci int32
	var ae, af, ag, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, ah, ai, aj, cz, ak, al, f, cA, am, an, cB, ao, ap int32
	var cC, aq, ar, as, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, at, au, av, cT, aw, ax, g, cU, ay, az, cV, aA int32
	var aB, cW, aC, aD, aE, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, aF, aG, aH, dd, aI, aJ, h, de, aK, aL, df int32
	var aM, aN, dg, aO, aP, aQ, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, aR, aS, aT, dx, aU, aV, i, dy, aW, aX int32
	var dz, aY, aZ, dA, a0, a1, a2, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, a3, a4, dR, a5, a6, j, dS, a7, a8 int32
	var dT, a9, ba, dU, bb, bc, bd, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bx int32
	var by, bz, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6 int64
	bA = m.G0
	b = bA - 288
	m.G0 = b
	bh = 4
	bi = *(*int32)(unsafe.Add(a, uint32(l1+bh)))
	bj = 8
	bk = *(*int32)(unsafe.Add(a, uint32(l1+bj)))
	bl = 12
	bm = *(*int32)(unsafe.Add(a, uint32(l1+bl)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+bh)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = l2 + 112
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = v ^ 33620224
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	n = l2 + 96
	*(*int32)(unsafe.Add(a, uint32(n))) = v ^ 1427652059
	o = l2 + 80
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	k = l2 - -64
	bp = v ^ bn
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	by = -2510557285622673120
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = by
	p = l2 + 48
	bz = -1067420811828642341
	*(*int64)(unsafe.Add(a, uint32(p))) = bz
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = 7095959494080274965
	q = l2 + 32
	*(*int64)(unsafe.Add(a, uint32(q))) = 939006032783409408
	*(*int64)(unsafe.Add(a, uint32(l2+24))) = by
	r = l2 + 16
	*(*int64)(unsafe.Add(a, uint32(r))) = bz
	*(*int32)(unsafe.Add(a, uint32(l2))) = bp
	bq = u ^ 1652156816
	*(*int32)(unsafe.Add(a, uint32(l2+124))) = bq
	br = t ^ 1496785429
	*(*int32)(unsafe.Add(a, uint32(l2+120))) = br
	bs = s ^ 218629379
	*(*int32)(unsafe.Add(a, uint32(l2+116))) = bs
	*(*int32)(unsafe.Add(a, uint32(l2+108))) = u ^ -584534669
	*(*int32)(unsafe.Add(a, uint32(l2+104))) = t ^ 1110511904
	*(*int32)(unsafe.Add(a, uint32(l2+100))) = s ^ -248528275
	*(*int32)(unsafe.Add(a, uint32(l2+92))) = bq
	*(*int32)(unsafe.Add(a, uint32(l2+88))) = br
	*(*int32)(unsafe.Add(a, uint32(l2+84))) = bs
	be = l2 + 76
	bt = u ^ bm
	*(*int32)(unsafe.Add(a, uint32(be))) = bt
	bf = l2 + 72
	bu = t ^ bk
	*(*int32)(unsafe.Add(a, uint32(bf))) = bu
	bg = l2 + 68
	bv = s ^ bi
	*(*int32)(unsafe.Add(a, uint32(bg))) = bv
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bv
	bw = 10
	for {
		ej = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+280)) = ej
		ek = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = ek
		el = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = el
		em = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = em
		en = *(*int64)(unsafe.Add(a, uint32(l)))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = en
		eo = *(*int64)(unsafe.Add(a, uint32(l)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = eo
		w = b + 256
		x = b + 240
		y = b + 224
		bB = *(*int32)(unsafe.Add(a, uint32(y)))
		z = *(*int32)(unsafe.Add(a, uint32(x)+12))
		A = 22
		c = 1020
		bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(A)%32))&c)+uint32(_consts[115])))
		B = *(*int32)(unsafe.Add(a, uint32(x)+8))
		C = 14
		bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(C)%32))&c)+uint32(_consts[116])))
		D = *(*int32)(unsafe.Add(a, uint32(x)+4))
		E = 6
		bE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(E)%32))&c)+uint32(_consts[117])))
		F = *(*int32)(unsafe.Add(a, uint32(x)))
		G = 255
		H = 2
		bF = *(*int32)(unsafe.Add(a, uint32(F&G<<(uint(H)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(w))) = bB ^ (bC ^ (bD ^ (bE ^ bF)))
		bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
		bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(A)%32))&c)+uint32(_consts[115])))
		bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(C)%32))&c)+uint32(_consts[116])))
		bJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(E)%32))&c)+uint32(_consts[117])))
		bK = *(*int32)(unsafe.Add(a, uint32(D&G<<(uint(H)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(w)+4)) = bG ^ (bH ^ (bI ^ (bJ ^ bK)))
		bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
		bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(A)%32))&c)+uint32(_consts[115])))
		bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(C)%32))&c)+uint32(_consts[116])))
		bO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(E)%32))&c)+uint32(_consts[117])))
		bP = *(*int32)(unsafe.Add(a, uint32(B&G<<(uint(H)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(w)+8)) = bL ^ (bM ^ (bN ^ (bO ^ bP)))
		bQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
		bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(A)%32))&c)+uint32(_consts[115])))
		bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(C)%32))&c)+uint32(_consts[116])))
		bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(E)%32))&c)+uint32(_consts[117])))
		bU = *(*int32)(unsafe.Add(a, uint32(z&G<<(uint(H)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(w)+12)) = bQ ^ (bR ^ (bS ^ (bT ^ bU)))
		ep = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = ep
		eq = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l))) = eq
		er = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = er
		es = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = es
		et = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(b)+192)) = et
		eu = *(*int64)(unsafe.Add(a, uint32(n)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+200)) = eu
		I = b + 256
		J = b + 208
		K = b + 192
		bV = *(*int32)(unsafe.Add(a, uint32(K)))
		L = *(*int32)(unsafe.Add(a, uint32(J)+12))
		N = 22
		d = 1020
		bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(N)%32))&d)+uint32(_consts[115])))
		O = *(*int32)(unsafe.Add(a, uint32(J)+8))
		P = 14
		bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(P)%32))&d)+uint32(_consts[116])))
		Q = *(*int32)(unsafe.Add(a, uint32(J)+4))
		R = 6
		bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(R)%32))&d)+uint32(_consts[117])))
		S = *(*int32)(unsafe.Add(a, uint32(J)))
		T = 255
		U = 2
		bZ = *(*int32)(unsafe.Add(a, uint32(S&T<<(uint(U)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(I))) = bV ^ (bW ^ (bX ^ (bY ^ bZ)))
		b0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
		b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(N)%32))&d)+uint32(_consts[115])))
		b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(P)%32))&d)+uint32(_consts[116])))
		b3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(R)%32))&d)+uint32(_consts[117])))
		b4 = *(*int32)(unsafe.Add(a, uint32(Q&T<<(uint(U)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = b0 ^ (b1 ^ (b2 ^ (b3 ^ b4)))
		b5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
		b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(N)%32))&d)+uint32(_consts[115])))
		b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(P)%32))&d)+uint32(_consts[116])))
		b8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(R)%32))&d)+uint32(_consts[117])))
		b9 = *(*int32)(unsafe.Add(a, uint32(O&T<<(uint(U)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(I)+8)) = b5 ^ (b6 ^ (b7 ^ (b8 ^ b9)))
		ca = *(*int32)(unsafe.Add(a, uint32(K)+12))
		cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(N)%32))&d)+uint32(_consts[115])))
		cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(P)%32))&d)+uint32(_consts[116])))
		cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(R)%32))&d)+uint32(_consts[117])))
		ce = *(*int32)(unsafe.Add(a, uint32(L&T<<(uint(U)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(I)+12)) = ca ^ (cb ^ (cc ^ (cd ^ ce)))
		ev = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = ev
		ew = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(n))) = ew
		ex = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = ez
		eA = *(*int64)(unsafe.Add(a, uint32(o)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = eA
		V = b + 256
		W = b + 176
		X = b + 160
		cf = *(*int32)(unsafe.Add(a, uint32(X)))
		Y = *(*int32)(unsafe.Add(a, uint32(W)+12))
		Z = 22
		e = 1020
		cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(Z)%32))&e)+uint32(_consts[115])))
		aa = *(*int32)(unsafe.Add(a, uint32(W)+8))
		ab = 14
		ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ab)%32))&e)+uint32(_consts[116])))
		ac = *(*int32)(unsafe.Add(a, uint32(W)+4))
		ad = 6
		ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ad)%32))&e)+uint32(_consts[117])))
		ae = *(*int32)(unsafe.Add(a, uint32(W)))
		af = 255
		ag = 2
		cj = *(*int32)(unsafe.Add(a, uint32(ae&af<<(uint(ag)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(V))) = cf ^ (cg ^ (ch ^ (ci ^ cj)))
		ck = *(*int32)(unsafe.Add(a, uint32(X)+4))
		cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(Z)%32))&e)+uint32(_consts[115])))
		cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ab)%32))&e)+uint32(_consts[116])))
		cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(ad)%32))&e)+uint32(_consts[117])))
		co = *(*int32)(unsafe.Add(a, uint32(ac&af<<(uint(ag)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(V)+4)) = ck ^ (cl ^ (cm ^ (cn ^ co)))
		cp = *(*int32)(unsafe.Add(a, uint32(X)+8))
		cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(Z)%32))&e)+uint32(_consts[115])))
		cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ab)%32))&e)+uint32(_consts[116])))
		cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ad)%32))&e)+uint32(_consts[117])))
		ct = *(*int32)(unsafe.Add(a, uint32(aa&af<<(uint(ag)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(V)+8)) = cp ^ (cq ^ (cr ^ (cs ^ ct)))
		cu = *(*int32)(unsafe.Add(a, uint32(X)+12))
		cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(Z)%32))&e)+uint32(_consts[115])))
		cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(ab)%32))&e)+uint32(_consts[116])))
		cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(ad)%32))&e)+uint32(_consts[117])))
		cy = *(*int32)(unsafe.Add(a, uint32(Y&af<<(uint(ag)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(V)+12)) = cu ^ (cv ^ (cw ^ (cx ^ cy)))
		eB = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = eB
		eC = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(o))) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = eD
		eE = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
		eF = *(*int64)(unsafe.Add(a, uint32(k)))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = eF
		eG = *(*int64)(unsafe.Add(a, uint32(k)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = eG
		ah = b + 256
		ai = b + 144
		aj = b + 128
		cz = *(*int32)(unsafe.Add(a, uint32(aj)))
		ak = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		al = 22
		f = 1020
		cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(al)%32))&f)+uint32(_consts[115])))
		am = *(*int32)(unsafe.Add(a, uint32(ai)+8))
		an = 14
		cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(an)%32))&f)+uint32(_consts[116])))
		ao = *(*int32)(unsafe.Add(a, uint32(ai)+4))
		ap = 6
		cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(ap)%32))&f)+uint32(_consts[117])))
		aq = *(*int32)(unsafe.Add(a, uint32(ai)))
		ar = 255
		as = 2
		cD = *(*int32)(unsafe.Add(a, uint32(aq&ar<<(uint(as)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(ah))) = cz ^ (cA ^ (cB ^ (cC ^ cD)))
		cE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
		cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(al)%32))&f)+uint32(_consts[115])))
		cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(an)%32))&f)+uint32(_consts[116])))
		cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(ap)%32))&f)+uint32(_consts[117])))
		cI = *(*int32)(unsafe.Add(a, uint32(ao&ar<<(uint(as)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cE ^ (cF ^ (cG ^ (cH ^ cI)))
		cJ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
		cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(al)%32))&f)+uint32(_consts[115])))
		cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(an)%32))&f)+uint32(_consts[116])))
		cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(ap)%32))&f)+uint32(_consts[117])))
		cN = *(*int32)(unsafe.Add(a, uint32(am&ar<<(uint(as)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cJ ^ (cK ^ (cL ^ (cM ^ cN)))
		cO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(al)%32))&f)+uint32(_consts[115])))
		cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(an)%32))&f)+uint32(_consts[116])))
		cR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(ap)%32))&f)+uint32(_consts[117])))
		cS = *(*int32)(unsafe.Add(a, uint32(ak&ar<<(uint(as)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cO ^ (cP ^ (cQ ^ (cR ^ cS)))
		eH = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = eH
		eI = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(k))) = eI
		eJ = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
		eK = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
		eL = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = eL
		eM = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = eM
		at = b + 256
		au = b + 112
		av = b + 96
		cT = *(*int32)(unsafe.Add(a, uint32(av)))
		aw = *(*int32)(unsafe.Add(a, uint32(au)+12))
		ax = 22
		g = 1020
		cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&g)+uint32(_consts[115])))
		ay = *(*int32)(unsafe.Add(a, uint32(au)+8))
		az = 14
		cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(az)%32))&g)+uint32(_consts[116])))
		aA = *(*int32)(unsafe.Add(a, uint32(au)+4))
		aB = 6
		cW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(aB)%32))&g)+uint32(_consts[117])))
		aC = *(*int32)(unsafe.Add(a, uint32(au)))
		aD = 255
		aE = 2
		cX = *(*int32)(unsafe.Add(a, uint32(aC&aD<<(uint(aE)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(at))) = cT ^ (cU ^ (cV ^ (cW ^ cX)))
		cY = *(*int32)(unsafe.Add(a, uint32(av)+4))
		cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(ax)%32))&g)+uint32(_consts[115])))
		c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(az)%32))&g)+uint32(_consts[116])))
		c1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(aB)%32))&g)+uint32(_consts[117])))
		c2 = *(*int32)(unsafe.Add(a, uint32(aA&aD<<(uint(aE)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(at)+4)) = cY ^ (cZ ^ (c0 ^ (c1 ^ c2)))
		c3 = *(*int32)(unsafe.Add(a, uint32(av)+8))
		c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(ax)%32))&g)+uint32(_consts[115])))
		c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(az)%32))&g)+uint32(_consts[116])))
		c6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(aB)%32))&g)+uint32(_consts[117])))
		c7 = *(*int32)(unsafe.Add(a, uint32(ay&aD<<(uint(aE)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(at)+8)) = c3 ^ (c4 ^ (c5 ^ (c6 ^ c7)))
		c8 = *(*int32)(unsafe.Add(a, uint32(av)+12))
		c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ax)%32))&g)+uint32(_consts[115])))
		da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(az)%32))&g)+uint32(_consts[116])))
		db = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>(uint(aB)%32))&g)+uint32(_consts[117])))
		dc = *(*int32)(unsafe.Add(a, uint32(aw&aD<<(uint(aE)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(at)+12)) = c8 ^ (c9 ^ (da ^ (db ^ dc)))
		eN = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = eN
		eO = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(p))) = eO
		eP = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = eP
		eQ = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = eQ
		eR = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = eR
		eS = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
		aF = b + 256
		aG = b + 80
		aH = b - -64
		dd = *(*int32)(unsafe.Add(a, uint32(aH)))
		aI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
		aJ = 22
		h = 1020
		de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[115])))
		aK = *(*int32)(unsafe.Add(a, uint32(aG)+8))
		aL = 14
		df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aL)%32))&h)+uint32(_consts[116])))
		aM = *(*int32)(unsafe.Add(a, uint32(aG)+4))
		aN = 6
		dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aN)%32))&h)+uint32(_consts[117])))
		aO = *(*int32)(unsafe.Add(a, uint32(aG)))
		aP = 255
		aQ = 2
		dh = *(*int32)(unsafe.Add(a, uint32(aO&aP<<(uint(aQ)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(aF))) = dd ^ (de ^ (df ^ (dg ^ dh)))
		di = *(*int32)(unsafe.Add(a, uint32(aH)+4))
		dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aJ)%32))&h)+uint32(_consts[115])))
		dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aL)%32))&h)+uint32(_consts[116])))
		dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aN)%32))&h)+uint32(_consts[117])))
		dm = *(*int32)(unsafe.Add(a, uint32(aM&aP<<(uint(aQ)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(aF)+4)) = di ^ (dj ^ (dk ^ (dl ^ dm)))
		dn = *(*int32)(unsafe.Add(a, uint32(aH)+8))
		do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aJ)%32))&h)+uint32(_consts[115])))
		dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aL)%32))&h)+uint32(_consts[116])))
		dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aN)%32))&h)+uint32(_consts[117])))
		dr = *(*int32)(unsafe.Add(a, uint32(aK&aP<<(uint(aQ)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(aF)+8)) = dn ^ (do ^ (dp ^ (dq ^ dr)))
		ds = *(*int32)(unsafe.Add(a, uint32(aH)+12))
		dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[115])))
		du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(aL)%32))&h)+uint32(_consts[116])))
		dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(aN)%32))&h)+uint32(_consts[117])))
		dw = *(*int32)(unsafe.Add(a, uint32(aI&aP<<(uint(aQ)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ds ^ (dt ^ (du ^ (dv ^ dw)))
		eT = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = eT
		eU = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(q))) = eU
		eV = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = eV
		eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = eX
		eY = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = eY
		aR = b + 256
		aS = b + 48
		aT = b + 32
		dx = *(*int32)(unsafe.Add(a, uint32(aT)))
		aU = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		aV = 22
		i = 1020
		dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aV)%32))&i)+uint32(_consts[115])))
		aW = *(*int32)(unsafe.Add(a, uint32(aS)+8))
		aX = 14
		dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aX)%32))&i)+uint32(_consts[116])))
		aY = *(*int32)(unsafe.Add(a, uint32(aS)+4))
		aZ = 6
		dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aZ)%32))&i)+uint32(_consts[117])))
		a0 = *(*int32)(unsafe.Add(a, uint32(aS)))
		a1 = 255
		a2 = 2
		dB = *(*int32)(unsafe.Add(a, uint32(a0&a1<<(uint(a2)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(aR))) = dx ^ (dy ^ (dz ^ (dA ^ dB)))
		dC = *(*int32)(unsafe.Add(a, uint32(aT)+4))
		dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aV)%32))&i)+uint32(_consts[115])))
		dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aX)%32))&i)+uint32(_consts[116])))
		dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aZ)%32))&i)+uint32(_consts[117])))
		dG = *(*int32)(unsafe.Add(a, uint32(aY&a1<<(uint(a2)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(aR)+4)) = dC ^ (dD ^ (dE ^ (dF ^ dG)))
		dH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
		dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aV)%32))&i)+uint32(_consts[115])))
		dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aX)%32))&i)+uint32(_consts[116])))
		dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aU)>>(uint(aZ)%32))&i)+uint32(_consts[117])))
		dL = *(*int32)(unsafe.Add(a, uint32(aW&a1<<(uint(a2)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(aR)+8)) = dH ^ (dI ^ (dJ ^ (dK ^ dL)))
		dM = *(*int32)(unsafe.Add(a, uint32(aT)+12))
		dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aW)>>(uint(aV)%32))&i)+uint32(_consts[115])))
		dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aY)>>(uint(aX)%32))&i)+uint32(_consts[116])))
		dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(aZ)%32))&i)+uint32(_consts[117])))
		dQ = *(*int32)(unsafe.Add(a, uint32(aU&a1<<(uint(a2)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = dM ^ (dN ^ (dO ^ (dP ^ dQ)))
		eZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = eZ
		e0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(r))) = e0
		e1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = e1
		e2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e2
		e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = e3
		e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = e4
		a3 = b + 256
		a4 = b + 16
		dR = *(*int32)(unsafe.Add(a, uint32(b)))
		a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
		a6 = 22
		j = 1020
		dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a6)%32))&j)+uint32(_consts[115])))
		a7 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
		a8 = 14
		dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a8)%32))&j)+uint32(_consts[116])))
		a9 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
		ba = 6
		dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(ba)%32))&j)+uint32(_consts[117])))
		bb = *(*int32)(unsafe.Add(a, uint32(a4)))
		bc = 255
		bd = 2
		dV = *(*int32)(unsafe.Add(a, uint32(bb&bc<<(uint(bd)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(a3))) = dR ^ (dS ^ (dT ^ (dU ^ dV)))
		dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
		dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(a6)%32))&j)+uint32(_consts[115])))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(a8)%32))&j)+uint32(_consts[116])))
		dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(ba)%32))&j)+uint32(_consts[117])))
		d0 = *(*int32)(unsafe.Add(a, uint32(a9&bc<<(uint(bd)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(a3)+4)) = dW ^ (dX ^ (dY ^ (dZ ^ d0)))
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
		d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(a6)%32))&j)+uint32(_consts[115])))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(a8)%32))&j)+uint32(_consts[116])))
		d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(ba)%32))&j)+uint32(_consts[117])))
		d5 = *(*int32)(unsafe.Add(a, uint32(a7&bc<<(uint(bd)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(a3)+8)) = d1 ^ (d2 ^ (d3 ^ (d4 ^ d5)))
		d6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(a6)%32))&j)+uint32(_consts[115])))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a9)>>(uint(a8)%32))&j)+uint32(_consts[116])))
		d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bb)>>(uint(ba)%32))&j)+uint32(_consts[117])))
		ea = *(*int32)(unsafe.Add(a, uint32(a5&bc<<(uint(bd)%32))+uint32(_consts[118])))
		*(*int32)(unsafe.Add(a, uint32(a3)+12)) = d6 ^ (d7 ^ (d8 ^ (d9 ^ ea)))
		e5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = e5
		e6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(l2))) = e6
		eb = *(*int32)(unsafe.Add(a, uint32(l2)+12))
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = eb ^ bm
		ec = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ec ^ bk
		ed = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ed ^ bi
		ee = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = ee ^ bn
		ef = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = ef ^ v
		eg = *(*int32)(unsafe.Add(a, uint32(bg)))
		*(*int32)(unsafe.Add(a, uint32(bg))) = eg ^ s
		eh = *(*int32)(unsafe.Add(a, uint32(bf)))
		*(*int32)(unsafe.Add(a, uint32(bf))) = eh ^ t
		ei = *(*int32)(unsafe.Add(a, uint32(be)))
		*(*int32)(unsafe.Add(a, uint32(be))) = ei ^ u
		bx = bw - 1
		if bx != 0 {
			bw = bx
			continue
		}
		break
		break
	}
	m.G0 = b + 288
	return
}
func Fn27483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, O, Y, P, Z, t, Q, aa, R, S, ab, ac, ad, ae, af, ag int32
	var T, ah, h, U, ai, V, aj, ak, al int32
	var i, u, b, c, k, d, n, v, r, e, w, x, K, f, o, y int64
	var l, g, j, z, A, B, C, s, D, E, F, am, p, an, q, ao int64
	var G, ap, H, aq, ar, I, aN, W, L, as, at, au, av, aw, ax, ay int64
	var aO, X, az, aA, J, aP, aB, aC, aQ, aD, aE, aF, aR, aG, aH, aI int64
	var aS, aT, aJ, aK, aU, aL, aM, aV, aW int64
	N = 24
	O = 4
	Y = *(*int32)(unsafe.Add(a, uint32(l2+O)))
	i = base.I64_extend_i32_s(Y)
	P = 20
	Z = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	t = 1
	u = base.I64_extend_i32_s(Z << (uint(t) % 32))
	b = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	c = int64(*(*int32)(unsafe.Add(a, uint32(l1+N))))
	Q = 8
	aa = *(*int32)(unsafe.Add(a, uint32(l2+Q)))
	k = base.I64_extend_i32_s(aa)
	R = 16
	d = int64(*(*int32)(unsafe.Add(a, uint32(l1+R))))
	S = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l2+S)))
	n = base.I64_extend_i32_s(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	v = base.I64_extend_i32_s(ac << (uint(t) % 32))
	ad = *(*int32)(unsafe.Add(a, uint32(l2+R)))
	r = base.I64_extend_i32_s(ad)
	e = int64(*(*int32)(unsafe.Add(a, uint32(l1+Q))))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+P)))
	w = base.I64_extend_i32_s(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	x = base.I64_extend_i32_s(af << (uint(t) % 32))
	ag = *(*int32)(unsafe.Add(a, uint32(l2+N)))
	K = base.I64_extend_i32_s(ag)
	f = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
	T = 28
	ah = *(*int32)(unsafe.Add(a, uint32(l2+T)))
	h = 19
	o = base.I64_extend_i32_s(ah * h)
	U = 36
	ai = *(*int32)(unsafe.Add(a, uint32(l1+U)))
	y = base.I64_extend_i32_s(ai << (uint(t) % 32))
	V = 32
	aj = *(*int32)(unsafe.Add(a, uint32(l2+V)))
	l = base.I64_extend_i32_s(aj * h)
	g = int64(*(*int32)(unsafe.Add(a, uint32(l1+V))))
	ak = *(*int32)(unsafe.Add(a, uint32(l2+U)))
	j = base.I64_extend_i32_s(ak * h)
	al = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	z = base.I64_extend_i32_s(al << (uint(t) % 32))
	A = base.I64_extend_i32_s(Z)
	B = base.I64_extend_i32_s(ac)
	C = base.I64_extend_i32_s(af)
	s = base.I64_extend_i32_s(ag * h)
	D = base.I64_extend_i32_s(ai)
	E = base.I64_extend_i32_s(al)
	F = base.I64_extend_i32_s(ae * h)
	am = i*v + b*d + e*k + n*x + f*r + F*y + g*s + o*z + l*c + j*u
	p = 33554432
	an = am + p
	q = 26
	ao = d*i + b*A + k*B + e*n + r*C + f*w + s*D + g*o + l*E + j*c + an>>(uint(q)%64)
	G = 16777216
	ap = ao + G
	H = 25
	aq = i*u + b*c + k*d + n*v + r*e + w*x + K*f + o*y + l*g + j*z + ap>>(uint(H)%64)
	ar = aq + p
	I = 4227858432
	aN = aq - ar&I
	*(*uint32)(unsafe.Add(a, uint32(l0+N))) = uint32(aN)
	W = base.I64_extend_i32_s(ab * h)
	L = base.I64_extend_i32_s(ad * h)
	as = base.I64_extend_i32_s(aa * h)
	at = base.I64_extend_i32_s(Y*h)*y + b*f + g*as + W*z + c*L + u*F + d*s + o*v + l*e + j*x
	au = at + p
	av = f*i + b*C + as*D + g*W + L*E + c*F + s*A + d*o + l*B + j*e + au>>(uint(q)%64)
	aw = av + G
	ax = i*x + b*e + f*k + W*y + g*L + z*F + c*s + o*u + l*d + j*v + aw>>(uint(H)%64)
	ay = ax + p
	aO = ax - ay&I
	*(*uint32)(unsafe.Add(a, uint32(l0+Q))) = uint32(aO)
	X = base.I64_extend_i32_s(ah)
	az = c*i + b*E + k*A + d*n + r*B + e*w + C*K + f*X + l*D + j*g + ar>>(uint(q)%64)
	aA = az + G
	J = 4261412864
	aP = az - aA&J
	*(*uint32)(unsafe.Add(a, uint32(l0+T))) = uint32(aP)
	aB = e*i + b*B + k*C + f*n + L*D + g*F + s*E + c*o + l*A + j*d + ay>>(uint(q)%64)
	aC = aB + G
	aQ = aB - aC&J
	*(*uint32)(unsafe.Add(a, uint32(l0+S))) = uint32(aQ)
	aD = base.I64_extend_i32_s(aj)
	aE = i*z + b*g + c*k + n*u + d*r + v*w + e*K + X*x + f*aD + j*y + aA>>(uint(H)%64)
	aF = aE + p
	aR = aE - aF&I
	*(*uint32)(unsafe.Add(a, uint32(l0+V))) = uint32(aR)
	aG = -67108864
	aH = am - an&aG + aC>>(uint(H)%64)
	aI = aH + p
	aS = ao - ap&J + int64(uint64(aI)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+P))) = uint32(aS)
	aT = aH - aI&I
	*(*uint32)(unsafe.Add(a, uint32(l0+R))) = uint32(aT)
	aJ = g*i + b*D + k*E + c*n + r*A + d*w + B*K + e*X + aD*C + f*base.I64_extend_i32_s(ak) + aF>>(uint(q)%64)
	aK = aJ + G
	aU = aJ - aK&J
	*(*uint32)(unsafe.Add(a, uint32(l0+U))) = uint32(aU)
	aL = at - au&aG + aK>>(uint(H)%64)*19
	aM = aL + p
	aV = av - aw&J + int64(uint64(aM)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0+O))) = uint32(aV)
	aW = aL - aM&I
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aW)
	return
}
func Fn27729(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aW, b, K, j, aX, L, N, aY, O, aZ, P, Q, R, a0, a1, S int32
	var T, U, a2, V, W, a3, k, X, Y, r, Z, aa, ab, ac, ad, ae int32
	var s, a4, t, af, d, a5, u, g, a6, a7, a8, a9, ba, bb, ag, bc int32
	var ah, ai, v, aj, w, bd, ak, be, al, bf, bg, e, am, an, ao, bh int32
	var bi, bj, x, y, bk, bl, z, ap, bm, aq, A, bn, ar, bo, as, bp int32
	var bq, at, au, av, br, B, h, aw, ax, ay, az, bs, aA, aB, C, bt int32
	var aC, aD, aE, D, bu, bv, aF, bw, l, bx, aG, by, bz, n, aH, bA int32
	var bB, o, i, E, F, bC, bD, bE, c int32
	var bF, G, H, aI, f, bG, bH, I, bI, bJ, aJ, J, aK, bK, aL, aM int64
	var aN, aO, bL, aP, aQ, p, bM, aR, aS, aT, aU, q, aV int64
	aW = m.G0
	b = aW - 160
	m.G0 = b
	if l0 != 0 {
		goto p
	}
q:
	K = 0
	if l4 != 0 {
		goto r
	}
s:
	c = K
a:
	m.G0 = b + 160
	return c
t:
	j = int32(uint32(l2)>>3)&4 | l2
	if l2&8 != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = aX + base.I32_wrap_i64(l1)<<4
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N != 0 {
		goto u
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	if aZ != 1 {
		goto f
	}
	P = 0
	if l4 != 0 {
		goto v
	}
w:
	c = P
	goto a
p:
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(l1) < uint64(bF) {
		goto t
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	goto s
g:
	a0 = Fn27731(m, l0, l1, R, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 < 0 {
		goto x
	}
	T = j & 4
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	H = G & 4
	if H == 0 {
		f = -1
		goto h
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 0 <= aI {
		f = aI
		goto h
	}
	U = 0
	if l4 != 0 {
		goto y
	}
z:
	c = U
	goto a
f:
	Q = 0
	R = j | 8
	goto g
u:
	if j&4 == 0 {
		goto A
	}
B:
	O = 0
	if l4 != 0 {
		goto C
	}
D:
	c = O
	goto a
A:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(N)+26)))
	if int32(uint32(aY&16)>>4) != 0 {
		Q = 1
		R = j
		goto g
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	goto D
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l4))) = 15
	goto w
b:
	return 0
x:
	S = 0
	if l4 != 0 {
		goto E
	}
F:
	c = S
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l4))) = 20
	goto F
h:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	V = 0
	W = base.I32_wrap_i64(G)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	k = base.B2i32(l2&32 == V) & (int32(uint32(W)>>7) & base.B2i32(a3 != V))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if l3 != 0 {
		r = l3
		goto d
	}
	if k == 0 {
		r = l3
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 0 {
		r = X
		goto d
	}
	Y = 0
	if l4 != 0 {
		goto G
	}
H:
	c = Y
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	goto z
d:
	Z = 18
	bH = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(bH) <= uint64(l1) {
		t = Z
		goto i
	}
	aa = base.I32_wrap_i64(l1)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = j & 8
	if ac == 0 {
		goto I
	}
J:
	ae = ab + aa<<4
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	if s == 0 {
		t = Z
		goto i
	}
	if ac != 0 {
		d = s
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+12)))
	if a4&1 == 0 {
		d = s
		goto e
	}
	t = 23
i:
	if l4 != 0 {
		goto K
	}
	af = l0 + 8
L:
	Fn27619(m, af, t, 0)
	a = m.M
	d = 0
e:
	if d == 0 {
		goto M
	}
	I = 0
	a5 = base.B2i32(H == I)
	u = a5 | base.B2i32(uint64(f) < uint64(bG))
	g = b + 72
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	*(*int64)(unsafe.Add(a, uint32(g))) = 27
	a7 = 2110
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a9
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	ag = 1
	bc = bb & ag
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(bc)
	ah = 0
	ai = int32(uint32(W)>>6) & base.B2i32(a2 != ah)
	v = ai & base.B2i32(T == ah)
	aj = k | v
	if aj&ag != 0 {
		goto N
	}
	ak = 0
	if H == I {
		e = ak
		goto c
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if bJ != 0 {
		e = ak
		goto c
	}
O:
	be = m.G0
	al = be - 16
	m.G0 = al
	bf = Fn27672(m, b+72, l4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	m.G0 = al + 16
	e = bf
c:
	am = 0
	an = Q | base.B2i32(e != am)
	if (k|(u^-1)|v)&1 == am {
		goto P
	}
	if an == 0 {
		goto Q
	}
	as = 0
	if e != 0 {
		goto R
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+base.I32_wrap_i64(l1)<<4)+8))
	at = bq
S:
	aM = 0
	au = 0
	av = Fn27727(m, at, aM, f, b+96, 1, b+72, d+20, au, aM, base.B2i32(e != au), l4)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if av == 0 {
		c = as
		goto a
	}
	B = as
	h = av
j:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = l0
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	aO = aN + 1
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if uint64(bL) <= uint64(aO) {
		goto T
	}
	aS = aN
	aT = aO
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aT
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(bt+base.I32_wrap_i64(aS)<<2))) = h
	aC = 0
V:
	if aC < 0 {
		goto k
	}
	if k == 0 {
		goto W
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	if 3 <= uint32(aD-257) {
		goto X
	}
	aE = 18416
Y:
	D = aE
Z:
	if D == 0 {
		goto aa
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	aF = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, bv, 0, r)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if aF == 0 {
		goto k
	}
	l = aF
ab:
	if v == 0 {
		goto ac
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	aG = Fn27689(m, l0, l, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if aG != 0 {
		n = aG
		goto l
	}
	Fn27700(m, l)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	c = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l4))) = 26
	goto H
I:
	ad = *(*int32)(unsafe.Add(a, uint32(ab+aa<<4)+4))
	if ad != 0 {
		d = ad
		goto e
	}
	goto J
K:
	af = l4
	goto L
M:
	c = 0
	goto a
N:
	w = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bd&8 == w {
		e = w
		goto c
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if bI == 0 {
		goto O
	}
	e = w
	goto c
P:
	if an != 0 {
		goto ad
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = l0
	J = l1
	y = bj
m:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 64
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(bk)
	if f < 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 76
	aK = 92
af:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bl&16 != 0 {
		goto ag
	}
ah:
	z = 0
	ap = Fn27727(m, y, 0, f, b+8, 1, b+72, d+20, x, J, base.B2i32(e != z), l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if ap != 0 {
		B = z
		h = ap
		goto j
	}
	c = z
	goto a
ad:
	aJ = 0
	ao = 0
	if e != 0 {
		x = ao
		J = aJ
		y = e
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+base.I32_wrap_i64(l1)<<4)+8))
	x = ao
	J = aJ
	y = bi
	goto m
ae:
	aK = 80
	goto af
ag:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	goto ah
Q:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if aL < 0 {
		goto ai
	}
	A = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = Fn27727(m, bn, 0, aL, b+96, 1, b+72, d+20, l0, l1, A, l4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if ar != 0 {
		B = A
		h = ar
		goto j
	}
	c = A
	goto a
ai:
	aq = 0
	if l4 != 0 {
		goto aj
	}
ak:
	c = aq
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	goto ak
R:
	at = e
	goto S
T:
	aw = l0 + 88
	ax = l0 + 80
	aP = 4
	ay = l0 + 8
	aQ = *(*int64)(unsafe.Add(a, uint32(ax)))
	p = aQ + 10
	if uint64(aQ) <= uint64(p) {
		goto al
	}
am:
	az = 0
	Fn27619(m, ay, 14, az)
	a = m.M
	C = az
n:
	if C == 0 {
		aC = -1
		goto V
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	aS = aR
	aT = aR + 1
	goto U
an:
	C = 1
	goto n
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	aA = Fn28047(m, bs, base.I32_wrap_i64(aP*p))
	a = m.M
	if aA == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(ax))) = p
	*(*int32)(unsafe.Add(a, uint32(aw))) = aA
	goto an
al:
	bM = base.I64_div_u_s(int64(4294967295), aP)
	if uint64(p) <= uint64(bM) {
		goto ao
	}
	goto am
ap:
	aB = 0
	Fn27619(m, ay, 14, aB)
	a = m.M
	C = aB
	goto n
k:
	Fn27700(m, h)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	c = 0
	goto a
W:
	l = h
	goto ab
X:
	if aD != 1 {
		aE = 0
		goto Y
	}
	D = 18414
	goto Z
aa:
	Fn27700(m, h)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if l4 != 0 {
		goto aq
	}
ar:
	c = B
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 24
	goto ar
l:
	if base.B2i32(G&32 == 0)|(base.B2i32(T != 0)&ai|u) != 0 {
		goto as
	}
	aH = Fn27690(m, n, 1, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if aH != 0 {
		o = aH
		goto o
	}
	Fn27700(m, n)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	c = 0
	goto a
ac:
	n = l
	goto l
o:
	if u&aj == 0 {
		goto at
	}
	i = b + 8
	aU = -1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = q
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = q
	if 0 <= f {
		goto au
	}
av:
	aV = 0
	E = 0
	F = Fn27727(m, o, aV, f, b+8, 1, E, E, E, aV, 1, l4)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if F != 0 {
		c = F
		goto a
	}
	Fn27700(m, o)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	c = F
	goto a
as:
	o = n
	goto o
at:
	c = o
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	goto av
}
func Fn28030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, U, V, ax, bB, b, W, X, ay, bC, az, aA, aB, Y, aC, aD int32
	var Z, aE, aF, aG, bD, aH, aI, bE, aJ, aK, aL, aa, aM, aN, ab, aO int32
	var aP, bF, bG, ac, ad, aQ, aR, bH, aS, bI, bJ, ae, aT, af, aU, aV int32
	var aW, F, ag, aX, aY, aZ, G, H, a0, a1, bK, d, a2, a3, I, J int32
	var bL, a4, h, a5, bM, a6, a7, a8, ah, p, K, L, q, k, a9, ba int32
	var ai, r, s, t, u, bb, aj, v, N, O, l, w, bc, bd, ak, x int32
	var y, z, A, be, B, bf, f, bg, C, n, bN, P, D, i, al, am int32
	var an, bh, bi, bj, ao, bk, ap, bl, bm, bn, bo, aq, bp, e, c, g int32
	var bq, Q, ar, o, br, bs, bt, as, bO, bu, bv, bw, R, bx, S, by int32
	var at, bP, bz, bA, au, bQ, av, bR, aw, E int32
	var T int64
	_ = bN
	j = 0
	U = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	V = U & 255
	if V == j {
		goto j
	}
	ax = Fn28014(m, l0, U)
	a = m.M
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bB == U&255 {
		goto k
	}
	b = 0
l:
	if b == 0 {
		E = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if W == 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if X == 0 {
		E = j
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ay == 0 {
		goto n
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aG == 0 {
		E = j
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if bD == 0 {
		goto o
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bF == 0 {
		E = j
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bG == 0 {
		goto p
	}
	a1 = 0
	bK = m.G0
	d = bK - 1056
	m.G0 = d
	T = 0
	*(*int64)(unsafe.Add(a, uint32(d)+1048)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+1040)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+1032)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+1024)) = T
	a2 = -1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a3 != 0 {
		goto q
	}
	a7 = a1
r:
	a8 = 1
	B = -1
	bf = a8
	f = a7
	bg = a8
	C = a2
s:
	n = 1
	bN = base.B2i32(uint32(C+n) < uint32(B+n))
	if uint32(C+n) < uint32(B+n) {
		goto t
	}
	P = bg
u:
	if uint32(C+n) < uint32(B+n) {
		goto v
	}
	D = C
w:
	i = D + 1
	al = 0
	if i == al {
		ap = al
		goto f
	}
	am = l1
	an = l1 + P
	bh = i
x:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bi == bj {
		goto y
	}
	ap = bi - bj
f:
	if ap != 0 {
		goto z
	}
	bn = P
	bo = f - P
A:
	aq = 1
	bp = f | 63
	e = 0
	c = b
	g = b
b:
	if uint32(f) <= uint32(g-c) {
		o = g
		goto g
	}
	bq = 0
	Q = Fn28008(m, g, bq, bp)
	a = m.M
	if Q != 0 {
		goto B
	}
	ar = g + bp
C:
	if Q == 0 {
		o = ar
		goto g
	}
	if uint32(Q-c) < uint32(f) {
		aw = bq
		goto h
	}
	o = ar
g:
	br = 0
	bs = c + f
	bt = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bs-bt))))
	bO = *(*int32)(unsafe.Add(a, uint32(d+1024+int32(uint32(as)>>3)&28)))
	if int32(uint32(bO)>>(uint(as)%32))&bt == br {
		e = br
		c = bs
		g = o
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+as<<2)))
	if bu != f {
		goto D
	}
	if uint32(e) < uint32(i) {
		goto E
	}
	R = e
F:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1+R))))
	if bx != 0 {
		goto G
	}
H:
	if uint32(e) < uint32(i) {
		goto I
	}
i:
	aw = c
h:
	m.G0 = d + 1056
	E = aw
a:
	return E
j:
	return l0
k:
	b = ax
	goto l
m:
	return b
n:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	az = 8
	aA = bC<<(uint(az)%32) | X
	aB = V<<(uint(az)%32) | W
	if aA == aB {
		goto J
	}
	Y = b
	aC = aA
K:
	aD = Y + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	if Z == 0 {
		goto L
	}
	aE = aC<<8&65280 | Z
	if aE != aB {
		Y = aD
		aC = aE
		goto K
	}
L:
	if Z&255 != 0 {
		goto M
	}
	aF = 0
N:
	return aF
J:
	return b
M:
	aF = aD
	goto N
o:
	aH = 8
	aI = 16
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aJ = 24
	aK = aG<<(uint(aH)%32) | X<<(uint(aI)%32) | bE<<(uint(aJ)%32)
	aL = W<<(uint(aI)%32) | V<<(uint(aJ)%32) | ay<<(uint(aH)%32)
	if aK == aL {
		goto O
	}
	aa = b
	aM = aK
P:
	aN = aa + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+3))))
	if ab == 0 {
		goto Q
	}
	aO = (aM | ab) << 8
	if aO != aL {
		aa = aN
		aM = aO
		goto P
	}
Q:
	if ab&255 != 0 {
		goto R
	}
	aP = 0
S:
	return aP
O:
	return b
R:
	aP = aN
	goto S
p:
	ac = b + 3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aQ = 0
	aR = base.B2i32(ad != aQ)
	if ad == aQ {
		G = aR
		H = ac
		goto c
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aS = 16
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ae = 8
	aT = bH<<(uint(aS)%32) | bI<<24 | bJ<<(uint(ae)%32) | ad
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = int32(uint32((af^base.I32_rotr(af, aS))&-16711936)>>(uint(ae)%32)) ^ base.I32_rotr(af, ae)
	if aT == aU {
		G = aR
		H = ac
		goto c
	}
	aV = aT
	aW = ac
T:
	F = aW + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aX = 0
	aY = base.B2i32(ag != aX)
	if ag == aX {
		G = aY
		H = F
		goto c
	}
	aZ = aV<<8 | ag
	if aZ != aU {
		aV = aZ
		aW = F
		goto T
	}
	G = aY
	H = F
c:
	if G != 0 {
		goto U
	}
	a0 = 0
V:
	return a0
U:
	a0 = H - 3
	goto V
W:
	ah = 1
	p = 0
	K = ah
	L = ah
	q = ah
	k = a2
X:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k+L))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(K+l1))))
	if a9 == ba {
		goto Y
	}
	if uint32(ba) < uint32(a9) {
		goto Z
	}
	ai = 1
	r = p + ai
	s = ai
	t = p
	u = ai
d:
	bb = u + r
	if uint32(bb) < uint32(h) {
		p = r
		K = bb
		L = u
		q = s
		k = t
		goto X
	}
	aj = 1
	v = 0
	N = aj
	O = aj
	l = -1
	w = aj
aa:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l+l1+O))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(N+l1))))
	if bc == bd {
		goto ab
	}
	if uint32(bc) < uint32(bd) {
		goto ac
	}
	ak = 1
	x = v + ak
	y = v
	z = ak
	A = ak
e:
	be = A + x
	if uint32(be) < uint32(h) {
		v = x
		N = be
		O = A
		l = y
		w = z
		goto aa
	}
	B = y
	bf = z
	f = h
	bg = s
	C = t
	goto s
q:
	I = a1
	J = a3
ad:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(I+b))))
	if bL == 0 {
		aw = j
		goto h
	}
	a4 = 1
	h = I + a4
	*(*int32)(unsafe.Add(a, uint32(d+J&255<<2))) = h
	a5 = d + 1024 + int32(uint32(J)>>3)&28
	bM = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = int32(int64(bM) | int64(a4<<(uint(J)%32)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+(l1+1)))))
	if a6 != 0 {
		I = h
		J = a6
		goto ad
	}
	if 2 <= uint32(h) {
		goto W
	}
	a7 = h
	goto r
Y:
	if L != q {
		r = p
		s = q
		t = k
		u = L + 1
		goto d
	}
	r = p + q
	s = q
	t = k
	u = 1
	goto d
Z:
	r = K
	s = K - k
	t = k
	u = 1
	goto d
ab:
	if O != w {
		x = v
		y = l
		z = w
		A = O + 1
		goto e
	}
	x = v + w
	y = l
	z = w
	A = 1
	goto e
ac:
	x = N
	y = l
	z = N - l
	A = 1
	goto e
t:
	P = bf
	goto u
v:
	D = B
	goto w
y:
	ao = 1
	bk = bh - ao
	if bk != 0 {
		am = am + ao
		an = an + ao
		bh = bk
		goto x
	}
	ap = al
	goto f
z:
	bl = f + (D ^ -1)
	if uint32(bl) < uint32(D) {
		goto ae
	}
	bm = bl
af:
	bn = bm + 1
	bo = 0
	goto A
ae:
	bm = D
	goto af
B:
	ar = Q
	goto C
D:
	bv = f - bu
	if uint32(e) < uint32(bv) {
		goto ag
	}
	bw = e
ah:
	e = 0
	c = c + bw
	g = o
	goto b
ag:
	bw = bv
	goto ah
I:
	au = i
ai:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(au+(l1-aq)))))
	av = au - 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(av+c))))
	if bQ == bR {
		goto aj
	}
	e = bo
	c = c + bn
	g = o
	goto b
ak:
	e = 0
	c = S + (aq - i)
	g = o
	goto b
E:
	R = i
	goto F
G:
	S = R + c
	by = bx
	at = R + (l1 + aq)
al:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bP != by&255 {
		goto ak
	}
	bz = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bA != 0 {
		S = S + bz
		by = bA
		at = at + bz
		goto al
	}
	goto H
aj:
	if uint32(e) < uint32(av) {
		au = av
		goto ai
	}
	goto i
	goto i
}
