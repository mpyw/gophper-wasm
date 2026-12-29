//go:build !arm64 && !amd64

package p101

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p100"
	"unsafe"
)

func Fn130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, bj, d, ab, ac, bk, u, bl, bm, ad, ae, bn, o, v, w, af int32
	var ag, bo, ah, bp, bq, ai, aj, ak, al, am, an, ao, br, bs, x, bt int32
	var bu, ap, bv, aq, y, bw, i, bx, by, ar, as, bz, bA, f, b, bB int32
	var bC, bD, bE, bF, j, bG, at, bH, bI, bJ, bK, h, bL, au, bM, av int32
	var bN, z, aw, ax, A, ay, az, bO, aA, aB, bP, bQ, bR, bS, bT, k int32
	var B, p, aC, q, C, aD, aE, aF, aG, aH, bU, aI, D, bV, aJ, E int32
	var F, g, aK, aL, G, bW, bX, aM, H, bY, aN, I, bZ, aO, J, b0 int32
	var b1, aP, K, L, b2, b3, b4, b5, b6, aQ, aR, b7, b8, aS, b9, aT int32
	var ca, cb, cc, cd, ce, cf, c, aU, cg, ch, aV, ci, cj int32
	var aW, aX, aY, ck, cl, e, aZ, a0, r, cm, cn, s, co, cp, cq, cr int64
	var a1, a2, l, n, cs, N, O, a3, a4, P, a5, a6, ct, a7, cu, a8 int64
	var a9, ba, Q, cv, cw, R, S, T, cx, U, bb, bc, bd, be, V, cy int64
	var cz, W, X, cA, Y, bf, bg, bh, Z, cB, cC, cD, cE, cF, aa, cG int64
	var cH, cI, cJ, cK, cL, bi, cM int64
	_, _ = bx, bP
	t = 0
	bj = m.G0
	d = bj - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab-3) <= 4294967293 {
		goto t
	}
	u = l0 + 48
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bl == 6 {
		goto u
	}
	ad = 1
	ae = Fn9547(m, u, ad)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if ae != 0 {
		o = ae
		goto e
	}
	ai = u
	aj = 4
	ak = ad
v:
	al = 9
	am = ai
	an = aj
	ao = ak
w:
	Fn9530(m, al, ao, 0, an, am)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
c:
	m.G0 = d + 32
	return
f:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	bA = m.G0
	f = bA - 32
	m.G0 = f
	b = Fn324(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	bC = Fn122(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	Fn347(m, b, base.I64_extend_i32_s(as))
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch bF - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bS = Fn315(m, cl, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	k = bS
g:
	e = *(*int64)(unsafe.Add(a, uint32(b)))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	B = f + 24
	p = f + 16
	aC = 0
	r = e & 3
	if r != 0 {
		q = aC
		goto h
	}
	cm = base.I64_rem_s(e, int64(100))
	if cm != 0 {
		q = 1
		goto h
	}
	cn = base.I64_rem_s(e, int64(400))
	q = base.B2i32(cn == 0)
h:
	s = e - 1
	if s&3 != 0 {
		C = aC
		goto i
	}
	co = base.I64_rem_s(s, int64(100))
	if co != 0 {
		C = 1
		goto i
	}
	cp = base.I64_rem_s(s, int64(400))
	C = base.B2i32(cp == 0)
i:
	if r != 0 {
		goto z
	}
	aD = 9367088
	a1 = base.I64_rem_s(e, int64(400))
	if a1 == 0 {
		goto A
	}
	aE = 9367152
B:
	a2 = base.I64_rem_s(e, int64(100))
	if a2 != 0 {
		goto C
	}
	aF = aE
D:
	l = a2
	n = a1
	aG = aF
E:
	aH = base.I32_wrap_i64(aZ)
	bU = *(*int32)(unsafe.Add(a, uint32(aG+aH<<2)))
	if r == 0 {
		goto F
	}
G:
	D = 9367408
j:
	cs = int64(*(*int32)(unsafe.Add(a, uint32(D)+4)))
	N = 63
	O = l>>(uint(N)%64)&100 + l
	a3 = int64(uint64(O) >> 2)
	bV = base.I32_div_u_s(base.I32_wrap_i64(n>>(uint(N)%64)&400+n)&65535, int32(100))
	a4 = base.I64_extend_i32_u(bV << 1)
	P = 7
	a5 = base.I64_rem_s(cs+(a3+O-a4)+P, P)
	a6 = a5>>(uint(N)%64)&P + a5
	if r == 0 {
		goto H
	}
I:
	E = 9367408
k:
	F = base.B2i32(2 < aZ)&q + (bU + base.I32_wrap_i64(a0))
	ct = int64(*(*int32)(unsafe.Add(a, uint32(E+aH<<2))))
	a7 = base.I64_rem_s(ct+(O+a0+a3-a4)+6, int64(7))
	if a6 == 0 {
		goto J
	}
	g = base.I32_wrap_i64(a6)
K:
	if g < 5 {
		goto l
	}
	if 8-g < F {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = s
	aK = 0
	if base.B2i32(C&base.B2i32(g == 6) == aK)&base.B2i32(g != 5) == aK {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = 52
m:
	cu = *(*int64)(unsafe.Add(a, uint32(p)))
	if e == cu {
		goto M
	}
N:
	switch bz - 66 {
	case 0:
		goto O
	default:
		aU = 0
	case 5, 6:
		goto P
	case 7:
		goto Q
	case 10:
		goto R
	case 12:
		goto S
	case 19:
		goto T
	case 21:
		goto U
	case 23:
		goto V
	case 24:
		goto W
	case 34, 40:
		goto X
	case 37, 38:
		goto Y
	case 39:
		goto Z
	case 43, 44:
		goto aa
	case 45:
		goto ab
	case 49:
		goto ac
	case 50:
		goto ad
	case 53:
		goto ae
	case 55:
		goto af
	case 56:
		goto ag
	}
ah:
	Fn333(m, k)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	Fn325(m, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	m.G0 = f + 32
	if aU == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cj
	goto c
aj:
	aq = 16
	y = d + aq
	bw = m.G0
	i = bw - aq
	m.G0 = i
	if y != 0 {
		goto ak
	}
al:
	m.G0 = i + 16
	ck = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ar = base.I32_wrap_i64(ck)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	as = ar
	goto f
n:
	ap = 0
	Fn8929(m, ap, 2, 8621545, ap)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
o:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = bu
	goto f
d:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bt != 1 {
		goto n
	}
	if x != 0 {
		goto aj
	}
	goto o
am:
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bs == 1 {
		goto o
	}
	goto n
t:
	ac = 1
	Fn9529(m, ac, 2)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		al = ac
		am = t
		an = 0
		ao = t
		goto w
	}
b:
	return
e:
	v = 1
	if ab == v {
		x = v
		goto d
	}
	w = l0 - -64
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if af != 4 {
		goto an
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	x = 0
	goto d
u:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	o = bm
	goto e
ao:
	ah = 2
	bp = Fn9553(m, w, d+12, ah)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp != 0 {
		goto am
	}
	ai = w
	aj = ag
	ak = ah
	goto v
an:
	ag = 1
	if af != ag {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	x = v
	goto d
ak:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	bx = Fn27780(m, 0, 1000, i+8)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aX = 1000000000
	aY = base.I64_div_u_s(aW, aX)
	*(*int64)(unsafe.Add(a, uint32(y))) = aY
	by = base.I32_div_u_s(base.I32_wrap_i64(aW-aY*aX), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(by)
	goto al
x:
	h = Fn332(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au
	bM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(h))) = bM + au*3600
	av = Fn9463(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z < 0 {
		goto ap
	}
	aw = 43
aq:
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	ax = 3600
	A = base.I32_div_s(z, ax)
	ay = 31
	az = A >> (uint(ay) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A ^ az - az
	bO = base.I32_div_s(base.I32_extend16_s(z-A*ax), int32(60))
	aA = base.I32_extend16_s(bO)
	aB = aA >> (uint(ay) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aA ^ aB - aB
	bP = Fn9116(m, av, 9, 8950690, f)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	k = h
	goto g
y:
	j = Fn332(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(j))) = bH + at*3600
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bJ = Fn9499(m, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bJ
	k = j
	goto g
ap:
	aw = 45
	goto aq
z:
	cq = base.I64_rem_s(e, int64(100))
	cr = base.I64_rem_s(e, int64(400))
	l = cq
	n = cr
	aG = 9367152
	goto E
A:
	aE = aD
	goto B
C:
	aF = aD
	goto D
F:
	aI = 9367344
	if l != 0 {
		D = aI
		goto j
	}
	if n == 0 {
		D = aI
		goto j
	}
	goto G
H:
	aJ = 9367344
	if l != 0 {
		E = aJ
		goto k
	}
	if n == 0 {
		E = aJ
		goto k
	}
	goto I
l:
	*(*int64)(unsafe.Add(a, uint32(p))) = e
	goto m
J:
	g = 7
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(B))) = 53
	goto m
M:
	if q != 0 {
		goto ar
	}
	aL = 365
as:
	a8 = a7>>63&7 + a7
	if a8 == 0 {
		goto at
	}
	G = base.I32_wrap_i64(a8)
au:
	if aL-F < 4-G {
		goto av
	}
	bW = base.I32_div_s(g+F-G+6, int32(7))
	ba = base.I64_extend_i32_s(bW) - base.I64_extend_i32_u(base.B2i32(4 < g))
aw:
	*(*int64)(unsafe.Add(a, uint32(B))) = ba
	goto N
ar:
	aL = 367
	goto as
at:
	G = 7
	goto au
av:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(p))) = e + a9
	ba = a9
	goto aw
a:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	aU = 1
	goto ah
T:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+176))
	c = cf
	goto a
W:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	c = ce
	goto a
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = cd
	goto a
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = cc
	goto a
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = cb
	goto a
P:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = ca
	goto a
Y:
	aS = 12
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b9 = base.I32_rem_s(base.I32_wrap_i64(bi), aS)
	cM = base.I64_rem_s(bi, int64(12))
	if cM == 0 {
		goto ax
	}
	aT = b9
ay:
	c = aT
	goto a
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aQ = base.I32_rem_s(b6, int32(86400))
	if aQ < -3600 {
		goto az
	}
	aR = 36000
aA:
	b7 = base.I32_div_s(aR+aQ*10, int32(864))
	b8 = base.I32_rem_s(base.I32_extend16_s(b7), int32(1000))
	c = b8
	goto a
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = b5
	goto a
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	c = b4
	goto a
af:
	cK = *(*int64)(unsafe.Add(a, uint32(b)))
	cL = base.I64_rem_s(cK, int64(100))
	c = base.I32_wrap_i64(cL)
	goto a
R:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L&3 != 0 {
		c = 0
		goto a
	}
	b2 = base.I32_rem_s(L, int32(100))
	if b2 != 0 {
		c = 1
		goto a
	}
	b3 = base.I32_rem_s(L, int32(400))
	c = base.B2i32(b3 == 0)
	goto a
ad:
	aa = *(*int64)(unsafe.Add(a, uint32(b)))
	cG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aa&3 == 0 {
		goto aB
	}
aC:
	K = 9367280
p:
	cJ = int64(*(*int32)(unsafe.Add(a, uint32(K+base.I32_wrap_i64(cG)<<2))))
	c = base.I32_wrap_i64(cJ)
	goto a
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = b1
	goto a
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c = b0
	goto a
ag:
	Z = *(*int64)(unsafe.Add(a, uint32(b)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if Z&3 == 0 {
		goto aD
	}
aE:
	J = 9367152
q:
	cF = int64(*(*int32)(unsafe.Add(a, uint32(J+base.I32_wrap_i64(cB)<<2))))
	c = base.I32_wrap_i64(cC + cF - 1)
	goto a
ae:
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	W = base.I64_rem_s(V, int64(100))
	X = base.I64_rem_s(V, int64(400))
	if V&3 == 0 {
		goto aF
	}
aG:
	I = 9367408
r:
	cA = int64(*(*int32)(unsafe.Add(a, uint32(I+base.I32_wrap_i64(cy)<<2))))
	Y = 63
	bf = W>>(uint(Y)%64)&100 + W
	bZ = base.I32_div_u_s(base.I32_wrap_i64(X>>(uint(Y)%64)&400+X)&65535, int32(100))
	bg = 7
	bh = base.I64_rem_s(cA+(cz+bf+int64(uint64(bf)>>2)-base.I64_extend_i32_u(bZ<<1))+6, bg)
	c = base.I32_wrap_i64(bh>>(uint(Y)%64)&bg + bh)
	goto a
S:
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	R = base.I64_rem_s(Q, int64(100))
	S = base.I64_rem_s(Q, int64(400))
	if Q&3 == 0 {
		goto aH
	}
aI:
	H = 9367408
s:
	T = 7
	cx = int64(*(*int32)(unsafe.Add(a, uint32(H+base.I32_wrap_i64(cv)<<2))))
	U = 63
	bb = R>>(uint(U)%64)&100 + R
	bY = base.I32_div_u_s(base.I32_wrap_i64(S>>(uint(U)%64)&400+S)&65535, int32(100))
	bc = base.I64_rem_s(cx+(cw+bb+int64(uint64(bb)>>2)-base.I64_extend_i32_u(bY<<1))+6, T)
	bd = bc>>(uint(U)%64)&T + bc
	if bd == 0 {
		goto aJ
	}
	be = bd
aK:
	c = base.I32_wrap_i64(be)
	goto a
X:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = bX
	goto a
aH:
	aM = 9367344
	if R != 0 {
		H = aM
		goto s
	}
	if S == 0 {
		H = aM
		goto s
	}
	goto aI
aJ:
	be = T
	goto aK
aF:
	aN = 9367344
	if W != 0 {
		I = aN
		goto r
	}
	if X == 0 {
		I = aN
		goto r
	}
	goto aG
aD:
	aO = 9367088
	cD = base.I64_rem_s(Z, int64(100))
	if cD != 0 {
		J = aO
		goto q
	}
	cE = base.I64_rem_s(Z, int64(400))
	if cE == 0 {
		J = aO
		goto q
	}
	goto aE
aB:
	aP = 9367216
	cH = base.I64_rem_s(aa, int64(100))
	if cH != 0 {
		K = aP
		goto p
	}
	cI = base.I64_rem_s(aa, int64(400))
	if cI == 0 {
		K = aP
		goto p
	}
	goto aC
az:
	aR = 900000
	goto aA
ax:
	aT = aS
	goto ay
ai:
	aV = 0
	Fn8929(m, aV, 2, 8687112, aV)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, av, b, aw, F, ax, q, ay, az, G, aA, aB, r, aC, H, aD int32
	var s, aE, I, aF, J, K, L, N, O, P, Q, R, S, aG, aH, aI int32
	var T, aJ, d, aK, aL, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU, g int32
	var U, V, W, aV, h, X, Y, Z, aW, i, aa, ab, ac, aX, aY, aZ int32
	var a0, a1, a2, a3, j, ad, ae, af, a4, k, ag, ah, ai, a5, a6, a7 int32
	var a8, a9, ba, bb, l, aj, ak, al, bc, n, am, an, ao, bd, be, bf int32
	var bg, bh, bi, bj, o, ap, aq, ar, bk, p, as, at, au, bl, bm, bn int32
	var bo, t, e, bp, u, f float64
	var bq, v, w, x, y, z, A, B, C, D int64
	E = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw != 3 {
		goto i
	}
	q = l0 + 48
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay == 4 {
		goto j
	}
	G = 1
	aA = Fn9553(m, q, b+44, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto c
	}
	L = q
	N = G
	O = 0
k:
	P = O
	Q = L
	R = N
	S = 9
l:
	Fn9530(m, S, R, 0, P, Q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(e)<<1) {
		goto m
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(f)<<1) {
		goto n
	}
	T = Fn122(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	d = Fn324(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = T
	bq = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	Fn347(m, d, bq)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = Fn324(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn11261(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aN
	aP = Fn279(m, d, f, e, float64(-0.5833333333333334), 1, b, b, b+32, b+24, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	switch aP + 1 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = v
	g = b + 12
	if uint64(v-2147483648) <= 18446744069414584319 {
		goto q
	}
	if g != 0 {
		goto r
	}
s:
	V = base.I32_wrap_i64(v)
t:
	W = V
u:
	Fn9577(m, l1, 8800684, 7, W)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = w
	h = b + 12
	if uint64(w-2147483648) <= 18446744069414584319 {
		goto v
	}
	if h != 0 {
		goto w
	}
x:
	Y = base.I32_wrap_i64(w)
y:
	Z = Y
z:
	Fn9577(m, l1, 8480183, 6, Z)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = x
	i = b + 12
	if uint64(x-2147483648) <= 18446744069414584319 {
		goto A
	}
	if i != 0 {
		goto B
	}
C:
	ab = base.I32_wrap_i64(x)
D:
	ac = ab
E:
	Fn9577(m, l1, 8473449, 7, ac)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn279(m, d, f, e, float64(-6), 0, b, b, b+32, b+24, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	switch aY + 1 {
	case 0:
		goto F
	default:
	case 2:
		goto G
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = y
	j = b + 12
	if uint64(y-2147483648) <= 18446744069414584319 {
		goto H
	}
	if j != 0 {
		goto I
	}
J:
	ae = base.I32_wrap_i64(y)
K:
	af = ae
L:
	Fn9577(m, l1, 8674954, 20, af)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = z
	k = b + 12
	if uint64(z-2147483648) <= 18446744069414584319 {
		goto M
	}
	if k != 0 {
		goto N
	}
O:
	ah = base.I32_wrap_i64(z)
P:
	ai = ah
Q:
	Fn9577(m, l1, 8884951, 18, ai)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
f:
	a6 = Fn279(m, d, f, e, float64(-12), 0, b, b, b+32, b+24, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	switch a6 + 1 {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = A
	l = b + 12
	if uint64(A-2147483648) <= 18446744069414584319 {
		goto T
	}
	if l != 0 {
		goto U
	}
V:
	ak = base.I32_wrap_i64(A)
W:
	al = ak
X:
	Fn9577(m, l1, 8674975, 23, al)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = B
	n = b + 12
	if uint64(B-2147483648) <= 18446744069414584319 {
		goto Y
	}
	if n != 0 {
		goto Z
	}
aa:
	an = base.I32_wrap_i64(B)
ab:
	ao = an
ac:
	Fn9577(m, l1, 8884970, 21, ao)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
g:
	be = Fn279(m, d, f, e, float64(-18), 0, b, b, b+32, b+24, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	switch be + 1 {
	case 0:
		goto ad
	default:
	case 2:
		goto ae
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = C
	o = b + 12
	if uint64(C-2147483648) <= 18446744069414584319 {
		goto af
	}
	if o != 0 {
		goto ag
	}
ah:
	aq = base.I32_wrap_i64(C)
ai:
	ar = aq
aj:
	Fn9577(m, l1, 8674999, 27, ar)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = D
	p = b + 12
	if uint64(D-2147483648) <= 18446744069414584319 {
		goto ak
	}
	if p != 0 {
		goto al
	}
am:
	at = base.I32_wrap_i64(D)
an:
	au = at
ao:
	Fn9577(m, l1, 8884992, 25, au)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
h:
	Fn325(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn325(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
i:
	F = 3
	Fn9529(m, F, F)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		P = 0
		Q = E
		R = E
		S = 1
		goto l
	}
a:
	return
c:
	r = l0 - -64
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC == 5 {
		goto ap
	}
	H = 2
	t = Fn9556(m, r, H)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if base.F64_ne(t, t) != 0 {
		J = r
		K = H
		goto aq
	}
	e = t
ar:
	s = l0 + 80
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aE == 5 {
		goto as
	}
	I = 3
	u = Fn9556(m, s, I)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if base.F64_eq(u, u) != 0 {
		f = u
		goto d
	}
	J = s
	K = I
aq:
	L = J
	N = K
	O = 20
	goto k
j:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	goto c
ap:
	bo = *(*float64)(unsafe.Add(a, uint32(r)))
	e = bo
	goto ar
as:
	bp = *(*float64)(unsafe.Add(a, uint32(s)))
	f = bp
	goto d
m:
	Fn9538(m, 2, 8788102, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
n:
	Fn9538(m, 3, 8788102, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
p:
	Fn9579(m, l1, 8800684, 7, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn9579(m, l1, 8480183, 6, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto e
o:
	Fn9579(m, l1, 8800684, 7, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn9579(m, l1, 8480183, 6, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto e
q:
	U = 0
	if g == U {
		V = U
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	W = 0
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto s
v:
	X = 0
	if h == X {
		Y = X
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	Z = 0
	goto z
w:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto x
A:
	aa = 0
	if i == aa {
		ab = aa
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	ac = 0
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto C
G:
	Fn9579(m, l1, 8674954, 20, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn9579(m, l1, 8884951, 18, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
F:
	Fn9579(m, l1, 8674954, 20, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn9579(m, l1, 8884951, 18, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
H:
	ad = 0
	if j == ad {
		ae = ad
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	af = 0
	goto L
I:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto J
M:
	ag = 0
	if k == ag {
		ah = ag
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ai = 0
	goto Q
N:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto O
S:
	Fn9579(m, l1, 8674975, 23, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn9579(m, l1, 8884970, 21, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto g
R:
	Fn9579(m, l1, 8674975, 23, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn9579(m, l1, 8884970, 21, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto g
T:
	aj = 0
	if l == aj {
		ak = aj
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	al = 0
	goto X
U:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto V
Y:
	am = 0
	if n == am {
		an = am
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ao = 0
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto aa
ae:
	Fn9579(m, l1, 8674999, 27, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn9579(m, l1, 8884992, 25, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto h
ad:
	Fn9579(m, l1, 8674999, 27, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn9579(m, l1, 8884992, 25, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto h
af:
	ap = 0
	if o == ap {
		aq = ap
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ar = 0
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto ah
ak:
	as = 0
	if p == as {
		at = as
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	au = 0
	goto ao
al:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto am
}
func Fn463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, av, b, H, aw, k, ax, d, I, A, c, l, ay, J, az, B int32
	var C, K, L, N, n, O, o, P, aA, aB, Q, aC, R, aD, S, aE int32
	var aF, aG, T, p, h, q, aH, U, aI, aJ, V, aK, r, W, aL, aM int32
	var X, D, E, aN, aO, Y, aP, Z, aQ, aa, ab, aR, aS, s, t, aT int32
	var ac, aU, ad, u, aV, aW, ae, aX, aY, aZ, af, a0, ag, ah, a1, e int32
	var ai, a2, v, a3, a4, aj, a5, ak, a6, a7, al, a8, a9, ba, am, an int32
	var bb, bc, bd, f, be, F, bf, bg, w, bh, ao, ap, bi, G, x, i int32
	var bj, y, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var aq, by, ar, as, bz, g, at, bA, z, bB, bC, au, bD, bE, bF, bG int32
	_, _ = bp, bs
	j = 0
	av = m.G0
	b = av - 4144
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-6) <= 4294967293 {
		goto n
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto o
	}
	Q = I
p:
	if Q&255 == 6 {
		goto q
	}
	R = Fn9547(m, d, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if R != 0 {
		T = R
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	Fn9530(m, 5, 1, aF+16, 0, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	m.G0 = b + 4144
	return
n:
	Fn9529(m, 4, 5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = 0
	Fn9530(m, 1, k, k, k, k)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	return
d:
	q = l0 - -64
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aH != 6 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V != 0 {
		r = V
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, 12))
	X = 0
	D = aK
t:
	E = l0 + 96
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aN == 6 {
		goto u
	}
	Y = Fn9547(m, E, 4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Y != 0 {
		aa = Y
		goto i
	}
	Z = 4
	Fn9530(m, 9, Z, 0, Z, E)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
g:
	p = 0
	h = T
	goto d
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == 0 {
		p = A
		h = j
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if l == c {
		p = A
		h = j
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ay&1 != 0 {
		goto v
	}
	N = l
w:
	n = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(n == c)
	if n == c {
		o = O
		goto f
	}
	if n != 0 {
		N = n
		goto w
	}
	o = O
f:
	P = o
x:
	if P != 0 {
		goto y
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	Q = aB
	goto p
v:
	J = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if J == 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+288))
	B = az
	C = J - 1
A:
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	L = base.B2i32(K == c)
	if K == c {
		o = L
		goto f
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto A
	}
	o = L
	goto f
z:
	P = 0
	goto x
y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aA
	h = j
	goto d
q:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aC
	goto g
r:
	Fn9530(m, 9, 1, 0, 34, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
h:
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aL = Fn28022(m, r+16)
	a = m.M
	if W == aL {
		X = r
		D = W
		goto t
	}
	Fn9530(m, 9, 2, 0, 16, q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
s:
	U = Fn9547(m, q, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if U != 0 {
		r = U
		goto h
	}
	Fn9530(m, 9, 2, 0, 16, q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
i:
	if H == 4 {
		s = j
		goto j
	}
	ab = l0 + 112
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aR == 7 {
		s = ab
		goto j
	}
	Fn9530(m, 9, 5, 0, 6, ab)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
u:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	aa = aO
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	t = Fn521(m, p, h, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if t == 0 {
		goto B
	}
	ad = 0
	u = Fn531(m, l0+80, ad, 9357320, ad, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if u == 0 {
		goto C
	}
	aY = Fn16903(m, t, u)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto D
	}
	if D == 0 {
		goto E
	}
	al = X + 16
	a8 = Fn28022(m, al)
	a = m.M
	if a8 != D {
		goto F
	}
	a9 = Fn8910(m, al, b+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto G
	}
	am = 2
	an = 8739154
H:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	Fn448(m, 2, am, 8580673, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	Fn15665(m, u)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	Fn17095(m, t)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
B:
	ac = 0
	Fn8929(m, ac, 2, 8898850, ac)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
C:
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	if aW != 0 {
		goto c
	}
	ae = 0
	Fn8929(m, ae, 2, 9189609, ae)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
D:
	af = Fn15016(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if af != 0 {
		goto I
	}
J:
	ak = 0
	Fn8929(m, ak, 2, 8449675, ak)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
I:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if ag == 0 {
		goto K
	}
	e = ag
L:
	ai = af
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	v = base.I32_rem_s(a2+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = v
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if a3 == v {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(e+v<<2))) = ai
	aj = Fn15016(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if aj != 0 {
		ai = aj
		goto M
	}
	goto J
K:
	ah = Fn9519(m, 1, 72)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = ah
	e = ah
	goto L
N:
	a4 = base.I32_rem_s(base.I32_extend8_s(v+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = a4
	goto O
k:
	f = 0
	if s == f {
		G = f
		x = f
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	F = Fn11258(m, be, 8824598, 13)
	a = m.M
	if F == 0 {
		w = f
		goto m
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if bf != 6 {
		w = f
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	w = bg + 16
m:
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = Fn11258(m, bh, 8501572, 10)
	a = m.M
	if ao == 0 {
		G = w
		x = f
		goto l
	}
	ap = Fn528(m, ao)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	G = w
	x = ap
l:
	i = Fn16232(m, aa+16, G, u, t, x)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if i != 0 {
		goto P
	}
	aq = Fn15016(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aq == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	if ar == 0 {
		goto Q
	}
	g = ar
R:
	at = aq
S:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+64))
	z = base.I32_rem_s(bA+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = z
	bB = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if bB == z {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(g+z<<2))) = at
	au = Fn15016(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if au != 0 {
		at = au
		goto S
	}
e:
	Fn527(m, x)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto c
E:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(a7)
	goto k
G:
	bc = Fn8912(m, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto c
	}
	goto k
F:
	am = 1
	an = 8540610
	goto H
P:
	y = Fn14348(m, b+48, 8425811)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if y != 0 {
		goto V
	}
	Fn446(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	Fn8929(m, 0, 2, 8568305, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn16221(m, i)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
V:
	bl = Fn16247(m, y, i)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	bs = Fn14297(m, y)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn16221(m, i)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
W:
	Fn446(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	Fn8929(m, 0, 2, 8568228, b+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn14297(m, y)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn16221(m, i)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto e
Q:
	as = Fn9519(m, 1, 72)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = as
	g = as
	goto R
T:
	bC = base.I32_rem_s(base.I32_extend8_s(z+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bC
	goto U
}
func Fn750(m *base.Module, l0 int32) {
	a := m.M
	var o, ab, d, ac, z, ad, ae, af, ag, e, ah, A, ai, aj, ak, r int32
	var w, B, b, al, am, C, an, ao, x, ap, aq, p, D, ar, E, as int32
	var at, f, au, F, av, aw, ax, s, ay, g, az, G, aA, aB, aC, aD int32
	var h, aE, H, aF, aG, aH, t, aI, i, aJ, I, aK, aL, aM, aN, j int32
	var aO, J, aP, aQ, aR, u, aS, k, aT, K, aU, aV, aW, aX, L, y int32
	var N, c, aY, aZ, O, a0, P, a1, a2, q, Q, a3, R, a4, a5, l int32
	var a6, S, a7, a8, a9, v, ba, n, bb, T, bc, bd, be, bf, U, bg int32
	var V, bh, bi, bj int32
	var W, X, Y, Z, aa int64
	_, _ = ap, a1
	o = l0 - 56
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab != 0 {
		goto q
	}
r:
	r = l0 - 72
	w = l0 + -64
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if B != 0 {
		goto s
	}
t:
	y = l0 - 60
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N != 0 {
		goto u
	}
v:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bg != 1 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	if V == 0 {
		goto n
	}
	Fn20159(m, V)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bi)
n:
	Fn11604(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	return
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if d == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ac - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ae&-1008 != 0 {
		goto c
	}
	Fn11215(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	Fn9628(m, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	if e == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj&-1008 != 0 {
		goto d
	}
	Fn11215(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(o))) = W
	goto r
w:
	Fn11600(m, d)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto c
	}
a:
	return
x:
	Fn11600(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
s:
	b = B
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if am != 1 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	if C == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = 0
	ap = Fn20162(m, C, an+16, ao, 1, b, x, x, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if D&64 != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if E != 0 {
		goto e
	}
	if D&128 != 0 {
		goto z
	}
	Fn9443(m, p)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if at != 0 {
		goto A
	}
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD != 0 {
		goto C
	}
D:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN != 0 {
		goto E
	}
F:
	Fn9443(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L != 0 {
		b = L
		goto y
	}
	goto t
z:
	Fn28045(m, p)
	a = m.M
	goto e
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	F = au - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F == 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aw&-1008 != 0 {
		goto f
	}
	Fn11215(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	s = b + 12
	Fn9628(m, s)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	G = az - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G == 0 {
		goto H
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aB&-1008 != 0 {
		goto g
	}
	Fn11215(m, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(s))) = X
	goto B
G:
	Fn11600(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
H:
	Fn11600(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
C:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aE - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H == 0 {
		goto I
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aG&-1008 != 0 {
		goto h
	}
	Fn11215(m, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	t = b + 32
	Fn9628(m, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if i == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	I = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I == 0 {
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aL&-1008 != 0 {
		goto i
	}
	Fn11215(m, i)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(t))) = Y
	goto D
I:
	Fn11600(m, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto h
J:
	Fn11600(m, i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto i
E:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if j == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	J = aO - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J == 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aQ&-1008 != 0 {
		goto j
	}
	Fn11215(m, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
j:
	u = b + 52
	Fn9628(m, u)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	K = aT - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K == 0 {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aV&-1008 != 0 {
		goto k
	}
	Fn11215(m, k)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(u))) = Z
	goto F
K:
	Fn11600(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto j
L:
	Fn11600(m, k)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto k
u:
	c = N
M:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aZ != 1 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	if O == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = 0
	a1 = Fn20179(m, O, a0+16, P, P)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
p:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Q&64 != 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	R = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R != 0 {
		goto l
	}
	if Q&128 != 0 {
		goto N
	}
	Fn9443(m, q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 0 {
		goto O
	}
P:
	Fn9443(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if U != 0 {
		c = U
		goto M
	}
	goto v
N:
	Fn28045(m, q)
	a = m.M
	goto l
O:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	S = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S == 0 {
		goto Q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a8&-1008 != 0 {
		goto m
	}
	Fn11215(m, l)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
m:
	v = c + 8
	Fn9628(m, v)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	T = bb - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bd&-1008 != 0 {
		goto b
	}
	Fn11215(m, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(v))) = aa
	goto P
Q:
	Fn11600(m, l)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto m
R:
	Fn11600(m, n)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, b, A, B, p, d, q, aL, X, e, bO, bP, r, C, bQ int32
	var bR, aM, s, t, bS, bT, u, aN, Y, Z, aO, aa, bU, ab, aP, aQ int32
	var aR, ac, ad, aS, f, g, aT, bV, aU, bW, aV, bX, aW, bY, ae, aX int32
	var aY, aZ, af, ag, ah, a0, ai, bZ, aj, a1, a2, a3, ak, al, a4, h int32
	var i, a5, b0, a6, b1, a7, b2, a8, b3, am, a9, ba, bb, j, k, l int32
	var an, bc, ao, ap, bd, be, bf, aq, ar, as, n, at, au, av, bg, D int32
	var bh, bi, bj, aw, v, E, w, x, F, bk, bl, b4, b5, G, b6, bm int32
	var ax, ay, az, aA, aB, bn, H, bo, I, J, bp, b7, b8, K, b9, bq int32
	var aC, ca, cb, L, br, bs, N, bt, bu, bv, bw, c, o, aD, aE, bx int32
	var by, aF, O, bz, cc, P, cd, bA, aG, aH, aI, bB, bC, Q, bD, R int32
	var bE, ce, S, cf, bF, bG, cg, T, bH, bI, aJ, bJ, bK, U, V, ch int32
	var bL, ci, bM, W, bN, aK, cj int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(y) < uint32(z) {
		goto e
	}
	b = z
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(A) < uint32(B) {
		goto g
	}
	p = B
h:
	d = b + p
	if uint32(B) < uint32(A) {
		goto i
	}
	q = B
j:
	aL = q + 1
	if uint32(z) < uint32(y) {
		goto k
	}
	X = z
l:
	e = Fn894(m, aL, X)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = bP + X + q
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = 1
	s = C + (bQ + bR) - aM
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = t + (bS + bT) - aM
	if b != t {
		goto n
	}
	af = C - b
	if af == 0 {
		j = r
		k = u
		l = s
		goto a
	}
	ag = af & 3
	if ag != 0 {
		goto o
	}
	ak = r
	al = s
	a4 = af
p:
	if 4294967292 < uint32(b-C) {
		j = ak
		k = u
		l = al
		goto a
	}
	h = ak
	i = al
	a5 = a4
q:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b0)
	a6 = 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i-a6))))
	*(*uint8)(unsafe.Add(a, uint32(h-a6))) = uint8(b1)
	a7 = 2
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i-a7))))
	*(*uint8)(unsafe.Add(a, uint32(h-a7))) = uint8(b2)
	a8 = 3
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i-a8))))
	*(*uint8)(unsafe.Add(a, uint32(h-a8))) = uint8(b3)
	am = 4
	a9 = h - am
	ba = i - am
	bb = a5 - am
	if bb != 0 {
		h = a9
		i = ba
		a5 = bb
		goto q
	}
	j = a9
	k = u
	l = ba
a:
	if uint32(d) < 4 {
		goto r
	}
	an = j
	bc = 0
	ao = k
	ap = l
	bd = 4
s:
	if bc&1 != 0 {
		goto t
	}
	be = -151587082
u:
	bf = 3
	aq = *(*int32)(unsafe.Add(a, uint32(ao-bf)))
	ar = 16
	as = -16711936
	n = 8
	at = *(*int32)(unsafe.Add(a, uint32(ap-bf)))
	au = be + (int32(uint32((aq^base.I32_rotr(aq, ar))&as)>>(uint(n)%32)) ^ base.I32_rotr(aq, n)) + (int32(uint32((at^base.I32_rotr(at, ar))&as)>>(uint(n)%32)) ^ base.I32_rotr(at, n))
	av = int32(uint32(au)>>7)&16843009*-246 + au
	*(*int32)(unsafe.Add(a, uint32(an-3))) = int32(uint32((av^base.I32_rotr(av, ar))&as)>>(uint(n)%32)) ^ base.I32_rotr(av, n)
	bg = base.B2i32(0 <= au)
	D = 4
	bh = ao - D
	bi = ap - D
	bj = an - D
	aw = bd + D
	if uint32(aw) <= uint32(d) {
		an = bj
		bc = bg
		ao = bh
		ap = bi
		bd = aw
		goto s
	}
	v = bj
	E = bg
	w = bh
	x = bi
	F = aw - 4
v:
	if uint32(d) <= uint32(F) {
		c = v
		o = E
		aD = w
		aE = x
		goto d
	}
	bk = 1
	bl = F | bk
	if d&bk != 0 {
		goto w
	}
	ay = v
	az = E
	aA = w
	aB = x
	bn = F
x:
	if bl == d {
		c = ay
		o = az
		aD = aA
		aE = aB
		goto d
	}
	H = ay
	bo = az
	I = aA
	J = aB
	bp = d - bn
y:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	K = b7 + (b8 + bo&1)
	b9 = base.B2i32(9 < base.I32_extend8_s(K))
	if 9 < base.I32_extend8_s(K) {
		goto z
	}
	bq = K
A:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bq)
	aC = 1
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(J-aC))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(I-aC))))
	L = ca + (cb + b9)
	br = base.B2i32(9 < base.I32_extend8_s(L))
	if 9 < base.I32_extend8_s(L) {
		goto B
	}
	bs = L
C:
	*(*uint8)(unsafe.Add(a, uint32(H-aC))) = uint8(bs)
	N = 2
	bt = H - N
	bu = J - N
	bv = I - N
	bw = bp - N
	if bw != 0 {
		H = bt
		bo = br
		I = bv
		J = bu
		bp = bw
		goto y
	}
	c = bt
	o = br
	aD = bv
	aE = bu
d:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bx == by {
		U = c
		V = o
		goto b
	}
	aF = aL - p
	if uint32(aF) < 2 {
		U = c
		V = o
		goto b
	}
	if uint32(bx) < uint32(by) {
		goto D
	}
	O = aD
E:
	bz = 1
	if (q-p)&bz != 0 {
		goto F
	}
	aH = c
	aI = o
	bB = O
	bC = aF
G:
	if p+bz == q {
		U = aH
		V = aI
		goto b
	}
	Q = aH
	bD = aI
	R = bB
	bE = bC
H:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	S = ce + bD&1
	cf = base.B2i32(9 < base.I32_extend8_s(S))
	if 9 < base.I32_extend8_s(S) {
		goto I
	}
	bF = S
J:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bF)
	bG = 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(R-bG))))
	T = cg + cf
	bH = base.B2i32(9 < base.I32_extend8_s(T))
	if 9 < base.I32_extend8_s(T) {
		goto K
	}
	bI = T
L:
	*(*uint8)(unsafe.Add(a, uint32(Q-bG))) = uint8(bI)
	aJ = 2
	bJ = Q - aJ
	bK = bE - aJ
	if 1 < uint32(bK) {
		Q = bJ
		bD = bH
		R = R - aJ
		bE = bK
		goto H
	}
	U = bJ
	V = bH
b:
	ch = V & 1
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(ch)
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if ci != 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bM) < 2 {
		goto c
	}
	W = bL + 1
	bN = bM
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	aK = bN - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cj != 0 {
		goto c
	}
	if 2 <= uint32(aK) {
		W = W + 1
		bN = aK
		goto M
	}
c:
	return e
e:
	b = y
	goto f
g:
	p = A
	goto h
i:
	q = A
	goto j
k:
	X = y
	goto l
m:
	return 0
n:
	aN = t - b
	Y = aN & 3
	if Y != 0 {
		goto N
	}
	ac = r
	ad = u
	aS = aN
O:
	if 4294967292 < uint32(b-t) {
		j = ac
		k = ad
		l = s
		goto a
	}
	f = ac
	g = ad
	aT = aS
P:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bV)
	aU = 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g-aU))))
	*(*uint8)(unsafe.Add(a, uint32(f-aU))) = uint8(bW)
	aV = 2
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g-aV))))
	*(*uint8)(unsafe.Add(a, uint32(f-aV))) = uint8(bX)
	aW = 3
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g-aW))))
	*(*uint8)(unsafe.Add(a, uint32(f-aW))) = uint8(bY)
	ae = 4
	aX = f - ae
	aY = g - ae
	aZ = aT - ae
	if aZ != 0 {
		f = aX
		g = aY
		aT = aZ
		goto P
	}
	j = aX
	k = aY
	l = s
	goto a
N:
	Z = r
	aO = Y
	aa = u
Q:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bU)
	ab = 1
	aP = Z - ab
	aQ = aa - ab
	aR = aO - ab
	if aR != 0 {
		Z = aP
		aO = aR
		aa = aQ
		goto Q
	}
	ac = aP
	ad = aQ
	aS = t - b - Y
	goto O
o:
	ah = r
	a0 = ag
	ai = s
R:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bZ)
	aj = 1
	a1 = ah - aj
	a2 = ai - aj
	a3 = a0 - aj
	if a3 != 0 {
		ah = a1
		a0 = a3
		ai = a2
		goto R
	}
	ak = a1
	al = a2
	a4 = C - b - ag
	goto p
r:
	v = j
	E = 0
	w = k
	x = l
	F = 0
	goto v
t:
	be = -151587081
	goto u
w:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	G = b4 + (b5 + E)
	b6 = base.B2i32(9 < base.I32_extend8_s(G))
	if 9 < base.I32_extend8_s(G) {
		goto S
	}
	bm = G
T:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bm)
	ax = 1
	ay = v - ax
	az = b6
	aA = w - ax
	aB = x - ax
	bn = bl
	goto x
S:
	bm = G - 10
	goto T
z:
	bq = K - 10
	goto A
B:
	bs = L - 10
	goto C
D:
	O = aE
	goto E
F:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = cc + o&1
	cd = base.B2i32(9 < base.I32_extend8_s(P))
	if 9 < base.I32_extend8_s(P) {
		goto U
	}
	bA = P
V:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bA)
	aG = 1
	aH = c - aG
	aI = cd
	bB = O - aG
	bC = aF - aG
	goto G
U:
	bA = P - 10
	goto V
I:
	bF = S - 10
	goto J
K:
	bI = T - 10
	goto L
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, aj, b, ak, al, c, p, h, B, q, am, an, ao, U, V, r int32
	var i, C, d, e, W, s, D, X, Y, Z, t, E, ap, F, G, j int32
	var k, H, aq, I, aa, ar, ab, J, u, f, v, w, x, K, as, L int32
	var ac, at, N, y, O, au, P, ad, av, z, ae, Q, aw, R, af, ax int32
	var A, S, ag, ah, l, g, n, ay, az, T int32
	var ai int64
	_ = ay
	o = 0
	aj = m.G0
	b = aj - 65888
	m.G0 = b
	base.MemoryFill(m, b+32, o, int32(65836))
	ak = Fn2058(m, b+65887, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 1 {
		T = o
		goto f
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))))
	if 12 < uint32(c) {
		T = o
		goto f
	}
	p = l0 + 3088
	h = l4
	B = o
i:
	q = l0 + B
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h+256))))
	*(*int32)(unsafe.Add(a, uint32(q+1040))) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+512))))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(q+3088))) = U
	*(*int32)(unsafe.Add(a, uint32(q+2064))) = ao
	V = B + 4
	if V != 1024 {
		h = h + U
		B = V
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 256
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 8589934592
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = r << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + r
	C = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = int32(int64(i) + int64(r))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(int64(i) + int64(C))
	if uint32(C) <= uint32(c) {
		goto j
	}
	s = b + 16432
	D = 0
k:
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s-16384))) = 0
	X = D + 1
	if i != X {
		s = s + 4
		D = X
		goto k
	}
l:
	if 11 < uint32(c) {
		goto g
	}
	Y = int32(4) << (uint(c) % 32)
	Z = int32(int64(Y) + int64(b+12))
	t = 16384 - Y
	E = 0
	ap = base.B2i32(t == E)
	if ap == E {
		goto m
	}
n:
	if t == E {
		goto g
	}
	base.MemoryFill(m, Z+36, int32(0), t)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b + 32816
	F = 0
	G = F
	j = F
	k = F
o:
	H = Fn1997(m, l1, b+12, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if H < 0 {
		goto a
	}
	if uint32(H) <= 255 {
		goto p
	}
	I = 0
q:
	aa = p + I<<2
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ar != 0 {
		goto r
	}
s:
	Fn2120(m, l0, G, j, I)
	a = m.M
	ab = G + 1
	if ab != l2 {
		l = ab
		g = j
		n = k
		goto c
	}
	if l5 != 0 {
		goto t
	}
	ag = j + 1
	ah = k
u:
	l = 0
	g = ag
	n = ah
c:
	if g < l3 {
		G = l
		j = g
		k = n
		goto o
	}
a:
	ay = Fn1997(m, l1, b+12, l6)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	T = 1
f:
	m.G0 = b + 65888
	return T
b:
	return 0
j:
	d = b + 12
	e = 0
v:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = e
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d+36))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = e + 3
	*(*int64)(unsafe.Add(a, uint32(d+44))) = ai
	W = e + 4
	if W != i&65532 {
		d = d + 16
		e = W
		goto v
	}
	goto l
m:
	base.MemoryFill(m, Z+16420, int32(0), t)
	goto n
p:
	I = H
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto s
d:
	u = k
	f = j
	v = J
e:
	switch v {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	w = f + 4
	x = 2
h:
	if w < l3 {
		ag = w
		ah = x
		goto u
	}
	switch x {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto a
	}
B:
	J = 1
	goto d
C:
	J = 2
	goto d
D:
	J = 0
	goto d
t:
	switch k - 2 {
	case 0:
		goto C
	case 1:
		goto B
	default:
		goto D
	}
x:
	w = f + 2
	x = 3
	goto h
w:
	w = f + 8
	x = u
	goto h
z:
	if uint32(l3) <= 2 {
		goto a
	}
	Q = Fn1997(m, l1, b+12, l6)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if Q < 0 {
		goto a
	}
	if uint32(Q) <= 255 {
		goto E
	}
	R = 0
F:
	af = p + R<<2
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if ax != 0 {
		goto G
	}
H:
	A = 2
	Fn2120(m, l0, 0, A, R)
	a = m.M
	S = 1
	if l2 != S {
		l = S
		g = A
		n = A
		goto c
	}
	u = S
	f = A
	v = 2
	goto e
A:
	if uint32(l3) <= 1 {
		goto a
	}
	O = Fn1997(m, l1, b+12, l6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if O < 0 {
		goto a
	}
	if uint32(O) <= 255 {
		goto I
	}
	P = 0
J:
	ad = p + P<<2
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if av != 0 {
		goto K
	}
L:
	z = 1
	Fn2120(m, l0, 0, z, P)
	a = m.M
	if l2 == z {
		goto M
	}
	l = z
	g = 1
	n = 3
	goto c
y:
	if base.B2i32(4 < uint32(l3)) == 0 {
		goto a
	}
	K = Fn1997(m, l1, b+12, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if K < 0 {
		goto a
	}
	if uint32(K) <= 255 {
		goto N
	}
	L = 0
O:
	ac = p + L<<2
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if at != 0 {
		goto P
	}
Q:
	N = 4
	Fn2120(m, l0, 0, N, L)
	a = m.M
	y = 1
	if l2 != y {
		l = y
		g = N
		n = y
		goto c
	}
	u = y
	f = N
	v = 0
	goto e
N:
	L = K
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	goto Q
I:
	P = O
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto L
M:
	ae = 1
	u = z
	f = ae
	v = ae
	goto e
E:
	R = Q
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto H
}
func Fn2137(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, au, av, F, G, aw, ax, ay, az, aA, b, aB, H, aC, I, p int32
	var q, J, aD, aE, aF, aG, r, s, K, aH, L, N, O, aI, t, P int32
	var Q, aJ, g, c, R, d, aK, S, aL, T, aM, aN, U, aO, V, W int32
	var aP, X, u, v, Y, h, aQ, aR, aS, aT, aU, Z, aa, aV, w, ab int32
	var ac, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ad, a6, a7, ae, a8 int32
	var a9, af, x, ba, bb, ag, bc, y, z, bd, be, i, j, k, bf, bg int32
	var bh, bi, ah, ai, bj, bk, bl, A, bm, e, aj, ak, al, l, am, n int32
	var o, bn, B, bo, an, bp, ao, bq, C, ap, aq, D, E, ar, br, as int32
	var at, bs int32
	var bt, bu, bv, bw int64
	f = 0
	au = m.G0
	m.G0 = au - 32
	av = m.G0
	if av < f {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if aw != 0 {
		goto f
	}
	az = Fn2111(m, G, F)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = az
g:
	if b == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if aB != 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	g = f
i:
	c = b + g
	R = 16
	d = l0 + g
	aK = *(*int32)(unsafe.Add(a, uint32(d+R)))
	*(*int32)(unsafe.Add(a, uint32(c+R))) = aK
	S = 1040
	aL = *(*int32)(unsafe.Add(a, uint32(d+S)))
	*(*int32)(unsafe.Add(a, uint32(c+S))) = aL
	T = 2064
	aM = *(*int32)(unsafe.Add(a, uint32(d+T)))
	*(*int32)(unsafe.Add(a, uint32(c+T))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = aN
	U = 3088
	aO = *(*int32)(unsafe.Add(a, uint32(d+U)))
	*(*int32)(unsafe.Add(a, uint32(c+U))) = aO
	V = g + 4
	if V != 1024 {
		g = V
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if W <= 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = W
	u = aP
	v = f
j:
	if 0 < u {
		goto k
	}
	w = X
	ab = u
l:
	ac = v + 1
	if ac < w {
		X = w
		u = ab
		v = ac
		goto j
	}
c:
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bw
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a5
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if ad != 0 {
		goto m
	}
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[29])))
	if ae != 0 {
		goto o
	}
p:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	if af != 0 {
		goto q
	}
r:
	i = -1024
s:
	j = i + b
	k = l0 + i
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = bi
	ah = i + 8
	if ah != 0 {
		i = ah
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if ai <= 0 {
		goto b
	}
	bj = Fn2089(m, 4, ai)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	A = Fn9502(m, bl<<2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e
	if e <= 0 {
		goto b
	}
	aj = e & 3
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	al = 0
	if 4 <= uint32(e) {
		goto t
	}
	ap = al
u:
	aq = ap << 2
	D = ak + aq
	E = aq + A
	ar = aj
v:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = br
	as = 4
	at = ar - 1
	if at != 0 {
		D = D + as
		E = E + as
		ar = at
		goto v
	}
b:
	bs = m.G0
	m.G0 = bs + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = Fn2112(m, G, F)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		b = ax
		goto g
	}
a:
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H <= 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = H
	p = aC
	q = f
w:
	if 0 < p {
		goto x
	}
	t = I
	P = p
y:
	Q = q + 1
	if Q < t {
		I = t
		p = P
		q = Q
		goto w
	}
	goto c
x:
	J = q << 2
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	aE = *(*int32)(unsafe.Add(a, uint32(J+aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+J)))
	r = aE
	s = aG
	K = 0
z:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	L = 4
	N = K + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N < O {
		r = r + L
		s = s + L
		K = N
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = aI
	P = O
	goto y
k:
	Y = v << 2
	h = 0
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+Y)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+Y)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+h))))
	*(*uint8)(unsafe.Add(a, uint32(aR+h))) = uint8(aU)
	Z = h + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Z < aa {
		h = Z
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = aV
	ab = aa
	goto l
m:
	a6 = Fn2137(m, ad)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a6
	goto n
o:
	a8 = Fn2137(m, ae)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a8
	goto p
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	ba = Fn2089(m, 4, x)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if ag != 0 {
		goto B
	}
C:
	y = x << 2
	z = Fn9502(m, y)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = z
	if z == 0 {
		goto d
	}
	if y != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
d:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = be
	goto r
B:
	Fn9443(m, ag)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto C
D:
	base.MemoryCopy(m, z, af, y)
	goto E
t:
	l = 0
	am = al
F:
	n = l + A
	o = l + ak
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	B = 4
	bo = *(*int32)(unsafe.Add(a, uint32(o+B)))
	*(*int32)(unsafe.Add(a, uint32(n+B))) = bo
	an = 8
	bp = *(*int32)(unsafe.Add(a, uint32(o+an)))
	*(*int32)(unsafe.Add(a, uint32(n+an))) = bp
	ao = 12
	bq = *(*int32)(unsafe.Add(a, uint32(o+ao)))
	*(*int32)(unsafe.Add(a, uint32(n+ao))) = bq
	C = am + B
	if e&2147483644 != C {
		l = l + 16
		am = C
		goto F
	}
	if aj == 0 {
		goto b
	}
	ap = C
	goto u
}
func Fn2151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bi, b, Q, h, i, R, j, s, S, T, k, c, U, V, W, X int32
	var Y, Z, t, aa, ab, ac, u, v, ad, ae, af, ag, ah, w, x, ai int32
	var aj, ak, l, n, y, al, am, an, ao, ap, aq, ar, as, at, z, au int32
	var av, aw, A, ax, ay, az, aA, aB, aC, B, C, aD, aE, o, e, D int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, E, aO, aP, aQ, F, aR, aS int32
	var aT, aU, aV, aW, G, H, aX, aY, f, aZ, p, q, I, J, K, r int32
	var d, a0, a1, a2, a3, a4, a5, a6, L, a7, a8, a9, N, ba, bb, bc int32
	var bd, be, bf, bg, O, P, g, bh int32
	bi = m.G0
	b = bi - 16
	m.G0 = b
	if l2 == 0 {
		Q = int32(uint32(l3) >> 3)
		if 0 <= Q-1 {
			h = l0
			i = l1
			R = Q
			for {
				j = 4
				s = *(*int32)(unsafe.Add(a, uint32(h)))
				S = 16
				T = int32(uint32(s) >> (uint(S) % 32))
				k = *(*int32)(unsafe.Add(a, uint32(h+j)))
				c = 8
				U = 65280
				V = (T ^ int32(uint32(k)>>(uint(c)%32))) & U
				W = V<<(uint(c)%32) ^ (k&-65536 | T)
				X = W ^ V
				Y = 15728880
				Z = 17
				t = (int32(uint32(X)>>(uint(j)%32))^W)&Y*Z ^ X
				aa = 2
				ab = 202116108
				ac = 5
				u = (int32(uint32(t)>>(uint(aa)%32))^t)&ab*ac ^ t
				v = 1
				ad = 572662306
				ae = 3
				*(*int32)(unsafe.Add(a, uint32(i+j))) = (int32(uint32(u)>>(uint(v)%32))^u)&ad*ae ^ u
				af = (s ^ k<<(uint(c)%32)) & U
				ag = s&65535 | k<<(uint(S)%32) ^ af<<(uint(c)%32)
				ah = ag ^ af
				w = (int32(uint32(ah)>>(uint(j)%32))^ag)&Y*Z ^ ah
				x = (int32(uint32(w)>>(uint(aa)%32))^w)&ab*ac ^ w
				*(*int32)(unsafe.Add(a, uint32(i))) = (int32(uint32(x)>>(uint(v)%32))^x)&ad*ae ^ x
				ai = R - v
				if ai != 0 {
					h = h + c
					i = i + c
					R = ai
					continue
				}
				break
				break
			}
		} else {
		}
		aj = l3 & -8
		ak = l0 + aj
		l = *(*int32)(unsafe.Add(a, uint32(ak)+4))
		n = 8
		y = *(*int32)(unsafe.Add(a, uint32(ak)))
		al = 16
		am = int32(uint32(y) >> (uint(al) % 32))
		an = 65280
		ao = (int32(uint32(l)>>(uint(n)%32)) ^ am) & an
		ap = ao<<(uint(n)%32) ^ (l&-65536 | am)
		aq = ap ^ ao
		ar = 4
		as = 15728880
		at = 17
		z = (int32(uint32(aq)>>(uint(ar)%32))^ap)&as*at ^ aq
		au = 2
		av = 202116108
		aw = 5
		A = (int32(uint32(z)>>(uint(au)%32))^z)&av*aw ^ z
		ax = 1
		ay = 572662306
		az = 3
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = (int32(uint32(A)>>(uint(ax)%32))^A)&ay*az ^ A
		aA = (y ^ l<<(uint(n)%32)) & an
		aB = y&65535 | l<<(uint(al)%32) ^ aA<<(uint(n)%32)
		aC = aB ^ aA
		B = (int32(uint32(aC)>>(uint(ar)%32))^aB)&as*at ^ aC
		C = (int32(uint32(B)>>(uint(au)%32))^B)&av*aw ^ B
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = (int32(uint32(C)>>(uint(ax)%32))^C)&ay*az ^ C
		aD = l3 & 7
		if aD == 0 {
		} else {
			base.MemoryCopy(m, l1+aj, b+8, aD)
		}
	} else {
		if l3 == 0 {
		} else {
			aE = l0 + l2&-8
			o = *(*int32)(unsafe.Add(a, uint32(aE)+4))
			e = 8
			D = *(*int32)(unsafe.Add(a, uint32(aE)))
			aF = 16
			aG = int32(uint32(D) >> (uint(aF) % 32))
			aH = 65280
			aI = (int32(uint32(o)>>(uint(e)%32)) ^ aG) & aH
			aJ = aI<<(uint(e)%32) ^ (o&-65536 | aG)
			aK = aJ ^ aI
			aL = 4
			aM = 15728880
			aN = 17
			E = (int32(uint32(aK)>>(uint(aL)%32))^aJ)&aM*aN ^ aK
			aO = 2
			aP = 202116108
			aQ = 5
			F = (int32(uint32(E)>>(uint(aO)%32))^E)&aP*aQ ^ E
			aR = 1
			aS = 572662306
			aT = 3
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = (int32(uint32(F)>>(uint(aR)%32))^F)&aS*aT ^ F
			aU = (D ^ o<<(uint(e)%32)) & aH
			aV = D&65535 | o<<(uint(aF)%32) ^ aU<<(uint(e)%32)
			aW = aV ^ aU
			G = (int32(uint32(aW)>>(uint(aL)%32))^aV)&aM*aN ^ aW
			H = (int32(uint32(G)>>(uint(aO)%32))^G)&aP*aQ ^ G
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = (int32(uint32(H)>>(uint(aR)%32))^H)&aS*aT ^ H
			aX = l2 & 7
			aY = e - aX
			if uint32(aY) < uint32(l3) {
				f = aY
			} else {
				f = l3
			}
			if f != 0 {
				base.MemoryCopy(m, l1, b+8+aX, f)
			} else {
			}
			aZ = l3 - f
			if aZ == 0 {
			} else {
				p = l2&-8 + l0 + 12
				q = aZ
				I = l1 + f
				for {
					J = 4
					K = *(*int32)(unsafe.Add(a, uint32(p-J)))
					r = *(*int32)(unsafe.Add(a, uint32(p)))
					d = 8
					a0 = 65280
					a1 = (K ^ r<<(uint(d)%32)) & a0
					a2 = 16
					a3 = a1<<(uint(d)%32) ^ (K&65535 | r<<(uint(a2)%32))
					a4 = a3 ^ a1
					a5 = 15728880
					a6 = 17
					L = (int32(uint32(a4)>>(uint(J)%32))^a3)&a5*a6 ^ a4
					a7 = 2
					a8 = 202116108
					a9 = 5
					N = (int32(uint32(L)>>(uint(a7)%32))^L)&a8*a9 ^ L
					ba = 1
					bb = 572662306
					bc = 3
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = (int32(uint32(N)>>(uint(ba)%32))^N)&bb*bc ^ N
					bd = int32(uint32(K) >> (uint(a2) % 32))
					be = (bd ^ int32(uint32(r)>>(uint(d)%32))) & a0
					bf = be<<(uint(d)%32) ^ (r&-65536 | bd)
					bg = bf ^ be
					O = (int32(uint32(bg)>>(uint(J)%32))^bf)&a5*a6 ^ bg
					P = (int32(uint32(O)>>(uint(a7)%32))^O)&a8*a9 ^ O
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = (int32(uint32(P)>>(uint(ba)%32))^P)&bb*bc ^ P
					if uint32(d) <= uint32(q) {
						g = d
					} else {
						g = q
					}
					if g != 0 {
						base.MemoryCopy(m, I, b+8, g)
					} else {
					}
					bh = q - g
					if bh != 0 {
						p = p + 8
						q = bh
						I = g + I
						continue
					}
					break
					break
				}
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn2313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var an, g, b, ao, ap, aq, ar, as, at, E, au, l, F, n, G, av int32
	var H, I, J, aw, ax, c, ay, d, az, K, e, aA, h, aB, aC, aD int32
	var aE, aF, aG, aH, f, L, N, w, i, aI, o, aJ, O, aK, aL, P int32
	var aM, aN, Q, aO, aP, x, R, p, S, aQ, aR, T, U, aS, aT, aU int32
	var aV, aW, y, aX, V, aY, aZ, z, a0, W, a1, a2, a3, a4, X, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, q, Y, Z int32
	var A, j, bj, r, bk, aa, bl, bm, ab, bn, bo, ac, bp, bq, B, ad int32
	var s, ae, br, bs, af, ag, bt, bu, bv, bw, bx, by, t, bz, bA, bB int32
	var bC, ah, bD, bE, bF, ai, bG, C, bH, k, bI, aj, ak, u, v, al int32
	var bJ, bK, D, bL, bM, am, bN, bO, bP int32
	_ = a1
	an = m.G0
	g = an - 1024
	m.G0 = g
	b = Fn11259(m, 25538200, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
i:
	Fn9538(m, 1, 8697499, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = g + 1024
	return
j:
	if l7 == 0 {
		l = 0
		goto c
	}
	ar = Fn28022(m, l2)
	a = m.M
	if ar != l3 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, _consts[37]))
	E = Fn9269(m, l2, 8992232, 8, 0, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if E != 0 {
		l = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
a:
	return
h:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ap&1 != 0 {
		goto j
	}
	goto i
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if n != 0 {
		goto l
	}
	aw = Fn9498(m, 1, F)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = aw
m:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = Fn9490(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = Fn9490(m, K&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h != 0 {
		goto n
	}
o:
	if uint32(h) < uint32(l5) {
		goto p
	}
	if l5 == 0 {
		f = h
		goto d
	}
	base.MemoryCopy(m, d, l4, l5)
	f = h
d:
	if f == 0 {
		goto e
	}
	L = f & 3
	N = 0
	if 4 <= uint32(f) {
		goto q
	}
	R = N
r:
	p = R + d
	S = L
s:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aR = aQ ^ 54
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aR)
	T = 1
	U = S - T
	if U != 0 {
		p = p + T
		S = U
		goto s
	}
e:
	if l7 != 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[a8].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[bb].(func(*base.Module, int32, int32, int32))(m, c, d, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[bd].(func(*base.Module, int32, int32, int32))(m, c, l2, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[bf].(func(*base.Module, int32, int32))(m, e+16, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q == 0 {
		goto f
	}
	Y = q & 3
	Z = 0
	if 4 <= uint32(q) {
		goto v
	}
	ad = Z
w:
	s = ad + d
	ae = Y
x:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bs = br ^ 106
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bs)
	af = 1
	ag = ae - af
	if ag != 0 {
		s = s + af
		ae = ag
		goto x
	}
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[bu].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[bx].(func(*base.Module, int32, int32, int32))(m, c, d, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	t = e + 16
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[bz].(func(*base.Module, int32, int32, int32))(m, c, t, bt)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[bB].(func(*base.Module, int32, int32))(m, t, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ah != 0 {
		goto y
	}
z:
	Fn9443(m, d)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bE != 0 {
		goto A
	}
	ai = c
B:
	Fn9443(m, ai)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l6 != 0 {
		goto C
	}
	k = Fn9493(m, C, 2, 24)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	aj = k + 16
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ak != 0 {
		goto D
	}
g:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+bN<<1))) = uint8(bO)
	Fn9443(m, e)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto b
k:
	Fn9538(m, 2, 8540610, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
l:
	G = Fn9498(m, 1, n+F)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = 1
	I = n - G&(n-H)
	J = G + I
	*(*uint8)(unsafe.Add(a, uint32(J-H))) = uint8(I)
	c = J
	goto m
n:
	base.MemoryFill(m, d, int32(0), h)
	goto o
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[aB].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[aD].(func(*base.Module, int32, int32, int32))(m, c, l4, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[aF].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = aH
	goto d
q:
	w = N
E:
	i = w + d
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	o = 54
	aJ = aI ^ o
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aJ)
	O = i + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aL = aK ^ o
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aL)
	P = i + 2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aN = aM ^ o
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aN)
	Q = i + 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aP = aO ^ o
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aP)
	x = w + 4
	if f&-4 != x {
		w = x
		goto E
	}
	if L == 0 {
		goto e
	}
	R = x
	goto r
F:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[bh].(func(*base.Module, int32, int32))(m, e+16, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto u
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[aS].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[aV].(func(*base.Module, int32, int32, int32))(m, c, d, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	y = Fn9240(m, l, g, 1024)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 < y {
		goto G
	}
	W = y
H:
	a1 = Fn9235(m, l, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if 0 <= W {
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a3 != 0 {
		goto I
	}
	X = c
J:
	Fn9443(m, X)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
G:
	V = y
K:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[aY].(func(*base.Module, int32, int32, int32))(m, c, g, V)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	z = Fn9240(m, l, g, 1024)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if 0 < z {
		V = z
		goto K
	}
	W = z
	goto H
I:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	X = c - a4
	goto J
v:
	A = Z
L:
	j = A + d
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = 106
	bk = bj ^ r
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bk)
	aa = j + 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bm = bl ^ r
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bm)
	ab = j + 2
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bo = bn ^ r
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bo)
	ac = j + 3
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bq = bp ^ r
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bq)
	B = A + 4
	if q&-4 != B {
		A = B
		goto L
	}
	if Y == 0 {
		goto f
	}
	ad = B
	goto w
y:
	base.MemoryFill(m, d, int32(0), ah)
	goto z
A:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	ai = c - bF
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(t+C))) = uint8(bH)
	goto b
D:
	u = aj
	v = t
	al = ak
M:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bJ)>>4))+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bK)
	D = 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL&15)+uint32(_consts[38]))))
	*(*uint8)(unsafe.Add(a, uint32(u+D))) = uint8(bM)
	am = al - D
	if am != 0 {
		u = u + 2
		v = v + D
		al = am
		goto M
	}
	goto g
	goto g
}
func Fn2602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, aP, c, aQ, aR, X, aS, Y, aT, Z, aU, aV, z, aW, aX, aa int32
	var ab, aY, ac, ad, ae, af, ag, ah, aZ, A, a0, b, ai, a1, a2, aj int32
	var ak, al, am, an, B, f, a3, j, a4, a5, a6, a7, ao, a8, C, ap int32
	var a9, ba, bb, D, g, aq, bc, q, bd, ar, h, be, bf, as, E, F int32
	var bg, bh, k, bi, l, r, bj, at, au, av, aw, ax, s, t, ay, u int32
	var bk, az, v, bl, aA, G, aB, bm, bn, bo, bp, aC, bq, aD, H, I int32
	var w, J, K, aE, L, aF, br, N, O, P, aG, aH, aI, Q, aJ, R int32
	var aK, aL, bs, S, bt, n, bu, d, bv, bw, x, bx, i, by, bz, bA int32
	var bB, o, bC, bD, bE, bF, bG, e, bH, bI, y, bJ, bK, bL, bM, bN int32
	var aM, aN, T, U, V, W, bO int32
	var aO, bP, bQ, bR int64
	_, _ = a5, bJ
	p = 0
	aP = m.G0
	c = aP - 48
	m.G0 = c
	Fn2376(m, p)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aR != 3 {
		goto r
	}
	Y = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 6 {
		goto s
	}
	Z = 1
	aU = Fn9547(m, Y, Z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		aM = Z
		aN = Y
		goto j
	}
s:
	z = l0 - -64
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aW == 6 {
		goto t
	}
	aa = 2
	ab = Fn9547(m, z, aa)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ab == 0 {
		aM = aa
		aN = z
		goto j
	}
	ac = ab
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 3 {
		A = 1
		goto k
	}
	ae = 2
	if ad != ae {
		goto v
	}
	A = 0
k:
	Fn25605(m, c+8, ac+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b = c + 44
	ai = c + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	switch a1 {
	case 0:
		al = 9357320
		goto l
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	m.G0 = c + 48
	return
e:
	Fn9530(m, W, T, 0, V, U)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto d
r:
	X = 3
	Fn9529(m, X, X)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = p
	U = p
	V = p
	W = 1
	goto e
j:
	T = aM
	U = aN
	V = 4
	W = 9
	goto e
t:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	ac = aX
	goto u
y:
	A = base.B2i32(ah != 0)
	goto k
v:
	af = 3
	ag = l0 + 80
	ah = Fn9550(m, ag, af)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if ah != 2 {
		goto y
	}
	T = af
	U = ag
	V = ae
	W = 9
	goto e
f:
	bJ = Fn25590(m, c+8)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if y == 0 {
		goto z
	}
	Fn2430(m, y, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
m:
	an = 0
	B = m.G0
	f = B + -64
	m.G0 = f
	Fn25639(m, B+-56, am, 1, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	j = Fn26872(m, 0, 9000243, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn26859(m, j, 9000469, j, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = Fn26859(m, j, a7, 0, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		D = C
		g = ao
		goto n
	}
	if C != 2 {
		D = C
		g = ao
		goto n
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	a9 = Fn26859(m, j, 9205710, ap, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	D = bb
	g = a9
n:
	if 0 < D {
		d = an
		goto c
	}
	aq = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if bc <= aq {
		goto A
	}
	ar = aq
B:
	h = ar
C:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < be {
		d = h
		goto c
	}
	if g == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+108))
	as = bf
E:
	if as <= 0 {
		goto g
	}
	E = an
F:
	F = Fn26849(m, g, E, B+-60, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = Fn25472(m, bh+1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if k == 0 {
		goto G
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l <= 0 {
		goto o
	}
	if l&1 != 0 {
		goto H
	}
	av = F
	aw = k
	ax = l
I:
	if l == 1 {
		goto o
	}
	s = av
	t = aw
	ay = ax + 2
J:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32(u) <= 127 {
		goto K
	}
L:
	az = 0
M:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(az)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if uint32(v) <= 127 {
		goto N
	}
O:
	aA = 0
P:
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(aA)
	G = 2
	aB = ay - G
	if G < aB {
		s = s + 4
		t = t + G
		ay = aB
		goto J
	}
o:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(k+bm))) = uint8(bn)
	Fn26482(m, h, k, 1, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < bp {
		goto g
	}
	aC = E + 1
	if g == 0 {
		goto Q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+108))
	aD = bq
R:
	if aC < aD {
		E = aC
		goto F
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 0 {
		n = H
		goto b
	}
	if 0 < H {
		n = H
		goto b
	}
	I = 23943312
	w = 17
S:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = Fn28022(m, J)
	a = m.M
	if h == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aE == 0 {
		goto h
	}
	L = aE
T:
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	br = Fn28022(m, aF)
	a = m.M
	if br != K {
		goto p
	}
	N = 0
	if K == N {
		R = N
		goto q
	}
	O = J
	P = aF
	aG = K
U:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aH == aI {
		goto V
	}
	R = aH - aI
q:
	if R != 0 {
		goto p
	}
	aL = 1
W:
	if aL == 0 {
		goto X
	}
	if w == 0 {
		goto Y
	}
Z:
	I = I + 4
	w = w - 1
	goto S
l:
	am = al
	goto m
w:
	al = c + 27
	goto l
x:
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if aj != 0 {
		goto aa
	}
	ak = 9357320
ab:
	am = ak
	goto m
aa:
	ak = aj
	goto ab
c:
	Fn26834(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn26834(m, j)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	x = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if x < bx {
		o = x
		goto i
	}
	if d == 0 {
		o = x
		goto i
	}
	i = Fn25472(m, 28)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if i == 0 {
		goto ac
	}
	if d != 0 {
		goto ad
	}
ae:
	bP = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bP
	bB = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bB
	bQ = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	o = i
i:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bC != 0 {
		goto af
	}
ag:
	m.G0 = f - -64
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < bF {
		goto ah
	}
	e = Fn25472(m, 112)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if e != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	y = 0
	goto f
A:
	q = Fn25472(m, 16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if q != 0 {
		aO = 0
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = aO
		*(*int64)(unsafe.Add(a, uint32(q))) = aO
		ar = q
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	h = 0
	goto C
D:
	as = 0
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	goto g
H:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32(r) <= 127 {
		goto aj
	}
ak:
	at = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(at)
	au = 1
	av = F + 2
	aw = k + au
	ax = l - au
	goto I
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[43])))
	if int32(uint32(bj)>>(uint(r)%32))&1 != 0 {
		at = r
		goto al
	}
	goto ak
K:
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[43])))
	if int32(uint32(bk)>>(uint(u)%32))&1 != 0 {
		az = u
		goto M
	}
	goto L
N:
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[43])))
	if int32(uint32(bl)>>(uint(v)%32))&1 != 0 {
		aA = v
		goto P
	}
	goto O
Q:
	aD = 0
	goto R
b:
	if n <= 0 {
		d = h
		goto c
	}
	Fn26483(m, h)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = 0
	goto c
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	n = bt
	goto b
h:
	aL = 0
	goto W
p:
	aK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aK != 0 {
		L = aK
		goto T
	}
	goto h
V:
	Q = 1
	aJ = aG - Q
	if aJ != 0 {
		O = O + Q
		P = P + Q
		aG = aJ
		goto U
	}
	R = N
	goto q
X:
	Fn26482(m, h, J, 0, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < S {
		n = S
		goto b
	}
	if w != 0 {
		goto Z
	}
	n = S
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	Fn26483(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	o = x
	goto i
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	goto ae
af:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn25474(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto ag
ah:
	Fn26426(m, o)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	y = 0
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 32
	bI = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = e + 68
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(e))) = 24330084
	y = e
	goto f
z:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn2381(m, bL, 8880339)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, x, y, ai, o, z, aj, A, B, C, D, ak, al, am, an, E int32
	var F, G, ao, H, I, J, K, p, b, e, L, i, N, ap, j, c int32
	var q, f, d, O, aq, P, ar, r, Q, R, S, as, at, au, T, av int32
	var U, k, s, l, V, t, u, n, W, X, Y, Z, aw, ax, ay, g int32
	var aa, ab, ac, ad, az, aA, aB, aC, v, ae, af, ag, ah, aD, aE, aF int32
	var aG, w int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto g
	}
h:
	H = h
	I = h
	J = h
	K = 0
i:
	p = K
	b = H
	e = I
	L = x
	i = J
d:
	if p == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	V = L & 255
	if uint32(V) < 160 {
		goto k
	}
	t = 193
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	if uint32(l) < 127 {
		goto m
	}
	u = 65
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	n = base.I32_extend8_s(l)
	if n < -3 {
		goto e
	}
	if 192 < uint32((l-127)&255) {
		goto e
	}
	if 0 <= n {
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(i) < uint32(X+b) {
		goto r
	}
	Z = X << 2
	if Z != 0 {
		goto s
	}
t:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax + ay
a:
	p = 0
	goto d
b:
	return w
u:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(an) {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(G) <= uint32(F) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = F
	I = ao
	J = G
	K = 1
	goto i
g:
	y = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if ai != y {
		goto u
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(o)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == o {
		w = y
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aj) < uint32(A+B) {
		goto x
	}
	D = A << 2
	if D != 0 {
		goto y
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al + am
	goto h
x:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(C)
	return 15
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ak+B<<2, z, D)
	goto z
v:
	E = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	w = E
	goto b
w:
	return 15
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(N) {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = N
	c = ap
B:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(c) {
		w = 15
		goto b
	}
	f = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(d) <= 128 {
		goto C
	}
	if uint32((d+95)&255) <= 62 {
		goto D
	}
	r = d & 255
	if uint32(r) < 160 {
		goto c
	}
	if r == 224 {
		goto c
	}
	if r == 252 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(q) < uint32(R+c) {
		goto F
	}
	S = R << 2
	if S != 0 {
		goto G
	}
H:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = at + au
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = av
	s = T
f:
	if uint32(k) < uint32(l2) {
		j = k
		c = s
		goto B
	}
	return 0
A:
	return 0
C:
	O = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aq+c<<2))) = d
	k = f
	s = O
	goto f
D:
	P = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ar+c<<2))) = d + 65216
	k = f
	s = P
	goto f
c:
	if uint32(l2) <= uint32(f) {
		goto I
	}
	p = 1
	b = c
	e = f
	L = d
	i = q
	goto d
E:
	return 1
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	return 15
G:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, as+c<<2, Q, S)
	goto H
I:
	U = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	return U
k:
	t = 129
	goto l
m:
	u = 64
	goto n
e:
	g = l - u + (V-t)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if 11104 <= uint32(g) {
		goto J
	}
	if uint32(g-8836) <= 1879 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	if v == 2097151 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aG+b<<2))) = v
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto p
q:
	return 1
r:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Y)
	return 15
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aw+b<<2, W, Z)
	goto t
J:
	if 0 <= n {
		goto M
	}
N:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(i) < uint32(ab+b) {
		goto P
	}
	ad = ab << 2
	if ad != 0 {
		goto Q
	}
R:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA + aB
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto N
O:
	return 1
P:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ac
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ac)
	return 15
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, az+b<<2, aa, ad)
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aC+b<<2))) = g + 48508
	goto a
L:
	if 0 <= n {
		goto S
	}
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(i) < uint32(af+b) {
		goto V
	}
	ah = af << 2
	if ah != 0 {
		goto W
	}
X:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE + aF
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto T
U:
	return 1
V:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ag
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ag)
	return 15
W:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aD+b<<2, ae, ah)
	goto X
}
func Fn3792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, j, p, q, b, E, F, G, H, I, J, K, L, k, N int32
	var O, P, Q, r, R, s, h, e, S, T, U, V, t, g, u, v int32
	var l, W, X, Y, Z, w, aa, ab, ac, ad, x, ae, af, ag, ah, n int32
	var ai, aj, ak, al, am, an, ao, ap, y, i, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, o, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var z, d, aL, aM, aN, aO, A, aP, aQ, aR, B, aS, aT, aU, c, f int32
	var aV int32
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto m
	}
	j = l0 - 66
	p = l0 & -3
	q = l0 + -64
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
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, 165, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 <= G {
		goto d
	}
	f = -1
e:
	aV = m.G0
	m.G0 = aV + 32
	return f
m:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = c
	goto e
d:
	c = 0
	goto b
h:
	if uint32(l0) <= 127 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto v
	}
	B = -1
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aT = m.T0[A].(func(*base.Module, int32, int32) int32)(m, B, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < 0 {
		c = B
		goto b
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	goto d
w:
	if p == 64 {
		goto x
	}
	z = 144
y:
	d = z
	goto c
z:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))))
	d = aK
	goto c
s:
	d = 0
	goto c
r:
	if base.B2i32(uint32(j) < 9)&int32(base.Ui32(int32(449))>>(uint(j)%32)) != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	o = -1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, o, aC)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE < 0 {
		c = o
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, 40, aG)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 <= aI {
		goto f
	}
	c = o
	goto b
q:
	if int32(1)<<(uint(q)%32)&21 != 0 {
		goto A
	}
	y = 1
B:
	if y == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	i = -1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, i, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 0 {
		c = i
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, 36, au)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		c = i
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
	c = i
	goto b
p:
	if p == 64 {
		goto C
	}
	if base.B2i32(l0 != 40) == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	n = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, n, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak < 0 {
		c = n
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
	if 0 <= ao {
		goto f
	}
	c = n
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
	x = -1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, x, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 <= ag {
		goto f
	}
	c = x
	goto b
n:
	r = b & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = r
	if uint32(l0-33) <= 93 {
		goto G
	}
	w = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, w, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 <= ac {
		goto d
	}
	c = w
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
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 8254, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 <= K {
		goto d
	}
	f = -1
	goto e
a:
	return 0
j:
	k = l0 - 33
	if 62 < uint32(k) {
		goto k
	}
	if b != 32 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0+65344, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 <= P {
		goto d
	}
	f = -1
	goto e
k:
	if b != 128 {
		goto H
	}
	if 118 < uint32(k) {
		goto h
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = b + 1
	goto c
H:
	if 118 < uint32(k) {
		goto h
	}
	if b == 144 {
		goto I
	}
	goto h
G:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + R*94
	h = s - 3135
	if r == 128 {
		goto J
	}
	if uint32(h) <= 7210 {
		goto K
	}
L:
	l = -1
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 <= Y {
		goto d
	}
	f = -1
	goto e
J:
	e = s - 3102
	if uint32(e-1161) <= 93 {
		goto M
	}
	if uint32(h) <= 7807 {
		goto N
	}
	if uint32(e-8305) <= 375 {
		goto O
	}
	if uint32(e-10749) <= 387 {
		goto P
	}
	if uint32(e-8869) < 1880 {
		goto Q
	}
	t = 0
R:
	g = t
g:
	if g <= 0 {
		goto S
	}
	u = g
T:
	l = u
	goto l
M:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[46]))))
	g = S
	goto g
N:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[47]))))
	g = T
	goto g
O:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[48]))))
	g = U
	goto g
P:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[49]))))
	g = V
	goto g
Q:
	t = e + 48475
	goto R
S:
	u = -1
	goto T
K:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[50]))))
	if v != 0 {
		l = v
		goto l
	}
	goto L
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
	y = base.B2i32(4 < uint32(q))
	goto B
x:
	z = 128
	goto y
u:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l0, aL)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 0 <= aN {
		goto d
	}
	f = -1
	goto e
v:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0+65216, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if 0 <= aQ {
		goto d
	}
	f = -1
	goto e
}
func Fn4461(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, ad, b, ae, af, ag, y, c, ah, ai, aj, ak, al, am, an, z int32
	var i, ao, A, ap, aq, ar, j, as, B, at, f, au, C, av, aw, ax int32
	var D, E, F, ay, az, G, aA, aB, H, aC, aD, aE, aF, I, aG, aH int32
	var J, aI, aJ, d, aK, K, aL, L, aM, aN, N, aO, aP, aQ, e, aR int32
	var aS, aT, aU, aV, O, aW, P, Q, aX, q, aY, aZ, a0, a1, a2, r int32
	var a3, a4, a5, R, a6, S, T, a7, U, a8, a9, ba, bb, bc, bd, V int32
	var be, g, W, bf, X, k, Y, l, bg, s, bh, t, bi, bj, Z, bk int32
	var aa, u, bl, v, bm, ab, bn, w, bo, n, bp, bq, o, ac, p, br int32
	var x, bs, bt, bu, bv int32
	_, _, _, _, _ = aC, aI, a4, a8, bp
	h = 0
	ad = m.G0
	b = ad - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+80))) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b+76))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 140
	af = Fn9565(m, ae, 9288616, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(y-8)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ah == 0 {
		goto j
	}
	al = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(al)
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if an != 0 {
		goto k
	}
l:
	j = c + 32
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	B = 0
	at = *(*int32)(unsafe.Add(a, _consts[37]))
	f = Fn9269(m, as, 8992232, B, B, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F != 0 {
		goto n
	}
	if D != 0 {
		goto o
	}
	I = 9
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	aG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH != 0 {
		goto q
	}
	J = 9069404
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	aI = Fn11852(m, b+100, 0, 9262403, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
s:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	K = Fn27163(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if K != 0 {
		goto t
	}
u:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = Fn27164(m, aP, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9443(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	if e == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	O = aV
x:
	if O != 4 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn27143(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	P = 0
	Q = Fn9249(m, f, P, P, b+96)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if Q != 0 {
		goto y
	}
z:
	U = 3
	a8 = Fn9235(m, f, U)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = Fn27166(m, ba, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 1 {
		goto A
	}
	v = 0
	Fn4470(m, c, v, 7, v, v, 8979600, 912)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = 2
	bn = Fn28015(m, j, 9211274)
	a = m.M
	if bn == 0 {
		n = ab
		goto c
	}
	w = ab
e:
	Fn4332(m, c, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	n = w
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b + 144
	return
a:
	return
j:
	ai = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
k:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = z
	i = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	A = ao - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A == z {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aq&-1008 != 0 {
		goto f
	}
	Fn11215(m, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto l
B:
	Fn11600(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
m:
	C = 0
	Fn4470(m, c, C, 7, C, 8834063, 8979600, 866)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn28015(m, j, 9211274)
	a = m.M
	if aw != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	Fn4332(m, c, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto D
n:
	if D != 0 {
		goto E
	}
	G = 9
F:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB != 0 {
		goto G
	}
	H = 9069404
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	aC = Fn11852(m, b+100, 0, 9262457, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto s
E:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+132))
	az = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	G = az
	goto F
G:
	H = aA
	goto H
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	I = aF
	goto p
q:
	J = aG
	goto r
t:
	L = K
I:
	Fn27143(m, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	N = Fn27163(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if N != 0 {
		L = N
		goto I
	}
	goto u
d:
	bp = Fn9235(m, f, 3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	o = 0
	if e == o {
		x = o
		goto g
	}
	ac = e + 132
J:
	p = *(*int32)(unsafe.Add(a, uint32(ac)))
	if p == 0 {
		x = o
		goto g
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(p)+4)))
	if 67 != br {
		ac = p
		goto J
	}
	x = p + 5
g:
	Fn4470(m, c, o, 7, x, 0, 8979600, 929)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn27143(m, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn28015(m, j, 9211274)
	a = m.M
	if bu != 0 {
		goto K
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 0 {
	}
	goto d
w:
	O = 7
	goto x
y:
	q = Q
L:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = Fn27174(m, aY, q, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn9443(m, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a0 != 1 {
		goto M
	}
	S = 0
	T = Fn9249(m, f, S, S, b+96)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if T != 0 {
		q = T
		goto L
	}
	goto z
M:
	r = 0
	Fn4470(m, c, r, 7, r, r, 8979600, 902)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9235(m, f, 3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	R = 2
	a6 = Fn28015(m, j, 9211274)
	a = m.M
	if a6 != 0 {
		w = R
		goto e
	}
	n = R
	goto c
A:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	V = Fn27163(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if V != 0 {
		goto N
	}
	u = U
O:
	bl = Fn28015(m, j, 9211274)
	a = m.M
	if bl == 0 {
		n = u
		goto c
	}
	w = u
	goto e
N:
	g = V
	W = 0
P:
	if g == 0 {
		goto Q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+28))
	X = bf
R:
	if X != 1 {
		goto S
	}
	t = W
T:
	Fn27143(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = Fn27163(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if Z != 0 {
		g = Z
		W = t
		goto P
	}
	if t != 0 {
		goto U
	}
	aa = 3
V:
	u = aa
	goto O
Q:
	X = 7
	goto R
S:
	k = 0
	if g == k {
		s = k
		goto i
	}
	Y = g + 132
W:
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	if l == 0 {
		s = k
		goto i
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(l)+4)))
	if 67 != bg {
		Y = l
		goto W
	}
	s = l + 5
i:
	Fn4470(m, c, k, 7, s, 0, 8979600, 919)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	t = 1
	goto T
U:
	aa = 2
	goto V
K:
	Fn4332(m, c, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, H, ax, l, ay, n, e, az, aA, o, aB, I, aC, y, z int32
	var J, K, L, p, N, q, O, aD, A, aE, B, aF, aG, aH, aI, P int32
	var aJ, aK, aL, Q, R, S, aM, aN, r, T, U, C, V, aO, W, aP int32
	var aQ, X, aR, aS, aT, c, aU, Y, aV, aW, Z, aX, aa, aY, aZ, a0 int32
	var ab, a1, ac, a2, ad, ae, s, a3, a4, af, D, t, u, a5, a6, ag int32
	var a7, a8, g, a9, h, ba, v, E, ah, ai, aj, bb, ak, al, w, am int32
	var x, bc, bd, be, an, bf, ao, ap, aq, bg, bh, bi, f, bj, i, bk int32
	var bl, ar, bm, as, F, bn, at, bo, au, G, bp, bq, j, d, br, av int32
	var bs, bt, bu, bv, bw, bx, k int32
	var by, bz, bA, bB, bC int64
	_, _, _, _ = aX, a7, bd, bt
	aw = m.G0
	b = aw - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H&-2 != 2 {
		goto l
	}
	n = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 8 {
		goto m
	}
	A = e
n:
	if A != 0 {
		goto o
	}
	Fn9530(m, 9, 1, 0, 18, n)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
l:
	Fn9529(m, 2, 3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = 0
	Fn9530(m, 1, l, l, l, l)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto b
	}
a:
	return
h:
	if H == 2 {
		r = 0
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Q == 3 {
		r = 1
		goto d
	}
	if Q != 2 {
		goto p
	}
	r = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	U = T - 12
	C = *(*int32)(unsafe.Add(a, uint32(U)))
	if C == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W < 0 {
		goto r
	}
	if C == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = aQ
t:
	if X <= W {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn27183(m, aS, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	if r != 0 {
		goto w
	}
	aX = 25546784
	aa = 0
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aY&4 != 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, _consts[55]))
	a2 = *(*int32)(unsafe.Add(a, _consts[56]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+(a2|c)<<2)))
	if ad == -1 {
		D = aa
		goto e
	}
	ae = ad
y:
	s = ae + ac
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a3 != c {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if a4 != 0 {
		goto i
	}
	t = s
j:
	if t != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ag = 0
	a7 = Fn11745(m, b, 39, ag)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 39
	h = a9 + g
	by = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(h)+47)) = bC
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ba)
	v = c
	E = b + 16
	ah = ag
A:
	ai = 10
	aj = base.I32_div_u_s(v, ai)
	bb = v - aj*ai | 48
	*(*uint8)(unsafe.Add(a, uint32(E+30))) = uint8(bb)
	ak = 1
	al = E - ak
	w = ah + ak
	if 9 < uint32(v) {
		v = aj
		E = al
		ah = w
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = am + w
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(bc) <= uint32(x) {
		goto B
	}
	ao = am
	ap = g
C:
	if w != 0 {
		goto D
	}
E:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = x
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+x)+16)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(T-16)))
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn27164(m, bh, bi+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto F
	}
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	F = 2
	if f == as {
		k = F
		goto c
	}
	if f == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	at = bn
I:
	if at != 2 {
		goto J
	}
	au = 0
	G = Fn27188(m, f, au, au)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if G == 0 {
		goto K
	}
	j = Fn28022(m, G)
	a = m.M
	d = Fn9490(m, j&-8+24)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	av = d + 16
	if j != 0 {
		goto L
	}
M:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(j+av))) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	bt = Fn11310(m, 25546784, c, b+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn27143(m, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bw&64 != 0 {
		goto N
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
	k = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto b
o:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9530(m, 3, 1, aK+16, 0, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
f:
	B = l0 - -64
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aF == 4 {
		goto O
	}
	aH = Fn9553(m, B, b+12, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto h
	}
	P = 0
	Fn9530(m, 9, 2, P, P, B)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
m:
	if e == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if o == e {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aB&1 != 0 {
		goto P
	}
	L = o
Q:
	p = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(p == e)
	if p == e {
		q = N
		goto g
	}
	if p != 0 {
		L = p
		goto Q
	}
	q = N
g:
	O = q
R:
	if O != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, _consts[53]))
	A = aD
	goto n
P:
	I = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if I == 0 {
		goto S
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+288))
	y = aC
	z = I - 1
T:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	K = base.B2i32(J == e)
	if J == e {
		q = K
		goto g
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto T
	}
	q = K
	goto g
S:
	O = 0
	goto R
O:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	goto h
p:
	R = l0 + 80
	S = Fn9550(m, R, 3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if S != 2 {
		r = base.B2i32(S != 0)
		goto d
	}
	Fn9530(m, 9, 3, 0, 2, R)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
q:
	V = 0
	Fn11878(m, V, 8916769, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
r:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
s:
	X = 0
	goto t
u:
	Fn9538(m, 2, 8482156, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	if !(c < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		goto b
	}
	Y = Fn11718(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aW&64 != 0 {
		goto U
	}
	Z = 262
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto b
U:
	Z = 6
	goto V
e:
	t = D
	goto j
x:
	aZ = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(c) < uint32(aZ) {
		goto W
	}
X:
	t = 0
	goto j
W:
	a0 = *(*int32)(unsafe.Add(a, _consts[55]))
	ab = a0 + c<<4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if a1 != 0 {
		D = ab
		goto e
	}
	goto X
Y:
	D = aa
	goto e
i:
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if af != -1 {
		ae = af
		goto y
	}
	goto Y
z:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if a5&64 == 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = a6 + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
B:
	bd = Fn11745(m, b, x, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = bf
	ap = an
	goto C
D:
	base.MemoryCopy(m, ao+ap+16, al+31, w)
	goto E
F:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bk&64 != 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = bl - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto k
	}
	Fn9443(m, i)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto G
H:
	at = 7
	goto I
J:
	Fn27143(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = F
	goto c
K:
	Fn27143(m, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	k = F
	goto c
L:
	base.MemoryCopy(m, av, G, j)
	goto M
N:
	k = 6
	goto c
}
func Fn4682(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, c, G, am, k, an, l, e, ao, ap, n, aq, H, ar, v, w int32
	var I, J, K, o, L, p, N, as, x, at, au, av, q, aw, O, ax int32
	var ay, P, r, az, aA, aB, s, t, aC, aD, y, aE, aF, aG, aH, Q int32
	var aI, aJ, aK, aL, aM, aN, g, R, aO, aP, aQ, S, aR, f, aS, b int32
	var aT, aU, aV, aW, aX, aY, T, aZ, a0, z, a1, U, a2, V, a3, a4 int32
	var A, W, B, a5, C, a6, a7, X, a8, Y, Z, aa, ab, a9, ba, bb int32
	var ac, bc, bd, be, D, bf, E, bg, F, bh, bi, bj, u, ad, bk, ae int32
	var af, bl, bm, ag, ah, j, d, bn, h, bo, bp, ai, bq, i, br, aj int32
	var bs, ak int32
	var bt int64
	_, _, _ = aZ, a6, bh
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 512
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-5) <= 4294967293 {
		goto k
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[63]))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao == 8 {
		goto l
	}
	x = e
m:
	if x == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn9530(m, 3, 1, au+16, 0, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
k:
	Fn9529(m, 3, 4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = 0
	Fn9530(m, 1, k, k, k, k)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto b
	}
a:
	return
e:
	q = l0 - -64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw != 6 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P != 0 {
		r = P
		goto h
	}
	s = 0
p:
	t = l0 + 80
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aC != 7 {
		goto q
	}
	if G == 3 {
		goto f
	}
	y = l0 + 96
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aE == 4 {
		goto r
	}
	aG = Fn9553(m, y, c+12, 4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto f
	}
	Q = 0
	Fn9530(m, 9, 4, Q, Q, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	if e == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if n == e {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aq&1 != 0 {
		goto s
	}
	K = n
t:
	o = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(o == e)
	if o == e {
		p = L
		goto g
	}
	if o != 0 {
		K = o
		goto t
	}
	p = L
g:
	N = p
u:
	if N != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[63]))
	x = as
	goto m
s:
	H = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if H == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+288))
	v = ar
	w = H - 1
w:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	J = base.B2i32(I == e)
	if I == e {
		p = J
		goto g
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto w
	}
	p = J
	goto g
v:
	N = 0
	goto u
n:
	Fn9530(m, 9, 1, 0, 18, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
h:
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aA = Fn28022(m, r+16)
	a = m.M
	if az == aA {
		s = r
		goto p
	}
	Fn9530(m, 9, 2, 0, 16, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
o:
	O = Fn9547(m, q, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if O != 0 {
		r = O
		goto h
	}
	Fn9530(m, 9, 2, 0, 16, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
q:
	Fn9530(m, 9, 3, 0, 6, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aJ == 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL&-6917 != 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	g = *(*int32)(unsafe.Add(a, uint32(aN-16)))
	if g == 0 {
		goto z
	}
	aP = Fn4675(m, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto A
	}
B:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = m.G0
	b = aS - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if aU == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if f&4352 != 0 {
		T = t
		goto i
	}
	aV = Fn11261(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aX = Fn4672(m, g, s, t, b+16, f&4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != -1 {
		T = b + 16
		goto i
	}
	j = 1
	d = -1
d:
	Fn11805(m, b+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f&2048 == 0 {
		goto j
	}
	if j != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	i = d
c:
	m.G0 = b + 32
	if i == -1 {
		goto D
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if br&8 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
r:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	goto f
x:
	Fn9543(m, 2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
y:
	Fn9538(m, 4, 9096900, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
z:
	R = 0
	Fn11878(m, R, 8916859, R)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
A:
	S = 0
	Fn8929(m, S, 8, 8654617, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto B
C:
	i = -1
	goto c
i:
	aZ = Fn11745(m, b+8, 12, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 12
	U = z + a1
	bt = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = bt
	a2 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = a2
	V = -1
	a3 = Fn4677(m, b+8, g, s)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == -1 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = W + 7
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(B) < uint32(a5) {
		Y = A
		Z = W
		aa = B
		goto H
	}
	C = B
I:
	a6 = Fn11745(m, b+8, C, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = X
	Z = a8
	aa = C
H:
	ab = Y + Z
	a9 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(ab)+19)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = aa
	ac = 1
	bc = *(*int32)(unsafe.Add(a, uint32(T)))
	bd = Fn4680(m, g, b+8, bc, ac, 9296553, 5, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		j = ac
		d = V
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == 0 {
		goto J
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bf + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(E) < uint32(bg) {
		u = E
		ad = D
		goto K
	}
	F = E
L:
	bh = Fn11745(m, b+8, F, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = F
	ad = bj
K:
	bk = 59
	*(*uint8)(unsafe.Add(a, uint32(u+ad+15))) = uint8(bk)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = u
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(u+ae)+16)) = uint8(af)
	if f&512 != 0 {
		goto M
	}
N:
	ag = f & 2048
	if ag != 0 {
		goto O
	}
	ah = -1
P:
	j = base.B2i32(ag == 0)
	d = ah
	goto d
F:
	j = 1
	d = V
	goto d
G:
	C = 7
	goto I
J:
	F = 1
	goto L
M:
	bl = Fn4678(m, b+8, g, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		j = af
		d = 0
		goto d
	}
	goto N
O:
	ah = 0
	goto P
j:
	if h == 0 {
		i = d
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bo&64 != 0 {
		i = d
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = bp - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		i = d
		goto c
	}
	Fn9443(m, h)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	i = d
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bs&64 != 0 {
		goto Q
	}
	ak = 262
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak
	goto b
Q:
	ak = 6
	goto R
}
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, as, b, at, F, h, au, av, aw, l, G, ax, ay, az, H, aA int32
	var aB, aC, aD, i, c, aE, n, aF, aG, aH, aI, aJ, I, J, o, p int32
	var K, aK, L, aL, N, q, O, r, aM, aN, P, aO, Q, f, aP, s int32
	var aQ, aR, aS, aT, aU, aV, aW, R, e, d, aX, aY, S, T, U, aZ int32
	var a0, a1, a2, a3, a4, t, V, a5, j, W, a6, X, a7, Y, a8, u int32
	var v, w, Z, aa, ab, x, ac, y, a9, ad, ba, bb, bc, bd, be, bf int32
	var ae, af, ag, bg, k, ah, bh, ai, bi, aj, bj, z, A, B, ak, al int32
	var am, C, an, D, bk, ao, bl, bm, bn, bo, bp, bq, ap, aq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, ar, bA, bB, bC, bD, bE, bF, bG, g int32
	_, _ = bs, by
	E = 0
	as = m.G0
	b = as - 128
	m.G0 = b
	at = Fn28022(m, l1)
	a = m.M
	F = 2
	h = Fn4841(m, l1, at, E, F, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = 0
	G = Fn4882(m, h+16, aw, l, l, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	H = az - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto h
	}
	Fn9443(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if aB != 1 {
		goto i
	}
	if G != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9222(m, l0, l3, l2, 37, 8929233, b+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	g = 0
b:
	m.G0 = b + 128
	return g
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9222(m, l0, l3, l2, 16, 8439904, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = E
	goto b
f:
	Fn7985(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	g = 1
	goto b
i:
	i = 0
	c = Fn4858(m, l0, l3, l1, 8425811, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c == 0 {
		g = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aF == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aG != 0 {
		goto q
	}
j:
	Fn7985(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn9222(m, l0, l3, l2, 61, 9280347, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	g = i
	goto b
o:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+228)))
	if aC&128 != 0 {
		goto i
	}
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aJ == 4 {
		goto r
	}
s:
	Fn7985(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	Fn9222(m, l0, l3, l2, 44, 9280168, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	g = i
	goto b
t:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = 0
	f = Fn4882(m, P+16, aO, Q, Q, b+124)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f == 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	R = 1
	e = aW - R
	d = Fn4884(m, f, s+17, e, 2, b+124, R)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if d == 0 {
		goto v
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	if t&4 != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if V != 0 {
		goto w
	}
x:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if ag == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+96))
	k = bg + 20
	ah = ag * 24
y:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k-12))))
	if bh == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if uint32(bi) < uint32(e) {
		goto c
	}
	aj = ai + 16
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = 0
	if e == z {
		D = z
		goto k
	}
	A = aj
	B = bj + 17
	ak = e
z:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if al == am {
		goto A
	}
	D = al - am
k:
	if D != 0 {
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e+aj))))
	if bk != 47 {
		goto c
	}
	ao = 0
	Fn9222(m, l0, l3, l2, 27, 8391049, ao)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	if bm&32 != 0 {
		goto B
	}
C:
	Fn7985(m, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = ao
	goto b
r:
	I = n + 16
	J = 8621488
	if I == J {
		goto D
	}
	o = I
	p = J
	K = 4
E:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[69]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[69]))))
	if L == N {
		goto F
	}
	r = L - N
l:
	if r == 0 {
		goto t
	}
	goto s
D:
	r = 0
	goto l
G:
	r = 0
	goto l
F:
	q = 1
	O = K - q
	if O != 0 {
		o = o + q
		p = p + q
		K = O
		goto E
	}
	goto G
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 17
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	Fn9222(m, l0, l3, l2, 27, 8572796, b+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9443(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	g = i
	goto b
v:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = aY + 17
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if U != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	Fn9222(m, l0, l3, l2, 16, 8439729, b - -64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	Fn9222(m, l0, l3, l2, 27, 8579919, b+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9443(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto e
g:
	if t&32 != 0 {
		goto I
	}
	bx = t | 6
	*(*uint16)(unsafe.Add(a, uint32(d)+106)) = uint16(bx)
	by = Fn4823(m, f, b+124)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	Fn9222(m, l0, l3, l2, 27, 8580037, b+96)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9443(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto e
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	j = a5 + 20
	W = V * 24
J:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j-12))))
	if a6 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if uint32(a7) < uint32(e) {
		goto d
	}
	Y = X + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = 0
	if e == u {
		y = u
		goto m
	}
	v = Y
	w = a8 + 17
	Z = e
K:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aa == ab {
		goto L
	}
	y = aa - ab
m:
	if y != 0 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+Y))))
	if a9 != 47 {
		goto d
	}
	ad = 0
	Fn9222(m, l0, l3, l2, 27, 8391049, ad)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	if bb&32 != 0 {
		goto M
	}
N:
	Fn7985(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = ad
	goto b
d:
	ae = 24
	af = W - ae
	if af != 0 {
		j = j + ae
		W = af
		goto J
	}
	goto x
L:
	x = 1
	ac = Z - x
	if ac != 0 {
		v = v + x
		w = w + x
		Z = ac
		goto K
	}
	y = u
	goto m
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Fn9443(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto N
c:
	ap = 24
	aq = ah - ap
	if aq != 0 {
		k = k + ap
		ah = aq
		goto y
	}
	goto g
A:
	C = 1
	an = ak - C
	if an != 0 {
		A = A + C
		B = B + C
		ak = an
		goto z
	}
	D = z
	goto k
B:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Fn9443(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto C
I:
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bs = Fn11318(m, f+80, br+17, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+48))
	Fn9443(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, af, b, t, v, ag, l, ah, w, x, ai, y, n, z, aj, ak int32
	var e, o, A, al, B, C, am, an, g, h, D, E, F, G, H, I int32
	var ao, J, K, L, p, q, r, s, ap, j, d, i, N, aq, ar, f int32
	var O, as, P, at, au, av, Q, R, aw, ax, ay, az, aA, aB, aC, aD int32
	var S, aE, T, aF, aG, U, aH, aI, aJ, V, W, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, X, aW, aX, k, Y, Z, aa, aY, u int32
	var ab, aZ, ac, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, ad, bk, ae, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by int32
	_, _, _, _, _, _, _, _, _, _, _, _ = at, aA, aC, aF, aI, aP, aT, a0, ba, bi, bq, bx
	c = 0
	af = m.G0
	b = af - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-4) <= 4294967292 {
		goto i
	}
	l = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 6 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if y != 0 {
		n = y
		goto f
	}
	e = 0
k:
	if t == 1 {
		goto l
	}
	o = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 6 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	g = c
	h = an
d:
	D = 0
	if t != 3 {
		j = D
		d = g
		i = h
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E == 3 {
		goto n
	}
	F = 2
	if E == F {
		j = D
		d = g
		i = h
		goto c
	}
	G = 3
	H = l0 + 80
	I = Fn9550(m, H, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if I != 2 {
		goto o
	}
	J = H
	K = F
	L = G
p:
	p = 9
	q = J
	r = K
	s = L
e:
	Fn9530(m, p, s, 0, r, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 272
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	f = N - ar
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = 0
	R = Fn9269(m, av+16, 8992232, 18, Q, Q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if R == 0 {
		goto r
	}
	aC = Fn9235(m, R, 3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == 0 {
		goto s
	}
	if 4096 <= uint32(S) {
		goto t
	}
	V = e + 16
	W = 0
	aK = Fn9266(m, V, W, b+128, W)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		goto u
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if aR&64 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aS = *(*int32)(unsafe.Add(a, _consts[70]))
	aT = Fn10008(m, aS, 0, 8396399, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
o:
	j = base.B2i32(I != 0)
	d = g
	i = h
	goto c
i:
	v = 1
	Fn9529(m, v, 3)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		p = v
		q = c
		r = c
		s = c
		goto e
	}
a:
	return
f:
	z = 16
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = Fn28022(m, n+z)
	a = m.M
	if aj == ak {
		e = n
		goto k
	}
	J = l
	K = z
	L = 1
	goto p
j:
	w = 1
	x = Fn9547(m, l, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto f
	}
	p = 9
	q = l
	r = 16
	s = w
	goto e
l:
	j = 0
	d = c
	i = c
	goto c
m:
	switch A - 1 {
	case 0:
		g = c
		h = c
		goto d
	default:
	case 6:
		goto v
	}
	B = 2
	C = Fn9547(m, o, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if C != 0 {
		g = c
		h = C
		goto d
	}
	p = 9
	q = o
	r = 27
	s = B
	goto e
v:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	g = al
	h = c
	goto d
n:
	j = 1
	d = g
	i = h
	goto c
q:
	as = *(*int32)(unsafe.Add(a, _consts[71]))
	P = 0
	at = Fn10008(m, as, P, 8490653, P)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
r:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, _consts[72]))
	aA = Fn10008(m, az, 0, 8882455, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
s:
	aE = *(*int32)(unsafe.Add(a, _consts[72]))
	T = 0
	aF = Fn10008(m, aE, T, 8737015, T)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
t:
	U = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + U
	aH = *(*int32)(unsafe.Add(a, _consts[72]))
	aI = Fn10008(m, aH, 0, 8698491, b+U)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
g:
	if d != 0 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = Fn4791(m, bk, i, e, j, b+124)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ae == -1 {
		goto x
	}
	if ae != 0 {
		goto h
	}
	if i == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[73]))
	bx = Fn10008(m, bw, 0, 9285162, b - -64)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
u:
	aM = Fn9265(m, V, 511, 1, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	aO = *(*int32)(unsafe.Add(a, _consts[70]))
	aP = Fn10008(m, aO, 0, 8656211, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
w:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aV == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if X != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = aX
	Y = X
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	switch Z {
	case 0:
		goto C
	default:
		u = k
		ab = Z
	case 10:
		goto D
	}
E:
	if ab&255 != 6 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = Fn4791(m, a2, a3, e, j, b+124)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 + 1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
C:
	ad = Y - 1
	if ad != 0 {
		k = k + (aW<<1&8 ^ 24)
		Y = ad
		goto B
	}
	goto A
D:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	u = aa + 8
	ab = aY
	goto E
F:
	aZ = *(*int32)(unsafe.Add(a, _consts[72]))
	ac = 0
	a0 = Fn10008(m, aZ, ac, 8783411, ac)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
H:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bh = *(*int32)(unsafe.Add(a, _consts[73]))
	bi = Fn10008(m, bh, 0, 9285162, b+96)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, _consts[73]))
	ba = Fn10008(m, a9, 0, 8576813, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9443(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
x:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[73]))
	bq = Fn10008(m, bp, 0, 8576813, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9443(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn5415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, a8, b, a9, ac, ba, bb, bc, v, ad, ae, C, af, bd, ag, k int32
	var ah, l, h, i, j, be, bf, q, ai, aj, ak, w, al, D, E, am int32
	var bg, an, bh, ao, F, ap, G, aq, bi, ar, as, H, I, at, bj, au int32
	var bk, av, J, aw, K, ax, bl, bm, L, ay, az, N, O, aA, bn, aB int32
	var bo, aC, P, aD, Q, bp, bq, br, bs, R, aE, aF, aG, S, T, aH int32
	var bt, aI, bu, aJ, U, aK, V, aL, bv, aM, aN, aO, aP, W, X, aQ int32
	var bw, aR, bx, aS, Y, aT, Z, aU, d, e, f, g, aV, aW, aX, aY int32
	var aa, r, x, y, z, A, aZ, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, a0, bK, bL, s, a1, a2, bM, bN, t, bO, bP, o, bQ int32
	var bR, a3, bS, a4, bT, a5, bU, bV, bW, u, a6, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, ab int32
	var a7, n, b6, b7, c, B int64
	p = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 60
	ac = -1
	ba = Fn9565(m, a9, 8994929, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == -1 {
		ab = ac
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = *(*int32)(unsafe.Add(a, uint32(bc)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if ad <= 0 {
		ab = ac
		goto d
	}
	a7 = -1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ae == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if af == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ag = 0
	k = -1
	n = a7
	ah = af
	l = p
	h = bd
	i = p
	j = p
o:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if be&4 != 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+20))
	q = bf
	ai = h + 24
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aj == 0 {
		d = k
		c = n
		e = l
		f = i
		g = j
		goto b
	}
	if q != 0 {
		goto r
	}
	if aj != 6 {
		d = k
		c = n
		e = l
		f = i
		g = j
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aE == 5 {
		goto s
	}
	aM = R
	aN = aE
t:
	if aN != 6 {
		d = k
		c = n
		e = l
		f = i
		g = j
		goto b
	}
	aO = aM + 16
	aP = 9121958
	if aO == aP {
		goto u
	}
	W = aO
	X = aP
	aQ = 6
v:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[69]))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[69]))))
	if aR == aS {
		goto w
	}
	Z = aR - aS
f:
	if Z != 0 {
		goto x
	}
	aU = 1
y:
	d = k
	c = n
	e = l
	f = aU
	g = j
b:
	aV = ah - 1
	if aV != 0 {
		ag = q
		k = d
		n = c
		ah = aV
		l = e
		h = ai
		i = f
		j = g
		goto o
	}
	if e == 0 {
		goto z
	}
	aX = 0
	if c != -1 {
		goto A
	}
	aY = aX
B:
	aa = aX
	r = d
	B = c
	x = e
	y = f
	z = g
	A = aY
g:
	if r == -1 {
		goto C
	}
	aZ = A + 2
D:
	Fn5445(m, b+80, ad+base.B2i32(y != 0)+z+aZ+4, 9078206, 6)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5485(m, b+80, bz, bA, l1, l4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5446(m, b+80, bC, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5446(m, b+80, bF, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5481(m, b+80, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if a0 != 0 {
		goto E
	}
F:
	if aa|base.B2i32(B == -1) == 0 {
		goto G
	}
H:
	if r != -1 {
		goto I
	}
J:
	if z != 0 {
		goto K
	}
L:
	if y != 0 {
		goto M
	}
h:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b5
	ab = 0
d:
	m.G0 = b + 96
	return ab
a:
	return 0
e:
	aa = 1
	r = -1
	B = a7
	x = p
	y = p
	z = p
	A = 0
	goto g
p:
	q = ag
	ai = h + 16
	goto q
r:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ak != 4 {
		L = ak
		goto i
	}
	w = q + 16
	al = 9111120
	if w == al {
		goto N
	}
	D = w
	E = al
	am = 4
O:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[69]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[69]))))
	if an == ao {
		goto P
	}
	G = an - ao
j:
	if G == 0 {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ar != 4 {
		L = ar
		goto i
	}
	as = 9114013
	if w == as {
		goto R
	}
	H = w
	I = as
	at = 4
S:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[69]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[69]))))
	if au == av {
		goto T
	}
	K = au - av
k:
	if K == 0 {
		goto U
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	L = bm
i:
	if L != 10 {
		d = k
		c = n
		e = l
		f = i
		g = j
		goto b
	}
	ay = q + 16
	az = 9024078
	if ay == az {
		goto V
	}
	N = ay
	O = az
	aA = 10
W:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[69]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[69]))))
	if aB == aC {
		goto X
	}
	Q = aB - aC
l:
	if Q != 0 {
		d = k
		c = n
		e = l
		f = i
		g = j
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bp == 4 {
		goto Y
	}
	br = Fn11642(m, h, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = br
	c = n
	e = l
	f = i
	g = j
	goto b
N:
	G = 0
	goto j
Z:
	G = 0
	goto j
P:
	F = 1
	ap = am - F
	if ap != 0 {
		D = D + F
		E = E + F
		am = ap
		goto O
	}
	goto Z
Q:
	aq = 9111120
	b6 = Fn5416(m, aq, h)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = k
	c = b6
	e = aq
	f = i
	g = j
	goto b
R:
	K = 0
	goto k
aa:
	K = 0
	goto k
T:
	J = 1
	aw = at - J
	if aw != 0 {
		H = H + J
		I = I + J
		at = aw
		goto S
	}
	goto aa
U:
	ax = 9114013
	b7 = Fn5416(m, ax, h)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = k
	c = b7
	e = ax
	f = i
	g = j
	goto b
V:
	Q = 0
	goto l
ab:
	Q = 0
	goto l
X:
	P = 1
	aD = aA - P
	if aD != 0 {
		N = N + P
		O = O + P
		aA = aD
		goto W
	}
	goto ab
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	d = bq
	c = n
	e = l
	f = i
	g = j
	goto b
s:
	aF = R + 16
	aG = 9117653
	if aF == aG {
		goto ac
	}
	S = aF
	T = aG
	aH = 5
ad:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[69]))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[69]))))
	if aI == aJ {
		goto ae
	}
	V = aI - aJ
m:
	if V == 0 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = aL
	aN = bv
	goto t
ac:
	V = 0
	goto m
ag:
	V = 0
	goto m
ae:
	U = 1
	aK = aH - U
	if aK != 0 {
		S = S + U
		T = T + U
		aH = aK
		goto ad
	}
	goto ag
af:
	d = k
	c = n
	e = l
	f = i
	g = 1
	goto b
u:
	Z = 0
	goto f
ah:
	Z = 0
	goto f
w:
	Y = 1
	aT = aQ - Y
	if aT != 0 {
		W = W + Y
		X = X + Y
		aQ = aT
		goto v
	}
	goto ah
x:
	aU = i
	goto y
z:
	aW = 0
	aa = 1
	r = d
	B = c
	x = aW
	y = f
	z = g
	A = aW
	goto g
A:
	aY = 2
	goto B
C:
	aZ = A
	goto D
E:
	bK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	s = bL
	a1 = a0
ai:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if a2 != 6 {
		goto aj
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bO&64 != 0 {
		o = t
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bP + 1
	o = t
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn5446(m, b+80, o+16, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a3&64 != 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = bS - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto c
	}
	if a3&128 != 0 {
		goto ak
	}
	Fn9443(m, o)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
c:
	a5 = a1 - 1
	if a5 != 0 {
		s = s + (bK<<1&8 ^ 24)
		a1 = a5
		goto ai
	}
	goto F
aj:
	if a2 == 0 {
		goto c
	}
	bM = Fn11655(m, s)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	o = bM
	goto n
ak:
	Fn28045(m, o)
	a = m.M
	goto c
G:
	bU = Fn28022(m, x)
	a = m.M
	Fn5446(m, b+80, x, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = m.G0
	u = bW - 48
	m.G0 = u
	*(*int64)(unsafe.Add(a, uint32(u))) = B
	a6 = u + 16
	bX = Fn9116(m, a6, 21, 8887330, u)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn5446(m, b+80, a6, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.G0 = u + 48
	goto H
I:
	Fn5446(m, b+80, 9024078, 10)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn5481(m, b+80, r)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto J
K:
	Fn5446(m, b+80, 9117653, 5)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto L
M:
	Fn5446(m, b+80, 9121958, 6)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, f, b, av, aw, ax, ay, az, aA, aB, aC, E, p, F, aD, G int32
	var h, H, c, aE, aF, e, I, k, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var q, r, s, J, K, aO, aP, aQ, L, aR, t, N, O, P, Q, aS int32
	var u, R, aT, aU, aV, aW, S, aX, i, T, aY, aZ, U, a0, V, a1 int32
	var a2, W, a3, a4, a5, a6, X, a7, v, Y, w, o, a8, a9, ba, Z int32
	var bb, aa, ab, ac, ad, bc, bd, be, bf, l, bg, bh, ae, bi, bj, bk int32
	var bl, af, bm, g, ag, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, n, bA, j, bB, ah, bC, bD, bE, bF, x, bG, y, z, A int32
	var ai, aj, bH, bI, bJ, ak, bK, B, al, am, an, ao, bL, C, ap, aq int32
	var ar, bM, as, at, bN, bO, bP, au, d, bQ int32
	var bR, bS int64
	_, _, _, _ = aY, a4, a9, bt
	D = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f + -12
	aw = Fn9565(m, av, 8994939, f+-16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == -1 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[74]))
	if ay == 2 {
		goto p
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if aA != 1 {
		goto g
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if aB&1 == 0 {
		goto g
	}
	Fn6320(m, 8461957)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b - -64
	return
a:
	return
p:
	Fn6322(m, 8, 8776619)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E != 0 {
		goto q
	}
	Fn6321(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[74]))
	if by == 2 {
		goto e
	}
h:
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if bz != 10 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, _consts[78]))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if bA != 7 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bB) < 2 {
		goto r
	}
	ah = Fn11286(m, j)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ah
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bD&64 != 0 {
		x = ah
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bE - 1
	bF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = bF
j:
	Fn11323(m, x)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
s:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	if z == y {
		C = y
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ai == 1 {
		ao = A
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+24)))
	if bH&252 == 204 {
		goto t
	}
	B = A
	al = ai
u:
	switch al - 1 {
	case 0:
		ao = B
		goto l
	case 1:
		goto v
	default:
		C = y
	}
k:
	ap = C
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aq == 10 {
		goto x
	}
	as = c
	at = aq
y:
	switch at&255 - 2 {
	case 0:
		goto z
	case 1:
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
	case 16:
		goto M
	case 17:
		goto N
	default:
		au = 8710982
	}
O:
	d = au
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	Fn11880(m, 8680545, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
q:
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if F != 0 {
		goto P
	}
	Fn6321(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[74]))
	if bw == 2 {
		goto e
	}
	goto h
P:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = 0
	h = D
	H = F
	c = aD
Q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aE&4 != 0 {
		goto R
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = aF
	I = c + 24
S:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 0 {
		g = h
		goto d
	}
	if e == 0 {
		goto T
	}
	if base.B2i32(k != 6)&base.B2i32(3 <= uint32(k-2)) != 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aH != 14 {
		goto m
	}
	bR = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int64)(unsafe.Add(a, uint32(e+22)))
	if bR^7236828713564857714|(bS^7310309131466794094) != 0 {
		goto m
	}
	switch k - 4 {
	case 0:
		goto U
	default:
	case 2:
		goto V
	}
	aI = Fn11642(m, c, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = base.B2i32(0 < aI)
d:
	ag = H - 1
	if ag != 0 {
		G = e
		h = g
		H = ag
		c = I
		goto Q
	}
	Fn6321(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[74]))
	if bo != 2 {
		goto h
	}
	if g == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, _consts[80]))
	if bp == 0 {
		goto W
	}
X:
	br = *(*int32)(unsafe.Add(a, _consts[81]))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bt = m.T0[bs].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[74])) = 1
	goto e
R:
	e = G
	I = c + 16
	goto S
T:
	Fn9538(m, 1, 8756288, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
m:
	if k == 6 {
		goto Z
	}
	S = Fn11655(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	i = S
	T = S
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aY = Fn11745(m, f+-8, 7, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = U + a0
	a1 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a1
	a2 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(V)+19)) = a2
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 7
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(a3) <= 8 {
		goto ab
	}
	X = W
ac:
	a7 = 46
	*(*uint8)(unsafe.Add(a, uint32(X+23))) = uint8(a7)
	v = 8
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = w + v
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(a8) <= uint32(o) {
		goto ad
	}
	aa = v
	ab = Y
ae:
	if w != 0 {
		goto af
	}
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = o
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(o+ad)+16)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be = Fn11416(m, bd, T, 1, 16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bg&64 != 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = bh - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto f
	}
	Fn9443(m, l)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
f:
	if be == -1 {
		goto ah
	}
ai:
	if i == 0 {
		g = h
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bk&64 != 0 {
		g = h
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	af = bl - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		g = h
		goto d
	}
	Fn9443(m, i)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = h
	goto d
U:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	g = base.B2i32(0 < aV)
	goto d
V:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = Fn11703(m, aK, f+-8, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 4 {
		goto aj
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[79]))
	if r == q {
		u = q
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if J == 1 {
		Q = s
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if aO&252 == 204 {
		goto ak
	}
	t = s
	N = J
al:
	switch N - 1 {
	case 0:
		Q = t
		goto o
	case 1:
		goto am
	default:
		u = q
	}
n:
	R = u
an:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	Fn11880(m, 8684489, f+-48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = base.B2i32(0 < aN)
	goto d
o:
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	u = aS + 16
	goto n
am:
	O = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if O != 0 {
		goto ao
	}
	P = 8676233
ap:
	R = P
	goto an
ak:
	aP = *(*int32)(unsafe.Add(a, _consts[84]))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	L = *(*int32)(unsafe.Add(a, uint32(aP+aQ<<2)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	t = L
	N = aR
	goto al
ao:
	P = O + 16
	goto ap
Z:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	i = 0
	T = aW
	goto aa
ab:
	a4 = Fn11745(m, f+-8, 8, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = a6
	goto ac
ad:
	a9 = Fn11745(m, f+-8, o, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = bb
	ab = Z
	goto ae
af:
	ac = 16
	base.MemoryCopy(m, aa+ab+ac, e+ac, w)
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn8929(m, 0, 2, 8928477, f+-32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto ai
W:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if bq&1 == 0 {
		goto Y
	}
	goto X
r:
	x = j
	goto j
l:
	bL = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	C = bL + 16
	goto k
v:
	am = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if am != 0 {
		goto aq
	}
	an = 8676233
ar:
	ap = an
	goto w
t:
	bI = *(*int32)(unsafe.Add(a, _consts[84]))
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(bI+bJ<<2)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	B = ak
	al = bK
	goto u
aq:
	an = am + 16
	goto ar
M:
	au = 8705109
	goto O
A:
	d = 8780740
	goto b
z:
	d = 8800673
	goto b
H:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	d = 8493992
	goto b
L:
	d = 8896023
	goto b
K:
	d = 8891287
	goto b
E:
	d = 8414685
	goto b
J:
	d = 8839066
	goto b
I:
	d = 8839331
	goto b
G:
	d = 8869551
	goto b
D:
	d = 8758555
	goto b
C:
	d = 8494133
	goto b
B:
	d = 8459864
	goto b
F:
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	d = bP + 16
	goto b
x:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bM
	goto y
}
func Fn7199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bN, bO, d2, bP, d3, bQ, d4, d5, c, bR, bS, bT, d6, K, d7, bU int32
	var d8, d9, ea, eb, ec, q, ed, aq, ee, ef, eg, bV, r, eh, bW, bX int32
	var ei, L, ej, ek, j, el, em, aH, aI, ar, N, bY, O, en, eo, bZ int32
	var aJ, ep, eq, er, b0, as, aK, b1, es, at, s, b2, P, aL, b3, b4 int32
	var et, eu, aM, b5, b6, b7, aN, b8, Q, t, ev, aO, b9, ca, R, ew int32
	var aP, cb, cc, aQ, cd, aR, aS, ex, o, aT, au, k, S, ce, T, ey int32
	var U, ez, cf, aU, eA, eB, u, eC, cg, v, aV, ch, ci, eD, eE, eF int32
	var cj, w, eG, ck, eH, eI, cl, eJ, cm, eK, V, x, cn, W, aW, co int32
	var cp, eL, eM, aX, cq, cr, cs, aY, ct, X, y, eN, aZ, cu, cv, Y int32
	var eO, a0, cw, cx, a1, cy, a2, eP, a3, a4, av, a5, cz, eQ, aw, Z int32
	var eR, cA, z, eS, cB, cC, eT, cD, eU, eV, a6, eW, ax, a7, cE, cF int32
	var eX, A, a8, p, eY, eZ, e0, ay, cG, e1, cH, cI, cJ, a9, e2, b int32
	var ba, e3, e4, cK, e5, cL, cM, e6, cN, e7, cO, bb, bc, cP, cQ, e8 int32
	var cR, az, cS, e9, cT, cU, cV, cW, e, fa, fb, fc, fd, cX, fe, cY int32
	var cZ, ff, aa, ab, fg, c0, aA, c1, c2, fh, fi, c3, fj, fk, fl, c4 int32
	var fm, fn, aB, c5, bd, fo, fp, c6, fq, fr, fs, be, bf, c7, ft, d int32
	var f, ac, fu, c8, B, c9, bg, C, l, da, db, fv, fw, dc, fx, fy int32
	var fz, dd, fA, bh, bi, de, df, dg, ad, bj, dh, di, fB, fC, bk, dj int32
	var dk, dl, dm, bl, D, ae, fD, bm, dn, do, af, fE, bn, dp, dq, bo int32
	var dr, bp, ds, n, dt, ag, ah, g, E, du, dv, fF, fG, dw, fH, fI int32
	var fJ, dx, fK, h, aC, ai, bq, dy, dz, br, fL, dA, aj, fM, fN, fO int32
	var aD, F, fP, dB, fQ, fR, dC, fS, dD, i, bs, fT, bt, dE, dF, bu int32
	var aE, ak, G, fU, bv, dG, dH, al, fV, bw, dI, dJ, bx, dK, dL, aF int32
	var H, dM, dN, dO, by, dP, bz, dQ, am, aG, fW, dR, I, bA, dS, dT int32
	var fX, fY, fZ, dU, J, f0, dV, f1, f2, dW, f3, dX, an, bB, ao, f4 int32
	var f5, bC, bD, f6, dY, f7, bE, bF, f8, dZ, bG, f9, ap, d0, ga, gb int32
	var bH, bI, gc, d1, gd, bJ, bK, bL, bM, ge int32
	var gf, gg, gh, gi, gj int64
	bN = 0
	bO = 1
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d2 != bO {
		goto E
	}
	bQ = l0 + 48
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d4 == 10 {
		goto F
	}
	c = bQ
G:
	bR = 1
	bS = 6
	bT = 9
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d6 != 7 {
		bJ = bS
		bK = bT
		bL = bR
		bM = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 2 <= uint32(d7) {
		goto H
	}
I:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ec
J:
	ed = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if ed == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ee&4 != 0 {
		goto K
	}
	if aq == 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cA = aq
	z = eg
L:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if eS == 0 {
		goto M
	}
	gg = *(*int64)(unsafe.Add(a, uint32(z)))
	cC = z + 8
	eT = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eT
	*(*int64)(unsafe.Add(a, uint32(l1))) = gg
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11315(m, eU, z)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	eW = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if eW != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+36)) = 0
e:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = an + 32
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if f4&4 != 0 {
		goto O
	}
	if ao != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
k:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if f9 != 10 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if d0 == 1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d0 - 1
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gc
	*(*int32)(unsafe.Add(a, uint32(l1))) = bI
	if d1&65280 == 0 {
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = gd + 1
b:
	return
d:
	Fn9530(m, bK, bL, 0, bJ, bM)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto c
	}
	return
E:
	bP = 1
	Fn9529(m, bP, bP)
	a = m.M
	d3 = m.ExcPending
	if d3 == 0 {
		bJ = 0
		bK = bO
		bL = bN
		bM = bN
		goto d
	}
c:
	return
F:
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	c = d5 + 8
	goto G
H:
	bU = Fn11286(m, K)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if d9&64 != 0 {
		q = bU
		goto J
	}
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ea - 1
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if eb != 7 {
		bJ = bS
		bK = bT
		bL = bR
		bM = c
		goto d
	}
	goto I
R:
	bV = aq
	r = ef
S:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if eh == 0 {
		goto T
	}
	gf = *(*int64)(unsafe.Add(a, uint32(r)))
	bX = r + 8
	ei = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ei
	*(*int64)(unsafe.Add(a, uint32(l1))) = gf
	L = 0
	*(*int32)(unsafe.Add(a, uint32(bX))) = L
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11314(m, ej, r)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	if el == 0 {
		goto U
	}
	at = 0
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b2 = *(*int32)(unsafe.Add(a, _consts[86]))
	if b2 == at {
		aR = s
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[87]))
	aL = 12
	b3 = b2 * aL
	b4 = b3 - aL
	et = base.I32_div_u_s(b4, aL)
	if et&1 != 0 {
		goto V
	}
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == eu {
		goto W
	}
	b7 = s
X:
	aN = b7
	b8 = P + 12
Y:
	if uint32(b4) < 12 {
		aR = aN
		goto l
	}
	Q = aN
	t = b8
Z:
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	if j == ev {
		goto aa
	}
	R = Q
ab:
	ew = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if j == ew {
		goto ac
	}
	aQ = R
ad:
	cd = t + 24
	if cd != P+b3 {
		Q = aQ
		t = cd
		goto Z
	}
	aR = aQ
l:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	ex = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if ex == 0 {
		aw = aS
		Z = L
		goto f
	}
	o = 1
	aT = 8
	au = aS
	k = L
	S = aR
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(au)+16))
	T = ce + aT
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ey != 0 {
		goto af
	}
	av = au
	a5 = k
	cz = S
ag:
	eQ = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if uint32(o) < uint32(eQ) {
		o = o + 1
		aT = aT + 16
		au = av
		k = a5
		S = cz
		goto ae
	}
	aw = av
	Z = a5
f:
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = Z
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(eR)+36)) = Z
	goto e
K:
	if aq == 0 {
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(q)+16))
	goto R
T:
	bW = bV - 1
	if bW != 0 {
		bV = bW
		r = r + 16
		goto S
	}
	goto b
U:
	em = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if em == 0 {
		aw = j
		Z = L
		goto f
	}
	aH = 8
	aI = 0
	ar = j
	N = L
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	O = bY + aH
	en = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if en != 0 {
		goto ai
	}
	as = ar
	aK = N
aj:
	b1 = aI + 1
	es = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if uint32(b1) < uint32(es) {
		aH = aH + 16
		aI = b1
		ar = as
		N = aK
		goto ah
	}
	aw = as
	Z = aK
	goto f
ai:
	if aI != N {
		goto ak
	}
	b0 = ar
al:
	as = b0
	aK = N + 1
	goto aj
ak:
	eo = *(*int32)(unsafe.Add(a, uint32(O-8)))
	bZ = 4
	aJ = bY + N<<(uint(bZ)%32)
	ep = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eo
	eq = *(*int32)(unsafe.Add(a, uint32(O-bZ)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = er
	goto al
V:
	aN = s
	b8 = P
	goto Y
W:
	aM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(aM) < uint32(s) {
		goto am
	}
	b5 = s
an:
	if uint32(aM) < uint32(at) {
		goto ao
	}
	b6 = b5
ap:
	b7 = b6
	goto X
am:
	b5 = aM
	goto an
ao:
	b6 = s
	goto ap
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if uint32(aO) < uint32(Q) {
		goto aq
	}
	b9 = Q
ar:
	if uint32(aO) < uint32(at) {
		goto as
	}
	ca = b9
at:
	R = ca
	goto ab
aq:
	b9 = aO
	goto ar
as:
	ca = Q
	goto at
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if uint32(aP) < uint32(R) {
		goto au
	}
	cb = R
av:
	if uint32(aP) < uint32(at) {
		goto aw
	}
	cc = cb
ax:
	aQ = cc
	goto ad
au:
	cb = aP
	goto av
aw:
	cc = R
	goto ax
af:
	U = o - 1
	if U == k {
		a3 = au
		a4 = S
		goto m
	}
	ez = *(*int32)(unsafe.Add(a, uint32(T-8)))
	cf = 4
	aU = ce + k<<(uint(cf)%32)
	eA = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(aU))) = ez
	eB = *(*int32)(unsafe.Add(a, uint32(T-cf)))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != S {
		a3 = u
		a4 = S
		goto m
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if eC != 0 {
		goto ay
	}
	V = u
az:
	x = *(*int32)(unsafe.Add(a, uint32(V)+20))
	cn = *(*int32)(unsafe.Add(a, _consts[86]))
	if cn == 0 {
		a2 = x
		goto n
	}
	W = *(*int32)(unsafe.Add(a, _consts[87]))
	aW = 12
	co = cn * aW
	cp = co - aW
	eL = base.I32_div_u_s(cp, aW)
	if eL&1 != 0 {
		goto aA
	}
	eM = *(*int32)(unsafe.Add(a, uint32(W)))
	if V == eM {
		goto aB
	}
	cs = x
aC:
	aY = cs
	ct = W + 12
aD:
	if uint32(cp) < 12 {
		a2 = aY
		goto n
	}
	X = aY
	y = ct
aE:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if V == eN {
		goto aF
	}
	Y = X
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if V == eO {
		goto aH
	}
	a1 = Y
aI:
	cy = y + 24
	if cy != W+co {
		X = a1
		y = cy
		goto aE
	}
	a2 = a1
n:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = eP
	a4 = a2
m:
	av = a3
	a5 = k + 1
	cz = a4
	goto ag
ay:
	cg = *(*int32)(unsafe.Add(a, _consts[86]))
	if cg == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	aV = 12
	ch = cg * aV
	ci = ch - aV
	eD = base.I32_div_u_s(ci, aV)
	if eD&1 == 0 {
		goto aJ
	}
	cj = v
aK:
	if uint32(ci) < 12 {
		goto o
	}
	w = cj
aL:
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if eG != u {
		goto p
	}
	ck = w + 4
	eH = *(*int32)(unsafe.Add(a, uint32(ck)))
	if eH != U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = k
p:
	eI = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if eI != u {
		goto q
	}
	cl = w + 16
	eJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eJ != U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = k
q:
	cm = w + 24
	if cm != v+ch {
		w = cm
		goto aL
	}
o:
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	V = eK
	goto az
aJ:
	eE = *(*int32)(unsafe.Add(a, uint32(v)))
	if eE != u {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eF != U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
r:
	cj = v + 12
	goto aK
aA:
	aY = x
	ct = W
	goto aD
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(aX) < uint32(x) {
		goto aM
	}
	cq = x
aN:
	if uint32(aX) < uint32(o) {
		goto aO
	}
	cr = cq
aP:
	cs = cr
	goto aC
aM:
	cq = aX
	goto aN
aO:
	cr = x
	goto aP
aF:
	aZ = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(aZ) < uint32(X) {
		goto aQ
	}
	cu = X
aR:
	if uint32(aZ) < uint32(o) {
		goto aS
	}
	cv = cu
aT:
	Y = cv
	goto aG
aQ:
	cu = aZ
	goto aR
aS:
	cv = X
	goto aT
aH:
	a0 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if uint32(a0) < uint32(Y) {
		goto aU
	}
	cw = Y
aV:
	if uint32(a0) < uint32(o) {
		goto aW
	}
	cx = cw
aX:
	a1 = cx
	goto aI
aU:
	cw = a0
	goto aV
aW:
	cx = Y
	goto aX
M:
	cB = cA - 1
	if cB != 0 {
		cA = cB
		z = z + 24
		goto L
	}
	goto b
N:
	ax = a6
	a7 = cD
	cE = 0
	cF = 1
aY:
	eX = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	A = eX + a7*24 + 16
	a8 = a7
	p = cE
aZ:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(A-8))))
	if eY == 0 {
		ay = p
		goto s
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if eZ != 0 {
		ay = p
		goto s
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if e0 != p {
		goto a0
	}
	ay = p + 1
s:
	cG = a8 + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if uint32(cG) < uint32(e1) {
		A = A + 24
		a8 = cG
		p = ay
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+36)) = ay
	if cF&1 != 0 {
		goto e
	}
a1:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e3 == ba {
		goto a2
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cY = fe << 2
	cZ = 0 - cY
	if cZ != 0 {
		goto a3
	}
a4:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ab == fg {
		goto a5
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if fn == 0 {
		goto a6
	}
	aB = 0
	c5 = ba
a7:
	bd = aB + aa
	fo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	c6 = (fo | fp) << 2
	fq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(c6+fq)))
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fs+c6))) = aB
	be = c5 + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bf) <= uint32(be) {
		goto a8
	}
	c7 = aB + 24
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bd+32))))
	if ft != 0 {
		aB = c7
		c5 = be
		goto a7
	}
	d = bf
	f = be
	ac = c7 + aa
a9:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if fu == 0 {
		goto ba
	}
	dg = *(*int32)(unsafe.Add(a, _consts[86]))
	if dg == 0 {
		bp = d
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, _consts[87]))
	bj = 12
	dh = dg * bj
	di = dh - bj
	fB = base.I32_div_u_s(di, bj)
	if fB&1 == 0 {
		goto bb
	}
	dm = ad
	bl = d
bc:
	if uint32(di) < 12 {
		bp = bl
		goto t
	}
	D = dm
	ae = bl
bd:
	fD = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == fD {
		goto be
	}
	af = ae
bf:
	fE = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if b == fE {
		goto bg
	}
	bo = af
bh:
	dr = D + 24
	if dr != ad+dh {
		D = dr
		ae = bo
		goto bd
	}
	bp = bo
t:
	ds = f + 1
	if uint32(d) <= uint32(ds) {
		am = f
		goto g
	}
	n = ac
	dt = d
	ag = ds
	ah = bp
	g = f
	E = ac
bi:
	du = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if du != 0 {
		goto bj
	}
	dO = n
	by = dt
	dP = ah
	bz = g
bk:
	dQ = ag + 1
	if uint32(dQ) < uint32(by) {
		n = dO
		dt = by
		ag = dQ
		ah = dP
		g = bz
		E = E + 24
		goto bi
	}
	am = bz
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	aG = am
bl:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if fW == 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, _consts[86]))
	if dR == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[87]))
	bA = 12
	dS = dR * bA
	dT = dS - bA
	fX = base.I32_div_u_s(dT, bA)
	if fX&1 == 0 {
		goto bm
	}
	dU = I
bn:
	if uint32(dT) < 12 {
		goto a
	}
	J = dU
bo:
	f0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if f0 != b {
		goto u
	}
	dV = J + 4
	f1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if f1 != ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = aG
u:
	f2 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if f2 != b {
		goto v
	}
	dW = J + 16
	f3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if f3 != ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = aG
v:
	dX = J + 24
	if dX != dS+I {
		J = dX
		goto bo
	}
a:
	goto e
bp:
	*(*int32)(unsafe.Add(a, uint32(a9)+36)) = cI
	goto a1
a0:
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	cH = 1
	cI = p + cH
	cJ = a8 + cH
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if uint32(cJ) < uint32(e2) {
		ax = a9
		a7 = cJ
		cE = cI
		cF = 0
		goto aY
	}
	goto bp
a2:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e4&8 != 0 {
		goto a
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cK
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cL = e5 << 2
	cM = cK - cL
	if cM != 0 {
		goto bq
	}
br:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cN
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if e7 == cN {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[86]))
	if cO == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[87]))
	bc = 12
	cP = cO * bc
	cQ = cP - bc
	e8 = base.I32_div_u_s(cQ, bc)
	cR = (e8 + 1) & 3
	if cR != 0 {
		goto bs
	}
	cW = bb
bt:
	if uint32(cQ) < 36 {
		goto a
	}
	e = cW
bu:
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == fa {
		goto bv
	}
bw:
	fb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if b == fb {
		goto bx
	}
by:
	fc = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if b == fc {
		goto bz
	}
bA:
	fd = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if b == fd {
		goto bB
	}
bC:
	cX = e + 48
	if cX != cP+bb {
		e = cX
		goto bu
	}
	goto a
bq:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, e6+cL, int32(255), cM)
	goto br
bs:
	az = bb
	cS = cR * 12
bD:
	e9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if b == e9 {
		goto bE
	}
bF:
	cT = 12
	cU = az + cT
	cV = cS - cT
	if cV != 0 {
		az = cU
		cS = cV
		goto bD
	}
	cW = cU
	goto bt
bE:
	*(*int32)(unsafe.Add(a, uint32(az+4))) = 0
	goto bF
bv:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(e+40))) = 0
	goto bC
a3:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, ff+cY, int32(255), cZ)
	goto a4
a5:
	c0 = 0
	aA = c0
	c1 = c0
bG:
	c2 = aA + aa
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(c2+16)))
	c3 = (fh | fi) << 2
	fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(c3+fj)))
	*(*int32)(unsafe.Add(a, uint32(c2+12))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fl+c3))) = aA
	c4 = c1 + 1
	fm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c4) < uint32(fm) {
		aA = aA + 24
		c1 = c4
		goto bG
	}
	goto a
a8:
	aG = bf
	goto bl
a6:
	d = ab
	f = ba
	ac = aa
	goto a9
ba:
	c8 = f + 1
	if uint32(d) <= uint32(c8) {
		am = f
		goto g
	}
	B = ac + 24
	c9 = d
	bg = c8
	C = f
	l = ac
bH:
	da = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if da != 0 {
		goto bI
	}
	bh = c9
	bi = C
	de = l
bJ:
	df = bg + 1
	if uint32(df) < uint32(bh) {
		B = B + 24
		c9 = bh
		bg = df
		C = bi
		l = de
		goto bH
	}
	am = bi
	goto g
bI:
	gh = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = da
	*(*int64)(unsafe.Add(a, uint32(l))) = gh
	db = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = db
	fv = *(*int32)(unsafe.Add(a, uint32(B+20)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dc = (db | fw) << 2
	fx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(dc+fx)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fz+dc))) = C * 24
	dd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(dd) <= uint32(C) {
		goto w
	}
	if uint32(bg) < uint32(dd) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
w:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = fA
	bi = C + 1
	de = l + 24
	goto bJ
bb:
	fC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b == fC {
		goto bK
	}
	dl = d
bL:
	dm = ad + 12
	bl = dl
	goto bc
bK:
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if uint32(bk) < uint32(d) {
		goto bM
	}
	dj = d
bN:
	if uint32(f) < uint32(bk) {
		goto bO
	}
	dk = d
bP:
	dl = dk
	goto bL
bM:
	dj = bk
	goto bN
bO:
	dk = dj
	goto bP
be:
	bm = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if uint32(bm) < uint32(ae) {
		goto bQ
	}
	dn = ae
bR:
	if uint32(f) < uint32(bm) {
		goto bS
	}
	do = ae
bT:
	af = do
	goto bf
bQ:
	dn = bm
	goto bR
bS:
	do = dn
	goto bT
bg:
	bn = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if uint32(bn) < uint32(af) {
		goto bU
	}
	dp = af
bV:
	if uint32(f) < uint32(bn) {
		goto bW
	}
	dq = af
bX:
	bo = dq
	goto bh
bU:
	dp = bn
	goto bV
bW:
	dq = dp
	goto bX
bj:
	gi = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(n))) = gi
	dv = *(*int32)(unsafe.Add(a, uint32(E)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dv
	fF = *(*int32)(unsafe.Add(a, uint32(E)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dw = (dv | fG) << 2
	fH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(dw+fH)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(fJ+dw))) = g * 24
	dx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(dx) <= uint32(g) {
		goto x
	}
	if uint32(ag) < uint32(dx) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
x:
	if uint32(ag) < uint32(ah) {
		goto bY
	}
	h = *(*int32)(unsafe.Add(a, _consts[87]))
	aC = 12
	ai = h + aC
	bq = *(*int32)(unsafe.Add(a, _consts[86]))
	dy = bq * aC
	dz = h + dy
	br = dy - aC
	fL = base.I32_div_u_s(br, aC)
	dA = fL & 1
	aj = ah
bZ:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if fM == 0 {
		goto y
	}
	if bq == 0 {
		goto b0
	}
	if dA != 0 {
		aD = h
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(h)))
	if fN != b {
		aD = ai
		goto h
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fO != aj {
		aD = ai
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	aD = ai
h:
	if uint32(br) < 12 {
		goto y
	}
	F = aD
b1:
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	if fP != b {
		goto z
	}
	dB = F + 4
	fQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if fQ != aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = g
z:
	fR = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if fR != b {
		goto A
	}
	dC = F + 16
	fS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if fS != aj {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = g
A:
	dD = F + 24
	if dD != dz {
		F = dD
		goto b1
	}
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bq == 0 {
		goto b2
	}
	bs = aj + 1
	if dA != 0 {
		bu = h
		aE = i
		goto B
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if fT != b {
		bu = ai
		aE = i
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bt) < uint32(i) {
		goto b3
	}
	dE = i
b4:
	if uint32(bt) < uint32(bs) {
		goto b5
	}
	dF = dE
b6:
	bu = ai
	aE = dF
B:
	if uint32(br) < 12 {
		aF = i
		H = aE
		goto i
	}
	ak = aE
	G = bu
b7:
	fU = *(*int32)(unsafe.Add(a, uint32(G)))
	if b == fU {
		goto b8
	}
	al = ak
b9:
	fV = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if b == fV {
		goto ca
	}
	bx = al
cb:
	dK = G + 24
	if dK != dz {
		ak = bx
		G = dK
		goto b7
	}
	aF = i
	H = bx
i:
	if uint32(H) <= uint32(ag) {
		aj = H
		goto bZ
	}
	dM = aF
	dN = H
cc:
	dO = n + 24
	by = dM
	dP = dN
	bz = g + 1
	goto bk
bY:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dM = fK
	dN = ah
	goto cc
b0:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = dL
	H = dL
	goto i
b2:
	aF = i
	H = i
	goto i
b3:
	dE = bt
	goto b4
b5:
	dF = i
	goto b6
b8:
	bv = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if uint32(bv) < uint32(ak) {
		goto cd
	}
	dG = ak
ce:
	if uint32(bv) < uint32(bs) {
		goto cf
	}
	dH = dG
cg:
	al = dH
	goto b9
cd:
	dG = bv
	goto ce
cf:
	dH = ak
	goto cg
ca:
	bw = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if uint32(bw) < uint32(al) {
		goto ch
	}
	dI = al
ci:
	if uint32(bw) < uint32(bs) {
		goto cj
	}
	dJ = dI
ck:
	bx = dJ
	goto cb
ch:
	dI = bw
	goto ci
cj:
	dJ = al
	goto ck
bm:
	fY = *(*int32)(unsafe.Add(a, uint32(I)))
	if fY != b {
		goto C
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if fZ != ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aG
C:
	dU = I + 12
	goto bn
j:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bG
	goto k
D:
	bG = ao
	goto j
P:
	f7 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	bE = 0
	bF = f7 + 8
cl:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if f8 != 0 {
		bG = bE
		goto j
	}
	dZ = bE + 1
	if ao != dZ {
		bE = dZ
		bF = bF + 24
		goto cl
	}
	goto D
cm:
	f5 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	bC = 0
	bD = f5 + 8
cn:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if f6 != 0 {
		bG = bC
		goto j
	}
	dY = bC + 1
	if ao != dY {
		bC = dY
		bD = bD + 16
		goto cn
	}
	goto D
O:
	if ao != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	goto k
Q:
	gj = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ga
	*(*int64)(unsafe.Add(a, uint32(l1))) = gj
	Fn9486(m, ap)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto c
	}
	return
}
func Fn8234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, K, s, l, b, g, c, L, e, i, N, n, o, O, P, Q int32
	var p, R, t, S, T, U, V, W, X, Y, Z, aa, u, ab, ac, v int32
	var ad, ae, f, d, af, q, ag, ah, j, k, w, ai, h, aj, x, ak int32
	var al, am, an, ao, y, ap, z, aq, ar, as, at, A, B, au, av, aw int32
	var ax, ay, C, az, D, aA, aB, aC, aD, E, aE, aF, aG, aH, aI, aJ int32
	var F, G, aK, aL, aM, aN, aO, aP, aQ, aR, H, aS, aT, aU, aV, r int32
	var I, aW int32
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto t
	}
	s = 1
	if l0 == 0 {
		r = s
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		r = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	b = l
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	switch g + (c ^ -1) {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	if j != 0 {
		b = j
		goto e
	}
c:
	r = 1
h:
	I = r
x:
	aW = m.G0
	m.G0 = aW + 32
	return I
t:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if f != 0 {
		b = f
		goto e
	}
	goto c
i:
	if l2 == 0 {
		goto j
	}
	if c == g {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aS].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
j:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aU].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	goto c
y:
	if f != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aP != 0 {
		goto A
	}
	if l2 == 0 {
		goto k
	}
	if c == g {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aQ].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
k:
	H = 9016428
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto B
	}
	if f != 0 {
		goto C
	}
	if l2 == 0 {
		goto l
	}
	if c == g {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aI].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
l:
	F = 9016428
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
D:
	if l2 == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == aK {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aL].(func(*base.Module, int32, int32))(m, l3, G)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aN].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
E:
	if d == 0 {
		goto y
	}
	goto d
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 46 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ae != 46 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l1 == 0 {
		goto E
	}
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if af-q != 2 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ag != 46 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if ah != 46 {
		goto d
	}
	goto b
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L != 46 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != N {
		goto n
	}
	if e == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != o {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 0 {
		goto b
	}
g:
	if l1 == 0 {
		goto o
	}
	if uint32(o) <= uint32(n) {
		goto o
	}
	p = n
F:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if R == 58 {
		goto b
	}
	t = p + 1
	if t != o {
		p = t
		goto F
	}
n:
	if e == 0 {
		goto G
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	if i == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
I:
	if l2 == 0 {
		goto p
	}
	if c == g {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[S].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
p:
	U = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[U].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto e
	}
	goto c
G:
	if l2 == 0 {
		goto q
	}
	if c == g {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[W].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
q:
	if i == 0 {
		goto J
	}
	v = 9016428
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	goto I
a:
	return 0
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z != 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa == 0 {
		goto K
	}
r:
	u = 9016428
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	goto c
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[ab].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto M
	}
	A = 9016428
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
N:
	if l2 != 0 {
		goto O
	}
	D = b
P:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aA].(func(*base.Module, int32, int32))(m, l3, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aC].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	goto N
M:
	if l2 != 0 {
		goto R
	}
	z = b
S:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aq].(func(*base.Module, int32, int32))(m, l3, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[as].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = 0
	goto x
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x != ak {
		goto U
	}
V:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[an].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == ap {
		goto T
	}
	z = y
	goto S
U:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[al].(func(*base.Module, int32, int32))(m, l3, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto V
O:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != au {
		goto W
	}
X:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[ax].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == az {
		goto Q
	}
	D = C
	goto P
W:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[av].(func(*base.Module, int32, int32))(m, l3, B)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto X
C:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	if l2 == E {
		goto s
	}
	if c == g {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aE].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
s:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aG].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto D
z:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	goto i
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto i
}
func Fn8301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, B, C, D, i, g, E, j, k, F, G, l, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, n, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, o, aM, aN, p, aO, q, d, aP, r, s int32
	var aQ, t, aR, f, aS, h, aT, aU, aV, aW, aX, u, aY, aZ, v, a0 int32
	var e, a1, w, x, a2, y, a3, b, a4, z, a5, a6, a7 int32
	var a8, a9, ba, bb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = F, H, J, L, O, Q, S, U, W, Y, aa, ac, ae, ag, ai, ak
	_, _, _, _, _, _, _, _, _, _, _, _, _ = am, ao, aq, as, au, aw, ay, aA, aC, aE, aG, aI, aT
	A = m.G0
	c = A - 336
	m.G0 = c
	base.MemoryFill(m, c+4, int32(0), int32(332))
	B = *(*int32)(unsafe.Add(a, _consts[88]))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, 8602782, 9, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	g = Fn9623(m, c+4, i, 536879136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = 6508
	j = 25634576
	*(*int32)(unsafe.Add(a, uint32(g)+240)) = j
	base.MemoryCopy(m, j, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[90])) = 6509
	*(*int32)(unsafe.Add(a, _consts[91])) = 6510
	*(*int32)(unsafe.Add(a, _consts[92])) = 280
	*(*int32)(unsafe.Add(a, _consts[93])) = 6511
	*(*int32)(unsafe.Add(a, _consts[94])) = 207
	k = 0
	*(*int32)(unsafe.Add(a, _consts[95])) = k
	F = Fn9955(m, 9109971, 14, k, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 1
	H = Fn9955(m, 9009366, 19, l, l, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9955(m, 9015351, 16, 2, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9955(m, 9039410, 21, 3, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9955(m, 9075502, 23, 4, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9955(m, 9075545, 24, 5, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9955(m, 9063650, 22, 6, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9955(m, 9094227, 22, 7, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9955(m, 9105154, 29, 8, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9955(m, 9025601, 32, 9, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9955(m, 9101306, 26, 10, 1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9955(m, 9008701, 26, 11, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9955(m, 9101373, 30, 12, 1, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9955(m, 9008728, 22, 13, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9955(m, 9101423, 22, 14, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9955(m, 9101278, 27, 15, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9955(m, 9101333, 39, 16, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9955(m, 9089497, 26, 17, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9955(m, 9098614, 26, 18, 1, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9955(m, 9098559, 28, 19, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9955(m, 9071658, 32, 20, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9955(m, 9098314, 34, 21, 1, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = 1
	ay = Fn9955(m, 9098875, 23, n, n, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9955(m, 9098532, 26, 2, 1, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9955(m, 9023316, 24, 3, 1, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9955(m, 9105695, 21, 4, 1, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9955(m, 9115241, 21, 5, 1, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9958(m, 9080917, 12, 8706042, 1, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[96]))
	aL = Fn11258(m, aK, 8489923, 14)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, _consts[97]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+336))
	p = 2
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = 0
	d = Fn9728(m, o+32, aN, p, base.B2i32(aO != p), q, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+372))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aQ&64 != 0 {
		goto b
	}
	t = 262
c:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = t
	aR = *(*int32)(unsafe.Add(a, uint32(r)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aR
	f = Fn9441(m, 88)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 279172874240
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	base.MemoryCopy(m, f+16, int32(8525199), int32(65))
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+81)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = f
	aT = 25643208
	aU = *(*int32)(unsafe.Add(a, _consts[97]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[96]))
	aX = Fn11258(m, aW, 8851373, 15)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, _consts[97]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+336))
	v = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	e = Fn9728(m, u+32, aZ, v, base.B2i32(a0 != v), h, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+376))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = x
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if a2&64 != 0 {
		goto d
	}
	y = 262
e:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = y
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+340))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a3
	b = Fn9441(m, 56)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 141733920768
		*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
		z = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(z)
		a8 = *(*int64)(unsafe.Add(a, _consts[98]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
		a9 = *(*int64)(unsafe.Add(a, _consts[99]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
		ba = *(*int64)(unsafe.Add(a, _consts[100]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
		bb = *(*int64)(unsafe.Add(a, _consts[101]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = bb
		a5 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
		*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(a5)
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = b
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 262
		a6 = *(*int32)(unsafe.Add(a, _consts[97]))
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+112))
		*(*int32)(unsafe.Add(a, uint32(e)+56)) = a7
		*(*int32)(unsafe.Add(a, _consts[103])) = 6512
		*(*int32)(unsafe.Add(a, _consts[104])) = 6513
		*(*int32)(unsafe.Add(a, _consts[105])) = 6514
		m.G0 = c + 336
		return z
	}
a:
	return 0
b:
	t = 6
	goto c
d:
	y = 6
	goto e
}
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, aq, Q, R, ar, as, at, S, au, av, aw, ax, ay, l, az, n int32
	var T, aA, aB, w, aC, U, e, aD, aE, aF, aG, aH, aI, aJ, V, h int32
	var W, X, aK, x, Y, aL, aM, b, Z, aa, c, ab, aN, aO, y, z int32
	var aP, ac, A, ad, o, p, aQ, ae, aR, aS, af, B, ag, C, f, aT int32
	var D, aU, aV, aW, aX, aY, aZ, a0, ah, q, a1, i, r, a2, a3, j int32
	var a4, E, F, G, ai, a5, a6, a7, a8, aj, d, ak, a9, ba, H, I int32
	var bb, al, J, am, s, t, bc, an, bd, be, ao, K, ap, L, u, v int32
	var N, bf, bg, O, bh, bi, P, k int32
	_, _ = aN, a9
	g = 0
	if l1 == g {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if aq != 1 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Q & 33554432
	if R != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	S = as + at<<4
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if au != 6 {
		goto v
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	switch av {
	case 0:
		goto w
	case 1:
		goto x
	default:
		k = g
	}
b:
	return k
q:
	return 0
r:
	return 0
s:
	return 0
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	S = ar
	goto u
v:
	return 0
c:
	if G&2 != 0 {
		goto y
	}
	ai = E + 132
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if a5&2 != 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = a7 + a8<<4
A:
	d = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak == 0 {
		goto B
	}
	H = ak
C:
	I = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	al = *(*int32)(unsafe.Add(a, uint32(I+(bb|H)<<2)))
	if al == -1 {
		goto D
	}
	J = al + I
	am = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if am == d {
		L = J
		goto i
	}
	s = J
	t = am
E:
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bc != H {
		goto d
	}
	if t == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an != bd {
		goto d
	}
	be = Fn28009(m, t+16, d+16, an)
	a = m.M
	if be == 0 {
		L = s
		goto i
	}
d:
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ao == -1 {
		goto F
	}
	K = ao + I
	ap = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ap != d {
		s = K
		t = ap
		goto E
	}
	L = K
i:
	u = L
j:
	if u == 0 {
		goto G
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if N&2048 != 0 {
		goto H
	}
	if N&7 != 1 {
		goto I
	}
k:
	O = 0
	if F == O {
		P = O
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+16)))
	if bi&32 != 0 {
		P = O
		goto l
	}
	P = base.B2i32(N&32 == 0)
l:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(P)
	k = v
	goto b
e:
	if j == 0 {
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	E = j
	F = 0
	G = a4
	goto c
w:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i == 0 {
		goto K
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if r&2|Q&1048576 != 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch a2&15 - 1 {
	case 0:
		E = i
		F = g
		G = r
		goto c
	case 1:
		goto M
	case 2:
		goto N
	default:
		k = g
		goto b
	}
x:
	if R != 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = ax + ay<<4
P:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if az != 6 {
		goto Q
	}
	if l0 != 0 {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, _consts[106]))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab == 0 {
		goto S
	}
	y = ab
T:
	z = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(z+(aP|y)<<2)))
	if ac == -1 {
		goto U
	}
	A = ac + z
	ad = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ad == c {
		C = A
		goto m
	}
	o = A
	p = ad
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aQ != y {
		goto f
	}
	if p == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae != aR {
		goto f
	}
	aS = Fn28009(m, p+16, c+16, ae)
	a = m.M
	if aS == 0 {
		C = o
		goto m
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if af == -1 {
		goto W
	}
	B = af + z
	ag = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ag != c {
		o = B
		p = ag
		goto V
	}
	C = B
m:
	f = C
n:
	if f == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if aU&4 == 0 {
		goto o
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if aV&16 != 0 {
		q = 1
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, _consts[108]))
	aX = *(*int32)(unsafe.Add(a, _consts[106]))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	aZ = base.I32_div_s(f-aY, int32(24))
	if uint32(aW) <= uint32(aZ) {
		goto o
	}
	q = 0
g:
	if q != 0 {
		goto Y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	j = a1
	goto e
O:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = aw
	goto P
Q:
	return 0
R:
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if l0 == 0 {
		goto p
	}
	T = Fn11331(m, l0+204, n)
	a = m.M
	if T == 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	Z = aA
Z:
	j = Z
	goto e
p:
	aB = *(*int32)(unsafe.Add(a, _consts[109]))
	w = Fn11331(m, aB, n)
	a = m.M
	if w == 0 {
		goto h
	}
	if l1 != 0 {
		goto aa
	}
	U = 0
ab:
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if aD&4 != 0 {
		goto ac
	}
ad:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aJ != 2 {
		b = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+320))
	if V == 0 {
		goto h
	}
	if V == U {
		b = e
		goto a
	}
h:
	h = 0
	if l1 == h {
		b = h
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if W == 0 {
		b = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aK != x {
		b = h
		goto a
	}
	Y = 16
	aL = Fn11678(m, X+Y, x, n+Y, x)
	a = m.M
	if aL != 0 {
		b = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = aM
a:
	Z = b
	goto Z
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	U = aC
	goto ab
ac:
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if aE&16 != 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, _consts[108]))
	aG = *(*int32)(unsafe.Add(a, _consts[106]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aI = base.I32_div_s(w-aH, int32(24))
	if uint32(aI) < uint32(aF) {
		b = e
		goto a
	}
	goto ad
S:
	aN = Fn11774(m, c)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aO
	goto T
U:
	f = 0
	goto n
W:
	f = 0
	goto n
X:
	return 0
o:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a0 != 2 {
		q = 0
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)+320))
	q = base.B2i32(ah == 0) | base.B2i32(ah != aT)
	goto g
Y:
	return 0
K:
	return 0
L:
	return 0
M:
	if r&8 == 0 {
		k = g
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = a3
	goto e
N:
	E = i
	F = 1
	G = r
	goto c
J:
	return 0
y:
	return 0
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = a6
	goto A
B:
	a9 = Fn11774(m, d)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = ba
	goto C
D:
	u = 0
	goto j
F:
	u = 0
	goto j
G:
	return 0
H:
	return 0
I:
	bf = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bf != bg {
		k = 0
		goto b
	}
	goto k
	goto k
}
func Fn10120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, P, Q, k, s, o, b, t, h, d, u, R, S, T, v, U int32
	var f, e, w, p, x, y, z, i, A, V, B, W, C, X, Y, D int32
	var Z, j, aa, E, ab, ac, ad, ae, af, ag, g, F, l, ah, G, ai int32
	var aj, ak, n, al, am, H, an, ao, q, ap, aq, ar, as, c, I, at int32
	var J, K, au, av, aw, L, ax, ay, az, aA, N, O int32
	var aB int64
	_, _, _ = as, au, ay
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+68))
	k = Q + l1*28
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	switch s - 59 {
	case 0, 2, 9, 10, 53, 54, 59, 69:
		goto s
	case 1, 3, 4, 5, 6, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		o = k
		goto g
	default:
	}
	if s != 209 {
		o = k
		goto g
	}
s:
	o = k - 28
g:
	b = r
	t = o
t:
	h = 0
	d = t
h:
	u = d + 24
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch R - 50 {
	case 0, 15, 16, 17, 56, 66, 67, 70, 135:
		goto u
	default:
	case 9, 11, 18, 19, 62, 63, 68, 78, 159:
		goto v
	case 10, 79, 80, 81, 152, 162:
		goto w
	case 69, 115, 149:
		goto x
	}
i:
	d = d - 28
	goto h
f:
	return
j:
	h = h + O
	d = d - 28
	goto h
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 0 {
		goto y
	}
	x = d
z:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if z != 0 {
		goto A
	}
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if Z&32 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	E = aa - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ac&-1008 != 0 {
		goto e
	}
	Fn11215(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if ae&8 != 0 {
		goto D
	}
E:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F&4194304 != 0 {
		goto F
	}
	if F&262144 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if al&64 != 0 {
		q = g
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		q = g
		goto k
	}
	Fn9443(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = ao
k:
	Fn11577(m, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if ar&4 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = b
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N != 0 {
		b = N
		t = x
		goto t
	}
	goto f
x:
	if h == 0 {
		goto d
	}
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	goto d
u:
	if h != 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+26))))
	if S == 1 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	v = T
	goto l
v:
	if h != 0 {
		O = -1
		goto j
	}
	v = 0
	goto l
w:
	O = 1
	goto j
y:
	f = u
	e = 0
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch w - 59 {
	case 0, 2, 9, 10, 53, 54, 59, 69:
		goto n
	case 1, 70, 71, 72:
		goto o
	case 3, 4, 5, 6, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		p = e
		goto p
	default:
	}
	switch w - 202 {
	case 0, 10:
		goto o
	default:
		p = e
	case 7:
		goto n
	}
p:
	f = f - 28
	e = p
	goto m
H:
	x = f - 52
	goto z
o:
	p = e + 1
	goto p
n:
	if e == 0 {
		goto H
	}
	f = f - 28
	e = e - 1
	goto m
A:
	i = y + 48
	A = z
I:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if V == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	C = W - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
q:
	D = A - 1
	if D != 0 {
		i = i + 16
		A = D
		goto I
	}
	goto B
a:
	return
C:
	Fn11600(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10122(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto E
F:
	l = g - 48
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G == 0 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g-44)))
	if aj&-1008 != 0 {
		goto c
	}
	Fn11215(m, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
J:
	Fn11600(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
G:
	as = 25638368
	c = *(*int32)(unsafe.Add(a, _consts[111]))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[111])) = I
	aB = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, _consts[110])) = aB
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = at - c
	if J == 16384 {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, _consts[112]))
	if 31 < uint32(L) {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, _consts[113]))
	if J != ax {
		goto r
	}
	ay = 25639492
	az = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	*(*int32)(unsafe.Add(a, _consts[112])) = L + 1
	*(*int32)(unsafe.Add(a, _consts[114])) = c
	goto b
K:
	K = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(K) <= 31 {
		goto L
	}
	Fn9443(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
L:
	au = 25639500
	av = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, _consts[115])) = K + 1
	*(*int32)(unsafe.Add(a, _consts[116])) = c
	goto b
r:
	Fn9443(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, T, U, V, z, e, i, j, W, X, k, Y, Z, aa, b, f int32
	var l, n, ab, ac, o, ad, ae, af, c, g, p, q, ag, ah, r, ai int32
	var aj, ak, d, al, am, an, s, ao, A, ap, B, aq, ar, as, at, t int32
	var au, C, av, D, aw, ax, ay, az, u, aA, E, aB, F, aC, aD, aE int32
	var aF, G, H, v, aG, aH, I, aI, J, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, w, aR, K, aS, L, aT, aU, aV, aW, aX, aY, x, aZ, N, a0 int32
	var O, a1, a2, a3, a4, a5, a6, y, a7, P, a8, Q, a9, ba, bb, bc int32
	var R, bd, be, bf, S, bg int32
	_ = bb
	h = 0
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < h {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + V
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 != 0 {
		goto o
	}
	switch i - 1 {
	case 0:
		goto p
	default:
		b = h
	case 7:
		goto q
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if l&6 != 0 {
		goto r
	}
	switch l - 1 {
	case 0:
		goto s
	default:
		c = h
	case 7:
		goto t
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto u
	}
	switch p - 1 {
	case 0:
		goto v
	default:
		d = h
	case 7:
		goto w
	}
d:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if al != 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, _consts[84]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(aF+G<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if v&1 != 0 {
		goto y
	}
	I = v
z:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aI == 1 {
		goto A
	}
	J = 25643192
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	aK = *(*int32)(unsafe.Add(a, uint32(I+aJ<<2)))
	if aK != 3 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, _consts[117]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+G<<2)))
	m.T0[aN].(func(*base.Module, int32, int32, int32, int32))(m, z, b, c, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
D:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aP&6 == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aR == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aS - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11804(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aV&6 == 0 {
		goto i
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = 0
i:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aX&6 == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aZ == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11804(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a3&6 == 0 {
		goto k
	}
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = 0
k:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if a5&6 == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if a7 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn11804(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
e:
	bb = 25493620
	bc = *(*int32)(unsafe.Add(a, _consts[118]))
	R = bc - 1
	*(*int32)(unsafe.Add(a, _consts[118])) = R
	if R == 0 {
		goto E
	}
F:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if bd == 1 {
		goto G
	}
m:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = bf + 56
H:
	bg = m.G0
	m.G0 = bg + 32
	return S
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if i == 2 {
		goto I
	}
	j = l0 + e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if W != 10 {
		b = j
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	b = X + 8
	goto b
I:
	b = l0 + e
	goto b
q:
	k = l0 + e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch Y {
	case 0:
		goto J
	default:
		b = k
		goto b
	case 10:
		goto K
	}
p:
	b = e
	goto b
K:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	b = aa + 8
	goto b
J:
	Fn10105(m, e, l0)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		b = 25638056
		goto b
	}
a:
	return 0
r:
	if l == 2 {
		goto L
	}
	n = l0 + f
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ab != 10 {
		c = n
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	c = ac + 8
	goto c
L:
	c = l0 + f
	goto c
t:
	o = l0 + f
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch ad {
	case 0:
		goto M
	default:
		c = o
		goto c
	case 10:
		goto N
	}
s:
	c = f
	goto c
N:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	c = af + 8
	goto c
M:
	Fn10105(m, f, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = 25638056
	goto c
u:
	if p == 2 {
		goto O
	}
	q = l0 + g
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ag != 10 {
		d = q
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	d = ah + 8
	goto d
O:
	d = l0 + g
	goto d
w:
	r = l0 + g
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch ai {
	case 0:
		goto P
	default:
		d = r
		goto d
	case 10:
		goto Q
	}
v:
	d = g
	goto d
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	d = ak + 8
	goto d
P:
	Fn10105(m, g, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = 25638056
	goto d
x:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if am&6 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ao == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if as&6 == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if au == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	D = av - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ay&6 == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aA == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aB - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aE
	goto H
y:
	aG = *(*int32)(unsafe.Add(a, _consts[120]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+v)))
	I = aH
	goto z
A:
	J = 25643196
	goto B
C:
	Fn10079(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, _consts[118])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto F
G:
	Fn10114(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn11656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, E, F, g, h, i, s, G, H, I, b, J, K, c, t int32
	var u, L, e, j, v, k, l, n, o, w, N, O, P, Q, x, R int32
	var S, T, U, y, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, z int32
	var ag, ah, ai, A, p, q, r, B, aj, ak, al, am, d, an, f, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA float64
	var aB, aC int64
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	g = E | F<<4&240
	if g != 68 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = i + h
	if base.B2i32(h < 0) != base.B2i32(s < i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	f = 0
c:
	ao = m.G0
	m.G0 = ao + 32
	return f
i:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11657(m, l0, l1, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	f = 0
	goto c
e:
	I = m.G0
	b = I - 32
	m.G0 = b
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 10 {
		goto m
	}
	c = l1
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t == 10 {
		goto o
	}
	e = l2
	j = t
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	k = (v<<4 | j) & 255
	if k != 68 {
		goto q
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	w = o + n
	if base.B2i32(n < l) != base.B2i32(w < o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	d = l
a:
	m.G0 = b + 32
	f = d
	goto c
s:
	if g == 119 {
		goto l
	}
	goto e
t:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(as, base.F64_convert_i32_s(H))
	f = 0
	goto c
u:
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ar, base.F64_convert_i32_s(G))
	f = 0
	goto c
v:
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aq, ap)
	f = 0
	goto c
j:
	switch g - 69 {
	case 0:
		goto u
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto t
	case 16:
		goto v
	default:
		goto s
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(i), base.F64_convert_i32_s(h))
	f = 0
	goto c
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = K + 8
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	e = u + 8
	j = L
	goto p
w:
	Fn11657(m, l0, c, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	d = 0
	goto a
f:
	if v != 8 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if x == 0 {
		goto g
	}
	R = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, c, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto d
	}
	d = 0
	goto a
x:
	if k == 119 {
		goto w
	}
	goto f
y:
	aw = *(*float64)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aw, base.F64_convert_i32_s(O))
	d = 0
	goto a
z:
	av = *(*float64)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(av, base.F64_convert_i32_s(N))
	d = 0
	goto a
A:
	at = *(*float64)(unsafe.Add(a, uint32(e)))
	au = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(au, at)
	d = 0
	goto a
q:
	switch k - 69 {
	case 0:
		goto z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	case 15:
		goto y
	case 16:
		goto A
	default:
		goto x
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(o), base.F64_convert_i32_s(n))
	d = l
	goto a
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X&254 == 4 {
		goto B
	}
	Z = Fn11658(m, c, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == -1 {
		goto C
	}
D:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ab&254 == 4 {
		goto E
	}
	ad = Fn11658(m, e, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != -1 {
		goto h
	}
C:
	Fn11659(m, 9227550, c, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	z = -1
	if l0 == c {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = z
	goto a
g:
	if j&255 != 8 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	y = *(*int32)(unsafe.Add(a, uint32(U)+92))
	if y == 0 {
		goto d
	}
	V = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, c, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto d
	}
	d = 0
	goto a
b:
	return 0
h:
	if l0 == c {
		goto F
	}
G:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	A = ah | ai<<4&240
	if A != 68 {
		goto H
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = r + q
	if base.B2i32(q < p) == base.B2i32(B < r) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(r), base.F64_convert_i32_s(q))
	d = p
	goto a
B:
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	goto D
E:
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	goto h
F:
	Fn11805(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	d = p
	goto a
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11657(m, l0, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = 0
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	aA = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aA, base.F64_convert_i32_s(ak))
	d = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	az = *(*float64)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(az, base.F64_convert_i32_s(aj))
	d = 0
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	ax = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ay = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ax, ay)
	d = 0
	goto a
H:
	switch A - 69 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto J
	case 15:
		goto L
	case 16:
		goto N
	default:
		goto K
	}
}
func Fn13823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, al, b, o, am, H, an, I, ao, ap, aq, ar, i, as, at, au int32
	var av, aw, ax, ay, az, J, p, K, e, q, g, r, s, f, L, N int32
	var aA, aB, aC, aD, O, P, Q, R, aE, aF, aG, aH, t, u, S, j int32
	var v, w, h, T, U, aI, V, x, aJ, aK, aL, k, aM, aN, aO, aP int32
	var aQ, aR, W, X, aS, aT, aU, Y, aV, aW, aX, Z, y, aa, z, ab int32
	var aY, aZ, a0, a1, a2, ac, A, a3, a4, a5, a6, ad, ae, B, l, n int32
	var C, D, af, a7, a8, a9, ba, bb, ag, ah, ai, bc, bd, be, bf, bg int32
	var bh, bi, bj, E, F, bk, bl, bm, c, bn, G, aj, bo, ak, bp int32
	d = 0
	al = m.G0
	b = al - 2416
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if o == d {
		i = d
		goto c
	}
	if o == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	H = am
i:
	if H == 0 {
		i = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	I = Fn15180(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 0 <= I {
		i = I
		goto c
	}
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1719, 8472236)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = d
b:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bn != 0 {
		goto j
	}
e:
	m.G0 = b + 2416
	return c
c:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	at = *(*int32)(unsafe.Add(a, uint32(as)+40))
	au = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, b+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		c = d
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, b+8, b+1488, l0+60, b+28)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		c = d
		goto b
	}
	J = 0
	base.MemoryFill(m, b+32, J, int32(1452))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = J - l2
	if p != K {
		goto k
	}
	aa = p
l:
	if aa != 0 {
		goto m
	}
	ac = 0
n:
	A = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, b+32+ac*44, l2, A, 0, i)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 < a5 {
		goto o
	}
	ai = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if bc != -1 {
		c = ai
		goto b
	}
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1814, 8472236)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = ai
	goto b
h:
	H = 0
	goto i
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15027(m, 8980751, F, 8472236)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn13798(m, l0, 80, E)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = 0
	goto b
k:
	e = b + 32
	q = p
	g = b + 1488
	r = l1
	s = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(s) < uint32(q) {
		goto q
	}
	f = r - q<<4
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	N = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if N != 0 {
		goto s
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	O = L
	P = aD
t:
	Q = 4
	R = P & 255
	*(*int32)(unsafe.Add(a, uint32(e+Q))) = R
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(O)+52))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, f, R, b+Q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto f
	}
	t = e + 20
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	S = e + 8
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	v = e + 24
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	if h != 0 {
		goto u
	}
	if u == 0 {
		goto g
	}
	aP = Fn15951(m, g, w, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	X = *(*int32)(unsafe.Add(a, uint32(W)+56))
	if X != 0 {
		goto w
	}
	Y = W
x:
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, g, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto y
	}
f:
	c = 0
	goto b
z:
	aa = y
	goto l
q:
	f = b + 8
	goto r
s:
	aA = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	O = aC
	P = aA
	goto t
y:
	Z = s + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(Z) < uint32(y+l2) {
		e = e + 44
		q = y
		g = g + 28
		r = r + 16
		s = Z
		goto p
	}
	goto z
u:
	T = 141
	U = 1779
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if V == 0 {
		k = -1
		goto A
	}
	x = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, u, j+1024, w, j)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 < x {
		goto B
	}
C:
	k = x
A:
	if k < 0 {
		E = T
		F = U
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	aN = Fn15934(m, g, k, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	E = T
	F = U
	goto d
B:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aK + j
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aL + x
	goto C
v:
	E = 786691
	F = 1784
	goto d
w:
	aS = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, g, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	Y = aU
	goto x
D:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if bg != -1 {
		c = z
		goto b
	}
	Fn15026(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1806, 8472236)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = z
	goto b
m:
	z = 0
	ab = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a0 = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, b+32, ab, ab, z, i)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = a2
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad == K {
		c = A
		goto b
	}
	ae = 0
	B = l1
	l = b + 32
	n = ae
	C = ad
	D = ae
E:
	if uint32(D) < uint32(C) {
		goto F
	}
	af = B - C<<4
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+64))
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, af, b+1488+n, l)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+n+76))) = bb
	ag = D + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(ag) < uint32(ah+l2) {
		B = B + 16
		l = l + 44
		n = n + 28
		C = ah
		D = ag
		goto E
	}
	c = A
	goto b
F:
	af = b + 8
	goto G
H:
	c = 0
	goto b
j:
	G = b + 1488
	aj = 0
I:
	Fn15955(m, G)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ak = aj + 1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ak) < uint32(bp) {
		G = G + 28
		aj = ak
		goto I
	}
	goto e
	goto e
}
func Fn14199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, k, d, c, z, l, A, B, n, C, D, o, E, F, G, H int32
	var I, J, p, K, L, q, N, O, r, P, s, Q, R, S, t, T int32
	var u, U, V, W, X, Y, v, i, Z, aa, w, ab, ac, f, x, ad int32
	var ae, af, ag, y, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, g int32
	var h, as, at, j, au, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != 0 {
		goto i
	}
j:
	d = 0
k:
	c = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch z {
	case 0:
		goto l
	case 1, 6:
		goto m
	case 2:
		goto n
	default:
		b = c
	case 4:
		goto o
	case 5:
		goto p
	}
b:
	return b
i:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k != 0 {
		d = k
		goto k
	}
	goto j
d:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8975241, h, 8425206)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 13, g, j, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = j
	goto b
c:
	g = 524301
	h = 162
	goto d
g:
	Fn14194(m, l0, l1, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = 100
	h = 168
	goto d
f:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(an+ao))) = -1
	if d == 0 {
		b = c
		goto b
	}
	ap = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, l1, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		b = c
		goto b
	}
	goto g
m:
	if d == 0 {
		goto q
	}
	s = 0
	Q = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l0, l1, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	switch Q {
	case 0:
		g = 100
		h = 168
		goto d
	default:
	case 2:
		b = c
		goto b
	}
q:
	if l2 == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if u != 0 {
		goto s
	}
t:
	V = Fn14232(m, l0, 0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		goto c
	}
u:
	if l0 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == 0 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Z&2 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	w = v + aa
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < ab {
		goto v
	}
h:
	if d == 0 {
		b = c
		goto b
	}
	ai = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, l1, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		b = c
		goto b
	}
	goto g
n:
	if d == 0 {
		goto w
	}
	p = 0
	K = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, l0, l1, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch K {
	case 0:
		g = 100
		h = 168
		goto d
	default:
	case 2:
		b = c
		goto b
	}
w:
	if l2 != 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = Fn15906(m, O, 8975241, 113)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r != 0 {
		goto f
	}
	return 0
p:
	I = Fn14202(m, l0, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	b = c
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 0 {
		goto y
	}
	G = Fn14202(m, l0, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	b = c
	goto b
o:
	if e == 0 {
		b = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if l != 0 {
		goto z
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n == 0 {
		b = c
		goto b
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	b = c
	goto b
z:
	A = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		b = c
		goto b
	}
	goto c
a:
	return 0
y:
	E = Fn14201(m, l0, o, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	b = c
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, N, int32(0), q)
	goto f
A:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15908(m, al, 8975241, 142)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
B:
	X = Fn14232(m, l0, 0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		goto A
	}
	goto u
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = Fn15906(m, S, 8975241, 135)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if t != 0 {
		goto B
	}
	return 0
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, U, int32(0), u)
	goto t
C:
	Fn14194(m, l0, l1, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = ac
	x = 0
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = Fn14201(m, ad+ae, f, l3, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto C
	}
	y = x + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y < ah {
		f = f + 20
		x = y
		goto D
	}
	goto h
	goto h
}
func Fn14201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, d, w, x, y, e, j, b, h, z, A, c, B, k, l, n int32
	var C, o, p, q, D, r, E, F, s, t, u, G, f, H, I, J int32
	var i, K, L, N, g int32
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = m.T0[w].(func(*base.Module) int32)(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = e & 4096
	if j != 0 {
		goto e
	}
	b = l0
f:
	if e&1 != 0 {
		goto g
	}
	if e&768 != 0 {
		goto h
	}
	if e&6 != 0 {
		goto i
	}
	L = Fn14199(m, b, x, j, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	g = L
c:
	m.G0 = d + 16
	return g
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	b = d + 12
	goto f
a:
	g = 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
g:
	h = l1
j:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if z&774 != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c = m.T0[A].(func(*base.Module) int32)(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != 0 {
		h = o
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p != 0 {
		goto m
	}
	r = 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E == r {
		goto n
	}
	s = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	g = r
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
l:
	switch k - 1 {
	case 0, 1, 5:
		goto p
	default:
		goto a
	case 3:
	case 4:
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		goto d
	}
	m.T0[n].(func(*base.Module, int32, int32))(m, b, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		goto a
	}
	m.T0[q].(func(*base.Module, int32, int32))(m, b, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = F
	goto o
r:
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		goto a
	}
	m.T0[u].(func(*base.Module, int32, int32))(m, b, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
i:
	f = Fn16511(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if f != 0 {
		goto s
	}
t:
	if f == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 9426
	goto t
u:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	Fn15027(m, 8975241, 231, 8425102)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	i = 0
	Fn15028(m, 13, 524303, i, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = i
	goto c
}
func Fn16727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, ab, b, ac, ad, ae, af, ag, ah, ai, aj, ak, al, y, am, z int32
	var g, s, l, an, ao, ap, e, t, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, A, aA, aB, B, aC, aD, C, aE, D, h, u, n, aF, aG int32
	var aH, d, v, aI, aJ, aK, aL, aM, aN, aO, aP, E, aQ, aR, F, aS int32
	var aT, aU, aV, aW, G, aX, H, i, w, o, aY, aZ, a0, p, a1, a2 int32
	var a3, a4, I, a5, a6, J, K, a7, L, a8, a9, ba, N, bb, O, P int32
	var j, x, q, bc, bd, be, k, bf, bg, r, bh, bi, bj, Q, R, S int32
	var T, bk, bl, U, V, bm, W, X, bn, Y, Z, bo, aa, c int32
	_ = bi
	f = 0
	ab = m.G0
	b = ab - 320
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ac != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	z = am
n:
	if z <= 0 {
		c = 1
		goto b
	}
	g = f
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = 0
	if s == l {
		e = l
		goto c
	}
	if g < 0 {
		e = l
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an <= g {
		e = l
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+g<<2)))
	e = ap
c:
	t = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l3
	aq = Fn14335(m, l2, 9338958, b+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq <= 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B == 0 {
		goto h
	}
	aC = Fn16728(m, B, l2, l3+2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto h
	}
	c = 0
b:
	m.G0 = b + 320
	return c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	ad = Fn14335(m, l2, 9338010, b+176)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	af = Fn14335(m, l2, 9299919, b+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af <= 0 {
		c = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = Fn16818(m, l2, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		c = f
		goto b
	}
	ak = Fn14335(m, l2, 9356698, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak <= 0 {
		c = f
		goto b
	}
	goto l
a:
	return 0
m:
	z = -1
	goto n
s:
	c = 1
	goto b
p:
	c = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l3
	at = Fn14335(m, l2, 9338034, b+128)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l3
	av = Fn14335(m, l2, 9300004, b+112)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = Fn16818(m, l2, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		goto v
	}
	A = 0
	aA = Fn14335(m, l2, 9356698, A)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		c = A
		goto b
	}
	goto r
t:
	c = 0
	goto b
u:
	c = 0
	goto b
v:
	c = 0
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C == 0 {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aE
x:
	if 0 < D {
		goto y
	}
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z == 0 {
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bo
B:
	if t < aa {
		g = t
		goto o
	}
	goto s
w:
	D = -1
	goto x
y:
	h = 0
C:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = 0
	if u == n {
		d = n
		goto d
	}
	if h < 0 {
		d = n
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if aF <= h {
		d = n
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+h<<2)))
	d = aH
d:
	v = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	aI = Fn14335(m, l2, 9338973, b+96)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI <= 0 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aK != 0 {
		goto E
	}
F:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == 0 {
		goto i
	}
	aS = Fn16728(m, F, l2, l3+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto i
	}
	c = 0
	goto b
D:
	c = 0
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	aL = Fn14335(m, l2, 9297592, b+80)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL <= 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = Fn16593(m, l2, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO <= 0 {
		goto H
	}
	E = 0
	aQ = Fn14335(m, l2, 9356698, E)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ <= 0 {
		c = E
		goto b
	}
	goto F
G:
	c = 0
	goto b
H:
	c = 0
	goto b
i:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	aV = Fn14335(m, l2, 9338579, b - -64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV <= 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == 0 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aX
K:
	if H <= 0 {
		goto e
	}
	i = 0
L:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = 0
	if w == o {
		p = o
		goto f
	}
	if i < 0 {
		p = o
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if aY <= i {
		p = o
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+i<<2)))
	p = a0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	a1 = Fn14335(m, l2, 9300019, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 <= 0 {
		goto M
	}
	a3 = Fn16593(m, l2, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 0 < a3 {
		goto N
	}
	c = 0
	goto b
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	a9 = Fn14335(m, l2, 9338663, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 <= 0 {
		goto O
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bb
Q:
	if O <= 0 {
		goto j
	}
	P = 0
	j = P
R:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = 0
	if x == q {
		k = q
		goto g
	}
	if j < 0 {
		k = q
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if bc <= j {
		k = q
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd+j<<2)))
	k = be
g:
	bf = Fn16144(m, k)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	r = Fn16137(m, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn16143(m, b+192, 128, k, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Q = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	if r != 0 {
		goto S
	}
	R = Q
T:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = R
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 192
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	if r != 0 {
		goto U
	}
	S = 9357320
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	if r != 0 {
		goto W
	}
	T = 9357320
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	bk = Fn14335(m, l2, 9309742, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk <= 0 {
		c = P
		goto b
	}
	U = j + 1
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V == 0 {
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bm
Z:
	if U < W {
		j = U
		goto R
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X == 0 {
		goto aa
	}
	bn = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bn
ab:
	if v < Y {
		h = v
		goto C
	}
	goto z
I:
	c = 0
	goto b
J:
	H = -1
	goto K
M:
	c = 0
	goto b
N:
	I = 0
	a5 = Fn14335(m, l2, 9356698, I)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 <= 0 {
		c = I
		goto b
	}
	J = i + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == 0 {
		goto ac
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a7
ad:
	if L <= J {
		goto e
	}
	i = J
	goto L
ac:
	L = -1
	goto ad
O:
	c = 0
	goto b
P:
	O = -1
	goto Q
S:
	R = 9260179
	goto T
U:
	S = 9260379
	goto V
W:
	T = r
	goto X
Y:
	W = -1
	goto Z
aa:
	Y = -1
	goto ab
A:
	aa = -1
	goto B
}
func Fn17299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ag, F, U, V, d, l, b, n, o, p, q, s, r, t, u int32
	var v, w, x, ah, ai, W, X, Y, aj, G, ak, al, am, Z, aa, ab int32
	var an, H, ao, E, ap, aq, ar, y, z, A, B, C, f, D, g, h int32
	var i, j, k, ac, ad, as, at, au, av, aw, I, ax, ay, az, aA, aB int32
	var aC, J, aD, aE, aF, aG, aH, aI, K, aJ, ae, aK, aL, aM, L, aN int32
	var aO, aP, aQ, aR, N, aS, af, aT, aU, aV, O, aW, aX, aY, aZ, a0 int32
	var P, a1, Q, a2, a3, a4, R, a5, a6, S, a7, a8, a9, T, ba, bb int32
	var c int32
	e = 0
	ag = m.G0
	F = ag - 16
	m.G0 = F
	if l0 == e {
		c = e
		goto b
	}
	U = 1
	if l1 == 0 {
		c = U
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V == 0 {
		c = U
		goto b
	}
	d = l1
	l = 0
	b = V
	n = e
	o = e
	p = e
	q = e
	s = e
	r = e
	t = e
	u = e
	v = e
	w = e
	x = e
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ah - 105 {
	case 0:
		goto o
	default:
		y = l
		z = n
		A = o
		B = p
		C = q
		f = s
		D = r
		g = t
		h = u
		i = v
		j = w
		k = x
	case 2:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	}
d:
	ac = d + 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		d = ac
		l = y
		b = ad
		n = z
		o = A
		p = B
		q = C
		s = f
		r = D
		t = g
		u = h
		v = i
		w = j
		x = k
		goto n
	}
	if i == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	at = Fn15981(m, i, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8989056, 434, 8530620)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 57, 104, I, I)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = I
b:
	m.G0 = F + 16
	return c
e:
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8968707, E, 8614256)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	Fn15028(m, 57, 252, 8909657, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = 0
	goto b
s:
	if n == 0 {
		y = l
		z = d
		A = o
		B = p
		C = q
		f = s
		D = r
		g = t
		h = d
		i = v
		j = w
		k = x
		goto d
	}
	E = 194
	goto e
c:
	y = l
	z = n
	A = o
	B = p
	C = q
	f = s
	D = r
	g = t
	h = u
	i = v
	j = w
	k = x
	goto d
r:
	ao = Fn28015(m, 8426937, b+1)
	a = m.M
	if ao == 0 {
		goto s
	}
	goto c
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if al != 97 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if am != 103 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Z != 0 {
		goto t
	}
	if o == 0 {
		y = l
		z = n
		A = d
		B = p
		C = q
		f = d
		D = r
		g = t
		h = u
		i = v
		j = w
		k = x
		goto d
	}
	E = 181
	goto e
p:
	ak = Fn28015(m, 8686215, b+1)
	a = m.M
	if ak != 0 {
		goto c
	}
	if p == 0 {
		y = l
		z = n
		A = o
		B = d
		C = q
		f = s
		D = r
		g = t
		h = u
		i = v
		j = d
		k = x
		goto d
	}
	E = 149
	goto e
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ai != 118 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if W != 0 {
		goto u
	}
	if q == 0 {
		y = l
		z = n
		A = o
		B = p
		C = d
		f = s
		D = r
		g = d
		h = u
		i = v
		j = w
		k = x
		goto d
	}
	E = 137
	goto e
u:
	if W != 108 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if X != 101 {
		goto v
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y != 110 {
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	G = aj
g:
	if G != 0 {
		goto c
	}
	if l == 0 {
		y = d
		z = n
		A = o
		B = p
		C = q
		f = s
		D = r
		g = t
		h = u
		i = d
		j = w
		k = x
		goto d
	}
	E = 128
	goto e
v:
	G = 101 - X
	goto g
w:
	G = 110 - Y
	goto g
t:
	if Z != 108 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa != 101 {
		goto x
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ab != 110 {
		goto y
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	H = an
h:
	if H != 0 {
		goto c
	}
	if r == 0 {
		y = l
		z = n
		A = o
		B = p
		C = q
		f = s
		D = d
		g = t
		h = u
		i = v
		j = w
		k = d
		goto d
	}
	E = 172
	goto e
x:
	H = 101 - aa
	goto h
y:
	H = 110 - ab
	goto h
a:
	return 0
f:
	if j == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	az = Fn15981(m, j, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8989056, 439, 8530620)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 57, 104, J, J)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = J
	goto b
i:
	if k == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	aF = Fn15981(m, k, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8989056, 445, 8530620)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 57, 104, K, K)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = K
	goto b
j:
	if g == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aK) < uint32(ae) {
		goto z
	}
	aO = Fn16011(m, g, l0, ae)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15027(m, 8989056, 457, 8530620)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 57, 104, N, N)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = N
	goto b
k:
	if h == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aT) < uint32(af) {
		goto A
	}
	aX = Fn16011(m, h, l0+32, af)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto l
	}
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8989056, 469, 8530620)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 57, 104, P, P)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = P
	goto b
z:
	Fn15026(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15027(m, 8989056, 452, 8530620)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 57, 109, L, L)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = L
	goto b
l:
	Q = 1
	if f == 0 {
		c = Q
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a2 != 5 {
		goto B
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if a6&2 != 0 {
		goto C
	}
m:
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8989056, 480, 8530620)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 57, 118, T, T)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = T
	goto b
A:
	Fn15026(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15027(m, 8989056, 464, 8530620)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 57, 109, O, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = O
	goto b
B:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8989056, 476, 8530620)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 57, 103, R, R)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	c = R
	goto b
D:
	if S == 0 {
		c = Q
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	base.MemoryCopy(m, bb, l0+796, S)
	c = Q
	goto b
C:
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if S == a7 {
		goto D
	}
	goto m
	goto m
}
func Fn18639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, af, g, ag, ah, l, ai, aj, ak, al, v, am, an, ao, w, ap int32
	var aq, ar, x, as, at, au, av, p, y, aw, H, ax, ay, az, aA, aB int32
	var aC, aD, z, b, aE, I, aF, aG, aH, A, J, q, j, aI, K, L int32
	var aJ, r, N, O, P, Q, R, aK, aL, i, S, B, e, aM, aN, aO int32
	var T, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, C, a1, D int32
	var n, s, U, k, f, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, E, bh, V, W, c, d, bi, X, F, G, Y, Z int32
	var bj, bk, aa, bl, t, u, bm, ab, ac, ad, bn, o int32
	var ae, bo, bp, bq int64
	h = 0
	af = m.G0
	g = af - 80
	m.G0 = g
	ag = Fn18640(m, l0, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		o = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if at != 0 {
		goto k
	}
	b = Fn15556(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I == 0 {
		goto e
	}
	if b == I {
		goto e
	}
	Y = 154
	Z = 347
m:
	Fn15026(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn15027(m, 8985757, Z, 8778847)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 57, Y, aa, aa)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	t = b
	u = h
d:
	Fn15911(m, l1, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = t
	ac = u
	ad = 0
n:
	Fn15910(m, ac, ab, 8985757, 373)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	o = ad
c:
	m.G0 = g + 80
	return o
a:
	return 0
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai != 0 {
		goto o
	}
p:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8985757, 321, 8778847)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 114, v, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = v
	goto c
q:
	Fn15026(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15027(m, 8985757, 326, 8778847)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 150, w, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = w
	goto c
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 0 {
		goto q
	}
	goto p
j:
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8985757, 332, 8778847)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 105, x, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = x
	goto c
f:
	if X != 0 {
		ab = F
		ac = G
		ad = 1
		goto n
	}
	t = F
	u = G
	goto d
k:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = l2
	p = g + 32
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g + 76
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(p))) = 8774738
	y = g + 12
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(y))) = ae
	aw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aw
	bo = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = bp
	H = 0
	ax = Fn15560(m, l, g+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		z = H
		goto g
	}
	az = Fn15558(m, l, av, au)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		z = H
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+76))
	aC = Fn15559(m, l, l1, 0, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = base.B2i32(aC != 0)
g:
	X = z
	F = 0
	G = h
	goto f
l:
	t = 0
	u = h
	goto d
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF != 0 {
		goto r
	}
	aG = base.I32_div_u_s(l2, b)
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	if int64(uint64(base.I64_extend_i32_u(aG))>>(uint(bq)%64)) != 0 {
		Y = 105
		Z = 355
		goto m
	}
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aH != 0 {
		goto s
	}
	q = 0
t:
	j = Fn15906(m, b, 8985757, 363)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if j == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = m.G0
	i = aL - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(S)
	if r == S {
		goto h
	}
	if r == 0 {
		goto h
	}
	base.MemoryCopy(m, j, aJ, r)
h:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16777216
	B = base.I32_div_s(aK, int32(8))
	e = Fn15555(m, K)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	if L == 1 {
		goto w
	}
x:
	T = i - B + 8
	aP = Fn15558(m, e, T, B)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		c = e
		d = h
		goto b
	}
	aR = Fn15558(m, e, N, O)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		c = e
		d = h
		goto b
	}
	if R != 0 {
		goto y
	}
z:
	aV = Fn15558(m, e, P, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		c = e
		d = h
		goto b
	}
	if q != 0 {
		goto A
	}
B:
	aZ = Fn15559(m, e, j, 0, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		c = e
		d = h
		goto b
	}
	if uint32(l2) < uint32(b) {
		goto C
	}
	C = b
D:
	if C != 0 {
		goto E
	}
F:
	Fn15554(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if uint32(l2) <= uint32(b) {
		goto G
	}
	D = b
	n = 2
	s = l2 - b
H:
	U = 8
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(U)%32)) ^ base.I32_rotr(n, U)
	k = 0
	f = Fn15555(m, K)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if f == 0 {
		goto I
	}
	if base.B2i32(L != 1) == 0 {
		goto J
	}
K:
	a5 = Fn15558(m, f, T, B)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		c = f
		d = k
		goto b
	}
	a7 = Fn15558(m, f, N, O)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		c = f
		d = k
		goto b
	}
	if R != 0 {
		goto L
	}
M:
	bb = Fn15558(m, f, P, Q)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		c = f
		d = k
		goto b
	}
	if q != 0 {
		goto N
	}
O:
	bf = Fn15559(m, f, j, 0, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		c = f
		d = k
		goto b
	}
	if uint32(s) < uint32(b) {
		goto P
	}
	E = b
Q:
	if E != 0 {
		goto R
	}
S:
	Fn15554(m, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = 1
	W = b + D
	if uint32(W) < uint32(l2) {
		D = W
		n = n + V
		s = s - b
		goto H
	}
	c = 0
	d = V
b:
	Fn15554(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.G0 = i + 16
	X = d
	F = b
	G = j
	goto f
s:
	A = l2 << 3
	J = 8
	q = int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(J)%32)) ^ base.I32_rotr(A, J)
	goto t
u:
	t = b
	u = 0
	goto d
v:
	c = 0
	d = h
	goto b
w:
	aN = Fn15558(m, e, j, r)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		c = e
		d = h
		goto b
	}
	goto x
y:
	aT = Fn15558(m, e, i+11, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		c = e
		d = h
		goto b
	}
	goto z
A:
	aX = Fn15558(m, e, i+12, 4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		c = e
		d = h
		goto b
	}
	goto B
C:
	C = l2
	goto D
E:
	base.MemoryCopy(m, l1, j, C)
	goto F
G:
	c = 0
	d = 1
	goto b
I:
	c = 0
	d = k
	goto b
J:
	a3 = Fn15558(m, f, j, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		c = f
		d = k
		goto b
	}
	goto K
L:
	a9 = Fn15558(m, f, i+11, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		c = f
		d = k
		goto b
	}
	goto M
N:
	bd = Fn15558(m, f, i+12, 4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		c = f
		d = k
		goto b
	}
	goto O
P:
	E = s
	goto Q
R:
	base.MemoryCopy(m, l1+D, j, E)
	goto S
}
func Fn18658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ag, E, N, c, g, k, s, t, l, n, o, p, q, u, v int32
	var w, x, ah, ai, aj, ak, O, P, al, G, am, an, ao, F, ap, aq int32
	var ar, y, d, e, z, A, B, C, D, h, i, j, r, Q, R, S int32
	var as, T, U, at, au, V, av, W, X, aw, ax, H, ay, az, aA, aB int32
	var aC, aD, aE, aF, I, aG, aH, aI, aJ, Y, aK, Z, aL, aM, aa, aN int32
	var aO, aP, aQ, aR, aS, J, aT, aU, aV, aW, ab, aX, ac, aY, aZ, ad int32
	var a0, a1, ae, a2, a3, a4, af, a5, a6, K, a7, a8, b int32
	var L int64
	f = 0
	ag = m.G0
	E = ag - 32
	m.G0 = E
	if l0 == f {
		goto n
	}
	if l1 == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == 0 {
		goto h
	}
	c = l1
	g = N
	k = f
	s = f
	t = f
	l = f
	n = f
	o = f
	p = f
	q = f
	u = f
	v = f
	w = f
	x = f
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch ah - 100 {
	case 0:
		goto p
	default:
		y = k
		d = s
		e = t
		z = l
		A = n
		B = o
		C = p
		D = q
		h = u
		i = v
		j = w
		r = x
	case 5:
		goto q
	case 12:
		goto r
	case 15:
		goto s
	}
c:
	Q = c + 20
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		c = Q
		g = R
		k = y
		s = d
		t = e
		l = z
		n = A
		o = B
		p = C
		q = D
		u = h
		v = i
		w = j
		x = r
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = as
u:
	if h == 0 {
		goto i
	}
	U = l0 + 32
	at = Fn17141(m, U, h, r, T)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = 1
	X = int32(uint32(av)>>(uint(W)%32)) & W
x:
	if X == 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8990090, 350, 8530222)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 57, 183, H, H)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = H
b:
	m.G0 = E + 32
	return b
n:
	b = 0
	goto b
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a8 != 0 {
	}
y:
	b = 1
	goto b
d:
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8968923, F, 8613133)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	Fn15028(m, 57, 252, 8909657, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	b = 0
	goto b
z:
	if l == 0 {
		y = k
		d = s
		e = c
		z = c
		A = n
		B = o
		C = p
		D = q
		h = u
		i = v
		j = w
		r = x
		goto c
	}
	F = 112
	goto d
e:
	y = k
	d = s
	e = t
	z = l
	A = n
	B = o
	C = p
	D = q
	h = u
	i = v
	j = w
	r = x
	goto c
s:
	ao = Fn28015(m, 8473307, g+1)
	a = m.M
	if ao == 0 {
		goto z
	}
	goto e
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	switch ak - 97 {
	case 0:
		goto A
	default:
		y = k
		d = s
		e = t
		z = l
		A = n
		B = o
		C = p
		D = q
		h = u
		i = v
		j = w
		r = x
		goto c
	case 10:
		goto B
	case 17:
		goto C
	}
q:
	aj = Fn28015(m, 8602518, g+1)
	a = m.M
	if aj != 0 {
		goto e
	}
	if p == 0 {
		y = k
		d = s
		e = t
		z = l
		A = n
		B = o
		C = c
		D = q
		h = u
		i = c
		j = w
		r = x
		goto c
	}
	F = 63
	goto d
p:
	ai = Fn28015(m, 8445725, g+1)
	a = m.M
	if ai != 0 {
		goto e
	}
	if k == 0 {
		y = c
		d = s
		e = t
		z = l
		A = n
		B = o
		C = p
		D = q
		h = c
		i = v
		j = w
		r = x
		goto c
	}
	F = 52
	goto d
C:
	an = Fn28015(m, 8549722, g+2)
	a = m.M
	if an != 0 {
		goto e
	}
	if n == 0 {
		y = k
		d = s
		e = t
		z = l
		A = c
		B = o
		C = p
		D = q
		h = u
		i = v
		j = w
		r = c
		goto c
	}
	F = 100
	goto d
B:
	am = Fn28015(m, 9176217, g+2)
	a = m.M
	if am != 0 {
		goto e
	}
	if o == 0 {
		y = k
		d = s
		e = t
		z = l
		A = n
		B = c
		C = p
		D = q
		h = u
		i = v
		j = c
		r = x
		goto c
	}
	F = 89
	goto d
A:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if O != 115 {
		goto D
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if P != 115 {
		goto E
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	G = al
j:
	if G != 0 {
		goto e
	}
	if q == 0 {
		y = k
		d = c
		e = t
		z = l
		A = n
		B = o
		C = p
		D = c
		h = u
		i = v
		j = w
		r = x
		goto c
	}
	F = 78
	goto d
D:
	G = 115 - O
	goto j
E:
	G = 115 - P
	goto j
a:
	return 0
t:
	T = 0
	goto u
i:
	if j != 0 {
		goto F
	}
G:
	if d == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aC == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8990090, 369, 8530222)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 57, 254, I, I)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b = I
	goto b
v:
	b = 0
	goto b
w:
	X = 0
	goto x
F:
	az = Fn15974(m, j, E+28)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		aB = *(*int32)(unsafe.Add(a, uint32(E)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = base.B2i32(aB == 0)
		goto G
	}
	b = 0
	goto b
f:
	if e == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aP == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 15 < aQ {
		goto l
	}
	Fn15026(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15027(m, 8990090, 294, 8915373)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 57, 112, J, J)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b = J
	goto b
k:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15910(m, aH, aI, 8990090, 203)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	Y = l0 + 4
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aK == 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM == 0 {
		goto f
	}
	aa = 0
	aN = Fn15993(m, d, Y, aa, l0+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		b = aa
		goto b
	}
	goto f
H:
	Z = Fn15905(m, 1, 8990090, 208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto f
	}
	b = 0
	goto b
g:
	ae = 1
	if i == 0 {
		b = ae
		goto b
	}
	a2 = Fn15985(m, i, E+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto I
	}
	L = *(*int64)(unsafe.Add(a, uint32(E)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if a4 != 0 {
		goto J
	}
	if L != 0 {
		goto m
	}
	af = 298
K:
	Fn15026(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15027(m, 8990090, af, 8915373)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 57, 123, K, K)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b = K
	goto b
l:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, aU, aV, 8990090, 203)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	ab = l0 + 12
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aX == 0 {
		goto L
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aZ == 0 {
		goto g
	}
	ad = 0
	a0 = Fn15993(m, e, ab, ad, l0+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		b = ad
		goto b
	}
	goto g
L:
	ac = Fn15905(m, 1, 8990090, 208)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto g
	}
	b = 0
	goto b
I:
	b = 0
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	b = ae
	goto b
J:
	if 1000 <= uint64(L) {
		goto m
	}
	af = 294
	goto K
	goto y
}
func Fn18676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, an, h, Q, c, i, o, p, v, w, q, r, s, t, x, u int32
	var y, z, A, B, ao, ap, aq, R, S, T, ar, K, as, at, au, J int32
	var av, aw, ax, C, D, e, f, E, F, G, H, g, I, j, k, l int32
	var n, U, V, ay, az, aA, W, aB, X, aC, aD, Y, aE, aF, aG, aH int32
	var aI, Z, aJ, aa, aK, aL, ab, aM, aN, L, aO, aP, ac, aQ, aR, ad int32
	var aS, aT, ae, aU, aV, N, aW, af, aX, aY, ag, aZ, ah, a0, a1, a2 int32
	var a3, ai, a4, a5, a6, O, a7, aj, b int32
	var P, ak, al, am int64
	d = 0
	an = m.G0
	h = an - 16
	m.G0 = h
	if l0 == d {
		goto j
	}
	if l1 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == 0 {
		goto f
	}
	c = l1
	i = Q
	o = d
	p = d
	v = d
	w = d
	q = d
	r = d
	s = d
	t = d
	x = d
	u = d
	y = d
	z = d
	A = d
	B = d
k:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch ao - 109 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		C = o
		D = p
		e = v
		f = w
		E = q
		F = r
		G = s
		H = t
		g = x
		I = u
		j = y
		k = z
		l = A
		n = B
	case 3:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	}
c:
	U = c + 20
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		c = U
		i = V
		o = C
		p = D
		v = e
		w = f
		q = E
		r = F
		s = G
		t = H
		x = g
		u = I
		y = j
		z = k
		A = l
		B = n
		goto k
	}
	if e == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15910(m, ay, az, 8976763, 151)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	W = l0 + 8
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aB == 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 0 {
		goto g
	}
	Y = 0
	aE = Fn15993(m, e, W, Y, l0+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		b = Y
		goto b
	}
g:
	if f == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, aG, aH, 8976763, 151)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	Z = l0 + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aJ == 0 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aL == 0 {
		goto h
	}
	ab = 0
	aM = Fn15993(m, f, Z, ab, l0+20)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		b = ab
		goto b
	}
h:
	if k != 0 {
		goto s
	}
t:
	if n != 0 {
		goto u
	}
v:
	if l != 0 {
		goto w
	}
x:
	if j != 0 {
		goto y
	}
z:
	if g == 0 {
		goto f
	}
	N = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW != 4 {
		b = N
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, aX, 8976763, 178)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	if af != 0 {
		goto A
	}
B:
	ah = 1
C:
	if ah == 0 {
		b = N
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn15079(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = Fn15101(m, a2, 9169137, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ai
	if ai == 0 {
		goto D
	}
	aj = 1
E:
	if aj == 0 {
		b = N
		goto b
	}
f:
	b = 1
b:
	m.G0 = h + 16
	return b
j:
	b = 0
	goto b
d:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8965779, J, 8611485)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	Fn15028(m, 57, 252, 8909657, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	b = 0
	goto b
F:
	if p == 0 {
		C = o
		D = c
		e = v
		f = c
		E = q
		F = r
		G = s
		H = t
		g = x
		I = u
		j = y
		k = z
		l = A
		n = B
		goto c
	}
	J = 126
	goto d
e:
	C = o
	D = p
	e = v
	f = w
	E = q
	F = r
	G = s
	H = t
	g = x
	I = u
	j = y
	k = z
	l = A
	n = B
	goto c
p:
	au = Fn28015(m, 8473307, i+1)
	a = m.M
	if au == 0 {
		goto F
	}
	goto e
o:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if at != 0 {
		goto e
	}
	if q == 0 {
		C = o
		D = p
		e = v
		f = w
		E = c
		F = r
		G = s
		H = t
		g = x
		I = u
		j = y
		k = z
		l = A
		n = c
		goto c
	}
	J = 115
	goto d
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch R - 97 {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		C = o
		D = p
		e = v
		f = w
		E = q
		F = r
		G = s
		H = t
		g = x
		I = u
		j = y
		k = z
		l = A
		n = B
		goto c
	case 17:
		goto H
	default:
	}
	if R != 0 {
		goto e
	}
	if r == 0 {
		C = o
		D = p
		e = v
		f = w
		E = q
		F = c
		G = s
		H = t
		g = x
		I = u
		j = y
		k = z
		l = c
		n = B
		goto c
	}
	J = 102
	goto d
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aq != 0 {
		goto e
	}
	if t == 0 {
		C = o
		D = p
		e = v
		f = w
		E = q
		F = r
		G = s
		H = c
		g = x
		I = u
		j = y
		k = c
		l = A
		n = B
		goto c
	}
	J = 67
	goto d
l:
	ap = Fn28015(m, 8539755, i+1)
	a = m.M
	if ap != 0 {
		goto e
	}
	if o == 0 {
		C = c
		D = p
		e = v
		f = w
		E = q
		F = r
		G = s
		H = t
		g = x
		I = u
		j = c
		k = z
		l = A
		n = B
		goto c
	}
	J = 54
	goto d
H:
	as = Fn28015(m, 8549722, i+2)
	a = m.M
	if as != 0 {
		goto e
	}
	if s == 0 {
		C = o
		D = p
		e = v
		f = w
		E = q
		F = r
		G = c
		H = t
		g = c
		I = u
		j = y
		k = z
		l = A
		n = B
		goto c
	}
	J = 93
	goto d
G:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if S != 115 {
		goto I
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if T != 115 {
		goto J
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	K = ar
i:
	if K != 0 {
		goto e
	}
	if u == 0 {
		C = o
		D = p
		e = c
		f = w
		E = q
		F = r
		G = s
		H = t
		g = x
		I = c
		j = y
		k = z
		l = A
		n = B
		goto c
	}
	J = 82
	goto d
I:
	K = 115 - S
	goto i
J:
	K = 115 - T
	goto i
a:
	return 0
q:
	X = Fn15905(m, 1, 8976763, 156)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto g
	}
	b = 0
	goto b
r:
	aa = Fn15905(m, 1, 8976763, 156)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto h
	}
	b = 0
	goto b
s:
	L = 0
	aO = Fn15985(m, k, h+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = L
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if uint64(P) < 2 {
		b = L
		goto b
	}
	if 1 < uint64(base.I64_popcnt(P)) {
		b = L
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	goto t
u:
	ac = 0
	aQ = Fn15985(m, n, h+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		b = ac
		goto b
	}
	ak = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if ak == 0 {
		b = ac
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	goto v
w:
	ad = 0
	aS = Fn15985(m, l, h+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		b = ad
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if al == 0 {
		b = ad
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = al
	goto x
y:
	ae = 0
	aU = Fn15985(m, j, h+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		b = ae
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if am == 0 {
		b = ae
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = am
	goto z
A:
	ag = Fn15919(m, af, 8976763, 181)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	if ag == 0 {
		ah = 0
		goto C
	}
	goto B
D:
	Fn15026(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15027(m, 8976763, 170, 8445189)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 57, 147, O, O)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aj = O
	goto E
}
func Fn19644(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, s, aj, be, bf, n, bg, bh, t, bi, u, bj, j, o, ak, al int32
	var bk, bl, am, bm, c, bn, bo, bp, an, bq, br, d, bs, bt, bu, ao int32
	var bv, ap, bw, k, bx, aq, by, ar, bz, as, bA, at, bB, au, bC, v int32
	var bD, bE, bF, w, bG, bH, bI, bJ, bK, x, bL, l, bM, bN, y, bO int32
	var bP, bQ, bR, bS, bT, z, bU, bV, bW, bX, bY, bZ, A, b0, av, b1 int32
	var b2, b3, b4, B, b5, b6, b7, b8, b9, C, ca, D, E, F, cb, aw int32
	var cc, G, p, ax, ay, az, H, aA, aB, I, J, aC, aD, K, L, aE int32
	var N, O, aF, P, Q, aG, aH, aI, aJ, aK, aL, aM, aN, cd, R, aO int32
	var aP, S, aQ, T, U, aR, V, W, aS, X, Y, aT, aU, Z, e, f int32
	var ce, aV, aW, cf, aX, cg, ch, ci, aY, cj, ck, cl, cm, cn, co, aZ int32
	var cp, cq, cr, a0, cs, ct, cu, cv, cw, a1, cx, cy, cz, a2, cA, cB int32
	var cC, cD, cE, cF, a3, cG, aa, g, b, h, i, cH, a4, cI, a5, ab int32
	var cJ, q, a6, r, ac, ad, a7, a8, cK, cL, ae, af, ag, a9, cM, cN int32
	var ah, cO, cP, ba, bb, cQ, cR, cS, cT, cU, cV, bc, cW, bd int32
	ai = 0
	s = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aj&s != 0 {
		goto k
	}
	bd = s
l:
	return bd
k:
	be = aj & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	n = Fn15906(m, bf, 8985108, 273)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = m.G0
	j = bj - 16
	m.G0 = j
	o = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(al)
	if ak == al {
		goto m
	}
	c = Fn15082(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)+44))
	d = Fn14379(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	Fn14384(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	k = Fn14386(m, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aq = Fn14386(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = Fn14386(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	as = Fn14386(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	at = Fn14386(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	au = Fn14386(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	v = Fn14386(m, d)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if v == 0 {
		goto p
	}
	bH = Fn15088(m, c, bh)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto q
	}
	if t != 0 {
		goto r
	}
	l = 16
s:
	if 8191 <= uint32(l) {
		goto t
	}
	bP = int32(uint32(l) >> 5)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(bP)
	bQ = Fn15090(m, c, j+15, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto u
	}
	bV = l << 3
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(bV)
	bW = Fn15090(m, c, j+15, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto v
	}
	if l == 0 {
		goto e
	}
	if t != 0 {
		goto w
	}
	av = 23721104
x:
	b1 = Fn15090(m, c, av, l)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8981192, 125, 8445139)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 53, 524294, B, B)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	g = 0
	b = d
	h = B
	i = c
c:
	Fn15908(m, g, 8981192, 165)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if b != 0 {
		goto y
	}
f:
	Fn14383(m, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn15083(m, i)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.G0 = j + 16
	if h == 0 {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	cU = Fn15090(m, cS, n, cT)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		bc = s
		goto z
	}
d:
	bc = 0
z:
	Fn15908(m, n, 8985108, 279)
	a = m.M
	cW = m.ExcPending
	if cW == 0 {
		bd = bc
		goto l
	}
a:
	return 0
g:
	aa = 0
	g = aa
	b = aa
	h = ai
	i = aa
	goto c
m:
	Fn15026(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15027(m, 8981192, 64, 8445139)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	am = 0
	Fn15028(m, 53, 786690, am, am)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto g
n:
	Fn15026(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15027(m, 8981192, 70, 8445139)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	an = 0
	Fn15028(m, 53, 524294, an, an)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto g
o:
	Fn15026(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn15027(m, 8981192, 75, 8445139)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ao = 0
	Fn15028(m, 53, 524291, ao, ao)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ap = 0
	g = ap
	b = ap
	h = ai
	i = c
	goto c
p:
	Fn15026(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15027(m, 8981192, 89, 8445139)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 53, 524291, w, w)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	g = 0
	b = d
	h = w
	i = c
	goto c
q:
	Fn15026(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15027(m, 8981192, 94, 8445139)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 53, 524294, x, x)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	g = 0
	b = d
	h = x
	i = c
	goto c
r:
	l = bi
	goto s
t:
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8981192, 107, 8445139)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 53, 111, y, y)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	g = 0
	b = d
	h = y
	i = c
	goto c
u:
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8981192, 115, 8445139)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 53, 524294, z, z)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	g = 0
	b = d
	h = z
	i = c
	goto c
v:
	Fn15026(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn15027(m, 8981192, 120, 8445139)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 53, 524294, A, A)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = 0
	b = d
	h = A
	i = c
	goto c
e:
	b6 = Fn14867(m, o, k, aq, ar, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto A
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = E - 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if cb&4 != 0 {
		goto B
	}
	if E == 0 {
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(cd+F<<2)))
	aO = 0
	aP = 16
	S = int32(uint32(R) >> (uint(aP) % 32))
	if S != 0 {
		goto D
	}
	aQ = aO
E:
	if S != 0 {
		goto F
	}
	T = R
G:
	U = int32(uint32(T) >> 8)
	if U != 0 {
		goto H
	}
	aR = 0
I:
	if U != 0 {
		goto J
	}
	V = T
K:
	W = int32(uint32(V) >> 4)
	if W != 0 {
		goto L
	}
	aS = 0
M:
	if W != 0 {
		goto N
	}
	X = V
O:
	Y = int32(uint32(X) >> 2)
	if Y != 0 {
		goto P
	}
	aT = 0
Q:
	if Y != 0 {
		goto R
	}
	aU = X
S:
	Z = F<<5 | base.B2i32(R != aO) | aQ | aR | aS | aT + base.B2i32(1 < uint32(aU))
h:
	e = base.I32_div_s(Z+7, int32(8))
	f = Fn15906(m, e, 8981192, 135)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if f == 0 {
		goto T
	}
	aW = 0
	if e < aW {
		goto U
	}
	cf = Fn14419(m, aq, f, e, 0, 1)
	a = m.M
	aX = cf
V:
	if aX < 0 {
		goto b
	}
	cg = Fn15090(m, c, f, e)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto b
	}
	if e < 0 {
		goto W
	}
	ci = Fn14419(m, ar, f, e, 0, 1)
	a = m.M
	aY = ci
X:
	if aY < 0 {
		goto b
	}
	cj = Fn15090(m, c, f, e)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cm = Fn14874(m, o, cl, as, at, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto b
	}
	if e < 0 {
		goto Y
	}
	co = Fn14419(m, as, f, e, 0, 1)
	a = m.M
	aZ = co
Z:
	if aZ < 0 {
		goto b
	}
	cp = Fn15090(m, c, f, e)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto b
	}
	if e < 0 {
		goto aa
	}
	cr = Fn14419(m, at, f, e, 0, 1)
	a = m.M
	a0 = cr
ab:
	if a0 < 0 {
		goto b
	}
	cs = Fn15090(m, c, f, e)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto b
	}
	cu = Fn14874(m, o, ak, au, v, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto b
	}
	if e < 0 {
		goto ac
	}
	cw = Fn14419(m, au, f, e, 0, 1)
	a = m.M
	a1 = cw
ad:
	if a1 < 0 {
		goto b
	}
	cx = Fn15090(m, c, f, e)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto b
	}
	if e < 0 {
		goto ae
	}
	cz = Fn14419(m, v, f, e, 0, 1)
	a = m.M
	a2 = cz
af:
	if a2 < 0 {
		goto b
	}
	cA = Fn15090(m, c, f, e)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto b
	}
	cC = Fn15091(m, c, n, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		goto b
	}
	g = f
	b = d
	h = 1
	i = c
	goto c
w:
	av = t
	goto x
A:
	Fn15026(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15027(m, 8981192, 130, 8445139)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 53, 524304, C, C)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	g = 0
	b = d
	h = C
	i = c
	goto c
B:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < aw {
		goto ag
	}
	aM = D
ah:
	if E != 0 {
		goto ai
	}
	aN = 0
aj:
	Z = aN
	goto h
ag:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	G = cc
	p = F
	ax = D
	ay = aw
	az = D
ak:
	if p != 0 {
		goto al
	}
	H = -1
am:
	aA = 0
	aB = 16
	I = *(*int32)(unsafe.Add(a, uint32(G)))
	J = int32(uint32(I) >> (uint(aB) % 32))
	if J != 0 {
		goto an
	}
	aC = aA
ao:
	aD = 0
	if J != 0 {
		goto ap
	}
	K = I
aq:
	L = int32(uint32(K) >> 8)
	if L != 0 {
		goto ar
	}
	aE = aD
as:
	if L != 0 {
		goto at
	}
	N = K
au:
	O = int32(uint32(N) >> 4)
	if O != 0 {
		goto av
	}
	aF = 0
aw:
	if O != 0 {
		goto ax
	}
	P = N
ay:
	Q = int32(uint32(P) >> 2)
	if Q != 0 {
		goto az
	}
	aG = 0
aA:
	if Q != 0 {
		goto aB
	}
	aH = P
aC:
	if p != 0 {
		goto aD
	}
	aI = aC | base.B2i32(I != aD) | aE | aF | aG + base.B2i32(1 < uint32(aH))
aE:
	aJ = (H^-1)&32 + ax + aI
	aK = 1
	aL = ay - aK
	if aL != 0 {
		G = G + 4
		p = p - aK
		ax = aJ
		ay = aL
		az = H
		goto ak
	}
	aM = aJ
	goto ah
al:
	H = az
	goto am
an:
	aC = aB
	goto ao
ap:
	K = J
	goto aq
ar:
	aE = 8
	goto as
at:
	N = L
	goto au
av:
	aF = 4
	goto aw
ax:
	P = O
	goto ay
az:
	aG = 2
	goto aA
aB:
	aH = Q
	goto aC
aD:
	aI = aA
	goto aE
ai:
	aN = aM
	goto aj
C:
	Z = 0
	goto h
D:
	aQ = aP
	goto E
F:
	T = S
	goto G
H:
	aR = 8
	goto I
J:
	V = U
	goto K
L:
	aS = 4
	goto M
N:
	X = W
	goto O
P:
	aT = 2
	goto Q
R:
	aU = Y
	goto S
T:
	aV = 0
	g = aV
	b = d
	h = aV
	i = c
	goto c
b:
	Fn15026(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn15027(m, 8981192, 158, 8445139)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a3 = 0
	Fn15028(m, 53, 786691, a3, a3)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	g = f
	b = d
	h = aW
	i = c
	goto c
U:
	aX = -1
	goto V
W:
	aY = -1
	goto X
Y:
	aZ = -1
	goto Z
aa:
	a0 = -1
	goto ab
ac:
	a1 = -1
	goto ad
ae:
	a2 = -1
	goto af
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a4 != 0 {
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a5 = cI - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a5
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(cJ+a5<<2)))
	if uint32(ab) <= uint32(q) {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = ab - q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 - r
	ac = 1
	ad = (a6 - ac) & 15
	if r&ac == 0 {
		ae = r
		af = ad
		goto j
	}
	a7 = 1
	a8 = r - a7
	if ad != 0 {
		ae = a8
		af = ad - a7
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	ae = a8
	af = 15
j:
	if ab == q+ac {
		goto i
	}
	ag = af
	a9 = ae
aG:
	if ag == 0 {
		goto aH
	}
	ah = ag - 1
aI:
	if ah != 0 {
		goto aJ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	ba = 15
aK:
	bb = a9 - 2
	if bb != 0 {
		ag = ba
		a9 = bb
		goto aG
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 - 1
	goto f
aH:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	ah = 15
	goto aI
aJ:
	ba = ah - 1
	goto aK
}
func Fn20775(m *base.Module, l0 int32) int32 {
	a := m.M
	var aM, aN, aO, c, V, W, X, r, s, Y, Z, aa, ab, i, t, aP int32
	var aQ, b, G, aR, aS, u, aT, ac, v, aU, ad, H, ae, w, aV, af int32
	var I, aW, aX, aY, aZ, a0, f, j, a1, ag, d, J, a2, ah, ai, aj int32
	var a3, ak, a4, K, L, N, a5, a6, a7, al, am, an, a8, a9, ba, bb int32
	var e, O, bc, bd, ao, be, ap, aq, l, x, p, ar, bf, P, bg, as int32
	var bh, bi, bj, bk, bl, at, au, bm, bn, bo, bp, k, av, bq, g, aw int32
	var y, br, bs, bt, bu, z, ax, ay, A, n, az, bv, bw, B, q, aA int32
	var bx, h, aB, C, by, bz, bA, bB, D, aC, aD, E, o, aE, bC, bD int32
	var Q, bE, R, S, T, aF, bF, bG, bH, aG, U, bI, F, bJ, bK, bL int32
	var bM, bN, aH, bO, aI, aJ, aK, bP, aL, bQ int32
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l0
	V = aM
	W = aN
	X = aO
	r = l0 + 28
	s = l0 + 72
v:
	Y = 1
	Z = V&255 - Y
	aa = *(*int32)(unsafe.Add(a, uint32(r+Z<<2)))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(s+Z<<(uint(Y)%32)))))
	i = W
	t = X
w:
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if t < aP {
		goto x
	}
y:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aJ != 0 {
		i = aJ
		t = aI
		goto w
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if !(uint32(bP) <= uint32(aK)) {
		aL = aK + 1
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(aL)
		bQ = *(*int32)(unsafe.Add(a, uint32(c)))
		V = aL
		W = bQ
		X = aI
		goto v
	}
z:
	return 0
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b = aQ + t*48
	G = t
A:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aR != aa {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aS != ab {
		goto a
	}
	if base.B2i32(ab != -2) == 0 {
		goto B
	}
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if 2 <= uint32(aY) {
		goto D
	}
E:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if f&2048 == 0 {
		e = f
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if 10 < uint32(j) {
		e = f
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if ag == 0 {
		e = f
		goto b
	}
	d = ag
F:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&532480 != 0 {
		goto G
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ak = a3
H:
	if J&32 != 0 {
		e = f
		goto b
	}
	if ak&255 != 168 {
		e = f
		goto b
	}
	if j == 0 {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	K = r
	L = s
	N = 0
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4 == a5 {
		goto K
	}
L:
	al = N + 1
	if j != al {
		K = K + 4
		L = L + 2
		N = al
		goto J
	}
M:
	an = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	*(*uint16)(unsafe.Add(a, uint32(s+j<<(uint(an)%32)))) = uint16(a8)
	a9 = j + an
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(r+j<<2))) = ba
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	e = bb
b:
	O = e & 65535
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if O&bc == 0 {
		goto a
	}
	if O&256 != 0 {
		U = e
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd == 0 {
		U = e
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(be)))
	if O&1 != 0 {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = base.I32_extend8_s(ao)
	bx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = Fn20638(m, bx)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != 0 {
		goto O
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if by&16 != 0 {
		goto P
	}
	if h != 0 {
		E = h
		goto i
	}
	o = 1
c:
	if o == 0 {
		goto a
	}
	aE = Fn20152(m, ap, q)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto j
	}
	if aE == 0 {
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aE)))
	Q = bD
l:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = Q
	S = bE
R:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T == aF {
		goto S
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[121]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[121]))))
	if bG != bH {
		goto a
	}
T:
	aG = 1
	R = R + aG
	S = S + aG
	goto R
a:
	aH = G + 1
	bO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aH < bO {
		b = b + 48
		G = aH
		goto A
	}
	goto y
B:
	u = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if ac == u {
		H = u
		goto m
	}
	v = ac
U:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if aU&32 == 0 {
		H = v
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad != 0 {
		v = ad
		goto U
	}
	H = 0
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae == 0 {
		I = u
		goto n
	}
	w = ae
V:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if aV&32 == 0 {
		goto W
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if af != 0 {
		w = af
		goto V
	}
	I = u
n:
	aW = Fn20718(m, 0, H, I, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto j
	}
	if aW != 0 {
		goto a
	}
	goto C
W:
	I = w
	goto n
j:
	return 0
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if a0&1 != 0 {
		goto a
	}
	goto E
G:
	if J&524288 != 0 {
		goto X
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah != 114 {
		ak = ah
		goto H
	}
	ai = d + 12
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		d = aj
		goto F
	}
	e = f
	goto b
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = a2 + 8
	goto Y
o:
	if j != am {
		e = f
		goto b
	}
	goto M
I:
	am = 0
	goto o
K:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	if a6 == a7 {
		am = N
		goto o
	}
	goto L
h:
	if U&130 == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if F == 0 {
		goto g
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bJ != 168 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if bK != bL {
		goto g
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(F)+32)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if bM == bN {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G + 1
	return b
N:
	aq = m.G0
	l = aq + -64
	m.G0 = l
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ar == 176 {
		goto Z
	}
	P = ar
aa:
	if P != 177 {
		goto ab
	}
	as = p
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(as)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi < 2 {
		k = x
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	bj = 54
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	at = bl<<4 - 16
	au = 8
	bm = *(*int32)(unsafe.Add(a, uint32(bk+at+au)))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+at+au)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bp
	k = aq + -52
p:
	av = base.I32_extend8_s(ao & 255)
	bq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = Fn20638(m, bq)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aw != 0 {
		goto ad
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if br&16 != 0 {
		goto ae
	}
	if g != 0 {
		A = g
		goto k
	}
	n = 1
d:
	if n == 0 {
		B = 0
		goto q
	}
	az = Fn20152(m, ap, k)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto j
	}
	if az == 0 {
		B = 23767616
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	B = bw
q:
	m.G0 = l - -64
	if B != 0 {
		Q = B
		goto l
	}
	goto a
Z:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	P = bf
	goto aa
ab:
	if P != 139 {
		k = x
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+20))
	as = bg
	goto ac
e:
	n = base.B2i32(66 < av)
	goto d
k:
	if A < 66 {
		goto af
	}
	if A != 66 {
		goto e
	}
	n = base.B2i32(av == 66)
	goto d
r:
	if y < 65 {
		goto ag
	}
	ay = y
ah:
	A = ay | 64
	goto k
ad:
	y = Fn20638(m, aw)
	a = m.M
	if g < 65 {
		goto r
	}
	if y < 65 {
		goto r
	}
	if 66 < uint32(g) {
		goto e
	}
	if 66 < uint32(y) {
		goto e
	}
	n = 1
	goto d
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	z = Fn20638(m, bu)
	a = m.M
	if g < 65 {
		goto s
	}
	if z < 65 {
		goto s
	}
	if 66 < uint32(g) {
		goto e
	}
	if 66 < uint32(z) {
		goto e
	}
	n = 1
	goto d
s:
	if z < 65 {
		goto ai
	}
	ax = z
aj:
	A = ax | 64
	goto k
ai:
	ax = g
	goto aj
ag:
	ay = g
	goto ah
af:
	n = 1
	goto d
f:
	o = base.B2i32(66 < aA)
	goto c
i:
	if E < 66 {
		goto ak
	}
	if E != 66 {
		goto f
	}
	o = base.B2i32(aA == 66)
	goto c
t:
	if C < 65 {
		goto al
	}
	aD = C
am:
	E = aD | 64
	goto i
O:
	C = Fn20638(m, aB)
	a = m.M
	if h < 65 {
		goto t
	}
	if C < 65 {
		goto t
	}
	if 66 < uint32(h) {
		goto f
	}
	if 66 < uint32(C) {
		goto f
	}
	o = 1
	goto c
P:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	D = Fn20638(m, bB)
	a = m.M
	if h < 65 {
		goto u
	}
	if D < 65 {
		goto u
	}
	if 66 < uint32(h) {
		goto f
	}
	if 66 < uint32(D) {
		goto f
	}
	o = 1
	goto c
u:
	if D < 65 {
		goto an
	}
	aC = D
ao:
	E = aC | 64
	goto i
an:
	aC = h
	goto ao
al:
	aD = h
	goto am
ak:
	o = 1
	goto c
Q:
	Q = 23767616
	goto l
S:
	if T != 0 {
		goto T
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	U = bF
	goto h
	goto z
}
func Fn20832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, i, j, aa, ab, ac, k, ad, ae, l, n, af, ag, ah, ai, aj int32
	var o, ak, al, p, b, q, am, c, r, an, ao, s, ap, aq, t, u int32
	var ar, v, h, w, x, y, as, at, au, av, aw, z, ax, ay, A, d int32
	var B, az, e, C, aA, aB, D, aC, aD, E, F, aE, G, H, I, aF int32
	var aG, aH, aI, J, K, aJ, aK, aL, aM, L, N, aN, aO, aP, aQ, f int32
	var O, P, aR, aS, aT, aU, Q, R, aV, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, a2, V, W, a3, a4, a5, a6, X, Y, Z, a7, a8, a9, ba int32
	g = 0
	if l4 == g {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i + 5
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = ac + i
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
g:
	if 2 <= uint32(l2) {
		goto n
	}
	if l2 != 0 {
		goto e
	}
	f = 1
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = O + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(P) < uint32(aR) {
		goto o
	}
	Fn19934(m, l0, l5, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = Q + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aV) <= uint32(R) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = 63
	*(*uint8)(unsafe.Add(a, uint32(aX+Q))) = uint8(aY)
q:
	if l2 == 1 {
		goto b
	}
	S = l2 - 1
r:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = T + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aZ) <= uint32(U) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = 44
	*(*uint8)(unsafe.Add(a, uint32(a1+T))) = uint8(a2)
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = V + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a3) <= uint32(W) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = 63
	*(*uint8)(unsafe.Add(a, uint32(a5+V))) = uint8(a6)
v:
	X = S - 1
	if X != 0 {
		S = X
		goto r
	}
	if uint32(l2) < 2 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = Y + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a7) <= uint32(Z) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = 41
	*(*uint8)(unsafe.Add(a, uint32(a9+Y))) = uint8(ba)
b:
	return
m:
	Fn19934(m, l0, 9296553, 5)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto g
	}
a:
	return
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(aj+l3<<1))))
	switch o - 65534 {
	case 0:
		b = 9139997
		goto i
	case 1:
		goto x
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p = *(*int32)(unsafe.Add(a, uint32(al+base.I32_extend16_s(o)*12)))
	if p == 0 {
		goto y
	}
	b = p
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = Fn28022(m, b)
	a = m.M
	c = am & 1073741823
	r = q + c
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(an) <= uint32(r) {
		t = b
		u = c
		goto j
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if c == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ao+q, b, c)
c:
	if l2 == 1 {
		f = g
		goto h
	}
	v = 1
	h = l3<<(uint(v)%32) + 2
	w = l2 - v
z:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = x + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(as) <= uint32(y) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 44
	*(*uint8)(unsafe.Add(a, uint32(au+x))) = uint8(av)
B:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(aw+h))))
	switch z - 65534 {
	case 0:
		d = 9139997
		goto k
	case 1:
		goto C
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ay+base.I32_extend16_s(z)*12)))
	if A == 0 {
		goto D
	}
	d = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = Fn28022(m, d)
	a = m.M
	e = az & 1073741823
	C = B + e
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aA) <= uint32(C) {
		E = d
		F = e
		goto l
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	if e == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aB+B, d, e)
d:
	G = w - 1
	if G != 0 {
		h = h + 2
		w = G
		goto z
	}
	if uint32(l2) < 2 {
		f = g
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = H + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aF) <= uint32(I) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = 41
	*(*uint8)(unsafe.Add(a, uint32(aH+H))) = uint8(aI)
F:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = J + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aJ) <= uint32(K) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(aL+J))) = uint8(aM)
H:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = L + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aN) <= uint32(N) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = 40
	*(*uint8)(unsafe.Add(a, uint32(aP+L))) = uint8(aQ)
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = 40
	*(*uint8)(unsafe.Add(a, uint32(ah+l))) = uint8(ai)
	goto e
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l + 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) < uint32(af) {
		goto J
	}
	Fn19934(m, l0, 9260380, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
j:
	Fn19934(m, l0, t, u)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
y:
	s = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ap) < uint32(aq) {
		goto c
	}
	t = s
	u = s
	goto j
x:
	b = 8890828
	goto i
A:
	Fn19934(m, l0, 9227519, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto B
l:
	Fn19934(m, l0, E, F)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
D:
	D = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aC) < uint32(aD) {
		goto d
	}
	E = D
	F = D
	goto l
C:
	d = 8890828
	goto k
E:
	Fn19934(m, l0, 9260179, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto F
G:
	Fn19934(m, l0, l5, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto H
I:
	Fn19934(m, l0, 9260380, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(aS+O))) = uint8(aT)
	if f == 0 {
		goto f
	}
	goto b
p:
	Fn19934(m, l0, 9139771, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto q
s:
	Fn19934(m, l0, 9227519, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto t
u:
	Fn19934(m, l0, 9139771, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto v
w:
	Fn19934(m, l0, 9260179, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return
}
func Fn20932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, ep, h, eq, l, n, aA, er, es, b9, F, et, eu, ev, ew, G int32
	var ca, cb, ex, ey, ez, eA, o, cc, p, aB, eB, eC, cd, H, eD, eE int32
	var eF, eG, eH, eI, ce, cf, eJ, W, aC, aD, cg, eK, X, eL, eM, eN int32
	var eO, ch, eP, eQ, aE, i, ci, Y, eR, cj, Z, ck, eS, cl, aF, eT int32
	var cm, eU, eV, cn, eW, co, aG, eX, I, eY, aH, cp, aI, d, b, J int32
	var eZ, cq, aJ, e0, cr, e1, e2, aK, e3, e4, e5, cs, aa, ct, e6, cu int32
	var e7, e8, e9, fa, fb, cv, fc, cw, fd, cx, cy, fe, ff, fg, aL, aM int32
	var fh, aN, cz, aO, fi, cA, cB, aP, fj, aQ, ab, cC, fk, fl, cD, fm int32
	var fn, aR, cE, fo, fp, fq, cF, cG, cH, ac, aS, fr, fs, ft, aT, aU int32
	var fu, fv, cI, cJ, fw, fx, cK, aV, cL, fy, aW, aX, fz, fA, aY, fB int32
	var fC, ad, ae, K, cM, cN, cO, fD, cP, aZ, L, a0, a1, cQ, a2, a3 int32
	var cR, a4, cS, N, cT, cU, cV, fE, a5, a6, O, fF, a7, fG, fH, a8 int32
	var a9, ba, af, e, c, P, fI, cW, bb, fJ, cX, fK, fL, bc, fM, fN int32
	var fO, cY, ag, cZ, fP, c0, fQ, fR, fS, fT, fU, c1, fV, c2, fW, c3 int32
	var c4, fX, fY, fZ, bd, be, f0, bf, c5, bg, f1, c6, c7, bh, f2, bi int32
	var ah, c8, f3, f4, c9, f5, f6, bj, da, f7, f8, f9, db, dc, dd, ai int32
	var bk, ga, gb, gc, bl, bm, gd, ge, de, df, gf, gg, dg, bn, dh, gh int32
	var bo, bp, gi, gj, bq, gk, gl, aj, ak, Q, di, dj, dk, gm, dl, br int32
	var R, bs, bt, dm, bu, bv, dn, bw, do, S, dp, dq, dr, gn, bx, by int32
	var T, gp, bz, gq, gr, bA, al, ds, bB, am, bC, bD, gs, bE, dt, gt int32
	var du, dv, an, gu, dw, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG int32
	var dx, gH, gI, q, gJ, dy, gK, r, ao, U, dz, dA, bF, dB, ap, dC int64
	var dD, bG, aq, dE, bH, dF, bI, bJ, dG, dH, dI, s, y, bK, dJ, dK int64
	var dL, bL, bM, ar, bN, dM, dN, j, gL, gM, gN, gO, dO, dP, dQ, as int64
	var dR, bO, dS, dT, t, dU, dV, at, bP, bQ, dW, bR, z, bS, u, dX int64
	var dY, A, f, au, V, dZ, d0, bT, d1, av, d2, d3, bU, aw, d4, bV int64
	var d5, bW, bX, d6, d7, d8, v, B, bY, d9, ea, eb, bZ, b0, ax, b1 int64
	var ec, ed, k, gP, gQ, gR, gS, ee, ef, eg, ay, eh, b2, ei, ej, w int64
	var ek, el, az, b3, b4, em, b5, C, b6, x, en, eo, D, g int64
	var b7, b8 float64
	_, _, _, _ = ew, eG, gA, gC
	E = 0
	dx = 0
	ep = m.G0
	h = ep - 320
	m.G0 = h
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(eq)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if aA&36 != 0 {
		goto ac
	}
	if aA&8 != 0 {
		goto ad
	}
	if aA&18 == 0 {
		q = dx
		goto f
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if er == 0 {
		q = dx
		goto f
	}
	es = m.G0
	b9 = 16
	F = es - b9
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	ew = Fn20109(m, et, F+8, eu, ev)
	a = m.M
	gI = *(*int64)(unsafe.Add(a, uint32(F)+8))
	m.G0 = F + b9
	q = gI
f:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if G == 0 {
		o = E
		goto p
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	cb = 514
	if ca&cb != cb {
		goto w
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	if ex != 1 {
		goto w
	}
	ey = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = ey
p:
	cc = base.I32_wrap_i64(q)
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if aB&36 != 0 {
		goto ae
	}
	if aB&8 != 0 {
		goto af
	}
	dy = 0
	if aB&18 == 0 {
		r = dy
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eB == 0 {
		r = dy
		goto g
	}
	eC = m.G0
	cd = 16
	H = eC - cd
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	eG = Fn20109(m, eD, H+8, eE, eF)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(H)+8))
	m.G0 = H + cd
	r = gK
g:
	eH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+cc<<4)))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+364))
	*(*int32)(unsafe.Add(a, uint32(l)+364)) = 0
	cf = Fn20920(m, h+32, eI, l, o, base.B2i32(cc == 1))
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto e
	}
	if cf == 0 {
		goto ag
	}
	X = cf
ah:
	Fn20927(m, h+32)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+364)) = ce
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+16)))
	if eN&1 == 0 {
		goto x
	}
	if X != 2 {
		goto ai
	}
	ch = 8590136
aj:
	Fn20062(m, l0, ch, -1, 1, 0)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto e
	}
x:
	m.G0 = h + 320
	return
ac:
	gH = *(*int64)(unsafe.Add(a, uint32(n)))
	q = gH
	goto f
ad:
	b7 = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(b7, float64(-9.223372036854775e+18)) != 0 {
		goto ak
	}
	if base.F64_gt(b7, float64(9.223372036854775e+18)) != 0 {
		goto al
	}
	q = base.I64_trunc_sat_f64_s(b7)
	goto f
ak:
	q = int64(-9223372036854775807 - 1)
	goto f
al:
	q = 9223372036854775807
	goto f
w:
	if ca&1 != 0 {
		o = E
		goto p
	}
	ez = Fn19937(m, G, 1)
	a = m.M
	eA = m.ExcPending
	if eA == 0 {
		o = ez
		goto p
	}
e:
	return
ae:
	gJ = *(*int64)(unsafe.Add(a, uint32(p)))
	r = gJ
	goto g
af:
	b8 = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(b8, float64(-9.223372036854775e+18)) != 0 {
		goto am
	}
	if base.F64_gt(b8, float64(9.223372036854775e+18)) != 0 {
		goto an
	}
	r = base.I64_trunc_sat_f64_s(b8)
	goto g
am:
	r = int64(-9223372036854775807 - 1)
	goto g
an:
	r = 9223372036854775807
	goto g
ao:
	eQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aE = eQ + aD*12
	i = *(*int32)(unsafe.Add(a, uint32(h)+312))
	if aD < aC-1 {
		goto ap
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aE-12)))
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if cn != eW {
		goto aq
	}
	I = i
ar:
	eY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aH = eY
as:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(h)+316)) = cp
	aI = cp
at:
	d = aI + aH
	b = h + 316
	ao = 0
	U = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[124]))))
	switch eZ {
	case 0:
		goto au
	case 1:
		goto av
	case 2, 27:
		t = U
		goto h
	case 3:
		goto y
	case 4, 5:
		goto aw
	case 6:
		goto ax
	case 7:
		goto ay
	case 8:
		goto az
	case 9:
		goto aA
	case 10:
		goto aB
	case 11:
		goto aC
	case 12:
		goto aD
	case 13:
		goto aE
	case 14:
		goto aF
	case 15:
		goto aG
	case 16:
		goto aH
	case 17:
		goto aI
	case 18:
		goto aJ
	case 19:
		goto aK
	case 20:
		goto aL
	case 21:
		goto aM
	case 22:
		goto aN
	case 23:
		goto aO
	case 24:
		goto aP
	case 25:
		goto aQ
	case 26:
		goto aR
	default:
	case 29:
		goto aS
	case 30:
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
c:
	A = 1
j:
	f = A
a:
	a8 = aI + base.I32_wrap_i64(f)
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+316))
	if a9&-2 == 184 {
		aI = a8
		goto at
	}
	if a9 != 22 {
		bC = a8
		bD = a9
		goto z
	}
	ba = a8
	af = 1
aU:
	e = ba + aH
	c = h + 316
	au = 0
	V = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[124]))))
	switch fI {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2, 27:
		w = V
		goto i
	case 3:
		goto A
	case 4, 5:
		goto aX
	case 6:
		goto aY
	case 7:
		goto aZ
	case 8:
		goto a0
	case 9:
		goto a1
	case 10:
		goto a2
	case 11:
		goto a3
	case 12:
		goto a4
	case 13:
		goto a5
	case 14:
		goto a6
	case 15:
		goto a7
	case 16:
		goto a8
	case 17:
		goto a9
	case 18:
		goto ba
	case 19:
		goto bb
	case 20:
		goto bc
	case 21:
		goto bd
	case 22:
		goto be
	case 23:
		goto bf
	case 24:
		goto bg
	case 25:
		goto bh
	case 26:
		goto bi
	default:
	case 29:
		goto bj
	case 30:
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
d:
	D = 1
k:
	g = D
b:
	bA = ba + base.I32_wrap_i64(g)
	al = *(*int32)(unsafe.Add(a, uint32(h)+316))
	switch al - 22 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	if al != 186 {
		bB = al
		am = af
		goto q
	}
	bC = bA
	bD = al
z:
	gs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bE = gs + bC
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bE
	if bD != 25 {
		aH = bE
		goto as
	}
	dt = bE - 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dt
	gt = *(*int32)(unsafe.Add(a, uint32(W)+44))
	du = dt
	dv = o + gt
bn:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dv
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = du - o
	an = Fn20114(m, l, 8558448, h+16)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto e
	}
	dw = -1
	Fn20062(m, l0, an, dw, 1, dw)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto e
	}
	if an != 0 {
		goto bo
	}
bp:
	Fn20927(m, h+32)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+364)) = ce
	goto x
ag:
	W = *(*int32)(unsafe.Add(a, uint32(h)+280))
	if W == 0 {
		goto B
	}
	aC = int32(*(*int16)(unsafe.Add(a, uint32(W)+34)))
	if aC == 1 {
		goto B
	}
	aD = base.I32_wrap_i64(r)
	if aD < aC {
		goto ao
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 122761
	*(*int32)(unsafe.Add(a, uint32(h))) = 8646157
	cg = 11
	Fn19918(m, cg, 9006668, h)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto e
	}
	X = cg
	goto ah
ai:
	eO = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[125])))
	ch = eO
	goto aj
ap:
	ci = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ci == 0 {
		Z = E
		goto r
	}
	if i == 0 {
		Z = E
		goto r
	}
	Y = i
bq:
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ci == eR {
		goto br
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cj != 0 {
		Y = cj
		goto bq
	}
	Z = E
r:
	ck = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if ck != eS {
		goto bs
	}
	cm = i
bt:
	eU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	du = eU
	dv = eV
	goto bn
br:
	Z = Y
	goto r
bs:
	cl = i
bu:
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if eT != ck {
		cl = aF
		goto bu
	}
	cm = aF
	goto bt
aq:
	co = i
bv:
	aG = *(*int32)(unsafe.Add(a, uint32(co)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eX != cn {
		co = aG
		goto bv
	}
	I = aG
	goto ar
l:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(O&255)+uint32(_consts[126]))))
	if fF&70 == 0 {
		A = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	a7 = base.I32_wrap_i64(u) + d + 1
	dX = u
bw:
	dY = dX + 1
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+uint32(_consts[126]))))
	if fH&70 != 0 {
		a7 = a7 + 1
		dX = dY
		goto bw
	}
	A = dY
	goto j
s:
	ad = 0
	at = ao
	ae = cy
	K = cx
bx:
	if uint32((ae-58)&255) <= 245 {
		goto by
	}
	cO = K
bz:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(d+1)))))
	ad = ad + 1
	at = at + 1
	ae = fD
	K = cO
	goto bx
h:
	aY = d + base.I32_wrap_i64(t)
	dU = t - 1
bA:
	dV = dU + 1
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[126]))))
	if fC&70 != 0 {
		aY = aY + 1
		dU = dV
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = dV
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 110
	goto c
aS:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = 0
	goto a
aT:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fz != 187 {
		t = U
		goto h
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fA != 191 {
		t = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	f = 3
	goto a
au:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fx != 39 {
		t = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 155
	cK = d + 1
	dQ = 1
bB:
	as = dQ + 1
	aV = cK + 1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[126]))))
	if fy&8 != 0 {
		cK = aV
		dQ = as
		goto bB
	}
	if cL == 39 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	aW = aV
	bO = as
bE:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if aX == 0 {
		goto D
	}
	if aX == 39 {
		goto D
	}
	aW = aW + 1
	bO = bO + 1
	goto bE
av:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+uint32(_consts[124]))))
	if 2 < uint32(fn) {
		t = U
		goto h
	}
	aR = d + 2
	dN = 1
bF:
	j = dN + 1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[124]))))
	if uint32(fo) < 3 {
		aR = aR + 1
		dN = j
		goto bF
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[126]))))
	if fp&70 != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(j)-1))))
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[121]))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[121]))))
	gN = base.I64_rem_s(j^(gL*3^gM<<2), int64(127))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gN))+uint32(_consts[127]))))
	if cG != 0 {
		goto bH
	}
E:
	f = j
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cA == 0 {
		goto bI
	}
	cB = cA
	s = 1
	y = ao
bJ:
	aP = cB & 255
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[126]))))
	if fj&70 != 0 {
		goto bK
	}
	if aP != 40 {
		goto F
	}
	if y <= 0 {
		goto F
	}
	aQ = d + base.I32_wrap_i64(s) + 1
	bK = s + 1
bL:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ab == 0 {
		goto bM
	}
	dJ = bK + 1
	if ab != 41 {
		goto bN
	}
bO:
	if ab == 41 {
		A = dJ
		goto j
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = bK
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	aO = d + 1
	dH = ao
bP:
	dI = dH + 1
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if 246 <= uint32((fi-58)&255) {
		aO = aO + 1
		dH = dI
		goto bP
	}
	A = dI
	goto j
bQ:
	aN = d + 1
	bJ = 1
bR:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cz == 0 {
		goto bS
	}
	dG = bJ + 1
	if cz != 93 {
		aN = aN + 1
		bJ = dG
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = dG
	goto a
y:
	cx = 156
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cy != 48 {
		goto s
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fe|32 != 120 {
		goto s
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[126]))))
	if fg&8 == 0 {
		goto s
	}
	aL = d + 3
	bI = 3
bT:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[126]))))
	if fh&8 == 0 {
		goto bU
	}
bV:
	aL = aL + 1
	bI = bI + 1
	goto bT
aR:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 245 < uint32((fd-58)&255) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 142
	goto c
bW:
	if J == 39 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = aq
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = dF
	goto a
bY:
	bG = 1
	cv = cq
bZ:
	if J == cv&255 {
		goto b0
	}
	dE = bG
b1:
	bH = dE + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bH)))))
	if cw != 0 {
		bG = bH
		cv = cw
		goto bZ
	}
	dF = bH
	goto G
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 115
	goto c
aP:
	*(*int32)(unsafe.Add(a, uint32(b))) = 103
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	goto c
aB:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fb != 124 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 112
	f = 2
	goto a
aG:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fa != 61 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	f = 2
	goto a
aE:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch e9 - 61 {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55
	goto c
aD:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch e8 - 60 {
	case 0:
		goto b6
	case 1:
		goto b7
	case 2:
		goto b8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = 54
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if e7 == 61 {
		goto b9
	}
	dD = 1
ca:
	f = dD
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(b))) = 111
	goto c
aH:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if e5 != 42 {
		goto C
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cs == 0 {
		goto C
	}
	aa = d + 3
	ap = 3
	ct = cs
cb:
	if ct&255 == 42 {
		goto cc
	}
cd:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cu == 0 {
		dC = ap
		goto H
	}
	aa = aa + 1
	ap = ap + 1
	ct = cu
	goto cb
aM:
	*(*int32)(unsafe.Add(a, uint32(b))) = 109
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(b))) = 107
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	goto c
aC:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch e2 - 45 {
	case 0:
		goto ce
	default:
	case 17:
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 108
	goto c
ay:
	aJ = d + 1
	dz = ao
cg:
	dA = dz + 1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cr = 1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[126]))))
	if e1&cr != 0 {
		aJ = aJ + cr
		dz = dA
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	f = dA
	goto a
az:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cq != 0 {
		goto bY
	}
	dF = 1
	goto G
aA:
	if J != 93 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = 1
	goto a
cf:
	*(*int32)(unsafe.Add(a, uint32(b))) = 113
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if e4 == 62 {
		goto ch
	}
	dB = 2
ci:
	f = dB
	goto a
ce:
	aK = d + 2
	bF = 2
cj:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	switch e3 {
	case 0, 10:
		goto ck
	default:
	}
	aK = aK + 1
	bF = bF + 1
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	f = bF
	goto a
ch:
	dB = 3
	goto ci
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	f = dC
	goto a
cl:
	dC = ap + 1
	goto H
cc:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if e6 == 47 {
		goto cl
	}
	goto cd
b9:
	dD = 2
	goto ca
b6:
	*(*int32)(unsafe.Add(a, uint32(b))) = 105
	f = 2
	goto a
b8:
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	f = 2
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(b))) = 56
	f = 2
	goto a
b5:
	*(*int32)(unsafe.Add(a, uint32(b))) = 106
	f = 2
	goto a
b4:
	*(*int32)(unsafe.Add(a, uint32(b))) = 58
	f = 2
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	goto c
b2:
	*(*int32)(unsafe.Add(a, uint32(b))) = 104
	goto c
b0:
	aq = bG + 1
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(aq)))))
	if fc != J {
		goto bW
	}
	dE = aq
	goto b1
bX:
	*(*int32)(unsafe.Add(a, uint32(b))) = 118
	f = aq
	goto a
bU:
	if aM != 95 {
		u = bI
		O = aM
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 183
	goto bV
bS:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = bJ
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = dM
	goto a
bI:
	dM = 1
	goto I
cm:
	if bN != 0 {
		A = ar
		goto j
	}
	dM = ar
	goto I
t:
	goto cm
J:
	bM = dL + 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bM)))))
	if cD != 0 {
		cB = cD
		s = bM
		y = bL
		goto bJ
	}
	ar = bM
	bN = bL
	goto t
bK:
	dL = s
	bL = y + 1
	goto J
F:
	if aP != 58 {
		ar = s
		bN = y
		goto t
	}
	dK = s + 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(dK)))))
	if fl != 58 {
		ar = s
		bN = y
		goto t
	}
	dL = dK
	bL = y
	goto J
bN:
	cC = 1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[126]))))
	if fk&cC == 0 {
		aQ = aQ + cC
		bK = dJ
		goto bL
	}
	goto bO
bG:
	t = j + 1
	goto h
K:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[128]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = fw
	goto E
bH:
	cH = cG
cn:
	ac = cH & 255
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[129]))))
	if j != gO {
		goto n
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[130]))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[131]))))
	if cF&223 != fr {
		goto n
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[132]))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fs != ft&223 {
		goto n
	}
	if j < 3 {
		goto K
	}
	dO = j - 2
	aT = d + 2
	aU = aS + 23764818
co:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if fu != fv&223 {
		goto n
	}
	cI = 1
	dP = dO - 1
	if dP != 0 {
		dO = dP
		aT = aT + cI
		aU = aU + cI
		goto co
	}
	goto K
n:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[133]))))
	if cJ != 0 {
		cH = cJ
		goto cn
	}
	goto E
L:
	f = dT + dS
	goto a
bC:
	dR = 1
	if as&dR == 0 {
		dS = as
		dT = dR
		goto L
	}
	goto bD
cp:
	dS = bO
	dT = base.I64_extend_i32_u(base.B2i32(aX != 0))
	goto L
D:
	goto cp
M:
	if (N|32)&255 != 101 {
		u = z
		O = N
		goto l
	}
	cU = d + cS
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+1))))
	if uint32((cV-58)&255) <= 245 {
		goto cq
	}
cr:
	if cT == 156 {
		goto cs
	}
ct:
	a5 = base.I32_wrap_i64(z) + d + 2
	bS = z + 2
cu:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32((a6-58)&255) <= 245 {
		goto cv
	}
cw:
	a5 = a5 + 1
	bS = bS + 1
	goto cu
N:
	L = cP
	bQ = at
	a1 = 154
	a2 = K
	aZ = L
	bP = bQ
	a0 = a1
	cQ = a2
O:
	if aZ == 0 {
		goto cx
	}
	a3 = base.I32_wrap_i64(bP)
	dW = bP
cy:
	cR = a3 + 1
	bR = dW + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+(d+1)))))
	if 245 < uint32((a4-58)&255) {
		a3 = cR
		dW = bR
		goto cy
	}
	if a4&255 != 95 {
		cS = cR
		z = bR
		N = a4
		cT = cQ
		goto M
	}
	L = 0
	bQ = bR
	a1 = 183
	aZ = L
	bP = bQ
	a0 = a1
	goto O
cz:
	cP = 1
	goto N
by:
	cM = ae & 255
	if cM == 95 {
		cN = 183
		*(*int32)(unsafe.Add(a, uint32(b))) = cN
		cO = cN
		goto bz
	}
	if cM != 46 {
		cS = ad
		z = at
		N = ae
		cT = K
		goto M
	}
	if K != 156 {
		goto cz
	}
	cP = 0
	goto N
cx:
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	L = 1
	a2 = a0
	aZ = L
	cQ = a2
	goto O
cq:
	switch cV - 43 {
	case 0, 2:
	default:
		u = z
		O = N
		goto l
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cU+2))))
	if uint32((fE-58)&255) < 246 {
		u = z
		O = N
		goto l
	}
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b))) = 154
	goto ct
cv:
	if a6&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 183
		goto cw
	}
	u = bS
	O = a6
	goto l
cA:
	bC = bA
	bD = bB
	goto z
m:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(T&255)+uint32(_consts[126]))))
	if gp&70 == 0 {
		D = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	bz = base.I32_wrap_i64(x) + e + 1
	en = x
cB:
	eo = en + 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[126]))))
	if gr&70 != 0 {
		bz = bz + 1
		en = eo
		goto cB
	}
	D = eo
	goto k
u:
	aj = 0
	az = au
	ak = c4
	Q = c3
cC:
	if uint32((ak-58)&255) <= 245 {
		goto cD
	}
	dk = Q
cE:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aj+(e+1)))))
	aj = aj + 1
	az = az + 1
	ak = gm
	Q = dk
	goto cC
i:
	bq = e + base.I32_wrap_i64(w)
	ek = w - 1
cF:
	el = ek + 1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+uint32(_consts[126]))))
	if gl&70 != 0 {
		bq = bq + 1
		ek = el
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = el
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = 0
	goto b
bk:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gi != 187 {
		w = V
		goto i
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gj != 191 {
		w = V
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	g = 3
	goto b
aV:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gg != 39 {
		w = V
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	dg = e + 1
	eg = 1
cG:
	ay = eg + 1
	bn = dg + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[126]))))
	if gh&8 != 0 {
		dg = bn
		eg = ay
		goto cG
	}
	if dh == 39 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	bo = bn
	b2 = ay
cJ:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if bp == 0 {
		goto Q
	}
	if bp == 39 {
		goto Q
	}
	bo = bo + 1
	b2 = b2 + 1
	goto cJ
aW:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[124]))))
	if 2 < uint32(f6) {
		w = V
		goto i
	}
	bj = e + 2
	ed = 1
cK:
	k = ed + 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[124]))))
	if uint32(f7) < 3 {
		bj = bj + 1
		ed = k
		goto cK
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[126]))))
	if f8&70 != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(k)-1))))
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(f9)+uint32(_consts[121]))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[121]))))
	gR = base.I64_rem_s(k^(gP*3^gQ<<2), int64(127))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gR))+uint32(_consts[127]))))
	if dc != 0 {
		goto cM
	}
R:
	g = k
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c6 == 0 {
		goto cN
	}
	c7 = c6
	v = 1
	B = au
cO:
	bh = c7 & 255
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[126]))))
	if f2&70 != 0 {
		goto cP
	}
	if bh != 40 {
		goto S
	}
	if B <= 0 {
		goto S
	}
	bi = e + base.I32_wrap_i64(v) + 1
	bY = v + 1
cQ:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ah == 0 {
		goto cR
	}
	d9 = bY + 1
	if ah != 41 {
		goto cS
	}
cT:
	if ah == 41 {
		D = d9
		goto k
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = bY
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	bg = e + 1
	d7 = au
cU:
	d8 = d7 + 1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if 246 <= uint32((f1-58)&255) {
		bg = bg + 1
		d7 = d8
		goto cU
	}
	D = d8
	goto k
cV:
	bf = e + 1
	bX = 1
cW:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if c5 == 0 {
		goto cX
	}
	d6 = bX + 1
	if c5 != 93 {
		bf = bf + 1
		bX = d6
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = d6
	goto b
A:
	c3 = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c4 != 48 {
		goto u
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fX|32 != 120 {
		goto u
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[126]))))
	if fZ&8 == 0 {
		goto u
	}
	bd = e + 3
	bW = 3
cY:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[126]))))
	if f0&8 == 0 {
		goto cZ
	}
c0:
	bd = bd + 1
	bW = bW + 1
	goto cY
bi:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((fW-58)&255) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto d
c1:
	if P == 39 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = aw
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = d5
	goto b
c3:
	bU = 1
	c1 = cW
c4:
	if P == c1&255 {
		goto c5
	}
	d4 = bU
c6:
	bV = d4 + 1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bV)))))
	if c2 != 0 {
		bU = bV
		c1 = c2
		goto c4
	}
	d5 = bV
	goto T
bh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto d
bg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto d
bf:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto d
a2:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fU != 124 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	g = 2
	goto b
a7:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fT != 61 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	g = 2
	goto b
a5:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fS - 61 {
	case 0:
		goto c9
	case 1:
		goto da
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto d
a4:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fR - 60 {
	case 0:
		goto db
	case 1:
		goto dc
	case 2:
		goto dd
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fQ == 61 {
		goto de
	}
	d3 = 1
df:
	g = d3
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto d
a8:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fO != 42 {
		goto P
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cY == 0 {
		goto P
	}
	ag = e + 3
	av = 3
	cZ = cY
dg:
	if cZ&255 == 42 {
		goto dh
	}
di:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c0 == 0 {
		d2 = av
		goto U
	}
	ag = ag + 1
	av = av + 1
	cZ = c0
	goto dg
bd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto d
bc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto d
bb:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto d
ba:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto d
a9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto d
a3:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fL - 45 {
	case 0:
		goto dj
	default:
	case 17:
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto d
aZ:
	bb = e + 1
	dZ = au
dl:
	d0 = dZ + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cX = 1
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[126]))))
	if fK&cX != 0 {
		bb = bb + cX
		dZ = d0
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	g = d0
	goto b
a0:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cW != 0 {
		goto c3
	}
	d5 = 1
	goto T
a1:
	if P != 93 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = 1
	goto b
dk:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fN == 62 {
		goto dm
	}
	d1 = 2
dn:
	g = d1
	goto b
dj:
	bc = e + 2
	bT = 2
do:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch fM {
	case 0, 10:
		goto dp
	default:
	}
	bc = bc + 1
	bT = bT + 1
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	g = bT
	goto b
dm:
	d1 = 3
	goto dn
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	g = d2
	goto b
dq:
	d2 = av + 1
	goto U
dh:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if fP == 47 {
		goto dq
	}
	goto di
de:
	d3 = 2
	goto df
db:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	g = 2
	goto b
dd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	g = 2
	goto b
dc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	g = 2
	goto b
da:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	g = 2
	goto b
c9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	g = 2
	goto b
c8:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto d
c7:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto d
c5:
	aw = bU + 1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(aw)))))
	if fV != P {
		goto c1
	}
	d4 = aw
	goto c6
c2:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	g = aw
	goto b
cZ:
	if be != 95 {
		x = bW
		T = be
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto c0
cX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = bX
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = ec
	goto b
cN:
	ec = 1
	goto V
dr:
	if b1 != 0 {
		D = ax
		goto k
	}
	ec = ax
	goto V
v:
	goto dr
W:
	b0 = eb + 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(b0)))))
	if c9 != 0 {
		c7 = c9
		v = b0
		B = bZ
		goto cO
	}
	ax = b0
	b1 = bZ
	goto v
cP:
	eb = v
	bZ = B + 1
	goto W
S:
	if bh != 58 {
		ax = v
		b1 = B
		goto v
	}
	ea = v + 1
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(ea)))))
	if f4 != 58 {
		ax = v
		b1 = B
		goto v
	}
	eb = ea
	bZ = B
	goto W
cS:
	c8 = 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[126]))))
	if f3&c8 == 0 {
		bi = bi + c8
		bY = d9
		goto cQ
	}
	goto cT
cL:
	w = k + 1
	goto i
X:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[128]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	goto R
cM:
	dd = dc
ds:
	ai = dd & 255
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[129]))))
	if k != gS {
		goto o
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[130]))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[131]))))
	if db&223 != ga {
		goto o
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[132]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gb != gc&223 {
		goto o
	}
	if k < 3 {
		goto X
	}
	ee = k - 2
	bl = e + 2
	bm = bk + 23764818
dt:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if gd != ge&223 {
		goto o
	}
	de = 1
	ef = ee - 1
	if ef != 0 {
		ee = ef
		bl = bl + de
		bm = bm + de
		goto dt
	}
	goto X
o:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[133]))))
	if df != 0 {
		dd = df
		goto ds
	}
	goto R
Y:
	g = ej + ei
	goto b
cH:
	eh = 1
	if ay&eh == 0 {
		ei = ay
		ej = eh
		goto Y
	}
	goto cI
du:
	ei = b2
	ej = base.I64_extend_i32_u(base.B2i32(bp != 0))
	goto Y
Q:
	goto du
Z:
	if (S|32)&255 != 101 {
		x = C
		T = S
		goto m
	}
	dq = e + do
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq+1))))
	if uint32((dr-58)&255) <= 245 {
		goto dv
	}
dw:
	if dp == 156 {
		goto dx
	}
dy:
	bx = base.I32_wrap_i64(C) + e + 2
	b6 = C + 2
dz:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if uint32((by-58)&255) <= 245 {
		goto dA
	}
dB:
	bx = bx + 1
	b6 = b6 + 1
	goto dz
aa:
	R = dl
	b4 = az
	bt = 154
	bu = Q
	br = R
	b3 = b4
	bs = bt
	dm = bu
ab:
	if br == 0 {
		goto dC
	}
	bv = base.I32_wrap_i64(b3)
	em = b3
dD:
	dn = bv + 1
	b5 = em + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+(e+1)))))
	if 245 < uint32((bw-58)&255) {
		bv = dn
		em = b5
		goto dD
	}
	if bw&255 != 95 {
		do = dn
		C = b5
		S = bw
		dp = dm
		goto Z
	}
	R = 0
	b4 = b5
	bt = 183
	br = R
	b3 = b4
	bs = bt
	goto ab
dE:
	dl = 1
	goto aa
cD:
	di = ak & 255
	if di == 95 {
		dj = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = dj
		dk = dj
		goto cE
	}
	if di != 46 {
		do = aj
		C = az
		S = ak
		dp = Q
		goto Z
	}
	if Q != 156 {
		goto dE
	}
	dl = 0
	goto aa
dC:
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	R = 1
	bu = bs
	br = R
	dm = bu
	goto ab
dv:
	switch dr - 43 {
	case 0, 2:
	default:
		x = C
		T = S
		goto m
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(dq+2))))
	if uint32((gn-58)&255) < 246 {
		x = C
		T = S
		goto m
	}
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto dy
dA:
	if by&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto dB
	}
	x = b6
	T = by
	goto m
q:
	if 0 < am {
		ba = bA
		af = am
		goto aU
	}
	goto cA
bm:
	ds = 22
	*(*int32)(unsafe.Add(a, uint32(h)+316)) = ds
	bB = ds
	am = af - 1
	goto q
bl:
	bB = 22
	am = af + 1
	goto q
bo:
	gw = *(*int32)(unsafe.Add(a, _consts[134]))
	if gw != 0 {
		goto dF
	}
dG:
	gE = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[gE].(func(*base.Module, int32))(m, an)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto e
	}
	goto bp
dF:
	gx = *(*int32)(unsafe.Add(a, _consts[136]))
	gy = m.T0[gx].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto e
	}
	gA = 25704416
	gB = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = gB - gy
	gC = 25704452
	gD = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = gD - 1
	goto dG
}
func Fn20992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var dS, b, dT, aP, dU, x, L, aQ, ao, f, aR, aS, aT, aU, dV, aV int32
	var aW, dW, dX, aX, aY, dY, dZ, d0, d1, aZ, a0, d2, a1, d3, a2, d4 int32
	var a3, d5, a4, d6, d7, d8, d9, V, W, ea, a5, a6, y, eb, z, N int32
	var a7, ap, g, a8, a9, ba, bb, ec, bc, bd, ed, ee, be, bf, ef, eg int32
	var eh, ei, bg, bh, ej, bi, ek, bj, el, bk, em, bl, en, eo, ep, eq int32
	var X, Y, er, bm, bn, A, es, et, eu, ev, B, O, bo, aq, h, bp int32
	var bq, br, bs, ew, bt, bu, ex, ey, bv, bw, ez, eA, eB, eC, bx, by int32
	var eD, bz, eE, bA, eF, bB, eG, bC, eH, eI, eJ, eK, Z, aa, eL, bD int32
	var bE, C, eM, bF, eN, eO, bG, eP, eQ, D, P, bH, ar, i, bI, bJ int32
	var bK, bL, eR, bM, bN, eS, eT, bO, bP, eU, eV, eW, eX, bQ, bR, eY int32
	var bS, eZ, bT, e0, bU, e1, bV, e2, e3, e4, e5, ab, ac, e6, bW, bX int32
	var u, e7, E, Q, bY, as, j, bZ, b0, b1, b2, e8, b3, b4, e9, fa int32
	var b5, b6, fb, fc, fd, fe, b7, b8, ff, b9, fg, ca, fh, cb, fi, cc int32
	var fj, fk, fl, fm, ad, ae, fn, cd, ce, v, aC, ay, aD, fo, cf, fp int32
	var k, az, fq, aE, F, R, cg, at, l, ch, ci, cj, ck, fr, cl, cm int32
	var fs, ft, cn, co, fu, fv, fw, fx, cp, cq, fy, cr, fz, cs, fA, ct int32
	var fB, cu, fC, fD, fE, fF, af, ag, fG, cv, cw, n, ah, cx, d, G int32
	var S, cy, au, o, cz, cA, cB, cC, fH, cD, cE, fI, fJ, cF, cG, fK int32
	var fL, fM, fN, cH, cI, fO, cJ, fP, cK, fQ, cL, fR, cM, fS, fT, fU int32
	var fV, ai, aj, fW, cN, cO, p, cP, aF, cQ, w, fX, cR, cS, cT, e int32
	var av, fY, aG, H, T, cU, aw, q, cV, cW, cX, cY, fZ, cZ, c0, f0 int32
	var f1, c1, c2, f2, f3, f4, f5, c3, c4, f6, c5, f7, c6, f8, c7, f9 int32
	var c8, ga, gb, gc, gd, ak, al, ge, c9, da, r, aA, db, I, J, U int32
	var dc, ax, s, dd, de, df, dg, gf, dh, di, gg, gh, dj, dk, gi, gj int32
	var gk, gl, dl, dm, gm, dn, gn, do, gp, dp, gq, dq, gr, gs, gt, gu int32
	var am, an, gv, dr, ds, t, dt, aB, du, dv, aH, aI, aJ, dw, dx, dy int32
	var aK, dz, aL, gw, aM, gx, dA, dB, gy, gz, dC, gA, gB, aN, K, dD int32
	var aO, gC, gD, gE, gF, gG, gH, dE, gI, gJ, gK, gL, dF, gM, dG, gN int32
	var dH, gO, gP, gQ, gR, gS, dI, c int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	_ = fp
	dS = m.G0
	b = dS - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = dT + l3
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dU&15 != 12 {
		goto A
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+l1))))
	if ev&15 != 12 {
		goto B
	}
C:
	D = b + 28
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(P) <= uint32(l3) {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = ar + l3
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bJ = int32(uint32(bI) >> 4)
	if uint32(bI) <= 191 {
		ab = bJ
		ac = 1
		goto m
	}
	switch bJ - 12 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	bQ = l3 + 8
	if uint32(P) <= uint32(bQ) {
		goto H
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if eY != 0 {
		goto I
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if eZ != 0 {
		goto J
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if e0 != 0 {
		goto K
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if e1 != 0 {
		goto L
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+ar))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	ab = e2 | (e3<<16 | e4<<24 | e5<<8)
	ac = 9
m:
	dM = base.I64_extend_i32_u(ac) + (base.I64_extend_i32_u(ab) + base.I64_extend_i32_u(l3))
	if uint64(base.I64_extend_i32_u(P)) < uint64(dM) {
		goto M
	}
N:
	bW = ab
	bX = ac
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	u = bX
b:
	if u == 0 {
		goto P
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = b + 28
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) <= uint32(l1) {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = as + l1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	b0 = int32(uint32(bZ) >> 4)
	if uint32(bZ) <= 191 {
		ad = b0
		ae = 1
		goto n
	}
	switch b0 - 12 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	b7 = l1 + 8
	if uint32(Q) <= uint32(b7) {
		goto U
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if ff != 0 {
		goto V
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if fg != 0 {
		goto W
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if fh != 0 {
		goto X
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if fi != 0 {
		goto Y
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b7+as))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	ad = fj | (fk<<16 | fl<<24 | fm<<8)
	ae = 9
n:
	dN = base.I64_extend_i32_u(ae) + (base.I64_extend_i32_u(ad) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(Q)) < uint64(dN) {
		goto Z
	}
aa:
	cd = ad
	ce = ae
ab:
	*(*int32)(unsafe.Add(a, uint32(E))) = cd
	v = ce
c:
	if v == 0 {
		goto ac
	}
	aC = l3 + u
	ay = e7 + aC
	if uint32(aC) < uint32(ay) {
		goto ad
	}
ae:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if gQ == 0 {
		goto w
	}
	Fn20460(m, l0, l1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto k
	}
w:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if gS != 0 {
		goto af
	}
	dI = 0
ag:
	c = dI
a:
	m.G0 = b + 32
	return c
A:
	x = b + 28
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(L) <= uint32(l3) {
		goto ah
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = ao + l3
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aS = int32(uint32(aR) >> 4)
	if uint32(aR) <= 191 {
		V = aS
		W = 1
		goto o
	}
	switch aS - 12 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
	aZ = l3 + 8
	if uint32(L) <= uint32(aZ) {
		goto al
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if d2 != 0 {
		goto am
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if d3 != 0 {
		goto an
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if d4 != 0 {
		goto ao
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if d5 != 0 {
		goto ap
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+ao))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	V = d6 | (d7<<16 | d8<<24 | d9<<8)
	W = 9
o:
	dJ = base.I64_extend_i32_u(W) + (base.I64_extend_i32_u(V) + base.I64_extend_i32_u(l3))
	if uint64(base.I64_extend_i32_u(L)) < uint64(dJ) {
		goto aq
	}
ar:
	a5 = V
	a6 = W
as:
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	y = a6
d:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = b + 28
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) <= uint32(l1) {
		goto at
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ap + l1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a9 = int32(uint32(a8) >> 4)
	if uint32(a8) <= 191 {
		X = a9
		Y = 1
		goto p
	}
	switch a9 - 12 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	default:
	}
	bg = l1 + 8
	if uint32(N) <= uint32(bg) {
		goto ax
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if ej != 0 {
		goto ay
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if ek != 0 {
		goto az
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if el != 0 {
		goto aA
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if em != 0 {
		goto aB
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(bg+ap))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	X = en | (eo<<16 | ep<<24 | eq<<8)
	Y = 9
p:
	dK = base.I64_extend_i32_u(Y) + (base.I64_extend_i32_u(X) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(N)) < uint64(dK) {
		goto aC
	}
aD:
	bm = X
	bn = Y
aE:
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	A = bn
e:
	es = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn20455(m, l0, l1, A+es, aP, y+eb)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto k
	}
	goto w
ah:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	y = aQ
	goto d
ak:
	aX = l3 + 4
	if uint32(L) <= uint32(aX) {
		goto aF
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ao))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	V = dY | (dZ<<16 | d0<<24 | d1<<8)
	W = 5
	goto o
aj:
	aV = l3 + 2
	if uint32(L) <= uint32(aV) {
		goto aG
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ao))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	V = dW | dX<<8
	W = 3
	goto o
ai:
	aT = l3 + 1
	if !(uint32(L) <= uint32(aT)) {
		dV = int32(*(*uint8)(unsafe.Add(a, uint32(aT+ao))))
		V = dV
		W = 2
		goto o
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	y = aU
	goto d
aG:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	y = aW
	goto d
aF:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	y = aY
	goto d
al:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	y = a0
	goto d
am:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	y = a1
	goto d
an:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	y = a2
	goto d
ao:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	y = a3
	goto d
ap:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	y = a4
	goto d
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(base.I64_extend_i32_u(L-ea)) < uint64(dJ) {
		a5 = 0
		a6 = 0
		goto as
	}
	goto ar
at:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	A = a7
	goto e
aw:
	be = l1 + 4
	if uint32(N) <= uint32(be) {
		goto aH
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(be+ap))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	X = ef | (eg<<16 | eh<<24 | ei<<8)
	Y = 5
	goto p
av:
	bc = l1 + 2
	if uint32(N) <= uint32(bc) {
		goto aI
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bc+ap))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	X = ed | ee<<8
	Y = 3
	goto p
au:
	ba = l1 + 1
	if !(uint32(N) <= uint32(ba)) {
		ec = int32(*(*uint8)(unsafe.Add(a, uint32(ba+ap))))
		X = ec
		Y = 2
		goto p
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	A = bb
	goto e
aI:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	A = bd
	goto e
aH:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	A = bf
	goto e
ax:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	A = bh
	goto e
ay:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	A = bi
	goto e
az:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	A = bj
	goto e
aA:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	A = bk
	goto e
aB:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	A = bl
	goto e
aC:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(N-er)) < uint64(dK) {
		bm = 0
		bn = 0
		goto aE
	}
	goto aD
k:
	return 0
B:
	B = b + 28
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) <= uint32(l1) {
		goto aJ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aq + l1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bq = int32(uint32(bp) >> 4)
	if uint32(bp) <= 191 {
		Z = bq
		aa = 1
		goto q
	}
	switch bq - 12 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	default:
	}
	bx = l1 + 8
	if uint32(O) <= uint32(bx) {
		goto aN
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if eD != 0 {
		goto aO
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if eE != 0 {
		goto aP
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if eF != 0 {
		goto aQ
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if eG != 0 {
		goto aR
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bx+aq))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	Z = eH | (eI<<16 | eJ<<24 | eK<<8)
	aa = 9
q:
	dL = base.I64_extend_i32_u(aa) + (base.I64_extend_i32_u(Z) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(O)) < uint64(dL) {
		goto aS
	}
aT:
	bD = Z
	bE = aa
aU:
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	C = bE
f:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bF = 0
	Fn20455(m, l0, C+l1, eM, bF, bF)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = eO + l1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	eQ = eP&240 | 12
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(eQ)
	goto C
aJ:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	C = bo
	goto f
aM:
	bv = l1 + 4
	if uint32(O) <= uint32(bv) {
		goto aV
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aq))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	Z = ez | (eA<<16 | eB<<24 | eC<<8)
	aa = 5
	goto q
aL:
	bt = l1 + 2
	if uint32(O) <= uint32(bt) {
		goto aW
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bt+aq))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	Z = ex | ey<<8
	aa = 3
	goto q
aK:
	br = l1 + 1
	if !(uint32(O) <= uint32(br)) {
		ew = int32(*(*uint8)(unsafe.Add(a, uint32(br+aq))))
		Z = ew
		aa = 2
		goto q
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	C = bs
	goto f
aW:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	C = bu
	goto f
aV:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	C = bw
	goto f
aN:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	C = by
	goto f
aO:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	C = bz
	goto f
aP:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	C = bA
	goto f
aQ:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	C = bB
	goto f
aR:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	C = bC
	goto f
aS:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(O-eL)) < uint64(dL) {
		bD = 0
		bE = 0
		goto aU
	}
	goto aT
D:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	u = bH
	goto b
G:
	bO = l3 + 4
	if uint32(P) <= uint32(bO) {
		goto aX
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bO+ar))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	ab = eU | (eV<<16 | eW<<24 | eX<<8)
	ac = 5
	goto m
F:
	bM = l3 + 2
	if uint32(P) <= uint32(bM) {
		goto aY
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bM+ar))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	ab = eS | eT<<8
	ac = 3
	goto m
E:
	bK = l3 + 1
	if !(uint32(P) <= uint32(bK)) {
		eR = int32(*(*uint8)(unsafe.Add(a, uint32(bK+ar))))
		ab = eR
		ac = 2
		goto m
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	u = bL
	goto b
aY:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	u = bN
	goto b
aX:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	u = bP
	goto b
H:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	u = bR
	goto b
I:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	u = bS
	goto b
J:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	u = bT
	goto b
K:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	u = bU
	goto b
L:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	u = bV
	goto b
M:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(base.I64_extend_i32_u(P-e6)) < uint64(dM) {
		bW = 0
		bX = 0
		goto O
	}
	goto N
P:
	c = 2
	goto a
Q:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	v = bY
	goto c
T:
	b5 = l1 + 4
	if uint32(Q) <= uint32(b5) {
		goto aZ
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b5+as))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	ad = fb | (fc<<16 | fd<<24 | fe<<8)
	ae = 5
	goto n
S:
	b3 = l1 + 2
	if uint32(Q) <= uint32(b3) {
		goto a0
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+as))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ad = e9 | fa<<8
	ae = 3
	goto n
R:
	b1 = l1 + 1
	if !(uint32(Q) <= uint32(b1)) {
		e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+as))))
		ad = e8
		ae = 2
		goto n
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	v = b2
	goto c
a0:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	v = b4
	goto c
aZ:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	v = b6
	goto c
U:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = b8
	v = b8
	goto c
V:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	v = b9
	goto c
W:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	v = ca
	goto c
X:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	v = cb
	goto c
Y:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	v = cc
	goto c
Z:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(Q-fn)) < uint64(dN) {
		cd = 0
		ce = 0
		goto ab
	}
	goto aa
ac:
	c = 1
	goto a
ad:
	aD = l1 + v
	fo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cf = l4 + 1
	fp = base.B2i32(999 < uint32(l4))
	k = aC
a1:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(az+k))))
	aE = fq & 15
	if uint32(aE-11) < 4294967292 {
		goto a2
	}
	F = b + 16
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(R) <= uint32(k) {
		goto a3
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = at + k
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ci = int32(uint32(ch) >> 4)
	if uint32(ch) <= 191 {
		af = ci
		ag = 1
		goto r
	}
	switch ci - 12 {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	default:
	}
	cp = k + 8
	if uint32(R) <= uint32(cp) {
		goto a7
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if fy != 0 {
		goto a8
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if fz != 0 {
		goto a9
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if fA != 0 {
		goto ba
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if fB != 0 {
		goto bb
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cp+at))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	af = fC | (fD<<16 | fE<<24 | fF<<8)
	ag = 9
r:
	dO = base.I64_extend_i32_u(ag) + (base.I64_extend_i32_u(af) + base.I64_extend_i32_u(k))
	if uint64(base.I64_extend_i32_u(R)) < uint64(dO) {
		goto bc
	}
bd:
	cv = af
	cw = ag
be:
	*(*int32)(unsafe.Add(a, uint32(F))) = cv
	n = cw
g:
	if n == 0 {
		goto bf
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cx = k + n
	d = ah + cx
	if uint32(ay) <= uint32(d) {
		goto bg
	}
	G = b + 12
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(S) <= uint32(d) {
		goto bh
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = au + d
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cA = int32(uint32(cz) >> 4)
	if uint32(cz) <= 191 {
		ai = cA
		aj = 1
		goto s
	}
	switch cA - 12 {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	default:
	}
	cH = d + 8
	if uint32(S) <= uint32(cH) {
		goto bl
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if fO != 0 {
		goto bm
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if fP != 0 {
		goto bn
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	if fQ != 0 {
		goto bo
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	if fR != 0 {
		goto bp
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(cH+au))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	ai = fS | (fT<<16 | fU<<24 | fV<<8)
	aj = 9
s:
	dP = base.I64_extend_i32_u(aj) + (base.I64_extend_i32_u(ai) + base.I64_extend_i32_u(d))
	if uint64(base.I64_extend_i32_u(S)) < uint64(dP) {
		goto bq
	}
br:
	cN = ai
	cO = aj
bs:
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	p = cO
h:
	if p == 0 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = cP + (d + p)
	if uint32(ay) < uint32(aF) {
		goto bu
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = aD + fo + cQ
	if uint32(w) <= uint32(aD) {
		goto bv
	}
	cR = base.B2i32(aE == 7) | base.B2i32(aE == 10)
	cS = cx + az
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aD
bw:
	av = 1
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cT+e))))
	aG = fY & 15
	if uint32(aG-11) < 4294967292 {
		c = av
		goto a
	}
	H = b + 24
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(T) <= uint32(e) {
		goto bx
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = aw + e
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cW = int32(uint32(cV) >> 4)
	if uint32(cV) <= 191 {
		ak = cW
		al = 1
		goto t
	}
	switch cW - 12 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	default:
	}
	c3 = e + 8
	if uint32(T) <= uint32(c3) {
		goto bB
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if f6 != 0 {
		goto bC
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if f7 != 0 {
		goto bD
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	if f8 != 0 {
		goto bE
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	if f9 != 0 {
		goto bF
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c3+aw))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	ak = ga | (gb<<16 | gc<<24 | gd<<8)
	al = 9
t:
	dQ = base.I64_extend_i32_u(al) + (base.I64_extend_i32_u(ak) + base.I64_extend_i32_u(e))
	if uint64(base.I64_extend_i32_u(T)) < uint64(dQ) {
		goto bG
	}
bH:
	c9 = ak
	da = al
bI:
	*(*int32)(unsafe.Add(a, uint32(H))) = c9
	r = da
i:
	if r == 0 {
		c = av
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	db = e + r
	I = aA + db
	if uint32(w) <= uint32(I) {
		c = av
		goto a
	}
	J = b + 20
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(U) <= uint32(I) {
		goto bJ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = ax + I
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	de = int32(uint32(dd) >> 4)
	if uint32(dd) <= 191 {
		am = de
		an = 1
		goto u
	}
	switch de - 12 {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	default:
	}
	dl = I + 8
	if uint32(U) <= uint32(dl) {
		goto bN
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	if gm != 0 {
		goto bO
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	if gn != 0 {
		goto bP
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	if gp != 0 {
		goto bQ
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(s+4))))
	if gq != 0 {
		goto bR
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(dl+ax))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	am = gr | (gs<<16 | gt<<24 | gu<<8)
	an = 9
u:
	dR = base.I64_extend_i32_u(an) + (base.I64_extend_i32_u(am) + base.I64_extend_i32_u(I))
	if uint64(base.I64_extend_i32_u(U)) < uint64(dR) {
		goto bS
	}
bT:
	dr = am
	ds = an
bU:
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	t = ds
j:
	if t == 0 {
		c = av
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = dt + (I + t)
	if uint32(w) < uint32(aB) {
		c = av
		goto a
	}
	du = cT + db
	dv = base.B2i32(aG == 7) | base.B2i32(aG == 10)
	if dv&cR != 0 {
		goto bV
	}
	gw = Fn20456(m, cS, ah, cR, du, aA, dv)
	a = m.M
	if gw == 0 {
		goto v
	}
	aM = e
x:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(d+az))))
	dA = gx & 15
	if uint32(w) <= uint32(aM) {
		aN = dA
		goto y
	}
	if dA == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	if 999 < uint32(l4) {
		goto bX
	}
	dC = Fn20992(m, l0, I, l2, d, cf)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto k
	}
	if dC != 0 {
		c = dC
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = gB + cQ
l:
	if uint32(aF) < uint32(ay) {
		k = aF
		goto a1
	}
	goto ae
a2:
	c = 2
	goto a
a3:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	n = cg
	goto g
a6:
	cn = k + 4
	if uint32(R) <= uint32(cn) {
		goto bY
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(cn+at))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	af = fu | (fv<<16 | fw<<24 | fx<<8)
	ag = 5
	goto r
a5:
	cl = k + 2
	if uint32(R) <= uint32(cl) {
		goto bZ
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(cl+at))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	af = fs | ft<<8
	ag = 3
	goto r
a4:
	cj = k + 1
	if !(uint32(R) <= uint32(cj)) {
		fr = int32(*(*uint8)(unsafe.Add(a, uint32(cj+at))))
		af = fr
		ag = 2
		goto r
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	n = ck
	goto g
bZ:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	n = cm
	goto g
bY:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = co
	n = co
	goto g
a7:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = cq
	n = cq
	goto g
a8:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	n = cr
	goto g
a9:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	n = cs
	goto g
ba:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = ct
	n = ct
	goto g
bb:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	n = cu
	goto g
bc:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(base.I64_extend_i32_u(R-fG)) < uint64(dO) {
		cv = 0
		cw = 0
		goto be
	}
	goto bd
bf:
	c = 2
	goto a
bg:
	c = 2
	goto a
bh:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = cy
	p = cy
	goto h
bk:
	cF = d + 4
	if uint32(S) <= uint32(cF) {
		goto b0
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(cF+au))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	ai = fK | (fL<<16 | fM<<24 | fN<<8)
	aj = 5
	goto s
bj:
	cD = d + 2
	if uint32(S) <= uint32(cD) {
		goto b1
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cD+au))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	ai = fI | fJ<<8
	aj = 3
	goto s
bi:
	cB = d + 1
	if !(uint32(S) <= uint32(cB)) {
		fH = int32(*(*uint8)(unsafe.Add(a, uint32(cB+au))))
		ai = fH
		aj = 2
		goto s
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = cC
	p = cC
	goto h
b1:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	p = cE
	goto h
b0:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = cG
	p = cG
	goto h
bl:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = cI
	p = cI
	goto h
bm:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	p = cJ
	goto h
bn:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = cK
	p = cK
	goto h
bo:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = cL
	p = cL
	goto h
bp:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = cM
	p = cM
	goto h
bq:
	fW = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint64(base.I64_extend_i32_u(S-fW)) < uint64(dP) {
		cN = 0
		cO = 0
		goto bs
	}
	goto br
bt:
	c = 2
	goto a
bu:
	c = 2
	goto a
y:
	if aN == 0 {
		goto l
	}
	K = ah + n
	if aN != 12 {
		goto b2
	}
	dE = 0
	Fn20455(m, l0, w, dE, dE, K+1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto k
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if gJ != 0 {
		goto b3
	}
	if K != 0 {
		goto b4
	}
b5:
	dF = K + w
	gM = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(dF+gM))) = uint8(dG)
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dG
	if 999 < uint32(l4) {
		goto b6
	}
	dH = Fn20992(m, l0, dF, l2, d, cf)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto k
	}
	if dH != 0 {
		c = dH
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = gP + gN
	goto l
bv:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(d+az))))
	aN = fX & 15
	goto y
bx:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	r = cU
	goto i
bA:
	c1 = e + 4
	if uint32(T) <= uint32(c1) {
		goto b7
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+aw))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	ak = f2 | (f3<<16 | f4<<24 | f5<<8)
	al = 5
	goto t
bz:
	cZ = e + 2
	if uint32(T) <= uint32(cZ) {
		goto b8
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+aw))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	ak = f0 | f1<<8
	al = 3
	goto t
by:
	cX = e + 1
	if !(uint32(T) <= uint32(cX)) {
		fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cX+aw))))
		ak = fZ
		al = 2
		goto t
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = cY
	r = cY
	goto i
b8:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = c0
	r = c0
	goto i
b7:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	r = c2
	goto i
bB:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	r = c4
	goto i
bC:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = c5
	r = c5
	goto i
bD:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	r = c6
	goto i
bE:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = c7
	r = c7
	goto i
bF:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = c8
	r = c8
	goto i
bG:
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(T-ge)) < uint64(dQ) {
		c9 = 0
		da = 0
		goto bI
	}
	goto bH
bJ:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dc
	t = dc
	goto j
bM:
	dj = I + 4
	if uint32(U) <= uint32(dj) {
		goto b9
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(dj+ax))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	am = gi | (gj<<16 | gk<<24 | gl<<8)
	an = 5
	goto u
bL:
	dh = I + 2
	if uint32(U) <= uint32(dh) {
		goto ca
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(dh+ax))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	am = gg | gh<<8
	an = 3
	goto u
bK:
	df = I + 1
	if !(uint32(U) <= uint32(df)) {
		gf = int32(*(*uint8)(unsafe.Add(a, uint32(df+ax))))
		am = gf
		an = 2
		goto u
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dg
	t = dg
	goto j
ca:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	t = di
	goto j
b9:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dk
	t = dk
	goto j
bN:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dm
	t = dm
	goto j
bO:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	t = dn
	goto j
bP:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = do
	t = do
	goto j
bQ:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	t = dp
	goto j
bR:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dq
	t = dq
	goto j
bS:
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(U-gv)) < uint64(dR) {
		dr = 0
		ds = 0
		goto bU
	}
	goto bT
v:
	if uint32(aB) < uint32(w) {
		e = aB
		goto bw
	}
	aM = aB
	goto x
bV:
	if ah != aA {
		goto v
	}
	aH = 0
	if ah == aH {
		aL = aH
		goto z
	}
	aI = cS
	aJ = du
	dw = ah
cb:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dx == dy {
		goto cc
	}
	aL = dx - dy
z:
	if aL != 0 {
		goto v
	}
	aM = e
	goto x
cc:
	aK = 1
	dz = dw - aK
	if dz != 0 {
		aI = aI + aK
		aJ = aJ + aK
		dw = dz
		goto cb
	}
	aL = aH
	goto z
bW:
	dB = 0
	Fn20455(m, l0, e, r+t+aA+dt, dB, dB)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto k
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if gz == 0 {
		goto l
	}
	c = 3
	goto a
bX:
	c = 4
	goto a
b2:
	dD = 0
	aO = p + cP
	Fn20455(m, l0, w, dD, dD, aO+K)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto k
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if gD != 0 {
		goto cd
	}
	if K != 0 {
		goto ce
	}
cf:
	if aO == 0 {
		goto l
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	gH = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, gG+w+K, gH+d, aO)
	goto l
cd:
	c = 3
	goto a
ce:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, gE+w, gF+k, K)
	goto cf
b3:
	c = 3
	goto a
b4:
	gK = *(*int32)(unsafe.Add(a, uint32(l0)))
	gL = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, gK+w, gL+k, K)
	goto b5
b6:
	c = 4
	goto a
af:
	dI = 3
	goto ag
}
func Fn21049(m *base.Module, l0 int32) {
	a := m.M
	var p, q, x, r, y, z, b, A, B, C, D, E, F, G, H, I int32
	var J, c, K, L, N, O, P, Q, R, S, T, U, d, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, s, t, e, u, v, af, f, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, g, w, h, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, i, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, j, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, k, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, l, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, n, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, o, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, G, P, R, Z, ab, ak, am, av, ax, aF, aH, aP, aR, aZ, a1
	_, _, _, _, _, _, _, _ = a9, bb, bj, bl, bt, bv, bD, bF
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if p != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if b != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < s {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h != 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j != 0 {
		goto r
	}
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if k != 0 {
		goto t
	}
u:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l != 0 {
		goto v
	}
w:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n != 0 {
		goto x
	}
y:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o != 0 {
		goto z
	}
A:
	bz = *(*int32)(unsafe.Add(a, _consts[134]))
	if bz != 0 {
		goto B
	}
C:
	bH = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[bH].(func(*base.Module, int32))(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if q != 0 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = x + 8
E:
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[y].(func(*base.Module, int32))(m, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
D:
	r = q + 4
	goto E
a:
	return
f:
	A = *(*int32)(unsafe.Add(a, _consts[134]))
	if A != 0 {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
F:
	B = *(*int32)(unsafe.Add(a, _consts[136]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25704416
	F = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = F - C
	G = 25704452
	H = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = H - 1
	goto G
h:
	K = *(*int32)(unsafe.Add(a, _consts[134]))
	if K != 0 {
		goto H
	}
I:
	T = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[T].(func(*base.Module, int32))(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
H:
	L = *(*int32)(unsafe.Add(a, _consts[136]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 25704416
	Q = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = Q - N
	R = 25704452
	S = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = S - 1
	goto I
j:
	V = *(*int32)(unsafe.Add(a, _consts[134]))
	if V != 0 {
		goto J
	}
K:
	ad = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[ad].(func(*base.Module, int32))(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto k
J:
	W = *(*int32)(unsafe.Add(a, _consts[136]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 25704416
	aa = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aa - X
	ab = 25704452
	ac = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = ac - 1
	goto K
l:
	t = 0
	e = t
	u = t
	v = s
L:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(af+e)))
	if f != 0 {
		goto M
	}
	g = v
N:
	w = u + 1
	if w < g {
		e = e + 4
		u = w
		v = g
		goto L
	}
	goto m
M:
	ag = *(*int32)(unsafe.Add(a, _consts[134]))
	if ag != 0 {
		goto O
	}
P:
	ao = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[ao].(func(*base.Module, int32))(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = aq
	goto N
O:
	ah = *(*int32)(unsafe.Add(a, _consts[136]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25704416
	al = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = al - ai
	am = 25704452
	an = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = an - 1
	goto P
n:
	ar = *(*int32)(unsafe.Add(a, _consts[134]))
	if ar != 0 {
		goto Q
	}
R:
	az = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[az].(func(*base.Module, int32))(m, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto o
Q:
	as = *(*int32)(unsafe.Add(a, _consts[136]))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 25704416
	aw = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aw - at
	ax = 25704452
	ay = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = ay - 1
	goto R
p:
	aB = *(*int32)(unsafe.Add(a, _consts[134]))
	if aB != 0 {
		goto S
	}
T:
	aJ = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[aJ].(func(*base.Module, int32))(m, i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto q
S:
	aC = *(*int32)(unsafe.Add(a, _consts[136]))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 25704416
	aG = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aG - aD
	aH = 25704452
	aI = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = aI - 1
	goto T
r:
	aL = *(*int32)(unsafe.Add(a, _consts[134]))
	if aL != 0 {
		goto U
	}
V:
	aT = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[aT].(func(*base.Module, int32))(m, j)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto s
U:
	aM = *(*int32)(unsafe.Add(a, _consts[136]))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 25704416
	aQ = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aQ - aN
	aR = 25704452
	aS = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = aS - 1
	goto V
t:
	aV = *(*int32)(unsafe.Add(a, _consts[134]))
	if aV != 0 {
		goto W
	}
X:
	a3 = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[a3].(func(*base.Module, int32))(m, k)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto u
W:
	aW = *(*int32)(unsafe.Add(a, _consts[136]))
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 25704416
	a0 = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = a0 - aX
	a1 = 25704452
	a2 = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = a2 - 1
	goto X
v:
	a5 = *(*int32)(unsafe.Add(a, _consts[134]))
	if a5 != 0 {
		goto Y
	}
Z:
	bd = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[bd].(func(*base.Module, int32))(m, l)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto w
Y:
	a6 = *(*int32)(unsafe.Add(a, _consts[136]))
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 25704416
	ba = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = ba - a7
	bb = 25704452
	bc = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bc - 1
	goto Z
x:
	bf = *(*int32)(unsafe.Add(a, _consts[134]))
	if bf != 0 {
		goto aa
	}
ab:
	bn = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[bn].(func(*base.Module, int32))(m, n)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto y
aa:
	bg = *(*int32)(unsafe.Add(a, _consts[136]))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 25704416
	bk = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = bk - bh
	bl = 25704452
	bm = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bm - 1
	goto ab
z:
	bp = *(*int32)(unsafe.Add(a, _consts[134]))
	if bp != 0 {
		goto ac
	}
ad:
	bx = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[bx].(func(*base.Module, int32))(m, o)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto A
ac:
	bq = *(*int32)(unsafe.Add(a, _consts[136]))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 25704416
	bu = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = bu - br
	bv = 25704452
	bw = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bw - 1
	goto ad
B:
	bA = *(*int32)(unsafe.Add(a, _consts[136]))
	bB = m.T0[bA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = 25704416
	bE = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = bE - bB
	bF = 25704452
	bG = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bG - 1
	goto C
}
func Fn21192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, j, az, aA, aB, y, aC, aD, aE, U, V, z, W, aF, aG, aH int32
	var X, aI, aJ, aK, b, aL, aM, h, aN, aO, aP, k, l, A, t, aQ int32
	var B, C, aR, aS, Y, Z, i, D, u, aa, aT, ab, ac, aU, aV, aW int32
	var ad, v, ae, af, E, F, ag, aX, G, ah, H, d, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, ai, I, f, a6, a7, a8, a9, ba, bb, n, bc, bd int32
	var aj, ak, e, be, bf, J, bg, K, bh, al, bi, bj, bk, L, bl, bm int32
	var am, an, bn, bo, bp, bq, o, br, bs, ao, w, bt, g, N, bu, ap int32
	var x, aq, O, bv, ar, bw, bx, by, P, bz, bA, as, at, bB, bC, au int32
	var Q, bD, av, bE, bF, bG, R, bH, bI, aw, ax, bJ, bK, bL, bM, bN int32
	var p, c, S, ay, q, r, s int64
	T = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	j = l1 + 12
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+120))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aB+(l2+y)+2 < aA {
		goto b
	}
	if 5 <= y {
		goto n
	}
	U = y
o:
	V = U + l2 + 20
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(V) <= uint32(z) {
		goto b
	}
	if z != 0 {
		goto p
	}
	W = 64
q:
	p = base.I64_extend_i32_s(W)
r:
	if uint64(p) < uint64(base.I64_extend_i32_u(V)) {
		p = p << 1
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = Fn19928(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto e
	}
	X = Fn19932(m, aF, p)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if X == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = X
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(p)
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b = aJ + aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = aL - aM
	if uint32(h) <= 127 {
		goto s
	}
	if uint32(h) <= 16383 {
		goto t
	}
	c = base.I64_extend_i32_s(h)
	if uint64(c) <= 72057594037927935 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(c)
	H = base.I32_wrap_i64(c)
	d = 128
	aY = int32(uint32(H)>>8) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aY)
	aZ = int32(uint32(H)>>15) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aZ)
	a0 = int32(uint32(H)>>22) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(a0)
	a1 = base.I32_wrap_i64(int64(uint64(c)>>29)) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(a1)
	a2 = base.I32_wrap_i64(int64(uint64(c)>>36)) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(a2)
	a3 = base.I32_wrap_i64(int64(uint64(c)>>43)) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a3)
	a4 = base.I32_wrap_i64(int64(uint64(c)>>50)) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a4)
	a5 = base.I32_wrap_i64(int64(uint64(c)>>57)) | d
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a5)
	ai = 9
v:
	I = ai
f:
	if T < l2 {
		goto w
	}
	f = l2
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = a7 + I
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+58)))
	if a8 != 0 {
		goto y
	}
	if f <= 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = 0
A:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(o+bq))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l3+o))))
	if br != bs {
		w = o
		goto g
	}
	ao = o + 1
	if f != ao {
		o = ao
		goto A
	}
	w = f
g:
	Fn21123(m, l0+44, j, base.I64_extend_i32_u(w))
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	g = w
c:
	N = l0 + 44
	Fn21123(m, N, j, base.I64_extend_i32_s(l2)-base.I64_extend_i32_s(g))
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if l2 == g {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = l2 - g
	aq = ap + x
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aq) <= uint32(O) {
		goto B
	}
	if O != 0 {
		goto C
	}
	ar = 64
D:
	r = base.I64_extend_i32_s(ar)
E:
	if uint64(r) < uint64(base.I64_extend_i32_u(aq)) {
		r = r << 1
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = Fn19928(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto i
	}
	P = Fn19932(m, bw, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = P
	*(*uint32)(unsafe.Add(a, uint32(l1)+20)) = uint32(r)
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = P
	at = bA
F:
	if x != 0 {
		goto G
	}
H:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bB + x
h:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = au
	if l2 == au {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if uint32(l2) <= uint32(Q) {
		goto I
	}
	if Q != 0 {
		goto J
	}
	av = 64
K:
	s = base.I64_extend_i32_s(av)
L:
	if uint64(s) < uint64(base.I64_extend_i32_u(l2)) {
		s = s << 1
		goto L
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bF = Fn19928(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto k
	}
	R = Fn19932(m, bE, s)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if R == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = R
	*(*uint32)(unsafe.Add(a, uint32(l1)+44)) = uint32(s)
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aw = R
	ax = bI
M:
	if l2 != 0 {
		goto N
	}
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = bJ + l2
j:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+58)) = uint8(bK)
	bL = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+56)) = uint16(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
d:
	return
n:
	Fn21195(m, l0, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aD != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = aE
	goto o
a:
	return
p:
	W = z
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto b
s:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	I = 1
	goto f
t:
	aN = h & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aN)
	aO = int32(uint32(h)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aO)
	I = 2
	goto f
u:
	aP = m.G0
	k = aP - 16
	S = c
	l = 1
	A = k + 3
	t = 0
P:
	aQ = base.I32_wrap_i64(S) | 128
	*(*uint8)(unsafe.Add(a, uint32(t+(k+6)))) = uint8(aQ)
	B = 1
	C = t + B
	ay = int64(uint64(S) >> 7)
	if ay != 0 {
		S = ay
		l = l + B
		A = A + B
		t = C
		goto P
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	aS = aR & 127
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(aS)
	Y = l & 3
	Z = 0
	if 4 <= uint32(l) {
		goto Q
	}
	ae = t
	af = Z
R:
	E = b + af
	F = k + 6 + ae
	ag = Y
S:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aX)
	G = 1
	ah = ag - G
	if ah != 0 {
		E = E + G
		F = F - G
		ag = ah
		goto S
	}
T:
	ai = C
	goto v
Q:
	i = A
	D = Z
U:
	u = b + D
	aa = 3
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i+aa))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aT)
	ab = 1
	ac = 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+ac))))
	*(*uint8)(unsafe.Add(a, uint32(u+ab))) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i+ab))))
	*(*uint8)(unsafe.Add(a, uint32(u+ac))) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(u+aa))) = uint8(aW)
	ad = 4
	v = D + ad
	if l&-4 != v {
		i = i - ad
		D = v
		goto U
	}
	if Y == 0 {
		goto T
	}
	ae = v ^ -1 + C
	af = v
	goto R
w:
	f = T
	goto x
i:
	*(*int32)(unsafe.Add(a, uint32(N))) = 7
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bC
	return
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a9 == 1 {
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ba == 0 {
		e = l2
		goto m
	}
	if f <= 0 {
		e = 1
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = 0
W:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n+bb))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l3+n))))
	if bc != bd {
		ak = n
		goto X
	}
	aj = n + 1
	if f != aj {
		n = aj
		goto W
	}
	ak = f
X:
	e = ak + 1
m:
	Fn21199(m, l0, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bf != 0 {
		goto d
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = J
	if e == J {
		goto Y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if uint32(e) <= uint32(K) {
		goto Z
	}
	if K != 0 {
		goto aa
	}
	al = 64
ab:
	q = base.I64_extend_i32_s(al)
ac:
	if uint64(q) < uint64(base.I64_extend_i32_u(e)) {
		q = q << 1
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	bj = Fn19928(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto l
	}
	L = Fn19932(m, bi, q)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if L == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = L
	*(*uint32)(unsafe.Add(a, uint32(l1)+84)) = uint32(q)
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	am = L
	an = bm
ad:
	if e != 0 {
		goto ae
	}
af:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = bo + e
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bp != 0 {
		goto d
	}
	g = 0
	goto c
V:
	g = 0
	goto c
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bg
	g = J
	goto c
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	am = bh
	an = 0
	goto ad
aa:
	al = K
	goto ab
ae:
	base.MemoryCopy(m, am+an, l3, e)
	goto af
z:
	w = 0
	goto g
B:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	as = bv
	at = ap
	goto F
C:
	ar = O
	goto D
G:
	base.MemoryCopy(m, as+at, l3+g, x)
	goto H
k:
	*(*int32)(unsafe.Add(a, uint32(N))) = 7
	goto j
I:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aw = bD
	ax = 0
	goto M
J:
	av = Q
	goto K
N:
	base.MemoryCopy(m, aw+ax, l3, l2)
	goto O
}
func Fn21666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, cG, cH, cI, bl, ae, bm, z, A, af, bn, ag, ah, ai, aj int32
	var bo, cJ, cK, cL, bp, ak, al, B, bq, am, an, ao, cM, cN, cO, C int32
	var br, cP, bs, ap, cQ, bt, p, aq, cR, ar, D, E, q, bu, cS, cT int32
	var cU, bv, cV, cW, bw, cX, cY, cZ, bx, c0, c1, e, c2, v, as, F int32
	var G, r, by, c3, c4, c5, bz, c6, c7, bA, c8, c9, da, bB, db, dc int32
	var f, dd, w, de, bC, at, H, I, s, bD, df, dg, dh, bE, di, dj int32
	var bF, dk, dl, dm, bG, dn, do, g, dp, J, b, dq, au, bH, bI, bJ int32
	var K, dr, bK, L, ds, N, c, O, x, av, bL, P, Q, aw, bM, ax int32
	var ay, az, aA, bN, dt, du, dv, bO, aB, aC, R, bP, aD, aE, aF, dw int32
	var dx, dy, S, dz, dA, bQ, aG, dB, dC, bR, aH, bS, aI, aJ, aK, aL int32
	var bT, dD, dE, dF, bU, aM, aN, T, bV, aO, aP, aQ, dG, dH, dI, U int32
	var i, aR, bW, aS, aT, bX, dJ, dK, dL, bY, bZ, b0, b1, dM, aU, dN int32
	var dO, dP, l, dQ, dR, j, aV, dS, dT, aW, aX, b2, dU, b3, b4, b5 int32
	var aY, aZ, dV, a0, b6, V, dW, n, dX, dY, k, a1, dZ, d0, a2, a3 int32
	var b7, d1, b8, b9, ca, a4, a5, d2, a6, cb, W, d3, cc, cd, ce, d4 int32
	var t, cf, cg, d5, u, ch, ci, cj, ck, cl, cm, d6, d7, cn, a7, d8 int32
	var d9, ea, eb, co, cp, cq, ec, a8, cr, X, Y, a9, cs, ba, bb, bc int32
	var bd, ct, ed, ee, ef, cu, be, bf, Z, cv, bg, bh, bi, eg, eh, ei int32
	var aa, ej, ek, cw, cx, el, cy, cz, cA, em, en, eo, bj, ep, y, cB int32
	var eq, cC, ab, cD, cE, bk, cF, er, h int32
	var ac, ad int64
	_, _ = dQ, dX
	o = m.G0
	d = o + -64
	m.G0 = d
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn21936(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if cI == 1 {
		goto N
	}
O:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bl != 0 {
		p = bl
		goto i
	}
	ae = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bm == ae {
		p = ae
		goto i
	}
	z = bm
P:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	af = 8816243
	bn = 12
	if A == 0 {
		goto Q
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ag == 0 {
		goto R
	}
	ah = A + 1
	ai = af
	aj = bn
	bo = ag
S:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[139]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[139]))))
	if cJ != cL {
		goto T
	}
	bp = 1
	ak = ai + bp
	al = aj - bp
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if B == 0 {
		am = ak
		an = B
		ao = al
		goto y
	}
	bq = 1
	if aj != bq {
		ah = ah + bq
		ai = ak
		aj = al
		bo = B
		goto S
	}
	am = ak
	an = B
	ao = al
y:
	if ao == 0 {
		goto U
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[139]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[139]))))
	C = base.B2i32(cM == cO)
j:
	if C == 0 {
		goto z
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(br)+12)))
	if cP != 58 {
		goto z
	}
	bs = br + 12
V:
	ap = bs + 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cQ == 32 {
		bs = ap
		goto V
	}
	p = ap
i:
	if p != 0 {
		goto W
	}
	aq = l2
X:
	if aq != 0 {
		b = aq
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch cR - 2 {
	case 0:
		goto Y
	default:
	case 2:
		b = 8895959
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	H = 0
	if at == H {
		J = H
		goto k
	}
	I = Fn28022(m, at)
	a = m.M
	if uint32(I) < 4 {
		J = H
		goto k
	}
	s = at + I
	bD = s - 4
	df = Fn21953(m, bD, 8771188)
	a = m.M
	if df != 0 {
		g = 23805024
		goto b
	}
	dg = Fn21953(m, bD, 8746373)
	a = m.M
	if dg != 0 {
		g = 23805032
		goto b
	}
	if I == 4 {
		goto A
	}
	dh = Fn21953(m, s-5, 8767113)
	a = m.M
	if dh == 0 {
		goto A
	}
	g = 23805040
b:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = dp
k:
	b = J
f:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dq == 4 {
		goto Z
	}
	bI = 0
	if p != 0 {
		N = b
		goto l
	}
	if b == 0 {
		N = b
		goto l
	}
	bJ = 10
	K = 0
	if b == K {
		L = K
		goto m
	}
	dr = Fn21954(m, b, 8676287, bJ)
	a = m.M
	if dr == 0 {
		L = K
		goto m
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b+bJ))))
	if 59 < uint32(bK) {
		L = K
		goto m
	}
	L = base.I32_wrap_i64(int64(base.Ui64(int64(576460756598400513)) >> (uint(base.I64_extend_i32_u(bK)) % 64)))
m:
	if L&1 == 0 {
		N = b
		goto l
	}
	if l4 != 0 {
		goto aa
	}
ab:
	N = 0
l:
	c = N
	O = bI
	x = 0
B:
	av = l1 + 40
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bL != 0 {
		goto ac
	}
ad:
	if l3 != 0 {
		i = l3
		goto n
	}
	aG = 8466355
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dB != 0 {
		i = aG
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if dC != 0 {
		i = aG
		goto n
	}
	bR = 0
	if c == bR {
		a8 = bR
		goto o
	}
	aH = 9213835
	bS = 10
	if c == 0 {
		goto ae
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI == 0 {
		goto af
	}
	aJ = c + 1
	aK = aH
	aL = bS
	bT = aI
ag:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[139]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[139]))))
	if dD != dF {
		goto ah
	}
	bU = 1
	aM = aK + bU
	aN = aL - bU
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if T == 0 {
		aO = aM
		aP = T
		aQ = aN
		goto C
	}
	bV = 1
	if aL != bV {
		aJ = aJ + bV
		aK = aM
		aL = aN
		bT = T
		goto ag
	}
	aO = aM
	aP = T
	aQ = aN
C:
	if aQ == 0 {
		goto ai
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[139]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[139]))))
	U = base.B2i32(dG == dI)
p:
	if U != 0 {
		goto D
	}
	i = aG
n:
	aR = 8466355
	if i == 0 {
		goto aj
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bW != 0 {
		goto ak
	}
	b1 = aR
al:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	aU = base.B2i32(dM == 0)
E:
	if aU == 0 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if dN != 0 {
		goto F
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dO == 0 {
		goto q
	}
F:
	if l4 != 0 {
		goto am
	}
an:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if l == 0 {
		goto G
	}
	dQ = 9352412
	dR = m.G0
	j = dR - 32
	m.G0 = j
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if aV != 0 {
		goto ao
	}
ap:
	dT = Fn28014(m, l, base.I32_extend8_s(aV))
	a = m.M
	V = dT
r:
	m.G0 = j + 32
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(V-l+l))))
	if dW == 0 {
		goto G
	}
	h = 43
c:
	m.G0 = d - -64
	return h
a:
	return 0
N:
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = 0
	goto O
aq:
	p = ae
	goto i
z:
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bt != 0 {
		z = bt
		goto P
	}
	goto aq
Q:
	C = base.B2i32(A|af == 0) & 1
	goto j
R:
	am = af
	an = ag
	ao = bn
	goto y
T:
	C = 0
	goto j
U:
	C = 1
	goto j
W:
	aq = p
	goto X
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	D = 0
	if ar == D {
		v = D
		goto s
	}
	E = Fn28022(m, ar)
	a = m.M
	if uint32(E) < 4 {
		v = D
		goto s
	}
	q = ar + E
	bu = q - 4
	cS = Fn21953(m, bu, 8771188)
	a = m.M
	if cS != 0 {
		e = 23805024
		goto d
	}
	cT = Fn21953(m, bu, 8746373)
	a = m.M
	if cT != 0 {
		e = 23805032
		goto d
	}
	if E == 4 {
		goto H
	}
	cU = Fn21953(m, q-5, 8767113)
	a = m.M
	if cU == 0 {
		goto H
	}
	e = 23805040
d:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = c2
s:
	if v != 0 {
		b = v
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = 0
	if as == F {
		w = F
		goto t
	}
	G = Fn28022(m, as)
	a = m.M
	if uint32(G) < 4 {
		w = F
		goto t
	}
	r = as + G
	by = r - 4
	c3 = Fn21953(m, by, 8771188)
	a = m.M
	if c3 != 0 {
		f = 23805024
		goto e
	}
	c4 = Fn21953(m, by, 8746373)
	a = m.M
	if c4 != 0 {
		f = 23805032
		goto e
	}
	if G == 4 {
		goto I
	}
	c5 = Fn21953(m, r-5, 8767113)
	a = m.M
	if c5 == 0 {
		goto I
	}
	f = 23805040
e:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = dd
t:
	if w != 0 {
		b = w
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if de != 0 {
		goto ar
	}
	bC = 0
as:
	b = bC
	goto f
H:
	bv = q - 4
	cV = Fn21953(m, bv, 8746773)
	a = m.M
	if cV != 0 {
		e = 23805048
		goto d
	}
	cW = Fn21953(m, bv, 8745687)
	a = m.M
	if cW != 0 {
		e = 23805056
		goto d
	}
	bw = q - 4
	cX = Fn21953(m, bw, 8433433)
	a = m.M
	if cX != 0 {
		e = 23805064
		goto d
	}
	cY = Fn21953(m, bw, 8693879)
	a = m.M
	if cY != 0 {
		e = 23805072
		goto d
	}
	if E == 4 {
		goto at
	}
	cZ = Fn21953(m, q-5, 8709581)
	a = m.M
	if cZ != 0 {
		e = 23805080
		goto d
	}
at:
	bx = q - 4
	c0 = Fn21953(m, bx, 8772076)
	a = m.M
	if c0 != 0 {
		e = 23805088
		goto d
	}
	c1 = Fn21953(m, bx, 8706074)
	a = m.M
	if c1 == 0 {
		v = D
		goto s
	}
	e = 23805096
	goto d
I:
	bz = r - 4
	c6 = Fn21953(m, bz, 8746773)
	a = m.M
	if c6 != 0 {
		f = 23805048
		goto e
	}
	c7 = Fn21953(m, bz, 8745687)
	a = m.M
	if c7 != 0 {
		f = 23805056
		goto e
	}
	bA = r - 4
	c8 = Fn21953(m, bA, 8433433)
	a = m.M
	if c8 != 0 {
		f = 23805064
		goto e
	}
	c9 = Fn21953(m, bA, 8693879)
	a = m.M
	if c9 != 0 {
		f = 23805072
		goto e
	}
	if G == 4 {
		goto au
	}
	da = Fn21953(m, r-5, 8709581)
	a = m.M
	if da != 0 {
		f = 23805080
		goto e
	}
au:
	bB = r - 4
	db = Fn21953(m, bB, 8772076)
	a = m.M
	if db != 0 {
		f = 23805088
		goto e
	}
	dc = Fn21953(m, bB, 8706074)
	a = m.M
	if dc == 0 {
		w = F
		goto t
	}
	f = 23805096
	goto e
ar:
	bC = 8701135
	goto as
A:
	bE = s - 4
	di = Fn21953(m, bE, 8746773)
	a = m.M
	if di != 0 {
		g = 23805048
		goto b
	}
	dj = Fn21953(m, bE, 8745687)
	a = m.M
	if dj != 0 {
		g = 23805056
		goto b
	}
	bF = s - 4
	dk = Fn21953(m, bF, 8433433)
	a = m.M
	if dk != 0 {
		g = 23805064
		goto b
	}
	dl = Fn21953(m, bF, 8693879)
	a = m.M
	if dl != 0 {
		g = 23805072
		goto b
	}
	if I == 4 {
		goto av
	}
	dm = Fn21953(m, s-5, 8709581)
	a = m.M
	if dm != 0 {
		g = 23805080
		goto b
	}
av:
	bG = s - 4
	dn = Fn21953(m, bG, 8772076)
	a = m.M
	if dn != 0 {
		g = 23805088
		goto b
	}
	do = Fn21953(m, bG, 8706074)
	a = m.M
	if do == 0 {
		J = H
		goto k
	}
	g = 23805096
	goto b
Z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if au != 0 {
		goto aw
	}
	bH = 0
ax:
	c = b
	O = au
	x = bH
	goto B
aw:
	bH = au + 12
	goto ax
aa:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ds != 0 {
		c = b
		O = bI
		x = 0
		goto B
	}
	goto ab
o:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cr != 0 {
		goto ay
	}
az:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == 0 {
		goto aA
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy == 0 {
		goto g
	}
	cz = cy
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	cA = Fn21664(m, av, 8573688, d)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if cA != 0 {
		h = cA
		goto c
	}
g:
	en = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if en == 1 {
		goto aC
	}
aD:
	bj = 0
	if O == bj {
		h = bj
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ep != 4 {
		h = bj
		goto c
	}
	y = 0
	cB = 19
	if c == y {
		ab = y
		goto u
	}
	eq = Fn21954(m, c, 8997500, cB)
	a = m.M
	if eq == 0 {
		ab = y
		goto u
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c+cB))))
	if 59 < uint32(cC) {
		ab = y
		goto u
	}
	ab = base.I32_wrap_i64(int64(base.Ui64(int64(576460756598400513)) >> (uint(base.I64_extend_i32_u(cC)) % 64)))
u:
	if ab&1 != 0 {
		goto aE
	}
	cD = y
aF:
	cE = O
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if bk == 0 {
		goto aH
	}
	cF = Fn21666(m, l0, bk, 0, cD, l4)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if cF == 0 {
		cE = bk
		goto aG
	}
	h = cF
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	if x != 0 {
		goto aI
	}
	co = 9357320
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = co
	if x != 0 {
		goto aK
	}
	cp = 9357320
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cp
	cq = Fn21664(m, av, 8558907, o+-48)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if cq != 0 {
		h = cq
		goto c
	}
	a8 = 1
	goto o
q:
	if c != 0 {
		goto D
	}
	a8 = 0
	goto o
ac:
	P = bL
aM:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = 8649064
	bM = 19
	if Q == 0 {
		goto aN
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ax == 0 {
		goto aO
	}
	ay = Q + 1
	az = aw
	aA = bM
	bN = ax
aP:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[139]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[139]))))
	if dt != dv {
		goto aQ
	}
	bO = 1
	aB = az + bO
	aC = aA - bO
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if R == 0 {
		aD = aB
		aE = R
		aF = aC
		goto J
	}
	bP = 1
	if aA != bP {
		ay = ay + bP
		az = aB
		aA = aC
		bN = R
		goto aP
	}
	aD = aB
	aE = R
	aF = aC
J:
	if aF == 0 {
		goto aR
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[139]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[139]))))
	S = base.B2i32(dw == dy)
v:
	if S != 0 {
		goto aS
	}
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bQ != 0 {
		P = bQ
		goto aM
	}
	goto ad
aN:
	S = base.B2i32(Q|aw == 0) & 1
	goto v
aO:
	aD = aw
	aE = ax
	aF = bM
	goto J
aQ:
	S = 0
	goto v
aR:
	S = 1
	goto v
aS:
	dz = *(*int32)(unsafe.Add(a, uint32(P)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+19)))
	if dA == 58 {
		goto q
	}
	goto aT
ae:
	U = base.B2i32(c|aH == 0) & 1
	goto p
af:
	aO = aH
	aP = aI
	aQ = bS
	goto C
ah:
	U = 0
	goto p
ai:
	U = 1
	goto p
aj:
	aU = base.B2i32(i|aR == 0)
	goto E
ak:
	aS = i + 1
	aT = aR
	bX = bW
aU:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[139]))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[139]))))
	if dJ != dL {
		goto aV
	}
	bY = 1
	bZ = aT + bY
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if b0 != 0 {
		aS = aS + bY
		aT = bZ
		bX = b0
		goto aU
	}
	b1 = bZ
	goto al
aV:
	aU = 0
	goto E
h:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cd == cc {
		t = 0
		goto K
	}
	ce = Fn21668(m, l0, cd, l4)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if ce != 0 {
		t = ce
		goto K
	}
	h = 27
	goto c
am:
	if l0 == 0 {
		goto h
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if dP&4 == 0 {
		goto h
	}
	goto an
G:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if n == 0 {
		goto h
	}
	dX = 9352412
	dY = m.G0
	k = dY - 32
	m.G0 = k
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if a1 != 0 {
		goto aW
	}
aX:
	d0 = Fn28014(m, n, base.I32_extend8_s(a1))
	a = m.M
	W = d0
w:
	m.G0 = k + 32
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(W-n+n))))
	if d3 == 0 {
		goto h
	}
	h = 43
	goto c
aY:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(j))) = ac
	aW = 9352413
	aX = aV
aZ:
	b2 = j + int32(uint32(aX)>>3)&28
	dU = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = int32(int64(dU) | int64(b3<<(uint(aX)%32)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if b4 != 0 {
		aW = aW + b3
		aX = b4
		goto aZ
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if b5 == 0 {
		V = l
		goto r
	}
	aY = l
	aZ = b5
a0:
	dV = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(aZ)>>3)&28)))
	if int32(uint32(dV)>>(uint(aZ)%32))&1 != 0 {
		V = aY
		goto r
	}
	a0 = aY + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if b6 != 0 {
		aY = a0
		aZ = b6
		goto a0
	}
	V = a0
	goto r
ao:
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if dS != 0 {
		goto aY
	}
	goto ap
a1:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(k))) = ad
	a2 = 9352413
	a3 = a1
a2:
	b7 = k + int32(uint32(a3)>>3)&28
	d1 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = int32(int64(d1) | int64(b8<<(uint(a3)%32)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if b9 != 0 {
		a2 = a2 + b8
		a3 = b9
		goto a2
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ca == 0 {
		W = n
		goto w
	}
	a4 = n
	a5 = ca
a3:
	d2 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(a5)>>3)&28)))
	if int32(uint32(d2)>>(uint(a5)%32))&1 != 0 {
		W = a4
		goto w
	}
	a6 = a4 + 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cb != 0 {
		a4 = a6
		a5 = cb
		goto a3
	}
	W = a6
	goto w
aW:
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if dZ != 0 {
		goto a1
	}
	goto aX
K:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cf == 0 {
		u = cc
		goto L
	}
	cg = Fn21668(m, l0, cf, l4)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if cg != 0 {
		u = cg
		goto L
	}
	cn = 0
	a7 = 27
a4:
	d8 = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[d8].(func(*base.Module, int32))(m, t)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[ea].(func(*base.Module, int32))(m, cn)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if a7 != 0 {
		h = a7
		goto c
	}
	goto q
L:
	if u != 0 {
		goto a5
	}
	ch = 9357320
a6:
	*(*int32)(unsafe.Add(a, uint32(o+-8))) = ch
	if u != 0 {
		goto a7
	}
	ci = 9357320
a8:
	*(*int32)(unsafe.Add(a, uint32(o+-12))) = ci
	if u != 0 {
		goto a9
	}
	cj = 9357320
ba:
	*(*int32)(unsafe.Add(a, uint32(o+-16))) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	if t != 0 {
		goto bb
	}
	ck = 9357320
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ck
	if t != 0 {
		goto bd
	}
	cl = 9357320
be:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cl
	if t != 0 {
		goto bf
	}
	cm = 9357320
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cm
	d6 = Fn21664(m, av, 8558584, o+-32)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cn = u
	a7 = d6
	goto a4
a5:
	ch = 9287909
	goto a6
a7:
	ci = u
	goto a8
a9:
	cj = 9285573
	goto ba
bb:
	ck = 9287909
	goto bc
bd:
	cl = t
	goto be
bf:
	cm = 9285586
	goto bg
aI:
	co = x
	goto aJ
aK:
	cp = 9156403
	goto aL
ay:
	X = cr
bh:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	a9 = 8763956
	cs = 25
	if Y == 0 {
		goto bi
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ba == 0 {
		goto bj
	}
	bb = Y + 1
	bc = a9
	bd = cs
	ct = ba
bk:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[139]))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[139]))))
	if ed != ef {
		goto bl
	}
	cu = 1
	be = bc + cu
	bf = bd - cu
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if Z == 0 {
		bg = be
		bh = Z
		bi = bf
		goto M
	}
	cv = 1
	if bd != cv {
		bb = bb + cv
		bc = be
		bd = bf
		ct = Z
		goto bk
	}
	bg = be
	bh = Z
	bi = bf
M:
	if bi == 0 {
		goto bm
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[139]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[139]))))
	aa = base.B2i32(eg == ei)
x:
	if aa != 0 {
		goto bn
	}
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if cw != 0 {
		X = cw
		goto bh
	}
	goto az
bi:
	aa = base.B2i32(Y|a9 == 0) & 1
	goto x
bj:
	bg = a9
	bh = ba
	bi = cs
	goto M
bl:
	aa = 0
	goto x
bm:
	aa = 1
	goto x
bn:
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+25)))
	if ek == 58 {
		goto g
	}
	goto bo
aA:
	if l4|(a8^1) != 0 {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if el != 4 {
		cz = 8476635
		goto aB
	}
	goto g
aC:
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = eo
	goto aD
aE:
	cD = 8997510
	goto aF
aH:
	h = 0
	goto c
}
func Fn21682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, b, L, N, aw, ax, ay, v, O, n, az, aA, aB, w, P int32
	var Q, aC, R, aD, S, T, o, U, V, x, y, z, W, A, B, aE int32
	var X, C, aF, Y, c, h, i, j, Z, D, E, aa, aG, ab, ac, ad int32
	var p, ae, k, l, af, q, ag, ah, aH, aI, aJ, ai, aj, e, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, F, aT, aU, aV, aW, aX, aY, ak, aZ int32
	var a0, a1, al, am, r, an, G, a2, a3, a4, a5, ao, ap, H, aq, ar int32
	var a6, as, a7, I, at, d int32
	var s, au, J, t, K, av, u int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b&131072 != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if b&1024 != 0 {
		goto m
	}
	if b&2048 == 0 {
		goto n
	}
	if b&4096 != 0 {
		goto o
	}
	U = 23805184
p:
	V = U
	x = int32(uint32(b&8) >> 3)
	s = 16
q:
	if o == -1 {
		goto r
	}
	y = o
s:
	if l3 != 0 {
		goto t
	}
	c = 324
	h = y
	i = x
	j = f
c:
	Z = 324 - c
	D = h - Z
	E = g - Z
	aa = 1032
	if b&aa != aa {
		goto f
	}
	if 0 < D {
		goto f
	}
	aG = 48
	*(*uint8)(unsafe.Add(a, uint32(c+l5))) = uint8(aG)
	ab = 1
	k = c - ab
	l = E - ab
d:
	if i != 0 {
		goto u
	}
	af = l
v:
	q = af - (base.B2i32(b&3 != 0) | j)
	ag = b & 260
	if ag != 0 {
		goto w
	}
	if q <= 0 {
		goto x
	}
	ah = q
y:
	aH = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 32, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		d = 1
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = aJ + ai
	aj = ah - ai
	if 0 < aj {
		ah = aj
		goto y
	}
	e = -1
g:
	if j != 0 {
		goto z
	}
	if b&2 != 0 {
		goto A
	}
	if b&1 == 0 {
		goto h
	}
	aO = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 32, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto e
	}
	return 1
b:
	return d
l:
	L = b & 4
	if L != 0 {
		n = g
		goto i
	}
	if g < 2 {
		goto B
	}
	N = g
C:
	aw = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 32, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		d = 1
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l6)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = ay + v
	O = N - v
	if v < O {
		N = O
		goto C
	}
	n = 0
i:
	az = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, base.I32_wrap_i64(l3)&255, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aB + 1
	w = 0
	if L == w {
		d = w
		goto b
	}
	if n < 2 {
		d = w
		goto b
	}
	P = n + 1
E:
	Q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 32, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = base.B2i32(Q != 0)
	if Q != 0 {
		d = R
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l6)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = aD + S
	T = P - S
	if 2 < T {
		P = T
		goto E
	}
	d = R
	goto b
B:
	n = g - 1
	goto i
a:
	return 0
D:
	return 1
t:
	C = 324
	u = l3
F:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V+base.I32_wrap_i64(u&(s+4294967295))))))
	*(*uint8)(unsafe.Add(a, uint32(C+l5))) = uint8(aF)
	Y = C - 1
	if uint64(s) <= uint64(u) {
		C = Y
		u = int64(uint64(u) >> (uint(base.I64_ctz(s)) % 64))
		goto F
	}
	c = Y
	h = y
	i = x
	j = f
	goto c
n:
	if o == -1 {
		goto G
	}
	z = o
H:
	W = 324
	au = 0
	A = base.B2i32(b&512 == 0) & base.B2i32(l4 < au)
	if A != 0 {
		goto I
	}
	J = l3
J:
	if J == 0 {
		c = W
		h = z
		i = f
		j = A
		goto c
	}
	B = W
	t = J
K:
	K = 10
	av = base.I64_div_u_s(t, K)
	aE = base.I32_wrap_i64(t-av*K) | 48
	*(*uint8)(unsafe.Add(a, uint32(B+l5))) = uint8(aE)
	X = B - 1
	if base.B2i32(uint64(t) < uint64(K)) == 0 {
		B = X
		t = av
		goto K
	}
	c = X
	h = z
	i = f
	j = A
	goto c
m:
	V = 23805184
	x = f
	s = 8
	goto q
o:
	U = 23805216
	goto p
r:
	y = 1
	goto s
G:
	z = 1
	goto H
I:
	J = au - l4
	goto J
f:
	if D <= 0 {
		k = c
		l = E
		goto d
	}
	ac = E - D
	if c < 0 {
		k = c
		l = ac
		goto d
	}
	ad = c + h - 325
	if uint32(c) < uint32(ad) {
		goto L
	}
	p = ad
M:
	ae = p + 1
	if ae != 0 {
		goto N
	}
O:
	k = c + (p ^ -1)
	l = ac
	goto d
L:
	p = c
	goto M
N:
	base.MemoryFill(m, l5+(c-p), int32(48), ae)
	goto O
u:
	af = l - 2
	goto v
w:
	e = q
	goto g
x:
	e = q - 1
	goto g
h:
	if i != 0 {
		goto P
	}
Q:
	if ag != 256 {
		goto R
	}
	if e <= 0 {
		goto S
	}
	ak = e
T:
	aZ = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 48, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto U
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = a1 + al
	am = ak - al
	if 0 < am {
		ak = am
		goto T
	}
	r = -1
j:
	if k <= 323 {
		goto V
	}
k:
	H = 0
	if b&4 == H {
		d = H
		goto b
	}
	if r <= 0 {
		d = H
		goto b
	}
	aq = r + 1
W:
	ar = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 32, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	as = base.B2i32(ar != 0)
	if ar != 0 {
		d = as
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = a7 + I
	at = aq - I
	if I < at {
		aq = at
		goto W
	}
	d = as
	goto b
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aQ + 1
	goto h
z:
	aK = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 45, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto e
	}
	return 1
A:
	aM = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 43, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto e
	}
	return 1
P:
	aR = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 48, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto X
	}
	F = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aT + F
	if b&4096 != 0 {
		goto Y
	}
	aW = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 120, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		d = F
		goto b
	}
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aY + 1
	goto Q
X:
	return 1
Y:
	aU = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 88, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto Z
	}
	d = F
	goto b
R:
	r = e
	goto j
S:
	r = e - 1
	goto j
U:
	return 1
V:
	an = 1
	G = k
aa:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G+(l5+an)))))
	a3 = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a2, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		d = an
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l6)))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = a5 + ao
	ap = G + ao
	if ap != 324 {
		G = ap
		goto aa
	}
	goto k
	goto k
}
func Fn21907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aI, b, n, r, T, aJ, aK, aL, U, s, aM, z, aN, aO, aP, aQ int32
	var g, aR, V, aS, aT, aU, aV, c, A, aW, aX, aY, h, aZ, a0, a1 int32
	var a2, a3, W, a4, a5, a6, a7, a8, X, a9, ba, Y, B, Z, aa, ab int32
	var o, ac, bb, bc, bd, t, u, be, bf, i, p, bg, C, ad, ae, af int32
	var D, ag, f, bh, E, bi, bj, bk, bl, v, bm, ah, bn, bo, bp, bq int32
	var e, br, j, bs, bt, bu, F, ai, bv, bw, aj, bx, by, k, bz, bA int32
	var bB, bC, ak, bD, bE, d int32
	var w, l, x, bF, bG, al, am, an, ao, G, q, ap, H, aq, I, ar int64
	var as, bH, at, au, bI, av, bJ, J, aw, ax, K, bK, L, bL, bM, bN int64
	var bO, bP, ay, bQ, N, O, bR, bS, P, az, aA, bT, Q, aB, R, y int64
	var S, aC, aD, aE, aF, aG, aH, bU, bV, bW, bX, bY int64
	aI = m.G0
	b = aI - 112
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	T = l2 & 16
	if T != 0 {
		s = r
		goto i
	}
	if r&1 != 0 {
		s = r
		goto i
	}
	if l2&2 != 0 {
		goto q
	}
r:
	Fn21769(m, l0, 8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	U = aL | 1
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(U)
	s = U
i:
	if l2&1 == 0 {
		goto s
	}
	if l2&18 != 0 {
		goto m
	}
	if s&2 != 0 {
		goto m
	}
	c = l0 + 1216
	A = l0 + 1056
	Fn22200(m, A)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1000000
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	x = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	bF = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bG
	if uint64(w-9223372036854776) < 18437520701672696842 {
		goto c
	}
	if l == 0 {
		goto c
	}
	if 100 <= uint64(w) {
		goto t
	}
	ao = 1
u:
	G = w - ao
	q = base.I64_div_s(G*1000, l)
	if q < 2 {
		goto c
	}
	if uint64(q) <= 999 {
		goto v
	}
	ap = 1000
	H = base.I64_div_u_s(q, ap)
	aq = q - H*ap
	I = base.I64_div_u_s(aq, H)
	if uint64(aq) < uint64(H) {
		goto c
	}
	ar = l * I
	if uint64(ar+999) < 1999 {
		goto c
	}
	as = 1000
	bH = base.I64_div_s(ar, as)
	at = bH + l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I*as + 1000000
	if x == 0 {
		goto c
	}
	au = x * I
	if uint64(au+999) < 1999 {
		goto c
	}
	bI = base.I64_div_s(au, int64(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bI + x
c:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	aX = aW | 2
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(aX)
m:
	if l4 == 0 {
		goto n
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if aY&1 == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	switch int32(2) {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
d:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a3&8 == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if W != 0 {
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[143]))
	if a6 <= 0 {
		goto f
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn21524(m, l0, 9013125, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
f:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	X = 8
	a9 = a8 | X
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+2276))
	if ba != 0 {
		goto B
	}
	Y = X
C:
	d = Y
a:
	m.G0 = b + 112
	return d
q:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if aJ&1 == 0 {
		s = r
		goto i
	}
	goto r
b:
	return 0
s:
	if T != 0 {
		goto D
	}
E:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z != 0 {
		goto F
	}
	g = 23
G:
	if l0 == 0 {
		d = g
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aR&8 == 0 {
		d = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if V != 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, _consts[143]))
	if aU <= 0 {
		d = g
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn21524(m, l0, 8961368, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	d = g
	goto a
D:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1034)))
	if aM&4 != 0 {
		d = 0
		goto a
	}
	goto E
F:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, z, l2, l3, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	g = aP
	goto G
H:
	aS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aS <= 0 {
		d = g
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[143]))
	if 0 < aT {
		goto I
	}
	d = g
	goto a
t:
	al = 4096
	am = base.I64_div_u_s(w, int64(100))
	if uint64(al) <= uint64(am) {
		goto J
	}
	an = am
K:
	ao = an
	goto u
J:
	an = al
	goto K
v:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q * 1000
	goto c
n:
	av = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if av == -1 {
		goto L
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	J = av - bJ
	B = -1
	if 0 <= J {
		goto M
	}
	ab = 0
N:
	o = ab
O:
	ac = l4 - o
	bb = base.B2i32(uint32(l4) < uint32(o))
	if bb == 0 {
		goto P
	}
Q:
	if uint32(l4) < uint32(o) {
		goto R
	}
	t = o
S:
	if uint32(l4) < uint32(ac) {
		goto T
	}
	u = ac
U:
	if l2&128 == 0 {
		i = t
		p = u
		goto g
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if be&1 != 0 {
		i = t
		p = u
		goto g
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if aw <= ax {
		i = t
		p = u
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw - ax
	Fn21514(m, l0, 8754142, b+96)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	d = 18
	goto a
y:
	a1 = Fn21384(m, h)
	a = m.M
	if a1 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+440))
	*(*int32)(unsafe.Add(a, uint32(h)+440)) = a2 | 4
	goto d
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+440))
	*(*int32)(unsafe.Add(a, uint32(h)+440)) = a0 | 4
	goto d
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+440))
	*(*int32)(unsafe.Add(a, uint32(h)+440)) = aZ & -5
	goto d
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if a4 <= 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[143]))
	if 0 < a5 {
		goto A
	}
	goto f
B:
	Y = 0
	goto C
g:
	K = *(*int64)(unsafe.Add(a, uint32(l0)+752))
	if K == 0 {
		f = i
		goto j
	}
	if K == -1 {
		f = i
		goto j
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if bg&1024 != 0 {
		f = i
		goto j
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	L = K - bK
	C = -1
	if 0 <= L {
		goto V
	}
	af = 0
W:
	D = af
X:
	if uint32(i) < uint32(D) {
		goto Y
	}
	ag = D
Z:
	f = ag
j:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if bh&4 == 0 {
		goto aa
	}
ab:
	if f == 0 {
		goto k
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = bL + base.I64_extend_i32_u(f)
	if f != 0 {
		goto ac
	}
k:
	if p != 0 {
		goto ad
	}
	ak = 0
	if uint32(l4) <= uint32(f) {
		d = ak
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if bD&4 != 0 {
		d = ak
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+752))
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	Fn21514(m, l0, 8541253, b+32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	d = 63
	goto a
L:
	i = l4
	p = 0
	goto g
M:
	if 4294967295 < uint64(J) {
		goto ae
	}
	Z = base.I32_wrap_i64(J)
	if uint32(Z) < uint32(B) {
		goto af
	}
	aa = B
ag:
	ab = aa
	goto N
ae:
	o = B
	goto O
af:
	aa = Z
	goto ag
P:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	bd = bc | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(bd)
	goto Q
R:
	t = l4
	goto S
T:
	u = 0
	goto U
V:
	if 4294967295 < uint64(L) {
		goto ah
	}
	ad = base.I32_wrap_i64(L)
	if uint32(ad) < uint32(C) {
		goto ai
	}
	ae = C
aj:
	af = ae
	goto W
ah:
	D = C
	goto X
ai:
	ae = ad
	goto aj
Y:
	ag = i
	goto Z
aa:
	if f|l2&128 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E != 0 {
		goto ak
	}
	v = 23
al:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bm&8 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ah != 0 {
		goto am
	}
	bp = *(*int32)(unsafe.Add(a, _consts[143]))
	if bp <= 0 {
		goto h
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	Fn21524(m, l0, 8961323, b+80)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
h:
	if v != 0 {
		d = v
		goto a
	}
	goto ab
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, E, l2, l3, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	v = bk
	goto al
am:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bn <= 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, _consts[143]))
	if 0 < bo {
		goto an
	}
	goto h
ac:
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	*(*int64)(unsafe.Add(a, uint32(l0)+1200)) = bM + base.I64_extend_i32_u(f)
	e = l0 + 1216
	br = m.G0
	j = br - 16
	m.G0 = j
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if bs&1 != 0 {
		goto o
	}
	bN = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if bN == 0 {
		goto o
	}
	Fn22200(m, j)
	a = m.M
	bO = *(*int64)(unsafe.Add(a, uint32(e)+56))
	bP = *(*int64)(unsafe.Add(a, uint32(j)))
	if bO == bP {
		goto ao
	}
ap:
	F = l0 + 1272
	ay = Fn22202(m, j, F)
	a = m.M
	if ay < 0 {
		goto l
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+48))
	N = bQ + ay
	O = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if N < O {
		goto l
	}
	bR = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(F))) = bS
	P = base.I64_div_s(N, O)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = N - P*O
	az = 9223372036854775807
	aA = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bT = base.I64_div_s(az, P)
	if bT < aA {
		goto aq
	}
	Q = aA * P
ar:
	aB = *(*int64)(unsafe.Add(a, uint32(e)+40))
	R = Q + aB
	if base.B2i32(aB < 0)^base.B2i32(R < Q) != 0 {
		goto as
	}
	y = R
at:
	S = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if y < S {
		goto au
	}
	aC = S
av:
	if S == 0 {
		goto aw
	}
	aD = aC
ax:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aD
l:
	aE = int64(-9223372036854775807 - 1)
	aF = *(*int64)(unsafe.Add(a, uint32(e)+40))
	aG = base.I64_extend_i32_u(f)
	if aF <= aG|aE {
		goto ay
	}
	aH = aF - aG
az:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aH
o:
	m.G0 = j + 16
	goto k
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bt == bu {
		goto l
	}
	goto ap
aq:
	Q = az
	goto ar
as:
	y = R>>63 ^ int64(-9223372036854775807-1)
	goto at
au:
	aC = y
	goto av
aw:
	aD = y
	goto ax
ay:
	aH = aE
	goto az
ad:
	ai = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if bv&4 != 0 {
		d = ai
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bw&8 == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aj != 0 {
		goto aA
	}
aB:
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	bW = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(b+72))) = bW
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	Fn21517(m, l0, 8887155, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto e
	}
	switch int32(1) {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
	}
e:
	d = ai
	goto a
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bx <= 0 {
		goto p
	}
	goto aB
aE:
	bB = Fn21384(m, k)
	a = m.M
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = bC | 4
	goto e
aD:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = bA | 4
	goto e
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = bz & -5
	goto e
}
func Fn22367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, e, aG, aH, aI, aJ, aK, aL, aM, T, U, v, V, w, x, y int32
	var W, X, l, z, A, B, C, Y, aN, Z, D, f, g, aa, aO, aP int32
	var ab, aQ, aR, ac, E, ad, ae, F, G, af, aS, ag, n, ah, H, I int32
	var J, K, L, ai, aj, ak, al, am, d, o, p, an, q, aT, j, aU int32
	var r, aV, aW, aX, aY, ao, N, s, ap, O, aZ, a0, a1, aq, P, Q int32
	var R, t, ar, as, at, au, av, aw, c, h, ax, ay, a2, az, i, a3 int32
	var aA, aB, a4, aC, a5, a6, a7, a8, a9, aD, S, k, aE, u, ba, bb int32
	var bc, bd, aF int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	switch e - 3 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	if l4 <= 0 {
		goto a
	}
	if e <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	T = 1
	U = e << (uint(T) % 32)
	v = 3
	V = b & v
	w = l1
	x = l3
	y = l4
d:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = 0
	l = X
	z = e * 6
	A = X
	B = e << 2
	C = U
e:
	Y = 2
	aN = *(*int32)(unsafe.Add(a, uint32(l2+A<<(uint(Y)%32))))
	Z = *(*int32)(unsafe.Add(a, uint32(aN+x<<(uint(Y)%32))))
	D = 0
	if base.B2i32(uint32(b-T) < uint32(v)) == D {
		goto f
	}
	ad = W
	ae = D
g:
	F = ad + l
	G = Z + ae<<1
	af = V
h:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aS)
	ag = af - 1
	if ag != 0 {
		F = F + U
		G = G + 2
		af = ag
		goto h
	}
i:
	n = 2
	ah = A + 1
	if ah != e {
		l = l + n
		z = z + n
		A = ah
		B = B + n
		C = C + n
		goto e
	}
	H = 1
	if H < y {
		w = w + 4
		x = x + H
		y = y - H
		goto d
	}
a:
	return
j:
	P = l1
	Q = l3
	R = l4
k:
	t = Q << 2
	ar = *(*int32)(unsafe.Add(a, uint32(aG+t)))
	as = *(*int32)(unsafe.Add(a, uint32(t+aH)))
	at = *(*int32)(unsafe.Add(a, uint32(t+aI)))
	au = *(*int32)(unsafe.Add(a, uint32(t+aJ)))
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = 0
	if b != 1 {
		goto l
	}
	k = av
	aE = aw
m:
	u = aE << 1
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(au+u))) = uint16(ba)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	*(*uint16)(unsafe.Add(a, uint32(u+at))) = uint16(bb)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	*(*uint16)(unsafe.Add(a, uint32(u+as))) = uint16(bc)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	*(*uint16)(unsafe.Add(a, uint32(u+ar))) = uint16(bd)
n:
	aF = 1
	if 2 <= R {
		P = P + 4
		Q = Q + aF
		R = R - aF
		goto k
	}
	goto a
o:
	I = l1
	J = l3
	K = l4
p:
	L = J << 2
	ai = *(*int32)(unsafe.Add(a, uint32(aK+L)))
	aj = *(*int32)(unsafe.Add(a, uint32(L+aL)))
	ak = *(*int32)(unsafe.Add(a, uint32(L+aM)))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	am = 0
	if b != 1 {
		goto q
	}
	s = al
	ap = am
r:
	O = ap << 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(ak+O))) = uint16(aZ)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	*(*uint16)(unsafe.Add(a, uint32(O+aj))) = uint16(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	*(*uint16)(unsafe.Add(a, uint32(O+ai))) = uint16(a1)
s:
	aq = 1
	if 2 <= K {
		I = I + 4
		J = J + aq
		K = K - aq
		goto p
	}
	goto a
b:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	goto o
c:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	goto j
f:
	f = W
	g = Z
	aa = D
t:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(f+l))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f+C))))
	*(*uint16)(unsafe.Add(a, uint32(g+2))) = uint16(aP)
	ab = 4
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(f+B))))
	*(*uint16)(unsafe.Add(a, uint32(g+ab))) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(f+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(aR)
	ac = f + e<<(uint(v)%32)
	E = aa + ab
	if b&-4 != E {
		f = ac
		g = g + 8
		aa = E
		goto t
	}
	if V == 0 {
		goto i
	}
	ad = ac
	ae = E
	goto g
q:
	d = al
	o = ai
	p = aj
	an = am
	q = ak
u:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aT)
	j = 2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d+j))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aU)
	r = 4
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d+r))))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	*(*uint16)(unsafe.Add(a, uint32(q+j))) = uint16(aW)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	*(*uint16)(unsafe.Add(a, uint32(p+j))) = uint16(aX)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	*(*uint16)(unsafe.Add(a, uint32(o+j))) = uint16(aY)
	ao = d + 12
	N = an + j
	if b&-2 != N {
		d = ao
		o = o + r
		p = p + r
		an = N
		q = q + r
		goto u
	}
	if b&1 == 0 {
		goto s
	}
	s = ao
	ap = N
	goto r
l:
	c = av
	h = 0
	ax = aw
v:
	ay = h + au
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(a2)
	az = h + at
	i = 2
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i))))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(a3)
	aA = h + as
	aB = 4
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aB))))
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(a4)
	aC = h + ar
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(a5)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+8))))
	*(*uint16)(unsafe.Add(a, uint32(ay+i))) = uint16(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+10))))
	*(*uint16)(unsafe.Add(a, uint32(az+i))) = uint16(a7)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+12))))
	*(*uint16)(unsafe.Add(a, uint32(aA+i))) = uint16(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+14))))
	*(*uint16)(unsafe.Add(a, uint32(aC+i))) = uint16(a9)
	aD = c + 16
	S = ax + i
	if b&-2 != S {
		c = aD
		h = h + aB
		ax = S
		goto v
	}
	if b&1 == 0 {
		goto n
	}
	k = aD
	aE = S
	goto m
}
func Fn22529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, w, au, av, aw, x, ax, ay, az, aA, aB, aC, aD, aE, y, f int32
	var aF, z, aG, aH, aI, aJ, aK, A, g, aL, B, aM, aN, aO, aP, aQ int32
	var C, h, D, aR, E, aS, aT, aU, aV, aW, F, i, aX, G, H, aY int32
	var aZ, a0, a1, a2, a3, I, J, j, a4, K, a5, a6, a7, a8, a9, L int32
	var k, ba, N, O, bb, bc, bd, be, bf, bg, P, Q, l, bh, R, bi int32
	var bj, bk, bl, bm, S, n, bn, d, bo, bp, bq, br, bs, bt, T, bu int32
	var bv, U, V, bw, bx, by, o, W, bz, bA, bB, p, X, bC, bD, Y int32
	var bE, bF, Z, aa, ab, ac, ad, q, ae, c, r, bG, bH, bI, bJ, bK int32
	var s, af, bL, ag, bM, bN, bO, bP, bQ, ah, t, ai, aj, ak, al, bR int32
	var bS, bT, bU, bV, am, u, an, bW, e, bX, bY, bZ, b0, b1, b2, v int32
	var ao, ap, aq, b3, ar, as, b4, at int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if aw != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l3
	az = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = l2
	if w == 0 {
		goto e
	}
	y = w
	f = au
f:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = y - 1
	if z != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	A = aJ
	g = aK
i:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	B = A - 1
	if B != 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	C = aP
	h = aQ
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = D
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(aR)+124)) = D
	E = C - 1
	if E != 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	F = aV
	i = aW
o:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	G = aX << 8
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	H = F - 1
	if H != 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	I = a1
	J = a2
	j = a3
r:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a4 + I
	K = J - 1
	if K != 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	L = a8
	k = a9
u:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	N = ba << 8
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N
	O = L - 1
	if O != 0 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	P = be
	Q = bf
	l = bg
x:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bh + P
	R = Q - 1
	if R != 0 {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bl
	n = bm
A:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bn
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 100
	br = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.T0[bs].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	T = 8
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bu == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bv == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < U {
		o = U
		goto B
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 32
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	m.T0[bw].(func(*base.Module, int32))(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = by
B:
	if o*3 != aF<<(uint(T)%32)|aL-T {
		goto C
	}
	p = o
D:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if X == 0 {
		goto E
	}
	Z = p
	aa = X
F:
	ab = 1
	ac = n + ab
	ad = S - ab
	if 0 < Z {
		goto G
	}
	ar = ac
	as = ad
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = at
	return at
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 58
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[ax].(func(*base.Module, int32))(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto d
	}
a:
	return 0
e:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(b)))
		aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
		y = aE
		f = aD
		goto f
	}
	return 0
g:
	A = z
	g = f + 1
	goto i
h:
	return 0
j:
	C = B
	h = g + 1
	goto l
k:
	return 0
m:
	F = E
	i = h + 1
	goto o
n:
	return 0
p:
	I = G
	J = H
	j = i + 1
	goto r
q:
	return 0
s:
	L = K
	k = j + 1
	goto u
t:
	return 0
v:
	P = N
	Q = O
	l = k + 1
	goto x
w:
	return 0
y:
	S = R
	n = l + 1
	goto A
z:
	return 0
C:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = 11
	bz = *(*int32)(unsafe.Add(a, uint32(W)))
	m.T0[bz].(func(*base.Module, int32))(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = bB
	goto D
E:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	Y = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, p*84)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = Y
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = bF
	aa = Y
	goto F
G:
	q = 0
	ae = ac
	c = aa
	r = ad
I:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	if r == 0 {
		goto J
	}
	s = ae
	af = r
K:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	ag = af - 1
	if ag != 0 {
		goto L
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = m.T0[bM].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto M
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = bP
	t = bQ
N:
	ai = c + 12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj & 15
	ak = c + 8
	*(*int32)(unsafe.Add(a, uint32(ak))) = int32(uint32(aj) >> 4)
	al = ah - 1
	if al != 0 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = m.T0[bR].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	am = bU
	u = bV
Q:
	an = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(an))) = bW
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bZ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 101
	b0 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[b1].(func(*base.Module, int32, int32))(m, l0, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	v = 1
	ao = u + v
	ap = am - v
	aq = q + v
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aq < b3 {
		q = aq
		ae = ao
		c = c + 84
		r = ap
		goto I
	}
	ar = ao
	as = ap
	goto H
J:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
		bK = *(*int32)(unsafe.Add(a, uint32(b)))
		s = bK
		af = bJ
		goto K
	}
	return 0
L:
	ah = ag
	t = s + 1
	goto N
M:
	return 0
O:
	am = al
	u = t + 1
	goto Q
P:
	return 0
}
func Fn22577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, e, aG, aH, aI, aJ, aK, aL, aM, T, U, v, V, w, x, y int32
	var W, X, l, z, A, B, C, Y, aN, Z, D, f, g, aa, aO, aP int32
	var ab, aQ, aR, ac, E, ad, ae, F, G, af, aS, ag, n, ah, H, I int32
	var J, K, L, ai, aj, ak, al, am, d, o, p, an, q, aT, j, aU int32
	var r, aV, aW, aX, aY, ao, N, s, ap, O, aZ, a0, a1, aq, P, Q int32
	var R, t, ar, as, at, au, av, aw, c, h, ax, ay, a2, i, az, a3 int32
	var aA, aB, a4, aC, a5, a6, a7, a8, a9, aD, S, k, aE, u, ba, bb int32
	var bc, bd, aF int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch e - 3 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	if l4 <= 0 {
		goto a
	}
	if e <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	T = 1
	U = e << (uint(T) % 32)
	v = 3
	V = b & v
	w = l2
	x = l3
	y = l4
d:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = 0
	l = X
	z = e * 6
	A = X
	B = e << 2
	C = U
e:
	Y = 2
	aN = *(*int32)(unsafe.Add(a, uint32(l1+A<<(uint(Y)%32))))
	Z = *(*int32)(unsafe.Add(a, uint32(aN+w<<(uint(Y)%32))))
	D = 0
	if base.B2i32(uint32(b-T) < uint32(v)) == D {
		goto f
	}
	ad = W
	ae = D
g:
	F = ad + l
	G = Z + ae<<1
	af = V
h:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aS)
	ag = af - 1
	if ag != 0 {
		F = F + U
		G = G + 2
		af = ag
		goto h
	}
i:
	n = 2
	ah = A + 1
	if ah != e {
		l = l + n
		z = z + n
		A = ah
		B = B + n
		C = C + n
		goto e
	}
	H = 1
	if H < y {
		w = w + H
		x = x + 4
		y = y - H
		goto d
	}
a:
	return
j:
	P = l2
	Q = l3
	R = l4
k:
	t = P << 2
	ar = *(*int32)(unsafe.Add(a, uint32(aG+t)))
	as = *(*int32)(unsafe.Add(a, uint32(t+aH)))
	at = *(*int32)(unsafe.Add(a, uint32(t+aI)))
	au = *(*int32)(unsafe.Add(a, uint32(t+aJ)))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	aw = 0
	if b != 1 {
		goto l
	}
	k = av
	aE = aw
m:
	u = aE << 1
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(au+u))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ba)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(u+at))))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(bb)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(u+as))))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(bc)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(u+ar))))
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bd)
n:
	aF = 1
	if 2 <= R {
		P = P + aF
		Q = Q + 4
		R = R - aF
		goto k
	}
	goto a
o:
	I = l2
	J = l3
	K = l4
p:
	L = I << 2
	ai = *(*int32)(unsafe.Add(a, uint32(aK+L)))
	aj = *(*int32)(unsafe.Add(a, uint32(L+aL)))
	ak = *(*int32)(unsafe.Add(a, uint32(L+aM)))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	am = 0
	if b != 1 {
		goto q
	}
	s = al
	ap = am
r:
	O = ap << 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ak+O))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aZ)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(O+aj))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(O+ai))))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(a1)
s:
	aq = 1
	if 2 <= K {
		I = I + aq
		J = J + 4
		K = K - aq
		goto p
	}
	goto a
b:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	goto o
c:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	goto j
f:
	f = W
	g = Z
	aa = D
t:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(f+l))) = uint16(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	*(*uint16)(unsafe.Add(a, uint32(f+C))) = uint16(aP)
	ab = 4
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(g+ab))))
	*(*uint16)(unsafe.Add(a, uint32(f+B))) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	*(*uint16)(unsafe.Add(a, uint32(f+z))) = uint16(aR)
	ac = f + e<<(uint(v)%32)
	E = aa + ab
	if b&-4 != E {
		f = ac
		g = g + 8
		aa = E
		goto t
	}
	if V == 0 {
		goto i
	}
	ad = ac
	ae = E
	goto g
q:
	d = al
	o = ai
	p = aj
	an = am
	q = ak
u:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aT)
	j = 2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(d+j))) = uint16(aU)
	r = 4
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(d+r))) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(q+j))))
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(aW)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(p+j))))
	*(*uint16)(unsafe.Add(a, uint32(d+8))) = uint16(aX)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(o+j))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(aY)
	ao = d + 12
	N = an + j
	if b&-2 != N {
		d = ao
		o = o + r
		p = p + r
		an = N
		q = q + r
		goto u
	}
	if b&1 == 0 {
		goto s
	}
	s = ao
	ap = N
	goto r
l:
	c = av
	h = 0
	ax = aw
v:
	ay = h + au
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a2)
	i = 2
	az = h + at
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	*(*uint16)(unsafe.Add(a, uint32(c+i))) = uint16(a3)
	aA = 4
	aB = h + as
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	*(*uint16)(unsafe.Add(a, uint32(c+aA))) = uint16(a4)
	aC = h + ar
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(a5)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ay+i))))
	*(*uint16)(unsafe.Add(a, uint32(c+8))) = uint16(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(az+i))))
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(a7)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(aB+i))))
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(aC+i))))
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(a9)
	aD = c + 16
	S = ax + i
	if b&-2 != S {
		c = aD
		h = h + aA
		ax = S
		goto v
	}
	if b&1 == 0 {
		goto n
	}
	k = aD
	aE = S
	goto m
}
func Fn24281(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, a9, b, W, ba, bb, bc, bd, be, X, Y, bf, bg, bh, bi, bj int32
	var bk, bl, bm, Z, aa, bn, bo, bp, bq, br, bs, bt, bu, ab, ac, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, c, bE, h, i, ad, ae, j, x int32
	var bF, af, ag, y, f, k, bG, z, bH, A, ah, ai, bI, aj, ak, l int32
	var n, bJ, bK, al, am, an, o, bL, ao, bM, ap, aq, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, d, bV, p, q, ar, as, r, B, bW, at, au, C int32
	var g, s, bX, D, bY, E, av, aw, bZ, ax, ay, t, u, b0, b1, az int32
	var aA, aB, v, b2, aC, b3, aD, aE, b4, b5, b6, b7, b8, b9, aF, aG int32
	var aH, aI, aJ, F, aK, aL, G, ca, aM, aN, cb, cc, cd, aO, ce, cf int32
	var cg, ch, ci, cj, ck, H, aP, cl, aQ, cm, aR, cn, co, cp, cq, cr int32
	var cs, ct, cu, I, cv, cw, cx, cy, cz, J, cA, aS, aT, cB, cC, K int32
	var cD, cE, cF, cG, cH, L, cI, aU, aV, cJ, cK, aW, cL, aX, aY, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU int32
	var e, N, O, aZ, P, w, Q, R, a0, S, a1, a2, T, U, a3, a4 int64
	var a5, a6, a7, a8, cV int64
	var cW, cX float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ba, bi, bq, by, bA, bC, bN, bP, bT, b4, b6, cc, cf, ci, cp, cs
	_, _, _, _, _, _ = cB, cJ, cM, cP, cR, cT
	V = 0
	a9 = m.G0
	b = a9 - 608
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 0 < e {
		goto g
	}
	W = base.I32_wrap_i64(e)
h:
	switch W + 6 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	default:
	}
	c = b + 80
	if e < 0 {
		goto o
	}
	if e == 0 {
		goto p
	}
	N = e
	h = 512
	i = c
q:
	ad = 0
	ae = base.B2i32(h != ad)
	if h == ad {
		f = i
		k = ae
		goto c
	}
	if N == 0 {
		f = i
		k = ae
		goto c
	}
	O = N
	j = h - 1
	x = i
r:
	aZ = 10
	P = base.I64_div_s(O, aZ)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(O-P*aZ))+uint32(_consts[144]))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bF)
	af = 0
	ag = base.B2i32(j != af)
	y = x + 2
	if j == af {
		f = y
		k = ag
		goto c
	}
	if P != 0 {
		O = P
		j = j - 1
		x = y
		goto r
	}
	f = y
	k = ag
c:
	if k == 0 {
		A = f
		goto s
	}
	z = f
t:
	bH = 0
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bH)
	A = z
s:
	ah = 2
	ai = A - ah
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bI == 45 {
		goto u
	}
	aj = 0
v:
	ak = c + aj
	if uint32(ak) < uint32(ai) {
		goto w
	}
x:
	o = Fn26701(m, b+16, c, (A-c)>>1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ao = 0
	bM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if ap < ao {
		goto y
	}
	aq = ap >> 5
z:
	bN = Fn26753(m, l1, o, ao, aq)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn26714(m, o)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bR != 10 {
		goto A
	}
B:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	if a1 <= 0 {
		G = V
		goto f
	}
	cW = Fn27910(m, base.F64_convert_i64_u(a1))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cX = Fn27910(m, base.F64_convert_i32_s(b9))
	a = m.M
	aF = base.I32_trunc_sat_f64_s(base.F64_div(cW, cX))
	aG = aF + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = aG & 65535
	if aH == 0 {
		goto C
	}
	a2 = base.I64_extend_i32_u(aH)
	if aI&1 != 0 {
		goto D
	}
	T = 1
E:
	aJ = int32(uint32(aI) >> 1)
	if aJ != 0 {
		goto F
	}
	a7 = T
G:
	a8 = a7
H:
	cV = *(*int64)(unsafe.Add(a, uint32(l0)))
	if cV < a8 {
		goto I
	}
	aL = aG
J:
	G = base.I32_extend16_s(aL)
f:
	ca = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	aM = G - ca
	if aM <= 0 {
		goto b
	}
	aN = aM
K:
	cb = 62
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(cb)
	cc = Fn26695(m, l1, b+80, 0, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aO = aN - 1
	if aO != 0 {
		aN = aO
		goto K
	}
b:
	ce = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ce)
	cf = Fn26695(m, l1, b+80, 0, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ch)
	ci = Fn26695(m, l1, b+80, 0, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if H < 0 {
		goto L
	}
	aP = H >> 5
M:
	if aP == 0 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if H&2 != 0 {
		goto N
	}
	aQ = cl
O:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if cm != 32 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aR != 0 {
		goto P
	}
Q:
	co = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(co)
	cp = Fn26695(m, l1, b+80, 0, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
d:
	cr = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24309316
	cs = Fn26708(m, b+80, l0+16, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(cu)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if I != 0 {
		goto R
	}
S:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if K != 0 {
		goto T
	}
U:
	aW = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(b)+84)))
	if aX < aW {
		goto V
	}
	aY = aX >> 5
W:
	cM = Fn26753(m, l1, b+80, aW, aY)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+606)) = uint16(cO)
	cP = Fn26695(m, l1, b+606, 0, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn26714(m, b+16)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn26714(m, b+80)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	m.G0 = b + 608
	return
i:
	bC = Fn26695(m, l1, 23929210, 0, 3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23929210
	goto b
j:
	bA = Fn26695(m, l1, 23929218, 0, 3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23929218
	goto b
k:
	bs = 120
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bs)
	bt = Fn26695(m, l1, b+80, 0, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if ab != 0 {
		goto X
	}
	ac = 46
Y:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(ac)
	bv = Fn26695(m, bt, b+80, 0, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bx)
	by = Fn26695(m, bv, b+80, 0, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
l:
	bk = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bk)
	bl = Fn26695(m, l1, b+80, 0, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if Z != 0 {
		goto Z
	}
	aa = 46
aa:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(aa)
	bn = Fn26695(m, bl, b+80, 0, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 120
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bp)
	bq = Fn26695(m, bn, b+80, 0, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
m:
	bc = 120
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bc)
	bd = Fn26695(m, l1, b+80, 0, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if X != 0 {
		goto ab
	}
	Y = 46
ac:
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(Y)
	bf = Fn26695(m, bd, b+80, 0, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 120
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bh)
	bi = Fn26695(m, bf, b+80, 0, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
n:
	ba = Fn26695(m, l1, 23929204, 0, 2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23929204
	goto b
g:
	W = -7
	goto h
a:
	return
ab:
	Y = X
	goto ac
Z:
	aa = Z
	goto aa
X:
	ac = ab
	goto Y
p:
	bG = 48
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bG)
	z = b + 82
	goto t
o:
	bE = 45
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bE)
	N = 0 - e
	h = 511
	i = b + 82
	goto q
u:
	aj = ah
	goto v
w:
	l = ai
	n = ak
ad:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bK)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bJ)
	al = 2
	am = l - al
	an = n + al
	if uint32(an) < uint32(am) {
		l = am
		n = an
		goto ad
	}
	goto x
y:
	aq = bM
	goto z
A:
	bS = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bS)
	bT = Fn26695(m, l1, b+80, 0, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d = b + 80
	w = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	if w < 0 {
		goto ae
	}
	if w == 0 {
		goto af
	}
	Q = w
	p = 512
	q = d
ag:
	ar = 0
	as = base.B2i32(p != ar)
	if p == ar {
		g = q
		s = as
		goto e
	}
	if Q == 0 {
		g = q
		s = as
		goto e
	}
	R = Q
	r = p - 1
	B = q
ah:
	a0 = 10
	S = base.I64_div_s(R, a0)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(R-S*a0))+uint32(_consts[144]))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(bW)
	at = 0
	au = base.B2i32(r != at)
	C = B + 2
	if r == at {
		g = C
		s = au
		goto e
	}
	if S != 0 {
		R = S
		r = r - 1
		B = C
		goto ah
	}
	g = C
	s = au
e:
	if s == 0 {
		E = g
		goto ai
	}
	D = g
aj:
	bY = 0
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bY)
	E = D
ai:
	av = 2
	aw = E - av
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bZ == 45 {
		goto ak
	}
	ax = 0
al:
	ay = d + ax
	if uint32(ay) < uint32(aw) {
		goto am
	}
an:
	v = Fn26701(m, b+16, d, (E-d)>>1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aC = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if aD < aC {
		goto ao
	}
	aE = aD >> 5
ap:
	b4 = Fn26753(m, l1, v, aC, aE)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn26714(m, v)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b8 == 0 {
		G = V
		goto f
	}
	goto B
af:
	bX = 48
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bX)
	D = b + 82
	goto aj
ae:
	bV = 45
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bV)
	Q = 0 - w
	p = 511
	q = b + 82
	goto ag
ak:
	ax = av
	goto al
am:
	t = aw
	u = ay
aq:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(b1)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(b0)
	az = 2
	aA = t - az
	aB = u + az
	if uint32(aB) < uint32(aA) {
		t = aA
		u = aB
		goto aq
	}
	goto an
ao:
	aE = b3
	goto ap
C:
	a8 = 0
	goto H
D:
	T = a2
	goto E
F:
	F = aJ
	U = a2
	a3 = T
ar:
	a4 = U * U
	if F&1 != 0 {
		goto as
	}
	a5 = 1
at:
	a6 = a5 * a3
	aK = int32(uint32(F)>>1) & 32767
	if aK != 0 {
		F = aK
		U = a4
		a3 = a6
		goto ar
	}
	a7 = a6
	goto G
as:
	a5 = a4
	goto at
I:
	aL = aF
	goto J
L:
	aP = ck
	goto M
N:
	aQ = l0 + 22
	goto O
P:
	cn = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if cn == 0 {
		goto d
	}
	goto Q
R:
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	m.T0[cw].(func(*base.Module, int32, int32))(m, I, b+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	J = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if aS < J {
		goto au
	}
	aT = aS >> 5
av:
	cB = Fn26751(m, b+80, cz, J, b+16, J, aT)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto S
au:
	aT = cA
	goto av
T:
	cD = *(*int32)(unsafe.Add(a, uint32(K)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+20))
	m.T0[cE].(func(*base.Module, int32, int32))(m, K, b+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	L = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if aU < L {
		goto aw
	}
	aV = aU >> 5
ax:
	cJ = Fn26751(m, b+80, cH, L, b+16, L, aV)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto U
aw:
	aV = cI
	goto ax
V:
	aY = cL
	goto W
}
func Fn24549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, ao, ap, aq, l, ar, as, at, au, f, av, aw, C, j, ax int32
	var n, ay, D, E, az, aA, q, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, r, F, aL, aM, s, aN, G, aO, H, aP, aQ, I, aR, J, K int32
	var aS, aT, aU, L, N, aV, aW, aX, aY, i, t, O, aZ, u, v, a0 int32
	var w, h, P, k, c, a1, Q, a2, a3, a4, o, a5, R, a6, a7, a8 int32
	var g, S, a9, ba, bb, bc, T, bd, be, bf, U, bg, bh, bi, bj, V int32
	var bk, bl, bm, W, x, bn, bo, X, bp, bq, br, Y, bs, bt, bu, bv int32
	var bw, bx, Z, aa, d, by, y, bz, bA, bB, bC, e, bD, z, bE, bF int32
	var bG, bH, bI, ab, ac, bJ, ad, ae, bK, af, ag, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, A, bT, bU, bV, bW, bX, ah, bY, bZ, b0, b1, b2, ai int32
	var b3, b4, b5, aj, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ak, ci int64
	var p, al, am, B float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ax, aS, bi, bn, bu, bM, bP, bT, bW, bY, b8, ca, cc, ce
	an = m.G0
	b = an - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+224)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 24309316
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+104))
	l = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, b+284)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 0 < as {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	f = m.T0[au].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = m.G0
	C = 16
	j = aw - C
	m.G0 = j
	ax = Fn27771(m, j)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, uint32(j)))
	ch = *(*int64)(unsafe.Add(a, uint32(j)+8))
	m.G0 = j + C
	ak = 1000
	ci = base.I64_div_s(ch, ak)
	p = base.F64_convert_i64_s(cg*ak + ci)
	n = b + 284
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if ay <= 0 {
		goto m
	}
d:
	aD = Fn22890(m, l1, 20, b+284)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn22890(m, f, 20, b+284)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.T0[aI].(func(*base.Module, int32))(m, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 0 < aK {
		goto c
	}
	r = aD - aF
	if r < -2 {
		goto c
	}
	F = r + 2
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if aL <= F {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	s = aM + F*12
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if aN != r {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if G == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	H = b + 220
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if aP&1 != 0 {
		goto n
	}
o:
	I = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	J = int32(*(*int16)(unsafe.Add(a, uint32(b)+224)))
	if J < I {
		goto p
	}
	K = J >> 5
q:
	aS = Fn26711(m, b+220, I, K, G, 0, aO)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
c:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+228))
	L = int32(*(*int16)(unsafe.Add(a, uint32(b)+224)))
	if L < 0 {
		goto r
	}
	N = L >> 5
s:
	if N <= 0 {
		goto t
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if uint32(aV) < 32 {
		goto u
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if uint32(aW) < 32 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if aX == 0 {
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if aY != 0 {
		goto f
	}
	g = l
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+100))
	m.T0[ba].(func(*base.Module, int32, int32, int32))(m, S, g, b+284)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if uint32(bc) <= 31 {
		goto v
	}
	V = l0 + 96
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if 32 <= uint32(bk) {
		goto w
	}
x:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+228))
	W = int32(*(*int16)(unsafe.Add(a, uint32(b)+224)))
	if W < 0 {
		goto y
	}
	x = W >> 5
z:
	if 0 < x {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	m.T0[bq].(func(*base.Module, int32, int32))(m, X, V)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+32))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, Y, l1, l2, l3)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
g:
	ce = Fn26714(m, b+220)
	a = m.M
	cf = m.ExcPending
	if cf == 0 {
		m.G0 = b + 288
		return l2
	}
a:
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto d
m:
	al = float64(1.838821689216e+17)
	if base.F64_gt(p, al) != 0 {
		goto C
	}
	am = float64(-1.84303902528e+17)
	if base.F64_lt(p, am) != 0 {
		goto D
	}
	az = Fn25785(m, p)
	a = m.M
	if az != 0 {
		goto B
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	B = p
	q = aA
j:
	*(*float64)(unsafe.Add(a, uint32(f)+128)) = B
	aB = q&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(f)+140)) = uint8(aB)
	base.MemoryFill(m, f+4, int32(0), int32(120))
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(aC)
	goto d
C:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	if D&16 != 0 {
		B = al
		q = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto d
D:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+140)))
	if E&16 != 0 {
		B = am
		q = E
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto d
n:
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(aQ)
	goto o
p:
	K = aR
	goto q
r:
	N = aU
	goto s
t:
	g = l
	goto b
u:
	g = l
	goto b
f:
	i = 256
	t = b + 220
	O = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if u < O {
		goto E
	}
	v = u >> 5
F:
	if uint32(v) <= uint32(O) {
		k = 65535
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u&2 != 0 {
		goto G
	}
	w = a0
H:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(w+0))))
	if h&63488 != 55296 {
		k = h
		goto e
	}
	if h&1024 == 0 {
		goto I
	}
	k = h
e:
	c = k
J:
	if uint32(c) <= 55295 {
		goto K
	}
	if uint32(c) <= 65535 {
		goto L
	}
	if 1114111 < uint32(c) {
		o = 4756
		goto h
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[145]))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+a3<<1)+uint32(_consts[146]))))
	o = c&31 + a4<<2
h:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[146]))))
	if base.B2i32(a5&31 == 2) == 0 {
		g = i
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if R == 0 {
		g = i
		goto b
	}
	switch l - 258 {
	case 0:
		goto i
	case 1:
		goto M
	case 2:
		goto N
	default:
		g = i
		goto b
	}
E:
	v = aZ
	goto F
G:
	w = b + 226
	goto H
I:
	if 1 == v {
		k = h
		goto e
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	if P&64512 != 56320 {
		k = h
		goto e
	}
	c = h<<10 + P - 56613888
	goto J
K:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[146]))))
	o = c&31 + a1<<2
	goto h
L:
	if uint32(c) < 56320 {
		goto O
	}
	Q = 0
P:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+Q)+uint32(_consts[146]))))
	o = c&31 + a2<<2
	goto h
O:
	Q = 640
	goto P
i:
	Fn26775(m, b+220, R, l0+232, 768)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	g = i
	goto b
N:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if a7 == 0 {
		g = i
		goto b
	}
	goto i
M:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if a6 != 0 {
		goto i
	}
	g = i
	goto b
v:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(T)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	m.T0[be].(func(*base.Module, int32, int32))(m, T, l0+160)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, l1, l2, l3)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto g
Q:
	bw = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 24309316
	bx = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(b)+224)))
	if Z < 0 {
		goto R
	}
	aa = Z >> 5
S:
	if 0 < aa {
		goto T
	}
	ah = V
U:
	bY = Fn26708(m, b+156, ah, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(b0)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 24309316
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	Fn26024(m, b1, l0+160, b+156, b+92, b+284)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+128))
	m.T0[b4].(func(*base.Module, int32, int32))(m, ai, b+92)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+32))
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32, int32) int32)(m, aj, l1, l2, l3)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn26714(m, b+92)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn26714(m, b+156)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto g
w:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bl != 0 {
		goto Q
	}
	goto x
y:
	x = bm
	goto z
A:
	bn = Fn26753(m, l2, b+220, 0, x)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto g
R:
	aa = bx
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 23935912
	d = b + 92
	by = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	y = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if y == 0 {
		goto V
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if bA != 0 {
		goto W
	}
	bC = 40
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23935916
	e = b + 24
	bD = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	z = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if z == 0 {
		goto X
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(z+4))))
	if bF != 0 {
		goto Y
	}
	bH = 72
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3
l:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(b)+224)))
	if ab < 0 {
		goto Z
	}
	ac = ab >> 5
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if ad < 0 {
		goto ab
	}
	ae = ad >> 5
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if af < 0 {
		goto ad
	}
	ag = af >> 5
ae:
	Fn26745(m, b+220, ac, d, ae, e, ag)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26714(m, e)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = Fn26714(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	bS = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(bS)
	A = 0
	bT = Fn26711(m, b+220, A, A, b+92, A, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(bV)
	bW = Fn26695(m, b+220, b+92, 0, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ah = b + 220
	goto U
V:
	bz = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bz)
	goto k
W:
	bB = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bB)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto k
X:
	bE = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bE)
	goto l
Y:
	bG = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bG)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto l
Z:
	ac = bI
	goto aa
ab:
	ae = bJ
	goto ac
ad:
	ag = bK
	goto ae
}
func Fn25149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, aZ, h, a0, G, a1, l, af, n, z, o, H, f, T, ag, a2 int32
	var ah, ai, a3, aj, I, a4, ak, al, am, an, U, V, ao, a5, ap, b int32
	var W, d, a6, a7, aq, p, a8, a9, ba, bb, bc, bd, be, J, A, bf int32
	var X, bg, q, bh, bi, ar, r, bj, bk, s, bl, bm, bn, bo, bp, bq int32
	var K, br, i, as, at, bs, bt, bu, bv, au, av, aw, ax, ay, bw, B int32
	var Y, j, Z, bx, by, az, aA, C, L, t, D, u, N, g, aB, bz int32
	var aC, aD, bA, aE, O, bB, aF, aG, aH, aI, aa, ab, aJ, bC, aK, c int32
	var e, bD, bE, aL, v, bF, bG, bH, bI, bJ, bK, bL, P, E, bM, ac int32
	var bN, w, bO, bP, aM, x, bQ, bR, y, bS, bT, bU, bV, bW, bX, Q int32
	var bY, k, aN, aO, bZ, b0, b1, b2, aP, aQ, aR, aS, aT, b3, F, ad int32
	var b4, b5, aU, aV, b6, b7, aW, b8, b9, R, ca, ae, aX, cb, cc, aY int32
	_, _, _ = bx, b4, cb
	S = 0
	aZ = m.G0
	h = aZ + -64
	m.G0 = h
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a0 <= S {
		goto s
	}
	aY = S
t:
	m.G0 = h - -64
	return aY
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	a1 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24309316
	l = G
	af = S
u:
	n = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	o = int32(*(*int8)(unsafe.Add(a, uint32(z+l))))
	H = o & 255
	if 0 <= o {
		goto v
	}
	f = 65533
	T = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if n == T {
		b = f
		goto a
	}
	if 4294967264 <= uint32(o) {
		goto w
	}
	if uint32(o) < 4294967234 {
		b = f
		goto a
	}
	V = n
	ao = H & 31
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(V+z))))
	ap = (a5 ^ -128) & 255
	if 63 < uint32(ap) {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = V + 1
	b = ao<<6 | ap
a:
	W = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(b) < uint32(a6) {
		j = W
		goto h
	}
	if uint32(b) <= 65535 {
		goto y
	}
z:
	if b&-1024 != 55296 {
		goto A
	}
	X = 1
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(X) < uint32(bg) {
		i = X
		goto e
	}
	q = X
B:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if uint32(bh) <= uint32(q) {
		B = 0
		goto c
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(bi) <= uint32(q) {
		i = q
		goto e
	}
	ar = q & 6
	if 3 <= uint32(ar) {
		goto C
	}
	Y = int32(uint32(ar) >> 1)
n:
	j = Y
h:
	Z = int32(uint32(j) >> 8)
	if base.B2i32(Z == 0)&base.B2i32(l != G) != 0 {
		ae = l
		goto o
	}
	bx = Fn26725(m, h, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto f
	}
	if Z == 0 {
		goto D
	}
	if uint32(Z) < uint32(af&255) {
		goto p
	}
	switch j - 33154 {
	case 0, 2:
		goto p
	default:
	}
D:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if j&255 == 0 {
		ae = R
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if R != ca {
		l = R
		af = j
		goto u
	}
	ae = R
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ae
E:
	aX = 1
F:
	cb = Fn26714(m, h)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto f
	}
	aY = aX
	goto t
v:
	b = H
	goto a
w:
	if uint32(o) <= 4294967279 {
		goto G
	}
	if 4294967284 < uint32(o) {
		b = f
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n+z))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ai)>>4))+uint32(_consts[147]))))
	aj = H - 240
	if int32(uint32(a3)>>(uint(aj)%32))&1 == 0 {
		b = f
		goto a
	}
	I = l + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = I
	if I == T {
		b = f
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(I+z))))
	ak = a4 ^ -128
	if 63 < uint32(ak&255) {
		b = f
		goto a
	}
	al = ak
	am = ai&63 | aj<<6
	an = I
H:
	U = an + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = U
	if U == T {
		b = f
		goto a
	}
	V = U
	ao = al&255 | am<<6
	goto x
G:
	ag = H & 15
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[148]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+z))))
	if int32(uint32(a2)>>(uint(int32(uint32(ah)>>5))%32))&1 == 0 {
		b = f
		goto a
	}
	al = ah & 63
	am = ag
	an = n
	goto H
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(b)>>8)))))
	if aq == 0 {
		j = W
		goto h
	}
	if int32(1)<<(uint(int32(uint32(b)>>5)&7)%32)&aq == 0 {
		j = W
		goto h
	}
	goto z
c:
	Y = B
	goto n
e:
	as = 0
	at = i & 65535
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if uint32(at) <= uint32(bs) {
		B = as
		goto c
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if at == bt|1 {
		B = as
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(i&65535) < uint32(au) {
		goto I
	}
	av = bv + (i - au)
J:
	aw = bu + av&65534
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ay = int32(uint32(ax) >> 8)
	if ax&128 == 0 {
		B = ay
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aw-1))))
	B = bw<<8 | ay
	goto c
A:
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(b) <= 65535 {
		goto K
	}
	if uint32(b) <= 1114111 {
		goto L
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)+12))
	J = be - 1
i:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(a8+J<<1))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(A) < uint32(bf) {
		i = A
		goto e
	}
	if uint32(A) < 64512 {
		q = A
		goto B
	}
	Y = int32(uint32(A)>>1) & 255 * 257
	goto n
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9+int32(uint32(b)>>5)&134217726))))
	J = ba + b&63
	goto i
L:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if !(bb <= b) {
		bd = Fn26383(m, p, b)
		a = m.M
		J = bd
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	J = bc - 2
	goto i
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	s = b + int32(uint32(q)>>3) - bk
	if uint32(s) <= 65535 {
		goto M
	}
	if uint32(s) <= 1114111 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = bq - 1
j:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bj+K<<1))))
	i = br
	goto e
M:
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl+int32(uint32(s)>>5)&134217726))))
	K = bm + s&63
	goto j
N:
	bn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if !(bn <= s) {
		bp = Fn26383(m, r, s)
		a = m.M
		K = bp
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = bo - 2
	goto j
I:
	av = i
	goto J
f:
	return 0
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if az == aA {
		goto q
	}
	C = az
	L = aA
O:
	t = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = t
	D = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	u = int32(*(*int8)(unsafe.Add(a, uint32(D+C))))
	N = u & 255
	if 0 <= u {
		goto P
	}
	g = 65533
	if t == L {
		c = g
		goto b
	}
	if 4294967264 <= uint32(u) {
		goto Q
	}
	if uint32(u) < 4294967234 {
		c = g
		goto b
	}
	ab = t
	aJ = N & 31
R:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ab+D))))
	aK = (bC ^ -128) & 255
	if 63 < uint32(aK) {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = ab + 1
	c = aJ<<6 | aK
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if uint32(c) < uint32(bD) {
		goto k
	}
	if uint32(c) <= 65535 {
		goto S
	}
T:
	if c&-1024 != 55296 {
		goto U
	}
	ac = 1
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(ac) < uint32(bN) {
		k = ac
		goto g
	}
	w = ac
V:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	if uint32(bO) <= uint32(w) {
		F = 0
		goto d
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(bP) <= uint32(w) {
		k = w
		goto g
	}
	aM = w & 6
	if 3 <= uint32(aM) {
		goto W
	}
	ad = int32(uint32(aM) >> 1)
r:
	if 255 < uint32(ad) {
		goto X
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = C
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	Fn25752(m, b6, h, l0+404, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto f
	}
	aW = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aW < b8 {
		aX = aW
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 3
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = b9
	goto E
P:
	c = N
	goto b
Q:
	if uint32(u) <= 4294967279 {
		goto Y
	}
	if 4294967284 < uint32(u) {
		c = g
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t+D))))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aD)>>4))+uint32(_consts[147]))))
	aE = N - 240
	if int32(uint32(bA)>>(uint(aE)%32))&1 == 0 {
		c = g
		goto b
	}
	O = C + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = O
	if O == L {
		c = g
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O+D))))
	aF = bB ^ -128
	if 63 < uint32(aF&255) {
		c = g
		goto b
	}
	aG = aD&63 | aE<<6
	aH = O
	aI = aF
Z:
	aa = aH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aa
	if aa == L {
		c = g
		goto b
	}
	ab = aa
	aJ = aI&255 | aG<<6
	goto R
Y:
	aB = N & 15
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[148]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t+D))))
	if int32(uint32(bz)>>(uint(int32(uint32(aC)>>5))%32))&1 == 0 {
		c = g
		goto b
	}
	aG = aB
	aH = t
	aI = aC & 63
	goto Z
X:
	b4 = Fn26725(m, h, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if aU != aV {
		C = aU
		L = aV
		goto O
	}
	goto q
S:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bE+int32(uint32(c)>>8)))))
	if aL == 0 {
		goto k
	}
	if int32(1)<<(uint(int32(uint32(c)>>5)&7)%32)&aL == 0 {
		goto k
	}
	goto T
d:
	ad = F
	goto r
g:
	aN = 0
	aO = k & 65535
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if uint32(aO) <= uint32(bZ) {
		F = aN
		goto d
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if aO == b0|1 {
		F = aN
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(k&65535) < uint32(aP) {
		goto aa
	}
	aQ = b2 + (k - aP)
ab:
	aR = b1 + aQ&65534
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	aT = int32(uint32(aS) >> 8)
	if aS&128 == 0 {
		F = aT
		goto d
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aR-1))))
	F = b3<<8 | aT
	goto d
U:
	v = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(c) <= 65535 {
		goto ac
	}
	if uint32(c) <= 1114111 {
		goto ad
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = bL - 1
l:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(bF+P<<1))))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(E) < uint32(bM) {
		k = E
		goto g
	}
	if uint32(E) < 64512 {
		w = E
		goto V
	}
	ad = int32(uint32(E)>>1) & 255 * 257
	goto r
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bG+int32(uint32(c)>>5)&134217726))))
	P = bH + c&63
	goto l
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(bI <= c) {
		bK = Fn26383(m, v, c)
		a = m.M
		P = bK
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = bJ - 2
	goto l
W:
	x = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	y = c + int32(uint32(w)>>3) - bR
	if uint32(y) <= 65535 {
		goto ae
	}
	if uint32(y) <= 1114111 {
		goto af
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = bX - 1
m:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+Q<<1))))
	k = bY
	goto g
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS+int32(uint32(y)>>5)&134217726))))
	Q = bT + y&63
	goto m
af:
	bU = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if !(bU <= y) {
		bW = Fn26383(m, x, y)
		a = m.M
		Q = bW
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = bV - 2
	goto m
aa:
	aQ = k
	goto ab
}
func Fn25388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, aS, b, aT, U, aU, V, W, aV, aW, aX, X, aY, aZ, a0, a1 int32
	var a2, Y, a3, Z, aa, ab, G, a4, o, l, a5, j, a6, H, a7, p int32
	var a8, a9, q, n, ac, ba, ad, r, bb, I, bc, bd, ae, be, bf, af int32
	var ag, ah, J, ai, bg, s, bh, K, t, L, aj, u, bi, ak, bj, al int32
	var bk, v, am, an, ao, N, bl, d, bm, bn, bo, bp, bq, br, ap, aq int32
	var bs, w, bt, bu, bv, bw, ar, bx, by, as, at, bz, c, au, e, bA int32
	var x, bB, av, bC, O, bD, bE, bF, bG, bH, bI, bJ, bK, aw, y, ax int32
	var bL, ay, az, P, Q, bM, bN, bO, aA, g, bP, bQ, aB, R, aC, bR int32
	var k, z, bS, aD, aE, aF, aG, A, B, aH, C, bT, aI, D, bU, aJ int32
	var S, aK, bV, bW, E, aL, aM, aN, aO, bX, bY, T, bZ, aP, aQ, f int32
	var F, b0, b1, b2, b3, b4, b5, b6, aR, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, h int32
	_, _, _, _, _, _, _, _, _ = a8, bj, bn, bp, bt, bv, bE, bG, bZ
	i = 0
	aS = m.G0
	b = aS - 432
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < aT {
		h = i
		goto b
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if U&1 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	h = i
b:
	m.G0 = b + 432
	return h
p:
	aV = *(*int32)(unsafe.Add(a, _consts[149]))
	if aV == 2 {
		goto f
	}
	aW = Fn26563(m, 25708044)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto f
	}
	X = Fn26433(m, 16975, 16976, 0, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = X
	if X == 0 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aZ <= 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[150])) = 0
r:
	Fn24990(m, 19, 17420)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[151])) = a1
	Fn26564(m, 25708044)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a3 {
		h = i
		goto b
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 160
	aa = b + 156
	ab = 129
	G = b + 428
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if o < Z {
		goto u
	}
	l = o >> 5
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a5 <= 0 {
		goto w
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	q = b + 160
	n = -1
x:
	if n < 0 {
		goto y
	}
	if n == 0 {
		goto z
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	ad = n - 1
	r = ba
A:
	if uint32(r) <= 127 {
		goto B
	}
C:
	I = 0
h:
	if I == 0 {
		goto D
	}
	Fn26561(m, 25708052)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[150]))
	ae = Fn26443(m, bd, b+160)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn27846(m, bf)
	a = m.M
	if ae != 0 {
		h = ae
		goto b
	}
	af = 0
	ag = 2147483647
	ah = 16
	J = b + ah
	ai = 129
	bg = m.G0
	s = bg - ah
	m.G0 = s
	if J == 0 {
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if K < 0 {
		goto F
	}
	t = K >> 5
G:
	if af < t {
		goto H
	}
	L = t
I:
	aj = t - L
	if ag < aj {
		goto J
	}
	u = aj
K:
	if u <= ai {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	bj = Fn26974(m, J, ai, u, s+12)
	a = m.M
E:
	m.G0 = s + 16
	al = b + 16 | 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bk != 0 {
		goto N
	}
O:
	N = Fn26872(m, 0, 23949968, b+428)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	d = Fn26859(m, N, 23949980, 0, b+428)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn26859(m, d, 23949988, d, b+428)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn26859(m, d, b+16, d, b+428)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if br <= 0 {
		goto P
	}
	w = i
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	bt = Fn26859(m, N, 23949997, d, b+428)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn26859(m, d, 23949988, d, b+428)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = Fn26861(m, d, b+16, 0, b+428)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+428))
	as = 0
	if ar != 0 {
		goto R
	}
	at = as
S:
	if at != 0 {
		f = ar
		F = w
		goto c
	}
	bz = m.G0
	c = bz - 16
	m.G0 = c
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	e = Fn26872(m, au, 9182195, c+12)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = Fn26859(m, e, 8547178, 0, c+12)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	av = Fn24780(m, x, l0, c+12)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	O = Fn26849(m, x, av, 0, c+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn26859(m, e, 8545338, e, c+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn26846(m, e, av, e, c+12)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < bI {
		g = O
		goto i
	}
	if e == 0 {
		goto T
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bJ)>>28))+uint32(_consts[153]))))
	aw = bK
U:
	if aw != 7 {
		g = O
		goto i
	}
	y = c + 12
	ax = -1
	if y == 0 {
		P = ax
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < bL {
		P = ax
		goto j
	}
	if e == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if ay&-268435456 != 1879048192 {
		goto W
	}
	az = 4
	P = ay << (uint(az) % 32) >> (uint(az) % 32)
j:
	Q = P
k:
	bM = Fn26849(m, x, Q, 0, c+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < bO {
		goto X
	}
	aA = bM
Y:
	g = aA
i:
	Fn26834(m, x)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn26834(m, e)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.G0 = c + 16
	if g == 0 {
		goto Z
	}
	aB = b + 16
	R = 0
aa:
	aC = R + 2
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(g+R))))
	if bR != 0 {
		R = aC
		goto aa
	}
	k = (aC - 2) >> 1
	if k <= 0 {
		goto l
	}
	if k&1 != 0 {
		goto ab
	}
	aE = g
	aF = aB
	aG = k
ac:
	if k == 1 {
		goto l
	}
	A = aE
	B = aF
	aH = aG + 2
ad:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if uint32(C) <= 127 {
		goto ae
	}
af:
	aI = 0
ag:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aI)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if uint32(D) <= 127 {
		goto ah
	}
ai:
	aJ = 0
aj:
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(aJ)
	S = 2
	aK = aH - S
	if S < aK {
		A = A + 4
		B = B + S
		aH = aK
		goto ad
	}
l:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(k+(b+16)))) = uint8(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bW != 0 {
		goto ak
	}
al:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aO
	bX = Fn26861(m, d, b+16, aO, b+428)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bZ = base.B2i32(0 < T)
	if 0 < T {
		goto am
	}
	aP = bX
an:
	if 0 < T {
		goto ao
	}
	aQ = w
ap:
	f = aP
	F = aQ
c:
	Fn26834(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn26834(m, N)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b2 {
		h = f
		goto b
	}
	Fn26561(m, 25708052)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[150]))
	b5 = Fn26443(m, b4, b+160)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto m
	}
	aR = Fn24781(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aR == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn26445(m, b8, aR, f, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
m:
	if F == 0 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ca {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, _consts[150]))
	cc = Fn26443(m, cb, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn26445(m, ce, f, f, l1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
d:
	cg = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn27846(m, cg)
	a = m.M
	h = f
	goto b
n:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = base.I32_extend16_s(U)
	if V < 0 {
		goto aq
	}
	W = V >> 5
ar:
	if W < 129 {
		goto p
	}
	goto o
aq:
	W = aU
	goto ar
f:
	Y = *(*int32)(unsafe.Add(a, _consts[151]))
	if Y <= 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	h = i
	goto b
a:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto s
u:
	l = a4
	goto v
w:
	if o&1 != 0 {
		goto as
	}
	j = *(*int32)(unsafe.Add(a, uint32(aa)))
	if j != 0 {
		goto at
	}
as:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto g
at:
	if l <= 0 {
		p = j
		goto e
	}
	if ab < l {
		p = j
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&2 != 0 {
		goto au
	}
	H = a6
av:
	if H == j {
		p = j
		goto e
	}
	Fn26969(m, j, H, l)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = a7
e:
	a8 = Fn26973(m, p, ab, l, G)
	a = m.M
	goto g
au:
	H = l0 + 6
	goto av
y:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if ac != 0 {
		ad = n
		r = ac
		goto A
	}
	I = 1
	goto h
z:
	I = 1
	goto h
B:
	bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>3)&8188)+uint32(_consts[43])))
	if int32(uint32(bb)>>(uint(r)%32))&1 != 0 {
		q = q + 2
		n = ad
		goto x
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	h = i
	goto b
F:
	t = bh
	goto G
H:
	L = af
	goto I
J:
	u = ag
	goto K
L:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K&2 != 0 {
		goto aw
	}
	ak = bi
ax:
	Fn26466(m, L<<1+ak, J, u)
	a = m.M
	goto M
aw:
	ak = l0 + 6
	goto ax
N:
	v = al
ay:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if am == 47 {
		goto az
	}
	ao = am
aA:
	if ao != 0 {
		v = v + 1
		goto ay
	}
	goto O
az:
	an = 58
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(an)
	ao = an
	goto aA
P:
	ap = 1
	aq = Fn24781(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aq != 0 {
		f = aq
		F = ap
		goto c
	}
	w = ap
	goto Q
R:
	at = base.B2i32(by <= as)
	goto S
T:
	aw = -1
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	Q = -1
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(y))) = 17
	Q = -1
	goto k
X:
	aA = O
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	f = 0
	F = w
	goto c
ab:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(z) <= 127 {
		goto aB
	}
aC:
	aD = 0
aD:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aD)
	aE = g + 2
	aF = b + 17
	aG = k - 1
	goto ac
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[43])))
	if int32(uint32(bS)>>(uint(z)%32))&1 != 0 {
		aD = z
		goto aD
	}
	goto aC
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>3)&8188)+uint32(_consts[43])))
	if int32(uint32(bT)>>(uint(C)%32))&1 != 0 {
		aI = C
		goto ag
	}
	goto af
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8188)+uint32(_consts[43])))
	if int32(uint32(bU)>>(uint(D)%32))&1 != 0 {
		aJ = D
		goto aj
	}
	goto ai
ak:
	E = al
aE:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aL == 47 {
		goto aF
	}
	aN = aL
aG:
	if aN != 0 {
		E = E + 1
		goto aE
	}
	goto al
aF:
	aM = 58
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aM)
	aN = aM
	goto aG
am:
	aP = g
	goto an
ao:
	aQ = 1
	goto ap
}
func Fn25810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c, j, ak, e, al, f, am, g, an, r, w, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, O, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, h, x, P, a2, Q, a3, a4, a5, a6, a7, a8 int32
	var y, a9, ba, R, i, bb, k, S, bc, bd, be, T, l, s, bf, bg int32
	var bh, bi, bj, o, t, U, bk, bl, z, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, d, by, bz, p, bA, bB, bC, bD, bE, b, V int32
	var bF, bG, bH, W, bI, bJ, X, bK, bL, bM, Y, u, bN, Z, bO, aa int32
	var A, bP, bQ, bR, bS, B, C, bT, bU, bV, bW, D, ab, n, q, bX int32
	var bY, ac, ad, ae, bZ, E, b0, b1, b2, b3, b4, b5, v, b6, af, b7 int32
	var ag, F, b8, b9, ca, cb, G, H, cc, cd, ce, cf, I, ah, cg, ch int32
	var ci, cj, ck, cl int32
	var J, K, L, N, cm, cn, co, cp, cq, ai int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = av, ax, aC, aE, aJ, aL, aU, a4, bn, bq, bt, bv, bB, bD, b1, b4
	_, _, _ = cg, ci, ck
	aj = m.G0
	c = aj - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24040608
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24038436
	j = l0 + 4
	J = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = J
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(j))) = 24309032
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24039112
	e = l0 + 156
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = K
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 208
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309032
	f = l0 + 308
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 360
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309032
	g = l0 + 460
	N = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 512
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(g))) = 24309032
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = r
	*(*uint8)(unsafe.Add(a, uint32(l0)+624)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = r
	w = l0 + 632
	Fn26436(m, w, 15835, 15836, r, c+104)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ap <= 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+620)) = 0
	aq = Fn25529(m, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 15
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 24039140
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 24309316
	cm = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cm
	Fn26754(m, c+104, c+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn26676(m, e, c+104, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn26714(m, c+104)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26642(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 24039172
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 24309316
	cn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cn
	Fn26754(m, c+104, c+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn26676(m, f, c+104, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn26714(m, c+104)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn26642(m, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 24039242
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 24309316
	co = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = co
	Fn26754(m, c+104, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn26676(m, g, c+104, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn26714(m, c+104)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn26642(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l2 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 57
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 24039308
	aR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 24309316
	cp = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cp
	Fn26754(m, c+40, c+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	O = Fn26674(m, c+104, c+40, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn26714(m, c+40)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+624)) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aX <= 0 {
		goto n
	}
o:
	ck = Fn26607(m, O)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
c:
	m.G0 = c + 256
	return l0
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 15819
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aN {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	m.T0[aP].(func(*base.Module, int32, int32))(m, l0, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
n:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	m.T0[aZ].(func(*base.Module, int32, int32))(m, l0, O)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = m.G0
	h = a1 - 96
	m.G0 = h
	x = 0
	P = Fn25594(m, h+8, 9004046, x, x, x)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Q = Fn25929(m, h+84, 8581710, P, l3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn25590(m, P)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a6 <= 0 {
		goto p
	}
q:
	bv = Fn25930(m, Q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.G0 = h + 96
	bx = m.G0
	d = bx - 272
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 12
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 24039424
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+60)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 24309316
	cq = *(*int64)(unsafe.Add(a, uint32(d)+120))
	*(*int64)(unsafe.Add(a, uint32(d))) = cq
	Fn26754(m, d+56, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	p = Fn26674(m, d+120, d+56, l3)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn26714(m, d+56)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn26642(m, p)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	b = d + 8
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328680
	if p == V {
		goto r
	}
	bF = Fn26614(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF - 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = Fn26594(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bH
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bI < W {
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = 0
	bK = Fn26616(m, bJ, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bM = Fn26615(m, bL, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bM
d:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u <= bN {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z < bO {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bT <= C {
		ab = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+44))
	bW = Fn27076(m, bV, C)
	a = m.M
	D = bW
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	ab = 1
u:
	if ab != 0 {
		goto f
	}
v:
	cg = Fn26917(m, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn26607(m, p)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.G0 = d + 272
	goto o
p:
	Fn25932(m, h+72, Q, 8527068, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a8 {
		goto g
	}
w:
	y = *(*int32)(unsafe.Add(a, uint32(h+72)+4))
	if y == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+104))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+108))
	R = base.B2i32(a9 < ba-1)
y:
	if R == 0 {
		goto g
	}
	i = h + 8
	bb = m.G0
	k = bb - 16
	m.G0 = k
	S = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S
	bc = *(*int32)(unsafe.Add(a, uint32(h+72)+4))
	bd = Fn26844(m, bc, k+12, S, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bd
	T = 8
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24309316
	s = *(*int32)(unsafe.Add(a, uint32(k+T)))
	if s == 0 {
		goto z
	}
	if l < -1 {
		goto b
	}
	if 0&base.B2i32(l == -1) != 0 {
		goto b
	}
	if l == -1 {
		goto A
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(s+l<<1))))
	if bg != 0 {
		goto b
	}
	o = l
	t = 8
h:
	if o <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	U = t | -32
C:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o + 1
i:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bk
	m.G0 = k + 16
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	z = Fn25472(m, 64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if z != 0 {
		goto D
	}
E:
	Fn26449(m, bl, z, 1, l3)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn26714(m, h+8)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bs <= 0 {
		goto w
	}
g:
	bt = Fn25930(m, h+72)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto q
x:
	R = 0
	goto y
z:
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bf)
	goto i
A:
	if l != -1 {
		o = l
		t = 8
		goto h
	}
	bi = Fn26959(m, s)
	a = m.M
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	o = bi
	t = bj
	goto h
b:
	bh = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bh)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto i
B:
	U = t&31 | o<<5
	goto C
D:
	bn = Fn26707(m, z, h+8)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto E
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ai = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ai
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 1
	D = 0
	goto e
t:
	aa = 1
	A = Z + aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	bP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bQ = Fn26616(m, bP, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bS = Fn26615(m, bR, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + aa
	D = 0
	goto e
f:
	n = d + 56
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24309316
	if uint32(q) <= 65535 {
		goto F
	}
	if 1114111 < uint32(q) {
		goto G
	}
	bY = int32(uint32(q)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bY)
	ac = q&1023 | -9216
	ad = 8
	ae = 66
H:
	*(*uint16)(unsafe.Add(a, uint32(n+ad))) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ae)
G:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	E = Fn25472(m, 64)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if E != 0 {
		goto I
	}
J:
	Fn26449(m, bZ, E, 1, l3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn26714(m, n)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v <= b6 {
		goto K
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if af < b7 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cc <= H {
		ah = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	cf = Fn27076(m, ce, H)
	a = m.M
	I = cf
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	ah = 1
M:
	if ah != 0 {
		goto f
	}
	goto v
F:
	ac = q
	ad = 6
	ae = 34
	goto H
I:
	b1 = Fn26707(m, E, n)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 1
	I = 0
	goto j
L:
	ag = 1
	F = af + ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b9 = Fn26616(m, b8, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cb = Fn26615(m, ca, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + ag
	I = 0
	goto j
}
func Fn26767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cL, c, x, cM, a3, d, cN, cO, cP, cQ, cR, a4, a5, cS, cT, ag int32
	var a6, cU, cV, a7, ah, ai, cW, cX, a8, a9, cY, cZ, c0, c1, c2, J int32
	var c3, ba, bb, c4, c5, c6, c7, K, c8, c9, da, db, dc, dd, de, bc int32
	var bd, be, bf, df, dg, dh, di, b, bg, y, dj, dk, z, bh, dl, dm int32
	var bi, dn, do, dp, dq, bj, aj, dr, ds, L, bk, N, n, bl, bm, A int32
	var k, O, dt, bn, ak, al, am, B, bo, bp, an, bq, ao, ap, o, aq int32
	var du, dv, br, bs, p, g, dw, bt, bu, bv, ar, bw, dx, bx, as, at int32
	var by, dy, bz, bA, dz, bB, dA, q, P, au, av, bC, dB, bD, bE, dC int32
	var bF, dD, aw, Q, dE, bG, bH, ax, bI, bJ, bK, C, ay, bL, h, R int32
	var bM, bN, bO, az, aA, bP, dF, bQ, dG, bR, dH, r, aB, S, aC, aD int32
	var bS, dI, bT, bU, dJ, bV, dK, D, T, U, bW, V, e, dL, dM, dN int32
	var dO, dP, dQ, dR, aE, dS, E, bX, dT, dU, bY, dV, dW, dX, dY, bZ int32
	var aF, dZ, d0, W, b0, X, s, b1, b2, F, l, Y, d1, b3, aG, aH int32
	var aI, G, b4, b5, aJ, b6, aK, aL, t, aM, d2, d3, b7, b8, u, i int32
	var d4, b9, ca, cb, aN, cc, d5, cd, aO, aP, ce, d6, cf, cg, d7, ch int32
	var d8, v, Z, aQ, aR, ci, d9, cj, ck, ea, cl, eb, aS, aa, ec, cm int32
	var cn, aT, co, cp, cq, H, aU, cr, j, ab, cs, ct, cu, aV, aW, cv int32
	var ed, cw, ee, cx, ef, w, aX, ac, aY, aZ, cy, eg, cz, cA, eh, cB int32
	var ei, I, ad, ae, cC, af, f, ej, ek, cD, a0, cE, el, em, en, eo int32
	var cF, cG, ep, cH, a1, eq, cI, er, es, cJ, et, eu, ev, ew, ex, ey int32
	var ez, eA int32
	var cK, a2 int64
	_, _, _ = dd, dP, ez
	cL = m.G0
	c = cL - 768
	m.G0 = c
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(x) < 32 {
		goto j
	}
	if x&17 != 0 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a3 = base.I32_extend16_s(x)
	if a3 < 0 {
		goto E
	}
	d = a3 >> 5
F:
	if x&8 != 0 {
		goto G
	}
	if x&4 == 0 {
		goto H
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = 0
	cR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+704)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = 24309316
	if cQ != 1 {
		goto k
	}
I:
	if 59 <= d {
		goto l
	}
	a4 = 0
J:
	a5 = l0 + 6
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if cT&2 != 0 {
		goto K
	}
	ag = cS
L:
	if d <= 0 {
		goto m
	}
	a6 = d << 1
	if a6 == 0 {
		goto m
	}
	base.MemoryCopy(m, c - -64, ag, a6)
m:
	if a4 == 0 {
		goto M
	}
	ah = 29
	ai = 0
	cW = Fn26702(m, l0, ah, ah, ai, ai, ai)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto d
	}
	a8 = a5
	a9 = ah
N:
	if l3 != 0 {
		goto O
	}
P:
	J = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, a8, a9, c - -64, d, 0, c+764)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+764))
	if ba <= 0 {
		goto Q
	}
	if ba == 15 {
		cD = c - -64
		a0 = J
		goto n
	}
R:
	Fn26696(m, l0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
d:
	ez = Fn26714(m, c+700)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
j:
	m.G0 = c + 768
	return l0
E:
	d = cM
	goto F
g:
	Fn25485(m, c+472)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto d
o:
	Fn26696(m, l0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto g
p:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+764))
	if ev <= 0 {
		goto g
	}
	goto o
n:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = cE
	el = Fn26702(m, l0, a0, a0, cE, c+472, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	cF = eo & 2
	if cF != 0 {
		goto S
	}
	cG = en
T:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cF != 0 {
		goto U
	}
	cH = ep
V:
	a1 = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, cG, cH, cD, d, 0, c+764)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if cI != 0 {
		goto W
	}
X:
	es = *(*int32)(unsafe.Add(a, uint32(c)+764))
	if 0 < es {
		goto R
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if a1 <= 1023 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	eu = cJ | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(eu)
	goto d
l:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = c + 496
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = cK
	if c7&2 != 0 {
		goto Z
	}
	K = c6
aa:
	if l3 != 0 {
		goto ab
	}
ac:
	dd = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2|16384, l3, c - -64, 200, K, d, c+472, c+764)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+764))
	if bc <= 0 {
		goto ad
	}
	if bc != 15 {
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+484))
	Fn25485(m, c+472)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cD = K
	a0 = ej + d
	goto n
k:
	if 28 < d {
		goto l
	}
	a4 = 1
	goto J
G:
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = 0
	cN = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+704)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = 24309316
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = 0
	cO = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+704)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(c)+700)) = 24309316
	goto I
K:
	ag = a5
	goto L
M:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cV&2 != 0 {
		goto ae
	}
	a7 = cU
af:
	a8 = ag
	a9 = a7
	goto N
ae:
	a7 = 29
	goto af
a:
	return 0
O:
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = c - -64
	Fn26706(m, c+700, 0, c+696, d)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+696))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+28))
	m.T0[c1].(func(*base.Module, int32, int32))(m, l3, c+700)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto P
Q:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if !(J <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
		c5 = bb | 65504
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c5)
		goto d
	}
	c4 = bb&31 | J<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(c4)
	goto d
Z:
	K = l0 + 6
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = K
	Fn26706(m, c+700, 0, c+60, d)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(l3)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+28))
	m.T0[db].(func(*base.Module, int32, int32))(m, l3, c+700)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ac
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if 0 < bd {
		goto ag
	}
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+472))
	di = *(*int32)(unsafe.Add(a, uint32(c)+480))
	b = c + 20
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = a2
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bg)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a2
	dj = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	dk = *(*int32)(unsafe.Add(a, uint32(c+764)))
	if y < dk {
		V = y
		goto e
	}
	z = c + 38
	bh = int32(*(*int8)(unsafe.Add(a, uint32(b)+18)))
	if 0 < bh {
		goto ai
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bh == 0 {
		goto q
	}
	if bj <= 0 {
		goto q
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aj)
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dr + aj
	e = aj
b:
	if e == 0 {
		goto p
	}
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dP = Fn26711(m, l0, dL, dM, c - -64, dN, dO)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	aE = 0
	dS = *(*int32)(unsafe.Add(a, uint32(c+764)))
	if aE < dS {
		af = aE
		goto f
	}
	E = c + 38
	bX = int32(*(*int8)(unsafe.Add(a, uint32(b)+18)))
	if 0 < bX {
		goto ak
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bX == 0 {
		goto r
	}
	if bZ <= 0 {
		goto r
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aF)
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ + aF
	f = aF
c:
	if f != 0 {
		goto aj
	}
	goto p
ag:
	be = bd + d
	bf = 0
	df = Fn26702(m, l0, be, be, 1, bf, bf)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		goto g
	}
	goto ah
e:
	e = V
	goto b
s:
	if 0 < L {
		goto al
	}
am:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n <= N {
		goto an
	}
	bm = 1
	A = N + bm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(k+N<<(uint(bm)%32)))))
	if uint32(O) <= 4095 {
		goto ao
	}
	p = A
	g = O
ap:
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(dw)
	if uint32(g) <= 28671 {
		goto aq
	}
	bx = int32(uint32(g) >> 6)
	as = bx & 63
	if uint32(as) < 61 {
		q = p
		P = as
		goto t
	}
	at = k + p<<1
	if as == 61 {
		goto ar
	}
	bz = 2
	bA = p + bz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(at+bz))))
	bB = 32767
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	q = bA
	P = dz&bB | (bx<<30&1073741824 | dA&bB<<15)
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	au = g & 63
	if uint32(au) < 61 {
		aw = q
		Q = au
		goto u
	}
	av = k + q<<1
	if au == 61 {
		goto as
	}
	bD = 2
	bE = q + bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(av+bD))))
	bF = 32767
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	aw = bE
	Q = dC&bF | (g<<30&1073741824 | dD&bF<<15)
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dE != 0 {
		ax = aw
		bI = P
		bJ = Q
		goto v
	}
	e = 1
	goto b
ai:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dl + dm
	bi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if dn != 0 {
		goto at
	}
au:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dp + bi
	dq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = dq
	goto s
at:
	do = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do + bi
	goto au
q:
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ds)
	L = bj
	goto s
al:
	if L == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		goto am
	}
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L - bk
	e = bk
	goto b
an:
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+8)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	e = bl
	goto b
ao:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(dt)
	bn = O + 1
	if n <= A {
		ao = A
		ap = O
		o = bn
		aq = y
		goto w
	}
	ak = A
	al = bn
	am = N<<1 + k + 2
av:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	bo = base.B2i32(4095 < uint32(B))
	if 4095 < uint32(B) {
		ao = ak
		ap = B
		o = al
		aq = bo
		goto w
	}
	bp = 1
	an = ak + bp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	bq = B + al + bp
	if an != n {
		ak = an
		al = bq
		am = am + 2
		goto av
	}
	ao = n
	ap = B
	o = bq
	aq = bo
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if dj == 0 {
		goto aw
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = du + o
	dv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dv + o
	if aq == 0 {
		goto ax
	}
	bs = ao + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	p = bs
	g = ap
	goto ap
aw:
	e = 1
	goto b
ax:
	br = 0
	*(*uint16)(unsafe.Add(a, uint32(z)+8)) = uint16(br)
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	e = br
	goto b
v:
	if n <= ax {
		goto ay
	}
	bK = 1
	C = ax
	ay = bI
	bL = bJ
az:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(k+C<<1))))
	if uint32(h) < 4096 {
		V = bK
		goto e
	}
	R = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if uint32(h) <= 28671 {
		goto aA
	}
	bO = int32(uint32(h) >> 6)
	az = bO & 63
	if uint32(az) < 61 {
		r = R
		aB = az
		goto x
	}
	aA = k + R<<1
	if az == 61 {
		goto aB
	}
	bQ = C + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(aA+2))))
	bR = 32767
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	r = bQ
	aB = dG&bR | (bO<<30&1073741824 | dH&bR<<15)
x:
	S = aB + ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	aC = h & 63
	if uint32(aC) < 61 {
		goto aC
	}
	aD = k + r<<1
	if aC == 61 {
		goto aD
	}
	bT = 2
	bU = r + bT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(aD+bT))))
	bV = 32767
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	D = bU
	T = dJ&bV | (h<<30&1073741824 | dK&bV<<15)
	U = S
h:
	bW = T + bL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW
	if D < n {
		C = D
		ay = U
		bL = bW
		goto az
	}
	V = bK
	goto e
aE:
	bG = ar * bw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG
	bH = ar * bt
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH
	ax = p
	bI = bH
	bJ = bG
	goto v
aq:
	bt = int32(uint32(g) >> 12)
	bu = 1
	bv = g & 511
	ar = bv + bu
	bw = int32(uint32(g)>>9) & 7
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dx != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	if bv == 0 {
		V = bu
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	e = 1
	goto b
ar:
	by = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	q = by
	P = dy & 32767
	goto t
as:
	bC = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	aw = bC
	Q = dB & 32767
	goto u
ay:
	e = 1
	goto b
aA:
	bM = h&511 + 1
	bN = ay + bM*int32(uint32(h)>>12)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN
	D = R
	T = int32(uint32(h)>>9) & 7 * bM
	U = bN
	goto h
aB:
	bP = C + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	r = bP
	aB = dF & 32767
	goto x
aC:
	D = r
	T = aC
	U = S
	goto h
aD:
	bS = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	D = bS
	T = dI & 32767
	U = S
	goto h
f:
	f = af
	goto c
y:
	if 0 < W {
		goto aF
	}
aG:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s <= X {
		goto aH
	}
	b2 = 1
	F = X + b2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l+X<<(uint(b2)%32)))))
	if uint32(Y) <= 4095 {
		goto aI
	}
	u = F
	i = Y
aJ:
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(d4)
	if uint32(i) <= 28671 {
		goto aK
	}
	cd = int32(uint32(i) >> 6)
	aO = cd & 63
	if uint32(aO) < 61 {
		v = u
		Z = aO
		goto z
	}
	aP = l + u<<1
	if aO == 61 {
		goto aL
	}
	cf = 2
	cg = u + cf
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(aP+cf))))
	ch = 32767
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	v = cg
	Z = d7&ch | (cd<<30&1073741824 | d8&ch<<15)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aQ = i & 63
	if uint32(aQ) < 61 {
		aS = v
		aa = aQ
		goto A
	}
	aR = l + v<<1
	if aQ == 61 {
		goto aM
	}
	cj = 2
	ck = v + cj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(aR+cj))))
	cl = 32767
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	aS = ck
	aa = ea&cl | (i<<30&1073741824 | eb&cl<<15)
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ec != 0 {
		aT = aS
		co = Z
		cp = aa
		goto B
	}
	f = 1
	goto c
ak:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dT + dU
	bY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if dV != 0 {
		goto aN
	}
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dX + bY
	dY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = dY
	goto y
aN:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dW + bY
	goto aO
r:
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(d0)
	W = bZ
	goto y
aF:
	if W == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		goto aG
	}
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W - b0
	f = b0
	goto c
aH:
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(E)+8)) = uint16(b1)
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	f = b1
	goto c
aI:
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(d1)
	b3 = Y + 1
	if s <= F {
		aK = F
		aL = Y
		t = b3
		aM = aE
		goto C
	}
	aG = F
	aH = b3
	aI = X<<1 + l + 2
aP:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	b4 = base.B2i32(4095 < uint32(G))
	if 4095 < uint32(G) {
		aK = aG
		aL = G
		t = aH
		aM = b4
		goto C
	}
	b5 = 1
	aJ = aG + b5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	b6 = G + aH + b5
	if aJ != s {
		aG = aJ
		aH = b6
		aI = aI + 2
		goto aP
	}
	aK = s
	aL = G
	t = b6
	aM = b4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if dR == 0 {
		goto aQ
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d2 + t
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d3 + t
	if aM == 0 {
		goto aR
	}
	b8 = aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	u = b8
	i = aL
	goto aJ
aQ:
	f = 1
	goto c
aR:
	b7 = 0
	*(*uint16)(unsafe.Add(a, uint32(E)+8)) = uint16(b7)
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	f = b7
	goto c
B:
	if s <= aT {
		goto aS
	}
	cq = 1
	H = aT
	aU = co
	cr = cp
aT:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l+H<<1))))
	if uint32(j) < 4096 {
		af = cq
		goto f
	}
	ab = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if uint32(j) <= 28671 {
		goto aU
	}
	cu = int32(uint32(j) >> 6)
	aV = cu & 63
	if uint32(aV) < 61 {
		w = ab
		aX = aV
		goto D
	}
	aW = l + ab<<1
	if aV == 61 {
		goto aV
	}
	cw = H + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(aW+2))))
	cx = 32767
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	w = cw
	aX = ee&cx | (cu<<30&1073741824 | ef&cx<<15)
D:
	ac = aX + aU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	aY = j & 63
	if uint32(aY) < 61 {
		goto aW
	}
	aZ = l + w<<1
	if aY == 61 {
		goto aX
	}
	cz = 2
	cA = w + cz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+cz))))
	cB = 32767
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	I = cA
	ad = eh&cB | (j<<30&1073741824 | ei&cB<<15)
	ae = ac
i:
	cC = ad + cr
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	if I < s {
		H = I
		aU = ae
		cr = cC
		goto aT
	}
	af = cq
	goto f
aY:
	cm = aN * cc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cm
	cn = aN * b9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cn
	aT = u
	co = cn
	cp = cm
	goto B
aK:
	b9 = int32(uint32(i) >> 12)
	ca = 1
	cb = i & 511
	aN = cb + ca
	cc = int32(uint32(i)>>9) & 7
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if d5 != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9
	if cb == 0 {
		af = ca
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	f = 1
	goto c
aL:
	ce = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	v = ce
	Z = d6 & 32767
	goto z
aM:
	ci = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	aS = ci
	aa = d9 & 32767
	goto A
aS:
	f = 1
	goto c
aU:
	cs = j&511 + 1
	ct = aU + cs*int32(uint32(j)>>12)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ct
	I = ab
	ad = int32(uint32(j)>>9) & 7 * cs
	ae = ct
	goto i
aV:
	cv = H + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	w = cv
	aX = ed & 32767
	goto D
aW:
	I = w
	ad = aY
	ae = ac
	goto i
aX:
	cy = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	I = cy
	ad = eg & 32767
	ae = ac
	goto i
S:
	cG = l0 + 6
	goto T
U:
	cH = 29
	goto V
W:
	Fn25474(m, cI)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto X
Y:
	et = cJ&31 | a1<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(et)
	goto d
}
func Fn27163(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, h, W, k, t, X, Y, Z, aa, ab, ac, ad, ae, af, u, ag int32
	var ah, ai, v, aj, ak, al, am, an, l, d, i, ao, ap, aq, ar, w int32
	var as, at, au, av, aw, ax, ay, x, az, aA, aB, y, aC, aD, e, aE int32
	var aF, c, z, aG, A, B, aH, aI, aJ, aK, C, aL, n, aM, aN, D int32
	var aO, aP, aQ, E, aR, F, aS, o, aT, aU, G, aV, aW, aX, H, aY int32
	var I, aZ, p, a0, a1, J, a2, a3, a4, K, a5, L, a6, a7, a8, a9 int32
	var N, ba, bb, bc, O, bd, be, q, b, bf, P, bg, f, Q, R, j int32
	var S, bh, r, bi, T, bj, bk, bl, bm, bn, bo, bp, s, U, bq, g int32
	V = m.G0
	h = V - 16
	m.G0 = h
	if l0 == 0 {
		goto b
	}
	Fn27234(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if k != 1 {
		goto k
	}
l:
	t = Fn27229(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < t {
		goto m
	}
	if t != 0 {
		goto f
	}
	aa = Fn27230(m, 1, 0, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto f
	}
	ac = Fn27226(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 <= ac {
		goto n
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	Fn27143(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = u
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27143(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(ai)
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = v
	aj = Fn27149(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
e:
	m.G0 = h + 16
	return g
b:
	g = 0
	goto e
a:
	return 0
o:
	Fn27158(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
c:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf <= 0 {
		g = b
		goto e
	}
	P = 0
	bg = m.G0
	f = bg - 16
	m.G0 = f
	if b == P {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q <= 0 {
		goto i
	}
	R = P
	j = 16
	S = Q
p:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	r = bh + j
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bi == 0 {
		goto q
	}
	s = S
r:
	U = R + 1
	if U < s {
		R = U
		j = j + 20
		S = s
		goto p
	}
i:
	m.G0 = f + 16
	g = b
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	b = e
	goto c
j:
	if q != 0 {
		b = q
		goto c
	}
	goto b
d:
	bd = Fn27149(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	q = bd
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	Fn27228(m, l0, 8961914, h)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	Fn27143(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = N
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27143(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(bc)
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = O
	goto d
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if a0 != 0 {
		goto v
	}
	if p != 0 {
		goto w
	}
x:
	L = Fn27140(m, l0, 8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if L != 0 {
		b = L
		goto c
	}
	goto b
y:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if aT != 0 {
		goto z
	}
	if o != 0 {
		goto A
	}
B:
	I = Fn27140(m, l0, 3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if I != 0 {
		b = I
		goto c
	}
	goto b
C:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if aM != 0 {
		goto D
	}
	if n != 0 {
		goto E
	}
F:
	F = Fn27140(m, l0, 4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if F != 0 {
		b = F
		goto c
	}
	goto b
G:
	C = Fn27149(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	if C != 0 {
		b = C
		goto c
	}
	goto b
H:
	e = Fn27149(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	if aF != 0 {
		q = e
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if c == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if base.B2i32(aG == 10)|base.B2i32(z != 4) == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = A
	if A == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 0 {
		goto K
	}
L:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
g:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if aI == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aJ != 10 {
		b = e
		goto c
	}
	Fn27158(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = e
	goto c
M:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if l != 0 {
		goto N
	}
	Fn27228(m, l0, 8925037, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
O:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	Fn27143(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = x
	az = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27143(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(aB)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = y
	aC = Fn27149(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = aC
	goto e
k:
	switch k {
	case 0:
		goto b
	default:
		goto t
	case 2:
		goto H
	case 3:
		goto G
	case 4:
		goto C
	case 5:
		goto y
	case 6:
		goto u
	case 7:
		goto o
	}
n:
	Fn27234(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+478)))
	if am != 1 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if an != 1 {
		goto h
	}
	goto M
m:
	Y = Fn27230(m, 0, 1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto l
	}
	goto f
N:
	d = l0 + 724
	i = Fn28022(m, l)
	a = m.M
	ao = Fn27257(m, d, i)
	a = m.M
	if ao != 0 {
		goto P
	}
Q:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(av)
	goto O
P:
	if i != 0 {
		goto R
	}
S:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = ar + i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(as+w))) = uint8(at)
	goto Q
R:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, ap+aq, l, i)
	goto S
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 0
	goto J
K:
	Fn28045(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto L
D:
	Fn27143(m, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = D
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27143(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(aQ)
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = E
	goto d
E:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if aR == 4 {
		goto d
	}
	goto F
z:
	Fn27143(m, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = G
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27143(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(aX)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = H
	goto d
A:
	aY = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if aY == 3 {
		goto d
	}
	goto B
v:
	Fn27143(m, p)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = J
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27143(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(a4)
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = K
	goto d
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if a5 == 8 {
		goto d
	}
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	T = 8
	bj = *(*int32)(unsafe.Add(a, uint32(r-T)))
	bk = *(*int32)(unsafe.Add(a, uint32(r-16)))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, 3, f+T, bj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto T
	}
U:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	s = bp
	goto r
T:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn+j))) = uint8(bo)
	goto U
}
func Fn27177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, ak, s, al, g, D, E, F, w, am, G, an, ao, ap, aq, ar int32
	var as, at, au, c, av, H, I, aw, ax, ay, J, az, aA, aB, aC, aD int32
	var aE, aF, aG, h, K, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, L, N, aU, aV, aW, aX, aY, aZ, o, d, a0, a1, a2 int32
	var a3, t, f, a4, a5, a6, O, a7, a8, p, a9, ba, x, P, y, bb int32
	var Q, R, S, z, q, r, T, U, V, bc, W, bd, X, i, be, Y int32
	var bf, Z, j, bg, aa, A, B, bh, bi, bj, k, bk, bl, bm, bn, bo int32
	var ab, bp, bq, ac, br, bs, bt, bu, bv, u, ad, C, bw, bx, by, ae int32
	var bz, af, bA, ag, ah, bB, bC, bD, bE, bF, ai, bG, aj, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, l, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var e, v int32
	b = 0
	ak = m.G0
	s = ak - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	if l0 == b {
		v = b
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if al == 0 {
		goto r
	}
s:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if an != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if ap == -1 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if aq != 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	if ar != 0 {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if as != 1 {
		goto u
	}
h:
	Fn27228(m, l0, 8789831, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = b
g:
	m.G0 = s + 16
	return v
r:
	g = l0 + 724
	if g != 0 {
		goto v
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	goto s
v:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D != 24332176 {
		goto w
	}
	F = 256
	w = Fn28044(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w == 0 {
		goto x
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(am)
	G = F
y:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	goto l
w:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = 24332176
	G = 0
	goto y
t:
	*(*int32)(unsafe.Add(a, uint32(s))) = 8677754
	Fn27228(m, l0, 8854617, s)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		v = b
		goto g
	}
a:
	return 0
u:
	au = m.G0
	c = au - 16
	m.G0 = c
	av = 70
	H = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	I = H + 5
	aw = Fn27214(m, I, l0)
	a = m.M
	if aw != 0 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(ax+ay))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = H + 1
	J = 0
A:
	if J < 0 {
		e = b
		goto b
	}
	az = Fn27220(m, l1, 4, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 0 {
		e = b
		goto b
	}
	aB = Fn27220(m, 1, 2, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		e = b
		goto b
	}
	aD = Fn27220(m, 1, 2, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		e = b
		goto b
	}
	aF = Fn27220(m, l7, 2, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		e = b
		goto b
	}
	if 0 < l7 {
		goto B
	}
C:
	aU = Fn27220(m, 1, 2, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU < 0 {
		e = b
		goto b
	}
	aW = Fn27224(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		e = b
		goto b
	}
	aY = Fn27229(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		e = b
		goto b
	}
	o = 7
D:
	d = 0
c:
	if d&1 != 0 {
		goto E
	}
F:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = t
	f = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if t < a4 {
		goto G
	}
	O = -1
H:
	if O != 0 {
		d = f
		goto c
	}
	a7 = Fn27219(m, c+8, 4, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		d = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= 3 {
		goto I
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	P = base.I32_extend8_s(x)
	if uint32(p) < 30001 {
		goto m
	}
	switch x - 65 {
	case 0, 3, 4, 13, 19, 21, 35, 51:
		goto m
	default:
	}
	Fn27235(m, l0, P, p)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
f:
	Fn27148(m, l0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
e:
	bX = Fn27149(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = bX
b:
	m.G0 = c + 16
	v = e
	goto g
z:
	J = -1
	goto A
B:
	h = l6
	K = l7
J:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = Fn27220(m, aH, 4, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		e = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == -1 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	aQ = Fn27214(m, aP+n, l0)
	a = m.M
	if aQ != 0 {
		goto L
	}
	if n != 0 {
		goto M
	}
N:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = aT + n
	L = 0
O:
	if L != 0 {
		e = b
		goto b
	}
n:
	N = K - 1
	if N != 0 {
		h = h + 12
		K = N
		goto J
	}
	goto C
K:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aM = Fn27220(m, aL, n, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto n
	}
	e = b
	goto b
L:
	L = -1
	goto O
M:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, aR+aS, aO, n)
	goto N
P:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if bQ == 1 {
		goto Q
	}
o:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn27222(m, l0, bS+bT+5)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	o = l
	goto D
E:
	a0 = Fn27230(m, 1, 0, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto f
	}
	a2 = Fn27226(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 < 0 {
		goto f
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = t + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+t))))
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(a6)
	O = 0
	goto H
I:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	Fn27235(m, l0, a9, p)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
m:
	y = p - 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if bb-Q < y {
		goto R
	}
	switch x - 65 {
	case 0:
		goto S
	default:
	case 4:
		goto T
	case 13:
		goto U
	case 18:
		goto V
	case 21:
		goto W
	case 25:
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Fn27228(m, l0, 8422074, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn27148(m, l0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = bM + bN + 5
	goto e
R:
	R = Q + y
	S = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if uint32(R) <= uint32(z) {
		A = S
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	r = R - q
	T = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if q < T {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
aa:
	if uint32(r) <= uint32(z) {
		A = S
		goto i
	}
	X = z
ab:
	i = X << 1
	if 0 < i {
		goto ac
	}
ad:
	if uint32(i) < uint32(r) {
		goto j
	}
	if i <= 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	Y = Fn28047(m, be, i)
	a = m.M
	if Y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = Y
	B = 0
p:
	if B == 0 {
		d = f
		goto c
	}
	Fn27240(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
i:
	B = A
	goto p
Y:
	if q <= 0 {
		goto aa
	}
	U = T - q
	if U != 0 {
		goto ae
	}
af:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = bc - W
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = bd - W
	goto Z
ae:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, V, q+V, U)
	goto af
ac:
	if uint32(i) < uint32(r) {
		X = i
		goto ab
	}
	goto ad
j:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	Z = bf
ag:
	j = Z - -8192
	if 0 < j {
		goto ah
	}
ai:
	if uint32(j) < uint32(r) {
		goto k
	}
	if j <= 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	aa = Fn28047(m, bg, j)
	a = m.M
	if aa == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = aa
	B = 0
	goto p
ah:
	if uint32(j) < uint32(r) {
		Z = j
		goto ag
	}
	goto ai
k:
	Fn27260(m, l0+724, 9315895)
	a = m.M
	A = -1
	goto i
d:
	goto P
S:
	bO = Fn27236(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		d = f
		goto c
	}
	l = o
	goto d
V:
	bI = Fn27238(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		d = f
		goto c
	}
	l = o
	goto d
X:
	bv = m.G0
	u = bv - 16
	m.G0 = u
	ad = -1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if C < bw {
		goto aj
	}
	ae = ad
ak:
	if ae == 0 {
		goto al
	}
	ah = ad
am:
	m.G0 = u + 16
	if ah != 0 {
		d = f
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn27222(m, l0, bB+bC+5)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	if bE != 0 {
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if bF != 0 {
		goto e
	}
	if o != 1 {
		goto an
	}
	ai = Fn27140(m, l0, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = ai
	if ai != 0 {
		goto e
	}
	aj = 8397351
ao:
	Fn27228(m, l0, aj, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto f
U:
	bt = Fn27237(m, l0, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		d = f
		goto c
	}
	l = o
	goto d
T:
	br = Fn27237(m, l0, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		d = f
		goto c
	}
	l = 7
	goto d
W:
	bi = Fn27219(m, l4, 4, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		d = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if k == -1 {
		goto ap
	}
	if l5 != 0 {
		goto aq
	}
	if l3 == -1 {
		goto q
	}
	if k <= l3 {
		goto q
	}
	Fn27228(m, l0, 8998582, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn27240(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto e
ap:
	l = 1
	goto d
aq:
	bk = Fn27219(m, l2, k, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		d = f
		goto c
	}
	l = 1
	goto d
q:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if uint32(k) <= uint32(bo-ab) {
		goto ar
	}
	ac = -1
as:
	if ac != 0 {
		d = f
		goto c
	}
	l = 1
	goto d
ar:
	if k != 0 {
		goto at
	}
au:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = bq + k
	ac = 0
	goto as
at:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, l2, bp+ab, k)
	goto au
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = C + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+C))))
	*(*uint8)(unsafe.Add(a, uint32(u+15))) = uint8(by)
	ae = 0
	goto ak
al:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+15)))
	af = (bz - 69) & 255
	if uint32(af) <= 15 {
		goto av
	}
	ag = 4
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = ag
	ah = 0
	goto am
av:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[154]))))
	ag = bA
	goto aw
an:
	aj = 8471905
	goto ao
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if bR == 1 {
		goto e
	}
	goto o
	goto o
}
func Fn27639(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var a6, D, a7, al, am, an, ao, a8, ap, aq, E, a9, ar, ba, bb, bc int32
	var bd, as, at, au, av, aw, ax, ay, be, F, G, bf, H, I, bg, g int32
	var J, bh, bi, bj, bk, bl, bm, K, t, c, h, bn, bo, bp, L, N int32
	var O, P, Q, p, i, R, bq, br, j, bs, e, az, S, T, u, aA int32
	var v, aB, bt, U, aC, q, aD, w, bu, V, r, bv, aE, x, W, y int32
	var f, s, k, aF, aG, aH, z, bw, aI, aJ, X, aK, bx, Y, aL, aM int32
	var Z, aN, aO, aa, aP, aQ, ab, by, bz, A, aR, ac, ad, aS, b, l int32
	var bA, bB, aT, bC, aU, ae, aV, af, ag int32
	var aW, aX, aY, aZ, a0, B, a1, ah, ai, a2, C, bD, a3, aj, a4, a5 int64
	var ak, d, bE, bF, bG, n, o int64
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a6&2 != 0 {
		goto o
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if l1 != -1 {
		d = l1
		goto c
	}
	if l4&8192 != 0 {
		goto p
	}
q:
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aZ = aY + 1
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if uint64(a0) <= uint64(aZ) {
		goto r
	}
	aj = aY
	a4 = aZ
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = a4
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = a9 + base.I32_wrap_i64(aj)<<4
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+5)) = a5
	*(*int64)(unsafe.Add(a, uint32(ar))) = a5
	ak = aj
t:
	if 0 <= ak {
		d = ak
		goto c
	}
	return -1
o:
	D = l0 + 8
	if D != 0 {
		goto u
	}
v:
	return -1
u:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = 25
	goto v
c:
	if l2 == 0 {
		goto f
	}
	ba = Fn27671(m, l0, d, l2, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto f
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aW == bE {
		goto w
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn27613(m, bc+base.I32_wrap_i64(d)<<4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aW
	return -1
p:
	aX = Fn27661(m, l0, l2, l4, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if aX != -1 {
		d = aX
		goto c
	}
	goto q
a:
	return 0
r:
	al = l0 - -64
	am = l0 + 56
	B = 16
	a1 = a0 << 1
	if uint64(a1) <= uint64(B) {
		goto x
	}
	ah = a1
y:
	if 1024 <= uint64(ah) {
		goto z
	}
	ai = ah
A:
	an = l0 + 8
	if ai != 0 {
		goto B
	}
C:
	E = 1
g:
	if E == 0 {
		ak = -1
		goto t
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aj = a3
	a4 = a3 + 1
	goto s
x:
	ah = B
	goto y
z:
	ai = 1024
	goto A
B:
	a2 = *(*int64)(unsafe.Add(a, uint32(am)))
	C = a2 + ai
	if uint64(a2) <= uint64(C) {
		goto D
	}
E:
	ao = 0
	Fn27619(m, an, 14, ao)
	a = m.M
	E = ao
	goto g
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	ap = Fn28047(m, a8, base.I32_wrap_i64(B*C))
	a = m.M
	if ap == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(am))) = C
	*(*int32)(unsafe.Add(a, uint32(al))) = ap
	goto C
D:
	bD = base.I64_div_u_s(int64(4294967295), B)
	if uint64(C) <= uint64(bD) {
		goto F
	}
	goto E
G:
	aq = 0
	Fn27619(m, an, 14, aq)
	a = m.M
	E = aq
	goto g
f:
	as = -1
	at = 18
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(bF) <= uint64(d) {
		F = at
		goto h
	}
	au = base.I32_wrap_i64(d)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(av+au<<4)+4))
	if aw != 0 {
		G = aw
		goto i
	}
	ax = av + au<<4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay == 0 {
		F = at
		goto h
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+12)))
	if be&1 == 0 {
		G = ay
		goto i
	}
	F = 23
h:
	Fn27619(m, l0+8, F, 0)
	a = m.M
	G = 0
i:
	if G == 0 {
		aa = as
		goto j
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bf&2 != 0 {
		goto H
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(bG) <= uint64(d) {
		goto I
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = bg + base.I32_wrap_i64(d)<<4
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if J != 0 {
		goto J
	}
K:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if bi != 0 {
		goto L
	}
	K = J
	t = 0
M:
	if K == 0 {
		goto N
	}
	L = K
	N = t
O:
	if N == 0 {
		w = L
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if O == 0 {
		w = L
		goto d
	}
	P = l0 + 8
	Q = 0
	if O == Q {
		q = Q
		goto e
	}
	p = Q
	i = O
	R = 0
P:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	e = Fn28044(m, 16)
	a = m.M
	if e != 0 {
		goto Q
	}
R:
	if P != 0 {
		goto S
	}
T:
	aA = 0
	if p == aA {
		q = aA
		goto e
	}
	v = p
U:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn28045(m, bt)
	a = m.M
	Fn28045(m, v)
	a = m.M
	if aB != 0 {
		v = aB
		goto U
	}
	q = 0
e:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+52)) = q
	if q != 0 {
		w = aD
		goto d
	}
	r = -1
b:
	if r < 0 {
		aa = as
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aE = *(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(d)<<4)+4))
	x = 0
	W = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if W == x {
		aO = x
		goto V
	}
	y = W
	f = W
	s = x
	k = x
W:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aF&768 != 0 {
		goto X
	}
	aI = k
Y:
	aJ = y
	X = f
	aK = aI
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aJ
	aL = X
	aM = aK
	Z = bx
aa:
	if Z != 0 {
		y = Y
		f = Z
		s = aL
		k = aM
		goto W
	}
	aN = Y
ab:
	aO = aN
V:
	*(*int32)(unsafe.Add(a, uint32(aE)+52)) = aO
	aa = 0
j:
	aP = aa
ac:
	if aP < 0 {
		goto ad
	}
	aQ = base.I32_wrap_i64(d)
	ab = aQ << 4
	by = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn27745(m, ab+by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = A + ab
	ac = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ac == 0 {
		af = A
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if ad != 0 {
		goto ae
	}
	b = Fn28044(m, 104)
	a = m.M
	if b != 0 {
		goto af
	}
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(aT+aQ<<4)+4)) = b
	if b == 0 {
		goto ah
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	aU = bC
	ae = b
	aV = aT
ai:
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = -2
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU | 1
	af = aV
k:
	*(*int32)(unsafe.Add(a, uint32(ab+af)+8)) = l3
	return d
w:
	return -1
H:
	H = l0 + 8
	if H != 0 {
		goto aj
	}
ak:
	aP = -1
	goto ac
aj:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = 25
	goto ak
I:
	I = l0 + 8
	if I != 0 {
		goto al
	}
am:
	r = -1
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = 18
	goto am
an:
	V = l0 + 8
	if V != 0 {
		goto ao
	}
ap:
	r = -1
	goto b
l:
	r = 0
	goto b
J:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bh&8 != 0 {
		goto l
	}
	goto K
L:
	bj = Fn27632(m, l0, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj < 0 {
		r = -1
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	K = bl
	t = bm
	goto M
N:
	c = Fn28044(m, 104)
	a = m.M
	if c != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	if c == 0 {
		goto an
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	L = c
	N = bp
	goto O
aq:
	if t != 0 {
		goto as
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 656191
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bn)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -2118778880
at:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto ar
as:
	base.MemoryCopy(m, c, t, int32(104))
	goto at
d:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bu | 8
	goto l
au:
	q = U
	goto e
m:
	if R != 0 {
		goto av
	}
aw:
	if p != 0 {
		goto ax
	}
	U = e
ay:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if aC != 0 {
		p = U
		i = aC
		R = e
		goto P
	}
	goto au
az:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto m
Q:
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bq
	az = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if j == az {
		goto az
	}
	if j == 0 {
		goto aA
	}
	S = Fn28044(m, j)
	a = m.M
	if S == 0 {
		goto aB
	}
	if j != 0 {
		goto aC
	}
aD:
	u = S
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	if u != 0 {
		goto m
	}
	Fn28045(m, e)
	a = m.M
	goto R
aA:
	u = 0
	goto n
aB:
	T = 0
	Fn27619(m, T, 14, T)
	a = m.M
	u = T
	goto n
aC:
	base.MemoryCopy(m, S, br, j)
	goto aD
S:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = 14
	goto T
av:
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	goto aw
ax:
	U = p
	goto ay
ao:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = 14
	goto ap
aE:
	if s != 0 {
		aJ = z
		X = s
		aK = k
		goto Z
	}
	Y = z
	aL = 0
	aM = k
	Z = z
	goto aa
X:
	aG = aF & -769
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG
	if aG&768 == 0 {
		goto aF
	}
	if 65535 <= k {
		aN = y
		goto ab
	}
	aI = k + 1
	goto Y
aF:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	z = y
aH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn28045(m, bw)
	a = m.M
	Fn28045(m, f)
	a = m.M
	goto aE
aG:
	z = aH
	goto aH
ad:
	return -1
ah:
	ag = l0 + 8
	if ag != 0 {
		goto aI
	}
aJ:
	return -1
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aS&1 == 0 {
		aU = aS
		ae = ad
		aV = A
		goto ai
	}
	af = A
	goto k
af:
	if ac != 0 {
		goto aK
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 656191
	bA = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bA)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -2118778880
aL:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto ag
aK:
	base.MemoryCopy(m, b, ac, int32(104))
	goto aL
aI:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = 14
	goto aJ
}
func Fn27763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var f, F, G, bh, bi, ap, r, s, aq, ar, t, H, I, bj, J, k int64
	var as, bk, bl, o, p, u, g, at, au, av, aw, K, bm, bn, ax, v int64
	var w, ay, az, x, L, N, bo, O, P, aA, aB, bp, aC, aD, bq, Q int64
	var aE, aF, br, b int64
	var bs, h, bt, l, aG, aH, y, bu, bv, R, aI, bw, bx, z, aJ, by int32
	var S, T, aK, aL, i, aM, bz, A, U, bA, bB, aN, e, bC, aO, bD int32
	var aP, aQ, aR, V, aS, W, bE, aT, B, bF, bG, n, bH, bI, q, aU int32
	var bJ, bK, aV, c, aW, X, C, aX, bL, Y, bM, Z, bN, aa, bO, ab int32
	var bP, ac, bQ, ad, bR, ae, bS, bT, aY, bU, bV, bW, af, aZ, bX, bY int32
	var bZ, b0, b1, b2, b3, a0, ag, b4, b5, D, b6, b7, ah, b8, b9, ai int32
	var aj, a1, a2, j, a3, ca, ak, d, al, cb, a4, cc, a5, a6, a7, am int32
	var a8, a9, an, cd, ba, ce, bb, ao, bc, bd, cf, cg, be, bf, ch, bg int32
	var ci, E, cj, ck, cl, cm, cn int32
	f = 0
	bs = m.G0
	h = bs - 32
	m.G0 = h
	switch l4 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		b = f
		goto a
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	case 14:
		goto s
	case 19:
		goto t
	}
	br = Fn27710(m, l0, l2, l3, l4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	b = br
a:
	m.G0 = h + 32
	return b
r:
	if l1 == 0 {
		b = f
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = Fn28022(m, be)
	a = m.M
	if bf != 0 {
		goto u
	}
v:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn28045(m, ch)
	a = m.M
	bg = l1 + 40
	ci = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	Fn28045(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if E != 0 {
		goto w
	}
x:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn27759(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	Fn28045(m, l1)
	a = m.M
	b = f
	goto a
q:
	bd = l1 + 40
	if 8 <= uint64(l3) {
		goto y
	}
	aF = -1
z:
	b = aF
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(h+24))) = -1
	ba = 16
	*(*int64)(unsafe.Add(a, uint32(h+ba))) = 81604378629
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(h))) = 8589934593
	ce = m.G0
	bb = ce - ba
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = h
	ao = h
	Q = int64(1) << (uint(base.I64_extend_i32_u(int32(0))) % 64)
A:
	bc = ao + 4
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = bc
	aE = int64(*(*int32)(unsafe.Add(a, uint32(ao))))
	if 0 <= aE {
		ao = bc
		Q = Q | int64(1)<<(uint(aE)%64)
		goto A
	}
	b = Q
	goto a
t:
	if uint64(l3) <= 23 {
		goto B
	}
	cd = 51
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(cd)
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bq | 4
	b = f
	goto a
p:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(a8)
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aB | 128
	if aB&8 == 0 {
		b = f
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	a9 = a8 & 65535
	if a9 == 258 {
		goto C
	}
	aC = 28
D:
	if a9 == 257 {
		goto E
	}
	aD = aC
F:
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = bp + aD
	b = f
	goto a
o:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if e == 0 {
		n = l2
		o = l3
		p = f
		goto e
	}
	G = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bC != 1 {
		k = G
		goto f
	}
	bh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(e)+16))
	ap = bh - bi
	if uint64(ap) < uint64(l3) {
		goto G
	}
	r = l3
H:
	if r == 0 {
		k = G
		goto f
	}
	s = G
I:
	aq = 4294967295
	ar = r - s
	if uint64(aq) <= uint64(ar) {
		goto J
	}
	t = ar
K:
	aO = base.I32_wrap_i64(t)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bD != 1 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(e)+16))
	I = H + t
	if uint64(I) < uint64(H) {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(I) <= uint64(bj) {
		goto L
	}
g:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aP)
	V = aP
h:
	if aO != 0 {
		goto M
	}
N:
	J = t + s
	if uint64(J) < uint64(r) {
		s = J
		goto I
	}
	k = J
f:
	as = l3 - k
	aS = l2 + base.I32_wrap_i64(k)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bE == 1 {
		goto O
	}
	aT = 0
P:
	if aT == 0 {
		n = aS
		o = as
		p = k
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if B != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	n = aS
	o = as
	p = k
e:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if bH != 0 {
		goto S
	}
	u = -1
	g = Fn27718(m, l0, n, o)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if g < 0 {
		goto T
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g != 0 {
		goto U
	}
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b2 = Fn15558(m, b1, n, base.I32_wrap_i64(g))
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	a0 = base.B2i32(b2 == 1)
W:
	if a0 == 0 {
		goto X
	}
	if uint64(g) < uint64(o) {
		goto Y
	}
	aA = p
Z:
	b = aA + g
	goto a
n:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(bt)
	l = l1 + 6
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aG == 258 {
		goto aa
	}
	aH = 16
ab:
	if aG == 257 {
		goto ac
	}
	y = aH
ad:
	bu = Fn27756(m, l, y)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu == 0 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = Fn28022(m, aI)
	a = m.M
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	z = l1 + 40
	aJ = Fn27757(m, aI, base.I64_extend_i32_u(bw), l, bx, l+y, z)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aJ
	if aJ == 0 {
		goto af
	}
	F = base.I64_extend_i32_u(y | 2)
	S = 0
	if 4294967295 < uint64(F) {
		A = S
		goto d
	}
	if l == 0 {
		goto ag
	}
	aL = Fn28044(m, 24)
	a = m.M
	if aL == 0 {
		A = S
		goto d
	}
	i = aL
	aM = l
ah:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aM
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(base.B2i32(l == 0))
	A = i
d:
	U = A
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U
	if U != 0 {
		b = f
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn27759(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aN
	if z != 0 {
		goto aj
	}
ak:
	b = -1
	goto a
aa:
	aH = 12
	goto ab
ac:
	y = 8
	goto ad
b:
	return 0
ae:
	R = l1 + 40
	if R != 0 {
		goto al
	}
am:
	b = -1
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = 20
	goto am
af:
	b = -1
	goto a
ag:
	T = Fn28044(m, base.I32_wrap_i64(F))
	a = m.M
	if T == 0 {
		A = S
		goto d
	}
	aK = Fn28044(m, 24)
	a = m.M
	if aK != 0 {
		i = aK
		aM = T
		goto ah
	}
	Fn28045(m, T)
	a = m.M
	U = 0
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(z))) = 14
	goto ak
G:
	r = ap
	goto H
J:
	t = aq
	goto K
L:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR == aQ {
		V = aQ
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = I
	V = aR + base.I32_wrap_i64(H)
	goto h
M:
	base.MemoryCopy(m, l2+base.I32_wrap_i64(s), V, aO)
	goto N
O:
	bk = *(*int64)(unsafe.Add(a, uint32(W)+16))
	bl = *(*int64)(unsafe.Add(a, uint32(W)+8))
	aT = base.B2i32(bk == bl)
	goto P
Q:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bF == 1 {
		goto an
	}
ao:
	Fn28045(m, B)
	a = m.M
	goto R
an:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn28045(m, bG)
	a = m.M
	goto ao
S:
	b = p
	goto a
T:
	q = l1 + 40
	if l0 == 0 {
		goto ap
	}
	aU = Fn27692(m, l0)
	a = m.M
	if q == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = bK
aq:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aV
i:
	b = u
	goto a
ap:
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 18
	aV = 0
	goto aq
U:
	aW = c + 24
	X = c + 8
	C = n
	at = g
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aX == 16 {
		goto as
	}
	af = aX
at:
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = af + aZ
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(af+aW))))
	bZ = bX ^ bY
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bZ)
	au = at - 1
	if au != 0 {
		C = C + aZ
		at = au
		goto ar
	}
	goto V
as:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = bL + 1
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	if Y&255 == Y {
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	Z = bM + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(Z)
	if Z&255 == Z {
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	aa = bN + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aa)
	if aa&255 == aa {
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ab = bO + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ab)
	if ab&255 == ab {
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	ac = bP + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ac)
	if ac&255 == ac {
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	ad = bQ + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ad)
	if ad&255 == ad {
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	ae = bR + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ae)
	if ae&255 == ae {
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bT = bS + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bT)
c:
	aY = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = Fn27755(m, bU, X, aW)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV == 0 {
		a0 = aY
		goto W
	}
	af = aY
	goto at
X:
	ag = l1 + 40
	if ag != 0 {
		goto au
	}
av:
	b = u
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = 20
	goto av
Y:
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = l1 + 6
	b6 = Fn27758(m, b5, D)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if b6 == 0 {
		goto aw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn27759(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ai
	av = 10
	if D == 0 {
		goto ax
	}
	a2 = Fn28044(m, 24)
	a = m.M
	if a2 == 0 {
		ak = ai
		goto j
	}
	j = a2
	a3 = D
ay:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a3
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(base.B2i32(D == 0))
	ak = j
j:
	d = ak
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	if d == 0 {
		goto aA
	}
	aw = o - g
	K = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cb != 1 {
		P = K
		goto k
	}
	bm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ax = bm - bn
	if uint64(ax) < uint64(aw) {
		goto aB
	}
	v = aw
aC:
	if v == 0 {
		P = K
		goto k
	}
	w = K
aD:
	ay = 4294967295
	az = v - w
	if uint64(ay) <= uint64(az) {
		goto aE
	}
	x = az
aF:
	a4 = base.I32_wrap_i64(x)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cc != 1 {
		goto l
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)+16))
	N = L + x
	if uint64(N) < uint64(L) {
		goto l
	}
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(N) <= uint64(bo) {
		goto aG
	}
l:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a5)
	am = a5
m:
	if a4 != 0 {
		goto aH
	}
aI:
	O = x + w
	if uint64(O) < uint64(v) {
		w = O
		goto aD
	}
	P = O
k:
	aA = P + p
	goto Z
aw:
	ah = l1 + 40
	if ah != 0 {
		goto aJ
	}
aK:
	b = u
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = 20
	goto aK
ax:
	aj = Fn28044(m, base.I32_wrap_i64(av))
	a = m.M
	if aj == 0 {
		ak = ai
		goto j
	}
	a1 = Fn28044(m, 24)
	a = m.M
	if a1 != 0 {
		j = a1
		a3 = aj
		goto ay
	}
	Fn28045(m, aj)
	a = m.M
	d = 0
	goto az
aA:
	al = l1 + 40
	if al != 0 {
		goto aL
	}
aM:
	b = u
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = 14
	goto aM
aB:
	v = ax
	goto aC
aE:
	x = ay
	goto aF
aG:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a7 == a6 {
		am = a6
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = N
	am = a7 + base.I32_wrap_i64(L)
	goto m
aH:
	base.MemoryCopy(m, n+base.I32_wrap_i64(g)+base.I32_wrap_i64(w), am, a4)
	goto aI
C:
	aC = 24
	goto D
E:
	aD = 20
	goto F
B:
	an = l1 + 40
	if an != 0 {
		goto aN
	}
aO:
	b = -1
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = 18
	goto aO
y:
	cf = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cg
	aF = 8
	goto z
u:
	base.MemoryFill(m, be, int32(0), bf)
	goto v
w:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if cj == 1 {
		goto aP
	}
aQ:
	Fn28045(m, E)
	a = m.M
	goto x
aP:
	ck = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn28045(m, ck)
	a = m.M
	goto aQ
}
func Fn27831(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, a1, b, ad, ae, v, af, ag, f, c, g, w, I, d, a2, J int32
	var ah, a3, ai, a4, a5, K, aj, x, ak, y, al, am, z, an, j, L int32
	var ao, N, ap, aq, ar, O, P, as, Q, at, B, au, h, R, k, a6 int32
	var a7, av, aw, a8, C, r, D, a9, e, S, ax, ba, bb, ay, E, l int32
	var bc, s, bd, az, aA, aB, be, aC, aD, aE, bf, T, bg, U, aF, bh int32
	var aG, V, aH, aI, bi, aJ, W, aK, bj, bk, aL, X, aM, F, Y, aN int32
	var G, bl, aO, aP, aQ, aR, aS, aT, Z, aU, aV, A, H, aW, aX, bm int32
	var bn, t, aY, bo, aa, ab, aZ, n, o, p, q, ac, a0, bp, i int32
	u = 0
	a1 = m.G0
	b = a1 - 8208
	m.G0 = b
	if l0 == u {
		goto q
	}
	ad = 4097
	ae = Fn28008(m, l0, 0, ad)
	a = m.M
	if ae != 0 {
		goto r
	}
	v = ad
s:
	if v == 0 {
		goto t
	}
	if 4096 <= uint32(v) {
		goto d
	}
	af = 4096 - v
	ag = v + 1
	if ag != 0 {
		goto u
	}
v:
	f = af
	c = u
	g = u
	w = u
	I = u
f:
	d = b + 4096 + f
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a2 == 47 {
		goto w
	}
	if d&3 == 0 {
		j = d
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aj == 0 {
		goto x
	}
	if aj != 47 {
		goto y
	}
	R = d
h:
	k = R - d
	if k|w != 0 {
		goto z
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(aI)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bi == 47 {
		goto i
	}
	aJ = b + 4096
	W = *(*int32)(unsafe.Add(a, _consts[155]))
	if aJ == 0 {
		goto A
	}
	bj = Fn28022(m, W)
	a = m.M
	if 4097 < uint32(bj+1) {
		goto B
	}
	bk = Fn28016(m, aJ, W)
	a = m.M
	aL = bk
C:
	X = aL
j:
	if X == 0 {
		i = aI
		goto b
	}
	aM = Fn28022(m, b+4096)
	a = m.M
	if g == 0 {
		goto D
	}
	F = aM
	Y = 0
	aN = g
E:
	if 2 <= uint32(F) {
		goto F
	}
	aQ = F
G:
	aR = aQ
	aS = 0
H:
	aT = Y + 2
	if uint32(aT) < uint32(c) {
		goto I
	}
	Z = aT
J:
	aU = aR + aS
	aV = aN - 1
	if aV != 0 {
		F = aU
		Y = Z
		aN = aV
		goto E
	}
	A = aU
	H = Z
K:
	aW = c - H
	if H == c {
		t = A
		goto k
	}
	aX = b + 4096 + A
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aX-1))))
	if bm == 47 {
		t = A
		goto k
	}
	bn = 47
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bn)
	t = A + 1
k:
	if uint32(aW+t-4095) < 4294963200 {
		goto d
	}
	aY = aW + 1
	if aY != 0 {
		goto L
	}
M:
	if t == 0 {
		goto i
	}
	base.MemoryCopy(m, b, b+4096, t)
i:
	bo = Fn28022(m, b)
	a = m.M
	aa = bo + 1
	ab = Fn28044(m, aa)
	a = m.M
	if ab == 0 {
		goto l
	}
	if aa == 0 {
		goto l
	}
	base.MemoryCopy(m, ab, b, aa)
l:
	i = ab
b:
	m.G0 = b + 8208
	return i
q:
	*(*int32)(unsafe.Add(a, _consts[156])) = 28
	i = 0
	goto b
r:
	v = ae - l0
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[156])) = 44
	i = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[156])) = 37
	i = 0
	goto b
u:
	base.MemoryCopy(m, b+4096+af, l0, ag)
	goto v
c:
	ac = n
N:
	a0 = ac + 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+4096+ac))))
	if bp == 47 {
		ac = a0
		goto N
	}
	f = a0 - 1
	c = o
	g = p
	w = q
	goto f
w:
	J = 1
	ah = f + J
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(b+4096)))))
	ai = 47
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ai)
	if a3 != ai {
		K = J
		goto m
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if a4 == 47 {
		K = J
		goto m
	}
	a5 = 47
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a5)
	K = 2
m:
	n = ah
	o = K
	p = 0
	q = 0
	goto c
n:
	aZ = 0
	n = e
	o = aZ
	p = g
	q = aZ
	goto c
a:
	R = h
	goto h
e:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = -2139062144
	if (16843008-L|L)&ao != ao {
		Q = j
		goto o
	}
	N = j
	ap = L
O:
	aq = ap ^ 791621423
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		Q = N
		goto o
	}
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	as = -2139062144
	if (16843008-P|P)&as == as {
		N = O
		ap = P
		goto O
	}
	Q = O
o:
	at = Q - 1
P:
	B = at + 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if au == 0 {
		h = B
		goto a
	}
	if au != 47 {
		at = B
		goto P
	}
	h = B
	goto a
y:
	x = d + 1
	if x&3 == 0 {
		goto Q
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak == 0 {
		h = x
		goto a
	}
	if ak == 47 {
		h = x
		goto a
	}
	y = d + 2
	if y&3 == 0 {
		goto R
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if al == 0 {
		h = y
		goto a
	}
	if al == 47 {
		h = y
		goto a
	}
	am = 3
	z = d + am
	if z&am == 0 {
		goto S
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if an == 0 {
		h = z
		goto a
	}
	if an == 47 {
		h = z
		goto a
	}
	j = d + 4
	goto e
x:
	R = d
	goto h
Q:
	j = x
	goto e
R:
	j = y
	goto e
S:
	j = z
	goto e
z:
	if k != 1 {
		goto T
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 == 46 {
		n = f + 1
		o = c
		p = g
		q = w
		goto c
	}
T:
	if c == 0 {
		C = f
		r = k
		goto p
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+c-1))))
	if a7 == 47 {
		C = f
		r = k
		goto p
	}
	if f == 0 {
		goto d
	}
	av = 1
	aw = f - av
	a8 = 47
	*(*uint8)(unsafe.Add(a, uint32(aw+(b+4096)))) = uint8(a8)
	C = aw
	r = k + av
p:
	D = c + r
	if 4095 < uint32(D) {
		goto d
	}
	if r != 0 {
		goto U
	}
V:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(a9)
	e = r + C
	S = 1
	if k != 2 {
		E = S
		goto g
	}
	ax = b + 4096 + e
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ax-2))))
	if ba != 46 {
		E = S
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ax-1))))
	if bb != 46 {
		E = S
		goto g
	}
	if uint32(c) <= uint32(g*3) {
		goto W
	}
	ay = 0
	if w == ay {
		goto X
	}
	E = ay
g:
	l = Fn27808(m, b, b+4096, e)
	a = m.M
	if l == e {
		goto d
	}
	if l == 0 {
		goto Y
	}
	if 0 <= l {
		goto Z
	}
	bc = *(*int32)(unsafe.Add(a, _consts[156]))
	if bc != 28 {
		i = 0
		goto b
	}
	if E != 0 {
		goto aa
	}
	if c == 0 {
		goto n
	}
X:
	s = c
ab:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s+(b-1)))))
	if bd != 47 {
		goto ac
	}
	aA = 0
	if s == 1 {
		goto ad
	}
	aB = s - 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if be == 47 {
		goto ae
	}
	aC = aB
af:
	if s != 2 {
		goto ag
	}
	aD = aC
ah:
	n = e
	o = aD
	p = g
	q = aA
	goto c
U:
	base.MemoryCopy(m, b+c, b+4096+C, r)
	goto V
Z:
	T = I + 1
	if T == 40 {
		goto ai
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+b+4095))))
	if bg == 47 {
		goto aj
	}
	aG = e
ak:
	V = aG - l
	if l == 0 {
		f = V
		I = T
		goto f
	}
	aH = b + 4096
	base.MemoryCopy(m, aH+V, aH, l)
	f = V
	I = T
	goto f
aa:
	if k != 0 {
		goto al
	}
	aE = c
am:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(b+4096+e))))
	n = e
	o = aE
	p = g
	q = bf
	goto c
W:
	n = e
	o = D
	p = g + 1
	q = w
	goto c
Y:
	*(*int32)(unsafe.Add(a, _consts[156])) = 44
	i = 0
	goto b
ac:
	az = s - 1
	if az != 0 {
		s = az
		goto ab
	}
	goto n
ad:
	n = e
	o = 1
	p = g
	q = aA
	goto c
ae:
	aC = 2
	goto af
ag:
	aD = aB
	goto ah
al:
	aE = D
	goto am
ai:
	*(*int32)(unsafe.Add(a, _consts[156])) = 32
	i = 0
	goto b
aj:
	U = e
an:
	aF = U + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+4096+U))))
	if bh == 47 {
		U = aF
		goto an
	}
	aG = aF - 1
	goto ak
A:
	aK = Fn28018(m, W)
	a = m.M
	if aK != 0 {
		aL = aK
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[156])) = 48
	X = 0
	goto j
B:
	*(*int32)(unsafe.Add(a, _consts[156])) = 68
	X = 0
	goto j
D:
	A = aM
	H = 0
	goto K
F:
	G = F
ao:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+4095+G))))
	if bl == 47 {
		aR = G
		aS = -1
		goto H
	}
	aO = 1
	aP = G - aO
	if uint32(aO) < uint32(aP) {
		G = aP
		goto ao
	}
	aQ = 1
	goto G
I:
	Z = Y + 3
	goto J
L:
	base.MemoryCopy(m, t+b, b+H, aY)
	goto M
}
