//go:build !arm64 && !amd64

package p148

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p147"
	"math"
	"unsafe"
)

func Fn358(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn327(m, l0)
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
	Fn343(m, b, 0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn346(m, b)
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
	c = Fn330(m, l1)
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
	Fn346(m, b)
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
	Fn343(m, b, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn329(m, c)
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
	Fn343(m, b, 0)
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
	Fn346(m, b)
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
		af = 9750304
		goto k
	}
	e5 = base.I64_rem_s(e, int64(100))
	if e5 != 0 {
		af = 9750240
		goto k
	}
	e6 = base.I64_rem_s(e, int64(400))
	if e6 == 0 {
		goto aB
	}
	br = 9750304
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
	bx = 9750304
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
	br = 9750240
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
	bu = 9750240
	e7 = base.I64_rem_s(aY, int64(400))
	if e7 == 0 {
		goto aU
	}
	bv = 9750304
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
	aE = 9750304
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
	bA = 9750240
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
		ag = 9750304
		goto m
	}
	fu = base.I64_rem_s(g, int64(100))
	if fu != 0 {
		ag = 9750240
		goto m
	}
	fv = base.I64_rem_s(g, int64(400))
	if fv == 0 {
		goto bc
	}
	bE = 9750304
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
	bK = 9750304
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
	bE = 9750240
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
	bH = 9750240
	fw = base.I64_rem_s(bj, int64(400))
	if fw == 0 {
		goto bv
	}
	bI = 9750304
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
	aH = 9750304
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
	bN = 9750240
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
	Fn349(m, b, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	f = Fn9150(m, y)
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
	X = Fn13348(m, b, o)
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
	Fn9152(m, f)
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
	ai = Fn13348(m, b, t+2)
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
	Fn9152(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	I = G - H
	ad = Fn9500(m, ac, I)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = Fn9149(m, l0, ad, I, 1, 0)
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
	am = Fn9500(m, al, S)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = Fn9149(m, l0, am, S, 1, 0)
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
func Fn876(m *base.Module, l0 int32, l1 int32) {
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
	aA = Fn9553(m, w, b+12, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto h
	}
	H = 0
	Fn9530(m, 9, 1, H, H, w)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
j:
	Fn9529(m, 0, 2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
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
	aP = Fn908(m, aN, aO, C, b+R)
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
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = Fn9490(m, (aW-int32(uint32(aX^-1)>>30)&1)<<4 - -64)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(g))) = au
	E = g + 16
	Fn11602(m, E, f)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	e = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn9530(m, 3, 2, aJ+16, 0, k)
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
	Fn9538(m, 2, 8854528, 0)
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
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn9530(m, 9, 2, 0, 18, k)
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
func Fn1167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, b, C, D, E, f, i, F, G, H, d, e, j, k, l int32
	var n, o, p, q, I, J, K, r, L, s, t, u, N, O, P, Q int32
	var R, v, S, T, U, V, W, X, w, Y, Z, x, y, z, aa, ab int32
	var ac, ad, ae, af, A, g, ag, B, ah int32
	_, _ = P, Y
	h = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	D = Fn9565(m, C, 8720093, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if i == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	e = f - 12
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 0 {
		goto e
	}
f:
	l = 9909848
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = 25697584
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	x = 2
	y = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = int32(uint32(w)>>(uint(x)%32)) & y
	if n&y != 0 {
		goto i
	}
	z = 32
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, w&x|z, aa)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = Z
	g = ae
k:
	*(*int32)(unsafe.Add(a, _consts[3])) = A
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
b:
	m.G0 = b - -64
	return
a:
	return
d:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn11878(m, 0, 9036108, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k != 0 {
		l = k
		goto g
	}
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if q == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if d != L {
		goto n
	}
	P = 25697584
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = 1
	*(*int32)(unsafe.Add(a, _consts[3])) = int32(uint32(R)>>2) & v
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, r, n&v, S)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = Q
	g = W
	goto k
m:
	I = *(*int32)(unsafe.Add(a, uint32(p)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	Fn11878(m, 0, 9036108, c+-48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto o
	}
p:
	u = 9909848
q:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	Fn1206(m, 4, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		u = t
		goto q
	}
	goto p
i:
	z = 33
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	if ag == 0 {
		goto r
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	B = 0
	Fn8929(m, B, 2, 8464807, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2812(m *base.Module, l0 int32, l1 int32) {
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
	R = Fn2387(m)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ac {
		goto n
	}
	if e < 0 {
		goto o
	}
	g = Fn9490(m, e&2147483640+24)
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
	Fn9530(m, k, n, 0, o, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	t = 1
	Fn9529(m, t, t)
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
	P = Fn28022(m, j+x)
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
	v = Fn9547(m, i, u)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23950668
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 157
	Fn25635(m, B, d, c)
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
	Fn2377(m, 0, 8842355)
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
func Fn2813(m *base.Module, l0 int32, l1 int32) {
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
	R = Fn2387(m)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ac {
		goto n
	}
	if e < 0 {
		goto o
	}
	g = Fn9490(m, e&2147483640+24)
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
	Fn9530(m, k, n, 0, o, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	t = 1
	Fn9529(m, t, t)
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
	P = Fn28022(m, j+x)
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
	v = Fn9547(m, i, u)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23950668
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 157
	Fn25638(m, B, d, c)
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
	Fn2377(m, 0, 8842355)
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
func Fn2904(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, c, r, s, t, g, a, u, h, v, w, x, d, y, i, j int32
	var k, z, l, A, B, C, e, D, f, n, o, p int32
	q = m.G0
	c = q - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	s = Fn2852(m, l0, c+12)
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
	w = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[6]))))
	x = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+w<<1)+uint32(_consts[7]))))
	d = a&31 + x<<2
a:
	y = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[7]))))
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
	B = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[6]))))
	C = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+B<<1)+uint32(_consts[7]))))
	e = a&31 + C<<2
c:
	D = int32(*(*uint16)(unsafe.Add(b, uint32(e<<1)+uint32(_consts[7]))))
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
	u = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[7]))))
	d = a&31 + u<<2
	goto a
g:
	if uint32(a) < 56320 {
		goto o
	}
	h = 0
p:
	v = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+h)+uint32(_consts[7]))))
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
	z = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[7]))))
	e = a&31 + z<<2
	goto c
j:
	if uint32(a) < 56320 {
		goto q
	}
	l = 0
r:
	A = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+l)+uint32(_consts[7]))))
	e = a&31 + A<<2
	goto c
q:
	l = 640
	goto r
l:
	o = 3
	goto m
}
func Fn3199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[8])))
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
func Fn4108(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, aS, b, aT, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3, a4 int32
	var H, I, w, J, x, a5, a6, K, L, a7, ar, a8, N, O, a9, as int32
	var P, h, at, c, k, ba, au, bb, Q, R, bc, av, bd, S, T, be int32
	var aw, f, ax, bf, bg, U, V, bh, ay, W, X, bi, az, l, n, y int32
	var z, o, bj, aA, bk, Y, Z, bl, aB, bm, aa, ab, bn, aC, D, aD int32
	var p, E, bo, bp, bq, br, aE, i, aF, d, q, bs, aG, bt, ac, ad int32
	var bu, aH, bv, ae, af, bw, aI, g, aJ, bx, by, ag, ah, bz, aK, ai int32
	var aj, bA, aL, r, s, A, B, t, bB, aM, bC, ak, al, bD, aN, bE int32
	var am, an, bF, aO, F, aP, u, G, e, bG, ao, bH, ap, bI, bJ, v int32
	var bK, bL, aq, bM, bN, bO, bP, aQ, bQ, bR, bS, bT, aR int32
	_ = bS
	C = 0
	aS = m.G0
	b = aS - 16
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l0, 9046602, 13)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto o
	}
	aR = C
p:
	m.G0 = b + 16
	return aR
a:
	return 0
o:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	j = m.T0[aY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	m.T0[a0].(func(*base.Module, int32, int32, int32))(m, j, 2, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a2 == 7 {
		goto q
	}
	aQ = C
r:
	Fn11805(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+108))
	bS = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aR = aQ
	goto p
q:
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	H = C
	I = C
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	J = w + 32
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if a5&4 != 0 {
		goto t
	}
	if x != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	at = h + 32
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	k = *(*int32)(unsafe.Add(a, uint32(at)))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = ba & 4
	if au != 0 {
		goto v
	}
	if uint32(c) <= uint32(k) {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = k
	T = bd + k*24 + 8
w:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if be != 0 {
		f = S
		goto j
	}
	aw = S + 1
	if c != aw {
		S = aw
		T = T + 24
		goto w
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n+32)))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = bj & 4
	if aA != 0 {
		goto x
	}
	if uint32(z) <= uint32(o) {
		p = y
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = o
	ab = bm + o*24 + 8
y:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bn != 0 {
		D = aa
		goto k
	}
	aC = aa + 1
	if z != aC {
		aa = aC
		ab = ab + 24
		goto y
	}
	p = y
c:
	E = p
z:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bo == 4 {
		goto A
	}
	bq = Fn11642(m, E, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aE = bq
B:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = i + 32
	d = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = bs & 4
	if aG != 0 {
		goto C
	}
	if uint32(d) <= uint32(q) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ae = q
	af = bv + q*24 + 8
D:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bw != 0 {
		g = ae
		goto l
	}
	aI = ae + 1
	if d != aI {
		ae = aI
		af = af + 24
		goto D
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(s)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s+32)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aM = bB & 4
	if aM != 0 {
		goto E
	}
	if uint32(B) <= uint32(t) {
		u = A
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	am = t
	an = bE + t*24 + 8
F:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bF != 0 {
		F = am
		goto m
	}
	aO = am + 1
	if B != aO {
		am = aO
		an = an + 24
		goto F
	}
	u = A
e:
	G = u
G:
	e = Fn9498(m, 1, 40)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ap&65280 != 0 {
		goto H
	}
I:
	if ap&255 != 6 {
		goto J
	}
K:
	v = Fn9464(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+21)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = a3
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(a4)
	if I != 0 {
		goto L
	}
M:
	if H != 0 {
		goto N
	}
	aq = e
O:
	Fn11805(m, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+48))
	m.T0[bN].(func(*base.Module, int32, int32, int32))(m, j, 2, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bP == 7 {
		H = aq
		I = e
		goto s
	}
	aQ = aq
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(J))) = P
	goto i
n:
	P = x
	goto h
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = 0
	O = a8 + 8
P:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if a9 != 0 {
		P = N
		goto h
	}
	as = N + 1
	if x != as {
		N = as
		O = O + 24
		goto P
	}
	goto n
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	K = 0
	L = a6 + 8
R:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a7 != 0 {
		P = K
		goto h
	}
	ar = K + 1
	if x != ar {
		K = ar
		L = L + 16
		goto R
	}
	goto n
t:
	if x != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	goto i
j:
	if uint32(c) <= uint32(f) {
		goto b
	}
	ax = c - 1
	if au != 0 {
		goto S
	}
	if f == ax {
		l = c
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	W = bg + f*24 + 32
	X = f + 1
T:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bi == 0 {
		goto U
	}
	l = X
f:
	*(*int32)(unsafe.Add(a, uint32(at))) = l
	goto b
v:
	if uint32(c) <= uint32(k) {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Q = k
	R = bb + k<<4 + 8
V:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bc != 0 {
		f = Q
		goto j
	}
	av = Q + 1
	if c != av {
		Q = av
		R = R + 16
		goto V
	}
	goto b
W:
	U = bf + f<<4 + 24
	V = f + 1
X:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bh == 0 {
		goto Y
	}
	l = V
	goto f
S:
	if f == ax {
		l = c
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	goto W
Y:
	ay = V + 1
	if ay != c {
		U = U + 16
		V = ay
		goto X
	}
	l = c
	goto f
U:
	az = X + 1
	if az != c {
		W = W + 24
		X = az
		goto T
	}
	l = c
	goto f
k:
	if uint32(z) <= uint32(D) {
		p = y
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aA != 0 {
		goto Z
	}
	p = aD + D*24
	goto c
x:
	if uint32(z) <= uint32(o) {
		p = y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Y = o
	Z = bk + o<<4 + 8
aa:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bl != 0 {
		D = Y
		goto k
	}
	aB = Y + 1
	if z != aB {
		Y = aB
		Z = Z + 16
		goto aa
	}
	p = y
	goto c
Z:
	E = aD + D<<4
	goto z
A:
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	aE = bp
	goto B
l:
	if uint32(d) <= uint32(g) {
		goto d
	}
	aJ = d - 1
	if aG != 0 {
		goto ab
	}
	if g == aJ {
		r = d
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ai = by + g*24 + 32
	aj = g + 1
ac:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bA == 0 {
		goto ad
	}
	r = aj
g:
	*(*int32)(unsafe.Add(a, uint32(aF))) = r
	goto d
C:
	if uint32(d) <= uint32(q) {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = q
	ad = bt + q<<4 + 8
ae:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bu != 0 {
		g = ac
		goto l
	}
	aH = ac + 1
	if d != aH {
		ac = aH
		ad = ad + 16
		goto ae
	}
	goto d
af:
	ag = bx + g<<4 + 24
	ah = g + 1
ag:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bz == 0 {
		goto ah
	}
	r = ah
	goto g
ab:
	if g == aJ {
		r = d
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	goto af
ah:
	aK = ah + 1
	if aK != d {
		ag = ag + 16
		ah = aK
		goto ag
	}
	r = d
	goto g
ad:
	aL = aj + 1
	if aL != d {
		ai = ai + 24
		aj = aL
		goto ac
	}
	r = d
	goto g
m:
	if uint32(B) <= uint32(F) {
		u = A
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aM != 0 {
		goto ai
	}
	u = aP + F*24
	goto e
E:
	if uint32(B) <= uint32(t) {
		u = A
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ak = t
	al = bC + t<<4 + 8
aj:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bD != 0 {
		F = ak
		goto m
	}
	aN = ak + 1
	if B != aN {
		ak = aN
		al = al + 16
		goto aj
	}
	u = A
	goto e
ai:
	G = aP + F<<4
	goto G
H:
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI + 1
	goto I
J:
	Fn11647(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = e
	goto M
N:
	aq = H
	goto O
}
func Fn4290(m *base.Module, l0 int32) {
	a := m.M
	var I, ah, s, c, b, t, ai, J, K, aj, d, L, ak, al, u, v int32
	var am, N, w, O, j, k, an, P, ao, ap, Q, x, R, y, z, A int32
	var l, aq, S, T, ar, e, U, as, at, B, C, au, V, D, W, n int32
	var o, av, X, aw, ax, Y, E, Z, F, p, ay, aa, az, aA, aB, G int32
	var g, aC, h, i, ab, ac, ad, ae, q, r, aD, H, af, aE, f, ag int32
	_, _ = ak, as
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if I != 0 {
		goto k
	}
l:
	return
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = 0
	c = 0
m:
	b = s + ah
	t = b + 24
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch ai - 141 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		f = c
	case 3, 4:
		goto p
	}
a:
	ag = s + 28
	if I*28 != ag {
		s = ag
		c = f
		goto m
	}
	goto l
o:
	af = b + 8
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aE - c
	f = c
	goto a
n:
	l = b + 8
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aq - c
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = b + 4
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		goto q
	}
	B = U
r:
	C = *(*int32)(unsafe.Add(a, uint32(S)+16))
	au = *(*int32)(unsafe.Add(a, uint32(S)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C+(au|B)<<2)))
	if V == -1 {
		goto s
	}
	D = V + C
	W = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if W == e {
		F = D
		goto e
	}
	n = D
	o = W
t:
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != B {
		goto b
	}
	if o == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != aw {
		goto b
	}
	ax = Fn28009(m, o+16, e+16, X)
	a = m.M
	if ax == 0 {
		F = n
		goto e
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Y == -1 {
		goto u
	}
	E = Y + C
	Z = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if Z != e {
		n = E
		o = Z
		goto t
	}
	F = E
e:
	p = F
f:
	if p == 0 {
		f = c
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa+az<<2)))
	if ay != aA {
		f = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	G = aB - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = G
	if G == 0 {
		goto v
	}
	g = Fn9490(m, G<<2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		goto h
	}
	ab = i << 2
	if ab == 0 {
		goto h
	}
	base.MemoryCopy(m, g, h, ab)
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ac == i {
		q = g
		r = h
		goto c
	}
	ad = (ac - i) << 2
	if ad == 0 {
		q = g
		r = h
		goto c
	}
	ae = i << 2
	base.MemoryCopy(m, g+ae, ae+h+4, ad)
	q = g
	r = h
c:
	Fn9443(m, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = q
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(T))) = -1
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	f = c + 1
	goto a
p:
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = b + 4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	d = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		goto w
	}
	u = L
x:
	v = *(*int32)(unsafe.Add(a, uint32(J)+16))
	am = *(*int32)(unsafe.Add(a, uint32(J)+12))
	N = *(*int32)(unsafe.Add(a, uint32(v+(am|u)<<2)))
	if N == -1 {
		goto y
	}
	w = N + v
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O == d {
		y = w
		goto i
	}
	j = w
	k = O
z:
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if an != u {
		goto d
	}
	if k == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P != ao {
		goto d
	}
	ap = Fn28009(m, k+16, d+16, P)
	a = m.M
	if ap == 0 {
		y = j
		goto i
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Q == -1 {
		goto A
	}
	x = Q + v
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if R != d {
		j = x
		k = R
		goto z
	}
	y = x
i:
	z = y
j:
	if z != 0 {
		f = c
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -1
	f = c
	goto a
w:
	ak = Fn11774(m, d)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = al
	goto x
y:
	z = 0
	goto j
A:
	z = 0
	goto j
q:
	as = Fn11774(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = at
	goto r
s:
	p = 0
	goto f
u:
	p = 0
	goto f
v:
	q = 0
	r = aa
	goto c
g:
	return
}
func Fn4437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, c, s, t, g, u, v, w, x, y, e, f, h, z, A int32
	var B, i, C, D, E, F, j, G, H, I, k, J, K, L, N, O int32
	var l, P, Q, R, S, T, n, U, V, W, X, Y, o, Z, aa, ab int32
	var p, ac, ad, ae, af, q, ag, b int32
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	switch l1 {
	case 0:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 18, 19:
		b = d
		goto a
	case 14:
		goto d
	case 17:
		goto e
	case 20:
		goto f
	case 21:
		goto g
	default:
	}
	if l1 != 1000 {
		b = d
		goto a
	}
	s = Fn4344(m, c+11, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	w = u&251 | v<<2
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(w)
	b = 1
a:
	m.G0 = c + 16
	return b
e:
	X = Fn4344(m, c+11, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		b = d
		goto a
	}
	o = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z ^ o
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+144))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, p, 201, c+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		b = o
		goto a
	}
	q = 0
	Fn4428(m, l0, q, 8979563, 478)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = q
	goto a
d:
	S = Fn4344(m, c+11, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	W = U&239 | V<<4
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(W)
	b = 1
	goto a
f:
	N = Fn4344(m, c+11, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	R = P&247 | Q<<3
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(R)
	b = 1
	goto a
g:
	H = Fn4343(m, c+12, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = J&254 | base.B2i32(K == 1073741824)
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(L)
	b = 1
	goto a
c:
	x = Fn4344(m, c+11, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = d
		goto a
	}
	e = 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f == int32(uint32(h)>>(uint(e)%32))&e {
		b = e
		goto a
	}
	z = h&253 | f<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+856))
	D = *(*int32)(unsafe.Add(a, uint32(C)+192))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, i, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		b = e
		goto a
	}
	j = 0
	Fn4428(m, l0, j, 8979563, 410)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = j
		goto a
	}
b:
	return 0
}
func Fn5651(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5353(m, l0, p, b, b+8, b+6, b+12)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4222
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
func Fn5654(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5316(m, l0, p, 9064096, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5314(m, l0, p, 9014816, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5937(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5665(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5314(m, l0, p, 9014808, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5937(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5666(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5316(m, l0, p, 9014316, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5954(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
	q = Fn5316(m, l0, p, 9028939, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5934(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5675(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5314(m, l0, p, 9029072, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5937(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5679(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5344(m, l0, p, 9092198, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5344(m, l0, p, 9092187, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5681(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5350(m, l0, p, 9065647, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5350(m, l0, p, 9065627, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5683(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5316(m, l0, p, 9014685, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5316(m, l0, p, 9014692, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5686(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5320(m, l0, p, 9015023, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5934(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5688(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5319(m, l0, p, 9092194, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5934(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5690(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5374(m, l0, p, 9102979, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5934(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5691(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5374(m, l0, p, 9102978, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5934(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
	q = Fn5344(m, l0, p, 9126261, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5344(m, l0, p, 9078381, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5703(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5333(m, l0, p, 9120166, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5708(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5323(m, l0, p, 9020930, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5954(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5714(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5386(m, l0, p, b, b+8, b+6, b+12)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5950(m, l0, l1, f, R)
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
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4238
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
func Fn5716(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5318(m, l0, p, 9108516, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5732(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5401(m, l0, p, 9108560, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5958(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5733(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5401(m, l0, p, 9108551, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5958(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5734(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5401(m, l0, p, 9031217, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5958(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5735(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5401(m, l0, p, 9031206, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5958(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
	q = Fn5397(m, l0, p, 9020929, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5958(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
	q = Fn5398(m, l0, p, b, b+8, b+6, b+12)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5985(m, l0, l1, f, R)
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
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4242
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
	q = Fn5400(m, l0, p, b, b+8, b+6, b+12)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5985(m, l0, l1, f, R)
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
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4242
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
func Fn5750(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5320(m, l0, p, 9013301, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5752(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5320(m, l0, p, 9013308, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5753(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5325(m, l0, p, 9031024, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5936(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5754(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5325(m, l0, p, 9031036, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5936(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5755(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5420(m, l0, p, 9108561, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5954(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5756(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5420(m, l0, p, 9031218, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5954(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5757(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5420(m, l0, p, 9108552, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5954(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
	q = Fn5420(m, l0, p, 9031207, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5954(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5761(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5316(m, l0, p, 9120935, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5775(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5322(m, l0, p, 9078135, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5937(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
	q = Fn5322(m, l0, p, 9087184, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5317(m, l0, p, 9092474, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5319(m, l0, p, 9112875, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5937(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
	q = Fn5319(m, l0, p, 9014326, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5954(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5790(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5338(m, l0, p, 9108190, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5796(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5338(m, l0, p, 9108166, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5797(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5333(m, l0, p, 9120155, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5798(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5344(m, l0, p, 9078371, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5342(m, l0, p, 9014860, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5350(m, l0, p, 9016059, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5350(m, l0, p, 9074684, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5816(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5343(m, l0, p, 9084379, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5961(m, l0, l1, f, R)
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
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4251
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
func Fn5818(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5343(m, l0, p, 9136418, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5961(m, l0, l1, f, R)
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
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4251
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
func Fn5859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, j, W, X, p, Y, c, q, Z, g, aa, r, ab, k int32
	var s, t, l, n, u, v, ac, w, x, y, z, A, B, C, d, e int32
	var D, E, ad, F, G, ae, H, I, af, J, K, ag, L, N, o, ah int32
	var O, ai, aj, P, ak, h, Q, al, i, am, an, ao, ap, f, aq, ar int32
	var R, as, S, at, T, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH int32
	var aI, aJ, aK, aL, aM int64
	_ = az
	U = m.G0
	b = U - 16
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = V - 83312
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W)+120)))
	if X == 1 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c <= 0 {
		goto g
	}
	g = Fn9490(m, c<<4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if uint32(ab) < uint32(c) {
		o = -1
		goto c
	}
	k = 0
	if c == k {
		o = k
		goto c
	}
	s = r + 48
	t = c & 3
	if t == 0 {
		goto h
	}
	l = g
	n = s
	u = t
i:
	aI = *(*int64)(unsafe.Add(a, uint32(n)))
	v = 8
	ac = *(*int32)(unsafe.Add(a, uint32(n+v)))
	*(*int32)(unsafe.Add(a, uint32(l+v))) = ac
	*(*int64)(unsafe.Add(a, uint32(l))) = aI
	w = 16
	x = n + w
	y = l + w
	z = u - 1
	if z != 0 {
		l = y
		n = x
		u = z
		goto i
	}
	A = y
	B = x
	C = c & -4
j:
	if uint32(c) < 4 {
		o = k
		goto c
	}
	d = A
	e = B
	D = C
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(e)))
	E = 8
	ad = *(*int32)(unsafe.Add(a, uint32(e+E)))
	*(*int32)(unsafe.Add(a, uint32(d+E))) = ad
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	F = 16
	aK = *(*int64)(unsafe.Add(a, uint32(e+F)))
	G = 24
	ae = *(*int32)(unsafe.Add(a, uint32(e+G)))
	*(*int32)(unsafe.Add(a, uint32(d+G))) = ae
	*(*int64)(unsafe.Add(a, uint32(d+F))) = aK
	H = 32
	aL = *(*int64)(unsafe.Add(a, uint32(e+H)))
	I = 40
	af = *(*int32)(unsafe.Add(a, uint32(e+I)))
	*(*int32)(unsafe.Add(a, uint32(d+I))) = af
	*(*int64)(unsafe.Add(a, uint32(d+H))) = aL
	J = 48
	aM = *(*int64)(unsafe.Add(a, uint32(e+J)))
	K = 56
	ag = *(*int32)(unsafe.Add(a, uint32(e+K)))
	*(*int32)(unsafe.Add(a, uint32(d+K))) = ag
	*(*int64)(unsafe.Add(a, uint32(d+J))) = aM
	L = -64
	N = D - 4
	if N != 0 {
		d = d - L
		e = e - L
		D = N
		goto k
	}
	o = k
c:
	if o == -1 {
		goto l
	}
	O = Fn5842(m, j, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if O < 0 {
		goto m
	}
	P = c - 1
	Fn5445(m, b, P, l2, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c != 1 {
		goto n
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = Fn5914(m, j, O, au, av, -1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		goto p
	}
	Fn5958(m, l0, l1, j, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	p = 0
	Fn8929(m, p, 2, 8855207, p)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	return
g:
	q = 0
	Fn8929(m, q, 2, 8852361, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	A = g
	B = s
	C = c
	goto j
l:
	Fn9443(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	Fn9443(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	h = g + 16
	Q = P
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if al == 6 {
		goto r
	}
	ao = Fn11655(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = ao
e:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn5446(m, b, f+16, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R&64 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	S = as - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto d
	}
	if R&128 != 0 {
		goto s
	}
	Fn9443(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	T = Q - 1
	if T != 0 {
		h = h + 16
		Q = T
		goto q
	}
	goto o
r:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if am&64 != 0 {
		f = i
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	f = i
	goto e
s:
	Fn28045(m, f)
	a = m.M
	goto d
p:
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	az = Fn9987(m, ay, 8852023, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5867(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5389(m, l0, h, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5936(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5885(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5428(m, l0, h, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5887(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5409(m, l0, h, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5316(m, l0, p, 9078376, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
	q = Fn5414(m, l0, p, b, b+8, b+6, b+12)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	c = Fn9464(m)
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
func Fn5900(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5406(m, l0, h, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5962(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5903(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5410(m, l0, h, b, b+8, b+6)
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
	v = Fn5932(m, f, s, t, u)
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
	Fn9443(m, y)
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
	Fn9443(m, A)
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
	Fn5969(m, l0, l1, f, R)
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
	c = Fn9464(m)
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
func Fn5940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[15])))
	if t == 42 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u)+120)))
	if v != 1 {
		goto g
	}
	Fn9593(m, l1+81952, 0)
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
	e = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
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
	Fn11804(m, J)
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
	Fn9593(m, l1+81952, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
e:
	d = *(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[16])))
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
	V = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[18])))
	W = Fn11308(m, V, b)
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
	z = Fn11261(m)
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
	B = Fn11261(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	q = *(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[16])))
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
	Fn11805(m, b)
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
func Fn6130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, c, i, x, y, j, z, A, B, C, D int32
	var E, d, F, G, k, l, n, H, g, o, I, e, J, p, K, L int32
	var N, q, O, P, Q, R, S, f, h, T, r, U int32
	var V int64
	_, _ = C, R
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	u = Fn9565(m, t, 8389294, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == -1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if c == 0 {
		goto e
	}
	A = Fn9570(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto a
	}
	C = 25638380
	D = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = c
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = Fn11587(m, c, E, 3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = D
	if d != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q != 0 {
		f = q
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	R = Fn10008(m, Q, 0, 8440476, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
b:
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto g
	}
h:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	if x == y {
		goto a
	}
	goto h
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if r&65280 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	goto a
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p != 0 {
		f = p
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	Fn11878(m, 0, 8657140, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k&65280 == 0 {
		e = d
		goto d
	}
	if k&255 == 10 {
		goto j
	}
	g = d
k:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	e = g
d:
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l1))) = V
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = l + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if H == 0 {
		e = n
		goto d
	}
	g = n
	goto k
}
func Fn6230(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[21]))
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
	Fn9530(m, 3, 1, X+16, 0, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
e:
	r = 1
	Fn9529(m, r, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z != 0 {
		goto p
	}
q:
	A = 0
	Fn11878(m, A, 8491231, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
o:
	V = *(*int32)(unsafe.Add(a, _consts[21]))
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
	T = *(*int32)(unsafe.Add(a, _consts[19]))
	if S == T {
		goto c
	}
	goto q
h:
	Fn9530(m, 9, 1, 0, 18, e)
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
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = Fn9574(m, l1, ab)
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
func Fn6413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, h, i, o, p, j, B, q, k, r, l, s int32
	var C, D, E, t, F, G, d, e, c, f, n, H, I, J, K, L int32
	var N, u, O, P, Q, R, v, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, g, ad, w int32
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	z = Fn9565(m, y, 9289049, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = h - 72
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o != 0 {
		goto e
	}
f:
	j = 0
	Fn11878(m, j, 8895068, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(h-44)))
	if k != 0 {
		goto h
	}
	d = q
i:
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		q = p
		goto g
	}
	goto f
j:
	e = *(*int32)(unsafe.Add(a, uint32(h-68)))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto l
	}
	if f == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S != 9 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, 0, T)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = W
m:
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ad&64 != 0 {
		goto o
	}
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r != 0 {
		goto q
	}
r:
	s = 0
	Fn11878(m, s, 8895068, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
s:
	if uint32(k) <= 3 {
		goto t
	}
	t = l
u:
	F = Fn6406(m, i, t, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto i
q:
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	if l != 0 {
		goto s
	}
	goto r
t:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))))
	E = *(*int32)(unsafe.Add(a, uint32(l+D)))
	t = E
	goto u
l:
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H != 9 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, c, 0, I)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = L
v:
	if v == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	u = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, c, d, u, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = Q
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, d, 0, Y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = ab
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	w = 6
	goto p
}
func Fn7352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, F, b, i, u, G, g, H, v, w, I, x, h, y, J, K int32
	var c, z, A, B, C, D, L, j, k, N, O, E, P, Q, l, n int32
	var o, p, q, r, s, R, S, T, U, t, d, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	var e int64
	f = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto j
	}
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		h = x
		goto d
	}
	c = 0
l:
	z = 1
	if i == z {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 3 {
		j = z
		goto e
	}
	B = 2
	if A != B {
		goto n
	}
	j = 0
e:
	if i != 3 {
		goto b
	}
	k = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 4 {
		goto o
	}
	E = 3
	P = Fn9553(m, k, b+44, E)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	l = k
	n = 0
	o = E
f:
	p = 9
	q = l
	r = n
	s = o
g:
	Fn9530(m, p, s, 0, r, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	m.G0 = b + 48
	return
c:
	d = b + 4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	X = Fn11261(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = Fn11396(m, b+4, 0, Z, t, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto r
	}
s:
	Fn11770(m, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto h
t:
	if j == 0 {
		t = 5672
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
	t = 5673
	goto c
i:
	Fn9543(m, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 0 {
		goto t
	}
	goto i
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S == 0 {
		goto i
	}
	t = 5672
	goto c
j:
	u = 1
	Fn9529(m, u, 3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		p = u
		q = f
		r = f
		s = f
		goto g
	}
a:
	return
d:
	y = 16
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = Fn28022(m, h+y)
	a = m.M
	if J == K {
		c = h
		goto l
	}
	l = g
	n = y
	o = 1
	goto f
k:
	v = 1
	w = Fn9547(m, g, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if w != 0 {
		h = w
		goto d
	}
	l = g
	n = 16
	o = v
	goto f
n:
	C = l0 - -64
	D = Fn9550(m, C, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if D != 2 {
		j = base.B2i32(D != 0)
		goto e
	}
	p = 9
	q = C
	r = B
	s = 2
	goto g
o:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	goto b
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
	goto q
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto s
}
func Fn7866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, G, ao, z, ap, aq, H, I, ar, A, B, as, at, J, K, au int32
	var q, L, N, O, P, Q, av, r, R, c, s, f, d, S, T, U int32
	var V, W, e, X, Y, aw, g, Z, aa, l, t, ab, ac, ad, ae, ax int32
	var ay, b, u, v, af, w, az, aA, aB, aC, ag, aD, h, aE, i, ah int32
	var ai, x, aj, j, k, n, aF, ak, aG, o, p, aH, al, aI, am, an int32
	var C, D, E, F, aJ int32
	y = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G&-2 != 2 {
		goto h
	}
	z = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 6 {
		goto i
	}
	H = 1
	I = Fn9547(m, z, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if I == 0 {
		am = z
		an = H
		goto f
	}
	A = I
j:
	B = l0 - -64
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if as == 6 {
		goto k
	}
	J = 2
	K = Fn9547(m, B, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if K == 0 {
		am = B
		an = J
		goto f
	}
	q = K
l:
	if G == 2 {
		r = 0
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 3 {
		r = 1
		goto c
	}
	N = 2
	if L != N {
		goto m
	}
	r = 0
c:
	R = 16
	c = A + R
	s = q + R
	f = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if d != 0 {
		goto n
	}
	aj = c
o:
	j = aj
d:
	if j == 0 {
		goto p
	}
	k = j - c
	if r != 0 {
		goto q
	}
	o = f - k
	p = Fn9490(m, o&-8+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	al = p + 16
	if o != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(o+al))) = uint8(aI)
	return
e:
	Fn9530(m, F, E, 0, D, C)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return
h:
	Fn9529(m, 2, 3)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		C = y
		D = y
		E = y
		F = 1
		goto e
	}
a:
	return
f:
	C = am
	D = 4
	E = an
	F = 9
	goto e
i:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aq
	goto j
k:
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	q = at
	goto l
t:
	r = base.B2i32(Q != 0)
	goto c
m:
	O = 3
	P = l0 + 80
	Q = Fn9550(m, P, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if Q != 2 {
		goto t
	}
	C = P
	D = N
	E = O
	F = 9
	goto e
n:
	if uint32(f) < uint32(d) {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[25]))))
	U = base.I32_extend8_s(T)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[26]))))
	W = base.I32_extend8_s(V)
	e = Fn28008(m, c, W, f)
	a = m.M
	if V != T {
		goto u
	}
	g = 0
v:
	if uint32(e) < uint32(g) {
		goto w
	}
	Z = g
x:
	if e != 0 {
		goto y
	}
	aa = g
z:
	if g != 0 {
		goto A
	}
	l = e
B:
	if d == 1 {
		goto C
	}
	if l == 0 {
		goto b
	}
	t = c + f - d
	if uint32(t) < uint32(l) {
		goto b
	}
	ab = q + 17
	ac = ab + d - 2
	ad = d - 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s+ad))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[26]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[25]))))
	b = l
	u = g
	v = e
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+ad))))
	if base.B2i32(af != ax)&base.B2i32(af != ay) != 0 {
		goto g
	}
	if uint32(ac) <= uint32(ab) {
		goto E
	}
	w = 1
F:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s+w))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[26]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+b))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[26]))))
	if aA != aC {
		goto g
	}
	ag = w + 1
	if uint32(s+ag) < uint32(ac) {
		w = ag
		goto F
	}
	j = b
	goto d
b:
	aj = 0
	goto o
u:
	if e != 0 {
		goto G
	}
	X = f
H:
	if d == 1 {
		goto I
	}
	Y = f
J:
	aw = Fn28008(m, c, U, Y)
	a = m.M
	g = aw
	goto v
G:
	X = e - c
	goto H
I:
	Y = X
	goto J
w:
	Z = e
	goto x
y:
	aa = Z
	goto z
A:
	l = aa
	goto B
C:
	j = l
	goto d
g:
	if b == v {
		goto K
	}
	h = v
L:
	if b == u {
		goto M
	}
	i = u
N:
	if uint32(h) < uint32(i) {
		goto O
	}
	ah = i
P:
	if h != 0 {
		goto Q
	}
	ai = i
R:
	if i != 0 {
		goto S
	}
	x = h
T:
	if x == 0 {
		goto b
	}
	if uint32(x) <= uint32(t) {
		b = x
		u = i
		v = h
		goto D
	}
	goto b
E:
	j = b
	goto d
K:
	aD = Fn28008(m, v+1, W, t-b)
	a = m.M
	h = aD
	goto L
M:
	aE = Fn28008(m, u+1, U, t-b)
	a = m.M
	i = aE
	goto N
O:
	ah = h
	goto P
Q:
	ai = ah
	goto R
S:
	x = ai
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
q:
	n = Fn9490(m, k&-8+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ak = n + 16
	if k != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ak))) = uint8(aG)
	return
U:
	base.MemoryCopy(m, ak, c, k)
	goto V
r:
	base.MemoryCopy(m, al, j, o)
	goto s
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32) int32 {
	a := m.M
	var B, e, o, C, b, d, D, E, F, G, p, H, I, J, q, K int32
	var g, L, r, h, s, N, O, i, P, Q, t, u, j, v, R, S int32
	var k, f, l, n, w, T, x, y, U, V, W, c int32
	var z, X, Y, A int64
	_ = P
	B = m.G0
	e = B - 4240
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto f
	}
	b = 0
g:
	d = -1
	D = Fn8912(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = d
		goto b
	}
	F = Fn8910(m, l1, e+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	I = Fn9266(m, e+144, 2, e, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto i
	}
	if l6&1073741824 != 0 {
		goto j
	}
	t = e + 144
	u = 0
	if b == u {
		k = u
		goto c
	}
	j = b + 8
	if -3 < l4 {
		goto k
	}
	v = 0
l:
	if v == 0 {
		goto m
	}
	R = Fn27693(m, t, 0, l3, l4, 25527160, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = R
c:
	if k == 0 {
		c = d
		goto b
	}
	f = k
	l = l6
n:
	if 0 <= l5 {
		goto o
	}
	A = Fn27634(m, b, l2, f, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	if 0 <= A {
		goto d
	}
	Fn27700(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = d
b:
	m.G0 = e + 4240
	return c
f:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	b = C
	goto g
a:
	return 0
h:
	p = 0
	Fn8929(m, p, 2, 8395835, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
	goto b
i:
	q = 0
	Fn8929(m, q, 2, 8395835, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = d
	goto b
j:
	g = Fn27962(m, e+144, 8992232)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	r = 0
	if b == r {
		i = r
		goto e
	}
	h = b + 8
	if -3 < l4 {
		goto p
	}
	s = 0
q:
	if s == 0 {
		goto r
	}
	N = Fn27693(m, 0, g, l3, l4, 25527108, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
e:
	if i != 0 {
		goto s
	}
	P = Fn27952(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = d
	goto b
p:
	s = g
	goto q
r:
	if h != 0 {
		goto t
	}
u:
	i = 0
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	goto u
s:
	f = i
	l = l6 & -1073741825
	goto n
k:
	v = t
	goto l
m:
	if j != 0 {
		goto v
	}
w:
	k = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 18
	goto w
d:
	if b != 0 {
		goto x
	}
y:
	c = 0
	goto b
o:
	z = base.I64_extend_i32_u(l5)
	if f != 0 {
		goto z
	}
A:
	n = b + 8
	if n != 0 {
		goto B
	}
C:
	y = -1
D:
	if 0 <= y {
		goto d
	}
	Fn27700(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = d
	goto b
E:
	w = 0
	Y = Fn27639(m, b, z, w, f, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if Y == -1 {
		goto F
	}
	x = w
G:
	y = x
	goto D
z:
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint64(z) < uint64(X) {
		goto E
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 18
	goto C
F:
	x = -1
	goto G
x:
	Fn27617(m, b+8)
	a = m.M
	goto y
}
func Fn9432(m *base.Module, l0 int32, l1 int32) {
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
func Fn9700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, p, c, K, d, L, N, q, O, r, s, t, u, P, Q int32
	var R, S, T, e, v, f, U, g, V, W, w, X, x, y, z, A int32
	var Y, Z, aa, ab, h, B, i, ac, j, ad, ae, C, af, D, E, F int32
	var G, ag, ah, ai, H, aj, ak, al, k, am, l, an, n, ao, ap, aq int32
	var I, o, ar, as int32
	var at, au int64
	_, _, _, _ = L, V, ad, ao
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if J != 0 {
		goto b
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if T != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = B + 3
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(ac) {
		D = h
		E = i
		F = B
		goto g
	}
	j = i
h:
	ad = Fn11745(m, l0, j, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = C
	E = j
	F = af
g:
	G = D + F
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(G)+18)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = E
	H = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn9698(m, l0, aj, l2+H)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9699(m, l0, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto i
	}
	n = H
j:
	ao = Fn11745(m, l0, n, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aq
	o = n
k:
	ar = 125
	*(*uint8)(unsafe.Add(a, uint32(I+o+15))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = o
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = p + 9
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(K) {
		r = b
		s = c
		t = p
		goto m
	}
	d = c
n:
	L = Fn11745(m, l0, d, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = q
	s = d
	t = O
m:
	u = r + t
	P = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(u)+24)) = uint8(P)
	at = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = at
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = s
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn9705(m, l0, R, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
l:
	d = 9
	goto n
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = v + 12
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(U) {
		x = e
		y = f
		z = v
		goto p
	}
	g = f
q:
	V = Fn11745(m, l0, g, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = w
	y = g
	z = X
p:
	A = x + z
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = Y
	au = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = au
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = y
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn9694(m, l0, aa, 0, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
o:
	g = 12
	goto q
f:
	j = 3
	goto h
i:
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(an) {
		I = k
		o = l
		goto k
	}
	n = l
	goto j
}
func Fn9908(m *base.Module, l0 int32, l1 int32) {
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
	an = Fn9853(m, b+16, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	Fn11874(m, 64, 8471064, b)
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[26]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[26]))))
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
	ae = Fn9853(m, c+16, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	ag = Fn9853(m, c+8, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	Fn11874(m, 64, 9036361, c)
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[26]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[26]))))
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
func Fn9931(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, f, c, r, s, b, t, u, v, w, g, h, i, d, j int32
	var x, y, z, A, B, k, C, l, n, o, D, E, F, G, H, p int32
	var I, J, K int32
	var L, N, O, P, Q, R int64
	q = m.G0
	e = q - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	s = *(*int32)(unsafe.Add(a, _consts[33]))
	b = Fn9876(m, c, r, e+15, 1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 24 {
		goto e
	}
f:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if v == 2 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 24 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int64)(unsafe.Add(a, uint32(c+24)))
	R = *(*int64)(unsafe.Add(a, uint32(c+32)))
	if P^5497013113154920287|(Q^6869199174917640773)|(R^6872304213117257295) != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[34]))
	if g != 0 {
		i = g
		goto d
	}
a:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	D = Fn9877(m, l0+8, b, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn9933(m, l0, b, (o^-1)&base.B2i32(J != 0), l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
b:
	m.G0 = e + 16
	return
d:
	d = i
h:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if j != 132 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+8+l<<2)))
	if n != 0 {
		d = n
		goto h
	}
	goto a
j:
	h = *(*int32)(unsafe.Add(a, _consts[34]))
	if h == 0 {
		goto a
	}
	i = h
	goto d
c:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	N = *(*int64)(unsafe.Add(a, uint32(b+24)))
	O = *(*int64)(unsafe.Add(a, uint32(b+32)))
	if L^5497013113154920287|(N^6869199174917640773)|(O^6872304213117257295) == 0 {
		goto j
	}
	goto f
i:
	if j != 281 {
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto b
g:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn10229(m *base.Module, l0 int32, l1 int32) int32 {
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
	if H != I {
		goto c
	}
f:
	return l1 + 56
g:
	return D
c:
	ab = 25493620
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	B = ac - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ad != 1 {
		D = C
		goto g
	}
	ae = Fn10127(m, l0, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
b:
	Z = Fn10224(m, l0, l1, c, b)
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
	Fn9443(m, T)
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
	Fn9443(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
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
	P = Fn11716(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10230(m *base.Module, l0 int32, l1 int32) int32 {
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
	if H != I {
		goto c
	}
f:
	ab = 25493620
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	B = ac - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ad != 1 {
		D = C
		goto g
	}
	ae = Fn10127(m, l0, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
g:
	return D
b:
	Z = Fn10224(m, l0, l1, c, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = Z
	goto g
c:
	return l1 + 56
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
	Fn9443(m, T)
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
	Fn9443(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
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
	P = Fn11716(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10246(m *base.Module, l0 int32, l1 int32) int32 {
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
	ab = 25493620
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	B = ac - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ad != 1 {
		D = C
		goto g
	}
	ae = Fn10127(m, l0, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
b:
	Z = Fn10241(m, l0, l1, c, b)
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
	Fn9443(m, T)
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
	Fn9443(m, X)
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
	P = Fn11716(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10247(m *base.Module, l0 int32, l1 int32) int32 {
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
	ab = 25493620
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	B = ac - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ad != 1 {
		D = C
		goto g
	}
	ae = Fn10127(m, l0, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
g:
	return D
b:
	Z = Fn10241(m, l0, l1, c, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = Z
	goto g
c:
	return l1 + 56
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
	Fn9443(m, T)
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
	Fn9443(m, X)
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
	P = Fn11716(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10284(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11215(m, e)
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
	Fn11804(m, ad)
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
	Fn10105(m, q, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = 25638056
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
	K = Fn10107(m, b, f, 8, int32(uint32(J)>>31), d+12)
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
	Fn11804(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, j, k, l, n, D, E, e, o, F, f, G, H, g int32
	var I, p, J, q, K, L, N, O, b, r, P, Q, c, R, S, T int32
	var s, U, V, t, u, v, W, h, w, X, d, Y, x, Z, aa, i int32
	var ab, y, ac, z, ad, ae, af, ag int32
	var ah int64
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n == 0 {
		goto i
	}
	e = l
	o = n
j:
	if o&255 == 6 {
		goto k
	}
	f = Fn11650(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		b = f
		r = f
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if I == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	q = J - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11804(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = m.G0
	m.G0 = ag + 32
	return af + 56
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10105(m, k, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
		e = 25638056
		o = E
		goto j
	}
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	c = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, r, l0+C, 0)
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
	s = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto f
	}
	if c == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		d = c
		goto g
	}
	if t&255 == 10 {
		goto l
	}
	h = c
m:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
	d = h
g:
	ah = *(*int64)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(x))) = ah
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ab == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ac - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	r = F
	goto d
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if W == 0 {
		d = v
		goto g
	}
	h = v
	goto m
}
func Fn10439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, g, t, u, h, i, v, b, j, w, k, l, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, d, K, n, L, o, N int32
	var O, P, Q, R, S, p, T, q, U, V, e int32
	var f, W, r float64
	_, _ = t, R
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 3 {
		goto h
	}
	if uint32(g) <= 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = c
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	b = F + 8
	goto j
h:
	return l1 + 28
c:
	return e
e:
	U = Fn10127(m, l0, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	e = U
	goto c
i:
	t = 25493620
	u = *(*int32)(unsafe.Add(a, _consts[36]))
	h = u - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto l
	}
m:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if v == 1 {
		q = i
		goto e
	}
	e = i
	goto c
l:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if K == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	o = L - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	if P != 0 {
		goto n
	}
	R = 25493620
	S = *(*int32)(unsafe.Add(a, _consts[36]))
	p = S - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = p
	if p == 0 {
		goto o
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if T != 1 {
		e = d
		goto c
	}
	q = d
	goto e
a:
	d = l1 + 28
	goto f
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = J
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto a
	}
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
k:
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
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 3283 {
		goto a
	}
	B = Fn11669(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if B != 0 {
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if x != 48 {
		goto a
	}
	goto b
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	r = f
x:
	if base.F64_ne(r, float64(0)) != 0 {
		goto a
	}
	goto b
w:
	Fn11645(m, 18)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		W = *(*float64)(unsafe.Add(a, uint32(b)))
		r = W
		goto x
	}
d:
	return 0
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Q
o:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, g, t, u, h, i, v, b, j, w, k, l, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, d, K, n, L, o, N int32
	var O, P, Q, R, S, p, T, q, U, V, e int32
	var f, W, r float64
	_, _ = t, R
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 3 {
		goto h
	}
	if uint32(g) <= 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = c
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	b = F + 8
	goto j
c:
	return e
e:
	U = Fn10127(m, l0, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	e = U
	goto c
h:
	t = 25493620
	u = *(*int32)(unsafe.Add(a, _consts[36]))
	h = u - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto l
	}
m:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if v == 1 {
		q = i
		goto e
	}
	e = i
	goto c
l:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
i:
	return l1 + 28
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if K == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	o = L - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	if P != 0 {
		goto n
	}
	R = 25493620
	S = *(*int32)(unsafe.Add(a, _consts[36]))
	p = S - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = p
	if p == 0 {
		goto o
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if T != 1 {
		e = d
		goto c
	}
	q = d
	goto e
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = J
	goto f
b:
	d = l1 + 28
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto a
	}
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
k:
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
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 3283 {
		goto a
	}
	B = Fn11669(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if B != 0 {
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if x != 48 {
		goto a
	}
	goto b
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	r = f
x:
	if base.F64_ne(r, float64(0)) != 0 {
		goto a
	}
	goto b
w:
	Fn11645(m, 18)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		W = *(*float64)(unsafe.Add(a, uint32(b)))
		r = W
		goto x
	}
d:
	return 0
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Q
o:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, r, s, t, h, i, u, b, j, v, k, l, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, c, L, N int32
	var O, P, n, Q, o, R, S, d int32
	var e, T, p float64
	_, _ = s, O
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	b = E + 8
	goto i
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 3
	return l1 + 28
c:
	return d
d:
	R = Fn10127(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	d = R
	goto c
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	s = 25493620
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	h = t - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if u == 1 {
		o = i
		goto d
	}
	d = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
f:
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if L != 0 {
		goto m
	}
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[36]))
	n = P - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = n
	if n == 0 {
		goto n
	}
o:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if Q != 1 {
		d = c
		goto c
	}
	o = c
	goto d
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 3
	c = l1 + 28
	goto f
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 2
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		goto a
	}
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto p
	case 2:
		goto r
	case 3:
		goto s
	case 4:
	case 5:
		goto t
	case 6:
		goto u
	default:
		goto b
	}
	goto q
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D != 0 {
		goto a
	}
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if z == 3283 {
		goto a
	}
	A = Fn11669(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	if A != 0 {
		goto a
	}
	goto b
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if w != 48 {
		goto a
	}
	goto b
r:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto v
	}
	p = e
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11645(m, 18)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		T = *(*float64)(unsafe.Add(a, uint32(b)))
		p = T
		goto w
	}
e:
	return 0
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N
n:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, r, s, h, i, t, u, b, j, v, k, l, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, c, L, N int32
	var O, P, n, Q, o, R, S, d int32
	var e, T, p float64
	_, _ = r, O
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	b = E + 8
	goto i
c:
	return d
d:
	R = Fn10127(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	d = R
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 3
	r = 25493620
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	h = s - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if t == 1 {
		o = i
		goto d
	}
	d = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 2
	return l1 + 28
f:
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if L != 0 {
		goto m
	}
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[36]))
	n = P - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = n
	if n == 0 {
		goto n
	}
o:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if Q != 1 {
		d = c
		goto c
	}
	o = c
	goto d
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 3
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = K
	goto f
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 2
	c = l1 + 28
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		goto a
	}
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto p
	case 2:
		goto r
	case 3:
		goto s
	case 4:
	case 5:
		goto t
	case 6:
		goto u
	default:
		goto b
	}
	goto q
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D != 0 {
		goto a
	}
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if z == 3283 {
		goto a
	}
	A = Fn11669(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	if A != 0 {
		goto a
	}
	goto b
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if w != 48 {
		goto a
	}
	goto b
r:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto v
	}
	p = e
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11645(m, 18)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		T = *(*float64)(unsafe.Add(a, uint32(b)))
		p = T
		goto w
	}
e:
	return 0
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N
n:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10862(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11804(m, aa)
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
	Fn10860(m, h, j, b, l1, l0)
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
	Fn9443(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	Fn10322(m, d, e, l1, l0)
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
	Fn10434(m, f, s, l1, l0)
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
	Fn10434(m, f, 0, l1, l0)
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
func Fn10905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, e, z, A, f, B, b, i, j, C, k, D, E, F int32
	var G, H, I, l, J, d, K, g, L, n, N, o, O, P, Q, R int32
	var p, S, q, T, U, r, s, V, W, X, t, u, Y, v, Z, aa int32
	var h, c, ab int32
	_, _ = T, W
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 6 {
		goto h
	}
	f = Fn11650(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto i
	}
	b = f
	i = f
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = C & 1
	D = *(*int32)(unsafe.Add(a, uint32(j)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, i, k, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	d = base.B2i32(F == k)
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if L == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	o = N - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11804(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	if Q != 0 {
		goto k
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto l
	}
	if d == 0 {
		goto m
	}
	T = 25493620
	U = *(*int32)(unsafe.Add(a, _consts[36]))
	r = U - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto n
	}
o:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if V == 1 {
		v = s
		goto e
	}
	h = s
f:
	c = h
b:
	ab = m.G0
	m.G0 = ab + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	i = A
	goto j
a:
	return 0
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = R
	goto b
e:
	Z = Fn10127(m, l0, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
	goto f
p:
	if d != 0 {
		goto q
	}
	W = 25493620
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	t = X - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto r
	}
s:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if Y != 1 {
		h = u
		goto f
	}
	v = u
	goto e
l:
	if p == 34 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	q = 3
u:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = q
	c = l1 + 28
	goto b
t:
	q = 2
	goto u
m:
	c = l1 + 56
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	c = l1 + 56
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[36])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn11009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, V, f, W, X, Y, d, Z, t, aa, ab, ac, u, v, w int32
	var x, ad, k, l, y, ae, z, af, A, ag, e, B, ah, ai, n, o int32
	var aj, C, p, D, g, h, ak, E, al, am, F, q, G, r, i, an int32
	var H, ao, ap, j, aq, ar, I, as, at, au, av, aw, ax, ay, J, az int32
	var aA, K, L, aB, N, O, aC, aD, aE, P, c, Q, aF, aG, R, aH int32
	var aI, s, aJ, S, aK, T, aL, aM, aN int32
	_ = ah
	U = m.G0
	b = U - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch W - 7 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K == 10 {
		goto m
	}
	N = f
	O = K
n:
	switch O&255 - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8, 9, 13, 15:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 14:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	default:
		P = 8710982
	}
D:
	c = P
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if aA != 0 {
		goto E
	}
	Q = 8456596
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn11880(m, 8678166, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
c:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aG
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 4
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(R))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aJ == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aK - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
e:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 32
	return aN + 28
k:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	if t == 0 {
		goto f
	}
	aa = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, b+28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	if ac == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
j:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	goto c
f:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	x = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if x == u {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+288))
	k = ad
	l = x - 1
H:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = base.B2i32(y == w)
	if y == w {
		goto I
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto H
	}
I:
	z = ae
J:
	if z == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = af + 44
	ag = *(*int32)(unsafe.Add(a, _consts[40]))
	e = *(*int32)(unsafe.Add(a, uint32(ag)+304))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B == 0 {
		goto K
	}
	n = B
L:
	o = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(aj|n)<<2)))
	if C == -1 {
		goto M
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == e {
		r = p
		goto g
	}
	g = p
	h = D
N:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ak != n {
		goto d
	}
	if h == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != al {
		goto d
	}
	am = Fn28009(m, h+16, e+16, E)
	a = m.M
	if am == 0 {
		r = g
		goto g
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto O
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != e {
		g = q
		h = G
		goto N
	}
	r = q
g:
	i = r
h:
	if i != 0 {
		goto P
	}
	H = u
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = 0
	Fn10039(m, H, d, ap, b+8, j, j, j, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	I = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I == 0 {
		goto R
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at&-1008 != 0 {
		goto i
	}
	Fn11215(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if av == 4 {
		goto S
	}
	ax = Fn11642(m, b+8, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	J = ax
T:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	Fn11805(m, b+8)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto c
	}
b:
	return 0
G:
	z = 0
	goto J
K:
	ah = Fn11774(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = ai
	goto L
M:
	i = 0
	goto h
O:
	i = 0
	goto h
P:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	H = an
	goto Q
R:
	Fn11600(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto i
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = aw
	goto T
B:
	P = 8705109
	goto D
p:
	c = 8780740
	goto a
o:
	c = 8800673
	goto a
w:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c = 8493992
	goto a
A:
	c = 8896023
	goto a
z:
	c = 8891287
	goto a
t:
	c = 8414685
	goto a
y:
	c = 8839066
	goto a
x:
	c = 8839331
	goto a
v:
	c = 8869551
	goto a
s:
	c = 8758555
	goto a
r:
	c = 8494133
	goto a
q:
	c = 8459864
	goto a
u:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	c = aE + 16
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	O = aB
	goto n
E:
	Q = 8769598
	goto F
}
func Fn11357(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn11874(m, 64, 8721332, b)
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
	s = 8402095
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	Fn11874(m, 64, 8394150, e+-48)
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
	Fn11874(m, 64, 8871512, e+-32)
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
	Fn11874(m, 64, 9033289, e+-16)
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
	s = 8402104
	goto m
}
func Fn11604(m *base.Module, l0 int32) {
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
	Fn11322(m, e)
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
	Fn9443(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	return
i:
	N = 25639232
	b = int32(uint32(l0) >> 3)
	k = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if O&4 != 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	S = *(*int32)(unsafe.Add(a, _consts[43]))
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
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(b) < uint32(P) {
		goto t
	}
u:
	g = 0
	goto f
t:
	Q = *(*int32)(unsafe.Add(a, _consts[42]))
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
	ab = Fn11319(m, c, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	ad = Fn11319(m, 25639232, b)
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
	Fn11320(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9487(m, c)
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
	X = Fn11319(m, v, b)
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
	ah = Fn11319(m, 25638692, ag)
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
	Fn11603(m, l0, l0+j+32)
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
	Fn11320(m, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn9487(m, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
}
func Fn12261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, d, i, j, r, R, s, t, b, e, c, S, u, T, f, v int32
	var w, x, y, k, z, U, l, A, B, C, V, D, W, X, Y, n int32
	var g, Z, E, F, aa, G, H, I, o, p, q, J, K, L, N, O int32
	var P, h int32
	_, _, _ = S, T, W
	Q = m.G0
	d = Q - 48
	m.G0 = d
	i = -1
	if l1 == 0 {
		h = i
		goto a
	}
	if l2 == 0 {
		h = i
		goto a
	}
	if l4 == 0 {
		h = i
		goto a
	}
	if l3 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r <= 0 {
		p = l1
		q = l3
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = l1 + R
	t = l3 + r
	b = l1
	e = l3
f:
	c = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= c {
		goto g
	}
	S = base.B2i32(uint32(c) < 4294967280)
	if uint32(c) < 4294967280 {
		goto h
	}
	u = 4
i:
	T = base.B2i32(uint32(c) < 4294967264)
	if uint32(c) < 4294967264 {
		goto j
	}
	f = u
k:
	if t-e < f {
		p = b
		q = e
		goto b
	}
	if uint32(c) < 4294967280 {
		goto l
	}
	v = 7
m:
	if uint32(c) < 4294967264 {
		goto n
	}
	w = v
o:
	x = 1
	y = c & 255 & w
	k = e + x
	z = (f - x) & 3
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = U&63 | y<<6
	A = 1
	B = z - A
	if B != 0 {
		y = l
		k = k + A
		z = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l
	C = Fn27996(m, d+44, 23251056, 253, 12, 8876)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if C == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = Y
r:
	g = Fn28022(m, n)
	a = m.M
	if s-b < g+2 {
		goto d
	}
	Z = 38
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	E = b + 1
	if g != 0 {
		goto s
	}
t:
	F = g + E
	aa = 59
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aa)
	G = F
	H = f
u:
	I = G + 1
	o = e + H
	if uint32(o) < uint32(t) {
		b = I
		e = o
		goto f
	}
	p = I
	q = o
b:
	J = p - l1
	K = q
	L = J
	N = J
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	O = N
	P = K - l3
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = P
	h = O
a:
	m.G0 = d + 48
	return h
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	O = j
	P = j
	goto w
d:
	K = e
	L = b - l1
	N = -3
	goto v
g:
	if uint32(s) <= uint32(b) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	G = b
	H = 1
	goto u
h:
	u = 3
	goto i
j:
	f = 2
	goto k
l:
	v = 15
	goto m
n:
	w = 31
	goto o
c:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	D = 16
	W = Fn27984(m, d+D, D, 8431415, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	n = d + 16
	goto r
s:
	base.MemoryCopy(m, E, n, g)
	goto t
}
func Fn12672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn28022(m, l1)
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
	L = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Q = *(*int32)(unsafe.Add(a, _consts[46]))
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
	S = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn14391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn14419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn14922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14384(m, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	g = -2
	d = Fn14386(m, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b = Fn14386(m, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if b == 0 {
		f = g
		goto b
	}
	aV = Fn14411(m, d, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		f = g
		goto b
	}
	aX = Fn14411(m, b, l1)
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
	bs = Fn14488(m, b, b, h)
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
	bE = Fn14488(m, c, c, i)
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
	bS = Fn14451(m, e, e, c, l2)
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
	bx = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[48])))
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
	bJ = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[48])))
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
func Fn15005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, c, P, l, Q, u, v, R, w, n, x, S, y, z, o, p int32
	var T, U, V, W, X, g, A, q, B, Y, C, D, d, Z, E, F int32
	var G, aa, r, e, s, h, ab, ac, ad, b, ae, af, H, ag, ah, ai int32
	var I, aj, ak, al, f, am, an, J, K, ao, ap, aq, ar, as, t, at int32
	var au, i, j, av, L, aw, ax, N, ay, az, aA, aB, k int32
	_ = ap
	O = m.G0
	c = O - 16
	m.G0 = c
	if l0 == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = P
j:
	if l0 == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = Q
l:
	v = Fn14982(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto d
	}
	n = l1
	x = w
m:
	S = Fn28015(m, 8809701, x)
	a = m.M
	if S == 0 {
		goto n
	}
	y = n + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		n = y
		x = z
		goto m
	}
d:
	o = 0
o:
	if o != 0 {
		goto p
	}
q:
	g = 0
	if l1 == g {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto e
	}
	q = l1
	B = A
r:
	Y = Fn28015(m, 8872158, B)
	a = m.M
	if Y == 0 {
		goto s
	}
	C = q + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		q = C
		B = D
		goto r
	}
e:
	d = 0
t:
	if d == 0 {
		k = g
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z != 5 {
		k = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if G == 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	r = aa
v:
	if 0 < r {
		goto w
	}
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = Fn15530(m, aj, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if v == an {
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J != 0 {
		goto y
	}
	K = 135
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ao = *(*int32)(unsafe.Add(a, uint32(l)+56))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, F, E, 9772, c+4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = f
	j = ar
A:
	if j == 0 {
		goto B
	}
	L = Fn15515(m, i, j)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if L != 0 {
		N = L
		goto C
	}
	Fn15534(m, i, j)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
D:
	N = 0
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(ay))) = N
	Fn15528(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	k = base.B2i32(aB != 0)
b:
	m.G0 = c + 16
	return k
i:
	l = 0
	goto j
k:
	u = 0
	goto l
a:
	return 0
n:
	o = n
	goto o
p:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	T = Fn15991(m, o, c+4, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		k = p
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Fn15908(m, V, 8974262, 100)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = X
	goto q
s:
	d = q
	goto t
g:
	at = Fn15536(m, t, F, E)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = t
	j = at
	goto A
E:
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + 1
	if b == 0 {
		goto f
	}
	t = b
	goto g
u:
	r = -1
	goto v
w:
	e = g
F:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = 0
	if s == h {
		b = h
		goto c
	}
	if e < 0 {
		b = h
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab <= e {
		b = h
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+e<<2)))
	b = ad
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v != ae {
		goto h
	}
	if b != 0 {
		goto G
	}
	H = 0
H:
	if H == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ah = Fn15531(m, b, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto E
	}
h:
	I = e + 1
	if r != I {
		e = I
		goto F
	}
	goto x
G:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	H = base.B2i32(af != 0)
	goto H
y:
	K = J
	goto z
B:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(av)+52)) = 1
	goto D
}
func Fn15845(m *base.Module, l0 int32) {
	a := m.M
	var t, u, h, e, b, v, i, j, w, f, x, k, y, g, l, z int32
	var c, A, B, C, D, n, o, E, F, p, G, q, H, r, I, d int32
	var J, K, L, N, O, P, Q, R, S, s, T, U, V, W, X, Y int32
	if l0 != 0 {
		goto f
	}
g:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == 0 {
		goto h
	}
i:
	u = m.G0
	h = 16
	e = u - h
	m.G0 = e
	b = Fn15906(m, h, 8986696, 316)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if b == 0 {
		d = 0
		goto b
	}
	i = b + 4
	j = Fn15812(m, 16, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto c
	}
	f = Fn15810(m, 16, 64, 8986696, 166)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	if f != 0 {
		g = f
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn15908(m, b, 8986696, 323)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = k
b:
	m.G0 = e + 16
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	if K != 0 {
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn16110(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn16103(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d != 0 {
		goto l
	}
	Fn15844(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	Fn15908(m, l0, 8986696, 385)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto i
a:
	return
c:
	l = 0
	base.MemoryFill(m, g, l, int32(1024))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == l {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 16
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	r = H
n:
	Fn15844(m, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 1
	goto b
m:
	c = Fn16105(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	n = l0 + 36
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 16
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F != 0 {
		r = o
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 10099
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	d = q
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, B, 8986696, 332)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, b, 8986696, 333)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn16104(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn15908(m, T, 8986696, 380)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15908(m, V, 8986696, 381)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn15906(m, 28, 8983286, 213)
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
	e = Fn15811(m, j, 4, 8983286, 72)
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
	Fn15908(m, e, 8983286, 478)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15908(m, b, 8983286, 479)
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
func Fn16980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, i, l, ac, j, ad, G, ae, k, af, ag, H, c, d, ah, n int32
	var ai, aj, ak, x, al, am, an, I, J, ao, K, ap, aq, ar, as, e int32
	var L, y, o, at, au, av, p, N, O, aw, ax, ay, P, z, q, az int32
	var aA, aB, r, Q, R, aC, aD, aE, f, g, aF, s, aG, aH, aI, A int32
	var aJ, aK, aL, S, T, aM, U, aN, aO, aP, aQ, h, B, C, t, aR int32
	var aS, aT, u, V, aU, aV, aW, D, E, v, aX, aY, aZ, w, W, a0 int32
	var a1, a2, b int32
	var X, a3, a4, a5, Y, a6, a7, Z, F, a8, aa int64
	_, _ = ad, af
	ab = m.G0
	i = ab - 16
	m.G0 = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if G&2 != 0 {
		goto n
	}
	ae = m.G0
	k = ae - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	Y = 1000000000
	af = Fn27780(m, 0, Y, k+8)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	a7 = base.I64_div_u_s(a6, Y)
	m.G0 = k + 16
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Z = a7
	H = ag
o:
	if H&2097152 != 0 {
		goto d
	}
	F = Z
p:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = 0
	ah = m.G0
	n = ah - 48
	m.G0 = n
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ai - 23 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		e = d
	}
b:
	m.G0 = n + 48
	if e == 0 {
		goto s
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(i)))
	if a8 <= F {
		goto j
	}
	P = 0
	if l2 < P {
		b = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	if l1 == 0 {
		goto t
	}
	Q = l1
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Q
	R = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, R, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	if aD == 0 {
		b = R
		goto a
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = 0
	aF = m.G0
	s = aF - 48
	m.G0 = s
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch aG - 23 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		h = g
	}
c:
	m.G0 = s + 48
	if h == 0 {
		goto x
	}
	aa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if aa == 253402300799 {
		goto d
	}
	if F <= aa {
		goto d
	}
	D = 0
	if l2 < D {
		b = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	if l1 == 0 {
		goto y
	}
	W = l1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = W
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	if a1 == 0 {
		b = D
		goto a
	}
d:
	b = 1
a:
	m.G0 = i + 16
	return b
m:
	ac = m.G0
	j = ac - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	X = 1000000000
	ad = Fn27780(m, 0, X, j+8)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	a4 = base.I64_div_u_s(a3, X)
	m.G0 = j + 16
	F = a4
	goto p
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	Z = a5
	H = G
	goto o
k:
	x = d
A:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+x))))
	an = Fn15866(m, am)
	a = m.M
	if an == 0 {
		e = d
		goto b
	}
	I = 1
	J = x + I
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ao - I
	if J < K {
		x = J
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+K))))
	if aq != 90 {
		e = d
		goto b
	}
	ar = Fn14591(m, c, n)
	a = m.M
	if ar == 0 {
		e = d
		goto b
	}
	as = Fn14580(m, n, i)
	a = m.M
	e = base.B2i32(as != 0)
	goto b
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 15 {
		e = d
		goto b
	}
	goto k
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj == 13 {
		goto k
	}
	e = d
	goto b
s:
	L = 0
	if l2 < L {
		b = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	if l1 == 0 {
		goto B
	}
	N = l1
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 13
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = N
	O = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, O, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	if ax != 0 {
		goto j
	}
	b = O
	goto a
B:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = 0
	if y == o {
		p = o
		goto f
	}
	if l2 < 0 {
		p = o
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at <= l2 {
		p = o
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au+l2<<2)))
	p = av
f:
	N = p
	goto C
e:
	return 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	q = 0
	if z == q {
		r = q
		goto g
	}
	if l2 < 0 {
		r = q
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if az <= l2 {
		r = q
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+l2<<2)))
	r = aB
g:
	Q = r
	goto u
l:
	A = g
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+A))))
	aL = Fn15866(m, aK)
	a = m.M
	if aL == 0 {
		h = g
		goto c
	}
	S = 1
	T = A + S
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	U = aM - S
	if T < U {
		A = T
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+U))))
	if aO != 90 {
		h = g
		goto c
	}
	aP = Fn14591(m, f, s)
	a = m.M
	if aP == 0 {
		h = g
		goto c
	}
	aQ = Fn14580(m, s, i+8)
	a = m.M
	h = base.B2i32(aQ != 0)
	goto c
w:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI != 15 {
		h = g
		goto c
	}
	goto l
v:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if aH == 13 {
		goto l
	}
	h = g
	goto c
x:
	B = 0
	if l2 < B {
		b = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	if l1 == 0 {
		goto E
	}
	V = l1
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = V
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	if aV != 0 {
		goto d
	}
	b = B
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	t = 0
	if C == t {
		u = t
		goto h
	}
	if l2 < 0 {
		u = t
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR <= l2 {
		u = t
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+l2<<2)))
	u = aT
h:
	V = u
	goto F
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = 0
	if E == v {
		w = v
		goto i
	}
	if l2 < 0 {
		w = v
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX <= l2 {
		w = v
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+l2<<2)))
	w = aZ
i:
	W = w
	goto z
}
func Fn17063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn16511(m)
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
	T = Fn16524(m, o, e)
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
	p = Fn14187(m, b+12, 0, 23566952, A, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn14501(m, aa, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto p
	}
	Fn15026(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn15027(m, 8986585, 271, 8865454)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 13, 524295, B, B)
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
	Fn16527(m, k, 10761)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10760
	goto g
p:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	C = -1
	ak = Fn14187(m, b+12, b+8, 23566952, C, C)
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
	Fn16527(m, q, 10761)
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
	an = Fn17060(m, c)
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
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8986585, 282, 8865454)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 13, 524303, z, z)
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
	f = Fn16511(m)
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
	P = Fn16524(m, d, f)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 10759
	goto y
z:
	Fn16515(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 10760
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 10760
	goto w
t:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	base.MemoryCopy(m, ap, aq, h)
	goto u
}
func Fn17243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, l, d, e, q, n, f, g, r, s, i, t, j, u int64
	var o, k, v, w, p, x int64
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b
	l = 63
	d = 1
	e = b<<(uint(l)%64) | int64(uint64(c)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = c ^ e
	q = int64(uint64(b) >> (uint(d) % 64))
	n = -2233785415175766016
	f = q ^ (h-c&d)&n
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = f
	g = q<<(uint(l)%64) | int64(uint64(e)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = b ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = c ^ g
	r = g ^ e
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = r
	s = int64(uint64(f) >> (uint(d) % 64))
	i = s ^ (h-e&d)&n
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = c ^ r
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = b ^ i
	t = f ^ i
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = t
	j = s<<(uint(l)%64) | int64(uint64(g)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = b ^ t
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = c ^ j
	u = j ^ e
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = u
	o = g ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = o
	k = (h-g&d)&n ^ int64(uint64(i)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = c ^ u
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = c ^ o
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = k ^ b
	v = o ^ e
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = v
	w = k ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = w
	p = k ^ i
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = c ^ v
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = b ^ w
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b ^ p
	x = p ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = x ^ b
	return
}
func Fn17307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn17286(m, f)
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
	dF = Fn17226(m, l1, G, bD)
	a = m.M
	bE = 0
	base.MemoryFill(m, f, bE, int32(152))
	bF = 5
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bF
	bG = Fn15810(m, bF, 16, 8989451, 158)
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
	aZ = 23603104
o:
	F = aj + d
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = 1020
	du = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>22)&a0)+uint32(_consts[49]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>14)&a0)+uint32(_consts[50]))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T)>>6)&a0)+uint32(_consts[51]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(T&255<<2)+uint32(_consts[52]))))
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
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(U&255<<2)+uint32(_consts[49]))))
	dz = *(*int32)(unsafe.Add(a, uint32(F+208)))
	a4 = 1020
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>22)&a4)+uint32(_consts[50]))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>14)&a4)+uint32(_consts[51]))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>6)&a4)+uint32(_consts[52]))))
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
	aM = 23603104
p:
	Q = d + aL
	dg = *(*int32)(unsafe.Add(a, uint32(aM)))
	V = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	aN = 1020
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>14)&aN)+uint32(_consts[50]))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>6)&aN)+uint32(_consts[51]))))
	bf = 16
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(V&255<<2)+uint32(_consts[52]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>22)&aN)+uint32(_consts[49]))))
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
	aR = 23603104
q:
	R = ah + d
	dn = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = 1020
	do = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>22)&aS)+uint32(_consts[49]))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>14)&aS)+uint32(_consts[50]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S)>>6)&aS)+uint32(_consts[51]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(S&255<<2)+uint32(_consts[52]))))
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
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 10979
	*(*int32)(unsafe.Add(a, uint32(f))) = 10919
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
	dN = *(*int32)(unsafe.Add(a, uint32(Y&am<<(uint(an)%32))+uint32(_consts[53])))
	ao = 6
	C = 1020
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(ao)%32))&C)+uint32(_consts[54])))
	ap = 14
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(ap)%32))&C)+uint32(_consts[49])))
	aq = 22
	dQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(aq)%32))&C)+uint32(_consts[55])))
	K = dM ^ (dN ^ (dO ^ (dP ^ dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(H+24)))
	dS = *(*int32)(unsafe.Add(a, uint32(Z&am<<(uint(an)%32))+uint32(_consts[53])))
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(ao)%32))&C)+uint32(_consts[54])))
	dU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(ap)%32))&C)+uint32(_consts[49])))
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(aq)%32))&C)+uint32(_consts[55])))
	L = dR ^ (dS ^ (dT ^ (dU ^ dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(H+20)))
	dX = *(*int32)(unsafe.Add(a, uint32(X&am<<(uint(an)%32))+uint32(_consts[53])))
	dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(ao)%32))&C)+uint32(_consts[54])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ap)%32))&C)+uint32(_consts[49])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(aq)%32))&C)+uint32(_consts[55])))
	N = dW ^ (dX ^ (dY ^ (dZ ^ d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	d2 = *(*int32)(unsafe.Add(a, uint32(W&am<<(uint(an)%32))+uint32(_consts[53])))
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(ao)%32))&C)+uint32(_consts[54])))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(ap)%32))&C)+uint32(_consts[49])))
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(aq)%32))&C)+uint32(_consts[55])))
	O = d1 ^ (d2 ^ (d3 ^ (d4 ^ d5)))
	if a9 == 0 {
		aw = d + bI<<5
		eq = *(*int32)(unsafe.Add(a, uint32(aw)))
		ax = 255
		ay = 2
		er = int32(*(*uint8)(unsafe.Add(a, uint32(K&ax<<(uint(ay)%32))+uint32(_consts[49]))))
		az = 14
		E = 1020
		es = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(az)%32))&E)+uint32(_consts[51]))))
		P = 16
		aA = 22
		et = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(aA)%32))&E)+uint32(_consts[50]))))
		aB = 24
		aC = 6
		eu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(aC)%32))&E)+uint32(_consts[52]))))
		B = 8
		ba = eq ^ (er | (es<<(uint(P)%32) | et<<(uint(aB)%32) | eu<<(uint(B)%32)))
		aD = -16711936
		*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((ba^base.I32_rotr(ba, P))&aD)>>(uint(B)%32)) ^ base.I32_rotr(ba, B)
		ev = *(*int32)(unsafe.Add(a, uint32(aw+4)))
		ew = int32(*(*uint8)(unsafe.Add(a, uint32(O&ax<<(uint(ay)%32))+uint32(_consts[49]))))
		ex = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(az)%32))&E)+uint32(_consts[51]))))
		ey = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(aA)%32))&E)+uint32(_consts[50]))))
		ez = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(aC)%32))&E)+uint32(_consts[52]))))
		bb = ev ^ (ew | (ex<<(uint(P)%32) | ey<<(uint(aB)%32) | ez<<(uint(B)%32)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((bb^base.I32_rotr(bb, P))&aD)>>(uint(B)%32)) ^ base.I32_rotr(bb, B)
		eA = *(*int32)(unsafe.Add(a, uint32(aw+B)))
		eB = int32(*(*uint8)(unsafe.Add(a, uint32(N&ax<<(uint(ay)%32))+uint32(_consts[49]))))
		eC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(az)%32))&E)+uint32(_consts[51]))))
		eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(aA)%32))&E)+uint32(_consts[50]))))
		eE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(aC)%32))&E)+uint32(_consts[52]))))
		bc = eA ^ (eB | (eC<<(uint(P)%32) | eD<<(uint(aB)%32) | eE<<(uint(B)%32)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((bc^base.I32_rotr(bc, P))&aD)>>(uint(B)%32)) ^ base.I32_rotr(bc, B)
		eF = *(*int32)(unsafe.Add(a, uint32(aw+12)))
		eG = int32(*(*uint8)(unsafe.Add(a, uint32(L&ax<<(uint(ay)%32))+uint32(_consts[49]))))
		eH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(az)%32))&E)+uint32(_consts[51]))))
		eI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(aA)%32))&E)+uint32(_consts[50]))))
		eJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(aC)%32))&E)+uint32(_consts[52]))))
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
	d7 = *(*int32)(unsafe.Add(a, uint32(L&ar<<(uint(as)%32))+uint32(_consts[53])))
	at = 6
	D = 1020
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(at)%32))&D)+uint32(_consts[54])))
	au = 14
	d9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(au)%32))&D)+uint32(_consts[49])))
	av = 22
	ea = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(av)%32))&D)+uint32(_consts[55])))
	eb = *(*int32)(unsafe.Add(a, uint32(H+40)))
	ec = *(*int32)(unsafe.Add(a, uint32(N&ar<<(uint(as)%32))+uint32(_consts[53])))
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(at)%32))&D)+uint32(_consts[54])))
	ee = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(au)%32))&D)+uint32(_consts[49])))
	ef = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(av)%32))&D)+uint32(_consts[55])))
	eg = *(*int32)(unsafe.Add(a, uint32(H+36)))
	eh = *(*int32)(unsafe.Add(a, uint32(O&ar<<(uint(as)%32))+uint32(_consts[53])))
	ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(at)%32))&D)+uint32(_consts[54])))
	ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(au)%32))&D)+uint32(_consts[49])))
	ek = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(av)%32))&D)+uint32(_consts[55])))
	bJ = H + 32
	el = *(*int32)(unsafe.Add(a, uint32(bJ)))
	em = *(*int32)(unsafe.Add(a, uint32(K&ar<<(uint(as)%32))+uint32(_consts[53])))
	en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(at)%32))&D)+uint32(_consts[54])))
	eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(au)%32))&D)+uint32(_consts[49])))
	ep = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(av)%32))&D)+uint32(_consts[55])))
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
func Fn17724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, c, G, H, d, e, j, t, f, g, k, h, u, v, l int32
	var w, n, x, o, y, p, z, q, A, r, B, s, i, C, D, I int32
	var E int32
	F = m.G0
	b = F - 16
	m.G0 = b
	c = 0
a:
	G = Fn15934(m, l1, 9, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto c
	}
	d = 131072
	e = l0 + c
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	t = d - j
	f = 8511490
	g = 31
	k = t & (j - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	h = -1
	u = k ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = 4
	l = *(*int32)(unsafe.Add(a, uint32(e+v)))
	w = d - l
	n = w & (l - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	x = n ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = d - o
	p = y & (o - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	z = p ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	A = d - q
	r = A & (q - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	B = r ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = 8511489
	C = w&x | n&(i-l)
	*(*int32)(unsafe.Add(a, uint32(s))) = t&u | k&(i-j) | C<<18
	D = A&B | r&(i-q)
	I = int32(uint32(D) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = (y&z|p&(i-o))<<(uint(v)%32) | int32(uint32(C)>>14) | D<<22
	if uint32(c) < 1008 {
		c = c + 16
		goto a
	}
	E = 1
d:
	m.G0 = b + 16
	return E
c:
	E = 0
	goto d
b:
	return 0
}
func Fn17736(m *base.Module, l0 int32) {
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
					K = int64(*(*uint32)(unsafe.Add(a, uint32(d<<(uint(t)%32)+23643344+j<<2))))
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
func Fn19138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, c, B, q, k, r, C, b, s, l, t, e, u, f, D, E int32
	var F, G, H, I, n, g, J, K, L, v, w, N, x, y, z, h int32
	var A, i, O, P, Q, R, S, T, o, j, U, V, W, X, Y, Z int32
	var aa, d int32
	p = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if B == -1 {
		d = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 0
	if q == k {
		b = k
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		b = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b = C
c:
	if b == 0 {
		d = p
		goto b
	}
	if l2 != 0 {
		goto f
	}
g:
	s = 1
	if l1 == 0 {
		d = s
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if l == b {
		goto h
	}
	v = c + 100
	w = v + l
	N = 128
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(N)
	x = b - l
	if x < 2 {
		goto d
	}
	y = x - 1
	if y == 0 {
		goto d
	}
	base.MemoryFill(m, w+1, int32(0), y)
d:
	if b <= 0 {
		goto a
	}
	z = 0
	if b != 1 {
		goto i
	}
	j = z
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+36+j))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j+v))))
	W = U ^ V
	*(*uint8)(unsafe.Add(a, uint32(l1+j))) = uint8(W)
a:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = Fn15171(m, X, l1, l1, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	if 0 < Y {
		d = s
		goto b
	}
	Fn15911(m, l1, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	d = 0
b:
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	goto g
h:
	if b <= 0 {
		goto a
	}
	t = 0
	if b != 1 {
		goto k
	}
	g = t
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+100+g))))
	L = J ^ K
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(L)
	goto a
k:
	e = t
m:
	u = l1 + e
	f = e + c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+100))))
	F = D ^ E
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+101))))
	I = G ^ H
	*(*uint8)(unsafe.Add(a, uint32(u+1))) = uint8(I)
	n = e + 2
	if b&2147483646 != n {
		e = n
		goto m
	}
	if b&1 == 0 {
		goto a
	}
	g = n
	goto l
i:
	h = z
n:
	A = l1 + h
	i = h + c
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+36))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+100))))
	Q = O ^ P
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+37))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+101))))
	T = R ^ S
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(T)
	o = h + 2
	if b&2147483646 != o {
		h = o
		goto n
	}
	if b&1 == 0 {
		goto a
	}
	j = o
	goto j
e:
	return 0
}
func Fn19434(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn15942(m, b+4, v, 256)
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
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8984867, 312, 8473847)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 57, 786691, D, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15439(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	Fn15955(m, b+4)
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
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8984867, 277, 8473847)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 114, r, r)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = e
		goto b
	}
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8984867, 282, 8473847)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 786691, t, t)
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
	Fn15955(m, b+4)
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
	Fn15955(m, b+4)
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
	ac = Fn15947(m, b+4)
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
	W = Fn18739(m, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		j = y
		goto f
	}
	Y = Fn18734(m, i, -1, 23761819, 5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		j = y
		goto f
	}
	aa = Fn18740(m, i)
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
	Q = Fn18739(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		h = x
		goto g
	}
	S = Fn18734(m, g, -1, 23761814, 5)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		h = x
		goto g
	}
	U = Fn18740(m, g)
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
func Fn20006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, q, i, r, g, h, s, f, j, k, l, c, t, u, v int32
	var w, x, y, n, z, A, o, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, p, T, U, V, W, d int32
	_, _, _, _, _, _ = v, x, z, F, L, O
	e = l2
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = i - r
	if e == g {
		goto e
	}
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if s&2 != 0 {
		d = 8
		goto a
	}
	if g < e {
		goto g
	}
	f = g
h:
	if 65024 < uint32(l1-512) {
		goto b
	}
	if (l1+131071)&l1 != 0 {
		goto b
	}
	if 32 < f {
		goto i
	}
	j = l1
j:
	if l1 == 512 {
		goto k
	}
	k = l1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto b
	}
	c = l - 4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	t = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(c) < uint32(t) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(u) <= uint32(c) {
		goto d
	}
	v = 25704872
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, _consts[58])) = c
	x = 25704420
	y = *(*int32)(unsafe.Add(a, _consts[59]))
	n = 1
	*(*int32)(unsafe.Add(a, _consts[59])) = y - n
	z = 25704876
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	o = A + n
	*(*int32)(unsafe.Add(a, _consts[60])) = o
	B = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = base.B2i32(o < B)
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	p = Fn20184(m, S, b+36, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U - f&65535
	if l3 == 0 {
		d = p
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	W = V | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(W)
	d = p
a:
	return d
e:
	h = 0
	if l1 == h {
		d = h
		goto a
	}
	if l1 == i {
		d = h
		goto a
	}
	goto f
g:
	f = e
	goto h
i:
	j = 1024
	goto j
k:
	k = j
	goto l
d:
	C = *(*int32)(unsafe.Add(a, _consts[63]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = 25704424
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = G - D
	H = *(*int32)(unsafe.Add(a, _consts[65]))
	if H != 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto m
	}
c:
	return 0
n:
	I = *(*int32)(unsafe.Add(a, _consts[63]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = 25704416
	N = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = N - J
	O = 25704452
	P = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = P - 1
	goto o
}
func Fn20040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, s, j, b, k, l, t, n, u, v, w, x, y, z, A int32
	var e, o, B, p, c, g, C, D, E, F, G, H, I, J, K, L int32
	var N, O, q, h, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var r, d int32
	_, _, _, _ = G, I, T, V
	f = 0
	if l0 == f {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		d = f
		goto b
	}
	b = j
e:
	if l2 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if k&1 != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch l {
	case 0, 2:
		goto f
	default:
	}
d:
	Fn20280(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		b = r
		goto e
	}
	d = 0
b:
	return d
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	Z = 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto d
f:
	if k&64 != 0 {
		goto i
	}
	if l == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
k:
	n = Fn20279(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	A = z & 241
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	e = n
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		d = e
		goto b
	}
	c = p
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	N = 4
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn20280(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		c = q
		goto n
	}
	d = e
	goto b
i:
	e = 2835
	goto m
j:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	goto k
a:
	return 0
l:
	Fn20280(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	y = x & 241
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	goto d
o:
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	if C != 0 {
		goto q
	}
r:
	K = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[K].(func(*base.Module, int32))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
q:
	D = *(*int32)(unsafe.Add(a, _consts[63]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25704416
	H = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = H - E
	I = 25704452
	J = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = J - 1
	goto r
g:
	P = *(*int32)(unsafe.Add(a, _consts[65]))
	if P != 0 {
		goto s
	}
t:
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[X].(func(*base.Module, int32))(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
s:
	Q = *(*int32)(unsafe.Add(a, _consts[63]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25704416
	U = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = U - R
	V = 25704452
	W = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = W - 1
	goto t
}
func Fn20445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn20523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, t, g, i, n, u, v, w, x, c, y, z, A, B, o, C int32
	var b, D, p, E, j, F, q, r, k, G, s, H, l, I, J, d int32
	var e, f int64
	_ = v
	h = l1
	t = m.G0
	g = t - 16
	m.G0 = g
	i = l2
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 2 <= uint32(n-173) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	i = u
	goto d
a:
	m.G0 = g + 16
	return d
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19943(m, C, 52)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if b != 0 {
		goto g
	}
	l = 0
	if l2 == l {
		d = l
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19924(m, I, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = l
	goto a
h:
	v = Fn20582(m, l0, 14129, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19943(m, x, 52)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c == 0 {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	z = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(z)
	A = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	B = base.B2i32(h == 52)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if h == 52 {
		goto j
	}
	o = 545261568
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	d = c
	goto a
e:
	switch n - 118 {
	case 0, 36, 37, 38:
	default:
		goto f
	}
	goto h
b:
	return 0
i:
	d = 0
	goto a
j:
	o = 276826112
	goto k
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	E = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(E)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l2 == p {
		k = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F & 4194824
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if q <= 0 {
		k = j
		goto c
	}
	r = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	k = r
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(G)+132))
	if k <= s {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	Fn19984(m, l0, 9244169, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = b
	goto a
}
func Fn20615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, i, e, f, g int32
	if l1 == 1 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
		if b == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			c = h + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
			return c
		}
		d = b - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(d)
		i = *(*int32)(unsafe.Add(a, uint32(l0+d&255<<2)+136))
		return i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 <= e {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e - l1
		f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f + l1
		return f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g + l1
	return g + 1
}
func Fn21100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn21065(m, l0, 10, c+4, k)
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
	z = Fn20093(m, b, n, l1, -1, 0, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
	D = Fn20092(m, b, 1)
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
	I = Fn19972(m, b)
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
	o = Fn19982(m, b)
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
	S = Fn19983(m, h, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
e:
	U = Fn20092(m, b, 0)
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
	s = Fn20111(m, Y, Z, aa, 8723715, 10, r, c+j)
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
	ac = Fn20136(m, t, c+12, 4, 0, 14066)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = Fn20134(m, t)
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
	K = Fn19972(m, b)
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
	B = Fn20098(m, b, 2, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
g:
	Fn19987(m, f+40, v)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
j:
	Fn19981(m, h, b)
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
func Fn21274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, q, b, g, r, s, t, u, v, w, x, y, z, A int32
	var B, c, C, D, E, F, j, h, G, H, I, J, d, K, L, N int32
	var O, P, e, f, Q, R, S int32
	var k, T, l, i int64
	if l2 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(q)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	switch s {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	switch l2 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if g != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	l = T & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if K&144 != 0 {
		goto j
	}
	N = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn20062(m, l1, n, o, 1, -1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return 0
	}
b:
	return 0
a:
	return 0
c:
	i = *(*int64)(unsafe.Add(a, uint32(e)))
	if i <= 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if Q&144 != 0 {
		goto k
	}
	S = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(f))) = i
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = O + P<<3
	goto c
g:
	if l2 == 1 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = A
	goto c
f:
	switch l2 - 1 {
	case 0:
		goto n
	case 1:
		goto l
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = x + y<<3
	goto c
n:
	if g == 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<2)))
	Fn20062(m, l1, v, -1, 1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = z
	goto c
i:
	switch g {
	case 0:
		goto o
	default:
		goto a
	case 2:
		goto p
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int64)(unsafe.Add(a, uint32(B)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if C&144 == 0 {
		E = 4
		*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(E)
		*(*int64)(unsafe.Add(a, uint32(c))) = k
		return 0
	}
	Fn19987(m, c, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G <= h {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H+h<<2)))
	Fn20062(m, l1, I, -1, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	return 0
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j < 0 {
		goto a
	}
	h = j
	goto d
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = F & 2147483647
	goto d
j:
	Fn19987(m, d, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	return 0
k:
	Fn19987(m, f, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	return 0
}
func Fn21288(m *base.Module, l0 int32) {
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
	o = Fn20134(m, n)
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
	C = Fn19978(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	F = Fn19978(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	I = Fn19978(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	L = Fn19978(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	P = Fn19978(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	S = Fn19978(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	V = Fn19978(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Y = Fn19978(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ab = Fn19978(m, aa)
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
	an = *(*int32)(unsafe.Add(a, _consts[65]))
	if an != 0 {
		goto h
	}
i:
	av = *(*int32)(unsafe.Add(a, _consts[66]))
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
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	if r != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, _consts[66]))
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
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25704416
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = w - t
	x = 25704452
	y = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = y - 1
	goto o
f:
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
	if ad != 0 {
		goto p
	}
q:
	al = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[al].(func(*base.Module, int32))(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto g
p:
	ae = *(*int32)(unsafe.Add(a, _consts[63]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25704416
	ai = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = ai - af
	aj = 25704452
	ak = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ak - 1
	goto q
h:
	ao = *(*int32)(unsafe.Add(a, _consts[63]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 25704416
	as = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = as - ap
	at = 25704452
	au = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = au - 1
	goto i
}
func Fn21645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, x, y, i, z, A, d, B, C, j, h, k, l, D, n, b int32
	var o, E, p, F, q, r, G, s, H, c, t, u, v, e int32
	var f, w int64
	g = 43
	if l0 == 0 {
		e = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 4 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto g
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0
	if l1 == d {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if D != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 14695
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	if l2 != 0 {
		goto m
	}
	v = 14697
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
c:
	e = 0
b:
	return e
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y == l1 {
		goto c
	}
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[i].(func(*base.Module, int32))(m, z)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto h
	}
o:
	return 0
i:
	h = j
p:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k != 0 {
		goto q
	}
r:
	if l1 == h {
		e = g
		goto b
	}
	goto j
q:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		h = l
		goto p
	}
	goto r
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto s
	}
	b = n
	o = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = E << 1 & 4
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(F) <= uint32(p) {
		goto d
	}
	q = 2
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		c = q
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = m.T0[r].(func(*base.Module, int32, int64, int32) int32)(m, G, 0, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto o
	}
	switch s + 1 {
	case 0:
		c = q
		goto a
	case 1:
		goto d
	case 2, 3:
		goto u
	default:
	}
	c = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != 0 {
		b = t
		o = c
		goto t
	}
	if c != 0 {
		return 65
	}
s:
	u = l1 - -64
	w = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(u))) = w
	goto l
d:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	c = o
	goto a
u:
	c = s
	goto a
m:
	v = 14696
	goto n
}
func Fn21798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, q, d, h, e, r, s, f, i, c, t, u, j, v, w int32
	var x, y, k, z, A, B, C, D, E, F, G, H, I, l, J, K int32
	var n, L, o, N, O, P, Q, R, S, g int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+440)))
	if q&32 == 0 {
		goto e
	}
	d = 0
	if l2 == d {
		c = d
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+192))
	if h == 0 {
		c = d
		goto d
	}
	e = h
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	f = int32(uint32(s&8) >> 3)
	if f != 0 {
		c = f
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != 0 {
		e = i
		goto h
	}
	c = f
d:
	if c != 0 {
		goto e
	}
	Fn21514(m, l0, 8752910, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 8
f:
	m.G0 = b + 48
	return g
e:
	if l0 != 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	*(*int32)(unsafe.Add(a, uint32(l2)+440)) = F & -513
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn21362(m, l0, G, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = I & -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9018038
	l = Fn21784(m, l0, l1, 8580673, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = K + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if n == 32 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if L&8 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	if P <= 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9018038
	Q = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn21526(m, l0, 9006936, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = 32
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(S)
	g = 0
	goto f
a:
	return 0
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if u&8 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if j != 0 {
		goto l
	}
m:
	Fn21517(m, l0, 9017941, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	*(*int32)(unsafe.Add(a, uint32(l2)+440)) = x & -513
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if y&8 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	if B <= 0 {
		goto c
	}
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn21526(m, l0, 8655126, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v <= 0 {
		goto g
	}
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z <= 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < A {
		goto o
	}
	goto c
j:
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if N <= 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < O {
		goto k
	}
	goto b
	goto b
}
func Fn22097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn28022(m, f)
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
	P = Fn28022(m, h)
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
	Fn21519(m, l1, l0, 8997709, 0)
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
	Fn21519(m, l1, l0, 8995735, 0)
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
	Z = Fn28022(m, o)
	a = m.M
	E = o
	F = Z
q:
	G = Fn22136(m, l1, d, E, F)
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
	Fn21517(m, l1, 9266177, e)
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
func Fn22789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = 23816652
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1<<2+t)))
	v = 999999981 - b
	if uint32(u) < uint32(v) {
		goto q
	}
	f = v
r:
	w = f + i
	x = Fn28044(m, w)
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
	t = 23816660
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
	z = Fn28044(m, y)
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
func Fn23203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var b, f, e, g, h, d, c, i, j, D, k, l int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	if l2 != 0 {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+116)))
	if n != 0 {
		b = 0
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+117)))
	if o != 0 {
		b = 1
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+118)))
	if p != 0 {
		b = 2
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+119)))
	if q != 0 {
		b = 3
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if r != 0 {
		b = 4
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+121)))
	if s != 0 {
		b = 5
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+122)))
	if t != 0 {
		b = 6
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+123)))
	if u != 0 {
		b = 7
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	if v != 0 {
		b = 8
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+125)))
	if w != 0 {
		b = 9
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+126)))
	if x != 0 {
		b = 10
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+127)))
	if y != 0 {
		b = 11
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+128)))
	if z != 0 {
		b = 12
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+129)))
	if A != 0 {
		b = 13
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+130)))
	if B != 0 {
		b = 14
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+131)))
	if C == 0 {
		goto f
	}
	b = 15
a:
	f = l1 + 100
	e = int32(*(*int8)(unsafe.Add(a, uint32(b+f))))
	if uint32(e-65) < 26 {
		goto g
	}
	if 25 < uint32(e-97) {
		goto h
	}
	g = -280
i:
	h = *(*int32)(unsafe.Add(a, uint32(g+l0+e&65535<<2)))
	if h != 0 {
		goto j
	}
k:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto e
f:
	return 0
g:
	g = -256
	goto i
h:
	return 0
j:
	d = h
l:
	c = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if l2 != 0 {
		goto m
	}
	N = *(*int64)(unsafe.Add(a, uint32(c)+100))
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int64)(unsafe.Add(a, uint32(c+108)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1+108)))
	if N^O|(P^Q) != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+116))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+116))
	k = 124
	T = *(*int64)(unsafe.Add(a, uint32(c+k)))
	U = *(*int64)(unsafe.Add(a, uint32(l1+k)))
	if R^S|(T^U) != 0 {
		goto b
	}
c:
	return d + 72
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		d = l
		goto l
	}
	goto k
m:
	E = *(*int64)(unsafe.Add(a, uint32(c)+68))
	F = *(*int64)(unsafe.Add(a, uint32(l1)+68))
	i = 76
	G = *(*int64)(unsafe.Add(a, uint32(c+i)))
	H = *(*int64)(unsafe.Add(a, uint32(l1+i)))
	if E^F|(G^H) != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(c)+84))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+84))
	j = 92
	K = *(*int64)(unsafe.Add(a, uint32(c+j)))
	L = *(*int64)(unsafe.Add(a, uint32(l1+j)))
	if I^J|(K^L) != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+136)))
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto c
}
func Fn23633(m *base.Module, l0 int32, l1 float64) {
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
	Fn25474(m, y)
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
	Fn23608(m, l0, base.I64_trunc_sat_f64_s(b))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	Fn23606(m, l0)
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
	J = *(*float64)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[71])))
	w = base.F64_mul(s, J)
r:
	p = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_add(w, float64(0.5))))
	if p != 0 {
		goto s
	}
t:
	goto c
m:
	Fn23634(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
d:
	K = *(*float64)(unsafe.Add(a, uint32(23910432-o<<3)))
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
	Fn23608(m, l0, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H - c
	goto t
}
func Fn24062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, x, aH, P, y, aI, Q, aJ, d, R, aK, S, T, aL, z, U int32
	var aM, V, aN, aO, aP, aQ, aR, aS, aT, aU, e, f, aV, A, W, aW int32
	var X, B, aX, aY, aZ, p, Y, Z, aa, ab, a0, a1, a2, a3, g, h int32
	var a4, C, ac, a5, ad, D, a6, a7, a8, q, ae, af, ag, ah, r, E int32
	var ai, a9, aj, ak, al, i, j, ba, F, am, bb, an, G, bc, s, ao int32
	var t, H, ap, bd, aq, be, bf, b, bg, ar, bh, as, at, bi, I, u int32
	var J, au, bj, av, aw, ax, k, l, bk, K, ay, bl, az, L, bm, v int32
	var aA, w, N, aB, bn, aC, bo, bp, c, bq, aD, br, aE, aF, bs, n int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, aG, bC, bD, bE, o int32
	_, _ = aN, bv
	O = 0
	x = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aH != x {
		y = x
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if P&64 != 0 {
		y = x
		goto k
	}
	y = int32(uint32(P&128) >> 7)
k:
	if y == 0 {
		o = O
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	if aI&8 != 0 {
		o = O
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d = Fn24748(m, l1, l0+4, aJ)
	a = m.M
	R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = base.B2i32(S-T == d)
	if R < 0 {
		goto l
	}
	z = R >> 5
m:
	U = aL | base.B2i32(d == z)
	if d != z {
		o = U
		goto e
	}
	if S-T == d {
		o = U
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aM + d
	V = l0 + 240
	aN = Fn24067(m, V, l1, l2, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aP-aQ == 0 {
		goto b
	}
	aR = Fn26027(m, 11)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn24745(m, l1, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto n
	}
	a0 = Fn26027(m, 12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn24745(m, l1, a0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto o
	}
	r = l0 + 312
	E = 0
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if ai&1 != 0 {
		b = E
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aj = base.I32_extend16_s(ai)
	if aj < 0 {
		goto p
	}
	ak = aj >> 5
q:
	if ak == 0 {
		b = E
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al == i {
		b = E
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if F < 0 {
		goto r
	}
	am = F >> 5
s:
	if uint32(am) <= uint32(i) {
		s = 65535
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if F&2 != 0 {
		goto t
	}
	an = bb
u:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1+an))))
	if G&64512 != 55296 {
		s = G
		goto g
	}
	if al <= i+1 {
		s = G
		goto g
	}
	bc = Fn26731(m, j, i)
	a = m.M
	t = bc
v:
	H = Fn26731(m, r, 0)
	a = m.M
	ap = base.B2i32(t == H)
	if t == H {
		b = ap
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bd&1 == 0 {
		b = ap
		goto c
	}
	aq = 1
	be = Fn26106(m, t, aq)
	a = m.M
	bf = Fn26106(m, H, aq)
	a = m.M
	b = base.B2i32(be == bf)
c:
	if b != 0 {
		goto w
	}
	I = 1
	u = l0 + 376
	J = 0
	au = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if au&I != 0 {
		c = J
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	av = base.I32_extend16_s(au)
	if av < 0 {
		goto x
	}
	aw = av >> 5
y:
	if aw == 0 {
		c = J
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax == k {
		c = J
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if K < 0 {
		goto z
	}
	ay = K >> 5
A:
	if uint32(ay) <= uint32(k) {
		v = 65535
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if K&2 != 0 {
		goto B
	}
	az = bl
C:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+az))))
	if L&64512 != 55296 {
		v = L
		goto h
	}
	if ax <= k+1 {
		v = L
		goto h
	}
	bm = Fn26731(m, l, k)
	a = m.M
	w = bm
D:
	N = Fn26731(m, u, 0)
	a = m.M
	aB = base.B2i32(w == N)
	if w == N {
		c = aB
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bn&1 == 0 {
		c = aB
		goto d
	}
	aC = 1
	bo = Fn26106(m, w, aC)
	a = m.M
	bp = Fn26106(m, N, aC)
	a = m.M
	c = base.B2i32(bo == bp)
d:
	if c == 0 {
		n = I
		goto f
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aD = Fn24748(m, l1, u, bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+380)))
	if aE < 0 {
		goto E
	}
	aF = aE >> 5
F:
	if aD != aF {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bs + aD
	n = I
f:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bt-bu == 0 {
		goto b
	}
	bv = Fn24067(m, V, l1, l2, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bx-by == 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = Fn24041(m, l0+68, l1, l2, base.I32_extend8_s(n))
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(bz)
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bB != bD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	o = aG
e:
	return o
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	return 1
l:
	z = aK
	goto m
a:
	return 0
n:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if A < 0 {
		goto H
	}
	W = A >> 5
I:
	if uint32(W) <= uint32(e) {
		p = 65535
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A&2 != 0 {
		goto J
	}
	X = aW
K:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+X))))
	if B&64512 != 55296 {
		p = B
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aX <= e+1 {
		p = B
		goto i
	}
	aY = Fn26731(m, f, e)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = aY
	aa = aZ
L:
	if uint32(Z) < 65536 {
		goto M
	}
	ab = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab + aa
	n = 255
	goto f
i:
	if p&63488 == 55296 {
		goto O
	}
	Y = p
P:
	Z = Y
	aa = e
	goto L
H:
	W = aV
	goto I
J:
	X = f + 6
	goto K
O:
	Y = -1
	goto P
M:
	ab = 1
	goto N
o:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if C < 0 {
		goto Q
	}
	ac = C >> 5
R:
	if uint32(ac) <= uint32(g) {
		q = 65535
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if C&2 != 0 {
		goto S
	}
	ad = a5
T:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+ad))))
	if D&64512 != 55296 {
		q = D
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 <= g+1 {
		q = D
		goto j
	}
	a7 = Fn26731(m, h, g)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = a7
	ag = a8
U:
	if uint32(af) < 65536 {
		goto V
	}
	ah = 2
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah + ag
	n = 1
	goto f
j:
	if q&63488 == 55296 {
		goto X
	}
	ae = q
Y:
	af = ae
	ag = g
	goto U
Q:
	ac = a4
	goto R
S:
	ad = h + 6
	goto T
X:
	ae = -1
	goto Y
V:
	ah = 1
	goto W
p:
	ak = a9
	goto q
g:
	if s&63488 == 55296 {
		goto Z
	}
	ao = s
aa:
	t = ao
	goto v
r:
	am = ba
	goto s
t:
	an = j + 6
	goto u
Z:
	ao = -1
	goto aa
w:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ar = Fn24748(m, l1, r, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l0)+316)))
	if as < 0 {
		goto ab
	}
	at = as >> 5
ac:
	if ar != at {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bi + ar
	n = 255
	goto f
ab:
	at = bh
	goto ac
x:
	aw = bj
	goto y
h:
	if v&63488 == 55296 {
		goto ad
	}
	aA = v
ae:
	w = aA
	goto D
z:
	ay = bk
	goto A
B:
	az = l + 6
	goto C
ad:
	aA = -1
	goto ae
E:
	aF = br
	goto F
G:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = bE | 8
	return aG
}
func Fn24910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, q, d, W, X, b, r, y, Y, z, e, Z, s, A, aa, h int32
	var ab, t, i, u, B, C, D, j, ac, E, ad, F, G, c, ae, af int32
	var ag, ah, ai, H, aj, ak, al, I, f, k, J, am, l, an, v, n int32
	var w, K, L, N, o, ao, O, ap, P, aq, Q, ar, R, x, g, as int32
	var at, p, au, av, aw, ax, ay, S, az, T, U, aA, aB, aC, aD int32
	_, _, _, _ = af, ah, aA, aC
	V = m.G0
	q = V + -64
	m.G0 = q
	d = Fn26705(m, q, l2, -1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = m.G0
	b = X - 144
	m.G0 = b
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if y&1 == r {
		goto e
	}
f:
	Fn26696(m, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	aC = Fn26714(m, d)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		m.G0 = q - -64
		return l3
	}
a:
	return 0
g:
	s = 0
	A = 129
	aa = m.G0
	h = aa - 16
	m.G0 = h
	if b == 0 {
		F = s
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < 0 {
		goto i
	}
	i = t >> 5
j:
	if s < i {
		goto k
	}
	u = i
l:
	B = i - u
	if e < B {
		goto m
	}
	C = B
n:
	D = 0
	if D <= e {
		goto o
	}
	j = D
p:
	if j <= A {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	ad = Fn26974(m, b, A, j, h+12)
	a = m.M
	F = ad
h:
	m.G0 = h + 16
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(F+b))) = uint8(G)
	c = Fn26872(m, G, 23950024, b+140)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26859(m, c, 23950146, c, b+140)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26859(m, c, b, c, b+140)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < H {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if I < 0 {
		goto t
	}
	f = I >> 5
u:
	if f&-2 != 2 {
		x = H
		g = 0
		goto c
	}
	k = 0
	J = 129
	am = m.G0
	l = am - 16
	m.G0 = l
	if b == 0 {
		P = k
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if v < 0 {
		goto w
	}
	n = v >> 5
x:
	if k < n {
		goto y
	}
	w = n
z:
	K = n - w
	if f < K {
		goto A
	}
	L = K
B:
	N = 0
	if N <= f {
		goto C
	}
	o = N
D:
	if o <= J {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	ap = Fn26974(m, b, J, o, l+12)
	a = m.M
	P = ap
v:
	m.G0 = l + 16
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(P+b))) = uint8(aq)
	Q = Fn26861(m, c, b, b+136, b+140)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if R != 2 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	x = k
	g = Q
c:
	if 0 < x {
		p = g
		goto d
	}
	if g != 0 {
		p = g
		goto d
	}
	as = Fn26861(m, c, 23950159, b+136, b+140)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
d:
	Fn26834(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if p == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if ax&1 != 0 {
		goto I
	}
J:
	S = 0
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if T < S {
		goto K
	}
	U = T >> 5
L:
	aA = Fn26711(m, l3, S, U, p, 0, aw)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = base.I32_extend16_s(y)
	if z < 0 {
		goto M
	}
	e = z >> 5
N:
	if e < 129 {
		goto g
	}
	goto f
M:
	e = Y
	goto N
i:
	i = ab
	goto j
k:
	u = s
	goto l
m:
	C = e
	goto n
o:
	j = C
	goto p
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&2 != 0 {
		goto O
	}
	E = ac
P:
	Fn26466(m, u<<1+E, b, j)
	a = m.M
	goto r
O:
	E = l1 + 6
	goto P
s:
	Fn26834(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn26696(m, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	f = al
	goto u
w:
	n = an
	goto x
y:
	w = k
	goto z
A:
	L = f
	goto B
C:
	o = L
	goto D
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v&2 != 0 {
		goto Q
	}
	O = ao
R:
	Fn26466(m, w<<1+O, b, o)
	a = m.M
	goto F
Q:
	O = d + 6
	goto R
G:
	x = R
	g = Q
	goto c
H:
	Fn26696(m, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
I:
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(ay)
	goto J
K:
	U = az
	goto L
}
func Fn24914(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = 23942068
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
	aI = Fn26970(m, R, O, f)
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
	V = 23942080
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
	aL = Fn26970(m, Y, V, h)
	a = m.M
	y = base.B2i32(aL == 0)
e:
	z = y
f:
	if z == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23942080
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23942068
a:
	Fn26696(m, l1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23942068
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
	ag = Fn26957(m, B+C<<1, af, 23942096, 7)
	a = m.M
	if ag != 0 {
		goto S
	}
	ah = -1
T:
	ai = ah
F:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23942080
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23942068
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
	ap = Fn26962(m, F+G<<1, 47, ao)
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
	aX = Fn26751(m, l1, at, av, l0, J, p-J)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	ax = 32
	d = b + ax
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ax)
	a1 = 34
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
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
	Fn26745(m, l1, az, c, aB, d, aD)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = Fn26714(m, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = Fn26714(m, c)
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
func Fn24929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, c, s, t, l, h, d, u, v, n, o, p, q, w, x int32
	var y, e, z, f, A, B, C, D, E, i, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, g, S, T, U, V, W, j, X, k, Y int32
	var Z int32
	var aa int64
	r = m.G0
	b = r - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942156
	c = Fn25595(m, l0+4, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch t {
	case 0:
		l = 9357320
		goto d
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = b + 144
	return l0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+k))) = uint8(Z)
	goto b
e:
	d = Fn28022(m, h)
	a = m.M
	if d == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24939(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = Fn25472(m, d+1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	if j == 0 {
		goto b
	}
	if d == 0 {
		k = d
		goto c
	}
	base.MemoryCopy(m, j, h, d)
	k = d
	goto c
d:
	h = l
	goto e
j:
	l = c + 14
	goto d
k:
	h = c + 23
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch u {
	case 0:
		p = 9357320
		goto f
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn25636(m, b+84, q, b+140)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 37
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(e)
	aa = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn26501(m, b+8, e, e, b+28, e, e, b+140)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24939(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = Fn25472(m, f+1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	if i == 0 {
		goto h
	}
	if f != 0 {
		goto p
	}
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(G+f))) = uint8(H)
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if J != 0 {
		goto r
	}
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if N != 0 {
		goto t
	}
i:
	if I <= 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24939(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Fn25472(m, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	if g == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
	k = 3
	goto c
f:
	q = p
	goto g
m:
	p = c + 19
	goto f
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if n != 0 {
		goto u
	}
	o = 9357320
v:
	q = o
	goto g
u:
	o = n
	goto v
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24939(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto h
p:
	base.MemoryCopy(m, i, C, f)
	goto q
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn25474(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25474(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn25180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = 24309316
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
	Fn27035(m, l1, i, l2, b+80)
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
	Fn27035(m, l1, n, l2, b+80)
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
	Fn27035(m, l1, p, l2, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23945520
	c = b + 16
	J = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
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
	Fn27034(m, l1, c, l2, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26714(m, c)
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
	Fn27034(m, l1, Y, l2, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn27033(m, l1, 59, 1, l2, b+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26714(m, b+80)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn26714(m, b+144)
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
	w = Fn26695(m, l1, b+16, 0, 1)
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
	Fn27033(m, l1, 123, 1, l2, b+80)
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
	Fn27035(m, l1, k, l2, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn27033(m, l1, 125, 1, l2, b+80)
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
	H = Fn26695(m, l1, b+16, 0, 1)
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
func Fn25299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24309316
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
	d = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, 17334, b+84, b+16, 1)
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
	Z = Fn26714(m, b+20)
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
	Fn26750(m, b+20, n, p, d)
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
	Fn26706(m, b+20, 0, b+12, d)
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
func Fn26405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn26580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, t, d, e, k, b, u, L, v, w, N, x, O, h, c, l int32
	var y, P, z, n, A, B, C, o, p, D, Q, E, q, F, G, r int32
	var s, H, R, I, J, K, f, g, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 == j {
		goto c
	}
	t = l2 + 1
	d = j
	e = 0
d:
	k = d + 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b == 59 {
		goto e
	}
	if uint32(l1) <= uint32(b) {
		goto f
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0+b<<1))))
	if w != 65534 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	x = N | b<<8
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0+x<<1))))
	h = x
	c = O
	l = d + 2
h:
	if c == 65535 {
		goto i
	}
	if l3 != 0 {
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
	if G == 0 {
		goto k
	}
	r = 0
	s = G
l:
	H = int32(uint32(s)>>3) & 28
	R = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74]))) = int32(int64(R) | int64(I<<(uint(s)%32)))
	J = r + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r+(c+t)))))
	if K != 0 {
		r = J
		s = K
		goto l
	}
	f = J
a:
	g = l
	i = f + e
b:
	if l5 != g {
		d = g
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	return e
f:
	u = int32(uint32(b)>>3) & 28
	L = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74])))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74]))) = int32(int64(L) | int64(v<<(uint(b)%32)))
	g = k
	i = e + v
	goto b
g:
	h = b
	c = w
	l = k
	goto h
i:
	y = int32(uint32(h)>>3) & 28
	P = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74]))) = int32(int64(P) | int64(z<<(uint(h)%32)))
	g = l
	i = e + z
	goto b
j:
	n = l3 + h
	A = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		f = A
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
	if B == 0 {
		goto m
	}
	o = 0
	p = B
n:
	D = int32(uint32(p)>>3) & 28
	Q = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74]))) = int32(int64(Q) | int64(E<<(uint(p)%32)))
	q = o + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+t)))))
	if F != 0 {
		o = q
		p = F
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(q)
	f = q
	goto a
m:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(C)
	f = C
	goto a
k:
	f = 0
	goto a
}
func Fn26910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn28014(m, c, s)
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
	F = Fn28022(m, c)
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
	i = Fn28007(m, c, g+12, 10)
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
	G = Fn26903(m, l0, b, g+8, l3)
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
func Fn27020(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var n, D, E, t, b, e, u, f, g, d, h, F, c, G, H, I int32
	var J, v, K, L, i, N, O, P, Q, o, R, S, T, U, j, p int32
	var w, x, q, V, y, W int32
	var r, X, z, A, k, l, Y, B, s, C int64
	_ = P
	n = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < n {
		goto f
	}
	t = base.I32_wrap_i64(l1)
	if t < 0 {
		goto g
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if l1&2147483647 < r {
		goto h
	}
	b = base.I32_wrap_i64(r)
i:
	if l2 != 0 {
		goto c
	}
	if b <= 0 {
		goto c
	}
	f = b
	g = 1
	d = b - 1
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	F = base.I32_rem_s(d, int32(16))
	c = d - F
	k = base.I64_extend_i32_s(c)
	if A != k {
		goto j
	}
	C = A
k:
	q = f - base.I32_wrap_i64(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
	if g == 0 {
		goto l
	}
	y = base.B2i32(0 < q)
m:
	W = m.G0
	m.G0 = W + 32
	return y
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e
	g = 0
	d = e - u&base.B2i32(z == base.I64_extend_i32_s(e))
	goto a
n:
	X = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	e = n
	z = X
	u = 0
	goto d
g:
	if l2 != 0 {
		goto n
	}
	f = n
	g = 1
	d = 0
	goto a
h:
	b = t
	goto i
c:
	if l2 != 0 {
		e = b
		z = r
		u = base.B2i32(0 < b)
		goto d
	}
	f = b
	g = 1
	d = b
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if c == G {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c == I {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == K {
		goto q
	}
	i = v
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+60))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	l = 0
	o = i
s:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(T)
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if Y < l+k {
		j = i
		goto b
	}
	if l != 15 {
		l = l + 1
		o = o + 2
		goto s
	}
	j = i
b:
	p = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	B = base.I64_extend_i32_s(c + p)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	s = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if s < B {
		goto t
	}
	x = p
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	C = k
	goto k
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = H
	goto b
p:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = J
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = L
	goto r
e:
	return 0
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	w = base.I32_wrap_i64(s) - c
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	x = w
	goto u
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = base.B2i32(q < V)
	goto m
}
func Fn27157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, z, e, A, B, C, D, E, h, l, n, F, G, b, H, o int32
	var p, I, J, K, q, L, N, f, O, P, Q, R, r, S, T, g int32
	var U, V, W, X, s, Y, Z, t, i, aa, ab, ac, u, ad, ae, af int32
	var ag, ah, ai, v, w, aj, ak, al, x, am, an, ao, j, k, ap, aq int32
	var ar, as, at, y, au, c int32
	d = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	A = Fn27152(m, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto c
	}
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	if 65536 <= uint32(l3) {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if h == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = G
	b = h
j:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	H = 80
	o = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	p = o + 5
	I = Fn27214(m, p, l0)
	a = m.M
	if I != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(J+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = o + 1
	q = 0
l:
	if q < 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	N = Fn28022(m, l1)
	a = m.M
	f = N + 1
	O = Fn27214(m, L+f, l0)
	a = m.M
	if O != 0 {
		goto m
	}
	if f != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = R + f
	r = 0
p:
	if r < 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	T = Fn28022(m, l2)
	a = m.M
	g = T + 1
	U = Fn27214(m, S+g, l0)
	a = m.M
	if U != 0 {
		goto q
	}
	if g != 0 {
		goto r
	}
s:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = X + g
	s = 0
t:
	if s < 0 {
		goto b
	}
	if l3 == 0 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	Y = Fn27220(m, l3, 2, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		goto b
	}
	t = l3
	i = l4
u:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = Fn27220(m, aa, 4, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		goto b
	}
	u = t - 1
	if u != 0 {
		t = u
		i = i + 4
		goto u
	}
v:
	af = Fn27224(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if ah == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ao = Fn28022(m, l2)
	a = m.M
	j = ao + 1
	k = Fn28044(m, j)
	a = m.M
	if k == 0 {
		goto e
	}
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, k, l2, j)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if ap == 1 {
		goto y
	}
z:
	ar = Fn27229(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto b
	}
A:
	Fn27153(m, l0, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = 1
c:
	m.G0 = e + 16
	return c
a:
	return 0
f:
	Fn27228(m, l0, 8599324, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = d
	goto c
g:
	Fn27228(m, l0, 8599291, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = d
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65535
	Fn27228(m, l0, 8959486, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = d
	goto c
i:
	l = Fn28044(m, 12)
	a = m.M
	if l != 0 {
		b = l
		goto j
	}
	n = 0
	Fn27228(m, l0, 8397351, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = n
	goto c
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 0 {
		goto B
	}
C:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = b
	c = 0
	goto c
k:
	q = -1
	goto l
m:
	r = -1
	goto p
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, P+Q, l1, f)
	goto o
q:
	s = -1
	goto t
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, V+W, l2, g)
	goto s
d:
	ad = Fn27220(m, 0, 2, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		goto b
	}
	goto v
w:
	ai = 83
	v = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	w = v + 5
	aj = Fn27214(m, w, l0)
	a = m.M
	if aj != 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(ak+al))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = v + 1
	x = 0
E:
	if x < 0 {
		goto b
	}
	am = Fn27224(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 0 {
		goto b
	}
	goto x
D:
	x = -1
	goto E
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if aq < 65536 {
		goto A
	}
	goto z
B:
	Fn28045(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto C
}
func Fn27903(m *base.Module, l0 float64) float64 {
	a := m.M
	var e, f, x, g int64
	var b, k, l int32
	var y, z, A, n, o, p, B, C, c, h, D, E, F, G, H, i float64
	var q, j, r, d, s, t, u, v, w float64
	e = base.I64_reinterpret_f64(l0)
	b = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if uint32(b-969) < 63 {
		goto b
	}
	if uint32(b) < 969 {
		goto c
	}
	if uint32(b) < 1033 {
		k = 0
		goto a
	}
	if e == -4503599627370496 {
		goto d
	}
	if b == 2047 {
		goto e
	}
	if e < 0 {
		goto f
	}
	z = Fn27900(m, 0, float64(3.105036184601418e+231))
	a = m.M
	return z
a:
	A = *(*float64)(unsafe.Add(a, _consts[75]))
	n = *(*float64)(unsafe.Add(a, _consts[76]))
	o = base.F64_add(base.F64_mul(l0, A), n)
	p = base.F64_sub(o, n)
	B = *(*float64)(unsafe.Add(a, _consts[77]))
	C = *(*float64)(unsafe.Add(a, _consts[78]))
	c = base.F64_add(base.F64_mul(p, B), base.F64_add(base.F64_mul(p, C), l0))
	h = base.F64_mul(c, c)
	D = *(*float64)(unsafe.Add(a, _consts[79]))
	E = *(*float64)(unsafe.Add(a, _consts[80]))
	F = *(*float64)(unsafe.Add(a, _consts[81]))
	G = *(*float64)(unsafe.Add(a, _consts[82]))
	f = base.I64_reinterpret_f64(o)
	l = base.I32_wrap_i64(f) << 4 & 2032
	H = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	i = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(c, D), E)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(c, F), G)), base.F64_add(H, c)))
	x = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	g = x + f<<45
	if k == 0 {
		goto g
	}
	w = base.F64_reinterpret_i64(g)
	return base.F64_add(base.F64_mul(w, i), w)
b:
	k = b
	goto a
c:
	return float64(1)
d:
	return float64(0)
e:
	return base.F64_add(l0, float64(1))
f:
	y = Fn27900(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return y
g:
	if f&2147483648 == 0 {
		goto h
	}
	j = base.F64_reinterpret_i64(g + 4602678819172646912)
	r = base.F64_mul(j, i)
	d = base.F64_add(r, j)
	if base.F64_lt(d, float64(1)) != 0 {
		goto i
	}
	u = d
j:
	v = base.F64_mul(u, float64(2.2250738585072014e-308))
k:
	return v
h:
	q = base.F64_reinterpret_i64(g - 4544132024016830464)
	v = base.F64_mul(base.F64_add(base.F64_mul(q, i), q), float64(5.486124068793689e+303))
	goto k
i:
	s = float64(1)
	t = base.F64_add(d, s)
	u = base.F64_add(base.F64_add(t, base.F64_add(base.F64_add(r, base.F64_sub(j, d)), base.F64_add(d, base.F64_sub(s, t)))), float64(-1))
	goto j
}
func Fn27912(m *base.Module, l0 float64) float64 {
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
