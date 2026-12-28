//go:build !arm64 && !amd64

package p147

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p146"
	"math"
	"unsafe"
)

func Fn353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, ev, bq, ew, ex, ey, ez, eA, c, eB, k, l, br, af, bs, eC int32
	var bt, bu, bv, bw, bx, by, aD, eD, bz, bA, aE, bB, bC, bD, aF, w int32
	var eE, eF, n, o, bE, ag, bF, eG, bG, bH, bI, bJ, bK, bL, aG, eH int32
	var bM, bN, aH, bO, bP, bQ, aI, x, eI, eJ, eK int32
	var bR, h, bS, bT, eL, eM, eN, eO, eP, aJ, y, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, b2, b3, b4, eQ, eR, eS, eT, eU, p, eV, b5, aK, b6 int64
	var b7, ah, b8, b9, eW, z, eX, ca, aL, cb, cc, A, cd, ce, eY, cf int64
	var eZ, B, cg, ch, aM, ci, cj, ck, ai, aN, cl, cm, cn, C, e0, co int64
	var aO, cp, cq, aj, cr, cs, e1, ak, e2, aP, ct, cu, D, cv, cw, e3 int64
	var cx, cy, e4, al, aQ, cz, E, F, cA, aR, cB, cC, cD, cE, am, aS int64
	var aT, cF, cG, aU, G, cH, aV, cI, cJ, cK, aW, d, aX, e, e5, e6 int64
	var aY, e7, e8, cL, e9, H, cM, i, aZ, fa, fb, fc, q, cN, cO, cP int64
	var a0, r, an, cQ, cR, cS, I, ao, ap, cT, cU, J, cV, cW, a1, aq int64
	var cX, cY, K, L, s, N, a2, cZ, c0, c1, ar, c2, c3, c4, c5, a3 int64
	var c6, c7, O, fd, fe, c8, ff, a4, c9, fg, fh, da, db, dc, dd, de int64
	var df, fi, dg, dh, fj, P, fk, di, a5, dj, dk, as, dl, dm, fl, Q int64
	var fm, dn, a6, do, dp, R, dq, dr, fn, ds, fo, S, dt, du, a7, dv int64
	var dw, dx, at, a8, dy, dz, dA, T, fp, dB, a9, dC, dD, au, dE, dF int64
	var fq, av, fr, ba, dG, dH, U, dI, dJ, fs, dK, dL, ft, aw, bb, dM int64
	var V, W, dN, bc, dO, dP, dQ, dR, ax, bd, be, dS, dT, bf, X, dU int64
	var bg, dV, dW, dX, bh, f, bi, g, fu, fv, bj, fw, fx, dY, fy, Y int64
	var dZ, j, bk, fz, fA, fB, t, d0, d1, d2, bl, u, ay, d3, d4, d5 int64
	var Z, az, aA, d6, d7, aa, d8, d9, bm, aB, ea, eb, ab, ac, v, ad int64
	var bn, ec, ed, ee, aC, ef, eg, eh, ei, bo, ej, ek, ae, fC, fD, el int64
	var fE, bp, em, fF, fG, en, eo, ep, eq, er, es, fH, et, eu, fI int64
	b = Fn322(m, l0)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ew == bq {
		goto o
	}
p:
	base.MemoryCopy(m, b+72, l1, int32(104))
	Fn338(m, b, 0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn341(m, b)
	a = m.M
q:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if eI == 3 {
		goto r
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	return b
a:
	return 0
s:
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	base.MemoryFill(m, b+72, int32(0), int32(104))
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	if ez != 0 {
		goto t
	}
	h = 1
u:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR * h
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS * h
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT * h
	if bR|(bS|bT) != 0 {
		goto v
	}
w:
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if eL == 0 {
		goto x
	}
	c = Fn325(m, l1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	y = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if y < 0 {
		goto y
	}
	if uint64(y) < 1000000 {
		b4 = aJ
		goto z
	}
	bZ = 1000000
	b0 = base.I64_div_u_s(y, bZ)
	b1 = aJ + b0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b1
	b2 = b1
	b3 = y - b0*bZ
A:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b3
	b4 = b2
z:
	eQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	eR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eS + (eR*60+eQ*3600+b4)*h
	Fn341(m, b)
	a = m.M
	eT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	eU = *(*int64)(unsafe.Add(a, uint32(c)+48))
	p = eT + eU*h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	if p == -9999999 {
		goto i
	}
	if p < 0 {
		goto B
	}
	ah = p
C:
	if ah < 1000000 {
		goto i
	}
	b8 = 1000000
	b9 = base.I64_div_u_s(ah, b8)
	eW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9 + eW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah - b9*b8
i:
	z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if z == -9999999 {
		goto d
	}
	if z < 0 {
		goto D
	}
	A = z
E:
	if 60 <= A {
		goto F
	}
	if A == -9999999 {
		goto d
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	B = eZ
G:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if B < 0 {
		goto H
	}
	ai = B
	aN = cg
I:
	if 60 <= ai {
		goto J
	}
	C = aN
K:
	if C < 0 {
		goto L
	}
	aj = C
M:
	if aj < 24 {
		goto d
	}
	cr = 24
	cs = base.I64_div_u_s(aj, cr)
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs + e1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj - cs*cr
d:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if ak <= 0 {
		goto N
	}
	D = ak
O:
	if 13 <= D {
		goto P
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)))
	al = D
	aQ = e4
Q:
	k = b + 8
	l = b + 16
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(aQ == 1970)&base.B2i32(al == 1) == 0 {
		goto R
	}
	c5 = cz - 1
	a3 = c5 + 719468
	if a3 < 0 {
		goto S
	}
	c6 = a3
T:
	c7 = base.I64_div_s(c6, int64(146097))
	O = c7*-146097 + a3
	fd = base.I64_div_u_s(O, int64(36524))
	fe = base.I64_div_u_s(O, int64(146096))
	c8 = 1460
	ff = base.I64_div_u_s(O, c8)
	a4 = fd + O - (fe + ff)
	c9 = base.I64_div_u_s(a4, int64(365))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9 + c7*400
	fg = base.I64_div_u_s(a4, c8)
	fh = base.I64_div_u_s(a4, int64(36500))
	da = O - fg + fh + c9*-365
	db = 5
	dc = 2
	dd = da*db + dc
	de = 153
	df = base.I64_div_u_s(dd, de)
	fi = base.I64_div_u_s(df*de+dc, db)
	*(*int64)(unsafe.Add(a, uint32(l))) = da - fi + 1
	if uint64(dd) < 1530 {
		goto U
	}
	dg = -9
V:
	dh = dg + df
	*(*int64)(unsafe.Add(a, uint32(k))) = dh
	fj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fj + base.I64_extend_i32_u(base.B2i32(dh < 3))
W:
	Fn338(m, b, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn324(m, c)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
X:
	P = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if P == -9999999 {
		goto j
	}
	if P < 0 {
		goto Y
	}
	as = P
Z:
	if as < 1000000 {
		goto j
	}
	dl = 1000000
	dm = base.I64_div_u_s(as, dl)
	fl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dm + fl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as - dm*dl
j:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if Q == -9999999 {
		goto e
	}
	if Q < 0 {
		goto aa
	}
	R = Q
ab:
	if 60 <= R {
		goto ac
	}
	if R == -9999999 {
		goto e
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	S = fo
ad:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if S < 0 {
		goto ae
	}
	at = S
	a8 = dt
af:
	if 60 <= at {
		goto ag
	}
	T = a8
ah:
	if T < 0 {
		goto ai
	}
	au = T
aj:
	if au < 24 {
		goto e
	}
	dE = 24
	dF = base.I64_div_u_s(au, dE)
	fq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dF + fq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au - dF*dE
e:
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if av <= 0 {
		goto ak
	}
	U = av
al:
	if 13 <= U {
		goto am
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)))
	aw = U
	bb = ft
an:
	n = b + 8
	o = b + 16
	dM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(bb == 1970)&base.B2i32(aw == 1) == 0 {
		goto ao
	}
	ei = dM - 1
	bo = ei + 719468
	if bo < 0 {
		goto ap
	}
	ej = bo
aq:
	ek = base.I64_div_s(ej, int64(146097))
	ae = ek*-146097 + bo
	fC = base.I64_div_u_s(ae, int64(36524))
	fD = base.I64_div_u_s(ae, int64(146096))
	el = 1460
	fE = base.I64_div_u_s(ae, el)
	bp = fC + ae - (fD + fE)
	em = base.I64_div_u_s(bp, int64(365))
	*(*int64)(unsafe.Add(a, uint32(b))) = em + ek*400
	fF = base.I64_div_u_s(bp, el)
	fG = base.I64_div_u_s(bp, int64(36500))
	en = ae - fF + fG + em*-365
	eo = 5
	ep = 2
	eq = en*eo + ep
	er = 153
	es = base.I64_div_u_s(eq, er)
	fH = base.I64_div_u_s(es*er+ep, eo)
	*(*int64)(unsafe.Add(a, uint32(o))) = en - fH + 1
	if uint64(eq) < 1530 {
		goto ar
	}
	et = -9
as:
	eu = et + es
	*(*int64)(unsafe.Add(a, uint32(n))) = eu
	fI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fI + base.I64_extend_i32_u(base.B2i32(eu < 3))
at:
	goto q
o:
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if ex == 0 {
		goto s
	}
	goto p
t:
	h = -1
	goto u
v:
	Fn338(m, b, 0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto w
x:
	eM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP + (eN*60+eM*3600+eO)*h
	Fn341(m, b)
	a = m.M
	goto X
y:
	bU = -1
	bV = y ^ bU
	bW = 1000000
	bX = base.I64_div_u_s(bV, bW)
	bY = aJ + (bX ^ bU)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bY
	b2 = bY
	b3 = bX*bW - bV + 999999
	goto A
B:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	b5 = -1
	aK = 1000000
	b6 = base.I64_div_u_s(p^b5, aK)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eV + (b6 ^ b5)
	b7 = p + b6*aK + aK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	ah = b7
	goto C
D:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ca = -1
	aL = 60
	cb = base.I64_div_u_s(z^ca, aL)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eX + (cb ^ ca)
	cc = z + cb*aL + aL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	A = cc
	goto E
F:
	cd = 60
	ce = base.I64_div_u_s(A, cd)
	eY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cf = ce + eY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A - ce*cd
	B = cf
	goto G
H:
	ch = -1
	aM = 60
	ci = base.I64_div_u_s(B^ch, aM)
	cj = cg + (ci ^ ch)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = B + ci*aM + aM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ck
	ai = ck
	aN = cj
	goto I
J:
	cl = 60
	cm = base.I64_div_u_s(ai, cl)
	cn = aN + cm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai - cm*cl
	C = cn
	goto K
L:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	co = -1
	aO = 24
	cp = base.I64_div_u_s(C^co, aO)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e0 + (cp ^ co)
	cq = C + cp*aO + aO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cq
	aj = cq
	goto M
N:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)))
	aP = 12
	ct = base.I64_div_s(0-ak, aP)
	*(*int64)(unsafe.Add(a, uint32(b))) = e2 + (ct ^ -1)
	cu = ak + ct*aP + aP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	D = cu
	goto O
P:
	cv = 12
	cw = base.I64_div_u_s(D, cv)
	e3 = *(*int64)(unsafe.Add(a, uint32(b)))
	cx = cw + e3
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	cy = D - cw*cv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	al = cy
	aQ = cx
	goto Q
R:
	E = al
	F = cz
	cA = al
	aR = aQ
au:
	if uint64(F-146097) <= 18446744073709259422 {
		goto av
	}
	am = F
	aS = aR
aw:
	if E <= 0 {
		goto ax
	}
	G = E
	cH = cA
	aV = aS
ay:
	if 13 <= G {
		goto az
	}
	d = G
	aX = cH
	e = aV
aA:
	if e&3 != 0 {
		af = 9748688
		goto k
	}
	e5 = base.I64_rem_s(e, int64(100))
	if e5 != 0 {
		af = 9748624
		goto k
	}
	e6 = base.I64_rem_s(e, int64(400))
	if e6 == 0 {
		goto aB
	}
	br = 9748688
aC:
	af = br
k:
	if 0 < am {
		goto aD
	}
	if d <= 0 {
		N = aX
		goto aE
	}
	bs = base.I32_wrap_i64(d)
	eC = base.B2i32(d == 1)
	if d == 1 {
		goto aF
	}
	bt = bs - 1
aG:
	aY = e - base.I64_extend_i32_u(eC)
	if aY&3 == 0 {
		goto aH
	}
	bx = 9748688
aI:
	cL = d - 1
	*(*int64)(unsafe.Add(a, uint32(k))) = cL
	e9 = int64(*(*int32)(unsafe.Add(a, uint32(bx+bt<<2))))
	H = am + e9
	*(*int64)(unsafe.Add(a, uint32(l))) = H
	if H <= 0 {
		goto aJ
	}
	cP = H
	a0 = cL
aK:
	r = a0
	an = cP
	cQ = a0
	bB = 1
aL:
	bC = base.I32_wrap_i64(r)
	cR = int64(*(*int32)(unsafe.Add(a, uint32(af+bC<<2))))
	if an <= cR {
		K = r
		L = an
		s = cQ
		w = bB
		goto b
	}
	cS = r + 1
	*(*int64)(unsafe.Add(a, uint32(k))) = cS
	I = an - cR
	*(*int64)(unsafe.Add(a, uint32(l))) = I
	bD = 1
	if I <= 0 {
		a1 = I
		aq = cS
		goto f
	}
	if 11 < r {
		cX = I
		goto aM
	}
	ao = r
	ap = I
	aF = af + bC<<2 + 4
aN:
	cT = int64(*(*int32)(unsafe.Add(a, uint32(aF))))
	if ap <= cT {
		goto aO
	}
	cU = ao + 2
	*(*int64)(unsafe.Add(a, uint32(k))) = cU
	J = ap - cT
	*(*int64)(unsafe.Add(a, uint32(l))) = J
	if J <= 0 {
		a1 = J
		aq = cU
		goto f
	}
	cV = ao + 1
	if cV <= 11 {
		ao = cV
		ap = J
		aF = aF + 4
		goto aN
	}
	cX = J
aM:
	cY = 13
	K = cY
	L = cX
	s = cY
	w = bD
b:
	if w != 0 {
		E = K
		F = L
		cA = s
		aR = e
		goto au
	}
	N = s
aE:
	if N <= 0 {
		goto aP
	}
	ar = N
	c2 = e
aQ:
	if 13 <= ar {
		goto aR
	}
aS:
	goto W
av:
	cB = 146097
	cC = base.I64_div_s(F, cB)
	cD = F - cC*cB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cD
	cE = aR + cC*400
	*(*int64)(unsafe.Add(a, uint32(b))) = cE
	am = cD
	aS = cE
	goto aw
ax:
	aT = 12
	cF = base.I64_div_s(0-E, aT)
	cG = aS + (cF ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	aU = E + cF*aT + aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	G = aU
	cH = aU
	aV = cG
	goto ay
az:
	cI = 12
	cJ = base.I64_div_u_s(G, cI)
	cK = aV + cJ
	*(*int64)(unsafe.Add(a, uint32(b))) = cK
	aW = G - cJ*cI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	d = aW
	aX = aW
	e = cK
	goto aA
aB:
	br = 9748624
	goto aC
f:
	K = aq
	L = a1
	s = aq
	w = bD
	goto b
aO:
	a1 = ap
	aq = ao + 1
	goto f
aT:
	*(*int64)(unsafe.Add(a, uint32(l))) = q
	*(*int64)(unsafe.Add(a, uint32(k))) = cO + 1
	cW = 0
	K = cW
	L = q
	s = cW
	w = by
	goto b
aD:
	r = d
	an = am
	cQ = aX
	bB = 0
	goto aL
aF:
	bt = 12
	goto aG
aH:
	bu = 9748624
	e7 = base.I64_rem_s(aY, int64(400))
	if e7 == 0 {
		goto aU
	}
	bv = 9748688
aV:
	e8 = base.I64_rem_s(aY, int64(100))
	if e8 != 0 {
		goto aW
	}
	bw = bv
aX:
	bx = bw
	goto aI
aU:
	bv = bu
	goto aV
aW:
	bw = bu
	goto aX
aJ:
	by = 1
	if d == 1 {
		goto aY
	}
	cM = H
	i = d - 2
	aD = bs - 2
aZ:
	eD = base.B2i32(i == 0)
	if i == 0 {
		goto a0
	}
	bz = aD
a1:
	aZ = e - base.I64_extend_i32_u(eD)
	if aZ&3 == 0 {
		goto a2
	}
a3:
	aE = 9748688
l:
	fc = int64(*(*int32)(unsafe.Add(a, uint32(aE+bz<<2))))
	q = cM + fc
	if q <= 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = i
	*(*int64)(unsafe.Add(a, uint32(l))) = q
	cP = q
	a0 = i
	goto aK
aY:
	K = 0
	L = H
	s = 0
	w = by
	goto b
a0:
	bz = 12
	goto a1
a2:
	fa = base.I64_rem_s(aZ, int64(400))
	bA = 9748624
	fb = base.I64_rem_s(aZ, int64(100))
	if fb != 0 {
		aE = bA
		goto l
	}
	if fa == 0 {
		aE = bA
		goto l
	}
	goto a3
a4:
	cN = 1
	cO = i - cN
	if i+cN < 2 {
		goto aT
	}
	cM = q
	i = cO
	aD = aD - 1
	goto aZ
aP:
	a2 = 12
	cZ = base.I64_div_s(0-N, a2)
	c0 = e + (cZ ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	c1 = N + cZ*a2 + a2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	ar = c1
	c2 = c0
	goto aQ
aR:
	c3 = 12
	c4 = base.I64_div_u_s(ar, c3)
	*(*int64)(unsafe.Add(a, uint32(b))) = c2 + c4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar - c4*c3
	goto aS
S:
	c6 = c5 + 573372
	goto T
U:
	dg = 3
	goto V
Y:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	di = -1
	a5 = 1000000
	dj = base.I64_div_u_s(P^di, a5)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fk + (dj ^ di)
	dk = P + dj*a5 + a5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	as = dk
	goto Z
aa:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	dn = -1
	a6 = 60
	do = base.I64_div_u_s(Q^dn, a6)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fm + (do ^ dn)
	dp = Q + do*a6 + a6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dp
	R = dp
	goto ab
ac:
	dq = 60
	dr = base.I64_div_u_s(R, dq)
	fn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ds = dr + fn
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R - dr*dq
	S = ds
	goto ad
ae:
	du = -1
	a7 = 60
	dv = base.I64_div_u_s(S^du, a7)
	dw = dt + (dv ^ du)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dw
	dx = S + dv*a7 + a7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	at = dx
	a8 = dw
	goto af
ag:
	dy = 60
	dz = base.I64_div_u_s(at, dy)
	dA = a8 + dz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at - dz*dy
	T = dA
	goto ah
ai:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dB = -1
	a9 = 24
	dC = base.I64_div_u_s(T^dB, a9)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp + (dC ^ dB)
	dD = T + dC*a9 + a9
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dD
	au = dD
	goto aj
ak:
	fr = *(*int64)(unsafe.Add(a, uint32(b)))
	ba = 12
	dG = base.I64_div_s(0-av, ba)
	*(*int64)(unsafe.Add(a, uint32(b))) = fr + (dG ^ -1)
	dH = av + dG*ba + ba
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dH
	U = dH
	goto al
am:
	dI = 12
	dJ = base.I64_div_u_s(U, dI)
	fs = *(*int64)(unsafe.Add(a, uint32(b)))
	dK = dJ + fs
	*(*int64)(unsafe.Add(a, uint32(b))) = dK
	dL = U - dJ*dI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dL
	aw = dL
	bb = dK
	goto an
ao:
	V = aw
	W = dM
	dN = aw
	bc = bb
a5:
	if uint64(W-146097) <= 18446744073709259422 {
		goto a6
	}
	ax = W
	bd = bc
a7:
	if V <= 0 {
		goto a8
	}
	X = V
	dU = dN
	bg = bd
a9:
	if 13 <= X {
		goto ba
	}
	f = X
	bi = dU
	g = bg
bb:
	if g&3 != 0 {
		ag = 9748688
		goto m
	}
	fu = base.I64_rem_s(g, int64(100))
	if fu != 0 {
		ag = 9748624
		goto m
	}
	fv = base.I64_rem_s(g, int64(400))
	if fv == 0 {
		goto bc
	}
	bE = 9748688
bd:
	ag = bE
m:
	if 0 < ax {
		goto be
	}
	if f <= 0 {
		ad = bi
		goto bf
	}
	bF = base.I32_wrap_i64(f)
	eG = base.B2i32(f == 1)
	if f == 1 {
		goto bg
	}
	bG = bF - 1
bh:
	bj = g - base.I64_extend_i32_u(eG)
	if bj&3 == 0 {
		goto bi
	}
	bK = 9748688
bj:
	dY = f - 1
	*(*int64)(unsafe.Add(a, uint32(n))) = dY
	fy = int64(*(*int32)(unsafe.Add(a, uint32(bK+bG<<2))))
	Y = ax + fy
	*(*int64)(unsafe.Add(a, uint32(o))) = Y
	if Y <= 0 {
		goto bk
	}
	d2 = Y
	bl = dY
bl:
	u = bl
	ay = d2
	d3 = bl
	bO = 1
bm:
	bP = base.I32_wrap_i64(u)
	d4 = int64(*(*int32)(unsafe.Add(a, uint32(ag+bP<<2))))
	if ay <= d4 {
		ab = u
		ac = ay
		v = d3
		x = bO
		goto c
	}
	d5 = u + 1
	*(*int64)(unsafe.Add(a, uint32(n))) = d5
	Z = ay - d4
	*(*int64)(unsafe.Add(a, uint32(o))) = Z
	bQ = 1
	if Z <= 0 {
		bm = Z
		aB = d5
		goto g
	}
	if 11 < u {
		ea = Z
		goto bn
	}
	az = u
	aA = Z
	aI = ag + bP<<2 + 4
bo:
	d6 = int64(*(*int32)(unsafe.Add(a, uint32(aI))))
	if aA <= d6 {
		goto bp
	}
	d7 = az + 2
	*(*int64)(unsafe.Add(a, uint32(n))) = d7
	aa = aA - d6
	*(*int64)(unsafe.Add(a, uint32(o))) = aa
	if aa <= 0 {
		bm = aa
		aB = d7
		goto g
	}
	d8 = az + 1
	if d8 <= 11 {
		az = d8
		aA = aa
		aI = aI + 4
		goto bo
	}
	ea = aa
bn:
	eb = 13
	ab = eb
	ac = ea
	v = eb
	x = bQ
c:
	if x != 0 {
		V = ab
		W = ac
		dN = v
		bc = g
		goto a5
	}
	ad = v
bf:
	if ad <= 0 {
		goto bq
	}
	aC = ad
	ef = g
br:
	if 13 <= aC {
		goto bs
	}
bt:
	goto at
a6:
	dO = 146097
	dP = base.I64_div_s(W, dO)
	dQ = W - dP*dO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dQ
	dR = bc + dP*400
	*(*int64)(unsafe.Add(a, uint32(b))) = dR
	ax = dQ
	bd = dR
	goto a7
a8:
	be = 12
	dS = base.I64_div_s(0-V, be)
	dT = bd + (dS ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = dT
	bf = V + dS*be + be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	X = bf
	dU = bf
	bg = dT
	goto a9
ba:
	dV = 12
	dW = base.I64_div_u_s(X, dV)
	dX = bg + dW
	*(*int64)(unsafe.Add(a, uint32(b))) = dX
	bh = X - dW*dV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	f = bh
	bi = bh
	g = dX
	goto bb
bc:
	bE = 9748624
	goto bd
g:
	ab = aB
	ac = bm
	v = aB
	x = bQ
	goto c
bp:
	bm = aA
	aB = az + 1
	goto g
bu:
	*(*int64)(unsafe.Add(a, uint32(o))) = t
	*(*int64)(unsafe.Add(a, uint32(n))) = d1 + 1
	d9 = 0
	ab = d9
	ac = t
	v = d9
	x = bL
	goto c
be:
	u = f
	ay = ax
	d3 = bi
	bO = 0
	goto bm
bg:
	bG = 12
	goto bh
bi:
	bH = 9748624
	fw = base.I64_rem_s(bj, int64(400))
	if fw == 0 {
		goto bv
	}
	bI = 9748688
bw:
	fx = base.I64_rem_s(bj, int64(100))
	if fx != 0 {
		goto bx
	}
	bJ = bI
by:
	bK = bJ
	goto bj
bv:
	bI = bH
	goto bw
bx:
	bJ = bH
	goto by
bk:
	bL = 1
	if f == 1 {
		goto bz
	}
	dZ = Y
	j = f - 2
	aG = bF - 2
bA:
	eH = base.B2i32(j == 0)
	if j == 0 {
		goto bB
	}
	bM = aG
bC:
	bk = g - base.I64_extend_i32_u(eH)
	if bk&3 == 0 {
		goto bD
	}
bE:
	aH = 9748688
n:
	fB = int64(*(*int32)(unsafe.Add(a, uint32(aH+bM<<2))))
	t = dZ + fB
	if t <= 0 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = j
	*(*int64)(unsafe.Add(a, uint32(o))) = t
	d2 = t
	bl = j
	goto bl
bz:
	ab = 0
	ac = Y
	v = 0
	x = bL
	goto c
bB:
	bM = 12
	goto bC
bD:
	fz = base.I64_rem_s(bk, int64(400))
	bN = 9748624
	fA = base.I64_rem_s(bk, int64(100))
	if fA != 0 {
		aH = bN
		goto n
	}
	if fz == 0 {
		aH = bN
		goto n
	}
	goto bE
bF:
	d0 = 1
	d1 = j - d0
	if j+d0 < 2 {
		goto bu
	}
	dZ = t
	j = d1
	aG = aG - 1
	goto bA
bq:
	bn = 12
	ec = base.I64_div_s(0-ad, bn)
	ed = g + (ec ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = ed
	ee = ad + ec*bn + bn
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ee
	aC = ee
	ef = ed
	goto br
bs:
	eg = 12
	eh = base.I64_div_u_s(aC, eg)
	*(*int64)(unsafe.Add(a, uint32(b))) = ef + eh
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC - eh*eg
	goto bt
ap:
	ej = ei + 573372
	goto aq
ar:
	et = 3
	goto as
r:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn344(m, b, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn366(m *base.Module, l0 int32) {
	a := m.M
	var aS, aT, b, aU, q, aV, aW, aX, Q, R, aY, aZ, a0, a1, k, l int32
	var n, e, S, T, U, V, W, X, s, Y, Z, t, aa, ab, u, ac int32
	var ad, ae, af, v, w, x, y, ag, ah, z, ai, aj, ak, c, al, A int32
	var am, a2, a3, a4, a5, a6, a7, an, B, C, ao, a8, f, a9, ba, bb int32
	var bc, o, p, g, ap, aq, ar, as, at, au, D, av, aw, E, ax, ay int32
	var F, az, aA, aB, aC, G, H, I, J, aD, aE, K, aF, aG, aH, d int32
	var aI, L, aJ, bd, be, bf, bg, bh, bi, aK, N, O, aL, bj, h, bk int32
	var bl, bm, bn, aM, bo, bp, bq, br, bs, bt, bu, bv, aN, bw, P, r int32
	var j, bx, aO, aP, aQ, by, aR, bz, bA, bB, bC, bD, i, bE int32
	_, _, _ = bb, bm, bz
	aS = m.G0
	m.G0 = aS - 32
	aT = m.G0
	if aT < 0 {
		goto o
	}
	if l0 != 0 {
		goto p
	}
q:
	bE = m.G0
	m.G0 = bE + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b = l0
r:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU != 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch a1 - 2 {
	case 0:
		goto t
	case 1, 8, 12, 14, 16:
		goto f
	default:
	case 3, 10:
		goto d
	case 15:
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn366(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn366(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12449(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if r != 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bC != 9 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
k:
	Fn368(m, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	i = aN
e:
	if i != 0 {
		b = i
		goto r
	}
	goto q
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12449(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aW != 1 {
		i = q
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if Q == 0 {
		i = q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 0 {
		goto y
	}
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12481(m, aZ, b)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		i = q
		goto e
	}
a:
	return
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(R)+24)))
	if aY&254 != 0 {
		i = q
		goto e
	}
	goto z
f:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn366(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
t:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aM == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bo != 2 {
		goto f
	}
	Fn12556(m, aM, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto f
u:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = 0
	if l == e {
		f = e
		goto b
	}
	if n == 0 {
		f = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if S == 0 {
		f = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	U = base.I32_rotl(T, int32(15))
	V = T ^ 15104
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W != 0 {
		goto A
	}
	u = V
	ac = U
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = u * 81
	af = 7
	v = 5
	w = base.I32_rotl(ae+base.I32_rotl(ac+u*9, af)*v, af) * v
	x = w ^ ae + base.I32_rotl(w, int32(14))
	y = x ^ w + base.I32_rotl(x, int32(26))
	ag = y ^ x + base.I32_rotl(y, v)
	ah = ag ^ y + base.I32_rotl(ag, int32(24))
	z = S - 1
	ai = ah & z
	aj = ad + ai*20
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		f = e
		goto b
	}
	c = aj
	al = ak
	A = 0
C:
	if al != ah|-2147483648 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if a2 == 0 {
		goto h
	}
	if n != am {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 == 0 {
		goto l
	}
h:
	a5 = Fn27948(m, am, n)
	a = m.M
	if a5 != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 0 {
		goto l
	}
g:
	an = A + (ai + 1)
	if an&z != 0 {
		goto D
	}
	B = ad
E:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		f = e
		goto b
	}
	ao = A + 1
	if uint32(ao) <= uint32((an-C)&z) {
		c = B
		al = C
		A = ao
		goto C
	}
	f = e
b:
	if f == b {
		goto F
	}
G:
	o = *(*int32)(unsafe.Add(a, uint32(k)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = 0
	if o == g {
		h = g
		goto c
	}
	if p == 0 {
		h = g
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ap == 0 {
		h = g
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ar = base.I32_rotl(aq, int32(15))
	as = aq ^ 15104
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if at != 0 {
		goto H
	}
	F = as
	az = ar
I:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = F * 81
	aC = 7
	G = 5
	H = base.I32_rotl(aB+base.I32_rotl(az+F*9, aC)*G, aC) * G
	I = H ^ aB + base.I32_rotl(H, int32(14))
	J = I ^ H + base.I32_rotl(I, int32(26))
	aD = J ^ I + base.I32_rotl(J, G)
	aE = aD ^ J + base.I32_rotl(aD, int32(24))
	K = ap - 1
	aF = aE & K
	aG = aA + aF*20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		h = g
		goto c
	}
	d = aG
	aI = aH
	L = 0
J:
	if aI != aE|-2147483648 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bd == 0 {
		goto j
	}
	if p != aJ {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be != 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bf == 0 {
		goto m
	}
j:
	bg = Fn27948(m, aJ, p)
	a = m.M
	if bg != 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh != 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bi == 0 {
		goto m
	}
i:
	aK = L + (aF + 1)
	if aK&K != 0 {
		goto K
	}
	N = aA
L:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		h = g
		goto c
	}
	aL = L + 1
	if uint32(aL) <= uint32((aK-O)&K) {
		d = N
		aI = O
		L = aL
		goto J
	}
	h = g
c:
	if h != b {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = Fn12238(m, bk, bl, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
A:
	X = W
	s = n + 1
	Y = V
	Z = U
M:
	t = (Y + X&255) * 9
	aa = base.I32_rotl(t+Z, int32(7)) * 5
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ab != 0 {
		X = ab
		s = s + 1
		Y = t
		Z = aa
		goto M
	}
	u = t
	ac = aa
	goto B
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = a8
	goto b
l:
	goto N
D:
	B = c + 20
	goto E
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = Fn12238(m, a9, ba, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto G
H:
	au = at
	D = p + 1
	av = as
	aw = ar
O:
	E = (av + au&255) * 9
	ax = base.I32_rotl(E+aw, int32(7)) * 5
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ay != 0 {
		au = ay
		D = D + 1
		av = E
		aw = ax
		goto O
	}
	F = E
	az = ax
	goto I
P:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = bj
	goto c
m:
	goto P
K:
	N = d + 20
	goto L
v:
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	if j == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = bx - 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aO
	if aO != 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP != 0 {
		goto Q
	}
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aQ != 0 {
		goto S
	}
T:
	Fn9438(m, j)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
n:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aR == 0 {
		goto k
	}
	bz = Fn367(m, aR)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	Fn368(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	i = aN
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	goto T
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto x
}
func Fn449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, g, I, q, J, e, h, i, r, s, t int32
	var K, n, L, o, N, u, O, v, w, P, d, x, Q, j, R, S int32
	var y, T, p, U, V, z, A, c, f, W, B, X, Y, Z, aa, k int32
	var ab, C, l, ac, ad int32
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	F = Fn9560(m, E, 8580241, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn9485(m, H+1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = J
	h = g
	i = 0
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch r {
	case 0:
		goto g
	default:
	case 10, 13:
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(r)
	s = 1
	e = e + s
	h = h + s
	goto d
b:
	m.G0 = b + 16
	return
a:
	return
c:
	if g != 0 {
		goto i
	}
e:
	if l == 0 {
		goto b
	}
	Fn14205(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	if q == i {
		goto k
	}
	o = Fn16957(m, g, q-i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(V)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	if 2 <= uint32(c) {
		goto m
	}
	if c == 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[0])))
	k = aa
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ab&64 != 0 {
		goto o
	}
	C = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	l = o
	goto c
g:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
	goto j
h:
	t = 1
	e = e + t
	i = i + t
	goto d
k:
	n = 0
	Fn8924(m, n, 2, 9128722, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = n
	goto c
l:
	u = Fn14949(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != 0 {
		goto q
	}
r:
	p = 0
	Fn8924(m, p, 2, 9128699, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = p
	goto c
q:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if v == 0 {
		goto s
	}
	d = v
t:
	x = u
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	j = base.I32_rem_s(Q+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = j
	R = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if R == j {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d+j<<2))) = x
	y = Fn14949(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 0 {
		x = y
		goto u
	}
	goto r
s:
	w = Fn9514(m, 1, 72)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = w
	d = w
	goto t
v:
	S = base.I32_rem_s(base.I32_extend8_s(j+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = S
	goto w
m:
	f = Fn9488(m, c, 1, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	B = f + 16
	if c != 0 {
		goto x
	}
y:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+B))) = uint8(X)
	k = f
	goto f
x:
	base.MemoryCopy(m, B, A, c)
	goto y
n:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	k = Y
	goto f
o:
	C = 6
	goto p
i:
	Fn9438(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn451(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, Q, g, R, c, w, p, b, h, S, x, T, q, r, y int32
	var z, A, i, B, j, C, U, V, D, W, E, X, F, Y, Z, aa int32
	var G, k, d, s, t, ab, ac, H, ad, ae, I, l, J, K, L, af int32
	var ag, e, f, u, ah, N, ai, v, aj, ak, O, P, al int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto h
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 8 {
		goto i
	}
	D = w
j:
	if D&255 == 6 {
		goto k
	}
	E = Fn9542(m, c, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if E != 0 {
		G = E
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if F == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn9525(m, 5, 1, Z+16, 0, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
h:
	Fn9524(m, 1, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return
	}
a:
	return
c:
	s = 0
	if o == 1 {
		goto m
	}
	t = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 6 {
		goto n
	}
	H = Fn9542(m, t, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if H != 0 {
		I = H
		goto f
	}
	Fn9525(m, 9, 2, 0, 4, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
e:
	k = 0
	d = G
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	if b == 0 {
		k = p
		d = n
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if h == b {
		k = p
		d = n
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if S&1 != 0 {
		goto o
	}
	A = h
p:
	i = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(i == b)
	if i == b {
		j = B
		goto d
	}
	if i != 0 {
		A = i
		goto p
	}
	j = B
d:
	C = j
q:
	if C != 0 {
		goto r
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	D = V
	goto j
o:
	x = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if x == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+288))
	q = T
	r = x - 1
t:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = base.B2i32(y == b)
	if y == b {
		j = z
		goto d
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto t
	}
	j = z
	goto d
s:
	C = 0
	goto q
r:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	k = U
	d = n
	goto c
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	G = W
	goto e
l:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
b:
	u = Fn516(m, k, d, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u == 0 {
		goto u
	}
	v = Fn518(m, u, f, e, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if v != 0 {
		goto v
	}
	P = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	if d != 0 {
		goto x
	}
g:
	return
m:
	e = s
	f = 9200985
	goto b
f:
	l = I + 16
	if o != 3 {
		e = s
		f = l
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 3 {
		goto y
	}
	if J == 2 {
		e = s
		f = l
		goto b
	}
	K = l0 + 80
	L = Fn9545(m, K, 3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if L == 2 {
		goto z
	}
	e = base.B2i32(L != 0)
	f = l
	goto b
n:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	I = ac
	goto f
y:
	e = 1
	f = l
	goto b
z:
	Fn9525(m, 9, 3, 0, 2, K)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
u:
	N = 0
	Fn8924(m, N, 2, 8897616, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ak&64 != 0 {
		goto A
	}
	O = 262
B:
	P = O
	goto w
A:
	O = 6
	goto B
x:
	Fn17028(m, u)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, b, v, w, x, o, y, p, z, f, U, A, B, h, C, D int32
	var E, g, V, W, X, Y, Z, aa, ab, F, G, H, ac, I, ad, ae int32
	var c, af, i, J, q, r, K, s, ag, L, N, j, O, t, ah, P int32
	var ai, aj, ak, Q, R, al, S, am, an, d, ao, k, T, u, l, n int32
	var ap, aq int64
	e = 0
	if l1 == e {
		n = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 0 {
		n = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v == 0 {
		goto d
	}
	w = 2
	x = l5 & w
	if x != 0 {
		goto e
	}
	o = l5 << 1 & w
f:
	y = v
	p = 1
	z = e
g:
	f = Fn9145(m, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A == 0 {
		goto h
	}
	B = A
	h = 0
	C = p
i:
	D = B - h
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(D) < uint32(E) {
		goto j
	}
	g = E
k:
	if g != 0 {
		goto l
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(base.B2i32(o != 0))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	X = Fn13281(m, b, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	F = g + h - aa
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(H) < uint32(G) {
		goto o
	}
	q = C
p:
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(F) < uint32(r) {
		B = r
		h = F
		C = q
		goto i
	}
	K = r
	s = q
q:
	Fn9147(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = K + z
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N != 0 {
		y = N
		p = s
		z = L
		goto g
	}
	j = s
	O = L
	t = x
r:
	if t == 0 {
		goto s
	}
t:
	P = j
u:
	ai = Fn13281(m, b, t+2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(ak)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(R) < uint32(Q) {
		goto v
	}
	u = P
w:
	if ai == 0 {
		P = u
		goto u
	}
	l = u
c:
	if l4 == 0 {
		n = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	n = l
b:
	return n
d:
	j = 1
	O = e
	t = l5 & 2
	goto r
e:
	o = 3
	goto f
a:
	return 0
h:
	K = 0
	s = p
	goto q
j:
	g = D
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, V, W+h, g)
	goto m
n:
	Fn9147(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	I = G - H
	ad = Fn9495(m, ac, I)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = Fn9144(m, l0, ad, I, 1, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c != i {
		goto x
	}
y:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ap
	q = 2
	goto p
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if i != 0 {
		goto z
	}
	J = l3
A:
	*(*int32)(unsafe.Add(a, uint32(J))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto y
z:
	J = i
	goto A
s:
	if l5&1 == 0 {
		l = j
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+77)))
	if ah != 0 {
		l = j
		goto c
	}
	goto t
v:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	S = Q - R
	am = Fn9495(m, al, S)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = Fn9144(m, l0, am, S, 1, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d != k {
		goto B
	}
C:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aq
	u = 2
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	if k != 0 {
		goto D
	}
	T = l3
E:
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	goto C
D:
	T = k
	goto E
}
func Fn871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, v, aw, j, ax, w, ay, az, aA, aB, H, aC, k, e, aD int32
	var x, l, aE, I, aF, y, z, J, K, L, n, N, o, O, aG, aH int32
	var A, aI, aJ, aK, B, P, Q, aL, C, aM, R, aN, aO, aP, aQ, p int32
	var D, aR, aS, S, aT, q, T, aU, aV, f, aW, aX, g, aY, E, aZ int32
	var U, r, F, a0, V, a1, a2, W, s, X, a3, h, i, Y, a4, G int32
	var Z, aa, a5, ab, a6, ac, ad, ae, t, af, u, ag, ah, ai, aj, ak int32
	var al, c, d, am, an, ao, ap, aq, ar, as, at int32
	var au, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	av = m.G0
	b = av - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(v) {
		goto j
	}
	if v == 0 {
		C = 1
		goto c
	}
	w = l0 + 48
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay == 4 {
		goto k
	}
	aA = Fn9548(m, w, b+12, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto h
	}
	H = 0
	Fn9525(m, 9, 1, H, H, w)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
j:
	Fn9524(m, 0, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	return
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	R = 8
	aN = *(*int32)(unsafe.Add(a, uint32(aM-R)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = Fn903(m, aN, aO, C, b+R)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if D == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	S = aR + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S+D-1))))
	if aT != 0 {
		goto d
	}
	q = D - 1
l:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = q
	T = q - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(T+S))))
	if aU != 0 {
		goto d
	}
	if q != 0 {
		q = T
		goto l
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = Fn9485(m, (aW-int32(uint32(aX^-1)>>30)&1)<<4 - -64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(g))) = au
	E = g + 16
	Fn11593(m, E, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = U
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if r == U {
		goto e
	}
	F = g + 48
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if a0&2 == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if V == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+V)))
	W = a2
m:
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	X = s + r<<4
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a3 != 1 {
		goto n
	}
	ae = r & 3
	if ae != 0 {
		goto o
	}
	ak = F
	al = s
p:
	if uint32((r-1)&268435455) < 3 {
		goto e
	}
	c = ak
	d = al
q:
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	am = 24
	bb = *(*int64)(unsafe.Add(a, uint32(d+am)))
	*(*int64)(unsafe.Add(a, uint32(c+am))) = bb
	an = 16
	bc = *(*int64)(unsafe.Add(a, uint32(d+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bc
	ao = 40
	bd = *(*int64)(unsafe.Add(a, uint32(d+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bd
	ap = 32
	be = *(*int64)(unsafe.Add(a, uint32(d+ap)))
	*(*int64)(unsafe.Add(a, uint32(c+ap))) = be
	aq = 48
	bf = *(*int64)(unsafe.Add(a, uint32(d+aq)))
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = bf
	ar = 56
	bg = *(*int64)(unsafe.Add(a, uint32(d+ar)))
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = bg
	as = -64
	at = d - as
	if at != X {
		c = c - as
		d = at
		goto q
	}
e:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
h:
	if v != 2 {
		C = 1
		goto c
	}
	k = l0 - -64
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aD == 8 {
		goto r
	}
	A = e
s:
	if A == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9525(m, 3, 2, aJ+16, 0, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
k:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	goto h
f:
	P = 8
	Q = *(*int32)(unsafe.Add(a, uint32(B-P)))
	if uint32(Q-1) < uint32(P) {
		C = Q
		goto c
	}
	Fn9533(m, 2, 8853362, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		B = x
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if l == e {
		B = x
		goto f
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aE&1 != 0 {
		goto u
	}
	L = l
v:
	n = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(n == e)
	if n == e {
		o = N
		goto g
	}
	if n != 0 {
		L = n
		goto v
	}
	o = N
g:
	O = o
w:
	if O != 0 {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	A = aH
	goto s
u:
	I = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if I == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+288))
	y = aF
	z = I - 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	K = base.B2i32(J == e)
	if J == e {
		o = K
		goto g
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto z
	}
	o = K
	goto g
y:
	O = 0
	goto w
x:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	B = aG
	goto f
t:
	Fn9525(m, 9, 2, 0, 18, k)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
i:
	W = f + 32
	goto m
n:
	h = F
	i = s
A:
	Y = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(i+Y)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = 8
	aa = *(*int32)(unsafe.Add(a, uint32(i+Z)))
	*(*int32)(unsafe.Add(a, uint32(h+Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(h+Y))) = a4
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if aa&65280 != 0 {
		goto B
	}
C:
	ab = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(i+ab)))
	*(*int32)(unsafe.Add(a, uint32(h+ab))) = a6
	ac = 16
	ad = i + ac
	if ad != X {
		h = h + ac
		i = ad
		goto A
	}
	goto e
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a5 + 1
	goto C
o:
	t = F
	af = ae
	u = s
D:
	a7 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(t))) = a8
	ag = 16
	ah = t + ag
	ai = u + ag
	aj = af - 1
	if aj != 0 {
		t = ah
		af = aj
		u = ai
		goto D
	}
	ak = ah
	al = ai
	goto p
}
func Fn1478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, z, b, l, A, B, c, C, i, j, D, d, E, F, q, k int32
	var r, e, G, h, s, t, H, u, I, v, n, w, o, x, y, f int32
	var J, K, L, N, O, p, P, Q, R int32
	g = 0
	z = m.G0
	b = z - 192
	m.G0 = b
	l = Fn1479(m, b+24, b, l2, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	B = m.G0
	c = B - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = C
	j = g
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn2963(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	if j != 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if F == 1 {
		goto i
	}
j:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == k {
		f = g
		goto b
	}
	e = r
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G == 1 {
		goto k
	}
l:
	if e == l0 {
		f = g
		goto b
	}
	o = e
m:
	x = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if x != 0 {
		e = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l0 {
		o = y
		goto m
	}
	f = g
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2961(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2961(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = c + 48
	switch f {
	case 0, 19:
		p = 0
		goto d
	default:
	}
	Fn9533(m, 1, 8584397, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = f
d:
	Fn3033(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn1656(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn3009(m, b+24)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 192
		return p
	}
a:
	return 0
e:
	p = 1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if q != 0 {
		i = q
		j = d
		goto f
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1122
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	t = s
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	u = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if u != 0 {
		t = u
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n != 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != 0 {
		e = w
		goto c
	}
	goto l
o:
	if n == 19 {
		f = g
		goto b
	}
	f = n
	goto b
}
func Fn1922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, q, G, d, H, e, c, I, J, f, K, r, L, i int32
	var j, s, t, u, g, v, h, w, N, k, O, l, P, Q, R, S int32
	var x, T, U, V, n, W, X, Y, Z, y, aa, o, ab, ac, z, ad int32
	var ae, A, af, p, ag, B, ah, ai, C, aj, ak, D, al, am, an, ao int32
	var ap int32
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 5 {
		goto h
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto i
	}
	k = c
j:
	if k != 0 {
		goto k
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	q = 5
	Fn9524(m, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
e:
	n = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto l
	}
	Y = Fn9548(m, n, b+8, 3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	y = 0
	Fn9525(m, 9, 3, y, y, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, U+16, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
c:
	l = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto m
	}
	R = Fn9548(m, l, b+12, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	x = 0
	Fn9525(m, 9, 2, x, x, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	if c == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if f == c {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto n
	}
	u = f
o:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == c)
	if g == c {
		h = v
		goto d
	}
	if g != 0 {
		u = g
		goto o
	}
	h = v
d:
	w = h
p:
	if w != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	k = N
	goto j
n:
	r = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if r == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = L
	j = r - 1
r:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = base.B2i32(s == c)
	if s == c {
		h = t
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto r
	}
	h = t
	goto d
q:
	w = 0
	goto p
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	goto e
f:
	o = l0 + 96
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ab == 4 {
		goto s
	}
	z = 4
	ad = Fn9548(m, o, b+z, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto g
	}
	A = 0
	Fn9525(m, 9, 4, A, A, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	goto f
g:
	p = l0 + 112
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ag == 4 {
		goto t
	}
	ah = Fn9548(m, p, b, 5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	D = ak
v:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(al-8)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2128(m, am, an, ao, ap, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	goto g
t:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	D = B
	goto v
u:
	C = 0
	Fn9525(m, 9, 5, C, C, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, Y, y, Z, e, aa, f, c, ab, ac, g, ad, z, ae, l int32
	var n, A, B, C, h, D, i, E, af, o, ag, p, ah, ai, aj, ak int32
	var F, al, am, an, q, ao, ap, aq, ar, G, as, r, at, au, H, av int32
	var aw, I, ax, s, ay, J, az, aA, K, aB, aC, t, aD, d, L, N int32
	var O, P, u, aE, j, Q, R, v, aF, k, S, T, w, U, V, x int32
	var W int32
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 5 {
		goto h
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 8 {
		goto i
	}
	o = c
j:
	if o != 0 {
		goto k
	}
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	y = 5
	Fn9524(m, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		goto b
	}
a:
	return
e:
	q = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao == 4 {
		goto l
	}
	aq = Fn9548(m, q, b+8, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto f
	}
	G = 0
	Fn9525(m, 9, 3, G, G, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
k:
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, am+16, 0, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
c:
	p = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 4 {
		goto m
	}
	aj = Fn9548(m, p, b+12, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	F = 0
	Fn9525(m, 9, 2, F, F, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
i:
	if c == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if g == c {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ad&1 != 0 {
		goto n
	}
	C = g
o:
	h = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(h == c)
	if h == c {
		i = D
		goto d
	}
	if h != 0 {
		C = h
		goto o
	}
	i = D
d:
	E = i
p:
	if E != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[7]))
	o = af
	goto j
n:
	z = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if z == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+288))
	l = ae
	n = z - 1
r:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = base.B2i32(A == c)
	if A == c {
		i = B
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto r
	}
	i = B
	goto d
q:
	E = 0
	goto p
m:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	goto e
f:
	r = l0 + 96
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if at == 4 {
		goto s
	}
	H = 4
	av = Fn9548(m, r, b+H, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto g
	}
	I = 0
	Fn9525(m, 9, 4, I, I, r)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
l:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	goto f
g:
	s = l0 + 112
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ay == 4 {
		goto t
	}
	az = Fn9548(m, s, b, 5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	t = aC
v:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(aD-8)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = 0
	if P < t {
		goto w
	}
	u = P
x:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = aE - 1
	if u < j {
		goto y
	}
	Q = j
z:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))) = Q
	R = 0
	if R < O {
		goto A
	}
	v = R
B:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aF - 1
	if v < k {
		goto C
	}
	S = k
D:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = S
	T = 0
	if T < N {
		goto E
	}
	w = T
F:
	if w < j {
		goto G
	}
	U = j
H:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = U
	V = 0
	if V < L {
		goto I
	}
	x = V
J:
	if x < k {
		goto K
	}
	W = k
L:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
s:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	goto g
t:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	t = J
	goto v
u:
	K = 0
	Fn9525(m, 9, 5, K, K, s)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
w:
	u = t
	goto x
y:
	Q = u
	goto z
A:
	v = O
	goto B
C:
	S = v
	goto D
E:
	w = N
	goto F
G:
	U = w
	goto H
I:
	x = L
	goto J
K:
	W = x
	goto L
}
func Fn2574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, P, b, Q, g, s, R, h, S, T, t, U, V, e, i, u int32
	var v, w, W, x, y, d, j, z, A, X, B, k, l, n, f, o int32
	var C, Y, Z, p, q, r, D, E, F, G, aa, H, ab, I, J, K int32
	var L, N, O, ac, ad, ae, af, ag, ah, ai int32
	c = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	Fn2371(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-4) <= 4294967292 {
		goto j
	}
	h = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 4 {
		goto k
	}
	t = 1
	U = Fn9548(m, h, b+12, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto c
	}
	p = h
	q = 0
	r = t
d:
	D = 9
	E = p
	F = q
	G = r
l:
	Fn9525(m, D, G, 0, F, E)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn9533(m, 1, 9071086, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ac = Fn24708(m, L, N, O, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[12])) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < af {
		goto m
	}
	Fn2425(m, ac, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	L = J
	N = K
	O = b + 4
	goto f
n:
	if n != 0 {
		L = o
		N = f
		O = 0
		goto f
	}
	I = l
	J = o
	K = f
	goto g
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2 < uint32(H) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = ab
	J = H
	K = d
	goto g
j:
	s = 1
	Fn9524(m, s, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = s
	E = c
	F = 0
	G = c
	goto l
c:
	e = 1
	if g == e {
		l = l0
		n = e
		f = c
		goto h
	}
	i = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u != 6 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x == 0 {
		d = c
		goto i
	}
	y = x
q:
	d = y + 16
i:
	if g != 3 {
		l = l0
		n = e
		f = d
		goto h
	}
	j = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 4 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	B = 0
	k = X
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = k
	n = B
	f = d
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(o) <= 2 {
		goto n
	}
	goto e
k:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	goto c
t:
	C = 3
	Y = Fn9548(m, j, b+8, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto o
	}
	p = j
	q = A
	r = C
	goto d
p:
	if u == 1 {
		d = c
		goto i
	}
	v = 2
	w = Fn9542(m, i, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if w != 0 {
		y = w
		goto q
	}
	p = i
	q = 5
	r = v
	goto d
r:
	A = 1
	if z != A {
		goto t
	}
	B = e
	k = 0
	goto s
m:
	Fn2372(m, 0, 8660167)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2782(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, A, b, B, l, C, n, D, e, E, o, p, F, q, G, f int32
	var r, s, H, g, h, i, j, I, k, t, u, J, K, v, w, L int32
	var N, O, P, Q, R, c, S, x, T, U, y, V, W, X, z, Y int32
	var Z, aa, ab, ac, ad int32
	_, _ = L, Y
	d = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2371(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if C != l {
		goto f
	}
	e = l1 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if E != 6 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != 0 {
		f = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, 12))
	k = G
	t = 0
h:
	if k != 0 {
		goto i
	}
	u = Fn2382(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn27955(m, u)
	a = m.M
	v = K
	w = u
j:
	if 157 <= uint32(v) {
		goto k
	}
	c = Fn2783(m, w, l0, b+28, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == -1 {
		goto l
	}
	if c != 0 {
		goto m
	}
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Y = Fn11843(m, b+24, 0, 8568289, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2376(m, 0, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9438(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9525(m, h, g, 0, j, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	h = l
	i = d
	j = d
	goto c
e:
	r = 16
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = Fn27955(m, f+r)
	a = m.M
	if s == H {
		k = s
		t = f
		goto h
	}
	g = 1
	h = 9
	i = e
	j = r
	goto c
g:
	o = 1
	p = Fn9542(m, e, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto e
	}
	g = o
	h = 9
	i = e
	j = 16
	goto c
i:
	v = k
	w = t + 16
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	L = Fn11843(m, b+20, 0, 8517996, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2376(m, 1, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9438(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto b
l:
	if c == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X&64 != 0 {
		goto n
	}
	z = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = z
	goto b
n:
	z = 6
	goto o
}
func Fn2807(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, I, b, s, J, t, K, i, L, u, v, N, w, O, j, x int32
	var y, P, k, l, n, o, Q, z, A, R, S, B, C, p, T, q int32
	var c, U, d, V, W, X, f, Y, D, Z, E, aa, F, G, r, e int32
	var ab, ac, ad, g, ae, H, af int32
	h = 0
	I = m.G0
	b = I - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	s = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != s {
		goto g
	}
	i = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 6 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		j = w
		goto e
	}
	O = *(*int32)(unsafe.Add(a, 12))
	z = 0
	A = O
i:
	if A != 0 {
		goto j
	}
	R = Fn2382(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = R
k:
	C = b + 16
	p = 0
	T = m.G0
	q = T - 32
	m.G0 = q
	c = b + 12
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= p {
		goto l
	}
	e = p
m:
	m.G0 = q + 32
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[12])) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ac {
		goto n
	}
	if e < 0 {
		goto o
	}
	g = Fn9485(m, e&2147483640+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	H = g + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(af)
c:
	m.G0 = b + 176
	return
d:
	Fn9525(m, k, n, 0, o, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	t = 1
	Fn9524(m, t, t)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		k = s
		l = h
		n = h
		o = h
		goto d
	}
a:
	return
e:
	x = 16
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = Fn27955(m, j+x)
	a = m.M
	if y == P {
		z = j
		A = y
		goto i
	}
	k = 9
	l = i
	n = 1
	o = x
	goto d
h:
	u = 1
	v = Fn9542(m, i, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v != 0 {
		j = v
		goto e
	}
	k = 9
	l = i
	n = u
	o = 16
	goto d
j:
	B = z + 16
	goto k
l:
	d = q + 8
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948636
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 157
	Fn25568(m, B, d, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < X {
		r = p
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if Y != 0 {
		goto r
	}
	D = 157
	if c == 0 {
		goto b
	}
	if f < 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Z {
		goto b
	}
	if f < D {
		goto s
	}
	if D == f {
		goto t
	}
	F = 15
u:
	G = F
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
b:
	r = f
f:
	e = r
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	r = f
	goto f
s:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(E)
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == -124 {
		G = E
		goto v
	}
	goto b
t:
	F = -124
	goto u
n:
	Fn2372(m, 0, 8841189)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	base.MemoryCopy(m, H, b+16, e)
	goto q
}
func Fn2808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, I, b, s, J, t, K, i, L, u, v, N, w, O, j, x int32
	var y, P, k, l, n, o, Q, z, A, R, S, B, C, p, T, q int32
	var c, U, d, V, W, X, f, Y, D, Z, E, aa, F, G, r, e int32
	var ab, ac, ad, g, ae, H, af int32
	h = 0
	I = m.G0
	b = I - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	s = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != s {
		goto g
	}
	i = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 6 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		j = w
		goto e
	}
	O = *(*int32)(unsafe.Add(a, 12))
	z = 0
	A = O
i:
	if A != 0 {
		goto j
	}
	R = Fn2382(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = R
k:
	C = b + 16
	p = 0
	T = m.G0
	q = T - 32
	m.G0 = q
	c = b + 12
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= p {
		goto l
	}
	e = p
m:
	m.G0 = q + 32
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[12])) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ac {
		goto n
	}
	if e < 0 {
		goto o
	}
	g = Fn9485(m, e&2147483640+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	H = g + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(af)
c:
	m.G0 = b + 176
	return
d:
	Fn9525(m, k, n, 0, o, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	t = 1
	Fn9524(m, t, t)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		k = s
		l = h
		n = h
		o = h
		goto d
	}
a:
	return
e:
	x = 16
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = Fn27955(m, j+x)
	a = m.M
	if y == P {
		z = j
		A = y
		goto i
	}
	k = 9
	l = i
	n = 1
	o = x
	goto d
h:
	u = 1
	v = Fn9542(m, i, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v != 0 {
		j = v
		goto e
	}
	k = 9
	l = i
	n = u
	o = 16
	goto d
j:
	B = z + 16
	goto k
l:
	d = q + 8
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948636
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 157
	Fn25571(m, B, d, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < X {
		r = p
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if Y != 0 {
		goto r
	}
	D = 157
	if c == 0 {
		goto b
	}
	if f < 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Z {
		goto b
	}
	if f < D {
		goto s
	}
	if D == f {
		goto t
	}
	F = 15
u:
	G = F
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
b:
	r = f
f:
	e = r
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 15
	r = f
	goto f
s:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(E)
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == -124 {
		G = E
		goto v
	}
	goto b
t:
	F = -124
	goto u
n:
	Fn2372(m, 0, 8841189)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	base.MemoryCopy(m, H, b+16, e)
	goto q
}
func Fn2899(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, c, r, s, t, g, a, u, h, v, w, x, d, y, i, j int32
	var k, z, l, A, B, C, e, D, f, n, o, p int32
	q = m.G0
	c = q - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = Fn2847(m, l0, c+12)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s == -1 {
		goto e
	}
	g = 1
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto f
	}
	if uint32(a) <= 65535 {
		goto g
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[13]))))
	x = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+w<<1)+uint32(_consts[14]))))
	d = a&31 + x<<2
a:
	y = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[14]))))
	if g<<(uint(y)%32)&37750654 != 0 {
		f = g
		goto b
	}
	if a <= 159 {
		goto h
	}
	if uint32(a) <= 55295 {
		goto i
	}
	if uint32(a) <= 65535 {
		goto j
	}
	if 1114111 < uint32(a) {
		e = 4756
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[13]))))
	C = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+B<<1)+uint32(_consts[14]))))
	e = a&31 + C<<2
c:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[14]))))
	f = base.B2i32(D&31 == 16)
b:
	n = f
k:
	if n != 0 {
		goto l
	}
	o = 2
m:
	p = o
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	m.G0 = c + 16
	return
d:
	return
e:
	p = 1
	goto n
f:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[14]))))
	d = a&31 + u<<2
	goto a
g:
	if uint32(a) < 56320 {
		goto o
	}
	h = 0
p:
	v = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+h)+uint32(_consts[14]))))
	d = a&31 + v<<2
	goto a
o:
	h = 640
	goto p
h:
	i = 0
	if 159 < uint32(a) {
		f = i
		goto b
	}
	j = a - 32
	if uint32(j) < 95 {
		f = i
		goto b
	}
	k = 14
	n = base.B2i32(uint32(j) < 4294967273) | base.B2i32(uint32(a-k) < uint32(k))
	goto k
i:
	z = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[14]))))
	e = a&31 + z<<2
	goto c
j:
	if uint32(a) < 56320 {
		goto q
	}
	l = 0
r:
	A = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+l)+uint32(_consts[14]))))
	e = a&31 + A<<2
	goto c
q:
	l = 640
	goto r
l:
	o = 3
	goto m
}
func Fn3194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, e, t, n, o, f, g, h, u, c, d, b, p, v, q, r int32
	var i, j, s, k int32
	_ = v
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		goto e
	}
	if uint32((h+1)&255) < 130 {
		k = 2097151
		goto a
	}
	if uint32(f) < uint32(l2) {
		c = h
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	return 3145727
a:
	return k
c:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = b + -64
	if base.B2i32(62 < uint32(p))&base.B2i32(94 <= uint32((b+95)&255)) != 0 {
		goto b
	}
	v = base.B2i32(uint32(b) < 127)
	if uint32(b) < 127 {
		goto f
	}
	q = -20351
g:
	if uint32(b) < 127 {
		goto h
	}
	r = b
i:
	i = c&255*157 + q + r
	switch i - 1133 {
	case 0:
		goto j
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 32:
		goto k
	case 2:
		goto l
	case 31:
		goto m
	case 33:
		goto n
	default:
	}
	if i == 0 {
		goto b
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	if j == 2097151 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return j
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l
	d = u
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	return e
e:
	return g
b:
	s = 2097151
	if 0 <= base.I32_extend8_s(b) {
		k = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	k = s
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 234
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 234
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 202
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 202
f:
	q = -20253
	goto g
h:
	r = p
	goto i
}
func Fn3471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, E, F, c, G, H, r, s, e, I, b, J, j, K, L int32
	var k, l, d, g, N, t, u, O, v, P, n, Q, f, o, R, S int32
	var T, U, w, V, W, X, Y, Z, aa, p, x, ab, ac, ad, y, h int32
	var q, ae, z, af, ag, ah, A, ai, aj, ak, al, i, B, am int32
	_ = S
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	c = Fn3317(m, E, F, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if r != 0 {
		goto l
	}
	ai = Fn3472(m, l0, c, l1, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		i = c
		goto b
	}
c:
	ak = Fn3319(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = ak
b:
	B = i
m:
	am = m.G0
	m.G0 = am + 32
	return B
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	B = 0
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if s == 0 {
		i = c
		goto b
	}
	e = s
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = Fn3118(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	j = 0
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	k = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if k == j {
		q = j
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		q = j
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(g)+80))
	t = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		f = v
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+84))
	n = Fn2982(m, P, 8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	if n != 0 {
		f = n
		goto f
	}
	h = 2
d:
	q = h
e:
	if q != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z != 0 {
		goto q
	}
g:
	Fn3137(m, c, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if A != 0 {
		e = A
		goto n
	}
	i = c
	goto b
h:
	h = y
	goto d
o:
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, b, l, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != 0 {
		y = u
		goto h
	}
	goto p
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if uint32(d) < uint32(V) {
		p = o
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+88))
	X = Fn2993(m, f, W, d+1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		h = 2
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	p = aa
i:
	if d != 0 {
		goto s
	}
t:
	x = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*uint8)(unsafe.Add(a, uint32(ac+d))) = uint8(x)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = d
	y = x
	goto h
r:
	R = *(*int32)(unsafe.Add(a, uint32(g)+88))
	S = Fn2990(m, f, R, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	if w != 0 {
		p = w
		goto i
	}
	h = 2
	goto d
s:
	base.MemoryCopy(m, p, l, d)
	goto t
q:
	af = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn3500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, A, B, b, C, D, E, F, p, G, H, I, h, q, J, K int32
	var L, N, O, P, Q, R, S, e, i, f, j, T, v, w, x, k int32
	var l, U, V, W, X, c, Y, Z, aa, ab, r, ac, ad, ae, n, s int32
	var af, y, d, ag, ah, ai, aj, t, ak, al, am, o, u, an, z int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if A&1 != 0 {
		goto e
	}
	switch g - 2 {
	case 0:
		goto f
	case 1:
		goto c
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
	if g == 101 {
		goto i
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn3317(m, X, 101, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = Fn2951(m, ab, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if s != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = c
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
n:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
	return y
i:
	d = Fn3471(m, l0, l1, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn2951(m, aj, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if t != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = d
r:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = d
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	return z
e:
	switch g - 97 {
	case 0, 4:
		goto s
	case 1, 2, 3:
		goto d
	default:
	}
	if 2 <= uint32(g-31) {
		goto d
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn3317(m, B, 101, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = Fn2951(m, F, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if q != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	goto n
d:
	Fn3467(m, l0, l1, 7)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return 1
	}
a:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+144)) = 3
	return 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = p
	if p == 0 {
		goto x
	}
y:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+144)) = 3
	return 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = b
	goto w
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(i) <= uint32(e) {
		goto z
	}
	f = e
	j = e
A:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = T - 9
	if 23 < uint32(v) {
		goto B
	}
	if int32(1)<<(uint(v)%32)&8388627 == 0 {
		goto C
	}
	w = 1
	x = f + w
	if x != i {
		f = x
		j = j + w
		goto A
	}
	k = i
	l = i
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + (k - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if V != W {
		goto c
	}
	return 1
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = Fn3476(m, l0, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Q == 0 {
		goto E
	}
F:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = 3
	return 1
h:
	Fn3467(m, l0, l1, 6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 1
D:
	return 1
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto F
z:
	k = e
	l = e
	goto b
B:
	k = j
	l = f
	goto b
C:
	k = j
	l = f
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+144)) = 3
	return 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r
	if r == 0 {
		goto G
	}
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+144)) = 3
	return 1
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto H
l:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+144)) = 3
	return 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = t
	if t == 0 {
		goto I
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+144)) = 3
	return 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto J
q:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	goto r
}
func Fn3669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, B, b, k, l, C, g, D, E, n, o, F, h, p, i, q int32
	var r, s, G, t, u, v, w, x, y, z, H, I, d, J, A, e int32
	var K, L, N, O, P, Q, R, j, f int32
	c = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto f
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	n = 1
	o = Fn9542(m, g, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto e
	}
	t = g
	u = n
	v = 4
h:
	w = 9
	x = t
	y = v
	z = u
i:
	Fn9525(m, w, z, 0, y, x)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	if p == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	A = -2
	e = Fn3616(m, d, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		f = A
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	switch L + 1 {
	case 0, 1, 2, 3, 4, 5, 6, 27, 28, 42, 43, 44, 45, 46, 80, 81, 82:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+44, b+40, b+16, 5, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 <= j {
		goto m
	}
	f = j
d:
	if f == -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	d = I
	goto c
f:
	l = 1
	Fn9524(m, l, 2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		w = l
		x = c
		y = c
		z = c
		goto i
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if k == 1 {
		d = c
		goto c
	}
	i = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 6 {
		goto n
	}
	if q == 1 {
		d = c
		goto c
	}
	r = 2
	s = Fn9542(m, i, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto c
	}
	t = i
	u = r
	v = 5
	goto h
g:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	h = E
	goto e
j:
	Fn9538(m, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	Fn11873(m, 8762769, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = A
	goto d
l:
	f = -1
	goto d
}
func Fn3745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, q, d, g, b, h, p, k, r, s, t, u, v, w, x, l int32
	var y, z, A, B, C, n, e, c, o, i, f int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = j + q
	if q == 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	g = l2
	b = j
i:
	h = b + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = base.I32_extend8_s(p)
	if 0 <= k {
		e = p
		c = h
		goto a
	}
	if 93 < uint32((k+95)&255) {
		goto d
	}
	if uint32(d) <= uint32(h) {
		goto d
	}
	r = b + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((s+95)&255) {
		goto e
	}
	t = p*94 + s - 15134
	if 7968 < uint32(t) {
		goto e
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[16]))))
	if u != 0 {
		goto j
	}
	v = -1
k:
	e = v
	c = r
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	o = g + 4
	if uint32(d) <= uint32(c) {
		i = o
		f = c
		goto b
	}
	if uint32(o) < uint32(l2+l3<<2) {
		g = o
		b = c
		goto i
	}
	i = o
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = d - f
	return (i - l2) >> 2
g:
	i = l2
	f = j
	goto b
h:
	i = l2
	f = j
	goto b
e:
	e = -1
	c = r
	goto a
d:
	if k != -114 {
		goto f
	}
	if uint32(d) <= uint32(h) {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 63 <= uint32((w+95)&255) {
		goto l
	}
	x = w + 65216
m:
	e = x
	c = b + 2
	goto a
j:
	v = u
	goto k
f:
	l = -1
	if k != -113 {
		e = l
		c = h
		goto a
	}
	if 2 <= d-h {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	i = g + 4
	f = d
	goto b
l:
	x = -1
	goto m
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 93 < uint32((y+95)&255) {
		n = l
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((z+95)&255) {
		n = l
		goto c
	}
	A = z*94 + y - 15134
	if 7371 < uint32(A) {
		n = l
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[17]))))
	if B != 0 {
		goto o
	}
	C = -1
p:
	n = C
c:
	e = n
	c = b + 3
	goto a
o:
	C = B
	goto p
}
func Fn3786(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, l, g, c, v, w, h, n, o, p, d, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, q, e, f, r int32
	var O, P, Q, R, S, T, U, V, W, i, j, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, k, s, aj, ak, al, b, am int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 1 {
		i = g
		goto d
	}
	if 25 < uint32(l) {
		i = g
		goto d
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[18]))))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	switch w - 30 {
	case 0:
		goto g
	default:
	case 7:
		goto h
	}
	d = -1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 27, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		b = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 36, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		b = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 40, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		b = d
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, 81, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		b = d
		goto b
	}
	q = 127
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 512
	e = int32(uint32(c)>>8) & q
	f = c & q
c:
	r = -1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		b = r
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		b = r
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = W
d:
	if i&65280 != 0 {
		goto i
	}
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == k {
		b = k
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = m.T0[s].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = ak
b:
	am = m.G0
	m.G0 = am + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = 128
	e = int32(uint32(c)>>8) | p
	f = c&127 | p
	goto c
h:
	h = c & 255
	n = 1
	o = (int32(uint32(c)>>8)-n)>>(uint(n)%32) + 113
	if c&256 != 0 {
		e = o
		f = h - base.B2i32(uint32(h) < 96) + 32
		goto c
	}
	e = o
	f = h + 126
	goto c
a:
	return 0
i:
	j = -1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, 27, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		b = j
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, 40, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		b = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, 66, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 0 {
		b = j
		goto b
	}
	goto e
	goto e
}
func Fn3904(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, b, at int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = -1
	switch g - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	b = 0
a:
	at = m.G0
	m.G0 = at + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&63)+uint32(_consts[19]))))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, aa, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad < 0 {
		b = c
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&63)+uint32(_consts[19]))))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, af, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai < 0 {
		b = c
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d&63)+uint32(_consts[19]))))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an < 0 {
		b = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, 45, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar < 0 {
		b = c
		goto a
	}
	goto c
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>14)&63)+uint32(_consts[19]))))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, B, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E < 0 {
		b = c
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>8)&63)+uint32(_consts[19]))))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 0 {
		b = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2)&63)+uint32(_consts[19]))))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, L, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P < 0 {
		b = c
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d<<4&48)+uint32(_consts[19]))))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U < 0 {
		b = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, 45, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if 0 <= Y {
		goto c
	}
	b = c
	goto a
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&63)+uint32(_consts[19]))))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k < 0 {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&63)+uint32(_consts[19]))))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d<<2&60)+uint32(_consts[19]))))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v < 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 45, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if 0 <= z {
		goto c
	}
	b = c
	goto a
b:
	return 0
}
func Fn4465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, q, ad, ae, d, r, af, ag, b, ah, ai, aj, ak, E, F, G int32
	var s, H, I, J, t, K, u, L, v, N, O, e, f, h, P, Q int32
	var R, w, S, T, x, i, U, y, j, k, z, V, W, X, Y, al int32
	var am, an, ao, ap, aq, Z, l, ar, as, at, au, A, av, g, aw, ax int32
	var aa, B, n, ay, ab, C, ac, D, az, aA, aB, aC, o, aD, p, aE int32
	var aF, aG, aH int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+732))
	if ad == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+724))
	d = ae
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != 0 {
		goto k
	}
l:
	if l1 != 0 {
		goto m
	}
	b = l0 + 32
n:
	if l3 != 0 {
		goto o
	}
p:
	ai = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
q:
	if l4 != 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	Z = aq & 1
	l = Fn27955(m, d)
	a = m.M
	if l == 0 {
		goto t
	}
	g = l - 1
	if 2 <= uint32(g) {
		goto u
	}
	if g != 0 {
		B = 1
		goto d
	}
v:
	C = 0
w:
	ac = C + 2
	D = C + 1
	if Z != 0 {
		goto x
	}
	aB = Fn9485(m, ac)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = aB
y:
	if D != 0 {
		goto z
	}
A:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(o+D))) = uint8(aD)
	p = o
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
s:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
		goto B
	}
g:
	return
i:
	d = 9327185
	goto f
j:
	d = 9301590
	goto f
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if af&1 != 0 {
		goto C
	}
	Fn9438(m, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto l
C:
	Fn27978(m, r)
	a = m.M
	goto D
a:
	return
m:
	b = l1 + 8
	goto n
E:
	if (l3^b)&3 != 0 {
		goto F
	}
	if l3&3 == 0 {
		e = l3
		f = b
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	if E == 0 {
		goto b
	}
	F = 1
	G = b + F
	s = l3 + F
	if s&3 == 0 {
		goto G
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
	if H == 0 {
		goto b
	}
	I = 2
	J = b + I
	t = l3 + I
	if t&3 == 0 {
		goto H
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K == 0 {
		goto b
	}
	u = 3
	L = b + u
	v = l3 + u
	if v&u == 0 {
		goto I
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
	if N == 0 {
		goto b
	}
	O = 4
	e = l3 + O
	f = b + O
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	P = -2139062144
	if (16843008-h|h)&P != P {
		y = e
		j = h
		k = f
		goto h
	}
	Q = e
	R = h
	w = f
J:
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	S = 4
	T = w + S
	x = Q + S
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	U = -2139062144
	if (16843008-i|i)&U == U {
		Q = x
		R = i
		w = T
		goto J
	}
	y = x
	j = i
	k = T
h:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(j)
	if j&255 == 0 {
		goto b
	}
	z = y + 1
	V = k
K:
	W = 1
	X = V + W
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	if Y != 0 {
		z = z + W
		V = X
		goto K
	}
b:
	goto q
o:
	ah = Fn27955(m, l3)
	a = m.M
	if uint32(ah) < 6 {
		goto E
	}
	goto p
F:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	y = l3
	j = ak
	k = b
	goto h
G:
	e = s
	f = G
	goto c
H:
	e = t
	f = J
	goto c
I:
	e = v
	f = L
	goto c
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if al&1 != 0 {
		goto L
	}
	ao = Fn9494(m, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = ao
	goto e
L:
	am = Fn9515(m, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = am
	goto e
t:
	if Z != 0 {
		goto M
	}
	at = Fn9457(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = at
N:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(av)
	p = A
	goto e
M:
	ar = Fn9436(m, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = ar
	goto N
d:
	n = B
O:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	switch ay - 10 {
	case 0, 3:
		goto P
	default:
		C = n
		goto w
	}
Q:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	if ax == 46 {
		goto R
	}
	aa = g
S:
	B = aa
	goto d
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l+d-2))))
	switch aw - 10 {
	case 0, 3:
		goto Q
	default:
		B = g
		goto d
	}
R:
	aa = l - 2
	goto S
P:
	ab = n - 1
	if ab != 0 {
		n = ab
		goto O
	}
	goto v
x:
	az = Fn9436(m, ac)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = az
	goto y
z:
	base.MemoryCopy(m, o, d, D)
	goto A
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn4324(m, aF, aG, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, q, E, f, F, g, c, G, H, h, I, r, J, l, n int32
	var s, t, u, i, v, j, w, K, o, L, N, O, p, P, Q, R int32
	var S, x, T, U, d, y, V, W, X, Y, z, Z, aa, A, ab, k int32
	var B, ac, ad, e, ae, af, ag, ah, ai, aj, ak, al, C int32
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto g
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto h
	}
	o = c
i:
	if o == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, N+16, 0, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	Fn9524(m, 1, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
c:
	if q == 1 {
		goto d
	}
	p = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto k
	}
	R = Fn9548(m, p, b+12, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto d
	}
	x = 0
	Fn9525(m, 9, 2, x, x, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
h:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if h == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if I&1 != 0 {
		goto l
	}
	u = h
m:
	i = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(i == c)
	if i == c {
		j = v
		goto e
	}
	if i != 0 {
		u = i
		goto m
	}
	j = v
e:
	w = j
n:
	if w != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[22]))
	o = K
	goto i
l:
	r = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if r == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = J
	n = r - 1
p:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(s == c)
	if s == c {
		j = t
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto p
	}
	j = t
	goto e
o:
	w = 0
	goto n
j:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
d:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(U-12)))
	if d == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W < 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = Y
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z <= Z {
		goto u
	}
	A = 0
	if d == A {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	k = ab
w:
	if k <= 0 {
		goto x
	}
	B = Fn11256(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	Fn11262(m, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = A
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = Fn27123(m, d, e, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = Fn27121(m, d, e, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9584(m, l1, e, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	C = e + 1
	if k != C {
		e = C
		goto y
	}
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	goto d
q:
	y = 0
	Fn11869(m, y, 8915411, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
s:
	z = 0
	goto t
u:
	Fn9533(m, 2, 8481998, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
v:
	k = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
z:
	Fn9581(m, l1, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, f, w, x, c, d, y, g, z, A, B, C, D int32
	var h, E, F, i, G, H, I, j, J, K, k, l, L, N, n, O int32
	var P, Q, R, o, p, q, S, e, T, U, V, W, X, r, Y, Z int32
	var aa, ab, ac, s, ad, ae, af, ag, ah int32
	_, _, _, _, _, _, _ = z, E, J, Q, U, ab, ae
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	c = f - x
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if B != 1 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if C&128 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	h = 0
	E = Fn10001(m, D, h, 8667354, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
f:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	g = 0
	z = Fn10001(m, y, g, 8490495, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	i = 36
	Fn11318(m, d+i, 3603, b+i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+228)))
	if l&64 != 0 {
		goto i
	}
	if l&256 == 0 {
		o = k
		goto d
	}
	L = Fn4880(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if L != -1 {
		o = n
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	Q = Fn10001(m, P, 0, 8787063, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
h:
	I = *(*int32)(unsafe.Add(a, _consts[23]))
	j = 0
	J = Fn10001(m, I, j, 8913510, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	p = 36
	q = o + p
	Fn11318(m, q, 3604, b+p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e != 0 {
		goto j
	}
	Fn11318(m, q, 3605, b+44)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(r)+228)))
	Z = Y | 2
	*(*uint16)(unsafe.Add(a, uint32(r)+228)) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = Fn4818(m, aa, b+36)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	T = *(*int32)(unsafe.Add(a, _consts[23]))
	U = Fn10001(m, T, 0, 8580213, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	ae = Fn10001(m, ad, 0, 8580213, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9438(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, i, j, k, t, u, l, v, w, c, x int32
	var y, z, d, A, B, C, e, D, E, F, f, G, H, I, g, J int32
	var h, K, n, L, N, O, P int32
	var Q int64
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + i
	j = 0
	if r == 8 {
		goto f
	}
	k = j
g:
	t = Fn9561(m, j, k, 9067766, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if v != 8 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if c == 0 {
		goto c
	}
	x = Fn5545(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 0 < z {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
e:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != 0 {
		goto i
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
f:
	k = l0 + i
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
i:
	if d == 0 {
		goto d
	}
	B = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if D&64 == 0 {
		goto k
	}
l:
	Fn9591(m, b+16, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 == 0 {
		goto m
	}
n:
	Fn9591(m, b+16, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if J != 10 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if n&65280 != 0 {
		goto p
	}
q:
	Fn11796(m, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	goto n
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
p:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
}
func Fn5664(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5397(m, l0, l1, p, 9092390, b, b+8, b+6, b+12)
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
func Fn5667(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5347(m, l0, p, 9064096, b, b+8, b+6, b+12)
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
	Fn5939(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4231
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
func Fn5669(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5347(m, l0, p, 9064076, b, b+8, b+6, b+12)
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
	Fn5939(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4231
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
func Fn5695(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5397(m, l0, l1, p, 9072462, b, b+8, b+6, b+12)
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
	Fn5941(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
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
func Fn5696(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5397(m, l0, l1, p, 9106650, b, b+8, b+6, b+12)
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
func Fn5697(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5397(m, l0, l1, p, 9058511, b, b+8, b+6, b+12)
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
	Fn5941(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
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
func Fn5699(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5397(m, l0, l1, p, 9106626, b, b+8, b+6, b+12)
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
func Fn5701(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5397(m, l0, l1, p, 9106688, b, b+8, b+6, b+12)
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
func Fn5742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5358(m, l0, h, b, b+8, b+6)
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
func Fn5761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5363(m, l0, h, b, b+8, b+6)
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
func Fn5762(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5361(m, l0, h, b, b+8, b+6)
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
func Fn5765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5359(m, l0, h, b, b+8, b+6)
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
func Fn5766(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5344(m, l0, p, 9064089, b, b+8, b+6, b+12)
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
	Fn5971(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4244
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
func Fn5767(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5344(m, l0, p, 9064088, b, b+8, b+6, b+12)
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
	Fn5971(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4244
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
func Fn5768(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5344(m, l0, p, 9064082, b, b+8, b+6, b+12)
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
	Fn5971(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4244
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
func Fn5769(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5344(m, l0, p, 9064081, b, b+8, b+6, b+12)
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
	Fn5971(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4244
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
func Fn5776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5367(m, l0, h, b, b+8, b+6)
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
func Fn5782(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5323(m, l0, p, 9106707, b, b+8, b+6, b+12)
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
func Fn5803(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5379(m, l0, p, 9020198, b, b+8, b+6, b+12)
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
func Fn5806(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5334(m, l0, p, 9117492, b, b+8, b+6, b+12)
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
	Fn5951(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4250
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
func Fn5807(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5334(m, l0, p, 9117465, b, b+8, b+6, b+12)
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
	Fn5951(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4250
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
func Fn5862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5384(m, l0, h, b, b+8, b+6)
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
func Fn5880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5423(m, l0, h, b, b+8, b+6)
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
	Fn5966(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4258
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
func Fn5882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5404(m, l0, h, b, b+8, b+6)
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
	Fn5941(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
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
func Fn5894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5318(m, l0, h, 9073880, b, b+8, b+6)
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
func Fn5895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5401(m, l0, h, b, b+8, b+6)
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
	Fn5957(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4263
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
func Fn5896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5402(m, l0, h, 9114374, b, b+8, b+6)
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
	Fn5963(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4264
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
func Fn5897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5402(m, l0, h, 9114391, b, b+8, b+6)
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
	Fn5963(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4264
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
func Fn5898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5405(m, l0, h, b, b+8, b+6)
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
func Fn5903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, c, F, i, G, H, j, I, k, J, e, K int32
	var L, l, N, g, O, n, P, Q, R int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = Fn5398(m, l0, b, b+8, b+6, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = Fn5927(m, f, r, s, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 <= u {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B)+120)))
	if C == 1 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5953(m, l0, l1, f, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if w == 0 {
		goto f
	}
	goto e
g:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9459(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	j = d - 17756
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I == i {
		goto h
	}
	k = d - 17752
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if K != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	goto b
}
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, d, h, i, q, j, r int64
	var s, b, t, u, v, w, x, y, z, A, k, B, C, e, l, D int32
	var E, F, G, H, n, I, o, J, K, L, N, O, P, Q, c, R int32
	var f, S, p, T, U, V, W, X int32
	_ = W
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[27])))
	if t == 42 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u)+120)))
	if v != 1 {
		goto g
	}
	Fn9588(m, l1+81952, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	h = 1
	i = d + h
	if uint64(i) <= uint64(h) {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	j = d
k:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[29])))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l)+96))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = E
	F = m.T0[l3].(func(*base.Module, int32, int32, int64, int32) int32)(m, e, b, j, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != -1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if H == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L)+120)))
	if N != 1 {
		goto l
	}
	Fn9588(m, l1+81952, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
e:
	d = *(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[28])))
	if -2 < d {
		goto h
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
a:
	return
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P)+120)))
	if Q != 1 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[30])))
	W = Fn11300(m, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
i:
	if base.I32_wrap_i64(i) != 1 {
		goto n
	}
o:
	z = Fn11253(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	k = 775
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	goto c
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+158)))
	if y != 0 {
		k = 1
		goto p
	}
	goto o
j:
	B = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	q = *(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[28])))
	j = q
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto b
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R != 10 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if p&65280 != 0 {
		goto r
	}
s:
	Fn11796(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
q:
	r = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	goto s
}
func Fn6006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, r, P, f, Q, d, c, s, b, t, g, R, u, S int32
	var n, o, v, w, x, h, y, i, z, T, A, U, B, V, C, W int32
	var X, Y, D, j, E, Z, aa, ab, ac, p, k, q, F, G, H, ad int32
	var ae, af, ag, I, l, ah, ai, J, K, aj, L int32
	_ = ab
	N = m.G0
	e = N - 16
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 1 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 8 {
		goto i
	}
	A = s
j:
	if A&255 == 6 {
		goto k
	}
	B = Fn9542(m, c, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		j = B
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[31]))
	if C == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9525(m, 5, 1, X+16, 0, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
h:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
e:
	G = d - 32
	H = d - 16
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad != 0 {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = l
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ah&64 != 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	J = 262
p:
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	K = 0
	if F == K {
		goto q
	}
	L = K
r:
	*(*int32)(unsafe.Add(a, uint32(d-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-24))) = L
	goto b
f:
	k = p
	q = p + 48
	F = 0
	goto e
c:
	E = Fn10107(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if E != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	aa = *(*int32)(unsafe.Add(a, _consts[32]))
	ab = Fn10001(m, aa, 0, 8440527, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != 0 {
		p = D
		goto f
	}
	j = 0
	goto c
i:
	b = *(*int32)(unsafe.Add(a, _consts[31]))
	if b == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if g == b {
		p = t
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if R&1 != 0 {
		goto t
	}
	x = g
u:
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(h == b)
	if h == b {
		i = y
		goto d
	}
	if h != 0 {
		x = h
		goto u
	}
	i = y
d:
	z = i
v:
	if z != 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	A = T
	goto j
t:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+288))
	n = S
	o = u - 1
x:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = base.B2i32(v == b)
	if v == b {
		i = w
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto x
	}
	i = w
	goto d
w:
	z = 0
	goto v
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	j = U
	goto c
l:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
s:
	k = 0
	q = E
	F = 1
	goto e
m:
	Fn11796(m, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11796(m, af+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	J = 6
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	L = 776
	goto r
}
func Fn6225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, r, K, d, L, e, b, N, k, f, O, s, P, l, n, t int32
	var u, v, g, w, h, x, Q, o, R, y, z, S, T, A, U, V int32
	var p, W, X, Y, B, C, Z, D, c, aa, ab, ac, ad, q, E, i int32
	var F, ae, af, G, H, ag, j, ah, ai, I int32
	_ = ac
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[33]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto f
	}
	p = b
g:
	if p == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, X+16, 0, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
e:
	r = 1
	Fn9524(m, r, r)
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
		return
	}
a:
	return
c:
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if B != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		o = k
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == b {
		o = k
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto l
	}
	v = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto b
	}
	if g != 0 {
		v = g
		goto m
	}
	h = w
b:
	x = h
n:
	if x == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	o = Q
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if y != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, _consts[34]))
	if z != 0 {
		goto p
	}
q:
	A = 0
	Fn11869(m, A, 8491073, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
o:
	V = *(*int32)(unsafe.Add(a, _consts[33]))
	p = V
	goto g
l:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+288))
	l = P
	n = s - 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto b
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto s
	}
	h = u
	goto b
r:
	x = 0
	goto n
p:
	S = *(*int32)(unsafe.Add(a, uint32(z)+16))
	T = *(*int32)(unsafe.Add(a, _consts[32]))
	if S == T {
		goto c
	}
	goto q
h:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
t:
	Z = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if Z != 1 {
		goto u
	}
	D = 0
v:
	c = *(*int32)(unsafe.Add(a, uint32(C+D)))
	if c == 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = Fn9569(m, l1, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(q-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(q-16))) = c
	*(*int32)(unsafe.Add(a, uint32(q-12))) = aa
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = i
	F = 6
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ae&64 != 0 {
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
	G = 262
y:
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = j
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ah&64 != 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
	I = 262
A:
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = I
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	if C != 0 {
		goto t
	}
	goto k
u:
	D = 4
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
x:
	G = F
	goto y
z:
	I = F
	goto A
}
func Fn6510(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, aW, aX, aY, aZ, a0, k, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var A, e, a9, B, C, n, l, f, ba, c, D, bb, E, bc, F, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, G, o, H, I, J, K, L int32
	var p, q, r, N, O, P, Q, R, S, T, U, g, V, W, h, X int32
	var Y, i, Z, aa, j, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, s, t, ay, az int32
	var aA, aB, aC, aD, aE, aF, u, v, aG, aH, aI, aJ, aK, aL, aM, w int32
	var x, aN, aO, aP, aQ, aR, aS, y, z, aT, aU, bn, bo, aV, bp, bq int32
	var br, bs, bt, bu, bv int32
	var bw int64
	_ = br
	d = m.G0
	b = d + -64
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -12
	aX = Fn9560(m, aW, 8509582, d+-48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if k <= 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a3 != 24 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a6 != 32 {
		goto g
	}
	A = k&2147483640 + 24
	if uint32(A) < uint32(k) {
		goto h
	}
	e = Fn9485(m, A)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = 16
	n = e + C
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(B)
	bw = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ba = m.G0
	c = ba - 32
	m.G0 = c
	D = 12
	bb = *(*int32)(unsafe.Add(a, uint32(l+D)))
	E = 8
	bc = *(*int32)(unsafe.Add(a, uint32(l+E)))
	F = 4
	bd = *(*int32)(unsafe.Add(a, uint32(l+F)))
	be = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(f+C)))
	bi = *(*int32)(unsafe.Add(a, uint32(f+D)))
	bj = *(*int32)(unsafe.Add(a, uint32(f+E)))
	bk = *(*int32)(unsafe.Add(a, uint32(f+F)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	G = bl
	o = bm
	H = 857760878
	I = 1634760805
	J = 2036477234
	K = bb
	L = bd
	p = bi
	q = bj
	r = bk
	N = be
	O = bf
	P = bh
	Q = 1797285236
	R = bc
	S = bg
	T = 10
i:
	U = o + I
	g = 16
	V = base.I32_rotl(G^U, g)
	W = V + P
	h = 12
	X = base.I32_rotl(W^o, h)
	Y = X + U
	i = 8
	Z = base.I32_rotl(Y^V, i)
	aa = Z + W
	j = 7
	ab = base.I32_rotl(aa^X, j)
	ac = p + Q
	ad = base.I32_rotl(K^ac, g)
	ae = ad + N
	af = base.I32_rotl(ae^p, h)
	ag = af + ac
	ah = ab + ag
	ai = J + q
	aj = base.I32_rotl(R^ai, g)
	ak = aj + O
	al = base.I32_rotl(ak^q, h)
	am = al + ai
	an = base.I32_rotl(am^aj, i)
	ao = base.I32_rotl(ah^an, g)
	ap = H + r
	aq = base.I32_rotl(L^ap, g)
	ar = aq + S
	as = base.I32_rotl(ar^r, h)
	at = as + ap
	au = base.I32_rotl(at^aq, i)
	av = au + ar
	aw = ao + av
	ax = base.I32_rotl(aw^ab, h)
	s = ax + ah
	t = base.I32_rotl(s^ao, i)
	ay = t + aw
	az = base.I32_rotl(ad^ag, i)
	aA = az + ae
	aB = base.I32_rotl(aA^af, j)
	aC = aB + am
	aD = base.I32_rotl(aC^au, g)
	aE = aD + aa
	aF = base.I32_rotl(aE^aB, h)
	u = aF + aC
	v = base.I32_rotl(u^aD, i)
	aG = v + aE
	aH = ak + an
	aI = base.I32_rotl(aH^al, j)
	aJ = aI + at
	aK = base.I32_rotl(aJ^Z, g)
	aL = aK + aA
	aM = base.I32_rotl(aL^aI, h)
	w = aM + aJ
	x = base.I32_rotl(w^aK, i)
	aN = x + aL
	aO = base.I32_rotl(as^av, j)
	aP = aO + Y
	aQ = base.I32_rotl(aP^az, g)
	aR = aQ + aH
	aS = base.I32_rotl(aR^aO, h)
	y = aS + aP
	z = base.I32_rotl(y^aQ, i)
	aT = z + aR
	aU = T - 1
	if aU != 0 {
		G = x
		o = base.I32_rotl(ay^ax, j)
		H = w
		I = y
		J = u
		K = z
		L = v
		p = base.I32_rotl(aG^aF, j)
		q = base.I32_rotl(aN^aM, j)
		r = base.I32_rotl(aT^aS, j)
		N = aN
		O = aT
		P = aG
		Q = s
		R = t
		S = ay
		T = aU
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c+28))) = z
	*(*int32)(unsafe.Add(a, uint32(c+24))) = t
	*(*int32)(unsafe.Add(a, uint32(c+20))) = v
	*(*int32)(unsafe.Add(a, uint32(c+16))) = x
	*(*int32)(unsafe.Add(a, uint32(c+12))) = s
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u
	*(*int32)(unsafe.Add(a, uint32(c+4))) = w
	bn = Fn27448(m, n, bw, l+16, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.G0 = c + 32
	if bn != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	bt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(n+bt))) = uint8(bu)
b:
	m.G0 = b - -64
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11865(m, 1, 9230632, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aZ = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn6476(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
e:
	a1 = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn9536(m, a1, 1, 9211844, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
f:
	a4 = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn9536(m, a4, 2, 8748975, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
g:
	a7 = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn9536(m, a7, 3, 8747333, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
j:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aV&64 != 0 {
		goto c
	}
	if aV&128 != 0 {
		goto k
	}
	Fn9438(m, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	bq = *(*int32)(unsafe.Add(a, _consts[36]))
	br = Fn9980(m, bq, 8590594, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
k:
	Fn27978(m, e)
	a = m.M
	goto c
}
func Fn6706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, j, e, s, g, t, f, u, v, k, b, w, d, x, l, y int32
	var z, A, h, B, C, i, c, n, D, o, E, p, F, G, H, I int32
	var q, J, K, L, N, O, P int32
	_ = O
	r = m.G0
	j = 16
	e = r - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = l1 + j
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	f = Fn9262(m, g, 8, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	if f != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(k) < 2 {
		goto d
	}
	b = k - 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	if w != 47 {
		goto d
	}
	d = Fn9485(m, b&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if b != 0 {
		goto k
	}
l:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(y)
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	B = *(*int32)(unsafe.Add(a, _consts[34]))
	if B != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C == 0 {
		goto f
	}
	i = l0 - -64
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p != 0 {
		goto o
	}
h:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(H)
p:
	if s&4096 == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I != 46 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if q == 0 {
		goto g
	}
	if q != 46 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	if J == 0 {
		goto g
	}
b:
	m.G0 = e + 16
	return
a:
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = v | 128
	goto j
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if z&64 != 0 {
		h = l1
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
	h = l1
	goto e
k:
	base.MemoryCopy(m, l, g, b)
	goto l
f:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, _consts[34]))
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	N = *(*int32)(unsafe.Add(a, _consts[38]))
	O = Fn10001(m, N, 0, 9282896, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	o = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	if n&128 != 0 {
		goto q
	}
	Fn9438(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto n
q:
	Fn27978(m, c)
	a = m.M
	goto c
o:
	F = Fn9263(m, p, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto p
	}
	goto h
	goto h
}
func Fn6764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, u, b, c, v, w, x, y, n, z, o, A, g, B, C, D int32
	var E, F, p, G, H, I, J, h, i, l, K, q, j, L, r, s int32
	var d, e, f, N, t, O int32
	var P, Q int64
	k = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	v = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(k)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 35
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	x = Fn9560(m, w, 9287423, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	n = c - 4128
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if B&64 == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c-4116))) = g
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c-4120))) = E
	*(*int32)(unsafe.Add(a, uint32(c-4152))) = D
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	p = b + 24
	if p != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[41])) = F
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	H = Fn6725(m, c-4168, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, _consts[41])) = base.I64_rotl(Q, int64(32))
	if H == -1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	h = *(*int32)(unsafe.Add(a, uint32(J)+96))
	i = Fn27955(m, h)
	a = m.M
	if uint32(i) < 2 {
		d = i
		goto c
	}
	l = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i+h-l))))
	q = i - base.B2i32(K == 47)
	if uint32(q) < 2 {
		d = l
		goto c
	}
	j = q
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j+(h-1)))))
	if L == 47 {
		goto j
	}
	r = 1
	s = j - r
	if uint32(r) < uint32(s) {
		j = s
		goto i
	}
	d = l
c:
	e = d - base.B2i32(d != 0)
	f = Fn9485(m, e&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	if e != 0 {
		goto k
	}
l:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c-4160))) = f
b:
	m.G0 = b + 48
	return
a:
	return
d:
	o = 0
	Fn11869(m, o, 8872095, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	goto f
g:
	P = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_rotl(P, int64(32))
	goto h
j:
	d = j
	goto c
k:
	base.MemoryCopy(m, t, h, e)
	goto l
}
func Fn6771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, g, u, v, b, i, w, j, x, c, d, y, z, k, e, A int32
	var B, l, C, n, D, E, o, F, p, G, H, I, J, K, L, N int32
	var O, P, Q, h, R, S, q, f, T, U, r, V, s, W, X int32
	_ = P
	t = m.G0
	g = t - 16
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = b - 4128
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto f
	}
	c = b - 4096
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto g
	}
	p = 1
	G = Fn6772(m, b-4168, p, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if R&64 != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	q = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto k
	}
l:
	s = b - 4104
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if W == 0 {
		goto b
	}
	Fn11796(m, b-4112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
b:
	m.G0 = g + 16
	return
e:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
f:
	j = 0
	Fn11869(m, j, 8894106, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	k = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto o
	}
p:
	n = b - 4104
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D != 0 {
		goto q
	}
r:
	o = b - 4088
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
	goto b
m:
	k = 6
	goto n
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	Fn9438(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto p
q:
	Fn11796(m, b-4112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto r
h:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = Fn9237(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(b-4152)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	O = *(*int32)(unsafe.Add(a, _consts[40]))
	P = Fn10001(m, O, 0, 9035849, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	goto b
i:
	q = 6
	goto j
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	r = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto d
	}
	Fn9438(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto l
}
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, e, f, t, u, l, c, v, h, w, n, x, i, y, o int32
	var z, A, g, B, d, C, j, D, p, E, k, F, q, G, H, I int32
	var J, r, K int32
	var L, N int64
	s = m.G0
	b = s - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto c
	}
	if l3&2 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g != 0 {
		goto f
	}
g:
	if l3&1 != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
b:
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	if r != 0 {
		goto c
	}
	Fn9438(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u - l
	if l3&l == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w - n
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	L = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = y - n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	if o == i {
		goto n
	}
o:
	Fn11796(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t + 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn11796(m, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto m
n:
	Fn9438(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B + 1
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D - p
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	N = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = F - p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	if q == k {
		goto s
	}
d:
	Fn11796(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn11796(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto r
s:
	Fn9438(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, G, b, H, p, I, n, J, K, q, L, N, g, O, r, s int32
	var P, t, h, u, Q, R, i, j, k, l, S, v, w, x, y, z int32
	var c, A, B, C, T, D, U, V, o, E, d, e, W, F, X int32
	f = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 2 {
		goto h
	}
	n = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 4 {
		goto i
	}
	q = 1
	L = Fn9548(m, n, b+12, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	i = n
	j = q
	k = f
	l = 9
b:
	Fn9525(m, l, j, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	x = 8
	y = (w<<(uint(x)%32) | int32(uint32(w)>>(uint(x)%32))) & 65535
	z = v + 16
	c = -216
j:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	B = 8
	if (A<<(uint(B)%32)|int32(uint32(A)>>(uint(B)%32)))&65535 == y {
		goto k
	}
l:
	D = c + 12
	if D != 0 {
		c = D
		goto j
	}
	o = 0
m:
	if o == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	d = Fn27955(m, E)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	F = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(X)
	goto d
h:
	p = 2
	Fn9524(m, p, p)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		i = f
		j = f
		k = f
		l = 1
		goto b
	}
a:
	return
c:
	g = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O != 6 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t != 0 {
		h = t
		goto f
	}
	v = 0
	goto e
i:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	goto c
f:
	u = 16
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = Fn27955(m, h+u)
	a = m.M
	if Q == R {
		v = h
		goto e
	}
	i = g
	j = 2
	k = u
	l = 9
	goto b
q:
	r = 2
	s = Fn9542(m, g, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto f
	}
	i = g
	j = r
	k = 16
	l = 9
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[44])) = C
	*(*int32)(unsafe.Add(a, _consts[45])) = y
	*(*int32)(unsafe.Add(a, _consts[46])) = 25665072
	U = 25665056
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, _consts[48])) = V
	o = U
	goto m
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	if z == 0 {
		goto g
	}
	T = Fn27948(m, C, z)
	a = m.M
	if T == 0 {
		goto g
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	base.MemoryCopy(m, F, E, d)
	goto p
}
func Fn7350(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, F, b, j, s, G, k, H, I, t, u, J, l, v, c, w int32
	var x, y, z, K, d, n, L, N, A, O, P, B, C, D, o, p int32
	var q, r, Q, f, E, g, R, h, S, T, U, V, W, X, Y, Z int32
	var i int64
	e = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-4) <= 4294967292 {
		goto f
	}
	k = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto g
	}
	t = 1
	u = Fn9542(m, k, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u != 0 {
		l = u
		goto c
	}
	B = k
	C = t
	D = 4
h:
	o = 9
	p = B
	q = D
	r = C
d:
	Fn9525(m, o, r, 0, q, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
b:
	if c&-32 == 2147483616 {
		goto j
	}
k:
	if f != 0 {
		goto l
	}
	E = 5672
m:
	g = Fn9485(m, c+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
o:
	h = g + c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(h))) = i
	S = Fn11253(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn11396(m, g, 0, U, E, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto p
	}
q:
	Fn9438(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto i
f:
	s = 1
	Fn9524(m, s, 3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		o = s
		p = e
		q = e
		r = e
		goto d
	}
a:
	return
c:
	v = 1
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if j == v {
		goto r
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 3 {
		d = v
		goto e
	}
	x = 2
	if w != x {
		goto s
	}
	d = 0
e:
	if j != 3 {
		f = d
		goto b
	}
	n = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto t
	}
	A = 3
	O = Fn9548(m, n, b+12, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		f = d
		goto b
	}
	B = n
	C = A
	D = 0
	goto h
g:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = I
	goto c
r:
	f = 0
	goto b
s:
	y = l0 - -64
	z = Fn9545(m, y, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if z != 2 {
		d = base.B2i32(z != 0)
		goto e
	}
	o = 9
	p = y
	q = x
	r = 2
	goto d
t:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	f = d
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	E = 5673
	goto m
n:
	base.MemoryCopy(m, g, l+16, c)
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto q
}
func Fn7422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, K, b, i, r, L, j, N, s, t, O, u, k, v, P, Q int32
	var w, o, p, R, S, x, T, U, y, z, A, B, C, V, g, D int32
	var E, F, G, c, d, e, f, W, X, Y, Z, h, H, I, aa, l int32
	var q, ab, ac, ad, ae, J, af int32
	n = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 511
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-5) <= 4294967291 {
		goto h
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 6 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != 0 {
		k = u
		goto e
	}
	w = 0
j:
	o = 0
	if i == 1 {
		h = o
		goto c
	}
	p = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto k
	}
	x = 2
	T = Fn9548(m, p, b+12, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto f
	}
	c = p
	d = 9
	e = o
	f = x
b:
	Fn9525(m, d, f, 0, e, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
d:
	Fn9208(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = Fn9260(m, w+16, ac, q|8, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto m
	}
	J = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	Fn9209(m, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
c:
	H = *(*int32)(unsafe.Add(a, _consts[37]))
	if H != 0 {
		l = H
		q = h
		goto d
	}
	I = Fn9266(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = I
	l = I
	q = h
	goto d
o:
	X = *(*int32)(unsafe.Add(a, _consts[51]))
	Y = Fn11503(m, E, 8435288, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Y
	q = g
	goto d
h:
	r = 1
	Fn9524(m, r, 4)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = n
		d = r
		e = n
		f = n
		goto b
	}
a:
	return
e:
	v = 16
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = Fn27955(m, k+v)
	a = m.M
	if P == Q {
		w = k
		goto j
	}
	c = j
	d = 9
	e = v
	f = 1
	goto b
i:
	s = 1
	t = Fn9542(m, j, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t != 0 {
		k = t
		goto e
	}
	c = j
	d = 9
	e = 16
	f = s
	goto b
f:
	if uint32(i) < 3 {
		h = o
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y == 3 {
		g = 1
		goto g
	}
	z = 2
	if y != z {
		goto p
	}
	g = 0
g:
	D = 4
	if i != D {
		h = g
		goto c
	}
	E = l0 + 96
	F = 9
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if G == F {
		goto o
	}
	if G == 1 {
		h = g
		goto c
	}
	c = E
	d = F
	e = 15
	f = D
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	goto f
p:
	A = 3
	B = l0 + 80
	C = Fn9545(m, B, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 2 {
		g = base.B2i32(C != 0)
		goto g
	}
	c = B
	d = 9
	e = z
	f = A
	goto b
m:
	J = 3
	goto n
}
func Fn8255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, t, u, aa, h, ab, F, v, e, i, w, d, j, G, H, ac int32
	var ad, I, ae, x, J, af, y, K, L, ag, N, ah, O, b, P, c int32
	var k, l, Q, R, f, n, S, z, A, T, ai, B, U, V, W, o int32
	var C, p, q, r, aj, X, ak, Y, al, Z, am, D, E, s int32
	g = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == g {
		s = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		s = g
		goto c
	}
	if t != u {
		goto f
	}
g:
	s = 1
c:
	return s
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l2, u-t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	if h == 0 {
		s = g
		goto c
	}
	F = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v - e
	if 3 <= uint32(i) {
		goto i
	}
	f = F
	n = h
j:
	if uint32(i) <= uint32(f) {
		E = n
		goto d
	}
	S = (v - (f + e)) & 3
	if S == 0 {
		goto k
	}
	z = n
	A = f
	T = S
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A+e))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ai)
	B = 1
	U = A + B
	V = z + B
	W = T - B
	if W != 0 {
		z = V
		A = U
		T = W
		goto l
	}
	o = V
	C = U
m:
	if 4294967292 < uint32(f-v+e) {
		E = o
		goto d
	}
	p = 0
n:
	q = p + o
	r = p + (C + e)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aj)
	X = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r+X))))
	*(*uint8)(unsafe.Add(a, uint32(q+X))) = uint8(ak)
	Y = 2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r+Y))))
	*(*uint8)(unsafe.Add(a, uint32(q+Y))) = uint8(al)
	Z = 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r+Z))))
	*(*uint8)(unsafe.Add(a, uint32(q+Z))) = uint8(am)
	D = p + 4
	if uint32(C+D) < uint32(i) {
		p = D
		goto n
	}
	E = D + o
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto g
h:
	return 0
i:
	w = F
	d = h
	j = 2
o:
	G = w + e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H != 37 {
		goto p
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(j+e))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(G+1))))
	I = (ad - 48) & 255
	if uint32(I) <= 54 {
		goto q
	}
	x = 0
r:
	J = (ac - 48) & 255
	if uint32(J) <= 54 {
		goto s
	}
	y = 0
t:
	K = x<<4 + y
	L = K - 45
	if uint32(L) <= 81 {
		goto u
	}
	N = 0
v:
	if N != 0 {
		goto w
	}
	ah = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	switch x {
	case 0:
		O = 48
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	case 11:
		goto I
	case 12:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	default:
	}
	O = 70
x:
	b = O
a:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	switch y {
	case 0:
		P = 48
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 11:
		goto X
	case 12:
		goto Y
	case 13:
		goto Z
	case 14:
		goto aa
	default:
	}
	P = 70
M:
	c = P
b:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(c)
	k = j
	l = d + 3
e:
	Q = k + 1
	R = k + 3
	if uint32(R) < uint32(i) {
		w = Q
		d = l
		j = R
		goto o
	}
	f = Q
	n = l
	goto j
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	k = w
	l = d + 1
	goto e
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[52]))))
	x = ae
	goto r
s:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[52]))))
	y = af
	goto t
u:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[53]))))
	N = ag
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	k = j
	l = d + 1
	goto e
L:
	b = 69
	goto a
K:
	b = 68
	goto a
J:
	b = 67
	goto a
I:
	b = 66
	goto a
H:
	b = 65
	goto a
G:
	b = 57
	goto a
F:
	b = 56
	goto a
E:
	b = 55
	goto a
D:
	b = 54
	goto a
C:
	b = 53
	goto a
B:
	b = 52
	goto a
A:
	b = 51
	goto a
z:
	b = 50
	goto a
y:
	b = 49
	goto a
aa:
	c = 69
	goto b
Z:
	c = 68
	goto b
Y:
	c = 67
	goto b
X:
	c = 66
	goto b
W:
	c = 65
	goto b
V:
	c = 57
	goto b
U:
	c = 56
	goto b
T:
	c = 55
	goto b
S:
	c = 54
	goto b
R:
	c = 53
	goto b
Q:
	c = 52
	goto b
P:
	c = 51
	goto b
O:
	c = 50
	goto b
N:
	c = 49
	goto b
k:
	o = n
	C = f
	goto m
}
func Fn8821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, C, D, b, h, E, q, e, F, r, G, H, I, J, K, L int32
	var k, c, i, s, t, N, O, P, u, Q, R, S, v, l, n, w int32
	var T, U, V, x, f, W, o, X, p, Y, y, z, d, A, Z int32
	var j, B, aa, ab int64
	g = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < g {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int64)(unsafe.Add(a, uint32(b)+624))
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(j) < uint64(B) {
		goto d
	}
	z = 0
	if j != B {
		d = z
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j + 1
	d = z
a:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	A = 0
e:
	Z = m.G0
	m.G0 = Z + 32
	return A
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+716))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+52)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+780))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, E+base.I32_wrap_i64(j)<<3, h, e, F, H, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	if K != 0 {
		A = 1
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	if e != 1 {
		goto g
	}
	n = g
h:
	w = h + n<<4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if T == 6 {
		goto i
	}
	x = g
j:
	*(*int32)(unsafe.Add(a, uint32(k+n<<2))) = x
b:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa + 1
	f = 1
	W = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if W != f {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	if o == 0 {
		d = f
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if X != 0 {
		goto k
	}
	p = 38
l:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == Y {
		d = f
		goto a
	}
	y = o + p<<3
	ab = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ab + 1
	d = f
	goto a
f:
	return 0
g:
	c = h
	i = k
	s = g
m:
	t = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if N == 6 {
		goto n
	}
	u = t
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if Q == 6 {
		goto p
	}
	v = t
q:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = v
	l = s + 2
	if e&-2 != l {
		c = c + 32
		i = i + 8
		s = l
		goto m
	}
	if e&1 == 0 {
		goto b
	}
	n = l
	goto h
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = P
	goto o
p:
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = S
	goto q
i:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = V
	goto j
k:
	p = 40
	goto l
}
func Fn9105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, o, p, q, r, s, f, t, u, h, d, v, b, c, e, w int32
	var x, y, z, i, j, k, l, A, n, B int32
	var C, D, E, F int64
	g = m.G0
	if uint32(l1) < 6 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o != 72 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if p != 84 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if q != 84 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if r != 80 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if s != 95 {
		goto a
	}
	f = l1 - 4
	if 32769 <= uint32(f) {
		goto f
	}
	h = g - (f+15)&-16
	m.G0 = h
	d = h
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	b = d + 1
	c = l0 + 6
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e != 95 {
		goto h
	}
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	i = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if j == 0 {
		b = b + i
		c = c + i
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(j)
	k = 2
	b = b + k
	c = c + k
	goto c
b:
	m.G0 = g
	return
a:
	switch l1 - 12 {
	case 0:
		goto i
	default:
		goto b
	case 2:
		goto j
	}
f:
	t = Fn9485(m, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = t
		goto g
	}
d:
	return
k:
	l = c + 1
	if uint32((e-65)&255) <= 25 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	b = b + 1
	c = l
	goto c
h:
	if e != 0 {
		goto k
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	Fn9578(m, l4, d, l1-5, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if uint32(f) < 32769 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	m.G0 = g
	return
l:
	A = e | 32
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	b = b + 1
	c = l
	goto c
e:
	Fn9578(m, l4, n, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	goto b
j:
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l0+6)))
	if E^6869201391320977219|(F^5211869070270160724) != 0 {
		goto b
	}
	n = 8737307
	goto e
i:
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l0+8))))
	if C^6869201391320977219|(D^1162893652) != 0 {
		goto b
	}
	n = 8815322
	goto e
}
func Fn9427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, r, P, Q, s, R, t, u, v, w, l, c, S, T, x, U int32
	var V, d, y, W, z, X, Y, e, A, B, f, C, b, Z, D, E int32
	var aa, n, F, G, ab, H, ac, ad, g, h, I, i, j, J, ae, K int32
	var af, L, o, p, q, N, O, ag int32
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = base.B2i32(k <= Q)
	if s == k {
		goto c
	}
	v = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	l = k
e:
	c = *(*int32)(unsafe.Add(a, uint32(w+l<<2)))
	if s == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	e = V
a:
	A = r + c<<5
	B = A + 20
	f = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = base.B2i32(f == 0)
	if f == 0 {
		i = B
		j = C
		goto b
	}
	if l1 == f {
		i = B
		j = C
		goto b
	}
	b = f
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z < 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = ad
i:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	I = base.B2i32(h == 0)
	if h == 0 {
		i = g
		j = I
		goto b
	}
	if l1 != h {
		b = h
		goto g
	}
	i = g
	j = I
b:
	if j == 0 {
		goto j
	}
k:
	J = l + 1
	if J != v {
		l = J
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	K = ae
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = af + K<<2
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	if l1 != o {
		goto m
	}
	N = o
	O = L
n:
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = -1
	*(*int32)(unsafe.Add(a, uint32(r+P<<5)+16)) = 0
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	u = *(*int32)(unsafe.Add(a, uint32(R+t*56)+20))
	if u == 0 {
		K = t
		goto l
	}
	v = u
	goto d
o:
	d = 0
	y = x
p:
	W = *(*int32)(unsafe.Add(a, uint32(d+w)))
	if W == c {
		goto q
	}
	z = y - 1
	if z != 0 {
		d = d + 4
		y = z
		goto p
	}
	e = 0
	goto a
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	x = *(*int32)(unsafe.Add(a, uint32(S+T*56)+20))
	if x != 0 {
		goto o
	}
	e = 0
	goto a
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(X+d)))
	e = Y
	goto a
h:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if c != aa {
		goto r
	}
	H = D
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = ac + H<<2
	goto i
r:
	n = E + 4
	F = D
t:
	G = F + 1
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if c != ab {
		n = n + 4
		F = G
		goto t
	}
	H = G
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	goto k
m:
	p = o
u:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != l1 {
		p = q
		goto u
	}
	N = q
	O = p
	goto n
}
func Fn9781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, i, q, c, r, s, d, j, t, u, e, k, l, v, w int32
	var f, x, y, z, A, B, C, D, g, E, n, F, G, H, I, J int32
	var K, o, L, h, N, O int32
	_, _ = G, I
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 30719
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(i-3) <= 4294967293 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 1 {
		goto g
	}
	j = l0 + 48
	t = Fn9627(m, j, b+32, b+12, b+4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto h
	}
	k = 9
i:
	if e != 0 {
		goto j
	}
	l = 13
k:
	Fn9525(m, k, 1, e, l, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
f:
	Fn9524(m, 1, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
d:
	Fn9622(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 1 {
		goto c
	}
	f = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 4 {
		goto l
	}
	z = Fn9548(m, f, b+8, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9525(m, 9, 2, B, 0, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	goto d
h:
	k = 11
	goto i
j:
	l = 0
	goto k
c:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if D == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[57]))
	E = *(*int32)(unsafe.Add(a, _consts[58]))
	n = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
e:
	G = Fn11746(m, 25636568, 25636528)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn11746(m, 25636584, 25636536)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if K == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[56])) = o
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[58])) = L
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[57])) = h
	if o&65280 != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[59])) = O
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	goto b
n:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	goto o
}
func Fn9902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, r, s, f, t, X, u, Y, v, c, g, Z, w, x int32
	var aa, y, z, A, B, h, d, C, ab, D, i, j, E, ac, F, ad int32
	var G, k, H, l, I, ae, af, ag, ah, ai, e, J, aj, K, n, o int32
	var L, ak, N, al, O, p, P, q, Q, R, am, an, ao, ap int32
	var aq, ar, S, T, U int64
	V = m.G0
	b = V - 48
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W != 1 {
		goto g
	}
h:
	m.G0 = b + 48
	return
i:
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	an = Fn9847(m, b+16, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	Fn11865(m, 64, 8470906, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = r + 16
	f = l0 + 4
	t = 0
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	if X&8 != 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if e != aj {
		goto c
	}
	K = J + 16
	if K == s {
		goto l
	}
	if e == 0 {
		goto b
	}
	n = K
	o = s
	L = e
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[60]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[60]))))
	if N == O {
		goto n
	}
	q = N - O
d:
	if q == 0 {
		goto i
	}
c:
	Q = 1
	R = t + Q
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(R) < uint32(am-Q) {
		f = f + 8
		t = R
		goto j
	}
	goto h
k:
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	u = b + 24
	Y = m.G0
	v = 32
	c = Y - v
	m.G0 = c
	g = b + v
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if Z&64 != 0 {
		goto o
	}
	y = g
	z = b + 40
p:
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	B = A + 16
	h = y
q:
	d = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d == ab {
		goto r
	}
s:
	I = h + 8
	if uint32(I) < uint32(z) {
		h = I
		goto q
	}
	m.G0 = c + 32
	goto c
o:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = w + 4
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	y = x
	z = x + aa<<3
	goto p
t:
	S = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	ae = Fn9847(m, c+16, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	ag = Fn9847(m, c+8, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	Fn11865(m, 64, 9034809, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	D = C + 16
	if D == B {
		goto u
	}
	if d == 0 {
		goto e
	}
	i = D
	j = B
	E = d
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[60]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[60]))))
	if F == G {
		goto w
	}
	l = F - G
f:
	if l == 0 {
		goto t
	}
	goto s
u:
	l = 0
	goto f
e:
	l = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto f
w:
	k = 1
	H = E - k
	if H != 0 {
		i = i + k
		j = j + k
		E = H
		goto v
	}
	goto e
a:
	return
l:
	q = 0
	goto d
b:
	q = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto d
n:
	p = 1
	P = L - p
	if P != 0 {
		n = n + p
		o = o + p
		L = P
		goto m
	}
	goto b
	goto b
}
func Fn10238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, c, p, q, G, H, I, r, J, K, d, e, L, N int32
	var g, O, s, h, i, j, t, u, v, k, w, l, P, Q, f, R int32
	var x, S, y, T, U, V, z, W, A, X, Y, Z, aa, ab, ac, B int32
	var C, ad, ae, af, D int32
	var ag, ah, ai, aj, n, o float64
	_ = ab
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + F
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto k
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == I {
		goto c
	}
f:
	return l1 + 56
g:
	return D
c:
	ab = 25491588
	ac = *(*int32)(unsafe.Add(a, _consts[61]))
	B = ac - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if ad != 1 {
		D = C
		goto g
	}
	ae = Fn10119(m, l0, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
b:
	Z = Fn10233(m, l0, l1, c, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = Z
	goto g
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if K != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if L <= 57 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != O {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto s
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if R == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	y = S - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if V == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	if f == 0 {
		goto f
	}
	goto c
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto c
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto u
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	aj = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ai
	o = aj
	goto e
k:
	switch p - 5 {
	case 0:
		goto t
	case 1:
		goto o
	default:
		goto b
	}
l:
	if q != 5 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(G)
	o = ag
	goto e
u:
	if r != 4 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ah
	o = base.F64_convert_i32_s(J)
	goto e
v:
	P = Fn11707(m, d, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto d
p:
	N = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if N < 58 {
		goto v
	}
	goto q
s:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto r
	}
	l = h
	goto h
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, q, r, A, B, f, C, i, D, E, b, s, F, G, j int32
	var H, I, J, K, L, t, N, k, O, c, P, Q, h, l, R, u int32
	var S, g, n, T, U, o, v, V, e, W, w, X, Y, Z, aa, p int32
	var ab, x, ac, y, ad, ae, af int32
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if A == 0 {
		goto f
	}
	f = r
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D == 12 {
		goto h
	}
	b = i
i:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if F == s {
		c = b
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if G == 10 {
		goto j
	}
	k = b
k:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	c = k
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P == 10 {
		goto l
	}
	h = f
m:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if u&65280 == 0 {
		g = c
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	g = c
d:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + U
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if v&65280 != 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	w = W - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y&-1008 != 0 {
		goto a
	}
	Fn11207(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ab == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return af + 28
f:
	Fn10097(m, q, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = 25636024
		goto g
	}
b:
	return 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	b = E
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if H != 0 {
		goto q
	}
	t = j + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if N == 0 {
		c = t
		goto c
	}
	k = t
	goto k
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = Fn10099(m, b, f, 8, int32(uint32(J)>>31), d+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
	goto d
l:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	h = Q + 8
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	goto o
p:
	Fn11795(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, v, c, w, i, n, o, x, y, f, z, b, p, q, A, r int32
	var g, B, C, D, s, E, d, j, F, G, k, H, I, J, e, K int32
	var L, h, N, O, P, Q, R, t, S, T, u, U, V int32
	var W int64
	l = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x == l {
		goto e
	}
	f = o
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if p != 8 {
		goto g
	}
	r = i
h:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B != 6 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	d = l
	j = C
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	k = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 5, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch R {
	case 0:
		goto l
	default:
		t = k
	case 15:
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = t
b:
	if d == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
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
e:
	Fn10097(m, n, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = 25636024
		goto f
	}
a:
	return 0
i:
	s = Fn11646(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = s
	j = s
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
o:
	Fn10091(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
g:
	switch p {
	case 0:
		goto o
	default:
		goto d
	case 10:
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if A != 8 {
		goto d
	}
	r = q + 8
	goto h
k:
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	e = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 5, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == e {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	if Q == 0 {
		t = e
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N != 1 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(e))) = W
	Fn9481(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
}
func Fn10767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, f, g, z, A, o, B, C, i, D, E, F, b, G, H int32
	var I, J, K, L, N, O, P, Q, p, R, j, S, T, q, U, c int32
	var V, W, r, k, h, X, s, Y, Z, t, u, v, l, aa, n, ab int32
	var ac, e, w, ad, x int32
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = z + A
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == B {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+60))
	b = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, d+12, D, i+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if N&12 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != f {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = P + Q
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p))) = g
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 2 {
		c = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j&1 != 0 {
		goto f
	}
	q = j
g:
	if q != 0 {
		c = b
		goto b
	}
	Fn10109(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = b
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&16 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	r = g
	k = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = h + X + 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Y != 1 {
		goto j
	}
	v = s
k:
	l = v << 4
	aa = *(*int32)(unsafe.Add(a, _consts[63]))
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(aa-n) < uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = n + l
	e = n
	w = k
m:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ad
	x = l1 + 28
n:
	m.G0 = d + 16
	return x
d:
	C = *(*int32)(unsafe.Add(a, uint32(o+4)))
	c = C
	goto b
a:
	return 0
e:
	H = *(*int32)(unsafe.Add(a, _consts[34]))
	if H == 0 {
		goto o
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = L
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn10083(m, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
f:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	T = *(*int32)(unsafe.Add(a, uint32(S+j)))
	q = T
	goto g
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = W
	k = 776
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) < uint32(h) {
		goto q
	}
	u = h
r:
	v = Z + s - u
	goto k
q:
	u = t
	goto r
l:
	ab = Fn10053(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = ab
	w = k | 262144
	goto m
}
func Fn10854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, g, y, z, d, n, o, A, B, e, p, q, C, r int32
	var h, D, E, i, F, G, H, I, c, j, J, K, f, L, N, O int32
	var P, k, Q, R, s, S, T, U, V, t, W, X, l, Y, u, Z int32
	var v, aa, ab, ac int32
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
	i = Fn11641(m, e)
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G&6 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 0
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return ac + 28
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	d = z
	goto h
i:
	Fn10097(m, n, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		e = 25636024
		goto j
	}
a:
	return 0
d:
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	Fn10852(m, h, j, b, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	t = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	Fn10314(m, d, e, l1, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N == 15 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if R&33554431 != 0 {
		goto q
	}
	s = 0
r:
	Fn10426(m, f, s, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
	goto c
p:
	Fn10426(m, f, 0, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
q:
	s = k
	goto r
}
func Fn11222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, o, B, C, D, d, E, F, G, p, H, I, J, e, K int32
	var L, N, q, O, P, Q, f, R, S, T, r, U, V, W, g, X int32
	var Y, s, b, h, t, i, u, j, Z, aa, ab, c, k, v, l, w int32
	var x, y, ac, ad, ae, n, af int32
	var ag, ah, ai, aj int64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+65)))
	if A != 0 {
		goto b
	}
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if G != 0 {
		goto d
	}
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
	if N != 0 {
		goto f
	}
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+121)))
	if T != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if s != 0 {
		goto j
	}
	j = 0
k:
	Z = Fn10115(m, z, j, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ab != 0 {
		goto l
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if x != 0 {
		goto n
	}
o:
	return Z
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == B {
		goto p
	}
	d = o
q:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = ag
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 16
	goto c
p:
	Fn11217(m, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = D
		goto q
	}
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == H {
		goto r
	}
	e = p
s:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 16
	goto e
r:
	Fn11217(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = J
	goto s
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == O {
		goto t
	}
	f = q
u:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + 16
	goto g
t:
	Fn11217(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Q
	goto u
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == U {
		goto v
	}
	g = r
w:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(g))) = aj
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + 16
	goto i
v:
	Fn11217(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = W
	goto w
j:
	h = s
	i = 0
	b = h
	t = i
x:
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if u != 0 {
		h = u
		i = b
		b = h
		t = i
		goto x
	}
	j = b
	goto k
l:
	k = j
	l = 0
	c = k
	v = l
y:
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if w != 0 {
		k = w
		l = c
		c = k
		v = l
		goto y
	}
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == ac {
		goto z
	}
	n = y
A:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af + 16
	goto o
z:
	Fn11217(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = ae
	goto A
}
func Fn11286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, L, N, r, O, P, g, s, Q, t, h, u, d, e, R, i int32
	var S, j, k, l, v, w, x, n, y, o, z, p, A, b, T, U int32
	var f, B, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, C int32
	var D, ai, E, F, c, G, aj, H, ak, al, am, an, I, J, q int32
	_, _, _ = O, Z, ad
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r&12 != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g+(s|Q)<<2)))
	if t == -1 {
		goto a
	}
	h = t + g
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if u == l1 {
		b = h
		goto e
	}
	d = h
	e = u
j:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R != s {
		goto b
	}
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != S {
		goto b
	}
	j = 0
	if i == j {
		o = j
		goto f
	}
	k = e + 16
	l = l1 + 16
	v = i
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w == x {
		goto l
	}
	o = w - x
f:
	if o == 0 {
		b = d
		goto e
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == -1 {
		goto a
	}
	p = z + g
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != l1 {
		d = p
		e = A
		goto j
	}
	b = p
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T == 12 {
		goto m
	}
	f = b
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B != 0 {
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	I = W
	J = X
	q = f
q:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = Fn11766(m, l1+16, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto h
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if af&64 == 0 {
		goto r
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + D
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = C * 24
	c = E + F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = E + (G|aj)<<2
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	I = al
	J = am
	q = c
	goto q
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab) < uint32(ac) {
		goto c
	}
	ad = Fn11287(m, l0, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	goto c
t:
	Z = Fn11266(m, l0, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	goto a
i:
	if r&8 == 0 {
		goto t
	}
	O = Fn11265(m, l0, 0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto c
	}
d:
	return
l:
	n = 1
	y = v - n
	if y != 0 {
		k = k + n
		l = l + n
		v = y
		goto k
	}
	o = j
	goto f
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	f = U
	goto n
o:
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	goto p
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah & -17
	goto s
}
func Fn11349(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, d, i, j, t, u, v, w, x, y, z, k, A, B, c int32
	var l, f, n, C, D, o, g, h, E, p, q, r, F, G, H, s int32
	var I, J, K int32
	e = m.G0
	b = e + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&512 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if x&33554431 != 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = y + (z-32)&-16
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = B
a:
	l = i & 64
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto g
	}
	g = int32(uint32(l) >> 6)
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		goto i
	}
	if g != 0 {
		goto d
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q&512 == 0 {
		goto c
	}
	if q&7168 == 0 {
		goto c
	}
	r = 0
	if base.B2i32(f == r)|base.B2i32(h == r) != 0 {
		goto k
	}
c:
	m.G0 = b - -64
	return
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	Fn11865(m, 64, 8720411, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	if f != 0 {
		goto l
	}
	s = 8402085
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	Fn11865(m, 64, 8394140, e+-48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	Fn11865(m, 64, 8870346, e+-32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == -1 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+(j-32)&-16)+8)))
	if u == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	Fn11865(m, 64, 9031737, e+-16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	c = d
	goto a
b:
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n&4096 == 0 {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if C&2 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D != 0 {
		goto n
	}
e:
	o = 0
	g = base.B2i32(n&64 == o) & base.B2i32(l != o)
	goto h
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	p = 0
	if base.B2i32(E&64 == p)&g == p {
		goto j
	}
	goto d
l:
	s = 8402094
	goto m
}
func Fn11595(m *base.Module, l0 int32) {
	a := m.M
	var L, N, b, k, O, P, Q, l, R, n, S, o, p, f, T, U int32
	var q, i, g, r, c, s, V, h, t, W, u, v, X, Y, w, x int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, e, y, aj, z, A, ak int32
	var B, C, D, E, j, al, F, am, d, G, an, H, I, ao, ap, aq int32
	var J, ar, K, as, at int32
	_, _, _, _, _ = N, X, ab, ad, ah
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&128 != 0 {
		goto i
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741824 <= uint32(af) {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	z = 1
	A = aj - z
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if y&15 == z {
		goto b
	}
	if A != 0 {
		goto b
	}
	Fn11314(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	B = l0 + 32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D != 0 {
		goto m
	}
	d = B
	G = C
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+19)))
	if an&64 == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aq == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ar - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9438(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	return
i:
	N = 25637200
	b = int32(uint32(l0) >> 3)
	k = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if O&4 != 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	S = *(*int32)(unsafe.Add(a, _consts[67]))
	o = *(*int32)(unsafe.Add(a, uint32(n+(S|b)<<2)))
	if o == -1 {
		i = k
		goto d
	}
	p = o
q:
	f = p + n
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if T != b {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if U != 0 {
		goto e
	}
	g = f
f:
	if g != 0 {
		goto r
	}
s:
	goto j
d:
	g = i
	goto f
p:
	P = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(b) < uint32(P) {
		goto t
	}
u:
	g = 0
	goto f
t:
	Q = *(*int32)(unsafe.Add(a, _consts[66]))
	l = Q + b<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 0 {
		i = l
		goto d
	}
	goto u
v:
	i = k
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != -1 {
		p = q
		goto q
	}
	goto v
r:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	c = r & -4
	switch r & 3 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	ab = Fn11311(m, c, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	ad = Fn11311(m, 25637200, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto g
x:
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s != 0 {
		goto y
	}
z:
	Fn11312(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9482(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto g
y:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = V
	t = s * 24
A:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if W == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = u & -4
	if u&3 == 0 {
		goto B
	}
	X = Fn11311(m, v, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	w = 24
	x = t - w
	if x != 0 {
		h = h + w
		t = x
		goto A
	}
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto h
a:
	return
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = Fn11311(m, 25636660, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
m:
	E = D << 4
	j = 0
C:
	Fn11594(m, l0, l0+j+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	F = j + 16
	if E != F {
		j = F
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = B + E
	G = am
	goto n
o:
	if H != 7 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11312(m, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn9482(m, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
}
func Fn11784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, O, d, P, l, n, u, c, Q, e, v, o, R, f, b int32
	var w, x, y, z, A, B, C, D, E, p, g, q, F, h, G, r int32
	var H, I, s, i, S, J, t, T int32
	var K, U, V, L, N int64
	_ = O
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = base.B2i32(j < k)
	if j < k {
		goto d
	}
	d = l0
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j < k {
		goto f
	}
	l = l1
g:
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = n + u
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = P + base.B2i32(Q < c)
	if 7 < e {
		goto a
	}
	v = e << 2
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	if o == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69]))) = R
	b = o
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	w = c << 2
	x = b + 20
	if c <= 0 {
		goto b
	}
	y = b + w + 20
	z = b + 24
	if uint32(z) < uint32(y) {
		goto i
	}
	A = z
j:
	B = (A-b-21)&-4 + 4
	if B == 0 {
		goto b
	}
	base.MemoryFill(m, x, int32(0), B)
b:
	if 0 < n {
		goto k
	}
l:
	if c <= 0 {
		t = c
		goto c
	}
	s = b + w + 16
	i = c
m:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if S != 0 {
		t = i
		goto c
	}
	J = 1
	if J < i {
		s = s - 4
		i = i - J
		goto m
	}
	t = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	return b
n:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = Fn27977(m, int32(int64(int32(4)<<(uint(e)%32))+int64(int32(20))))
	a = m.M
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(1) << (uint(e) % 32)
	b = f
	goto h
d:
	d = l1
	goto e
f:
	l = l0
	goto g
i:
	A = y
	goto j
k:
	C = 20
	D = l + C
	E = 2
	p = d + C
	g = x
	q = D
p:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F != 0 {
		goto q
	}
r:
	H = 4
	I = q + H
	if uint32(I) < uint32(D+n<<(uint(E)%32)) {
		g = g + H
		q = I
		goto p
	}
	goto l
q:
	h = 0
	K = 0
s:
	G = h + g
	U = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(p+h))))
	L = K + U + V*base.I64_extend_i32_u(F)
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(L)
	N = int64(uint64(L) >> 32)
	r = h + 4
	if uint32(p+r) < uint32(p+u<<(uint(E)%32)) {
		h = r
		K = N
		goto s
	}
	*(*uint32)(unsafe.Add(a, uint32(r+g))) = uint32(N)
	goto r
o:
	return 0
}
func Fn12021(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, v, c, w, h, f, n, x, y, z, A, i, o, j, B, k int32
	var l, C, d, D, E, b, F, G, p, H, I, J, q, r, s, K int32
	var L, N, O, t, g, P, Q, R, S, u int32
	_, _, _ = z, I, L
	e = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 < e {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[70]))
	if w <= l0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	if h == 0 {
		d = e
		goto a
	}
	f = h + l0*20
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	z = Fn27712(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[71]))
	i = n
	o = A
f:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	j = o + i*20
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = 1
	l = B - k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*uint8)(unsafe.Add(a, uint32(c+11))) = uint8(base.B2i32(l == 0))
	if l != 0 {
		d = k
		goto a
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(C)
	d = k
a:
	if d != 0 {
		goto g
	}
	b = l0
h:
	if b < 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	if F <= b {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	p = G + b*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != 1 {
		goto c
	}
	I = m.Gophper.Sock_close(m, b)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(J)
c:
	if 1023 < uint32(b) {
		goto d
	}
	q = int32(1) << (uint(b&7) % 32)
	r = int32(uint32(b) >> 3)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[74]))))
	if q&s == 0 {
		goto d
	}
	K = s & int32(int64(q)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[74]))) = uint8(K)
	L = m.Gophper.File_unlock(m, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, _consts[75]))
	if N == b {
		goto i
	}
j:
	if b < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[70]))
	if O <= b {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[71]))
	if t == 0 {
		goto b
	}
	g = t + b*20
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= P {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27978(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
b:
	S = Fn27712(m, b)
	a = m.M
	u = S
k:
	m.G0 = c + 16
	return u
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if x == 0 {
		d = e
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(y)
	i = l0
	o = h
	goto f
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if D != 1 {
		u = 0
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = E
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[75])) = -1
	goto j
}
func Fn12605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, G, H, n, o, p, q, r, b, s, I, t, d, f, u, v int32
	var w, x, c, y, J, K, L, g, N, z, O, A, P, Q, R, S int32
	var B, T, h, U, V, e, i, W, C, X, Y, D, E, Z, j, k int32
	var F, aa int32
	l = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < l {
		goto h
	}
	n = 115
	if l0 == 0 {
		j = n
		goto c
	}
	if l1 == 0 {
		j = n
		goto c
	}
	if l2 < 0 {
		goto i
	}
	b = l2
j:
	s = 0
	if b == s {
		k = s
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I-t) <= uint32(b) {
		goto k
	}
	C = t
l:
	if b != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = Y + b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	E = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(Z+D))) = uint8(E)
	j = E
c:
	k = j
d:
	if k != 0 {
		goto o
	}
	F = l2
p:
	aa = m.G0
	m.G0 = aa + 32
	return F
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l1 == 0 {
		goto q
	}
	o = Fn27955(m, l1)
	a = m.M
	p = 0
	if p < o {
		goto r
	}
	q = p
s:
	r = q
t:
	b = r
	goto j
q:
	r = 0
	goto t
r:
	q = o
	goto s
k:
	if l0 == 0 {
		i = -1
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b) < uint32(d-f) {
		e = l
		goto a
	}
	if uint32(f^2147483647) <= uint32(b) {
		i = -1
		goto e
	}
	if uint32(b) < uint32(d) {
		goto u
	}
	v = b + f
	w = v + 1
	if uint32(w) < 2147483548 {
		goto v
	}
	x = w
w:
	c = x
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J != 3 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == K {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	g = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if g == 0 {
		e = -1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = O + 1
	if A == 0 {
		goto g
	}
	base.MemoryCopy(m, g, z, A)
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[Q].(func(*base.Module, int32))(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	h = g
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if U == 3 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = c + (V ^ -1)
a:
	i = e
e:
	if i < 0 {
		k = 2
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = W
	goto l
u:
	if 1073741824 <= uint32(d) {
		goto B
	}
	u = d << 1
C:
	c = u
	goto x
B:
	u = 2147483647
	goto C
v:
	x = v + 101
	goto w
f:
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	B = m.T0[S].(func(*base.Module, int32, int32) int32)(m, y, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if B == 0 {
		e = -1
		goto a
	}
	h = B
	goto y
b:
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	goto A
m:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, X+C, l1, b)
	goto n
o:
	F = -2
	goto p
}
func Fn13053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, P, b, c, Q, s, d, e, R, t, u, l, v, n, w, x int32
	var f, o, S, T, y, U, V, z, A, W, B, X, C, Y, p, Z int32
	var aa, ab, ac, ad, ae, D, af, ag, ah, E, g, F, h, G, H, ai int32
	var I, aj, i, q, ak, al, am, an, ao, ap, aq, ar, J, as, at, au int32
	var av, aw, K, ax, L, ay, r, az, N, aA, aB, aC, aD, aE, aF, aG int32
	var j int32
	var O int64
	_ = at
	k = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	if l3 == k {
		goto k
	}
	c = l3
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = Q - 9
	if 23 < uint32(s) {
		goto f
	}
	if int32(1)<<(uint(s)%32)&8388627 == 0 {
		goto f
	}
	c = c + 1
	goto l
c:
	m.G0 = b + 32
	return j
g:
	if 0 < o {
		goto m
	}
	if o < 0 {
		j = -1
		goto c
	}
	z = 58
	A = Fn27947(m, l3, z)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if W == z {
		goto n
	}
	B = 0
o:
	if B == 0 {
		goto p
	}
	E = b + 24
	g = 0
	if l3 == g {
		i = g
		goto d
	}
	if E == 0 {
		i = g
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if F == 58 {
		i = g
		goto d
	}
	h = g
	G = F
q:
	H = G & 255
	if H == 0 {
		goto h
	}
	if H != 58 {
		goto r
	}
	I = l3 + h + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aj == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	q = I
s:
	*(*int32)(unsafe.Add(a, uint32(l5))) = q
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	al = Fn12158(m, ak, q, -1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = al
	an = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = Fn12158(m, an, l3, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	J = Fn12479(m, ar, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if J == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aF = Fn12158(m, aD, aE, -1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aF
u:
	j = 0
	goto c
k:
	o = -1
	goto g
f:
	d = 1
	e = Fn12257(m, c, -1, d)
	a = m.M
	if e == 0 {
		f = d
		goto b
	}
	if c == e {
		f = d
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if R == 58 {
		goto v
	}
	v = e
w:
	n = v
x:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = w - 9
	if 23 < uint32(x) {
		goto i
	}
	if int32(1)<<(uint(x)%32)&8388627 == 0 {
		goto i
	}
	n = n + 1
	goto x
b:
	o = f
	goto g
v:
	t = 1
	u = e + t
	l = Fn12257(m, u, -1, t)
	a = m.M
	if l == 0 {
		f = d
		goto b
	}
	if u == l {
		f = d
		goto b
	}
	v = l
	goto w
i:
	f = base.B2i32(w&255 != 0)
	goto b
m:
	S = Fn13090(m, 21)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 0
	Fn12950(m, l0, 3037, l2, S, y, l3, y)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = l3
		V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		j = V
		goto c
	}
a:
	return 0
n:
	B = A
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	C = Fn12479(m, X, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if p == 0 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ab = Fn12158(m, aa, p, -1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	D = ab
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
z:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ag = Fn12158(m, af, l3, -1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ag
	goto u
e:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ad&2 == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = ae
	goto y
d:
	q = i
	goto s
h:
	i = 0
	goto d
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+(l3+1)))))
	h = h + 1
	G = ai
	goto q
t:
	at = Fn13090(m, 21)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn12939(m, b+28, l0, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = Fn12636(m, aw, 8815843)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = Fn12636(m, K, 9343065)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = O
	r = 0
	Fn12946(m, l0, l2, 3037, 2, r, r, r, L, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		goto A
	}
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = aC
	goto c
A:
	aA = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[aA].(func(*base.Module, int32))(m, N)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn13073(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, q, r, i, f, s, j, t, e, u, v, w, x, y, z, k int32
	var l, g, n, h, A, B, C, b, D, E, F, G, H, I, o, p int32
	var J, K, L, N, O, P int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if q < c {
		goto c
	}
	if c <= 0 {
		goto d
	}
	if 536870911 < uint32(c) {
		goto e
	}
	i = 1
	f = int32(uint32(c+i)>>(uint(i)%32)) + c
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	j = f << 2
	t = *(*int32)(unsafe.Add(a, _consts[78]))
	e = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = e
	if f <= c {
		g = e
		goto b
	}
	k = c << 2
	l = j - k
	if l == 0 {
		g = e
		goto b
	}
	base.MemoryFill(m, k+e, int32(0), l)
	g = e
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	h = *(*int32)(unsafe.Add(a, uint32(g+n<<2)))
	if h != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, _consts[76]))
	b = m.T0[C].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	o = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = p + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(J+p<<(uint(o)%32)))) = b
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, L, N, O, 17, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	g = r
	goto b
d:
	f = 5
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, w, x, y, 17, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = n + 1
		return h
	}
	Fn12927(m, l0, 8638876, 8918668)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, F, G, H, 17, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
}
func Fn13214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, b, l, o, u, v, h, w, x, y, z, i, A, B, C int32
	var D, E, p, F, j, G, H, I, e, q, r, J, K, s, L, c int32
	var N, t, O, P, Q, k, R, S, T, g int32
	var f int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)+200))
	if d == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E == 0 {
		goto c
	}
	p = Fn13172(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	r = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	J = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K - r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	return e
b:
	return g
c:
	s = 0
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	c = m.T0[L].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		g = s
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+132))
	S = *(*int32)(unsafe.Add(a, uint32(k)+128))
	Fn12202(m, R, 0, S, 12, k+136)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = s
	goto b
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v - o
	if l1 == l {
		g = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 0 {
		goto h
	}
i:
	y = Fn13175(m, h, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= y {
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		g = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+132))
	B = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12202(m, A, 0, B, 12, i+136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return b
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = l1
	return b
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x != 18 {
		goto j
	}
	goto i
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+132))
	H = *(*int32)(unsafe.Add(a, uint32(j)+128))
	Fn12202(m, G, 0, H, 12, j+136)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
k:
	return 0
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	t = Fn13172(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	if t != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
l:
	return c
}
func Fn13296(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g int32
	c = 0
	for {
		d = l0 + c
		e = 0
		*(*uint16)(unsafe.Add(a, uint32(d+152))) = uint16(e)
		*(*uint16)(unsafe.Add(a, uint32(d+148))) = uint16(e)
		f = c + 8
		if f != 1144 {
			c = f
			continue
		}
		break
		break
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = 0
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = b
	return
}
func Fn14324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, E, ac, ad, F, ae, af, h, G, ag, ah, H, ai, aj, I, q int64
	var J, K, ak, al, L, r, N, am, an, O, ao, ap, i, P, aq, ar int64
	var Q, as, at, R, S, s int64
	var T, b, c, d, U, e, t, u, v, V, W, X, j, w, x, y int32
	var z, f, Y, k, A, Z, aa, g, l, n, o, p, B, C, ab int32
	D = 0
	T = 0
	if l3 <= T {
		goto b
	}
	if 4 <= uint32(l3) {
		goto c
	}
	w = l0
	x = l1
	y = l2
	z = l3
	J = D
d:
	K = J
	f = T
	Y = z
e:
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(y+f))))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(x+f))))
	L = ak + (K + al)
	*(*uint32)(unsafe.Add(a, uint32(w+f))) = uint32(L)
	r = int64(uint64(L) >> 32)
	k = f + 4
	A = Y - 1
	if A != 0 {
		K = r
		f = k
		Y = A
		goto e
	}
	if uint32(z) < 4 {
		s = r
		goto a
	}
	Z = 0
	aa = Z
	N = r
	g = Z
f:
	l = g + (w + k)
	n = g + (y + k)
	am = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	o = g + (x + k)
	an = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	O = am + (N + an)
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(O)
	p = 4
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(n+p))))
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(o+p))))
	i = 32
	P = ao + (ap + int64(uint64(O)>>(uint(i)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l+p))) = uint32(P)
	B = 8
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(n+B))))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(o+B))))
	Q = aq + (ar + int64(uint64(P)>>(uint(i)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l+B))) = uint32(Q)
	C = 12
	as = int64(*(*uint32)(unsafe.Add(a, uint32(n+C))))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(o+C))))
	R = as + (at + int64(uint64(Q)>>(uint(i)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l+C))) = uint32(R)
	S = int64(uint64(R) >> (uint(i) % 64))
	ab = aa + p
	if A != ab {
		aa = ab
		N = S
		g = g + 16
		goto f
	}
	s = S
a:
	return base.I32_wrap_i64(s)
b:
	return 0
c:
	b = l0
	c = l1
	d = l2
	U = l3
	E = D
g:
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	F = ac + (E + ad)
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(F)
	e = 4
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(d+e))))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(c+e))))
	h = 32
	G = ae + af + int64(uint64(F)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+e))) = uint32(G)
	t = 8
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(d+t))))
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(c+t))))
	H = ag + ah + int64(uint64(G)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+t))) = uint32(H)
	u = 12
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(d+u))))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(c+u))))
	I = ai + aj + int64(uint64(H)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+u))) = uint32(I)
	q = int64(uint64(I) >> (uint(h) % 64))
	v = 16
	V = b + v
	W = d + v
	X = c + v
	j = U - e
	if uint32(e) <= uint32(j) {
		b = V
		c = X
		d = W
		U = j
		E = q
		goto g
	}
	if j == 0 {
		s = q
		goto a
	}
	w = V
	x = X
	y = W
	z = j
	J = q
	goto d
}
func Fn14352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, br, c, o, p, bs, al, bt, q, h, am, an, ao, r, ap, aq int32
	var s, t, ar, as, u, v, at, w, x, au, y, z, av, aw, ax, ay int32
	var az, aA, aB, aC, bu, A, aD, aE, B, aF, C, D, aG, E, F, aH int32
	var G, H, aI, aJ, i, aK, j, aL, aM, aN, I, aO, aP, bv, k, bw int32
	var J, l, bx, aQ, K, aR, f, L, N, O, by, aS, bz, P, n, aT int32
	var aU, aV, Q, aW, aX, R, S, aY, aZ, T, U, a0, V, W, a1, X int32
	var Y, a2, a3, a4, a5, a6, a7, a8, a9, bA, Z, ba, bb, aa, bc, ab int32
	var ac, bd, ad, ae, be, af, ag, bf, bg, ah, bB, b, bh, bi, bj, ai int32
	var bC, bk, aj, g, ak, bl, bm, bD, bE, bn, bo, bp, bq, e int32
	var bF, bG int64
	d = 0
	br = m.G0
	c = br - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = o - 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bs&4 != 0 {
		goto e
	}
	if o == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(bu+p<<2)))
	aD = 0
	aE = 16
	B = int32(uint32(A) >> (uint(aE) % 32))
	if B != 0 {
		goto g
	}
	aF = aD
h:
	if B != 0 {
		goto i
	}
	C = A
j:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto k
	}
	aG = 0
l:
	if D != 0 {
		goto m
	}
	E = C
n:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto o
	}
	aH = 0
p:
	if F != 0 {
		goto q
	}
	G = E
r:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto s
	}
	aI = 0
t:
	if H != 0 {
		goto u
	}
	aJ = G
v:
	i = p<<5 | base.B2i32(A != aD) | aF | aG | aH | aI + base.B2i32(1 < uint32(aJ))
c:
	aK = base.I32_div_s(i+7, int32(8))
	if l4 == 0 {
		goto w
	}
	aN = d
	I = d
	aO = d
x:
	aP = aK + I
	if l2 == -1 {
		goto y
	}
	if aP <= l2 {
		b = l2
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bF
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bG
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < k {
		goto z
	}
	aR = k
A:
	if aR == 0 {
		goto B
	}
C:
	f = c + 8
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = N - 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if by&4 != 0 {
		goto D
	}
	if N == 0 {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(bA+O<<2)))
	ba = 0
	bb = 16
	aa = int32(uint32(Z) >> (uint(bb) % 32))
	if aa != 0 {
		goto F
	}
	bc = ba
G:
	if aa != 0 {
		goto H
	}
	ab = Z
I:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto J
	}
	bd = 0
K:
	if ac != 0 {
		goto L
	}
	ad = ab
M:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto N
	}
	be = 0
O:
	if ae != 0 {
		goto P
	}
	af = ad
Q:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto R
	}
	bf = 0
S:
	if ag != 0 {
		goto T
	}
	bg = af
U:
	ah = O<<5 | base.B2i32(Z != ba) | bc | bd | be | bf + base.B2i32(1 < uint32(bg))
d:
	bB = base.I32_div_s(ah+7, int32(8))
	if bB+I <= l2 {
		b = l2
		goto b
	}
	e = -1
a:
	m.G0 = c + 32
	return e
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < al {
		goto V
	}
	aB = d
W:
	if o != 0 {
		goto X
	}
	aC = 0
Y:
	i = aC
	goto c
V:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = bt
	h = p
	am = d
	an = al
	ao = d
Z:
	if h != 0 {
		goto aa
	}
	r = -1
ab:
	ap = 0
	aq = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(aq) % 32))
	if t != 0 {
		goto ac
	}
	ar = ap
ad:
	as = 0
	if t != 0 {
		goto ae
	}
	u = s
af:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto ag
	}
	at = as
ah:
	if v != 0 {
		goto ai
	}
	w = u
aj:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto ak
	}
	au = 0
al:
	if x != 0 {
		goto am
	}
	y = w
an:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto ao
	}
	av = 0
ap:
	if z != 0 {
		goto aq
	}
	aw = y
ar:
	if h != 0 {
		goto as
	}
	ax = ar | base.B2i32(s != as) | at | au | av + base.B2i32(1 < uint32(aw))
at:
	ay = (r^-1)&32 + am + ax
	az = 1
	aA = an - az
	if aA != 0 {
		q = q + 4
		h = h - az
		am = ay
		an = aA
		ao = r
		goto Z
	}
	aB = ay
	goto W
aa:
	r = ao
	goto ab
ac:
	ar = aq
	goto ad
ae:
	u = t
	goto af
ag:
	at = 8
	goto ah
ai:
	w = v
	goto aj
ak:
	au = 4
	goto al
am:
	y = x
	goto an
ao:
	av = 2
	goto ap
aq:
	aw = z
	goto ar
as:
	ax = ap
	goto at
X:
	aC = aB
	goto Y
f:
	i = 0
	goto c
g:
	aF = aE
	goto h
i:
	C = B
	goto j
k:
	aG = 8
	goto l
m:
	E = D
	goto n
o:
	aH = 4
	goto p
q:
	G = F
	goto r
s:
	aI = 2
	goto t
u:
	aJ = H
	goto v
w:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto au
	}
	aL = 0
av:
	if aK<<3 == i {
		goto aw
	}
	aM = j
ax:
	aN = j
	I = aM
	aO = aL
	goto x
au:
	aL = 255
	goto av
aw:
	aM = base.B2i32(j == 0)
	goto ax
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bh == 0 {
		goto ay
	}
	if b == 0 {
		goto az
	}
	if l3 != 0 {
		goto aA
	}
	bi = -1
aB:
	if l3 != 0 {
		goto aC
	}
	bj = l1 + b - 1
aD:
	ai = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = 2
	aj = bj
	g = ai
	ak = ai
	bl = aN
aE:
	bm = 31
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+g&-4)))
	bn = 255
	bo = (ai-bC<<(uint(bk)%32)+ak)>>(uint(bm)%32)&int32(uint32(bE)>>(uint(g<<3)%32))&bn ^ aO
	bp = bo + bl
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bp)
	bq = ak + 1
	if b != bq {
		aj = aj + bi
		g = int32(uint32(1-bh<<(uint(bk)%32)+g)>>(uint(bm)%32)) + g
		ak = bq
		bl = base.B2i32(uint32(bp&bn) < uint32(bo))
		goto aE
	}
	e = b
	goto a
y:
	b = aP
	goto b
z:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = bw + k<<2 - 4
	l = k
aF:
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if bx != 0 {
		K = l
		goto aG
	}
	aQ = 1
	if aQ < l {
		J = J - 4
		l = l - aQ
		goto aF
	}
	K = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	aR = K
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto C
D:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < aS {
		goto aH
	}
	a8 = L
aI:
	if N != 0 {
		goto aJ
	}
	a9 = 0
aK:
	ah = a9
	goto d
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	P = bz
	n = O
	aT = L
	aU = aS
	aV = L
aL:
	if n != 0 {
		goto aM
	}
	Q = -1
aN:
	aW = 0
	aX = 16
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	S = int32(uint32(R) >> (uint(aX) % 32))
	if S != 0 {
		goto aO
	}
	aY = aW
aP:
	aZ = 0
	if S != 0 {
		goto aQ
	}
	T = R
aR:
	U = int32(uint32(T) >> 8)
	if U != 0 {
		goto aS
	}
	a0 = aZ
aT:
	if U != 0 {
		goto aU
	}
	V = T
aV:
	W = int32(uint32(V) >> 4)
	if W != 0 {
		goto aW
	}
	a1 = 0
aX:
	if W != 0 {
		goto aY
	}
	X = V
aZ:
	Y = int32(uint32(X) >> 2)
	if Y != 0 {
		goto a0
	}
	a2 = 0
a1:
	if Y != 0 {
		goto a2
	}
	a3 = X
a3:
	if n != 0 {
		goto a4
	}
	a4 = aY | base.B2i32(R != aZ) | a0 | a1 | a2 + base.B2i32(1 < uint32(a3))
a5:
	a5 = (Q^-1)&32 + aT + a4
	a6 = 1
	a7 = aU - a6
	if a7 != 0 {
		P = P + 4
		n = n - a6
		aT = a5
		aU = a7
		aV = Q
		goto aL
	}
	a8 = a5
	goto aI
aM:
	Q = aV
	goto aN
aO:
	aY = aX
	goto aP
aQ:
	T = S
	goto aR
aS:
	a0 = 8
	goto aT
aU:
	V = U
	goto aV
aW:
	a1 = 4
	goto aX
aY:
	X = W
	goto aZ
a0:
	a2 = 2
	goto a1
a2:
	a3 = Y
	goto a3
a4:
	a4 = aW
	goto a5
aJ:
	a9 = a8
	goto aK
E:
	ah = 0
	goto d
F:
	bc = bb
	goto G
H:
	ab = aa
	goto I
J:
	bd = 8
	goto K
L:
	ad = ac
	goto M
N:
	be = 4
	goto O
P:
	af = ae
	goto Q
R:
	bf = 2
	goto S
T:
	bg = ag
	goto U
ay:
	if b == 0 {
		goto a6
	}
	if b == 0 {
		e = b
		goto a
	}
	base.MemoryFill(m, l1, int32(0), b)
	e = b
	goto a
a6:
	e = 0
	goto a
az:
	e = 0
	goto a
aA:
	bi = 1
	goto aB
aC:
	bj = l1
	goto aD
}
func Fn14855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, g, d, aT, b, aU, aV, aW, aX, aY, aZ, v, a0, a1, a2, ad int32
	var ae, a3, af, w, a4, j, ag, k, x, y, ah, ai, a5, a6, z, A int32
	var B, aj, a7, a8, C, a9, ba, ak, al, bb, bc, bd, am, be, bf, bg int32
	var an, ao, bh, ap, D, bi, l, aq, n, E, F, ar, as, bj, bk, G int32
	var H, I, at, bl, bm, J, bn, bo, au, av, aw, h, K, ax, bp, bq int32
	var br, L, bs, bt, ay, bu, bv, bw, az, bx, o, by, aA, bz, aB, N int32
	var bA, c, O, P, Q, e, R, aC, i, S, aD, bB, bC, bD, T, bE int32
	var bF, bG, bH, bI, aE, bJ, p, aF, bK, bL, bM, aG, bN, bO, q, bP int32
	var bQ, bR, r, bS, bT, aH, bU, s, aI, U, bV, bW, bX, bY, V, aJ int32
	var f, aK, bZ, aL, W, b0, t, aM, u, X, Y, aN, aO, b1, b2, Z int32
	var aa, ab, aP, b3, b4, ac, b5, b6, aQ, aR int32
	Fn14317(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = -2
	d = Fn14319(m, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b = Fn14319(m, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if b == 0 {
		f = g
		goto b
	}
	aV = Fn14344(m, d, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		f = g
		goto b
	}
	aX = Fn14344(m, b, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		f = g
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aZ == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bb <= 0 {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	am = bd & 1
t:
	if am != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if be <= 0 {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	an = bg & 1
v:
	if an != 0 {
		goto d
	}
	if l2 != 0 {
		goto w
	}
e:
	return 0
a:
	return 0
b:
	if l2 != 0 {
		goto x
	}
f:
	return f
r:
	v = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a0 == v {
		goto y
	}
z:
	ad = 0
A:
	if l2 != 0 {
		goto B
	}
g:
	return ad
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == v {
		ad = v
		goto A
	}
	goto z
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if ae != 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	af = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = af
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = *(*int32)(unsafe.Add(a, uint32(a4+af<<2)))
	if uint32(w) <= uint32(j) {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	k = w - j
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ag - k
	x = 1
	y = (ag - x) & 15
	if k&x == 0 {
		z = k
		A = y
		goto i
	}
	ah = 1
	ai = k - ah
	if y != 0 {
		z = ai
		A = y - ah
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6
	z = ai
	A = 15
i:
	if w == j+x {
		goto h
	}
	B = A
	aj = z
D:
	if B == 0 {
		goto E
	}
	C = B - 1
F:
	if C != 0 {
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ba
	ak = 15
H:
	al = aj - 2
	if al != 0 {
		B = ak
		aj = al
		goto D
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = j
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = ae - 1
	goto g
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a8
	C = 15
	goto F
G:
	ak = C - 1
	goto H
d:
	aw = -1
I:
	h = aw + 1
	K = 0
	if h < K {
		L = K
		goto j
	}
	ax = int32(uint32(h) >> 5)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bp <= ax {
		L = K
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+ax<<2)))
	L = int32(uint32(br)>>(uint(h)%32)) & 1
j:
	if L == 0 {
		aw = h
		goto I
	}
	bs = Fn14421(m, b, b, h)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		f = g
		goto b
	}
	ay = 1
	if h&ay != 0 {
		goto J
	}
	o = ay
K:
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if by != 0 {
		goto L
	}
	N = o
M:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bA == 0 {
		goto N
	}
	O = d
	Q = N
	R = b
	c = O
	P = Q
	e = R
O:
	aC = -1
P:
	i = aC + 1
	S = 0
	if i < S {
		T = S
		goto k
	}
	aD = int32(uint32(i) >> 5)
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bB <= aD {
		T = S
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+aD<<2)))
	T = int32(uint32(bD)>>(uint(i)%32)) & 1
k:
	if T == 0 {
		aC = i
		goto P
	}
	bE = Fn14421(m, c, c, i)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		f = g
		goto b
	}
	if i&1 != 0 {
		goto Q
	}
	p = P
R:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bK != 0 {
		goto S
	}
	aG = 0
	if aF == aG {
		q = aG
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	q = bO
c:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bP == 0 {
		r = p
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR&q&2 == 0 {
		r = p
		goto l
	}
	r = 0 - p
l:
	bS = Fn14384(m, e, e, c, l2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		f = g
		goto b
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(bU == aH) == 0 {
		O = e
		Q = r
		R = c
		c = O
		P = Q
		e = R
		goto O
	}
	s = c
	aI = r
T:
	U = 0
	bV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bV != 1 {
		V = U
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bX != 1 {
		V = U
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	V = base.B2i32(bY == 0)
m:
	if V != 0 {
		goto U
	}
	aJ = U
V:
	f = aJ
	goto b
s:
	am = 0
	goto t
u:
	an = 0
	goto v
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if ao != 0 {
		goto W
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ap = bh - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ap
	D = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	l = *(*int32)(unsafe.Add(a, uint32(bi+ap<<2)))
	if uint32(D) <= uint32(l) {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = D - l
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aq - n
	E = 1
	F = (aq - E) & 15
	if n&E == 0 {
		G = n
		H = F
		goto o
	}
	ar = 1
	as = n - ar
	if F != 0 {
		G = as
		H = F - ar
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bk
	G = as
	H = 15
o:
	if D == l+E {
		goto n
	}
	I = H
	at = G
X:
	if I == 0 {
		goto Y
	}
	J = I - 1
Z:
	if J != 0 {
		goto aa
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bo
	au = 15
ab:
	av = at - 2
	if av != 0 {
		I = au
		at = av
		goto X
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = l
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = ao - 1
	goto e
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bm
	J = 15
	goto Z
aa:
	au = J - 1
	goto ab
J:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bu != 0 {
		goto ac
	}
	az = 0
ad:
	bx = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[82])))
	o = bx
	goto K
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	az = bw & 7
	goto ad
L:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bz != 0 {
		goto ae
	}
	aB = o
af:
	N = aB
	goto M
ae:
	aB = aA - o
	goto af
N:
	s = b
	aI = N
	goto T
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bG != 0 {
		goto ag
	}
	aE = 0
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[82])))
	p = bJ * P
	goto R
ag:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aE = bI & 7
	goto ah
S:
	if aF == 0 {
		q = -1
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	q = bM ^ -1
	goto c
U:
	aJ = aI
	goto V
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if aK != 0 {
		goto ai
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aL = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aL
	W = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b0+aL<<2)))
	if uint32(W) <= uint32(t) {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	u = W - t
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aM - u
	X = 1
	Y = (aM - X) & 15
	if u&X == 0 {
		Z = u
		aa = Y
		goto q
	}
	aN = 1
	aO = u - aN
	if Y != 0 {
		Z = aO
		aa = Y - aN
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b2
	Z = aO
	aa = 15
q:
	if W == t+X {
		goto p
	}
	ab = aa
	aP = Z
aj:
	if ab == 0 {
		goto ak
	}
	ac = ab - 1
al:
	if ac != 0 {
		goto am
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b6
	aQ = 15
an:
	aR = aP - 2
	if aR != 0 {
		ab = aQ
		aP = aR
		goto aj
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = t
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aK - 1
	goto f
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b4
	ac = 15
	goto al
am:
	aQ = ac - 1
	goto an
}
func Fn14879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, Q, r, R, y, S, T, U, c, i, z, s, j, t, e int32
	var k, l, f, V, A, B, n, o, u, p, C, D, W, v, X, w int32
	var Y, Z, E, F, g, G, aa, x, H, ab, I, ac, ad, ae, J, K int32
	var L, af, ag, N, ah, q, O, P, ai, h, aj int32
	d = 0
	if l1 == d {
		h = d
		goto a
	}
	if l2 == 0 {
		h = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		h = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Q == 0 {
		h = d
		goto a
	}
	r = l2 - 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R & -16
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y <= 0 {
		goto e
	}
	if l2 < 2 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = 1
g:
	i = l1 + c
	z = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c+(T+U)-z))))
	*(*uint8)(unsafe.Add(a, uint32(i-z))) = uint8(s)
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = base.B2i32(s == 10)
	if s == 10 {
		e = c
		k = j
		l = t
		f = i
		goto b
	}
	if j <= c {
		e = c
		k = j
		l = t
		f = i
		goto b
	}
	if c < r {
		c = c + 1
		goto g
	}
	e = c
	k = j
	l = t
	f = i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k - e
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = V + e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l != 0 {
		goto c
	}
	B = r - e
	if B == 0 {
		goto c
	}
	n = f
	o = e
	u = A
	p = B
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = 4096
	W = base.I32_div_s(u+p+D, D)
	v = W << 12
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X < v {
		goto i
	}
	E = C
	F = u
j:
	if 0 < p {
		goto k
	}
	O = o
	P = n
l:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ai)
	h = O
a:
	return h
c:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
	return e
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = l1
	o = d
	u = S
	p = r
	goto h
f:
	e = d
	k = y
	l = d
	f = l1
	goto b
i:
	w = Fn15840(m, C, v, 8983848, 97)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	if w == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = w
	F = Z
	goto j
d:
	return 0
m:
	return 0
k:
	g = 0
n:
	G = n + g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = g + (E + F)
	H = Fn14239(m, aa, x, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if H <= 0 {
		goto o
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag + N
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	q = g + N
	if base.B2i32(ah != 10)&base.B2i32(q < p) != 0 {
		g = q
		goto n
	}
	O = o + q
	P = n + q
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(I)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ad | ae&15
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(J)
	K = o + g
	if J < K {
		goto p
	}
	L = H
q:
	return L
p:
	L = K
	goto q
}
func Fn14900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, f, t, b, u, i, v, w, d, g, x, y, z int32
	var A, B, C, D, j, E, k, F, G, H, I, J, l, K, L, N int32
	var n, O, o, P, Q, R, S, h, T, U, V, p, W, X, e int32
	q = m.G0
	c = q - 32
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	b = Fn15839(m, 32, 8986853, 271)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	i = Fn14915(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+40))
	d = w
h:
	g = Fn14916(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	C = Fn16260(m, g, d, 8436948)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = Fn16261(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if j == k {
		goto j
	}
	o = Fn16260(m, g, d, 8802267)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if o != 0 {
		goto k
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	e = b
b:
	m.G0 = c + 32
	return e
e:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8986853, 267, 8425038)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 60, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = f
		goto b
	}
a:
	return 0
f:
	e = 0
	goto b
g:
	d = 0
	goto h
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto m
	}
d:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	Fn14913(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn15841(m, b, 8986853, 324)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = p
	goto b
i:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8986853, 278, 8425038)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	Fn14961(m, 60, 524558, 8565191, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
j:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8986853, 289, 8425038)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l0 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = N
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	Fn14961(m, 60, 524558, 9233761, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
n:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8982417, 473, 8549063)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 60, 786690, l, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 0
	goto o
k:
	Q = Fn16261(m, d, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	goto l
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(h)+28))
	m.T0[U].(func(*base.Module, int32))(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15622(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, z, A, B, C, o, D, b, E, p, q, F, G, r, s, H int32
	var t, I, J, K, L, u, N, O, P, v, Q, R, c, S, d, T int32
	var j, k, e, g, U, V, W, h, X, Y, w, Z, aa, ab, i, x int32
	var y, ac, ad, ae, af, ag, ah, ai, l, n, aj int32
	f = 0
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < f {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	b = Fn15594(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		l = f
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto k
	}
	if p == 0 {
		goto l
	}
m:
	F = Fn15455(m, b, l0, 135)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
c:
	v = 40
	Q = Fn15810(m, 17, b+v, l0+v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto n
	}
o:
	l = b
e:
	n = l
f:
	aj = m.G0
	m.G0 = aj + 32
	return n
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8986999, 1646, 8624846)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 6, 786690, o, o)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		n = 0
		goto f
	}
a:
	return 0
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x - y
	if y < x {
		l = f
		goto e
	}
	Fn15593(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15812(m, 17, b, b+40)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn16043(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn16460(m, ag, 10050)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15841(m, b, 8986999, 1769)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = 0
	goto f
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto p
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 0 {
		goto r
	}
s:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8986999, 1674, 8624846)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, 224, u, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	if p != 0 {
		goto m
	}
	goto c
t:
	O = m.T0[s].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(r)+156))
	if s != 0 {
		goto t
	}
	goto q
r:
	t = 0
	I = Fn15589(m, b, q, t, -1, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	goto s
n:
	S = m.G0
	d = S - 16
	m.G0 = d
	if c == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	j = T
v:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	if j <= k {
		i = k
		goto g
	}
	e = f
w:
	g = 0
	if c == g {
		h = g
		goto d
	}
	if e < 0 {
		h = g
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= e {
		h = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V+e<<2)))
	h = W
d:
	X = Fn16816(m, d+12, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn16460(m, Z, 10050)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
g:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	goto o
u:
	j = -1
	goto v
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ab
	goto g
x:
	w = e + 1
	if w != j {
		e = w
		goto w
	}
	goto h
	goto h
}
func Fn15775(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, z, i, A, j, k, l, B, n, C, o, e, p, q, r, s int32
	var t, c, D, d, E, u, v, F, f, G, g, w, H, x, I, J int32
	var y, K, L, N, O, P, h, Q, R, S, T int32
	var U, V, W int64
	b = Fn15839(m, 52, 8985144, 186)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	y = 0
f:
	return y
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h != 0 {
		goto i
	}
c:
	Fn15841(m, h, 8985144, 245)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15841(m, b, 8985144, 246)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		return 0
	}
a:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A != 0 {
		goto j
	}
	j = l0 + 24
	if i != 0 {
		n = j
		goto k
	}
	k = j
l:
	l = Fn16041(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == 0 {
		goto b
	}
	n = k
k:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	V = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto m
	}
	c = 16
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D == 0 {
		goto o
	}
p:
	d = Fn15839(m, 16, 8985144, 218)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	u = d + 4
	v = Fn15745(m, c, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if v != 0 {
		g = v
		goto d
	}
	f = Fn15743(m, c, 64, 8985144, 166)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	if f != 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto b
j:
	if i != 0 {
		goto b
	}
	k = l0 + 24
	goto l
m:
	e = 1
	p = o - e
	q = int32(uint32(p)>>(uint(e)%32)) | p
	r = int32(uint32(q)>>2) | q
	s = int32(uint32(r)>>4) | r
	t = int32(uint32(s)>>8) | s
	c = int32(uint32(t)>>16) | t + e
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 10074
	goto p
d:
	w = c << 6
	if w != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(c - 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H == 0 {
		goto s
	}
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 0 {
		goto u
	}
v:
	y = b
	goto f
q:
	base.MemoryFill(m, g, int32(0), w)
	goto r
s:
	x = Fn16035(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if x == 0 {
		goto b
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10075
	goto v
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn16043(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn16036(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn15841(m, Q, 8985144, 244)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, y, g, e, z, o, h, A, B, C, D, p, E, j, F, G int32
	var H, I, J, q, K, r, L, s, b, N, t, i, k, u, O, l int32
	var P, v, f, Q, R, S, T, U, V, n, W, X, Y, w, x, Z int32
	var c int32
	_ = T
	d = 0
	y = m.G0
	g = y - 16
	m.G0 = g
	e = Fn15762(m, l0, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	if l1 != 0 {
		goto g
	}
	o = 8
h:
	h = *(*int32)(unsafe.Add(a, uint32(e+o)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B == 1) == 0 {
		goto i
	}
	j = Fn15738(m, h, g+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if j != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H == 1) == 0 {
		goto j
	}
	r = Fn15738(m, h, g+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r != 0 {
		w = r
		goto d
	}
	s = Fn27955(m, l3)
	a = m.M
	b = Fn15838(m, s+12, 8983182, 129)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b != 0 {
		goto k
	}
l:
	c = d
b:
	m.G0 = g + 16
	return c
a:
	return 0
g:
	o = 4
	goto h
i:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8983182, 158, 8754135)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 15, 786703, p, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = d
	goto b
e:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = Z
	goto b
c:
	if j == 0 {
		c = d
		goto b
	}
	x = j
	goto e
j:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8983182, 165, 8754135)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 15, 786704, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = d
	goto b
d:
	x = w
	goto e
m:
	if l1 != 0 {
		goto n
	}
	v = 24
o:
	f = *(*int32)(unsafe.Add(a, uint32(e+v)))
	Q = Fn16457(m, f, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		goto p
	}
	T = Fn15736(m, h, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if V == 0 {
		w = b
		goto d
	}
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n - 1
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.B2i32(W != 0) | base.B2i32(n < 3)
f:
	Fn15841(m, b, 8983182, 62)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y - 1
	c = d
	goto b
k:
	if l1 != 0 {
		goto q
	}
	t = 16
r:
	i = e + t
	k = b + 8
	u = s + 1
	if u != 0 {
		goto s
	}
t:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	l = O + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l != 0 {
		goto m
	}
	Fn15841(m, b, 8983182, 136)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
q:
	t = 12
	goto r
s:
	base.MemoryCopy(m, k, l3, u)
	goto t
n:
	v = 20
	goto o
p:
	Fn15841(m, b, 8983182, 62)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn16442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, D, E, b, F, n, G, i, d, o, j, e, H, f, c, I int32
	var p, q, r, J, s, t, K, g, u, h, v, w, L, x, N, y int32
	var z, A, B, O, P, Q, k, R int32
	var S, C, T int64
	l = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < l {
		goto h
	}
	b = Fn15839(m, 28, 8981734, 213)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	k = 0
d:
	R = m.G0
	m.G0 = R + 32
	return k
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if l0 == n {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	T = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = base.I32_wrap_i64(C)
	if d == i {
		goto b
	}
	o = 4
	if d <= o {
		goto k
	}
	j = d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = Fn15744(m, j, 4, 8981734, 72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto c
	}
	if l1 != 0 {
		goto m
	}
	B = d << 2
	if B == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, O, B)
	k = b
	goto d
c:
	Fn15841(m, e, 8981734, 478)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15841(m, b, 8981734, 479)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
b:
	k = b
	goto d
k:
	j = o
	goto l
m:
	if d <= 0 {
		goto b
	}
	f = 0
	c = l
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(I+f)))
	if p == 0 {
		goto e
	}
	q = f + e
	r = m.T0[l1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	if c == 0 {
		goto c
	}
	if c&1 == 0 {
		g = c
		goto f
	}
	s = c - 1
	t = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if t == 0 {
		g = s
		goto f
	}
	m.T0[l2].(func(*base.Module, int32))(m, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = s
f:
	if c == 1 {
		goto c
	}
	u = 2
	h = g<<(uint(u)%32) + e - 8
	v = g + u
o:
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if w != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		goto r
	}
g:
	y = 2
	z = v - y
	if y < z {
		h = h - 8
		v = z
		goto o
	}
	goto c
e:
	A = c + 1
	if A < d {
		f = f + 4
		c = A
		goto n
	}
	goto b
p:
	m.T0[l2].(func(*base.Module, int32))(m, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto q
r:
	m.T0[l2].(func(*base.Module, int32))(m, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn16996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, F, b, c, G, d, H, s, I, t, g, u, l, n, j, J int32
	var K, L, e, N, f, O, P, Q, R, S, o, v, T, U, w, x int32
	var V, y, W, X, z, Y, A, p, Z, aa, ab, ac, ad, ae, B, af int32
	var ag, k, ah, ai, aj, C, ak, al, q, am, D, an, ao, E, h, ap int32
	var aq, ar, i int32
	_ = ak
	r = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == r {
		goto e
	}
	d = Fn16444(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	t = I
i:
	if t <= 0 {
		goto j
	}
	g = 0
	u = r
	l = -1
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 0
	if n == j {
		e = j
		goto d
	}
	if g < 0 {
		e = j
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J <= g {
		e = j
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+g<<2)))
	e = L
d:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l != N {
		goto l
	}
	o = u
	v = l
m:
	T = Fn16457(m, o, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	w = g + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	y = V
o:
	if w < y {
		g = w
		u = o
		l = v
		goto k
	}
j:
	A = -1
	p = Fn14120(m, b+12, 0, 23564920, A, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn14434(m, aa, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto p
	}
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8985033, 271, 8864288)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 13, 524295, B, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = ag
q:
	if k != 0 {
		goto r
	}
s:
	Fn16460(m, k, 10738)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = -1
c:
	m.G0 = b + 16
	return i
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == 0 {
		i = h
		goto c
	}
	if h != 0 {
		goto t
	}
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar + h
	i = h
	goto c
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10737
	goto g
p:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	C = -1
	ak = Fn14120(m, b+12, b+8, 23564920, C, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto v
	}
w:
	Fn16460(m, q, 10738)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if p < D {
		i = p
		goto c
	}
	an = Fn16993(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto e
	}
	i = -1
	goto c
b:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8985033, 282, 8864288)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 13, 524303, z, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = d
	goto q
h:
	t = -1
	goto i
l:
	f = Fn16444(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto x
	}
y:
	if f == 0 {
		goto b
	}
	P = Fn16457(m, d, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = f
	v = S
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 10736
	goto y
z:
	Fn16448(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	y = -1
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 10737
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 10737
	goto w
t:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	base.MemoryCopy(m, ap, aq, h)
	goto u
}
func Fn17202(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, s, b, t, f, u, c, v, n, g, w, o, x, y, z, A int32
	var h, B, C, D, E, i, F, G, H, I, j, k, l, J, K, L int32
	var p, N, O, P, Q, R, S, T, d, U, V, W, q int32
	var r, X, Y, Z, aa int64
	e = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch t - 16 {
	case 0:
		f = 9130818
		goto c
	default:
		d = e
	case 8:
		goto e
	case 16:
		goto f
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15059(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15057(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	q = e
g:
	m.G0 = b + 48
	return q
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn15078(m, u, f, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto h
	}
	o = n
i:
	x = Fn15070(m, o, c, l0+28, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = c
		goto b
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = r
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	A = z & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	h = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	X = *(*int64)(unsafe.Add(a, uint32(l0)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = X
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = Fn15065(m, C, b+32, b+12, b+h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		d = c
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Fn15065(m, F, b+32, b+12, b+i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = c
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = Z
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I != 0 {
		goto j
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = Fn15070(m, O, c, l0+60, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = c
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	S = R & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(S)
	Fn15057(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = 1
	goto g
f:
	f = 9130860
	goto c
e:
	f = 9130949
	goto c
a:
	return 0
h:
	g = Fn15058(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g == 0 {
		d = c
		goto b
	}
	o = g
	goto i
j:
	j = 2
	k = e
k:
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = Fn15065(m, J, b+32, b+12, b+l, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = c
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0+k+60))) = aa
	p = k + 8
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(N) {
		j = j + 1
		k = p
		goto k
	}
	goto d
	goto d
}
func Fn17240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, df, G, d, aE, ad, ae, I, af, aF, aG, aH, aI, aJ, aK, aL int32
	var be, aM, Q, dg, V, aN, dh, di, bf, dj, dk, aO, dl, bg, dm, bh int32
	var bi, aP, bj, bk, ag, aQ, bl, ah, S, bm, bn, bo, bp, aR, R, dn int32
	var aS, do, dp, dq, dr, aT, aU, aV, aW, ds, bq, br, aX, bs, bt, ai int32
	var aY, bu, aj, T, bv, bw, bx, by, aZ, F, dt, a0, du, dv, dw, dx int32
	var a1, a2, a3, U, dy, dz, a4, dA, dB, dC, bz, dD, bA, dE, bB, bC int32
	var bD, dF, bE, bF, bG, dG, c, dH, a5, ak, al, J, dI, a6, dJ, a7 int32
	var dK, a8, dL, bH, bI, H, W, X, Y, Z, a9, dM, am, an, dN, ao int32
	var C, dO, ap, dP, aq, dQ, K, dR, dS, dT, dU, dV, L, dW, dX, dY int32
	var dZ, d0, N, d1, d2, d3, d4, d5, O, d6, ar, as, d7, at, D, d8 int32
	var au, d9, av, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, bJ, el int32
	var em, en, eo, ep, aw, eq, ax, ay, er, az, E, es, P, aA, et, aB int32
	var aC, eu, B, ba, aD, ev, ew, ex, ey, ez, bb, eA, eB, eC, eD, eE int32
	var bc, eF, eG, eH, eI, eJ, bd, eK, h, b, bK, eL, bL, A, eM, bM int32
	var eN, bN, eO, bO, eP, bP, eQ, bQ, eR, bR, eS, bS, eT, bT, eU, bU int32
	var eV, bV, eW, bW, eX, bX, eY, bY, eZ, e0, e1, e2, i, e3, e4, j int32
	var g, bZ, e5, b0, e6, b1, e7, b2, e8, b3, e9, b4, fa, b5, fb, b6 int32
	var fc, b7, fd, b8, fe, b9, ff, ca, fg, cb, fh, cc, fi, cd, fj, fk int32
	var fl, fm, k, fn, e, fo, l, n, ce, fp, cf, fq, cg, fr, ch, fs int32
	var ci, ft, cj, fu, ck, fv, cl, fw, cm, fx, cn, fy, co, fz, cp, fA int32
	var cq, fB, cr, fC, cs, fD, fE, fF, fG, o, fH, aa, fI, p, q, r int32
	var ct, fJ, cu, fK, cv, fL, cw, fM, cx, fN, cy, fO, cz, fP, cA, fQ int32
	var cB, fR, cC, fS, cD, fT, cE, fU, cF, fV, cG, fW, cH, fX, fY, fZ int32
	var f0, s, f1, ab, f2, t, u, v, cI, f3, cJ, f4, cK, f5, cL, f6 int32
	var cM, f7, cN, f8, cO, f9, cP, ga, cQ, gb, cR, gc, cS, gd, cT, ge int32
	var cU, gf, cV, gg, cW, gh, gi, gj, gk, w, gl, ac, gm, x, y, z int32
	var cX, gn, cY, gp, cZ, gq, c0, gr, c1, gs, c2, gt, c3, gu, c4, gv int32
	var c5, gw, c6, gx, c7, gy, c8, gz, c9, gA, da, gB, db, gC, gD, gE int32
	var gF, gG, dc, gH, dd, gI, de int32
	_ = dF
	f = l0 + 624
	Fn17219(m, f)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto c
	}
	G = l2 << 3
	d = l0 + 128
	if l1 == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	if G == 128 {
		goto b
	}
	if G == 256 {
		goto b
	}
	if G == 192 {
		goto b
	}
f:
	bD = l0 + 376
	dF = Fn17159(m, l1, G, bD)
	a = m.M
	bE = 0
	base.MemoryFill(m, f, bE, int32(152))
	bF = 5
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bF
	bG = Fn15743(m, bF, 16, 8987899, 158)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bG
	if bG != 0 {
		goto g
	}
	dc = bE
h:
	if dc != 0 {
		goto i
	}
	de = 0
j:
	return de
c:
	return 0
a:
	goto f
b:
	if G == 128 {
		goto k
	}
	if G == 192 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 14
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = 16
	ae = -16711936
	I = 8
	af = int32(uint32((aE^base.I32_rotr(aE, ad))&ae)>>(uint(I)%32)) ^ base.I32_rotr(aE, I)
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = int32(uint32((aF^base.I32_rotr(aF, ad))&ae)>>(uint(I)%32)) ^ base.I32_rotr(aF, I)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = int32(uint32((aH^base.I32_rotr(aH, ad))&ae)>>(uint(I)%32)) ^ base.I32_rotr(aH, I)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = int32(uint32((aJ^base.I32_rotr(aJ, ad))&ae)>>(uint(I)%32)) ^ base.I32_rotr(aJ, I)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aK
	if G == 128 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bj = 16
	bk = -16711936
	ag = 8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = int32(uint32((aP^base.I32_rotr(aP, bj))&bk)>>(uint(ag)%32)) ^ base.I32_rotr(aP, ag)
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bl = int32(uint32((aQ^base.I32_rotr(aQ, bj))&bk)>>(uint(ag)%32)) ^ base.I32_rotr(aQ, ag)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bl
	if G == 192 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bs = 16
	bt = -16711936
	ai = 8
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = int32(uint32((aX^base.I32_rotr(aX, bs))&bt)>>(uint(ai)%32)) ^ base.I32_rotr(aX, ai)
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bu = int32(uint32((aY^base.I32_rotr(aY, bs))&bt)>>(uint(ai)%32)) ^ base.I32_rotr(aY, ai)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bu
	if G != 256 {
		goto a
	}
	aj = -192
	T = bu
	bv = aK
	bw = af
	bx = aG
	by = aI
	aZ = 23601072
o:
	F = aj + d
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = 1020
	du = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>22)&a0)+uint32(_consts[83]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>14)&a0)+uint32(_consts[84]))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>6)&a0)+uint32(_consts[85]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(T&255<<2)+uint32(_consts[86]))))
	a1 = dt ^ (du ^ (dv<<24 ^ bw ^ dw<<16 ^ dx<<8))
	*(*int32)(unsafe.Add(a, uint32(F+224))) = a1
	a2 = a1 ^ bx
	*(*int32)(unsafe.Add(a, uint32(F+228))) = a2
	a3 = a2 ^ by
	*(*int32)(unsafe.Add(a, uint32(F+232))) = a3
	U = bv ^ a3
	*(*int32)(unsafe.Add(a, uint32(F+236))) = U
	if aj == 0 {
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(U&255<<2)+uint32(_consts[83]))))
	dz = *(*int32)(unsafe.Add(a, uint32(F+208)))
	a4 = 1020
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>22)&a4)+uint32(_consts[84]))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>14)&a4)+uint32(_consts[85]))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>6)&a4)+uint32(_consts[86]))))
	bz = dy ^ (dz ^ dA<<24 ^ dB<<16 ^ dC<<8)
	*(*int32)(unsafe.Add(a, uint32(F+240))) = bz
	dD = *(*int32)(unsafe.Add(a, uint32(F+212)))
	bA = dD ^ bz
	*(*int32)(unsafe.Add(a, uint32(F+244))) = bA
	dE = *(*int32)(unsafe.Add(a, uint32(F+216)))
	bB = dE ^ bA
	*(*int32)(unsafe.Add(a, uint32(F+248))) = bB
	bC = T ^ bB
	*(*int32)(unsafe.Add(a, uint32(F+252))) = bC
	aj = aj + 32
	T = bC
	bv = U
	bw = a1
	bx = a2
	by = a3
	aZ = aZ + 4
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 10
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 12
	goto d
e:
	goto a
m:
	aL = -160
	be = af
	aM = 23601072
p:
	Q = d + aL
	dg = *(*int32)(unsafe.Add(a, uint32(aM)))
	V = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	aN = 1020
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>14)&aN)+uint32(_consts[84]))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>6)&aN)+uint32(_consts[85]))))
	bf = 16
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(V&255<<2)+uint32(_consts[86]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>22)&aN)+uint32(_consts[83]))))
	aO = dg ^ (dh<<24 ^ be ^ di<<(uint(bf)%32) ^ dj<<8 ^ dk)
	*(*int32)(unsafe.Add(a, uint32(Q+176))) = aO
	dl = *(*int32)(unsafe.Add(a, uint32(Q+164)))
	bg = dl ^ aO
	*(*int32)(unsafe.Add(a, uint32(Q+180))) = bg
	dm = *(*int32)(unsafe.Add(a, uint32(Q+168)))
	bh = dm ^ bg
	*(*int32)(unsafe.Add(a, uint32(Q+184))) = bh
	*(*int32)(unsafe.Add(a, uint32(Q+188))) = V ^ bh
	bi = aL + bf
	if bi != 0 {
		aL = bi
		be = aO
		aM = aM + 4
		goto p
	}
	goto e
n:
	ah = -168
	S = bl
	bm = aK
	bn = af
	bo = aG
	bp = aI
	aR = 23601072
q:
	R = ah + d
	dn = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = 1020
	do = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>22)&aS)+uint32(_consts[83]))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>14)&aS)+uint32(_consts[84]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>6)&aS)+uint32(_consts[85]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(S&255<<2)+uint32(_consts[86]))))
	aT = dn ^ (do ^ (dp<<24 ^ bn ^ dq<<16 ^ dr<<8))
	*(*int32)(unsafe.Add(a, uint32(R+192))) = aT
	aU = aT ^ bo
	*(*int32)(unsafe.Add(a, uint32(R+196))) = aU
	aV = aU ^ bp
	*(*int32)(unsafe.Add(a, uint32(R+200))) = aV
	aW = bm ^ aV
	*(*int32)(unsafe.Add(a, uint32(R+204))) = aW
	if ah == 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(R+184)))
	bq = ds ^ aW
	*(*int32)(unsafe.Add(a, uint32(R+208))) = bq
	br = S ^ bq
	*(*int32)(unsafe.Add(a, uint32(R+212))) = br
	ah = ah + 24
	S = br
	bm = aW
	bn = aT
	bo = aU
	bp = aV
	aR = aR + 4
	goto q
g:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 10956
	*(*int32)(unsafe.Add(a, uint32(f))) = 10896
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	c = l0 + 656
	dH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = 16
	al = -16711936
	J = 8
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+240))
	bH = 1
	bI = dL >> (uint(bH) % 32)
	H = d
	W = dH ^ (int32(uint32((a5^base.I32_rotr(a5, ak))&al)>>(uint(J)%32)) ^ base.I32_rotr(a5, J))
	X = dK ^ (int32(uint32((a8^base.I32_rotr(a8, ak))&al)>>(uint(J)%32)) ^ base.I32_rotr(a8, J))
	Y = dI ^ (int32(uint32((a6^base.I32_rotr(a6, ak))&al)>>(uint(J)%32)) ^ base.I32_rotr(a6, J))
	Z = dJ ^ (int32(uint32((a7^base.I32_rotr(a7, ak))&al)>>(uint(J)%32)) ^ base.I32_rotr(a7, J))
	a9 = bI - bH
r:
	dM = *(*int32)(unsafe.Add(a, uint32(H+28)))
	am = 255
	an = 2
	dN = *(*int32)(unsafe.Add(a, uint32(Y&am<<(uint(an)%32))+uint32(_consts[87])))
	ao = 6
	C = 1020
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(ao)%32))&C)+uint32(_consts[88])))
	ap = 14
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(ap)%32))&C)+uint32(_consts[83])))
	aq = 22
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(aq)%32))&C)+uint32(_consts[89])))
	K = dM ^ (dN ^ (dO ^ (dP ^ dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(H+24)))
	dS = *(*int32)(unsafe.Add(a, uint32(Z&am<<(uint(an)%32))+uint32(_consts[87])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(ao)%32))&C)+uint32(_consts[88])))
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(ap)%32))&C)+uint32(_consts[83])))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(aq)%32))&C)+uint32(_consts[89])))
	L = dR ^ (dS ^ (dT ^ (dU ^ dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(H+20)))
	dX = *(*int32)(unsafe.Add(a, uint32(X&am<<(uint(an)%32))+uint32(_consts[87])))
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(ao)%32))&C)+uint32(_consts[88])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ap)%32))&C)+uint32(_consts[83])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(aq)%32))&C)+uint32(_consts[89])))
	N = dW ^ (dX ^ (dY ^ (dZ ^ d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	d2 = *(*int32)(unsafe.Add(a, uint32(W&am<<(uint(an)%32))+uint32(_consts[87])))
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ao)%32))&C)+uint32(_consts[88])))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(ap)%32))&C)+uint32(_consts[83])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(aq)%32))&C)+uint32(_consts[89])))
	O = d1 ^ (d2 ^ (d3 ^ (d4 ^ d5)))
	if a9 == 0 {
		aw = d + bI<<5
		eq = *(*int32)(unsafe.Add(a, uint32(aw)))
		ax = 255
		ay = 2
		er = int32(*(*uint8)(unsafe.Add(a, uint32(K&ax<<(uint(ay)%32))+uint32(_consts[83]))))
		az = 14
		E = 1020
		es = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(az)%32))&E)+uint32(_consts[85]))))
		P = 16
		aA = 22
		et = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(aA)%32))&E)+uint32(_consts[84]))))
		aB = 24
		aC = 6
		eu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(aC)%32))&E)+uint32(_consts[86]))))
		B = 8
		ba = eq ^ (er | (es<<(uint(P)%32) | et<<(uint(aB)%32) | eu<<(uint(B)%32)))
		aD = -16711936
		*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((ba^base.I32_rotr(ba, P))&aD)>>(uint(B)%32)) ^ base.I32_rotr(ba, B)
		ev = *(*int32)(unsafe.Add(a, uint32(aw+4)))
		ew = int32(*(*uint8)(unsafe.Add(a, uint32(O&ax<<(uint(ay)%32))+uint32(_consts[83]))))
		ex = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(az)%32))&E)+uint32(_consts[85]))))
		ey = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(aA)%32))&E)+uint32(_consts[84]))))
		ez = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(aC)%32))&E)+uint32(_consts[86]))))
		bb = ev ^ (ew | (ex<<(uint(P)%32) | ey<<(uint(aB)%32) | ez<<(uint(B)%32)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((bb^base.I32_rotr(bb, P))&aD)>>(uint(B)%32)) ^ base.I32_rotr(bb, B)
		eA = *(*int32)(unsafe.Add(a, uint32(aw+B)))
		eB = int32(*(*uint8)(unsafe.Add(a, uint32(N&ax<<(uint(ay)%32))+uint32(_consts[83]))))
		eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(az)%32))&E)+uint32(_consts[85]))))
		eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(aA)%32))&E)+uint32(_consts[84]))))
		eE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(aC)%32))&E)+uint32(_consts[86]))))
		bc = eA ^ (eB | (eC<<(uint(P)%32) | eD<<(uint(aB)%32) | eE<<(uint(B)%32)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((bc^base.I32_rotr(bc, P))&aD)>>(uint(B)%32)) ^ base.I32_rotr(bc, B)
		eF = *(*int32)(unsafe.Add(a, uint32(aw+12)))
		eG = int32(*(*uint8)(unsafe.Add(a, uint32(L&ax<<(uint(ay)%32))+uint32(_consts[83]))))
		eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(az)%32))&E)+uint32(_consts[85]))))
		eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(aA)%32))&E)+uint32(_consts[84]))))
		eJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(aC)%32))&E)+uint32(_consts[86]))))
		bd = eF ^ (eG | (eH<<(uint(P)%32) | eI<<(uint(aB)%32) | eJ<<(uint(B)%32)))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((bd^base.I32_rotr(bd, P))&aD)>>(uint(B)%32)) ^ base.I32_rotr(bd, B)
		eK = int32(*(*int8)(unsafe.Add(a, uint32(f)+32)))
		h = 1
		b = l0 + 672
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
		eL = bK << (uint(h) % 32)
		*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(eL)
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
		A = 7
		eM = bL<<(uint(h)%32) | int32(uint32(bK)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(eM)
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		eN = bM<<(uint(h)%32) | int32(uint32(bL)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(eN)
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		eO = bN<<(uint(h)%32) | int32(uint32(bM)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(eO)
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
		eP = bO<<(uint(h)%32) | int32(uint32(bN)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(eP)
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
		eQ = bP<<(uint(h)%32) | int32(uint32(bO)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(eQ)
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
		eR = bQ<<(uint(h)%32) | int32(uint32(bP)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(eR)
		bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		eS = bR<<(uint(h)%32) | int32(uint32(bQ)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(eS)
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		eT = bS<<(uint(h)%32) | int32(uint32(bR)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(eT)
		bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		eU = bT<<(uint(h)%32) | int32(uint32(bS)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(eU)
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		eV = bU<<(uint(h)%32) | int32(uint32(bT)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(eV)
		bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		eW = bV<<(uint(h)%32) | int32(uint32(bU)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(eW)
		bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		eX = bW<<(uint(h)%32) | int32(uint32(bV)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(eX)
		bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		eY = bX<<(uint(h)%32) | int32(uint32(bW)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(eY)
		bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		eZ = bY<<(uint(h)%32) | int32(uint32(bX)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(eZ)
		e0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		e1 = e0<<(uint(h)%32) | int32(uint32(bY)>>(uint(A)%32))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e1)
		e2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+63)))
		i = 7
		e3 = e2 ^ int32(uint32(eK)>>(uint(i)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(f)+63)) = uint8(e3)
		e4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+48)))
		j = 1
		g = *(*int32)(unsafe.Add(a, uint32(f)+64))
		bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
		e5 = bZ << (uint(j) % 32)
		*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(e5)
		b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
		e6 = b0<<(uint(j)%32) | int32(uint32(bZ)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(e6)
		b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		e7 = b1<<(uint(j)%32) | int32(uint32(b0)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(e7)
		b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		e8 = b2<<(uint(j)%32) | int32(uint32(b1)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(e8)
		b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
		e9 = b3<<(uint(j)%32) | int32(uint32(b2)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(e9)
		b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
		fa = b4<<(uint(j)%32) | int32(uint32(b3)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(fa)
		b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
		fb = b5<<(uint(j)%32) | int32(uint32(b4)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(fb)
		b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
		fc = b6<<(uint(j)%32) | int32(uint32(b5)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(fc)
		b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
		fd = b7<<(uint(j)%32) | int32(uint32(b6)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(fd)
		b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
		fe = b8<<(uint(j)%32) | int32(uint32(b7)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(fe)
		b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
		ff = b9<<(uint(j)%32) | int32(uint32(b8)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(ff)
		ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		fg = ca<<(uint(j)%32) | int32(uint32(b9)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(fg)
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		fh = cb<<(uint(j)%32) | int32(uint32(ca)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(fh)
		cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		fi = cc<<(uint(j)%32) | int32(uint32(cb)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(fi)
		cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		fj = cd<<(uint(j)%32) | int32(uint32(cc)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(fj)
		fk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		fl = fk<<(uint(j)%32) | int32(uint32(cd)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fl)
		fm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
		k = 7
		fn = fm ^ int32(uint32(e4)>>(uint(k)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(fn)
		e = *(*int32)(unsafe.Add(a, uint32(f)+64))
		fo = int32(*(*int8)(unsafe.Add(a, uint32(e))))
		l = 1
		n = e + 16
		ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
		fp = ce << (uint(l) % 32)
		*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(fp)
		cf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
		fq = cf<<(uint(l)%32) | int32(uint32(ce)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+14)) = uint8(fq)
		cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
		fr = cg<<(uint(l)%32) | int32(uint32(cf)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(fr)
		ch = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
		fs = ch<<(uint(l)%32) | int32(uint32(cg)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(fs)
		ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
		ft = ci<<(uint(l)%32) | int32(uint32(ch)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+11)) = uint8(ft)
		cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
		fu = cj<<(uint(l)%32) | int32(uint32(ci)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(fu)
		ck = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
		fv = ck<<(uint(l)%32) | int32(uint32(cj)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+9)) = uint8(fv)
		cl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		fw = cl<<(uint(l)%32) | int32(uint32(ck)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(fw)
		cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
		fx = cm<<(uint(l)%32) | int32(uint32(cl)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+7)) = uint8(fx)
		cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
		fy = cn<<(uint(l)%32) | int32(uint32(cm)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+6)) = uint8(fy)
		co = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
		fz = co<<(uint(l)%32) | int32(uint32(cn)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+5)) = uint8(fz)
		cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
		fA = cp<<(uint(l)%32) | int32(uint32(co)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(fA)
		cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		fB = cq<<(uint(l)%32) | int32(uint32(cp)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(fB)
		cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
		fC = cr<<(uint(l)%32) | int32(uint32(cq)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(fC)
		cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
		fD = cs<<(uint(l)%32) | int32(uint32(cr)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(fD)
		fE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		fF = fE<<(uint(l)%32) | int32(uint32(cs)>>(uint(k)%32))
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(fF)
		fG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+31)))
		o = 7
		fH = fG ^ int32(uint32(fo)>>(uint(o)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(fH)
		aa = *(*int32)(unsafe.Add(a, uint32(f)+64))
		fI = int32(*(*int8)(unsafe.Add(a, uint32(aa)+16)))
		p = aa + 16
		q = 1
		r = aa + 32
		ct = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
		fJ = ct << (uint(q) % 32)
		*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(fJ)
		cu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+14)))
		fK = cu<<(uint(q)%32) | int32(uint32(ct)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+14)) = uint8(fK)
		cv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+13)))
		fL = cv<<(uint(q)%32) | int32(uint32(cu)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(fL)
		cw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
		fM = cw<<(uint(q)%32) | int32(uint32(cv)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(fM)
		cx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+11)))
		fN = cx<<(uint(q)%32) | int32(uint32(cw)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(fN)
		cy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+10)))
		fO = cy<<(uint(q)%32) | int32(uint32(cx)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(fO)
		cz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
		fP = cz<<(uint(q)%32) | int32(uint32(cy)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+9)) = uint8(fP)
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
		fQ = cA<<(uint(q)%32) | int32(uint32(cz)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(fQ)
		cB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+7)))
		fR = cB<<(uint(q)%32) | int32(uint32(cA)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(fR)
		cC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
		fS = cC<<(uint(q)%32) | int32(uint32(cB)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+6)) = uint8(fS)
		cD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
		fT = cD<<(uint(q)%32) | int32(uint32(cC)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(fT)
		cE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
		fU = cE<<(uint(q)%32) | int32(uint32(cD)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(fU)
		cF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
		fV = cF<<(uint(q)%32) | int32(uint32(cE)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(fV)
		cG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
		fW = cG<<(uint(q)%32) | int32(uint32(cF)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(fW)
		cH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
		fX = cH<<(uint(q)%32) | int32(uint32(cG)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(fX)
		fY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
		fZ = fY<<(uint(q)%32) | int32(uint32(cH)>>(uint(o)%32))
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(fZ)
		f0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+47)))
		s = 7
		f1 = f0 ^ int32(uint32(fI)>>(uint(s)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(aa)+47)) = uint8(f1)
		ab = *(*int32)(unsafe.Add(a, uint32(f)+64))
		f2 = int32(*(*int8)(unsafe.Add(a, uint32(ab)+32)))
		t = ab + 32
		u = 1
		v = ab + 48
		cI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
		f3 = cI << (uint(u) % 32)
		*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(f3)
		cJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+14)))
		f4 = cJ<<(uint(u)%32) | int32(uint32(cI)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+14)) = uint8(f4)
		cK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+13)))
		f5 = cK<<(uint(u)%32) | int32(uint32(cJ)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+13)) = uint8(f5)
		cL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
		f6 = cL<<(uint(u)%32) | int32(uint32(cK)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(f6)
		cM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+11)))
		f7 = cM<<(uint(u)%32) | int32(uint32(cL)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(f7)
		cN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+10)))
		f8 = cN<<(uint(u)%32) | int32(uint32(cM)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+10)) = uint8(f8)
		cO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
		f9 = cO<<(uint(u)%32) | int32(uint32(cN)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+9)) = uint8(f9)
		cP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
		ga = cP<<(uint(u)%32) | int32(uint32(cO)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(ga)
		cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+7)))
		gb = cQ<<(uint(u)%32) | int32(uint32(cP)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(gb)
		cR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
		gc = cR<<(uint(u)%32) | int32(uint32(cQ)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(gc)
		cS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
		gd = cS<<(uint(u)%32) | int32(uint32(cR)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+5)) = uint8(gd)
		cT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
		ge = cT<<(uint(u)%32) | int32(uint32(cS)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(ge)
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
		gf = cU<<(uint(u)%32) | int32(uint32(cT)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(gf)
		cV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
		gg = cV<<(uint(u)%32) | int32(uint32(cU)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(gg)
		cW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
		gh = cW<<(uint(u)%32) | int32(uint32(cV)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(gh)
		gi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		gj = gi<<(uint(u)%32) | int32(uint32(cW)>>(uint(s)%32))
		*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(gj)
		gk = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+63)))
		w = 7
		gl = gk ^ int32(uint32(f2)>>(uint(w)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(ab)+63)) = uint8(gl)
		ac = *(*int32)(unsafe.Add(a, uint32(f)+64))
		gm = int32(*(*int8)(unsafe.Add(a, uint32(ac)+48)))
		x = ac + 48
		y = 1
		z = ac - -64
		cX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+15)))
		gn = cX << (uint(y) % 32)
		*(*uint8)(unsafe.Add(a, uint32(z)+15)) = uint8(gn)
		cY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+14)))
		gp = cY<<(uint(y)%32) | int32(uint32(cX)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+14)) = uint8(gp)
		cZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+13)))
		gq = cZ<<(uint(y)%32) | int32(uint32(cY)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+13)) = uint8(gq)
		c0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
		gr = c0<<(uint(y)%32) | int32(uint32(cZ)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(gr)
		c1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+11)))
		gs = c1<<(uint(y)%32) | int32(uint32(c0)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+11)) = uint8(gs)
		c2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+10)))
		gt = c2<<(uint(y)%32) | int32(uint32(c1)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+10)) = uint8(gt)
		c3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
		gu = c3<<(uint(y)%32) | int32(uint32(c2)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+9)) = uint8(gu)
		c4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
		gv = c4<<(uint(y)%32) | int32(uint32(c3)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(gv)
		c5 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+7)))
		gw = c5<<(uint(y)%32) | int32(uint32(c4)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+7)) = uint8(gw)
		c6 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
		gx = c6<<(uint(y)%32) | int32(uint32(c5)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+6)) = uint8(gx)
		c7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
		gy = c7<<(uint(y)%32) | int32(uint32(c6)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+5)) = uint8(gy)
		c8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
		gz = c8<<(uint(y)%32) | int32(uint32(c7)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(gz)
		c9 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
		gA = c9<<(uint(y)%32) | int32(uint32(c8)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+3)) = uint8(gA)
		da = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
		gB = da<<(uint(y)%32) | int32(uint32(c9)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(gB)
		db = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
		gC = db<<(uint(y)%32) | int32(uint32(da)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(gC)
		gD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
		gE = gD<<(uint(y)%32) | int32(uint32(db)>>(uint(w)%32))
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(gE)
		gF = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+79)))
		gG = gF ^ int32(uint32(gm)>>7)&135
		*(*uint8)(unsafe.Add(a, uint32(ac)+79)) = uint8(gG)
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4
		dc = h
		goto h
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(H+44)))
	ar = 255
	as = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(L&ar<<(uint(as)%32))+uint32(_consts[87])))
	at = 6
	D = 1020
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(at)%32))&D)+uint32(_consts[88])))
	au = 14
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(au)%32))&D)+uint32(_consts[83])))
	av = 22
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(av)%32))&D)+uint32(_consts[89])))
	eb = *(*int32)(unsafe.Add(a, uint32(H+40)))
	ec = *(*int32)(unsafe.Add(a, uint32(N&ar<<(uint(as)%32))+uint32(_consts[87])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(at)%32))&D)+uint32(_consts[88])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(au)%32))&D)+uint32(_consts[83])))
	ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(av)%32))&D)+uint32(_consts[89])))
	eg = *(*int32)(unsafe.Add(a, uint32(H+36)))
	eh = *(*int32)(unsafe.Add(a, uint32(O&ar<<(uint(as)%32))+uint32(_consts[87])))
	ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(at)%32))&D)+uint32(_consts[88])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(au)%32))&D)+uint32(_consts[83])))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(av)%32))&D)+uint32(_consts[89])))
	bJ = H + 32
	el = *(*int32)(unsafe.Add(a, uint32(bJ)))
	em = *(*int32)(unsafe.Add(a, uint32(K&ar<<(uint(as)%32))+uint32(_consts[87])))
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(at)%32))&D)+uint32(_consts[88])))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(au)%32))&D)+uint32(_consts[83])))
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(av)%32))&D)+uint32(_consts[89])))
	H = bJ
	W = d6 ^ (d7 ^ (d8 ^ (d9 ^ ea)))
	X = el ^ (em ^ (en ^ (eo ^ ep)))
	Y = eb ^ (ec ^ (ed ^ (ee ^ ef)))
	Z = eg ^ (eh ^ (ei ^ (ej ^ ek)))
	a9 = a9 - 1
	goto r
i:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	dd = 1
	gI = gH | dd
	*(*uint8)(unsafe.Add(a, uint32(l0)+780)) = uint8(gI)
	de = dd
	goto j
}
func Fn17267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, X, b, Y, s, Z, d, t, u, i, c, v, aa, ab, ac, ad int32
	var ae, af, ag, ah, w, ai, x, y, z, A, B, C, e, D, E, aj int32
	var ak, al, am, F, G, H, j, I, J, an, K, ao, L, ap, aq, N int32
	var O, o, P, Q, f, R, k, g, h, S, T, ar, as, at, au, p int32
	var q, r, U, av, aw, V, W, ax, l int32
	var ay, az, aA, aB, aC, aD int64
	n = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	if uint32(l4) < 16 {
		l = n
		goto b
	}
	if l4&-2147483641 != 0 {
		l = n
		goto b
	}
	if l4 == 16 {
		goto d
	}
	if uint32(l4) < 24 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	d = l4 - 8
	if d != 0 {
		goto e
	}
f:
	t = int32(uint32(d)>>3) * 6
	u = n
g:
	i = l2 + l4 - 16
	c = t
	v = 0
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	ab = aa ^ c
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(ab)
	if 256 <= uint32(c) {
		goto i
	}
j:
	aB = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	w = b + 16
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, w, w, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i))) = aC
	x = 8
	y = c - 1
	z = v + x
	if uint32(z) < uint32(d) {
		i = i - x
		c = y
		v = z
		goto h
	}
	A = u + 1
	if A != 6 {
		t = y
		u = A
		goto g
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	B = d
k:
	if l1 == 0 {
		goto l
	}
	H = 0
	j = H
	I = H
m:
	J = b + 8 + j
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = l1 + j
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J+L))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K+L))))
	N = I | (an ^ ao) | (ap ^ aq)
	O = j + 2
	if 4 != O {
		j = O
		I = N
		goto m
	}
	if N != 0 {
		goto a
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = 16
	Q = 8
	f = int32(uint32((o^base.I32_rotr(o, P))&-16711936)>>(uint(Q)%32)) ^ base.I32_rotr(o, Q)
	if uint32(f) <= uint32(l4-P) {
		goto a
	}
	if uint32(l4&-8-8) < uint32(f) {
		goto a
	}
	R = l2 + f
	k = B - f
	g = 0
	if k == g {
		goto o
	}
	if k != 1 {
		goto p
	}
	r = g
	U = g
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R+r))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[90]))))
	V = U | (av ^ aw)
r:
	W = V
s:
	if W == 0 {
		l = f
		goto b
	}
a:
	Fn15844(m, l2, l4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	l = 0
b:
	m.G0 = b + 32
	return l
d:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, l3, b+16, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	s = 16
	Fn15844(m, b+s, s)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		B = 8
		goto k
	}
c:
	return 0
e:
	base.MemoryCopy(m, l2, l3+8, d)
	goto f
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	ad = ac ^ int32(uint32(c)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	af = ae ^ int32(uint32(c)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	ah = ag ^ int32(uint32(c)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ah)
	goto j
l:
	C = 0
	e = C
	D = C
t:
	E = b + 8 + e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))))
	F = D | (aj ^ ak) | (al ^ am)
	G = e + 2
	if 4 != G {
		e = G
		D = F
		goto t
	}
	if F == 0 {
		goto n
	}
	goto a
o:
	W = 0
	goto s
p:
	h = g
	S = g
u:
	T = R + h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[90]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[93]))))
	p = S | (ar ^ as) | (at ^ au)
	q = h + 2
	if k&-2 != q {
		h = q
		S = p
		goto u
	}
	if k&1 == 0 {
		V = p
		goto r
	}
	r = q
	U = p
	goto q
}
func Fn17649(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, D, b, E, l, F, h, e, G, H, I, J, K, i, n, L int32
	var N, f, o, c, g, p, q, r, j, s, t, u, v, O, w, x int32
	var P, y, Q, z, R, A, B, S, C, T, U, V, W, X, Y, Z int32
	var aa, k int32
	_, _ = W, Y
	d = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+52))
	e = Fn15838(m, h, 8976916, 629)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		k = d
		goto c
	}
	H = Fn15874(m, b+12, e, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	J = Fn15884(m, b+12, l0+16, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	if l != 0 {
		goto d
	}
e:
	B = b + 40
	if B == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+12)+12))
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	C = 1
g:
	if C == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != h {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn15841(m, U, 8976916, 644)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e
	W = Fn15880(m, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = 1
c:
	m.G0 = b + 48
	return k
a:
	return 0
b:
	Y = Fn15880(m, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15841(m, e, 8976916, 650)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = d
	goto c
d:
	i = E
	n = d
h:
	L = Fn15867(m, b+12, 320, b+44)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	f = 0
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + c
	g = f + i
	p = *(*int32)(unsafe.Add(a, uint32(g+12)))
	q = 8
	r = *(*int32)(unsafe.Add(a, uint32(g+q)))
	j = 4
	s = *(*int32)(unsafe.Add(a, uint32(g+j)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + c
	v = 2
	O = s<<(uint(v)%32) | int32(uint32(t)>>(uint(q)%32))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(O)
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + c
	x = 6
	P = r<<(uint(j)%32) | int32(uint32(s)>>(uint(x)%32))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(P)
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + c
	Q = p<<(uint(x)%32) | int32(uint32(r)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Q)
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + c
	R = int32(uint32(p) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(R)
	if uint32(f) < 1008 {
		f = f + 16
		goto i
	}
	A = n + 1
	if A != l {
		i = i + 1024
		n = A
		goto h
	}
	goto e
f:
	C = 0
	goto g
}
func Fn17650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, F, G, H, I, J, K, q, r, L, i, d, N, s, t, O int32
	var u, v, j, w, f, k, l, P, g, x, h, n, y, z, A, B int32
	var C, D, o, Q, R, S, T, U, V, W, p, E, X, c, Y, e int32
	var Z, aa, ab, ac int64
	b = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if F != 0 {
		e = b
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if G != 0 {
		e = b
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if l2 != I {
		e = b
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if J != 0 {
		i = b
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(K)+24))
	r = Fn15743(m, q, 1024, 8744640, 35)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = r
	if r == 0 {
		i = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = q
	i = 1
d:
	if i == 0 {
		e = b
		goto c
	}
	d = Fn15015(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l2 < 0 {
		c = b
		goto b
	}
	if d == 0 {
		c = b
		goto b
	}
	if uint32(l2) < 32 {
		c = b
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	s = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if s != 0 {
		goto g
	}
e:
	o = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Fn15018(m, d, Q, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 1 {
		p = o
		goto f
	}
	T = Fn15023(m, d, l1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 1 {
		p = o
		goto f
	}
	V = Fn15028(m, d, l0+48, 64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = base.B2i32(V == 1)
f:
	if p == 0 {
		c = b
		goto b
	}
	E = Fn15855(m, l1, l2, 8976916, 692)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = E
	c = base.B2i32(E != 0)
b:
	Fn15016(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = c
c:
	return e
a:
	return 0
g:
	t = 32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	u = l1 + t
	v = l2 - t
	j = O
	w = b
h:
	f = u
	k = v
	l = -16
i:
	if uint32(k) < 5 {
		c = b
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	g = j + l
	x = 16
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1023
	*(*int32)(unsafe.Add(a, uint32(g+x))) = h & n
	y = 20
	*(*int32)(unsafe.Add(a, uint32(g+24))) = int32(uint32(h)>>(uint(y)%32)) & n
	*(*int32)(unsafe.Add(a, uint32(g+y))) = int32(uint32(h)>>10) & n
	*(*int32)(unsafe.Add(a, uint32(g+28))) = P<<2 | int32(uint32(h)>>30)
	z = 5
	A = f + z
	B = k - z
	C = l + x
	if uint32(C) < 1008 {
		f = A
		k = B
		l = C
		goto i
	}
	D = w + 1
	if D != s {
		u = A
		v = B
		j = j + 1024
		w = D
		goto h
	}
	goto e
	goto e
}
func Fn17656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, c, I, J, d, e, k, v, f, g, l, h, w, x, n int32
	var y, o, z, A, p, B, q, C, r, s, D, t, E, i, j, F int32
	var u, K, L, G int32
	H = m.G0
	b = H - 16
	m.G0 = b
	c = 0
a:
	I = Fn15867(m, l1, 10, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		goto c
	}
	d = 524288
	e = l0 + c
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	v = d - k
	f = 8904706
	g = 31
	l = v & (k - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	h = -1
	w = l ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = 4
	n = *(*int32)(unsafe.Add(a, uint32(e+x)))
	y = d - n
	o = y & (n - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	z = o ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = 8
	p = *(*int32)(unsafe.Add(a, uint32(e+A)))
	B = d - p
	q = B & (p - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	C = q ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(e+r)))
	D = d - s
	t = D & (s - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	E = t ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 8904705
	F = y&z | o&(j-n)
	*(*int32)(unsafe.Add(a, uint32(i))) = v&w | l&(j-k) | F<<20
	u = D&E | t&(j-s)
	K = int32(uint32(u) >> (uint(r) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(K)
	L = int32(uint32(u) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = (B&C|q&(j-p))<<(uint(A)%32) | int32(uint32(F)>>(uint(r)%32)) | u<<28
	if uint32(c) < 1008 {
		c = c + 16
		goto a
	}
	G = 1
d:
	m.G0 = b + 16
	return G
c:
	G = 0
	goto d
b:
	return 0
}
func Fn17669(m *base.Module, l0 int32) {
	a := m.M
	var J, b, h, d, e, t, u, g, i, j, f, v, w, x, k, l int32
	var y, c, n, o, z, A, p, B, q, C, r, D, s, E, F, G int32
	var H int32
	var K, L, I int64
	J = m.G0
	b = J - 16
	h = 256
	d = 1
	for {
		e = int32(uint32(h) >> 1)
		if 0 < d {
			t = 2
			u = 0
			g = u
			i = l0
			j = u
			for {
				if e != 0 {
					K = int64(*(*uint32)(unsafe.Add(a, uint32(d<<(uint(t)%32)+23641312+j<<2))))
					f = i
					v = g
					for {
						w = *(*int32)(unsafe.Add(a, uint32(f)))
						x = f + e<<(uint(t)%32)
						L = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
						I = L * K
						k = base.I32_wrap_i64(int64(uint64(I*4236238847&4294967295*8380417+I) >> 32))
						l = 8380417
						y = k - l
						c = -1
						n = 31
						o = y & (k ^ c) >> (uint(n) % 32)
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
						z = o ^ c
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
						A = y&z | k&o
						p = w + A
						B = p - l
						q = B & (p ^ c) >> (uint(n) % 32)
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
						C = q ^ c
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
						*(*int32)(unsafe.Add(a, uint32(f))) = C&B | p&q
						r = w - A
						D = r + l
						s = r & (D ^ c) >> (uint(n) % 32)
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
						E = s ^ c
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
						*(*int32)(unsafe.Add(a, uint32(x))) = E&r | D&s
						F = v + 1
						if uint32(F) < uint32(e+g) {
							f = f + 4
							v = F
							continue
						}
						break
						break
					}
				} else {
				}
				G = j + 1
				if G != d {
					g = g + h&510
					i = i + e<<3
					j = G
					continue
				}
				break
				break
			}
		} else {
		}
		H = d << 1
		if H < 256 {
			h = e
			d = H
			continue
		}
		break
		break
	}
	return
}
func Fn18561(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, d, q, e, f, r, g, h, c, i, s, t int32
	var j, u, k, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	b = Fn15839(m, 168, 8984244, 56)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto d
	}
e:
	g = 4
	h = b + g
	c = l0 + g
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto f
	}
	j = 0
g:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	k = 1
h:
	if k == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	y = Fn17078(m, w, x, b+148, b+156)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	C = Fn17078(m, A, B, b+152, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E
	return b
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8984244, 58, 8424976)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786688, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15487(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn17071(m, b+4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	K = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15843(m, J, K, 8984244, 73)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+152))
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn15843(m, N, O, 8984244, 74)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15844(m, b, 168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	Fn15841(m, b, 8984244, 85)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
d:
	f = Fn15488(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		goto b
	}
	goto e
f:
	s = Fn15020(m, i)
	a = m.M
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(c)+4))
		j = t
		goto g
	}
	k = 0
	goto h
}
func Fn18964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, x, b, p, y, z, j, A, q, B, r, C, D, E, k, l int32
	var n, s, F, G, t, u, H, f, c, I, J, K, v, L, N, O int32
	var w, P, Q, R, o, S, T, U, V, d, e, W, X, Y, Z, aa int32
	var g int32
	var h int64
	i = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	if l1&3 == i {
		g = i
		goto c
	}
	if l0 == 0 {
		g = i
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(r)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = E + B
	n = C + D
	if l1&2 != 0 {
		goto h
	}
	t = p
i:
	if l1&1 == 0 {
		goto d
	}
	if uint32(t) < 2 {
		goto d
	}
	u = Fn15839(m, l, 8975754, 292)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u != 0 {
		goto d
	}
	d = 0
	e = k
b:
	Fn15890(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15848(m, X, l, 8975754, 324)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, Z, n, 8975754, 325)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b + 48
	return g
g:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8975754, 272, 8446444)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 128, j, j)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		g = j
		goto c
	}
a:
	return 0
h:
	s = Fn15838(m, n, 8975754, 280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		t = G
		goto i
	}
	d = 0
	e = k
	goto b
d:
	f = 0
	c = Fn15889(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	J = Fn18948(m, b+8, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = f
		e = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if L != 2 {
		goto e
	}
	N = Fn15902(m, c, 0, 8990353, v, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	d = f
	e = c
	goto b
j:
	d = f
	e = 0
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P != 2 {
		goto f
	}
	Q = Fn15902(m, c, 0, 8426733, w, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = f
		e = c
		goto b
	}
f:
	o = Fn15899(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		d = f
		e = c
		goto b
	}
	T = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, o, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15948(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = T
	e = c
	goto b
}
func Fn19367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, E, b, F, G, r, H, s, I, J, t, K, u, L, N, v int32
	var w, O, P, x, g, Q, R, S, T, U, V, h, y, i, W, X int32
	var Y, Z, aa, ab, j, z, ac, ad, ae, k, af, d, l, A, B, C int32
	var n, ag, ah, ai, aj, o, p, ak, f, q, al, am, D, an, ao, ap int32
	var c int32
	e = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	if l1 == e {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = s + 1
	if base.B2i32(0 < s) == 0 {
		goto i
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	N = L & 226
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(N)
	v = l0 + 8
	w = Fn15875(m, b+4, v, 256)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	switch P - 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8983315, 312, 8473689)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 57, 786691, D, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15372(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	Fn15888(m, b+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 32
	return c
h:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8983315, 277, 8473689)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 114, r, r)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = e
		goto b
	}
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8983315, 282, 8473689)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 786691, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = e
	goto b
l:
	k = l0 + 264
	if k == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = af
m:
	d = b + 4
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == l {
		goto n
	}
	n = A
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if ag&1 != 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = n + aj
d:
	p = o
q:
	Fn15888(m, b+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = 1
	if p == 0 {
		c = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if q == 0 {
		c = f
		goto b
	}
	if q == 0 {
		c = f
		goto b
	}
	base.MemoryCopy(m, v, p, q)
	c = f
	goto b
c:
	Fn15888(m, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = 1
	goto b
e:
	if z == 0 {
		goto c
	}
	ac = Fn15880(m, b+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto l
	}
	goto c
k:
	if w == 0 {
		goto c
	}
	y = 0
	i = b + 4
	W = Fn18672(m, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		j = y
		goto f
	}
	Y = Fn18667(m, i, -1, 23759787, 5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		j = y
		goto f
	}
	aa = Fn18673(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = base.B2i32(aa != 0)
f:
	z = j
	goto e
j:
	if w == 0 {
		goto c
	}
	x = 0
	g = b + 4
	Q = Fn18672(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		h = x
		goto g
	}
	S = Fn18667(m, g, -1, 23759782, 5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		h = x
		goto g
	}
	U = Fn18673(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = base.B2i32(U != 0)
g:
	z = h
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B == 0 {
		o = l
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		o = l
		goto d
	}
	n = C
	goto o
p:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = n + ah - ai
	goto q
}
func Fn20053(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var w, b, d, g, x, y, z, A, B, C, D, E, F, j, l, G int32
	var h, H, n, c, o, p, q, I, J, K, L, N, O, P, Q, R int32
	var r, i, S, T, U, V, s, t, u, W, v, k, X, Y, Z, aa int32
	var ab, ac, e, f int32
	_ = N
	w = m.G0
	b = w - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+88))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+57)))
	if x&144 != 0 {
		goto c
	}
	z = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+56)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = l1
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 5 <= A {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = Fn19905(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
f:
	if j == 100 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	u = Fn19911(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == v {
		goto i
	}
	Z = Fn19928(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	ab = Fn20047(m, k, 8580213, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = u
	f = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	m.G0 = b + 48
	return e
c:
	Fn19920(m, g+40, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 4
	B = Fn19923(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
	goto f
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+96))
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(h)+54)))
	if uint32(l) < uint32(H) {
		goto j
	}
	q = 8710061
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	J = Fn20047(m, I, 8567587, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = Fn19911(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e = 1
	f = J
	goto b
l:
	P = int32(*(*int16)(unsafe.Add(a, uint32(h)+52)))
	Q = *(*int32)(unsafe.Add(a, uint32(n+P<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	if 128 <= uint32(c) {
		goto m
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	r = R
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	i = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+11)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	V = U | 16
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(V)
	s = 0
	e = s
	f = s
	goto b
j:
	n = h + l<<2 + 84
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if 11 < uint32(c) {
		goto l
	}
	if c == 7 {
		goto o
	}
	o = 8608487
p:
	if c != 0 {
		goto q
	}
	p = 8710061
r:
	q = p
	goto k
o:
	o = 8718506
	goto p
q:
	p = o
	goto r
m:
	r = int32(uint32(c-12) >> 1)
	goto n
h:
	e = j
	f = 0
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l1
	X = Fn20047(m, k, 8886081, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = 1
	f = X
	goto b
}
func Fn20251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, s, t, d, h, u, v, w, x, i, j, y, z, A, B int32
	var c, C, D, E, e, F, k, G, H, I, J, K, l, L, n, o int32
	var N, O, P, p, q, Q, R, S, T, U, V, W, X, Y, Z, f int32
	var r, aa, ab, ac, ad int32
	_, _, _, _, _ = v, z, O, S, ab
	b = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if s == 0 {
		goto e
	}
	switch b - 2 {
	case 0, 2:
		goto e
	default:
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	return ad
e:
	if b == g {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(b)
	if b&1 != 0 {
		goto d
	}
	if g&5 != 1 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if t != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if 2 <= uint32(x) {
		goto k
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if c == 0 {
		goto l
	}
	if c != 1 {
		goto c
	}
m:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if 5 < uint32(e) {
		goto c
	}
	if int32(1)<<(uint(e)%32)&35 == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if F != 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, k, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	l = K
o:
	if l&255 == 5 {
		goto c
	}
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(L)
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if o != 0 {
		goto p
	}
q:
	if c != 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if Q == 0 {
		goto r
	}
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if U == 5 {
		goto g
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(V)
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	return X
d:
	switch b - 2 {
	case 0, 2:
		goto t
	default:
		goto b
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		goto j
	}
a:
	return 0
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if j == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	z = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, y, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	return B
h:
	Fn20172(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	return Z
f:
	if c != 0 {
		goto b
	}
	goto h
l:
	C = Fn20164(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if E == 1 {
		goto m
	}
	if C == 0 {
		goto c
	}
	goto h
n:
	l = e
	goto o
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	O = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, n, N, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
r:
	R = *(*int32)(unsafe.Add(a, uint32(q)+32))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, p, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto s
t:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto b
}
func Fn20329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, K, c, o, L, w, N, O, f, b, g, P, p, h, Q, R int32
	var i, j, k, x, S, T, y, z, q, A, r, B, U, V, W, C int32
	var D, l, E, s, d, e, F, t, G, u, H, X, Y, Z, I, J int32
	var v int32
	_, _ = V, Y
	n = 0
	K = m.G0
	c = K - 96
	m.G0 = c
	if l2 <= n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = *(*int32)(unsafe.Add(a, uint32(L)+40))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	f = l1
	b = n
	g = n
g:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = *(*int32)(unsafe.Add(a, uint32(P+f<<2)))
	if uint32(p) < uint32(N+(o+O)+8) {
		d = b
		e = g
		goto c
	}
	if uint32(o+w) <= uint32(p) {
		d = b
		e = g
		goto c
	}
	h = (p - o) & 65535
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q+f<<1))))
	i = h + R
	if b <= 0 {
		l = b
		goto a
	}
	j = c + 48
	k = c
	x = b
h:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if i == S {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if h != T {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	s = b
d:
	d = s
	e = g + 1
c:
	F = f + 1
	if F < l1+l2 {
		f = F
		b = d
		g = e
		goto g
	}
	if d <= 0 {
		v = e
		goto e
	}
	t = c + 48
	G = d
	u = c
k:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = Fn20325(m, l0, H, X-H)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	I = 4
	J = G - 1
	if J != 0 {
		t = t + I
		G = J
		u = u + I
		goto k
	}
	v = e
e:
	m.G0 = c + 96
	return v
b:
	v = 0
	goto e
a:
	E = l << 2
	*(*int32)(unsafe.Add(a, uint32(c+E))) = i
	*(*int32)(unsafe.Add(a, uint32(c+48+E))) = h
	if uint32(w) < uint32(i) {
		goto b
	}
	s = l + 1
	goto d
l:
	if b < 10 {
		l = b
		goto a
	}
	q = c + 48
	A = b
	r = c
m:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = Fn20325(m, l0, B, U-B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	C = 4
	D = A - 1
	if D != 0 {
		q = q + C
		A = D
		r = r + C
		goto m
	}
	l = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	s = b
	goto d
j:
	y = 4
	z = x - 1
	if z == 0 {
		goto l
	}
	j = j + y
	k = k + y
	x = z
	goto h
f:
	return 0
}
func Fn20378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, f, b, h, i, j, k, z, l, n, A, B, o, p, C int32
	var D, E, F, q, r, G, s, H, t, I, u, J, v, K, L, N int32
	var O, d, e, P, w, x int32
	var y int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) <= uint32(l1) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = f + l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	i = int32(uint32(h) >> 4)
	if uint32(h) <= 191 {
		d = i
		e = 1
		goto a
	}
	switch i - 12 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	q = l1 + 8
	if uint32(c) <= uint32(q) {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if G != 0 {
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if H != 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if I != 0 {
		goto j
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if J != 0 {
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q+f))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	d = K | (L<<16 | N<<24 | O<<8)
	e = 9
a:
	y = base.I64_extend_i32_u(e) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(c)) < uint64(y) {
		goto l
	}
b:
	w = d
	x = e
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	return x
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	return g
f:
	o = l1 + 4
	if uint32(c) <= uint32(o) {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o+f))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	d = C | (D<<16 | E<<24 | F<<8)
	e = 5
	goto a
e:
	l = l1 + 2
	if uint32(c) <= uint32(l) {
		goto o
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+f))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	d = A | B<<8
	e = 3
	goto a
d:
	j = l1 + 1
	if !(uint32(c) <= uint32(j)) {
		z = int32(*(*uint8)(unsafe.Add(a, uint32(j+f))))
		d = z
		e = 2
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return k
o:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	return n
n:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	return p
g:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	return r
h:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	return s
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	return t
j:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	return u
k:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	return v
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(c-P)) < uint64(y) {
		w = 0
		x = 0
		goto m
	}
	goto b
	goto b
}
func Fn20458(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, c, aB, J, aC, i, K, u, j, e, v, b, d, L, N, aD int32
	var O, P, aE, Q, R, aF, k, S, w, x, T, U, V, aG, aH, l int32
	var W, n, X, y, z, Y, Z, aa, aI, aJ, o, ab, p, ac, A, B int32
	var ad, ae, af, aK, aL, q, ag, ah, aM, f, C, D, g, ai, aj, r int32
	var aN, ak, al, E, F, am, an, s, h, ao, ap, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, G, H, aq, ar, I, as, at, aW, aX, au, av, aw, ax int32
	var ay, t, aY, az, aZ int32
	_ = aN
	aA = m.G0
	c = aA - 16
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aB != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J != 0 {
		goto m
	}
	i = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K == 0 {
		j = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if u <= i {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	j = u
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v&4096 != 0 {
		goto o
	}
	if e == 0 {
		t = j
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < f {
		goto p
	}
	ax = j
	ay = v
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	t = ax
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = t + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(aY)+132))
	if t < az {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	Fn19917(m, l0, 9242617, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto r
	}
a:
	m.G0 = c + 16
	return
m:
	aC = *(*int32)(unsafe.Add(a, uint32(J)+24))
	i = aC
	goto n
o:
	b = c + 12
	if e != 0 {
		goto s
	}
t:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aM
	goto c
s:
	d = e
u:
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if L == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if N <= aD {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
d:
	O = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if O == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if P <= aE {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P
e:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if Q == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if R <= aF {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if k == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S <= 0 {
		goto g
	}
	w = k + 8
	x = S
	T = 0
v:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if U == 0 {
		l = x
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if V <= aG {
		l = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	l = aH
h:
	W = T + 1
	if W < l {
		w = w + 16
		x = l
		T = W
		goto v
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if n == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X <= 0 {
		goto i
	}
	y = n + 8
	z = X
	Y = 0
w:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if Z == 0 {
		o = z
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa <= aI {
		o = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	o = aJ
j:
	ab = Y + 1
	if ab < o {
		y = y + 16
		z = o
		Y = ab
		goto w
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if p == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if ac <= 0 {
		goto k
	}
	A = p + 8
	B = ac
	ad = 0
x:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if ae == 0 {
		q = B
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if af <= aK {
		q = B
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aL
l:
	ag = ad + 1
	if ag < q {
		A = A + 16
		B = q
		ad = ag
		goto x
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ah != 0 {
		d = ah
		goto u
	}
	goto t
p:
	C = e + 8
	D = f
	g = j
	ai = 0
y:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj != 0 {
		goto z
	}
	E = D
	F = g
A:
	am = ai + 1
	if am < E {
		C = C + 16
		D = E
		g = F
		ai = am
		goto y
	}
	an = f & 3
	s = 0
	if 4 <= uint32(f) {
		goto B
	}
	aq = s
	ar = s
C:
	I = ar<<4 + e + 8
	as = aq
	at = an
D:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	au = aX | as
	av = at - 1
	if av != 0 {
		I = I + 16
		as = au
		at = av
		goto D
	}
	aw = au
E:
	ax = F
	ay = aw&4194824 | v
	goto q
z:
	r = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	aN = base.B2i32(g < r)
	if g < r {
		goto F
	}
	ak = D
G:
	if g < r {
		goto H
	}
	al = g
I:
	E = ak
	F = al
	goto A
F:
	ak = f
	goto G
H:
	al = r
	goto I
B:
	h = e + 56
	ao = s
	ap = s
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(h-16)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(h-32)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(h-48)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	G = aP | (aR | (aT | (aV | ao)))
	H = ap + 4
	if f&2147483644 != H {
		h = h - -64
		ao = G
		ap = H
		goto J
	}
	if an == 0 {
		aw = G
		goto E
	}
	aq = G
	ar = H
	goto C
r:
	return
}
func Fn20810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, q, r, B, C, D, E, F, c, e, f, G, H, s, I, J int32
	var K, b, t, L, N, O, P, g, Q, u, v, h, i, j, R, S int32
	var w, T, U, x, V, W, y, X, Y, k, l, n, o, z, Z, aa int32
	var p, A, ab, ac int32
	_ = O
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	r = 514
	if q&r != r {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if B != 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = d
	e = C
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&2 == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if G != 1 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = H
b:
	if e != 0 {
		goto g
	}
h:
	return
c:
	if q&1 != 0 {
		c = d
		e = 0
		goto d
	}
	D = Fn19870(m, d, 1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(l2)))
		c = F
		e = D
		goto d
	}
a:
	return
e:
	if f&16 != 0 {
		goto i
	}
	if f&1 != 0 {
		b = 0
		goto b
	}
	J = Fn19987(m, c, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = J
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&1024 == 0 {
		b = s
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	b = I + s
	goto b
j:
	Fn19997(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+120))
	if N <= b {
		goto k
	}
	g = Fn19863(m, base.I64_extend_i32_s(b)+1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	if b <= 0 {
		goto f
	}
	u = b & 3
	v = 0
	if 4 <= uint32(b) {
		goto l
	}
	l = v
m:
	n = l + e
	o = l + g
	z = u
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aa)
	p = 1
	A = z - p
	if A != 0 {
		n = n + p
		o = o + p
		z = A
		goto n
	}
f:
	Fn19995(m, l0, g, b, 1, 14029)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	O = Fn19921(m, t, 8765921, -1, 1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
l:
	h = v
o:
	i = h + g
	j = h + e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	w = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j+w))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(i+w))) = uint8(U)
	x = 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j+x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(W)
	y = 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+y))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(Y)
	k = h + 4
	if b&2147483644 != k {
		h = k
		goto o
	}
	if u == 0 {
		goto f
	}
	l = k
	goto m
}
func Fn21033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, x, c, l, y, b, n, z, A, B, C, D, E, f, F, G int32
	var H, I, J, K, L, h, N, o, O, i, P, Q, R, S, T, e int32
	var U, V, p, q, W, X, r, g, j, Y, Z, aa, s, ab, t, ac int32
	var ad, u, ae, af, d int32
	var v, ag, w int64
	_, _, _, _, _, _ = z, B, I, K, U, ac
	k = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = Fn20998(m, l0, 10, c+4, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = 1
	z = Fn20026(m, b, n, l1, -1, 0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
	D = Fn20025(m, b, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	v = base.I64_extend_i32_u(l3)
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+57)))
	if F&144 != 0 {
		goto g
	}
	H = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = v
h:
	I = Fn19905(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < ag {
		goto j
	}
k:
	o = Fn19915(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(P)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Q = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if o == i {
		goto l
	}
d:
	S = Fn19916(m, h, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
e:
	U = Fn20025(m, b, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l2 == 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+116))
	r = 1
	g = X + r
	j = 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(j)%32)) ^ base.I32_rotr(g, j)
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+4))
	s = Fn20044(m, Y, Z, aa, 8722794, 10, r, c+j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = Fn20069(m, t, c+12, 4, 0, 14043)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = Fn20067(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if u != 0 {
		d = u
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+116)) = g
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	K = Fn19905(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	e = 0
	goto e
f:
	B = Fn20031(m, b, 2, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
g:
	Fn19920(m, f+40, v)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
j:
	Fn19914(m, h, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if R == 0 {
		e = 0
		goto e
	}
	goto d
	goto d
}
func Fn21159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, h, v, c, w, i, x, y, z, A, j, B, C, k, D int32
	var E, F, d, G, H, I, J, K, f, L, N, O, g, P, Q, l int32
	var R, S, b, T, U, e, n, V int32
	var o, p, q, r, s int64
	_ = N
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if h != 0 {
		goto h
	}
i:
	x = Fn19861(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[96]))
	if z == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, _consts[97]))
	j = m.T0[A].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(C) <= 15 {
		goto k
	}
l:
	o = *(*int64)(unsafe.Add(a, _consts[99]))
	if o <= 0 {
		goto b
	}
	p = base.I64_extend_i32_s(j)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[100])))
	if q < o-p {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[102]))
	if r == 0 {
		goto b
	}
	if q < r-p {
		goto b
	}
c:
	if l2 != 0 {
		goto n
	}
f:
	n = 7
o:
	V = m.G0
	m.G0 = V + 32
	return n
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	n = 0
	goto o
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	T = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	e = b
	goto d
j:
	Q = *(*int32)(unsafe.Add(a, _consts[103]))
	l = m.T0[Q].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l != 0 {
		b = l
		goto e
	}
	goto c
b:
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[100]))
	f = I + K
	*(*int32)(unsafe.Add(a, _consts[100])) = f
	L = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(L) < uint32(f) {
		goto p
	}
q:
	N = 25702052
	O = *(*int32)(unsafe.Add(a, _consts[106]))
	g = O + 1
	*(*int32)(unsafe.Add(a, _consts[106])) = g
	P = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(g) <= uint32(P) {
		b = d
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = g
	b = d
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		e = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[k].(func(*base.Module, int32))(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = c
	goto d
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = h
s:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == v {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		c = i
		goto s
	}
	goto i
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, _consts[98])) = 16
	goto l
p:
	*(*int32)(unsafe.Add(a, _consts[105])) = f
	goto q
n:
	m.T0[l2].(func(*base.Module, int32))(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn21221(m *base.Module, l0 int32) {
	a := m.M
	var f, l, g, h, n, o, p, q, c, i, j, b, d, r, s, t int32
	var u, v, w, x, y, z, A, k, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, e, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o, v, x, C, F, I, L, P, S, V, Y, ab, ah, aj, ar, at
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	if g == f {
		goto b
	}
c:
	return
b:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(h)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	o = Fn20067(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q != 0 {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	C = Fn19911(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	F = Fn19911(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	I = Fn19911(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	L = Fn19911(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	P = Fn19911(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	S = Fn19911(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	V = Fn19911(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Y = Fn19911(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ab = Fn19911(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e != 0 {
		goto f
	}
g:
	an = *(*int32)(unsafe.Add(a, _consts[96]))
	if an != 0 {
		goto h
	}
i:
	av = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[av].(func(*base.Module, int32))(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto c
	}
a:
	return
d:
	c = f
j:
	i = l0 + 112 + c<<2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto k
	}
l:
	k = c + 1
	if k != 97 {
		c = k
		goto j
	}
	goto e
k:
	b = j
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, _consts[96]))
	if r != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	if d != 0 {
		b = d
		goto m
	}
	goto l
n:
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25702016
	w = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = w - t
	x = 25702052
	y = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = y - 1
	goto o
f:
	ad = *(*int32)(unsafe.Add(a, _consts[96]))
	if ad != 0 {
		goto p
	}
q:
	al = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[al].(func(*base.Module, int32))(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
p:
	ae = *(*int32)(unsafe.Add(a, _consts[104]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25702016
	ai = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = ai - af
	aj = 25702052
	ak = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = ak - 1
	goto q
h:
	ao = *(*int32)(unsafe.Add(a, _consts[104]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 25702016
	as = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = as - ap
	at = 25702052
	au = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = au - 1
	goto i
}
func Fn21249(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var G, o, H, e, p, q, I, J, K, L, r, j, N, O, s, f int32
	var h, k, g, c, t, u, i, b, P, Q, v, l, R, n, w, S int32
	var x, T, U, V, y, z, W, A, X, d int32
	var B, C float64
	var D, Y, E, Z, F, aa int64
	_ = U
	G = l2
	o = 0
	H = m.G0
	e = H - 32
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p < q {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = Fn19861(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		d = o
		goto a
	}
	r = q<<1 + 8
	j = Fn19865(m, J, base.I64_extend_i32_u(r*24))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if j == 0 {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = j
	f = O
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 1
	h = s + f*24
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(h))) = l1
	if f <= 0 {
		goto f
	}
	k = l0 - -64
	g = h
	c = f
g:
	B = *(*float64)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = 1
	i = int32(uint32(c-u) >> (uint(u) % 32))
	b = t + i*24
	C = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(B, C) == 0 {
		goto h
	}
i:
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	v = c * 24
	l = t + v
	Y = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = R + v
	*(*int64)(unsafe.Add(a, uint32(n))) = D
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	if 8 < uint32(c) {
		goto c
	}
	w = i + 1
	if 4 <= uint32(c) {
		goto j
	}
	y = 2
	z = k + w<<(uint(y)%32)
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	A = k + c<<(uint(y)%32) + 4
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(A))) = W
c:
	if i != 0 {
		g = b
		c = i
		goto g
	}
	d = b
a:
	m.G0 = e + 32
	return d
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = I
	f = p
	goto e
b:
	return 0
f:
	d = h
	goto a
h:
	if base.F64_gt(B, C) != 0 {
		d = g
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if uint32(Q) <= uint32(P) {
		d = g
		goto a
	}
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = k + w<<2
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = Fn21231(m, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto c
}
func Fn21981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, P, c, n, Q, t, i, u, j, R, o, h, f, S, T, v int32
	var w, x, y, z, A, U, V, B, W, X, Y, Z, e, p, q, r int32
	var aa, C, ab, D, ac, ad, ae, E, af, F, G, ag, H, ah, ai, aj int32
	var g, k, I, s, ak, J, al, am, an, l, K, L, ao, ap, N, O int32
	var aq, ar, as, b int32
	d = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	n = l4 & 3
	if n == d {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(Q+l2<<2+192)))
	if t == 0 {
		goto e
	}
	i = t
	u = d
	j = n
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R != 25519080 {
		g = u
		k = j
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = 0
	if h == l3 {
		goto k
	}
	if h == 0 {
		e = f
		goto b
	}
	if l3 == 0 {
		e = f
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+20)))
	if S != T {
		e = f
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	w = 1
	x = v & w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+22)))
	if x != y&w {
		e = f
		goto b
	}
	if (v^y)&6 != 0 {
		e = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x == 0 {
		goto l
	}
	V = Fn27948(m, A, z)
	a = m.M
	if V != 0 {
		e = f
		goto b
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if B != W {
		e = f
		goto b
	}
	if B != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Z = Fn21886(m, X, Y)
	a = m.M
	e = base.B2i32(Z != 0)
b:
	p = e
f:
	if p == 0 {
		goto o
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	r = j & (q ^ -1)
	if r&255 == 0 {
		b = d
		goto a
	}
	if q&3 == 0 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+30)))
	if aa&1 != 0 {
		goto g
	}
	C = j | q
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(C)
	if l0 == 0 {
		b = d
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ab&8 == 0 {
		b = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if D != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, _consts[109]))
	if ae <= 0 {
		b = d
		goto a
	}
q:
	E = C & 255
	if uint32(E) <= 7 {
		goto r
	}
	F = 9137611
s:
	G = r & 255
	if uint32(G) <= 7 {
		goto t
	}
	H = 9137611
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn21458(m, l0, 8430735, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	b = d
a:
	m.G0 = c + 32
	return b
h:
	b = 0
	goto a
i:
	if l3 == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if ao == l3 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	N = base.B2i32(l3 == ap)
x:
	O = Fn21982(m, c+28, l0, l3, L&255, l5, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if O != 0 {
		b = O
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn21303(m, l0, l1, l2, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	goto h
e:
	if n == 0 {
		goto h
	}
	L = n
	goto i
y:
	if g == 0 {
		L = k
		goto i
	}
	s = Fn21982(m, c+28, l0, l3, k&255, l5, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if s != 0 {
		b = s
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = J
z:
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if K != 0 {
		l = K
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	b = s
	goto a
d:
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if I != 0 {
		i = I
		u = g
		j = k
		goto j
	}
	goto y
k:
	p = 1
	goto f
l:
	U = Fn21886(m, A, z)
	a = m.M
	if U != 0 {
		goto m
	}
	e = f
	goto b
n:
	p = 1
	goto f
o:
	g = i
	k = j
	goto d
g:
	g = i
	k = r
	goto d
p:
	ac = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ac <= 0 {
		b = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[109]))
	if 0 < ad {
		goto q
	}
	b = d
	goto a
r:
	af = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[110])))
	F = af
	goto s
t:
	ag = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[110])))
	H = ag
	goto u
c:
	return 0
v:
	b = 2
	goto a
w:
	N = 1
	goto x
}
func Fn22030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, H, p, I, e, J, q, K, L, N, O, f, d, g, r, h int32
	var s, P, i, j, k, t, u, v, l, w, n, x, Q, y, R, S int32
	var T, U, V, z, W, A, X, Y, B, C, D, o, Z, E, F, G int32
	var aa, c int32
	b = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+100)) = p
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(b)
	if p == b {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = Fn27955(m, f)
	a = m.M
	if l2 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if r == 0 {
		goto b
	}
	h = l2
	s = r
h:
	P = Fn27955(m, h)
	a = m.M
	if P == g {
		goto i
	}
j:
	x = s - 1
	if x != 0 {
		h = h + 10
		s = x
		goto h
	}
b:
	if l1 == 0 {
		c = b
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if Q&8 == 0 {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if y != 0 {
		goto k
	}
	if l0 == 0 {
		c = b
		goto a
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if T <= 0 {
		c = b
		goto a
	}
	Fn21452(m, l1, l0, 8996157, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	c = b
a:
	m.G0 = e + 16
	return c
g:
	if l1 == 0 {
		c = b
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if J&8 == 0 {
		c = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if q != 0 {
		goto m
	}
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N <= 0 {
		c = b
		goto a
	}
	Fn21452(m, l1, l0, 8994183, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	c = b
	goto a
m:
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if K <= 0 {
		c = b
		goto a
	}
	goto n
c:
	return 0
o:
	if l1 == 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if V&8 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if z == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if 0 < W {
		goto e
	}
d:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = A
	o = f
p:
	Z = Fn27955(m, o)
	a = m.M
	E = o
	F = Z
q:
	G = Fn22069(m, l1, d, E, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(base.B2i32(G == 0))
	c = G
	goto a
i:
	i = 0
	if g == i {
		n = i
		goto f
	}
	j = f
	k = h
	t = g
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u == v {
		goto s
	}
	n = u - v
f:
	if n == 0 {
		goto o
	}
	goto j
s:
	l = 1
	w = t - l
	if w != 0 {
		j = j + l
		k = k + l
		t = w
		goto r
	}
	n = i
	goto f
k:
	if l0 == 0 {
		c = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 < R {
		goto l
	}
	c = b
	goto a
e:
	X = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	Fn21450(m, l1, 9264559, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if C != 0 {
		o = C
		goto p
	}
	D = 0
	E = D
	F = D
	goto q
}
func Fn22722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, H, I, h, J, K, L, N, b, i, O, P, Q, R, o, S int32
	var T, U, p, q, c, r, s, V, e, t, u, v, f, w, x, j int32
	var W, X, Y, Z, k, y, z, d, A, B, C, aa, g, D, l, E int32
	var F, G, ab int32
	n = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < n {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1000000001 <= uint32(l2) {
		goto d
	}
e:
	b = (l2 + 7) & -8
	i = b + 19
	if 1000000001 <= uint32(i) {
		goto f
	}
g:
	if 2 <= uint32(l1) {
		goto h
	}
i:
	p = h + l1<<2 + 52
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		e = n
		goto b
	}
	c = q
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(r) < uint32(b) {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = c
	D = r
	l = V
l:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D - b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l + b
	E = g + 12
	F = E & 7
	if F != 0 {
		goto m
	}
	G = 0
n:
	ab = m.G0
	m.G0 = ab + 32
	return E + G + l
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(J)+20)) = 30064771126
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto e
	}
a:
	return 0
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(O)+20)) = 4294967350
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 14
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.T0[T].(func(*base.Module, int32))(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
b:
	if e != 0 {
		goto o
	}
	t = 23814620
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1<<2+t)))
	v = 999999981 - b
	if uint32(u) < uint32(v) {
		goto q
	}
	f = v
r:
	w = f + i
	x = Fn27977(m, w)
	a = m.M
	if x == 0 {
		goto s
	}
	d = x
	A = f
	B = w
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	C = A + b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(h)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = aa + B
	if e == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
v:
	g = d
	D = C
	l = 0
	goto l
k:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		c = s
		goto j
	}
	e = c
	goto b
o:
	t = 23814628
	goto p
q:
	f = u
	goto r
s:
	j = f
w:
	if uint32(j) <= 99 {
		goto x
	}
y:
	k = int32(uint32(j) >> 1)
	y = k + i
	z = Fn27977(m, y)
	a = m.M
	if z == 0 {
		j = k
		goto w
	}
	d = z
	A = k
	B = y
	goto t
x:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(W)+20)) = 8589934646
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.T0[Y].(func(*base.Module, int32))(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	goto v
m:
	G = 8 - F
	goto n
}
func Fn22774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, u, v, b, w, j, x, y, z, A, k, B, C, D, e, f int32
	var l, n, E, F, G, H, c, g, I, J, K, L, o, p, N, O int32
	var q, P, Q, h, r, R, S, s, T, U, t, V, W int32
	var d int64
	i = 0
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < i {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if w != 0 {
		goto e
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 0 < P {
		goto g
	}
h:
	W = m.G0
	m.G0 = W + 32
	return 1
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if j != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < D {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -16
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	q = O
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q - 1
	goto f
i:
	q = j
	goto n
a:
	return 0
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 24
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
l:
	e = b + 48
	f = l0 + 332
	l = i
o:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if E != 0 {
		goto p
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b+68+H<<2)))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e-16))) = g
	I = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if I == g {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if J == 0 {
		goto c
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(n)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b+132+K<<2)))
	base.MemoryFill(m, L, int32(0), int32(256))
c:
	o = 4
	p = l + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if p < N {
		e = e + o
		f = f + o
		l = p
		goto o
	}
	goto m
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if G != 0 {
		goto c
	}
	goto q
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	h = l1
	r = 0
r:
	R = Fn22777(m, l0, b+196)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto s
	}
t:
	t = r + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if t < V {
		h = h + 4
		r = t
		goto r
	}
	goto h
s:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	U = int32(int64(T) | int64(int32(1)<<(uint(Q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(U)
	goto t
}
func Fn23126(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, i, n, o, c, p, q, r, d, s, t, u, e, v int32
	var w, x, f, y, z, A, g, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, h, R, S, j, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, G, I, K, N, P, R, T, V, X, Z, ab, ad, af, ah, aj
	_, _, _, _, _, _, _, _ = al, an, ap, ar, at, av, ax, az
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23892388
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111])))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	if g != 0 {
		goto n
	}
b:
	E = Fn26647(m, l0+4480)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26647(m, l0+4408)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26647(m, l0+4344)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26647(m, l0+4280)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26647(m, l0+4216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26647(m, l0+4152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 4088
o:
	R = Fn26647(m, l0+h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = h + -64
	if j != 1016 {
		h = j
		goto o
	}
	T = Fn26647(m, l0+1016)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26647(m, l0+952)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26647(m, l0+888)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26647(m, l0+824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26647(m, l0+760)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26647(m, l0+696)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26647(m, l0+632)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26647(m, l0+568)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26647(m, l0+504)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26647(m, l0+440)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn26647(m, l0+376)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn26647(m, l0+312)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26647(m, l0+248)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn26647(m, l0+184)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn26647(m, l0+120)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26647(m, l0+56)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn25523(m, l0+4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = m.G0
	m.G0 = aB + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto p
	}
q:
	Fn24872(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
p:
	Fn26371(m, i)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto q
	}
a:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
n:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[C].(func(*base.Module, int32))(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23566(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var x, y, z, A, e, j, f, B, C, D, g, E, F, c, h, k int32
	var l, i, n, o, G, H, I int32
	var d, p int64
	var b, q, r, s, J, t, u, v, K, w float64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 1 {
		goto e
	}
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(e)
	if base.I64_reinterpret_f64(l1) < d {
		goto g
	}
	b = l1
	f = 0
h:
	if base.F64_ne(b, b) != 0 {
		goto i
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto j
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto k
	}
l:
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn25407(m, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(A)
		goto f
	}
a:
	return
g:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	b = base.F64_neg(l1)
	f = j
	goto h
i:
	B = f | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(B)
	return
j:
	C = f | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(C)
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = b
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(D)
	g = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>52)) & 2047
	if 1075 < uint32(g) {
		goto b
	}
	if base.F64_ne(b, base.F64_trunc(b)) != 0 {
		goto b
	}
	Fn23541(m, l0, base.I64_trunc_sat_f64_s(b))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	Fn23539(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
b:
	if 2046 <= uint32(g-1) {
		goto m
	}
	c = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(1075-g), float64(3.321928094887362)))
	if c < 0 {
		goto n
	}
	if uint32(c) < 22 {
		goto o
	}
	q = b
	h = c
p:
	k = h - 22
	r = base.F64_mul(q, float64(1e+22))
	if 43 < uint32(h) {
		q = r
		h = k
		goto p
	}
	s = r
	l = k
q:
	J = *(*float64)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[113])))
	w = base.F64_mul(s, J)
r:
	p = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_add(w, float64(0.5))))
	if p != 0 {
		goto s
	}
t:
	goto c
m:
	Fn23567(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	K = *(*float64)(unsafe.Add(a, uint32(23908400-o<<3)))
	w = base.F64_div(v, K)
	goto r
u:
	t = b
	i = c
v:
	n = i + 22
	u = base.F64_div(t, float64(1e+22))
	if uint32(i) < 4294967253 {
		t = u
		i = n
		goto v
	}
	v = u
	o = n
	goto d
n:
	if uint32(c) <= 4294967274 {
		goto u
	}
	v = b
	o = c
	goto d
o:
	s = b
	l = c
	goto q
s:
	Fn23541(m, l0, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H - c
	goto t
}
func Fn23984(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, i, d, c, f, j, k, l, n, o, p, g, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = q, s, u, w, y, A, C, E, G, I, K, N, P, R, T, V
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = 23918724
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917076
	Fn23744(m, l0+4384)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = l0 + 68
	Fn23979(m, l0+3096)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = e
c:
	c = b + d
	f = c + 2972
	*(*int32)(unsafe.Add(a, uint32(f))) = 23917284
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+3012))))
	if j != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23916276
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+2984))))
	if n != 0 {
		goto f
	}
g:
	g = d - 52
	if g != -624 {
		d = g
		goto c
	}
	q = Fn23982(m, l0+1340)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = 23917392
	s = Fn26647(m, l0+1276)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26647(m, l0+1212)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 23917532
	w = Fn26647(m, l0+1144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn23981(m, l0+968)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26647(m, l0+904)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn23981(m, l0+728)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23917532
	E = Fn26647(m, l0+656)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 23917532
	G = Fn26647(m, l0+580)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 23917532
	I = Fn26647(m, l0+508)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 23917532
	K = Fn26647(m, l0+436)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 23917532
	N = Fn26647(m, l0+364)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 23917532
	P = Fn26647(m, l0+292)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 23917532
	R = Fn26647(m, l0+216)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23917532
	T = Fn26647(m, l0+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23917532
	V = Fn26647(m, l0+72)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if X != 0 {
		goto h
	}
b:
	return l0
a:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(c+3004)))
	Fn25407(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(c+2976)))
	Fn25407(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25407(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = j, n, q, t, x, B, E, H, L, Q, T, W, aa, ae
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if g&1 != 0 {
		goto d
	}
e:
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if d < c {
		goto f
	}
	e = d >> 5
g:
	j = Fn26644(m, l4, c, e, 23938620, 0, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l0|l1|l2 == 0 {
		goto b
	}
	if l3 != 0 {
		goto h
	}
	p = 43
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(p)
	q = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
i:
	if l0 <= 9 {
		goto j
	}
	v = base.I32_div_u_s(l0, int32(10))
	w = v + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(w)
	x = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
k:
	z = base.I32_rem_s(l0, int32(10))
	A = z + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	B = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(D)
	E = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l1 <= 9 {
		goto l
	}
	J = base.I32_div_u_s(l1, int32(10))
	K = J + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(K)
	L = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
m:
	O = base.I32_rem_s(l1, int32(10))
	P = O + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(P)
	Q = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	S = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(S)
	T = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l2 <= 9 {
		goto n
	}
	Y = base.I32_div_u_s(l2, int32(10))
	Z = Y + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Z)
	aa = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = base.I32_rem_s(l2, int32(10))
	ad = ac + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ad)
	ae = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return l4
d:
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(h)
	goto e
f:
	e = i
	goto g
a:
	return 0
h:
	l = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(l)
	n = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	s = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(s)
	t = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto k
l:
	G = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(G)
	H = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto m
n:
	V = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(V)
	W = Fn26628(m, l4, b+14, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, b, aF, K, q, L, aG, r, e, s, N, f, aH, O, P, Q int32
	var R, aI, t, u, S, v, T, aJ, w, g, x, U, h, aK, V, W int32
	var X, Y, aL, y, z, aM, Z, i, j, A, k, aN, B, aO, l, aa int32
	var ab, C, ac, ad, ae, af, ag, ah, ai, D, aP, aj, n, ak, aQ, E int32
	var F, aR, o, G, al, am, an, ao, ap, aq, H, I, aS, ar, as, aT int32
	var aU, at, aV, au, av, aW, aw, p, J, aX, aY, c, aZ, a0, ax, d int32
	var a1, a2, ay, az, a3, aA, aB, a4, aC, aD, a5, a6, a7, a8, a9, ba int32
	_, _, _ = aX, a6, a8
	aE = m.G0
	b = aE - 160
	m.G0 = b
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(aF) < 32 {
		goto a
	}
	K = 0
	q = 4
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if L&1 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = base.I32_extend16_s(L)
	if r < 0 {
		goto h
	}
	e = r >> 5
i:
	if K < e {
		goto j
	}
	s = e
k:
	N = e - s
	if q < N {
		goto l
	}
	f = N
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = 23940036
	if q != f {
		goto n
	}
	P = 1
	if f == 0 {
		t = P
		goto c
	}
	if r&2 != 0 {
		goto o
	}
	Q = aH
p:
	R = s<<1 + Q
	if R == O {
		t = P
		goto c
	}
	aI = Fn26903(m, R, O, f)
	a = m.M
	t = base.B2i32(aI == 0)
c:
	u = t
d:
	if u != 0 {
		goto q
	}
	S = 0
	v = 8
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if T&1 != 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = base.I32_extend16_s(T)
	if w < 0 {
		goto s
	}
	g = w >> 5
t:
	if S < g {
		goto u
	}
	x = g
v:
	U = g - x
	if v < U {
		goto w
	}
	h = U
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = 23940048
	if v != h {
		goto y
	}
	W = 1
	if h == 0 {
		y = W
		goto e
	}
	if w&2 != 0 {
		goto z
	}
	X = aK
A:
	Y = x<<1 + X
	if Y == V {
		y = W
		goto e
	}
	aL = Fn26903(m, Y, V, h)
	a = m.M
	y = base.B2i32(aL == 0)
e:
	z = y
f:
	if z == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23940048
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23940036
a:
	Fn26629(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
C:
	m.G0 = b + 160
	return l1
g:
	u = 0
	goto d
h:
	e = aG
	goto i
j:
	s = K
	goto k
l:
	f = q
	goto m
n:
	u = 0
	goto d
o:
	Q = l0 + 6
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23940036
	goto a
r:
	z = 0
	goto f
s:
	g = aJ
	goto t
u:
	x = S
	goto v
w:
	h = v
	goto x
y:
	z = 0
	goto f
z:
	X = l0 + 6
	goto A
B:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if Z < 0 {
		goto D
	}
	i = Z >> 5
E:
	j = i & (i >> 31)
	A = i - j
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k&1 != 0 {
		ai = -1
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto G
	}
	B = aN
H:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < 0 {
		goto I
	}
	l = k >> 5
J:
	if j < l {
		goto K
	}
	aa = l
L:
	ab = 0
	if ab <= j {
		goto M
	}
	C = ab
N:
	ac = l - C
	if A < ac {
		goto O
	}
	ad = ac
P:
	ae = 0
	if ae <= A {
		goto Q
	}
	af = ae
R:
	ag = Fn26890(m, B+C<<1, af, 23940064, 7)
	a = m.M
	if ag != 0 {
		goto S
	}
	ah = -1
T:
	ai = ah
F:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23940048
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23940036
	if 0 < ai {
		goto a
	}
	D = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aj < D {
		goto U
	}
	n = aj >> 5
V:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if ak&1 != 0 {
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = base.I32_extend16_s(ak)
	if E&2 != 0 {
		goto X
	}
	F = aQ
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E < 0 {
		goto Z
	}
	o = E >> 5
aa:
	if D < o {
		goto ab
	}
	G = o
ac:
	al = o - G
	if n < al {
		goto ad
	}
	am = al
ae:
	an = 0
	if an <= n {
		goto af
	}
	ao = an
ag:
	ap = Fn26895(m, F+G<<1, 47, ao)
	a = m.M
	if ap != 0 {
		goto ah
	}
	aq = -1
ai:
	H = aq
aj:
	if H <= 0 {
		goto a
	}
	I = H + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ar < 0 {
		goto ak
	}
	as = ar >> 5
al:
	if as <= I {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aT&1 != 0 {
		goto am
	}
an:
	at = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if au < at {
		goto ao
	}
	av = au >> 5
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aw < 0 {
		goto aq
	}
	p = aw >> 5
ar:
	if I < p {
		goto as
	}
	J = p
at:
	aX = Fn26684(m, l1, at, av, l0, J, p-J)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	c = b + 96
	aZ = 95
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aZ)
	a0 = 34
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	ax = 32
	d = b + ax
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ax)
	a1 = 34
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ay < 0 {
		goto au
	}
	az = ay >> 5
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aA < 0 {
		goto aw
	}
	aB = aA >> 5
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aC < 0 {
		goto ay
	}
	aD = aC >> 5
az:
	Fn26678(m, l1, az, c, aB, d, aD)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = Fn26647(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = Fn26647(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto C
D:
	i = aM
	goto E
G:
	B = l0 + 6
	goto H
I:
	l = aO
	goto J
K:
	aa = j
	goto L
M:
	C = aa
	goto N
O:
	ad = A
	goto P
Q:
	af = ad
	goto R
S:
	ah = (ag - B) >> 1
	goto T
U:
	n = aP
	goto V
W:
	H = -1
	goto aj
X:
	F = l0 + 6
	goto Y
Z:
	o = aR
	goto aa
ab:
	G = D
	goto ac
ad:
	am = n
	goto ae
af:
	ao = am
	goto ag
ah:
	aq = (ap - F) >> 1
	goto ai
ak:
	as = aS
	goto al
am:
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(aU)
	goto an
ao:
	av = aV
	goto ap
aq:
	p = aW
	goto ar
as:
	J = I
	goto at
b:
	return 0
au:
	az = a2
	goto av
aw:
	aB = a3
	goto ax
ay:
	aD = a4
	goto az
}
func Fn25113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, f, g, h, t, u, v, w, x, y, d, i, z, A, j int32
	var k, B, C, l, n, D, o, p, E, F, G, H, I, c, J, e int32
	var K, L, N, O, P, Q, R, S, q, T, U, r, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	_, _, _, _, _ = w, H, Q, ac, ae
	s = m.G0
	b = s - 208
	m.G0 = b
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(f)
	g = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if u&1 != 0 {
		goto c
	}
	d = h
d:
	if d != 0 {
		goto e
	}
	i = 0
f:
	Fn26968(m, l1, i, l2, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h|t != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto h
	}
	n = 0
i:
	Fn26968(m, l1, n, l2, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto k
	}
	p = 0
l:
	Fn26968(m, l1, p, l2, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if F&2 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23943488
	c = b + 16
	J = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e == 0 {
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e+6))))
	if L != 0 {
		goto p
	}
	O = 104
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
b:
	Fn26967(m, l1, c, l2, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26647(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	r = m.T0[U].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, r, b+144, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn26967(m, l1, Y, l2, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn26966(m, l1, 59, 1, l2, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26647(m, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn26647(m, b+144)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.G0 = b + 208
	return l1
c:
	v = 94
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(v)
	w = Fn26628(m, l1, b+16, 0, 1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = y
		goto d
	}
a:
	return 0
e:
	i = d + 4
	goto f
g:
	Fn26966(m, l1, 123, 1, l2, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto q
	}
	k = 0
r:
	Fn26968(m, l1, k, l2, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn26966(m, l1, 125, 1, l2, b+80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto j
q:
	k = j + 4
	goto r
h:
	n = l + 4
	goto i
k:
	p = o + 4
	goto l
m:
	G = 36
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(G)
	H = Fn26628(m, l1, b+16, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto n
o:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(K)
	goto b
p:
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
}
func Fn25232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, j, z, A, B, C, c, D, E, k, F, f, g, G, d int32
	var H, I, J, K, L, N, O, l, P, Q, n, R, o, p, S, T int32
	var q, r, h, U, V, W, X, s, t, Y, u, v, i, e, w, Z int32
	var aa int32
	var x int64
	_ = Z
	y = m.G0
	b = y - 112
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j < z {
		goto d
	}
e:
	m.G0 = b + 112
	return
d:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24307284
	c = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	k = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if uint32(k) < 65536 {
		goto g
	}
	f = 2
h:
	g = f + c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	d = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, 17311, b+84, b+16, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = J
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w
	Z = Fn26647(m, b+20)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		goto e
	}
a:
	return
g:
	f = 1
	goto h
b:
	if d < 0 {
		goto j
	}
	if uint32(d) <= 31 {
		goto k
	}
	l = b + 20
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&1 != 0 {
		goto l
	}
m:
	n = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+24)))
	if o < n {
		goto n
	}
	p = o >> 5
o:
	Fn26683(m, b+20, n, p, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = int32(*(*int16)(unsafe.Add(a, uint32(b)+24)))
	if q < 0 {
		goto p
	}
	r = q >> 5
q:
	h = r
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	m.T0[W].(func(*base.Module, int32, int32, int32, int32))(m, l1, U, g, b+20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if h == f {
		i = s
		e = g
		goto c
	}
	t = h - f
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = t + Y
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
	v = s + t
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	i = v
	e = h + c
c:
	if e < i {
		c = e
		goto f
	}
	w = e
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = K
	e = g
	goto c
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	Fn26639(m, b+20, 0, b+12, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	h = d
	goto r
l:
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(Q)
	goto m
n:
	p = R
	goto o
p:
	r = T
	goto q
}
func Fn25572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, d, g, h, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N int32
	var O, P, Q, R int64
	e = m.G0
	b = e - 192
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 8745445
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn25573(m, l0, l1, b+32, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i != 0 {
		goto b
	}
	if l1 == 0 {
		goto f
	}
	c = l1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	l = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn26432(m, b+128, b+24, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn25392(m, l0, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if p != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < s {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8876265
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	Fn25573(m, b+128, l1, b+16, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn25392(m, l0, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if w != 0 {
		goto j
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Fn25569(m, b+128, l1, b+108)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	R = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn26432(m, b+52, b+8, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn25392(m, l0, b+52)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn25407(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25407(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto b
a:
	return
f:
	j = Fn25518(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25407(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25407(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25610(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, h, G, f, v, H, i, j, b, I, J, K, k, w, l int32
	var L, n, e, N, o, p, x, y, z, A, B, q, r, c, C, D int32
	var O, s, t, E, F, d int32
	_ = O
	g = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	h = base.I32_extend16_s(u)
	if u&17 != 0 {
		f = g
		goto b
	}
	if h&2 != 0 {
		f = l0 + 6
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = G
b:
	v = -2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 0 {
		goto f
	}
	i = h >> 5
g:
	if i <= 0 {
		l = g
		goto c
	}
	j = f
h:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(b) <= 255 {
		goto i
	}
	if uint32(b) < 8206 {
		goto d
	}
	if uint32(b) <= 12336 {
		goto j
	}
	if 264 < uint32((b+706)&65535) {
		goto d
	}
	k = base.B2i32(uint32((b+443)&65535) < 65275)
e:
	if k != 0 {
		l = g
		goto c
	}
d:
	w = j + 2
	if uint32(w) < uint32(f+i<<1) {
		j = w
		goto h
	}
	l = 1
c:
	if l == 0 {
		d = v
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < 0 {
		goto k
	}
	e = n >> 5
l:
	if e <= 0 {
		d = v
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto m
	}
	o = N
n:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if p == 48 {
		goto o
	}
	if 8 < uint32((p-49)&65535) {
		d = -1
		goto a
	}
	z = p - 48
	if e == 1 {
		d = z
		goto a
	}
	A = z
	B = 0
p:
	q = e - 1
	r = o + 2
	c = A
	C = B
q:
	if q == 0 {
		goto r
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 9 < uint32((D-48)&65535) {
		goto s
	}
	O = base.B2i32(214748363 < c)
	if 214748363 < c {
		goto t
	}
	s = c*10 + D - 48
u:
	if 214748363 < c {
		goto v
	}
	t = C
w:
	E = q - 1
	if E != 0 {
		q = E
		r = r + 2
		c = s
		C = t
		goto q
	}
	if t&255 != 0 {
		goto x
	}
	F = s
y:
	d = F
a:
	return d
f:
	i = H
	goto g
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))))
	k = I & 1
	goto e
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[116]))))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[117])))
	k = int32(uint32(K)>>(uint(b)%32)) & 1
	goto e
k:
	e = L
	goto l
m:
	o = l0 + 6
	goto n
o:
	x = 1
	y = 0
	if e != x {
		A = y
		B = x
		goto p
	}
	d = y
	goto a
r:
	return -1
s:
	return -1
t:
	s = c
	goto u
v:
	t = 1
	goto w
x:
	F = -2
	goto y
}
func Fn25783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, d, l, x, n, y, o, z, j, A, B, C, p, D, E, e int32
	var b, F, G, H, f, g, I, J, K, L, N, O, q, P, h, Q int32
	var R, S, r, s, T, t, U, V, k, u, W, c, i int32
	var X, Y, v int64
	_ = D
	w = m.G0
	d = w - 16
	m.G0 = d
	if l0 != l1 {
		goto e
	}
f:
	m.G0 = d + 16
	return
e:
	if l0 != l1 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if j != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	p = 112
	D = Fn26925(m, l0+p, l1+p, d+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	b = l0 + 264
	if e == b {
		goto b
	}
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = b
	f = l1 + 264
	g = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	if g == 0 {
		goto c
	}
	if f == g {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+32))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = K
c:
	X = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if O == 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if q != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	if h != 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	Fn25407(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if s == r {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if t == 0 {
		goto d
	}
	U = Fn25405(m, t<<2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = U
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = u
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+288)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+288)) = uint8(W)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*uint16)(unsafe.Add(a, uint32(c)+536)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = v
	Fn21791(m, i+4)
	a = m.M
	goto f
g:
	l = 4
	Fn25530(m, l0+l, l1+l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 40
	Fn25530(m, l0+n, l1+n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 76
	Fn25530(m, l0+o, l1+o)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
a:
	return
i:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = b
	goto l
m:
	Fn25824(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = h
	goto p
}
func Fn26338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, c, n, L, d, x, y, o, z, p, N, e, A, B, q int32
	var C, r, f, g, s, D, h, O, i, E, F, j, G, H, t, I int32
	var J, u, P, v, k, w, Q, R, K, S int32
	l = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = P
b:
	return v
a:
	w = n + k<<3
	if k+1 < c {
		goto d
	}
	K = -1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	S = *(*int32)(unsafe.Add(a, uint32(w)+4))
	return b + S
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto f
	}
	n = b + 4
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = 0
g:
	x = d + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b+L)))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+l1))))
	if o == 0 {
		goto h
	}
	if o == y {
		d = x
		goto g
	}
h:
	if o == y {
		k = l
		goto a
	}
	z = 1
	p = c - z
	N = *(*int32)(unsafe.Add(a, uint32(n+p<<3)))
	e = 0
i:
	A = e + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+(b+N)))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+l1))))
	if q == 0 {
		goto j
	}
	if q == B {
		e = A
		goto i
	}
j:
	if q != B {
		goto k
	}
	if 0 < c {
		k = p
		goto a
	}
	return 0
f:
	return 0
k:
	if c < 3 {
		v = l
		goto b
	}
	C = 1
	r = p
	f = x - z
	g = A - C
	s = C
l:
	if f < g {
		goto m
	}
	D = g
n:
	h = int32(uint32(r+s) >> 1)
	O = *(*int32)(unsafe.Add(a, uint32(n+h<<3)))
	i = D
o:
	E = i + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i+(b+O)))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+l1))))
	if j == 0 {
		goto p
	}
	if j == F&255 {
		i = E
		goto o
	}
p:
	G = E - 1
	H = F & 255
	if uint32(j) < uint32(H) {
		goto q
	}
	if H == j {
		goto r
	}
	t = r
	I = G
	J = g
	u = h + 1
s:
	if u < t {
		r = t
		f = I
		g = J
		s = u
		goto l
	}
	v = l
	goto b
m:
	D = f
	goto n
q:
	t = h
	I = f
	J = G
	u = s
	goto s
r:
	k = h
	goto a
d:
	Q = *(*int32)(unsafe.Add(a, uint32(w)+12))
	R = *(*int32)(unsafe.Add(a, uint32(w)+4))
	K = Q - R
	goto e
}
func Fn26530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, x, c, d, b, j, h, e, k, f, g, y, l, n, z, A int32
	var B, C, o, D, p, E, F, q, r, s, t, u, G, H, v, I int32
	var w, J, K, L, N int32
	_ = L
	i = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	if i < l1 {
		goto e
	}
	d = i
f:
	if 1114111 <= d {
		goto g
	}
	b = d
h:
	j = 0
	if j < l2 {
		goto i
	}
	h = j
j:
	if 1114111 <= h {
		goto k
	}
	e = h
l:
	if uint32(d) < uint32(e) {
		goto m
	}
	if b != e {
		goto c
	}
	L = Fn26533(m, l0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return l0
e:
	d = l1
	goto f
g:
	b = 1114111
	goto h
i:
	h = l2
	goto j
k:
	e = 1114111
	goto l
m:
	k = 1
	f = e + k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g&k == 0 {
		goto d
	}
	if g != 1 {
		goto n
	}
	n = -2
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z|A != 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if B&1 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = C + g<<2
	if b == n {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o-4))) = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 <= 1114110 {
		goto q
	}
	G = Fn26531(m, l0, p+1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(I+v<<2))) = 1114112
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if w == 0 {
		goto c
	}
	Fn25407(m, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	Fn26532(m, l0, c+4, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(y+g<<2-8)))
	if b < l {
		goto d
	}
	n = l
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(o-8))) = f
	if f != 1114112 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D - 1
	goto b
q:
	E = Fn26531(m, l0, p+2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q + r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = 2
	*(*int32)(unsafe.Add(a, uint32(s+q<<(uint(t)%32)))) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + r
	*(*int32)(unsafe.Add(a, uint32(s+u<<(uint(t)%32)))) = 1114112
	goto b
a:
	return 0
}
func Fn26843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, z, g, q, A, r, b, c, k, B, l, C, s, t, D, h int32
	var E, F, u, G, e, i, H, I, J, n, K, v, L, N, O, w int32
	var P, o, x, Q, y, d, j, R, f int32
	p = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if A == p {
		f = l1
		goto b
	}
	r = int32(uint32(l1) >> 28)
	if l1 < -1610612736 {
		goto c
	}
	if r == 2 {
		goto c
	}
	if l1&-536870912 == 1073741824 {
		goto c
	}
	f = -1
b:
	m.G0 = g + 16
	return f
c:
	b = l1
	c = q
	k = r
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B == 0 {
		f = b
		goto b
	}
	if b == -1 {
		f = b
		goto b
	}
	l = k & 14
	C = base.B2i32(k == 2)
	if k == 2 {
		goto d
	}
	switch l - 4 {
	case 0, 4:
		goto d
	default:
		f = b
		goto b
	}
g:
	f = j
	goto b
d:
	s = 47
	t = Fn27947(m, c, s)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if D == s {
		goto h
	}
	h = 0
i:
	if h != 0 {
		goto j
	}
	F = Fn27955(m, c)
	a = m.M
	u = F + c
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	if C|base.B2i32(l == 4) != 0 {
		goto l
	}
	e = -1
	if l != 8 {
		j = e
		goto e
	}
	i = Fn27940(m, c, g+12, 10)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto m
	}
	if i < 0 {
		d = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J != 0 {
		d = e
		goto a
	}
	n = b & 268435455
	switch int32(uint32(b)>>28) - 8 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		d = e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	j = d
e:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h != 0 {
		b = j
		c = R
		k = int32(uint32(j) >> 28)
		goto f
	}
	goto g
h:
	h = t
	goto i
j:
	if c != h {
		E = 0
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(E)
		u = h + 1
		goto k
	}
	f = -1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	G = Fn26836(m, l0, b, g+8, l3)
	a = m.M
	j = G
	goto e
m:
	return 0
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = O + n<<1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if uint32(P) <= uint32(i) {
		d = e
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w+i<<1)+2)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x <= o {
		goto p
	}
	y = o
q:
	d = y | 1610612736
	goto a
n:
	if n == 0 {
		d = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = K + n<<2
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L <= i {
		d = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(v+i<<2)+4))
	d = N
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = Q + (o - x)
	goto q
}
func Fn27008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, f, g, h, n, o, e, D, p, E, b, i, j, q, F, r int32
	var s, G, t, k, c, u, H, v, w, d, I, J, x, K, L, y int32
	var N, O, z, P, A, Q, R, S, l, B, T int32
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < -1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= f {
		goto g
	}
h:
	if l2 < 0 {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b < l2 {
		l = 1
		goto b
	}
	if uint32(b) <= uint32(l2) {
		goto c
	}
	i = (b - l2) & 3
	if i != 0 {
		goto j
	}
	k = b
k:
	if 4294967292 < uint32(l2-b) {
		goto c
	}
	c = k<<2 - 8
	u = k
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = H + c
	w = 8
	d = 4
	I = *(*int32)(unsafe.Add(a, uint32(v+d)))
	*(*int32)(unsafe.Add(a, uint32(v+w))) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = J + c
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x+d))) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = L + c
	N = *(*int32)(unsafe.Add(a, uint32(y-d)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = O + c
	P = *(*int32)(unsafe.Add(a, uint32(z-w)))
	*(*int32)(unsafe.Add(a, uint32(z-d))) = P
	A = u - d
	if uint32(l2) < uint32(A) {
		c = c - 16
		u = A
		goto l
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(Q+l2<<2))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if S <= 0 {
		goto d
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto d
	}
	m.T0[B].(func(*base.Module, int32))(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
d:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	goto a
g:
	if 1073741823 < g {
		goto m
	}
	h = 1
	n = g << (uint(h) % 32)
	o = f + h
	if o < n {
		goto n
	}
	e = o
o:
	if 536870911 < uint32(e) {
		l = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = Fn25406(m, D, e<<2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if p == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
n:
	e = n
	goto o
e:
	return
p:
	l = 7
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
j:
	j = b << 2
	q = i
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = F + j
	s = 4
	G = *(*int32)(unsafe.Add(a, uint32(r-s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	t = q - 1
	if t != 0 {
		j = j - s
		q = t
		goto q
	}
	k = b - i
	goto k
}
func Fn27718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b int32
	a = Fn27955(m, l2)
	b = m.Wasi_snapshot_preview1.Path_filestat_get(m, l0, l1, l2, a, l3)
	return b & 65535
}
func Fn27773(m *base.Module, l0 int32) {
	a := m.M
	var t, W, X, c, u, A, b, B, C, g, Y, n, D, Z, aa, E int32
	var ab, ac, ad, v, F, o, G, d, p, w, x, H, ae, I, q, y int32
	var h, J, K, i, z, r, L, j, N, O, e, k, af, s, P, ag int32
	var ah, Q, ai, aj, ak, R, S, l, T, al, U, f, V int32
	_, _ = ac, aj
	t = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == t {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if al == 0 {
		goto g
	}
	U = l0 + 8
h:
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	if f == f {
		goto i
	}
	V = f
j:
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if f != f {
		goto h
	}
	return
f:
	X = m.G0
	c = X - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto k
	}
	A = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b = l0 + 32
	if u != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = 0
	if o == G {
		i = o
		z = base.B2i32(o != G)
		r = t
		goto c
	}
	d = o
	p = t
	w = -1
o:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		goto p
	}
	H = 1
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	if x != 0 {
		goto r
	}
	if p != 0 {
		goto s
	}
	I = d
t:
	q = I
	y = w - 1
u:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 0
	K = base.B2i32(h != J)
	if y == J {
		i = h
		z = K
		r = q
		goto c
	}
	if h != 0 {
		d = h
		p = q
		w = y
		goto o
	}
	i = h
	z = K
	r = q
c:
	if z != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
x:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != j {
		goto y
	}
	N = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if j != j {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O != 0 {
		goto A
	}
B:
	if r == 0 {
		goto C
	}
	S = r + 12
D:
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	if l != l {
		goto E
	}
	T = 0
F:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if l != l {
		goto D
	}
C:
	m.G0 = c + 16
	return
k:
	A = u
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == 1 {
		goto G
	}
	C = B
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = C
I:
	g = 2
	Y = m.G0
	n = Y - 16
	m.G0 = n
	D = -100
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa != g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	E = D + 2
	if E != 0 {
		D = E
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == ab {
		goto d
	}
a:
	m.G0 = n + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 0 {
		goto K
	}
	F = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if v != 0 {
		goto I
	}
	goto n
G:
	C = 2
	goto H
d:
	ac = Fn27966(m, b, g, 0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad == g {
		goto d
	}
	goto a
K:
	F = v
	goto L
p:
	H = x
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c + 12
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 1
	q = p
	y = w
	goto u
s:
	I = p
	goto t
v:
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto w
M:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto N
y:
	N = j
	goto z
A:
	e = O
O:
	k = c + 12
	af = m.G0
	s = af - 16
	m.G0 = s
	P = -100
P:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if ag != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	Q = P + 2
	if Q != 0 {
		P = Q
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == ai {
		goto e
	}
b:
	m.G0 = s + 16
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != 0 {
		e = R
		goto O
	}
	goto B
e:
	aj = Fn27966(m, k, e, 0)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak == e {
		goto e
	}
	goto b
E:
	T = l
	goto F
g:
	return
i:
	V = f + 1
	goto j
}
func Fn27845(m *base.Module, l0 float64) float64 {
	var f, d, i, j, k, a, l, n, g, o, h, b, p float64
	var c, q int64
	var e int32
	f = float64(0)
	c = base.I64_reinterpret_f64(l0)
	if c <= 4601133429810003967 {
		goto d
	}
	if uint64(c) <= 9218868437227405311 {
		goto a
	}
	return l0
b:
	return p
c:
	g = base.F64_div(a, base.F64_add(a, float64(2)))
	o = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	h = base.F64_mul(g, g)
	b = base.F64_mul(h, h)
	p = base.F64_add(base.F64_mul(l, float64(0.6931471803691238)), base.F64_add(a, base.F64_sub(base.F64_add(base.F64_mul(g, base.F64_add(o, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(h, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), n), o)))
	goto b
a:
	d = base.F64_add(l0, float64(1))
	q = base.I64_reinterpret_f64(d)
	e = base.I32_wrap_i64(int64(uint64(q)>>32)) + 614242
	if uint32(e) <= 1129316351 {
		goto e
	}
	j = f
f:
	k = base.F64_convert_i32_s(int32(uint32(e)>>20) - 1023)
	a = base.F64_add(base.F64_reinterpret_i64(q&4294967295|base.I64_extend_i32_u(e&1048575+1072079006)<<32), float64(-1))
	l = k
	n = base.F64_add(base.F64_mul(k, float64(1.9082149292705877e-10)), j)
	goto c
d:
	if 13830554455654793216 <= uint64(c) {
		goto g
	}
	if uint32(base.I32_wrap_i64(int64(uint64(c)>>31))) < 2034237440 {
		goto h
	}
	if 13822319959671308288 <= uint64(c) {
		goto a
	}
	a = l0
	l = f
	n = f
	goto c
g:
	if base.F64_eq(l0, float64(-1)) != 0 {
		p = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
h:
	return l0
e:
	if 1074790399 < uint32(e) {
		goto i
	}
	i = base.F64_sub(l0, base.F64_add(d, float64(-1)))
j:
	j = base.F64_div(i, d)
	goto f
i:
	i = base.F64_add(base.F64_sub(l0, d), float64(1))
	goto j
}
func Fn27954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, I, J, K, u, j, L, N, k, O, P, v, Q, l, R, S int32
	var n, T, C, w, o, U, V, p, W, X, Y, c, b, d, e, aj int32
	var x, y, D, E, Z, F, aa, ab, G, q, r, s, f, g, h, z int32
	var A, ac, ad, H, ae, af, ag, t, B, ak, ah, ai, al int32
	if l2 == 0 {
		goto f
	}
	i = l2 - 1
	if (l0^l1)&3 != 0 {
		goto g
	}
	I = 0
	if l1&3 == I {
		goto e
	}
	if i == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	if J == 0 {
		goto h
	}
	K = 1
	u = l0 + K
	j = l2 - 2
	L = 0
	N = base.B2i32(j != L)
	k = l1 + K
	if k&3 == L {
		c = u
		b = k
		d = j
		e = N
		goto a
	}
	if j == 0 {
		c = u
		b = k
		d = j
		e = N
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(O)
	if O == 0 {
		f = u
		g = k
		h = j
		goto b
	}
	P = 2
	v = l0 + P
	Q = 3
	l = l2 - Q
	R = 0
	S = base.B2i32(l != R)
	n = l1 + P
	if n&Q == R {
		c = v
		b = n
		d = l
		e = S
		goto a
	}
	if l == 0 {
		c = v
		b = n
		d = l
		e = S
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(T)
	if T == 0 {
		f = v
		g = n
		h = l
		goto b
	}
	C = 3
	w = l0 + C
	o = l2 - 4
	U = 0
	V = base.B2i32(o != U)
	p = l1 + C
	if p&C == U {
		c = w
		b = p
		d = o
		e = V
		goto a
	}
	if o == 0 {
		c = w
		b = p
		d = o
		e = V
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(W)
	if W == 0 {
		f = w
		g = p
		h = o
		goto b
	}
	X = 4
	Y = l2 - 5
	c = l0 + X
	b = l1 + X
	d = Y
	e = base.B2i32(Y != 0)
a:
	if e == 0 {
		t = c
		B = b
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aj == 0 {
		q = c
		r = b
		s = d
		goto d
	}
	if uint32(d) < 4 {
		q = c
		r = b
		s = d
		goto d
	}
	x = c
	y = b
	D = d
i:
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = -2139062144
	if (16843008-E|E)&Z != Z {
		f = x
		g = y
		h = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	F = 4
	aa = x + F
	ab = y + F
	G = D - F
	if 3 < uint32(G) {
		x = aa
		y = ab
		D = G
		goto i
	}
	q = aa
	r = ab
	s = G
d:
	if s == 0 {
		t = q
		B = r
		goto c
	}
	f = q
	g = r
	h = s
b:
	z = f
	A = g
	ac = h
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ad)
	if ad == 0 {
		t = z
		B = A
		goto c
	}
	H = 1
	ae = z + H
	af = A + H
	ag = ac - H
	if ag != 0 {
		z = ae
		A = af
		ac = ag
		goto j
	}
	t = ae
	B = af
c:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ak)
	ah = t
	ai = B
k:
	al = Fn27955(m, ai)
	a = m.M
	return al + (ah - l0)
f:
	ah = l0
	ai = l1
	goto k
g:
	q = l0
	r = l1
	s = i
	goto d
e:
	c = l0
	b = l1
	d = i
	e = base.B2i32(i != I)
	goto a
h:
	f = l0
	g = l1
	h = i
	goto b
}
